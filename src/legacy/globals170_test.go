package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the pickups of the usables, the traps, and the books of the spells
// and the abilities. The expected values are those of the original C code.

func TestPickupsUseTrapBooks(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	var (
		calls  []any
		objs   testMems
		picked bool
	)
	ref := func(obj *server.Object) any {
		if obj == nil {
			return "nil"
		}
		return objs.ref(uint32(uintptr(unsafe.Pointer(obj))))
	}
	// (The default pickups, of the hooks: of their results.)
	oldDef := Nox_xxx_pickupDefault_4F31E0
	Nox_xxx_pickupDefault_4F31E0 = func(who, it *server.Object, a3, a4 int) bool {
		calls = append(calls, "def", ref(who), ref(it), a3, a4)
		return picked
	}
	t.Cleanup(func() { Nox_xxx_pickupDefault_4F31E0 = oldDef })
	// (The function of the uses at 732: of the potions, of their hooks.)
	use := Get_nox_xxx_usePotion_53EF70()
	oldUse := Nox_xxx_usePotion_53EF70
	Nox_xxx_usePotion_53EF70 = func(obj, it *server.Object) bool {
		calls = append(calls, "use", ref(obj), ref(it))
		return true
	}
	t.Cleanup(func() { Nox_xxx_usePotion_53EF70 = oldUse })
	oldTrace := s.Audio.Trace
	s.Audio.Trace = func(id sound.ID, obj *server.Object, pos *types.Pointf, kind int, code uint32) {
		calls = append(calls, "aud", int(id), ref(obj), pos == nil, kind, code)
	}
	t.Cleanup(func() { s.Audio.Trace = oldTrace })
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		calls = nil
		picked = r.IntN(3) != 0
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x800, 0x1000, 0x1800, r.Uint32()}[r.IntN(5)]))
		// The picker (of its class at 8: of a player, of its data at 748 (of its player at 276), of
		// its code at 36), and the item (of its flags at 12 and 16, its function of uses at 732, and
		// its owner at 508).
		a1, a2, o := newObject(t), newObject(t), newObject(t)
		objs = testMems{a1, a2, o}
		a1.set32(8, []uint32{0, 1, 2, 4, 4, 0x404, r.Uint32()}[r.IntN(7)])
		a1.set32(36, r.Uint32())
		player := a1.u32(8)&4 != 0
		if player {
			s.Players.ResetAll()
			ud := newCmem(t, 280)
			ud.setPtr(276, cmemAt(s.Players.NewRaw(100+r.IntN(3)).C(), 4800))
			a1.setPtr(748, ud)
			// (Of the checks of the players: of no uses.)
			if r.IntN(3) == 0 {
				s.Players.SetXxx((*server.Object)(a1.ptr(0)), 1)
			}
		}
		a2[12] = []uint8{0, 1, 1, uint8(r.Uint32())}[r.IntN(4)]
		a2[16] = []uint8{0, 0x20, uint8(r.Uint32())}[r.IntN(3)]
		(*server.Object)(a2.ptr(0)).Use = []*server.UseFunc{nil, use, use}[r.IntN(3)]
		a3 := int32([]uint32{0, 1, r.Uint32()}[r.IntN(3)])
		a1p, a2p := a1.addr(0), a2.addr(0)
		var ret int32
		fn := r.IntN(4)
		switch fn {
		case 0:
			if r.IntN(8) == 0 {
				a1p = 0
			}
			ret = ctest_nox_xxx_pickupUse_4F34D0(a1p, a2p, a3)
		case 1:
			// (Of the item owned by the picker (by an other), or not, of the picker itself, or of no
			// item.)
			switch r.IntN(6) {
			case 0:
			case 1:
				a2.setPtr(508, a1)
			case 2:
				a2.setPtr(508, o)
				o.setPtr(508, a1)
			case 3:
				a2.setPtr(508, o)
			case 4:
				a2p = a1p
			default:
				a2p = 0
			}
			ret = ctest_nox_xxx_pickupTrap_4F3510(a1p, (*nox_object_t)(intPtr(a2p)), a3)
		case 2:
			ret = ctest_nox_xxx_pickupSpellbook_4F3C60(a1p, a2p, a3)
		default:
			ret = ctest_nox_xxx_pickupAbilitybook_4F3CE0(a1p, a2p, a3)
		}
		if player {
			s.Players.SetXxx((*server.Object)(a1.ptr(0)), 0)
		}
		res = append(res, fn, ret, calls)
	}
	require.Equal(t, "9ea853c7dffd95810cf925d2cd40a3b821d5ff82", hashResults(res...))
}
