package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/tools/go/packages"
)

// noPanic turns a panic into a test failure, so that a guard whose removal
// crashes the program is held by an assertion, not by luck.
func noPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("panicked: %v", r)
		}
	}()
	f()
}

// closureT and runT are Closure and run with a panic turned into a failure.
func closureT(t *testing.T, dir string, roots []string, cfgs []Config) (*Result, error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Closure panicked: %v", r)
		}
	}()
	return Closure(dir, roots, cfgs)
}

func runT(t *testing.T, args []string, out, errw io.Writer) int {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("run panicked: %v", r)
		}
	}()
	return run(args, out, errw)
}

var errSentinel = errors.New("sentinel")

func TestClosureReturnsHostErrors(t *testing.T) {
	root := fixture(t)
	cfg := []Config{{"linux", "amd64", ""}}
	roots := []string{"example.com/m/dec.D"}

	oldAbs, oldDir, oldLoad := absPath, readDir, loadPackages
	defer func() { absPath, readDir, loadPackages = oldAbs, oldDir, oldLoad }()

	absPath = func(string) (string, error) { return "", errSentinel }
	if _, err := closureT(t, root, roots, cfg); !errors.Is(err, errSentinel) {
		t.Errorf("Abs failure: got %v", err)
	}
	absPath = oldAbs

	readDir = func(string) ([]os.DirEntry, error) { return nil, errSentinel }
	if _, err := closureT(t, root, roots, cfg); !errors.Is(err, errSentinel) {
		t.Errorf("ReadDir failure: got %v", err)
	}
	readDir = oldDir

	loadPackages = func(*packages.Config, ...string) ([]*packages.Package, error) { return nil, errSentinel }
	if _, err := closureT(t, root, roots, cfg); !errors.Is(err, errSentinel) {
		t.Errorf("Load failure: got %v", err)
	}
}

func TestClosureRootErrorsNameTheirCause(t *testing.T) {
	root := fixture(t)
	cfg := []Config{{"linux", "amd64", ""}}
	for root_, want := range map[string]string{
		"nodot":                    "bad root",
		"example.com/m/none.X":     "not loaded",
		"example.com/m/dec.Absent": "not found",
	} {
		noPanic(t, func() {
			_, err := closureT(t, root, []string{root_}, cfg)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("root %q: got %v, want an error containing %q", root_, err, want)
			}
		})
	}
}

func TestClosureLeavesOtherModulesOut(t *testing.T) {
	root := fixture(t)
	noPanic(t, func() {
		res, err := closureT(t, root, []string{"example.com/m/dec.Encode"}, []Config{{"linux", "amd64", ""}})
		if err != nil {
			t.Fatal(err)
		}
		// Encode uses fmt.Sprint: the standard library is not part of the closure.
		for _, f := range res.Names() {
			if !strings.HasPrefix(f, "dec/") && !strings.HasPrefix(f, "encoder/") {
				t.Errorf("file %q is outside the module's own packages", f)
			}
		}
	})
}

func TestRelSlash(t *testing.T) {
	if got := relSlash(filepath.FromSlash("/a/b"), filepath.FromSlash("/a/b/c/d.go")); got != "c/d.go" {
		t.Errorf("got %q", got)
	}
	// An absolute dir and a relative file have no relative path: the file comes back.
	if got := relSlash(filepath.FromSlash("/a/b"), "c/d.go"); got != "c/d.go" {
		t.Errorf("got %q", got)
	}
}

func TestEmitKeepsAWhollyKeptFileByteForByte(t *testing.T) {
	src := "package p\n\nfunc  F( )  {  }\n" // not gofmt'd: only a verbatim copy preserves it
	sel := &Selection{Units: map[int]bool{strings.Index(src, "func"): true}}
	out, err := Emit([]byte(src), "p.go", sel)
	if err != nil || string(out) != src {
		t.Fatalf("got %q, %v", out, err)
	}
}

