package legacy

import (
	"image"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
	"github.com/stretchr/testify/require"
)

func (m cmem) setf32(off int, v float32) {
	m.set32(off, math.Float32bits(v))
}

func (m cmem) u8(off int) uint8 {
	return m[off]
}

func addToMap(s *server.Server, o *server.Object) {
	if o.Shape.Kind == 0 {
		o.Shape.Kind = server.ShapeKindCenter
	} else if o.Shape.Kind == server.ShapeKindCircle && o.Shape.Circle.R2 == 0 {
		o.Shape.Circle.R2 = o.Shape.Circle.R * o.Shape.Circle.R
	}
	o.ObjFlags &^= object.FlagPartitioned
	o.ObjFlags |= object.FlagActive | object.FlagEnabled
	o.NewPos = o.PosVec
	s.Map.AddObjectToIndex(o)
}

// Unit tests of Batch 271 functions in GAME5.c: monster roam AI action and dead-end waypoint
// advancement, main monster AI update, waypoint path builder wrapper, door-open wall check,
// melee target cone scan, mapgen room/corridor placement (sub_54B2D0, sub_54B810, sub_54BB20,
// sub_54BD90, sub_54BF20), weapon creation modifier/ammo setup, and elimination death scoring.

var (
	testSub50CB20    func(obj *server.Object, p *types.Pointf) *server.Waypoint
	testDetailedPath func(obj *server.Object, p *types.Pointf)
)

func (s *testServer) Sub_50CB20(obj *server.Object, p *types.Pointf) *server.Waypoint {
	if testSub50CB20 != nil {
		return testSub50CB20(obj, p)
	}
	return nil
}

func (s *testServer) Nox_xxx_creatureSetDetailedPath_50D220(obj *server.Object, p *types.Pointf) {
	if testDetailedPath != nil {
		testDetailedPath(obj, p)
	}
}

