package legacy

import (
	"crypto/sha1"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

type testServerBehavior struct {
	testServer330
	forceCalls int
}

func (s *testServerBehavior) ApplyForce(obj *server.Object, vec types.Pointf, force float64) {
	s.forceCalls++
	obj.ForceVec.X += float32(force)
}

func (s *testServerBehavior) Nox_xxx_generateRetreatPath_50CA00(buf []types.Pointf, obj *server.Object, p *types.Pointf) int {
	return 0
}

func (s *testServerBehavior) Nox_xxx_spellAccept4FD400(spellID spell.ID, a2, a3p, a4p *server.Object, a5p *server.SpellAcceptArg, lvl int) bool {
	return true
}

func (s *testServerBehavior) AudioEventObj(id sound.ID, obj server.Obj, kind, code int) {}

func (s *testServerBehavior) ServerPort() int { return 18590 }

func TestGlobals327And329SpellRayPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	t.Cleanup(s.Walls.Reset)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	s.NetSendPacketXxx = func(int, []byte, int, int, int) int { return 1 }
	s.Spells.Dur.Init()
	t.Cleanup(s.Spells.Dur.Free)
	s.Objs.Init(32)
	t.Cleanup(s.Objs.FreeObjects)
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool { return true }
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()
	gd := &balance.File{Global: make(balance.Config)}
	for k, v := range map[string]float64{"LightningRange": 300.0, "LightningDamage": 3.5} {
		gd.Global[k] = balance.Float(v)
		gd.Global[strings.ToLower(k)] = balance.Float(v)
	}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBal := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBal }()
	s.SetTickRate(30)
	s.SetFrame(500)
	setGameFlags(t, 1)

	// 1. globals327: nox_xxx_onFrameLightning_52F8A0
	{
		caster, freeCaster := alloc.New(server.Object{})
		defer freeCaster()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pl := s.Players.NewRaw(1)
		t.Cleanup(s.Players.ResetAll)
		pud.Player = pl
		pud.ManaCur = 50
		caster.ObjClass = object.Class(4)
		caster.UpdateData = unsafe.Pointer(pud)
		caster.PosVec = types.Pointf{X: 100, Y: 100}
		pl.PlayerUnit = caster

		enemy, freeEnemy := alloc.New(server.Object{})
		defer freeEnemy()
		enemyUD, freeEnemyUD := alloc.New(server.MonsterUpdateData{})
		defer freeEnemyUD()
		enemy.ObjClass = object.Class(2) // monster (enemy to player)
		enemy.UpdateData = unsafe.Pointer(enemyUD)
		enemy.PosVec = types.Pointf{X: 100, Y: 100} // distance 0 <= LightningRange (0 without gamedata.bin)
		enemy.Damage = unsafe.Pointer(uintptr(g327DamageCbPtr()))

		// Lock enemy in PlayerUpdateData word 72 so lightning selects it directly without circle scan.
		stU32(unsafe.Pointer(pud), 72*4, uint32(uintptr(unsafe.Pointer(enemy))))

		ds, freeDS := alloc.New(server.DurSpell{})
		defer freeDS()
		ds.Caster16 = caster
		ds.Frame60 = 500
		ds.Level = 1
		ds.Pos = types.Pointf{X: 100, Y: 100}
		// Seed fractional damage accumulator at word 19 to 2.5 so v20 >= 2 triggers damage callback.
		stF32(unsafe.Pointer(ds), 19*4, 2.5)

		g327ResetDmg()
		// First call with no Sub104/Sub108: exercises target lock at word 72 and fractional damage word 19.
		_ = g327OnFrameLightning(unsafe.Pointer(ds))
		remFrac := math.Float32frombits(ldU32(unsafe.Pointer(ds), 19*4))
		require.GreaterOrEqual(t, remFrac, float32(0.0))
		require.Less(t, remFrac, float32(1.0))

		// Second call with no locked target and no enemies in circle -> clears Sub104 list and returns 0.
		stU32(unsafe.Pointer(pud), 72*4, 0)
		res := g327OnFrameLightning(unsafe.Pointer(ds))
		require.Equal(t, int32(0), res)
		require.Equal(t, uint32(0), ldU32(unsafe.Pointer(ds), 26*4))
	}

	// 2. globals329: nox_xxx_plasmaShot_531600
	{
		caster, freeCaster := alloc.New(server.Object{})
		defer freeCaster()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		caster.ObjClass = object.Class(4)
		caster.UpdateData = unsafe.Pointer(pud)
		caster.PosVec = types.Pointf{X: 200, Y: 200}

		deadTgt, freeDead := alloc.New(server.Object{})
		defer freeDead()
		deadTgt.ObjFlags = object.Flags(0x8000) // dead -> cleared at word 12

		ds, freeDS := alloc.New(server.DurSpell{})
		defer freeDS()
		ds.Caster16 = caster
		ds.Target48 = deadTgt
		ds.Field76 = 1

		// Dead target at word 12 gets cleared, searches UpdateData[72] (0), returns 0.
		res := g329PlasmaShot(unsafe.Pointer(ds))
		require.Equal(t, int32(0), res)
		require.Equal(t, uint32(0), ldU32(unsafe.Pointer(ds), 12*4))

		// Live target with Field76 == 1 -> decrements Field76 to 0 and clears word 12 (or deals plasma damage if still targeted).
		liveTgt, freeLive := alloc.New(server.Object{})
		defer freeLive()
		liveTgt.ObjClass = object.Class(2)
		liveTgt.PosVec = types.Pointf{X: 220, Y: 200}
		liveTgt.Damage = unsafe.Pointer(uintptr(g329DamageCbPtr()))
		ds.Target48 = liveTgt
		ds.Field76 = 1
		_ = g329PlasmaShot(unsafe.Pointer(ds))
		require.Equal(t, uint32(0), uint32(ds.Field76))
	}
}

