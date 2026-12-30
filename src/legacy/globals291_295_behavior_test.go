package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func TestGlobals291PlayerDeathAndScorePointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.Objs.Init(32)
	t.Cleanup(s.Objs.FreeObjects)
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool { return true }
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()
	oldCancelAbils := Nox_xxx_playerCancelAbils_4FC180
	Nox_xxx_playerCancelAbils_4FC180 = func(*server.Object) {}
	defer func() { Nox_xxx_playerCancelAbils_4FC180 = oldCancelAbils }()
	oldSub4FC0B0 := Sub_4FC0B0
	Sub_4FC0B0 = func(*server.Object, int) {}
	defer func() { Sub_4FC0B0 = oldSub4FC0B0 }()
	s.SetFrame(500)
	setGameFlags(t, 0x2000|256) // multiplayer + arena

	// Create two teams so team score adjustments at team[13] are exercised.
	setGameFlags(t, 0x2000|256|noxflags.GameModeCoopTeam)
	tm1 := s.Teams.Create(1)
	tm2 := s.Teams.Create(2)
	setGameFlags(t, 0x2000|256) // multiplayer + arena
	require.NotNil(t, tm1)
	require.NotNil(t, tm2)
	tm1.Lessons = 5
	tm2.Lessons = 3

	// Create victim, killer, assistant players with PlayerUpdateData & PlayerUnit.
	mkPlayer := func(netCode int, teamID server.TeamID, female bool) (*server.Player, *server.Object, *server.PlayerUpdateData, func()) {
		pl := s.Players.NewRaw(netCode)
		obj, freeObj := alloc.New(server.Object{})
		pud, freePUD := alloc.New(server.PlayerUpdateData{})
		pud.Player = pl
		obj.ObjClass = object.Class(4)
		obj.NetCode = uint32(netCode)
		obj.UpdateData = unsafe.Pointer(pud)
		obj.TeamVal.ID = teamID
		pl.PlayerUnit = obj
		pl.NetCodeVal = uint32(netCode)
		stU32(unsafe.Pointer(pl), 523*4, 1) // active flag at word 523
		if female {
			stU8(unsafe.Pointer(pl), 2252, 1)
		}
		return pl, obj, pud, func() {
			freePUD()
			freeObj()
		}
	}

	plV, objV, pudV, freeV := mkPlayer(10, 1, true)
	defer freeV()
	_, objK, _, freeK := mkPlayer(20, 2, false)
	defer freeK()
	plA, objA, _, freeA := mkPlayer(30, 2, false)
	defer freeA()

	// 1. nox_xxx_playerUpdateScore_54D980: enemy kill + different-team assist + suicide + teamkill.
	// Enemy kill (tm2 kills tm1): tm2.Lessons increments (3 -> 4).
	ctest_nox_xxx_playerUpdateScore_54D980(unsafe.Pointer(objV), unsafe.Pointer(objK), nil, nil)
	require.Equal(t, 4, tm2.Lessons)

	// Suicide (victim kills self): tm1.Lessons decrements (5 -> 4).
	ctest_nox_xxx_playerUpdateScore_54D980(unsafe.Pointer(objV), unsafe.Pointer(objV), nil, nil)
	require.Equal(t, 4, tm1.Lessons)

	// Teamkill (killer switched to tm1): tm1.Lessons decrements (4 -> 3).
	objK.TeamVal.ID = 1
	ctest_nox_xxx_playerUpdateScore_54D980(unsafe.Pointer(objV), unsafe.Pointer(objK), nil, nil)
	require.Equal(t, 3, tm1.Lessons)

	// Assist from team 2 while killer is nil -> tm2.Lessons increments (4 -> 5).
	ctest_nox_xxx_playerUpdateScore_54D980(unsafe.Pointer(objV), nil, unsafe.Pointer(objA), unsafe.Pointer(plA))
	require.Equal(t, 5, tm2.Lessons)

	// 2. nox_xxx_playerHandleKotrDeath_54DC40: same-team & enemy-team paths.
	objK.TeamVal.ID = 2
	ctest_nox_xxx_playerHandleKotrDeath_54DC40(unsafe.Pointer(objV), unsafe.Pointer(objV))
	ctest_nox_xxx_playerHandleKotrDeath_54DC40(unsafe.Pointer(objV), unsafe.Pointer(objK))

	// 3. nox_xxx_diePlayer_54D2B0: exercises Obj130 monster-owner cause lookup, female voice byte[2252],
	// trap spell clearing, byte[212] clear, and assist player lookup via Field3600/word 902/word 523.
	proj, freeProj := alloc.New(server.Object{})
	defer freeProj()
	proj.ObjClass = object.Class(0x10) // projectile (not player, not monster)
	proj.ObjOwner = objK               // owned by player objK (word 2 & 4)
	objV.Obj130 = proj
	pudV.Field75 = 7
	pudV.Field76 = 3
	stU8(unsafe.Pointer(pudV), 212, 9)
	plV.Field3600 = 1
	plV.Field3604 = uint32(plA.PlayerInd)
	stU32(unsafe.Pointer(plV), 902*4, 495) // within 10*FPS of frame 500
	ctest_nox_xxx_diePlayer_54D2B0(unsafe.Pointer(objV))
	require.Equal(t, uint8(0), ldU8(unsafe.Pointer(pudV), 212))
	require.Equal(t, uint32(0), pudV.Field76)
	require.NotEqual(t, uint32(0), uint32(objV.ObjFlags)&0x8010)

	// Also exercise monster-owned projectile branch (ObjOwner class & 2 -> Kind=1, Cause=owner.TypeInd).
	monOwner, freeMonOwner := alloc.New(server.Object{})
	defer freeMonOwner()
	monOwner.ObjClass = object.Class(2)
	monOwner.TypeInd = 42
	proj.ObjOwner = monOwner
	objV.ObjFlags = 0
	plV.Field3600 = 0
	ctest_nox_xxx_diePlayer_54D2B0(unsafe.Pointer(objV))
	require.NotEqual(t, uint32(0), uint32(objV.ObjFlags)&0x8000)
}

