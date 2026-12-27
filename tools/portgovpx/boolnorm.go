package main

import (
	"fmt"
	"go/format"
	"regexp"
	"strings"
)

// NormFiles are the files whose boolean decoder takes its renormalisation shift from
// internal/boolnorm, where govpx writes bits.LeadingZeros8.
var NormFiles = map[string]bool{
	"internal/vp8/boolcoder/decoder.go":       true,
	"internal/vp9/bitstream/reader.go":        true,
	"internal/vp9/codec/vp9_decoder_modes.go": true,
	"internal/vp9/decoder/detokenize.go":      true,
}

const (
	normPrefix = "github.com/thesyncim/govpx/"
	normImport = "\t\"" + normPrefix + "internal/boolnorm\"\n"
	// normReach is how many lines after the count of leading zeros may use it as a shift.
	normReach = 3
)

var normSite = regexp.MustCompile(`^(\s*)(\w+)( :?= )uint32\(bits\.LeadingZeros8\(uint8\((\w+)\)\)\)( & 7)?$`)

// normWidth gives the mask of a shift by the name of what is shifted: the range and the splits are
// 32 bits wide, the value is 64. The mask is above every shift, so it never changes a result; with
// the mask of the operand's own width the compiler emits the shift alone.
var normWidth = map[string]string{
	"rng": "31", "nr": "31", "s": "31", "split": "31", "nextRange": "31",
	"value": "63", "nv": "63", "val": "63", "Value": "63", ")": "63",
}

// UseBoolnorm rewrites the renormalisations of src, which must have at least one, to boolnorm.Shift.
// It fails on a form it does not know, so that a new govpx cannot leave half of them behind.
func UseBoolnorm(src []byte, rel string) ([]byte, error) {
	lines := strings.Split(string(src), "\n")
	sites := 0
	for i, l := range lines {
		m := normSite.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		sites++
		name := m[2]
		lines[i] = m[1] + name + m[3] + "boolnorm.Shift(" + m[4] + ")"
		use := regexp.MustCompile(`(\w+|\)) (<<=?) ` + name + `\b`)
		masked := 0
		for j := i + 1; j < len(lines) && j <= i+normReach; j++ {
			for _, u := range use.FindAllStringSubmatch(lines[j], -1) {
				width := normWidth[u[1]]
				if width == "" {
					return nil, fmt.Errorf("%s: the width of %q, shifted by a renormalisation, is not known", rel, u[1])
				}
				by := "(" + name + " & " + width + ")"
				if u[2] == "<<=" {
					by = name + " & " + width
				}
				lines[j] = strings.Replace(lines[j], u[0], u[1]+" "+u[2]+" "+by, 1)
				masked++
			}
		}
		if masked != 2 {
			return nil, fmt.Errorf("%s: a renormalisation shifts %d operands, want the range and the value", rel, masked)
		}
	}
	if sites == 0 {
		return nil, fmt.Errorf("%s: no renormalisation found", rel)
	}
	s := strings.Join(lines, "\n")
	if strings.Contains(s, "bits.LeadingZeros8(") {
		return nil, fmt.Errorf("%s: a bits.LeadingZeros8 is not in a known form", rel)
	}
	const old = "\t\"math/bits\"\n"
	if n := strings.Count(s, old); n != 1 {
		return nil, fmt.Errorf("%s: math/bits is imported %d times, want 1", rel, n)
	}
	s = strings.Replace(s, old, "", 1)
	if at := strings.Index(s, "\t\""+normPrefix); at >= 0 {
		s = s[:at] + normImport + s[at:]
	} else {
		s = strings.Replace(s, "\n)\n", "\n\n"+normImport+")\n", 1)
	}
	return format.Source([]byte(s))
}
