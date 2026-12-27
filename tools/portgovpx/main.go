// Command portgovpx computes which top-level declarations of a Go module a set
// of root declarations needs, and writes them into another module with the
// import path and the licence header rewritten.
//
// It was written to port the decoder subset of github.com/thesyncim/govpx
// v0.5.3 (BSD-3-Clause) into go-avkit/vpx, whose decoders share files and
// packages with the encoder. The closure is taken per declaration, under
// several GOOS/GOARCH/GOEXPERIMENT configurations, and the union is kept. A
// file whose every declaration is needed is copied byte for byte (plus the
// header); any other file is rewritten with only the needed declarations and
// the imports they use.
//
//	portgovpx --src ~/go/pkg/mod/github.com/thesyncim/govpx@v0.5.3 \
//	  --root github.com/thesyncim/govpx/internal/vp8/codec.VP8Decoder \
//	  --dst ./out --header header.txt
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/tools/go/packages"
)

var osExit = os.Exit

// The three calls below fail only on a broken host (no working directory, a
// directory removed under us, no go command), which a test cannot arrange
// portably; tests replace them to prove the error is returned.
var (
	absPath      = filepath.Abs
	readDir      = os.ReadDir
	loadPackages = packages.Load
)

// relSlash returns file relative to dir, slash-separated. Both are absolute
// in every use, so Rel cannot fail; if it ever did, the file is returned as is.
func relSlash(dir, file string) string {
	r, err := filepath.Rel(dir, file)
	if err != nil {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(r)
}

// Config is one build configuration the closure is taken under.
type Config struct {
	GOOS, GOARCH, GOEXPERIMENT string
}

func (c Config) String() string {
	return c.GOOS + "/" + c.GOARCH + "+" + c.GOEXPERIMENT
}

// DefaultConfigs covers every architecture file set of govpx.
func DefaultConfigs() []Config {
	return []Config{
		{"linux", "amd64", ""}, {"linux", "amd64", "simd"},
		{"linux", "arm64", ""}, {"linux", "arm64", "simd"},
		{"darwin", "arm64", ""}, {"windows", "amd64", ""},
		{"linux", "386", ""}, {"linux", "arm", ""},
		{"linux", "riscv64", ""}, {"linux", "s390x", ""},
		{"linux", "ppc64le", ""}, {"linux", "loong64", ""},
		{"js", "wasm", ""},
	}
}

// Selection is what the closure keeps of one file: the byte offsets of the
// kept declarations (the start of the declaration, or of the spec inside a
// var/type group), and the import paths those declarations use.
type Selection struct {
	Units   map[int]bool
	Imports map[string]bool
}

// Result is the closure: kept units per file (slash path relative to the
// source directory), and the non-Go files found beside kept files.
type Result struct {
	Files  map[string]*Selection
	Others []string
}

// Names returns the kept files, sorted.
func (r *Result) Names() []string {
	var n []string
	for f := range r.Files {
		n = append(n, f)
	}
	sort.Strings(n)
	return n
}

// Closure takes the closure of roots ("importpath.Name") under every
// configuration and unions the kept declarations.
func Closure(dir string, roots []string, configs []Config) (*Result, error) {
	dir, err := absPath(dir)
	if err != nil {
		return nil, err
	}
	res := &Result{Files: map[string]*Selection{}}
	for _, c := range configs {
		if err := closureOne(dir, roots, c, res); err != nil {
			return nil, fmt.Errorf("%s: %w", c, err)
		}
	}
	dirs := map[string]bool{}
	for f := range res.Files {
		dirs[filepath.ToSlash(filepath.Dir(f))] = true
	}
	for d := range dirs {
		ents, err := readDir(filepath.Join(dir, filepath.FromSlash(d)))
		if err != nil {
			return nil, err
		}
		for _, e := range ents {
			if !e.IsDir() && !strings.HasSuffix(e.Name(), ".go") {
				res.Others = append(res.Others, d+"/"+e.Name())
			}
		}
	}
	sort.Strings(res.Others)
	return res, nil
}

// unit is one top-level declaration (or one spec of a var/type group; a const
// group is one unit, because an omitted initialiser repeats the previous one).
type unit struct {
	file     string
	off      int
	pos, end token.Pos
	node     ast.Node
	pkg      *packages.Package
	blank    bool // var _ ...: dropped
	isInit   bool
}

func closureOne(dir string, roots []string, c Config, res *Result) error {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedImports | packages.NeedDeps,
		Dir: dir,
		Env: append(os.Environ(), "GOOS="+c.GOOS, "GOARCH="+c.GOARCH,
			"GOEXPERIMENT="+c.GOEXPERIMENT, "CGO_ENABLED=0", "GOFLAGS=-mod=mod"),
	}
	pkgs, err := loadPackages(cfg, "./...")
	if err != nil {
		return err
	}
	inModule := map[string]*packages.Package{}
	for _, p := range pkgs {
		if len(p.Errors) > 0 {
			return fmt.Errorf("package %s: %v", p.PkgPath, p.Errors[0])
		}
		inModule[p.PkgPath] = p
	}
	rel := func(p *packages.Package, pos token.Pos) string {
		return relSlash(dir, p.Fset.Position(pos).Filename)
	}
	// Units, indexed by file for position lookup.
	unitsOf := map[string][]*unit{}
	var inits []*unit
	for _, p := range pkgs {
		for i, f := range p.Syntax {
			fn := relSlash(dir, p.CompiledGoFiles[i])
			add := func(n ast.Node) *unit {
				u := &unit{file: fn, off: p.Fset.Position(n.Pos()).Offset, pos: n.Pos(), end: n.End(), node: n, pkg: p}
				unitsOf[fn] = append(unitsOf[fn], u)
				return u
			}
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.FuncDecl:
					u := add(d)
					if d.Recv == nil && d.Name.Name == "init" {
						u.isInit = true
						inits = append(inits, u)
					}
				case *ast.GenDecl:
					switch {
					case d.Tok == token.IMPORT:
					case d.Tok == token.CONST:
						add(d)
					default:
						for _, s := range d.Specs {
							u := add(s)
							if vs, ok := s.(*ast.ValueSpec); ok && len(vs.Names) == 1 && vs.Names[0].Name == "_" {
								u.blank = true
							}
						}
					}
				}
			}
		}
	}
	find := func(p *packages.Package, pos token.Pos) *unit {
		for _, u := range unitsOf[rel(p, pos)] {
			// the doc comment precedes pos of the node; objects live inside it
			if u.pos <= pos && pos < u.end {
				return u
			}
		}
		return nil
	}
	reached := map[*unit]bool{}
	var work []*unit
	push := func(u *unit) {
		if u == nil || u.blank || reached[u] {
			return
		}
		reached[u] = true
		work = append(work, u)
	}
	addObj := func(o types.Object) {
		if o == nil || o.Pkg() == nil || inModule[o.Pkg().Path()] == nil {
			return
		}
		if f, ok := o.(*types.Func); ok {
			o = f.Origin()
		}
		if v, ok := o.(*types.Var); ok {
			o = v.Origin()
		}
		p := inModule[o.Pkg().Path()]
		push(find(p, o.Pos()))
		if tn, ok := o.(*types.TypeName); ok {
			if n, ok := tn.Type().(*types.Named); ok {
				for i := 0; i < n.NumMethods(); i++ {
					push(find(p, n.Method(i).Pos()))
				}
			}
		}
	}
	for _, r := range roots {
		i := strings.LastIndex(r, ".")
		if i < 0 {
			return fmt.Errorf("bad root %q", r)
		}
		p := inModule[r[:i]]
		if p == nil {
			return fmt.Errorf("root package %q not loaded", r[:i])
		}
		o := p.Types.Scope().Lookup(r[i+1:])
		if o == nil {
			return fmt.Errorf("root %q not found", r)
		}
		addObj(o)
	}
	reachedPkg := map[string]bool{}
	doneInit := map[*unit]bool{}
	for {
		for len(work) > 0 {
			u := work[len(work)-1]
			work = work[:len(work)-1]
			reachedPkg[u.pkg.PkgPath] = true
			ast.Inspect(u.node, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if o := u.pkg.TypesInfo.Uses[id]; o != nil {
						addObj(o)
					}
				}
				return true
			})
		}
		grew := false
		for _, u := range inits {
			if reachedPkg[u.pkg.PkgPath] && !doneInit[u] {
				doneInit[u] = true
				push(u)
				grew = true
			}
		}
		if !grew {
			break
		}
	}
	// Record: kept units and the imports they use.
	for u := range reached {
		sel := res.Files[u.file]
		if sel == nil {
			sel = &Selection{Units: map[int]bool{}, Imports: map[string]bool{}}
			res.Files[u.file] = sel
		}
		sel.Units[u.off] = true
		ast.Inspect(u.node, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if pn, ok := u.pkg.TypesInfo.Uses[id].(*types.PkgName); ok {
					sel.Imports[pn.Imported().Path()] = true
				}
			}
			return true
		})
	}
	return nil
}

