package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of frames, counts of walls, values of the generator of maps, and
// timers of objects. The expected values are those of the original C code.

func TestFramesWalls(t *testing.T) {
	s := newTestServer(t)
	vals := cmemmap(0x5D4594, 2487252, 8).restored(t)
	frame := cmemmap(0x5D4594, 2487684, 36).restored(t)
	gen := cmemmap(0x973F18, 35952, 4).restored(t)
	// A table (of 4) at 254952: not loaded for the tests.
	table := cmemmap(0x587000, 254952, 16).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{0, 1, 30, 60}[r.IntN(4)]))
		for _, m := range []cmem{vals, frame, gen, table} {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		vals.set32(0, uint32(r.IntN(300)-20))
		vals.set32(4, uint32(r.IntN(300)-20))
		var ret any
		switch r.IntN(6) {
		case 0:
			o := newObject(t)
			o.set32(8, []uint32{0, 0x80, r.Uint32()}[r.IntN(3)])
			o.set32(136, r.Uint32())
			o.set32(508, r.Uint32())
			ctest_sub_52CE60(o.addr(0))
			ret = []uint32{o.u32(136), o.u32(508)}
		case 1:
			ret = ctest_nox_xxx_frameCounterSetCopyToNextFrame_5281D0()
		case 2:
			ret = ctest_nox_xxx_frameCounterSetCopy_5281E0()
		case 3:
			w := newCmem(t, 8)
			for i := range w {
				w[i] = uint8(r.Uint32())
			}
			ret = ctest_nox_xxx_mapCountWallsMB_51DEA0((*server.Wall)(intPtr(w.addr(0))))
		case 4:
			ret = ctest_sub_526D50(int32([]int{-1, 0, 1, 14, 15, int(r.Uint32())}[r.IntN(6)]))
		default:
			ret = ctest_sub_5239B0(int32(r.IntN(8)))
		}
		res = append(res, ret, vals.clone(), frame.clone(), gen.clone())
	}
	require.Equal(t, "36fe91c799185cb6cdb4ecf1f96773059c41e705", hashResults(res...))
}
