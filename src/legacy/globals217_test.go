package legacy

import (
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the checks of the modifiers of the weapons and the armors, of the
// replenishments of the flare wands and the colors of the street clothes, and of the items
// allowed. The expected values are those of the original C code.

func TestItemModifiersAllowed(t *testing.T) {
	s := newTestServer(t)
	names := []string{"Diamond", "Emerald", "Ruby", "SulphorousFlareWand", "StreetSneakers", "StreetShirt", "StreetPants",
		"Longsword", "Bow", "SteelShield", "LeatherArmor", "RedPotion"}
	setTestTypes(t, s, names...)
	t.Cleanup(s.FreeObjectTypes)
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	var types []uint16
	for _, n := range names {
		types = append(types, uint16(s.Types.IndByID(n)))
	}
	// The equipped flags of the types (of the weapons and the armors), for the flags of the
	// modifiers and the tables (of them, their unions, their complements, or others).
	var eqs []uint32
	for _, typ := range types {
		o := newObject(t)
		o.set16(4, typ)
		for _, v := range []uint32{s.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820((*server.Object)(o.ptr(0))),
			s.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70((*server.Object)(o.ptr(0)))} {
			if v != 0 {
				eqs = append(eqs, v)
			}
		}
	}
	require.Len(t, eqs, 8)
	flags := func(r *rand.Rand) uint32 {
		e := eqs[r.IntN(len(eqs))]
		return []uint32{0, 0, e, e, e | eqs[r.IntN(len(eqs))], ^e, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)]
	}
	// The modifiers of the replenishments (of the ids 100 to 103) and others (104 to 107), of their
	// names (or of others, of none found): of the colors of the users, or not (of the compares of
	// 8 characters, of no case).
	descs := setTestModifiers(t, s, 0, "Replenishment1", "Replenishment2", "Replenishment3", "Replenishment4",
		"UserColor1", "UserColor2", "Material1", "Mod7")
	var descNames []uint32
	for _, d := range descs {
		descNames = append(descNames, d.u32(0))
	}
	nope := newCstr(t, "Replenishment")
	var colors testMems
	for _, n := range []string{"UserColor1", "usercolo", "USERCOLOR3", "UserColo", "uSERcOLOrX", "UserCol", "UserColx",
		"UserCoo", "Material1", "", "U"} {
		colors = append(colors, newCstr(t, n))
	}
	mems := testMems(descs)
	// The descs of the replenishments (the first one at 1568308, the others at 1568312), of the
	// first one of the flare wands (at 1568324), and the ids of the types of the gems, the flare
	// wands and the street clothes (at 1568328 to 1568352), found once.
	d0 := cvar(ctestvar_dword_5d4594_1568308()).restored(t)
	repl := cmemmap(0x5D4594, 1568312, 12).restored(t)
	d324 := cmemmap(0x5D4594, 1568324, 4).restored(t)
	ids := cmemmap(0x5D4594, 1568328, 28).restored(t)
	// The tables of the effectiveness modifiers of the weapons (at 210704), the armors (at 210848),
	// of the second modifiers (at 210992), and of the third and fourth ones (at 209336), of 24
	// bytes (of their descs at 4, their ends at 8 of the next, and their flags at 16 and 20), and
	// of the types of the classes (of 20 bytes at 208180, of their names at 0 (of the ends of the
	// next) and types at 4): not loaded for the tests (of 6 entries for the first three, and 7
	// for the others at most, of an end in the region).
	mods := cmemmap(0x587000, 210704, 24*18).restored(t)
	effs := cmemmap(0x587000, 209336, 24*8).restored(t)
	clss := cmemmap(0x587000, 208180, 20*8).restored(t)
	var strs testMems
	for _, n := range []string{"#Longsword", "Longsword", "#", "x#"} {
		strs = append(strs, newCstr(t, n))
	}
	// The tables of the spells (at 207108) and of the guides (at 207796), of none, and the names of
	// the guides (at 70500), for the items of the class 0x100.
	spells := cmemmap(0x587000, 207108, 12).restored(t)
	guideIDs := cmemmap(0x587000, 207796, 12).restored(t)
	guides := cmemmap(0x587000, 70500, 4*41).restored(t)
	for i := range spells {
		spells[i], guideIDs[i] = 0, 0
	}
	for i := 0; i < 41; i++ {
		guides.setPtr(4*i, strs[i%len(strs)])
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// The names of the modifiers (of the replenishments, or not), of their flags of the slots
		// at 36, and of the equipped flags at 28 and 32.
		for i, d := range descs {
			d.set32(0, descNames[i])
			if i < 4 && r.IntN(6) == 0 {
				d.setPtr(0, nope)
			}
			if i >= 4 && r.IntN(2) == 0 {
				d.setPtr(0, colors[r.IntN(len(colors))])
			}
			d[36] = []uint8{0, 1, 2, 3, 3, 3, uint8(r.Uint32())}[r.IntN(7)]
			d.set32(28, flags(r))
			d.set32(32, flags(r))
		}
		desc := func() uint32 {
			if k := r.IntN(len(descs) + 2); k < len(descs) {
				return uint32(descs[k].addr(0))
			}
			return []uint32{0, 0x1234}[r.IntN(2)]
		}
		// The descs found once (of none, to find them, of their own, or others).
		d0.set32(0, []uint32{0, uint32(descs[0].addr(0)), desc()}[r.IntN(3)])
		for i := 0; i < 3; i++ {
			repl.set32(4*i, []uint32{uint32(descs[1+i].addr(0)), desc()}[r.IntN(2)])
		}
		d324.set32(0, []uint32{0, uint32(descs[0].addr(0)), desc()}[r.IntN(3)])
		// The ids of the types found once (of none, to find them, of their own, of others, of the
		// high bits, of the type 0, or random), at 1568328 to 1568352 (of the street shirts at
		// 1568352 and the street pants at 1568348).
		own := []uint16{types[0], types[1], types[2], types[3], types[4], types[6], types[5]}
		for i := 0; i < 7; i++ {
			ids.set32(4*i, []uint32{uint32(own[i]), uint32(own[i]), uint32(types[r.IntN(len(types))]), uint32(own[i]) | 0x10000, 0, r.Uint32() & 0xFFFF}[r.IntN(6)])
		}
		if r.IntN(3) == 0 {
			ids.set32(0, 0)
		}
		// The item (of its type at 4 (of the types, the ids found, or others, and the half word
		// after it, of the compares of 16 bits), its class at 8, its subclass at 12, its modifiers
		// at 0 to 12 of its data at 692, and its data at 736 (of the spells, the guides and the
		// abilities)).
		item, data, data736 := newObject(t), newCmem(t, 16), newCmem(t, 16)
		switch k := r.IntN(len(types) + 4); {
		case k < len(types):
			item.set16(4, types[k])
		case k == len(types):
			item.set16(4, uint16(ids.u32(4*r.IntN(7))))
		case k == len(types)+1:
			item.set16(4, 0)
		default:
			item.set16(4, uint16(r.IntN(40)))
		}
		item.set16(6, []uint16{0, 0, 1, uint16(r.Uint32())}[r.IntN(4)])
		item.set32(8, []uint32{0, 0x10, 0x40, 0x100, 0x110, 0x140, 0x50, 0x1000000, 0x1000000, 0x2000000, 0x2000000,
			0x3000000, 0x1000100, 0x2000010, r.Uint32()}[r.IntN(15)])
		item.set32(12, []uint32{0, 1, 2, 4, 4, 8, 0x10, 0x78, 0x80, 0x100, 0x10000, 0x20000, 0x1FF78, 0xFFFE0087, r.Uint32()}[r.IntN(15)])
		data736[0] = []uint8{0, 1, 5, 6, 'L', uint8(r.Uint32())}[r.IntN(6)]
		item.setPtr(736, data736)
		item.setPtr(692, data)
		switch r.IntN(3) {
		case 0:
			// (Of the flare wands: of the first replenishment only, or one change.)
			data.setPtr(8, descs[0])
			if r.IntN(2) == 0 {
				i := r.IntN(4)
				data.set32(4*i, 0)
				if k := r.IntN(len(descs) + 1); k < len(descs) {
					data.setPtr(4*i, descs[k])
				}
			}
		case 1:
			// (Of the street clothes: of the colors of the users, or not.)
			for i := 0; i < 4; i++ {
				if k := r.IntN(6); k < 4 {
					data.setPtr(4*i, descs[4+k])
				}
			}
			if r.IntN(3) == 0 {
				data.setPtr(4*r.IntN(4), descs[r.IntN(len(descs))])
			}
		default:
			for i := 0; i < 4; i++ {
				if k := r.IntN(2 * len(descs)); k < len(descs) {
					data.setPtr(4*i, descs[k])
				}
			}
		}
		// The tables of the effectiveness modifiers (of the modifiers of the item at random entries,
		// or not, and others).
		for i := range mods {
			mods[i] = 0
		}
		for i := range effs {
			effs[i] = 0
		}
		fill := func(tb cmem, base, max, slot int) int {
			n := r.IntN(max + 1)
			for i := 0; i < n; i++ {
				e := tb[base+24*i:]
				e.set32(4, desc())
				e.set32(8, []uint32{1, 1, 0, r.Uint32()&0xFFFF | 1}[r.IntN(4)])
				e.set32(16, flags(r))
				e.set32(20, flags(r))
			}
			if n > 0 && r.IntN(3) != 0 {
				e := tb[base+24*r.IntN(n):]
				e.set32(4, data.u32(slot))
			}
			return n
		}
		fill(mods, 0, 6, 0)
		fill(mods, 144, 5, 0)
		fill(mods, 288, 5, 4)
		if n := fill(effs, 0, 7, 8); n > 0 && r.IntN(2) == 0 {
			effs.set32(4+24*r.IntN(n), data.u32(12))
		}
		// The table of the types of the classes (of the type of the item, of a name of '#', or
		// not).
		for i := range clss {
			clss[i] = 0
		}
		nc := r.IntN(8)
		for i := 0; i < nc; i++ {
			e := clss[20*i:]
			e.setPtr(0, strs[r.IntN(len(strs))])
			e.set32(4, []uint32{uint32(types[r.IntN(len(types))]), uint32(item.u16(4)) | 0x10000, 0, r.Uint32() & 0xFFFF}[r.IntN(4)])
		}
		if nc > 0 && r.IntN(3) != 0 {
			e := clss[20*r.IntN(nc):]
			e.setPtr(0, strs[r.IntN(2)])
			e.set32(4, uint32(item.u16(4)))
		}
		var ret int32
		fn := r.IntN(8)
		switch fn {
		case 0:
			ret = ctest_sub_4F27A0(item.addr(0))
		case 1:
			ret = ctest_sub_4F2B20(item.addr(0))
		case 2, 3:
			ret = ctest_sub_4F2B60(item.addr(0))
		default:
			ret = ctest_sub_4F2590(item.addr(0))
		}
		res = append(res, fn, ret, mems.ref(d0.u32(0)), mems.ref(repl.u32(0)), mems.ref(repl.u32(4)), mems.ref(repl.u32(8)),
			mems.ref(d324.u32(0)), ids.clone())
	}
	require.Equal(t, "0478dffeb1ed7458dcfefd27b0decf4c1405aeb4", hashResults(res...))
}
