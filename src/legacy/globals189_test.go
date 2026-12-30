package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the checks of the effectiveness modifiers of the items, the equips
// of the clients (of the players and the NPCs), and the animations of the actions of the monsters
// and the states of the actions of the players. The expected values are those of the original C
// code.

func TestModifierEquipsAnimations(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	t.Cleanup(s.Abils.Reset)
	setTestTypes(t, s, "Longsword", "Bow", "SteelShield", "LeatherArmor", "Wolf", "Mimic", "CarnivorousPlant", "Zombie", "VileZombie")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	s.NPCs.Init()
	ind := func(n string) uint16 { return uint16(s.Types.IndByID(n)) }
	types := []uint16{0, ind("Longsword"), ind("Bow"), ind("SteelShield"), ind("LeatherArmor")}
	monsters := []uint16{ind("Wolf"), ind("Mimic"), ind("CarnivorousPlant"), ind("Zombie"), ind("VileZombie"), 0}
	// The modifiers (of the ids 100 to 102, of the type 0).
	descs := setTestModifiers(t, s, 0, "Mod0", "Mod1", "Mod2")
	// The tables of the effectiveness modifiers of the weapons (at 210704) and the armors (at
	// 210848), of 24 bytes (of their pointers at 4, their ends at 8 of the next, and their flags at
	// 16 and 20): not loaded for the tests.
	mods := cmemmap(0x587000, 210704, 24*12).restored(t)
	// The ids of the types of the mimics, the plants, the zombies and the vile zombies (found once).
	ids := cmemmap(0x5D4594, 2488524, 16).restored(t)
	// The table of the states of the weapons (of their bits 2 to 26): not loaded for the tests.
	states := cmemmap(0x587000, 215824, 4*28).restored(t)
	flags := func(r interface{ Uint32() uint32 }) uint32 {
		return []uint32{0, 0x200, 0x4, 0x8000, 0x2000000, 0x2000204, 0xFFFFFFFF, r.Uint32()}[r.Uint32()%8]
	}
	// slots fills the n entries (of 24 bytes) of the equips at off of m: of the first ones used
	// (of a word at 0), up to one unused, then any; of small words (of no addresses).
	slots := func(r interface{ IntN(int) int }, m cmem, off, n int) {
		used := []int{0, 0, 1, 2, 5, n - 1, n, n, r.IntN(n + 1)}[r.IntN(9)]
		for k := 0; k < n; k++ {
			e := m[off+24*k:]
			for i := 0; i < 24; i += 4 {
				e.set32(i, uint32(r.IntN(0x10000)))
			}
			switch {
			case k < used:
				e.set32(0, uint32(1+r.IntN(0x10000)))
			case k == used:
				e.set32(0, 0)
			default:
				e.set32(0, []uint32{0, uint32(1 + r.IntN(0x10000))}[r.IntN(2)])
			}
		}
	}
	// The modifiers of the equips (of their ids, of the bytes at a4).
	modIDs := func(r interface{ IntN(int) int }) cmem {
		a4 := newCmem(t, 4)
		for i := range a4 {
			a4[i] = []uint8{100, 101, 102, 100, 255, 0, 103, uint8(r.IntN(256))}[r.IntN(8)]
		}
		return a4
	}
	equipArgs := func(r interface{ IntN(int) int }) (int8, uint32) {
		a1 := []int8{80, 81, 79, 82, 0, -1, 80, 81, int8(r.IntN(256))}[r.IntN(9)]
		a3 := []uint32{0, 1, 0x400, 0x10000, 0x1000000, uint32(r.IntN(0x10000)) << uint(r.IntN(17))}[r.IntN(6)]
		return a1, a3
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		var ret any
		switch r.IntN(5) {
		case 0:
			// The item (of its class at 8, type at 4, and modifier at 0 of its data at 692), of
			// the modifiers (of their flags at 28 and 32), or none, of the tables (of up to 6
			// weapons, past to the armors, and 5 armors).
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
			fill := func(base, n int) {
				for i := 0; i < n; i++ {
					e := mods[base+24*i:]
					if k := r.IntN(5); k < len(ms) {
						e.setPtr(4, ms[k])
					} else {
						e.set32(4, []uint32{0, uint32(1 + r.IntN(100))}[k-len(ms)])
					}
					e.set32(8, []uint32{1, 1, 0, r.Uint32()&0xFFFF | 1}[r.IntN(4)])
					e.set32(16, flags(r))
					e.set32(20, flags(r))
				}
			}
			fill(0, r.IntN(7))
			fill(144, r.IntN(6))
			item, data := newObject(t), newCmem(t, 8)
			item.set16(4, types[r.IntN(len(types))])
			item.set32(8, []uint32{0, 0x1000000, 0x2000000, 0x1000000, 0x3000000, r.Uint32()}[r.IntN(6)])
			item.setPtr(692, data)
			if k := r.IntN(4); k < len(ms) {
				data.setPtr(0, ms[k])
			}
			data.set32(4, r.Uint32()&0xFFFF)
			ret = ctest_sub_4F27E0(item.addr(0))
		case 1:
			// The players (of their ids 100 to 102), of their equips of the weapons (at 2324, of
			// their flags at 4) and the armors (at 2972, of their flags at 0).
			s.Players.ResetAll()
			mems := testMems{descs[0], descs[1], descs[2]}
			for i, n := 0, r.IntN(4); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), int(unsafe.Sizeof(server.Player{})))
				pl.set32(0, r.Uint32()&0xFFFF)
				pl.set32(4, r.Uint32()&0xFFFF)
				slots(r, pl, 2324, 27)
				slots(r, pl, 2972, 26)
				mems = append(mems, pl)
			}
			a1, a3 := equipArgs(r)
			a2 := []int32{100, 101, 102, 100, 99, 0, int32(r.Uint32())}[r.IntN(7)]
			p := ctest_nox_xxx_clientEquipWeaponArmor_417AA0(a1, a2, int32(a3), modIDs(r).addr(0))
			var words []uint32
			for _, pl := range mems[3:] {
				words = append(words, pl.u32(0), pl.u32(4))
				for off := 2324; off < 3596; off += 4 {
					words = append(words, mems.ref(pl.u32(off)))
				}
			}
			ret = []any{mems.ref(uint32(uintptr(p))), words}
		case 2:
			// The NPCs (of their ids 100 to 102), of their equips of the weapons (at 32, of their
			// flags at 1304) and the armors (at 680, of their flags at 1308).
			mems := testMems{descs[0], descs[1], descs[2]}
			var npcs []*server.NPC
			for i, n := 0, r.IntN(4); i < n; i++ {
				npc := s.NPCs.New(100 + i)
				npcs = append(npcs, npc)
				m := cmemAt(npc.C(), int(unsafe.Sizeof(server.NPC{})))
				for off := 8; off < 32; off += 4 {
					m.set32(off, r.Uint32()&0xFFFF)
				}
				slots(r, m, 32, 27)
				slots(r, m, 680, 26)
				m.set32(1304, r.Uint32()&0xFFFF)
				m.set32(1308, r.Uint32()&0xFFFF)
				m.set32(1312, r.Uint32()&0xFFFF)
				mems = append(mems, m)
			}
			a1, a3 := equipArgs(r)
			a2 := []int32{100, 101, 102, 100, 99, 0, int32(r.Uint32())}[r.IntN(7)]
			a4 := modIDs(r)
			// (And the flags of the weapons of none, past the armors: the C code ends there.)
			for _, m := range mems[3:] {
				if r.IntN(3) == 0 {
					m.set32(1304, 0)
				}
			}
			p := ctest_nox_xxx_clientEquip_49A3D0(a1, a2, int32(a3), a4.addr(0))
			var words []uint32
			for _, m := range mems[3:] {
				for off := 0; off < len(m); off += 4 {
					words = append(words, mems.ref(m.u32(off)))
				}
			}
			ret = []any{mems.ref(uint32(uintptr(p))), words}
			for _, npc := range npcs {
				*npc = server.NPC{}
			}
		case 3:
			// The monster (of its type at 4), of the stack of its actions (at 552, of its top at
			// 544), its flags at 1440, and the word at 1196, of the ids of the types found or not.
			for i := 0; i < len(ids); i += 4 {
				ids.set32(i, []uint32{0, 0, uint32(monsters[i/4+1]), uint32(monsters[r.IntN(len(monsters))])}[r.IntN(4)])
			}
			obj, ud := newTestMonster(t)
			obj.set16(4, monsters[r.IntN(len(monsters))])
			acts := []uint32{0, 7, 8, 9, 0xA, 0xD, 0x1D, 0x24, 0x25, 0x26, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1E, 0x1F, 0x20, 0x21, 0x22, 0x23, r.Uint32()}
			for i := 0; i < 24; i++ {
				ud.set32(552+24*i, acts[r.IntN(len(acts))])
			}
			ud[544] = uint8([]int8{-1, -1, 0, 0, 1, 2, 5, 22, 23, -2, -23, 24, 60}[r.IntN(13)])
			ud.set32(1440, []uint32{0, 0x4000, 0x40000, 0x80000, 0xC4000, r.Uint32()}[r.IntN(6)])
			ud.set32(1196, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			// (And the actions before the stack, of the tops below 0.)
			for i := 0; i < 23; i++ {
				ud.set32(24*i, acts[r.IntN(len(acts))])
			}
			ret = []any{ctest_nox_xxx_mobActionToAnimation_533790(obj.addr(0)), ids.clone()}
		default:
			// The player unit (of its action at 88 of its data, of its player at 276, of the flags
			// of its weapons at 4 and a byte at 8, and its weapon at 104, of a byte at 96 of its
			// data at 736), of its abilities 1 and 2 (active, of their values, or not).
			for i := range states {
				states[i] = 0
			}
			for i := 0; i < 28; i++ {
				states.set32(4*i, uint32(r.IntN(60)))
			}
			obj, ud := newObject(t), newCmem(t, 280)
			obj.setPtr(748, ud)
			ud[88] = []uint8{uint8(r.IntN(0x22)), uint8(r.IntN(0x22)), 1, 0xE, 0x16, 0xD, uint8(r.IntN(256))}[r.IntN(7)]
			pl := newCmem(t, 12)
			ud.setPtr(276, pl)
			bit := uint32(1) << uint(r.IntN(32))
			pl.set32(4, []uint32{0, 0, 1, 1, 2, 3, 0x400, 0x10000, 0x400000, 0x4000000, 0x47F0000, 0x8000000, bit, bit | 1, r.Uint32()}[r.IntN(15)])
			pl[8] = []uint8{0, 0, 1, uint8(r.IntN(256))}[r.IntN(4)]
			wpn, wd := newObject(t), newCmem(t, 100)
			wpn.setPtr(736, wd)
			wd.set32(96, r.Uint32())
			ud.setPtr(104, wpn)
			s.Abils.Reset()
			if r.IntN(3) != 0 {
				d := s.Abils.GetFor((*server.Object)(obj.ptr(0)))
				for i, n := 0, r.IntN(4); i < n; i++ {
					d.ExecList = &server.ExecAbilityClass{
						Abil:   server.Ability([]int{1, 2, 2, 3}[r.IntN(4)]),
						Active: []uint32{0, 1, 2}[r.IntN(3)],
						Next:   d.ExecList,
					}
				}
			}
			// (And the bytes after the action.)
			for i := 89; i < 92; i++ {
				ud[i] = uint8(r.IntN(256))
			}
			ret = ctest_nox_common_mapPlrActionToStateId_4FA2B0((*nox_object_t)(obj.ptr(0)))
		}
		res = append(res, ret)
	}
	require.Equal(t, "0df08edc74ec233fd649f489e5e711bbb7ba8d56", hashResults(res...))
}
