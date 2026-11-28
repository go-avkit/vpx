package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	root := t.TempDir()
	write(t, root, "go.mod", "module example.com/m\n\ngo 1.27\n")
	write(t, root, "dec/dec.go", `package dec

import (
	"fmt"

	"example.com/m/encoder"
	"example.com/m/util"
)

// D is the decoder.
type D struct{}

// Run decodes.
func (D) Run() int { return util.Helper() }

// Encode belongs to the encoder and must be pruned with its imports.
func Encode() string { return fmt.Sprint(encoder.E()) }

type unusedType struct{ x int }

const (
	A = iota
	B
)

var _ = Encode

var (
	kept    = 1
	dropped = 2
)
`)
	write(t, root, "dec/more.go", `package dec

func (D) Close() { _, _ = kept, A }
`)
	write(t, root, "util/util.go", `package util

func Helper() int { return 1 }
`)
	write(t, root, "util/init_amd64.go", `package util

var fast bool

func init() { fast = true }
`)
	write(t, root, "util/data.bin", "x")
	write(t, root, "encoder/e.go", `package encoder

func E() int { return 2 }
`)
	return root
}

func TestClosureAndEmit(t *testing.T) {
	root := fixture(t)
	cfgs := []Config{{"linux", "amd64", ""}, {"linux", "arm64", ""}}
	res, err := closureT(t, root, []string{"example.com/m/dec.D"}, cfgs)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"dec/dec.go", "dec/more.go", "util/init_amd64.go", "util/util.go"}
	if !reflect.DeepEqual(res.Names(), want) {
		t.Fatalf("files = %v, want %v", res.Names(), want)
	}
	if !reflect.DeepEqual(res.Others, []string{"util/data.bin"}) {
		t.Fatalf("others = %v", res.Others)
	}
	src, err := os.ReadFile(filepath.Join(root, "dec", "dec.go"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Emit(src, "dec/dec.go", res.Files["dec/dec.go"])
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, bad := range []string{"Encode", "encoder", "fmt", "unusedType", "dropped", "_ = Encode"} {
		if strings.Contains(s, bad) {
			t.Errorf("pruned file still has %q:\n%s", bad, s)
		}
	}
	for _, good := range []string{"// D is the decoder.", "// Run decodes.", "util.Helper", "kept", "A = iota", "B\n"} {
		if !strings.Contains(s, good) {
			t.Errorf("pruned file lost %q:\n%s", good, s)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "x.go", out, 0); err != nil {
		t.Fatalf("pruned file does not parse: %v\n%s", err, s)
	}
	whole, err := os.ReadFile(filepath.Join(root, "util", "util.go"))
	if err != nil {
		t.Fatal(err)
	}
	same, err := Emit(whole, "util/util.go", res.Files["util/util.go"])
	if err != nil || !bytes.Equal(same, whole) {
		t.Fatalf("a wholly kept file must be returned unchanged: %v", err)
	}
	if _, err := Emit([]byte("not go"), "x.go", &Selection{}); err == nil {
		t.Error("a file that does not parse must fail")
	}
}

func TestClosureErrors(t *testing.T) {
	root := fixture(t)
	cfg := []Config{{"linux", "amd64", ""}}
	for _, r := range []string{"nodot", "example.com/m/none.X", "example.com/m/dec.Missing"} {
		if _, err := closureT(t, root, []string{r}, cfg); err == nil {
			t.Errorf("root %q: want error", r)
		}
	}
	write(t, root, "dec/bad.go", "package dec\n\nvar _ = undefined\n")
	if _, err := closureT(t, root, []string{"example.com/m/dec.D"}, cfg); err == nil {
		t.Error("type error must fail the closure")
	}
}

func TestRewrite(t *testing.T) {
	got := string(Rewrite([]byte("//go:build amd64\n\npackage a\n\nimport _ \"github.com/thesyncim/govpx/internal/x\"\n"),
		"a/a.go", "github.com/thesyncim/govpx/", "github.com/go-avkit/vpx/", "// derived from {path}\n"))
	if !strings.HasPrefix(got, "// derived from a/a.go\n\n//go:build amd64") || !strings.Contains(got, "github.com/go-avkit/vpx/internal/x") {
		t.Fatalf("got %q", got)
	}
}

func TestCLI(t *testing.T) {
	root := fixture(t)
	var out, errb bytes.Buffer
	if code := runT(t, []string{"--src", root, "--root", "example.com/m/dec.D"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "dec/dec.go") || !strings.Contains(errb.String(), "data.bin") {
		t.Fatalf("out %q err %q", out.String(), errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := runT(t, []string{"--src", root, "--root", "bad"}, &out, &errb); code != 1 {
		t.Fatalf("exit %d", code)
	}
	hdrDir := t.TempDir()
	write(t, hdrDir, "h.txt", "// h {path}\n")
	dst := t.TempDir()
	args := []string{"--src", root, "--root", "example.com/m/dec.D", "--dst", dst, "--header", filepath.Join(hdrDir, "h.txt")}
	if code := run(args, &out, &errb); code != 0 {
		t.Fatalf("exit %d %s", code, errb.String())
	}
	b, err := os.ReadFile(filepath.Join(dst, "dec", "dec.go"))
	if err != nil || !strings.HasPrefix(string(b), "// h dec/dec.go\n\npackage dec") {
		t.Fatalf("%v %q", err, b)
	}
	args[len(args)-1] = "/nonexistent"
	if code := run(args, &out, &errb); code != 1 {
		t.Fatalf("exit %d", code)
	}
	// a write into a path that is a file fails
	blocker := filepath.Join(t.TempDir(), "f")
	write(t, filepath.Dir(blocker), "f", "x")
	args[len(args)-1] = filepath.Join(hdrDir, "h.txt")
	args[len(args)-3] = blocker
	if code := run(args, &out, &errb); code != 1 {
		t.Fatalf("exit %d", code)
	}
}

func TestMainExits(t *testing.T) {
	old := osExit
	defer func() { osExit = old }()
	got := -1
	osExit = func(c int) { got = c }
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"portgovpx"}
	main()
	if got != 1 {
		t.Fatalf("exit %d, want 1 (--src is required)", got)
	}
}

func TestConfigString(t *testing.T) {
	if s := (Config{"linux", "amd64", "simd"}).String(); s != "linux/amd64+simd" {
		t.Fatal(s)
	}
}
