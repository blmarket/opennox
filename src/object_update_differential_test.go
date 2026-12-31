package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/ctrlbuf"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func diffAppendCtrl(cb *ctrlbuf.Buffer, code player.CtrlCode, data uint32) {
	cb.Append([]ctrlbuf.Event{{Code: code, Data: data, Active: true}})
}

func setupDiffUpdateWorld(t *testing.T) (*Server, *Client) {
	t.Helper()
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Map.Init()
	s.Audio.Init(s.Server)
	s.spells.Init(s)
	t.Cleanup(s.spells.Free)
	s.SetTickRate(30)
	s.SetFrame(100)

	legacy.Nox_xxx_tileAlloc_410F60_init()
	t.Cleanup(legacy.Nox_xxx_tileFree_410FC0_free)

	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())
	require.NoError(t, s.Balance.Read())
	return s, c
}

func TestDifferentialUpdatePlayerMainAndRegen(t *testing.T) {
	s, _ := setupDiffUpdateWorld(t)

	u, ud, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	pl.Active = 1
	u.TypeInd = uint16(s.Types.IndByID("NewPlayer"))
	u.PosVec = types.Pointf{X: 300, Y: 300}
	u.ObjFlags = object.FlagActive

	// 1. Destroyed entry in Field29 cleared + destroyed player early return.
	destObj := diffNewServerObj(s)
	destObj.ObjFlags = object.FlagDestroyed
	ud.Field29[0] = destObj
	u.ObjFlags |= object.FlagDestroyed
	nox_xxx_updatePlayer_4F8100(u)
	require.Nil(t, ud.Field29[0])
	u.ObjFlags &^= object.FlagDestroyed

	// 2. Quest mode Trade70 zeroes force/vel.
	noxflags.SetGame(noxflags.GameModeQuest)
	ud.Trade70 = &server.TradeSession{}
	u.ForceVec = types.Pointf{X: 5, Y: 5}
	u.VelVec = types.Pointf{X: 5, Y: 5}
	ud.State = server.PlayerState10
	nox_xxx_updatePlayer_4F8100(u)
	require.Equal(t, types.Pointf{}, u.ForceVec)
	require.Equal(t, types.Pointf{}, u.VelVec)
	ud.Trade70 = nil

	// 3. Quest mode Field137 timeout for non-host player -> calls sub_4DCFB0 and returns.
	pl1 := s.Players.ByIndRaw(1)
	origPl1 := *pl1
	t.Cleanup(func() { *pl1 = origPl1 })
	pl1.PlayerInd = 1
	pl1.Active = 1
	u1 := diffNewServerObj(s)
	u1.ObjClass = object.ClassPlayer
	u1H, freeU1H := alloc.New(server.HealthData{})
	t.Cleanup(freeU1H)
	u1H.Cur = 100
	u1H.Max = 100
	u1.HealthData = u1H
	u1UD, freeU1UD := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freeU1UD)
	u1UD.Player = pl1
	u1.UpdateData = unsafe.Pointer(u1UD)
	pl1.PlayerUnit = u1
	s.SetFrame(2000)
	u1UD.Field137 = 10
	nox_xxx_updatePlayer_4F8100(u1)
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// 4. Hurt sounds (male & female: poison, light, medium, heavy), Field19_1 countdown,
	//    Field40_0, Field20_1, Field22_3, SpellCastStart timeout, ENCHANT_RUN, SuddenDeath, sub_4F9ED0.
	saveMemmapBytes(t, 0x5D4594, 1392, 4)
	*memmap.PtrUint32(0x5D4594, 1392) = 10
	noxflags.SetGame(noxflags.GameSuddenDeath)

	// Trigger div==0 paths in sub_4F9ED0 with huge Max (Max > 300*TickRate) and normal div.
	u.HealthData.Max = 10000
	u.HealthData.Cur = 5000
	ud.ManaMax = 10000
	ud.ManaCur = 5000
	u.Frame134 = 0
	s.SetFrame(2000)
	sub_4F9ED0(u)

	// Dead player early return in sub_4F9ED0.
	u.ObjFlags |= object.FlagDead
	sub_4F9ED0(u)
	u.ObjFlags &^= object.FlagDead

	// Normal HP/Mana regen + SuddenDeath damage.
	u.HealthData.Max = 30
	u.HealthData.Cur = 20
	ud.ManaMax = 30
	ud.ManaCur = 20
	s.SetFrame(300) // divisible by 300*30/30 = 300 and 1*30/30 = 1
	ud.Field40_0 = 2
	ud.Field20_1 = 2
	ud.Field22_3 = 50
	ud.SpellCastStart = 1
	ud.Field47_0 = 0
	asObjectS(u).ApplyEnchant(server.ENCHANT_RUN, 100, 1)
	ud.State = server.PlayerState10

	// Equipped item that fails strength check -> nox_xxx_playerInventory_4F8420 calls forceDrop.
	heavyEq := diffNewServerObj(s)
	heavyEq.TypeInd = 1
	heavyEq.Weight = 250
	heavyEq.ObjFlags = object.FlagEquipped
	heavyEq.InvHolder = u
	u.InvFirstItem = heavyEq
	u.SetStrength(1)

	// Male & female hurt sound thresholds: poison (Field131==5), light (<=70), medium (71..450), heavy (>450).
	for _, female := range []byte{0, 1} {
		pl.Info().SetIsFemale(female)
		cases := []struct {
			prev, cur uint16
			f131      uint32
		}{
			{100, 95, 5},  // poison
			{100, 95, 0},  // light: v2=50
			{100, 80, 0},  // medium: v2=200
			{100, 20, 0},  // heavy: v2=800
		}
		for _, tc := range cases {
			u.HealthData.Max = 100
			u.HealthData.Cur = tc.cur
			ud.Field19_0 = tc.prev
			ud.Field19_1 = 0
			u.Field131 = tc.f131
			nox_xxx_updatePlayer_4F8100(u)
		}
	}
	// Run once more with Field19_1 > 0 to hit decrement branch.
	ud.Field19_1 = 3
	nox_xxx_updatePlayer_4F8100(u)
	require.Equal(t, uint16(2), ud.Field19_1)

	noxflags.UnsetGame(noxflags.GameSuddenDeath)
	u.InvFirstItem = nil
}

