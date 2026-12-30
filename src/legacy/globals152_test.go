package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the roams, the follows and the fights of the monsters. The expected
// values are those of the original C code.

func TestRoamsFollowsFights(t *testing.T) {
	s := newTestServer(t)
	frame := cmemmap(0x5D4594, 2487684, 4).restored(t)
	// Actions (of the idle one, conditions at 40 to 71, the dying and dead ones at 30 and 31).
	acts := []uint32{0, 1, 5, 7, 10, 25, 29, 30, 31, 39, 40, 55, 71, 72}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		frame.set32(0, r.Uint32())
		// A monster (of the class 2), or not; of flags at 16 (of the bit 0x8000 of the hunts), of
		// the stack of its actions (as of TestMonsterActionsPushPop), and the place at 1332.
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		obj.set32(8, []uint32{2, 2, 2, 0, 4, r.Uint32() &^ 2}[r.IntN(6)])
		obj.set32(16, []uint32{0, 0x8000, r.Uint32()}[r.IntN(3)])
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				// (Of small random words: of no addresses of the objects.)
				ud.set32(552+24*i+4*k, r.Uint32()&0xFFFF)
			}
			ud.set32(552+24*i+20, 0)
		}
		ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23}[r.IntN(9)]))
		ud.set32(1216, r.Uint32()&0xFFFF)
		ud[1332] = uint8(r.Uint32())
		// The other object (of its position at 56), the monster, or none.
		other := newObject(t)
		other.set32(56, r.Uint32()&0xFFFF)
		other.set32(60, r.Uint32()&0xFFFF)
		mems := testMems{other, obj}
		var a2 unsafe.Pointer
		switch r.IntN(6) {
		case 0:
		case 1:
			a2 = obj.ptr(0)
		default:
			a2 = other.ptr(0)
		}
		switch r.IntN(3) {
		case 0:
			ctest_nox_xxx_scriptMonsterRoam_512930((*nox_object_t)(obj.ptr(0)))
		case 1:
			a1 := obj.ptr(0)
			if r.IntN(8) == 0 {
				a1 = nil
			}
			ctest_nox_xxx_unitSetFollow_5158C0((*nox_object_t)(a1), (*nox_object_t)(a2))
		default:
			// (The C code reads the data of the monster before its check: of none, it crashes.)
			ctest_nox_xxx_mobSetFightTarg_515D30((*nox_object_t)(obj.ptr(0)), (*nox_object_t)(a2))
		}
		var words []uint32
		for i := 0; i < 24; i++ {
			for k := 0; k < 6; k++ {
				words = append(words, mems.ref(ud.u32(552+24*i+4*k)))
			}
		}
		res = append(res, obj[120:136].clone(), ud[544], words, mems.ref(ud.u32(1216)), frame.u32(0))
	}
	require.Equal(t, "32b8f7432ee7bdc82399c65c98fcbc4a1a78fe68", hashResults(res...))
}
