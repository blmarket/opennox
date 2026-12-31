package opennox

import (
	"image/color"
	"math"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	ns4 "github.com/opennox/noxscript/ns/v4"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialObjectLifecycleAndGroups(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Map.Init()
	s.MapGroups.Init()
	t.Cleanup(s.MapGroups.Reset)
	s.SetTickRate(30)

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

	// 1. getObjectGroupByID (missing & present with matching and non-matching items).
	require.Nil(t, s.getObjectGroupByID("NoSuchGroup"))
	grpObj := diffNewServerObj(s)
	grpObj.Extent = 55
	s.CreateObjectAt(grpObj, nil, types.Pointf{X: 200, Y: 200})
	s.ObjectsAddPending()

	g, freeG := alloc.New(server.MapGroup{})
	t.Cleanup(freeG)
	*(*byte)(unsafe.Pointer(g)) = byte(server.MapGroupObjects)
	g.SetID("TestObjGrp")
	gi, freeGI := alloc.New(server.MapGroupItem{})
	t.Cleanup(freeGI)
	gi.Raw0 = 55
	g.List = gi
	s.MapGroups.AddNewMapGroup57C3B0(g)

	og := s.getObjectGroupByID("TestObjGrp")
	require.NotNil(t, og)
	require.Equal(t, "TestObjGrp", og.ID())
	require.Len(t, og.Objects(), 1)

	// 2. getObjectFromNetCode
	_ = s.getObjectFromNetCode(int(grpObj.NetCode))

	// 3. DelayedDelete, deletedObjectsUpdate, FinalizeDeletingObjects, ObjectDeleteLast, sub_4DAE50.
	s.DelayedDelete(nil)
	// Active player owner + monster with SubClass & 0x80 != 0 -> Nox_xxx_monsterRemoveMonitors_4E7B60.
	plObj, _, _ := diffSetupPlayerUnit(t, s, player.Wizard, false)
	plObj.ObjFlags = object.FlagActive
	mon := diffNewServerObj(s)
	mon.ObjClass = object.ClassMonster
	mon.ObjSubClass = 0x80
	monUD, freeMonUD := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeMonUD)
	mon.UpdateData = unsafe.Pointer(monUD)
	mon.SetOwner(plObj)
	tm := s.Teams.GetOrCreate(1)
	mon.TeamVal.ID = tm.ID()
	s.CreateObjectAt(mon, plObj, types.Pointf{X: 220, Y: 220})
	s.ObjectsAddPending()

	// Also put an item inside mon's inventory to cover InvHolder != nil on DelayedDelete.
	held := diffNewServerObj(s)
	held.InvHolder = mon
	mon.InvFirstItem = held
	s.SetFrame(10)
	s.DelayedDelete(held)

	noxflags.SetGame(noxflags.GameModeQuest)
	s.DelayedDelete(mon)
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// DelayedDelete on player covers ClassPlayer branch.
	plDel := diffNewServerObj(s)
	plDel.ObjClass = object.ClassPlayer
	plDelUD, freePlDelUD := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freePlDelUD)
	plDelUD.Player = s.Players.ByIndRaw(1)
	plDel.UpdateData = unsafe.Pointer(plDelUD)
	s.DelayedDelete(plDel)
	// Already destroyed returns immediately.
	s.DelayedDelete(plDel)

	// deletedObjectsUpdate at same frame keeps items in DeletedList & removes from updatable.
	s.deletedObjectsUpdate()
	require.NotNil(t, s.Objs.DeletedList)
	// Advance frame -> calls objectDeleteFinish for all.
	s.SetFrame(11)
	s.deletedObjectsUpdate()
	require.Nil(t, s.Objs.DeletedList)

	// FinalizeDeletingObjects finishes immediately regardless of frame.
	finObj := diffNewServerObj(s)
	s.CreateObjectAt(finObj, nil, types.Pointf{X: 230, Y: 230})
	s.ObjectsAddPending()
	s.DelayedDelete(finObj)
	s.FinalizeDeletingObjects()
	require.Nil(t, s.Objs.DeletedList)

	// ObjectDeleteLast on inactive object returns early.
	inact := diffNewServerObj(s)
	s.ObjectDeleteLast(inact)

	// ObjectDeleteLast on missiles (head, middle, tail) and non-missile middle to hit all prev/next branches of sub_4DAE50.
	m1 := diffNewServerObj(s)
	m1.ObjClass = object.ClassMissile
	m2 := diffNewServerObj(s)
	m2.ObjClass = object.ClassMissile
	m3 := diffNewServerObj(s)
	m3.ObjClass = object.ClassMissile
	s.CreateObjectAt(m1, nil, types.Pointf{X: 240, Y: 240})
	s.CreateObjectAt(m2, nil, types.Pointf{X: 245, Y: 240})
	s.CreateObjectAt(m3, nil, types.Pointf{X: 250, Y: 240})
	s.ObjectsAddPending()
	s.ObjectDeleteLast(m2) // prev != nil, next != nil
	s.ObjectDeleteLast(m1) // prev != nil, next == nil
	s.ObjectDeleteLast(m3) // prev == nil, next == nil

	n1 := diffNewServerObj(s)
	n2 := diffNewServerObj(s)
	s.CreateObjectAt(n1, nil, types.Pointf{X: 260, Y: 260})
	s.CreateObjectAt(n2, nil, types.Pointf{X: 265, Y: 260})
	s.ObjectsAddPending()
	s.ObjectDeleteLast(n2) // prev != nil in s.Objs.List
	s.ObjectDeleteLast(n1)

	// 4. ObjectsAddPending special branches:
	// - Destroyed pending obj with owner chain (owner -> nil)
	pOwn := diffNewServerObj(s)
	pDest := diffNewServerObj(s)
	pDest.SetOwner(pOwn)
	s.CreateObjectAt(pDest, pOwn, types.Pointf{X: 270, Y: 270})
	pDest.ObjFlags |= object.FlagDestroyed

	// - FlagShadow, FlagRespawn (!Quest), Update/Vel != 0, Collide != nil, Immobile SubClass&0x18 != 0 and == 0 (!VisibleEnable)
	pShad := diffNewServerObj(s)
	pShad.ObjClass = object.ClassImmobile
	pShad.ObjSubClass = 0x10 // &0x18 != 0 -> v6=false -> visible
	pShad.VelVec = types.Pointf{X: 1, Y: 0}
	for i := 1; i < s.Types.Count(); i++ {
		if ty := s.Types.ByInd(i); ty != nil && ty.Collide != nil {
			pShad.Collide = ty.Collide
			break
		}
	}
	s.CreateObjectAt(pShad, nil, types.Pointf{X: 280, Y: 280})
	pShad.ObjFlags |= object.FlagShadow | object.FlagRespawn

	pUnseen := diffNewServerObj(s)
	pUnseen.ObjClass = object.ClassImmobile
	pUnseen.ObjSubClass = 0 // &0x18 == 0, ^0>>7 != 0 -> v6=true, not VisibleEnable -> MakeUnseen
	s.CreateObjectAt(pUnseen, nil, types.Pointf{X: 285, Y: 285})

	ranAction := false
	s.Objs.QueueAction(func() { ranAction = true })
	s.ObjectsAddPending()
	require.True(t, ranAction)
	require.Equal(t, uint32(math.MaxUint32), pUnseen.Field37)

	// 5. CreateObjectAt: already active early return, Gold online FlagNoCollide, Team + Coop.
	s.CreateObjectAt(pUnseen, nil, types.Pointf{X: 10, Y: 10}) // already active -> early return

	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeCoop)
	noxflags.UnsetGame(noxflags.GameModeQuest)
	goldObj := diffNewServerObj(s)
	goldObj.TypeInd = uint16(s.Types.GoldID())
	goldObj.TeamVal.ID = tm.ID()
	s.CreateObjectAt(goldObj, nil, types.Pointf{X: 290, Y: 290})
	require.True(t, goldObj.Flags().Has(object.FlagNoCollide))
	s.ObjectsAddPending()

	// 6. deleteAllObjectsOfType: matches both top-level object and inventory item.
	holder := diffNewServerObj(s)
	holder.TypeInd = 1
	invMatch := diffNewServerObj(s)
	invMatch.TypeInd = uint16(s.Types.GoldID())
	holder.InvFirstItem = invMatch
	invMatch.InvHolder = holder
	s.CreateObjectAt(holder, nil, types.Pointf{X: 300, Y: 300})
	s.ObjectsAddPending()

	s.deleteAllObjectsOfType(s.Types.ByInd(s.Types.GoldID()))
	require.True(t, goldObj.Flags().Has(object.FlagDestroyed))
	require.True(t, invMatch.Flags().Has(object.FlagDestroyed))
}

