package opennox

import (
	"image"
	"image/color"
	"math"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	ns4 "github.com/opennox/noxscript/ns/v4"
	nab "github.com/opennox/noxscript/ns/v4/abil"
	"github.com/opennox/noxscript/ns/v4/class"
	"github.com/opennox/noxscript/ns/v4/damage"
	"github.com/opennox/noxscript/ns/v4/enchant"
	nsp "github.com/opennox/noxscript/ns/v4/spell"
	"github.com/opennox/noxscript/ns/v4/subclass"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type stubObjHandle int

func (h stubObjHandle) ScriptID() int    { return int(h) }
func (h stubObjHandle) ObjScriptID() int { return int(h) }

type stubObjGroupHandle int

func (h stubObjGroupHandle) ScriptID() int         { return int(h) }
func (h stubObjGroupHandle) ObjGroupScriptID() int { return int(h) }

type stubForeignTeam struct{}

func (stubForeignTeam) Name() string          { return "foreign" }
func (stubForeignTeam) Players() []ns4.Player { return nil }
func (stubForeignTeam) GetScore() int         { return 0 }
func (stubForeignTeam) ChangeScore(int)       {}
func (stubForeignTeam) Color() color.Color    { return color.Black }

type stubObjCond bool

func (c stubObjCond) Matches(obj ns4.Obj) bool { return bool(c) }

var diffElevUpdOnce sync.Once

func TestDifferentialScriptNSObjectAndGroups(t *testing.T) {
	env := setupDiffSpellEnv(t, "", "")
	s := env.s
	noxflags.SetGame(noxflags.GameHost)
	env.c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	s.MapGroups.Init()
	t.Cleanup(func() {
		s.MapGroups.Free()
		s.WPs.Sub_579A30()
	})

	ns := s.noxScriptP()

	// 1. toObj/asObj/ObjectType/ObjectTypeByInd/ObjectByHandle/CreateObject/Object/ObjectGroup/GetTrigger/GetCaller/DestroyEveryChat
	if ns.toObj(nil) != nil || ns.asObj(nil) != nil {
		t.Fatalf("nil obj conversions failed")
	}
	if ns.ObjectType("MissingObjType") != nil || ns.ObjectTypeByInd(99999) != nil {
		t.Fatalf("missing ObjectType should be nil")
	}
	if ns.ObjectByHandle(nil) != nil || ns.ObjectByHandle(stubObjHandle(99999)) != nil {
		t.Fatalf("missing ObjectByHandle should be nil")
	}
	if ns.CreateObject("MissingObjType", nil) != nil || ns.CreateObject("MissingObjType", types.Ptf(10, 10)) != nil {
		t.Fatalf("invalid CreateObject should be nil")
	}
	if ns.Object("NoSuchScrObj") != nil {
		t.Fatalf("missing Object should be nil")
	}
	if ns.ObjectGroupByHandle(nil) != nil || ns.ObjectGroupByHandle(stubObjGroupHandle(999)) != nil {
		t.Fatalf("missing ObjectGroupByHandle should be nil")
	}
	if ns.ObjectGroup("NoSuchOG") != nil {
		t.Fatalf("missing ObjectGroup should be nil")
	}

	diffRegisterMonsterType(t, s, "NSMon", things.SubClass("ZOMBIE"))
	diffElevUpdOnce.Do(func() {
		server.RegisterObjectUpdate("DiffElevUpdate", nil, unsafe.Sizeof(server.ElevatorUpdateData{}))
		server.RegisterObjectUpdate("DiffMoverUpdate", nil, unsafe.Sizeof(server.MoverUpdateData{}))
	})
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     "NSElev",
		Class:    []things.Class{"ELEVATOR"},
		OnUpdate: &things.ProcFunc{Name: "DiffElevUpdate"},
	}); err != nil {
		t.Fatalf("ReadObjectType NSElev: %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     "NSItem",
		Class:    []things.Class{"WEAPON"},
		SubClass: []things.SubClass{"LONG_SWORD"},
		OnPickup: &things.ProcFunc{Name: "DefaultPickup"},
	}); err != nil {
		t.Fatalf("ReadObjectType NSItem: %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:     "Mover",
		OnUpdate: &things.ProcFunc{Name: "DiffMoverUpdate"},
	}); err != nil {
		t.Fatalf("ReadObjectType Mover: %v", err)
	}

	monType := ns.ObjectType("NSMon")
	if monType == nil || monType.Name() != "NSMon" || monType.Index() <= 0 {
		t.Fatalf("ObjectType(NSMon) mismatch")
	}
	if ns.ObjectTypeByInd(monType.Index()) == nil {
		t.Fatalf("ObjectTypeByInd failed")
	}
	if monType.Create(nil) != nil {
		t.Fatalf("monType.Create(nil) != nil")
	}
	if monType.Class() == 0 || !monType.HasClass(class.MONSTER) || monType.HasClass(class.Class("INVALID_CLS")) {
		t.Fatalf("nsObjType class checks failed")
	}
	_ = monType.Flags()
	expectPanic(t, "nsObjType.HasSubclass", func() { monType.HasSubclass(subclass.SubClass("ZOMBIE")) })

	monObj := monType.Create(types.Ptf(150, 150))
	if monObj == nil {
		t.Fatalf("monType.Create failed")
	}
	monSrv := ns.asObj(monObj)
	monSrv.ScriptIDVal = 5101
	monSrv.Extent = 5101
	mdef, freeMDef := alloc.New(server.MonsterDef{})
	t.Cleanup(freeMDef)
	monSrv.UpdateDataMonster().MonsterDef = mdef
	diffSetObjID(t, monSrv, "ns_mon_name")
	s.ObjectsAddPending()
	if ns.ObjectByHandle(stubObjHandle(5101)) == nil {
		t.Fatalf("ObjectByHandle(5101) nil")
	}
	if ns.Object("ns_mon_name") == nil {
		t.Fatalf("Object(ns_mon_name) nil")
	}

	// CreateObject via ns
	itemObj := ns.CreateObject("NSItem", types.Ptf(160, 160))
	if itemObj == nil {
		t.Fatalf("CreateObject(NSItem) nil")
	}
	s.ObjectsAddPending()

	// GetTrigger / GetCaller / DestroyEveryChat / panic stubs
	diffSetNoxScriptCallerTrigger(s, monSrv, ns.asObj(itemObj))
	if ns.GetCaller() == nil || ns.GetTrigger() == nil {
		t.Fatalf("GetCaller/GetTrigger nil")
	}
	ns.DestroyEveryChat()
	expectPanic(t, "MakeFriendly", func() { ns.MakeFriendly(monObj) })
	expectPanic(t, "MakeEnemy", func() { ns.MakeEnemy(monObj) })
	expectPanic(t, "BecomePet", func() { ns.BecomePet(monObj) })
	expectPanic(t, "BecomeEnemy", func() { ns.BecomeEnemy(monObj) })

	// 2. FindObjects: raw (Objs.List + MissileList, early stops in both), InRectf, InCirclef, filter mismatch, nil iter.
	mis1 := diffNewServerObj(s)
	mis1.PosVec = types.Ptf(155, 155)
	mis2 := diffNewServerObj(s)
	mis2.PosVec = types.Ptf(156, 156)
	mis1.ObjNext = mis2
	s.Objs.MissileList = mis1
	diffAddObjToMap(s, monSrv)
	diffAddObjToMap(s, mis1)

	if cnt := ns.FindObjects(nil); cnt < 3 {
		t.Fatalf("FindObjects(all) = %d, want >= 3", cnt)
	}
	// Early stop during Objs.First() loop:
	if cnt := ns.FindObjects(func(obj ns4.Obj) bool { return false }); cnt != 1 {
		t.Fatalf("FindObjects(stop at 1) = %d, want 1", cnt)
	}
	// Early stop during Objs.MissileList loop:
	if cnt := ns.FindObjects(func(obj ns4.Obj) bool {
		return ns.asObj(obj) != mis1
	}); cnt < 2 {
		t.Fatalf("FindObjects(stop at missile) = %d", cnt)
	}
	// Filter mismatch:
	if cnt := ns.FindObjects(nil, stubObjCond(false)); cnt != 0 {
		t.Fatalf("FindObjects(false cond) = %d, want 0", cnt)
	}
	// InRectf & InCirclef:
	if cnt := ns.FindObjects(nil, ns4.InRectf{Min: types.Ptf(100, 100), Max: types.Ptf(200, 200)}); cnt < 1 {
		t.Fatalf("FindObjects(InRectf) = %d", cnt)
	}
	if cnt := ns.FindObjects(nil, ns4.InCirclef{Center: types.Ptf(150, 150), R: 100}); cnt < 1 {
		t.Fatalf("FindObjects(InCirclef) = %d", cnt)
	}
	s.Objs.MissileList = nil

	// 3. nsObj methods: Player vs non-Player, Monster vs non-Monster, Elevator vs non-Elevator.
	pHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "ObjPlr", player.Wizard, types.Ptf(200, 200))
	s.Players.SetHost(pHost, uHost)
	pHost.Level = 5
	pHost.Lessons = 12
	uHost.UpdateDataPlayer().CursorObj = monSrv
	uHost.CarryCapacity = 500
	plrObj := ns.toObj(uHost)

	// Player-only methods on non-player (monObj) and player (plrObj):
	_ = monObj.CursorPos()
	_ = plrObj.CursorPos()
	if monObj.CursorObj() != nil || plrObj.CursorObj() == nil {
		t.Fatalf("CursorObj mismatch")
	}
	if monObj.Player() != nil || plrObj.Player() == nil {
		t.Fatalf("Player() mismatch")
	}
	if monObj.GetScore() != 0 || plrObj.GetScore() != 12 {
		t.Fatalf("GetScore() mismatch: mon=%d plr=%d", monObj.GetScore(), plrObj.GetScore())
	}
	if monObj.GetClass() != 0 || plrObj.GetClass() != player.Wizard {
		t.Fatalf("GetClass() mismatch")
	}
	if monObj.GetLevel() != 0 || plrObj.GetLevel() != 5 {
		t.Fatalf("GetLevel() mismatch")
	}

	// Basic accessors: ScriptID, ObjScriptID, Type, Mass/SetMass, Direction, Health, Mana, GiveXp
	if monObj.ScriptID() != 5101 || monObj.(ns4.ObjHandle).ObjScriptID() != 5101 {
		t.Fatalf("ScriptID mismatch")
	}
	if monObj.Type().Name() != "NSMon" {
		t.Fatalf("monObj.Type() mismatch")
	}
	monObj.SetMass(42.5)
	if monObj.Mass() != 42.5 {
		t.Fatalf("Mass = %v, want 42.5", monObj.Mass())
	}
	_ = monObj.Direction()
	_ = plrObj.CurrentHealth()
	_ = plrObj.MaxHealth()
	_ = plrObj.CurrentMana()
	_ = plrObj.MaxMana()
	expectPanic(t, "GiveXp", func() { plrObj.GiveXp(10) })

	// Team / HasTeam / SetTeam
	tm := s.Teams.Create(1)
	nsTm := nsTeam{s, tm}
	if monObj.Team() != nil || !monObj.HasTeam(nil) || monObj.HasTeam(stubForeignTeam{}) || monObj.HasTeam(nsTm) {
		t.Fatalf("initial team checks failed")
	}
	monObj.SetTeam(nil)
	monObj.SetTeam(stubForeignTeam{})
	monObj.SetTeam(nsTm)
	if monObj.Team() == nil || !monObj.HasTeam(nsTm) {
		t.Fatalf("SetTeam failed")
	}

	// HasClass, HasSubclass, HasEnchant, MonsterStatus
	if !monObj.HasClass(class.MONSTER) || monObj.HasClass(class.Class("BAD")) {
		t.Fatalf("HasClass failed")
	}
	if !itemObj.HasSubclass(subclass.LONG_SWORD) || monObj.HasSubclass(subclass.SubClass("BAD")) {
		t.Fatalf("HasSubclass failed")
	}
	if monObj.HasEnchant(enchant.Enchant("BAD")) || monObj.HasEnchant(enchant.HASTED) {
		t.Fatalf("HasEnchant failed")
	}
	_ = plrObj.MonsterStatus()
	_ = monObj.MonsterStatus()

	// Owners: HasOwner, HasOwnerIn, SetOwner, SetOwners
	s.MapGroups.MapLoadAddGroup57C0C0("OG_Owners", 31, byte(server.MapGroupObjects))
	uHost.ScriptIDVal = 5102
	uHost.Extent = 5102
	s.Objs.AddToUpdatable(uHost)
	// Attach uHost to Objs.List (both Next and Prev) so MapGroup lookup keeps finding it.
	uHost.ObjNext = s.Objs.List
	if s.Objs.List != nil {
		s.Objs.List.ObjPrev = uHost
	}
	s.Objs.List = uHost
	s.MapGroups.Sub57C130([]uint32{5102}, 31)
	ownerGrp := ns.ObjectGroup("OG_Owners")
	if ownerGrp == nil || ns.ObjectGroupByHandle(stubObjGroupHandle(31)) == nil {
		t.Fatalf("ownerGrp lookup failed")
	}
	// Wrong group type for ObjectGroupByHandle:
	s.MapGroups.MapLoadAddGroup57C0C0("WG_NotObj", 32, byte(server.MapGroupWalls))
	if ns.ObjectGroupByHandle(stubObjGroupHandle(32)) != nil {
		t.Fatalf("ObjectGroupByHandle(walls) should be nil")
	}

	if monObj.HasOwnerIn(nil) {
		t.Fatalf("HasOwnerIn(nil) = true")
	}
	monObj.SetOwner(plrObj)
	if !monObj.HasOwner(plrObj) || !monObj.HasOwnerIn(ownerGrp) {
		t.Fatalf("HasOwner / HasOwnerIn failed")
	}
	monObj.SetOwner(nil)
	monObj.SetOwners(nil)
	monObj.SetOwners(ownerGrp)
	if !monObj.HasOwner(plrObj) {
		t.Fatalf("SetOwners failed")
	}
	monObj.SetOwner(nil)

	// CanSee, PushTo, Damage, DeleteAfter, IsAttackedBy
	if monObj.CanSee(nil) {
		t.Fatalf("CanSee(nil) = true")
	}
	_ = monObj.CanSee(plrObj)
	monObj.PushTo(nil, 5)
	monObj.PushTo(plrObj, 5)
	_ = monObj.Damage(nil, 1, damage.BLADE)
	_ = monObj.Damage(plrObj, 1, damage.BLADE)
	monObj.DeleteAfter(ns4.Frames(100))
	if monObj.IsAttackedBy(nil) {
		t.Fatalf("IsAttackedBy(nil) = true")
	}
	_ = monObj.IsAttackedBy(plrObj)

	// Inventory / Equipment / Weight / CarryMaxWeight / InItems / InEquipment / FindItems / Pickup / Drop / Equip / Unequip
	if plrObj.HasItem(nil) || plrObj.HasEquipment(nil) || plrObj.HasEquipment(itemObj) {
		t.Fatalf("initial inventory checks failed")
	}
	if plrObj.Pickup(nil) || plrObj.Drop(nil) || plrObj.Equip(nil) || plrObj.Unequip(nil) {
		t.Fatalf("nil item operations should return false")
	}
	itemSrv := ns.asObj(itemObj)
	itemSrv.Weight = 10
	itemSrv.ObjFlags |= object.FlagEquipped
	itemSrv2 := diffNewServerObj(s)
	itemSrv2.Weight = 5
	itemSrv.InvNextItem = itemSrv2
	itemSrv.InvHolder = uHost
	itemSrv2.InvHolder = uHost
	uHost.InvFirstItem = itemSrv
	if !plrObj.HasItem(itemObj) || !plrObj.HasEquipment(itemObj) {
		t.Fatalf("HasItem/HasEquipment failed")
	}
	if plrObj.GetLastItem() == nil || itemObj.GetPreviousItem() == nil || itemObj.GetHolder() == nil {
		t.Fatalf("GetLastItem/GetPreviousItem/GetHolder failed")
	}
	if len(plrObj.Items()) != 2 || len(plrObj.Equipment()) != 1 {
		t.Fatalf("Items/Equipment count mismatch: items=%d equip=%d", len(plrObj.Items()), len(plrObj.Equipment()))
	}
	if itemObj.Weight() != 10 || plrObj.InventoryWeight() != 15 {
		t.Fatalf("Weight/InventoryWeight mismatch: w=%d inv=%d", itemObj.Weight(), plrObj.InventoryWeight())
	}
	plrObj.SetCarryMaxWeight(100)
	if plrObj.CarryMaxWeight() != 100 {
		t.Fatalf("CarryMaxWeight = %d, want 100", plrObj.CarryMaxWeight())
	}
	plrObj.SetCarryMaxWeight(101) // odd -> rounds up
	if plrObj.CarryMaxWeight() != 102 {
		t.Fatalf("CarryMaxWeight(101) = %d, want 102", plrObj.CarryMaxWeight())
	}
	plrObj.SetCarryMaxWeight(-5) // clamps to MaxUint16
	if plrObj.CarryMaxWeight() != math.MaxUint16*2 {
		t.Fatalf("CarryMaxWeight(-5) = %d", plrObj.CarryMaxWeight())
	}
	if cnt := plrObj.FindItems(nil); cnt != 2 {
		t.Fatalf("FindItems(all) = %d, want 2", cnt)
	}
	if cnt := plrObj.FindItems(func(it ns4.Obj) bool { return false }); cnt != 1 {
		t.Fatalf("FindItems(stop) = %d, want 1", cnt)
	}
	if cnt := plrObj.InEquipment().FindObjects(nil); cnt != 1 {
		t.Fatalf("InEquipment().FindObjects = %d, want 1", cnt)
	}
	if cnt := plrObj.FindItems(nil, stubObjCond(false)); cnt != 0 {
		t.Fatalf("FindItems(false) = %d, want 0", cnt)
	}
	// Clear manual links before testing Pickup/Drop/Equip/Unequip calls.
	uHost.InvFirstItem = nil
	itemSrv.InvNextItem = nil
	itemSrv.InvHolder = nil
	modData, freeMod := alloc.New(server.ModifierInitData{})
	t.Cleanup(freeMod)
	itemSrv.InitData = unsafe.Pointer(modData)
	_ = plrObj.Pickup(itemObj)
	_ = plrObj.Equip(itemObj)
	_ = plrObj.Unequip(itemObj)
	_ = plrObj.Drop(itemObj)

	// CreateMover, GetElevatorStatus, SetSightRange, AggressionLevel, SetRoamFlag, RetreatLevel, ResumeLevel, SetShopText, OnEvent
	wp := s.NoxScript().NewWaypoint("ObjWP", types.Ptf(250, 250))
	_ = monObj.CreateMover(wp, 3.0)
	elev := ns.CreateObject("NSElev", types.Ptf(260, 260))
	if plrObj.GetElevatorStatus() != -1 {
		t.Fatalf("non-elevator GetElevatorStatus != -1")
	}
	_ = elev.GetElevatorStatus()
	monObj.SetSightRange(200)
	plrObj.SetSightRange(200)
	monObj.AggressionLevel(0.8)
	expectPanic(t, "SetRoamFlag", func() { monObj.SetRoamFlag(1) })
	monObj.RetreatLevel(0.2)
	monObj.ResumeLevel(0.6)
	monObj.SetShopText("shop_hi")
	plrObj.OnEvent(ns4.EventDeath, func() {}) // non-monster early return
	for _, ev := range []ns4.ObjectEvent{
		ns4.EventEnemySighted,
		ns4.EventLookingForEnemy,
		ns4.EventDeath,
		ns4.EventChangeFocus,
		ns4.EventIsHit,
		ns4.EventRetreat,
		ns4.EventCollision,
		ns4.EventEnemyHeard,
		ns4.EventEndOfWaypoint,
		ns4.EventLostEnemy,
	} {
		monObj.OnEvent(ev, func() {})
	}

	// 4. nsObjGroup methods
	s.MapGroups.MapLoadAddGroup57C0C0("OG_Mons", 33, byte(server.MapGroupObjects))
	s.MapGroups.Sub57C130([]uint32{5101}, 33)
	og := ns.ObjectGroup("OG_Mons")
	if og == nil || og.ScriptID() != 33 || og.(ns4.ObjGroupHandle).ObjGroupScriptID() != 33 || og.Name() != "OG_Mons" {
		t.Fatalf("nsObjGroup accessors mismatch")
	}
	monSrv.ObjFlags &^= object.FlagDead | object.FlagDestroyed
	monSrv.ObjFlags |= object.FlagEnabled
	if !og.Toggle() {
		t.Fatalf("nsObjGroup.Toggle() expected true")
	}
	og.Enable(false)
	og.Enable(true)
	og.SetOwner(plrObj)
	if !og.HasOwner(plrObj) || !og.HasOwnerIn(ownerGrp) {
		t.Fatalf("nsObjGroup HasOwner/HasOwnerIn failed")
	}
	og.SetOwners(ownerGrp)
	og.SetOwner(nil)
	og.Pause(ns4.Frames(5))
	og.Move(nil)
	og.Move(wp)
	og.WalkTo(types.Ptf(180, 180))
	og.LookAtDirection(ns4.E)
	og.Damage(plrObj, 1, damage.BLADE)
	expectPanic(t, "nsObjGroup.Delete", func() { og.Delete() })
	og.Idle()
	expectPanic(t, "nsObjGroup.Wander", func() { og.Wander() })
	og.Hunt()
	og.Follow(nil)
	og.Follow(plrObj)
	og.Guard(types.Ptf(100, 100), types.Ptf(120, 120), 50)
	og.Flee(plrObj, ns4.Frames(10))
	og.HitMelee(types.Ptf(150, 150))
	og.HitRanged(types.Ptf(150, 150))
	og.Attack(plrObj)
	og.ZombieStayDown()
	og.RaiseZombie()
	og.CreateMover(wp, 2.0)
	og.AggressionLevel(0.5)
	expectPanic(t, "nsObjGroup.SetRoamFlag", func() { og.SetRoamFlag(1) })
	og.RetreatLevel(0.3)
	og.ResumeLevel(0.7)
	og.Enchant(enchant.Enchant("BAD"), ns4.Frames(10))
	og.Enchant(enchant.HASTED, ns4.Frames(10))
	if len(og.AllObjects()) != 1 {
		t.Fatalf("AllObjects len = %d, want 1", len(og.AllObjects()))
	}
	if og.FindObjects(nil, stubObjCond(false)) != 0 {
		t.Fatalf("og.FindObjects(false) != 0")
	}
	if og.FindObjects(nil) != 1 {
		t.Fatalf("og.FindObjects(nil) != 1")
	}
	if og.FindObjects(func(it ns4.Obj) bool { return false }) != 1 {
		t.Fatalf("og.FindObjects(stop) != 1")
	}
}