// Emit returns the text of file src as kept by sel. A file whose every
// declaration is kept is returned unchanged.
func Emit(src []byte, name string, sel *Selection) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	off := func(p token.Pos) int { return fset.Position(p).Offset }
	// span is the range of a declaration, its doc comment included.
	span := func(doc *ast.CommentGroup, d ast.Decl) [2]token.Pos {
		start := d.Pos()
		if doc != nil && doc.Pos() < start {
			start = doc.Pos()
		}
		return [2]token.Pos{start, d.End()}
	}
	all := true
	var decls []ast.Decl
	keepRange := [][2]token.Pos{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if sel.Units[off(d.Pos())] {
				decls = append(decls, d)
				keepRange = append(keepRange, span(d.Doc, d))
			} else {
				all = false
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			if d.Tok == token.CONST {
				if sel.Units[off(d.Pos())] {
					decls = append(decls, d)
					keepRange = append(keepRange, span(d.Doc, d))
				} else {
					all = false
				}
				continue
			}
			var specs []ast.Spec
			for _, s := range d.Specs {
				if sel.Units[off(s.Pos())] {
					specs = append(specs, s)
				} else {
					all = false
				}
			}
			if len(specs) > 0 {
				nd := *d
				nd.Specs = specs
				decls = append(decls, &nd)
				keepRange = append(keepRange, span(d.Doc, d))
			}
		}
	}
	if all {
		return src, nil
	}
	// Imports: keep those used (or blank/dot).
	var imports []ast.Spec
	for _, s := range f.Imports {
		p := strings.Trim(s.Path.Value, "\"`") // the parser has already validated the literal
		if sel.Imports[p] || (s.Name != nil && (s.Name.Name == "_" || s.Name.Name == ".")) {
			imports = append(imports, s)
		}
	}
	nf := *f
	nf.Decls = nil
	if len(imports) > 0 {
		nf.Decls = append(nf.Decls, &ast.GenDecl{Tok: token.IMPORT, Lparen: 1, Specs: imports})
	}
	nf.Decls = append(nf.Decls, decls...)
	nf.Imports = nil
	for _, s := range imports {
		nf.Imports = append(nf.Imports, s.(*ast.ImportSpec))
	}
	nf.Comments = nil
	for _, cg := range f.Comments {
		keep := cg.End() <= f.Package
		for _, r := range keepRange {
			if cg.Pos() >= r[0] && cg.End() <= r[1] {
				keep = true
			}
		}
		for _, s := range imports {
			if cg.Pos() >= s.Pos() && cg.End() <= s.End()+1 {
				keep = true
			}
		}
		if keep {
			nf.Comments = append(nf.Comments, cg)
		}
	}
	var buf bytes.Buffer
	// A bytes.Buffer cannot fail to write, and a tree the printer cannot print
	// yields text that format.Source refuses.
	_ = (&printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}).Fprint(&buf, fset, &nf)
	return format.Source(buf.Bytes())
}

// Rewrite returns src with the import path prefix replaced and the
// derivation header put first.
func Rewrite(src []byte, rel, from, to, header string) []byte {
	s := strings.ReplaceAll(string(src), from, to)
	h := strings.ReplaceAll(header, "{path}", rel)
	return []byte(h + "\n" + s)
}

