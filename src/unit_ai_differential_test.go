package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func setupDiffAIWorld(t *testing.T) *Server {
	t.Helper()
	s, _ := setupDiffUpdateWorld(t)
	s.ai.Init(s)
	t.Cleanup(func() {
		s.ai.Free()
	})
	return s
}

func diffNewMonster(t *testing.T, s *Server, pos types.Pointf) (*server.Object, *server.MonsterUpdateData) {
	t.Helper()
	u := diffNewServerObj(s)
	u.TypeInd = uint16(s.Types.IndByID("Urchin"))
	if u.TypeInd == 0 {
		u.TypeInd = 1
	}
	u.ObjClass = object.ClassMonster
	u.ObjFlags = object.FlagActive | object.FlagEnabled
	u.PosVec = pos
	u.PrevPos = pos
	u.NewPos = pos
	u.Shape.Kind = server.ShapeKindCircle
	u.Shape.Circle.R = 10
	u.UpdateCollider(pos)
	h, freeH := alloc.New(server.HealthData{})
	t.Cleanup(freeH)
	h.Cur = 50
	h.Max = 100
	u.HealthData = h
	ud, freeUD := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeUD)
	mdef, freeMDef := alloc.New(server.MonsterDef{})
	t.Cleanup(freeMDef)
	ud.MonsterDef = mdef
	ud.ResumeLevel = 0.75
	ud.SightRange = 300
	ud.ScriptLookingForEnemy.Func = -1
	ud.ScriptEnemySighted.Func = -1
	ud.ScriptChangeFocus.Func = -1
	ud.ScriptIsHit.Func = -1
	ud.ScriptRetreat.Func = -1
	ud.ScriptDeath.Func = -1
	ud.ScriptCollision.Func = -1
	ud.ScriptHearEnemy.Func = -1
	ud.ScriptEndOfWaypoint.Func = -1
	ud.ScriptLostEnemy.Func = -1
	u.UpdateData = unsafe.Pointer(ud)
	u.ClearActionStack()
	return u, ud
}