func TestDifferentialObjectMethodsAndAccessors(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Map.Init()
	s.spells.Init(s)
	t.Cleanup(s.spells.Free)
	s.SetTickRate(30)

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

	// Nil and zero-server Object edge cases.
	var nilObj *Object
	zeroObj := &Object{}
	require.Nil(t, zeroObj.getServer())
	require.Nil(t, nilObj.Next())
	require.Nil(t, nilObj.TeamPtr())
	require.False(t, nilObj.HasTeam())
	require.Nil(t, nilObj.Team())
	nilObj.SetHealth(10)
	nilObj.SetMaxHealth(10)
	nilObj.SetMana(10)
	nilObj.SetMaxMana(10)
	nilObj.ApplyEnchant(server.ENCHANT_HASTED, 10, 1)
	nilObj.DisableEnchant(server.ENCHANT_HASTED)
	nilObj.SetPos(types.Pointf{X: 1, Y: 1})
	nilObj.sub_537540()
	nilObj.Enable(true)
	require.False(t, nilObj.DoDamage(nil, 10, object.DamageCrush))
	require.Equal(t, 0, nilObj.GetGold())
	nilObj.SetGold(10)
	nilObj.ChangeGold(5)

	// Setup player unit and monster unit.
	plSObj, plUD, pl := diffSetupPlayerUnit(t, s, player.Warrior, false)
	plSObj.TypeInd = uint16(s.Types.IndByID("NewPlayer"))
	plObj := asObjectS(plSObj)

	monSObj := diffNewServerObj(s)
	monSObj.TypeInd = 1
	monSObj.ObjClass = object.ClassMonster
	monH, freeMonH := alloc.New(server.HealthData{})
	t.Cleanup(freeMonH)
	monH.Cur = 40
	monH.Max = 100
	monSObj.HealthData = monH
	monUD, freeMonUD := alloc.New(server.MonsterUpdateData{})
	t.Cleanup(freeMonUD)
	monSObj.UpdateData = unsafe.Pointer(monUD)
	mdef, freeMDef := alloc.New(server.MonsterDef{})
	t.Cleanup(freeMDef)
	monUD.MonsterDef = mdef
	monObj := asObjectS(monSObj)

	// Simple accessors.
	require.Equal(t, plObj, asObject(unsafe.Pointer(plSObj)))
	_ = plObj.Owner()
	require.NotZero(t, plObj.UniqueKey())
	_ = plObj.ID()
	_ = plObj.ScriptID()
	_ = plObj.ObjScriptID()
	_ = plObj.String()
	_ = plObj.Class()
	_ = plObj.SubClass()
	_ = monObj.MonsterClass()
	_ = plObj.ArmorClass()
	_ = plObj.WeaponClass()
	_ = plObj.OtherClass()
	_ = plObj.SetExt()
	_ = plObj.GetExt()
	plObj.SetFlags(plObj.Flags())
	plObj.FlagsEnable(object.FlagEnabled)
	plObj.FlagsDisable(object.FlagAirborne)

	// Health / SetHealth / SetMaxHealth (SuddenDeath, negative, >max, monster, nil HealthData).
	noxflags.SetGame(noxflags.GameSuddenDeath)
	monObj.SetHealth(50)
	monObj.SetMaxHealth(80)
	noxflags.UnsetGame(noxflags.GameSuddenDeath)

	monObj.SetHealth(-5)
	monObj.SetHealth(500)
	monObj.SetMaxHealth(-5)
	monObj.SetMaxHealth(120)
	noHPObj := asObjectS(diffNewServerObj(s))
	noHPObj.HealthData = nil
	noHPObj.SetMaxHealth(50)

	// Mana / SetMana / SetMaxMana (player nil UD, player valid, obelisk nil UD, obelisk valid, negative, >max).
	plObj.SetMana(-1)
	plObj.SetMana(9999)
	plObj.SetMaxMana(-1)
	plObj.SetMaxMana(150)

	plNilUD := asObjectS(diffNewServerObj(s))
	plNilUD.ObjClass = object.ClassPlayer
	plNilUD.UpdateData = nil
	plNilUD.SetMana(10)
	plNilUD.SetMaxMana(10)

	obSObj := diffNewServerObj(s)
	obSObj.ObjClass = object.ClassImmobile
	obSObj.ObjSubClass = object.SubClass(object.OtherVisibleObelisk)
	obObj := asObjectS(obSObj)
	obObj.SetMana(10)
	obObj.SetMaxMana(10)
	obUD, freeObUD := alloc.New(server.ObeliskUpdateData{})
	t.Cleanup(freeObUD)
	obSObj.UpdateData = unsafe.Pointer(obUD)
	obObj.SetMaxMana(50)
	obObj.SetMana(25)

	// Speed / Strength / Movable / Find / Sync / Next / Inventory / Owned / Enchants / Score / Type / Team.
	_ = plObj.CurrentSpeed()
	_ = plObj.BaseSpeed()
	plObj.SetBaseSpeed(3.0)
	_ = plObj.Strength()
	plObj.SetStrength(50)
	_ = plObj.IsMovable()
	_ = plObj.FindByID("none")
	plObj.NeedSync()
	plObj.MakeUnseen()
	_ = plObj.Next()

	invItem := diffNewServerObj(s)
	invItem.TypeInd = 1
	plSObj.InvFirstItem = invItem
	invItem.InvHolder = plSObj
	_ = plObj.FirstItem()
	_ = asObjectS(invItem).NextItem()
	require.True(t, plObj.HasItem(invItem))
	require.Equal(t, 1, plObj.CountInventory(nil))
	require.Equal(t, 1, plObj.CountInventory(func(it *Object) bool { return it != nil }))
	require.Equal(t, 1, plObj.CountInventoryWithType(1))
	require.Len(t, plObj.Inventory(), 1)
	_ = plObj.Equipment()
	_ = plObj.NextOwned512()
	_ = plObj.FirstOwned516()
	_ = plObj.GetOwned516()
	plSObj.InvFirstItem = nil
	invItem.InvHolder = nil

	plObj.ApplyEnchant(32, 10, 1) // >= 32 guard
	plObj.DisableEnchant(32)
	plObj.ApplyEnchant(server.ENCHANT_HASTED, 30, 1)
	require.True(t, plObj.HasEnchant(server.ENCHANT_HASTED))
	_ = plObj.EnchantDur(server.ENCHANT_HASTED)
	_ = plObj.EnchantPower(server.ENCHANT_HASTED)
	plObj.DisableEnchant(server.ENCHANT_HASTED)
	plObj.ChangeScore(1)

	require.NotNil(t, plObj.ObjectType())
	badTypeObj := asObjectS(diffNewServerObj(s))
	badTypeObj.TypeInd = 9999
	require.Nil(t, badTypeObj.ObjectType())

	_ = plObj.TeamPtr()
	_ = plObj.HasTeam()
	_ = plObj.Team()
	require.True(t, plObj.TeamEqual(nil))
	tm := s.Teams.GetOrCreate(1)
	plObj.SetTeam(nil)
	plObj.SetTeam(tm)
	_ = plObj.TeamEqual(tm)

	monObj.SetMonsterStatus(object.MonStatusAlert)
	monObj.MonsterStatusEnable(object.MonStatusRunning)
	monObj.MonsterStatusDisable(object.MonStatusRunning)
	_ = plObj.Pos()
	_ = plObj.Vel()
	_ = plObj.Force()
	_ = plObj.Dir1()
	_ = plObj.Dir2()
	_ = plObj.Z()
	_ = plObj.Speed()

	// SetPos: immobile early return, player online + harpoon break + monster Collide.
	obObj.SetPos(types.Pointf{X: 100, Y: 100}) // ClassImmobile -> early return

	// Register plSObj in server's active player list with HarpoonTarg = monSObj so sub_537540 breaks harpoon.
	pl.Active = 1
	plUD.HarpoonTarg = monSObj
	plSObj.PosVec = types.Pointf{X: 200, Y: 200}
	pl.CameraFollowObj = nil
	pl.Field3680 = 0
	plObj.SetPos(types.Pointf{X: 250, Y: 260})
	require.Equal(t, types.Pointf{X: 250, Y: 260}, pl.Pos3632Vec)

	for i := 1; i < s.Types.Count(); i++ {
		if ty := s.Types.ByInd(i); ty != nil && ty.Collide != nil {
			monSObj.Collide = ty.Collide
			break
		}
	}
	monObj.SetPos(types.Pointf{X: 260, Y: 270})

	// Forces, Z, Push, Toggle, Enable, DeleteAfter, UpdateData getters.
	monObj.ApplyForce(types.Pointf{X: 1, Y: 1})
	monObj.SetZ(5)
	monObj.Push(types.Pointf{X: 1, Y: 0}, 2)
	monObj.PushTo(types.Pointf{X: 270, Y: 270})
	monObj.Enable(false)
	require.False(t, monObj.Toggle())
	require.True(t, monObj.Toggle())
	monObj.Enable(true)
	monObj.DeleteAfter(10)

	_ = plObj.UpdateDataPlayer()
	_ = monObj.UpdateDataMonster()
	mgenO := diffNewServerObj(s)
	mgenO.ObjClass = object.ClassMonsterGenerator
	_ = asObjectS(mgenO).UpdateDataMonsterGen()
	_ = obObj.UpdateDataObelisk()
	misO := diffNewServerObj(s)
	misO.ObjClass = object.ClassMissile
	_ = asObjectS(misO).UpdateDataMissile()
	elO := diffNewServerObj(s)
	elO.ObjClass = object.ClassElevator
	_ = asObjectS(elO).UpdateDataElevator()
	_ = plObj.UpdateDataMover()
	_ = plObj.ControllingPlayer()
	plObj.CallUpdate()

	// CallXfer: default XFer and custom/nil XFer.
	tmpXfer := filepath.Join(t.TempDir(), "xfer.bin")
	require.NoError(t, cryptfile.OpenGlobal(tmpXfer, cryptfile.WriteOnly, -1))
	t.Cleanup(func() { cryptfile.Close() })
	xferObj := diffNewServerObj(s)
	xferObj.TypeInd = 1
	xferObj.Xfer = legacy.Get_nox_xxx_XFerDefault_4F49A0()
	_ = asObjectS(xferObj).CallXfer(nil)
	xferObj.Xfer = nil
	_ = asObjectS(xferObj).CallXfer(nil)

	_ = monObj.CallDamage(plSObj, plSObj, 1, object.DamageCrush)
	monObj.CallCollide(0, 0)
	_ = monObj.CallPickup(invItem, 0, 0)
	_ = monObj.CallDrop(invItem, types.Pointf{X: 260, Y: 260})
	_ = plObj.DoDrop(nil)
	_ = plObj.DoDrop(invItem)
	_ = monObj.CanSee(plSObj)
	_ = monObj.FindOwnerChainPlayer()
	_ = monObj.HasOwner(plSObj)
	monObj.dropAllItems()

	// AI / script action wrappers.
	monObj.MoveTo(types.Pointf{X: 280, Y: 280})
	monObj.SetDir(10)
	monObj.LookAt(types.Pointf{X: 290, Y: 290})
	monObj.LookAtDir(1)
	monObj.LookAtDirection(ns4.Direction(1))
	monObj.LookWithAngle(45)
	monObj.LookAtObject(plObj)
	monObj.Freeze(true)
	monObj.Freeze(false)
	monObj.Wander()
	monObj.Return()
	monObj.Idle()
	_ = monObj.IsAttackedBy(plSObj)
	monObj.Follow(nil)
	monObj.Follow(scrObject{plObj})
	monObj.Flee(plObj, ns4.Frames(5))
	monObj.Flee(types.Pointf{X: 1, Y: 1}, ns4.Frames(5))
	monObj.SetAggression(0.5)
	_ = monObj.Aggression()
	monObj.SetRetreatLevel(0.2)
	_ = monObj.RetreatLevel()
	monObj.SetRegroupLevel(0.7)
	_ = monObj.RegroupLevel()
	monObj.Attack(nil)
	monObj.Attack(scrObject{plObj})
	monObj.Attack(nsObj{s: s, Object: plObj})
	monObj.Attack(types.Pointf{X: 300, Y: 300})
	monObj.HitRanged(types.Pointf{X: 300, Y: 300})
	monObj.Guard(types.Pointf{X: 200, Y: 200}, types.Pointf{X: 300, Y: 300}, 50)
	monObj.Hunt()

	plObj.AddGold(10)
	plObj.AddGold(-5)

	wp, freeWP := alloc.New(server.Waypoint{})
	t.Cleanup(freeWP)
	wp.Index = 1
	monObj.Move(nil)
	monSObj.ObjFlags |= object.FlagDead
	monObj.Move(wp)
	monSObj.ObjFlags &^= object.FlagDead
	monObj.Move(wp)
	monObj.Pause(ns4.Frames(5))

	// DoDamage: DamageTrue and normal damage.
	require.True(t, monObj.DoDamage(plSObj, 5, object.DamageTrue))
	_ = monObj.DoDamage(plSObj, 5, object.DamageCrush)

	// Display name & Chat.
	monObj.SetDisplayName("TestMon", color.White)
	_ = monObj.DisplayName()
	noxflags.SetGame(noxflags.GameModeCoop)
	monObj.Chat("test:msg")
	monObj.ChatStr("hello")
	monObj.DestroyChat()

	// CreateMover (both present and missing Mover type).
	mv := monObj.CreateMover(wp, 2.0)
	require.NotNil(t, mv)
	monObj.ZombieStayDown()
	monObj.RaiseZombie()

	// DoPickup, Equip, HasEquipment, Unequip.
	require.False(t, plObj.DoPickup(nil))
	require.False(t, plObj.Equip(nil))
	require.False(t, plObj.Unequip(nil))
	require.False(t, plObj.Unequip(invItem))

	// Coop player pickup with frame mismatch + non-gold item.
	s.SetFrame(55)
	saveMemmapBytes(t, 0x5D4594, 2386844, 4)
	*memmap.PtrUint32(0x5D4594, 2386844) = 0
	pickItem := diffNewServerObj(s)
	pickItem.TypeInd = 1
	pickItem.Weight = 1
	// First fail pickup (Pickup == nil? No, use already held item).
	for i := 1; i < s.Types.Count(); i++ {
		if ty := s.Types.ByInd(i); ty != nil && ty.Pickup != nil && ty.Class().Has(object.ClassFood) && !ty.SubClass().AsFood().Has(object.FoodPotion) {
			pickItem.Pickup = ty.Pickup
			break
		}
	}
	pickItem.InvHolder = monSObj
	require.False(t, plObj.DoPickup(pickItem))
	require.False(t, plObj.Equip(pickItem)) // !HasItem && !DoPickup -> false
	pickItem.InvHolder = nil
	require.True(t, plObj.DoPickup(pickItem))

	// Equip pending item -> queues action!
	pendEquip := diffNewServerObj(s)
	pendEquip.TypeInd = 1
	pendEquip.ObjFlags = object.FlagPending
	require.True(t, plObj.Equip(pendEquip))
	pendEquip.ObjFlags = 0
	s.ObjectsAddPending() // runs queued Equip action!

	// Equip & Unequip weapon item.
	swordID := s.Types.IndByID("Longsword")
	if swordID > 0 {
		sw := s.NewObjectByTypeInd(swordID)
		sw.Weight = 1
		_ = plObj.Equip(sw)
		_ = plObj.HasEquipment(sw)
		if plObj.HasEquipment(sw) {
			_ = plObj.Unequip(sw)
		}
	}
	// Ensure Unequip when HasEquipment is true (set FlagEquipped directly if needed).
	eqItem := diffNewServerObj(s)
	eqItem.InvHolder = plSObj
	eqItem.ObjFlags = object.FlagEquipped
	plSObj.InvFirstItem = eqItem
	require.True(t, plObj.HasEquipment(eqItem))
	_ = plObj.Unequip(eqItem)
	plSObj.InvFirstItem = nil

	// Lock / RestoreHealth / Regen.
	_ = monObj.IsLocked()
	monObj.Lock(true)
	monObj.RestoreHealth(0)
	monObj.RestoreHealth(10)
	monObj.SetHealthRegenToMaxDur(time.Second)
	monObj.SetHealthRegenPerFrame(0.5)

	// Gold methods: gold object, player, other.
	goldSObj := diffNewServerObj(s)
	goldSObj.Init = legacy.Get_nox_xxx_unitInitGold_4F04B0()
	gInit, freeGInit := alloc.New(server.GoldInitData{})
	t.Cleanup(freeGInit)
	gInit.Amount = 100
	goldSObj.InitData = unsafe.Pointer(gInit)
	goldO := asObjectS(goldSObj)
	require.Equal(t, 100, goldO.GetGold())
	goldO.SetGold(250)
	require.Equal(t, 250, goldO.GetGold())
	goldO.ChangeGold(50)
	require.Equal(t, 300, goldO.GetGold())

	_ = plObj.GetGold()
	plObj.SetGold(50)
	plObj.ChangeGold(10)
	require.Equal(t, 0, monObj.GetGold())

	// Cast, Action stack, CountSubOfType, SetTrapSpells, unitIsUnitTT, forcedialog, startShopDialog, MonsterIsInjured, etc.
	require.False(t, plObj.Cast(spell.SPELL_INVALID, 1, nil))
	require.False(t, plObj.Cast(spell.SPELL_LIGHT, 0, nil))
	_ = plObj.Cast(spell.SPELL_LIGHT, 1, nil)
	_ = plObj.Cast(spell.SPELL_LIGHT, 1, monObj)

	monObj.ClearActionStack()
	monObj.MonsterPushAction(ai.ACTION_IDLE)
	_ = monObj.MonsterActionIsScheduled(ai.ACTION_IDLE)
	_ = nox_xxx_unitIsUnitTT_4E7C80(monSObj, 1)
	bomber := diffNewServerObj(s)
	asObjectS(bomber).SetTrapSpells(spell.SPELL_LIGHT)
	nox_xxx_script_forcedialog_548CD0(plSObj, monSObj)

	// nox_xxx_startShopDialog_548DE0 guards & success.
	nox_xxx_startShopDialog_548DE0(plSObj, monSObj, sound.SoundNone, "")
	nox_xxx_startShopDialog_548DE0(nil, monSObj, sound.SoundNone, "hello")
	nox_xxx_startShopDialog_548DE0(plSObj, nil, sound.SoundNone, "hello")
	nox_xxx_startShopDialog_548DE0(plSObj, monSObj, sound.SoundNone, "hello")
	require.Equal(t, monSObj, plUD.DialogWith)

	_ = monObj.MonsterIsInjured()
	_ = monObj.MonsterLookAtDamager()
	monObj.SetColor(0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	monObj.SetShopText("shop:hi")
	_ = sub_534020(monSObj)

	// CreateMover when Mover type is absent -> returns nil.
	s.FreeObjectTypes()
	require.Nil(t, monObj.CreateMover(wp, 1.0))
}

func TestDifferentialPlayerSetState(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.spells.Init(s)
	t.Cleanup(s.spells.Free)
	s.SetTickRate(30)
	s.SetFrame(100)

	u, ud, pl := diffSetupPlayerUnit(t, s, player.Warrior, false)

	// 1. Dead player cannot transition to non-3/4 states.
	u.ObjFlags = object.FlagDead
	require.False(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState1))
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState3))
	u.ObjFlags = 0

	// 2. Non-coop airborne cannot enter PlayerState30.
	noxflags.UnsetGame(2048)
	u.ObjFlags = object.FlagAirborne
	require.False(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState30))
	u.ObjFlags = 0
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState30))
	require.Equal(t, s.Frame(), ud.Field41)

	// 3. Taunt states blocked by Berserk or PlayerState12.
	s.Abils.Reset()
	s.Abils.GetFor(u).ExecList = &server.ExecAbilityClass{Abil: server.AbilityBerserk, Active: 1}
	require.False(t, nox_xxx_playerSetState_4FA020(u, server.PlayerStateLaugh))
	s.Abils.Reset()

	ud.State = server.PlayerState12
	require.False(t, nox_xxx_playerSetState_4FA020(u, server.PlayerStateShakeFist))

	// 4. Taunt transitions when allowed (ShakeFist, Laugh, Point).
	ud.State = server.PlayerState0
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerStateShakeFist))
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerStateLaugh))
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerStatePoint))

	// 5. PlayerState1 + Warcry active blocks non-3/4 transitions.
	ud.State = server.PlayerState1
	s.Abils.GetFor(u).ExecList = &server.ExecAbilityClass{Abil: server.AbilityWarcry, Active: 1}
	require.False(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState0))
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState4))
	s.Abils.Reset()

	// 6. PlayerState1 LABEL_26:
	// 6a. Field0 > Frame -> returns false.
	ud.State = server.PlayerState1
	ud.Field0 = s.Frame() + 50
	require.False(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState1))

	// 6b. Field0 <= Frame with WeaponEquip != 0.
	ud.Field0 = s.Frame()
	pl.WeaponEquip = 1
	require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState1))

	// 6c. Field0 <= Frame with WeaponEquip == 0 (Warrior loop to hit Rand > 75 -> Field8 = 25).
	pl.WeaponEquip = 0
	hit25 := false
	for i := 0; i < 64; i++ {
		ud.Field0 = 0
		require.True(t, nox_xxx_playerSetState_4FA020(u, server.PlayerState1))
		if *(*uint8)(unsafe.Pointer(&pl.Field8)) == 25 {
			hit25 = true
			break
		}
	}
	require.True(t, hit25)
}