// A Patch is a deliberate change to a govpx file, made by the generator so that the output is
// still wholly generated. Old must occur in the emitted file exactly once.
type Patch struct{ Old, New string }

// Patches lists the changes from govpx v0.5.3, by source path.
var Patches = map[string][]Patch{
	// govpx shifts an int by 32, which does not compile where int is 32 bits wide.
	"internal/vpx/buffers/aligned.go": {
		{"\tv--\n\tv |= v >> 1\n\tv |= v >> 2\n\tv |= v >> 4\n\tv |= v >> 8\n\tv |= v >> 16\n\tv |= v >> 32\n\treturn v + 1\n",
			"\t// Changed from govpx v0.5.3, whose `v >> 32` does not compile where int is 32 bits.\n\treturn 1 << bits.Len(uint(v-1))\n"},
		{"import (\n\t\"reflect\"", "import (\n\t\"math\"\n\t\"math/bits\"\n\t\"reflect\""},
		// govpx's stride*(rows-1)+width wraps for a huge stride, so a short buffer passed the
		// `len(buf) >= PlaneLen(...)` checks. A length that does not fit an int is reported as
		// math.MaxInt, which no slice reaches.
		{"\treturn stride*(rows-1) + visibleWidth\n}\n",
			"\tif stride > 0 && rows-1 > (math.MaxInt-visibleWidth)/stride {\n\t\treturn math.MaxInt\n\t}\n\treturn stride*(rows-1) + visibleWidth\n}\n"},
	},
	// vp8ReadBoolFast updates value itself instead of a copy: with boolnorm.Shift the copy put the
	// function one over the inlining budget.
	"internal/vp8/boolcoder/decoder.go": {
		{"\t\tnr = rng - s\n\t}\n\tnv := value\n\tif ge {\n\t\tnv = value - bigsplit\n\t}\n\tsh := uint32(bits.LeadingZeros8(uint8(nr)))\n\treturn ge, nv << sh,",
			"\t\tnr = rng - s\n\t}\n\tif ge {\n\t\tvalue -= bigsplit\n\t}\n\tsh := uint32(bits.LeadingZeros8(uint8(nr)))\n\treturn ge, value << sh,"},
	},
	// vpxReadNoFill costs more than the inliner's budget, in govpx v0.5.3 too: its comment said otherwise.
	"internal/vp9/decoder/detokenize.go": {
		{"// bits), while LeadingZeros8 keeps the AST cost well below Go's 80-node\n// inliner budget so every call site inlines unconditionally.\n",
			"// bits). It is over Go's 80-node inliner budget, so it is a call.\n"},
	},
	// The generic inverse transform's scratch is sized to the block instead of always clearing 4 KiB.
	"internal/vp9/dsp/transform_simd.go": {
		{"\treturn inverseTransformGenericGo(input, dst, stride, n, rows, tx)\n}\n\nfunc inverseTransformGenericGo(input []int16, dst []byte, stride, n, rows, tx int) bool {\n\tvar tmp [1024]int32\n",
			"\t// The column pass reads all n rows of tmp, including those past `rows` that the row pass never\n\t// writes, so tmp must start zeroed; it is sized to the transform (n*n) so that a 4x4, 8x8 or\n\t// 16x16 block clears 64 B, 256 B or 1 KiB and not the 4 KiB of the largest.\n\tswitch n {\n\tcase 4:\n\t\tvar tmp [16]int32\n\t\treturn inverseTransformGenericGo(input, dst, stride, n, rows, tx, tmp[:])\n\tcase 8:\n\t\tvar tmp [64]int32\n\t\treturn inverseTransformGenericGo(input, dst, stride, n, rows, tx, tmp[:])\n\tcase 16:\n\t\tvar tmp [256]int32\n\t\treturn inverseTransformGenericGo(input, dst, stride, n, rows, tx, tmp[:])\n\t}\n\tvar tmp [1024]int32\n\treturn inverseTransformGenericGo(input, dst, stride, n, rows, tx, tmp[:])\n}\n\nfunc inverseTransformGenericGo(input []int16, dst []byte, stride, n, rows, tx int, tmp []int32) bool {\n"},
		// The 8x8, 16x16 and 32x32 inverse transforms of the amd64 port come from go-videodsp/kernels
		// (internal/vp9/dsp/itx_kernels_*.go), keeping the code they had as the fallback.
		{"\tif tx == 0 {\n\t\tif inverseDCTWideGo(input, dst, stride, n, rows) {\n",
			"\tif itxKernel(input, dst, stride, n, rows, tx) {\n\t\treturn true\n\t}\n\tif tx == 0 {\n\t\tif inverseDCTWideGo(input, dst, stride, n, rows) {\n"},
	},
	// The VP9 loop filters of the amd64 port come from go-videodsp/kernels.
	"internal/vp9/dsp/loopfilter_thr.go": append(lfKernelPatches(), lfThreshPatches()...),
	// The row loops (filter_selectively_vert_row2 / _horiz) of the amd64 port run in one call of
	// go-videodsp/kernels (internal/vp9/codec/lf_rows_*.go), keeping the per-edge loops below as
	// the fallback and the reference.
	"internal/vp9/codec/vp9_decoder_loopfilter.go": lfRowPatches(),
	// The step-16 8-tap convolutions of the amd64 port come from the same module.
	"internal/vp9/dsp/convolve.go": convKernelPatches(),
	// The VP8 loop filters and sub-pixel predictors of the amd64 port come from the same module.
	"internal/vp8/dsp/loopfilter_dispatch_other.go": vp8LFKernelPatches(),
	"internal/vp8/dsp/subpixel.go":                  vp8MCKernelPatches(),
	// Where the kernels run, the per-edge calls replace the fused macroblock paths of internal/pixel
	// (internal/vp8/decoder/lf_kernels_*.go), which measured slower than the kernels.
	"internal/vp8/decoder/loopfilter.go": {
		{"fusedV = macroInternalLoopFilter && col > 0", "fusedV = macroInternalLoopFilter && !lfKernels && col > 0"},
		{"fusedH = macroInternalLoopFilter && row > 0", "fusedH = macroInternalLoopFilter && !lfKernels && row > 0"},
		// There, a whole row goes to the kernels in one call (internal/vp8/decoder/lf_row.go), keeping
		// the per-macroblock loops below as the fallback and the reference.
		{"func applyNormalLoopFilterRow(img *common.Image, row int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) error {\n",
			"func applyNormalLoopFilterRow(img *common.Image, row int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) error {\n\tif lfRowUsable(img) {\n\t\treturn filterNormalRow(img, row, cols, modes, frameType, lfi, true)\n\t}\n"},
		{"func applyNormalLoopFilterRowUnchecked(img *common.Image, row int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) {\n",
			"func applyNormalLoopFilterRowUnchecked(img *common.Image, row int, cols int, modes []MacroblockMode, frameType common.FrameType, lfi *common.LoopFilterInfo) {\n\tif lfRowUsable(img) {\n\t\tfilterNormalRow(img, row, cols, modes, frameType, lfi, false)\n\t\treturn\n\t}\n"},
	},
	// Where the kernels run, a macroblock with one motion vector is predicted in one call
	// (internal/vp8/decoder/mc_kernels_*.go), keeping the calls per plane as the fallback.
	"internal/vp8/decoder/reconstruct_inter_fast.go": vp8InterMBPatches(),
	// Store-forwarding stalls in the VP9 mode parser (vpx v0.5.1).
	"internal/vp9/codec/vp9_decoder_modes.go": append(vp9ModesPatches(), vp9SkipCtxModesPatches()...),
	// The skipped-block context reset takes the position, not two arrays of offsets.
	"internal/vp9/codec/vp9_decoder_rowmt_modes.go": vp9SkipCtxRowMTPatches(),
	"internal/vp9/decoder/plane.go":                 vp9SkipCtxPlanePatches(),
	"internal/vp9/decoder/header.go":                vp9HeaderPatches(),
	"internal/vp9/decoder/inter_mv_refs.go":         vp9MvRefsPatches(),
	// The 2-D unscaled convolution's intermediate block, owned and never cleared (vpx v0.5.7).
	// A frame whose planes do not fit an int is refused before any buffer is sized (vpx v0.5.8): see
	// the "frame_layout.go" entry below.
	"internal/vp9/codec/vp9_decoder.go": {
		{"\tconvolveScratch dsp.Convolve8Scratch\n",
			"\tconvolveScratch dsp.Convolve8Scratch\n\tconvScratch2D   [vp9ConvScratchSize]byte\n"},
		{"\t\t0, subsamplingX, subsamplingY)\n\tlease := d.acquireVP9InternalFrame()\n",
			"\t\t0, subsamplingX, subsamplingY)\n\tif !layout.Fits(2) {\n\t\treturn ErrFrameRejected\n\t}\n\tlease := d.acquireVP9InternalFrame()\n"},
		{"\t\td.opts.ByteAlignment, subsamplingX, subsamplingY)\n\talign := common.DecoderFrameAlignment(d.opts.ByteAlignment)\n",
			"\t\td.opts.ByteAlignment, subsamplingX, subsamplingY)\n\tif !layout.Fits(1) {\n\t\treturn ErrFrameRejected\n\t}\n\talign := common.DecoderFrameAlignment(d.opts.ByteAlignment)\n"},
		{"\t\td.opts.ByteAlignment, subsamplingX, subsamplingY)\n\tminSize := layout.YFullLen + 2*layout.UVFullLen + 31\n",
			"\t\td.opts.ByteAlignment, subsamplingX, subsamplingY)\n\tif !layout.Fits(1) {\n\t\treturn ErrFrameRejected\n\t}\n\tminSize := layout.YFullLen + 2*layout.UVFullLen + 31\n"},
		// A frame of more than MaxPixels pixels is refused as soon as its header is read, before any
		// buffer is sized (vpx v0.5.9). The check is in framecap.go, which is not generated.
		{"\tMaxWidth  int\n\tMaxHeight int\n",
			"\tMaxWidth  int\n\tMaxHeight int\n\n\t// MaxPixels refuses a frame of more than this many pixels (width*height) with\n\t// ErrFrameTooLarge. Zero means no cap here; the vp9 package maps its own zero to a default.\n\tMaxPixels int\n"},
		{"\tif opts.MaxWidth < 0 || opts.MaxHeight < 0 {\n",
			"\tif opts.MaxWidth < 0 || opts.MaxHeight < 0 || opts.MaxPixels < 0 {\n"},
		{"\tif d.opts.MaxHeight > 0 && int(hdr.Height) > d.opts.MaxHeight {\n\t\treturn vp9dec.UncompressedHeader{}, 0, ErrFrameRejected\n\t}\n",
			"\tif d.opts.MaxHeight > 0 && int(hdr.Height) > d.opts.MaxHeight {\n\t\treturn vp9dec.UncompressedHeader{}, 0, ErrFrameRejected\n\t}\n\tif err := d.checkFrameCap(int(hdr.Width), int(hdr.Height)); err != nil {\n\t\treturn vp9dec.UncompressedHeader{}, 0, err\n\t}\n"},
		// A reference the caller gives is stored as its visible samples, at its own bit depth (vpx
		// v0.5.27). store is in reference_store.go, which is not generated.
		{"func (f *vp9ReferenceFrame) store(src Image) {\n\tf.storeWithRender(src, src.Width, src.Height)\n}\n\nfunc (f *vp9ReferenceFrame) storeWithRender(src Image, renderWidth, renderHeight int) {\n\tf.storeWithRenderAndBitDepth(src, renderWidth, renderHeight, int(vp9dec.Bits8))\n}\n\n",
			""},
	},
	// The same bound for a VP8 key frame (vpx v0.5.9).
	"internal/vp8/codec/vp8_decoder.go": {
		{"\tMaxWidth  int\n\tMaxHeight int\n",
			"\tMaxWidth  int\n\tMaxHeight int\n\n\t// MaxPixels refuses a key frame of more than this many pixels (width*height) with\n\t// ErrFrameTooLarge. Zero means no cap here; the vp8 package maps its own zero to a default.\n\tMaxPixels int\n"},
		{"\tif min(opts.MaxWidth, opts.MaxHeight) < 0 {\n",
			"\tif min(opts.MaxWidth, opts.MaxHeight, opts.MaxPixels) < 0 {\n"},
		{"\tif d.opts.MaxHeight > 0 && info.Height > d.opts.MaxHeight {\n\t\treturn ErrFrameRejected\n\t}\n",
			"\tif d.opts.MaxHeight > 0 && info.Height > d.opts.MaxHeight {\n\t\treturn ErrFrameRejected\n\t}\n\tif err := d.checkFrameCap(info.Width, info.Height); err != nil {\n\t\treturn err\n\t}\n"},
	},
	// govpx sizes a plane as stride*rows + alignment in int, which wraps for a VP9 frame of more than
	// 2^31-1 bytes where int is 32 bits (a header can name 65535x65535). The length saturates to
	// math.MaxInt and Fits tells the decoder to refuse the frame (vpx v0.5.8).
	"internal/vp9/common/frame_layout.go": {
		{"import (\n\t\"github.com/thesyncim/govpx/internal/vpx/buffers\"\n)\n",
			"import (\n\t\"math\"\n\n\t\"github.com/thesyncim/govpx/internal/vpx/buffers\"\n)\n"},
		{"\t\tYFullLen:     yStride*(alignedHeight+2*border) + extraAlignment,\n\t\tUVFullLen:    uvStride*(uvHeight+2*uvBorderY) + extraAlignment,\n",
			"\t\tYFullLen:     planeFullLen(yStride, alignedHeight+2*border, extraAlignment),\n\t\tUVFullLen:    planeFullLen(uvStride, uvHeight+2*uvBorderY, extraAlignment),\n"},
		{"// NewDecoderFrameLayoutSubsampled returns the padded VP9 decoder frame buffer\n",
			"// planeFullLen is stride*rows + extra, or math.MaxInt where that does not fit an int, a length\n// no slice reaches.\nfunc planeFullLen(stride, rows, extra int) int {\n\tif stride > 0 && rows > (math.MaxInt-extra)/stride {\n\t\treturn math.MaxInt\n\t}\n\treturn stride*rows + extra\n}\n\n// MaxFrameBytes is the largest total frame size Fits accepts. It is the largest int; tests lower it\n// to reach the refusal with a small frame on a 64-bit build.\nvar MaxFrameBytes = math.MaxInt\n\n// Fits reports whether the three planes, at sampleBytes bytes a sample and with the 31 bytes of\n// alignment slack of an external buffer, have a total size within MaxFrameBytes. A layout whose\n// plane length saturated never fits.\nfunc (l FrameLayout) Fits(sampleBytes int) bool {\n\tlimit := (MaxFrameBytes - 31) / sampleBytes\n\treturn l.UVFullLen <= limit/3 && l.YFullLen <= limit-2*l.UVFullLen\n}\n\n// NewDecoderFrameLayoutSubsampled returns the padded VP9 decoder frame buffer\n"},
	},
}

