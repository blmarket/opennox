package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectUpdateCallbacksBehavior(t *testing.T) {
	t.Run("no_update", func(t *testing.T) {
		var obj server.Object
		obj.Update = nil
		obj.CallUpdate()
		if obj.Field34 != 0 {
			t.Fatalf("unexpected side effect: Field34=%d", obj.Field34)
		}
	})

	t.Run("player", func(t *testing.T) {
		old := Nox_xxx_updatePlayer_4F8100
		defer func() { Nox_xxx_updatePlayer_4F8100 = old }()

		var obj server.Object
		var calls int
		var gotObj *server.Object
		Nox_xxx_updatePlayer_4F8100 = func(up *server.Object) {
			calls++
			gotObj = up
			up.Field34 = 101
		}
		obj.Update = Get_nox_xxx_updatePlayer_4F8100()
		obj.CallUpdate()
		if calls != 1 || gotObj != &obj || obj.Field34 != 101 {
			t.Fatalf("first player update: calls=%d gotObj=%p want=%p field34=%d", calls, gotObj, &obj, obj.Field34)
		}

		// Reassigning hook after descriptor creation must be observed at call time.
		var calls2 int
		Nox_xxx_updatePlayer_4F8100 = func(up *server.Object) {
			calls2++
			up.Field34 = 202
		}
		obj.CallUpdate()
		if calls != 1 || calls2 != 1 || obj.Field34 != 202 {
			t.Fatalf("second player update: calls=%d calls2=%d field34=%d", calls, calls2, obj.Field34)
		}
	})

	t.Run("observer", func(t *testing.T) {
		old := Nox_xxx_updatePlayerObserver_4E62F0
		defer func() { Nox_xxx_updatePlayerObserver_4E62F0 = old }()

		var obj server.Object
		var calls int
		var gotObj *server.Object
		Nox_xxx_updatePlayerObserver_4E62F0 = func(up *server.Object) {
			calls++
			gotObj = up
			up.Field34 = 303
		}
		obj.Update = Get_nox_xxx_updatePlayerObserver_4E62F0()
		obj.CallUpdate()
		if calls != 1 || gotObj != &obj || obj.Field34 != 303 {
			t.Fatalf("observer update: calls=%d gotObj=%p want=%p field34=%d", calls, gotObj, &obj, obj.Field34)
		}
	})

	t.Run("projectile", func(t *testing.T) {
		old := Nox_xxx_updateProjectile_53AC10
		defer func() { Nox_xxx_updateProjectile_53AC10 = old }()

		var obj server.Object
		var calls int
		var gotObj *server.Object
		Nox_xxx_updateProjectile_53AC10 = func(up *server.Object) {
			calls++
			gotObj = up
			up.Field34 = 404
		}
		obj.Update = updateFuncProjectile
		obj.CallUpdate()
		if calls != 1 || gotObj != &obj || obj.Field34 != 404 {
			t.Fatalf("projectile update: calls=%d gotObj=%p want=%p field34=%d", calls, gotObj, &obj, obj.Field34)
		}
	})

	t.Run("monster_bot_and_leave_observer", func(t *testing.T) {
		s := newTestServer(t)
		oldGet := GetServer
		GetServer = func() Server { return &testServer{s: s} }
		defer func() { GetServer = oldGet }()
		resetTestServer(s)
		s.SetTickRate(30)
		s.SetFrame(100)
		s.Objs.Init(16)
		defer s.Objs.FreeObjects()
		s.Types.Free()
		if err := s.Types.ReadObjectType(&things.Thing{Name: "TestObjUpdateBot"}); err != nil {
			t.Fatalf("ReadObjectType: %v", err)
		}
		s.Players.ResetAll()
		t.Cleanup(s.Players.ResetAll)

		oldFlags := noxflags.GetGame()
		defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
		noxflags.UnsetGame(oldFlags)

		objPtr := s.Objs.NewObject(s.Types.ByID("TestObjUpdateBot"))
		ud, freeUD := alloc.New(server.PlayerUpdateData{})
		defer freeUD()
		bot, freeBot := alloc.New(server.MonsterUpdateData{})
		defer freeBot()
		hp, freeHP := alloc.New(server.HealthData{})
		defer freeHP()

		pl := s.Players.NewRaw(1)
		pl.PlayerUnit = objPtr
		ud.Player = pl
		hp.Cur = 0
		bot.Field137 = 90 // gameFrame()-bot.Field137 == 10 < 2*30, returns early without changing Update.
		ud.Bot = bot

		objPtr.ObjClass = object.ClassPlayer
		objPtr.ObjFlags = 0x40
		objPtr.HealthData = hp
		objPtr.UpdateData = unsafe.Pointer(ud)
		objPtr.Update = Get_nox_xxx_updatePlayerMonsterBot_4FAB20()

		// Calling monster bot update while dead within respawn delay leaves Update unchanged.
		objPtr.CallUpdate()
		if objPtr.Update != Get_nox_xxx_updatePlayerMonsterBot_4FAB20() {
			t.Fatalf("bot update unexpectedly changed Update: %p", objPtr.Update)
		}

		// Leaving observer must skip transition for monster bot.
		nox_xxx_playerLeaveObserver_0_4E6AA0((*nox_playerInfo)(pl.C()))
		if objPtr.Update != Get_nox_xxx_updatePlayerMonsterBot_4FAB20() || objPtr.ObjFlags&0x40 == 0 {
			t.Fatalf("leave observer modified bot unit: update=%p flags=%x", objPtr.Update, objPtr.ObjFlags)
		}

		// Leaving observer for a normal player transitions Update to player update and clears flag 0x40.
		objPtr.Update = Get_nox_xxx_updatePlayerObserver_4E62F0()
		nox_xxx_playerLeaveObserver_0_4E6AA0((*nox_playerInfo)(pl.C()))
		if objPtr.Update != Get_nox_xxx_updatePlayer_4F8100() || objPtr.ObjFlags&0x40 != 0 {
			t.Fatalf("leave observer failed to transition player: update=%p flags=%x", objPtr.Update, objPtr.ObjFlags)
		}
	})

	t.Run("projectile_trail_direct_parity", func(t *testing.T) {
		s := newTestServer(t)
		oldGet := GetServer
		GetServer = func() Server { return &testServer{s: s} }
		defer func() { GetServer = oldGet }()
		resetTestServer(s)
		s.Objs.Init(64)
		defer s.Objs.FreeObjects()
		cmemmap(0x587000, 194136, 16).restored(t)
		*memmap.PtrFloat32(0x587000, 194136) = 1.0
		*memmap.PtrFloat32(0x587000, 194140) = 0.0

		makeFixture := func() (*server.Object, func()) {
			obj, freeObj := alloc.New(server.Object{})
			obj.Direction1 = 0
			obj.SpeedCur = 16.0
			obj.PosVec.X, obj.PosVec.Y = 520.0, 520.0
			obj.PrevPos.X, obj.PrevPos.Y = 500.0, 500.0
			obj.ForceVec.X, obj.ForceVec.Y = 1.0, 2.0
			return obj, freeObj
		}

		// Fixture 1: dispatch via typed CallUpdate.
		s.Rand.Logic.Reset(7)
		o1, free1 := makeFixture()
		defer free1()
		o1.Update = updateFuncProjTrail
		o1.CallUpdate()

		// Fixture 2: direct call with int32 pointer conversion and discarded result.
		s.Rand.Logic.Reset(7)
		o2, free2 := makeFixture()
		defer free2()
		_ = nox_xxx_updateProjTrail_53AEC0(int32(uintptr(o2.CObj())))

		if o1.ForceVec != o2.ForceVec {
			t.Fatalf("ForceVec mismatch: call=%v direct=%v", o1.ForceVec, o2.ForceVec)
		}
	})
}

