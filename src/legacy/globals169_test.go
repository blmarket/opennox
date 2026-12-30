package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the ranks of the scores, the unlinks of the effects, and the lists
// of the objects of collides or updates. The expected values are those of the original C code.

func TestRanksUnlinksCollides(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Spike", "PeriodicSpike", "Rock")
	types := []uint16{uint16(s.Types.IndByID("Spike")), uint16(s.Types.IndByID("PeriodicSpike")), uint16(s.Types.IndByID("Rock"))}
	// The flag of the paths of the AI (of their objects indexed), not exported.
	calc := reflect.ValueOf(&s.AI.Paths).Elem().FieldByName("calculated")
	calcPtr := (*bool)(unsafe.Pointer(calc.UnsafeAddr()))
	t.Cleanup(func() { *calcPtr = false })
	fist, undead := uint32(uintptr(ctestfn_nox_xxx_collideFist_4EADF0())), uint32(uintptr(ctestfn_nox_xxx_collideUndeadKiller_4EBD40()))
	// The table of the scores (of 56 bytes, of their scores at 0) at 1087252, of its count at
	// 1090116 (of 51 at most, for it is after them).
	scores := cmemmap(0x5D4594, 1087252, 56*51).restored(t)
	count := cmemmap(0x5D4594, 1090116, 1).restored(t)
	head := cmemmap(0x5D4594, 1203872, 4).restored(t)
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		var ret any
		switch r.IntN(3) {
		case 0:
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x400, r.Uint32()}[r.IntN(3)]))
			a1 := []uint32{0, 1, 100, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)]
			n := []int{0, 0, 1, 2, 5, 51, r.IntN(52)}[r.IntN(7)]
			count[0] = uint8(n)
			for i := 0; i < n; i++ {
				scores.set32(56*i, []uint32{0, a1 - 1, a1, a1 + 1, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
			}
			ret = ctest_sub_46FF70(int32(a1))
		case 1:
			// The effect (of its owner at 60 (of its head at 456), of its neighbours of the lists
			// at 64 and 68, and 72 and 76), or none.
			fx, owner := newCmem(t, 80), newCmem(t, 460)
			owner.set32(456, r.Uint32()&0xFFFF)
			fx.setPtr(60, owner)
			mems := testMems{fx, owner}
			for i := 0; i < 4; i++ {
				if r.IntN(3) != 0 {
					o := newCmem(t, 80)
					for k := 60; k < 80; k += 4 {
						o.set32(k, r.Uint32()&0xFFFF)
					}
					fx.setPtr(64+4*i, o)
					mems = append(mems, o)
				}
			}
			head.set32(0, r.Uint32()&0xFFFF)
			var p unsafe.Pointer
			if r.IntN(8) != 0 {
				p = fx.ptr(0)
			}
			ctest_sub_495B50((*effectNode169)(p))
			ret = []any{mems.words(), mems.ref(head.u32(0))}
		default:
			*calcPtr = true
			// The object (of its functions of the updates at 744 and of the collides at 696, its
			// flags at 16, its class at 8, its type, and its flags of the list at 464), and the list
			// (of its first and last).
			obj, prev := newObject(t), newObject(t)
			update := []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)]
			obj.set32(744, update)
			// (Of the collides of the fists and the undead killers of updates only: of no results
			// of their addresses.)
			collide := []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)]
			if update != 0 && r.IntN(2) == 0 {
				collide = []uint32{fist, undead}[r.IntN(2)]
			}
			obj.set32(696, collide)
			obj.set32(16, []uint32{0, 4, 8, 0xC, 0x40, 0x44, r.Uint32() & 0xFF}[r.IntN(7)])
			obj.set32(8, []uint32{0, 0x400000, 0x80, 0x2000, 0x4000, 0x8000, 0x8, 0x2008, r.Uint32()}[r.IntN(9)])
			obj.set16(4, types[r.IntN(len(types))])
			obj[464] = uint8(r.IntN(4))
			obj.set32(460, r.Uint32()&0xFFFF)
			mems := testMems{obj, prev}
			first.set32(0, 0)
			last.set32(0, 0)
			if r.IntN(2) == 0 {
				prev.set32(460, 0)
				first.setPtr(0, prev)
				last.setPtr(0, prev)
			}
			v := ctest_nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(obj.ptr(0)))
			ret = []any{v, obj[464], mems.ref(obj.u32(460)), mems.ref(prev.u32(460)), mems.ref(first.u32(0)), mems.ref(last.u32(0)), *calcPtr}
		}
		res = append(res, ret)
	}
	require.Equal(t, "23cb188de06ccf79586ef7cb445d2c958eabd598", hashResults(res...))
}
