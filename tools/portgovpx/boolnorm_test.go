package main

import (
	"strings"
	"testing"
)

const normIn = `package a

import (
	"errors"
	"math/bits"
)

func f(value uint64, nr uint32, count int32) (uint64, uint32, int32) {
	shift := uint32(bits.LeadingZeros8(uint8(nr))) & 7
	value <<= shift
	rng := nr << shift
	count -= int32(shift)
	sh := uint32(bits.LeadingZeros8(uint8(rng)))
	return value << sh, rng << sh, count
}
`

const normOut = `package a

import (
	"errors"

	"github.com/thesyncim/govpx/internal/boolnorm"
)

func f(value uint64, nr uint32, count int32) (uint64, uint32, int32) {
	shift := boolnorm.Shift(nr)
	value <<= shift & 63
	rng := nr << (shift & 31)
	count -= int32(shift)
	sh := boolnorm.Shift(rng)
	return value << (sh & 63), rng << (sh & 31), count
}
`

func TestUseBoolnorm(t *testing.T) {
	got, err := UseBoolnorm([]byte(normIn), "a.go")
	if err != nil || string(got) != normOut {
		t.Fatalf("got %v\n%s", err, got)
	}
	// Beside other packages of the module, the import goes in their group.
	const group = "\n\t\"github.com/thesyncim/govpx/internal/x\"\n"
	got, err = UseBoolnorm([]byte(strings.Replace(normIn, "bits\"\n", "bits\"\n"+group, 1)), "a.go")
	want := strings.Replace(normOut, "boolnorm\"\n", "boolnorm\"\n"+group[1:], 1)
	if err != nil || string(got) != want {
		t.Fatalf("got %v\n%s", err, got)
	}
}

func TestUseBoolnormRefuses(t *testing.T) {
	for _, c := range []struct{ name, old, new, want string }{
		{"no site", "bits.LeadingZeros8", "bits.Len8", "no renormalisation found"},
		{"another form", "count -= int32(shift)", "count -= int32(bits.LeadingZeros8(uint8(nr)))", "not in a known form"},
		{"unknown operand", "rng := nr << shift", "rng := other << shift", `"other"`},
		{"one operand", "rng := nr << shift", "rng := nr", "shifts 1 operands"},
		{"no import", "\t\"math/bits\"\n", "", "imported 0 times"},
	} {
		_, err := UseBoolnorm([]byte(strings.ReplaceAll(normIn, c.old, c.new)), "a.go")
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "a.go: ") {
			t.Errorf("%s: err = %v, want one with %q", c.name, err, c.want)
		}
	}
}

// TestWriteUsesBoolnorm checks that Write applies the rule to the files it names, and reports its refusal.
func TestWriteUsesBoolnorm(t *testing.T) {
	root := fixture(t)
	res, err := closureT(t, root, []string{"example.com/m/dec.D"}, []Config{{"linux", "amd64", ""}})
	if err != nil {
		t.Fatal(err)
	}
	old := NormFiles
	defer func() { NormFiles = old }()
	NormFiles = map[string]bool{"dec/dec.go": true}
	err = Write(root, t.TempDir(), res, "a/", "b/", "// h\n")
	if err == nil || !strings.Contains(err.Error(), "dec/dec.go: no renormalisation found") {
		t.Errorf("got %v", err)
	}
}
