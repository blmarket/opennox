package server

import (
	"image"
	"image/color"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

var (
	testBlob587000Once sync.Once
	testBlob587000     [316820]byte
)

func initTestBlob587000() {
	testBlob587000Once.Do(func() {
		if b := memmap.BlobByAddr(0x587000); b == nil || len(b.Data) == 0 {
			memmap.RegisterBlobData(0x587000, "byte_587000", testBlob587000[:])
		}
	})
}

func saveEngineFlags(t *testing.T) {
	t.Helper()
	orig := noxflags.GetEngine()
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(orig)
	})
}

type testAIAction struct {
	typ           ai.ActionType
	endCalls      int
	cancelCalls   int
}

func (a *testAIAction) Type() ai.ActionType { return a.typ }
func (a *testAIAction) Start(*Object)       {}
func (a *testAIAction) Update(*Object)      {}
func (a *testAIAction) End(*Object)         { a.endCalls++ }
func (a *testAIAction) Cancel(*Object)      { a.cancelCalls++ }

func makeTestMonster(s *Server, pos types.Pointf) (*Object, *MonsterUpdateData) {
	ud := &MonsterUpdateData{
		SightRange: 200,
		MonsterDef: &MonsterDef{MissileAttackRange212: 150},
	}
	u := &Object{
		serverHandle: s.handle,
		ObjClass:     object.ClassMonster,
		ObjFlags:     object.FlagActive,
		PosVec:       pos,
		NewPos:       pos,
		Shape:        makeCircleShape(10),
		UpdateData:   unsafe.Pointer(ud),
	}
	return u, ud
}

func TestDifferentialAIActions(t *testing.T) {
	s := newTestServer(t)
	s.Players.ResetAll()
	u, ud := makeTestMonster(s, types.Ptf(100, 100))

	// AIActionWait
	w := AIActionWait{}
	if w.Type() != ai.ACTION_WAIT {
		t.Fatalf("Wait type mismatch")
	}
	w.Start(u)
	w.End(u)
	s.SetFrame(50)
	u.MonsterPushAction(ai.ACTION_WAIT, uint32(100))
	w.Update(u) // frame 50 < 100 -> stays
	if ud.AIStackHead().Type() != ai.ACTION_WAIT {
		t.Fatalf("Wait popped too early")
	}
	s.SetFrame(100)
	w.Update(u) // frame 100 >= 100 -> pops
	if !u.AIStackEmptyAndIdle() {
		t.Fatalf("Wait did not pop at deadline")
	}
	u.MonsterPushAction(ai.ACTION_WAIT, uint32(200))
	w.Cancel(u)
	if !u.AIStackEmptyAndIdle() {
		t.Fatalf("Wait Cancel did not pop")
	}

	// AIActionWaitRel
	wr := AIActionWaitRel{}
	if wr.Type() != ai.ACTION_WAIT_RELATIVE {
		t.Fatalf("WaitRel type mismatch")
	}
	wr.Start(u)
	wr.End(u)
	s.SetFrame(100)
	u.MonsterPushAction(ai.ACTION_WAIT_RELATIVE, uint32(20))
	s.SetFrame(110)
	wr.Update(u)
	if ud.AIStackHead().Type() != ai.ACTION_WAIT_RELATIVE {
		t.Fatalf("WaitRel popped too early")
	}
	s.SetFrame(125)
	wr.Update(u)
	if !u.AIStackEmptyAndIdle() {
		t.Fatalf("WaitRel did not pop after relative deadline")
	}
	u.MonsterPushAction(ai.ACTION_WAIT_RELATIVE, uint32(20))
	wr.Cancel(u)
	if !u.AIStackEmptyAndIdle() {
		t.Fatalf("WaitRel Cancel did not pop")
	}

	// AIActionMorphIntoChest
	mc := AIActionMorphIntoChest{}
	if mc.Type() != ai.ACTION_MORPH_INTO_CHEST {
		t.Fatalf("MorphIntoChest type mismatch")
	}
	mc.Start(u)
	mc.End(u)
	mc.Cancel(u)
	u.MonsterPushAction(ai.ACTION_MORPH_INTO_CHEST)
	ud.Field120_3 = 0
	mc.Update(u)
	if ud.StatusFlags.Has(object.MonStatusMorphed) {
		t.Fatalf("morphed before Field120_3 != 0")
	}
	ud.Field120_3 = 1
	mc.Update(u)
	if !ud.StatusFlags.Has(object.MonStatusMorphed) {
		t.Fatalf("MorphIntoChest did not set MonStatusMorphed")
	}

	// AIActionMorphBackToSelf
	mb := AIActionMorphBackToSelf{}
	if mb.Type() != ai.ACTION_MORPH_BACK_TO_SELF {
		t.Fatalf("MorphBackToSelf type mismatch")
	}
	mb.Start(u)
	mb.End(u)
	mb.Cancel(u)
	u.MonsterPushAction(ai.ACTION_MORPH_BACK_TO_SELF)
	ud.Field120_3 = 0
	mb.Update(u)
	if !ud.StatusFlags.Has(object.MonStatusMorphed) {
		t.Fatalf("unmorphed before Field120_3 != 0")
	}
	ud.Field120_3 = 1
	mb.Update(u)
	if ud.StatusFlags.Has(object.MonStatusMorphed) {
		t.Fatalf("MorphBackToSelf did not clear MonStatusMorphed")
	}

	// AIActionDropObj & AIActionFindObj
	drop := AIActionDropObj{}
	if drop.Type() != ai.ACTION_DROP_OBJECT {
		t.Fatalf("DropObj type mismatch")
	}
	drop.Start(u)
	drop.Update(u)
	drop.End(u)
	drop.Cancel(u)

	find := AIActionFindObj{}
	if find.Type() != ai.ACTION_FIND_OBJECT {
		t.Fatalf("FindObj type mismatch")
	}
	find.Start(u)
	find.Update(u)
	find.End(u)
	find.Cancel(u)
}