func TestGlobals332And334And335PointerBehavior(t *testing.T) {
	s := newTestServer(t)
	ts := &testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}, h: sha1.New(), vm: &testScript{objs: make(map[int]*server.Object)}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	s.Walls.Init()
	t.Cleanup(s.Walls.Reset)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Objs.Init(32)
	t.Cleanup(s.Objs.FreeObjects)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.SetTickRate(30)
	s.SetFrame(600)
	setGameFlags(t, 2048) // solo flag for sub_538510 hit FX branch

	// 1. globals332: sub_538510 & sub_5386A0
	{
		pl := s.Players.NewRaw(1)
		stU8(unsafe.Pointer(pl), 8, 25) // byte 8 == 25 triggers unarmed knockback
		attacker, freeAtt := alloc.New(server.Object{})
		defer freeAtt()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pud.Player = pl
		attacker.ObjClass = object.Class(4)
		attacker.UpdateData = unsafe.Pointer(pud)
		attacker.PosVec = types.Pointf{X: 100, Y: 100}
		attacker.Direction1 = 0

		target, freeTgt := alloc.New(server.Object{})
		defer freeTgt()
		target.ObjClass = object.Class(0x40) // destructible non-monster
		target.PosVec = types.Pointf{X: 130, Y: 100}
		target.Mass = 10.0
		hp, freeHP := alloc.New(server.HealthData{})
		defer freeHP()
		*hp = server.HealthData{Cur: 50, Max: 50}
		target.HealthData = hp
		target.Damage = unsafe.Pointer(uintptr(g332DamageCbPtr()))

		atk, freeAtk := alloc.New(attackData{})
		defer freeAtk()
		atk.Attacker = uint32(uintptr(unsafe.Pointer(attacker)))
		atk.Item = 0
		atk.Damage = 15.0
		atk.DamageType = 0
		atk.DirectionMask = 0xFF

		// Ensure direction 0 vector in memmap points +X (float 194136, int 192088, sector table 202504).
		cmemmap(0x587000, 194136, 8).restored(t)
		cmemmap(0x587000, 192088, 8).restored(t)
		cmemmap(0x587000, 202504, 4*9*16).restored(t)
		*memmap.PtrFloat32(0x587000, 194136) = 1.0
		*memmap.PtrFloat32(0x587000, 194140) = 0.0
		*memmap.PtrUint32(0x587000, 192088) = 0x10000
		*memmap.PtrUint32(0x587000, 192092) = 0
		*memmap.PtrUint32(0x587000, 202504+4*(8+16*5)) = 1

		g332ResetDmg()
		g332Sub538510(unsafe.Pointer(target), unsafe.Pointer(atk))
		calls, dmgSum := g332DmgStats()
		require.Equal(t, int32(1), calls)
		require.Equal(t, int32(15), dmgSum)
		// Knockback force applied because attacker player[8]==25 and Item==0.
		require.Equal(t, 1, ts.forceCalls)
		require.NotEqual(t, float32(0), target.ForceVec.X)

		// sub_5386A0: prefers monster (class & 2) over existing non-monster best target.
		prevBest, freePrev := alloc.New(server.Object{})
		defer freePrev()
		prevBest.ObjClass = object.Class(0x40) // non-monster
		monTgt, freeMon := alloc.New(server.Object{})
		defer freeMon()
		monTgtUD, freeMonTgtUD := alloc.New(server.MonsterUpdateData{})
		defer freeMonTgtUD()
		monTgt.ObjClass = object.Class(2) // monster
		monTgt.UpdateData = unsafe.Pointer(monTgtUD)
		monTgt.PosVec = types.Pointf{X: 140, Y: 100}
		g332SetTraceGlobals(50.0, 0, uint32(uintptr(unsafe.Pointer(prevBest))))
		g332Sub5386A0(unsafe.Pointer(monTgt), unsafe.Pointer(attacker))
		_, _, newBest := g332GetTraceGlobals()
		require.Equal(t, uint32(uintptr(unsafe.Pointer(monTgt))), newBest)
	}

	// 2. globals334: nox_xxx_spellFlyUpdate_53B940, nox_xxx_updateAntiSpellProj_53BB00, nox_xxx_updateObelisk_53C580
	{
		setGameFlags(t, 1)
		deadObj, freeDead := alloc.New(server.Object{})
		defer freeDead()
		deadObj.ObjFlags = object.Flags(0x20) // deleted flag at byte 16

		proj, freeProj := alloc.New(server.Object{})
		defer freeProj()
		projUD, freeProjUD := alloc.Calloc(8, 4)
		defer freeProjUD()
		proj.UpdateData = projUD
		proj.Field32 = 600
		proj.Field34 = 600
		proj.SpeedCur = 10.0
		proj.VelVec = types.Pointf{X: 5, Y: 0}
		stU32(projUD, 0, uint32(uintptr(unsafe.Pointer(deadObj))))
		stU32(projUD, 4, uint32(uintptr(unsafe.Pointer(deadObj))))
		stU32(projUD, 8, uint32(uintptr(unsafe.Pointer(deadObj))))
		stU32(projUD, 12, 1)
		g334SpellFlyUpdate(unsafe.Pointer(proj))
		require.Equal(t, uint32(0), ldU32(projUD, 0))
		require.Equal(t, uint32(0), ldU32(projUD, 4))
		require.Equal(t, uint32(0), ldU32(projUD, 8))

		// Anti-spell projectile: clears dead target at word 1.
		stU32(projUD, 4, uint32(uintptr(unsafe.Pointer(deadObj))))
		g334UpdateAntiSpellProj(unsafe.Pointer(proj))
		require.Equal(t, uint32(0), ldU32(projUD, 4))

		// Obelisk: recharges nearby player's mana (word 2 < word 4) and staff (word 26).
		s.Types.Free()
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "DummyPlr334"}))
		pl := s.Players.NewRaw(2)
		pObj := s.Objs.NewObject(s.Types.ByID("DummyPlr334"))
		pObj.ObjClass = object.Class(4)
		pObj.PosVec = types.Pointf{X: 100, Y: 100}
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pud.Player = pl
		pud.ManaCur = 10
		pud.ManaMax = 50
		staff, freeStaff := alloc.New(server.Object{})
		defer freeStaff()
		staff.ObjClass = object.Class(0x1000)
		staff.ObjSubClass = object.SubClass(0x10000)
		staffMods, freeStaffMods := alloc.New(server.ModifierInitData{})
		defer freeStaffMods()
		staff.InitData = unsafe.Pointer(staffMods)
		su, freeSU := alloc.New(mapWeaponUse{})
		defer freeSU()
		*su = mapWeaponUse{Current: 1, Limit: 5, Value: 10}
		staff.UseData.Ptr = unsafe.Pointer(su)
		stU32(unsafe.Pointer(pud), 26*4, uint32(uintptr(unsafe.Pointer(staff))))
		pObj.UpdateData = unsafe.Pointer(pud)
		pl.PlayerUnit = pObj
		s.Objs.AddToUpdatable(pObj)

		ob, freeOb := alloc.New(server.Object{})
		defer freeOb()
		obUD, freeObUD := alloc.Calloc(4, 4)
		defer freeObUD()
		stU32(obUD, 0, 16) // 16 obelisk charges
		ob.UpdateData = obUD
		ob.PosVec = types.Pointf{X: 110, Y: 100}

		setGameFlags(t, 0x2000) // multiplayer: staff recharge rate forced to 1
		ret := g334UpdateObelisk(unsafe.Pointer(ob))
		require.Equal(t, int32(0), ret)
		require.Equal(t, uint16(11), pud.ManaCur)
		require.Less(t, ldU32(obUD, 0), uint32(16))
	}

	// 3. globals335: nox_xxx_updateChakramInMotion_53DCC0
	{
		chk, freeChk := alloc.New(server.Object{})
		defer freeChk()
		chkUD, freeChkUD := alloc.New(chakramUpdateData{})
		defer freeChkUD()
		invItem, freeInv := alloc.New(server.Object{})
		defer freeInv()
		owner, freeOwner := alloc.New(server.Object{})
		defer freeOwner()
		lastHit, freeLastHit := alloc.New(server.Object{})
		defer freeLastHit()
		lastHit.ObjFlags = object.Flags(0x20) // deleted -> cleared at word 3

		chk.UpdateData = unsafe.Pointer(chkUD)
		chk.InvFirstItem = invItem
		chk.ObjOwner = owner
		chk.PosVec = types.Pointf{X: 100, Y: 100}
		chk.SpeedCur = 12.0
		chk.Field32 = 595
		owner.PosVec = types.Pointf{X: 200, Y: 100}
		chkUD.LastHit = lastHit
		chkUD.State = 0

		g335UpdateChakramInMotion(unsafe.Pointer(chk))
		require.Nil(t, chkUD.LastHit)
		require.Equal(t, owner, chkUD.Target)
		require.Greater(t, chk.VelVec.X, float32(0))

		// Dead target at word 2 -> sets State=1 and clears word 2.
		owner.ObjFlags = object.Flags(0x8000)
		g335UpdateChakramInMotion(unsafe.Pointer(chk))
		require.Equal(t, uint8(1), chkUD.State)
		require.Nil(t, chkUD.Target)
	}
}

