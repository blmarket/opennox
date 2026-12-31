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
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func diffSetupPlayerUnit(t *testing.T, s *Server, plClass player.Class, female bool) (*server.Object, *server.PlayerUpdateData, *server.Player) {
	t.Helper()
	pl := s.Players.ByIndRaw(0)
	origPl := *pl
	t.Cleanup(func() { *pl = origPl })
	pl.PlayerInd = 0
	pl.Info().SetPlayerClass(plClass)
	if female {
		pl.Info().SetIsFemale(1)
	} else {
		pl.Info().SetIsFemale(0)
	}

	u := diffNewServerObj(s)
	u.ObjClass = object.ClassPlayer
	u.CarryCapacity = 50
	u.PosVec = types.Pointf{X: 300, Y: 300}
	h, freeH := alloc.New(server.HealthData{})
	t.Cleanup(freeH)
	h.Cur = 50
	h.Max = 100
	u.HealthData = h

	ud, freeUD := alloc.New(server.PlayerUpdateData{})
	t.Cleanup(freeUD)
	ud.Player = pl
	ud.ManaCur = 30
	ud.ManaMax = 100
	u.UpdateData = unsafe.Pointer(ud)
	pl.PlayerUnit = u
	return u, ud, pl
}

func TestDifferentialObjectPickup(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())

	// 1. nox_xxx_inventoryServPlace_4F36F0 guards & success path.
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(nil, nil, 0, 0))
	u, ud, _ := diffSetupPlayerUnit(t, s, player.Warrior, false)
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, nil, 0, 0))

	it := diffNewServerObj(s)
	it.TypeInd = 1
	it.Weight = 2
	// CarryCapacity == 0
	u.CarryCapacity = 0
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	u.CarryCapacity = 50

	// Item destroyed
	it.ObjFlags = object.FlagDestroyed
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	it.ObjFlags = 0

	// Unit dead
	u.ObjFlags = object.FlagDead
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	u.ObjFlags = 0

	// Type not allowed
	typ1 := s.Types.ByInd(1)
	origAllowed := typ1.Allowed()
	typ1.SetAllowed(false)
	t.Cleanup(func() { typ1.SetAllowed(origAllowed) })
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	typ1.SetAllowed(true)

	// Non-unit holder
	u.ObjClass = object.ClassSimple
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	u.ObjClass = object.ClassPlayer

	// CallPickup returns false (default pickup rejects item that already has InvHolder).
	var defaultPickup *server.PickupFunc
	var anyCollide *server.CollideFunc
	for i := 1; i < s.Types.Count(); i++ {
		ty := s.Types.ByInd(i)
		if ty == nil {
			continue
		}
		if defaultPickup == nil && ty.Pickup != nil && ty.Class().Has(object.ClassFood) && !ty.SubClass().AsFood().Has(object.FoodPotion) {
			defaultPickup = ty.Pickup
		}
		if anyCollide == nil && ty.Collide != nil {
			anyCollide = ty.Collide
		}
	}
	require.NotNil(t, defaultPickup)
	it.Pickup = defaultPickup
	it.InvHolder = u
	require.False(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	it.InvHolder = nil

	// CallPickup returns true + FlagNoCollide + Collide != nil + ScriptPickup.Func != -1.
	it.ObjFlags = object.FlagNoCollide
	it.Collide = anyCollide
	it.ScriptPickup.Func = 0
	it.ScriptPickup.Flags = 1
	require.True(t, nox_xxx_inventoryServPlace_4F36F0(u, it, 0, 0))
	require.False(t, it.Flags().Has(object.FlagNoCollide))
	require.Equal(t, int32(-1), it.ScriptPickup.Func)

	// 2. nox_xxx_pickupDefault_4F31E0 branches:
	// 2a. Team mismatch (non-quest mode)
	noxflags.UnsetGame(noxflags.GameModeQuest)
	tm := s.Teams.GetOrCreate(1)
	require.NotNil(t, tm)
	teamItem := diffNewServerObj(s)
	teamItem.TypeInd = 1
	teamItem.TeamVal.ID = tm.ID()
	u.TeamVal.ID = 0
	require.False(t, nox_xxx_pickupDefault_4F31E0(u, teamItem, 0, 0))

	// 2b. Item already has InvHolder
	heldItem := diffNewServerObj(s)
	heldItem.InvHolder = u
	require.False(t, nox_xxx_pickupDefault_4F31E0(u, heldItem, 0, 0))

	// 2c. CarryCapacity == 0
	freeItem := diffNewServerObj(s)
	freeItem.Weight = 1
	u.CarryCapacity = 0
	require.False(t, nox_xxx_pickupDefault_4F31E0(u, freeItem, 0, 0))
	u.CarryCapacity = 5

	// 2d. Weight exceeded (sum existing inventory weight + item.Weight > CarryCapacity*2)
	heavyItem := diffNewServerObj(s)
	heavyItem.Weight = 50
	require.False(t, nox_xxx_pickupDefault_4F31E0(u, heavyItem, 0, 0))
	u.CarryCapacity = 100

	// 2e. Food max count: non-quest/coop (3) and quest/coop (9).
	appleID := uint16(s.Types.IndByID("RedApple"))
	if appleID == 0 {
		appleID = 1
	}
	u.InvFirstItem = nil
	for i := 0; i < 3; i++ {
		ap := diffNewServerObj(s)
		ap.TypeInd = appleID
		ap.ObjClass = object.ClassFood
		ap.Weight = 1
		require.True(t, nox_xxx_pickupDefault_4F31E0(u, ap, 0, 0))
	}
	ap4 := diffNewServerObj(s)
	ap4.TypeInd = appleID
	ap4.ObjClass = object.ClassFood
	ap4.Weight = 1
	require.False(t, nox_xxx_pickupDefault_4F31E0(u, ap4, 0, 0))

	noxflags.SetGame(noxflags.GameModeCoop)
	for i := 3; i < 9; i++ {
		ap := diffNewServerObj(s)
		ap.TypeInd = appleID
		ap.ObjClass = object.ClassFood
		ap.Weight = 1
		require.True(t, nox_xxx_pickupDefault_4F31E0(u, ap, 0, 0))
	}
	ap10 := diffNewServerObj(s)
	ap10.TypeInd = appleID
	ap10.ObjClass = object.ClassFood
	ap10.Weight = 1
	require.False(t, nox_xxx_pickupDefault_4F31E0(u, ap10, 0, 0))
	noxflags.UnsetGame(noxflags.GameModeCoop)
	u.InvFirstItem = nil

	// 3. nox_objectPickupAudEvent_4F3D50: nil guards, fail, success with PickupSound == 0 and != 0.
	require.False(t, nox_objectPickupAudEvent_4F3D50(nil, nil, 0, 0))
	require.False(t, nox_objectPickupAudEvent_4F3D50(u, nil, 0, 0))
	require.False(t, nox_objectPickupAudEvent_4F3D50(u, heldItem, 0, 0))

	var noSndInd, withSndInd uint16
	for ind := 1; ind < s.Types.Count(); ind++ {
		if s.PickupSound(uint16(ind)) == 0 && noSndInd == 0 {
			noSndInd = uint16(ind)
		}
		if s.PickupSound(uint16(ind)) != 0 && withSndInd == 0 {
			withSndInd = uint16(ind)
		}
	}
	pNoSnd := diffNewServerObj(s)
	pNoSnd.TypeInd = noSndInd
	pNoSnd.Weight = 1
	require.True(t, nox_objectPickupAudEvent_4F3D50(u, pNoSnd, 0, 0))

	pWithSnd := diffNewServerObj(s)
	pWithSnd.TypeInd = withSndInd
	pWithSnd.Weight = 1
	require.True(t, nox_objectPickupAudEvent_4F3D50(u, pWithSnd, 0, 0))

	// 4. sub_57B370 & nox_xxx_playerClassCanUseItem_57B3D0:
	origCheat := cheatAllowAll
	t.Cleanup(func() { cheatAllowAll = origCheat })
	cheatAllowAll = true
	require.True(t, nox_xxx_playerClassCanUseItem_57B3D0(pNoSnd, player.Warrior))
	cheatAllowAll = false

	// Weapon/Wand not found vs found
	require.Equal(t, byte(0), sub_57B370(object.ClassWeapon, 0, 999999))
	if wID := s.Types.IndByID("Longsword"); wID > 0 {
		_ = sub_57B370(object.ClassWeapon, 0, wID)
	}
	// Armor not found vs found
	require.Equal(t, byte(0), sub_57B370(object.ClassArmor, 0, 999999))
	for aID := 1; aID < s.Types.Count(); aID++ {
		if s.Modif.Nox_xxx_equipClothFindDefByTT413270(aID) != nil {
			_ = sub_57B370(object.ClassArmor, 0, aID)
			break
		}
	}
	// Food subclass
	_ = sub_57B370(object.ClassFood, object.SubClass(object.FoodManaPotion), 1)
	// Other class -> 0xFF
	require.Equal(t, byte(0xFF), sub_57B370(object.ClassSimple, 0, 1))

	// 5. nox_xxx_pickupPotion_4F37D0:
	makePotion := func(sub object.FoodClass, val int32) *server.Object {
		p := diffNewServerObj(s)
		p.TypeInd = 1
		p.ObjClass = object.ClassFood
		p.ObjSubClass = object.SubClass(sub)
		p.Weight = 1
		use, freeUse := alloc.New(server.PotionUseData{})
		t.Cleanup(freeUse)
		use.Value = val
		p.UseData.SetPtr(unsafe.Pointer(use))
		return p
	}

	// 5a. Class restriction failure (flags 0x2000 set, 4096 unset, Warrior cannot use ManaPotion).
	noxflags.SetGame(0x2000)
	noxflags.UnsetGame(4096)
	manaPot := makePotion(object.FoodManaPotion, 20)
	require.False(t, nox_xxx_pickupPotion_4F37D0(u, manaPot, 0, 0))
	noxflags.UnsetGame(0x2000)

	// 5b. Auto-consume HealthPotion (Cur + dhp < Max)
	u.HealthData.Cur = 10
	u.HealthData.Max = 100
	hpPot := makePotion(object.FoodHealthPotion, 10)
	require.True(t, nox_xxx_pickupPotion_4F37D0(u, hpPot, 0, 0))

	// 5c. Auto-consume ManaPotion (ManaCur + dmp < ManaMax)
	ud.ManaCur = 10
	ud.ManaMax = 100
	manaPot2 := makePotion(object.FoodManaPotion, 10)
	require.True(t, nox_xxx_pickupPotion_4F37D0(u, manaPot2, 0, 0))

	// 5d. Auto-consume CurePoisonPotion (Poison540 != 0)
	u.Poison540 = 1
	curePot := makePotion(object.FoodCurePoisonPotion, 1)
	require.True(t, nox_xxx_pickupPotion_4F37D0(u, curePot, 0, 0))

	// 5e. Fallback to inventory pickup (when full HP, not consumed -> pickupDefault + SoundPotionPickup)
	u.HealthData.Cur = 100
	u.HealthData.Max = 100
	u.InvFirstItem = nil
	fullPot := makePotion(object.FoodHealthPotion, 50)
	require.True(t, nox_xxx_pickupPotion_4F37D0(u, fullPot, 0, 0))
}