func TestUpdateFuncDescriptorsUnique(t *testing.T) {
	all := []*server.UpdateFunc{
		updateFuncPlayer,
		updateFuncProjectile,
		updateFuncSpellFly,
		updateFuncAntiSpellProj,
		updateFuncDoor,
		updateFuncSpark,
		updateFuncProjTrail,
		updateFuncPush,
		updateFuncTrigger,
		updateFuncToggle,
		updateFuncMonster,
		updateFuncLoopAndDamage,
		updateFuncElevator,
		updateFuncElevatorShaft,
		updateFuncPhantomPlayer,
		updateFuncObelisk,
		updateFuncLifetime,
		updateFuncMagicMissile,
		updateFuncPixie,
		updateFuncShootingTrap,
		updateFuncTeleportPentagram,
		updateFuncInvisiblePentagram,
		updateFuncSwitch,
		updateFuncBlow,
		updateFuncMover,
		updateFuncBlackPowderBarrel,
		updateFuncOneSecondDie,
		updateFuncWaterBarrel,
		updateFuncSelfDestruct,
		updateFuncBlackPowderBurn,
		updateFuncDeathBall,
		updateFuncDeathBallFragment,
		updateFuncMoonglow,
		updateFuncSentryGlobe,
		updateFuncTelekinesis,
		updateFuncFist,
		updateFuncMeteorShower,
		updateFuncMeteorExplode,
		updateFuncToxicCloud,
		updateFuncSmallToxicCloud,
		updateFuncArachnaphobia,
		updateFuncExpire,
		updateFuncBreak,
		updateFuncOpen,
		updateFuncBreakAndRemove,
		updateFuncChakramInMotion,
		updateFuncFlag,
		updateFuncTrapDoor,
		updateFuncGameBall,
		updateFuncCrown,
		updateFuncUndeadKiller,
		updateFuncHarpoon,
		updateFuncMonsterGenerator,
		updateFuncPlayerObserver,
		updateFuncPlayerMonsterBot,
		updateFuncFlameCleanse,
		updateFuncMkgmtime,
	}
	if len(all) != 57 {
		t.Fatalf("expected 57 descriptors, got %d", len(all))
	}
	seenPtr := make(map[*server.UpdateFunc]string, len(all))
	seenName := make(map[string]*server.UpdateFunc, len(all))
	for _, d := range all {
		if d == nil {
			t.Fatalf("nil descriptor in list")
		}
		name := d.Name()
		if name == "" {
			t.Fatalf("empty name for descriptor %p", d)
		}
		if prev, ok := seenPtr[d]; ok {
			t.Fatalf("duplicate descriptor pointer %p for %q and %q", d, prev, name)
		}
		if prev, ok := seenName[name]; ok {
			t.Fatalf("duplicate descriptor name %q for %p and %p", name, prev, d)
		}
		seenPtr[d] = name
		seenName[name] = d
	}

	// Verify exported getters return the canonical package descriptors.
	if Get_nox_xxx_updatePlayer_4F8100() != updateFuncPlayer {
		t.Fatalf("Get_nox_xxx_updatePlayer_4F8100 identity mismatch")
	}
	if Get_nox_xxx_updatePlayerObserver_4E62F0() != updateFuncPlayerObserver {
		t.Fatalf("Get_nox_xxx_updatePlayerObserver_4E62F0 identity mismatch")
	}
	if Get_nox_xxx_updatePlayerMonsterBot_4FAB20() != updateFuncPlayerMonsterBot {
		t.Fatalf("Get_nox_xxx_updatePlayerMonsterBot_4FAB20 identity mismatch")
	}
	if Get_nox_xxx_updateHarpoon_54F380() != updateFuncHarpoon {
		t.Fatalf("Get_nox_xxx_updateHarpoon_54F380 identity mismatch")
	}
	if Get_nox_xxx_updatePixie_53CD20() != updateFuncPixie {
		t.Fatalf("Get_nox_xxx_updatePixie_53CD20 identity mismatch")
	}
	if Get_nox_xxx___mkgmtime_538280() != updateFuncMkgmtime {
		t.Fatalf("Get_nox_xxx___mkgmtime_538280 identity mismatch")
	}
}