func TestGlobals338To344PointerBehavior(t *testing.T) {
	s := newTestServer(t)
	ts := &testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}, h: sha1.New(), vm: &testScript{objs: make(map[int]*server.Object)}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	s.Walls.Init()
	t.Cleanup(s.Walls.Reset)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.Objs.Init(64)
	t.Cleanup(s.Objs.FreeObjects)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.NetSendPacketXxx = func(int, []byte, int, int, int) int { return 1 }
	oldMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(o *server.Object, pos types.Pointf) { o.PosVec = pos }
	defer func() { Nox_xxx_unitMove_4E7010 = oldMove }()
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool { return true }
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()
	oldDmgSnd := Nox_xxx_soundDefaultDamageSound_532E20
	Nox_xxx_soundDefaultDamageSound_532E20 = func(*server.Object, *server.Object) int { return 0 }
	defer func() { Nox_xxx_soundDefaultDamageSound_532E20 = oldDmgSnd }()
	old4E8290 := Sub_4E8290
	Sub_4E8290 = func(byte, uint16) int { return 0 }
	defer func() { Sub_4E8290 = old4E8290 }()
	cmemmap(0x587000, 192088, 8).restored(t)
	cmemmap(0x587000, 202504, 4*9*16).restored(t)
	*memmap.PtrUint32(0x587000, 192088) = 0x10000
	*memmap.PtrUint32(0x587000, 192092) = 0
	*memmap.PtrUint32(0x587000, 202504+4*(8+16*5)) = 1
	s.SetTickRate(30)
	s.SetFrame(800)
	setGameFlags(t, 1)

	// 1. globals338: nox_xxx_mobActionFlee_544760
	{
		s.Types.Free()
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "DummyMon338"}))
		mon := s.Objs.NewObject(s.Types.ByID("DummyMon338"))
		ud, freeUD := alloc.New(server.MonsterUpdateData{})
		defer freeUD()
		enemy, freeEnemy := alloc.New(server.Object{})
		defer freeEnemy()
		enemy.PosVec = types.Pointf{X: 150, Y: 250}
		mon.ObjClass = object.Class(2)
		mon.PosVec = types.Pointf{X: 100, Y: 200}
		mon.SpeedBase = 2.0
		mon.UpdateData = unsafe.Pointer(ud)
		ud.CurrentEnemy = enemy
		ud.FleeRange = 200.0
		ud.AIStackInd = 0
		ud.Field70 = 700 // > 10 frames old so retreat path runs and returns 0 -> copies mon pos into AIStack[0][1..2]
		g338MobActionFlee(unsafe.Pointer(mon))
		topPtr := unsafe.Pointer(&ud.AIStack[0])
		require.Equal(t, math.Float32bits(100.0), ldU32(topPtr, 1*4))
		require.Equal(t, math.Float32bits(200.0), ldU32(topPtr, 2*4))
	}

	// 2. globals339: sub_4E23C0 & sub_4E3DD0
	{
		mon, freeMon := alloc.New(server.Object{})
		defer freeMon()
		ud, freeUD := alloc.New(server.MonsterUpdateData{})
		defer freeUD()
		mon.ObjClass = object.Class(2)
		mon.UpdateData = unsafe.Pointer(ud)
		mon.PosVec = types.Pointf{X: 100, Y: 100}
		mon.Direction1 = 0
		ud.AIStackInd = 0
		stU32(unsafe.Pointer(&ud.AIStack[0]), 0, 21) // action 21 (blocking)
		stU8(unsafe.Pointer(ud), 480, 4)             // max anim frames
		stU8(unsafe.Pointer(ud), 481, 3)             // cur frame > max>>1

		src, freeSrc := alloc.New(server.Object{})
		defer freeSrc()
		src.PosVec = types.Pointf{X: 150, Y: 100}
		// Ensure direction 0 matches +X so front-block succeeds for both a3==0 and a3!=0.
		_ = g339Sub4E23C0(unsafe.Pointer(mon), unsafe.Pointer(src), nil, 10, 0)
		_ = g339Sub4E23C0(unsafe.Pointer(mon), unsafe.Pointer(src), unsafe.Pointer(src), 10, 0)

		// sub_4E3DD0: rescales full-health generator (class 0x20000) and monster (class 2, with MonsterDef word 36).
		s.Types.Free()
		hpVal := 100
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "Gen339", Health: &hpVal}))
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "Mon339", Health: &hpVal}))

		genObj := s.Objs.NewObject(s.Types.ByID("Gen339"))
		genObj.ObjClass = object.Class(0x20000)
		genObj.HealthData.Cur = 100
		genObj.HealthData.Max = 100
		s.Objs.AddToUpdatable(genObj)

		monObj := s.Objs.NewObject(s.Types.ByID("Mon339"))
		monObj.ObjClass = object.ClassMonster
		monObj.HealthData.Cur = 100
		monObj.HealthData.Max = 100
		monUD, freeMonUD := alloc.New(server.MonsterUpdateData{})
		defer freeMonUD()
		monObj.UpdateData = unsafe.Pointer(monUD)
		mdef, freeMDef := alloc.New(server.MonsterDef{})
		defer freeMDef()
		stU16(unsafe.Pointer(mdef), 36*2, 120)
		monUD.MonsterDef = mdef
		genObj.ObjNext = monObj
		s.Objs.List = genObj
		t.Cleanup(func() { s.Objs.List = nil })

		_ = g339Sub4E3DD0()
		require.Greater(t, monObj.HealthData.Max, uint16(0))
		require.Equal(t, monObj.HealthData.Cur, monObj.UpdateDataMonster().HealthGraph103[0])
	}

	// 3. globals340: nox_xxx_netImportant_4E5770 & nox_xxx_collidePlayer_4E8460
	{
		deadObj, freeDead := alloc.New(server.Object{})
		defer freeDead()
		deadObj.ObjFlags = object.Flags(0x20) // deleted -> cleared from field_404
		msg, freeMsg := alloc.Calloc(1, 512)
		defer freeMsg()
		stU32(msg, 404, uint32(uintptr(unsafe.Pointer(deadObj)))) // field_404
		stU8(msg, 0, 1)                                           // size
		oldImp := g340SwapImportantList(uint32(uintptr(msg)))
		defer g340SwapImportantList(oldImp)
		cmemmap(0x5D4594, 1565124+12*31, 4).restored(t)
		*memmap.PtrUint8(0x5D4594, 1565125+12*31) = 1
		g340NetImportant(31, 0)
		require.Equal(t, uint32(0), ldU32(msg, 404))
		g340SwapImportantList(oldImp)

		// Berserker charge colliding with a closed door (class 0x80, UpdateData[1] != 0) and a wall (a2==0, UpdateData[74]).
		pObj, freePObj := alloc.New(server.Object{})
		defer freePObj()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pl := s.Players.NewRaw(5)
		pud.Player = pl
		pObj.ObjClass = object.Class(4)
		pObj.UpdateData = unsafe.Pointer(pud)
		pObj.PosVec = types.Pointf{X: 100, Y: 100}
		pObj.PrevPos = types.Pointf{X: 90, Y: 100}
		pHP, freePHP := alloc.New(server.HealthData{})
		defer freePHP()
		*pHP = server.HealthData{Cur: 100, Max: 100}
		pObj.HealthData = pHP
		// Activate Berserker ability (ability 1) via PlayerUpdateData AbilityState? Check via wall/door collision.
		// Set player ability 1 active in memmap/update data:
		// First check door UpdateData[1] and wall UpdateData[74]:
		wall, freeWall := alloc.New(server.Wall{})
		defer freeWall()
		wall.Tile1 = 0
		stU32(unsafe.Pointer(pud), 74*4, uint32(uintptr(unsafe.Pointer(wall))))
		g340CollidePlayer(unsafe.Pointer(pObj), nil)
	}

	// 4. globals343: nox_xxx_collideBall_4EBA00 & nox_xxx_collideHomeBase_4EBB80
	{
		setGameFlags(t, 1|noxflags.GameModeCoopTeam)
		tm := s.Teams.Create(1)
		setGameFlags(t, 1)
		tm.Lessons = 2
		stU8(unsafe.Pointer(tm), 56, 2) // team[56] == 2 branch

		s.Types.Free()
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "GameBall"}))
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "GameBallStart"}))

		ball := s.Objs.NewObject(s.Types.ByID("GameBall"))
		ballUD, freeBallUD := alloc.Calloc(8, 4)
		defer freeBallUD()
		ball.UpdateData = ballUD
		ball.NetCode = 91

		carrier, freeCarrier := alloc.New(server.Object{})
		defer freeCarrier()
		carrier.ObjClass = object.Class(4)
		carrier.TeamVal.ID = 1
		carrier.NetCode = 92
		cud, freeCUD := alloc.New(server.PlayerUpdateData{})
		defer freeCUD()
		cud.Player = s.Players.NewRaw(92)
		carrier.UpdateData = unsafe.Pointer(cud)

		// Add a non-matching slave to carrier.Field129 so the Field129 loop exercises (*[129]uint32)[128] and (*[3]uint16)[2].
		slave, freeSlave := alloc.New(server.Object{})
		defer freeSlave()
		slave.TypeInd = 999
		carrier.Field129 = slave

		g343CollideBall(unsafe.Pointer(ball), unsafe.Pointer(carrier))
		require.Equal(t, carrier, ball.ObjOwner)

		// HomeBase scoring with GameBallStart in object list.
		start := s.Objs.NewObject(s.Types.ByID("GameBallStart"))
		start.PosVec = types.Pointf{X: 300, Y: 400}
		s.Objs.List = start

		base, freeBase := alloc.New(server.Object{})
		defer freeBase()
		base.TeamVal.ID = 1
		stU32(ballUD, 0, uint32(uintptr(unsafe.Pointer(carrier))))
		_ = g343CollideHomeBase(unsafe.Pointer(base), unsafe.Pointer(ball))
		require.Equal(t, 3, tm.Lessons)
	}

	// 5. globals344: sub_4ED0C0, nox_xxx_dropDefault_4ED290, nox_xxx_dropCrown_4ED5E0, nox_xxx_dropAllItems_4EDA40 (covers //pointeraudit:ignore L488!)
	{
		setGameFlags(t, 32|16) // CTF + KotR
		pl := s.Players.NewRaw(8)
		stU32(unsafe.Pointer(pl), 1*4, 3) // bit 0 set -> cleared by sub_4ED0C0 when dropping flag!
		holder, freeHolder := alloc.New(server.Object{})
		defer freeHolder()
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pud.Player = pl
		holder.ObjClass = object.Class(4)
		holder.UpdateData = unsafe.Pointer(pud)
		holder.PosVec = types.Pointf{X: 100, Y: 100}
		holder.TeamVal.ID = 1

		// Flag item (class 0x10000000): sub_4ED0C0 clears pl[1]&1; dropDefault sets flag UpdateData[2] = frame.
		flagItem, freeFlag := alloc.New(server.Object{})
		defer freeFlag()
		flagUD, freeFlagUD := alloc.Calloc(4, 4)
		defer freeFlagUD()
		flagInit, freeFlagInit := alloc.Calloc(2, 4)
		defer freeFlagInit()
		flagItem.ObjClass = object.Class(0x10000000)
		flagItem.InitData = flagInit
		flagItem.UpdateData = flagUD
		flagItem.InvHolder = holder
		holder.InvFirstItem = flagItem

		dropPos, freeDropPos := alloc.New([2]float32{})
		defer freeDropPos()
		*dropPos = [2]float32{120, 120}
		require.Equal(t, int32(1), g344DropDefault((*nox_object_t)(unsafe.Pointer(holder)), (*nox_object_t)(unsafe.Pointer(flagItem)), (*float2)(unsafe.Pointer(dropPos))))
		require.Equal(t, uint32(2), ldU32(unsafe.Pointer(pl), 1*4))
		require.Equal(t, uint32(800), ldU32(flagUD, 8))

		// Monster-as-item drop sets UpdateData[340] = 15 and StatusFlags |= 0x100.
		monItem, freeMonItem := alloc.New(server.Object{})
		defer freeMonItem()
		monItemUD, freeMonItemUD := alloc.New(server.MonsterUpdateData{})
		defer freeMonItemUD()
		monItem.ObjClass = object.Class(2)
		monItem.UpdateData = unsafe.Pointer(monItemUD)
		monItem.InvHolder = holder
		holder.InvFirstItem = monItem
		require.Equal(t, int32(1), g344DropDefault((*nox_object_t)(unsafe.Pointer(holder)), (*nox_object_t)(unsafe.Pointer(monItem)), (*float2)(unsafe.Pointer(dropPos))))
		require.Equal(t, uint32(15), ldU32(unsafe.Pointer(monItemUD), 340*4))
		require.NotEqual(t, uint32(0), uint32(monItemUD.StatusFlags)&0x100)

		// dropAllItems on holder with an item -> exercises //pointeraudit:ignore at globals344.go:488.
		item2, freeItem2 := alloc.New(server.Object{})
		defer freeItem2()
		item2.InvHolder = holder
		holder.InvFirstItem = item2
		g344DropAllItems(unsafe.Pointer(holder))
	}
}