func TestDifferentialObjectUse(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.spells.Init(s)
	t.Cleanup(s.spells.Free)
	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())

	u, ud, pl := diffSetupPlayerUnit(t, s, player.Wizard, false)
	pl.CursorVec = image.Point{X: 320, Y: 320}

	makeFood := func(sub object.FoodClass, val int32) *server.Object {
		it := diffNewServerObj(s)
		it.ObjClass = object.ClassFood
		it.ObjSubClass = object.SubClass(sub)
		use, freeUse := alloc.New(server.ConsumeUseData{})
		t.Cleanup(freeUse)
		use.Value = val
		it.UseData.SetPtr(unsafe.Pointer(use))
		return it
	}

	// 1. nox_xxx_useConsume_53EE10:
	// Non-food
	nonFood := diffNewServerObj(s)
	nonFood.ObjClass = object.ClassSimple
	require.True(t, nox_xxx_useConsume_53EE10(u, nonFood))
	// Potion subclass
	require.True(t, nox_xxx_useConsume_53EE10(u, makeFood(object.FoodPotion, 10)))
	// Nil UseData
	noUse := diffNewServerObj(s)
	noUse.ObjClass = object.ClassFood
	require.True(t, nox_xxx_useConsume_53EE10(u, noUse))
	// Full HP
	u.HealthData.Cur = 100
	u.HealthData.Max = 100
	require.True(t, nox_xxx_useConsume_53EE10(u, makeFood(object.FoodSimple, 10)))

	// Male player eating Simple, Apple, Jug.
	pl.Info().SetIsFemale(0)
	for _, sub := range []object.FoodClass{object.FoodSimple, object.FoodApple, object.FoodJug} {
		u.HealthData.Cur = 50
		require.True(t, nox_xxx_useConsume_53EE10(u, makeFood(sub, 5)))
	}
	// Female player eating Simple, Apple, Jug.
	pl.Info().SetIsFemale(1)
	for _, sub := range []object.FoodClass{object.FoodSimple, object.FoodApple, object.FoodJug} {
		u.HealthData.Cur = 50
		require.True(t, nox_xxx_useConsume_53EE10(u, makeFood(sub, 5)))
	}
	// Non-player (monster) eating food.
	mon := diffNewServerObj(s)
	mon.ObjClass = object.ClassMonster
	monH, freeMonH := alloc.New(server.HealthData{})
	t.Cleanup(freeMonH)
	monH.Cur = 20
	monH.Max = 100
	mon.HealthData = monH
	require.True(t, nox_xxx_useConsume_53EE10(mon, makeFood(object.FoodSimple, 5)))

	// 2. nox_xxx_useMushroom_53ECE0: poisoned and not poisoned.
	u.Poison540 = 1
	require.True(t, nox_xxx_useMushroom_53ECE0(u, diffNewServerObj(s)))
	u.Poison540 = 0
	require.True(t, nox_xxx_useMushroom_53ECE0(u, diffNewServerObj(s)))

	// 3. nox_xxx_useCiderConfuse_53EF00: nil guards + normal use.
	require.True(t, nox_xxx_useCiderConfuse_53EF00(nil, nil))
	u.HealthData.Cur = 50
	require.True(t, nox_xxx_useCiderConfuse_53EF00(u, makeFood(object.FoodJug, 5)))

	// 4. nox_xxx_useEnchant_53ED60: with and without UseDataEnchant.
	encItem := diffNewServerObj(s)
	encData, freeEnc := alloc.New(server.EnchantUseData{})
	t.Cleanup(freeEnc)
	encData.Enchant = int32(server.ENCHANT_HASTED)
	encData.Dur = 30
	encItem.UseData.SetPtr(unsafe.Pointer(encData))
	require.True(t, nox_xxx_useEnchant_53ED60(u, encItem))
	require.True(t, nox_xxx_useEnchant_53ED60(u, diffNewServerObj(s)))

	// 5. nox_xxx_useCast_53ED90: player target and non-player target.
	castItem := diffNewServerObj(s)
	castData, freeCast := alloc.New(server.CastUseData{})
	t.Cleanup(freeCast)
	castData.Spell = int32(spell.SPELL_LIGHT)
	castItem.UseData.SetPtr(unsafe.Pointer(castData))
	require.True(t, nox_xxx_useCast_53ED90(u, castItem))
	require.True(t, nox_xxx_useCast_53ED90(mon, castItem))

	// 6. nox_xxx_usePotion_53EF70:
	// 6a. Dead player returns false.
	u.ObjFlags = object.FlagDead
	require.False(t, nox_xxx_usePotion_53EF70(u, diffNewServerObj(s)))
	u.ObjFlags = 0

	// 6b. Health + Mana + CurePoison + all 8 enchant subclasses + Shield potion!
	u.HealthData.Cur = 20
	u.HealthData.Max = 100
	ud.ManaCur = 20
	ud.ManaMax = 100
	u.Poison540 = 1
	megaPot := diffNewServerObj(s)
	megaPot.ObjClass = object.ClassFood
	megaPot.ObjSubClass = object.SubClass(
		object.FoodHealthPotion |
			object.FoodManaPotion |
			object.FoodCurePoisonPotion |
			object.FoodHastePotion |
			object.FoodInvisibilityPotion |
			object.FoodFireProtectPotion |
			object.FoodShockProtectPotion |
			object.FoodPoisonProtectPotion |
			object.FoodInvulnerabilityPotion |
			object.FoodInfravisionPotion |
			object.FoodVampirismPotion |
			object.FoodShieldPotion,
	)
	potData, freePot := alloc.New(server.PotionUseData{})
	t.Cleanup(freePot)
	potData.Value = 10
	megaPot.UseData.SetPtr(unsafe.Pointer(potData))
	require.True(t, nox_xxx_usePotion_53EF70(u, megaPot))

	// 6c. Potion with nothing consumed (full HP, full mana, not poisoned, no enchant/shield).
	u.HealthData.Cur = 100
	u.HealthData.Max = 100
	ud.ManaCur = 100
	ud.ManaMax = 100
	u.Poison540 = 0
	noopPot := diffNewServerObj(s)
	noopPot.ObjClass = object.ClassFood
	noopPot.ObjSubClass = object.SubClass(object.FoodHealthPotion)
	noopPot.UseData.SetPtr(unsafe.Pointer(potData))
	require.True(t, nox_xxx_usePotion_53EF70(u, noopPot))
}

