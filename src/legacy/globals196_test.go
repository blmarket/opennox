package legacy

import (
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the checks of the replenishment modifiers of the items, the poisons
// of the units, the puts of the items into the inventories, the rewards of the ability books, and
// the respawns of the items of the players. The expected values are those of the original C code.

func TestInventoryRewardsPoisons(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	t.Cleanup(s.Players.ResetAll)
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	// The types (of the classes of the weapons, the armors, the wands and the foods), of their
	// data for the new objects (of their sizes set by the cases; freed with the types).
	for _, th := range []things.Thing{
		{Name: "Longsword", Class: []things.Class{"WEAPON"}},
		{Name: "Bow", Class: []things.Class{"WEAPON"}},
		{Name: "SteelShield", Class: []things.Class{"ARMOR"}},
		{Name: "LeatherArmor", Class: []things.Class{"ARMOR"}},
		{Name: "InfinitePainWand", Class: []things.Class{"WAND"}},
		{Name: "RedPotion", Class: []things.Class{"FOOD"}},
		{Name: "AbilityBook"},
	} {
		require.NoError(t, s.Types.ReadObjectType(&th))
	}
	names := []string{"Longsword", "Bow", "SteelShield", "LeatherArmor", "InfinitePainWand", "RedPotion", "AbilityBook"}
	var typs []*server.ObjectType
	var types []uint16
	for _, n := range names {
		typ := s.Types.ByID(n)
		typ.InitData, _ = alloc.Malloc(20)
		typ.UpdateData, _ = alloc.Malloc(8)
		typ.UseData.Ptr, _ = alloc.Malloc(4)
		typs = append(typs, typ)
		types = append(types, uint16(typ.Ind()))
	}
	book := typs[6]
	book.UseDataSize = 4
	// (The type of the ability books found, or not: of the map of the types by their names.)
	byID := reflect.ValueOf(&s.Types).Elem().FieldByName("byID")
	idMap := reflect.NewAt(byID.Type(), unsafe.Pointer(byID.UnsafeAddr())).Elem()
	bookKey := reflect.ValueOf("abilitybook")
	bookVal := idMap.MapIndex(bookKey)
	t.Cleanup(func() { idMap.SetMapIndex(bookKey, bookVal) })
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	newServerObjs(t, s, 8)
	snd := traceSounds(t, s)
	// The equipped flags of the types (of the weapons and the armors), for the flags of the
	// modifiers and the tables (of them, their unions, their complements, or others).
	var eqs []uint32
	for _, typ := range types[:4] {
		o := newObject(t)
		o.set16(4, typ)
		for _, v := range []uint32{s.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820((*server.Object)(o.ptr(0))),
			s.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70((*server.Object)(o.ptr(0)))} {
			if v != 0 {
				eqs = append(eqs, v)
			}
		}
	}
	require.Len(t, eqs, 4)
	flags := func(r *rand.Rand) uint32 {
		e := eqs[r.IntN(len(eqs))]
		return []uint32{e, e, e | eqs[r.IntN(len(eqs))], ^e, 0, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)]
	}
	// The modifiers of the replenishments (of the ids 100 to 103) and others (104 and 105), of their
	// names (or of others, of none found).
	descs := setTestModifiers(t, s, 0, "Replenishment1", "Replenishment2", "Replenishment3", "Replenishment4", "Mod4", "Mod5")
	var descNames []uint32
	for _, d := range descs {
		descNames = append(descNames, d.u32(0))
	}
	nope := newCstr(t, "Replenishment")
	// The descs of the replenishments (the first one, and the others at 1568312), found once.
	d0 := cvar(ctestvar_dword_5d4594_1568308()).restored(t)
	repl := cmemmap(0x5D4594, 1568312, 12).restored(t)
	// The tables of the effectiveness modifiers (of 24 bytes at 209336, of their descs at 4, their
	// ends at 8 of the next, and their flags at 16 and 20) and the types of the classes (of 20 bytes
	// at 208180, of their names at 0 (of the ends of the next) and types at 4): not loaded for the
	// tests (of 7 entries at most, of an end in the region).
	effs := cmemmap(0x587000, 209336, 24*8).restored(t)
	clss := cmemmap(0x587000, 208180, 20*8).restored(t)
	var strs testMems
	for _, n := range []string{"#Longsword", "Longsword", "#", "x#"} {
		strs = append(strs, newCstr(t, n))
	}
	// The protections (of the list at 2516344, the key at 2516348 and the sum at 2516328).
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
	// The type of the team bases (found once, by the sets of the modifiers of the items).
	teamBase := cmemmap(0x5D4594, 1564960, 4).restored(t)
	// (The places into the inventories, of the hook: of their results, and of the flags and the
	// classes of the items changed, or not: of the reads after them.)
	var (
		calls  []any
		hr     *rand.Rand
		holder unsafe.Pointer
		placed *server.Object
	)
	oldPlace := Nox_xxx_inventoryServPlace_4F36F0
	Nox_xxx_inventoryServPlace_4F36F0 = func(obj, it *server.Object, a3, a4 int) bool {
		calls = append(calls, "place", unsafe.Pointer(obj) == holder, it != nil, a3, a4)
		placed = it
		if hr.IntN(2) == 0 {
			it.ObjFlags = object.Flags([]uint32{0x80000, 0xFFFFFFFF, hr.Uint32()}[hr.IntN(3)])
		}
		if hr.IntN(3) == 0 {
			it.ObjClass = object.Class([]uint32{0, 0x10, 0x1000, 0x1000000, 0x2000000, 0x3001000, 0x10000000}[hr.IntN(7)])
			if it.UpdateData == nil {
				ud := newCmem(t, 8)
				ud.set32(4, hr.Uint32())
				it.UpdateData = ud.ptr(0)
			}
		}
		return hr.IntN(2) == 0
	}
	t.Cleanup(func() { Nox_xxx_inventoryServPlace_4F36F0 = oldPlace })
	// newUnit is a unit of a player (of its index at 2064 of the player at 276 of its data).
	newUnit := func(r *rand.Rand) (u, pl cmem) {
		u, ud := newObject(t), newCmem(t, 280)
		pl = newCmem(t, 4800)
		u.setPtr(748, ud)
		ud.setPtr(276, pl)
		pl[2064] = []uint8{0, 1, 2, 31}[r.IntN(4)]
		return u, pl
	}
	// (Of no arguments of the callback left by other tests.)
	ctestCallbackArgs()
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		hr = r
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		calls, holder, placed = nil, nil, nil
		var ret any
		switch r.IntN(5) {
		case 0:
			// The names of the modifiers (of the replenishments, or not), of their flags of the
			// slots at 36, and of the equipped flags at 28 and 32.
			for i, d := range descs {
				d.set32(0, descNames[i])
				if i < 4 && r.IntN(6) == 0 {
					d.setPtr(0, nope)
				}
				d[36] = []uint8{0, 1, 2, 3, 3, 3, uint8(r.Uint32())}[r.IntN(7)]
				d.set32(28, flags(r))
				d.set32(32, flags(r))
			}
			mems := testMems(descs)
			desc := func() uint32 {
				if k := r.IntN(len(descs) + 2); k < len(descs) {
					return uint32(descs[k].addr(0))
				}
				return []uint32{0, 0x1234}[r.IntN(2)]
			}
			// (Of none, to find them, of their own, or others.)
			d0.set32(0, 0)
			switch r.IntN(3) {
			case 0:
				d0.set32(0, desc())
			case 1:
				d0.setPtr(0, descs[0])
			}
			for i := 0; i < 3; i++ {
				repl.set32(4*i, desc())
				if r.IntN(2) == 0 {
					repl.setPtr(4*i, descs[1+i])
				}
			}
			for i := range clss {
				clss[i] = 0
			}
			nc := r.IntN(8)
			for i := 0; i < nc; i++ {
				e := clss[20*i:]
				e.setPtr(0, strs[r.IntN(len(strs))])
				e.set32(4, []uint32{uint32(types[r.IntN(4)]), uint32(types[r.IntN(4)]), uint32(types[r.IntN(4)]) | 0x10000, 0, r.Uint32() & 0xFFFF}[r.IntN(5)])
			}
			// The item (of its class at 8 (of the weapons or else), its type at 4 (of the weapons,
			// the armors, or others), and its modifiers 2 and 3 at 8 and 12 of its data at 692).
			item, data := newObject(t), newCmem(t, 16)
			item.set32(8, []uint32{0, 0x1000000, 0x2000000, 0x1000000, 0x2000000, 0x3000000, r.Uint32()}[r.IntN(7)])
			if item.u32(8)&0x1000000 != 0 {
				item.set16(4, types[r.IntN(2)])
			} else {
				item.set16(4, types[2+r.IntN(2)])
			}
			if r.IntN(5) == 0 {
				item.set16(4, []uint16{0, types[0], types[1], types[2], types[3]}[r.IntN(5)])
			}
			// (And the half word after the type, of the compares of 16 bits.)
			item.set16(6, []uint16{0, 0, 1, uint16(r.Uint32())}[r.IntN(4)])
			item.setPtr(692, data)
			for i := 0; i < 4; i++ {
				if k := r.IntN(len(descs) + 1); k < len(descs) {
					data.setPtr(4*i, descs[k])
				}
			}
			// The table (of the modifiers of the item at random entries, or not, and others).
			for i := range effs {
				effs[i] = 0
			}
			n := r.IntN(8)
			for i := 0; i < n; i++ {
				e := effs[24*i:]
				e.set32(4, desc())
				e.set32(8, []uint32{1, r.Uint32() | 1}[r.IntN(2)])
				e.set32(16, flags(r))
				e.set32(20, flags(r))
			}
			for _, off := range []int{8, 12} {
				if n > 0 && r.IntN(2) == 0 {
					effs.set32(24*r.IntN(n)+4, data.u32(off))
				}
			}
			// (And the type of the item in the table of the classes, of a name of '#', or not.)
			if nc > 0 && r.IntN(2) == 0 {
				e := clss[20*r.IntN(nc):]
				e.setPtr(0, strs[0])
				e.set32(4, uint32(item.u16(4)))
			}
			ret = []any{ctest_sub_4F2960(item.addr(0)), mems.ref(d0.u32(0)), mems.ref(repl.u32(0)), mems.ref(repl.u32(4)), mems.ref(repl.u32(8))}
		case 1:
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 0x800, 0x801, r.Uint32()}[r.IntN(5)]))
			// The unit (of its poison at 540, its health data at 556, its class at 8, subclass at
			// 12 and owner at 508, and its player at 276 of its data, of its status at 3680).
			s.Players.ResetAll()
			u, ud, pl := newObject(t), newCmem(t, 280), newCmem(t, 4800)
			u.setPtr(748, ud)
			ud.setPtr(276, pl)
			pl.set32(3680, []uint32{0, 0x400, r.Uint32()}[r.IntN(3)])
			pl.set16(2060, uint16(r.Uint32()))
			u[540] = []uint8{0, 0, 0, 1, 5, 0xFF, uint8(r.Uint32())}[r.IntN(7)]
			u.set16(542, uint16(r.Uint32()))
			u.set32(36, uint32(r.IntN(0x10000)))
			u.set32(40, uint32(r.IntN(0x10000)))
			var hp cmem
			if r.IntN(4) != 0 {
				hp = newCmem(t, 20)
				hp.set32(16, r.Uint32())
				u.setPtr(556, hp)
			}
			u.set32(8, []uint32{4, 4, 2, 2, 2, 0, 6, 0x10, r.Uint32()}[r.IntN(9)])
			u.set32(12, []uint32{0, 0x10, 0x80, 0x90, r.Uint32()}[r.IntN(5)])
			if r.IntN(4) != 0 {
				o, _ := newUnit(r)
				u.setPtr(508, o)
			}
			// The player 31 (active or not, of its unit or none).
			p31 := cmemAt(s.Players.ByIndRaw(31).C(), 4800)
			if r.IntN(4) != 0 {
				p31[2092] = 1
			}
			if r.IntN(4) != 0 {
				o, _ := newUnit(r)
				p31.setPtr(2056, o)
			}
			a2 := int32([]uint32{0, 0, 1, 2, 0xFFFFFFFF, 255, 256, 0x7FFFFFFF, 0x80000000, r.Uint32()}[r.IntN(10)])
			a1 := u.addr(0)
			if r.IntN(10) == 0 {
				a1 = 0
			}
			ctest_nox_xxx_setSomePoisonData_4EEA90(a1, a2)
			var frame any
			if hp != nil {
				frame = hp.u32(16)
			}
			ret = []any{u[540], u.u16(542), frame, pl.u32(3680)}
		case 2:
			// The protections (of their ids xored with the key, of ones of the minimum, and of
			// random ones), and their values.
			k := []uint32{0, 0x55, r.Uint32()}[r.IntN(3)]
			key.set32(0, k)
			sum.set32(0, r.Uint32())
			head.set32(0, 0)
			var ps []cmem
			var ids []uint32
			for i, n := 0, r.IntN(4); i < n; i++ {
				id := []uint32{657757279, 657757280, 0xFFFFFFFF, r.Uint32()}[r.IntN(4)]
				p := newCmem(t, 16)
				p.set32(0, id^k)
				p.set32(4, r.Uint32())
				if i > 0 {
					ps[i-1].setPtr(8, p)
				} else {
					head.setPtr(0, p)
				}
				ps = append(ps, p)
				ids = append(ids, id)
			}
			// The holder (of its flags at 16, class at 8, carry capacity at 490, its items at 504
			// (of their weights at 488), and its player (of its index at 2064 and protection at
			// 4632)), and its owned objects at 516.
			a1, pl := newUnit(r)
			a1.set32(16, []uint32{0, 0, 0x20, r.Uint32() &^ 0x20, r.Uint32()}[r.IntN(5)])
			a1.set32(8, []uint32{4, 4, 4, 2, 0, r.Uint32()}[r.IntN(6)])
			a1.set16(490, []uint16{0, 1, 10, 100, 300, 0xFFFF, uint16(r.Uint32())}[r.IntN(7)])
			pl.set32(4632, []uint32{0, 657757278, r.Uint32()}[r.IntN(3)])
			if len(ids) > 0 && r.IntN(2) == 0 {
				pl.set32(4632, ids[r.IntN(len(ids))])
			}
			pl.set32(3656, r.Uint32())
			weight := func() uint8 { return []uint8{0, 1, 50, 100, 255, uint8(r.Uint32())}[r.IntN(6)] }
			var inv testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := newObject(t)
				o[488] = weight()
				inv = append(inv, o)
			}
			h, _ := linkList(inv, 496, 500)
			a1.set32(504, h)
			// The item (of its flags, class (of no units), type, net code, weight, modifiers of its
			// data at 692, health data at 556, and old owner of its owned objects at 516), or none.
			item, data := newObject(t), newCmem(t, 24)
			item.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
			item.set32(8, []uint32{0, 0x40, 0x40, 0x1000000, 0x2000000, 0x1000, 0x10000000, 0x13001040, r.Uint32()}[r.IntN(9)]&^0x20006)
			item.set16(4, []uint16{0, types[0], types[4], types[5]}[r.IntN(4)])
			item.set32(36, []uint32{0, 7, 0x7FFF, 0x8000, uint32(r.IntN(0x10000))}[r.IntN(5)])
			item.set32(40, []uint32{0, 9, 0x8000, uint32(r.IntN(0x10000))}[r.IntN(4)])
			item[488] = weight()
			item.set32(496, r.Uint32()&0xFFFF)
			item.set32(500, r.Uint32()&0xFFFF)
			item.setPtr(692, data)
			for i := 0; i < 5; i++ {
				if r.IntN(3) == 0 {
					m := newCmem(t, 8)
					m.set32(4, r.Uint32())
					data.setPtr(4*i, m)
				}
			}
			if r.IntN(4) != 0 {
				hd := newCmem(t, 8)
				hd.set16(0, uint16(r.Uint32()))
				hd.set16(4, []uint16{0, uint16(r.Uint32())}[r.IntN(2)])
				item.setPtr(556, hd)
			}
			// (Of no init data of the types: the checksums of the items read their data, of the
			// addresses of their modifiers.)
			for _, typ := range typs {
				typ.InitDataSize = 0
			}
			objs := testMems{a1, item}
			objs = append(objs, inv...)
			if r.IntN(3) == 0 {
				old := newObject(t)
				old.setPtr(516, []cmem{item, nil, inv0(inv)}[r.IntN(3)])
				item.setPtr(508, old)
				objs = append(objs, old)
			}
			a1.setPtr(516, []cmem{nil, nil, inv0(inv)}[r.IntN(3)])
			p1, p2 := a1.ptr(0), item.ptr(0)
			if r.IntN(10) == 0 {
				p1 = nil
			}
			if r.IntN(10) == 0 {
				p2 = nil
			}
			a3 := int32([]uint32{0, 1, 1, r.Uint32()}[r.IntN(4)])
			ctest_nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(p1), (*nox_object_t)(p2), a3)
			var words []uint32
			for _, o := range objs {
				for _, off := range []int{492, 496, 500, 504, 508, 512, 516} {
					words = append(words, objs.ref(o.u32(off)))
				}
			}
			var vals []uint32
			for _, p := range ps {
				vals = append(vals, p.u32(4))
			}
			ret = []any{words, pl.u32(3656), sum.u32(0), vals, snd.take(objs)}
		case 3:
			// The marker (of the flag 2 at 4 of its data at 692, and of the abilities of the
			// bytes of 1 at 145 to 150), of the random numbers, and of the type of the ability books
			// found or not (of its data at 736 copied).
			s.Rand.Logic.Reset(r.IntN(1 << 12))
			a1, data := newObject(t), newCmem(t, 152)
			a1.setPtr(692, data)
			data[4] = []uint8{0, 2, 3, 1, uint8(r.Uint32())}[r.IntN(5)]
			for i := 144; i < 152; i++ {
				data[i] = []uint8{0, 1, 1, 1, 2, uint8(r.Uint32())}[r.IntN(6)]
			}
			if r.IntN(8) == 0 {
				idMap.SetMapIndex(bookKey, reflect.Value{})
			} else {
				idMap.SetMapIndex(bookKey, bookVal)
			}
			bd := cmemAt(book.UseData.Ptr, 4)
			bd.set32(0, r.Uint32())
			p := ctest_nox_xxx_rewardAbilityBook_4F0C70((*server.Object)(intPtr(a1.addr(0))))
			idMap.SetMapIndex(bookKey, bookVal)
			out := []any{p != nil, s.Rand.Logic.Index()}
			if p != nil {
				obj := (*server.Object)(p)
				out = append(out, obj.TypeInd, cmemAt(obj.UseData.Ptr, 4).clone())
				s.Objs.FreeObject(obj)
			}
			ret = out
		default:
			// The types (of their inits, and the sizes of their init and update data (of the
			// weapons, the armors and the wands, written by the C code)), and the type of the
			// team bases (found or not).
			cb := server.NewInit("ctest_cb_init", func(obj *server.Object) {
				ctest_cb_a = int32(uintptr(obj.CObj()))
				ctest_cb_b = 0
			})
			for _, typ := range typs {
				typ.Init = []*server.InitFunc{nil, cb}[r.IntN(2)]
				typ.InitDataSize = []uintptr{0, 20}[r.IntN(2)]
				typ.UpdateDataSize = []uintptr{0, 8}[r.IntN(2)]
				if typ.Class()&0x3001000 != 0 {
					typ.UpdateDataSize = 8
				}
				id := cmemAt(typ.InitData, 20)
				for i := range id {
					id[i] = uint8(r.Uint32())
				}
				ud := cmemAt(typ.UpdateData, 8)
				ud.set32(0, r.Uint32())
				ud.set32(4, r.Uint32())
			}
			teamBase.set32(0, []uint32{0, 0, uint32(types[5])}[r.IntN(3)])
			// The modifiers (of 20 bytes, of none of the 4, or some), or none.
			var a3 cmem
			if r.IntN(2) == 0 {
				a3 = newCmem(t, 20)
				for i := 0; i < 5; i++ {
					a3.set32(4*i, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
				}
				for _, typ := range typs {
					if typ.Class()&0x13001000 != 0 || typ.Ind() == int(teamBase.u32(0)) {
						typ.InitDataSize = 20
					}
				}
			}
			name := []string{"Longsword", "Bow", "SteelShield", "InfinitePainWand", "RedPotion", "AbilityBook", "Unknown"}[r.IntN(7)]
			var a1 cmem
			if r.IntN(6) != 0 {
				a1 = newObject(t)
				holder = a1.ptr(0)
			}
			a4 := int32([]uint32{0, 1, r.Uint32()}[r.IntN(3)])
			a5 := int32([]uint32{0, 1, r.Uint32()}[r.IntN(3)])
			p := ctest_nox_xxx_playerRespawnItem_4EF750((*nox_object_t)(ptrOf(a1)), newCstr(t, name).ptr(0), (*server.ModifierInitData)(ptrOf(a3)), a4, a5)
			cbA, cbB := ctestCallbackArgs()
			out := []any{p != nil, placed == (*server.Object)(p), cbA != 0, cbA == int32(uintptr(p)), cbB, teamBase.u32(0)}
			if p != nil {
				o := cmemAt(p, ctestObjectSize)
				obj := (*server.Object)(p)
				out = append(out, o.u16(4), o.u32(8), o.u32(16), o.u32(152), o[560:688].clone())
				if obj.InitData != nil {
					out = append(out, cmemAt(obj.InitData, 20).clone())
				}
				if obj.UpdateData != nil {
					out = append(out, cmemAt(obj.UpdateData, 8).clone())
				}
				s.Objs.FreeObject(obj)
			}
			ret = out
		}
		res = append(res, ret, calls, net.sent())
	}
	require.Equal(t, "0574103c226bdbccc1fbddcbf08a969a982a3576", hashResults(res...))
}

// inv0 is the first of the items, or none.
func inv0(inv testMems) cmem {
	if len(inv) == 0 {
		return nil
	}
	return inv[0]
}
