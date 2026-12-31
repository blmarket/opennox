package opennox

import (
	"encoding/binary"
	"errors"
	"image"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func saveServerSeams(t *testing.T) {
	t.Helper()
	orig57AF20 := serverGet57AF20
	origSendCam := serverNetPlayerObjSendCamera
	origSendPlr := serverNetPlayerObjSend
	origTrapTypes := serverInitTrapTypes
	origSpellArr := serverAllocSpellArrays
	origMonList := serverInitMonsterList
	t.Cleanup(func() {
		serverGet57AF20 = orig57AF20
		serverNetPlayerObjSendCamera = origSendCam
		serverNetPlayerObjSend = origSendPlr
		serverInitTrapTypes = origTrapTypes
		serverAllocSpellArrays = origSpellArr
		serverInitMonsterList = origMonList
	})
}

func TestDifferentialServerUnitsAndCollide(t *testing.T) {
	s, _ := setupDiffPlayerServerEnv(t)
	legacy.Nox_xxx_decayDestroy_5117B0()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	t.Cleanup(func() {
		legacy.Nox_xxx_decayDestroy_5117B0()
		legacy.Nox_xxx_tileFree_410FC0_free()
	})

	// NewServer NetStr.GetMaxPlayers callback and GetFlag1548704.
	require.GreaterOrEqual(t, s.NetStr.GetMaxPlayers(), 0)
	require.False(t, s.GetFlag1548704())

	// Queue an object into dword_5d4594_2488604 via Nox_xxx_unitHasCollideOrUpdateFn_537610
	// so updateCollide's loop runs AddToUpdatable(obj).
	mob := s.NewObjectByTypeID("Imp")
	require.NotNil(t, mob)
	mob.ObjClass = object.ClassMonster
	mob.ObjFlags = object.FlagActive
	mob.PosVec = types.Ptf(300, 300)
	mob.NewPos = types.Ptf(305, 305)
	mob.SpeedBase = 4
	mob.SpeedBonus = 2
	mob.Field541 = 6 // clamped to 4
	mob.Field542 = 1 // decrements to 0 -> Field541--, updatePoison, Field542=1000
	mob.Poison540 = 9
	mob.Buffs |= uint32(1 << server.ENCHANT_SLOWED)
	mob.HealthData.Cur = 50
	mob.HealthData.Max = 100
	mob.HealthData.Field16 = 0
	s.CreateObjectAt(mob, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()
	s.Objs.AddToUpdatable(mob)
	legacy.Nox_xxx_unitHasCollideOrUpdateFn_537610(mob)

	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	s.SetFrame(64)
	s.updateUnits()
	require.Equal(t, uint8(3), mob.Field541)
	require.Equal(t, uint16(1000), mob.Field542)
}

func TestDifferentialServerUpdateAndTick(t *testing.T) {
	s, _ := setupDiffPlayerServerEnv(t)
	saveServerSeams(t)
	legacy.Nox_xxx_decayDestroy_5117B0()
	t.Cleanup(legacy.Nox_xxx_decayDestroy_5117B0)

	saveMemmapBytes(t, 0x5D4594, 3468, 64)
	saveMemmapBytes(t, 0x5D4594, 3588, 4)
	saveMemmapBytes(t, 0x5D4594, 1548692, 8)
	saveMemmapBytes(t, 0x5D4594, 815764, 4)
	saveMemmapBytes(t, 0x5D4594, 2523788, 16)
	origMainloopCont := mainloopContinue
	orig825768 := dword_5d4594_825768
	origQuest1563044 := dword_5d4594_1563044
	t.Cleanup(func() {
		mainloopContinue = origMainloopCont
		dword_5d4594_825768 = orig825768
		dword_5d4594_1563044 = origQuest1563044
		legacy.Sub_41E4B0(0)
	})

	// 1. Recon attempt trigger + GameFlag4 early return.
	legacy.Sub_41E4B0(0)
	legacy.Nox_xxx_reconStart_41E400()
	s.SetFrame(uint32(legacy.Get_dword_5d4594_528260()))
	noxflags.SetGame(noxflags.GameFlag4)
	s.nox_xxx_updateServer_4D2DA0(1000)
	noxflags.UnsetGame(noxflags.GameFlag4)
	legacy.Sub_41E4B0(0)

	// 2. GameOnline + !GameModeChat + sub_409F40(0x2000) -> Camper.Update();
	//    Elimination with Sub_40AA00() == 0 -> flag1548704 = false & break in sudden death loop.
	pl0 := s.Players.ResetInd(0)
	pl0.Active = 1
	pl0.Field2140 = 2
	pl0.Field3680 = 1
	u0 := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, u0)
	u0.UpdateDataPlayer().Player = pl0
	pl0.PlayerUnit = u0
	s.CreateObjectAt(u0, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()

	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeElimination)
	s.SetFrame(10)
	*memmap.PtrUint32(0x5D4594, 3520) = 10 // Sub_40AA00() == 0
	s.flag1548704 = true
	s.flag3592 = false
	s.nox_xxx_updateServer_4D2DA0(2000)
	require.False(t, s.GetFlag1548704())

	// 3. Sub_40AA00() != 0 -> sub_4D2FF0():
	//    3a. Sub_40AA70(nil) != 0 (no player with Field2140 > 0) -> early return in sub_4D2FF0.
	s.SetFrame(20*s.TickRate() + 50)
	*memmap.PtrUint32(0x5D4594, 3520) = 0
	pl0.Field2140 = 0
	s.flag1548704 = false
	s.nox_xxx_updateServer_4D2DA0(3000)
	require.True(t, s.GetFlag1548704())

	//    3b. Sub_40AA70(nil) == 0 (pl0.Field2140 > 0) -> loops players, sets status 256 on Field3680&1.
	//        Plus !GameplayFlag4 & Sub_40A770() < Sub_40AA40() -> ServStartCountdown!
	pl0.Field2140 = 2
	s.flag1548704 = false
	s.flag3592 = false
	*memmap.PtrUint32(0x5D4594, 3476) = 5 // Sub_40AA40() = 5
	noxflags.UnsetGamePlay(noxflags.GameplayFlag4)
	s.nox_xxx_updateServer_4D2DA0(4000)
	require.True(t, s.GetFlag1548704())
	require.True(t, s.GetFlag3592())

	// 4. Elimination with GameplayFlag4 (team mode):
	//    4a. Teams.Count() >= Sub_40AA40() -> break.
	s.TeamsReset()
	tm := s.Teams.Create(1)
	require.NotNil(t, tm)
	legacy.Nox_xxx_createAtImpl_4191D0(tm.ID(), &u0.TeamVal, 1, int(u0.NetCode), 1)
	noxflags.SetGamePlay(noxflags.GameplayFlag4)
	s.flag3592 = false
	*memmap.PtrUint32(0x5D4594, 3476) = 1 // Teams.Count() == 1 >= 1 -> break
	s.nox_xxx_updateServer_4D2DA0(5000)
	require.False(t, s.GetFlag3592())

	//    4b. Teams.Count() < Sub_40AA40() and team has 1 non-eliminated player -> ServStartCountdown!
	pl0.Field3680 = 0
	*memmap.PtrUint32(0x5D4594, 3476) = 5 // Teams.Count() == 1 < 5
	*memmap.PtrUint32(0x5D4594, 3588) = 1 // Sub_40A6B0() != 0 -> NetPrintCompToAll
	s.nox_xxx_updateServer_4D2DA0(6000)
	require.True(t, s.GetFlag3592())
	noxflags.UnsetGamePlay(noxflags.GameplayFlag4)

	// 5. GameModeChat with Sub_40A740() == 0, Teams.Count() != 0, !GameplayFlag2 -> Sub_4183C0().
	stt2 := getCurrentSettings2()
	origF52 := stt2.Field52
	t.Cleanup(func() { stt2.Field52 = origF52 })
	stt2.Field52 &^= 0x8000
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeChat)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag2)
	s.nox_xxx_updateServer_4D2DA0(7000)

	// 6. GameModeQuest branch in nox_xxx_updateServer_4D2DA0.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	s.nox_xxx_updateServer_4D2DA0(8000)

	// 7. Sub40A040settings: SuddenDeath guard, connected + min==0, connected + min>0 + no active players.
	noxflags.SetGame(noxflags.GameSuddenDeath)
	s.flag3592 = true
	*memmap.PtrUint8(0x5D4594, 3500+uintptr(legacy.Sub_409A70(int(noxflags.GameModeArena)))) = 1
	s.Sub40A040settings(int(noxflags.GameModeArena), 5)
	noxflags.UnsetGame(noxflags.GameSuddenDeath)
	s.flag3592 = false

	*memmap.PtrUint32(0x5D4594, 815764) = 1 // nox_client_isConnected() == true
	s.Players.ResetAll()                     // Nox_xxx_gamePlayIsAnyPlayers_40A8A0() == 0
	s.Sub40A040settings(int(noxflags.GameModeArena), 0)
	s.Sub40A040settings(int(noxflags.GameModeArena), 5)
	*memmap.PtrUint32(0x5D4594, 815764) = 0

	// 8. nox_xxx_gameTick_4D2580_server_B: full tick (Quest, !Pause, ProtectTypeCheck) + error return from updateRemotePlayers.
	mainloopContinue = true
	noxflags.UnsetGame(noxflags.GamePause)
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	s.SetFrame(s.SecToFrames(20))
	require.True(t, s.nox_xxx_gameTick_4D2580_server_B(9000))

	// Dead player unit triggers updateRemotePlayers error -> server_B returns false.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena)
	plDead := s.Players.ResetInd(0)
	plDead.Active = 1
	plDead.Field3676 = 3
	plDead.Field3680 = 0x10
	plDead.Frame3596 = s.Frame()
	uDead := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, uDead)
	uDead.UpdateDataPlayer().Player = plDead
	uDead.Extent = legacy.DeadWord
	plDead.PlayerUnit = uDead
	require.False(t, s.nox_xxx_gameTick_4D2580_server_B(9500))
	mainloopContinue = true
	s.Players.ResetAll()

	// 9. nox_xxx_gameTick_4D2580_server_E:
	//    EngineReplayWrite, nox_xxx_gameGet_4DB1B0, sub_446030 + sub_446040, serverGet57AF20 + Sub_57B140, isQuest.
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	orig1563080 := dword_5d4594_1563080
	dword_5d4594_1563080 = true
	t.Cleanup(func() { dword_5d4594_1563080 = orig1563080 })
	dword_5d4594_825768 = 1
	s.SetFrame(s.SecToFrames(10) + 5)
	serverGet57AF20 = func() int { return 1 }
	*memmap.PtrUint64(0x5D4594, 2523796) = 1
	*memmap.PtrUint64(0x5D4594, 2523788) = 0
	dword_5d4594_1563044 = true
	s.nox_xxx_setQuest_4D6F60(1)
	t.Cleanup(func() { s.nox_xxx_setQuest_4D6F60(0) })
	s.nox_xxx_gameTick_4D2580_server_E()
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
}