func TestDifferentialUpdatePlayerImplAStates(t *testing.T) {
	s, _ := setupDiffUpdateWorld(t)

	u, ud, pl := diffSetupPlayerUnit(t, s, player.Warrior, false)
	pl.Active = 1
	pl.NetCodeVal = u.NetCode
	u.TypeInd = uint16(s.Types.IndByID("NewPlayer"))
	u.PosVec = types.Pointf{X: 300, Y: 300}
	u.SpeedCur = 3.0
	u.ObjFlags = object.FlagActive

	// Add a second alive player for elimination camera toggling & harpoon checks.
	pl2 := s.Players.ByIndRaw(1)
	origPl2 := *pl2
	t.Cleanup(func() { *pl2 = origPl2 })
	pl2.PlayerInd = 1
	pl2.Active = 1
	u2 := diffNewServerObj(s)
	u2.ObjClass = object.ClassPlayer
	u2.PosVec = types.Pointf{X: 350, Y: 350}
	u2UD, freeU2UD := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freeU2UD)
	u2UD.Player = pl2
	u2.UpdateData = unsafe.Pointer(u2UD)
	pl2.PlayerUnit = u2
	pl2.NetCodeVal = u2.NetCode

	// 1. default state
	ud.State = server.PlayerState(99)
	_, _, ok := s.unitUpdatePlayerImplA(u)
	require.True(t, ok)

	// 2. PlayerState0 / PlayerState5:
	// 2a. CanMove == 0 (frozen)
	ud.State = server.PlayerState0
	asObjectS(u).ApplyEnchant(server.ENCHANT_FREEZE, 50, 1)
	s.unitUpdatePlayerImplA(u)
	asObjectS(u).DisableEnchant(server.ENCHANT_FREEZE)

	// 2b. Field3656 != 0 (female & male heavy exertion)
	pl.Field3656 = 1
	pl.Info().SetIsFemale(0)
	s.unitUpdatePlayerImplA(u)
	pl.Info().SetIsFemale(1)
	s.unitUpdatePlayerImplA(u)
	pl.Field3656 = 0

	// 2c. Running (PlayerState5) & Walking (PlayerState0) across all tile sound types + confused + exertion rand.
	tiles := legacy.Get_nox_tile_defs_arr()
	origF36 := tiles[0].Field36
	t.Cleanup(func() { tiles[0].Field36 = origF36 })
	pl.CursorVec = image.Point{X: 600, Y: 600} // far -> running
	asObjectS(u).ApplyEnchant(server.ENCHANT_CONFUSED, 100, 1)

	runF67, runF69 := s.PlayerAnimFrames(6)
	walkF67, walkF69 := s.PlayerAnimFrames(4)
	// Find frame where run v25 == 2 and prev < 2.
	runFrame := uint32(0)
	for f := uint32(1); f < 500; f++ {
		v25a := int(u.NetCode) + int(f)
		cur := v25a / (runF69 + 1) % runF67
		prev := (v25a - 1) / (runF69 + 1) % runF67
		if cur == 2 && cur > prev {
			runFrame = f
			break
		}
	}
	walkFrame := uint32(0)
	for f := uint32(1); f < 500; f++ {
		v31 := int(u.NetCode) + int(f)
		cur := v31 / (walkF69 + 1) % walkF67
		prev := (v31 - 1) / (walkF69 + 1) % walkF67
		if cur == 3 && cur != prev {
			walkFrame = f
			break
		}
	}

	tileKinds := []int32{2, 8, 64, 128, 0x400, 0x800, 0x4000, 1}
	for _, tk := range tileKinds {
		tiles[0].Field36 = tk
		ud.State = server.PlayerState5
		s.SetFrame(runFrame)
		s.unitUpdatePlayerImplA(u)

		ud.State = server.PlayerState0
		pl.CursorVec = image.Point{X: 305, Y: 305} // close -> walk
		s.SetFrame(walkFrame)
		s.unitUpdatePlayerImplA(u)
		pl.CursorVec = image.Point{X: 600, Y: 600}
	}
	// Run enough iterations in PlayerState5 to hit s.Rand.Logic.IntClamp(0, 100) <= 1.
	ud.State = server.PlayerState5
	for i := 0; i < 400; i++ {
		s.unitUpdatePlayerImplA(u)
	}
	asObjectS(u).DisableEnchant(server.ENCHANT_CONFUSED)

	// 3. PlayerState1: attack finished (dummy weapon with no projectile class -> Nox_xxx_playerAttack_538960 == 0)
	//    -> State14 (WeaponEquip&4 != 0) and State13 (== 0).
	dummyWpn := diffNewServerObj(s)
	dummyWpn.TypeInd = 1
	ud.Field26 = uint32(uintptr(unsafe.Pointer(dummyWpn)))
	u.Field34 = 0
	s.SetFrame(500)
	ud.State = server.PlayerState1
	pl.WeaponEquip = 4
	s.unitUpdatePlayerImplA(u)
	require.Equal(t, server.PlayerState14, ud.State)
	ud.State = server.PlayerState1
	pl.WeaponEquip = 0
	s.unitUpdatePlayerImplA(u)
	require.Equal(t, server.PlayerState13, ud.State)
	ud.Field26 = 0

	// 4. PlayerState2: frame >= v67 clamp.
	ud.State = server.PlayerState2
	u.Field34 = 0
	s.SetFrame(500)
	s.unitUpdatePlayerImplA(u)

	// 5. PlayerState3: transitions to PlayerState4 after TickRate frames.
	ud.State = server.PlayerState3
	u.Field34 = 0
	s.SetFrame(100)
	s.unitUpdatePlayerImplA(u)
	require.Equal(t, server.PlayerState4, ud.State)

	// 6. PlayerState4:
	// 6a. Early return when Frame - Field34 <= TickRate/2.
	ud.State = server.PlayerState4
	u.Field34 = 100
	s.SetFrame(105)
	s.unitUpdatePlayerImplA(u)

	// 6b. Non-elimination, autoRespawn == 0, no CCAction -> returns false.
	saveMemmapBytes(t, 0x5D4594, 3584, 4)
	*memmap.PtrUint32(0x5D4594, 3584) = 0
	s.SetFrame(200)
	noxflags.UnsetGame(noxflags.GameModeElimination)
	s.Players.Control.Player(pl.Index()).Reset()
	_, _, ok = s.unitUpdatePlayerImplA(u)
	require.False(t, ok)

	// 6c. Non-elimination, CCAction in ctrlbuf -> respawn!
	cb := s.Players.Control.Player(pl.Index())
	diffAppendCtrl(cb, player.CCAction, 0)
	s.unitUpdatePlayerImplA(u)

	// 6d. Non-elimination, autoRespawn != 0 -> respawn!
	*memmap.PtrUint32(0x5D4594, 3584) = 1
	ud.State = server.PlayerState4
	u.Field34 = 100
	cb.Reset()
	s.unitUpdatePlayerImplA(u)
	*memmap.PtrUint32(0x5D4594, 3584) = 0

	// 6e. Elimination mode: Field2140 >= v41 with Field3680&1 != 0 AND Field3680&1 == 0!
	saveMemmapBytes(t, 0x5D4594, 3488, 16)
	for off := uintptr(3488); off < 3500; off += 2 {
		*memmap.PtrUint16(0x5D4594, off) = 1
	}
	noxflags.SetGame(noxflags.GameModeElimination)
	pl.Field2140 = 5
	ud.State = server.PlayerState4
	u.Field34 = 100
	pl.Field3680 = 1
	s.unitUpdatePlayerImplA(u)
	pl.Field3680 = 0
	ud.State = server.PlayerState4
	u.Field34 = 100
	s.unitUpdatePlayerImplA(u)
	noxflags.UnsetGame(noxflags.GameModeElimination)

	// 7. PlayerState10, PlayerState12 (with and without HarpoonTarg, and v49 >= v67).
	ud.State = server.PlayerState10
	s.unitUpdatePlayerImplA(u)

	ud.State = server.PlayerState12
	u.Field34 = 0
	s.SetFrame(500)
	u2UD.HarpoonTarg = u
	s.unitUpdatePlayerImplA(u)
	u2UD.HarpoonTarg = nil
	ud.State = server.PlayerState12
	u.Field34 = 0
	s.unitUpdatePlayerImplA(u)

	// 8. PlayerState13: Sub_4F9A80 == 0 early return, ArmorEquip shield -> State15, and Sub_4F9A80 != 0 -> State0.
	ud.State = server.PlayerState13
	u.Field34 = 500
	s.SetFrame(500)
	pl.ArmorEquip = 0
	s.unitUpdatePlayerImplA(u)

	pl.ArmorEquip = 0x1000000
	u.Field34 = 0
	s.SetFrame(500)
	noxflags.UnsetGame(noxflags.GameModeChat)
	s.unitUpdatePlayerImplA(u)
	require.Equal(t, server.PlayerState15, ud.State)

	// Also cover Sub_4F9A80 != 0 -> State0 (when Waypoints[WaypointIndex] != nil).
	ud.State = server.PlayerState13
	u.Field34 = 500
	pl.ArmorEquip = 0
	ud.WaypointIndex = 0
	ud.Waypoints[0] = diffNewServerObj(s)
	s.unitUpdatePlayerImplA(u)
	require.Equal(t, server.PlayerState0, ud.State)
	ud.Waypoints[0] = nil

	// 9. States 14, 15, 16, 17 (all 3 branches), 18..24, ShakeFist, Laugh, 27, Point, 29, 30, 32, 33.
	ud.State = server.PlayerState17
	u.Field34 = 500
	s.SetFrame(500) // v11 == v67 -> clamp
	s.unitUpdatePlayerImplA(u)
	ud.State = server.PlayerState17
	u.Field34 = 499
	s.SetFrame(500) // 0 < v11 < v67
	s.unitUpdatePlayerImplA(u)
	ud.State = server.PlayerState17
	u.Field34 = 0
	s.SetFrame(500) // v11 <= 0 -> State13
	s.unitUpdatePlayerImplA(u)

	for _, st := range []server.PlayerState{
		server.PlayerState14,
		server.PlayerState15,
		server.PlayerState16,
		server.PlayerState18,
		server.PlayerState19,
		server.PlayerState20,
		server.PlayerState21,
		server.PlayerState22,
		server.PlayerState23,
		server.PlayerState24,
		server.PlayerStateShakeFist,
		server.PlayerStateLaugh,
		server.PlayerState27,
		server.PlayerStatePoint,
		server.PlayerState29,
		server.PlayerState30,
		server.PlayerState32,
		server.PlayerState33,
	} {
		ud.State = st
		u.Field34 = 0
		s.SetFrame(500)
		s.unitUpdatePlayerImplA(u)
	}
}

