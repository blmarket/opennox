package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set objects off (of their sounds and marks), and push the flees of
// monsters from objects. The expected values are those of the original C code.

func TestSetOffFlees(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "Wolf", "Chest")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Chest").Ind2())}
	// Actions (of the flees at 24, the idle one, the dead one at 31, and conditions).
	acts := []uint32{0, 1, 7, 24, 24, 25, 31, 40, 55}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Words below 16 MB, of no addresses of blocks: the stacks are hashed of their refs.)
		low := func() uint32 { return r.Uint32() & 0xFFFFFF }
		resetTestServer(s)
		s.SetFrame(low())
		snd.evs = snd.evs[:0]
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		obj.set16(4, inds[r.IntN(2)])
		obj.set32(16, []uint32{0, 0x1000000, 0x1008000, 0x8000, r.Uint32()}[r.IntN(5)])
		obj.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			obj.set32(560+4*k, r.Uint32())
		}
		// The stack of actions (of 24 items of 24 bytes at 552, its index at 544), not started.
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				ud.set32(552+24*i+4*k, low())
			}
			ud.set32(552+24*i+20, 0)
		}
		ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23}[r.IntN(9)]))
		// An object to flee from (of its position at 56), and the time.
		from := newObject(t)
		// (Of high bytes below the binary, of no addresses of blocks.)
		from.set32(56, low()|uint32(1+r.IntN(7))<<24)
		from.set32(60, low()|uint32(1+r.IntN(7))<<24)
		a2 := newCmem(t, 8)
		a2.setPtr(0, from)
		a2.set32(4, []uint32{0, 1, 30, low()}[r.IntN(4)])
		mems := testMems{ud, obj, from}
		var ret any
		if r.IntN(2) == 0 {
			// (Of the classes of the sounds at 0x4000, and the marks at 0x10042000: of the Go code
			// of the statuses, with the server of the object.)
			obj.set32(8, []uint32{0, 2, 0x4000, 0x4002, 0x2000, 0x40000, 0x10000000, 0x400004, r.Uint32()}[r.IntN(9)])
			ret = ctest_nox_xxx_objectSetOff_4E7600((*nox_object_t)(obj.ptr(0)))
		} else {
			obj.set32(8, []uint32{2, 2, 2, 0, 1, 4, 2 | 0x400}[r.IntN(7)])
			p := obj.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ctest_nox_server_scriptFleeFrom_515F70((*nox_object_t)(p), (*fleeArgs98)(a2.ptr(0)))
		}
		var words []any
		for off := 0; off < 1450; off += 4 {
			words = append(words, mems.ref(ud.u32(off)))
		}
		res = append(res, ret, words, obj.u32(16), obj.u32(152), obj[560:692].clone(), snd.take(mems))
	}
	require.Equal(t, "c61ec7df40462c6805e510d6898ef7e00c1ad0fa", hashResults(res...))
}
