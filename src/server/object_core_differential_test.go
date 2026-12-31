package server

import (
	"image/color"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestDifferentialObjectHelpersAndLists(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Teams.Reset()
	s.Players.ResetAll()
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.NetSendPacketXxx = func(int, []byte, int, int, int) int { return 0 }

	// ToObject, toObjectC, asObjectP, GetUnitNetCode.
	if ToObject(nil) != nil || toObjectC(nil) != nil {
		t.Fatalf("ToObject/toObjectC(nil) != nil")
	}
	var nilObj *Object
	if nilObj.SObj() != nil || nilObj.Server() != nil || nilObj.SetExt() != nil || nilObj.GetExt() != nil {
		t.Fatalf("nil Object base methods failed")
	}
	if s.GetUnitNetCode(nil) != 0 {
		t.Fatalf("GetUnitNetCode(nil) != 0")
	}
	oNet := &Object{NetCode: 0x8000}
	if s.GetUnitNetCode(oNet) != 0 {
		t.Fatalf("GetUnitNetCode(NetCode>=0x8000) != 0")
	}
	oNet.NetCode = 5
	oNet.Extent = 0x8000
	if s.GetUnitNetCode(oNet) != 0 {
		t.Fatalf("GetUnitNetCode(Extent>=0x8000) != 0")
	}
	oNet.Extent = 12
	if s.GetUnitNetCode(oNet) != 5 {
		t.Fatalf("GetUnitNetCode normal = %d, want 5", s.GetUnitNetCode(oNet))
	}
	oNet.ObjClass = object.ClassImmobile
	if s.GetUnitNetCode(oNet) != (12 | 0x8000) {
		t.Fatalf("GetUnitNetCode immobile = %#x", s.GetUnitNetCode(oNet))
	}
	if toObjectC(oNet) != oNet.CObj() || asObjectP(oNet.CObj()) != oNet {
		t.Fatalf("toObjectC / asObjectP mismatch")
	}

	// Init(N) + ScriptIDs + First/GetAndZeroObjects/SetObjects/AllObjects/AllNonMissiles/AllMissiles.
	s.Objs.Init(32)
	t.Cleanup(s.Objs.FreeObjects)

	s.Objs.SetFirstObjectScriptID(0)
	s.Objs.ResetObjectScriptIDs()
	if s.Objs.LastObjectScriptID() != defaultFirstObjectScriptID {
		t.Fatalf("ResetObjectScriptIDs default = %d", s.Objs.LastObjectScriptID())
	}
	s.Objs.SetFirstObjectScriptID(500)
	s.Objs.ResetObjectScriptIDs()
	if s.Objs.LastObjectScriptID() != 500 || s.Objs.NextObjectScriptID() != 500 || s.Objs.LastObjectScriptID() != 501 {
		t.Fatalf("ScriptID sequence mismatch")
	}

	// NewObject with all data blocks (Health, Init, Collide, Use, Update, Create, Simple, Immobile, EditData).
	var createCalled bool
	const (
		cKey   = "__core_create__"
		iKey   = "__core_init__"
		colKey = "__core_col__"
		uKey   = "__core_use__"
		updKey = "__core_upd__"
		mgKey  = "__core_mg__"
	)
	t.Cleanup(func() {
		delete(createFuncs, cKey)
		delete(initFuncs, iKey)
		delete(collideFuncs, colKey)
		delete(useFuncs, uKey)
		delete(updateFuncs, updKey)
		delete(updateFuncs, mgKey)
	})
	RegisterObjectCreate(cKey, NewCreate(cKey, func(*Object) { createCalled = true }))
	RegisterObjectInit(iKey, NewInit(iKey, func(*Object) {}), 8)
	RegisterObjectCollide(colKey, NewCollide(colKey, func(*Object, *Object, *types.Pointf) int { return 1 }), 8)
	RegisterObjectUse(uKey, NewUse(uKey, func(*Object, *Object) bool { return true }), 8)
	RegisterObjectUpdate(updKey, NewUpdate(updKey, func(*Object) {}), 8)
	RegisterObjectUpdate(mgKey, nil, unsafe.Sizeof(MonsterGenUpdateData{}))

	hp := 100
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:      "FullObj",
		Class:     []things.Class{"SIMPLE"},
		Health:    &hp,
		Extent:    things.Circle{R: 10},
		OnCreate:  &things.ProcFunc{Name: cKey},
		OnInit:    &things.ProcFunc{Name: iKey},
		OnCollide: &things.ProcFunc{Name: colKey},
		OnUse:     &things.ProcFunc{Name: uKey},
		OnUpdate:  &things.ProcFunc{Name: updKey},
	}); err != nil {
		t.Fatalf("ReadObjectType(FullObj): %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:  "ImmObj",
		Class: []things.Class{"IMMOBILE"},
	}); err != nil {
		t.Fatalf("ReadObjectType(ImmObj): %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     "MonGenObj",
		Class:    []things.Class{"MONSTERGENERATOR"},
		OnUpdate: &things.ProcFunc{Name: mgKey},
	}); err != nil {
		t.Fatalf("ReadObjectType(MonGenObj): %v", err)
	}

	if s.NewObjectByTypeInd(9999) != nil || s.NewObjectByTypeID("NoSuch") != nil {
		t.Fatalf("NewObjectByType missing should return nil")
	}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag23)
	full := s.NewObjectByTypeID("FullObj")
	if full == nil || !createCalled || full.Field189 == nil {
		t.Fatalf("NewObjectByTypeID(FullObj) failed")
	}
	// Set ext, IDPtr, ScriptVars, Inventory item so FreeObject hits every cleanup branch!
	full.SetDisplayName("MyFull", color.RGBA{1, 2, 3, 255})
	if full.DisplayName() != "MyFull" || nilObj.DisplayName() != "" {
		t.Fatalf("DisplayName mismatch")
	}
	s.SendIncomingExt(0)
	// Existing ext hit via both SetExt and GetExt.
	if full.SetExt() != full.GetExt() {
		t.Fatalf("SetExt != GetExt")
	}
	// GetExt on fresh object without ext creates it; bogus objectHandle panics in getExt.
	imm := s.NewObjectByTypeInd(s.Types.IndByID("ImmObj"))
	if imm.GetExt() == nil {
		t.Fatalf("GetExt on fresh object returned nil")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatalf("expected bogus objectHandle to panic in getExt")
			}
		}()
		bad := &Object{serverHandle: s.handle, objectHandle: 99999}
		_ = bad.GetExt()
	}()

	var sv [4]uint32
	full.ScriptVars = unsafe.Pointer(&sv[0])
	*full.ScriptVarPtr(2) = 77
	if *full.ScriptVarPtr(2) != 77 || nilObj.ScriptVarPtr(0) != nil {
		t.Fatalf("ScriptVarPtr mismatch")
	}
	idStr, freeID := alloc.CString("map:FullID")
	defer freeID()
	full.IDPtr = unsafe.Pointer(idStr)

	invItem := s.NewObjectByTypeID("ImmObj")
	invID, freeInvID := alloc.CString("InvItemID")
	defer freeInvID()
	invItem.IDPtr = unsafe.Pointer(invID)
	full.InvFirstItem = invItem
	invItem.InvHolder = full

	// MonsterGenerator with spawned child so FreeObject recurses into MonsterGenerator children.
	mg := s.NewObjectByTypeID("MonGenObj")
	mgChild := s.NewObjectByTypeID("ImmObj")
	mg.UpdateDataMonsterGen().Field0[0] = mgChild

	// List, MissileList, Pending, UpdatableList, QueueAction, PendingByScriptID, ObjectsClearPending, AttachPending.
	s.Objs.SetObjects(full)
	if s.Objs.First() != full {
		t.Fatalf("SetObjects/First mismatch")
	}
	miss := s.NewObjectByTypeID("ImmObj")
	miss.ObjClass = object.ClassMissile
	s.Objs.MissileList = miss
	if len(s.Objs.AllObjects()) != 2 || len(s.Objs.AllNonMissiles()) != 1 || len(s.Objs.AllMissiles()) != 1 {
		t.Fatalf("AllObjects/AllNonMissiles/AllMissiles mismatch")
	}
	if s.Objs.GetAndZeroObjects() != full || s.Objs.First() != nil {
		t.Fatalf("GetAndZeroObjects mismatch")
	}
	s.Objs.SetObjects(full)

	// UpdatableList: add three, remove middle (prev!=nil && next!=nil), head (prev==nil), tail, and non-updatable.
	u3 := s.NewObjectByTypeID("ImmObj")
	s.Objs.AddToUpdatable(full)
	s.Objs.AddToUpdatable(imm)
	s.Objs.AddToUpdatable(u3)
	s.Objs.RemoveFromUpdatable(imm)  // middle (prev != nil && next != nil)
	s.Objs.RemoveFromUpdatable(u3)   // head (prev == nil)
	s.Objs.RemoveFromUpdatable(full) // last
	s.Objs.RemoveFromUpdatable(imm)  // already not updatable

	// GetObjectByInd / GetObjectByID (in List, in Inventory, in Pending, missing).
	full.Extent = 55
	if s.Objs.GetObjectByInd(55) != full || s.Objs.GetObjectByInd(999) != nil {
		t.Fatalf("GetObjectByInd mismatch")
	}
	pend1 := s.NewObjectByTypeID("ImmObj")
	pend1.ScriptIDVal = 111
	pend2 := s.NewObjectByTypeID("ImmObj")
	pend2.ScriptIDVal = 222
	pID, freePID := alloc.CString("PendID")
	defer freePID()
	pend2.IDPtr = unsafe.Pointer(pID)
	pend1.ObjNext = pend2
	s.Objs.Pending = pend1
	if len(s.Objs.getPending()) != 2 {
		t.Fatalf("getPending len != 2")
	}
	if s.Objs.GetObjectByID("FullID") != full || s.Objs.GetObjectByID("InvItemID") != invItem ||
		s.Objs.GetObjectByID("PendID") != pend2 || s.Objs.GetObjectByID("MissingID") != nil {
		t.Fatalf("GetObjectByID mismatch")
	}
	if s.Objs.PendingByScriptID(222) != pend2 || s.Objs.PendingByScriptID(999) != nil {
		t.Fatalf("PendingByScriptID mismatch")
	}

	// AttachPending: Elevator + Shaft, Transporter + Target.
	elev := &Object{ObjClass: object.ClassElevator, Extent: 10, UpdateData: unsafe.Pointer(&ElevatorUpdateData{Field_2: 11})}
	shaft := &Object{ObjClass: object.ClassElevatorShaft, Extent: 11, UpdateData: unsafe.Pointer(&ElevatorUpdateData{})}
	tr1 := &Object{ObjClass: object.ClassTransporter, Extent: 20, UpdateData: unsafe.Pointer(&TransporterUpdateData{Extent: 21})}
	tr2 := &Object{ObjClass: object.ClassTransporter, Extent: 21, UpdateData: unsafe.Pointer(&TransporterUpdateData{})}
	elev.ObjNext = shaft
	shaft.ObjNext = tr1
	tr1.ObjNext = tr2
	s.Objs.Pending = elev
	s.AttachPending()
	if elev.UpdateDataElevator().Target != shaft || shaft.UpdateDataElevator().Target != elev ||
		(*TransporterUpdateData)(tr1.UpdateData).Target != tr2 {
		t.Fatalf("AttachPending mismatch")
	}

	s.Objs.Pending = pend1
	s.Objs.ObjectsClearPending()
	if s.Objs.Pending != nil {
		t.Fatalf("ObjectsClearPending did not clear Pending")
	}

	// QueueAction.
	s.Objs.QueueAction(func() {})
	if len(s.Objs.PendingActions) != 1 {
		t.Fatalf("QueueAction failed")
	}

	// FreeObject on full (with invItem, IDPtr, HealthData, ScriptVars, Field189, InitData, CollideData, UseData, UpdateData, ext) and mg (with child).
	s.Objs.FreeObject(full)
	s.Objs.FreeObject(mg)
}