func init() {
	// The VPMADDUBSW horizontal 8-tap kernel (vpx v0.3.0).
	arm64, wide, narrow := pixelMaddPatches()
	Patches["internal/pixel/filter_arm64.go"] = arm64
	Patches["internal/pixel/filter_avx2.go"] = wide
	Patches["internal/pixel/filter_six_simd.go"] = narrow

	Patches["internal/vp8/decoder/reconstruct.go"], Patches["internal/vp8/decoder/wavefront.go"] = vp8IntraPatches()
	Patches["internal/vp8/decoder/modes.go"] = append(Patches["internal/vp8/decoder/modes.go"], vp8InterModePatch())
}

// vp8InterModePatch makes DecodeInterModeGrid read the modes with
// decodeInterModes (internal/vp8/decoder/inter_modes.go), which works out a
// macroblock's candidate vectors only when its mode needs them.
func vp8InterModePatch() Patch {
	const (
		before = "\t\treturn err\n\t}\n"
		after  = "\treturn nil\n}\n\nfunc DecodeInterModeGridWithErrorConcealment("
	)
	return Patch{before +
		"\tfor row := range rows {\n\t\tfor col := range cols {\n\t\t\tindex := row*cols + col\n" +
		"\t\t\tvar above *MacroblockMode\n\t\t\tvar left *MacroblockMode\n\t\t\tvar aboveLeft *MacroblockMode\n" +
		"\t\t\tif row > 0 {\n\t\t\t\tabove = &modes[index-cols]\n\t\t\t}\n" +
		"\t\t\tif col > 0 {\n\t\t\t\tleft = &modes[index-1]\n\t\t\t}\n" +
		"\t\t\tif row > 0 && col > 0 {\n\t\t\t\taboveLeft = &modes[index-cols-1]\n\t\t\t}\n" +
		"\t\t\tif err := decodeInterMacroblockAt(br, row, col, rows, cols, segmentation, modeHeader, probs, above, left, aboveLeft, signBias, &modes[index]); err != nil {\n" +
		"\t\t\t\treturn err\n\t\t\t}\n\t\t}\n\t}\n" + after,
		before + "\tdecodeInterModes(br, rows, cols, segmentation, modeHeader, probs, signBias, modes)\n" + after}
}