func TestDifferentialObjectAI(t *testing.T) {
	saveEngineFlags(t)
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.SetTickRate(30)
	s.SetFrame(500)

	// RegisterAIAction duplicate panics.
	const testActType = ai.ActionType(999)
	act := &testAIAction{typ: testActType}
	RegisterAIAction(act)
	t.Cleanup(func() { delete(aiActions, testActType) })
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected duplicate RegisterAIAction to panic")
			}
		}()
		RegisterAIAction(act)
	}()

	u, ud := makeTestMonster(s, types.Ptf(200, 200))

	// Non-monster push / ClearActionStack.
	nonMon := &Object{serverHandle: s.handle, ObjClass: object.ClassFood}
	if nonMon.MonsterPushActionImpl(ai.ACTION_WAIT, "test", 1) != nil {
		t.Fatalf("non-monster push should return nil")
	}
	nonMon.ClearActionStack()

	// EngineShowAI logging paths (MaybePrintAIStack, Push, Pop).
	noxflags.SetEngine(noxflags.EngineShowAI)
	ud.AIStackInd = -1
	u.MaybePrintAIStack("empty")
	// Push when AIStackHead() == nil (AIStackInd == -1).
	st := u.MonsterPushAction(testActType)
	if st == nil || ud.AIStackInd != 0 {
		t.Fatalf("push from -1 failed")
	}
	st.Field5 = 1
	u.MaybePrintAIStack("one")

	// Pushing another action cancels the active action (Field5 != 0).
	u.MonsterPushAction(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
	u.MonsterPushAction(testActType)
	ud.AIStackHead().Field5 = 1
	if act.cancelCalls != 1 {
		t.Fatalf("cancelCalls = %d, want 1", act.cancelCalls)
	}
	// Pop calls End and pops preceding condition too!
	u.MonsterPopAction()
	if act.endCalls != 1 || ud.AIStackInd != 0 {
		t.Fatalf("after pop: endCalls=%d ind=%d", act.endCalls, ud.AIStackInd)
	}
	// ClearActionStack pops down to IDLE.
	u.ClearActionStack()
	if !u.AIStackEmptyAndIdle() {
		t.Fatalf("ClearActionStack did not leave IDLE")
	}

	// Dead action blocks non-DYING push, allows DYING push.
	u.MonsterPushAction(ai.ACTION_DEAD)
	if u.MonsterPushActionImpl(ai.ACTION_WAIT, "test", 1) != nil {
		t.Fatalf("push on ACTION_DEAD should fail")
	}
	if u.MonsterPushActionImpl(ai.ACTION_DYING, "test", 1) == nil {
		t.Fatalf("push ACTION_DYING on ACTION_DEAD should succeed")
	}

	// Full stack blocks push.
	ud.AIStackInd = int8(len(ud.AIStack) - 1)
	if u.MonsterPushActionImpl(ai.ACTION_WAIT, "test", 1) != nil {
		t.Fatalf("push on full stack should fail")
	}
	ud.AIStackInd = 0
	ud.AIStack[0] = AIStackItem{}

	// MonsterActionIsScheduled.
	if u.MonsterActionIsScheduled(ai.ACTION_FLEE) {
		t.Fatalf("ACTION_FLEE should not be scheduled")
	}
	u.MonsterPushAction(ai.ACTION_FLEE)
	if !u.MonsterActionIsScheduled(ai.ACTION_FLEE) {
		t.Fatalf("ACTION_FLEE should be scheduled")
	}
	u.ClearActionStack()

	// MonsterLookAtDamager (uninjured vs injured).
	if u.MonsterLookAtDamager() {
		t.Fatalf("uninjured MonsterLookAtDamager should be false")
	}
	ud.StatusFlags |= object.MonStatusInjured
	u.Pos132 = types.Ptf(250, 250)
	if !u.MonsterLookAtDamager() || ud.AIStackHead().Type() != ai.ACTION_FACE_LOCATION {
		t.Fatalf("injured MonsterLookAtDamager failed")
	}
	u.ClearActionStack()

	// MonsterCancelDurSpell.
	u.MonsterPushAction(ai.ACTION_CAST_DURATION_SPELL, uint32(spell.SPELL_BURN))
	u.MonsterCancelDurSpell(spell.SPELL_FIREBALL) // mismatch -> stays
	if ud.AIStackHead().Type() != ai.ACTION_CAST_DURATION_SPELL {
		t.Fatalf("mismatched MonsterCancelDurSpell popped")
	}
	u.MonsterCancelDurSpell(spell.SPELL_BURN) // match -> pops
	if !u.AIStackEmptyAndIdle() {
		t.Fatalf("matching MonsterCancelDurSpell did not pop")
	}

	// Sub_545E60:
	// 1. Stale timestamp -> returns 0.
	ud.Field129 = 500
	u.Frame134 = 490
	if u.Sub_545E60() != 0 {
		t.Fatalf("stale Sub_545E60 should return 0")
	}
	// 2. Non-enemy attacker -> returns 0.
	ally := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	u.Obj130 = ally
	ud.Field129 = 0
	u.Frame134 = 495
	if u.Sub_545E60() != 0 {
		t.Fatalf("ally Sub_545E60 should return 0")
	}
	// 3. Enemy attacker, plant monster: blocked vision returns 0, clear vision pushes DEPENDENCY_ENEMY_CLOSER_THAN + FIGHT.
	_ = s.Types.ReadObjectType(&things.Thing{Name: "TestPlayer"})
	_ = s.Types.ReadObjectType(&things.Thing{Name: "TestMonster"})
	_ = s.Types.ReadObjectType(&things.Thing{Name: "CarnivorousPlant"})
	plantID := s.Types.CarnivorousPlantID()
	u.TypeInd = uint16(plantID)
	enemy := &Object{
		serverHandle: s.handle,
		TypeInd:      uint16(s.Types.IndByID("TestPlayer")),
		ObjClass:     object.ClassPlayer,
		ObjFlags:     object.FlagActive,
		PosVec:       types.Ptf(240, 200),
		NewPos:       types.Ptf(240, 200),
		Shape:        makeCircleShape(10),
		UpdateData:   unsafe.Pointer(&PlayerUpdateData{Player: &Player{}}),
	}
	u.Obj130 = enemy
	// Blinded -> CanInteract false -> plant returns 0.
	u.Buffs |= 1 << ENCHANT_BLINDED
	ud.Field129 = 0
	if u.Sub_545E60() != 0 {
		t.Fatalf("blinded plant Sub_545E60 should return 0")
	}
	u.Buffs &^= 1 << ENCHANT_BLINDED
	ud.Field129 = 0
	if u.Sub_545E60() != 1 {
		t.Fatalf("seeing plant Sub_545E60 should return 1")
	}
	// 4. Non-plant monster, blocked vision, aggressive -> pushes UNDER_ATTACK, FIGHT, NO_VISIBLE_ENEMY, NO_INTERESTING_SOUND, MOVE_TO.
	u.TypeInd = uint16(s.Types.IndByID("TestMonster"))
	ud.SetAggression(0.9)
	u.Buffs |= 1 << ENCHANT_BLINDED
	ud.Field129 = 0
	u.ClearActionStack()
	if u.Sub_545E60() != 1 || !ud.HasAction(ai.ACTION_MOVE_TO) {
		t.Fatalf("non-plant obscured Sub_545E60 failed")
	}
	u.Buffs &^= 1 << ENCHANT_BLINDED
	// 5. No attacker (Obj130 == nil) -> pushes ROAM with NO_INTERESTING_SOUND.
	u.Obj130 = nil
	ud.Field129 = 0
	u.ClearActionStack()
	if u.Sub_545E60() != 0 || !ud.HasAction(ai.ACTION_ROAM) {
		t.Fatalf("no-attacker Sub_545E60 should schedule ROAM")
	}

	// EnemyAggroYyy / EnemyAggroXxx: self, non-unit, ally, dead enemy, unseen enemy, villain enemy, normal enemy.
	s.Map.AddObjectToIndex(u)
	s.Map.AddObjectToIndex(enemy)
	food := &Object{ObjClass: object.ClassFood, ObjFlags: object.FlagActive, PosVec: types.Ptf(210, 200), NewPos: types.Ptf(210, 200), Shape: makeCircleShape(5)}
	pTypeInd := uint16(s.Types.IndByID("TestPlayer"))
	deadEnemy := &Object{serverHandle: s.handle, TypeInd: pTypeInd, ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive | object.FlagDead, PosVec: types.Ptf(215, 200), NewPos: types.Ptf(215, 200), Shape: makeCircleShape(5), UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{}})}
	invisEnemy := &Object{serverHandle: s.handle, TypeInd: pTypeInd, ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive, PosVec: types.Ptf(220, 200), NewPos: types.Ptf(220, 200), Shape: makeCircleShape(5), UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{}})}
	invisEnemy.Buffs |= 1 << ENCHANT_INVISIBLE
	ally.ObjFlags = object.FlagActive
	ally.PosVec = types.Ptf(225, 200)
	ally.NewPos = types.Ptf(225, 200)
	ally.Shape = makeCircleShape(5)
	enemy.Buffs |= 1 << ENCHANT_VILLAIN
	s.Map.AddObjectToIndex(food)
	s.Map.AddObjectToIndex(deadEnemy)
	s.Map.AddObjectToIndex(invisEnemy)
	s.Map.AddObjectToIndex(ally)
	if got := s.EnemyAggroYyy(u, 200); got != enemy {
		t.Fatalf("EnemyAggroYyy = %v, want enemy", got)
	}
}

