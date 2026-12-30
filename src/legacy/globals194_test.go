package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the goes of the movers, the sends of the objects of the teams (of
// their net codes), the escorts of the monsters, the flags of the roams of the groups of the
// scripts, and the checks of the frames of the client. The expected values are those of the
// original C code.

func TestMoversTeamsEscortsRoamsFrames(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	net := newTestNet(t)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "Spike", "PeriodicSpike", "Rock")
	types := []uint16{uint16(s.Types.IndByID("Spike")), uint16(s.Types.IndByID("PeriodicSpike")), uint16(s.Types.IndByID("Rock"))}
	// (Of the host: of the groups of the map.)
	setGameFlags(t, noxflags.GameHost)
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.MapGroups.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
	})
	t.Cleanup(s.Players.ResetAll)
	// The flag of the console (of its calls), of the test.
	oldCon := Nox_gui_console_flagXxx_451410
	t.Cleanup(func() { Nox_gui_console_flagXxx_451410 = oldCon })
	var conCalls, conRet int
	Nox_gui_console_flagXxx_451410 = func() int {
		conCalls++
		return conRet
	}
	// The cache of the net codes, and the list of the objects of collides or updates (of its first
	// and last).
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	// The windows (of the quit menu and at 826028), the flags of the client, the window at 1090048
	// (of its flag at 1090120), and the frame at 811920.
	wins := []cmem{
		cvar(ctestvar_nox_wnd_quitMenu_825760()).restored(t),
		cvar(ctestvar_dword_5d4594_826028()).restored(t),
	}
	flags := []cmem{
		cvar(ctestvar_dword_5d4594_1046492()).restored(t),
		cvar(ctestvar_dword_5d4594_1305684()).restored(t),
		cvar(ctestvar_dword_5d4594_1305680()).restored(t),
	}
	sel := cvar(ctestvar_dword_5d4594_1090048()).restored(t)
	selOn := cvar(ctestvar_dword_5d4594_1090120()).restored(t)
	frame := cmemmap(0x5D4594, 811920, 4).restored(t)
	// The names of the objects, and of the escorts.
	var names testMems
	for _, n := range []string{"Wolf", "map:Wolf", "a:Wolf", "Pixie", "**OWNER**"} {
		names = append(names, newCstr(t, n))
	}
	escorts := []string{"**PLAYER**", "**PLAYER**", "**PLAYER**", "**OWNER**", "**OWNER**", "Wolf", "map:Wolf",
		"Pixie", "", "**PLAYER*", "**PLAYER**x", "**OWNER", "**OWNER**\x00x", "*"}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		snd.evs = snd.evs[:0]
		s.Objs.List, s.Objs.Pending, s.Objs.UpdatableList = nil, nil, nil
		s.Players.ResetAll()
		s.MapGroups.Reset()
		var ret any
		fn := r.IntN(5)
		switch fn {
		case 0:
			// The mover (of the server, of its type), of its class at 8 (of 1, of the sounds at
			// 0x4000, and the lists), its flags at 16, its velocity at 80, its frames at 148, its
			// sync at 152, its updates at 560, its functions of the updates at 744 and of the
			// collides at 696, its flags of the lists at 464 (of its next at 460) and of the
			// updatables at 484, and its data at 748 (of the flag at 0, and the target at 8); the
			// lists (of the collides, and of the updatables, of another object or none).
			o, other, prev := newObject(t), newObject(t), newObject(t)
			ud, a2 := newCmem(t, 16), newCmem(t, 4)
			objs := testMems{o, other, prev, ud, a2}
			setObjServer(t, o, s)
			o.set16(4, types[r.IntN(len(types))])
			o.set32(8, []uint32{0, 1, 0x4000, 0x4001, 0x2000, 0x40000, 0x10000000, 0x2008, 0x8, 0x400000,
				0x400004, 0x20000000, 0x10042001, r.Uint32()}[r.IntN(14)])
			o.set32(16, []uint32{0, 0x1000000, 0x40, 0x1000040, 0x4, 0x44, 0x1000004, 0x8, r.Uint32()}[r.IntN(9)])
			o.set32(80, r.Uint32())
			o.set32(84, r.Uint32())
			o.set32(148, r.Uint32())
			o.set32(152, r.Uint32()&^1)
			for k := 0; k < 32; k++ {
				o.set32(560+4*k, r.Uint32())
			}
			o.set32(744, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			o.set32(696, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			o[464] = uint8(r.IntN(4))
			o.set32(460, r.Uint32()&0xFFFF)
			o.set32(484, []uint32{0, 0, 1}[r.IntN(3)])
			// (Of the fillers, of no Go memory: the Go code stores its pointers over them.)
			o.set32(520, uint32(ctestFillers[r.IntN(2)]))
			first.set32(0, 0)
			last.set32(0, 0)
			if r.IntN(2) == 0 {
				first.setPtr(0, prev)
				last.setPtr(0, prev)
			}
			if r.IntN(2) == 0 {
				other.set32(484, 1)
				s.Objs.UpdatableList = (*server.Object)(other.ptr(0))
			}
			for i := range ud {
				ud[i] = uint8(r.Uint32())
			}
			o.setPtr(748, ud)
			a2.set32(0, r.Uint32())
			// The target (of its own memory, or of fields of the mover or its data that the C code
			// sets before it reads it, or after).
			p2 := []unsafe.Pointer{a2.ptr(0), a2.ptr(0), a2.ptr(0), ud.ptr(0), ud.ptr(4), ud.ptr(8), o.ptr(16), o.ptr(80),
				o.ptr(84), o.ptr(152)}[r.IntN(10)]
			v := ctest_nox_xxx_moverGoTo_5124C0(o.ptr(0), p2)
			ret = []any{exactRef(objs, uint32(v)), o.u32(16), o.u32(80), o.u32(84), o.u32(152), o[560:692].clone(),
				ud.clone(), o[464], objs.ref(o.u32(460)), objs.ref(prev.u32(460)), objs.ref(first.u32(0)),
				objs.ref(last.u32(0)), objs.ref(uint32(uintptr(unsafe.Pointer(s.Objs.UpdatableList)))), snd.take(objs)}
			for _, m := range []cmem{o, other} {
				for _, off := range []int{476, 480, 484, 520} {
					ret = append(ret.([]any), objs.ref(m.u32(off)))
				}
			}
		case 1:
			// The objects of the server (of their extents at 40, flags at 16 (destroyed of 0x20) and
			// classes at 8 (monsters of 2)), of their data at 748 (of the flags of the roams at
			// 1332).
			var objs, uds testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				o := newObject(t)
				o.set32(8, []uint32{0, 2, 2, 2, 4, 0x402, r.Uint32()}[r.IntN(7)])
				o.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
				o.set32(40, uint32(r.IntN(6))|[]uint32{0, 0, 0, 0x10000}[r.IntN(4)])
				ud := newCmem(t, 1340)
				for k := 1328; k < len(ud); k++ {
					ud[k] = uint8(r.Uint32())
				}
				o.setPtr(748, ud)
				objs = append(objs, o)
				uds = append(uds, ud)
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			// The groups (of their indexes, of the same ones or not, and their kinds: of objects 0,
			// waypoints 1, walls 2, groups 3, or others), of their items (of the extents of the
			// objects, or the groups of lower indexes: of no cycles).
			for i, n := 0, r.IntN(5); i < n; i++ {
				typ := []byte{0, 0, 0, 1, 2, 3, 3, 4}[r.IntN(8)]
				ind := uint32(i)
				if i > 0 && r.IntN(4) == 0 {
					ind--
				}
				s.MapGroups.MapLoadAddGroup57C0C0("g", ind, typ)
				for j, m := 0, r.IntN(4); j < m; j++ {
					v := uint32(r.IntN(7))
					if typ == 3 {
						if ind == 0 {
							continue
						}
						v = uint32(r.IntN(int(ind)))
					}
					s.MapGroups.Sub57C130([]uint32{v, uint32(r.IntN(4))}, ind)
				}
			}
			// The stack: the group (of an index, or a random one), and the flag (its low byte).
			g := int32([]int{0, 1, 2, 3, 4, 5, r.IntN(5)}[r.IntN(7)])
			if r.IntN(10) == 0 {
				g = int32(r.Uint32())
			}
			vm.stack = append(vm.stack[:0], int32(r.Uint32()), g, int32(r.Uint32()))
			ret = []any{ctest_nox_script_SetRoamFlagGroup_515CB0(), append([]int32(nil), vm.stack...)}
			for _, ud := range uds {
				ret = append(ret.([]any), ud[1328:].clone())
			}
		case 2:
			// The cache of the net codes (of none at first), and the objects of the server (of their
			// net codes at 36, types at 4 and flags at 16).
			need.set32(0, 1)
			for i := range cache {
				cache[i] = 0
			}
			var objs testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := newObject(t)
				o.set16(4, uint16(r.Uint32()))
				o.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
				o.set32(36, uint32(r.IntN(6))|[]uint32{0, 0, 0, 0x10000, 0x80000000}[r.IntN(5)])
				objs = append(objs, o)
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			// The team (of its id at 52: a1 is at 48 of it), or none, sent to a player.
			team := newCmem(t, 60)
			for i := range team {
				team[i] = uint8(r.Uint32())
			}
			var a1 int32
			if r.IntN(8) != 0 {
				a1 = team.addr(48)
			}
			a2 := int32([]int{0, 1, 2, 31, 0x81, 255}[r.IntN(6)])
			a3 := int32(r.IntN(6)) | []int32{0, 0, 0, 0x10000, -0x80000000, 0x7FFF0000}[r.IntN(6)]
			ctest_sub_4198A0((*server.ObjectTeam)(intPtr(a1)), a2, a3)
			ret = []any{net.sent(), net.seqs.clone()}
		case 3:
			// The players (of their units at 2056, of the class 4 at 8 of the nexts, and their player
			// infos at 276 of their data at 748), of units or not.
			var all testMems
			for i, n := 0, r.IntN(5); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pl.set32(2056, 0)
				if r.IntN(5) == 0 {
					continue
				}
				u := newObject(t)
				u.set32(8, []uint32{4, 4, 4, 4, 0x404, 0, 2}[r.IntN(7)])
				ud := newCmem(t, 300)
				ud.setPtr(276, pl)
				u.setPtr(748, ud)
				pl.setPtr(2056, u)
				all = append(all, u)
			}
			// The objects of the server (of their names at 0 and flags at 16).
			var objs testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := newObject(t)
				if r.IntN(5) != 0 {
					o.setPtr(0, names[r.IntN(len(names))])
				}
				o.set32(16, []uint32{0, 0, 0x20}[r.IntN(3)])
				objs = append(objs, o)
				all = append(all, o)
			}
			h, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
			// The monster (of its owner at 508, of the objects or not, and the name of its escort at
			// 1364 of its data at 748).
			a1 := newObject(t)
			ud := newCmem(t, 1400)
			for i := 1340; i < len(ud); i++ {
				ud[i] = uint8(r.Uint32())
			}
			copy(ud[1364:], escorts[r.IntN(len(escorts))]+"\x00")
			a1.setPtr(748, ud)
			all = append(all, a1)
			switch r.IntN(3) {
			case 0:
				a1.set32(508, r.Uint32()&0xFFFF)
			case 1:
				a1.setPtr(508, all[r.IntN(len(all))])
			}
			s.Rand.Logic.Reset(r.IntN(10000))
			v := ctest_nox_xxx_monsterGetObjEscortName_546600((*server.Object)(intPtr(a1.addr(0))))
			ret = []any{exactRef(all, uint32(v)), ud[1340:].clone(), s.Rand.Logic.Index()}
		default:
			// The windows (shown of no flag 0x10 at 4, or not), or none; the flags; the window at
			// 1090048 (of its flag); the flag of the console; and the frames.
			for _, w := range wins {
				w.set32(0, 0)
				if r.IntN(5) == 0 {
					m := newCmem(t, ctestWindowSize)
					m.set32(4, []uint32{0, 0x10, 0xFFFFFFEF, 0xFFFFFFFF}[r.IntN(4)])
					w.setPtr(0, m)
				}
			}
			for _, f := range flags {
				f.set32(0, []uint32{0, 0, 0, 0, 0, 0, 0, 1, 0x80000000, 0x100}[r.IntN(10)])
			}
			sel.set32(0, 0)
			if r.IntN(3) == 0 {
				sel.setPtr(0, newCmem(t, ctestWindowSize))
			}
			selOn.set32(0, []uint32{0, 0, 1, 0x100, r.Uint32()}[r.IntN(5)])
			conCalls, conRet = 0, []int{0, 0, 0, 0, 0, 0, 0, 1, -1, 0x100}[r.IntN(10)]
			s.SetFrame([]uint32{0, 1, 2, 2, 2, 3, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)])
			f := s.Frame()
			frame.set32(0, []uint32{f - 1, f - 1, f, f + 1, f - 2, 0, 1, r.Uint32()}[r.IntN(8)])
			ret = []any{ctest_sub_436550(), frame.u32(0), conCalls}
		}
		res = append(res, fn, ret)
	}
	require.Equal(t, "fb286ce56a485d88047507a8c4f576091ff466bd", hashResults(res...))
}
