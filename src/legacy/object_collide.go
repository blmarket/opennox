package legacy

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_collideDeathBall_4E9E90 func(a1, a2 *server.Object, pos *types.Pointf)
	Nox_xxx_castCounterSpell_52BBB0 func(cspl spell.ID, a2, a3, a4 *server.Object, sa *server.SpellAcceptArg, lvl int) int
	Nox_xxx_changeOwner_52BE40      func(a1, a2 *server.Object)
)

// Canonical permanent descriptors for server.Object.Collide callbacks.
// DefaultCollide, ElevatorCollide, and TelekinesisCollide share collideFuncDefault.
var (
	collideFuncDefault           = server.NewCollide("nox_objectCollideDefault", collideDefaultAdapter)
	collideFuncMonster           = server.NewCollide("nox_xxx_collideMonsterEventProc_4E83B0", collideMonsterAdapter)
	collideFuncPlayer            = server.NewCollide("nox_xxx_collidePlayer_4E8460", collidePlayerAdapter)
	collideFuncProjectile        = server.NewCollide("nox_xxx_collideProjectileGeneric_4E87B0", collideProjectileAdapter)
	collideFuncProjectileSpark   = server.NewCollide("nox_xxx_collideProjectileSpark_4E8880", collideProjectileSparkAdapter)
	collideFuncDoor              = server.NewCollide("nox_xxx_collideDoor_4E8AC0", collideDoorAdapter)
	collideFuncPickup            = server.NewCollide("nox_xxx_collidePickup_4E8DF0", collidePickupAdapter)
	collideFuncExit              = server.NewCollide("nox_xxx_collideExit_4E9090", collideExitAdapter)
	collideFuncDamage            = server.NewCollide("nox_xxx_collideDamage_4E9430", collideDamageAdapter)
	collideFuncManaDrain         = server.NewCollide("nox_xxx_collideManadrain_4E9490", collideManaDrainAdapter)
	collideFuncBomb              = server.NewCollide("nox_xxx_collideBomb_4E96F0", collideBombAdapter)
	collideFuncSparkExplosion    = server.NewCollide("nox_xxx_fireballCollide_4E9AC0", collideSparkExplosionAdapter)
	collideFuncChest             = server.NewCollide("nox_xxx_collideChest_4E9C40", collideChestAdapter)
	collideFuncWallReflect       = server.NewCollide("nox_xxx_collideSulphurShot2_4E9D80", collideWallReflectAdapter)
	collideFuncWallReflectSpark  = server.NewCollide("nox_xxx_collideWallReflectSpark_4EA200", collideWallReflectSparkAdapter)
	collideFuncPixie             = server.NewCollide("nox_xxx_collidePixie_4EA080", collidePixieAdapter)
	collideFuncOwn               = server.NewCollide("sub_4EA2C0", collideOwnAdapter)
	collideFuncSpark             = server.NewCollide("nox_xxx_collideSpark_4EA300", collideSparkAdapter)
	collideFuncBarrel            = server.NewCollide("sub_4EAAA0", collideBarrelAdapter)
	collideFuncAudioEvent        = server.NewCollide("sub_4EAAD0", collideAudioEventAdapter)
	collideFuncTrigger           = server.NewCollide("nox_xxx_collideTrigger_54FCD0", collideTriggerAdapter)
	collideFuncTeleport          = server.NewCollide("sub_4EACA0", collideTeleportAdapter)
	collideFuncAwardSpell        = server.NewCollide("nox_xxx_collideSpellPedestal_4EAD20", collideAwardSpellAdapter)
	collideFuncDie               = server.NewCollide("nox_xxx_collideDie_4E99B0", collideDieAdapter)
	collideFuncGlyph             = server.NewCollide("nox_xxx_collideGlyph_4E9A00", collideGlyphAdapter)
	collideFuncSpellProjectile   = server.NewCollide("nox_xxx_spellFlyCollide_4E9500", collideSpellProjectileAdapter)
	collideFuncBoom              = server.NewCollide("nox_xxx_collideBoom_4E9770", collideBoomAdapter)
	collideFuncSign              = server.NewCollide("nox_xxx_collideSign_4EAB40", collideSignAdapter)
	collideFuncPentagram         = server.NewCollide("nox_xxx_collidePentagram_4EAB20", collidePentagramAdapter)
	collideFuncSpiderSpit        = server.NewCollide("nox_xxx_collideWebbing_4EA380", collideSpiderSpitAdapter)
	collideFuncDeathBall         = server.NewCollide("nox_xxx_collideDeathBall_4E9E90", collideDeathBallAdapter)
	collideFuncDeathBallFragment = server.NewCollide("nox_xxx_collideDeathBallFragment_4E9FE0", collideDeathBallFragmentAdapter)
	collideFuncFist              = server.NewCollide("nox_xxx_collideFist_4EADF0", collideFistAdapter)
	collideFuncTeleportWake      = server.NewCollide("nox_xxx_collideTeleportWake_4EAE30", collideTeleportWakeAdapter)
	collideFuncFlag              = server.NewCollide("sub_4EA400", collideFlagAdapter)
	collideFuncChakramInMotion   = server.NewCollide("nox_xxx_collideChakram_4EAF00", collideChakramInMotionAdapter)
	collideFuncArrow             = server.NewCollide("nox_xxx_collideArrow_4EB490", collideArrowAdapter)
	collideFuncMonsterArrow      = server.NewCollide("nox_xxx_collideMonsterArrow_4EB800", collideMonsterArrowAdapter)
	collideFuncBearTrap          = server.NewCollide("nox_xxx_collideBearTrap_4EB890", collideBearTrapAdapter)
	collideFuncPoisonGasTrap     = server.NewCollide("nox_xxx_collidePoisonGasTrap_4EB910", collidePoisonGasTrapAdapter)
	collideFuncTrapDoor          = server.NewCollide("nox_xxx_collideTrapDoor_4EAB60", collideTrapDoorAdapter)
	collideFuncBall              = server.NewCollide("nox_xxx_collideBall_4EBA00", collideBallAdapter)
	collideFuncHomeBase          = server.NewCollide("nox_xxx_collideHomeBase_4EBB80", collideHomeBaseAdapter)
	collideFuncCrown             = server.NewCollide("sub_4EBB50", collideCrownAdapter)
	collideFuncUndeadKiller      = server.NewCollide("nox_xxx_collideUndeadKiller_4EBD40", collideUndeadKillerAdapter)
	collideFuncYellowStarShot    *server.CollideFunc
	collideFuncMimic             = server.NewCollide("nox_xxx_collideMimic_4E83D0", collideMimicAdapter)
	collideFuncHarpoon           = server.NewCollide("nox_xxx_collideHarpoon_4EB6A0", collideHarpoonAdapter)
	collideFuncMonsterGen        = server.NewCollide("nox_xxx_collideMonsterGen_4EBE10", collideMonsterGenAdapter)
	collideFuncSoulGate          = server.NewCollide("sub_4EBE40", collideSoulGateAdapter)
	collideFuncAnkh              = server.NewCollide("nox_xxx_collideAnkhQuest_4EBF40", collideAnkhAdapter)
)

func collideDefaultAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	return int(nox_objectCollideDefault(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos))))
}
func collideMonsterAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	return int(uintptr(unsafe.Pointer(nox_xxx_collideMonsterEventProc_4E83B0(int32(uintptr(obj.CObj())), obj2))))
}
func collidePlayerAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collidePlayer_4E8460(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideProjectileAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideProjectileGeneric_4E87B0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideProjectileSparkAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideProjectileSpark_4E8880(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideDoorAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideDoor_4E8AC0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collidePickupAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	return int(nox_xxx_collidePickup_4E8DF0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))))
}
func collideExitAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideExit_4E9090(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), int32(uintptr(unsafe.Pointer(pos))))
	return 0
}
func collideDamageAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideDamage_4E9430(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideManaDrainAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideManadrain_4E9490(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideBombAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideBomb_4E96F0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideSparkExplosionAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_fireballCollide_4E9AC0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideChestAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideChest_4E9C40((*uint32)(obj.CObj()), int32(uintptr(obj2.CObj())))
	return 0
}
func collideWallReflectAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideSulphurShot2_4E9D80(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideWallReflectSparkAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideWallReflectSpark_4EA200(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float2)(unsafe.Pointer(pos)))
	return 0
}
func collidePixieAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collidePixie_4EA080(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideOwnAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	sub_4EA2C0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideSparkAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideSpark_4EA300(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideBarrelAdapter(obj, _ *server.Object, _ *types.Pointf) int {
	sub_4EAAA0(int32(uintptr(obj.CObj())))
	return 0
}
func collideAudioEventAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	sub_4EAAD0(int32(uintptr(obj.CObj())), obj2)
	return 0
}
func collideTriggerAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideTrigger_54FCD0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideTeleportAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	sub_4EACA0(obj, int32(uintptr(obj2.CObj())))
	return 0
}
func collideAwardSpellAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	return int(nox_xxx_collideSpellPedestal_4EAD20(obj, asObjectC(obj2)))
}
func collideDieAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideDie_4E99B0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideGlyphAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideGlyph_4E9A00(asObjectC(obj), asObjectC(obj2))
	return 0
}
func collideSpellProjectileAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_spellFlyCollide_4E9500(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideBoomAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideBoom_4E9770(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideSignAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideSign_4EAB40(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collidePentagramAdapter(obj, _ *server.Object, _ *types.Pointf) int {
	return int(nox_xxx_collidePentagram_4EAB20(int32(uintptr(obj.CObj()))))
}
func collideSpiderSpitAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideWebbing_4EA380(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideDeathBallAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	Nox_xxx_collideDeathBall_4E9E90(obj, obj2, pos)
	return 0
}
func collideDeathBallFragmentAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideDeathBallFragment_4E9FE0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideFistAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideFist_4EADF0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideTeleportWakeAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideTeleportWake_4EAE30(obj, int32(uintptr(obj2.CObj())))
	return 0
}
func collideFlagAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	sub_4EA400(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideChakramInMotionAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideChakram_4EAF00(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), (*float32)(unsafe.Pointer(pos)))
	return 0
}
func collideArrowAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideArrow_4EB490(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideMonsterArrowAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideMonsterArrow_4EB800(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideBearTrapAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideBearTrap_4EB890((*int32)(obj.CObj()), asObjectC(obj2))
	return 0
}
func collidePoisonGasTrapAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collidePoisonGasTrap_4EB910((*int32)(obj.CObj()), asObjectC(obj2))
	return 0
}
func collideTrapDoorAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideTrapDoor_4EAB60(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideBallAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideBall_4EBA00(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideHomeBaseAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	return int(nox_xxx_collideHomeBase_4EBB80(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))))
}
func collideCrownAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	return int(sub_4EBB50(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))))
}
func collideUndeadKillerAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideUndeadKiller_4EBD40(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), int32(uintptr(unsafe.Pointer(pos))))
	return 0
}
func collideYellowStarShotAdapter(obj, obj2 *server.Object, pos *types.Pointf) int {
	nox_xxx_collideSulphurShot_4E9E50(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())), int32(uintptr(unsafe.Pointer(pos))))
	return 0
}
func collideMimicAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	return int(uintptr(unsafe.Pointer(nox_xxx_collideMimic_4E83D0(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj()))))))
}
func collideHarpoonAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideHarpoon_4EB6A0(asObjectC(obj), asObjectC(obj2))
	return 0
}
func collideMonsterGenAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideMonsterGen_4EBE10(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideSoulGateAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	sub_4EBE40(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}
func collideAnkhAdapter(obj, obj2 *server.Object, _ *types.Pointf) int {
	nox_xxx_collideAnkhQuest_4EBF40(int32(uintptr(obj.CObj())), int32(uintptr(obj2.CObj())))
	return 0
}

func init() {
	collideFuncYellowStarShot = server.NewCollide("nox_xxx_collideSulphurShot_4E9E50", collideYellowStarShotAdapter)

	server.RegisterObjectCollide("DefaultCollide", collideFuncDefault, 0)
	server.RegisterObjectCollide("MonsterCollide", collideFuncMonster, 0)
	server.RegisterObjectCollide("PlayerCollide", collideFuncPlayer, 0)
	server.RegisterObjectCollide("ProjectileCollide", collideFuncProjectile, 8)
	server.RegisterObjectCollide("ProjectileSparkCollide", collideFuncProjectileSpark, 8)
	server.RegisterObjectCollide("DoorCollide", collideFuncDoor, 0)
	server.RegisterObjectCollide("PickupCollide", collideFuncPickup, 0)
	server.RegisterObjectCollide("ExitCollide", collideFuncExit, 88)
	server.RegisterObjectCollide("DamageCollide", collideFuncDamage, 8)
	server.RegisterObjectCollide("ManaDrainCollide", collideFuncManaDrain, 8)
	server.RegisterObjectCollide("BombCollide", collideFuncBomb, 8)
	server.RegisterObjectCollide("SparkExplosionCollide", collideFuncSparkExplosion, 1)
	server.RegisterObjectCollide("ChestCollide", collideFuncChest, 0)
	server.RegisterObjectCollide("WallReflectCollide", collideFuncWallReflect, 8)
	server.RegisterObjectCollide("WallReflectSparkCollide", collideFuncWallReflectSpark, 8)
	server.RegisterObjectCollide("PixieCollide", collideFuncPixie, 8)
	server.RegisterObjectCollide("OwnCollide", collideFuncOwn, 0)
	server.RegisterObjectCollide("SparkCollide", collideFuncSpark, 8)
	server.RegisterObjectCollide("BarrelCollide", collideFuncBarrel, 0)
	server.RegisterObjectCollide("AudioEventCollide", collideFuncAudioEvent, 4)
	server.RegisterObjectCollide("TriggerCollide", collideFuncTrigger, 0)
	server.RegisterObjectCollide("TeleportCollide", collideFuncTeleport, 8)
	server.RegisterObjectCollide("ElevatorCollide", collideFuncDefault, 8)
	server.RegisterObjectCollide("AwardSpellCollide", collideFuncAwardSpell, 4)
	server.RegisterObjectCollide("DieCollide", collideFuncDie, 0)
	server.RegisterObjectCollide("GlyphCollide", collideFuncGlyph, 0)
	server.RegisterObjectCollide("SpellProjectileCollide", collideFuncSpellProjectile, 0)
	server.RegisterObjectCollide("BoomCollide", collideFuncBoom, 0)
	server.RegisterObjectCollide("SignCollide", collideFuncSign, 0)
	server.RegisterObjectCollide("PentagramCollide", collideFuncPentagram, 0)
	server.RegisterObjectCollide("SpiderSpitCollide", collideFuncSpiderSpit, 0)
	server.RegisterObjectCollide("DeathBallCollide", collideFuncDeathBall, 0)
	server.RegisterObjectCollide("DeathBallFragmentCollide", collideFuncDeathBallFragment, 0)
	server.RegisterObjectCollide("TelekinesisCollide", collideFuncDefault, 0)
	server.RegisterObjectCollide("FistCollide", collideFuncFist, 0)
	server.RegisterObjectCollide("TeleportWakeCollide", collideFuncTeleportWake, 8)
	server.RegisterObjectCollide("FlagCollide", collideFuncFlag, 0)
	server.RegisterObjectCollide("ChakramInMotionCollide", collideFuncChakramInMotion, 0)
	server.RegisterObjectCollide("ArrowCollide", collideFuncArrow, 8)
	server.RegisterObjectCollide("MonsterArrowCollide", collideFuncMonsterArrow, 8)
	server.RegisterObjectCollide("BearTrapCollide", collideFuncBearTrap, 0)
	server.RegisterObjectCollide("PoisonGasTrapCollide", collideFuncPoisonGasTrap, 0)
	server.RegisterObjectCollide("TrapDoorCollide", collideFuncTrapDoor, 28)
	server.RegisterObjectCollide("BallCollide", collideFuncBall, 0)
	server.RegisterObjectCollide("HomeBaseCollide", collideFuncHomeBase, 0)
	server.RegisterObjectCollide("CrownCollide", collideFuncCrown, 0)
	server.RegisterObjectCollide("UndeadKillerCollide", collideFuncUndeadKiller, 4)
	server.RegisterObjectCollide("YellowStarShotCollide", collideFuncYellowStarShot, 8)
	server.RegisterObjectCollide("MimicCollide", collideFuncMimic, 0)
	server.RegisterObjectCollide("HarpoonCollide", collideFuncHarpoon, 8)
	server.RegisterObjectCollide("MonsterGeneratorCollide", collideFuncMonsterGen, 0)
	server.RegisterObjectCollide("SoulGateCollide", collideFuncSoulGate, 4)
	server.RegisterObjectCollide("AnkhCollide", collideFuncAnkh, 0)

	parseProj := wrapObjectCollideParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536D80(s, int32(uintptr(data)))
	})
	server.RegisterObjectCollideParse("ProjectileCollide", parseProj)
	server.RegisterObjectCollideParse("ProjectileSparkCollide", parseProj)
	server.RegisterObjectCollideParse("DamageCollide", wrapObjectCollideParse(func(s *int8, data unsafe.Pointer) int32 {
		return nox_xxx_collideDamageLoad_536E10(s, (*collideDamage145)(data))
	}))
	server.RegisterObjectCollideParse("ManaDrainCollide", wrapObjectCollideParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536E50(s, (*uint8)(data))
	}))
	server.RegisterObjectCollideParse("SparkExplosionCollide", wrapObjectCollideParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536DE0(s, (*uint8)(data))
	}))
	server.RegisterObjectCollideParse("WallReflectCollide", parseProj)
	server.RegisterObjectCollideParse("WallReflectSparkCollide", parseProj)
	server.RegisterObjectCollideParse("PixieCollide", parseProj)
	server.RegisterObjectCollideParse("AudioEventCollide", wrapObjectCollideParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536DA0(s, (*int32)(data))
	}))
	server.RegisterObjectCollideParse("MonsterArrowCollide", wrapObjectCollideParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536E80(s, (*int32)(data))
	}))
	server.RegisterObjectCollideParse("YellowStarShotCollide", parseProj)
}

func wrapObjectCollideParse(fn func(*int8, unsafe.Pointer) int32) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		cstr := CString(strings.Join(args, " "))
		defer StrFree(cstr)
		if fn(cstr, objt.CollideData) == 0 {
			return fmt.Errorf("cannot parse collide data for %q", objt.ID())
		}
		return nil
	}
}

func nox_xxx_collideDeathBall_4E9E90(a1, a2 *nox_object_t, pos *float32) {
	Nox_xxx_collideDeathBall_4E9E90(asObjectS(a1), asObjectS(a2), (*types.Pointf)(unsafe.Pointer(pos)))
}

func nox_xxx_castCounterSpell_52BBB0(a1 int32, a2, a3, a4 *nox_object_t) {
	Nox_xxx_castCounterSpell_52BBB0(spell.ID(a1), asObjectS(a2), asObjectS(a3), asObjectS(a4), nil, 0)
}

func nox_xxx_changeOwner_52BE40(a1, a2 *nox_object_t) {
	Nox_xxx_changeOwner_52BE40(asObjectS(a1), asObjectS(a2))
}
