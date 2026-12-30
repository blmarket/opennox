package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the powers of the spells, the weapons allowed, and the secondary
// weapons of the players. The expected values are those of the original C code.

func TestPowersWeaponsSecondaries(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	setGameFlags(t, noxflags.GameHost)
	weapons := []string{"Bow", "Longsword", "Sword", "Quiver", "StaffWooden", "LesserFireballWand", "DemonsBreathWand", "OblivionWierdling", "OblivionOrb"}
	setTestTypes(t, s, append([]string{"ImaginaryCaster", "Rock"}, weapons...)...)
	s.Nox_xxx_equipWeapon_4157C0()
	var types []uint16
	for _, n := range append([]string{"ImaginaryCaster", "Rock"}, weapons...) {
		types = append(types, uint16(s.Types.IndByID(n)))
	}
	caster := cmemmap(0x5D4594, 1569720, 4).restored(t)
	allow := cvar(ctestvar_nox_cheat_allowall()).restored(t)
	var calls []any
	canUse := false
	old := Nox_xxx_playerClassCanUseItem_57B3D0
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(item *server.Object, cl player.Class) bool {
		calls = append(calls, "canUse", uintptr(unsafe.Pointer(item)) != 0, int(cl))
		return canUse
	}
	t.Cleanup(func() { Nox_xxx_playerClassCanUseItem_57B3D0 = old })
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		calls = nil
		var ret any
		switch r.IntN(3) {
		case 0:
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0, 0x10, 0x20, 0x40, 0x100, 0x400, 0x1000, 0x2000, r.Uint32()}[r.IntN(10)]))
			caster.set32(0, []uint32{0, 0, uint32(types[0]), uint32(types[1]), r.Uint32() & 0xFFFF}[r.IntN(5)])
			// The object (of its type, its class at 8, and its data: of its player at 276 (of the
			// powers of the spells at 3696), or of its power at 2040). (The C code reads the type of
			// the object before its check: of none, it crashes.)
			obj, ud, pl := newObject(t), newCmem(t, 2200), newCmem(t, 4800)
			obj.set16(4, types[r.IntN(3)])
			obj.set32(8, []uint32{4, 4, 2, 2, 0, 1, 6, r.Uint32()}[r.IntN(8)])
			obj.setPtr(748, ud)
			ud.setPtr(276, pl)
			ud.set32(2040, r.Uint32())
			for i := 0; i < 137; i++ {
				pl.set32(3696+4*i, r.Uint32())
			}
			ret = []any{ctest_nox_xxx_spellGetPower_4FE7B0(int32(r.IntN(137)), (*nox_object_t)(obj.ptr(0))), caster.u32(0)}
		case 1:
			// The weapons (of the types allowed, or not).
			for _, typ := range types {
				s.Types.ByInd(int(typ)).SetAllowed(r.IntN(3) != 0)
			}
			buf := newCmem(t, 8)
			for i := range buf {
				buf[i] = 0xEE
			}
			ret = []any{ctest_sub_4536B0(buf.ptr(0)), buf.clone()}
		default:
			allow.set32(0, uint32(r.IntN(2)))
			canUse = r.IntN(3) != 0
			// The unit (of its class at 8, and its data: of its secondary weapon at 108, and its
			// player at 276, of its class at 2251, its index at 2064 and its strength at 2239), or
			// none, and the item (of its class at 8), or none.
			unit, ud, pl := newObject(t), newCmem(t, 300), newCmem(t, 4800)
			unit.set32(8, []uint32{4, 4, 2, 0}[r.IntN(4)])
			unit.setPtr(748, ud)
			ud.setPtr(276, pl)
			ud.set32(108, r.Uint32()&0xFFFF)
			pl.set8(2251, uint8(r.IntN(4)))
			pl.set8(2064, uint8([]int{0, 1, 31}[r.IntN(3)]))
			pl.set32(2239, uint32(r.IntN(100)))
			item := newObject(t)
			item.set16(4, types[2+r.IntN(len(types)-2)])
			item.set32(8, []uint32{0, 0x1000000, 0x2000000}[r.IntN(3)])
			var a1, a2 int32
			if r.IntN(6) != 0 {
				a1 = unit.addr(0)
			}
			if r.IntN(4) != 0 {
				a2 = item.addr(0)
			}
			ctest_sub_53AB90(a1, a2)
			ret = testMems{item}.ref(ud.u32(108))
		}
		res = append(res, ret, calls, net.sent())
	}
	require.Equal(t, "00ff35bed097b1ee42bc3bb41fdfbeba251a018c", hashResults(res...))
}