// vp8IntraPatches makes the four places that reconstruct an intra macroblock
// of a frame call reconstructIntraAt (internal/vp8/decoder/intra_direct.go),
// which predicts from the frame where the border is in it.
func vp8IntraPatches() (reconstruct, wavefront []Patch) {
	const (
		refs    = "refs := BuildIntraPredictorRefs(img, row, col, &scratch.Refs)\n"
		planes  = ", &(*dequants)[mode.SegmentID], refs, img.Y[yOff:], img.YStride, img.U[uOff:], img.UStride, img.V[vOff:], img.VStride, &scratch.Residual) {\n"
		call    = "if !ReconstructIntraMacroblock(mode, "
		direct  = "if !reconstructIntraAt(img, row, col, mode, "
		offsets = "\t\tyOff := yRow + col*16\n\t\tuOff := uRow + col*8\n\t\tvOff := vRow + col*8\n"
	)
	threaded := func(cond string) Patch {
		return Patch{"\t\t\t\t" + cond + "\t\t\t\t\t" + refs + "\t\t\t\t\t" + call + "tok" + planes,
			"\t\t\t\t" + cond + "\t\t\t\t\t" + direct + "tok, &(*dequants)[mode.SegmentID], scratch) {\n"}
	}
	return []Patch{
		{"\tyRow := row * 16 * img.YStride\n\tuRow := row * 8 * img.UStride\n\tvRow := row * 8 * img.VStride\n\tfor col := range cols {\n\t\tindex := row*cols + col\n",
			"\tfor col := range cols {\n\t\tindex := row*cols + col\n"},
		{"\t\t" + refs + offsets + "\t\t" + call + "&tokens[index]" + planes,
			"\t\t" + direct + "&tokens[index], &(*dequants)[mode.SegmentID], scratch) {\n"},
		{"\t\t\t" + refs + "\t\t\t" + call + "&rowTokens[col]" + planes,
			"\t\t\t" + direct + "&rowTokens[col], &(*dequants)[mode.SegmentID], scratch) {\n"},
	}, []Patch{threaded("if j.keyFrame {\n"), threaded("if mode.RefFrame == common.IntraFrame {\n")}
}

