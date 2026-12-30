package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the collides of the pickups, the updates and the removes of the
// poisons, and the pickups of the foods. The expected values are those of the original C code.

func TestPoisonsPickupsBatch176(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	var (
		calls          []any
		objs           testMems
		placed, picked bool
	)
	ref := func(obj *server.Object) any {
		if obj == nil {
			return "nil"
		}
		return exactRef(objs, uint32(uintptr(unsafe.Pointer(obj))))
	}
	// (The places into the inventories and the default pickups, of the hooks: of their results.)
	oldPlace := Nox_xxx_inventoryServPlace_4F36F0
	Nox_xxx_inventoryServPlace_4F36F0 = func(obj, it *server.Object, a3, a4 int) bool {
		calls = append(calls, "place", ref(obj), ref(it), a3, a4)
		return placed
	}
	t.Cleanup(func() { Nox_xxx_inventoryServPlace_4F36F0 = oldPlace })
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
	// The table of the sounds of the foods (of 8 bytes: the flags of the subclasses, the materials
	// and the sound), not loaded for the tests.
	foods := cmemmap(0x587000, 215640, 8*8).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame([]uint32{0, 1, 30, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(6)])
		s.SetTickRate([]uint32{0, 1, 2, 3, 30, 31, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFFFFFFFF, r.Uint32()}[r.IntN(11)])
		net.reset(t, r)
		calls = nil
		placed, picked = r.IntN(3) != 0, r.IntN(3) != 0
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 0x800, 0x801, r.Uint32()}[r.IntN(5)]))
		// The players (of their units, of the class 4 and the players at 276 of their data (of
		// their flags at 240), and the player 31 (active or not, of its unit or none).
		s.Players.ResetAll()
		var units []cmem
		newUnit := func(pl cmem) cmem {
			u, ud := newObject(t), newCmem(t, 280)
			u.set32(8, 4)
			u.set32(36, []uint32{0, 5, 0x7FFF, 0x8000, r.Uint32() & 0xFFFF}[r.IntN(5)])
			u.set32(40, []uint32{0, 7, 0x8000, r.Uint32() & 0xFFFF}[r.IntN(4)])
			ud[240] = uint8(r.Uint32())
			ud.setPtr(276, pl)
			u.setPtr(748, ud)
			pl.setPtr(2056, u)
			pl.set32(3680, r.Uint32())
			pl.set16(2060, uint16(r.Uint32()))
			units = append(units, u)
			objs = append(objs, u, ud, pl)
			return u
		}
		objs = nil
		for i, n := 0, 1+r.IntN(3); i < n; i++ {
			newUnit(cmemAt(s.Players.NewRaw(100+i).C(), 4800))
		}
		p31 := cmemAt(s.Players.ByIndRaw(31).C(), 4800)
		p31[2064] = 31
		if r.IntN(4) != 0 {
			p31[2092] = 1
		}
		if r.IntN(4) != 0 {
			newUnit(p31)
		}
		// (Of the checks of the players: of no uses, and no private messages.)
		for _, u := range units {
			s.Players.SetXxx((*server.Object)(u.ptr(0)), int32(r.IntN(3)/2))
		}
		// (Of the class of the messages full, or not: of the reports failed.)
		if r.IntN(6) == 0 {
			for c := alloc.AsClass(unsafe.Pointer(uintptr(net.cls.u32(0)))); c.NewObject() != nil; {
			}
		}
		var ret any
		fn := r.IntN(4)
		switch fn {
		case 0:
			// The item (of the frame of its drop at 128, around the half of the rate of the frames,
			// of the signed shift of the rate), and the collider (of none, of a monster, a player of
			// the flag 1 at 240 of its data, or of other classes).
			a1, a2 := newObject(t), newObject(t)
			objs = append(objs, a1, a2)
			h := uint32(int32(s.TickRate()) >> 1)
			d := []uint32{0, 1, h - 1, h, h + 1, 0x3FFFFFFF, 0x40000000, 0x7FFFFFFF, 0x80000000,
				0xBFFFFFFF, 0xC0000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(13)]
			a1.set32(128, s.Frame()-d)
			p2 := a2.addr(0)
			switch r.IntN(8) {
			case 0:
				p2 = 0
			case 1, 2, 3:
				p2 = units[r.IntN(len(units))].addr(0)
			default:
				a2.set32(8, []uint32{0, 1, 2, 6, 0x10, r.Uint32() &^ 4}[r.IntN(6)])
			}
			ret = exactRef(objs, uint32(ctest_nox_xxx_collidePickup_4E8DF0(a1.addr(0), p2)))
		case 1, 2:
			// The unit (of a player, a monster or others, of its subclass at 12), of its poison at
			// 540, its health data at 556 (or none), and its owner at 508 (a player, or none).
			var a1 cmem
			cls := []uint32{2, 2, 4, 6, 0, 1, 0x10, r.Uint32() &^ 4}[r.IntN(8)]
			if cls&4 != 0 {
				a1 = units[r.IntN(len(units))]
			} else {
				a1 = newObject(t)
				a1.set32(36, uint32(r.IntN(0x10000)))
				objs = append(objs, a1)
			}
			a1.set32(8, cls)
			a1[12] = []uint8{0, 0x10, 0x80, 0x90, uint8(r.Uint32())}[r.IntN(5)]
			a1[540] = []uint8{0, 1, 2, 5, 0x7F, 0x80, 0xFE, 0xFF, uint8(r.Uint32())}[r.IntN(9)]
			var hd cmem
			if r.IntN(4) != 0 {
				hd = newCmem(t, 20)
				for i := range hd {
					hd[i] = uint8(r.Uint32())
				}
				objs = append(objs, hd)
			}
			a1.setPtr(556, hd)
			a1.set32(508, 0)
			if r.IntN(4) != 0 {
				a1.setPtr(508, units[r.IntN(len(units))])
			}
			p1 := a1.ptr(0)
			if r.IntN(10) == 0 {
				p1 = nil
			}
			if fn == 1 {
				// (Of the decrements around the poison, of the signed compares to the byte.)
				a2 := int32(int8(a1[540])) + int32([]int{0, -1, 1, -2, 2}[r.IntN(5)])
				a2 = []int32{a2, int32(a1[540]), int32(a1[540]) - 1, int32(a1[540]) + 1, 0, 1, -1, -0x80, -0x81,
					0x100, 0x101, int32(r.Uint32())}[r.IntN(12)]
				ctest_nox_xxx_updatePoison_4EE8F0((*nox_object_t)(p1), a2)
			} else {
				ctest_nox_xxx_removePoison_4EE9D0((*nox_object_t)(p1))
			}
			// (Of the flags of the players at 3680.)
			var pls []uint32
			for _, u := range units {
				pls = append(pls, cmemAt(unsafe.Pointer(uintptr(cmemAt(unsafe.Pointer(uintptr(u.u32(748))), 280).u32(276))), 4800).u32(3680))
			}
			ret = []any{wordsRefs(testMems{a1}, objs), hd.clone(), pls}
		default:
			// The picker (of a player, or others), and the food (of its subclass at 12, its flags at
			// 16, its material at 24, and its function of uses at 732).
			var a1 cmem
			if r.IntN(2) == 0 {
				a1 = units[r.IntN(len(units))]
			} else {
				a1 = newObject(t)
				a1.set32(8, []uint32{0, 1, 2, r.Uint32() &^ 4}[r.IntN(4)])
				objs = append(objs, a1)
			}
			a2 := newObject(t)
			objs = append(objs, a2)
			// (Of the high words of the subclasses and the flags of the table too.)
			bits := func() uint32 {
				return []uint32{0, 1, 4, 0x80, 0x84, 0x10000, 0x1000000, 0x80000000, 0x10084, 1 << r.IntN(32),
					r.Uint32() &^ 0xFFFF, r.Uint32()}[r.IntN(12)]
			}
			a2.set32(12, bits())
			a2[16] = []uint8{0, 0x20, uint8(r.Uint32())}[r.IntN(3)]
			a2.set16(24, uint16(bits()))
			(*server.Object)(a2.ptr(0)).Use = use
			// (The sounds of the table, up to the last of none, of their flags matching the food,
			// or not.)
			for i := range foods {
				foods[i] = 0
			}
			n := []int{0, 1, 2, 3, 5, 7}[r.IntN(6)]
			for i := 0; i <= n; i++ {
				foods.set32(8*i, bits())
				foods.set16(8*i+4, uint16(bits()))
				if i < n {
					foods.set16(8*i+6, []uint16{1, 0x7FFF, 0x8000, 0xFFFF, uint16(1 + r.IntN(0xFFFF))}[r.IntN(5)])
				}
			}
			p1, p2 := a1.addr(0), a2.addr(0)
			switch r.IntN(10) {
			case 0:
				p1 = 0
			case 1:
				p2 = 0
			}
			ret = ctest_nox_xxx_pickupFood_4F3350(p1, p2, int32([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		}
		for _, u := range units {
			s.Players.SetXxx((*server.Object)(u.ptr(0)), 0)
		}
		res = append(res, fn, ret, calls, nl.take(), net.sent())
	}
	require.Equal(t, "aaf05d2f50401ba6bff31ef6a3fc96fd5a1edfb2", hashResults(res...))
}