func TestDifferentialObjectAccessorsAndCallbacks(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.Teams.Reset()
	s.Players.ResetAll()
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.NetSendPacketXxx = func(int, []byte, int, int, int) int { return 0 }

	var nilObj *Object
	// Nil receiver coverage across all getters.
	if nilObj.ScriptID() != 0 || nilObj.ObjScriptID() != 0 || nilObj.ID() != "" || nilObj.EqualID("a") ||
		nilObj.ObjectTypeC() != nil || nilObj.Next() != nil || nilObj.Prev() != nil ||
		nilObj.FirstItem() != nil || nilObj.NextItem() != nil || nilObj.CountInventory(nil) != 0 ||
		nilObj.CountInventoryWithType(0) != 0 || nilObj.String() != "Object(<nil>)" ||
		nilObj.Pos() != (types.Pointf{}) || nilObj.Vel() != (types.Pointf{}) || nilObj.Force() != (types.Pointf{}) ||
		nilObj.Class() != 0 || nilObj.SubClass() != 0 || nilObj.Flags() != 0 || nilObj.IsEnabled() ||
		nilObj.Dir1() != 0 || nilObj.Dir2() != 0 || nilObj.Owner() != nil || nilObj.ControllingPlayer() != nil ||
		nilObj.TeamPtr() != nil || nilObj.HasTeam() || nilObj.Team() != nil ||
		nilObj.Speed() != 0 || nilObj.CurrentSpeed() != 0 || nilObj.BaseSpeed() != 0 ||
		nilObj.Strength() != 0 || nilObj.HasEnchant(0) || nilObj.EnchantDur(0) != 0 || nilObj.EnchantPower(0) != 0 ||
		nilObj.HasOwner(nil) || nilObj.FindOwnerChainPlayer() != nil || nilObj.dump() != nil {
		t.Fatalf("nil Object getters failed")
	}
	if cur, max := nilObj.Health(); cur != 0 || max != 0 {
		t.Fatalf("nil Health != 0,0")
	}
	if cur, max := nilObj.Mana(); cur != 0 || max != 0 {
		t.Fatalf("nil Mana != 0,0")
	}
	nilObj.SetShopText("hi")

	// Inventory, Equipment, HasItem, HasEquipment, CountInventory, CountInventoryWithType.
	holder := &Object{serverHandle: s.handle, Extent: 77, ObjClass: object.ClassPlayer, ObjFlags: object.FlagEnabled}
	it1 := &Object{serverHandle: s.handle, TypeInd: 10, InvHolder: holder, ObjFlags: object.FlagEquipped}
	it2 := &Object{serverHandle: s.handle, TypeInd: 20, InvHolder: holder, ObjFlags: object.FlagDestroyed}
	it3 := &Object{serverHandle: s.handle, TypeInd: 10, InvHolder: holder}
	notHeld := &Object{InvHolder: holder}
	it1.InvNextItem = it2
	it2.InvNextItem = it3
	holder.InvFirstItem = it1

	if !holder.HasItem(it3) || holder.HasItem(notHeld) || holder.HasItem(nil) {
		t.Fatalf("HasItem mismatch")
	}
	if !holder.HasEquipment(it1) || holder.HasEquipment(it3) || holder.HasEquipment(notHeld) {
		t.Fatalf("HasEquipment mismatch")
	}
	if holder.CountInventoryWithType(0) != 2 || holder.CountInventoryWithType(10) != 2 || holder.CountInventoryWithType(20) != 0 {
		t.Fatalf("CountInventoryWithType mismatch")
	}
	if len(holder.Inventory()) != 3 || len(holder.Equipment()) != 1 {
		t.Fatalf("Inventory/Equipment len mismatch")
	}

	// String formatting with player, ID, extent, type.
	pl := s.Players.NewRaw(0)
	pl.Active = 1
	pl.SetName("Hero")
	pl.PlayerUnit = holder
	_ = s.Types.ReadObjectType(&things.Thing{Name: "PlayerT"})
	holder.TypeInd = uint16(s.Types.IndByID("PlayerT"))
	if !strings.Contains(holder.String(), "Hero") || !strings.Contains(holder.String(), "PlayerT") {
		t.Fatalf("holder.String() = %q", holder.String())
	}
	idC, freeIDC := alloc.CString("MyID")
	defer freeIDC()
	holder.IDPtr = unsafe.Pointer(idC)
	if !strings.Contains(holder.String(), "MyID") {
		t.Fatalf("holder with ID String() = %q", holder.String())
	}
	holder.ObjPrev = it1
	if holder.Prev() != it1 {
		t.Fatalf("Prev() mismatch")
	}

	// Class/SubClass helpers, Flags, Movable, Z, Dir, Push, LookAt, Sub548600, Speed, Regen, Team, MarshalJSON.
	holder.FlagsEnable(object.FlagActive)
	holder.FlagsDisable(object.FlagActive)
	if !holder.IsEnabled() || !holder.IsMovable() {
		t.Fatalf("IsEnabled/IsMovable failed")
	}
	holder.ObjFlags |= object.FlagNotMovableMask
	if holder.IsMovable() {
		t.Fatalf("FlagNotMovableMask should make IsMovable false")
	}
	holder.ZVal = 5
	if holder.Z() != 5 {
		t.Fatalf("Z mismatch")
	}
	holder.Mass = 2
	holder.PosVec = types.Ptf(10, 10)
	holder.Push(types.Ptf(0, 10), 4)
	holder.PushTo(types.Ptf(1, 2))
	holder.LookAt(types.Ptf(20, 10))
	holder.LookWithAngle(90)
	holder.LookAtObject(nil)
	holder.LookAtObject(&Object{PosVec: types.Ptf(10, 20)})
	holder.Sub548600(types.Ptf(4, 6))
	holder.SetBaseSpeed(7.5)
	holder.SpeedCur = 6.5
	if holder.Speed() != 6.5 || holder.CurrentSpeed() != 6.5 || holder.BaseSpeed() != 7.5 {
		t.Fatalf("Speed accessors mismatch")
	}
	holder.SetHealthRegenToMaxDur(time.Second)
	holder.SetHealthRegenPerFrame(0.5)
	holder.ScriptIDVal = 42
	if holder.ScriptID() != 42 || holder.ObjScriptID() != 42 {
		t.Fatalf("ScriptID mismatch")
	}
	holder.AllMask140()

	// Class-specific SubClass helpers.
	mon := &Object{serverHandle: s.handle, ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterNPC)}
	arm := &Object{ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorShield)}
	wep := &Object{ObjClass: object.ClassWeapon, ObjSubClass: object.SubClass(object.WeaponStaff)}
	oth := &Object{ObjClass: object.ClassImmobile}
	if mon.MonsterClass() == 0 || arm.MonsterClass() != 0 ||
		arm.ArmorClass() == 0 || mon.ArmorClass() != 0 ||
		wep.WeaponClass() == 0 || mon.WeaponClass() != 0 ||
		mon.OtherClass() == 0 || oth.OtherClass() != 0 {
		t.Fatalf("MonsterClass/ArmorClass/WeaponClass/OtherClass mismatch")
	}

	// InitData* & UpdateData* & UseData* (including dead ptr panics & wrong class panics).
	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("expected %s to panic", name)
			}
		}()
		fn()
	}
	var modInit ModifierInitData
	var glyInit GlyphInitData
	var gldInit GoldInitData
	var shpInit ShopkeeperInitData
	dObj := &Object{InitData: unsafe.Pointer(&modInit)}
	if dObj.InitDataModifier() != &modInit {
		t.Fatalf("InitDataModifier mismatch")
	}
	dObj.InitData = unsafe.Pointer(&glyInit)
	if dObj.InitDataGlyph() != &glyInit {
		t.Fatalf("InitDataGlyph mismatch")
	}
	dObj.InitData = unsafe.Pointer(&gldInit)
	if dObj.InitDataGold() != &gldInit {
		t.Fatalf("InitDataGold mismatch")
	}
	dObj.InitData = unsafe.Pointer(&shpInit)
	if dObj.InitDataShopkeeper() != &shpInit {
		t.Fatalf("InitDataShopkeeper mismatch")
	}
	dObj.InitData = unsafe.Pointer(uintptr(alloc.DeadWord))
	mustPanic("dead InitData", func() { _ = dObj.InitDataGold() })

	mustPanic("UpdateDataPlayer non-player", func() { _ = mon.UpdateDataPlayer() })
	mustPanic("UpdateDataMonster non-monster", func() { _ = holder.UpdateDataMonster() })
	mustPanic("UpdateDataMonsterGen non-mg", func() { _ = holder.UpdateDataMonsterGen() })
	mustPanic("UpdateDataObelisk non-immobile", func() { _ = holder.UpdateDataObelisk() })
	mustPanic("UpdateDataObelisk non-obelisk", func() { _ = oth.UpdateDataObelisk() })
	holder.UpdateData = unsafe.Pointer(uintptr(alloc.DeadWord))
	mustPanic("dead UpdateData", func() { _ = holder.UpdateDataPlayer() })
	holder.UpdateData = nil

	// UseData* wrappers.
	cu, _ := alloc.New(ConsumeUseData{Value: 1})
	dObj.SetUse(nil, cu)
	_ = dObj.UseDataConsume()
	pu, _ := alloc.New(PotionUseData{Value: 2})
	dObj.SetUse(nil, pu)
	_ = dObj.UseDataPotion()
	castU, _ := alloc.New(CastUseData{Spell: 3})
	dObj.SetUse(nil, castU)
	_ = dObj.UseDataCast()
	encU, _ := alloc.New(EnchantUseData{Enchant: 4})
	dObj.SetUse(nil, encU)
	_ = dObj.UseDataEnchant()
	srU, _ := alloc.New(SpellRewardUseData{Spell: 5})
	dObj.SetUse(nil, srU)
	_ = dObj.UseDataSpellReward()
	arU, _ := alloc.New(AbilityRewardUseData{Ability: 6})
	dObj.SetUse(nil, arU)
	_ = dObj.UseDataAbilityReward()
	fgU, _ := alloc.New(FieldGuideUseData{})
	dObj.SetUse(nil, fgU)
	_ = dObj.UseDataFieldGuide()
	dObj.UseData.Free()

	// Health, Mana (player nil/valid, obelisk nil/low/high, other), Strength/SetStrength (player, NPC, non-NPC monster, other).
	if cur, max := holder.Health(); cur != 0 || max != 0 {
		t.Fatalf("nil HealthData expected 0,0")
	}
	holder.HealthData = &HealthData{Cur: 40, Max: 80}
	if cur, max := holder.Health(); cur != 40 || max != 80 {
		t.Fatalf("Health = %d,%d", cur, max)
	}
	if cur, max := holder.Mana(); cur != 0 || max != 0 {
		t.Fatalf("nil player UpdateData Mana != 0,0")
	}
	pUD := &PlayerUpdateData{Player: pl, ManaCur: 30, ManaMax: 100}
	holder.UpdateData = unsafe.Pointer(pUD)
	if cur, max := holder.Mana(); cur != 30 || max != 100 {
		t.Fatalf("player Mana = %d,%d", cur, max)
	}
	ob := &Object{ObjClass: object.ClassImmobile, ObjSubClass: object.SubClass(object.OtherVisibleObelisk)}
	if cur, max := ob.Mana(); cur != 0 || max != 0 {
		t.Fatalf("nil obelisk Mana != 0,0")
	}
	obUD := &ObeliskUpdateData{Mana: 75}
	ob.UpdateData = unsafe.Pointer(obUD)
	if cur, max := ob.Mana(); cur != 75 || max != 75 {
		t.Fatalf("high obelisk Mana = %d,%d", cur, max)
	}
	if cur, max := mon.Mana(); cur != 0 || max != 0 {
		t.Fatalf("monster Mana != 0,0")
	}

	holder.SetStrength(55)
	if holder.Strength() != 55 {
		t.Fatalf("player Strength = %d, want 55", holder.Strength())
	}
	monUD := &MonsterUpdateData{}
	mon.UpdateData = unsafe.Pointer(monUD)
	mon.SetStrength(42)
	if mon.Strength() != 42 {
		t.Fatalf("NPC Strength = %d, want 42", mon.Strength())
	}
	mon.ObjSubClass = 0
	if mon.Strength() != 30 {
		t.Fatalf("non-NPC monster Strength = %d, want 30", mon.Strength())
	}
	if oth.Strength() != 0 {
		t.Fatalf("other Strength != 0")
	}

	// EnchantDur / EnchantPower, Aggression / RetreatLevel / RegroupLevel (monster & non-monster), SetDialogPortrait, UpdateCollider(Center), MakeUnseen.
	holder.BuffsDur[2] = 99
	if holder.EnchantDur(2) != 99 || holder.EnchantPower(2) != 99 {
		t.Fatalf("EnchantDur/Power mismatch")
	}
	if holder.Aggression() != 0 || holder.RetreatLevel() != 0 || holder.RegroupLevel() != 0 {
		t.Fatalf("non-monster AI getters != 0")
	}
	mon.SetAggression(0.8)
	mon.SetRetreatLevel(0.25)
	mon.SetRegroupLevel(0.6)
	if mon.Aggression() != 0.8 || mon.RetreatLevel() != 0.25 || mon.RegroupLevel() != 0.6 {
		t.Fatalf("monster AI getters mismatch")
	}
	holder.SetDialogPortrait("ignore")
	mon.SetDialogPortrait("MyPort")
	if monUD.DialogPortrait() != "MyPort" {
		t.Fatalf("SetDialogPortrait = %q", monUD.DialogPortrait())
	}
	oth.Shape.Kind = ShapeKindCenter
	oth.UpdateCollider(types.Ptf(5, 6))
	oth.MakeUnseen()

	// All Call* methods (both nil and non-nil callbacks).
	cbObj := &Object{serverHandle: s.handle}
	cbObj.CallInit()
	cbObj.CallUpdate()
	if cbObj.CallCollideRaw(nil, nil) != 0 || cbObj.CallDamage(nil, nil, 5, 0) ||
		cbObj.CallDamageRaw(nil, nil, 5, 0) != 0 || cbObj.CallDamageSound(nil) != 0 ||
		cbObj.CallDrop(nil, types.Pointf{}) || cbObj.CallUse(nil) || cbObj.CallXferRaw(nil) != 0 ||
		cbObj.CallXfer(nil) == nil {
		t.Fatalf("nil callbacks unexpected results")
	}
	cbObj.CallCollide(0, 0)
	cbObj.CallDeath()
	var defPickCalled bool
	s.Objs.DefaultPickup = func(*Object, *Object, int, int) bool { defPickCalled = true; return true }
	if !cbObj.CallPickup(holder, 1, 2) || !defPickCalled {
		t.Fatalf("DefaultPickup not invoked")
	}
	var initHit, updHit, colHit, dieHit bool
	cbObj.Init = NewInit("cb_i", func(*Object) { initHit = true })
	cbObj.Update = NewUpdate("cb_u", func(*Object) { updHit = true })
	cbObj.Collide = NewCollide("cb_c", func(*Object, *Object, *types.Pointf) int { colHit = true; return 3 })
	cbObj.Damage = NewDamage("cb_d", func(*Object, *Object, *Object, int, object.DamageType) int { return 4 })
	cbObj.DamageSound = NewDamageSound("cb_ds", func(*Object, *Object) int { return 5 })
	cbObj.Death = NewDeath("cb_die", func(*Object) { dieHit = true })
	cbObj.Drop = NewDrop("cb_drp", func(*Object, *Object, types.Pointf) bool { return true })
	cbObj.Use = NewUse("cb_use", func(*Object, *Object) bool { return true })
	cbObj.Xfer = NewXfer("cb_xfr", func(*Object, unsafe.Pointer) int { return 1 })
	cbObj.SetPickup(NewPickup("cb_pck", func(*Object, *Object, int, int) bool { return true }))

	cbObj.CallInit()
	cbObj.CallUpdate()
	if cbObj.CallCollideRaw(nil, nil) != 3 || !initHit || !updHit || !colHit {
		t.Fatalf("CallInit/Update/CollideRaw mismatch")
	}
	cbObj.CallCollide(0, 0)
	if !cbObj.CallPickup(holder, 1, 2) || !cbObj.CallDamage(holder, nil, 1, 0) ||
		cbObj.CallDamageRaw(holder, nil, 1, 0) != 4 || cbObj.CallDamageSound(holder) != 5 ||
		!holder.CallDrop(cbObj, types.Pointf{}) || !cbObj.CallUse(holder) || cbObj.CallXfer(nil) != nil {
		t.Fatalf("non-nil Call* mismatch")
	}
	cbObj.CallDeath()
	if !dieHit {
		t.Fatalf("CallDeath did not fire")
	}

	// DestroyChat, ZombieStayDown, IsLocked, Lock, SetColor (monster & player panic), SetShopText, Sub5346D0.
	holder.DestroyChat()
	mon.ZombieStayDown()
	doorObj := &Object{serverHandle: s.handle, ObjClass: object.ClassDoor, UpdateData: unsafe.Pointer(&DoorUpdateData{})}
	if doorObj.IsLocked() {
		t.Fatalf("unlocked door IsLocked=true")
	}
	doorObj.Lock(true)
	if !doorObj.IsLocked() {
		t.Fatalf("Lock(true) failed")
	}
	doorObj.Lock(false)
	if doorObj.IsLocked() {
		t.Fatalf("Lock(false) failed")
	}
	holder.Lock(true) // non-door no-op

	mon.TypeInd = uint16(s.Types.IndByID("PlayerT"))
	mon.SetColor(0, color.RGBA{10, 20, 30, 255})
	mustPanic("SetColor(player)", func() { holder.SetColor(0, color.White) })
	holder.SetShopText("ignore")
	mon.SetShopText("ignore_not_shopkeeper")
	mon.ObjSubClass = object.SubClass(object.MonsterShopkeeper)
	mon.InitData = unsafe.Pointer(&shpInit)
	mon.SetShopText("ShopHi")
	mon.Sub5346D0()

	// Team & MarshalJSON (with Team, Inventory, Equipment, Owned516).
	tm := s.Teams.Create(1)
	holder.TeamVal.ID = tm.ID()
	holder.Field129 = mon
	if holder.Team() != tm || len(holder.GetOwned516()) != 1 {
		t.Fatalf("Team/GetOwned516 mismatch")
	}
	if jb, err := holder.MarshalJSON(); err != nil || len(jb) == 0 {
		t.Fatalf("Object.MarshalJSON failed: %v", err)
	}
}