// vp8LFKernelPatches makes the twelve VP8 loop-filter dispatch functions try
// the AVX2 kernels of go-videodsp/kernels first (internal/vp8/dsp/kernels_*.go),
// keeping the code they had as the fallback.
func vp8LFKernelPatches() []Patch {
	const (
		edge  = "(s []byte, stride int, blimit, limit, thresh byte, count int) {\n"
		edges = "(s []byte, stride int, blimit, limit, thresh byte) {\n"
		uv    = "(u []byte, v []byte, stride int, blimit, limit, thresh byte) {\n"
		simp  = "(s []byte, stride int, blimit byte) {\n"
	)
	add := func(fn, sig, kernel, args string) Patch {
		old := "func " + fn + "Dispatch" + sig
		return Patch{old, old + "\tif " + kernel + "(" + args + ") {\n\t\treturn\n\t}\n"}
	}
	return []Patch{
		add("loopFilterHorizontalEdge", edge, "lfKernelInnerH", "s, stride, blimit, limit, thresh, count"),
		add("loopFilterHorizontalEdgesY", edges, "lfKernelInnerEdgesYH", "s, stride, blimit, limit, thresh"),
		add("loopFilterVerticalEdge", edge, "lfKernelInnerV", "s, stride, blimit, limit, thresh, count"),
		add("loopFilterVerticalEdgesY", edges, "lfKernelInnerEdgesYV", "s, stride, blimit, limit, thresh"),
		add("loopFilterHorizontalEdgeUV", uv, "lfKernelInnerUVH", "u, v, stride, blimit, limit, thresh"),
		add("loopFilterVerticalEdgeUV", uv, "lfKernelInnerUVV", "u, v, stride, blimit, limit, thresh"),
		add("mbLoopFilterHorizontalEdge", edge, "lfKernelMBH", "s, stride, blimit, limit, thresh, count"),
		add("mbLoopFilterVerticalEdge", edge, "lfKernelMBV", "s, stride, blimit, limit, thresh, count"),
		add("mbLoopFilterHorizontalEdgeUV", uv, "lfKernelMBUVH", "u, v, stride, blimit, limit, thresh"),
		add("mbLoopFilterVerticalEdgeUV", uv, "lfKernelMBUVV", "u, v, stride, blimit, limit, thresh"),
		add("loopFilterSimpleHorizontalEdge", simp, "lfKernelSimpleH", "s, stride, blimit"),
		add("loopFilterSimpleVerticalEdge", simp, "lfKernelSimpleV", "s, stride, blimit"),
	}
}

// vp8InterMBPatches makes the whole-vector inter macroblock try the one call of
// go-videodsp/kernels for its three planes first. It also drops the function's
// nosplit directive: compiled without optimisation, the frame does not fit in
// the stack a nosplit function may use, and the program does not link.
func vp8InterMBPatches() []Patch {
	return []Patch{
		{"surface the error.\n//\n//go:nosplit\nfunc reconstructWholeMVInterMacroblockFast(",
			"surface the error.\nfunc reconstructWholeMVInterMacroblockFast("},
		{"\t\"github.com/thesyncim/govpx/internal/vp8/dsp\"\n)\n",
			"\t\"github.com/thesyncim/govpx/internal/vp8/dsp\"\n\t\"github.com/go-videodsp/kernels/mc\"\n)\n"},
		{"\tuseBilinear bool\n\tfullPixel   bool\n}\n",
			"\tuseBilinear bool\n\tfullPixel   bool\n\n\t// oneCall is true where mc.VP8SixTapMB predicts the macroblock from planes.\n\toneCall bool\n\tplanes  mc.VP8Planes\n}\n"},
		{"\t\tfullPixel:   cfg.FullPixel,\n\t}\n}\n",
			"\t\tfullPixel:   cfg.FullPixel,\n\n\t\toneCall: mcKernels && !cfg.UseBilinear && ref.UStride == ref.VStride && uOrigin == vOrigin,\n\t\tplanes:  mc.VP8Planes{Y: yPlane, U: uPlane, V: vPlane, YStride: ref.YStride, UVStride: ref.UStride},\n\t}\n}\n"},
		{"\tuOff := state.uOrigin + uvRow2*state.uStride + uvCol2\n\tvOff := state.vOrigin + uvRow2*state.vStride + uvCol2\n\n\t// --- Predict",
			"\n\tif state.oneCall && uStride == vStride {\n\t\tdst := mc.VP8Planes{Y: y, U: u, V: v, YStride: yStride, UVStride: uStride}\n\t\tmc.VP8SixTapMB(&dst, 0, 0, &state.planes,\n\t\t\tstate.yOrigin+yRow*state.yStride+yCol, state.uOrigin+uvRow*state.uStride+uvCol,\n\t\t\tyXOffset, yYOffset, uvXOffset, uvYOffset)\n\t\tif !mode.MBSkipCoeff {\n\t\t\tdequantIDCTAddMacroblock(tokens, dequant, false, y, yStride, u, uStride, v, vStride)\n\t\t}\n\t\treturn true\n\t}\n\tuOff := state.uOrigin + uvRow2*state.uStride + uvCol2\n\tvOff := state.vOrigin + uvRow2*state.vStride + uvCol2\n\n\t// --- Predict"},
	}
}