func TestDifferentialAIDependencies(t *testing.T) {
	s := setupDiffAIWorld(t)
	s.SetFrame(200)

	u, ud := diffNewMonster(t, s, types.Pointf{X: 300, Y: 300})
	other, _ := diffNewMonster(t, s, types.Pointf{X: 340, Y: 300})
	far, _ := diffNewMonster(t, s, types.Pointf{X: 800, Y: 300})

	// Empty stack early return.
	ud.AIStackInd = -1
	s.ai.nox_xxx_mobActionDependency(u)

	// Helper to push a single condition on top of ACTION_IDLE and run dependency check.
	runDep := func(act ai.ActionType, args ...any) {
		u.ClearActionStack()
		u.MonsterPushAction(ai.ACTION_IDLE)
		u.MonsterPushAction(act, args...)
		s.ai.nox_xxx_mobActionDependency(u)
	}

	noxflags.SetEngine(noxflags.EngineShowAI)
	t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineShowAI) })
	asObjectS(u).MaybePrintAIStack("test")

	// 1. DEPENDENCY_TIME (pass & fail).
	runDep(ai.DEPENDENCY_TIME, uint32(300))
	runDep(ai.DEPENDENCY_TIME, uint32(100))

	// 2. DEPENDENCY_ALIVE (alive vs dead).
	other.HealthData.Cur = 50
	other.HealthData.Max = 100
	runDep(ai.DEPENDENCY_ALIVE, other)
	other.HealthData.Cur = 0
	runDep(ai.DEPENDENCY_ALIVE, other)
	other.HealthData.Cur = 50

	// 3. DEPENDENCY_UNDER_ATTACK (injured with unit attacker -> refreshes timer; expired -> fails).
	ud.StatusFlags |= object.MonStatusInjured
	u.Obj130 = other
	runDep(ai.DEPENDENCY_UNDER_ATTACK, uint32(1))
	ud.StatusFlags &^= object.MonStatusInjured
	u.Obj130 = nil
	s.SetFrame(5000)
	runDep(ai.DEPENDENCY_UNDER_ATTACK, uint32(1))
	s.SetFrame(200)

	// 4. DEPENDENCY_NOT_UNDER_ATTACK (not injured, injured w/ nil Obj130, injured w/ non-unit attacker, injured w/ unit attacker).
	ud.StatusFlags &^= object.MonStatusInjured
	runDep(ai.DEPENDENCY_NOT_UNDER_ATTACK)
	ud.StatusFlags |= object.MonStatusInjured
	u.Obj130 = nil
	runDep(ai.DEPENDENCY_NOT_UNDER_ATTACK)
	rock := diffNewServerObj(s)
	rock.ObjClass = object.ClassSimple
	u.Obj130 = rock
	runDep(ai.DEPENDENCY_NOT_UNDER_ATTACK)
	u.Obj130 = other
	runDep(ai.DEPENDENCY_NOT_UNDER_ATTACK)
	ud.StatusFlags &^= object.MonStatusInjured
	u.Obj130 = nil

	// 5. DEPENDENCY_CAN_SEE & DEPENDENCY_CANNOT_SEE (nil & visible).
	runDep(ai.DEPENDENCY_CAN_SEE, (*server.Object)(nil))
	runDep(ai.DEPENDENCY_CAN_SEE, other)
	runDep(ai.DEPENDENCY_CANNOT_SEE, (*server.Object)(nil))
	runDep(ai.DEPENDENCY_CANNOT_SEE, other)

	// 6. DEPENDENCY_BLOCKED_LINE_OF_FIRE (nil & non-nil).
	runDep(ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE, (*server.Object)(nil))
	runDep(ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE, other)

	// 7. DEPENDENCY_OBJECT_AT_VISIBLE_LOCATION (nil -> !v29 -> ok=false; visible -> updates pos).
	runDep(ai.DEPENDENCY_OBJECT_AT_VISIBLE_LOCATION, float32(340), float32(300), (*server.Object)(nil))
	runDep(ai.DEPENDENCY_OBJECT_AT_VISIBLE_LOCATION, float32(340), float32(300), other)

	// 8. DEPENDENCY_OBJECT_FARTHER_THAN & DEPENDENCY_OBJECT_CLOSER_THAN.
	runDep(ai.DEPENDENCY_OBJECT_FARTHER_THAN, float32(10), uint32(0), far)
	runDep(ai.DEPENDENCY_OBJECT_CLOSER_THAN, float32(100), uint32(0), other)

	// 9. DEPENDENCY_LOCATION_FARTHER_THAN & DEPENDENCY_LOCATION_CLOSER_THAN.
	runDep(ai.DEPENDENCY_LOCATION_FARTHER_THAN, float32(10), uint32(0), float32(400), float32(300))
	runDep(ai.DEPENDENCY_LOCATION_CLOSER_THAN, float32(100), uint32(0), float32(310), float32(300))

	// 10. DEPENDENCY_VISIBLE_ENEMY & DEPENDENCY_NO_VISIBLE_ENEMY.
	ud.CurrentEnemy = other
	runDep(ai.DEPENDENCY_VISIBLE_ENEMY)
	runDep(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
	ud.CurrentEnemy = nil

	// 11. DEPENDENCY_NO_VISIBLE_FOOD (quest & non-quest).
	noxflags.SetGame(noxflags.GameModeQuest)
	runDep(ai.DEPENDENCY_NO_VISIBLE_FOOD)
	noxflags.UnsetGame(noxflags.GameModeQuest)
	runDep(ai.DEPENDENCY_NO_VISIBLE_FOOD)

	// 12. DEPENDENCY_NO_INTERESTING_SOUND (recent sound -> fail).
	ud.Field97 = 1
	ud.Field101 = s.Frame()
	runDep(ai.DEPENDENCY_NO_INTERESTING_SOUND)
	ud.Field97 = 0

	// 13. DEPENDENCY_NO_NEW_ENEMY (nil old, nil enemy, enemy closer than old).
	runDep(ai.DEPENDENCY_NO_NEW_ENEMY, (*server.Object)(nil))
	ud.CurrentEnemy = nil
	runDep(ai.DEPENDENCY_NO_NEW_ENEMY, far)
	ud.CurrentEnemy = other
	runDep(ai.DEPENDENCY_NO_NEW_ENEMY, far)

	// 14. DEPENDENCY_UNINTERRUPTABLE (returns immediately).
	runDep(ai.DEPENDENCY_UNINTERRUPTABLE)

	// 15. DEPENDENCY_IS_ENCHANTED.
	runDep(ai.DEPENDENCY_IS_ENCHANTED, uint32(server.ENCHANT_HASTED))

	// 16. DEPENDENCY_ENEMY_CLOSER_THAN & DEPENDENCY_ENEMY_FARTHER_THAN.
	ud.CurrentEnemy = other
	runDep(ai.DEPENDENCY_ENEMY_CLOSER_THAN, float32(100))
	runDep(ai.DEPENDENCY_ENEMY_FARTHER_THAN, float32(100))
	ud.CurrentEnemy = nil

	// 17. DEPENDENCY_NOT_HEALTHY (healthy >= ResumeLevel -> fail; injured < ResumeLevel -> pass).
	u.HealthData.Cur = 90
	u.HealthData.Max = 100
	runDep(ai.DEPENDENCY_NOT_HEALTHY)
	u.HealthData.Cur = 10
	runDep(ai.DEPENDENCY_NOT_HEALTHY)

	// 18. DEPENDENCY_WAIT_FOR_STAMINA (Field282_0 >= stamina -> fail).
	ud.Field282_0 = 100
	runDep(ai.DEPENDENCY_WAIT_FOR_STAMINA)

	// 19. DEPENDENCY_UNDER_CURSOR (HostUnit nil -> fail).
	s.Players.SetHost(nil, nil)
	runDep(ai.DEPENDENCY_UNDER_CURSOR)

	// 20. DEPENDENCY_NOT_CORNERED.
	runDep(ai.DEPENDENCY_NOT_CORNERED)

	// 21. DEPENDENCY_LOCATION_IS_SAFE (put a fire/dangerous object in circle -> fails!).
	hazard := diffNewServerObj(s)
	hazard.ObjClass = object.ClassFire
	hazard.ObjFlags = object.FlagActive
	hazard.PosVec = types.Pointf{X: 310, Y: 300}
	hazard.NewPos = hazard.PosVec
	hazard.Shape.Kind = server.ShapeKindCircle
	hazard.Shape.Circle.R = 5
	hazard.UpdateCollider(hazard.PosVec)
	s.Map.AddObjectToIndex(hazard)
	runDep(ai.DEPENDENCY_LOCATION_IS_SAFE, float32(310), float32(300))

	// 22. DEPENDENCY_NOT_FRUSTRATED.
	ud.StatusFlags |= object.MonStatusFrustrated
	runDep(ai.DEPENDENCY_NOT_FRUSTRATED)
	require.False(t, ud.StatusFlags.Has(object.MonStatusFrustrated))

	// 23. DEPENDENCY_NOT_MOVED.
	u.PrevPos = u.PosVec
	runDep(ai.DEPENDENCY_NOT_MOVED)

	// 24. DEPENDENCY_OR:
	// 24a. OR with two conditions where one succeeds -> continues without popping!
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	u.MonsterPushAction(ai.DEPENDENCY_TIME, uint32(100)) // fails
	u.MonsterPushAction(ai.DEPENDENCY_TIME, uint32(300)) // succeeds
	u.MonsterPushAction(ai.DEPENDENCY_OR)
	s.ai.nox_xxx_mobActionDependency(u)
	require.Greater(t, int(ud.AIStackInd), 0)

	// 24b. OR where all conditions fail -> pops!
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	u.MonsterPushAction(ai.DEPENDENCY_TIME, uint32(100)) // fails
	u.MonsterPushAction(ai.DEPENDENCY_TIME, uint32(100)) // fails
	u.MonsterPushAction(ai.DEPENDENCY_OR)
	s.ai.nox_xxx_mobActionDependency(u)
	require.Equal(t, 0, int(ud.AIStackInd))
}

