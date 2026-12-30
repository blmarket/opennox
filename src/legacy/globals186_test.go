package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the adds of the units around the moving walls to the list of the
// collides or updates, the equips of the objects of the libraries (of the classes of the players),
// the checks of the grip and the inversion effects, and the losses of the equipped items at the
// ends of the lives of the quests. The expected values are those of the original C code.

func TestLibraryGripInversionItems(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Spike", "PeriodicSpike", "Rock")
	types := []uint16{uint16(s.Types.IndByID("Spike")), uint16(s.Types.IndByID("PeriodicSpike")), uint16(s.Types.IndByID("Rock"))}
	// The flag of the paths of the AI (of their objects indexed), not exported.
	calc := reflect.ValueOf(&s.AI.Paths).Elem().FieldByName("calculated")
	calcPtr := (*bool)(unsafe.Pointer(calc.UnsafeAddr()))
	t.Cleanup(func() {
		*calcPtr = false
		testDeleted = nil
	})
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	// The message of the fails of the equips of the classes (at 215732), not loaded for the tests.
	msg := cmemmap(0x587000, 215732, 64).restored(t)
	// The functions of the grip and the inversion effects (at 88 of the modifiers).
	grip, inversion := uint32(uintptr(ctestfn_nox_xxx_gripEffect_4E0480())), uint32(uintptr(ctestfn_nox_xxx_inversionEffect_4E03D0()))
	var (
		calls []any
		objs  testMems
		// The results of the places into the inventories, and of the checks of the classes of the
		// items (in their order).
		placed bool
		canUse []bool
	)
	ref := func(obj *server.Object) any {
		if obj == nil {
			return "nil"
		}
		return exactRef(objs, uint32(uintptr(unsafe.Pointer(obj))))
	}
	oldPlace := Nox_xxx_inventoryServPlace_4F36F0
	Nox_xxx_inventoryServPlace_4F36F0 = func(obj, it *server.Object, a3, a4 int) bool {
		calls = append(calls, "place", ref(obj), ref(it), a3, a4)
		return placed
	}
	t.Cleanup(func() { Nox_xxx_inventoryServPlace_4F36F0 = oldPlace })
	oldCan := Nox_xxx_playerClassCanUseItem_57B3D0
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(item *server.Object, cl player.Class) bool {
		v := len(canUse) != 0 && canUse[0]
		if len(canUse) != 0 {
			canUse = canUse[1:]
		}
		calls = append(calls, "can", ref(item), int(cl), v)
		return v
	}
	t.Cleanup(func() { Nox_xxx_playerClassCanUseItem_57B3D0 = oldCan })
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x800, r.Uint32()}[r.IntN(3)]))
		calls, objs, testDeleted = nil, nil, testDeleted[:0]
		placed = r.IntN(2) == 0
		canUse = canUse[:0]
		for i := 0; i < 8; i++ {
			canUse = append(canUse, r.IntN(3) == 0)
		}
		snd.evs = snd.evs[:0]
		// The modifiers (of their functions of the effects at 88: the grip, the inversion, none or
		// others, never called, and their values at 96), as a table of 5 (of the effects at 2 and
		// 3 of the C code).
		mods := func() cmem {
			tbl := newCmem(t, 20)
			objs = append(objs, tbl)
			for i := 0; i < 5; i++ {
				if r.IntN(4) == 0 {
					continue
				}
				m := newCmem(t, 100)
				m.set32(88, []uint32{grip, grip, inversion, inversion, 0, 1 + r.Uint32()&0xFFFF}[r.IntN(6)])
				m.set32(96, []uint32{0, 0, 1, 2, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
				tbl.setPtr(4*i, m)
				objs = append(objs, m)
			}
			return tbl
		}
		// The inventory (at 504, of the nexts at 496) of the unit u, of up to 5 items.
		inventory := func(u cmem) []cmem {
			var items []cmem
			prev, off := u, 504
			for i, n := 0, r.IntN(6); i < n; i++ {
				it := newObject(t)
				prev.setPtr(off, it)
				prev, off = it, 496
				items = append(items, it)
				objs = append(objs, it)
			}
			return items
		}
		var ret any
		fn := r.IntN(5)
		switch fn {
		case 0:
			*calcPtr = true
			// The object (of its functions of the updates at 744 and of the collides at 696, its
			// flags at 16, its class at 8, its type, and its flags of the list at 464), and the list
			// (of its first and last).
			obj, prev := newObject(t), newObject(t)
			objs = append(objs, obj, prev)
			obj.set32(744, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			obj.set32(696, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			obj.set32(16, []uint32{0, 4, 8, 0xC, 0x40, 0x44, r.Uint32() & 0xFF}[r.IntN(7)])
			obj.set32(8, []uint32{0, 0x400000, 0x80, 0x2000, 0x4000, 0x8000, 0x8, 0x2008, r.Uint32()}[r.IntN(9)])
			obj.set16(4, types[r.IntN(len(types))])
			obj[464] = uint8(r.IntN(4))
			obj.set32(460, r.Uint32()&0xFFFF)
			first.set32(0, 0)
			last.set32(0, 0)
			if r.IntN(2) == 0 {
				prev.set32(460, 0)
				first.setPtr(0, prev)
				last.setPtr(0, prev)
			}
			v := ctest_sub_51B860((*nox_object_t)(intPtr(obj.addr(0))))
			ret = []any{v, obj[464], objs.ref(obj.u32(460)), objs.ref(prev.u32(460)), objs.ref(first.u32(0)), objs.ref(last.u32(0)), *calcPtr}
		case 1:
			// The message of the fails (of up to 63 bytes: of the private messages of 1 to 48).
			for i := range msg {
				msg[i] = 0
			}
			str := []string{"pickup.c:ObjectEquipClassFail", "pickup.c:ObjectEquipClassFail", "", "x",
				"012345678901234567890123456789012345678901234567", "0123456789012345678901234567890123456789012345678",
				"abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijk"}[r.IntN(7)]
			copy(msg, str)
			// The players (of the units of the class 4, or not, of their net codes at 36 (of 16 bits,
			// or not) and the players at 276 of their data, of their classes at 2251), of the checks
			// of the players (of no private messages), or not.
			s.Players.ResetAll()
			var units []cmem
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				u, ud := newObject(t), newCmem(t, 280)
				u.set32(8, []uint32{4, 4, 4, 0, 2, 0x404, r.Uint32() &^ 4}[r.IntN(7)])
				code := r.Uint32()
				if code&0x10000 == 0 {
					code &= 0xFFFF
				}
				u.set32(36, code)
				ud.setPtr(276, pl)
				u.setPtr(748, ud)
				pl.setPtr(2056, u)
				pl[2251] = []uint8{0, 0, 1, 1, 2, 2, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(9)]
				units = append(units, u)
				objs = append(objs, u, ud, pl)
			}
			for _, u := range units {
				if u.u32(8)&4 != 0 {
					s.Players.SetXxx((*server.Object)(u.ptr(0)), int32(r.IntN(4)/3))
				}
			}
			// The item (of the byte 2 of its class at 10, and the low byte of its type at 4).
			it := newObject(t)
			objs = append(objs, it)
			it.set32(8, r.Uint32())
			it[10] = []uint8{17, 17, 17, 16, 18, 0x91, 0x11 ^ 0x80, 1, uint8(r.Uint32())}[r.IntN(9)]
			it.set16(4, uint16(r.Uint32()))
			it[4] = []uint8{0x6A, 0x6A, 0x6B, 0x6B, 0x6D, 0x6D, 0x6C, 0x6E, 0x69, 0xEA, 0xEB, uint8(r.Uint32())}[r.IntN(12)]
			u := units[r.IntN(len(units))]
			ctest_OnLibraryNotice_420(uint32(u.addr(0)), uint32(it.addr(0)), r.Uint32(), r.Uint32())
			for _, u := range units {
				if u.u32(8)&4 != 0 {
					s.Players.SetXxx((*server.Object)(u.ptr(0)), 0)
				}
			}
			s.Players.ResetAll()
		case 2:
			// The holder (of its class at 8: of the bits 0x3001000, or none) of the modifiers (at
			// 692), and the others (not given to the effects).
			var p3 int32
			if r.IntN(8) != 0 {
				a3 := newObject(t)
				objs = append(objs, a3)
				a3.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x3001000, 0xFFFFFFFF &^ 0x3001000, 0x800,
					0x4000000, r.Uint32()}[r.IntN(9)])
				a3.setPtr(692, mods())
				p3 = a3.addr(0)
			}
			ret = ctest_nox_xxx_unusedCheckGripEffect_4E03F0(int32(r.Uint32()), int32(r.Uint32()), p3, int32([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		case 3:
			// The unit (of its inventory: of the items equipped of 0x100 at 16, of their classes at 8
			// (of the bits 0x13001000) and their modifiers at 692), and the other (of its owners at
			// 508, for the player of their chain, or none).
			a1 := newObject(t)
			objs = append(objs, a1)
			for _, it := range inventory(a1) {
				it.set32(16, []uint32{0, 0x100, 0x100, 0x1FF, 0xFFFFFEFF, r.Uint32()}[r.IntN(6)])
				it.set32(8, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x10000000, 0x13001000, 0x800, 0x4000000,
					0x20000000, r.Uint32()}[r.IntN(10)])
				it.setPtr(692, mods())
			}
			var p2 int32
			if r.IntN(4) != 0 {
				a2 := newObject(t)
				objs = append(objs, a2)
				o := a2
				for i, n := 0, r.IntN(3); i < n; i++ {
					ow := newObject(t)
					ow.set32(8, []uint32{0, 4, 2}[r.IntN(3)])
					o.setPtr(508, ow)
					objs = append(objs, ow)
					o = ow
				}
				p2 = a2.addr(0)
			}
			ret = ctest_nox_xxx_checkInversionEffect_4FA4F0(a1.addr(0), p2)
		default:
			// The unit (of the player at 276 of its data at 748, of its class at 2251), and its
			// inventory: of the items equipped of 0x100 at 16, of their classes at 8 (of the bits
			// 0x1001000), their subclasses at 12 (of the bits 2, 0x10000 and 0x104), and their
			// modifiers at 692 (of 4, or none).
			a1, ud, pl := newObject(t), newCmem(t, 280), newCmem(t, 2256)
			objs = append(objs, a1, ud, pl)
			pl[2251] = []uint8{0, 1, 2, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(6)]
			ud.setPtr(276, pl)
			a1.setPtr(748, ud)
			usable := false
			for _, it := range inventory(a1) {
				it.set32(16, []uint32{0, 0x100, 0x100, 0x100, 0x1FF, 0xFFFFFEFF, r.Uint32()}[r.IntN(7)])
				it.set32(8, []uint32{0, 0x1000, 0x1000000, 0x1001000, 0x2000000, 0x800, 0xFFFFFFFF &^ 0x1001000,
					r.Uint32()}[r.IntN(8)])
				it.set32(12, []uint32{0, 0, 2, 0x10000, 0x104, 0x100, 4, 0x10002, 0x10104, 0xFFFEFFFD, r.Uint32()}[r.IntN(11)])
				if it.u32(8)&0x1001000 != 0 && it.u32(16)&0x100 == 0 {
					usable = true
				}
				tbl := newCmem(t, 20)
				objs = append(objs, tbl)
				for i := 0; i < 5; i++ {
					if r.IntN(3) == 0 {
						tbl.set32(4*i, []uint32{1, 0x100, 0x80000000, r.Uint32()}[r.IntN(4)])
					}
				}
				if r.IntN(3) == 0 {
					tbl.set32(16, r.Uint32()|1)
				}
				if it.u32(12)&0x104 != 0 || r.IntN(2) == 0 {
					it.setPtr(692, tbl)
				}
			}
			// (Of no data of the unit, of no items usable: of no reads of its class.)
			if !usable && r.IntN(3) == 0 {
				a1.set32(748, 0)
			}
			ctest_sub_54CC40(a1.addr(0))
		}
		var dels []any
		for _, p := range testDeleted {
			dels = append(dels, exactRef(objs, uint32(p)))
		}
		res = append(res, fn, ret, calls, dels, nl.take(), snd.take(objs))
	}
	require.Equal(t, "faf9b07007d0ea30ed844cfff540166a5b6cfaf6", hashResults(res...))
}
