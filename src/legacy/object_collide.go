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

func init() {
	server.RegisterObjectCollide("DefaultCollide", cptr_nox_objectCollideDefault, 0)
	server.RegisterObjectCollide("MonsterCollide", cptr_nox_xxx_collideMonsterEventProc_4E83B0, 0)
	server.RegisterObjectCollide("PlayerCollide", cptr_nox_xxx_collidePlayer_4E8460, 0)
	server.RegisterObjectCollide("ProjectileCollide", cptr_nox_xxx_collideProjectileGeneric_4E87B0, 8)
	server.RegisterObjectCollide("ProjectileSparkCollide", cptr_nox_xxx_collideProjectileSpark_4E8880, 8)
	server.RegisterObjectCollide("DoorCollide", cptr_nox_xxx_collideDoor_4E8AC0, 0)
	server.RegisterObjectCollide("PickupCollide", cptr_nox_xxx_collidePickup_4E8DF0, 0)
	server.RegisterObjectCollide("ExitCollide", cptr_nox_xxx_collideExit_4E9090, 88)
	server.RegisterObjectCollide("DamageCollide", cptr_nox_xxx_collideDamage_4E9430, 8)
	server.RegisterObjectCollide("ManaDrainCollide", cptr_nox_xxx_collideManadrain_4E9490, 8)
	server.RegisterObjectCollide("BombCollide", cptr_nox_xxx_collideBomb_4E96F0, 8)
	server.RegisterObjectCollide("SparkExplosionCollide", cptr_nox_xxx_fireballCollide_4E9AC0, 1)
	server.RegisterObjectCollide("ChestCollide", cptr_nox_xxx_collideChest_4E9C40, 0)
	server.RegisterObjectCollide("WallReflectCollide", cptr_nox_xxx_collideSulphurShot2_4E9D80, 8)
	server.RegisterObjectCollide("WallReflectSparkCollide", cptr_nox_xxx_collideWallReflectSpark_4EA200, 8)
	server.RegisterObjectCollide("PixieCollide", cptr_nox_xxx_collidePixie_4EA080, 8)
	server.RegisterObjectCollide("OwnCollide", cptr_sub_4EA2C0, 0)
	server.RegisterObjectCollide("SparkCollide", cptr_nox_xxx_collideSpark_4EA300, 8)
	server.RegisterObjectCollide("BarrelCollide", cptr_sub_4EAAA0, 0)
	server.RegisterObjectCollide("AudioEventCollide", cptr_sub_4EAAD0, 4)
	server.RegisterObjectCollide("TriggerCollide", cptr_nox_xxx_collideTrigger_54FCD0, 0)
	server.RegisterObjectCollide("TeleportCollide", cptr_sub_4EACA0, 8)
	server.RegisterObjectCollide("ElevatorCollide", cptr_nox_objectCollideDefault, 8)
	server.RegisterObjectCollide("AwardSpellCollide", cptr_nox_xxx_collideSpellPedestal_4EAD20, 4)
	server.RegisterObjectCollide("DieCollide", cptr_nox_xxx_collideDie_4E99B0, 0)
	server.RegisterObjectCollide("GlyphCollide", cptr_nox_xxx_collideGlyph_4E9A00, 0)
	server.RegisterObjectCollide("SpellProjectileCollide", cptr_nox_xxx_spellFlyCollide_4E9500, 0)
	server.RegisterObjectCollide("BoomCollide", cptr_nox_xxx_collideBoom_4E9770, 0)
	server.RegisterObjectCollide("SignCollide", cptr_nox_xxx_collideSign_4EAB40, 0)
	server.RegisterObjectCollide("PentagramCollide", cptr_nox_xxx_collidePentagram_4EAB20, 0)
	server.RegisterObjectCollide("SpiderSpitCollide", cptr_nox_xxx_collideWebbing_4EA380, 0)
	server.RegisterObjectCollide("DeathBallCollide", cptr_nox_xxx_collideDeathBall_4E9E90, 0)
	server.RegisterObjectCollide("DeathBallFragmentCollide", cptr_nox_xxx_collideDeathBallFragment_4E9FE0, 0)
	server.RegisterObjectCollide("TelekinesisCollide", cptr_nox_objectCollideDefault, 0)
	server.RegisterObjectCollide("FistCollide", cptr_nox_xxx_collideFist_4EADF0, 0)
	server.RegisterObjectCollide("TeleportWakeCollide", cptr_nox_xxx_collideTeleportWake_4EAE30, 8)
	server.RegisterObjectCollide("FlagCollide", cptr_sub_4EA400, 0)
	server.RegisterObjectCollide("ChakramInMotionCollide", cptr_nox_xxx_collideChakram_4EAF00, 0)
	server.RegisterObjectCollide("ArrowCollide", cptr_nox_xxx_collideArrow_4EB490, 8)
	server.RegisterObjectCollide("MonsterArrowCollide", cptr_nox_xxx_collideMonsterArrow_4EB800, 8)
	server.RegisterObjectCollide("BearTrapCollide", cptr_nox_xxx_collideBearTrap_4EB890, 0)
	server.RegisterObjectCollide("PoisonGasTrapCollide", cptr_nox_xxx_collidePoisonGasTrap_4EB910, 0)
	server.RegisterObjectCollide("TrapDoorCollide", cptr_nox_xxx_collideTrapDoor_4EAB60, 28)
	server.RegisterObjectCollide("BallCollide", cptr_nox_xxx_collideBall_4EBA00, 0)
	server.RegisterObjectCollide("HomeBaseCollide", cptr_nox_xxx_collideHomeBase_4EBB80, 0)
	server.RegisterObjectCollide("CrownCollide", cptr_sub_4EBB50, 0)
	server.RegisterObjectCollide("UndeadKillerCollide", cptr_nox_xxx_collideUndeadKiller_4EBD40, 4)
	server.RegisterObjectCollide("YellowStarShotCollide", cptr_nox_xxx_collideSulphurShot_4E9E50, 8)
	server.RegisterObjectCollide("MimicCollide", cptr_nox_xxx_collideMimic_4E83D0, 0)
	server.RegisterObjectCollide("HarpoonCollide", cptr_nox_xxx_collideHarpoon_4EB6A0, 8)
	server.RegisterObjectCollide("MonsterGeneratorCollide", cptr_nox_xxx_collideMonsterGen_4EBE10, 0)
	server.RegisterObjectCollide("SoulGateCollide", cptr_sub_4EBE40, 4)
	server.RegisterObjectCollide("AnkhCollide", cptr_nox_xxx_collideAnkhQuest_4EBF40, 0)

	server.RegisterObjectCollideParse("ProjectileCollide", wrapObjectCollideParseC(cptr_sub_536D80))
	server.RegisterObjectCollideParse("ProjectileSparkCollide", wrapObjectCollideParseC(cptr_sub_536D80))
	server.RegisterObjectCollideParse("DamageCollide", wrapObjectCollideParseC(cptr_nox_xxx_collideDamageLoad_536E10))
	server.RegisterObjectCollideParse("ManaDrainCollide", wrapObjectCollideParseC(cptr_sub_536E50))
	server.RegisterObjectCollideParse("SparkExplosionCollide", wrapObjectCollideParseC(cptr_sub_536DE0))
	server.RegisterObjectCollideParse("WallReflectCollide", wrapObjectCollideParseC(cptr_sub_536D80))
	server.RegisterObjectCollideParse("WallReflectSparkCollide", wrapObjectCollideParseC(cptr_sub_536D80))
	server.RegisterObjectCollideParse("PixieCollide", wrapObjectCollideParseC(cptr_sub_536D80))
	server.RegisterObjectCollideParse("AudioEventCollide", wrapObjectCollideParseC(cptr_sub_536DA0))
	server.RegisterObjectCollideParse("MonsterArrowCollide", wrapObjectCollideParseC(cptr_sub_536E80))
	server.RegisterObjectCollideParse("YellowStarShotCollide", wrapObjectCollideParseC(cptr_sub_536D80))
}

func wrapObjectCollideParseC(ptr unsafe.Pointer) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		if Nox_call_objectType_parseCollide_go(ptr, strings.Join(args, " "), objt.CollideData) == 0 {
			return fmt.Errorf("cannot parse collide data for %q", objt.ID())
		}
		return nil
	}
}
func Nox_call_objectType_parseCollide_go(a1 unsafe.Pointer, a2 string, a3 unsafe.Pointer) int {
	cstr := CString(a2)
	defer StrFree(cstr)
	return int(nox_call_objectType_parseCollide_go((*[0]byte)(a1), cstr, a3))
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