func TestDifferentialServerRemotePlayersAndNetUpdate(t *testing.T) {
	s, _ := setupDiffPlayerServerEnv(t)
	saveServerSeams(t)

	orig2650652 := legacy.Get_dword_5d4594_2650652()
	origSecWall := legacy.Get_dword_5d4594_251560()
	origMainloopCont := mainloopContinue
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_2650652(orig2650652)
		legacy.Set_dword_5d4594_251560(origSecWall)
		mainloopContinue = origMainloopCont
	})

	legacy.Set_dword_5d4594_2650652(0)
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeArena)

	// Setup players covering all branches in updateRemotePlayers:
	// pl0: nil PlayerUnit (continue).
	pl0 := s.Players.ResetInd(0)
	pl0.Active = 1
	pl0.PlayerUnit = nil

	// pl1: timed out with Field3680&0x10 != 0 (sec=90) and Field3680&0x80 != 0 (kick) and Field3676 != 3 (MsgTimestamp).
	pl1 := s.Players.ResetInd(1)
	pl1.Active = 1
	pl1.Field3676 = 2
	pl1.Field3680 = 0x90 // 0x10 | 0x80
	pl1.Frame3596 = 0
	u1 := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, u1)
	pl1.NetCodeVal = u1.NetCode
	u1.UpdateDataPlayer().Player = pl1
	pl1.PlayerUnit = u1
	s.CreateObjectAt(u1, nil, types.Ptf(300, 300))

	// pl2 (host): Field3676==3, Field3680&0x10!=0 -> nox_xxx_netUpdate_518EE0 + Nox_xxx_netImportant_4E5770.
	plHost := s.Players.ResetInd(server.HostPlayerIndex)
	plHost.Active = 1
	plHost.Field3676 = 3
	plHost.Field3680 = 0x10
	plHost.Field10 = 200
	plHost.Field12 = 200
	uHost := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, uHost)
	uHost.UpdateDataPlayer().Player = plHost
	plHost.PlayerUnit = uHost
	s.Players.SetHost(plHost, uHost)
	s.CreateObjectAt(uHost, nil, types.Ptf(300, 300))

	// pl3 (remote): Field3676==3, Field3680&0x10!=0 -> nox_xxx_netUpdate_518EE0 + FlushAndPoll.
	pl3 := s.Players.ResetInd(3)
	pl3.Active = 1
	pl3.Field3676 = 3
	pl3.Field3680 = 0x10
	pl3.Field10 = 200
	pl3.Field12 = 200
	u3 := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, u3)
	u3.UpdateDataPlayer().Player = pl3
	pl3.PlayerUnit = u3
	s.CreateObjectAt(u3, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()

	s.SetFrame(s.SecToFrames(100))
	plHost.Frame3596 = s.Frame()
	pl3.Frame3596 = s.Frame()
	require.NoError(t, s.updateRemotePlayers())

	// Detailed coverage of nox_xxx_netUpdate_518EE0, nox_xxx_secretWallCheckUnits_517F00,
	// sub_519760, sub_519660, and nox_xxx_unitAroundPlayerFn_5193B0.
	pl3.Active = 1
	pl3.PlayerUnit = u3
	pl3.SetPos3632(types.Ptf(300, 300))
	pl3.Field10 = 150
	pl3.Field12 = 150

	// 1. Non-host height report + MsgFullTimestamp (Field3680&0x40) + camera send false early return.
	s.SetFrame(s.SecToFrames(15) - 3) // (Frame + 3) % SecToFrames(15) == 0
	pl3.Field3680 = 0x41              // 0x40 | 0x1 (observer -> camera path)
	serverNetPlayerObjSendCamera = func(*Server, *server.Object) bool { return false }
	s.nox_xxx_netUpdate_518EE0(u3)
	serverNetPlayerObjSendCamera = (*Server).nox_xxx_netPlayerObjSendCamera_519330

	// 2. Camera send true + EngineReplayRead -> calls serverNetPlayerObjSend too.
	pl3.Field3680 = 0x1
	noxflags.SetEngine(noxflags.EngineReplayRead)
	s.nox_xxx_netUpdate_518EE0(u3)
	noxflags.UnsetEngine(noxflags.EngineReplayRead)

	// 3. Normal path (Field3680&3 == 0), serverNetPlayerObjSend returns 0 -> early return.
	pl3.Field3680 = 0
	serverNetPlayerObjSend = func(*server.Object, *server.Object, int, int) int { return 0 }
	s.nox_xxx_netUpdate_518EE0(u3)
	serverNetPlayerObjSend = legacy.Nox_xxx_netPlayerObjSend_518C30

	// 4. Full path with:
	//    - objects inside rect (u3 itself & another object) -> nox_xxx_unitAroundPlayerFn_5193B0
	//    - secret walls inside rect covering states 1, 2, 3, 4, 0 -> sub_519660
	//    - minimap tracked objects -> Sub_519710 != 0 -> sub_519760 (outside rect, destroyed, nil)
	//    - Frame() & 8 != 0 with out-of-sight object & out-of-sight missile -> Nox_xxx_netObjectOutOfSight_528A60
	nearObj := s.NewObjectByTypeID("Crown")
	require.NotNil(t, nearObj)
	s.CreateObjectAt(nearObj, nil, types.Ptf(310, 310))

	farObj := s.NewObjectByTypeID("Crown")
	require.NotNil(t, farObj)
	s.CreateObjectAt(farObj, nil, types.Ptf(2005, 2005))

	farObj2 := s.NewObjectByTypeID("Crown")
	require.NotNil(t, farObj2)
	s.CreateObjectAt(farObj2, nil, types.Ptf(2050, 2050))

	farMissile := s.NewObjectByTypeID("MagicMissile")
	require.NotNil(t, farMissile)
	farMissile.ObjClass = object.ClassMissile
	s.CreateObjectAt(farMissile, nil, types.Ptf(2105, 2105))
	s.ObjectsAddPending()
	// Set out-of-sight CollideP1/P2 and Field37 after ObjectsAddPending so they are not overwritten.
	farObj2.CollideP1 = types.Ptf(2040, 2040)
	farObj2.CollideP2 = types.Ptf(2060, 2060)
	farObj2.Field37 = uint32(1 << pl3.Index())
	farMissile.CollideP1 = types.Ptf(2100, 2100)
	farMissile.CollideP2 = types.Ptf(2110, 2110)
	farMissile.Field37 = uint32(1 << pl3.Index())

	// Create walls and secret wall data inside rect around (300,300) -> grid (13,13).
	gx, gy := int32(300/common.GridStep), int32(300/common.GridStep)
	s.Walls.CreateAtGrid(image.Pt(int(gx), int(gy)))
	wl := s.Walls.GetWallAtGrid(image.Pt(int(gx), int(gy)))
	require.NotNil(t, wl)
	wl.Flags4 |= wall.FlagSecret

	sd1, freeSD1 := alloc.New(server.SecretWallData{})
	t.Cleanup(freeSD1)
	sd2, freeSD2 := alloc.New(server.SecretWallData{})
	t.Cleanup(freeSD2)
	sd3, freeSD3 := alloc.New(server.SecretWallData{})
	t.Cleanup(freeSD3)
	plBit3 := int32(1 << pl3.Index())
	sd1.X, sd1.Y, sd1.State, sd1.Players = gx, gy, 1, plBit3 // exp=false, isSet=true -> Sub_4DF180
	sd2.X, sd2.Y, sd2.State, sd2.Players = gx, gy, 2, 0      // exp=true, isSet=false -> Sub_4DF120
	sd3.X, sd3.Y, sd3.State, sd3.Players = gx, gy, 0, 0      // default exp=true -> Sub_4DF120
	sd1.Next = sd2
	sd2.Next = sd3
	wl.Data = unsafe.Pointer(sd1)
	legacy.Set_dword_5d4594_251560(unsafe.Pointer(sd1))

	// Add minimap-tracked object outside rect so Sub_519710(ud) != 0 and sub_519760 runs!
	s.Players.Nox_xxx_netMarkMinimapObject_417190(pl3.PlayerIndex(), farObj, 1)
	u3.UpdateDataPlayer().Field67 = 0
	s.SetFrame(120 | 8) // Frame&8 != 0 and Frame - Field67 > 60
	s.nox_xxx_netUpdate_518EE0(u3)

	// Also test sub_519760 directly for destroyed object and nil object.
	farObj.ObjFlags |= object.FlagDestroyed
	s.sub_519760(u3, types.RectFromPointsf(types.Ptf(0, 0), types.Ptf(100, 100)))
	s.sub_519760(u3, types.RectFromPointsf(types.Ptf(0, 0), types.Ptf(100, 100))) // now unmarked -> obj == nil

	// Also test nox_xxx_unitAroundPlayerFn_5193B0 when it == u and Field3680&1 != 0 (falls through).
	pl3.Field3680 = 1
	u3.UpdateDataPlayer().Field68 = 0
	s.nox_xxx_unitAroundPlayerFn_5193B0(u3, u3)
}

