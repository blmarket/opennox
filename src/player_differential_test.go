package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func setupDiffPlayerServerEnv(t *testing.T) (*Server, *Client) {
	t.Helper()
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.MapGroups.Init()
	t.Cleanup(s.MapGroups.Free)
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	s.Spells.Init()
	s.spells.Init(s)
	t.Cleanup(func() {
		s.spells.Free()
		s.Spells.Free()
	})
	s.Abils.Reset()
	s.SetTickRate(30)

	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		s.Players.ResetAll()
		s.Objs.FreeObjects()
		s.FreeObjectTypes()
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())
	require.NoError(t, s.Balance.Read())
	require.NoError(t, nox_xxx_allocSpellRelatedArrays_4FC9B0())
	t.Cleanup(nox_xxx_freeSpellRelated_4FCA80)
	legacy.Sub_56F1C0()
	t.Cleanup(legacy.Sub_56F3B0)
	legacy.Sub_4259C0()
	t.Cleanup(legacy.Sub_4259F0)
	return s, c
}

func TestDifferentialPlayerCameraObserverAndDisconnect(t *testing.T) {
	s, _ := setupDiffPlayerServerEnv(t)

	// PlayerSetPos nil player and nil PlayerUnit paths.
	s.PlayerSetPos(nil, types.Ptf(10, 20))
	pl0 := s.Players.ResetInd(0)
	pl0.PlayerUnit = nil
	s.PlayerSetPos(pl0, types.Ptf(10, 20))
	s.PlayerLeaveMonsterObserver(pl0) // u == nil early return

	// PlayerDisconnect on inactive player is a no-op.
	pl0.Active = 0
	s.PlayerDisconnect(pl0, 4)

	// Setup active player unit.
	u, ud, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	pl.Active = 1
	pl.PlayerInd = 0
	ud.Player = pl
	s.CreateObjectAt(u, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()

	// Camera / Possess / ObserveClear wrappers.
	target := diffNewServerObj(s)
	s.CreateObjectAt(target, nil, types.Ptf(320, 320))
	s.ObjectsAddPending()
	nox_xxx_playerCameraFollow_4E6060(u, target)
	require.Equal(t, target, pl.CameraTarget())
	nox_xxx_playerCameraUnlock_4E6040(u)
	require.Nil(t, pl.CameraTarget())

	// Observe monster (covers both Field3680&1 and Field3680&2 branches).
	pl.Field3680 = 0x3
	nox_xxx_playerObserveMonster_4DDE80(u, target)
	require.Equal(t, target, pl.CameraTarget())
	require.Equal(t, target, nox_xxx_playerGetPossess_4DDF30(u))

	// Leave obs by observed when camera target matches.
	// Slave list empty -> Nox_xxx_playerObserverFindGoodSlave0_4E6280 returns nil -> observeClear().
	s.nox_xxx_playerLeaveObsByObserved_4E60A0(target)
	require.Nil(t, pl.CameraTarget())

	// PlayerLeaveMonsterObserver when ObserveTarget() != nil and a good slave exists.
	slave := s.NewObjectByTypeID("Imp")
	require.NotNil(t, slave)
	slave.ObjFlags = 0
	slave.SetOwner(u)
	u.Obj130 = slave
	pl.Field3680 = 0x2
	pl.CameraFollow(target)
	s.PlayerLeaveMonsterObserver(pl)
	nox_xxx_playerObserveClear_4DDEF0(u)
	u.Obj130 = nil

	// PlayerGoObserver early returns:
	// 1. Active ability with keepPlayer=false -> returns false.
	s.Abils.GetFor(u).ExecList = &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1}
	require.Equal(t, 0, nox_xxx_playerGoObserver_4E6860(pl, 1, 0))
	s.Abils.GetFor(u).ExecList = nil

	// 2. Monster bot update -> returns false.
	origUpdate := u.Update
	u.Update = legacy.Get_nox_xxx_updatePlayerMonsterBot_4FAB20()
	require.False(t, s.PlayerGoObserver(pl, true, true))
	u.Update = origUpdate

	// 3. KOTR/CTF/FlagBall item drops (crown, ball, flag) + ObserveTarget != nil + FlagBall !keepPlayer.
	crown := s.NewObjectByTypeID("Crown")
	ball := s.NewObjectByTypeID("GameBall")
	flagObj := s.NewObjectByTypeID("Flag")
	require.NotNil(t, crown)
	require.NotNil(t, ball)
	require.NotNil(t, flagObj)
	flagObj.ObjClass |= object.ClassFlag
	s.CreateObjectAt(crown, nil, types.Ptf(300, 300))
	s.CreateObjectAt(ball, nil, types.Ptf(300, 300))
	s.CreateObjectAt(flagObj, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()
	// Link owned items list via FirstOwned516 / NextOwned512.
	crown.ObjOwner = u
	ball.ObjOwner = u
	flagObj.ObjOwner = u
	u.Field129 = crown
	crown.Field128 = ball
	ball.Field128 = flagObj
	flagObj.Field128 = nil

	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeFlagBall)
	pl.Field3680 = 0x2
	pl.CameraFollow(target)
	require.True(t, s.PlayerGoObserver(pl, true, false))

	// 4. Coop mode branch in PlayerGoObserver.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeCoop)
	require.True(t, s.PlayerGoObserver(pl, false, true))
	require.Equal(t, uint32(1), pl.Field3672)
	require.Nil(t, pl.CameraFollowObj)

	// sub_409F40 with a1 == 0x2000 and GameFlag 1056 (GameModeArena|GameModeElimination subset).
	noxflags.SetGame(noxflags.GameFlag(1056))
	require.True(t, sub_409F40(0x2000))

	// sub_4D6B10(true) with active player unit.
	s.sub_4D6B10(true)

	// Door owned by player + Quest disconnect + delayedDeleteAllItems + sub_4D7390 + sub_4EDD00 + findPlayerWithFewerKeys.
	door := diffNewServerObj(s)
	door.ObjClass = object.ClassDoor
	door.ObjOwner = u
	s.CreateObjectAt(door, nil, types.Ptf(310, 310))
	s.ObjectsAddPending()

	// Setup second player for findPlayerWithFewerKeys & key transfer.
	pl1 := s.Players.ResetInd(1)
	pl1.Active = 1
	pl1.Field4792 = 1
	u1 := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, u1)
	ud1 := u1.UpdateDataPlayer()
	ud1.Player = pl1
	pl1.PlayerUnit = u1
	s.CreateObjectAt(u1, nil, types.Ptf(350, 350))
	// Third player with Field4792=0 (skipped by findPlayerWithFewerKeys).
	pl2 := s.Players.ResetInd(2)
	pl2.Active = 1
	pl2.Field4792 = 0
	u2 := s.NewObjectByTypeID("NewPlayer")
	require.NotNil(t, u2)
	u2.UpdateDataPlayer().Player = pl2
	pl2.PlayerUnit = u2
	s.CreateObjectAt(u2, nil, types.Ptf(360, 360))
	// Fourth player active with nil PlayerUnit (skipped by findPlayerWithFewerKeys).
	pl3 := s.Players.ResetInd(3)
	pl3.Active = 1
	pl3.PlayerUnit = nil

	// Give pl1 one key already so key counting loop executes, and give u a key + non-key item.
	key1 := diffNewServerObj(s)
	key1.ObjClass = object.ClassKey
	s.CreateObjectAt(key1, nil, types.Ptf(350, 350))
	key2 := diffNewServerObj(s)
	key2.ObjClass = object.ClassKey
	s.CreateObjectAt(key2, nil, types.Ptf(300, 300))
	junk := diffNewServerObj(s)
	junk.ObjClass = object.ClassFood
	s.CreateObjectAt(junk, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()

	legacy.Nox_xxx_inventoryPutImpl_4F3070(u1, key1, 1)
	legacy.Nox_xxx_inventoryPutImpl_4F3070(u, key2, 1)
	legacy.Nox_xxx_inventoryPutImpl_4F3070(u, junk, 1)

	// sub_4D7390(nil) is a no-op.
	s.sub_4D7390(nil)
	// With pl1 having Field4792==1 -> Nox_xxx_player_4E3CE0() > 0 -> transfers key2 to u1 via findPlayerWithFewerKeys!
	s.sub_4D7390(u)

	// Now set pl1.Field4792=0 and give u another key, then disconnect u in Quest mode:
	// Nox_xxx_player_4E3CE0() == 0 -> drops key via sub_4EDD00, switches quest map, deletes remaining items, clears door owner!
	pl1.Field4792 = 0
	key3 := diffNewServerObj(s)
	key3.ObjClass = object.ClassKey
	s.CreateObjectAt(key3, nil, types.Ptf(300, 300))
	s.ObjectsAddPending()
	legacy.Nox_xxx_inventoryPutImpl_4F3070(u, key3, 1)

	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	pl.Field4792 = 1
	s.PlayerDisconnectByIndCode4(0)
	require.Nil(t, door.ObjOwner)
}