// vp8MCKernelPatches makes the exported six-tap and bilinear predictors try
// the AVX2 kernels of go-videodsp/kernels first, keeping the code they had as
// the fallback.
func vp8MCKernelPatches() []Patch {
	const sig = "(src []byte, srcStride int, xoffset int, yoffset int, dst []byte, dstStride int) {\n"
	one := func(fn, kernel string, w, h int) Patch {
		old := "func " + fn + sig
		call := fmt.Sprintf("\tif %s(src, srcStride, xoffset, yoffset, dst, dstStride, %d, %d) {\n\t\treturn\n\t}\n", kernel, w, h)
		return Patch{old, old + call}
	}
	pair := func(old, kernel string) Patch {
		call := "\tif " + kernel + "(src0, src0Stride, xoffset, yoffset, dst0, dst0Stride, 8, 8) &&\n\t\t" +
			kernel + "(src1, src1Stride, xoffset, yoffset, dst1, dst1Stride, 8, 8) {\n\t\treturn\n\t}\n"
		return Patch{old, call + old}
	}
	return []Patch{
		one("BilinearPredict4x4", "bilinearKernel", 4, 4),
		one("BilinearPredict8x4", "bilinearKernel", 8, 4),
		one("BilinearPredict8x8", "bilinearKernel", 8, 8),
		one("BilinearPredict16x16", "bilinearKernel", 16, 16),
		one("SixTapPredict4x4", "sixTapKernel", 4, 4),
		one("SixTapPredict8x4", "sixTapKernel", 8, 4),
		one("SixTapPredict8x8", "sixTapKernel", 8, 8),
		one("SixTapPredict16x16", "sixTapKernel", 16, 16),
		pair("\th := tables.BilinearFilters[xoffset]\n\tv := tables.BilinearFilters[yoffset]\n\tif pixel.FilterBilinear2DPair8x8(", "bilinearKernel"),
		pair("\tif xoffset|yoffset == 0 {\n\t\tcopyCentralBlock(src0, src0Stride,", "sixTapKernel"),
	}
}

// convKernelPatches makes the four one-direction convolutions try the AVX2
// kernels of go-videodsp/kernels first (internal/vp9/dsp/conv_kernels_*.go),
// keeping the code they had as the fallback. The 2-D forms go through them.
func convKernelPatches() []Patch {
	const (
		posH = "base := srcOffset - 3 + (x0Q4 >> 4)"
		posV = "base := srcOffset + (y0Q4>>4)*srcStride - 3*srcStride"
	)
	// call is the kernel try, at the depth of the body of the step-16 branch.
	call := func(name, filters, q4 string) string {
		return "\t\tif " + name + "(src, srcStride, dst, dstStride, &" + filters + "[" + q4 + "&15], base, w, h) {\n\t\t\treturn\n\t\t}\n"
	}
	// before puts the try in front of the pixel.Filter line the branch ends with.
	before := func(name, filters, q4, stride string) Patch {
		old := "\t\tpixel.Filter(src[base:], srcStride, dst, dstStride, w, h, " + stride + ", " + filters + "[" + q4 + "&15][:])\n"
		return Patch{old, call(name, filters, q4) + old}
	}
	// avg gives the averaging form, which had no step-16 branch, one.
	avg := func(fn, name, filters, q4, pos string) Patch {
		old := "func " + fn + "(src []byte, srcStride int, dst []byte, dstStride int,\n\t" + filters +
			" *[tables.SubpelShifts][tables.SubpelTaps]int16,\n\t" + q4[:1] + "0Q4, " + q4[:1] + "StepQ4, w, h, srcOffset int,\n) {\n"
		return Patch{old, old + "\tif " + q4[:1] + "StepQ4 == 16 && h > 0 {\n\t\t" + pos + "\n" + call(name, filters, q4) + "\t}\n"}
	}
	return []Patch{
		before("convKernelH", "xFilters", "x0Q4", "1"),
		before("convKernelV", "yFilters", "y0Q4", "srcStride"),
		avg("convolveAvgHoriz", "convKernelAvgH", "xFilters", "x0Q4", posH),
		avg("convolveAvgVert", "convKernelAvgV", "yFilters", "y0Q4", posV),
	}
}