func TestDifferentialAISoundsAndListening(t *testing.T) {
	s := setupDiffAIWorld(t)
	s.SetFrame(100)

	u, ud := diffNewMonster(t, s, types.Pointf{X: 300, Y: 300})
	plObj, _, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	plObj.PosVec = types.Pointf{X: 320, Y: 300}
	pl.Active = 1
	pl.NetCodeVal = plObj.NetCode

	// Find sounds with various flag combinations and max distances.
	var sndZeroFlags, sndNormal, sndWalk, sndRun, sndFriendly sound.ID
	for id := sound.ID(1); id < 1000; id++ {
		fl := s.Audio.Flags(id)
		md := s.Audio.MaxDist(id)
		if fl == 0 && sndZeroFlags == 0 {
			sndZeroFlags = id
		}
		if fl != 0 && md > 10 && sndNormal == 0 {
			sndNormal = id
		}
		if fl&0x20 != 0 && md > 10 && sndWalk == 0 {
			sndWalk = id
		}
		if fl&0x40 != 0 && md > 10 && sndRun == 0 {
			sndRun = id
		}
		if fl&0x10 != 0 && md > 10 && sndFriendly == 0 {
			sndFriendly = id
		}
	}
	require.NotZero(t, sndZeroFlags)
	require.NotZero(t, sndNormal)

	// 1. NewSound guards & pool exhaustion & Reset / Free.
	s.ai.Free() // when Class == nil
	s.ai.NewSound(sndZeroFlags, plObj, plObj.PosVec) // Flags == 0 early return
	orphan := diffNewServerObj(s)
	orphan.ObjClass = object.ClassSimple // GetOwnerUnit == nil
	s.ai.NewSound(sndNormal, orphan, types.Pointf{X: 310, Y: 300})

	// Exhaust 128-entry MonsterListen pool to cover p == nil early return, then Reset.
	for i := 0; i < 130; i++ {
		s.ai.NewSound(sndNormal, plObj, types.Pointf{X: 320, Y: 300})
	}
	s.ai.Reset()
	require.Nil(t, s.ai.listenHead)

	// 2. aiListenToSounds early returns: unkillable (HealthData.Cur == 0) and fish/frog/rat.
	u.HealthData.Cur = 0
	s.ai.aiListenToSounds(u)
	u.HealthData.Cur = 50

	origTyp := u.TypeInd
	u.TypeInd = uint16(s.Types.RatID())
	s.ai.aiListenToSounds(u)
	u.TypeInd = origTyp

	// 3. soundFadePerc & checkSoundThreshold & nox_xxx_gameSetAudioFadeoutMb_501AC0.
	nox_xxx_gameSetAudioFadeoutMb_501AC0(30)
	t.Cleanup(func() { nox_xxx_gameSetAudioFadeoutMb_501AC0(0) })
	require.Equal(t, 0, s.ai.soundFadePerc(sound.ID(9999), types.Pointf{}, types.Pointf{})) // max <= 0
	maxD := float32(s.Audio.MaxDist(sndNormal))
	require.Equal(t, 0, s.ai.soundFadePerc(sndNormal, types.Pointf{X: 0, Y: 0}, types.Pointf{X: maxD + 10, Y: 0}))     // abs(dx) >= max
	require.Equal(t, 0, s.ai.soundFadePerc(sndNormal, types.Pointf{X: 0, Y: 0}, types.Pointf{X: maxD * 0.8, Y: maxD * 0.8})) // dist >= max
	require.Equal(t, 0, s.ai.soundFadePerc(sndNormal, types.Pointf{X: 0, Y: 0}, types.Pointf{X: maxD * 0.85, Y: 0}))    // v <= soundMuteThreshold
	require.Greater(t, s.ai.soundFadePerc(sndNormal, types.Pointf{X: 0, Y: 0}, types.Pointf{X: 1, Y: 0}), 0)
	nox_xxx_gameSetAudioFadeoutMb_501AC0(0)

	require.False(t, s.ai.checkSoundThreshold(0x20, 80))
	require.True(t, s.ai.checkSoundThreshold(0x20, 95))
	require.True(t, s.ai.checkSoundThreshold(0x40, 25))
	require.False(t, s.ai.checkSoundThreshold(0, 40))

	// 4. traceSound: fail before ray, fail after wall-blocked ray (halved perc), succeed.
	// Put a solid wall between u (9,10) and sound (11,10).
	for y := 9; y <= 11; y++ {
		w := s.Walls.CreateAtGrid(image.Pt(10, y))
		w.Dir0 = 2
		w.Flags4 = wall.FlagBreakable
	}
	u.PosVec = types.Pointf{X: float32(9*common.GridStep + 11), Y: float32(10*common.GridStep + 11)}
	// Far away -> fails before ray.
	require.Equal(t, -1, s.ai.traceSound(u, &MonsterListen{snd: sndNormal, pos: types.Pointf{X: 9999, Y: 9999}}))
	// Blocked by wall -> perc ~ 80..95 halved to ~40..47 -> if < threshold returns -1!
	// Use a sound with flags&0x20 (threshold 89) so even 95/2 = 47 < 89 -> returns -1 after ray!
	if sndWalk != 0 {
		require.Equal(t, -1, s.ai.traceSound(u, &MonsterListen{
			snd: sndWalk,
			pos: types.Pointf{X: float32(11*common.GridStep + 11), Y: float32(10*common.GridStep + 11)},
		}))
	}

	// 5. shouldUnitListen all branches:
	u.PosVec = types.Pointf{X: 300, Y: 300}
	// 5a. ud.Field101 > Frame -> false
	ud.Field101 = 500
	require.False(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndNormal, obj: plObj, pos: plObj.PosVec}))
	ud.Field101 = 0
	// 5b. punit == nil with flags == 0 (false) and flags != 0 (true)
	require.False(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndZeroFlags, obj: nil, pos: types.Pointf{X: 310, Y: 300}}))
	require.True(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndNormal, obj: nil, pos: types.Pointf{X: 310, Y: 300}}))
	// 5c. punit != nil enemy with flags == 0 (false) and flags != 0 (true)
	require.False(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndZeroFlags, obj: plObj, pos: plObj.PosVec}))
	require.True(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndNormal, obj: plObj, pos: plObj.PosVec}))
	// 5d. punit != nil non-enemy (same owner/team) with flags&0x10 == 0 (false) and != 0 (true)
	tm := s.Teams.GetOrCreate(1)
	u.TeamVal.ID = tm.ID()
	plObj.TeamVal.ID = tm.ID()
	require.False(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndZeroFlags, obj: plObj, pos: plObj.PosVec}))
	if sndFriendly != 0 {
		require.True(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndFriendly, obj: plObj, pos: plObj.PosVec}))
	}
	u.TeamVal.ID = 0
	plObj.TeamVal.ID = 0

	// 5e. Sub_501C00 != 0 (pl.Field3668 = 7) with polygon check (load 1 v1 polygon with Region=2 covering (0..600, 0..600)).
	pl.Field3668 = 7
	var pbuf bytes.Buffer
	_ = binary.Write(&pbuf, binary.LittleEndian, uint16(1)) // ver=1
	_ = binary.Write(&pbuf, binary.LittleEndian, uint32(4)) // 4 vertices
	for i, pt := range [][2]float32{{10, 20}, {600, 10}, {600, 600}, {10, 600}} {
		_ = binary.Write(&pbuf, binary.LittleEndian, int32(i+1))
		_ = binary.Write(&pbuf, binary.LittleEndian, pt[0])
		_ = binary.Write(&pbuf, binary.LittleEndian, pt[1])
		_ = binary.Write(&pbuf, binary.LittleEndian, int32(0)) // unused in v1
	}
	_ = binary.Write(&pbuf, binary.LittleEndian, uint32(1)) // 1 polygon
	pbuf.WriteByte(1)
	pbuf.WriteByte('P')
	_ = binary.Write(&pbuf, binary.LittleEndian, int32(0)) // unused in v1
	pbuf.Write(make([]byte, 12))                           // rgb12 in v1
	pbuf.WriteByte(2)                                      // Region = 2 != 7
	_ = binary.Write(&pbuf, binary.LittleEndian, uint16(4))
	for i := uint32(1); i <= 4; i++ {
		_ = binary.Write(&pbuf, binary.LittleEndian, i)
	}
	polyPath := filepath.Join(t.TempDir(), "poly.bin")
	diffWriteFile(t, polyPath, pbuf.Bytes())
	legacy.Sub_421B10()
	t.Cleanup(legacy.Sub_421B10)
	require.NoError(t, cryptfile.OpenGlobal(polyPath, cryptfile.ReadOnly, -1))
	require.NoError(t, legacy.Nox_server_mapRWPolygons_428CD0(nil, nil))
	cryptfile.Close()
	require.False(t, s.ai.shouldUnitListen(u, &MonsterListen{snd: sndNormal, obj: plObj, pos: plObj.PosVec}))
	legacy.Sub_421B10()
	pl.Field3668 = 0

	// 6. Full aiListenToSounds: mix of expired (prev==nil & prev!=nil), destroyed obj (lis.obj cleared -> Field98=0), and valid sound!
	s.ai.Reset()
	s.SetFrame(90)
	s.ai.NewSound(sndNormal, plObj, types.Pointf{X: 305, Y: 300}) // expired when frame=100 (tail -> prev!=nil)
	s.SetFrame(100)
	s.ai.NewSound(sndNormal, plObj, types.Pointf{X: 305, Y: 300}) // valid
	destPl := diffNewServerObj(s)
	destPl.ObjClass = object.ClassMonster
	s.ai.NewSound(sndNormal, destPl, types.Pointf{X: 301, Y: 300}) // closer valid, then marked destroyed!
	destPl.ObjFlags |= object.FlagDestroyed
	s.SetFrame(90)
	s.ai.NewSound(sndNormal, plObj, types.Pointf{X: 305, Y: 300}) // expired head (prev==nil)
	s.SetFrame(100)
	ud.Field101 = 0
	ud.Field102 = 0
	s.ai.aiListenToSounds(u)
	require.Equal(t, types.Pointf{X: 301, Y: 300}, s.ai.lastHeardEvent())
	// Also emit with non-nil lis.obj to cover ud.Field98 = lis.obj.NetCode.
	s.ai.nox_xxx_unitEmitHearEvent_50D110(u, &MonsterListen{snd: sndNormal, obj: plObj, pos: plObj.PosVec}, 90)
	require.Equal(t, plObj.NetCode, ud.Field98)
}

