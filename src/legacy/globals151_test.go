package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the pops of the actions of the monsters, the hostile mimics of the
// players, and the checks of the modifiers of the items. The expected values are those of the
// original C code.

func TestPopsMimicsModifiers(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Longsword", "Bow", "SteelShield", "LeatherArmor")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	types := []uint16{0, uint16(s.Types.IndByID("Longsword")), uint16(s.Types.IndByID("Bow")),
		uint16(s.Types.IndByID("SteelShield")), uint16(s.Types.IndByID("LeatherArmor"))}
	// The table of the modifiers (of 24 bytes, of their pointers at 4, their ends at 8 of the next,
	// and their flags at 16 and 20): not loaded for the tests.
	mods := cmemmap(0x587000, 210992, 24*6).restored(t)
	acts := []uint32{0, 1, 5, 7, 10, 25, 29, 30, 31, 39, 40, 55, 71, 72}
	flags := func(r interface{ Uint32() uint32 }) uint32 {
		return []uint32{0, 0x200, 0x4, 0x8000, 0x2000000, 0x2000204, 0xFFFFFFFF, r.Uint32()}[r.Uint32()%8]
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		setGameFlags(t, noxflags.GameFlag([]uint32{0, uint32(noxflags.GameModeQuest), r.Uint32()}[r.IntN(3)]))
		var ret any
		switch r.IntN(3) {
		case 0:
			// A monster (of the stack of its actions, as of TestMonsterActionsPushPop).
			obj, ud := newTestMonster(t)
			setObjServer(t, obj, s)
			obj.set32(8, 2)
			obj.set32(16, []uint32{0, 0x8000, r.Uint32()}[r.IntN(3)])
			for i := 0; i < 24; i++ {
				ud.set32(552+24*i, acts[r.IntN(len(acts))])
				for k := 1; k < 5; k++ {
					ud.set32(552+24*i+4*k, r.Uint32())
				}
				ud.set32(552+24*i+20, 0)
			}
			ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23}[r.IntN(9)]))
			ret = []any{ctest_nox_ai_action_pop_532100((*nox_object_t)(intPtr(obj.addr(0)))), obj[120:136].clone(), ud[:1450].clone()}
		case 1:
			// The players (of their units at 2056, or none), and the objects of the server (of their
			// classes at 8, teams at 52, and the bits of the players at 140 and 144).
			s.Players.ResetAll()
			var pls testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				pls = append(pls, cmemAt(s.Players.NewRaw(100+i).C(), 4800))
			}
			newObj := func(cls uint32) cmem {
				o := newObject(t)
				setObjServer(t, o, s)
				o.set32(8, cls)
				o.set8(52, uint8(r.IntN(3)))
				// (Of types of no IDs of the special monsters, of none loaded: of the type 0.)
				o.set16(4, types[1+r.IntN(len(types)-1)])
				// (Of the subclass 0x20 of the monsters of no enemies to the players, or not.)
				o.set32(12, []uint32{0, 0x20, r.Uint32() & 0xFFFF}[r.IntN(3)])
				ud := newCmem(t, 2200)
				o.setPtr(748, ud)
				if len(pls) != 0 {
					ud.setPtr(276, pls[0])
				} else {
					ud.setPtr(276, newCmem(t, 4800))
				}
				return o
			}
			for _, pl := range pls {
				pl.set32(2056, 0)
				if r.IntN(4) != 0 {
					pl.setPtr(2056, newObj(4))
				}
			}
			var objs testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				o := newObj([]uint32{0, 2, 4, 6, 0x400, r.Uint32() & 0xFFFF}[r.IntN(6)])
				o.set32(140, r.Uint32()&0xFFFF)
				o.set32(144, r.Uint32()&0xFFFF)
				objs = append(objs, o)
			}
			// (And the units of the players, of no enemies to themselves, or not.)
			for _, pl := range pls {
				if u := pl.u32(2056); u != 0 && r.IntN(2) == 0 {
					o := cmemAt(unsafe.Pointer(uintptr(u)), ctestObjectSize)
					o.set32(140, r.Uint32()&0xFFFF)
					o.set32(144, r.Uint32()&0xFFFF)
					objs = append(objs, o)
				}
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			p := ctest_sub_4E8110(int32(r.IntN(len(pls) + 1)))
			var bits []uint32
			for _, o := range objs {
				bits = append(bits, o.u32(140), o.u32(144))
			}
			ret = []any{p == nil, bits}
		default:
			// The item (of its class at 8, type at 4, and modifier at 4 of its data at 692), of the
			// modifiers (of their flags at 28 and 32), or none.
			var ms testMems
			for i := 0; i < 3; i++ {
				m := newCmem(t, 36)
				m.set32(28, flags(r))
				m.set32(32, flags(r))
				ms = append(ms, m)
			}
			for i := range mods {
				mods[i] = 0
			}
			for i, n := 0, r.IntN(6); i < n; i++ {
				e := mods[24*i:]
				if k := r.IntN(5); k < len(ms) {
					e.setPtr(4, ms[k])
				} else {
					e.set32(4, []uint32{0, uint32(1 + r.IntN(100))}[k-len(ms)])
				}
				e.set32(8, []uint32{1, 0, r.Uint32()&0xFFFF | 1}[r.IntN(3)])
				e.set32(16, flags(r))
				e.set32(20, flags(r))
			}
			item, data := newObject(t), newCmem(t, 8)
			item.set16(4, types[r.IntN(len(types))])
			item.set32(8, []uint32{0, 0x1000000, 0x2000000, 0x1000000}[r.IntN(4)])
			item.setPtr(692, data)
			if k := r.IntN(4); k < len(ms) {
				data.setPtr(4, ms[k])
			}
			ret = ctest_sub_4F28C0(item.addr(0))
		}
		res = append(res, ret)
	}
	require.Equal(t, "5a96f4c512c8534cb71357fe96180ffb7eea0980", hashResults(res...))
}