// lfKernelPatches makes the loop filters try the AVX2 kernels of
// go-videodsp/kernels first (internal/vp9/dsp/lf_kernels_*.go), keeping the
// code they had as the fallback: the six dual (sixteen-line) edges and the six
// single (eight-line) edges.
func lfKernelPatches() []Patch {
	two := "blimit0, limit0, thresh0, blimit1, limit1, thresh1"
	one := "blimit, limit, thresh"
	call := func(name, args string) string {
		return "\tif " + name + "(plane, s, pitch, " + args + ") {\n\t\treturn\n\t}\n"
	}
	add := func(name, args, old string) Patch { return Patch{old, call(name, args) + old} }
	return []Patch{
		add("lfKernelH4Dual", two, "\tif pixel.LoopFilter(plane, s, pitch, 1, 8, int(blimit0), int(limit0), int(thresh0), 4) {\n\t\tpixel.LoopFilter(plane, s+8*1,"),
		add("lfKernelV4Dual", two, "\tif pixel.LoopFilter(plane, s, 1, pitch, 8, int(blimit0), int(limit0), int(thresh0), 4) {\n\t\tpixel.LoopFilter(plane, s+8*pitch,"),
		add("lfKernelH8Dual", two, "\tif blimit0 == blimit1 && limit0 == limit1 && thresh0 == thresh1 &&\n\t\tpixel.LoopFilter(plane, s, pitch, 1, 16,"),
		add("lfKernelV8Dual", two, "\tif blimit0 == blimit1 && limit0 == limit1 && thresh0 == thresh1 &&\n\t\tpixel.LoopFilter(plane, s, 1, pitch, 16,"),
		add("lfKernelH16Dual", one, "\tif pixel.LoopFilter(plane, s, pitch, 1, 16, int(blimit), int(limit), int(thresh), 16) {"),
		add("lfKernelV16Dual", one, "\tif pixel.LoopFilter(plane, s, 1, pitch, 16, int(blimit), int(limit), int(thresh), 16) {"),
		add("lfKernelH4", one, "\tif pixel.LoopFilter(plane, s, pitch, 1, 8, int(blimit), int(limit), int(thresh), 4) {"),
		add("lfKernelV4", one, "\tif pixel.LoopFilter(plane, s, 1, pitch, 8, int(blimit), int(limit), int(thresh), 4) {"),
		add("lfKernelH8", one, "\tif pixel.LoopFilter(plane, s, pitch, 1, 8, int(blimit), int(limit), int(thresh), 8) {"),
		add("lfKernelV8", one, "\tif pixel.LoopFilter(plane, s, 1, pitch, 8, int(blimit), int(limit), int(thresh), 8) {"),
		add("lfKernelH16", one, "\tif pixel.LoopFilter(plane, s, pitch, 1, 8, int(blimit), int(limit), int(thresh), 16) {"),
		add("lfKernelV16", one, "\tif pixel.LoopFilter(plane, s, 1, pitch, 8, int(blimit), int(limit), int(thresh), 16) {"),
	}
}

// lfThreshPatches makes the level record of the loop filters the type of the kernels' row entries
// (same three bytes, same field names), so that the level table of the decoder is passed to them as
// it is.
func lfThreshPatches() []Patch {
	return []Patch{
		{"/internal/pixel\"\n)\n", "/internal/pixel\"\n\t\"github.com/go-videodsp/kernels/lf\"\n)\n"},
		{"type LfThresh struct {\n\tMblim  uint8\n\tLim    uint8\n\tHevThr uint8\n}\n", "type LfThresh = lf.VP9Thr\n"},
	}
}

// lfRowPatches makes the two row loops of the 8-bit loop filter try the kernels' row entries first.
func lfRowPatches() []Patch {
	return []Patch{
		{") {\n\tdualMaskCutoff := uint32(0xffff)\n",
			") {\n\tif lfKernelVertRow2(subsamplingFactor, plane, offset, pitch, mask16, mask8, mask4, mask4Int, lfi, lfl) {\n\t\treturn\n\t}\n\tdualMaskCutoff := uint32(0xffff)\n"},
		{") {\n\tfor mask := mask16 | mask8 | mask4 | mask4Int; mask != 0; {\n",
			") {\n\tif lfKernelHorizRow(plane, offset, pitch, mask16, mask8, mask4, mask4Int, lfi, lfl) {\n\t\treturn\n\t}\n\tfor mask := mask16 | mask8 | mask4 | mask4Int; mask != 0; {\n"},
	}
}

// ApplyPatches applies the patches of the source file rel to out.
func ApplyPatches(out []byte, rel string, patches map[string][]Patch) ([]byte, error) {
	s := string(out)
	for _, p := range patches[rel] {
		if n := strings.Count(s, p.Old); n != 1 {
			return nil, fmt.Errorf("%s: a patch's old text occurs %d times, want 1", rel, n)
		}
		s = strings.Replace(s, p.Old, p.New, 1)
	}
	return []byte(s), nil
}

// Write emits every kept file from src into dst.
func Write(src, dst string, res *Result, from, to, header string) error {
	for _, f := range res.Names() {
		b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(f)))
		if err != nil {
			return err
		}
		out, err := Emit(b, f, res.Files[f])
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		out, err = ApplyPatches(out, f, Patches)
		if err != nil {
			return err
		}
		if NormFiles[f] {
			if out, err = UseBoolnorm(out, f); err != nil {
				return err
			}
		}
		target := filepath.Join(dst, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, Rewrite(out, f, from, to, header), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// RootCmd builds the command.
func RootCmd() *cobra.Command {
	var src, dst, from, to, headerFile string
	var roots []string
	cmd := &cobra.Command{
		Use:           "portgovpx --src DIR --root pkg.Name... [--dst DIR --header FILE]",
		Short:         "per-declaration closure of root declarations, and a licence-preserving copy",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := Closure(src, roots, DefaultConfigs())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if dst == "" {
				for _, f := range res.Names() {
					fmt.Fprintln(out, f)
				}
				for _, o := range res.Others {
					fmt.Fprintln(cmd.ErrOrStderr(), "non-Go file beside a kept file:", o)
				}
				return nil
			}
			hb, err := os.ReadFile(headerFile)
			if err != nil {
				return err
			}
			return Write(src, dst, res, from, to, strings.TrimRight(string(hb), "\n")+"\n")
		},
	}
	f := cmd.Flags()
	f.StringVar(&src, "src", "", "source module directory")
	f.StringVar(&dst, "dst", "", "destination directory; empty lists the kept files")
	f.StringSliceVar(&roots, "root", nil, "root declaration importpath.Name (repeatable)")
	f.StringVar(&from, "from", "github.com/thesyncim/govpx/", "import path prefix to replace")
	f.StringVar(&to, "to", "github.com/go-avkit/vpx/", "replacement")
	f.StringVar(&headerFile, "header", "", "derivation header file; {path} is the source path")
	_ = cmd.MarkFlagRequired("src")
	return cmd
}

func run(args []string, out, errw io.Writer) int {
	cmd := RootCmd()
	cmd.SetArgs(args)
	cmd.SetOut(out)
	cmd.SetErr(errw)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(errw, "portgovpx:", err)
		return 1
	}
	return 0
}

func main() { osExit(run(os.Args[1:], os.Stdout, os.Stderr)) }
