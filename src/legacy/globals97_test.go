package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the actions of monsters (their pops of attacks, chases, waits,
// retreats and looks), by the pushes and pops of the Go code of the server. The expected values
// are those of the original C code.

func TestMonsterActionsAttacksWaits(t *testing.T) {
	s := newTestServer(t)
	// Actions (of the attacks at 16 to 20 and 25 to 28, the idle one, conditions at 40 to 71, the
	// dying and dead ones at 30 and 31).
	acts := []uint32{0, 1, 3, 7, 16, 17, 18, 19, 20, 21, 24, 25, 26, 27, 28, 29, 30, 31, 40, 55, 72}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Words below 16 MB, of no addresses of blocks: the stacks are hashed of their refs.)
		low := func() uint32 { return r.Uint32() & 0xFFFFFF }
		resetTestServer(s)
		s.SetFrame(low())
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		for i, n := 0, r.IntN(64); i < n; i++ {
			s.Rand.Logic.IntClamp(0, 1)
		}
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		obj.set32(8, []uint32{2, 2, 2, 0, 4, 2 | 0x400}[r.IntN(6)])
		obj.set32(16, []uint32{0, 0x8000, r.Uint32()}[r.IntN(3)])
		obj.set32(56, low())
		obj.set32(60, low())
		// The stack of actions (of 24 items of 24 bytes at 552, its index at 544).
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				ud.set32(552+24*i+4*k, low())
			}
			// (Not started, at 20: the Go code of the pops and pushes calls the ends and cancels of
			// the started ones, of the other code of the actions.)
			ud.set32(552+24*i+20, 0)
		}
		ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23}[r.IntN(9)]))
		ud.set32(528, acts[r.IntN(len(acts))])
		// (Of the retreats: their flag at 388 (of the bytes around it), frame at 404, and the
		// position at 396.)
		ud.set32(384, low())
		ud.set32(388, []uint32{0, 1, 0x01000000, 0x80000000, low()}[r.IntN(5)])
		ud.set32(404, s.Frame()-uint32([]int{0, 1, 29, 30, 89, 90, 180, 1000}[r.IntN(8)]))
		ud.set32(396, low())
		ud.set32(400, low())
		// Another object (of its position at 56), or the monster, or none.
		a2 := newObject(t)
		a2.set32(56, low())
		a2.set32(60, low())
		mems := testMems{ud, obj, a2}
		var ret any
		switch r.IntN(4) {
		case 0:
			// (Of monsters only: the Go code of the pops panics on other objects, of none in the
			// game.)
			obj.set32(8, obj.u32(8)|2)
			ctest_nox_xxx_monsterPopAttackActions_5471B0(obj.addr(0))
		case 1:
			ret = mems.ref(uint32(uintptr(ctest_sub_531C10((*nox_object_t)(intPtr(obj.addr(0))), a2.addr(0)))))
		case 2:
			ret = ctest_sub_545DA0(obj.addr(0))
		default:
			p := obj.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ctest_sub_516090((*nox_object_t)(p), []uint32{0, 1, 30, low()}[r.IntN(4)])
		}
		// (The stack, of the refs of its objects, and the fields of the monster.)
		var words []any
		for off := 0; off < 1450; off += 4 {
			words = append(words, mems.ref(ud.u32(off)))
		}
		res = append(res, ret, words, obj[8:20].clone())
	}
	require.Equal(t, "6e60f4ce58f168fcb9a6aa3609d1f606d4bf06c7", hashResults(res...))
}
