package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// Unit tests of C functions of the orients of the objects of the generation of the maps, the
// picks of the decors of the rooms and the frees of the lists of the decors, the item sets and the
// prefabs, the spawns of the generators of the monsters (of their glyphs), and the checks of the
// collides of the units. The expected values are those of the original C code.

func TestMapgenOrientsDecorsFreesSpawnsCollides(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Trigger", "BlackPowder", "TelekinesisHand", "Glyph", "Wolf")
	t.Cleanup(s.FreeObjectTypes)
	newServerObjs(t, s, 4)
	trig, bp, tk, wolf := uint32(s.Types.IndByID("Trigger")), uint32(s.Types.IndByID("BlackPowder")),
		uint32(s.Types.IndByID("TelekinesisHand")), uint32(s.Types.IndByID("Wolf"))
	// The glyphs (of an init data of 40 bytes, freed with the types).
	glyphTyp := s.Types.ByID("Glyph")
	glyphTyp.InitData, _ = alloc.Malloc(40)
	glyphTyp.InitDataSize = 40
	glyphInit := cmemAt(glyphTyp.InitData, 40)
	// The types found or not (of the map of the types by their names).
	byID := reflect.ValueOf(&s.Types).Elem().FieldByName("byID")
	idMap := reflect.NewAt(byID.Type(), unsafe.Pointer(byID.UnsafeAddr())).Elem()
	keys := map[string]reflect.Value{}
	for _, n := range []string{"trigger", "blackpowder", "telekinesishand", "glyph"} {
		keys[n] = idMap.MapIndex(reflect.ValueOf(n))
	}
	restoreTypes := func() {
		for n, v := range keys {
			idMap.SetMapIndex(reflect.ValueOf(n), v)
		}
	}
	t.Cleanup(restoreTypes)
	// The random numbers of the generation of the maps.
	tp := &testPlatform{Platform: platform.Get(), rand: func() int { return 0 }}
	platform.Set(tp)
	t.Cleanup(func() { platform.Set(tp.Platform) })
	// The angles of the directions (at 230056, and the one before it): not loaded for the tests.
	angles := cmemmap(0x587000, 230052, 40).restored(t)
	// The data of the generation of the maps (at 1549796, of its lists at 80, 88, 120, 1100 and
	// 1108), also of the rooms of the tests (of a positive address: of the default case of the
	// kinds of the rooms, of their address as a count).
	mg := cmemmap(0x5D4594, 1549796, 1120).restored(t)
	require.Positive(t, mg.addr(0))
	// The ids of the types of the collides (of the triggers, the black powders and the hands).
	idVar := cvar(ctestvar_dword_5d4594_2490508()).restored(t)
	ids := cmemmap(0x5D4594, 2490512, 8).restored(t)
	pent := uint32(uintptr(ctestfn_nox_xxx_collidePentagram_4EAB20()))
	// The spawns: their class and their list.
	spawnCls := cvar(ctestvar_nox_alloc_spawn_2386216()).restored(t)
	spawns := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	// A pointer that free rejects (odd, into memory of the tests), for the words that the C code
	// does not free: of an abort of the tests if it does.
	pad := newCmem(t, 64)
	bad := uint32(pad.addr(33))

	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		var ret any
		switch r.IntN(5) {
		case 0:
			// The object (of the class 2 or 0x80, of both, of others or none), of its data at 748
			// (of random bytes), and the direction (of the 8 and others).
			for i := 0; i < 10; i++ {
				angles.set32(4*i, r.Uint32())
			}
			var a1, ud cmem
			if r.IntN(8) != 0 {
				a1, ud = newObject(t), newCmem(t, 380)
				for i := range ud {
					ud[i] = uint8(r.Uint32())
				}
				a1.set32(8, []uint32{2, 2, 0x80, 0x80, 0x82, 0, 0x102, 0x180, 0x200, r.Uint32()}[r.IntN(10)])
				a1.setPtr(748, ud)
				a1.set32(120, r.Uint32())
				a1.set32(124, r.Uint32())
			}
			a2 := int32([]uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0xFFFFFFFF, r.Uint32()}[r.IntN(12)])
			out := []any{ctest_nox_xxx_mapGenOrientObj_527C60((*server.Object)(intPtr(addrOf(a1))), a2)}
			if a1 != nil {
				out = append(out, ud.clone(), a1.u32(120), a1.u32(124))
			}
			ret = out
		case 1:
			// The lists of the data (of none, or of up to 3 items of memory the C code frees, of
			// random bytes but their nexts), of bad pointers in the other words. The item sets have
			// counts of their lists (of none, of negative ones too) and their lists (of memory the
			// C code frees, of none or of bad pointers for the counts of 0).
			for off := 0; off < len(mg); off += 4 {
				mg.set32(off, bad)
			}
			var cnts []any
			for _, l := range []struct{ off, size, next int }{{88, 224, 220}, {120, 224, 220}, {1100, 156, 152}, {1108, 156, 152}, {80, 160, 156}} {
				var items testMems
				for i, n := 0, r.IntN(4); i < n; i++ {
					it := newOwned(l.size)
					for k := range it {
						it[k] = uint8(r.Uint32())
					}
					if l.size == 156 {
						for k := 0; k < 4; k++ {
							cnt := []uint32{0, 0, 1, 2, 0xFFFFFFFF, r.Uint32()}[r.IntN(6)]
							it.set32(136+4*k, cnt)
							if cnt != 0 {
								it.setPtr(120+4*k, newOwned(60*(1+r.IntN(3))))
							} else {
								it.set32(120+4*k, []uint32{0, bad}[r.IntN(2)])
							}
						}
					}
					items = append(items, it)
				}
				h, _ := linkList(items, l.next, -1)
				mg.set32(l.off, h)
				cnts = append(cnts, len(items))
			}
			p := ctest_sub_520D50((*mapgen.Theme)(mg.ptr(0)))
			ret = []any{cnts, p != nil}
		case 2:
			// The ids (of none, to find, of the types or of others), and the types found or not.
			switch r.IntN(3) {
			case 0:
				idVar.set32(0, 0)
				ids.set32(0, r.Uint32())
				ids.set32(4, r.Uint32())
				for _, n := range []string{"trigger", "blackpowder", "telekinesishand"} {
					if r.IntN(6) == 0 {
						idMap.SetMapIndex(reflect.ValueOf(n), reflect.Value{})
					}
				}
			case 1:
				idVar.set32(0, trig)
				ids.set32(0, bp)
				ids.set32(4, tk)
			default:
				idVar.set32(0, []uint32{trig, wolf, 0x10000 | trig, r.Uint32()}[r.IntN(4)])
				ids.set32(0, []uint32{bp, wolf, 0x10000 | bp, r.Uint32()}[r.IntN(4)])
				ids.set32(4, []uint32{tk, wolf, 0x10000 | tk, r.Uint32()}[r.IntN(4)])
			}
			// The units (of the types, of the classes and the flags of the checks, of their
			// collides of none, of the pentagrams or others, of their codes and the lists of the
			// codes of their data, and of their owners and teams), the same one in some seeds.
			var objs testMems
			for i := 0; i < 3; i++ {
				o, ud := newObject(t), newCmem(t, 2176)
				o.set16(4, uint16([]uint32{trig, bp, tk, wolf, r.Uint32()}[r.IntN(5)]))
				var cls uint32
				for _, b := range []uint32{2, 0x80, 0x400, 0x800, 0x2000, 0x4000, 0x8000} {
					if r.IntN(3) == 0 {
						cls |= b
					}
				}
				if r.IntN(10) == 0 {
					cls = r.Uint32()
				}
				o.set32(8, cls)
				var fl uint32
				for _, b := range []uint32{1, 8, 0x10, 0x400, 0x4000, 0x20000, 4, 0x10000} {
					if r.IntN(3) == 0 {
						fl |= b
					}
				}
				for _, b := range []uint32{0x20, 0x40} {
					if r.IntN(10) == 0 {
						fl |= b
					}
				}
				if r.IntN(10) == 0 {
					fl = r.Uint32()
				}
				o.set32(16, fl)
				o.set32(36, uint32(r.IntN(8)))
				o.set32(696, []uint32{0, pent, pent, pent, 0x1000 + uint32(r.IntN(0x1000))}[r.IntN(5)])
				o.setPtr(748, ud)
				ud.set8(2172, uint8(r.IntN(10)))
				for k := 0; k < 8; k++ {
					ud.set32(2140+4*k, uint32(r.IntN(8)))
				}
				o.set8(52, uint8(r.IntN(3)))
				objs = append(objs, o)
			}
			// (Of no cycles of the owners: the C code loops forever on them.)
			objs[0].setPtr(508, []cmem{nil, objs[1], objs[2]}[r.IntN(3)])
			objs[1].setPtr(508, []cmem{nil, objs[2]}[r.IntN(2)])
			objs[2].set32(508, 0)
			a1, a2 := objs[0], objs[1]
			if r.IntN(2) == 0 {
				a1, a2 = a2, a1
			}
			if r.IntN(16) == 0 {
				a2 = a1
			} else if r.IntN(2) == 0 {
				// (Of fewer of the early returns, in half of the others: of their collides, of no
				// flags 0x60, and of no flags 9 of the other unit of the class 0x80, or of one of
				// them.)
				for _, o := range []cmem{a1, a2} {
					if o.u32(696) == 0 {
						o.set32(696, []uint32{pent, 0x1000}[r.IntN(2)])
					}
					o.set32(16, o.u32(16)&^0x60)
				}
				if a1.u32(8)&0x80 != 0 {
					a2.set32(16, a2.u32(16)&^[]uint32{9, 9, 1, 8}[r.IntN(4)])
				}
				if a2.u32(8)&0x80 != 0 {
					a1.set32(16, a1.u32(16)&^[]uint32{9, 9, 1, 8}[r.IntN(4)])
				}
			}
			v := ctest_sub_548360(a1.addr(0), a2.addr(0))
			restoreTypes()
			ret = []any{v, idVar.u32(0), ids.u32(0), ids.u32(4)}
		case 3:
			// The room (of random bytes, of the kinds of the cases, or others of its address as
			// the count), of its sizes for the sizes of the decors.
			room := mg[:376]
			for i := range room {
				room[i] = uint8(r.Uint32())
			}
			kinds := []uint32{1, 2, 4, 8, 0x10, 0x20}
			deflt := r.IntN(5) == 0
			kind := kinds[r.IntN(len(kinds))]
			if deflt {
				kind = []uint32{0, 3, 0x40, 0x101, 0x80000001, r.Uint32() | 0x100}[r.IntN(6)]
			}
			room.set32(364, kind)
			size := func() uint32 {
				return []uint32{0, 1, 5, 10, 20, 0xFFFFFFFF, 0x80000000, uint32(r.IntN(30))}[r.IntN(8)]
			}
			room.set32(12, size())
			room.set32(16, size())
			// The counts of the kinds (at 8 to 28), and the decors (of their constraints, limits,
			// flags, frequencies and sizes).
			a2 := newCmem(t, 32)
			a2.set32(4, r.Uint32())
			for k := 2; k < 8; k++ {
				a2.set32(4*k, []uint32{0, 0xFFFFFFFF, 0x80000000, 1, 3, 10, 100, 0x7FFFFFFF, r.Uint32()}[r.IntN(9)])
			}
			var decors testMems
			for i, n := 0, r.IntN(6); i < n; i++ {
				d := newCmem(t, ctestDecorSize)
				for k := range d {
					d[k] = uint8(r.Uint32())
				}
				d.set8(64, []uint8{0, 0, 1, 2, 4, 8, 0x10, 0x20, 0x40, 0x3F, uint8(r.Uint32())}[r.IntN(11)])
				d.set8(65, []uint8{0, 1, 1, 2, 3, uint8(r.Uint32())}[r.IntN(6)])
				d.set8(66, []uint8{0, 0, 0, 1, uint8(r.Uint32())}[r.IntN(5)])
				d.set32(72, []uint32{0, 1, 2, 5, 100, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFFFFFFFF,
					r.Uint32() & 0x7FFFFFFF, r.Uint32()}[r.IntN(11)])
				d.set32(76, size())
				d.set32(80, size())
				decors = append(decors, d)
			}
			// The kinds of the address of the room as the count are of decors (of one at least
			// that passes the constraints, of frequencies of 0x80000000 at most): the C code loops
			// forever on the others, of the random numbers of 0 (of no count at the call of the
			// first random number, on none of them).
			if deflt && len(decors) == 0 {
				kind = kinds[r.IntN(len(kinds))]
				room.set32(364, kind)
				deflt = false
			}
			if deflt {
				ok := false
				for _, d := range decors {
					if c := d[64]; c == 0 || c&uint8(kind) != 0 {
						ok = true
					}
					d.set32(72, min(d.u32(72), 0x80000000))
				}
				if !ok {
					decors[r.IntN(len(decors))].set8(64, 0)
				}
			}
			h, _ := linkList(decors, 220, -1)
			a2.set32(0, h)
			// The random numbers (of the edges, or any), of 0 after them (of 0 only for the
			// kinds of the address of the room as the count). The others end the loops of the C
			// code (of no decor, or of none that ends the walk of the decors) by a count of the
			// kind (re-read at each pick) of 0 or below at the call of a random number (of the
			// first ones, or of the 300th).
			idx := map[uint32]int{1: 2, 2: 3, 4: 4, 8: 5, 0x10: 6, 0x20: 7}
			nrand, ncalls, pokeAt := []int{0, 1, 2, 3, 5, 100 + r.IntN(20)}[r.IntN(6)], 0, 300
			if len(decors) == 0 {
				pokeAt = 1 + r.IntN(3)
			}
			if deflt {
				nrand, pokeAt = 0, -1
			}
			poke := []uint32{0, 0xFFFFFFFF}[r.IntN(2)]
			tp.rand = func() int {
				ncalls++
				if ncalls == pokeAt {
					a2.set32(4*idx[kind], poke)
				}
				if ncalls > nrand {
					return 0
				}
				return []int{0, 1, 0x3FFF, 0x7FFE, 0x7FFF, 0x7FFF, r.IntN(0x8000)}[r.IntN(7)]
			}
			mems := append(testMems{a2}, decors...)
			p := ctest_sub_524090((*nox_mapgen_room_t)(room.ptr(0)), (*mapgen.DecorGroup)(a2.ptr(0)))
			tp.rand = func() int { return 0 }
			out := []any{mems.ref(uint32(uintptr(p))), ncalls, mems.ref(a2.u32(0))}
			for k := 1; k < 8; k++ {
				out = append(out, a2.u32(4*k))
			}
			for _, d := range decors {
				out = append(out, d[60:100].clone(), mems.ref(d.u32(220)))
			}
			ret = out
		default:
			// The spawns (of a class of 3, of 0 to 3 of them, full of 3, in its list or not).
			h := newTestClass(t, 12, 3)
			spawnCls.set32(0, uint32(uintptr(h)))
			objs := classObjects(h, r.IntN(4), 12)
			h1, _ := linkList(objs, 4, 8)
			spawns.set32(0, []uint32{h1, h1, 0}[r.IntN(3)])
			// The generator (of the count of its spawns at 86 of its data, of a byte past it).
			a1, ud1 := newObject(t), newCmem(t, 88)
			ud1.set8(86, []uint8{0, 5, 0xFF, uint8(r.Uint32())}[r.IntN(4)])
			a1.setPtr(748, ud1)
			// The monster (of no class of the players, of the flag 0x2000 at 12, of no flag
			// 0x20 at 16, of its position, of an item in its inventory or not), of its data (of
			// the words of the glyph at 2044 to 2052, and of a spawn at 2196 or not).
			a2, ud2 := newObject(t), newCmem(t, 2200)
			a2.set32(8, []uint32{2, 0, r.Uint32() &^ 4}[r.IntN(3)])
			a2.set32(12, []uint32{0x2000, 0x2000, 0, r.Uint32()}[r.IntN(4)])
			a2.set32(16, []uint32{0, r.Uint32() &^ 0x20}[r.IntN(2)])
			a2.set32(56, r.Uint32())
			a2.set32(60, r.Uint32())
			a2.setPtr(748, ud2)
			for k := 0; k < 3; k++ {
				ud2.set32(2044+4*k, []uint32{0, 0, r.Uint32()}[r.IntN(3)])
			}
			ud2.set32(2192, r.Uint32())
			ud2.set32(2196, []uint32{0, 0, 0, r.Uint32()}[r.IntN(4)])
			pre := ud2.u32(2196)
			var item cmem
			if r.IntN(2) == 0 {
				item = newObject(t)
				a2.setPtr(504, item)
			}
			// The glyphs (of the type found or not, of its init data of random bytes).
			for i := range glyphInit {
				glyphInit[i] = uint8(r.Uint32())
			}
			if r.IntN(6) == 0 {
				idMap.SetMapIndex(reflect.ValueOf("glyph"), reflect.Value{})
			}
			v := ctest_sub_50E030(a1.addr(0), a2.ptr(0))
			restoreTypes()
			mems := append(testMems{a1, a2}, objs...)
			if item != nil {
				mems = append(mems, item)
			}
			out := []any{v, ud1[86], ud1[87], ud2.u32(2192) == uint32(a1.addr(0))}
			if sp := ud2.u32(2196); pre == 0 && sp != 0 {
				spm := cmemAt(unsafe.Pointer(uintptr(sp)), 12)
				mems = append(mems, spm)
				out = append(out, mems.ref(sp), mems.ref(spm.u32(0)), mems.ref(spm.u32(4)), mems.ref(spm.u32(8)))
			} else {
				out = append(out, sp == pre)
			}
			out = append(out, mems.ref(spawns.u32(0)))
			for _, o := range objs {
				out = append(out, mems.ref(o.u32(4)), mems.ref(o.u32(8)))
			}
			if g := a2.u32(504); g != uint32(addrOf(item)) {
				gm := cmemAt(unsafe.Pointer(uintptr(g)), ctestObjectSize)
				mems = append(mems, gm)
				out = append(out, mems.ref(g), cmemAt(unsafe.Pointer(uintptr(gm.u32(692))), 40).clone())
				for _, off := range []int{492, 496, 500, 508} {
					out = append(out, mems.ref(gm.u32(off)))
				}
				if item != nil {
					out = append(out, mems.ref(item.u32(500)))
				}
				s.Objs.FreeObject((*server.Object)(unsafe.Pointer(uintptr(g))))
			}
			ret = out
		}
		res = append(res, ret)
	}
	require.Equal(t, "5b45bd458abe2bd848b20e4f2ad221e828f427dc", hashResults(res...))
}