func TestDifferentialScriptNSSpell(t *testing.T) {
	spellsYml := buildAllSpellsYAML()
	env := setupDiffSpellEnv(t, `HasteEnchantDuration: 100
`, spellsYml)
	s := env.s
	noxflags.SetGame(noxflags.GameHost)
	s.MapGroups.Init()
	origImag := nox_xxx_imagCasterUnit_1569664
	t.Cleanup(func() {
		s.MapGroups.Free()
		nox_xxx_imagCasterUnit_1569664 = origImag
	})

	// Mark wizard & conjurer classes on two spells for NewSpellBook branches.
	s.Spells.DefByInd(spell.SPELL_FIREBALL).Def.Flags |= things.SpellClassWizard
	s.Spells.DefByInd(spell.SPELL_BURN).Def.Flags |= things.SpellClassConjurer
	s.Spells.DefByInd(spell.SPELL_HASTE).Def.Flags &^= things.SpellClassWizard | things.SpellClassConjurer

	ns := s.noxScriptP()

	// 1. CastSpell / CastSpellLvl: invalid spell, nil src/targ, dead src, non-obj src (imaginary caster), live obj src.
	ns.CastSpell(nsp.Spell("NOT_A_SPELL"), types.Ptf(10, 10), types.Ptf(20, 20))
	ns.CastSpell(nsp.HASTE, nil, types.Ptf(20, 20))
	ns.CastSpell(nsp.HASTE, types.Ptf(10, 10), nil)

	pHost, uHost := setupDiffPlayerWithUnit(t, s, int(server.HostPlayerIndex), "SpellPlr", player.Wizard, types.Ptf(100, 100))
	s.Players.SetHost(pHost, uHost)
	uHost.ScriptIDVal = 6101
	uHost.Extent = 6101
	uHost.ObjNext = s.Objs.List
	s.Objs.List = uHost
	plrObj := ns.toObj(uHost)

	deadObj := diffNewServerObj(s)
	deadObj.ObjFlags = object.FlagDead
	ns.CastSpell(nsp.HASTE, ns.toObj(deadObj), plrObj)

	if err := s.Types.ReadObjectType(&things.Thing{Name: "ImaginaryCaster"}); err != nil {
		t.Fatalf("ReadObjectType ImaginaryCaster: %v", err)
	}
	if s.nox_setImaginaryCaster() != 1 {
		t.Fatalf("nox_setImaginaryCaster failed")
	}
	ns.CastSpell(nsp.HASTE, types.Ptf(90, 90), plrObj)
	ns.CastSpellLvl(nsp.HASTE, 2, plrObj, plrObj)

	// 2. NewTrap: nil pos, missing Glyph type, registered Glyph type with valid & invalid spells.
	if ns.NewTrap(nil, nil) != nil {
		t.Fatalf("NewTrap(nil) != nil")
	}
	if ns.NewTrap(types.Ptf(100, 100), nil) != nil {
		t.Fatalf("NewTrap without Glyph type != nil")
	}
	var glyphInitOnce sync.Once
	glyphInitOnce.Do(func() {
		server.RegisterObjectInit("DiffGlyphInit", nil, unsafe.Sizeof(server.GlyphInitData{}))
	})
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:   "Glyph",
		OnInit: &things.ProcFunc{Name: "DiffGlyphInit"},
	}); err != nil {
		t.Fatalf("ReadObjectType Glyph: %v", err)
	}
	trapObj := ns.NewTrap(types.Ptf(110, 110), []ns4.TrapSpell{
		{Spell: nsp.Spell("INVALID_SP")},
		{Spell: nsp.HASTE, Level: 1},
	})
	if trapObj == nil {
		t.Fatalf("NewTrap returned nil")
	}
	if idata := ns.asObj(trapObj).InitDataGlyph(); idata.SpellsCnt != 1 || idata.Spells[0] != uint32(spell.SPELL_HASTE) {
		t.Fatalf("NewTrap glyph spells mismatch: %+v", *idata)
	}

	// 3. NewHealthPotion / NewManaPotion / NewSpellBook / NewAbilityBook / NewEnchantUseItem / NewSpellUseItem / NewFieldGuide
	// First call with unregistered type -> covers `if obj == nil { return nil }` inside newUseItem.
	if ns.NewHealthPotion(types.Ptf(10, 10), 25) != nil {
		t.Fatalf("NewHealthPotion with missing RedPotion should be nil")
	}
	for _, nm := range []string{
		"RedPotion", "BluePotion", "YellowPotion",
		"CommonSpellBook", "WizardSpellBook", "ConjurerSpellBook", "SpellBook",
		"AbilityBook", "FieldGuide",
	} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: nm}); err != nil {
			t.Fatalf("ReadObjectType(%s): %v", nm, err)
		}
	}
	if ns.NewHealthPotion(types.Ptf(10, 10), 25) == nil || ns.NewManaPotion(types.Ptf(20, 20), 30) == nil {
		t.Fatalf("NewHealthPotion / NewManaPotion failed")
	}
	if ns.NewSpellBook(types.Ptf(30, 30), nsp.Spell("BAD")) == nil {
		t.Fatalf("NewSpellBook(invalid) nil")
	}
	if ns.NewSpellBook(types.Ptf(31, 31), nsp.HASTE) == nil {
		t.Fatalf("NewSpellBook(common) nil")
	}
	if ns.NewSpellBook(types.Ptf(32, 32), nsp.FIREBALL) == nil {
		t.Fatalf("NewSpellBook(wizard) nil")
	}
	if ns.NewSpellBook(types.Ptf(33, 33), nsp.BURN) == nil {
		t.Fatalf("NewSpellBook(conjurer) nil")
	}

	if ns.NewAbilityBook(types.Ptf(40, 40), nab.Ability("BAD_ABIL")) == nil {
		t.Fatalf("NewAbilityBook(invalid) nil")
	}
	if ns.NewAbilityBook(types.Ptf(41, 41), nab.Warcry) == nil {
		t.Fatalf("NewAbilityBook(WARCRY) nil")
	}

	if ns.NewEnchantUseItem("", types.Ptf(50, 50), enchant.Enchant("BAD"), ns4.Frames(10)) == nil {
		t.Fatalf("NewEnchantUseItem(bad) nil")
	}
	if ns.NewEnchantUseItem("", types.Ptf(51, 51), enchant.HASTED, ns4.Frames(10)) == nil {
		t.Fatalf("NewEnchantUseItem(HASTED) nil")
	}

	if ns.NewSpellUseItem("", types.Ptf(60, 60), nsp.Spell("BAD"), 1) == nil {
		t.Fatalf("NewSpellUseItem(bad) nil")
	}
	if ns.NewSpellUseItem("", types.Ptf(61, 61), nsp.HASTE, 1) == nil {
		t.Fatalf("NewSpellUseItem(HASTE) nil")
	}

	if ns.NewFieldGuide(types.Ptf(70, 70), "Urchin") == nil {
		t.Fatalf("NewFieldGuide nil")
	}

	// 4. nsObj: AwardSpell, Enchant, EnchantOff, TrapSpells, TrapSpellsAdv
	if plrObj.AwardSpell(nsp.Spell("BAD")) {
		t.Fatalf("AwardSpell(BAD) = true")
	}
	_ = plrObj.AwardSpell(nsp.HASTE)
	plrObj.Enchant(enchant.Enchant("BAD"), ns4.Frames(10))
	plrObj.Enchant(enchant.HASTED, ns4.Frames(10))
	plrObj.EnchantOff(enchant.Enchant("BAD"))
	plrObj.EnchantOff(enchant.HASTED)

	// Attach GlyphInitData to a bomber/trap object for SetTrapSpells.
	gd, freeGD := alloc.New(server.GlyphInitData{})
	t.Cleanup(freeGD)
	trapObj2 := diffNewServerObj(s)
	trapObj2.InitData = unsafe.Pointer(gd)
	nsTrap2 := ns.toObj(trapObj2)
	nsTrap2.TrapSpells(nsp.Spell("BAD"), nsp.HASTE)
	nsTrap2.TrapSpellsAdv([]ns4.TrapSpell{{Spell: nsp.Spell("BAD")}, {Spell: nsp.BURN}})

	// 5. nsObjGroup.AwardSpell: invalid, non-coop, and coop with SpellLvl == 0.
	s.MapGroups.MapLoadAddGroup57C0C0("OG_Spells", 41, byte(server.MapGroupObjects))
	s.MapGroups.Sub57C130([]uint32{6101}, 41)
	sg := ns.ObjectGroup("OG_Spells")
	sg.AwardSpell(nsp.Spell("BAD"))
	noxflags.UnsetGame(noxflags.GameModeCoop)
	sg.AwardSpell(nsp.HASTE)
	noxflags.SetGame(noxflags.GameModeCoop)
	uHost.UpdateDataPlayer().Player.SpellLvl[spell.SPELL_BURN] = 0
	sg.AwardSpell(nsp.BURN)
}
