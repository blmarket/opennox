package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the averages of the ticks of the frames. The expected values are
// those of the original C code.

func TestFrameTicksAverage(t *testing.T) {
	// The table of the ticks of the frames (of 60 of 8 bytes) at 815220, the count of the frames
	// (at 815748), and the average (of 8 bytes) at 91880 of 0x587000.
	table := cmemmap(0x5D4594, 815220, 480).restored(t)
	frames := cvar(ctestvar_dword_5d4594_815748()).restored(t)
	avg := cmemmap(0x587000, 91880, 8).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// The ticks: small, of the 32 bits (of their carries to the high words), or of the 64 bits
		// (of the sums over them).
		mode := r.IntN(4)
		for i := 0; i < 60; i++ {
			var v uint64
			switch mode {
			case 0:
				v = uint64(r.IntN(100))
			case 1:
				v = uint64(r.Uint32())
			case 2:
				v = []uint64{0, 1, 0xFFFFFFFF, 0x100000000, 0xFFFFFFFFFFFFFFFF, 0x8000000000000000}[r.IntN(6)]
			default:
				v = r.Uint64()
			}
			table.set32(8*i, uint32(v))
			table.set32(8*i+4, uint32(v>>32))
		}
		// (Of the counts of the sign too: of the minimum of 10 and the maximum of 60, signed.)
		frames.set32(0, []uint32{0, 1, 9, 10, 11, 12, 30, 59, 60, 61, 1000, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, 0xFFFFFFF6, uint32(r.IntN(70)), r.Uint32()}[r.IntN(17)])
		avg.set32(0, r.Uint32())
		avg.set32(4, r.Uint32())
		ctest_sub_43CEB0()
		res = append(res, frames.u32(0), avg.clone(), table.clone())
	}
	require.Equal(t, "c256af9c03ef6c08d817691863b5cf48444ccce5", hashResults(res...))
}