func TestDifferentialObjectDeathBall(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())
	require.NoError(t, s.Balance.Read())

	// 1. Pure math helpers: sub_57B770 and nox_xxx_collideReflect_57B810.
	v := types.Pointf{X: 10, Y: 5}
	sub_57B770(&v, types.Pointf{X: 1, Y: 0})
	require.NotZero(t, v.X)

	r1 := types.Pointf{X: 3, Y: 4}
	nox_xxx_collideReflect_57B810(&types.Pointf{X: -1, Y: 1}, &r1)
	require.Equal(t, types.Pointf{X: 4, Y: 3}, r1)

	r2 := types.Pointf{X: 3, Y: 4}
	nox_xxx_collideReflect_57B810(&types.Pointf{X: 1, Y: 1}, &r2)
	require.Equal(t, types.Pointf{X: -4, Y: -3}, r2)

	// 2. traceHitResult when no wall hit yet -> nil.
	require.Nil(t, traceHitResult())

	// 3. nox_xxx_collideDeathBall_4E9E90:
	ball := diffNewServerObj(s)
	ball.TypeInd = uint16(s.Types.DeathBallID())
	ball.ObjClass = object.ClassMissile
	ball.Collide = s.Types.ByInd(s.Types.DeathBallID()).Collide
	ball.PrevPos = types.Pointf{X: 100, Y: 100}
	ball.VelVec = types.Pointf{X: 5, Y: 5}

	// 3a. Collide with door (both dot > 0 and dot <= 0).
	door := diffNewServerObj(s)
	door.ObjClass = object.ClassDoor
	doorUD, freeDoorUD := alloc.New(server.DoorUpdateData{})
	t.Cleanup(freeDoorUD)
	doorUD.Angle = 0
	door.UpdateData = unsafe.Pointer(doorUD)
	door.PosVec = types.Pointf{X: 100, Y: 200}
	nox_xxx_collideDeathBall_4E9E90(ball, door, nil)
	door.PosVec = types.Pointf{X: 100, Y: 0}
	nox_xxx_collideDeathBall_4E9E90(ball, door, nil)

	// 3b. Collide with non-door target.
	targ := diffNewServerObj(s)
	targ.PosVec = types.Pointf{X: 120, Y: 120}
	nox_xxx_collideDeathBall_4E9E90(ball, targ, nil)

	// 3c. Collide with wall via legacy.Sub_537770 so traceHitResult() != nil AND direct call with traceHitResult() == nil.
	pos := types.Pointf{X: 1, Y: 1}
	nox_xxx_collideDeathBall_4E9E90(ball, nil, &pos)

	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	s.Walls.Reset()
	s.Map.Init()
	w := s.Walls.CreateAtGrid(image.Pt(6, 6))
	require.NotNil(t, w)
	w.Dir0 = 0
	w.Flags4 = wall.FlagBreakable
	ball.PosVec = types.Pointf{X: float32(5*common.GridStep + 11), Y: float32(6*common.GridStep + 11)}
	ball.PrevPos = ball.PosVec
	ball.NewPos = types.Pointf{X: float32(7*common.GridStep + 11), Y: float32(6*common.GridStep + 11)}
	ball.VelVec = types.Pointf{X: 10, Y: 0}
	legacy.Sub_537770(ball)

	// 4. nox_xxx_deathBallCreateFragments_52BD30.
	ball.PosVec = types.Pointf{X: 300, Y: 300}
	nox_xxx_deathBallCreateFragments_52BD30(ball)

	// 5. nox_xxx_updateDeathBall_53D080:
	// Place two visible death balls, one non-deathball missile, and one death ball occluded by wall (6,6).
	s.SetTickRate(30)
	s.SetFrame(1) // Frame % (TickRate/3) != 0
	addMissile := func(typ int, pos types.Pointf) *server.Object {
		m := diffNewServerObj(s)
		m.TypeInd = uint16(typ)
		m.ObjClass = object.ClassMissile
		m.ObjFlags = object.FlagActive
		m.PosVec = pos
		m.NewPos = pos
		m.Shape.Kind = server.ShapeKindCircle
		m.Shape.Circle.R = 5
		m.UpdateCollider(pos)
		s.Map.AddObjectToIndex(m)
		return m
	}
	b1 := addMissile(s.Types.DeathBallID(), types.Pointf{X: float32(5*common.GridStep + 11), Y: float32(6*common.GridStep + 11)})
	b1.Field32 = 0
	_ = addMissile(s.Types.DeathBallID(), types.Pointf{X: float32(5*common.GridStep + 15), Y: float32(6*common.GridStep + 11)})
	_ = addMissile(s.Types.DeathBallID(), types.Pointf{X: float32(7*common.GridStep + 11), Y: float32(6*common.GridStep + 11)})
	_ = addMissile(1, types.Pointf{X: float32(5*common.GridStep + 13), Y: float32(6*common.GridStep + 11)})

	nox_xxx_updateDeathBall_53D080(b1)

	// Second run with df > 10 and df > SecToFrames(4): triggers nearby damage and timeout delete!
	b3 := diffNewServerObj(s)
	b3.TypeInd = uint16(s.Types.DeathBallID())
	b3.ObjClass = object.ClassMissile
	b3.PosVec = types.Pointf{X: 800, Y: 800}
	b3.Field32 = 0
	s.SetFrame(s.SecToFrames(5))
	nox_xxx_updateDeathBall_53D080(b3)
}