func TestDifferentialObjectVisibilityHostilityAndWorldOps(t *testing.T) {
	saveGameFlags(t)
	s := newTestServer(t)
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Players.ResetAll()
	s.Teams.Reset()
	s.NetSendPacketXxx = func(int, []byte, int, int, int) int { return 0 }

	for _, name := range []string{
		"PlayerT", "MonT", "Hecubah", "Necromancer", "Pixie", "Polyp",
		"FishSmall", "FishBig", "Rat", "GreenFrog", "CarnivorousPlant",
		"Mimic", "Zombie", "VileZombie", "WillOWisp",
	} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", name, err)
		}
	}
	ind := func(name string) uint16 { return uint16(s.Types.IndByID(name)) }

	// Type predicates (including nil).
	if s.IsFish(nil) || s.IsRat(nil) || s.IsFrog(nil) || s.IsPlant(nil) || s.IsMimic(nil) || s.IsZombie(nil) {
		t.Fatalf("nil predicates should be false")
	}
	if !s.IsFish(&Object{TypeInd: ind("FishBig")}) || !s.IsRat(&Object{TypeInd: ind("Rat")}) ||
		!s.IsFrog(&Object{TypeInd: ind("GreenFrog")}) || !s.IsPlant(&Object{TypeInd: ind("CarnivorousPlant")}) ||
		!s.IsMimic(&Object{TypeInd: ind("Mimic")}) || !s.IsZombie(&Object{TypeInd: ind("VileZombie")}) {
		t.Fatalf("type predicates failed")
	}

	// CanSee / CanSeeDir / obj.CanSee.
	viewer := &Object{serverHandle: s.handle, TypeInd: ind("PlayerT"), ObjClass: object.ClassPlayer, PosVec: types.Ptf(100, 100), Direction1: 0}
	target := &Object{serverHandle: s.handle, TypeInd: ind("PlayerT"), ObjClass: object.ClassPlayer, PosVec: types.Ptf(150, 100)}
	if !s.CanSeeDir(viewer, target) {
		t.Fatalf("CanSeeDir clear should be true")
	}
	viewer.Buffs |= 1 << ENCHANT_BLINDED
	if s.CanSeeDir(viewer, target) {
		t.Fatalf("CanSeeDir blinded should be false")
	}
	viewer.Buffs &^= 1 << ENCHANT_BLINDED

	// Invisible target checks: quest Hecubah, non-quest infravision, pixie with infravision owner, moving target, bomber + tread lightly.
	target.Buffs |= 1 << ENCHANT_INVISIBLE
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	hec := &Object{serverHandle: s.handle, TypeInd: ind("Hecubah")}
	if !s.CanSee(hec, target, 0) {
		t.Fatalf("Quest Hecubah should see invisible")
	}
	noxflags.ResetGame()
	viewer.Buffs |= 1 << ENCHANT_INFRAVISION
	if !s.CanSee(viewer, target, 0) {
		t.Fatalf("Infravision should see invisible")
	}
	pixie := &Object{serverHandle: s.handle, TypeInd: ind("Pixie"), ObjOwner: viewer}
	if !s.CanSee(pixie, target, 0) {
		t.Fatalf("Pixie with infravision owner should see invisible")
	}
	viewer.Buffs &^= 1 << ENCHANT_INFRAVISION
	if s.CanSee(viewer, target, 0) {
		t.Fatalf("Still invisible target should not be seen")
	}
	target.VelVec = types.Ptf(10, 0)
	if !s.CanSee(viewer, target, 0) {
		t.Fatalf("Fast-moving invisible target should be seen")
	}
	target.Buffs = 0
	bomber := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, ObjSubClass: object.SubClass(object.MonsterBomber)}
	s.Abils.Reset()
	s.Abils.GetFor(target).ExecList = &ExecAbilityClass{Abil: AbilityTreadLightly}
	if s.CanSee(bomber, target, 0) {
		t.Fatalf("Bomber should not see TreadLightly target")
	}
	if (*Object)(nil).CanSee(target) || viewer.CanSee(nil) {
		t.Fatalf("nil CanSee should be false")
	}
	far := &Object{serverHandle: s.handle, PosVec: types.Ptf(900, 900)}
	if viewer.CanSee(far) || !viewer.CanSee(target) {
		t.Fatalf("obj.CanSee range check failed")
	}

	// Owner chain: ObjSetOwner (nil obj, destroyed owner chain, normal), ObjClearOwner (nil, monitored creature, head/middle/empty Field129), SetOwner, HasOwner, FindOwnerChainPlayer, CountSubOfType, GetOwnerUnit.
	s.ObjSetOwner(viewer, nil)
	s.ObjClearOwner(nil)
	pl := s.Players.NewRaw(0)
	pl.Active = 1
	pUD := &PlayerUpdateData{Player: pl}
	viewer.UpdateData = unsafe.Pointer(pUD)
	pl.PlayerUnit = viewer

	deadOwner := &Object{serverHandle: s.handle, ObjFlags: object.FlagDestroyed, ObjOwner: viewer}
	deadRoot := &Object{serverHandle: s.handle, ObjFlags: object.FlagDestroyed}
	pet1 := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	pet2 := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusSummoned})}
	s.ObjSetOwner(deadRoot, pet1) // breaks on owner==nil
	pet1.SetOwner(deadOwner)      // walks up destroyed chain to viewer
	pet2.SetOwner(viewer)
	if !pet1.HasOwner(viewer) || pet1.HasOwner(pet2) || pet1.Owner() != viewer || pet1.FindOwnerChainPlayer() != viewer {
		t.Fatalf("owner chain checks failed")
	}
	if (*Object)(nil).CountSubOfType(int(ind("MonT"))) != 0 || viewer.CountSubOfType(int(ind("MonT"))) != 2 {
		t.Fatalf("CountSubOfType mismatch")
	}
	// Clear pet1 (non-head of viewer.Field129 -> last != nil), clear pet2 (head -> last == nil), and clear when owner.Field129 == nil.
	pet1.SetOwner(nil)
	pet2.SetOwner(nil)
	pet1.ObjOwner = viewer
	viewer.Field129 = nil
	s.ObjClearOwner(pet1)

	proj := &Object{ObjClass: object.ClassMissile, ObjOwner: viewer}
	if proj.GetOwnerUnit() != viewer || (&Object{ObjClass: object.ClassMissile}).GetOwnerUnit() != nil {
		t.Fatalf("GetOwnerUnit mismatch")
	}

	// IsHostileMimicXxx & IsEnemyTo & IsAttackedBy (exhaustive branch coverage!).
	if s.IsHostileMimicXxx(nil, viewer) || s.IsEnemyTo(nil, viewer) || s.IsEnemyTo(viewer, viewer) ||
		(*Object)(nil).IsEnemyTo(viewer) || viewer.IsEnemyTo(viewer) || viewer.IsAttackedBy(nil) {
		t.Fatalf("nil/self hostility checks failed")
	}
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	mimic := &Object{serverHandle: s.handle, TypeInd: ind("Mimic"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	if s.IsHostileMimicXxx(viewer, mimic) {
		t.Fatalf("quest unowned mimic should not be hostile-mimic-friendly")
	}
	noxflags.ResetGame()

	// Every branch of IsEnemyTo:
	mGen := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonsterGenerator}
	mMorphed := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{StatusFlags: object.MonStatusMorphed})}
	mPolyp := &Object{serverHandle: s.handle, TypeInd: ind("Polyp"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mSub20 := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, ObjSubClass: 0x20, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mSub08 := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, ObjSubClass: 0x8, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mFish := &Object{serverHandle: s.handle, TypeInd: ind("FishSmall"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mRat := &Object{serverHandle: s.handle, TypeInd: ind("Rat"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mNorm := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mNorm2 := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	mWisp := &Object{serverHandle: s.handle, TypeInd: ind("WillOWisp"), ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&MonsterUpdateData{})}
	plHidden := &Object{serverHandle: s.handle, TypeInd: ind("PlayerT"), ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{Field3680: 0x1}})}
	plOther := &Object{serverHandle: s.handle, TypeInd: ind("PlayerT"), ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&PlayerUpdateData{Player: &Player{}})}

	if s.IsEnemyTo(viewer, mMorphed) || !s.IsEnemyTo(viewer, mPolyp) || !s.IsEnemyTo(viewer, mGen) ||
		s.IsEnemyTo(mNorm, mGen) || s.IsEnemyTo(viewer, mSub20) || s.IsEnemyTo(mSub20, viewer) ||
		!s.IsEnemyTo(mFish, mNorm) || !s.IsEnemyTo(mRat, mNorm) || s.IsEnemyTo(mNorm, mFish) ||
		s.IsEnemyTo(mNorm, mSub08) || s.IsEnemyTo(mSub08, mNorm) || s.IsEnemyTo(mNorm, plHidden) {
		t.Fatalf("IsEnemyTo core branches failed")
	}
	mNorm.Buffs |= 1 << ENCHANT_CHARMING
	if s.IsEnemyTo(mNorm, viewer) {
		t.Fatalf("charmed should not be enemy")
	}
	mNorm.Buffs = 0
	// Same owner chain & same team.
	projP := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMissile, ObjOwner: viewer}
	projM := &Object{serverHandle: s.handle, TypeInd: ind("MonT"), ObjClass: object.ClassMissile, ObjOwner: mNorm}
	if s.IsEnemyTo(projP, viewer) {
		t.Fatalf("same owner chain should not be enemy")
	}
	if !s.IsEnemyTo(projP, mGen) || s.IsEnemyTo(projM, mGen) {
		t.Fatalf("owner-chain MonsterGenerator checks failed")
	}
	if s.IsEnemyTo(mNorm, mWisp) {
		t.Fatalf("non-fighting WillOWisp should not be enemy to monster")
	}
	viewer.TeamVal.ID = 1
	plOther.TeamVal.ID = 1
	if s.IsEnemyTo(viewer, plOther) {
		t.Fatalf("same team should not be enemy")
	}
	plOther.TeamVal.ID = 2
	if !s.IsEnemyTo(viewer, plOther) {
		t.Fatalf("different teams should be enemy")
	}
	viewer.TeamVal.ID = 0
	plOther.TeamVal.ID = 0
	if s.IsEnemyTo(mNorm, mNorm2) || !viewer.IsAttackedBy(plOther) {
		t.Fatalf("monster-monster / player-player default hostility failed")
	}
	// Also test WillOWisp with ACTION_FIGHT.
	mWisp.UpdateDataMonster().AIStack[0].Action = uint32(ai.ACTION_FIGHT)
	if !s.IsEnemyTo(mNorm, mWisp) {
		t.Fatalf("fighting WillOWisp should be enemy")
	}

	// Sub547DB0: Center (1), None (0), Circle (inside & outside), Box (inside, outside axis1, outside axis2).
	shObj := &Object{NewPos: types.Ptf(100, 100)}
	ptIn := types.Ptf(100, 100)
	ptOut := types.Ptf(200, 200)
	shObj.Shape.Kind = ShapeKindCenter
	if shObj.Sub547DB0(&ptIn) {
		t.Fatalf("Sub547DB0 Center should be false")
	}
	shObj.Shape.Kind = ShapeKindNone
	if shObj.Sub547DB0(&ptIn) {
		t.Fatalf("Sub547DB0 None should be false")
	}
	shObj.Shape = makeCircleShape(20)
	if !shObj.Sub547DB0(&ptIn) || shObj.Sub547DB0(&ptOut) {
		t.Fatalf("Sub547DB0 Circle mismatch")
	}
	shObj.Shape = Shape{Kind: ShapeKindBox, Box: ShapeBox{W: 40, H: 40}}
	shObj.Shape.Box.Calc()
	ptAxis2Out := types.Ptf(150, 150) // p.X-p.Y == 0 (passes first check), fails second check
	ptAxis1Out := types.Ptf(150, 50)  // p.X-p.Y == 100 (fails first check)
	if !shObj.Sub547DB0(&ptIn) || shObj.Sub547DB0(&ptAxis1Out) || shObj.Sub547DB0(&ptAxis2Out) {
		t.Fatalf("Sub547DB0 Box mismatch")
	}

	// ItemsApplyUpdateEffect & Sub4DE4D0 & Sub5336D0.
	var modUpdHit bool
	eff := &ModifierEff{}
	eff.Update100.Fnc = NewModifUpdate("core_mod_upd", func(*ModifierEff, *Object, unsafe.Pointer) { modUpdHit = true })
	eqItem := &Object{
		ObjClass: object.ClassWeapon,
		ObjFlags: object.FlagEquipped,
		InitData: unsafe.Pointer(&ModifierInitData{Modifiers: [4]*ModifierEff{eff}}),
	}
	viewer.InvFirstItem = eqItem
	s.ItemsApplyUpdateEffect(viewer)
	if !modUpdHit {
		t.Fatalf("ItemsApplyUpdateEffect did not call modifier update")
	}
	food4D0 := &Object{ObjClass: object.ClassFood, Field37: 0xFF}
	s.Objs.List = food4D0
	s.Sub4DE4D0(1)
	if food4D0.Field38&(1<<1) == 0 || food4D0.Field37&(1<<1) != 0 {
		t.Fatalf("Sub4DE4D0 mismatch")
	}

	// Sub5336D0: no enemies (-1) and with enemy (>0).
	if got := s.Sub5336D0(viewer); got != -1.0 {
		t.Fatalf("Sub5336D0 empty = %v, want -1", got)
	}
	mNorm.ObjFlags = object.FlagActive
	mNorm.PosVec = types.Ptf(130, 100)
	mNorm.NewPos = types.Ptf(130, 100)
	mNorm.Shape = makeCircleShape(10)
	s.Map.AddObjectToIndex(mNorm)
	if got := s.Sub5336D0(viewer); got < 29 || got > 31 {
		t.Fatalf("Sub5336D0 = %v, want ~30", got)
	}

	// Sub_4E4C90 (all cases: 0x1, 0x2, 0x4, 0x8, 0x40, 0x80, 0x200, 0x400, default) + Sub_4E4500 + SetXStatus + UnsetXStatus.
	tHp := 50
	_ = s.Types.ReadObjectType(&things.Thing{Name: "StatT", Health: &tHp})
	stObj := &Object{serverHandle: s.handle, TypeInd: ind("StatT"), ObjClass: object.ClassMonster, Field33: 1, ZVal: 2, Buffs: 1}
	_ = stObj.Sub_4E4C90(0x1)
	if stObj.Sub_4E4C90(0x2) { // nil HealthData
		t.Fatalf("0x2 nil HealthData should be false")
	}
	stObj.HealthData = &HealthData{Cur: 40}
	if !stObj.Sub_4E4C90(0x2) {
		t.Fatalf("0x2 diff health should be true")
	}
	stObj.TypeInd = ind("MonT") // typ.Health() == nil
	if stObj.Sub_4E4C90(0x2) {
		t.Fatalf("0x2 nil typ.Health should be false")
	}
	stObj.TypeInd = ind("StatT")
	_ = stObj.Sub_4E4C90(0x4)
	_ = stObj.Sub_4E4C90(0x8)
	_ = stObj.Sub_4E4C90(0x40)
	_ = stObj.Sub_4E4C90(0x80)
	_ = stObj.Sub_4E4C90(0x200)
	_ = stObj.Sub_4E4C90(0x400)
	_ = stObj.Sub_4E4C90(0x999)

	stObj.Field37 = 1 // bit 0 set -> covers both Field37 set and unset branches in Sub_4E4500
	stObj.Sub_4E4500(0x80000, 0x8, true)
	stObj.Sub_4E4500(0x80000, 0x8, false)

	// SetXStatus & UnsetXStatus (bit 1 early return, unset when already 0, immobile/player loop, normal Sub_4E4500 path).
	stObj.SetXStatus(1)
	stObj.UnsetXStatus(1)
	stObj.UnsetXStatus(0x10) // not set -> early return
	stObj.SetXStatus(0x10)
	stObj.UnsetXStatus(0x10)
	stObj.ObjClass = object.ClassImmobile
	stObj.SetXStatus(0x10)
	stObj.UnsetXStatus(0x10)
}