func TestDifferentialUpdatePlayerImplBAndHelpers(t *testing.T) {
	s, _ := setupDiffUpdateWorld(t)

	u, ud, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	pl.Active = 1
	u.TypeInd = uint16(s.Types.IndByID("NewPlayer"))
	u.PosVec = types.Pointf{X: 300, Y: 300}
	u.SpeedCur = 3.0
	u.ObjFlags = object.FlagActive
	cb := s.Players.Control.Player(pl.Index())

	// 1. Empty ctrlbuf + TreadLightly active with v68=true, State=13 -> DisableAbility.
	cb.Reset()
	ud.State = server.PlayerState13
	s.Abils.Reset()
	s.Abils.GetFor(u).ExecList = &server.ExecAbilityClass{Abil: server.AbilityTreadLightly, Active: 1}
	s.unitUpdatePlayerImplB(u, false, true)

	// 2. Non-empty ctrlbuf with State0 -> transitions to State13, and Field3680&3 != 0 -> LABEL_247.
	ud.State = server.PlayerState0
	ud.Field60 = 0
	pl.Field3680 = 1
	cb.Reset()
	diffAppendCtrl(cb, player.CCOrientation, 10)
	s.unitUpdatePlayerImplB(u, false, false)
	pl.Field3680 = 0

	// 3. Force of Nature active -> orientationOnly skips non-CCOrientation.
	fonSpell, freeFon := alloc.New(server.DurSpell{})
	t.Cleanup(freeFon)
	fonSpell.Spell = uint32(spell.SPELL_FORCE_OF_NATURE)
	fonSpell.Caster16 = u
	origDurList := s.Spells.Dur.List
	s.Spells.Dur.List = fonSpell
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 0)
	diffAppendCtrl(cb, player.CCOrientation, 42)
	s.unitUpdatePlayerImplB(u, false, false)
	require.Equal(t, server.Dir16(42), u.Direction2)
	s.Spells.Dur.List = origDurList

	// 4. All 4 CCMove codes, State16 -> State17, a1=true -> State5, a1=false -> State0, Uint8()&2 != 0 & == 0.
	ud.State = server.PlayerState16
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 0)
	s.unitUpdatePlayerImplB(u, false, false)
	require.Equal(t, server.PlayerState17, ud.State)

	ud.State = server.PlayerState13
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 2)
	diffAppendCtrl(cb, player.CCMoveBackward, 0)
	diffAppendCtrl(cb, player.CCMoveLeft, 0)
	diffAppendCtrl(cb, player.CCMoveRight, 0)
	s.unitUpdatePlayerImplB(u, true, false)

	ud.State = server.PlayerState13
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 0)
	s.unitUpdatePlayerImplB(u, false, false)

	// 5. CCAction from PlayerState10 -> PlayerState13 (both non-chat attack and chat mode keeping State10 until line 545).
	ud.State = server.PlayerState10
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	s.unitUpdatePlayerImplB(u, false, false)

	noxflags.SetGame(noxflags.GameModeChat)
	ud.State = server.PlayerState10
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	s.unitUpdatePlayerImplB(u, false, false)
	require.Equal(t, server.PlayerState13, ud.State)
	noxflags.UnsetGame(noxflags.GameModeChat)

	// 6. CCJump: blocked by Berserk, Field3656 != 0 (male & female), and normal jump with ENCHANT_CONFUSED.
	s.Abils.GetFor(u).ExecList = &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1}
	cb.Reset()
	diffAppendCtrl(cb, player.CCJump, 0)
	s.unitUpdatePlayerImplB(u, false, false)
	s.Abils.Reset()

	pl.Field3656 = 1
	pl.Info().SetIsFemale(0)
	cb.Reset()
	diffAppendCtrl(cb, player.CCJump, 0)
	s.unitUpdatePlayerImplB(u, false, false)
	pl.Info().SetIsFemale(1)
	cb.Reset()
	diffAppendCtrl(cb, player.CCJump, 0)
	s.unitUpdatePlayerImplB(u, false, false)
	pl.Field3656 = 0

	ud.Field22_3 = 100
	asObjectS(u).ApplyEnchant(server.ENCHANT_CONFUSED, 100, 1)
	cb.Reset()
	diffAppendCtrl(cb, player.CCJump, 0)
	s.unitUpdatePlayerImplB(u, false, false)
	asObjectS(u).DisableEnchant(server.ENCHANT_CONFUSED)

	// 7. Spell gesture, CCSpellPatternEnd (SpellCastStart != 0 and == 0), CCCastQueuedSpell, CCCastMostRecentSpell.
	ud.State = server.PlayerState13
	ud.SpellCastStart = 10
	cb.Reset()
	diffAppendCtrl(cb, player.CCSpellGestureUp, 0)
	diffAppendCtrl(cb, player.CCSpellPatternEnd, 0)
	s.unitUpdatePlayerImplB(u, false, false)

	ud.SpellCastStart = 0
	cb.Reset()
	diffAppendCtrl(cb, player.CCSpellPatternEnd, 0)
	s.unitUpdatePlayerImplB(u, false, false)

	ud.SpellCastStart = 10
	cb.Reset()
	diffAppendCtrl(cb, player.CCCastQueuedSpell, 0)
	s.unitUpdatePlayerImplB(u, false, false)

	ud.SpellCastStart = 10
	cb.Reset()
	diffAppendCtrl(cb, player.CCCastMostRecentSpell, 0)
	s.unitUpdatePlayerImplB(u, false, false)

	// 8. sub_4E7540, ApplyForce (immovable, movable non-missile, missile), updateProjectile.
	sub_4E7540(u, u)

	immov := diffNewServerObj(s)
	immov.ObjClass = object.ClassImmobile
	s.ApplyForce(immov, types.Pointf{X: 10, Y: 10}, 5)

	mov := diffNewServerObj(s)
	mov.Mass = 2.0
	mov.PosVec = types.Pointf{X: 100, Y: 100}
	s.ApplyForce(mov, types.Pointf{X: 90, Y: 90}, 5)
	require.NotZero(t, mov.ForceVec.X)

	mis := diffNewServerObj(s)
	mis.ObjClass = object.ClassMissile
	mis.Mass = 1.0
	mis.PosVec = types.Pointf{X: 100, Y: 100}
	s.ApplyForce(mis, types.Pointf{X: 90, Y: 90}, 5)

	proj := diffNewServerObj(s)
	proj.Field32 = 100
	s.SetFrame(120)
	nox_xxx_updateProjectile_53AC10(proj)
	require.False(t, proj.Flags().Has(object.FlagDestroyed))
	s.SetFrame(200)
	nox_xxx_updateProjectile_53AC10(proj)
	require.True(t, proj.Flags().Has(object.FlagDestroyed))
}

