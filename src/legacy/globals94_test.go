package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that mark the animation frames and the on and off of objects (of their
// syncs and the bits of their updates for players). The expected values are those of the original
// C code.

func TestMarkFramesOnOff(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Chest")
	// (The indexes of the types, of the objects.)
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Chest").Ind2())}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		o := newObject(t)
		setObjServer(t, o, s)
		o.set16(4, inds[r.IntN(2)])
		// (Of the classes of the players, the immobile and persisted ones, or others.)
		o.set32(8, []uint32{0, 2, 4, 0x400000, 0x20000000, 0x20400004, r.Uint32() &^ 0x20400004}[r.IntN(7)])
		o.set32(16, r.Uint32())
		o.set32(132, r.Uint32())
		// (Of the data of the frames of the animations, at 132, as of the types.)
		o.set32(148, r.Uint32())
		o.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			o.set32(560+4*k, r.Uint32())
		}
		var ret uint32
		if r.IntN(2) == 0 {
			ret = uint32(uintptr(ctest_nox_xxx_servMarkObjAnimFrame_4E4880(o.addr(0), int32(r.IntN(64)))))
		} else {
			ret = uint32(uintptr(ctest_nox_xxx_unitSetOnOff_4E4670(o.addr(0), int32([]int{0, 1, 2, -1}[r.IntN(4)]))))
		}
		// (Of the updates, and the word past them.)
		res = append(res, testMems{o}.ref(ret), o.u32(16), o.u32(132), o.u32(152), o[560:692].clone())
	}
	require.Equal(t, "6eeae2bd58fbef09869509a2e5c45334120ff799", hashResults(res...))
}
