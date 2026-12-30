package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the draws of the options of the servers, the bounces of the
// drawables, and the entries of the trades of the types. The expected values are those of the
// original C code.

func TestOptionsBouncesTrades(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	grid := cmemmap(0x5D4594, 1098636, 140*60).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		var ret any
		switch r.IntN(3) {
		case 0:
			testMouse = image.Pt(r.IntN(2000)-100, r.IntN(2000)-100)
			ret = ctest_sub_4AD570()
		case 1:
			// The drawable (of its height at 104, and its speed at 296).
			d := newCmem(t, ctestDrawableSize)
			d.set16(104, uint16([]int{0, 1, 2, 0x7FFF, 0x8000, 0xFFFF, 0xFFF0, r.IntN(0x10000)}[r.IntN(8)]))
			d[296] = []uint8{0, 1, 2, 3, 10, 0x7F, 0x80, 0xFC, 0xFD, 0xFE, 0xFF, uint8(r.Uint32())}[r.IntN(12)]
			ret = []any{ctest_sub_4B69F0((*client.Drawable)(intPtr(d.addr(0)))), d.u16(104), d[296]}
		default:
			// The entries of the trade (of their sprites at 0, of their types at 108 and flags at
			// 112, and their counts at 4), some free, or none.
			for i := range grid {
				grid[i] = 0
			}
			full := r.IntN(4) == 0
			for k := 0; k < 60; k++ {
				used := full || r.IntN(8) != 0
				if used {
					grid.set32(140*k+4, uint32(1+r.IntN(3)))
				}
				// (Of a sprite for the used ones: the C code reads it.)
				if used || r.IntN(3) == 0 {
					d := newCmem(t, ctestDrawableSize)
					d.set32(108, uint32(r.IntN(4)))
					d.set32(112, []uint32{0, 0x4000000, r.Uint32() & 0xFFFF}[r.IntN(3)])
					grid.setPtr(140*k, d)
				}
			}
			// (Of the entry as its offset, or none.)
			ret = "none"
			// (Of the types of the sprites, or not, or of one entry only.)
			a1 := int32([]int{0, 1, 2, 3, 7, 5, 5}[r.IntN(7)])
			if a1 == 5 {
				k := r.IntN(60)
				d := newCmem(t, ctestDrawableSize)
				d.set32(108, 5)
				grid.setPtr(140*k, d)
				grid.set32(140*k+4, 1)
			}
			if p := ctest_sub_4793C0(a1); p != nil {
				ret = uint32(uintptr(p)) - uint32(grid.addr(0))
			}
		}
		res = append(res, ret)
	}
	require.Equal(t, "d613b08276db13bbf3a3b0f2e441f8f6883ecada", hashResults(res...))
}
