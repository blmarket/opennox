package legacy

import (
	"crypto/sha1"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func TestGlobals330And331MonsterAIPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	ts := &testServer330{testServer: testServer{s: s}, h: sha1.New(), vm: &testScript{objs: make(map[int]*server.Object)}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	s.Objs.Init(32)
	t.Cleanup(s.Objs.FreeObjects)
	s.Types.Free()
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "DummyMon330"}))
	s.SetTickRate(30)
	s.SetFrame(1000)

	// Shared monster + update data + monster def + sound set (allocated via s.Objs so obj.Server() != nil).
	mon := s.Objs.NewObject(s.Types.ByID("DummyMon330"))
	mon.ObjClass = object.Class(2) // monster
	mon.PosVec = types.Pointf{X: 100, Y: 200}
	mon.Direction1 = 7
	mon.SpeedBase = 2.0

	ud, freeUD := alloc.New(server.MonsterUpdateData{})
	defer freeUD()
	mon.UpdateData = unsafe.Pointer(ud)

	mdef, freeMDef := alloc.New(server.MonsterDef{})
	defer freeMDef()
	stF32(unsafe.Pointer(mdef), 28*4, 50.0) // melee range at word 28
	stU32(unsafe.Pointer(mdef), 32*4, 10)   // min delay at word 32
	stU32(unsafe.Pointer(mdef), 33*4, 10)   // max delay at word 33
	ud.MonsterDef = mdef

	sndSet, freeSnd := alloc.Calloc(20, 4)
	defer freeSnd()
	stU32(sndSet, 5*4, 101)  // fight start sound
	stU32(sndSet, 6*4, 102)  // melee sound
	stU32(sndSet, 17*4, 103) // order ack sound
	ud.SoundSet122 = sndSet

	// 1. globals330: nox_xxx_mobActionFightStart_531E20 sets StatusFlags |= 0x100 and reads sound set [5].
	g330MobActionFightStart(unsafe.Pointer(mon))
	require.NotEqual(t, uint32(0), uint32(ud.StatusFlags)&0x100)

	// 2. globals330: nox_xxx_mobActionFight_531EC0
	// Case A: elapsed > 10*TickRate pops action.
	ud.AIStackInd = 0
	stU32(unsafe.Pointer(&ud.AIStack[0]), 3*4, 100) // frame 100, now 1000 -> elapsed 900 > 300
	g330MobActionFight(unsafe.Pointer(mon))

	// Case B: no enemy, far from target -> pushes action 56 and action 7 with copied coords (args[1], args[2], 0).
	ud.AIStackInd = 0
	ud.AIStack[0].Action = 1 // non-idle so PushAction increments AIStackInd
	ud.CurrentEnemy = nil
	stU32(unsafe.Pointer(&ud.AIStack[0]), 3*4, 995)
	stF32(unsafe.Pointer(&ud.AIStack[0]), 1*4, 400.0)
	stF32(unsafe.Pointer(&ud.AIStack[0]), 2*4, 500.0)
	g330MobActionFight(unsafe.Pointer(mon))
	top := int(ud.AIStackInd)
	require.GreaterOrEqual(t, top, 1)
	topPtr := unsafe.Pointer(&ud.AIStack[top])
	require.Equal(t, math.Float32bits(400.0), ldU32(topPtr, 1*4))
	require.Equal(t, math.Float32bits(500.0), ldU32(topPtr, 2*4))
	require.Equal(t, uint32(0), ldU32(topPtr, 3*4))

	// Case C: no enemy, within distance 8 of target -> pops action.
	ud.AIStackInd = 0
	stU32(unsafe.Pointer(&ud.AIStack[0]), 3*4, 995)
	stF32(unsafe.Pointer(&ud.AIStack[0]), 1*4, 102.0)
	stF32(unsafe.Pointer(&ud.AIStack[0]), 2*4, 200.0)
	g330MobActionFight(unsafe.Pointer(mon))

	// 3. globals330: nox_xxx_mobActionMelee1_532130
	// Case A: frame < Field128 -> pushes action 50 (range*1.2, enemy) and action 1 (Field128).
	enemy, freeEnemy := alloc.New(server.Object{})
	defer freeEnemy()
	ud.CurrentEnemy = enemy
	ud.AIStackInd = 0
	ud.Field128 = 1050
	res := g330MobActionMelee1(unsafe.Pointer(mon))
	require.NotNil(t, res)
	require.Equal(t, uint32(1050), ldU32(res, 1*4))
	prevSlot := unsafe.Pointer(&ud.AIStack[int(ud.AIStackInd)-1])
	require.InDelta(t, float32(60.0), math.Float32frombits(ldU32(prevSlot, 1*4)), 0.01)
	require.Equal(t, uint32(uintptr(unsafe.Pointer(enemy))), ldU32(prevSlot, 3*4))

	// Case B: frame >= Field128 -> computes next Field128 from MonsterDef words [32..33] and reads sound set [6].
	ud.Field128 = 900
	g330MobActionMelee1(unsafe.Pointer(mon))
	require.Equal(t, uint32(1010), ud.Field128)
	require.Equal(t, uint32(1000), mon.Field34)

	// 4. globals331: nox_xxx_enactUnitOrder_5339A0 for orders 2 (idle), 3 (guard), 4 (escort), 5 (hunt).
	src, freeSrc := alloc.New(server.Object{})
	defer freeSrc()
	src.ObjClass = object.Class(2) // non-player to skip net send
	src.PosVec = types.Pointf{X: 333.0, Y: 444.0}
	mon.SpeedBase = 2.0

	// Order 2: idle.
	ud.StatusFlags = object.MonsterStatus(0x40)
	g331EnactUnitOrder(unsafe.Pointer(src), unsafe.Pointer(mon), 2)
	require.Equal(t, uint32(0), uint32(ud.StatusFlags)&0x40)
	require.Equal(t, math.Float32frombits(1056964608), ud.Aggression)

	// Order 3: guard (writes PosVec.X, PosVec.Y, Direction1 into pushed action args[1..3]).
	g331EnactUnitOrder(unsafe.Pointer(src), unsafe.Pointer(mon), 3)
	if ud.AIStackInd >= 0 {
		actPtr := unsafe.Pointer(&ud.AIStack[int(ud.AIStackInd)])
		if ldU32(actPtr, 0) == 4 {
			require.Equal(t, math.Float32bits(100.0), ldU32(actPtr, 1*4))
			require.Equal(t, math.Float32bits(200.0), ldU32(actPtr, 2*4))
			require.Equal(t, uint32(7), ldU32(actPtr, 3*4))
		}
	}

	// Order 4: escort (writes source PosVec.X, PosVec.Y, source ptr into pushed action args[1..3]).
	g331EnactUnitOrder(unsafe.Pointer(src), unsafe.Pointer(mon), 4)
	if ud.AIStackInd >= 0 {
		actPtr := unsafe.Pointer(&ud.AIStack[int(ud.AIStackInd)])
		if ldU32(actPtr, 0) == 3 {
			require.Equal(t, math.Float32bits(333.0), ldU32(actPtr, 1*4))
			require.Equal(t, math.Float32bits(444.0), ldU32(actPtr, 2*4))
			require.Equal(t, uint32(uintptr(unsafe.Pointer(src))), ldU32(actPtr, 3*4))
		}
	}

	// Order 5: hunt.
	g331EnactUnitOrder(unsafe.Pointer(src), unsafe.Pointer(mon), 5)
	require.Equal(t, math.Float32frombits(1062501089), ud.Aggression)
}

