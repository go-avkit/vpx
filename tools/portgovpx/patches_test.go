package main

import (
	"strings"
	"testing"
)

func TestApplyPatches(t *testing.T) {
	ps := map[string][]Patch{"a.go": {{"x := 1", "x := 2"}}}
	out, err := ApplyPatches([]byte("package a\nx := 1\n"), "a.go", ps)
	if err != nil || string(out) != "package a\nx := 2\n" {
		t.Fatalf("got %q, %v", out, err)
	}
	// A file with no patch is returned as it is.
	out, err = ApplyPatches([]byte("same"), "b.go", ps)
	if err != nil || string(out) != "same" {
		t.Fatalf("got %q, %v", out, err)
	}
	// An old text that is absent, or that occurs twice, is an error, never a silent no-op.
	for _, src := range []string{"nothing", "x := 1 x := 1"} {
		if _, err := ApplyPatches([]byte(src), "a.go", ps); err == nil || !strings.Contains(err.Error(), "a.go") {
			t.Fatalf("%q: err = %v, want a refusal naming the file", src, err)
		}
	}
}

func TestPatchesHaveOldText(t *testing.T) {
	for rel, list := range Patches {
		for i, p := range list {
			if p.Old == "" || p.Old == p.New {
				t.Errorf("%s patch %d changes nothing", rel, i)
			}
		}
	}
}