func TestUpdateFuncGCSafety(t *testing.T) {
	old := Nox_xxx_updatePlayer_4F8100
	defer func() { Nox_xxx_updatePlayer_4F8100 = old }()

	var calls int
	Nox_xxx_updatePlayer_4F8100 = func(up *server.Object) {
		calls++
		up.Field34 = 999
	}

	cls := alloc.NewClassT("test_gc_update_obj", server.Object{}, 4)
	defer cls.Free()
	obj := cls.NewObject()
	obj.Update = Get_nox_xxx_updatePlayer_4F8100()

	// Force GC while the only reference on the object sits in custom-allocated memory.
	runtime.GC()
	runtime.GC()

	if obj.Update != updateFuncPlayer {
		t.Fatalf("Update descriptor changed after GC: %p != %p", obj.Update, updateFuncPlayer)
	}
	obj.CallUpdate()
	if calls != 1 || obj.Field34 != 999 {
		t.Fatalf("unexpected call result after GC: calls=%d field34=%d", calls, obj.Field34)
	}
}

func benchUpdateCallback(obj *server.Object) {
	obj.Field34++
}

var (
	benchOldUpdateToken = ccall.Register("bench_update_callback", func(a *ccall.Args) ccall.Ret {
		benchUpdateCallback((*server.Object)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	benchNewUpdateDesc = server.NewUpdate("bench_update_callback", benchUpdateCallback)
)

func BenchmarkObjectUpdateDispatch(b *testing.B) {
	b.Run("ccall_token", func(b *testing.B) {
		var obj server.Object
		tok := benchOldUpdateToken
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ccall.CallVoidPtr(tok, obj.CObj())
		}
	})

	b.Run("typed_descriptor", func(b *testing.B) {
		var obj server.Object
		obj.Update = benchNewUpdateDesc
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			obj.CallUpdate()
		}
	})
}