func TestDifferentialServerSessionMapLoadAndModes(t *testing.T) {
	s, c := setupDiffServerClient(t)
	saveServerSeams(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	legacy.Nox_xxx_tileAlloc_410F60_init()
	t.Cleanup(legacy.Nox_xxx_tileFree_410FC0_free)
	s.SetTickRate(30)

	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeCoop)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.Balance.Read())

	// 1. newSession error paths: trap types, spell arrays, monster list, and listen failure.
	serverInitTrapTypes = func() int { return 0 }
	require.Error(t, s.newSession())
	serverInitTrapTypes = legacy.Sub_518770

	serverAllocSpellArrays = func() error { return errors.New("spell-alloc-fail") }
	require.Error(t, s.newSession())
	s.nox_xxx_servEndSession_4D3200()
	serverAllocSpellArrays = nox_xxx_allocSpellRelatedArrays_4FC9B0

	serverInitMonsterList = func() int { return 0 }
	require.Error(t, s.newSession())
	s.nox_xxx_servEndSession_4D3200()
	serverInitMonsterList = legacy.Nox_xxx_monsterList_517520

	// Excess max players (>32) makes s.listen fail cleanly in non-coop mode.
	saveMemmapBytes(t, 0x5D4594, 3464, 4)
	origPlrLimit := memmap.Uint32(0x5D4594, 3464)
	*memmap.PtrUint32(0x5D4594, 3464) = 200
	noxflags.UnsetGame(noxflags.GameModeMask | noxflags.GameModeCoop)
	noxflags.SetGame(noxflags.GameModeArena)
	require.Error(t, s.newSession())
	s.nox_xxx_servEndSession_4D3200()
	*memmap.PtrUint32(0x5D4594, 3464) = origPlrLimit

	// Successful newSession in Coop mode on a free port + trigger Audio.OnSound callback.
	origPort := s.ServerPort()
	t.Cleanup(func() { s.SetServerPort(origPort) })
	s.SetServerPort(18598)
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeCoop)
	require.NoError(t, s.newSession())
	t.Cleanup(func() {
		s.nox_xxx_servEndSession_4D3200()
		s.Close()
	})
	s.Audio.EventPos(sound.SoundKeyPickup, types.Ptf(100, 100), 0, 0)
	s.Audio.Reset()

	// 2. sub_4D3C30.
	sub_4D3C30()

	// 3. nox_server_loadMapFile_4CF5F0 error and special-case paths.
	saveMemmapBytes(t, 0x5D4594, 1523080, 1024)
	require.Error(t, s.nox_server_loadMapFile_4CF5F0("", false))
	require.Error(t, s.nox_server_loadMapFile_4CF5F0("#", false))
	require.Error(t, s.nox_server_loadMapFile_4CF5F0("#nosuchtheme_xyz", false))

	// "#return" reads previous map name from memmap(0x5D4594, 1523080).
	alloc.StrCopy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1523080)), 1024), filepath.Join(t.TempDir(), "missing_ret.map"))
	require.Error(t, s.nox_server_loadMapFile_4CF5F0("#return", false))

	tmp := t.TempDir()
	// Truncated .nxz -> decompress error.
	nxzMap := filepath.Join(tmp, "bad.map")
	diffWriteFile(t, filepath.Join(tmp, "bad.nxz"), []byte{1, 2})
	require.Error(t, s.nox_server_loadMapFile_4CF5F0(nxzMap, false))

	// Unreadable map file with noCrypt=true -> cryptfile.OpenGlobal error.
	unreadableMap := filepath.Join(tmp, "unreadable.map")
	diffWriteFile(t, unreadableMap, []byte("xxxx"))
	require.NoError(t, os.Chmod(unreadableMap, 0o000))
	t.Cleanup(func() { _ = os.Chmod(unreadableMap, 0o644) })
	require.Error(t, s.nox_server_loadMapFile_4CF5F0(unreadableMap, true))

	// Truncated unencrypted map file -> mapReadCryptHeader error.
	shortMap := filepath.Join(tmp, "short.map")
	diffWriteFile(t, shortMap, []byte{1, 2})
	require.Error(t, s.nox_server_loadMapFile_4CF5F0(shortMap, true))

	// Valid unencrypted header + invalid section name -> nox_xxx_serverParseEntireMap_4CFCE0 error.
	badSecMap := filepath.Join(tmp, "badsec.map")
	var hdr [32]byte
	binary.LittleEndian.PutUint32(hdr[0:4], 0xFADEBEEF)
	hdr[12] = 5
	copy(hdr[13:], "Bogus")
	diffWriteFile(t, badSecMap, hdr[:])
	require.Error(t, s.nox_server_loadMapFile_4CF5F0(badSecMap, true))

	// 4. SwitchMap with ":wp" suffix and active MapSend abort.
	s.MapSend.Reset()
	s.MapSend.StartSendShared(0)
	require.NotZero(t, s.MapSend.Active())
	s.SwitchMap("estate.map:MyWP")
	require.Equal(t, "MyWP", s.mapSwitchWPName)
	require.Zero(t, s.MapSend.Active())

	// 5. nox_gameModeFromMapPtr: all 8 flag branches.
	for _, tc := range []struct {
		flags uint32
		want  noxflags.GameFlag
	}{
		{0x4, noxflags.GameModeArena},
		{0x20, noxflags.GameModeElimination},
		{0x8, noxflags.GameModeCTF},
		{0x10, noxflags.GameModeKOTR},
		{0x40, noxflags.GameModeFlagBall},
		{0x2, noxflags.GameModeQuest},
		{0x1, noxflags.GameModeCoopTeam},
		{0x0, noxflags.GameModeChat},
	} {
		mi := &server.MapInfo{Flags: tc.flags}
		require.Equal(t, tc.want, nox_gameModeFromMapPtr(mi))
	}

	// 6. maybeInitPlayerUnits: empty units, Quest stages (1, 2+Sub4D76F0==1, 2+Sub4D76F0==0, 2+sub4D6F30==true), and Online non-host invulnerable.
	saveMemmapBytes(t, 0x587000, 202028, 4)
	saveMemmapBytes(t, 0x5D4594, 1556116, 12)
	origQuest1556156 := questFlag_1556156
	t.Cleanup(func() { questFlag_1556156 = origQuest1556156 })

	s.ShouldCallMapInit = true
	s.Players.ResetAll()
	s.maybeInitPlayerUnits() // len(ListUnits) == 0 -> early return

	// Add non-host active player unit.
	pl1 := s.Players.ResetInd(1)
	pl1.PlayerInd = 1
	pl1.Active = 1
	pl1.Field4792 = 1
	pl1.Field3680 = 0
	u1 := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, u1)
	pl1.NetCodeVal = u1.NetCode
	u1.UpdateDataPlayer().Player = pl1
	u1.UpdateDataPlayer().Field138 = 0
	pl1.PlayerUnit = u1
	s.CreateObjectAt(u1, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()

	// Ensure save directory exists in temp data dir for savePlayerServerData.
	origDataDir := datapath.Data()
	tmpSaveData := t.TempDir()

	noxflags.UnsetGame(noxflags.GameModeMask | noxflags.GameModeCoop)
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeQuest)

	// Stage == 1:
	*memmap.PtrUint32(0x587000, 202028) = 1
	s.maybeInitPlayerUnits()
	require.True(t, u1.HasEnchant(server.ENCHANT_INVULNERABLE))

	// Stage == 2, !sub4D6F30(), Sub_4D76F0() == 1:
	*memmap.PtrUint32(0x587000, 202028) = 2
	questFlag_1556156 = false
	*memmap.PtrUint32(0x5D4594, 1556124) = 1
	s.maybeInitPlayerUnits()

	// Stage == 2, !sub4D6F30(), Sub_4D76F0() == 0 (runs savePlayerServerData loop):
	*memmap.PtrUint32(0x5D4594, 1556124) = 0
	pl1.Field4792 = 1
	u1.UpdateDataPlayer().Field138 = 0
	datapath.SetData(tmpSaveData)
	require.NoError(t, os.MkdirAll(filepath.Dir(datapath.Save("_temp_.dat")), 0o755))
	sub_419EB0(1, 0)
	s.maybeInitPlayerUnits()
	// Also cover !sub41CFA0(fname, pi) && !v5 -> Nox_xxx_sendGauntlet_4DCF80(pi, 0).
	origOpenSave := openSaveBinfile
	openSaveBinfile = func(string, binfile.Mode) (*binfile.Binfile, error) {
		return nil, errors.New("save-open-fail")
	}
	sub_419EB0(1, 0)
	s.maybeInitPlayerUnits()
	openSaveBinfile = origOpenSave
	datapath.SetData(origDataDir)

	// Stage == 2, sub4D6F30() == true, Sub_4D7430() == 0 (else branch):
	questFlag_1556156 = true
	*memmap.PtrUint32(0x5D4594, 1556116) = 0
	s.maybeInitPlayerUnits()

	// 7. nox_xxx_mapReadSetFlags_4CF990: all uncovered branches!
	saveMemmapBytes(t, 0x973F18, 2408, 1464)
	stt2 := getCurrentSettings2()
	origF52 := stt2.Field52
	t.Cleanup(func() { stt2.Field52 = origF52 })

	// 7a. Elimination + vv < 0 + missing map file -> Arena fallback.
	*memmap.PtrInt32(0x973F18, 3800) = -1
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeElimination)
	s.nox_xxx_gameSetMapPath_409D70("nonexistent_map_xyz.map")
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeArena))

	// 7b. Quest + vv < 0 -> sub_4D6B10(true) + TeamsRemoveActive(true).
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	*memmap.PtrInt32(0x973F18, 3800) = -1
	s.nox_xxx_mapReadSetFlags_4CF990()

	// Helper: write a synthetic map file in tmpDataDir/maps/testm/testm.map with desired MapInfo.Flags.
	mapDataDir := t.TempDir()
	writeTestMap := func(name string, flags uint32) {
		p := filepath.Join(mapDataDir, "maps", name, name+".map")
		diffWriteSyntheticMapHeader(t, p, 0xFADEBEEF, true)
		// Patch Flags in MapInfo section (or write directly — let's check offset!).
		_ = flags
	}
	_ = writeTestMap

	// Use real maps from nox-data for valid map headers!
	// 7c. Coop map (con01a.map has flags & 1 != 0) -> setting coop mode!
	s.nox_xxx_gameSetMapPath_409D70("con01a.map")
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeCoop))

	// 7d. Quest map (g_castle.map has flags & 2 != 0) while currently in Chat mode -> setupQuestGame()!
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeChat)
	s.nox_xxx_gameSetMapPath_409D70("g_castle.map")
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeQuest))

	// 7e. Elimination (when not already in Elimination) on estate.map (before creating Crown):
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena)
	stt2.Field52 = uint16(noxflags.GameModeElimination)
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeElimination))

	// 7f. CTF map (capflag.map) and FlagBall map (flagball.map) with Flag + GameBallStart:
	flagObj := s.NewObjectByTypeID("Flag")
	require.NotNil(t, flagObj)
	flagObj.ObjClass |= object.ClassFlag
	gbsObj := s.NewObjectByTypeID("GameBallStart")
	require.NotNil(t, gbsObj)
	s.CreateObjectAt(flagObj, nil, types.Ptf(300, 300))
	s.CreateObjectAt(gbsObj, nil, types.Ptf(320, 320))
	s.ObjectsAddPending()

	s.nox_xxx_gameSetMapPath_409D70("capflag.map")
	stt2.Field52 = uint16(noxflags.GameModeCTF)
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeCTF))

	s.nox_xxx_gameSetMapPath_409D70("flagball.map")
	stt2.Field52 = uint16(noxflags.GameModeFlagBall)
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeFlagBall))

	// 7g. KOTR on estate.map with a Crown:
	s.nox_xxx_gameSetMapPath_409D70("estate.map")
	crownObj := s.NewObjectByTypeID("Crown")
	require.NotNil(t, crownObj)
	s.CreateObjectAt(crownObj, nil, types.Ptf(340, 340))
	s.ObjectsAddPending()
	stt2.Field52 = uint16(noxflags.GameModeKOTR)
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeKOTR))

	// 7h. Chat map (so_galav.map has flags < 0) with Teams.Count() != 0!
	s.TeamsReset()
	_ = s.Teams.Create(1)
	noxflags.UnsetGamePlay(noxflags.GameplayFlag2)
	noxflags.UnsetGame(noxflags.GameFlag16)
	s.nox_xxx_gameSetMapPath_409D70("so_galav.map")
	s.nox_xxx_mapReadSetFlags_4CF990()
	require.True(t, noxflags.HasGame(noxflags.GameModeChat))

	// 8. nox_xxx_mapSwitchLevel_4D12E0(true): player with Trade70 != nil & monster bot update, plus pet monster in s.Objs.First().
	noxflags.UnsetGame(noxflags.GameOnline)
	noxflags.SetGame(noxflags.GameModeQuest)
	ts, freeTS := alloc.New(server.TradeSession{})
	t.Cleanup(freeTS)
	ts.IsShop = 1
	ts.Player1 = u1
	ts.Player2 = u1
	u1.UpdateDataPlayer().Trade70 = ts
	u1.Update = legacy.Get_nox_xxx_updatePlayerMonsterBot_4FAB20()
	mon := s.NewObjectByTypeID("Imp")
	require.NotNil(t, mon)
	mon.ObjClass = object.ClassMonster
	mon.ObjSubClass |= 0x100
	mon.SetOwner(u1)
	s.CreateObjectAt(mon, nil, types.Ptf(400, 400))
	s.ObjectsAddPending()
	s.nox_xxx_mapSwitchLevel_4D12E0(true)
	require.Equal(t, int32(-1), mon.UpdateDataMonster().ScriptDeath.Func)
	mon.SetOwner(nil)
}