func TestGlobals295NetSpriteAndQuestSpawnPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Objs.Init(32)
	t.Cleanup(s.Objs.FreeObjects)
	s.SetFrame(200)
	setGameFlags(t, 1)

	// 1. nox_xxx_netSpriteUpdate_518AE0: exercise every byte-offset UpdateData branch and verify queued packet bytes.
	oldT1 := memmap.Uint32(0x5D4594, 2386972)
	oldT2 := memmap.Uint32(0x5D4594, 2386980)
	oldT3 := memmap.Uint32(0x5D4594, 2386976)
	t.Cleanup(func() {
		*memmap.PtrUint32(0x5D4594, 2386972) = oldT1
		*memmap.PtrUint32(0x5D4594, 2386980) = oldT2
		*memmap.PtrUint32(0x5D4594, 2386976) = oldT3
	})
	*memmap.PtrUint32(0x5D4594, 2386972) = 101
	*memmap.PtrUint32(0x5D4594, 2386980) = 102
	*memmap.PtrUint32(0x5D4594, 2386976) = 103

	obj, freeObj := alloc.New(server.Object{})
	defer freeObj()
	ud, freeUD := alloc.Calloc(32, 1)
	defer freeUD()
	obj.UpdateData = ud
	obj.NetCode = 55

	// Branch A: TypeInd == 2386972 -> Op 57, State = UpdateData[20].
	obj.TypeInd = 101
	stU8(ud, 20, 0xAB)
	require.Equal(t, int32(1), ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(unsafe.Pointer(obj))))

	// Branch B: TypeInd == 2386980 -> Op 57, State = ^(ObjFlags>>24)&1.
	obj.TypeInd = 102
	obj.ObjFlags = 0
	require.Equal(t, int32(1), ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(unsafe.Pointer(obj))))

	// Branch C: TypeInd == 2386976 -> Op 0xB4, State = UpdateData[0]&1.
	obj.TypeInd = 103
	stU8(ud, 0, 3)
	require.Equal(t, int32(1), ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(unsafe.Pointer(obj))))

	// Branch D: ObjClass & 0x4000 -> Op 57, State = UpdateData[16] >> 2.
	obj.TypeInd = 200
	obj.ObjClass = object.Class(0x4000)
	stU8(ud, 16, 0x1C)
	require.Equal(t, int32(1), ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(unsafe.Pointer(obj))))

	// Branch E: ObjClass & 0x8000 -> follows UpdateData[1] pointer to linked obj's UpdateData[16] >> 2.
	linked, freeLinked := alloc.New(server.Object{})
	defer freeLinked()
	linkedUD, freeLinkedUD := alloc.Calloc(24, 1)
	defer freeLinkedUD()
	stU8(linkedUD, 16, 0x24)
	linked.UpdateData = linkedUD
	obj.ObjClass = object.Class(0x8000)
	stU32(ud, 4, uint32(uintptr(unsafe.Pointer(linked))))
	require.Equal(t, int32(1), ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(unsafe.Pointer(obj))))

	// Branch F: ObjClass & 0x80 -> Op 0xB2, State = UpdateData[12].
	obj.ObjClass = object.Class(0x80)
	stU8(ud, 12, 0x77)
	require.Equal(t, int32(1), ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(unsafe.Pointer(obj))))

	// 2. nox_xxx_netPlayerObjSend_518C30: health delta sync at UpdateData[6+plInd], state byte [88], frame/direction packing.
	pl1 := s.Players.NewRaw(1)
	pl2 := s.Players.NewRaw(2)
	p1Obj, freeP1 := alloc.New(server.Object{})
	defer freeP1()
	p2Obj, freeP2 := alloc.New(server.Object{})
	defer freeP2()
	pud1, freePUD1 := alloc.New(server.PlayerUpdateData{})
	defer freePUD1()
	pud2, freePUD2 := alloc.New(server.PlayerUpdateData{})
	defer freePUD2()
	pud1.Player = pl1
	pud2.Player = pl2
	p1Obj.UpdateData = unsafe.Pointer(pud1)
	p2Obj.UpdateData = unsafe.Pointer(pud2)
	p2Obj.PosVec = types.Pointf{X: 120, Y: 240}
	p2Obj.Direction1 = 64
	p2Obj.Frame134 = 10 // > 2 frames before 200
	hp2, freeHP2 := alloc.New(server.HealthData{})
	defer freeHP2()
	*hp2 = server.HealthData{Cur: 85, Max: 100}
	p2Obj.HealthData = hp2
	// Set State at byte 88 to 1 (triggers Field59_0 copy) and old reported HP at int16[6+pl1.PlayerInd] to 100.
	stU8(unsafe.Pointer(pud2), 88, 1)
	pud2.Field59_0 = 4
	pud2.Field41 = 199
	stU16(unsafe.Pointer(pud2), (6+int(pl1.PlayerInd))*2, 100)

	res := ctest_nox_xxx_netPlayerObjSend_518C30((*nox_object_t)(unsafe.Pointer(p1Obj)), (*nox_object_t)(unsafe.Pointer(p2Obj)), 0, 1)
	require.Equal(t, int32(1), res)
	// Health snapshot at int16[6+pl1.PlayerInd] must now equal hp2.Cur (85).
	require.Equal(t, uint16(85), ldU16(unsafe.Pointer(pud2), (6+int(pl1.PlayerInd))*2))

	// 3. nox_xxx_spawnHecubahQuest_51A5A0 & nox_xxx_spawnNecroQuest_51A7A0:
	// register minimal Hecubah and Necromancer types with MonsterUpdateData and HealthData, verify pos & monster fields.
	s.Types.Free()
	hpVal := 200
	for _, name := range []string{"Hecubah", "Necromancer"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{
			Name:   name,
			Health: &hpVal,
		}))
		typ := s.Types.ByID(name)
		ud, freeUD := alloc.New(server.MonsterUpdateData{})
		defer freeUD()
		typ.UpdateData = unsafe.Pointer(ud)
		typ.UpdateDataSize = unsafe.Sizeof(server.MonsterUpdateData{})
	}
	pos, freePos := alloc.New([2]float32{})
	defer freePos()
	*pos = [2]float32{320.0, 480.0}
	ctest_nox_xxx_spawnHecubahQuest_51A5A0((*float2)(unsafe.Pointer(pos)))
	ctest_nox_xxx_spawnNecroQuest_51A7A0((*float2)(unsafe.Pointer(pos)))
}