func TestEmitPrintsADocCommentOnce(t *testing.T) {
	root := fixture(t)
	res, err := closureT(t, root, []string{"example.com/m/dec.D"}, []Config{{"linux", "amd64", ""}})
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(root, "dec", "dec.go"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Emit(src, "dec/dec.go", res.Files["dec/dec.go"])
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"// D is the decoder.", "// Run decodes."} {
		if n := strings.Count(string(out), c); n != 1 {
			t.Errorf("%q printed %d times:\n%s", c, n, out)
		}
	}
}

// A function that calls itself must not be pushed again and again: the
// closure has to end. The watchdog turns a spin into a failure.
func TestClosureEndsOnRecursionAndSkipsBlankVars(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module example.com/r\n\ngo 1.27\n")
	write(t, root, "r/r.go", `package r

func F(n int) int {
	if n == 0 {
		return 0
	}
	return F(n - 1)
}

var _ = F

func Unused() {}
`)
	noPanic(t, func() {
		res, err := closureT(t, root, []string{"example.com/r/r.F"}, []Config{{"linux", "amd64", ""}})
		if err != nil {
			t.Fatal(err)
		}
		if n := len(res.Files["r/r.go"].Units); n != 1 {
			t.Errorf("kept %d declarations, want only F", n)
		}
	})
}

// TestMain is the watchdog of the suite: a closure that does not end (a
// declaration pushed again and again) would otherwise spin until go test's
// own ten minutes. The suite takes seconds.
func TestMain(m *testing.M) {
	w := time.AfterFunc(3*time.Minute, func() {
		fmt.Println("--- FAIL: watchdog: the suite ran past 3 minutes, a closure does not end")
		os.Exit(1)
	})
	code := m.Run()
	w.Stop()
	os.Exit(code)
}

func TestWriteErrors(t *testing.T) {
	root := fixture(t)
	res, err := closureT(t, root, []string{"example.com/m/dec.D"}, []Config{{"linux", "amd64", ""}})
	if err != nil {
		t.Fatal(err)
	}
	const hdr = "// h {path}\n"

	t.Run("missing source", func(t *testing.T) {
		err := Write(t.TempDir(), t.TempDir(), res, "a/", "b/", hdr)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("source that does not parse", func(t *testing.T) {
		src := t.TempDir()
		for _, f := range res.Names() {
			write(t, src, f, "not go")
		}
		err := Write(src, t.TempDir(), res, "a/", "b/", hdr)
		if err == nil || !strings.Contains(err.Error(), "dec/dec.go") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("patch that does not apply", func(t *testing.T) {
		old := Patches
		defer func() { Patches = old }()
		Patches = map[string][]Patch{"dec/dec.go": {{"text that is not there", "x"}}}
		err := Write(root, t.TempDir(), res, "a/", "b/", hdr)
		if err == nil || !strings.Contains(err.Error(), "occurs 0 times") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("destination is a file", func(t *testing.T) {
		dst := filepath.Join(t.TempDir(), "f")
		write(t, filepath.Dir(dst), "f", "x")
		err := Write(root, dst, res, "a/", "b/", hdr)
		if err == nil || !strings.Contains(err.Error(), "mkdir") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("target is a directory", func(t *testing.T) {
		dst := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dst, "dec", "dec.go"), 0o755); err != nil {
			t.Fatal(err)
		}
		err := Write(root, dst, res, "a/", "b/", hdr)
		if err == nil || strings.Contains(err.Error(), "mkdir") {
			t.Errorf("got %v", err)
		}
	})
}

func TestCLIReportsABadRoot(t *testing.T) {
	root := fixture(t)
	var out, errb strings.Builder
	noPanic(t, func() {
		if code := runT(t, []string{"--src", root, "--root", "bad"}, &out, &errb); code != 1 {
			t.Errorf("exit %d", code)
		}
	})
	if !strings.Contains(errb.String(), `bad root "bad"`) {
		t.Errorf("stderr %q", errb.String())
	}
}
