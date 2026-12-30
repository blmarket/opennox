package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// testCreatedAt records the calls to CreateObjectAt on testServer.
var testCreatedAt []any

func (s *testServer) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var p1, p2 uint32
	if obj != nil {
		p1 = uint32(uintptr(obj.SObj().CObj()))
	}
	if owner != nil {
		p2 = uint32(uintptr(owner.SObj().CObj()))
	}
	testCreatedAt = append(testCreatedAt, p1, p2, math.Float32bits(pt.X), math.Float32bits(pt.Y))
}

// Unit tests of C functions of the custom waypoints of the players, the spells of the magic
// entities, the values of the quests of the journal, the executions of the functions of the groups
// of the scripts, the prefabs and the objects of the generation of the maps, the normalizations of
// the vectors, the animations of the NPCs, the spawns and the counts of the monsters on screen,
// the sentries, the looks of the monsters, the sends of the phantom players and the simple objects,
// the velocities of the objects, and the rounds and the rects of the rooms. The expected values are
// those of the original C code.

func TestWaypointsSpellsQuestsGroupsMapgenAnimsSpawnsSentryNetRooms(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "PlayerWaypoint", "Zombie", "VileZombie", "Wolf")
	t.Cleanup(s.FreeObjectTypes)
	newServerObjs(t, s, 8)
	zombieInd := uint16(s.Types.IndByID("Zombie"))
	wolfInd := uint16(s.Types.IndByID("Wolf"))
	setGameFlags(t, noxflags.GameHost)
	require.NotZero(t, s.Walls.Init())
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.MapGroups.Free()
		s.Walls.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.WPs.List = nil
	})
	t.Cleanup(s.Players.ResetAll)

	// Hook Nox_xxx_unitMove_4E7010 and Nox_xxx_playerSetState_4FA020.
	var moveCalls []any
	oldMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, pos types.Pointf) {
		moveCalls = append(moveCalls, uint32(uintptr(unsafe.Pointer(a1))), math.Float32bits(pos.X), math.Float32bits(pos.Y))
	}
	t.Cleanup(func() { Nox_xxx_unitMove_4E7010 = oldMove })

	var stateCalls []any
	oldState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(a1 *server.Object, a2 server.PlayerState) bool {
		stateCalls = append(stateCalls, uint32(uintptr(unsafe.Pointer(a1))), int(a2))
		return true
	}
	t.Cleanup(func() { Nox_xxx_playerSetState_4FA020 = oldState })

	var srvMsgs []any
	var srvMsgRet bool
	oldSrvMsg := Nox_netlist_addToMsgListSrv
	Nox_netlist_addToMsgListSrv = func(ind ntype.PlayerInd, buf []byte) bool {
		srvMsgs = append(srvMsgs, int(ind), append([]byte(nil), buf...))
		return srvMsgRet
	}
	t.Cleanup(func() { Nox_netlist_addToMsgListSrv = oldSrvMsg })

	// Magic entities allocator and list.
	magicCls := cvar(ctestvar_nox_alloc_magicEnt_1569668()).restored(t)
	magicList := cvar(ctestvar_dword_5d4594_1569672()).restored(t)
	magicAlloc := newTestClass(t, 60, 4)
	magicCls.set32(0, uint32(uintptr(magicAlloc)))

	// Journal quests list and map name prefix.
	questList := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	mapPrefix := cmemmap(0x5D4594, 1570008, 132).restored(t)
	questBuf := cmemmap(0x5D4594, 1570140, 132).restored(t)
	questSep := cmemmap(0x587000, 217952, 2).restored(t)

	// Mapgen prefab index array and count, and tile/object variables.
	prefabArr := cvar(ctestvar_dword_5d4594_1599576()).restored(t)
	prefabCnt := cvar(ctestvar_dword_5d4594_1599596()).restored(t)
	mg480 := cvar(ctestvar_dword_5d4594_1599480()).restored(t)
	mg476 := cvar(ctestvar_dword_5d4594_1599476()).restored(t)
	mg396 := cvar(ctestvar_dword_5d4594_3835396()).restored(t)
	mg508 := cmemmap(0x5D4594, 1599508, 8).restored(t)
	mg540 := cvar(ctestvar_dword_5d4594_1599540()).restored(t)

	// Spawns list and onscreen monster count.
	spawnList := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	monCnt := cmemmap(0x5D4594, 2386208, 4).restored(t)
	zombieIds := cmemmap(0x5D4594, 2488532, 8).restored(t)

	// NPC anim buffer and direction vectors at 0x587000+194136 and 192088.
	npcAnimBuf := cmemmap(0x5D4594, 2487964, 16).restored(t)
	dirVecs := cmemmap(0x587000, 194136, 8*256).restored(t)
	xferLim := cvar(ctestvar_dword_587000_230092()).restored(t)
	xferDirs := cmemmap(0x587000, 192088, 8*16).restored(t)

	// Net code cache.
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	important := cmemmap(0x5D4594, 1565124, 384).restored(t)

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		nl.take()
		snd.evs = snd.evs[:0]
		moveCalls = moveCalls[:0]
		stateCalls = stateCalls[:0]
		srvMsgs = srvMsgs[:0]
		testCreatedAt = testCreatedAt[:0]
		testDeleted = testDeleted[:0]
		s.Objs.List, s.Objs.Pending, s.Objs.UpdatableList = nil, nil, nil
		s.WPs.List = nil
		s.Players.ResetAll()
		s.MapGroups.Reset()
		s.Walls.Reset()

		var ret any
		switch r.IntN(16) {
		case 0:
			// nox_xxx_playerSetCustomWP_4F79A0
			a1, ud, pi, wp := newObject(t), newCmem(t, 300), newCmem(t, 3700), newObject(t)
			mems := testMems{a1, ud, pi, wp}
			a1.setPtr(748, ud)
			ud.setPtr(276, pi)
			pi.set8(3680, []uint8{0, 0, 1, 2, 3, 4}[r.IntN(6)])
			idx := uint8(r.IntN(3))
			ud.set8(180, idx)
			pre := uint32(0)
			if r.IntN(2) == 0 {
				ud.setPtr(168+4*int(idx), wp)
				pre = uint32(wp.addr(0))
			}
			x := int32(math.Float32bits(float32(r.IntN(1000) - 500)))
			y := int32(math.Float32bits(float32(r.IntN(1000) - 500)))
			ctest_nox_xxx_playerSetCustomWP_4F79A0(a1.addr(0), x, y)
			cur := ud.u32(168 + 4*int(idx))
			var createdRef any
			if pre == 0 && cur != 0 {
				cm := cmemAt(unsafe.Pointer(uintptr(cur)), ctestObjectSize)
				mems = append(mems, cm)
				createdRef = mems.ref(cur)
			} else {
				createdRef = mems.ref(cur)
			}
			var moves, creates []any
			for i := 0; i < len(moveCalls); i += 3 {
				moves = append(moves, mems.ref(moveCalls[i].(uint32)), moveCalls[i+1], moveCalls[i+2])
			}
			for i := 0; i < len(testCreatedAt); i += 4 {
				creates = append(creates, mems.ref(testCreatedAt[i].(uint32)), mems.ref(testCreatedAt[i+1].(uint32)), testCreatedAt[i+2], testCreatedAt[i+3])
			}
			if pre == 0 && cur != 0 {
				s.Objs.FreeObject((*server.Object)(unsafe.Pointer(uintptr(cur))))
			}
			ret = []any{createdRef, moves, creates}
		case 1:
			// nox_xxx_spell_4FE680
			alloc.AsClass(magicAlloc).FreeAllObjects()
			ents := classObjects(magicAlloc, r.IntN(4), 60)
			a1 := newObject(t)
			setObjServer(t, a1, s)
			a1.set32(52, []uint32{0, 1, 2}[r.IntN(3)])
			// Position of a1: either valid in [200, 400] (so MapTraceVision succeeds) or negative (so MapTraceVision fails).
			base := float32(300.0)
			if r.IntN(4) == 0 {
				base = -100.0
			}
			a1.set32(56, math.Float32bits(base))
			a1.set32(60, math.Float32bits(base))
			var casters, uds testMems
			for _, e := range ents {
				c, ud, pi := newObject(t), newCmem(t, 280), newCmem(t, 2100)
				setObjServer(t, c, s)
				c.set32(8, []uint32{0, 2, 4, 4, 6}[r.IntN(5)])
				c.set32(52, []uint32{0, 1, 2}[r.IntN(3)])
				dx := float32([]int{0, 5, 20, 100}[r.IntN(4)])
				dy := float32([]int{0, 5, 20, 100}[r.IntN(4)])
				c.set32(56, math.Float32bits(base+dx))
				c.set32(60, math.Float32bits(base+dy))
				ud.set32(216, 0x12345678)
				ud.set8(188, 0x5A)
				pi.set8(2064, uint8(r.IntN(4)))
				ud.setPtr(276, pi)
				c.setPtr(748, ud)
				e.setPtr(4, c)
				casters = append(casters, c)
				uds = append(uds, ud)
			}
			head, _ := linkList(ents, 52, 56)
			magicList.set32(0, head)
			mems := append(testMems{a1}, ents...)
			mems = append(mems, casters...)
			a2 := float32([]int{1, 10, 50, 200}[r.IntN(4)])
			ctest_nox_xxx_spell_4FE680((*nox_object_t)(a1.ptr(0)), a2)
			var st []any
			for i := 0; i < len(stateCalls); i += 2 {
				st = append(st, mems.ref(stateCalls[i].(uint32)), stateCalls[i+1])
			}
			out := []any{mems.ref(magicList.u32(0)), freeOrder(magicAlloc, ents), st, snd.take(mems), net.sent(), nl.take()}
			for i, e := range ents {
				out = append(out, mems.ref(e.u32(52)), mems.ref(e.u32(56)), uds[i].u32(216), uds[i][188])
			}
			ret = out
		case 2:
			// sub_500770
			copy(mapPrefix, "testmap\x00")
			questSep.set16(0, uint16(':'))
			var qs testMems
			names := []string{"testmap:q1", "testmap:q2", "other:q3"}
			for i, n := 0, r.IntN(4); i < n; i++ {
				q := newCmem(t, 148)
				copy(q, names[i%len(names)]+"\x00")
				q.set32(136, math.Float32bits(float32(i*10+3)*1.5))
				qs = append(qs, q)
			}
			head, _ := linkList(qs, 140, 144)
			questList.set32(0, head)
			qname := newCstr(t, []string{"q1", "testmap:q2", "other:q3", "missing"}[r.IntN(4)])
			_ = questBuf
			ret = math.Float64bits(ctest_sub_500770(qname.ptr(0)))
		case 3:
			// nox_server_scriptExecuteFnForEachGroupObj_502670
			var objs, wps, all testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := newObject(t)
				o.set32(16, []uint32{0, 0, 0x20}[r.IntN(3)])
				o.set32(40, uint32(i+1))
				objs = append(objs, o)
				all = append(all, o)
			}
			hObj, _ := linkList(objs, ctestObjectNext, -1)
			s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(hObj)))

			var prevWP *server.Waypoint
			for i, n := 0, r.IntN(4); i < n; i++ {
				w := newCmem(t, 516)
				wp := (*server.Waypoint)(w.ptr(0))
				wp.Index = uint32(i + 1)
				if prevWP == nil {
					s.WPs.List = wp
				} else {
					prevWP.WpNext = wp
				}
				prevWP = wp
				wps = append(wps, w)
				all = append(all, w)
			}
			for i := 1; i <= 2; i++ {
				nox_xxx_mapDelWallAtPt_410430(i, i)
				if r.IntN(2) == 0 {
					wl := nox_xxx_wallCreateAt_410250(i, i)
					if wl != nil {
						all = append(all, cmemAt(wl, 32))
					}
				}
			}
			// Add child groups 10 and 11 in s.MapGroups.
			s.MapGroups.Reset()
			noxflags.SetGame(noxflags.GameHost)
			for gi := uint32(10); gi <= 11; gi++ {
				gtyp := []byte{0, 1, 2, 4}[r.IntN(4)]
				s.MapGroups.MapLoadAddGroup57C0C0("sub", gi, gtyp)
				s.MapGroups.Sub57C130([]uint32{1, 1}, gi)
			}
			var grp cmem
			if r.IntN(8) != 0 {
				grp = newCmem(t, 88)
				grp[0] = []uint8{0, 1, 2, 3, 4}[r.IntN(5)]
				var items testMems
				for i, n := 0, r.IntN(4); i < n; i++ {
					it := newCmem(t, 12)
					switch grp[0] {
					case 0, 1:
						it.set32(0, uint32(r.IntN(5)))
					case 2:
						it.set32(0, uint32(r.IntN(4)))
						it.set32(4, uint32(r.IntN(4)))
					case 3:
						it.set32(0, []uint32{9, 10, 11, 12}[r.IntN(4)])
					}
					items = append(items, it)
				}
				hIt, _ := linkList(items, 8, -1)
				grp.set32(84, hIt)
			}
			exp := int32([]int{0, 1, 2, 3}[r.IntN(4)])
			if grp != nil && r.IntN(2) == 0 {
				exp = int32(grp[0])
			}
			a4 := int32(r.Uint32())
			ctest_cb2_264_take()
			ctest_nox_server_scriptExecuteFnForEachGroupObj_502670(ptrOf(grp), exp, ctest_cb2_264(), a4)
			var cbs []any
			for _, c := range ctest_cb2_264_take() {
				cbs = append(cbs, all.ref(uint32(c[0])), c[1])
			}
			ret = cbs
		case 4:
			// sub_502E70 and sub_502EA0
			const pSize = 76
			arr := newCmem(t, 4*pSize)
			for i := 0; i < 4; i++ {
				arr.set32(i*pSize+64, math.Float32bits(float32(i*10+1)*1.25))
				arr.set32(i*pSize+68, math.Float32bits(float32(i*10+2)*2.5))
			}
			prefabArr.setPtr(0, arr)
			prefabCnt.set32(0, uint32(r.IntN(5)))
			a1 := int32([]int{-2, -1, 0, 1, 2, 3, 4, 5}[r.IntN(8)])
			ret = []any{
				math.Float64bits(ctest_sub_502E70(a1)),
				math.Float64bits(ctest_sub_502EA0(a1)),
			}
		case 5:
			// sub_503EC0
			v := []uint32{0, 1, 2, 0xFFFFFFFF}[r.IntN(4)]
			mg480.set32(0, v)
			if r.IntN(3) == 0 {
				mg396.set32(0, v^1)
			} else {
				mg396.set32(0, v)
			}
			mg476.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
			mg508.set32(0, uint32(int32(r.IntN(7000)-500)))
			mg508.set32(4, uint32(int32(r.IntN(7000)-500)))
			obj, out := newObject(t), newCmem(t, 8)
			obj.set32(56, math.Float32bits(float32(r.IntN(7000)-500)))
			obj.set32(60, math.Float32bits(float32(r.IntN(7000)-500)))
			r0 := ctest_sub_503EC0((*server.Object)(intPtr(obj.addr(0))), out.ptr(0))
			ret = []any{r0, out.clone(), obj[56:64].clone()}
		case 6:
			// sub_504910
			var nodes, objs testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				nd, o := newCmem(t, 12), newObject(t)
				o.set32(16, r.Uint32()&0x7FFFFFFF)
				o.set32(56, math.Float32bits(float32(r.IntN(1000)-500)))
				o.set32(60, math.Float32bits(float32(r.IntN(1000)-500)))
				nd.setPtr(0, o)
				nodes = append(nodes, nd)
				objs = append(objs, o)
			}
			h, _ := linkList(nodes, 4, 8)
			mg540.set32(0, h)
			a1 := int32(r.IntN(1000) - 500)
			a2 := int32(r.IntN(1000) - 500)
			r0 := ctest_sub_504910(a1, a2)
			var creates []any
			for i := 0; i < len(testCreatedAt); i += 4 {
				creates = append(creates, objs.ref(testCreatedAt[i].(uint32)), testCreatedAt[i+1], testCreatedAt[i+2], testCreatedAt[i+3])
			}
			out := []any{r0, creates}
			for _, o := range objs {
				out = append(out, o.u32(16), o.u32(56), o.u32(60))
			}
			ret = out
		case 7:
			// nox_xxx_utilNormalizeVector_509F20
			vec := newCmem(t, 8)
			fx := float32([]int{-100, -3, 1, 4, 25}[r.IntN(5)]) * 1.25
			fy := float32([]int{-50, -4, 2, 3, 12}[r.IntN(5)]) * 0.75
			vec.set32(0, math.Float32bits(fx))
			vec.set32(4, math.Float32bits(fy))
			ctest_nox_xxx_utilNormalizeVector_509F20((*float2)(vec.ptr(0)))
			ret = vec.clone()
		case 8:
			// nox_xxx_updateNPCAnimData_50A850
			_ = npcAnimBuf
			obj, ud := newTestMonster(t)
			animTab := newCmem(t, 16*64)
			for i := 0; i < 64; i++ {
				animTab[16*i+9] = []uint8{0, 1, 2, 4}[r.IntN(4)]
				animTab[16*i+10] = []uint8{0, 1, 2}[r.IntN(3)]
				animTab.set32(16*i+12, []uint32{0, 1}[r.IntN(2)])
			}
			// Keep the non-NPC branch (bit 0x10 at 12 clear) or the NPC branch with action 16, 17, or 0.
			if r.IntN(3) == 0 {
				obj.set32(12, 0x10)
				ud[544] = 0
				act := []uint32{16, 17, 0}[r.IntN(3)]
				ud.set32(552, act)
			} else {
				obj.set32(12, 0)
				ud[544] = 0
				ud.set32(552, 0)
				if r.IntN(4) != 0 {
					ud.setPtr(476, animTab)
				}
			}
			ud[480] = uint8(r.IntN(5))
			ud[481] = uint8(r.IntN(5))
			ud[482] = uint8(r.IntN(5))
			ud[483] = []uint8{0, 0, 0, 1, 2}[r.IntN(5)]
			old483 := ud[483]
			v := ctest_nox_xxx_updateNPCAnimData_50A850((*nox_object_t)(obj.ptr(0)))
			// Check whether v matches the expected low byte.
			var expByte int8
			if obj.u32(12)&0x10 != 0 && (ud.u32(552) == 16 || ud.u32(552) == 17) {
				expByte = int8(ud.u32(552))
			} else if old483 != 0 {
				expByte = int8(old483)
			} else {
				p := ctest_nox_xxx_unitNPCActionToAnim_533D00(obj.addr(0))
				expByte = int8(uintptr(p))
			}
			ret = []any{v == expByte, ud[480:484].clone()}
		case 9:
			// sub_50D8D0
			var spNodes, spObjs, units testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				nd, o := newCmem(t, 12), newObject(t)
				o.set32(56, math.Float32bits(float32(r.IntN(1500))))
				o.set32(60, math.Float32bits(float32(r.IntN(1500))))
				nd.setPtr(0, o)
				spNodes = append(spNodes, nd)
				spObjs = append(spObjs, o)
			}
			hSp, _ := linkList(spNodes, 4, 8)
			spawnList.set32(0, hSp)

			for i, n := 0, r.IntN(4); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pi.set32(4792, []uint32{0, 1, 1, 2}[r.IntN(4)])
				u, ud := newObject(t), newCmem(t, 320)
				u.set32(8, 4)
				u.set32(56, math.Float32bits(float32(r.IntN(1500))))
				u.set32(60, math.Float32bits(float32(r.IntN(1500))))
				ud.setPtr(276, pi)
				ud.set32(312, []uint32{0, 0, 1}[r.IntN(3)])
				u.setPtr(748, ud)
				pi.setPtr(2056, u)
				units = append(units, u)
			}
			ctest_sub_50D8D0()
			var dels []any
			for _, d := range testDeleted {
				dels = append(dels, spObjs.ref(uint32(d)))
			}
			ret = dels
		case 10:
			// sub_50DFB0
			zombieIds.set32(0, 0)
			zombieIds.set32(4, 0)
			monCnt.set32(0, uint32(r.IntN(10)))
			a1, a2 := newObject(t), newObject(t)
			a1.set16(4, []uint16{zombieInd, wolfInd}[r.IntN(2)])
			// sub_50DFB0 casts a1[2] (float at 8) to uint8_t and a1[4] (float at 16) to uint32_t.
			a1.set32(8, math.Float32bits(float32([]int{0, 2, 2, 6}[r.IntN(4)])))
			a1.set32(16, math.Float32bits(float32([]int{0, 0x20, 0x8000, 0x8000}[r.IntN(4)])))
			a1.set32(56, math.Float32bits(300.0))
			a1.set32(60, math.Float32bits(300.0))
			if r.IntN(3) == 0 {
				a2.set32(56, math.Float32bits(-100.0))
				a2.set32(60, math.Float32bits(-100.0))
			} else {
				a2.set32(56, math.Float32bits(305.0))
				a2.set32(60, math.Float32bits(305.0))
			}
			ctest_sub_50DFB0(a1.ptr(0), (*server.Object)(intPtr(a2.addr(0))))
			ret = monCnt.u32(0)
		case 11:
			// nox_xxx_sentry_511020
			if r.IntN(2) == 0 {
				noxflags.SetGame(4096)
			} else {
				noxflags.UnsetGame(4096)
			}
			a1, a2, beam, line, parent := newObject(t), newCmem(t, 8), newObject(t), newCmem(t, 16), newObject(t)
			mems := testMems{a1, a2, beam, line, parent}
			a1.set32(8, []uint32{0, 2, 2}[r.IntN(3)])
			a1.set32(16, []uint32{0, 0x1, 0x40, 0x10, 0x10, 0x8010}[r.IntN(6)])
			a1.set32(56, math.Float32bits(float32(r.IntN(200)+100)))
			a1.set32(60, math.Float32bits(float32(r.IntN(200)+100)))
			a1.set32(176, math.Float32bits([]float32{1.0, 50.0, 500.0}[r.IntN(3)]))
			if r.IntN(4) != 0 {
				a1.set32(556, 1)
			}
			a1.set32(716, uint32(uintptr(ctest263Callback5())))
			parent.set32(8, 4)
			beam.setPtr(508, parent)
			line.set32(0, math.Float32bits(100.0))
			line.set32(4, math.Float32bits(100.0))
			if r.IntN(3) == 0 {
				line.set32(8, math.Float32bits(105.0))
				line.set32(12, math.Float32bits(105.0))
			} else {
				line.set32(8, math.Float32bits(300.0))
				line.set32(12, math.Float32bits(300.0))
			}
			a2.setPtr(0, beam)
			a2.setPtr(4, line)
			ctest263Callback5Log()
			ctest_nox_xxx_sentry_511020(a1.addr(0), (*sentryArgs)(intPtr(a2.addr(0))))
			var cbs []any
			for _, c := range ctest263Callback5Log() {
				cbs = append(cbs, mems.ref(uint32(c[0])), mems.ref(uint32(c[1])), mems.ref(uint32(c[2])), c[3], c[4])
			}
			ret = []any{cbs, snd.take(mems)}
		case 12:
			// sub_511250
			obj := newObject(t)
			for _, off := range []int{56, 60, 156, 160} {
				obj.set32(off, math.Float32bits(float32(r.IntN(6000)-200)*0.5))
			}
			a1 := int32(r.IntN(4))
			r0 := ctest_sub_511250(a1, obj.ptr(0))
			ret = []any{r0, nl.take()}
		case 13:
			// nox_xxx_monsterLookAt_5125A0
			for i := 0; i < 16; i++ {
				dirVecs.set32(8*i, math.Float32bits(float32(i+1)*0.25))
				dirVecs.set32(8*i+4, math.Float32bits(float32(i+2)*0.5))
			}
			obj, ud := newTestMonster(t)
			setObjServer(t, obj, s)
			obj.set32(8, []uint32{0, 2, 2, 2}[r.IntN(4)])
			obj.set32(16, []uint32{0, 0, 0x8000}[r.IntN(3)])
			obj.set32(56, math.Float32bits(float32(r.IntN(500))))
			obj.set32(60, math.Float32bits(float32(r.IntN(500))))
			ud[544] = uint8(int8([]int{0, 1, 22, 23}[r.IntN(4)]))
			for i := 0; i < 24; i++ {
				ud.set32(552+24*i, []uint32{0, 1, 31}[r.IntN(3)])
				ud.set32(552+24*i+20, 0)
			}
			mems := testMems{obj, ud}
			a2 := int32([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, -1}[r.IntN(12)])
			p := ctest_nox_xxx_monsterLookAt_5125A0((*nox_object_t)(obj.ptr(0)), a2)
			ret = []any{mems.ref(uint32(uintptr(p))), ud[544], ud[552 : 552+24*24].clone()}
		case 14:
			// nox_xxx_netSendPhantomPlrMb_5187E0 and nox_xxx_netSendSimpleObj_5188A0
			need.set32(0, 1)
			for i := range cache {
				cache[i] = 0
			}
			for i := range important {
				important[i] = 0
			}
			s.SetFrame(uint32(r.IntN(20)))
			obj, ud, hp := newObject(t), newCmem(t, 200), newCmem(t, 8)
			obj.set16(4, uint16(r.Uint32()))
			obj.set32(8, []uint32{0, 1, 0x20000, 0x20001, r.Uint32()}[r.IntN(5)])
			obj.set32(12, []uint32{0, 0x10, 0x20, 0x30, r.Uint32()}[r.IntN(5)])
			obj.set32(36, uint32(r.IntN(100)+1))
			obj.set32(56, math.Float32bits(float32(r.IntN(4000))))
			obj.set32(60, math.Float32bits(float32(r.IntN(4000))))
			xferLim.set32(0, 10)
			for i := 0; i < 9; i++ {
				xferDirs.set32(8*i, uint32(int32((i%3-1)*100)))
				xferDirs.set32(8*i+4, uint32(int32((i/3-1)*100)))
			}
			obj.set16(124, uint16(r.IntN(9)))
			obj.set32(536, uint32(r.IntN(20)))
			hp.set16(0, uint16(r.IntN(100)))
			if r.IntN(4) != 0 {
				obj.setPtr(556, hp)
			}
			a1 := int32(r.IntN(4))
			ud.set16(96+2*int(a1), []uint16{hp.u16(0), uint16(r.IntN(100))}[r.IntN(2)])
			obj.setPtr(748, ud)
			srvMsgRet = r.IntN(2) == 0
			var r0 int32
			if r.IntN(2) == 0 {
				r0 = ctest_nox_xxx_netSendPhantomPlrMb_5187E0(a1, obj.addr(0))
			} else {
				r0 = ctest_nox_xxx_netSendSimpleObj_5188A0(a1, obj.addr(0))
			}
			ret = []any{r0, ud.u16(96 + 2*int(a1)), append([]any(nil), srvMsgs...), net.sent(), nl.take()}
		default:
			// sub_51B810, nox_xxx_mapGenRoundFloatToPtr_520DF0, nox_xxx_mapGenUpdateRoomRect_521850
			obj := newObject(t)
			for _, off := range []int{56, 60, 64, 68, 80, 84, 88, 92, 112, 176, 196, 200, 208, 220} {
				obj.set32(off, math.Float32bits(float32(r.IntN(400)-200)*0.5))
			}
			obj.set32(172, uint32(r.IntN(4)))
			ctest_sub_51B810((*nox_object_t)(obj.ptr(0)))

			pt, outGrid := newCmem(t, 8), newCmem(t, 8)
			pt.set32(0, math.Float32bits(float32(r.IntN(2000)-1000)*0.75))
			pt.set32(4, math.Float32bits(float32(r.IntN(2000)-1000)*0.75))
			rRound := ctest_nox_xxx_mapGenRoundFloatToPtr_520DF0((*float2)(pt.ptr(0)), (*mapgen.Int2)(outGrid.ptr(0)))

			room := newCmem(t, 376)
			for i := 0; i < 4; i++ {
				room.set32(20+4*i, math.Float32bits(float32(r.IntN(1000)-500)*0.5))
			}
			rRoom := ctest_nox_xxx_mapGenUpdateRoomRect_521850((*nox_mapgen_room_t)(room.ptr(0)))
			ret = []any{
				obj[56:100].clone(), obj[232:248].clone(),
				rRound, outGrid.clone(),
				rRoom == room.addr(0), room[20:52].clone(),
			}
		}
		res = append(res, ret)
	}
	require.Equal(t, "abe01044750412ec9d843c92945d1e908136768d", hashResults(res...))
}