func TestRoamMainAIMapgenWeaponPlayerDeath(t *testing.T) {
	s := newTestServer(t)
	newServerObjs(t, s, 5000)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	wf := reflect.ValueOf(&s.Walls).Elem().FieldByName("defsCnt")
	*(*int)(unsafe.Pointer(wf.UnsafeAddr())) = 1
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	vm := &testScript270{testScript: &testScript{objs: make(map[int]*server.Object)}}
	var onGetServer func()
	oldSrv := GetServer
	GetServer = func() Server {
		if onGetServer != nil {
			onGetServer()
		}
		return &testScriptServer270{testServer: &testServer{s: s}, vm: vm}
	}
	t.Cleanup(func() { GetServer = oldSrv })

	oldWepHead := s.Modif.Dword_5d4594_251600
	wepMod := newCmem(t, 88)
	wepMod.set32(4, 1)   // TypeInd = 1
	wepMod.set16(52, 80) // Durability52 = 80
	s.Modif.Dword_5d4594_251600 = (*server.Modifier)(wepMod.ptr(0))

	oldSub4DB170 := Sub_4DB170
	oldSub4FC0B0 := Sub_4FC0B0
	oldInvPlace := Nox_xxx_inventoryServPlace_4F36F0
	oldCanUse := Nox_xxx_playerClassCanUseItem_57B3D0
	oldCastByUser := Nox_xxx_castSpellByUser_4FDD20
	var count4DB170, count4FC0B0 int
	Sub_4DB170 = func(a1 bool, a2 unsafe.Pointer, a3 int) { count4DB170++ }
	Sub_4FC0B0 = func(a1 *server.Object, a2 int) { count4FC0B0++ }
	Nox_xxx_inventoryServPlace_4F36F0 = func(obj, it *server.Object, a3, a4 int) bool { return true }
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(item *server.Object, cl player.Class) bool { return true }
	Nox_xxx_castSpellByUser_4FDD20 = func(a1 int, a2 *server.Object, a3 unsafe.Pointer) int { return 1 }

	s.FreeObjectTypes()
	t.Cleanup(func() {
		Sub_4DB170 = oldSub4DB170
		Sub_4FC0B0 = oldSub4FC0B0
		Nox_xxx_inventoryServPlace_4F36F0 = oldInvPlace
		Nox_xxx_playerClassCanUseItem_57B3D0 = oldCanUse
		Nox_xxx_castSpellByUser_4FDD20 = oldCastByUser
		testSub50CB20 = nil
		testDetailedPath = nil
		s.Modif.Dword_5d4594_251600 = oldWepHead
		s.FreeObjectTypes()
		s.Spells.Dur.List = nil
		s.AI.StackChanged = false
		s.Walls.ResetDefs()
		s.Walls.Free()
		s.Map.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		testDeleted, testDamages = nil, nil
	})

	for _, th := range []things.Thing{
		{Name: "Sword", Class: []things.Class{"WEAPON"}},
		{Name: "OblivionHeart", Class: []things.Class{"WEAPON"}},
		{Name: "OblivionWierdling", Class: []things.Class{"WEAPON"}},
		{Name: "OblivionOrb", Class: []things.Class{"WEAPON"}},
		{Name: "SmallToxicCloud"},
		{Name: "ToxicCloud"},
		{Name: "AnkhTradable"},
		{Name: "BarrelBreaking"},
	} {
		require.NoError(t, s.Types.ReadObjectType(&th))
	}
	for _, name := range []string{"SmallToxicCloud", "ToxicCloud"} {
		typ := s.Types.ByID(name)
		typ.UpdateData, _ = alloc.Malloc(4)
		typ.UpdateDataSize = 4
	}

	setTestSpells(t, s, spell.ID(1), spell.ID(4), spell.ID(41))
	s.Spells.DefByInd(spell.ID(1)).Def.Flags = 16

	// Direction octant table for nox_server_testTwoPointsAndDirection_4E6E50.
	cvar(ctestvar_dword_5d4594_1565628()).restored(t)
	cvar(ctestvar_dword_5d4594_1565632()).restored(t)
	cmemmap(0x5D4594, 1565636, 24).restored(t)
	cmemmap(0x5D4594, 1567708, 4).restored(t)
	dirTab := cmemmap(0x587000, 202504, 4*9*16).restored(t)
	for i := 0; i < 9*16; i++ {
		dirTab.set32(4*i, 1)
	}
	dirs := cmemmap(0x587000, 194136, 8*256).restored(t)
	dirs.setf32(0, 1.0)
	dirs.setf32(4, 0.0)

	// Tile grid for nox_xxx_tileNFromPoint_411160.
	tileGridPtr := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	tileRowPtrs := newCmem(t, 128*4)
	tileRowCells := newCmem(t, 8*44)
	for i := 0; i < 128; i++ {
		tileRowPtrs.setPtr(4*i, tileRowCells)
	}
	tileGridPtr.setPtr(0, tileRowPtrs)
	cmemmap(0x5D4594, 2598128, 32*16).restored(t)

	// Balance floats.
	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"InversionRange", 200.0},
		{"QuestDurabilityMultiplier", 2.0},
		{"DefaultAmmoAmountQuest", 30.0},
		{"DefaultAmmoAmount", 20.0},
		{"QuestStaffChargeMultiplier", 1.5},
		{"SmallToxicCloudLifetime", 2.0},
		{"ToxicCloudLifetime", 3.0},
		{"QuestGameStartingExtraLives", 3.0},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}

	// Mapgen state.
	room1616 := newCmem(t, 384)
	p2491616 := cvar(ctestvar_dword_5d4594_2491616()).restored(t)
	p2491616.setPtr(0, room1616)
	cmemmap(0x5D4594, 2491608, 24).restored(t)
	cvar(ctestvar_dword_5d4594_2487560()).restored(t)
	p2487532 := cvar(ctestvar_dword_5d4594_2487532()).restored(t)
	p2487536 := cvar(ctestvar_dword_5d4594_2487536()).restored(t)
	p2487540 := cvar(ctestvar_dword_5d4594_2487540()).restored(t)
	p2487536.set32(0, 0)
	p2487540.set32(0, 10)
	mgRowPtrs := newCmem(t, 10*4)
	mgCells := newCmem(t, 10*20)
	for i := 0; i < 10; i++ {
		mgCells.setPtr(20*i+16, room1616)
		mgRowPtrs.setPtr(4*i, mgCells)
	}
	p2487532.setPtr(0, mgRowPtrs)

	// Globals restored on cleanup.
	cvar(ctestvar_dword_5d4594_2490504()).restored(t)
	p2650652 := cvar(ctestvar_dword_5d4594_2650652()).restored(t)
	cmemmap(0x5D4594, 1096672, 4).restored(t)
	cmemmap(0x5D4594, 2489440, 12).restored(t)
	cmemmap(0x5D4594, 2489476, 1028).restored(t)
	cmemmap(0x5D4594, 2491564, 12).restored(t)
	cmemmap(0x5D4594, 2491584, 4).restored(t)
	cmemmap(0x5D4594, 2491596, 8).restored(t)
	cmemmap(0x5D4594, 2491660, 16).restored(t)
	cmemmap(0x5D4594, 2491688, 12).restored(t)
	servGamedata := cmemmap(0x5D4594, 3488, 16).restored(t)

	u1 := newObject(t)
	u2 := newObject(t)
	u3 := newObject(t)
	hu := newObject(t)
	ms := newObject(t)
	edible := newObject(t)
	wep := newObject(t)
	resetObjs := func() {
		for _, o := range []cmem{u1, u2, u3, hu, ms, edible, wep} {
			clear(o)
			setObjServer(t, o, s)
			o.set16(4, 1)
		}
	}
	resetObjs()
	u1Data := newCmem(t, 3000)
	u2Data := newCmem(t, 3000)
	huData := newCmem(t, 3000)
	msData := newCmem(t, 300)
	ud2180 := newCmem(t, 3000)
	hp1 := newCmem(t, 32)
	hp2 := newCmem(t, 32)
	_ = hp2
	def1 := newCmem(t, 256)
	sndSet := newCmem(t, 128)
	pi0 := newCmem(t, 4800)
	wp1 := newCmem(t, 520)
	wp2 := newCmem(t, 520)
	wp3 := newCmem(t, 520)
	rA := newCmem(t, 384)
	rB := newCmem(t, 384)
	mgA1 := newCmem(t, 384)
	mgA3 := newCmem(t, 384)
	ptBuf := newCmem(t, 32)
	initBuf := newCmem(t, 64)
	useBuf := newCmem(t, 128)

	var res []any

	// =========================================================================
	// 1. nox_xxx_mobActionRoam_5457E0 & nox_xxx_monsterRoamDeadEnd_545BB0
	// =========================================================================
	for seed := 0; seed < 17; seed++ {
		resetObjs()
		clear(u1Data)
		clear(wp1)
		clear(wp2)
		clear(wp3)
		s.Map.Init()
		s.SetTickRate(30)
		s.SetInitialFrame()
		s.SetFrame(64)
		s.Rand.Logic.Reset(1)
		noxflags.ResetGame()

		u1.set32(8, 2)
		u1.set32(16, 0x1000000)
		u1.set32(36, 1)
		u1.setf32(56, 100.0)
		u1.setf32(60, 100.0)
		u1.setPtr(748, u1Data)
		u1Data.setPtr(484, def1)
		u1Data.set8(544, 1) // AIStackInd = 1
		v8Off := 24 * (1 + 23)
		u1Data.set32(v8Off, 10)  // ACTION_ROAM
		u1Data.set8(v8Off+12, 1) // v22 = 1

		u2.set32(8, 4) // Player (enemy)
		u2.set32(16, 0x1000000)
		u2.setf32(56, 150.0)
		u2.setf32(60, 160.0)
		u2.setPtr(748, u2Data)
		u2Data.setPtr(276, pi0)

		wp1.setf32(8, 200.0)
		wp1.setf32(12, 200.0)
		wp1.set32(480, 1)
		wp1.set8(477, 0x81)

		wp2.setf32(8, 250.0)
		wp2.setf32(12, 250.0)
		wp2.set32(480, 1)
		wp2.set8(477, 0x81)

		testSub50CB20 = nil
		testDetailedPath = nil

		switch seed {
		case 0: // sub_5343C0 == 1 && sub_545E60 != 0 -> returns early
			u1Data.setf32(1304, 0.5) // sub_5343C0 == 1
			u1.set32(536, 60)        // Frame134 = 60 > Field129(0)
			u1.setPtr(520, u2)       // Obj130 = u2
		case 1: // sub_5343C0 == 0 && CanAttackAtWill == 1, sub_545E60 == 0; v2[1196] != 0, push 15 succeeds
			u1Data.setf32(1304, 0.8) // CanAttackAtWill == 1
			u1Data.setPtr(1196, u2)
		case 2: // CanAttackAtWill == 1, v2[1196] != 0, push 15 fails (ACTION_DEAD)
			u1Data.setf32(1304, 0.8)
			u1Data.setPtr(1196, u2)
			u1Data.set32(v8Off, 31) // ACTION_DEAD -> push returns nil
		case 3: // CanAttackAtWill == 1, v2[1196] == 0, sub_5466F0 == 0 then sub_5466F0 != 0
			u1Data.setf32(1304, 0.8)
			ctest_nox_xxx_mobActionRoam_5457E0(u1.ptr(0))
			u1Data.set8(544, 1)
			u1Data.set32(v8Off, 10)
			u1Data.set8(v8Off+12, 1)
			u1Data.set32(388, 1)
			u1Data.set32(404, 60)
		case 4: // Line 166: 0x20000, !v2[1196], buff 0, !(frame&0x1F), rand < 10, pushes succeed
			u1Data.set32(1440, 0x20000)
			u1.set32(340, 1) // buff 0
			s.Rand.Logic.Reset(3)
		case 5: // Line 166: same but ACTION_DEAD so v4, v5, v3 == nil
			u1Data.set32(1440, 0x20000)
			u1.set32(340, 1)
			u1Data.set32(v8Off, 31)
			s.Rand.Logic.Reset(3)
		case 6: // Line 166 short-circuits: 0x20000 && !v2[1196] && buff 0 && (frame&0x1F) != 0; then !wp, v22 != -128, cannot find waypoints (v3 != nil)
			u1Data.set32(1440, 0x20000)
			u1.set32(340, 1)
			s.SetFrame(65)
		case 7: // Line 166: rand >= 10; cannot find waypoints with v3 == nil (AIStack[0] == 31)
			u1Data.set32(1440, 0x20000)
			u1.set32(340, 1)
			s.Rand.Logic.Reset(0)   // randInt(0,100) >= 10
			u1Data.set32(24*23, 31) // after popping index 1, index 0 is ACTION_DEAD
		case 8: // Line 166: 0x20000 && v2[1196] != 0; sub_518740 finds wp1 (registered in s.Map)
			u1Data.set32(1440, 0x20000)
			u1Data.setPtr(1196, u2)
			wp1.set8(476, 1)
			wp1.setPtr(92, wp2)
			s.Map.Nox_xxx_waypointMapRegister_5179B0((*server.Waypoint)(wp1.ptr(0)))
		case 9: // Line 166: 0x20000 && !v2[1196] && !buff 0; v22 == -128, sub_50CB20 returns wp1
			u1Data.set32(1440, 0x20000)
			u1Data.set8(v8Off+12, 0x80)
			testSub50CB20 = func(obj *server.Object, p *types.Pointf) *server.Waypoint {
				return (*server.Waypoint)(wp1.ptr(0))
			}
		case 10: // v22 == -128, sub_50CB20 returns nil -> cannot find waypoints; also v8+4 != 0 with sub_547EE0 == 0
			u1Data.setPtr(v8Off+4, wp1)
			wp1.set32(480, 0) // sub_547EE0 == 0 -> clears v8+4 and searches
			u1Data.set8(v8Off+12, 0x80)
		case 11: // Valid wp1 at v8+4, dist > 64 with v2[8] != 0; then dist <= 64, deadEnd returns 0 (both a2[476]==0 and a2[476]!=0 with v5==0)
			u1Data.setPtr(v8Off+4, wp1)
			u1Data.set32(8, 1)
			u1Data.set32(268, 1)
			ctest_nox_xxx_mobActionRoam_5457E0(u1.ptr(0)) // dist > 64, v2[8] != 0
			wp1.setf32(8, 102.0)
			wp1.setf32(12, 102.0)
			ctest_nox_xxx_mobActionRoam_5457E0(u1.ptr(0)) // dist <= 64, a2[476] == 0
			u1Data.set8(544, 1)
			u1Data.set32(v8Off, 10)
			u1Data.set8(v8Off+12, 1)
			u1Data.setPtr(v8Off+4, wp1)
			wp1.set8(476, 1)
			wp1.set32(92, 0) // sub_545C60 returns 0, a2[476] is still 1 -> v5 == 0
		case 12: // Valid wp1 at v8+4, dist <= 64, deadEnd returns 1 (linked to wp2), v2[8] != 0, creatureActuallyMove returns 1
			u1Data.setPtr(v8Off+4, wp1)
			wp1.setf32(8, 102.0)
			wp1.setf32(12, 102.0)
			wp1.set8(476, 1)
			wp1.setPtr(92, wp2)
			wp1.set8(96, 1)
			testDetailedPath = func(obj *server.Object, p *types.Pointf) {
				u1Data.set32(8, 1)
				u1Data.set32(268, 0)
				u1Data.setf32(12, 100.0)
				u1Data.setf32(16, 100.0)
			}
		case 13: // v2[284] == 2, sub_545B60 == 0 -> no previous waypoint, gives up
			u1Data.setPtr(v8Off+4, wp1)
			u1Data.set32(8, 0)
			u1Data.set8(284, 2)
		case 14: // v2[284] == 2, sub_545B60 != 0 (wp2 in ring), deadEnd(wp2) returns 0
			u1Data.setPtr(v8Off+4, wp1)
			u1Data.set8(284, 2)
			u1Data.set32(364, 1)
			u1Data.setPtr(300, wp2)
		case 15: // v2[284] == 2, sub_545B60 != 0 (wp2 in ring), deadEnd(wp2) returns 1 (linked to wp3)
			u1Data.setPtr(v8Off+4, wp1)
			u1Data.set8(284, 2)
			u1Data.set32(364, 1)
			u1Data.setPtr(300, wp2)
			wp2.set8(476, 1)
			wp2.setPtr(92, wp3)
			wp2.set8(96, 1)
			wp3.set32(480, 1)
			wp3.set8(477, 1)
		case 16: // Direct call to nox_xxx_monsterRoamDeadEnd_545BB0 with overlapping a2 = (v4+4)-476 so second *(uint8_t*)(a2+476) is false!
			v4Addr := u1Data.addr(v8Off)
			overlapA2 := v4Addr + 4 - 476
			u1Data.set8(v8Off+4, 1) // *(uint8_t*)(overlapA2 + 476) = 1
			rDead := ctest_nox_xxx_monsterRoamDeadEnd_545BB0(u1.addr(0), overlapA2)
			res = append(res, "5BB0_overlap", rDead)
			continue
		}

		rRoam := ctest_nox_xxx_mobActionRoam_5457E0(u1.ptr(0))
		res = append(res, "5457E0", seed, rRoam != 0, u1Data.u8(544))
	}

	// =========================================================================
	// 2. nox_xxx_monsterMainAIFn_547210
	// =========================================================================
	for seed := 0; seed < 34; seed++ {
		resetObjs()
		clear(u1Data)
		clear(huData)
		clear(msData)
		clear(ud2180)
		clear(hp1)
		clear(def1)
		clear(sndSet)
		clear(pi0)
		s.Map.Init()
		s.SetTickRate(30)
		s.SetInitialFrame()
		s.SetFrame(128)
		s.Rand.Logic.Reset(1)
		noxflags.ResetGame()
		s.Players.SetHost(nil, nil)
		cmemmap(0x5D4594, 1096672, 4).set32(0, 0)
		for i := 0; i < 8; i++ {
			tileRowCells.set32(44*i+4, 0)
			tileRowCells.set32(44*i+24, 0)
		}

		u1.set32(8, 2)
		u1.set32(16, 0x1000000)
		u1.set32(36, 1)
		u1.setf32(56, 100.0)
		u1.setf32(60, 100.0)
		u1.set32(172, 2)
		u1.setf32(176, 20.0)
		u1.setPtr(556, hp1)
		u1.setPtr(748, u1Data)
		hp1.set16(0, 50)
		hp1.set16(4, 100)

		u1Data.setPtr(484, def1)
		u1Data.setPtr(488, sndSet)
		u1Data.setf32(1304, 0.5) // sub_534440 == 0, sub_5343C0 == 1
		u1Data.set8(544, 0)
		u1Data.set32(24*23, 8) // Action = 8

		u2.set32(8, 4) // Player (enemy)
		u2.set32(16, 0x1000000)
		u2.setf32(56, 130.0)
		u2.setf32(60, 100.0)
		u2.set32(172, 2)
		u2.setf32(176, 10.0)
		u2.setPtr(748, u2Data)
		u2Data.setPtr(276, pi0)

		hu.set32(8, 4)
		hu.setf32(56, 105.0)
		hu.setf32(60, 105.0)
		hu.setPtr(748, huData)
		huData.setPtr(276, pi0)
		pi0.set32(2284, 100)
		pi0.set32(2288, 100)

		switch seed {
		case 0: // v5 == 0 && ((frame + NetCode - v2[548]) & 0xF) != 0 -> returns
			u1Data.set32(24*23, 0)
		case 1: // v5 == 4 && ((frame + NetCode - v2[548]) & 0xF) != 0 -> returns
			u1Data.set32(24*23, 4)
		case 2: // v5 == 4 && ((frame + NetCode - v2[548]) & 0xF) == 0; AIStack[0] == 61, AIStackInd == 1 -> returns at line 545
			u1Data.set8(544, 1)
			u1Data.set32(24*23, 61)
			u1Data.set32(24*24, 4)
			u1.set32(36, 0)
		case 3: // AIStackInd == 1, AIStack[0] != 61 -> loop finishes; SBYTE1(v3) < 0 (FlagDead) -> returns
			u1Data.set8(544, 1)
			u1Data.set32(24*23, 1)
			u1Data.set32(24*24, 8)
			u1.set32(16, 0x8000)
		case 4: // GameFlag 2048, guiCursor != 0
			noxflags.SetGame(2048)
			cmemmap(0x5D4594, 1096672, 4).set32(0, 1)
		case 5: // GameFlag 2048, guiCursor == 0, v1[20]&0x10 == 0
			noxflags.SetGame(2048)
		case 6: // GameFlag 2048, v1[20]&0x10 != 0, HostUnit == nil
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
		case 7: // HostUnit != nil, HostUnit[16]&2 != 0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			hu.set8(16, 2)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
		case 8: // HostUnit[16]&2 == 0, checkMobAction(v1, 2) != 0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			u1Data.set32(24*23, 2)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
		case 9: // Cursor dist >= 100.0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			pi0.set32(2284, 500)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
		case 10: // Cursor dist < 100.0, findObjectAtCursor != v1 (u1 not in s.Map)
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
		case 11: // Cursor dist < 100.0, findObjectAtCursor == v1, pushes succeed, v7[71]==0, v7[70]==0, v44 != 0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
			addToMap(s, (*server.Object)(u1.ptr(0)))
		case 12: // Cursor talk: ACTION_DEAD (v12, v13, v3 == nil), v7[71] != 0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			u1Data.set32(24*23, 31)
			huData.set32(71*4, 1)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
			addToMap(s, (*server.Object)(u1.ptr(0)))
		case 13: // Cursor talk: v7[71] == 0, v7[70] != 0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			huData.set32(70*4, 1)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
			addToMap(s, (*server.Object)(u1.ptr(0)))
		case 14: // Cursor talk: v7[71] == 0, v7[70] == 0, v44 == 0
			noxflags.SetGame(2048)
			u1.set8(20, 0x10)
			u1Data.set32(488, 0)
			s.Players.SetHost(nil, (*server.Object)(hu.ptr(0)))
			addToMap(s, (*server.Object)(u1.ptr(0)))
		case 15: // Buff 3 && !action 36 (v14 != nil); Buff 29; Buff 11 && moving && !action 24 (v15, v16 != nil, v44 != 0)
			u1.set32(340, (1<<3)|(1<<11))
			u1.setf32(548, 0.0) // not moving -> skips 610
			u1Data.set8(544, 1)
			u1Data.set32(24*23, 36) // has action 36 -> skips 601
			u1Data.set32(24*24, 8)
			noxflags.SetGame(2048) // reaches 757 with buff 3 -> skips 757
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1.setf32(548, 1.0)     // moving
			u1Data.set32(24*24, 24) // has action 24 -> skips 610
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			noxflags.ResetGame()
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 8)
			u1.set32(340, (1<<3)|(1<<11)|(1<<29))
			u1.setf32(548, 1.0) // moving
		case 16: // Buff 3 && !action 36 with ACTION_DEAD (v14 == nil); Buff 11 && moving && !action 24 with ACTION_DEAD (v15, v16 == nil, v44 == 0)
			u1.set32(340, (1<<3)|(1<<11))
			u1.setf32(548, 1.0)
			u1Data.set32(24*23, 31)
			u1Data.set32(488, 0)
		case 17: // Line 609: !Buff 29 && mobCastInversion != 0 -> returns
			u1Data.set32(1440, 0x20) // monsterCanCast
			u1Data.set32(1492, 0x8000000)
			ms.set32(8, 1)
			ms.set32(12, 2)
			ms.setf32(56, 110.0)
			ms.setf32(60, 100.0)
			ms.setPtr(748, msData)
			msData.setPtr(4, u1)
			addToMap(s, (*server.Object)(ms.ptr(0)))
		case 18: // Line 628: !(frame&0xF), CanAttackAtWill, has action 4 (at index 0) and top is 8, !action 15, enemyAggro finds u2 (and other branches)
			// 18a: (frame & 0xF) != 0
			s.SetFrame(129)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 18b: !(frame & 0xF), sub_5343C0 == 0 && CanAttackAtWill == 0
			s.SetFrame(128)
			u1Data.setf32(1304, 0.2)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 18c: CanAttackAtWill == 1, checkMobAction(4) == 1, mobActionGet(v1) == 4
			u1Data.setf32(1304, 0.8)
			u1.set32(36, 0)
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 4)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 18d: mobActionGet(v1) != 4 && checkMobAction(15) != 0
			u1Data.set8(544, 1)
			u1Data.set32(24*23, 4)
			u1Data.set32(24*24, 15)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 18e: !checkMobAction(15), enemyAggro returns 0 (empty map)
			u1Data.set32(24*24, 8)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 18f: enemyAggro returns u2 with u2[8]&6 == 0 (u1 is Player, u2 is ClassMonsterGenerator)
			u1.set32(8, 6)
			u1Data.setPtr(276, pi0)
			u2.set32(8, uint32(object.ClassMonsterGenerator))
			addToMap(s, (*server.Object)(u2.ptr(0)))
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 18g: enemyAggro returns u2 with u2[8]&6 != 0
			u1.set32(8, 2)
			u2.set32(8, 4)
		case 19: // Line 647: moving, !sub_5408A0, !buff 3, !moveAttemptTime, v2[1196] != 0, v20 < v2[1356], 0x20, v2[1504] != 0, !buff 29, frame >= v2[1484], v2[1356]*0.5 > v41 -> casts spell 4 and returns
			u1.setf32(548, 1.0)
			// Test short-circuits on lines 649-657 first:
			u1Data.set32(24*23, 18) // sub_5408A0 != 0
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 8)
			u1.set32(340, 1<<3) // buff 3
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1.set32(340, 0)
			u1Data.set32(508, 110) // mobGetMoveAttemptTime != 0
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(508, 0)
			u1Data.set32(1196, 0) // v2[1196] == 0
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.setPtr(1196, u2)
			u1Data.setf32(1356, 0.0) // v20 = 0.0 >= v2[1356](0.0)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u2.setf32(56, 110.0) // v20 = -20.0 < v2[1356](0.0), then at 675 v2[1356] != 0.0 is false!
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u2.setf32(56, 130.0)
			u1Data.setf32(1356, 100.0)
			u1Data.set32(1440, 0x20)
			u1Data.set32(1504, 1)
			u1Data.set32(1484, 10)
		case 20: // Line 675: v20 < v2[1356], v2[1356]*0.5 <= v41, !action 24, v2[1356] != 0 -> pushes 28, 68, 63, 24, rand(0,1)==1, v44 != 0
			u1.setf32(548, 1.0)
			u2.setf32(56, 160.0) // dist = 60 - 30 = 30.0
			u1Data.setPtr(1196, u2)
			u1Data.setf32(1356, 40.0) // v20 = 30 < 40, 40*0.5 = 20 <= 30
			u1Data.set32(1440, 0x20)
			u1Data.set32(1504, 0)   // v2[1504] == 0
			u1Data.set32(24*23, 24) // checkMobAction(24) != 0 -> skips line 675
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 8)
			u1Data.set32(1504, 1)
			u1.set32(340, 1<<29) // buff 29 -> skips line 656
			u1Data.set32(24*23, 24)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1.set32(340, 0)
			u1Data.set32(1484, 200) // frame(128) < 200 -> skips line 657
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			for targetCall := 1; targetCall <= 12; targetCall++ {
				u1Data.set8(544, 0)
				u1Data.set32(24*23, 8)
				u1Data.setf32(1356, 40.0)
				srvCalls := 0
				onGetServer = func() {
					srvCalls++
					if srvCalls == targetCall {
						u1Data.setf32(1356, 0.0)
					}
				}
				ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			}
			onGetServer = nil
			u1Data.setf32(1356, 40.0)
			u1Data.set32(1484, 10)
			for rSeed := 0; rSeed < 5; rSeed++ {
				u1Data.set8(544, 0)
				u1Data.set32(24*23, 8)
				s.Rand.Logic.Reset(rSeed)
				ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			}
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 8)
		case 21: // Line 675: same with ACTION_DEAD (v23, v24, v25 == nil), rand(0,1)==0
			u1.setf32(548, 1.0)
			u2.setf32(56, 160.0)
			u1Data.setPtr(1196, u2)
			u1Data.setf32(1356, 40.0)
			u1Data.set32(24*23, 31)
			s.Rand.Logic.Reset(0)
		case 22: // Line 675: rand(0,1)==1, v44 == 0
			u1.setf32(548, 1.0)
			u2.setf32(56, 160.0)
			u1Data.setPtr(1196, u2)
			u1Data.setf32(1356, 40.0)
			u1Data.set32(488, 0)
			for rSeed := 0; rSeed < 5; rSeed++ {
				u1Data.set8(544, 0)
				u1Data.set32(24*23, 8)
				s.Rand.Logic.Reset(rSeed)
				ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			}
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 8)
		case 23: // Line 707: low health retreat: v42 <= v2[1336], (0x80 && flag 2048) -> pushes 14, v44 != 0
			u1.setf32(548, 1.0)
			// Test short-circuits on lines 707-712 first:
			hp1.set16(4, 0) // maxHP == 0
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			hp1.set16(4, 100)
			u1Data.set32(24*23, 6) // checkMobAction(6)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 14) // checkMobAction(14)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 8)
			u1Data.setf32(1336, 0.1) // v42(0.5) > 0.1 && !v28
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.setf32(1336, 0.6)
			u1Data.set32(1440, 0x20) // 0x20 && !buff 29 at 711; !(0x80 || v1[12]&0x80) at 715
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 8)
			u1Data.set32(1440, 0x80)
			noxflags.SetGame(2048)
		case 24: // Line 707: v28 (0x20 && buff 29), v1[12]&0x80 && !flag 2048 -> pushes 6, v44 == 0
			u1.setf32(548, 1.0)
			u1.set32(12, 0x80)
			u1.set32(340, 1<<29)
			u1Data.set32(1440, 0x20)
			u1Data.set32(488, 0)
		case 25: // Line 728: v1[12]&0x10 && v2[2056]&0x400, blockShield != 0, *v40 != 1 && *v40 != 23 (pushes 1)
			u1.set32(12, 0x10)
			u1Data.set32(2056, 0x400)
			u1.set32(696, 1)
			ms.set32(8, 1)
			ms.set32(16, uint32(object.FlagActive))
			ms.setf32(56, 150.0)
			ms.setf32(60, 100.0)
			ms.setf32(72, 150.0)
			ms.setf32(76, 100.0)
			ms.setf32(80, -10.0)
			ms.set32(696, 1)
			addToMap(s, (*server.Object)(ms.ptr(0)))
		case 26: // Line 728: same with *v40 == 1, *v40 == 23, and with ACTION_DEAD (v3 == nil)
			u1.set32(12, 0x10)
			u1Data.set32(2056, 0x400)
			u1Data.set32(24*23, 1)
			u1.set32(696, 1)
			ms.set32(8, 1)
			ms.set32(16, uint32(object.FlagActive))
			ms.setf32(56, 150.0)
			ms.setf32(60, 100.0)
			ms.setf32(72, 150.0)
			ms.setf32(76, 100.0)
			ms.setf32(80, -10.0)
			ms.set32(696, 1)
			addToMap(s, (*server.Object)(ms.ptr(0)))
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 23)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 31) // ACTION_DEAD so v3 == nil at line 735
		case 27: // Line 744: monsterHasShield, blockShield != 0, !action 21 (pushes 21), then with action 21, then with ACTION_DEAD
			u1Data.set32(1440, 4) // shield
			u1.set32(696, 1)
			ms.set32(8, 1)
			ms.set32(16, uint32(object.FlagActive))
			ms.setf32(56, 150.0)
			ms.setf32(60, 100.0)
			ms.setf32(72, 150.0)
			ms.setf32(76, 100.0)
			ms.setf32(80, -10.0)
			ms.set32(696, 1)
			addToMap(s, (*server.Object)(ms.ptr(0)))
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0))) // pushes 21
			u1Data.set8(544, 1)
			u1Data.set32(24*23, 21)
			u1Data.set32(24*24, 8)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0))) // has action 21 -> v3 != 0
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 31) // ACTION_DEAD -> v3 == nil at line 750
		case 28: // Line 756: flag 2048, def[92]&8, !action 9, blockShield != 0, checkDodgeables returns 1 (and 0 when tile==6, and with action 9, and blockShield==0)
			noxflags.SetGame(2048)
			def1.set8(92, 8)
			u1Data.set32(24*23, 9) // checkMobAction(9) != 0
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			u1Data.set32(24*23, 8)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0))) // blockShield == 0 (empty map)
			u1.set32(696, 1)
			ms.set32(8, 1)
			ms.set32(16, uint32(object.FlagActive))
			ms.setf32(56, 150.0)
			ms.setf32(60, 100.0)
			ms.setf32(72, 150.0)
			ms.setf32(76, 100.0)
			ms.setf32(80, -10.0)
			ms.set32(696, 1)
			addToMap(s, (*server.Object)(ms.ptr(0)))
			for i := 0; i < 8; i++ {
				tileRowCells.set32(44*i+4, 6) // first run: checkDodgeables returns 0
				tileRowCells.set32(44*i+24, 6)
			}
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			for i := 0; i < 8; i++ {
				tileRowCells.set32(44*i+4, 0) // second run: checkDodgeables returns 1
				tileRowCells.set32(44*i+24, 0)
			}
		case 29: // Line 771: *v30 in {7,37,8,10,24}: dist > 225 updates v2[496..504]; then dist <= 225 && frame - v2[496] > fps>>1 (FRUSTRATED with action 6 and action 15)
			u1Data.set8(544, 2)
			u1Data.set32(24*23, 6)
			u1Data.set32(24*24, 15)
			u1Data.set32(24*25, 7)
			u1Data.setf32(500, 0.0)
			u1Data.setf32(504, 0.0)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0))) // dist > 225 -> sets v2[500,504] = (100,100)
			u1Data.set32(496, 10)                                            // frame(128) - 10 = 118 > 15 -> FRUSTRATED
		case 30: // Line 778: FRUSTRATED with action 14, !action 15, rand < 33 && dodgeables == 1
			u1Data.set8(544, 1)
			u1Data.set32(24*23, 14)
			u1Data.set32(24*24, 37)
			u1Data.setf32(500, 100.0)
			u1Data.setf32(504, 100.0)
			u1Data.set32(496, 10)
			s.Rand.Logic.Reset(3)
		case 31: // Line 778: FRUSTRATED with action 24, !action 15, rand >= 33 then rand < 33 && dodgeables == 0 (tile==6) -> pushes 1 (both v35 == nil and v35 != nil)
			u1Data.set32(24*23, 24)
			u1Data.setf32(500, 100.0)
			u1Data.setf32(504, 100.0)
			u1Data.set32(496, 10)
			for i := 0; i < 8; i++ {
				tileRowCells.set32(44*i+4, 6)
				tileRowCells.set32(44*i+24, 6)
			}
			s.Rand.Logic.Reset(0) // rand >= 33
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// Stack full (AIStackInd = 23) so push 1 returns nil (v35 == nil)
			u1Data.set8(544, 23)
			u1Data.set32(24*46, 24)
			u1Data.set32(496, 10)
			s.Rand.Logic.Reset(3) // rand < 33
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// Normal stack so push 1 succeeds (v35 != nil)
			u1Data.set8(544, 0)
			u1Data.set32(24*23, 24)
			u1Data.set32(496, 10)
			s.Rand.Logic.Reset(3) // rand < 33
		case 32: // Line 804: edible search (with SubClass 0 and SubClass 0x10) and weapon morph pickup (0x20000)
			u1Data.set32(24*23, 1) // not in {7,37,8,10,24}
			u1Data.setPtr(2180, ud2180)
			ud2180.setPtr(276, pi0)
			ud2180.setPtr(292, u1Data)
			// 32a: sub_5347C0 == 0 (full health)
			hp1.set16(0, 100)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 32b: sub_5347C0 == 1, (frame & 0xF) != 0, and 0x20000 with (frame & 0xF) != 0
			hp1.set16(0, 50)
			u1Data.set32(1440, 0x20000)
			s.SetFrame(129)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 32c: (frame & 0xF) == 0, empty map -> mobSearchEdible == 0 && sub_544AE0 == 0
			s.SetFrame(128)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			// 32d: edible with SubClass 0
			u1Data.set32(1440, 0)
			edible.set32(8, 0x10) // Food
			edible.set32(12, 0)
			edible.setf32(56, 110.0)
			edible.setf32(60, 100.0)
			addToMap(s, (*server.Object)(edible.ptr(0)))
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))

			// 32e: edible with SubClass 0x10 + weapon pickup
			s.Map.Init()
			edible.set32(12, 0x10)
			edible.set32(496, 0) // not in inventory
			addToMap(s, (*server.Object)(edible.ptr(0)))
			wep.set32(8, 0x1000000) // Weapon
			wep.setf32(56, 115.0)
			wep.setf32(60, 100.0)
			addToMap(s, (*server.Object)(wep.ptr(0)))
			u1Data.set32(1440, 0x20000)
		case 33: // Remaining short-circuit branches in MainAIFn (action 10/16/17, sub_534440 == 1)
			u1.set32(12, 0x10)
			u1Data.set32(2056, 0) // v1[12]&0x10 && !(BYTE1(v29)&4) at 728
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			for _, act := range []uint32{10, 16, 17} {
				u1Data.set32(24*23, act)
				u1Data.setf32(500, 100.0)
				u1Data.setf32(504, 100.0)
				u1Data.set32(496, 120) // frame(128) - 120 <= 15
				u1.set32(12, 0x10)
				u1Data.set32(2056, 0x400)
				u1Data.set32(2060, 0x1000000) // monsterHasShield == 1 when v1[12]&0x10 != 0
				u1Data.set32(1440, 4)
				ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			}
			noxflags.SetGame(2048)    // reaches line 757 with sub_534440 == 1
			u1Data.setf32(1304, 0.01) // sub_534440 == 1
			u1Data.set32(1440, 0x20000)
			u1Data.setPtr(2180, ud2180)
			ud2180.setPtr(276, pi0)
			pi0.set8(2251, 1)
			ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
			pi0.set8(2251, 0)
			pi0.set32(4, 1)
		}

		ctest_nox_xxx_monsterMainAIFn_547210((*nox_object_t)(u1.ptr(0)))
		res = append(res, "547210", seed, u1Data.u8(544), u1Data.u32(1440))
	}

	// =========================================================================
	// 3. sub_547F20
	// =========================================================================
	resetObjs()
	clear(u1Data)
	clear(wp1)
	clear(wp2)
	u1.setPtr(748, u1Data)
	u1.setf32(56, 100.0)
	u1.setf32(60, 100.0)
	ptBuf.setf32(0, 200.0)
	ptBuf.setf32(4, 200.0)
	wp1.set32(480, 1)
	wp1.set8(484, 0x80)
	wp1.set8(476, 1)
	wp1.setPtr(92, wp2)
	wp1.set8(96, 0x80)
	wp2.set32(480, 1)
	wp2.set8(484, 0x80)

	// Case A: v3 == nil
	testSub50CB20 = func(obj *server.Object, p *types.Pointf) *server.Waypoint { return nil }
	res = append(res, "547F20_a", ctest_sub_547F20(u1.addr(0), ptBuf.ptr(0)))

	// Case B: v3 != nil, v4 == nil
	callIdx := 0
	testSub50CB20 = func(obj *server.Object, p *types.Pointf) *server.Waypoint {
		callIdx++
		if callIdx == 1 {
			return (*server.Waypoint)(wp1.ptr(0))
		}
		return nil
	}
	res = append(res, "547F20_b", ctest_sub_547F20(u1.addr(0), ptBuf.ptr(0)))

	// Case C: v3 == v4
	testSub50CB20 = func(obj *server.Object, p *types.Pointf) *server.Waypoint {
		return (*server.Waypoint)(wp1.ptr(0))
	}
	res = append(res, "547F20_c", ctest_sub_547F20(u1.addr(0), ptBuf.ptr(0)))

	// Case D: v3 != v4 -> calls BuildWaypointPath
	callIdx = 0
	testSub50CB20 = func(obj *server.Object, p *types.Pointf) *server.Waypoint {
		callIdx++
		if callIdx == 1 {
			return (*server.Waypoint)(wp1.ptr(0))
		}
		return (*server.Waypoint)(wp2.ptr(0))
	}
	res = append(res, "547F20_d", ctest_sub_547F20(u1.addr(0), ptBuf.ptr(0)))

	// =========================================================================
	// 4. sub_548100
	// =========================================================================
	wDoor := s.Walls.CreateAtGrid(image.Pt(10, 10))
	require.NotNil(t, wDoor)
	wPtr := cmemAt(wDoor.C(), 36)
	doorData := newCmem(t, 64)
	wPtr.setPtr(28, doorData)

	// No wall at (99, 99)
	ptBuf.set32(0, 99)
	ptBuf.set32(4, 99)
	ctest_sub_548100((*int2)(ptBuf.ptr(0)), (*server.Object)(intPtr(u1.addr(0))))

	// Wall at (10, 10), walk through all 5 inner conditions
	ptBuf.set32(0, 10)
	ptBuf.set32(4, 10)
	wPtr.set8(4, 0)
	ctest_sub_548100((*int2)(ptBuf.ptr(0)), (*server.Object)(intPtr(u1.addr(0)))) // v2[4]&4 == 0
	wPtr.set8(4, 4)
	u1.set32(8, 0)
	ctest_sub_548100((*int2)(ptBuf.ptr(0)), (*server.Object)(intPtr(u1.addr(0)))) // a2[8]&6 == 0
	u1.set32(8, 2)
	doorData.set8(21, 0)
	ctest_sub_548100((*int2)(ptBuf.ptr(0)), (*server.Object)(intPtr(u1.addr(0)))) // v3[21] != 1
	doorData.set8(21, 1)
	doorData.set8(20, 0)
	ctest_sub_548100((*int2)(ptBuf.ptr(0)), (*server.Object)(intPtr(u1.addr(0)))) // v3[20]&2 == 0
	doorData.set8(20, 2)
	doorData.set8(22, 9)
	ctest_sub_548100((*int2)(ptBuf.ptr(0)), (*server.Object)(intPtr(u1.addr(0)))) // opens door!
	res = append(res, "548100", doorData.u8(21), doorData.u8(22))

	// =========================================================================
	// 5. sub_5494C0
	// =========================================================================
	resetObjs()
	clear(hp1)
	u2.set32(8, 2)
	u2.set32(16, 0x1000000)
	u2.setf32(56, 100.0)
	u2.setf32(60, 100.0)
	u2.set16(124, 0) // dir 0 -> (1.0, 0.0)
	u2.setf32(176, 10.0)
	u2.setPtr(748, u2Data)
	u2Data.setPtr(484, def1)

	// 1. a2 == a1
	ctest_sub_5494C0(u2.ptr(0), u2.addr(0))
	// 2. (uint8_t)a1[4]&0x11 != 0 && (uint8_t)a1[2]&6 == 0
	u1.setf32(16, 1.0)
	u1.setf32(8, 0.0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0))
	// 3. (uint8_t)a1[4]&0x11 == 0, (uint8_t)a1[2]&6 == 0, a1[556] == 0
	u1.set32(16, 0)
	u1.set32(8, 0)
	u1.set32(556, 0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0))
	// 4. a1[556] != 0, hp[4] == 0
	u1.setPtr(556, hp1)
	hp1.set16(4, 0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0))
	// 5. hp[4] != 0, IsEnemyTo == 0 && mem[2491568] == 0
	hp1.set16(4, 10)
	u2.set32(12, 8) // SubClass 8 -> IsEnemyTo(u2, u1) == 0
	cmemmap(0x5D4594, 2491568, 4).set32(0, 0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0))
	// 6. IsEnemyTo == 0 && mem[2491568] != 0, dot <= 0.5 (behind u2)
	cmemmap(0x5D4594, 2491568, 4).set32(0, 1)
	u1.setf32(56, 50.0)
	u1.setf32(60, 100.0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0))
	// 7. (uint8_t)a1[4]&0x11 != 0 && (uint8_t)a1[2]&6 != 0, IsEnemyTo != 0 (Player), dot > 0.5, v6 >= mem[2491572] then v6 < mem[2491572]
	u2.set32(12, 0)
	u1.set32(16, 0x41880000) // 17.0f (uint8 = 17, 17&0x11 != 0) and FlagEnabled (0x1000000)
	u1.set32(8, 0x40800004)  // 4.000002f (uint8 = 4, 4&6 != 0) and ClassPlayer (4) -> IsEnemyTo(u2, u1) == 1
	u1.setPtr(748, u1Data)
	u1Data.setPtr(276, pi0)
	u1.setf32(56, 150.0)
	u1.setf32(60, 100.0)
	u1.setf32(176, 10.0)
	cmemmap(0x5D4594, 2491572, 4).setf32(0, 1.0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0)) // v6 = 30 >= 1.0
	cmemmap(0x5D4594, 2491572, 4).setf32(0, 100.0)
	ctest_sub_5494C0(u1.ptr(0), u2.addr(0)) // v6 = 30 < 100.0 -> updates 2491564
	res = append(res, "5494C0", cmemmap(0x5D4594, 2491564, 4).u32(0) == uint32(u1.addr(0)))

	// =========================================================================
	// 7. Mapgen: sub_54B2D0, sub_54B810, sub_54BB20, sub_54BD90, sub_54BF20
	// =========================================================================
	cleanMapgen := func() {
		for ctest_nox_xxx_mapGenFreeTopRoom_521A40() != nil {
		}
		for i := 0; i < 10; i++ {
			mgCells.setPtr(20*i+16, room1616)
		}
		rA.set32(216, 0)
		rB.set32(216, 0)
		mgA1.set32(216, 0)
		mgA3.set32(216, 0)
		room1616.set32(216, 0)
	}

	// Direct calls to sub_54B810, sub_54BB20, sub_54BD90, sub_54BF20 for all branches:
	// sub_54B810: v7 == 0 (collide & ok), 0 < v7 < 3, v20 <= -3, v20 >= 3
	for _, tc := range []struct {
		a3x, a3y, a4x, a4y uint32
	}{
		{5, 5, 5, 2},     // v7 == 0, collides in [0,10)
		{20, 20, 20, 15}, // v7 == 0, succeeds outside [0,10)
		{20, 20, 21, 15}, // v7 == 1 < 3 -> returns 0
		{25, 25, 20, 15}, // v20 = -5 <= 0, succeeds
		{20, 25, 25, 15}, // v20 = 5 > 0, succeeds
	} {
		ptBuf.set32(0, tc.a3x)
		ptBuf.set32(4, tc.a3y)
		ptBuf.set32(8, tc.a4x)
		ptBuf.set32(12, tc.a4y)
		r := ctest_sub_54B810((*mapgen.Room)(intPtr(rA.addr(0))), (*mapgen.Room)(intPtr(rB.addr(0))), (*mapgen.Int2)(ptBuf.ptr(0)), (*int2)(ptBuf.ptr(8)), 2)
		res = append(res, "54B810", r)
		cleanMapgen()
	}

	// sub_54BB20: v6 == 0, 0 < v6 < 3, v16 <= -3, v16 >= 3
	for _, tc := range []struct {
		a3x, a3y, a4x, a4y uint32
	}{
		{20, 20, 25, 20}, // v6 == 0
		{20, 20, 25, 21}, // v6 == 1 < 3 -> returns 0
		{20, 25, 30, 20}, // v16 = -5 <= 0
		{20, 20, 30, 25}, // v16 = 5 > 0
	} {
		ptBuf.set32(0, tc.a3x)
		ptBuf.set32(4, tc.a3y)
		ptBuf.set32(8, tc.a4x)
		ptBuf.set32(12, tc.a4y)
		r := ctest_sub_54BB20((*mapgen.Room)(intPtr(rA.addr(0))), (*mapgen.Room)(intPtr(rB.addr(0))), (*mapgen.Int2)(ptBuf.ptr(0)), (*mapgen.Int2)(ptBuf.ptr(8)), 2)
		res = append(res, "54BB20", r)
		cleanMapgen()
	}

	// sub_54BD90: a4[1] > a3[1]-a5, v8 <= 0, v8 > 0
	for _, tc := range []struct {
		a3x, a3y, a4x, a4y uint32
	}{
		{20, 20, 20, 19}, // a4[1] > 20-2 -> returns 0
		{25, 25, 20, 15}, // v8 <= 0
		{20, 25, 25, 15}, // v8 > 0
	} {
		ptBuf.set32(0, tc.a3x)
		ptBuf.set32(4, tc.a3y)
		ptBuf.set32(8, tc.a4x)
		ptBuf.set32(12, tc.a4y)
		r := ctest_sub_54BD90((*mapgen.Room)(intPtr(rA.addr(0))), (*mapgen.Room)(intPtr(rB.addr(0))), (*mapgen.Int2)(ptBuf.ptr(0)), (*mapgen.Int2)(ptBuf.ptr(8)), 2)
		res = append(res, "54BD90", r)
		cleanMapgen()
	}

	// sub_54BF20: a4[1] <= a3[1], v8-v7 <= 0, v8-v7 > 0
	for _, tc := range []struct {
		a3x, a3y, a4x, a4y uint32
	}{
		{20, 20, 20, 20}, // a4[1] <= a3[1] -> returns 0
		{25, 20, 20, 25}, // v8-v7 <= 0
		{20, 20, 25, 25}, // v8-v7 > 0
	} {
		ptBuf.set32(0, tc.a3x)
		ptBuf.set32(4, tc.a3y)
		ptBuf.set32(8, tc.a4x)
		ptBuf.set32(12, tc.a4y)
		r := ctest_sub_54BF20((*mapgen.Room)(intPtr(rA.addr(0))), (*mapgen.Room)(intPtr(rB.addr(0))), (*mapgen.Int2)(ptBuf.ptr(0)), (*mapgen.Int2)(ptBuf.ptr(8)), 2)
		res = append(res, "54BF20", r)
		cleanMapgen()
	}

	// sub_54B2D0: cover all cases (0, 1, 2, 3, default) and all loop/return paths
	mgA1.setPtr(37*4, rA)
	for a2 := int32(0); a2 <= 4; a2++ {
		if a2 == 4 {
			res = append(res, "54B2D0_def", ctest_sub_54B2D0((*mapgen.Prefab)(mgA1.ptr(0)), a2, (*mapgen.Room)(mgA3.ptr(0))))
			continue
		}
		v3Idx := (4*int(a2) + 22) * 4
		baseIdx := (4*int(a2) + 20) * 4

		// Path A: first loop succeeds on first call (outside [0,10))
		mgA1.set32(v3Idx, 2)
		mgA1.set32(baseIdx, 30)
		mgA1.set32(baseIdx+4, 30)
		mgA3.set32(4, 20)
		mgA3.set32(8, 20)
		mgA3.set32(12, 4)
		mgA3.set32(16, 4)
		res = append(res, "54B2D0_A", a2, ctest_sub_54B2D0((*mapgen.Prefab)(mgA1.ptr(0)), a2, (*mapgen.Room)(mgA3.ptr(0))))
		cleanMapgen()

		// Path B: first loop skipped (v4[3]-v3 < 0) AND second loop skipped (v4[4]-v3 < 0 or v4[3]-v3 < 0)
		mgA1.set32(v3Idx, 10)
		mgA3.set32(12, 2)
		mgA3.set32(16, 2)
		res = append(res, "54B2D0_B", a2, ctest_sub_54B2D0((*mapgen.Prefab)(mgA1.ptr(0)), a2, (*mapgen.Room)(mgA3.ptr(0))))
		cleanMapgen()

		// Path C: first loop runs all iterations (with wrap-around) and fails, second loop runs all iterations (with wrap-around) and fails
		mgA1.set32(v3Idx, 2)
		mgA1.set32(baseIdx, 1)
		if a2 == 1 {
			mgA1.set32(baseIdx+4, 5)
		} else {
			mgA1.set32(baseIdx+4, 1)
		}
		mgA3.set32(4, 2)
		mgA3.set32(8, 2)
		mgA3.set32(12, 3)
		mgA3.set32(16, 3)
		res = append(res, "54B2D0_C", a2, ctest_sub_54B2D0((*mapgen.Prefab)(mgA1.ptr(0)), a2, (*mapgen.Room)(mgA3.ptr(0))))
		cleanMapgen()

		// Path D: first loop skipped/fails, second loop 1st call succeeds
		mgA1.set32(v3Idx, 2)
		switch a2 {
		case 0:
			mgA1.set32(baseIdx, 25)
			mgA1.set32(baseIdx+4, 25)
			mgA3.set32(4, 20)
			mgA3.set32(8, 15)
			mgA3.set32(12, 1) // skip first loop
			mgA3.set32(16, 4)
		case 1:
			mgA1.set32(baseIdx, 25)
			mgA1.set32(baseIdx+4, 20)
			mgA3.set32(4, 20)
			mgA3.set32(8, 25)
			mgA3.set32(12, 1) // skip first loop
			mgA3.set32(16, 4)
		default: // a2 == 2, 3
			mgA1.set32(baseIdx, 25)
			mgA1.set32(baseIdx+4, 18)
			mgA3.set32(4, 20)
			mgA3.set32(8, 20)
			mgA3.set32(12, 2)
			mgA3.set32(16, 1) // first loop a4.field_4=20, |20-18|=2<3 fails; second loop 1st call (sub_54BD90) has 18 <= 20-2 (succeeds!)
		}
		res = append(res, "54B2D0_D", a2, ctest_sub_54B2D0((*mapgen.Prefab)(mgA1.ptr(0)), a2, (*mapgen.Room)(mgA3.ptr(0))))
		cleanMapgen()

		// Path E: second loop 1st call fails, 2nd call succeeds!
		mgA1.set32(v3Idx, 2)
		switch a2 {
		case 0:
			mgA1.set32(baseIdx, 15)
			mgA1.set32(baseIdx+4, 20)
			mgA3.set32(4, 5)
			mgA3.set32(8, 5)
			mgA3.set32(12, 6)
			mgA3.set32(16, 2)
		case 1:
			mgA1.set32(baseIdx, 15)
			mgA1.set32(baseIdx+4, 2)
			mgA3.set32(4, 5)
			mgA3.set32(8, 6)
			mgA3.set32(12, 6)
			mgA3.set32(16, 2)
		default: // a2 == 2, 3
			mgA1.set32(baseIdx, 25)
			mgA1.set32(baseIdx+4, 24)
			mgA3.set32(4, 20)
			mgA3.set32(8, 20)
			mgA3.set32(12, 2)
			mgA3.set32(16, 4) // first loop a4.field_4=22, |22-24|=2<3 fails; second loop 1st call has 24 > 20-2 (fails), 2nd call has 24 > 20+4-1=23 (succeeds!)
		}
		res = append(res, "54B2D0_E", a2, ctest_sub_54B2D0((*mapgen.Prefab)(mgA1.ptr(0)), a2, (*mapgen.Room)(mgA3.ptr(0))))
		cleanMapgen()
	}

	// =========================================================================
	// 8. nox_xxx_createWeapon_54C710
	// =========================================================================
	cmemmap(0x5D4594, 2491660, 16).set32(0, 0)
	idSword := uint16(s.Types.IndByID("Sword"))
	idHeart := uint16(s.Types.IndByID("OblivionHeart"))
	idWierd := uint16(s.Types.IndByID("OblivionWierdling"))
	wepMod.set32(4, uint32(idSword))

	for seed := 0; seed < 5; seed++ {
		resetObjs()
		clear(hp1)
		clear(initBuf)
		clear(useBuf)
		noxflags.ResetGame()
		wep.setPtr(692, initBuf)
		wep.setPtr(736, useBuf)
		useBuf.set8(108, 10)
		useBuf.set8(109, 20)

		switch seed {
		case 0: // 2491660 == 0, v3 != nil, v4 != nil, flag 4096 == 0, Sword, 0x1000000 & 0x82
			wep.set16(4, idSword)
			wep.setPtr(556, hp1)
			wep.set32(8, 0x1000000)
			wep.set32(12, 0x80)
		case 1: // 2491660 != 0, v3 != nil, v4 != nil, flag 4096 == 1, 0x1000000 & 0x82, 0x1000 & 0x40000
			noxflags.SetGame(4096)
			wep.set16(4, idSword)
			wep.setPtr(556, hp1)
			wep.set32(8, 0x1001000)
			wep.set32(12, 0x40082)
		case 2: // v3 != nil, v4 == nil, flag 4096 == 1, 0x1000000 & 0xC, 0x1000 & 0x10000 (not 0x40000)
			noxflags.SetGame(4096)
			wep.set16(4, idSword)
			wep.set32(8, 0x1001000)
			wep.set32(12, 0x10004)
		case 3: // v3 == nil, OblivionHeart, 0x1000000 & 0, flag 4096 == 1, 0x1000 & 0
			noxflags.SetGame(4096)
			wep.set16(4, idHeart)
			wep.set32(8, 0x1001000)
			wep.set32(12, 0)
		case 4: // v3 == nil, OblivionWierdling, 8 == 0, flag 4096 == 1
			noxflags.SetGame(4096)
			wep.set16(4, idWierd)
		}
		rWep := ctest_nox_xxx_createWeapon_54C710((*server.Object)(intPtr(wep.addr(0))))
		res = append(res, "54C710", seed, rWep, hp1.u16(0), useBuf.u8(0), useBuf.u8(108))
	}

	// =========================================================================
	// 9. nox_xxx_playerHandleElimDeath_54D7A0
	// =========================================================================
	teams := make([]cmem, len(s.Teams.Arr))
	savedTeams := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		savedTeams[i] = teams[i].clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, savedTeams[i])
		}
	})
	teams[1].set8(57, 1)
	teams[1].set8(58, 1)
	teams[1].set32(64, 1)
	teams[1].set32(52, 10)
	teams[2].set8(57, 2)
	teams[2].set8(58, 2)
	teams[2].set32(64, 1)
	teams[2].set32(52, 20)

	pi1 := newCmem(t, 4800)
	runElim := func(a1, a2 int32, u1Team, u2Team uint8, a2Class uint32, g2650652 uint32, zeroV9, zeroV3 bool) {
		resetObjs()
		clear(u1Data)
		clear(u2Data)
		clear(pi0)
		clear(pi1)
		noxflags.ResetGame()
		u1.set32(8, 4)
		u1.set8(52, u1Team)
		u1.setPtr(748, u1Data)
		u1Data.setPtr(276, pi0)
		pi0.set32(2136, 10)
		u2.set32(8, a2Class)
		u2.set8(52, u2Team)
		u2.setPtr(748, u2Data)
		u2Data.setPtr(276, pi1)
		pi1.set32(2136, 10)
		p2650652.set32(0, g2650652)
		if zeroV9 {
			u1.set32(748, 0)
		}
		if zeroV3 {
			if a1 == a2 {
				u1.set32(748, 0)
			} else {
				u2.set32(748, 0)
			}
		}
		if zeroV9 || zeroV3 {
			onGetServer = func() {
				if zeroV9 {
					u1.setPtr(748, u1Data)
				}
				if zeroV3 && u1Team == 0 {
					u2.setPtr(748, u2Data)
				}
			}
			if zeroV3 && u1Team != 0 {
				calls := 0
				onGetServer = func() {
					calls++
					if calls == 2 {
						if a1 == a2 {
							u1.setPtr(748, u1Data)
						} else {
							u2.setPtr(748, u2Data)
						}
					}
				}
			}
		}
		ctest_nox_xxx_playerHandleElimDeath_54D7A0(a1, a2)
		onGetServer = nil
		res = append(res, "54D7A0", pi0.u32(2136), pi0.u32(2140), pi1.u32(2136), teams[1].u32(52), teams[2].u32(52))
	}

	// a2 == a1: with/without team, p2650652 == 0 / != 0 (v3 != 0 and v3 == 0)
	runElim(u1.addr(0), u1.addr(0), 0, 0, 4, 0, false, false)
	runElim(u1.addr(0), u1.addr(0), 1, 1, 4, 1, false, false)
	runElim(u1.addr(0), u1.addr(0), 99, 99, 4, 1, false, true)
	// a2 == 0: p2650652 == 0, p2650652 != 0 (v9 != 0 and v9 == 0)
	runElim(u1.addr(0), 0, 0, 0, 4, 0, false, false)
	runElim(u1.addr(0), 0, 1, 0, 4, 1, false, false)
	runElim(u1.addr(0), 0, 99, 0, 4, 1, true, false)
	// a2 != 0, a2[8]&4 == 0
	runElim(u1.addr(0), u2.addr(0), 0, 0, 2, 1, false, false)
	// a2 != 0, a2[8]&4 != 0, v4 == v8 != 0: p2650652 == 0, (p2650652 != 0, v3 != 0), (p2650652 != 0, v3 == 0)
	runElim(u1.addr(0), u2.addr(0), 1, 1, 4, 0, false, false)
	runElim(u1.addr(0), u2.addr(0), 1, 1, 4, 1, false, false)
	runElim(u1.addr(0), u2.addr(0), 1, 1, 4, 1, false, true)
	// a2 != 0, a2[8]&4 != 0, v4 == 0 && v8 == 0: p2650652 == 0, v3 != 0 && v9 != 0, v3 == 0, v9 == 0
	runElim(u1.addr(0), u2.addr(0), 0, 0, 4, 0, false, false)
	runElim(u1.addr(0), u2.addr(0), 0, 0, 4, 1, false, false)
	runElim(u1.addr(0), u2.addr(0), 0, 99, 4, 1, false, true)
	runElim(u1.addr(0), u2.addr(0), 99, 0, 4, 1, true, false)
	// a2 != 0, a2[8]&4 != 0, v4 == 0 && v8 != 0 AND v4 != 0 && v4 != v8: p2650652 == 0, v3 != 0 && v9 != 0, v3 == 0, v9 == 0
	runElim(u1.addr(0), u2.addr(0), 1, 0, 4, 0, false, false)
	runElim(u1.addr(0), u2.addr(0), 1, 2, 4, 1, false, false)
	runElim(u1.addr(0), u2.addr(0), 1, 2, 4, 1, false, true)
	runElim(u1.addr(0), u2.addr(0), 1, 2, 4, 1, true, false)

	_, _, _, _ = net, nl, servGamedata, count4DB170
	_, _ = count4FC0B0, p2650652
	require.Equal(t, "ec124db09c652464c735f59b8200ea4b8b9d7def", hashResults(res...))
}
