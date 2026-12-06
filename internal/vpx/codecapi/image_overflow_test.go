package codecapi

import (
	"math"
	"testing"

	"github.com/go-avkit/vpx/internal/vpx/buffers"
)

// A stride whose product with the row count wraps must make PlaneLen saturate, so that a short
// buffer is refused instead of passing len(buf) >= PlaneLen.
func TestPlaneLenSaturatesOnOverflow(t *testing.T) {
	if got := buffers.PlaneLen(16, 4, 10); got != 58 {
		t.Fatalf("PlaneLen(16,4,10) = %d, want 58", got)
	}
	// (rows-1)*stride is exactly 2^bits and wraps to zero.
	stride := math.MaxInt/8 + 1
	if got := buffers.PlaneLen(stride, 9, 8); got != math.MaxInt {
		t.Errorf("PlaneLen(%d, 9, 8) = %d, want MaxInt", stride, got)
	}
	if got := buffers.PlaneLen(math.MaxInt, 3, 8); got != math.MaxInt {
		t.Errorf("PlaneLen(MaxInt, 3, 8) = %d, want MaxInt", got)
	}
}

func TestValidForEncodeRefusesWrappingStride(t *testing.T) {
	// Every plane's stride must wrap on its own, or another plane's check refuses the image and the
	// test passes without the fix. Luma: 8 rows after the first -> 2^k wraps to 0. Chroma (5 rows,
	// 4 after the first): 4*(MaxInt/4+1) = 2^(bits-1) wraps negative.
	stride := math.MaxInt/8 + 1
	cstride := math.MaxInt/4 + 1
	img := Image{
		Width: 8, Height: 9,
		Y: make([]byte, 64), U: make([]byte, 64), V: make([]byte, 64),
		YStride: stride, UStride: cstride, VStride: cstride,
	}
	if img.ValidForEncode(8, 9) {
		t.Error("ValidForEncode accepted a 64-byte plane for a wrapping stride")
	}
	img.BitDepth = 10
	img.Y16, img.U16, img.V16 = make([]uint16, 64), make([]uint16, 64), make([]uint16, 64)
	if img.ValidForEncode(8, 9) {
		t.Error("ValidForEncode accepted a 64-sample 16-bit plane for a wrapping stride")
	}
}
