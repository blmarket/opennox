package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the teams of the fewest players, the removes of the members of the
// teams (of the units of the players), the resets of the spells and of the imaginary casters, and
// the moves of the scripts to the waypoints (of the monsters and the movers). The expected values
// are those of the original C code.

func TestTeamsImaginaryCastersScriptMoves(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	setTestTypes(t, s, "Longsword", "Bow")
	types := []uint16{uint16(s.Types.IndByID("Longsword")), uint16(s.Types.IndByID("Bow"))}
	// (Of the host: of the objects of the net codes of the server.)
	setGameFlags(t, noxflags.GameHost)
	s.Spells.Dur.Init()
	t.Cleanup(func() {
		s.Spells.Dur.List = nil
		s.Spells.Dur.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
	})
	t.Cleanup(s.Players.ResetAll)
	// The imaginary caster (of its calls, of the state of the spells at them, and its result), of
	// the test.
	var (
		calls     []any
		casterRet int
	)
	magicList := cvar(ctestvar_dword_5d4594_1569672()).restored(t)
	oldCaster := Nox_setImaginaryCaster
	t.Cleanup(func() { Nox_setImaginaryCaster = oldCaster })
	Nox_setImaginaryCaster = func() int {
		n := 0
		for d := s.Spells.Dur.List; d != nil; d = d.Next {
			n++
		}
		calls = append(calls, "caster", magicList.u32(0), n)
		return casterRet
	}
	// The cache of the net codes, the type of the movers, and the class of the magic entities.
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	moverType := cvar(ctestvar_dword_5d4594_2386836()).restored(t)
	magic := cvar(ctestvar_nox_alloc_magicEnt_1569668()).restored(t)
	// The teams (of 80 bytes).
	teams := make([]cmem, len(s.Teams.Arr))
	saved := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		saved[i] = teams[i].clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	// Actions (of the idle one, conditions at 40 to 71, the dying and dead ones at 30 and 31).
	acts := []uint32{0, 1, 5, 7, 10, 25, 29, 30, 31, 39, 40, 55, 71, 72}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		s.Objs.List, s.Objs.Pending, s.Objs.UpdatableList = nil, nil, nil
		s.Players.ResetAll()
		need.set32(0, 1)
		for i := range cache {
			cache[i] = 0
		}
		for i, m := range teams {
			for j := range m {
				m[j] = 0
			}
			m[58] = uint8(i)
		}
		calls = nil
		// newObj is an object of the server (of the class cls, a type of no special monsters, a
		// team at 52 and a subclass at 12, and the bits of the players at 140 and 144), of its data
		// at 748 (of the player info pl at 276, or another one).
		newObj := func(cls uint32, pl cmem) cmem {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set32(8, cls)
			o.set16(4, types[r.IntN(len(types))])
			o.set8(52, uint8(r.IntN(3)))
			o.set32(12, []uint32{0, 0x20, r.Uint32() & 0xFFFF}[r.IntN(3)])
			o.set32(140, r.Uint32()&0xFFFF)
			o.set32(144, r.Uint32()&0xFFFF)
			ud := newCmem(t, 2200)
			o.setPtr(748, ud)
			if pl == nil {
				pl = newCmem(t, 4800)
			}
			ud.setPtr(276, pl)
			return o
		}
		var ret any
		switch r.IntN(4) {
		case 0:
			// The objects of the server (of their net codes at 36, and their teams at 48, of the ids
			// at 52), the players (of their net codes at 2060, of the objects or others; of up to 32,
			// of the same object), and the teams (of their ids at 57, activities at 64, and members
			// at 44: of the teams of the objects, of the teams of their ids or not).
			teamID := func() uint8 {
				return []uint8{0, 1, 2, 2, 3, uint8(r.Uint32())}[r.IntN(6)]
			}
			var objs testMems
			for i, n := 0, 1+r.IntN(4); i < n; i++ {
				o := newObject(t)
				o.set32(36, uint32(1+i))
				o[52] = teamID()
				objs = append(objs, o)
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			crowd := r.IntN(5) == 0
			n := r.IntN(6)
			if crowd {
				n = []int{30, 31, 31, 32, 32}[r.IntN(5)]
			}
			for i := 0; i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				switch {
				case crowd:
					pi.set32(2060, objs[0].u32(36))
				case r.IntN(4) == 0:
					pi.set32(2060, uint32(5+r.IntN(3)))
				default:
					pi.set32(2060, objs[r.IntN(len(objs))].u32(36))
				}
			}
			for i, k := 0, r.IntN(5); i < k; i++ {
				m := teams[1+r.IntN(len(teams)-1)]
				m.set32(64, []uint32{1, 1, 0x100, r.Uint32() | 1}[r.IntN(4)])
				m[57] = teamID()
				if crowd && i == 0 {
					m[57] = objs[0][52]
				}
			}
			if r.IntN(8) == 0 {
				// (Of the team 0 too: not of the firsts and nexts.)
				teams[0].set32(64, 1)
				teams[0][57] = teamID()
			}
			// (The members of the teams of the ids of the objects, of the first ones of the ids:
			// of the lists of their teams at 48.)
			for _, o := range objs {
				if r.IntN(5) == 0 {
					continue
				}
				for _, m := range teams[1:] {
					if m.u32(64) != 0 && m[57] == o[52] {
						o.set32(48, m.u32(44))
						m.setPtr(44, cmemAt(o.ptr(48), 8))
						break
					}
				}
			}
			p := uint32(uintptr(ctest_sub_4189D0()))
			k := -1
			for i, m := range teams {
				if p == uint32(m.addr(0)) {
					k = i
				}
			}
			ret = []any{k, p == 0}
		case 1:
			// The players (of their units at 2056, of the class 4 or not, or none), the items of the
			// inventories of the units (at 516, of their nexts at 512, of the classes 2 and 4 or
			// not), and the objects of the server (of the units and the items too, or not).
			var pls testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				pls = append(pls, cmemAt(s.Players.NewRaw(100+i).C(), 4800))
			}
			var units, items, objs, all testMems
			for _, pl := range pls {
				pl.set32(2056, 0)
				if r.IntN(5) == 0 {
					continue
				}
				u := newObj([]uint32{4, 4, 4, 4, 6, 2, 0x404}[r.IntN(7)], pl)
				pl.setPtr(2056, u)
				units = append(units, u)
				var prev cmem
				for i, n := 0, r.IntN(4); i < n; i++ {
					it := newObj([]uint32{0, 2, 4, 6, 0x400, 0x10, 0x402, r.Uint32() & 0xFFFF}[r.IntN(8)], []cmem{nil, pl}[r.IntN(2)])
					items = append(items, it)
					if prev == nil {
						u.setPtr(516, it)
					} else {
						prev.setPtr(512, it)
					}
					prev = it
				}
			}
			for i, n := 0, r.IntN(4); i < n; i++ {
				var pl cmem
				if len(pls) > 0 {
					pl = pls[r.IntN(len(pls))]
				}
				objs = append(objs, newObj([]uint32{0, 2, 4, 6, 0x400}[r.IntN(5)], pl))
			}
			all = append(append(append(all, units...), items...), objs...)
			var list testMems
			for _, o := range all {
				if r.IntN(3) != 0 {
					list = append(list, o)
				}
			}
			h, _ := linkList(list, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			// The members (of the teams at 48 of the units and the objects, or others; of their
			// ids at 4), in the list of the team (at 44, from the first one or not) or not.
			var cells testMems
			for _, o := range append(append(testMems{}, units...), objs...) {
				cells = append(cells, cmemAt(o.ptr(48), 8))
			}
			for i, n := 0, r.IntN(3); i < n; i++ {
				c := newCmem(t, 8)
				c[4] = uint8(r.IntN(3))
				cells = append(cells, c)
			}
			for i := len(cells) - 1; i > 0; i-- {
				j := r.IntN(i + 1)
				cells[i], cells[j] = cells[j], cells[i]
			}
			members := cells[:r.IntN(len(cells)+1)]
			for i, m := range members {
				m.set32(0, 0)
				if i+1 < len(members) {
					m.setPtr(0, members[i+1])
				}
			}
			var team cmem
			if r.IntN(10) != 0 {
				team = teams[r.IntN(len(teams))]
				if r.IntN(3) == 0 {
					team = newCmem(t, 80)
				}
				if len(members) > 0 && r.IntN(6) != 0 {
					team.setPtr(44, members[[]int{0, 0, r.IntN(len(members))}[r.IntN(3)]])
				}
			}
			// The member (none, of the list, of the units, or others).
			var a2 cmem
			switch k := r.IntN(10); {
			case k == 0:
			case k < 6 && len(members) > 0:
				a2 = members[r.IntN(len(members))]
			case k < 8 && len(units) > 0:
				a2 = cmemAt(units[r.IntN(len(units))].ptr(48), 8)
			case len(cells) > 0:
				a2 = cells[r.IntN(len(cells))]
			default:
				a2 = newCmem(t, 8)
			}
			// (Of a block in place of no team, for the refs.)
			tm := team
			if tm == nil {
				tm = newCmem(t, 4)
			}
			mems := append(testMems{tm}, all...)
			for _, c := range cells {
				if !inMems(mems, c) {
					mems = append(mems, c)
				}
			}
			p := ctest_sub_418E40(ptrOf(team), ptrOf(a2))
			var cellWords []any
			for _, c := range cells {
				cellWords = append(cellWords, mems.ref(c.u32(0)), c[4])
			}
			var bits []uint32
			for _, o := range all {
				bits = append(bits, o.u32(140), o.u32(144))
			}
			var a2v any
			if a2 != nil {
				a2v = []any{mems.ref(a2.u32(0)), a2[4]}
			}
			var head uint32
			if team != nil {
				head = mems.ref(team.u32(44))
			}
			ret = []any{exactRef(append(testMems{tm}, units...), uint32(uintptr(p))), head, cellWords, a2v, bits, net.sent()}
		case 2:
			// The duration spells (of their targets at 48: none, units of players of the class 4, or
			// others).
			s.Spells.Dur.List = nil
			s.Spells.Dur.Free()
			s.Spells.Dur.Init()
			var spells []*server.DurSpell
			var prev *server.DurSpell
			for i, n := 0, r.IntN(5); i < n; i++ {
				d := s.Spells.Dur.NewRaw()
				if r.IntN(4) != 0 {
					o := newObject(t)
					o.set32(8, []uint32{4, 4, 2, 6, 0, 0x400}[r.IntN(6)])
					d.Target48 = (*server.Object)(o.ptr(0))
				}
				d.Prev = prev
				if prev == nil {
					s.Spells.Dur.List = d
				} else {
					prev.Next = d
				}
				prev = d
				spells = append(spells, d)
			}
			// The class of the magic entities (of up to 4 of 8 bytes, of some of them allocated), or
			// none, and its list (at 1569672).
			var mc *alloc.Class
			magic.set32(0, 0)
			if r.IntN(5) != 0 {
				mc = alloc.NewClass("TestMagicEntities", 8, 4)
				magic.set32(0, uint32(uintptr(mc.UPtr())))
				for i, n := 0, r.IntN(5); i < n; i++ {
					mc.NewObject()
				}
			}
			magicList.set32(0, r.Uint32())
			// The players (of their units at 2056, of the class 4 or not, or none; of the fields of
			// their data at 748 from 184 to 220).
			var uds testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pl.set32(2056, 0)
				if r.IntN(5) == 0 {
					continue
				}
				u, ud := newObject(t), newCmem(t, 2200)
				u.set32(8, []uint32{4, 4, 4, 4, 6, 2, 0}[r.IntN(7)])
				u.setPtr(748, ud)
				ud.setPtr(276, pl)
				for k := 176; k < 228; k++ {
					ud[k] = uint8(r.Uint32())
				}
				pl.setPtr(2056, u)
				uds = append(uds, ud)
			}
			casterRet = []int{0, 0, 1, 2, -1}[r.IntN(5)]
			a1 := []int32{0, 0, 1, 1, 2, -1, int32(r.Uint32())}[r.IntN(7)]
			a2 := []int32{0, 1, 1, 2, -1, int32(r.Uint32())}[r.IntN(6)]
			v := ctest_nox_xxx_Fn_4FCAC0(a1, a2)
			var order []int
			for d := s.Spells.Dur.List; d != nil && len(order) < 10; d = d.Next {
				k := -1
				for i, d2 := range spells {
					if d == d2 {
						k = i
					}
				}
				order = append(order, k)
			}
			// (The free entities of the class, after the call.)
			free := -1
			if mc != nil {
				free = 0
				for mc.NewObject() != nil {
					free++
				}
				mc.Free()
			}
			var fields [][]byte
			for _, ud := range uds {
				fields = append(fields, ud[176:228].clone())
			}
			ret = []any{v, calls, order, free, magicList.u32(0), fields}
		default:
			// The type of the movers (at 2386836: of the types of the objects, of high bits, or of
			// none). (The types of the objects are of the ones loaded, or of the type 9 of none: the
			// Go code of the sets on of the movers reads their flags.)
			t0, t1 := uint32(types[0]), uint32(types[1])
			moverType.set32(0, []uint32{t0, t0, t1, t1, t0 | 0x10000, t1 | 0x80000000, 9}[r.IntN(7)])
			objType := func() uint16 {
				return []uint16{types[0], types[1], types[1], 7}[r.IntN(4)]
			}
			// The waypoint (of its word at 0, position at 8, and flag at 476).
			wp := newCmem(t, 480)
			wp.set32(0, r.Uint32()&0xFFFF)
			wp.set32(8, r.Uint32()&0xFFFF)
			wp.set32(12, r.Uint32()&0xFFFF)
			wp[476] = []uint8{0, 0, 1, uint8(r.Uint32())}[r.IntN(4)]
			// The object (of its type at 4, class at 8 (monsters of 2; else of 1: of no lists of the
			// collides, nor sounds), flags at 16 (of the bit 0x8000), extent at 40, and data at 748:
			// of the stack of the actions of the monsters (as of TestMonsterActionsPushPop), and
			// the place at 1332).
			obj, ud := newTestMonster(t)
			setObjServer(t, obj, s)
			obj.set16(4, objType())
			obj.set32(8, []uint32{2, 2, 2, 3, 0x402, 1, 1, 0x401}[r.IntN(8)])
			obj.set32(16, []uint32{0, 0, 0x8000, 0x80, 0x100, 0x1000000, 0x1008000, 0x7F00, 0xFF00, r.Uint32() & 0xFFFF}[r.IntN(10)])
			obj.set32(40, uint32(r.IntN(4))|[]uint32{0, 0, 0, 0x10000}[r.IntN(4)])
			obj.set32(520, uint32(ctestFillers[r.IntN(2)]))
			for i := 0; i < 24; i++ {
				ud.set32(552+24*i, acts[r.IntN(len(acts))])
				for k := 1; k < 5; k++ {
					// (Of small random words: of no addresses of the objects.)
					ud.set32(552+24*i+4*k, r.Uint32()&0xFFFF)
				}
				ud.set32(552+24*i+20, 0)
			}
			ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23}[r.IntN(9)]))
			ud[1332] = uint8(r.Uint32())
			// The objects of the server (of their types at 4, classes at 8 of 1, flags at 16, and
			// data at 748, of the extents at 32).
			var objs, datas testMems
			for i, n := 0, r.IntN(6); i < n; i++ {
				o := newObject(t)
				setObjServer(t, o, s)
				o.set16(4, objType())
				o.set32(8, []uint32{1, 1, 3, 0x401}[r.IntN(4)])
				o.set32(16, []uint32{0, 0x8000, 0x1000000, r.Uint32() & 0xFFFF}[r.IntN(4)])
				o.set32(520, uint32(ctestFillers[r.IntN(2)]))
				d := newCmem(t, 36)
				for k := range d {
					d[k] = uint8(r.Uint32())
				}
				// (Of the extent of the object, of it of other high bits, or others.)
				d.set32(32, obj.u32(40))
				switch r.IntN(5) {
				case 0:
					d.set32(32, uint32(r.IntN(4)))
				case 1:
					d.set32(32, obj.u32(40)^0x10000)
				}
				o.setPtr(748, d)
				objs = append(objs, o)
				datas = append(datas, d)
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			mems := append(append(testMems{obj, ud, wp}, objs...), datas...)
			p := uint32(uintptr(ctest_nox_server_scriptMoveTo_5123C0(obj.addr(0), wp.addr(0))))
			var words []uint32
			for i := 0; i < 24; i++ {
				for k := 0; k < 6; k++ {
					words = append(words, mems.ref(ud.u32(552+24*i+4*k)))
				}
			}
			var movers []any
			for i, o := range append(testMems{obj}, objs...) {
				movers = append(movers, o.u32(16), o.u32(80), o.u32(84), o.u32(152), mems.ref(o.u32(476)),
					mems.ref(o.u32(480)), o.u32(484), mems.ref(o.u32(520)))
				if i > 0 {
					movers = append(movers, datas[i-1].clone())
				}
			}
			ret = []any{mems.ref(p), obj[120:136].clone(), ud[544], ud[0], ud.u32(8), words, movers,
				mems.ref(uint32(uintptr(unsafe.Pointer(s.Objs.UpdatableList))))}
		}
		res = append(res, ret)
	}
	require.Equal(t, "a9243f513404602b4986ecb364ce6cf5b50eb424", hashResults(res...))
}

// inMems is whether the block c is in ms (of its start and length).
func inMems(ms testMems, c cmem) bool {
	for _, m := range ms {
		if m.addr(0) == c.addr(0) && len(m) == len(c) {
			return true
		}
	}
	return false
}