func TestDifferentialObjectMonster(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(100)
	s.Spells.Init()
	s.Players.ResetAll()

	// NewMonsterDefFunc (valid & nil panic).
	mdf := NewMonsterDefFunc("mdef_test", func(*Object) int { return 7 })
	if mdf.Func()(nil) != 7 {
		t.Fatalf("NewMonsterDefFunc mismatch")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected NewMonsterDefFunc(nil) to panic")
			}
		}()
		NewMonsterDefFunc("nil", nil)
	}()

	// AIStackItem accessors & SetArgs (all types + nil + panic on unsupported).
	var nilItem *AIStackItem
	if nilItem.Type() != ai.ACTION_INVALID {
		t.Fatalf("nil AIStackItem.Type != ACTION_INVALID")
	}
	nilItem.SetArgs(1)

	dummyObj := &Object{}
	var it AIStackItem
	if it.C() != unsafe.Pointer(&it) {
		t.Fatalf("AIStackItem.C mismatch")
	}
	it.SetArgs(int(-5), uint(6), int32(-7), uint32(8))
	if it.ArgU32(1) != 6 || it.ArgU32(3) != 8 {
		t.Fatalf("ArgU32 mismatch")
	}
	it.SetArgs(unsafe.Pointer(dummyObj), float32(3.5), types.Ptf(1.25, 2.75))
	if it.ArgObj(0) != dummyObj || it.ArgF32(1) != 3.5 || it.ArgPos(2) != types.Ptf(1.25, 2.75) {
		t.Fatalf("ArgObj/ArgF32/ArgPos mismatch")
	}
	it.SetArgs(Obj(dummyObj))
	if it.ArgObj(0) != dummyObj {
		t.Fatalf("SetArgs(Obj) mismatch")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected SetArgs(unsupported) to panic")
			}
		}()
		it.SetArgs("bad_type")
	}()

	// AsColor3 for all color types (transparent & opaque).
	if AsColor3(color.Alpha{A: 10}) != (Color3{}) || AsColor3(color.Alpha{A: 200}) != (Color3{255, 255, 255}) {
		t.Fatalf("AsColor3(Alpha) mismatch")
	}
	if AsColor3(color.NRGBA{R: 1, G: 2, B: 3, A: 10}) != (Color3{}) || AsColor3(color.NRGBA{R: 1, G: 2, B: 3, A: 200}) != (Color3{1, 2, 3}) {
		t.Fatalf("AsColor3(NRGBA) mismatch")
	}
	if AsColor3(color.RGBA{R: 4, G: 5, B: 6, A: 10}) != (Color3{}) || AsColor3(color.RGBA{R: 4, G: 5, B: 6, A: 200}) != (Color3{4, 5, 6}) {
		t.Fatalf("AsColor3(RGBA) mismatch")
	}
	if AsColor3(color.Gray{Y: 77}) != (Color3{77, 77, 77}) {
		t.Fatalf("AsColor3(Gray) mismatch")
	}
	_ = AsColor3(color.RGBA64{R: 0x1234, G: 0x5678, B: 0x9abc, A: 0xffff})

	// MonsterUpdateData helpers.
	var nilUD *MonsterUpdateData
	if nilUD.HasAction(ai.ACTION_WAIT) {
		t.Fatalf("nil HasAction != false")
	}
	_ = s.Types.ReadObjectType(&things.Thing{Name: "Mimic"})
	u, ud := makeTestMonster(s, types.Ptf(100, 100))
	u.TypeInd = uint16(s.Types.MimicID())
	copy(ud.DialogPortraitBuf[:], "PortraitX\x00")
	if ud.DialogPortrait() != "PortraitX" {
		t.Fatalf("DialogPortrait = %q", ud.DialogPortrait())
	}
	ud.SetPathStatus(3)
	if ud.Field71&0xff != 3 {
		t.Fatalf("SetPathStatus failed")
	}
	ud.SetAggression(0.5)
	if !u.Sub_5343C0() || u.Nox_xxx_monsterCanAttackAtWill_534390() || u.Sub_534440() {
		t.Fatalf("aggression 0.5 checks failed")
	}
	ud.SetAggression(0.05)
	if !u.Sub_534440() {
		t.Fatalf("aggression 0.05 check failed")
	}

	// Nox_xxx_setNPCColor_4E4A90 (regular & immobile/player).
	cl := Color3{10, 20, 30}
	u.Nox_xxx_setNPCColor_4E4A90(0, &cl)
	u.ObjClass |= object.ClassImmobile
	u.Nox_xxx_setNPCColor_4E4A90(1, &cl)
	u.ObjClass = object.ClassMonster

	// ScriptCancelDialog / ScriptSetDialog / ScriptDialogResult (nil, non-monster, -1 args, valid).
	var nilObj *Object
	nilObj.ScriptCancelDialog()
	nilObj.ScriptSetDialog(1, 2, 3)
	if nilObj.ScriptDialogResult() != 0 {
		t.Fatalf("nil ScriptDialogResult != 0")
	}
	nonMon := &Object{ObjClass: object.ClassFood}
	nonMon.ScriptCancelDialog()
	nonMon.ScriptSetDialog(1, 2, 3)
	if nonMon.ScriptDialogResult() != 0 {
		t.Fatalf("nonMon ScriptDialogResult != 0")
	}
	u.ScriptSetDialog(1, -1, 5) // early return
	u.ScriptSetDialog(2, 10, 20)
	ud.DialogResult = byte(AnswerYes)
	if u.ScriptDialogResult() != AnswerYes || ud.DialogStartFunc != 10 || ud.DialogEndFunc != 20 {
		t.Fatalf("ScriptSetDialog / ScriptDialogResult failed")
	}
	u.ScriptCancelDialog()
	if ud.DialogStartFunc != -1 || ud.DialogEndFunc != -1 {
		t.Fatalf("ScriptCancelDialog failed")
	}

	// MonsterCast: duration spell (non-targeted) + instant spell (targeted).
	s.Spells.byID = map[spell.ID]*SpellDef{
		spell.SPELL_BURN:     {Def: things.Spell{Flags: things.SpellDuration}},
		spell.SPELL_FIREBALL: {Def: things.Spell{Flags: things.SpellTargeted}},
	}
	targ := &Object{PosVec: types.Ptf(300, 300)}
	u.MonsterCast(spell.SPELL_BURN, targ)
	u.ClearActionStack()
	u.MonsterCast(spell.SPELL_FIREBALL, targ)
	u.ClearActionStack()

	// Nox_xxx_monsterResetEnemy_5346F0.
	ud.CurrentEnemy = targ
	u.Nox_xxx_monsterResetEnemy_5346F0()
	if ud.CurrentEnemy != nil {
		t.Fatalf("monsterResetEnemy failed")
	}

	// Nox_xxx_monsterMarkUpdate_4E8020 + SetMonsterStatus / MonsterStatusEnable / MonsterStatusDisable.
	pl0 := s.Players.NewRaw(0)
	pl0.Active = 1
	pl0.PlayerUnit = nil
	pl1 := s.Players.NewRaw(1)
	pl1.Active = 1
	_ = s.Types.ReadObjectType(&things.Thing{Name: "TestPlayer"})
	pUnit := &Object{serverHandle: s.handle, TypeInd: uint16(s.Types.IndByID("TestPlayer")), ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: pl1})}
	pl1.PlayerUnit = pUnit
	_ = s.Types.ReadObjectType(&things.Thing{Name: "Mimic"})
	u.TypeInd = uint16(s.Types.MimicID())
	u.SetMonsterStatus(object.MonStatusMorphed)
	u.MonsterStatusEnable(object.MonStatusInjured)
	// Now make u NOT morphed so IsHostileMimicXxx toggles from false->true or true->false!
	u.Field36 = 0
	u.MonsterStatusDisable(object.MonStatusMorphed)
	u.MonsterStatusEnable(object.MonStatusMorphed)
	// Friendly -> IsHostileMimicXxx true; Field36 bit 0 -> sets Field36 & Field35.
	u.ObjOwner = pUnit
	u.Field36 = 0
	u.Nox_xxx_monsterMarkUpdate_4E8020()
	// Hostile -> IsHostileMimicXxx false; Field36 bit set -> clears Field36 & sets Field35.
	u.ObjOwner = nil
	u.MonsterStatusDisable(object.MonStatusMorphed)
	u.Field36 = 1 << pl1.PlayerInd
	u.Nox_xxx_monsterMarkUpdate_4E8020()

	// SummonSize + Nox_xxx_creatureIsMonitored_500CC0 + Nox_xxx_countControlledCreatures_500D10.
	owner := &Object{serverHandle: s.handle, ObjClass: object.ClassPlayer}
	small := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterSmall), ObjOwner: owner, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	med := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterMedium), ObjOwner: owner, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	large := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterLarge), ObjOwner: owner, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	defSz := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, ObjOwner: owner, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	deadNotMon := &Object{serverHandle: s.handle, TypeInd: uint16(s.Types.MimicID()), ObjClass: object.ClassMonster, ObjFlags: object.FlagDead, ObjOwner: owner, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	nonMonOwned := &Object{serverHandle: s.handle, ObjClass: object.ClassFood, ObjOwner: owner}

	small.Field128 = med
	med.Field128 = large
	large.Field128 = defSz
	defSz.Field128 = deadNotMon
	deadNotMon.Field128 = nonMonOwned
	owner.Field129 = small
	if got := owner.Nox_xxx_countControlledCreatures_500D10(); got != 1+2+4+4 {
		t.Fatalf("countControlledCreatures = %d, want 11", got)
	}
}