func TestDifferentialPlayerNewPlayerAndPacket(t *testing.T) {
	s, _ := setupDiffPlayerServerEnv(t)

	origGetWin := playerGetServerOptsWin
	origFill := playerFillSettings2
	orig2650652 := legacy.Get_dword_5d4594_2650652()
	origWinW, origWinH := nox_win_width, nox_win_height
	saveMemmapBytes(t, 0x5D4594, 1563280, 4)
	saveMemmapBytes(t, 0x5D4594, 371516, int(unsafe.Sizeof(server.Settings{})))
	t.Cleanup(func() {
		playerGetServerOptsWin = origGetWin
		playerFillSettings2 = origFill
		legacy.Set_dword_5d4594_2650652(orig2650652)
		nox_win_width, nox_win_height = origWinW, origWinH
	})

	// sub_459D70 both branches.
	playerGetServerOptsWin = func() int { return 0 }
	require.Equal(t, 2, sub_459D70())
	playerGetServerOptsWin = func() int { return 1 }
	require.NotEqual(t, 2, sub_459D70())
	playerFillSettings2 = func(*server.Settings2) {}

	// PlayerOpts.UnmarshalBinary short buffer & newPlayerFromPacket panic.
	var shortOpts PlayerOpts
	require.Error(t, shortOpts.UnmarshalBinary([]byte{1, 2, 3}))
	assertPanics(t, "newPlayerFromPacket short", func() {
		s.newPlayerFromPacket(0, []byte{1, 2, 3})
	})

	makeOpts := func(name string, female bool) PlayerOpts {
		var o PlayerOpts
		o.Info.SetName(name)
		o.Info.SetPlayerClass(player.Wizard)
		if female {
			o.Info.SetIsFemale(1)
		}
		o.Screen = image.Pt(1024, 768)
		o.Serial = "1234567890"
		o.Field2096 = "login"
		o.Field2072 = "TeamA"
		return o
	}

	sst := getServerSettings()
	sst.Flags100 = 0
	sst.Flags102 = 0

	// 1. Quest mismatch rejections for non-host players.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena)
	o1 := makeOpts("Reject1", false)
	o1.Byte152 = 0x80
	require.Equal(t, 0, s.newPlayer(1, &o1))

	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	o2 := makeOpts("Reject2", false)
	o2.Byte152 = 0x00
	require.Equal(t, 0, s.newPlayer(1, &o2))

	// 2. Class disallowed by ServerFlags for non-host.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena)
	sst.Flags100 = server.ServerFlags(1 << player.Wizard)
	o3 := makeOpts("RejectClass", false)
	require.Equal(t, 0, s.newPlayer(1, &o3))
	sst.Flags100 = 0

	// 3a. Female path ("PlayerFemale" not in thing.bin -> punit == nil -> return 0).
	oFem := makeOpts("AliceFem", true)
	require.Equal(t, 0, s.newPlayer(1, &oFem))

	// 3b. ServerLimitMaxRes (Screen.X <= nox_win_width) + Field2068 != 0 (new team) + dword_5d4594_2650652 != 0 + sub_459D70 == 2 + GameFlag15.
	nox_win_width, nox_win_height = 1024, 768
	sst.Flags102 = server.ServerLimitMaxRes
	legacy.Set_dword_5d4594_2650652(1)
	playerGetServerOptsWin = func() int { return 0 }
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena | noxflags.GameFlag15)
	oMale := makeOpts("Alice", false)
	oMale.Screen = image.Pt(800, 600)
	oMale.Field2068 = 42
	nc := s.newPlayer(1, &oMale)
	require.NotZero(t, nc)

	// 4a. memmap(0x5D4594, 1563280) != 0 ("Player" -> punit == nil -> return 0).
	*memmap.PtrUint32(0x5D4594, 1563280) = 1
	oOldPl := makeOpts("OldPlayer", false)
	require.Equal(t, 0, s.newPlayer(2, &oOldPl))
	*memmap.PtrUint32(0x5D4594, 1563280) = 0

	// 4b. Screen.X > nox_win_width + existing Field2068 + sub_459D70 != 2 + GameModeQuest (Sub4E8210 false then true).
	playerGetServerOptsWin = func() int { return 1 }
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	oQ1 := makeOpts("Quest1", false)
	oQ1.Screen = image.Pt(1600, 1200)
	oQ1.Field2068 = 42
	oQ1.Byte152 = 0x80
	ncQ1 := s.newPlayer(2, &oQ1)
	require.NotZero(t, ncQ1)

	// Give player 2's unit a Field77 checkpoint object so Sub4E8210 returns ok=true for player 3!
	chkObj := diffNewServerObj(s)
	chkObj.PosVec = types.Ptf(400, 400)
	chkVal, freeChk := alloc.New(uint32(5))
	t.Cleanup(freeChk)
	chkObj.CollideData = unsafe.Pointer(chkVal)
	s.Players.ByInd(2).PlayerUnit.UpdateDataPlayer().Field77 = unsafe.Pointer(chkObj)

	oQ2 := makeOpts("Quest2", false)
	oQ2.Byte152 = 0x80
	require.NotZero(t, s.newPlayer(3, &oQ2))

	// 5. GameModeCoopTeam branch.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeCoopTeam)
	oCT := makeOpts("CoopTeam", false)
	require.NotZero(t, s.newPlayer(4, &oCT))

	// 6. Host player with EngineNoRendering -> PlayerGoObserver.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena)
	noxflags.SetEngine(noxflags.EngineNoRendering)
	oHost := makeOpts("HostDed", false)
	require.NotZero(t, s.newPlayer(server.HostPlayerIndex, &oHost))
	noxflags.UnsetEngine(noxflags.EngineNoRendering)

	// 7. GameModeChat with Sub_40A740() != 0 (Field52 & 0x8000) and Sub_40AA70(pl) == 0 (Field2068 == 0).
	stt2 := getCurrentSettings2()
	origF52 := stt2.Field52
	t.Cleanup(func() { stt2.Field52 = origF52 })
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeChat)
	stt2.Field52 |= 0x8000
	oChat1 := makeOpts("ChatObs", false)
	oChat1.Field2068 = 0
	require.NotZero(t, s.newPlayer(5, &oChat1))

	// 8. GameModeChat with Sub_40A740() == 0 and GameplayFlag4 -> legacy.Sub_4DF3C0.
	stt2.Field52 &^= 0x8000
	noxflags.SetGamePlay(noxflags.GameplayFlag4)
	oChat2 := makeOpts("ChatTeam", false)
	require.NotZero(t, s.newPlayer(6, &oChat2))
	noxflags.UnsetGamePlay(noxflags.GameplayFlag4)

	// 9. GameModeCoop early return.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeCoop)
	oCoop := makeOpts("CoopPl", false)
	require.NotZero(t, s.newPlayer(7, &oCoop))

	// 10. OnPlayerJoin hook returning false -> disconnects and returns 0.
	s.OnPlayerJoin(func(*server.Player) bool { return false })
	oDeny := makeOpts("Denied", false)
	require.Equal(t, 0, s.newPlayer(8, &oDeny))
}