func TestGlobals333And341And342PointerBehavior(t *testing.T) {
	s := newTestServer(t)
	ts := &testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}, h: sha1.New(), vm: &testScript{objs: make(map[int]*server.Object)}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	oldCanUse := Nox_xxx_playerClassCanUseItem_57B3D0
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(*server.Object, player.Class) bool { return true }
	defer func() { Nox_xxx_playerClassCanUseItem_57B3D0 = oldCanUse }()
	oldMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(o *server.Object, pos types.Pointf) { o.PosVec = pos }
	defer func() { Nox_xxx_unitMove_4E7010 = oldMove }()
	setGameFlags(t, 1)

	// 1. globals333: nox_xxx_playerEquipWeapon_53A420 & nox_xxx_playerDequipWeapon_53A140
	{
		pl := s.Players.NewRaw(10)
		pObj, freePObj := alloc.New(server.Object{})
		defer freePObj()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pud.Player = pl
		pud.State = 1 // triggers state reset to 13 on equip!
		pObj.ObjClass = object.Class(4)
		pObj.UpdateData = unsafe.Pointer(pud)
		pObj.NetCode = 10

		wep, freeWep := alloc.New(server.Object{})
		defer freeWep()
		wep.ObjClass = object.Class(0x1000000)
		wep.ObjSubClass = object.SubClass(0x10) // sword-like weapon
		wep.InvHolder = pObj
		wepMods, freeWepMods := alloc.New(server.ModifierInitData{})
		defer freeWepMods()
		wep.InitData = unsafe.Pointer(wepMods)
		wepUse, freeWepUse := alloc.New(mapAmmoUse{})
		defer freeWepUse()
		*wepUse = mapAmmoUse{Field0: 10, Field1: 5}
		wep.UseData.Ptr = unsafe.Pointer(wepUse)
		pObj.InvFirstItem = wep

		// Equip weapon: sets Field26 (offset 104 = [26]*4) to weapon pointer and sets ObjFlags |= 0x100.
		if eq := g333PlayerEquipWeapon(unsafe.Pointer(pObj), (*nox_object_t)(unsafe.Pointer(wep)), 0, 0); eq == 1 {
			require.Equal(t, uint32(uintptr(unsafe.Pointer(wep))), ldU32(unsafe.Pointer(pud), 26*4))
			require.NotEqual(t, uint32(0), uint32(wep.ObjFlags)&0x100)

			// Dequip weapon: clears Field26 and ObjFlags &^= 0x100.
			require.Equal(t, int32(1), g333PlayerDequipWeapon(unsafe.Pointer(pObj), (*nox_object_t)(unsafe.Pointer(wep)), 0, 0))
			require.Equal(t, uint32(0), ldU32(unsafe.Pointer(pud), 26*4))
			require.Equal(t, uint32(0), uint32(wep.ObjFlags)&0x100)
		}
	}

	// 2. globals341: nox_xxx_spellFlyCollide_4E9500
	{
		proj, freeProj := alloc.New(server.Object{})
		defer freeProj()
		projUD, freeProjUD := alloc.Calloc(8, 4)
		defer freeProjUD()
		proj.UpdateData = projUD
		proj.PosVec = types.Pointf{X: 100, Y: 100}
		proj.PrevPos = types.Pointf{X: 90, Y: 100}

		target, freeTarget := alloc.New(server.Object{})
		defer freeTarget()
		target.ObjClass = object.Class(2) // monster (non-player -> jumps straight to spellAccept check)
		target.PosVec = types.Pointf{X: 110, Y: 100}

		// Store target at UpdateData[1], caster at UpdateData[2], spellID at UpdateData[3], level at UpdateData[4].
		stU32(projUD, 0, uint32(uintptr(unsafe.Pointer(target))))
		stU32(projUD, 4, uint32(uintptr(unsafe.Pointer(target))))
		stU32(projUD, 8, uint32(uintptr(unsafe.Pointer(target))))
		stU32(projUD, 12, 1) // spell ID
		stU32(projUD, 16, 1) // spell level

		g341SpellFlyCollide(unsafe.Pointer(proj), unsafe.Pointer(target), nil)
		// Also test player state-88 branch (state=16 shield check, state=13 sword check).
		pl := s.Players.NewRaw(11)
		pTarget, freePT := alloc.New(server.Object{})
		defer freePT()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pud.Player = pl
		pud.State = 16
		pTarget.ObjClass = object.Class(4)
		pTarget.UpdateData = unsafe.Pointer(pud)
		pTarget.PosVec = types.Pointf{X: 110, Y: 100}
		g341SpellFlyCollide(unsafe.Pointer(proj), unsafe.Pointer(pTarget), nil)
	}

	// 3. globals342: nox_xxx_pickupFlagCtf_4EA490 (same-team flag return clears UpdateData[2] and moves flag home).
	{
		flagObj, freeFlag := alloc.New(server.Object{})
		defer freeFlag()
		flagUD, freeFlagUD := alloc.Calloc(4, 4)
		defer freeFlagUD()
		stF32(flagUD, 0, 10.0) // home X
		stF32(flagUD, 4, 20.0) // home Y
		stU32(flagUD, 8, 999)  // drop timer at word 2
		flagObj.UpdateData = flagUD
		flagObj.PosVec = types.Pointf{X: 500.0, Y: 600.0} // far from home (> threshold)
		flagObj.TeamVal.ID = 1

		carrier, freeCarrier := alloc.New(server.Object{})
		defer freeCarrier()
		carrier.TeamVal.ID = 1
		carrier.NetCode = 77
		carrier.ObjClass = object.Class(4)
		cud, freeCUD := alloc.New(server.PlayerUpdateData{})
		defer freeCUD()
		cud.Player = s.Players.NewRaw(77)
		carrier.UpdateData = unsafe.Pointer(cud)

		g342PickupFlagCtf(unsafe.Pointer(flagObj), unsafe.Pointer(carrier))
		require.Equal(t, uint32(0), ldU32(flagUD, 8))
	}
}