func TestDifferentialAIPath(t *testing.T) {
	initTestBlob587000()
	saveEngineFlags(t)
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.AI.Paths.Init(s)
	t.Cleanup(s.AI.Paths.Free)
	s.SetFrame(100)

	if !s.AI.Paths.Valid() {
		t.Fatalf("Paths.Valid() = false after Init")
	}
	n := s.AI.Paths.NewVisitNode()
	if n == nil {
		t.Fatalf("NewVisitNode() = nil")
	}
	s.AI.Paths.ResetVisitNodes()
	s.AI.Paths.ResetIndex()
	if s.AI.Paths.PathFindStatus() != 0 || s.AI.Paths.MapIndexFlags(0, 0) != 0 {
		t.Fatalf("initial PathFindStatus/MapIndexFlags != 0")
	}

	// Points, appendPoint (normal & overflow), swapPoints, MaybeAppendWorkPath, appendWorkPath (empty, fit, truncated w/ EngineShowAI).
	s.AI.Paths.ResetPoints()
	var work [3]types.Pointf
	if got := s.AI.Paths.MaybeAppendWorkPath(work[:]); got != 0 {
		t.Fatalf("empty MaybeAppendWorkPath = %d, want 0", got)
	}
	for i := 0; i < len(s.AI.Paths.points); i++ {
		if !s.AI.Paths.appendPoint(types.Ptf(float32(i), float32(i))) {
			t.Fatalf("appendPoint(%d) failed", i)
		}
	}
	if s.AI.Paths.appendPoint(types.Ptf(999, 999)) {
		t.Fatalf("appendPoint overflow should return false")
	}
	if len(s.AI.Paths.Points()) != len(s.AI.Paths.points) {
		t.Fatalf("Points() len mismatch")
	}
	noxflags.SetEngine(noxflags.EngineShowAI)
	if got := s.AI.Paths.MaybeAppendWorkPath(work[:]); got != len(work)-1 || s.AI.Paths.PathFindStatus() != 1 {
		t.Fatalf("truncated MaybeAppendWorkPath = %d, status=%d", got, s.AI.Paths.PathFindStatus())
	}
	s.AI.Paths.ResetPoints()
	s.AI.Paths.appendPoint(types.Ptf(1, 2))
	s.AI.Paths.appendPoint(types.Ptf(3, 4))
	s.AI.Paths.swapPoints()
	if got := s.AI.Paths.MaybeAppendWorkPath(work[:]); got != 2 || work[0] != types.Ptf(3, 4) {
		t.Fatalf("swapped MaybeAppendWorkPath = %d, work[0]=%v", got, work[0])
	}

	// PreCheckWalls2 / sub50B8E0 / CheckIndexFlags.
	mon, monUD := makeTestMonster(s, types.Ptf(100, 100))
	if !s.AI.Paths.Nox_xxx_pathfind_preCheckWalls2_50B8A0(mon, 5, 5) {
		t.Fatalf("open cell should pass preCheckWalls2")
	}
	s.AI.Paths.MapIndex(5, 5).Flags8 = AIIndexHole
	mon.ObjFlags |= object.FlagAirborne
	if s.AI.Paths.Nox_xxx_pathfind_preCheckWalls2_50B8A0(mon, 5, 5) {
		t.Fatalf("airborne over hole should be blocked")
	}
	mon.ObjFlags &^= object.FlagAirborne
	s.AI.Paths.grid.SetGen(7)
	s.AI.Paths.MapIndex(6, 6).Flags8 = 0x100 // FlagDynamicGround
	s.AI.Paths.MapIndex(6, 6).IndexGen4 = 7
	if s.AI.Paths.Nox_xxx_pathfind_preCheckWalls2_50B8A0(mon, 6, 6) {
		t.Fatalf("dynamic ground obstacle should block")
	}

	// IndexObjects / MaybeIndexObjects / Sub_50B500 / Sub_50B510 / IndexObject (box + circle + skipped + airborne + monster).
	s.AI.Paths.Sub_50B510()
	s.AI.Paths.Sub_50B500()
	boxObj := &Object{
		ObjClass: 0x10008, // Obstacle + 0x10000 expand
		ObjFlags: object.FlagActive,
		PosVec:   types.Ptf(100, 100),
		NewPos:   types.Ptf(100, 100),
		Shape:    Shape{Kind: ShapeKindBox, Box: ShapeBox{W: 20, H: 20}},
	}
	boxObj.Shape.Box.Calc()
	boxObj.UpdateCollider(boxObj.PosVec)
	circObj := &Object{
		ObjClass: 0x10008,
		ObjFlags: object.FlagActive | 0x10,
		PosVec:   types.Ptf(150, 150),
		NewPos:   types.Ptf(150, 150),
		Shape:    makeCircleShape(10),
	}
	circObj.UpdateCollider(circObj.PosVec)
	monIdxObj := &Object{
		ObjClass: 0x2000,
		ObjFlags: object.FlagActive,
		PosVec:   types.Ptf(200, 200),
		NewPos:   types.Ptf(200, 200),
		Shape:    makeCircleShape(10),
	}
	monIdxObj.UpdateCollider(monIdxObj.PosVec)
	skipObj := &Object{ObjClass: object.ClassDoor} // 0x80 skipped
	boxObj.ObjNext = circObj
	circObj.ObjNext = monIdxObj
	monIdxObj.ObjNext = skipObj
	s.Objs.List = boxObj
	s.SetFrame(5)
	s.AI.Paths.MaybeIndexObjects() // < 15 frames since lastFrame=0 -> early return
	s.SetFrame(20)
	s.AI.Paths.MaybeIndexObjects() // runs IndexObjects, sets calculated=true
	s.AI.Paths.MaybeIndexObjects() // calculated=true -> early return

	// Sub50AFA0: Hole, Transporter, Elevator, ElevatorShaft, Static obstacle (0x400000), Door (0x80 skipped), Waypoints.
	holeObj := &Object{ObjClass: object.ClassHole, ObjFlags: object.FlagActive | object.FlagEnabled, NetCode: 101, PosVec: types.Ptf(23*10, 23*10), NewPos: types.Ptf(23*10, 23*10), Shape: makeCircleShape(10)}
	transTarg := &Object{PosVec: types.Ptf(23*15, 23*15)}
	transObj := &Object{ObjClass: object.ClassTransporter, ObjFlags: object.FlagActive | object.FlagEnabled, NetCode: 102, PosVec: types.Ptf(23*11, 23*11), NewPos: types.Ptf(23*11, 23*11), Shape: makeCircleShape(10), UpdateData: unsafe.Pointer(&TransporterUpdateData{Target: transTarg})}
	elevTarg := &Object{PosVec: types.Ptf(23*16, 23*16)}
	elevObj := &Object{ObjClass: object.ClassElevator, ObjFlags: object.FlagActive | object.FlagEnabled, NetCode: 103, PosVec: types.Ptf(23*12, 23*12), NewPos: types.Ptf(23*12, 23*12), Shape: makeCircleShape(10), UpdateData: unsafe.Pointer(&ElevatorUpdateData{Target: elevTarg})}
	shaftObj := &Object{ObjClass: object.ClassElevatorShaft, ObjFlags: object.FlagActive | object.FlagEnabled, NetCode: 104, PosVec: types.Ptf(23*13, 23*13), NewPos: types.Ptf(23*13, 23*13), Shape: makeCircleShape(10), UpdateData: unsafe.Pointer(&ElevatorUpdateData{Target: elevTarg})}
	statObj := &Object{ObjClass: 0x400000, ObjFlags: object.FlagActive, PosVec: types.Ptf(23*14, 23*14), NewPos: types.Ptf(23*14, 23*14), Shape: makeCircleShape(10)}
	statObj.UpdateCollider(statObj.PosVec)
	holeObj.ObjNext = transObj
	transObj.ObjNext = elevObj
	elevObj.ObjNext = shaftObj
	shaftObj.ObjNext = statObj
	statObj.ObjNext = skipObj
	s.Objs.List = holeObj
	s.Map.AddObjectToIndex(holeObj)
	s.Map.AddObjectToIndex(transObj)
	s.Map.AddObjectToIndex(elevObj)
	s.Map.AddObjectToIndex(shaftObj)
	wp := s.NewWaypoint(types.Ptf(23*20, 23*20))
	wp.Flags2 |= 0x80
	t.Cleanup(s.Nox_xxx_waypointDeleteAll_579DD0)
	s.AI.Paths.Sub50AFA0()

	// Sub_50AC20: all branches (no flags, hole missing/no-collide/disabled/enabled, transporter/elevator/shaft missing/no-target/enabled).
	var out [2]uint16
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 0, Y2: 0}, &out) != 0 {
		t.Fatalf("empty cell Sub_50AC20 != 0")
	}
	// Hole without CollideData -> 0.
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 10, Y2: 10}, &out) != 0 {
		t.Fatalf("hole nil CollideData != 0")
	}
	holeObj.CollideData = unsafe.Pointer(&HoleCollideData{X: 23 * 30, Y: 23 * 31})
	holeObj.ObjFlags &^= 0x1000000
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 10, Y2: 10}, &out) != 0 {
		t.Fatalf("hole disabled != 0")
	}
	holeObj.ObjFlags |= 0x1000000
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 10, Y2: 10}, &out) != 1 || out[0] != 30 || out[1] != 31 {
		t.Fatalf("hole enabled Sub_50AC20 = %v", out)
	}
	// Hole flag on empty map cell -> obj == nil -> 0.
	s.AI.Paths.MapIndex(40, 40).Flags8 = AIIndexHole
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 40, Y2: 40}, &out) != 0 {
		t.Fatalf("missing hole obj != 0")
	}
	// Transporter, Elevator, ElevatorShaft.
	transObj.ObjFlags &^= 0x1000000
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 11, Y2: 11}, &out) != 0 {
		t.Fatalf("disabled transporter != 0")
	}
	transObj.ObjFlags |= 0x1000000
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 11, Y2: 11}, &out) != 1 || out[0] != 15 {
		t.Fatalf("enabled transporter = %v", out)
	}
	elevObj.ObjFlags |= 0x1000000
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 12, Y2: 12}, &out) != 1 || out[0] != 16 {
		t.Fatalf("enabled elevator = %v", out)
	}
	shaftObj.ObjFlags |= 0x1000000
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 13, Y2: 13}, &out) != 1 || out[0] != 16 {
		t.Fatalf("enabled shaft = %v", out)
	}
	// Target == nil returns 0.
	elevObj.UpdateDataElevator().Target = nil
	if s.AI.Paths.Sub_50AC20(&AIVisitNode{X0: 12, Y2: 12}, &out) != 0 {
		t.Fatalf("nil elevator target != 0")
	}

	// sub50AEA0 & Sub_50C320: nil node, start!=nil, start==nil (special node & normal node),
	// loop special node (dx^2+dy^2 > 4761 and <= 4761 with wall blocking ray), and all 8 (dx,dy) directions!
	s.AI.Paths.Sub_50C320(mon, nil, nil)
	startPt := types.Ptf(5, 5)
	s.AI.Paths.Sub_50C320(mon, &AIVisitNode{X0: 1, Y2: 1}, &startPt)

	// Cover sub50AEA0 for all 4 flags + no-flag + missing-obj.
	var pOut types.Pointf
	var ncOut uint32
	if s.AI.Paths.sub50AEA0(&AIVisitNode{X0: 0, Y2: 0}, &pOut, &ncOut) {
		t.Fatalf("sub50AEA0 empty cell should be false")
	}
	if s.AI.Paths.sub50AEA0(&AIVisitNode{X0: 40, Y2: 40}, &pOut, &ncOut) {
		t.Fatalf("sub50AEA0 missing obj should be false")
	}
	if !s.AI.Paths.sub50AEA0(&AIVisitNode{X0: 10, Y2: 10}, &pOut, &ncOut) ||
		!s.AI.Paths.sub50AEA0(&AIVisitNode{X0: 11, Y2: 11}, &pOut, &ncOut) ||
		!s.AI.Paths.sub50AEA0(&AIVisitNode{X0: 12, Y2: 12}, &pOut, &ncOut) ||
		!s.AI.Paths.sub50AEA0(&AIVisitNode{X0: 13, Y2: 13}, &pOut, &ncOut) {
		t.Fatalf("sub50AEA0 expected true for hole/trans/elev/shaft")
	}

	// Build a wall definition & blocking wall at (11,11) so MapTraceRayAt fails between (10,10) and (12,12) for the <=4761 branch!
	s.Walls.ResetDefs()
	s.Walls.defs[0].Flags32 = 1
	s.Walls.defsCnt = 1
	wb := s.Walls.CreateAtGrid(image.Pt(11, 11))
	wb.Tile1 = 0
	wb.Dir0 = byte(WallDirCross)

	// Chain nodes covering:
	// head: special hole (10,10) -> Field535[0]
	// next1: special elev (12,12) with wall between (10,10) and (12,12) -> !MapTraceRayAt -> Field535[1]
	// next2: far special trans (11,11) -> wait, jump to (100,100) then back to (11,11) so dx^2+dy^2 > 4761 -> Field535[2]
	// plus all 8 (dx, dy) combos: (-1,+1), (-1,-1), (-1,0), (0,+1), (0,-1), (+1,-1), (+1,0), (+1,+1).
	nodes := []AIVisitNode{
		{X0: 10, Y2: 10, Flags12: 0x2}, // head special
		{X0: 12, Y2: 12, Flags12: 0x2}, // close special blocked by wall
		{X0: 100, Y2: 100},             // dx>0, dy>0
		{X0: 11, Y2: 11, Flags12: 0x2}, // far special (dx^2+dy^2 > 4761)
		{X0: 10, Y2: 12},               // dx<0, dy>0
		{X0: 9, Y2: 11},                // dx<0, dy<0
		{X0: 8, Y2: 11},                // dx<0, dy==0
		{X0: 8, Y2: 12},                // dx==0, dy>0
		{X0: 8, Y2: 11},                // dx==0, dy<0
		{X0: 9, Y2: 10},                // dx>0, dy<0
		{X0: 10, Y2: 10},               // dx>0, dy==0
	}
	for i := 0; i < len(nodes)-1; i++ {
		nodes[i].Field4 = &nodes[i+1]
	}
	monUD.Field543_0 = 0
	s.AI.Paths.Sub_50C320(mon, &nodes[0], nil)
	if monUD.Field543_0 != 3 {
		t.Fatalf("Sub_50C320 Field543_0 = %d, want 3", monUD.Field543_0)
	}
	// Normal head node (Flags12 == 0).
	s.AI.Paths.Sub_50C320(mon, &AIVisitNode{X0: 5, Y2: 5}, nil)

	// HasNoEnemiesAround: without enemy -> true, with enemy -> false.
	if !s.AI.Paths.HasNoEnemiesAround(mon, 25, 25) {
		t.Fatalf("HasNoEnemiesAround empty should be true")
	}
	_ = s.Types.ReadObjectType(&things.Thing{Name: "TestPlayer"})
	en := &Object{
		serverHandle: s.handle,
		TypeInd:      uint16(s.Types.IndByID("TestPlayer")),
		ObjClass:     object.ClassPlayer,
		ObjFlags:     object.FlagActive,
		PosVec:       types.Ptf(25*23+11.5, 25*23+11.5),
		NewPos:       types.Ptf(25*23+11.5, 25*23+11.5),
		Shape:        makeCircleShape(10),
		UpdateData:   unsafe.Pointer(&PlayerUpdateData{Player: &Player{}}),
	}
	s.Map.AddObjectToIndex(en)
	if s.AI.Paths.HasNoEnemiesAround(mon, 25, 25) {
		t.Fatalf("HasNoEnemiesAround with enemy should be false")
	}
}