func TestDifferentialUpdatePixieAndObserver(t *testing.T) {
	s, _ := setupDiffUpdateWorld(t)

	// === Part A: Pixie update & teleport ===
	saveMemmapBytes(t, 0x5D4594, 2488696, 4)
	*memmap.PtrUint32(0x5D4594, 2488696) = 0
	noxPixieObjID = 0

	pixID := uint16(s.Types.PixieID())
	require.NotZero(t, pixID)

	u, ud, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	pl.Active = 1
	pl.NetCodeVal = u.NetCode
	u.PosVec = types.Pointf{X: 300, Y: 300}
	u.ObjFlags = object.FlagActive

	newPixie := func(pos types.Pointf, owner *server.Object) (*server.Object, []uint32) {
		p := diffNewServerObj(s)
		p.TypeInd = pixID
		p.ObjClass = object.ClassMissile
		p.ObjFlags = object.FlagActive | object.FlagEnabled
		p.PosVec = pos
		p.NewPos = pos
		p.Pos39 = pos
		p.SpeedCur = 3.0
		p.ObjOwner = owner
		pud, freePUD := alloc.Make([]uint32{}, 7)
		t.Cleanup(freePUD)
		p.UpdateData = unsafe.Pointer(&pud[0])
		p.Shape.Kind = server.ShapeKindCircle
		p.Shape.Circle.R = 5
		p.UpdateCollider(pos)
		return p, pud
	}

	// 1. Deadline expired -> deletes pixie and returns.
	pDead, pDeadUD := newPixie(types.Pointf{X: 310, Y: 300}, u)
	pDeadUD[5] = 50
	s.SetFrame(100)
	nox_xxx_updatePixie_53CD20(pDead)
	require.True(t, pDead.Flags().Has(object.FlagDestroyed))

	// 2. Active pixie with destroyed target, disabled flag, then owner FlagNoUpdate,
	//    then no target + sibling pixie + non-pixie missile in circle, then owner==nil, then wall occlusion timeout teleport!
	p1, p1UD := newPixie(types.Pointf{X: 310, Y: 300}, u)
	s.Map.AddObjectToIndex(p1)
	p2, _ := newPixie(types.Pointf{X: 315, Y: 300}, u)
	s.Map.AddObjectToIndex(p2)
	otherMis := diffNewServerObj(s)
	otherMis.TypeInd = 1
	otherMis.ObjClass = object.ClassMissile
	otherMis.ObjFlags = object.FlagActive
	otherMis.PosVec = types.Pointf{X: 312, Y: 300}
	otherMis.NewPos = otherMis.PosVec
	s.Map.AddObjectToIndex(otherMis)

	deadTarg := diffNewServerObj(s)
	deadTarg.ObjFlags = object.FlagDead
	*(**server.Object)(unsafe.Pointer(&p1UD[1])) = deadTarg

	// Disabled pixie clears ud[1]; Frame&8==0 + MapTraceVision true updates ud[6].
	p1.ObjFlags &^= object.FlagEnabled
	s.SetFrame(96) // 96 & 8 == 0
	nox_xxx_updatePixie_53CD20(p1)
	require.Zero(t, p1UD[1])

	// Enabled pixie finds target (put an enemy monster nearby) -> PixieIdleAnimate towards target!
	enemy := diffNewServerObj(s)
	enemy.ObjClass = object.ClassMonster
	enemy.ObjFlags = object.FlagActive
	enemyUD, freeEnemyUD := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeEnemyUD)
	enemy.UpdateData = unsafe.Pointer(enemyUD)
	enemy.PosVec = types.Pointf{X: 320, Y: 300}
	enemy.NewPos = enemy.PosVec
	enemy.Shape.Kind = server.ShapeKindCircle
	enemy.Shape.Circle.R = 10
	enemy.UpdateCollider(enemy.PosVec)
	s.Map.AddObjectToIndex(enemy)

	p1.ObjFlags |= object.FlagEnabled
	p1.Field34 = 0
	s.SetFrame(200)
	nox_xxx_updatePixie_53CD20(p1)

	// Target == owner cleared + owner FlagNoUpdate cleared.
	*(**server.Object)(unsafe.Pointer(&p1UD[1])) = u
	u.ObjFlags |= object.FlagNoUpdate
	p1.Field34 = 200
	nox_xxx_updatePixie_53CD20(p1)
	require.Zero(t, p1UD[1])
	u.ObjFlags &^= object.FlagNoUpdate

	// Also force PixieFindTarget returning owner -> hits `if targ == owner { ud[1] = 0 }`.
	pSelf, pSelfUD := newPixie(types.Pointf{X: 900, Y: 900}, u)
	pSelf.TypeInd = uint16(s.Types.RatID()) // IsRat -> IsEnemyTo(pSelf, u) is true!
	pSelf.Field34 = 0
	u.PosVec = types.Pointf{X: 905, Y: 900}
	u.NewPos = u.PosVec
	u.Shape.Kind = server.ShapeKindCircle
	u.Shape.Circle.R = 10
	u.UpdateCollider(u.PosVec)
	s.Map.AddObjectToIndex(u)
	nox_xxx_updatePixie_53CD20(pSelf)
	require.Zero(t, pSelfUD[1])

	// Pixie with owner == nil (traces to Pos39).
	pNoOwn, _ := newPixie(types.Pointf{X: 400, Y: 400}, nil)
	pNoOwn.ObjFlags &^= object.FlagEnabled
	nox_xxx_updatePixie_53CD20(pNoOwn)

	// Pixie return timeout when vision blocked by solid wall -> calls nox_xxx_teleportPixie_4FD050!
	for y := 9; y <= 11; y++ {
		w := s.Walls.CreateAtGrid(image.Pt(10, y))
		w.Dir0 = 2 // solid cross wall blocks vision ray
		w.Flags4 = wall.FlagBreakable
	}
	u.PosVec = types.Pointf{X: float32(9*common.GridStep + 11), Y: float32(10*common.GridStep + 11)}
	pFar, pFarUD := newPixie(types.Pointf{X: float32(11*common.GridStep + 11), Y: float32(10*common.GridStep + 11)}, u)
	pFar.ObjFlags &^= object.FlagEnabled
	pFarUD[6] = 0
	s.SetFrame(10000 &^ 8) // frame & 8 == 0, exceeds return timeout
	nox_xxx_updatePixie_53CD20(pFar)
	require.Equal(t, u.PosVec, pFar.PosVec)

	// nox_xxx_teleportAllPixies_4FD090: non-pixie, dead pixie, alive pixie with Field4 == 0.
	nonPix := diffNewServerObj(s)
	nonPix.TypeInd = 1
	deadPix, _ := newPixie(types.Pointf{X: 500, Y: 500}, nil)
	deadPix.ObjFlags |= object.FlagDead
	alivePix, _ := newPixie(types.Pointf{X: 510, Y: 500}, nil)
	nonPix.SetOwner(u)
	deadPix.SetOwner(u)
	alivePix.SetOwner(u)
	s.nox_xxx_teleportAllPixies_4FD090(u)
	nonPix.SetOwner(nil)
	deadPix.SetOwner(nil)
	alivePix.SetOwner(nil)

	// === Part B: Player Observer update ===
	cb := s.Players.Control.Player(pl.Index())
	cb.Reset()
	dest29 := diffNewServerObj(s)
	dest29.ObjFlags = object.FlagDestroyed
	ud.Field29[0] = dest29
	pl.CameraToggle(enemy)
	// Empty ctrlbuf returns early after syncing Pos3632 to CameraTarget.
	nox_xxx_updatePlayerObserver_4E62F0(u)
	require.Nil(t, ud.Field29[0])
	pl.CameraUnlock()

	// CCMoveForward: Field3672==0 (Field3692==0 -> leave monster observer) & Field3672==1 (pan all 4 directions).
	pl.Field3672 = 0
	pl.Field3692 = 0
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)

	pl.CameraUnlock()
	pl.Field3672 = 1
	pl.SetPos3632(types.Pointf{X: 500, Y: 500})
	pl.CursorVec = image.Point{X: 400, Y: 400} // dp.X > 30, dp.Y > 30
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)

	pl.CameraUnlock()
	pl.SetPos3632(types.Pointf{X: 500, Y: 500})
	pl.CursorVec = image.Point{X: 600, Y: 600} // dp.X < -30, dp.Y < -30
	cb.Reset()
	diffAppendCtrl(cb, player.CCMoveForward, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)

	// Other ctrl code (CCOrientation) -> skipped.
	cb.Reset()
	diffAppendCtrl(cb, player.CCOrientation, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)

	// CCJump: finds nearest owned monster and toggles camera, then unlocks on second press.
	ownedMon := diffNewServerObj(s)
	ownedMon.ObjClass = object.ClassMonster
	ownedMon.ObjFlags = object.FlagActive
	ownedMon.ObjOwner = u
	ownedMon.PosVec = types.Pointf{X: 505, Y: 505}
	ownedMon.NewPos = ownedMon.PosVec
	ownedMon.Shape.Kind = server.ShapeKindCircle
	ownedMon.Shape.Circle.R = 10
	ownedMon.UpdateCollider(ownedMon.PosVec)
	s.Map.AddObjectToIndex(ownedMon)
	pl.CameraUnlock()
	pl.Field3680 = 0
	pl.SetPos3632(types.Pointf{X: 500, Y: 500})
	noxflags.UnsetGame(noxflags.GameModeQuest)
	cb.Reset()
	diffAppendCtrl(cb, player.CCJump, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u) // locks onto ownedMon
	require.Equal(t, ownedMon, pl.CameraTarget())
	cb.Reset()
	diffAppendCtrl(cb, player.CCJump, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u) // unlocks
	require.Nil(t, pl.CameraTarget())

	// CCAction branches:
	// 1. dword_5d4594_2650652 != 0 && GameFlag15 && Sub_509CF0 == 0
	orig265 := legacy.Get_dword_5d4594_2650652()
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_2650652(orig265)
		legacy.Sub_509CB0()
	})
	copy(pl.Field2096Buf[:], "DupName\x00")
	pl.Info().SetPlayerClass(player.Wizard)
	legacy.Sub_509C30(pl)
	pl.Info().SetPlayerClass(player.Conjurer) // class mismatch -> Sub_509CF0 returns 0!
	legacy.Set_dword_5d4594_2650652(1)
	noxflags.SetGame(noxflags.GameFlag15)
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	legacy.Set_dword_5d4594_2650652(0)
	legacy.Sub_509CB0()
	noxflags.UnsetGame(noxflags.GameFlag15)

	// 2. Field3680 & 0x20 != 0
	pl.Field3680 = 0x20
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	pl.Field3680 = 0

	// 3. GameModeQuest sub-branches:
	noxflags.SetGame(noxflags.GameModeQuest)
	// 3a. Field4792 == 0, Field138 == 1 ("Loading") + Field78 != 0
	pl.Field4792 = 0
	ud.Field138 = 1
	ud.Field78 = 1
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	ud.Field78 = 0
	// 3b. Field4792 == 0, Field138 == 1 -> reaches `if pl.Field4792 == 0`
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	// 3c. Field4792 == 0, Field138 == 0, Sub_4E4100() == 1 (sets Field4792 = 1) + Field79 != 0
	ud.Field138 = 0
	gate := diffNewServerObj(s)
	gateCD, freeGateCD := alloc.New([64]byte{})
	t.Cleanup(freeGateCD)
	*(*types.Pointf)(unsafe.Pointer(&gateCD[0])) = types.Pointf{X: 300, Y: 300}
	gate.CollideData = unsafe.Pointer(&gateCD[0])
	ud.Field79 = uint32(uintptr(unsafe.Pointer(gate)))
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	ud.Field79 = 0
	// 3d. Field4792 == 0, Field138 == 0, Sub_4E4100() == 0 ("QuestGameFull") -> seed 6 players with Field4792=1!
	pl.Field4792 = 0
	for i := 1; i <= 6; i++ {
		pi := s.Players.ByIndRaw(ntype.PlayerInd(i))
		orig := *pi
		idx := ntype.PlayerInd(i)
		t.Cleanup(func() { *s.Players.ByIndRaw(idx) = orig })
		pi.PlayerInd = uint8(i)
		pi.Active = 1
		pi.Field4792 = 1
		ui := diffNewServerObj(s)
		ui.ObjClass = object.ClassPlayer
		udi, freeUdi := alloc.New(server.PlayerUpdateData{})
		t.Cleanup(freeUdi)
		udi.Player = pi
		ui.UpdateData = unsafe.Pointer(udi)
		pi.PlayerUnit = ui
		pi.NetCodeVal = ui.NetCode
	}
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	for i := 1; i <= 6; i++ {
		s.Players.ByIndRaw(ntype.PlayerInd(i)).Active = 0
		s.Players.ByIndRaw(ntype.PlayerInd(i)).PlayerUnit = nil
	}
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// 4. GameFlag16 + Sub_40AA70(pl) == 0 -> PlayerLeaveMonsterObserver.
	noxflags.SetGame(noxflags.GameFlag16)
	pl.Field3680 = 0x100
	saveMemmapBytes(t, 0x5D4594, 3508, 4)
	*memmap.PtrUint32(0x5D4594, 3508) = 0
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	pl.Field3680 = 0
	noxflags.UnsetGame(noxflags.GameFlag16)

	// 5. EngineNoRendering && u == HostUnit -> continue.
	noxflags.SetEngine(noxflags.EngineNoRendering)
	hostPl := s.Players.ByIndRaw(server.HostPlayerIndex)
	origHost := *hostPl
	t.Cleanup(func() {
		*hostPl = origHost
		s.Players.SetHost(nil, nil)
	})
	hostPl.PlayerInd = uint8(server.HostPlayerIndex)
	hostPl.Active = 1
	hostPl.PlayerUnit = u
	hostPl.NetCodeVal = u.NetCode
	s.Players.SetHost(hostPl, u)
	ud.Player = hostPl
	cbHost := s.Players.Control.Player(hostPl.Index())
	cbHost.Reset()
	diffAppendCtrl(cbHost, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	s.Players.SetHost(nil, nil)
	hostPl.Active = 0
	hostPl.PlayerUnit = nil

	// 6. ObserveTarget == nil -> leave observer & SetPos(mapFindPlayerStart).
	ud.Player = pl
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)

	// 7. ObserveTarget != nil -> observeClear().
	pl.Field3680 = 2 // ObserveTarget uses CameraFollowObj when Field3680&2 != 0
	pl.CameraFollowObj = enemy
	cb.Reset()
	diffAppendCtrl(cb, player.CCAction, 0)
	nox_xxx_updatePlayerObserver_4E62F0(u)
}
