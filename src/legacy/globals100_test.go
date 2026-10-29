package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the updates of trap doors (of their statuses, ons, and frames of
// opens and closes). The expected values are those of the original C code.

func TestUpdateTrapDoor(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "Wolf", "Chest")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Chest").Ind2())}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Of words below the binary, of no Go memory: the update returns them as pointers, of the
		// stacks of the GC.)
		const low = 0x07FFFFFF
		resetTestServer(s)
		s.SetFrame(r.Uint32() & low)
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		snd.evs = snd.evs[:0]
		// A door (of a type and server, of the classes of the marks), of its flags at 16 (on, of
		// 0x1000000), statuses at 20, and its data at 700 (of the frame at 16).
		o := newObject(t)
		setObjServer(t, o, s)
		o.set16(4, inds[r.IntN(2)])
		o.set32(8, []uint32{0, 0x400000, 0x20000000, 4, 2, r.Uint32()}[r.IntN(6)])
		o.set32(16, []uint32{0, 0x1000000, 0x1000040, r.Uint32() & low}[r.IntN(4)])
		o.set32(20, []uint32{0, 1, 2, 4, 6, 8, 0x102, r.Uint32() & low}[r.IntN(8)])
		o.set32(148, r.Uint32())
		o.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			o.set32(560+4*k, r.Uint32())
		}
		data := newCmem(t, 28)
		data.set32(16, []uint32{0, s.Frame(), s.Frame() + 1, s.Frame() - 1, r.Uint32() & low}[r.IntN(5)])
		data.set32(24, r.Uint32())
		o.setPtr(700, data)
		ret := uint32(uintptr(ctest_nox_xxx_updateTrapDoor_53DE80(o.ptr(0))))
		res = append(res, ret, o[16:24].clone(), o.u32(152), o[560:692].clone(), data.clone(), snd.take(testMems{o}))
	}
	require.Equal(t, "61bd44c4339a40404c2dbbcd6eb77287899cd131", hashResults(res...))
}