func TestDifferentialPlayerSpellAndManaRefund(t *testing.T) {
	s, _ := setupDiffPlayerServerEnv(t)

	// Create player unit via newPlayer so all fields/equipment/mana are valid.
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeArena)
	u, ud, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	pl.Active = 1
	pl.PlayerInd = 0
	s.CreateObjectAt(u, nil, types.Ptf(300, 300))

	// Remove unused ally creation — u itself is guaranteed non-enemy in both Arena and Quest.
	_ = types.Ptf(320, 320)

	// 1. leaf == PhonemeTree() -> ok2=false, a1=1 -> NetReportSpellStat(..., 0), plus State2 -> State13.
	ud.SpellPhonemeLeaf = s.Spells.PhonemeTree()
	ud.State = server.PlayerState2
	s.PlayerSpell(u)
	require.Equal(t, server.PlayerState13, ud.State)

	// 2. Non-quest mode, offensive spell, non-enemy CursorObj (u itself) -> early return.
	offLeaf := &server.PhonemeLeaf{Ind: int32(spell.SPELL_MAGIC_MISSILE)}
	s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Def.Flags |= things.SpellOffensive
	ud.SpellPhonemeLeaf = offLeaf
	ud.CursorObj = u
	s.PlayerSpell(u)

	// 3. Disabled spell -> Sub_4FD0E0 returns 10 -> NetInformTextMsg(0, 10) + SoundPermanentFizzle.
	ud.CursorObj = nil
	pl.SpellLvl[spell.SPELL_MAGIC_MISSILE] = 1
	s.Spells.Enable(spell.SPELL_MAGIC_MISSILE, false)
	s.PlayerSpell(u)
	s.Spells.Enable(spell.SPELL_MAGIC_MISSILE, true)

	// 4. Enabled spell, insufficient mana (ManaCur=0) -> a1=11 + SoundManaEmpty.
	ud.ManaCur = 0
	s.PlayerSpell(u)

	// 5. Quest mode, offensive spell, non-enemy pl.Obj3640 (u itself) -> arg.Obj = nil, successful cast!
	noxflags.UnsetGame(noxflags.GameModeMask)
	noxflags.SetGame(noxflags.GameModeQuest)
	ud.ManaCur = 100
	pl.Obj3640 = u
	s.Spells.DefByInd(spell.SPELL_MAGIC_MISSILE).Def.Flags &^= things.SpellFlagUnk21
	s.PlayerSpell(u)

	// 6. Cast fails (nox_xxx_castSpellByUser4FDD20 returns false) -> sub_4FD030 refunds mana, a1=8!
	// Use SPELL_LESSER_HEAL or a spell with no registered caster / disabled effect; SPELL_NULL/unused or SPELL_TAG with nil target.
	// SPELL_TELEPORT_TO_TARGET without a valid target or SPELL_SWAP returns false from castSpellByUser.
	// Even better: SPELL_CHARM on nil target fails cleanly!
	failSpell := spell.SPELL_CHARM
	pl.Info().SetPlayerClass(player.Conjurer)
	pl.SpellLvl[failSpell] = 1
	s.Spells.Enable(failSpell, true)
	ud.ManaCur = 100
	ud.SpellPhonemeLeaf = &server.PhonemeLeaf{Ind: int32(failSpell)}
	pl.Obj3640 = nil
	s.PlayerSpell(u)

	// Direct check of sub_4FD030 for player and non-player.
	before := ud.ManaCur
	sub_4FD030(u, 5)
	require.GreaterOrEqual(t, ud.ManaCur, before)
	nonPl := diffNewServerObj(s)
	nonPl.ObjClass = object.ClassMonster
	sub_4FD030(nonPl, 5)
}