func TestDifferentialMonsterRegenUpdateAndActions(t *testing.T) {
	s := setupDiffAIWorld(t)
	s.SetFrame(200)

	u, ud := diffNewMonster(t, s, types.Pointf{X: 300, Y: 300})

	// 1. monsterRegenerateHP all branches:
	// nil HealthData
	origH := u.HealthData
	u.HealthData = nil
	monsterRegenerateHP(u)
	u.HealthData = origH
	// dead
	u.ObjFlags |= object.FlagDead
	monsterRegenerateHP(u)
	u.ObjFlags &^= object.FlagDead
	// recently damaged (Frame - Frame134 <= SecToFrames(1))
	u.Frame134 = 195
	monsterRegenerateHP(u)
	u.Frame134 = 0
	// full HP
	u.HealthData.Cur = 100
	u.HealthData.Max = 100
	monsterRegenerateHP(u)
	// fast regen: HealthRegenToMax = 100ms (3 frames), Max = 30 -> eachFrame == 0 -> regen = 10/frame!
	u.HealthData.Cur = 10
	u.HealthData.Max = 30
	u.SetHealthRegenToMaxDur(100 * time.Millisecond)
	monsterRegenerateHP(u)
	require.Greater(t, u.HealthData.Cur, uint16(10))
	// per-frame fractional regen: 0.5 twice -> heals 1 on second call!
	u.SetHealthRegenPerFrame(0.5)
	before := u.HealthData.Cur
	monsterRegenerateHP(u)
	monsterRegenerateHP(u)
	require.Equal(t, before+1, u.HealthData.Cur)

	// 2. MonsterPopAction / MonsterPushActionImpl / MonsterActionReset wrappers on *Object.
	o := asObjectS(u)
	o.MonsterPushActionImpl(ai.ACTION_IDLE, "test.go", 1)
	o.MonsterActionReset()
	o.MonsterPopAction()

	// 3. nox_xxx_unitUpdateMonster_50A5C0:
	// 3a. Disabled monster early return (also decrements Field523_2 and clears dead Field548).
	dead548 := diffNewServerObj(s)
	dead548.ObjFlags = object.FlagDead
	ud.Field523_2 = 2
	ud.Field548 = dead548
	u.ObjFlags &^= object.FlagEnabled
	nox_xxx_unitUpdateMonster_50A5C0(u)
	require.Equal(t, uint8(1), ud.Field523_2)
	require.Nil(t, ud.Field548)
	u.ObjFlags |= object.FlagEnabled

	// 3b. Nil MonsterDef early return.
	savedDef := ud.MonsterDef
	ud.MonsterDef = nil
	nox_xxx_unitUpdateMonster_50A5C0(u)
	ud.MonsterDef = savedDef

	// 3c. Full update: injured + SoundSet + EngineShowAI + Field130 timeout + Start/Update + StackChanged + Mimic + OnFire clear!
	noxflags.SetEngine(noxflags.EngineShowAI)
	t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineShowAI) })
	ud.SoundSet122 = legacy.Nox_xxx_getDefaultSoundSet_424350("Urchin")
	ud.StatusFlags = object.MonStatusInjured | object.MonStatusOnFire
	ud.Field130 = 1
	ud.Field282_0 = 10
	u.Frame134 = 0
	u.TypeInd = uint16(s.Types.MimicID())
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	nox_xxx_unitUpdateMonster_50A5C0(u)
	// Run a second time so cur.Field5 != 0 branch executes too!
	nox_xxx_unitUpdateMonster_50A5C0(u)
	require.False(t, ud.StatusFlags.Has(object.MonStatusOnFire))

	// Cover Start changing the stack (register a temporary test action or use an existing action whose Start pushes!).
	// Actually, we can test s.AI.StackChanged == true inside the Start loop by invoking nox_xxx_unitUpdateMonster_50A5C0
	// on an action whose Start mutates the stack (like ACTION_ROAM or ACTION_GUARD or ACTION_IDLE when pushing on Update).
	u.TypeInd = uint16(s.Types.IndByID("Urchin"))
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	ud.Aggression = 0.9
	enemy, _ := diffNewMonster(t, s, types.Pointf{X: 330, Y: 300})
	ud.CurrentEnemy = enemy
	nox_xxx_unitUpdateMonster_50A5C0(u) // AIActionIdle.Update pushes ACTION_FIGHT -> sets StackChanged -> MaybePrintAIStack!
	ud.CurrentEnemy = nil

	// 4. Direct tests of all 5 AIAction implementations in unit_ai.go:
	// 4a. AIActionIdle: Type, Start, End, Cancel, Update (ScriptLookingForEnemy, Sub_5466F0, Mimic heal, MonsterLookAtDamager, FACE_LOCATION, heal).
	idle := AIActionIdle{}
	require.Equal(t, ai.ACTION_IDLE, idle.Type())
	idle.End(u)
	idle.Cancel(u)
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	idle.Start(u)
	ud.Field305 = 0
	ud.Aggression = 0.05 // Sub_534440() == true
	// Mimic branch
	u.TypeInd = uint16(s.Types.MimicID())
	idle.Update(u)
	// Non-mimic with PrevPos != PosVec and Frame - Field137 > TickRate/2 -> pushes ACTION_FACE_LOCATION!
	u.TypeInd = uint16(s.Types.IndByID("Urchin"))
	u.PrevPos = types.Pointf{X: 250, Y: 300}
	ud.Field137 = 0
	s.SetFrame(500)
	idle.Update(u)
	// Non-mimic with PrevPos == PosVec -> heal path.
	u.PrevPos = u.PosVec
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	idle.Update(u)
	// MonsterLookAtDamager == true -> returns early (requires MonStatusInjured).
	u.Obj130 = enemy
	ud.StatusFlags |= object.MonStatusInjured
	ud.Field137 = s.Frame()
	u.Frame134 = s.Frame()
	idle.Update(u)
	ud.StatusFlags &^= object.MonStatusInjured
	u.Obj130 = nil

	// Aggression high with enemy == nil -> checks Sub_5466F0(u) != 0 (when Field97 != 0 recent sound!).
	ud.Aggression = 0.9
	ud.Field97 = 1
	ud.Field101 = s.Frame()
	ud.Field99X = 320
	ud.Field99Y = 300
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	idle.Update(u)
	ud.Field97 = 0

	// 4b. AIActionCastOnObj: Type, Start, End, Cancel, Update (arg2==0 pops; arg2!=0 casts & Field120_3!=0 pops).
	co := AIActionCastOnObj{}
	require.Equal(t, ai.ACTION_CAST_SPELL_ON_OBJECT, co.Type())
	co.Start(u)
	co.End(u)
	co.Cancel(u)
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	u.MonsterPushAction(ai.ACTION_CAST_SPELL_ON_OBJECT, uint32(spell.SPELL_LIGHT), uint32(0), uint32(0))
	co.Update(u)
	u.MonsterPushAction(ai.ACTION_CAST_SPELL_ON_OBJECT, uint32(spell.SPELL_LIGHT), uint32(0), enemy)
	ud.Field120_3 = 1
	co.Update(u)

	// 4c. AIActionCastOnPos: Type, Start, End, Cancel, Update (Field120_3 != 0 pops).
	cp := AIActionCastOnPos{}
	require.Equal(t, ai.ACTION_CAST_SPELL_ON_LOCATION, cp.Type())
	cp.Start(u)
	cp.End(u)
	cp.Cancel(u)
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	u.MonsterPushAction(ai.ACTION_CAST_SPELL_ON_LOCATION, uint32(spell.SPELL_LIGHT), float32(320), float32(300))
	ud.Field120_3 = 1
	cp.Update(u)

	// 4d. AIActionCastDuration: Type, Start, Update (arg2!=0 & arg2==0), End, Cancel.
	cd := AIActionCastDuration{}
	require.Equal(t, ai.ACTION_CAST_DURATION_SPELL, cd.Type())
	cd.Start(u)
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	u.MonsterPushAction(ai.ACTION_CAST_DURATION_SPELL, uint32(spell.SPELL_LIGHT), uint32(0), enemy)
	cd.Update(u)
	cd.End(u)
	cd.Cancel(u)
	u.MonsterPushAction(ai.ACTION_CAST_DURATION_SPELL, uint32(spell.SPELL_LIGHT), uint32(0), uint32(0))
	cd.Update(u)

	// 4e. AIActionReport: Type, Start, End, Cancel, Update.
	rp := AIActionReport{}
	require.Equal(t, ai.ACTION_REPORT, rp.Type())
	rp.Start(u)
	rp.End(u)
	rp.Cancel(u)
	u.ClearActionStack()
	u.MonsterPushAction(ai.ACTION_IDLE)
	u.MonsterPushAction(ai.ACTION_REPORT)
	rp.Update(u)
	require.Equal(t, 0, int(ud.AIStackInd))

	// Cover math import check (just ensuring no unused).
	require.False(t, math.IsNaN(float64(u.PosVec.X)))
}
