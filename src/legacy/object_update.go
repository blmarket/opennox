package legacy

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_updatePlayer_4F8100         func(up *server.Object)
	Nox_xxx_updatePixie_53CD20          func(cobj *server.Object)
	Nox_xxx_updatePlayerObserver_4E62F0 func(a1p *server.Object)
	Nox_xxx_updateProjectile_53AC10     func(a1 *server.Object)
	Nox_xxx_updateDeathBall_53D080      func(a1 *server.Object)
	Nox_xxx___mkgmtime_538280           func(a1 *server.Object)
)

var _ = [1]struct{}{}[2200-unsafe.Sizeof(server.MonsterUpdateData{})]
var _ = [1]struct{}{}[556-unsafe.Sizeof(server.PlayerUpdateData{})]

// Canonical permanent descriptors for all server.Object.Update callbacks.
// Each callback is allocated once; identity is the descriptor pointer address.
var (
	updateFuncPlayer             = server.NewUpdate("nox_xxx_updatePlayer_4F8100", updatePlayerAdapter)
	updateFuncProjectile         = server.NewUpdate("nox_xxx_updateProjectile_53AC10", updateProjectileAdapter)
	updateFuncSpellFly           = server.NewUpdate("nox_xxx_spellFlyUpdate_53B940", updateSpellFlyAdapter)
	updateFuncAntiSpellProj      = server.NewUpdate("nox_xxx_updateAntiSpellProj_53BB00", updateAntiSpellProjAdapter)
	updateFuncDoor               = server.NewUpdate("nox_xxx_updateDoor_53AC50", updateDoorAdapter)
	updateFuncSpark              = server.NewUpdate("nox_xxx_updateSpark_53ADC0", updateSparkAdapter)
	updateFuncProjTrail          = server.NewUpdate("nox_xxx_updateProjTrail_53AEC0", updateProjTrailAdapter)
	updateFuncPush               = server.NewUpdate("nox_xxx_updatePush_53B030", nox_xxx_updatePush_53B030)
	updateFuncTrigger            = server.NewUpdate("nox_xxx_updateTrigger_53B1B0", updateTriggerAdapter)
	updateFuncToggle             = server.NewUpdate("nox_xxx_updateToggle_53B060", updateToggleAdapter)
	updateFuncMonster            = server.NewUpdate("nox_xxx_unitUpdateMonster_50A5C0", updateMonsterAdapter)
	updateFuncLoopAndDamage      = server.NewUpdate("sub_53B300", updateLoopAndDamageAdapter)
	updateFuncElevator           = server.NewUpdate("nox_xxx_updateElevator_53B5D0", updateElevatorAdapter)
	updateFuncElevatorShaft      = server.NewUpdate("nox_xxx_updateElevatorShaft_53B380", updateElevatorShaftAdapter)
	updateFuncPhantomPlayer      = server.NewUpdate("nox_xxx_updatePhantomPlayer_53B860", updatePhantomPlayerAdapter)
	updateFuncObelisk            = server.NewUpdate("nox_xxx_updateObelisk_53C580", updateObeliskAdapter)
	updateFuncLifetime           = server.NewUpdate("nox_xxx_updateLifetime_53B8F0", updateLifetimeAdapter)
	updateFuncMagicMissile       = server.NewUpdate("nox_xxx_updateMagicMissile_53BDA0", updateMagicMissileAdapter)
	updateFuncPixie              = server.NewUpdate("nox_xxx_updatePixie_53CD20", updatePixieAdapter)
	updateFuncShootingTrap       = server.NewUpdate("nox_xxx_updateShootingTrap_54F9A0", updateShootingTrapAdapter)
	updateFuncTeleportPentagram  = server.NewUpdate("nox_xxx_updateTeleportPentagram_53BEF0", updateTeleportPentagramAdapter)
	updateFuncInvisiblePentagram = server.NewUpdate("nox_xxx_updateInvisiblePentagram_53C0C0", updateInvisiblePentagramAdapter)
	updateFuncSwitch             = server.NewUpdate("nox_xxx_updateSwitch_53B320", updateSwitchAdapter)
	updateFuncBlow               = server.NewUpdate("nox_xxx_updateBlow_53C160", updateBlowAdapter)
	updateFuncMover              = server.NewUpdate("nox_xxx_unitUpdateMover_54F740", updateMoverAdapter)
	updateFuncBlackPowderBarrel  = server.NewUpdate("nox_xxx_updateBlackPowderBarrel_53C9A0", updateBlackPowderBarrelAdapter)
	updateFuncOneSecondDie       = server.NewUpdate("nox_xxx_updateOneSecondDie_53CB60", updateOneSecondDieAdapter)
	updateFuncWaterBarrel        = server.NewUpdate("nox_xxx_updateWaterBarrel_53CB90", updateWaterBarrelAdapter)
	updateFuncSelfDestruct       = server.NewUpdate("nox_xxx_updateSelfDestruct_53CC90", updateSelfDestructAdapter)
	updateFuncBlackPowderBurn    = server.NewUpdate("nox_xxx_updateBlackPowderBurn_53CCB0", updateBlackPowderBurnAdapter)
	updateFuncDeathBall          = server.NewUpdate("nox_xxx_updateDeathBall_53D080", updateDeathBallAdapter)
	updateFuncDeathBallFragment  = server.NewUpdate("nox_xxx_updateDeathBallFragment_53D220", updateDeathBallFragmentAdapter)
	updateFuncMoonglow           = server.NewUpdate("nox_xxx_updateMoonglow_53D270", updateMoonglowAdapter)
	updateFuncSentryGlobe        = server.NewUpdate("nox_xxx_updateSentryGlobe_510E60", updateSentryGlobeAdapter)
	updateFuncTelekinesis        = server.NewUpdate("nox_xxx_updateTelekinesis_53D330", updateTelekinesisAdapter)
	updateFuncFist               = server.NewUpdate("nox_xxx_updateFist_53D400", updateFistAdapter)
	updateFuncMeteorShower       = server.NewUpdate("nox_xxx_updateMeteorShower_53D5A0", updateMeteorShowerAdapter)
	updateFuncMeteorExplode      = server.NewUpdate("nox_xxx_meteorExplode_53D6E0", updateMeteorExplodeAdapter)
	updateFuncToxicCloud         = server.NewUpdate("nox_xxx_updateToxicCloud_53D850", updateToxicCloudAdapter)
	updateFuncSmallToxicCloud    = server.NewUpdate("nox_xxx_updateSmallToxicCloud_53D960", updateSmallToxicCloudAdapter)
	updateFuncArachnaphobia      = server.NewUpdate("nox_xxx_updateArachnaphobia_53DA60", updateArachnaphobiaAdapter)
	updateFuncExpire             = server.NewUpdate("nox_xxx_updateExpire_53DB00", updateExpireAdapter)
	updateFuncBreak              = server.NewUpdate("nox_xxx_updateBreak_53DB30", updateBreakAdapter)
	updateFuncOpen               = server.NewUpdate("nox_xxx_updateOpen_53DBB0", updateOpenAdapter)
	updateFuncBreakAndRemove     = server.NewUpdate("nox_xxx_updateBreakAndRemove_53DC30", updateBreakAndRemoveAdapter)
	updateFuncChakramInMotion    = server.NewUpdate("nox_xxx_updateChakramInMotion_53DCC0", updateChakramInMotionAdapter)
	updateFuncFlag               = server.NewUpdate("nox_xxx_updateFlag_53DDF0", updateFlagAdapter)
	updateFuncTrapDoor           = server.NewUpdate("nox_xxx_updateTrapDoor_53DE80", updateTrapDoorAdapter)
	updateFuncGameBall           = server.NewUpdate("nox_xxx_updateGameBall_53DF40", updateGameBallAdapter)
	updateFuncCrown              = server.NewUpdate("nox_xxx_updateCrown_53E1D0", updateCrownAdapter)
	updateFuncUndeadKiller       = server.NewUpdate("nox_xxx_updateUndeadKiller_53E190", updateUndeadKillerAdapter)
	updateFuncHarpoon            = server.NewUpdate("nox_xxx_updateHarpoon_54F380", updateHarpoonAdapter)
	updateFuncMonsterGenerator   = server.NewUpdate("nox_xxx_updateMonsterGenerator_54E930", updateMonsterGeneratorAdapter)
	// Runtime-only Object.Update callbacks.
	updateFuncPlayerObserver     = server.NewUpdate("nox_xxx_updatePlayerObserver_4E62F0", updatePlayerObserverAdapter)
	updateFuncPlayerMonsterBot   = server.NewUpdate("nox_xxx_updatePlayerMonsterBot_4FAB20", updatePlayerMonsterBotAdapter)
	updateFuncFlameCleanse       = server.NewUpdate("nox_xxx_updateFlameCleanse_53D510", updateFlameCleanseAdapter)
	updateFuncMkgmtime           = server.NewUpdate("nox_xxx___mkgmtime_538280", updateMkgmtimeAdapter)
)

func updatePlayerAdapter(obj *server.Object)             { Nox_xxx_updatePlayer_4F8100(obj) }
func updateProjectileAdapter(obj *server.Object)         { Nox_xxx_updateProjectile_53AC10(obj) }
func updateSpellFlyAdapter(obj *server.Object)           { nox_xxx_spellFlyUpdate_53B940(int32(uintptr(obj.CObj()))) }
func updateAntiSpellProjAdapter(obj *server.Object)      { nox_xxx_updateAntiSpellProj_53BB00(int32(uintptr(obj.CObj()))) }
func updateDoorAdapter(obj *server.Object)               { _ = nox_xxx_updateDoor_53AC50(int32(uintptr(obj.CObj()))) }
func updateSparkAdapter(obj *server.Object)              { nox_xxx_updateSpark_53ADC0(int32(uintptr(obj.CObj()))) }
func updateProjTrailAdapter(obj *server.Object)          { _ = nox_xxx_updateProjTrail_53AEC0(int32(uintptr(obj.CObj()))) }
func updateTriggerAdapter(obj *server.Object)            { _ = nox_xxx_updateTrigger_53B1B0(int32(uintptr(obj.CObj()))) }
func updateToggleAdapter(obj *server.Object)             { _ = nox_xxx_updateToggle_53B060((*uint32)(obj.CObj())) }
func updateMonsterAdapter(obj *server.Object)            { nox_xxx_unitUpdateMonster_50A5C0(asObjectC(obj)) }
func updateLoopAndDamageAdapter(obj *server.Object)      { _ = sub_53B300(obj) }
func updateElevatorAdapter(obj *server.Object)           { nox_xxx_updateElevator_53B5D0((*uint32)(obj.CObj())) }
func updateElevatorShaftAdapter(obj *server.Object)      { _ = nox_xxx_updateElevatorShaft_53B380(int32(uintptr(obj.CObj()))) }
func updatePhantomPlayerAdapter(obj *server.Object)      { nox_xxx_updatePhantomPlayer_53B860(int32(uintptr(obj.CObj()))) }
func updateObeliskAdapter(obj *server.Object)            { _ = nox_xxx_updateObelisk_53C580(int32(uintptr(obj.CObj()))) }
func updateLifetimeAdapter(obj *server.Object)           { nox_xxx_updateLifetime_53B8F0(int32(uintptr(obj.CObj()))) }
func updateMagicMissileAdapter(obj *server.Object)       { _ = nox_xxx_updateMagicMissile_53BDA0(int32(uintptr(obj.CObj()))) }
func updatePixieAdapter(obj *server.Object)              { Nox_xxx_updatePixie_53CD20(obj) }
func updateShootingTrapAdapter(obj *server.Object)       { _ = nox_xxx_updateShootingTrap_54F9A0(int32(uintptr(obj.CObj()))) }
func updateTeleportPentagramAdapter(obj *server.Object)  { _ = nox_xxx_updateTeleportPentagram_53BEF0(int32(uintptr(obj.CObj()))) }
func updateInvisiblePentagramAdapter(obj *server.Object) { _ = nox_xxx_updateInvisiblePentagram_53C0C0(int32(uintptr(obj.CObj()))) }
func updateSwitchAdapter(obj *server.Object)             { _ = nox_xxx_updateSwitch_53B320((*uint32)(obj.CObj())) }
func updateBlowAdapter(obj *server.Object)               { nox_xxx_updateBlow_53C160(int32(uintptr(obj.CObj()))) }
func updateMoverAdapter(obj *server.Object)              { nox_xxx_unitUpdateMover_54F740(int32(uintptr(obj.CObj()))) }
func updateBlackPowderBarrelAdapter(obj *server.Object)  { nox_xxx_updateBlackPowderBarrel_53C9A0((*float32)(obj.CObj())) }
func updateOneSecondDieAdapter(obj *server.Object)       { nox_xxx_updateOneSecondDie_53CB60(int32(uintptr(obj.CObj()))) }
func updateWaterBarrelAdapter(obj *server.Object)        { nox_xxx_updateWaterBarrel_53CB90(int32(uintptr(obj.CObj()))) }
func updateSelfDestructAdapter(obj *server.Object)       { nox_xxx_updateSelfDestruct_53CC90(int32(uintptr(obj.CObj()))) }
func updateBlackPowderBurnAdapter(obj *server.Object)    { nox_xxx_updateBlackPowderBurn_53CCB0(int32(uintptr(obj.CObj()))) }
func updateDeathBallAdapter(obj *server.Object)          { Nox_xxx_updateDeathBall_53D080(obj) }
func updateDeathBallFragmentAdapter(obj *server.Object)  { nox_xxx_updateDeathBallFragment_53D220(int32(uintptr(obj.CObj()))) }
func updateMoonglowAdapter(obj *server.Object)           { nox_xxx_updateMoonglow_53D270(int32(uintptr(obj.CObj()))) }
func updateSentryGlobeAdapter(obj *server.Object)        { _ = nox_xxx_updateSentryGlobe_510E60(int32(uintptr(obj.CObj()))) }
func updateTelekinesisAdapter(obj *server.Object)        { nox_xxx_updateTelekinesis_53D330(int32(uintptr(obj.CObj()))) }
func updateFistAdapter(obj *server.Object)               { nox_xxx_updateFist_53D400(int32(uintptr(obj.CObj()))) }
func updateMeteorShowerAdapter(obj *server.Object)       { nox_xxx_updateMeteorShower_53D5A0((*float32)(obj.CObj())) }
func updateMeteorExplodeAdapter(obj *server.Object)      { nox_xxx_meteorExplode_53D6E0(int32(uintptr(obj.CObj()))) }
func updateToxicCloudAdapter(obj *server.Object)         { nox_xxx_updateToxicCloud_53D850(int32(uintptr(obj.CObj()))) }
func updateSmallToxicCloudAdapter(obj *server.Object)    { nox_xxx_updateSmallToxicCloud_53D960(int32(uintptr(obj.CObj()))) }
func updateArachnaphobiaAdapter(obj *server.Object)      { nox_xxx_updateArachnaphobia_53DA60((*int32)(obj.CObj())) }
func updateExpireAdapter(obj *server.Object)             { nox_xxx_updateExpire_53DB00(int32(uintptr(obj.CObj()))) }
func updateBreakAdapter(obj *server.Object)              { _ = nox_xxx_updateBreak_53DB30((*uint32)(obj.CObj())) }
func updateOpenAdapter(obj *server.Object)               { _ = nox_xxx_updateOpen_53DBB0((*uint32)(obj.CObj())) }
func updateBreakAndRemoveAdapter(obj *server.Object)     { nox_xxx_updateBreakAndRemove_53DC30((*uint32)(obj.CObj())) }
func updateChakramInMotionAdapter(obj *server.Object)    { nox_xxx_updateChakramInMotion_53DCC0(int32(uintptr(obj.CObj()))) }
func updateFlagAdapter(obj *server.Object)               { _ = nox_xxx_updateFlag_53DDF0(int32(uintptr(obj.CObj()))) }
func updateTrapDoorAdapter(obj *server.Object)           { _ = nox_xxx_updateTrapDoor_53DE80((*uint32)(obj.CObj())) }
func updateGameBallAdapter(obj *server.Object)           { nox_xxx_updateGameBall_53DF40(int32(uintptr(obj.CObj()))) }
func updateCrownAdapter(obj *server.Object)              { nox_xxx_updateCrown_53E1D0(int32(uintptr(obj.CObj()))) }
func updateUndeadKillerAdapter(obj *server.Object)       { nox_xxx_updateUndeadKiller_53E190(int32(uintptr(obj.CObj()))) }
func updateHarpoonAdapter(obj *server.Object)            { Nox_xxx_updateHarpoon_54F380(obj) }
func updateMonsterGeneratorAdapter(obj *server.Object)   { _ = nox_xxx_updateMonsterGenerator_54E930((*uint32)(obj.CObj())) }
func updatePlayerObserverAdapter(obj *server.Object)     { Nox_xxx_updatePlayerObserver_4E62F0(obj) }
func updatePlayerMonsterBotAdapter(obj *server.Object)   { _ = nox_xxx_updatePlayerMonsterBot_4FAB20((*uint32)(obj.CObj())) }
func updateFlameCleanseAdapter(obj *server.Object)       { nox_xxx_updateFlameCleanse_53D510(int32(uintptr(obj.CObj()))) }
func updateMkgmtimeAdapter(obj *server.Object)           { Nox_xxx___mkgmtime_538280(obj) }

func init() {
	_ = nox_xxx_updatePlayer_4F8100
	server.RegisterObjectUpdate("PlayerUpdate", updateFuncPlayer, unsafe.Sizeof(server.PlayerUpdateData{}))
	_ = nox_xxx_updateProjectile_53AC10
	server.RegisterObjectUpdate("ProjectileUpdate", updateFuncProjectile, 0)
	server.RegisterObjectUpdate("SpellProjectileUpdate", updateFuncSpellFly, unsafe.Sizeof(server.SpellProjectileUpdateData{}))
	server.RegisterObjectUpdate("AntiSpellProjectileUpdate", updateFuncAntiSpellProj, 28)
	server.RegisterObjectUpdate("DoorUpdate", updateFuncDoor, 52)
	server.RegisterObjectUpdate("SparkUpdate", updateFuncSpark, 16)
	server.RegisterObjectUpdate("ProjectileTrailUpdate", updateFuncProjTrail, 0)
	server.RegisterObjectUpdate("PushUpdate", updateFuncPush, 12)
	server.RegisterObjectUpdate("TriggerUpdate", updateFuncTrigger, 60)
	server.RegisterObjectUpdate("ToggleUpdate", updateFuncToggle, 60)
	server.RegisterObjectUpdate("MonsterUpdate", updateFuncMonster, unsafe.Sizeof(server.MonsterUpdateData{}))
	server.RegisterObjectUpdate("LoopAndDamageUpdate", updateFuncLoopAndDamage, 16)
	server.RegisterObjectUpdate("ElevatorUpdate", updateFuncElevator, 20)
	server.RegisterObjectUpdate("ElevatorShaftUpdate", updateFuncElevatorShaft, 16)
	server.RegisterObjectUpdate("PhantomPlayerUpdate", updateFuncPhantomPlayer, 0)
	server.RegisterObjectUpdate("ObeliskUpdate", updateFuncObelisk, unsafe.Sizeof(server.ObeliskUpdateData{}))
	server.RegisterObjectUpdate("LifetimeUpdate", updateFuncLifetime, 4)
	server.RegisterObjectUpdate("MagicMissileUpdate", updateFuncMagicMissile, 28)
	server.RegisterObjectUpdate("PixieUpdate", updateFuncPixie, 28)
	server.RegisterObjectUpdate("SkullUpdate", updateFuncShootingTrap, 52)
	server.RegisterObjectUpdate("PentagramUpdate", updateFuncTeleportPentagram, 24)
	server.RegisterObjectUpdate("InvisiblePentagramUpdate", updateFuncInvisiblePentagram, 24)
	server.RegisterObjectUpdate("SwitchUpdate", updateFuncSwitch, 0)
	server.RegisterObjectUpdate("BlowUpdate", updateFuncBlow, 0)
	server.RegisterObjectUpdate("MoverUpdate", updateFuncMover, 36)
	server.RegisterObjectUpdate("BlackPowderBarrelUpdate", updateFuncBlackPowderBarrel, 0)
	server.RegisterObjectUpdate("OneSecondDieUpdate", updateFuncOneSecondDie, 0)
	server.RegisterObjectUpdate("WaterBarrelUpdate", updateFuncWaterBarrel, 0)
	server.RegisterObjectUpdate("SelfDestructUpdate", updateFuncSelfDestruct, 0)
	server.RegisterObjectUpdate("BlackPowderBurnUpdate", updateFuncBlackPowderBurn, 0)
	server.RegisterObjectUpdate("DeathBallUpdate", updateFuncDeathBall, 0)
	server.RegisterObjectUpdate("DeathBallFragmentUpdate", updateFuncDeathBallFragment, 0)
	server.RegisterObjectUpdate("MoonglowUpdate", updateFuncMoonglow, 0)
	server.RegisterObjectUpdate("SentryGlobeUpdate", updateFuncSentryGlobe, 12)
	server.RegisterObjectUpdate("TelekinesisUpdate", updateFuncTelekinesis, 0)
	server.RegisterObjectUpdate("FistUpdate", updateFuncFist, 4)
	server.RegisterObjectUpdate("MeteorShowerUpdate", updateFuncMeteorShower, 4)
	server.RegisterObjectUpdate("MeteorUpdate", updateFuncMeteorExplode, 4)
	server.RegisterObjectUpdate("ToxicCloudUpdate", updateFuncToxicCloud, 4)
	server.RegisterObjectUpdate("SmallToxicCloudUpdate", updateFuncSmallToxicCloud, 4)
	server.RegisterObjectUpdate("ArachnaphobiaUpdate", updateFuncArachnaphobia, 0)
	server.RegisterObjectUpdate("ExpireUpdate", updateFuncExpire, 0)
	server.RegisterObjectUpdate("BreakUpdate", updateFuncBreak, 0)
	server.RegisterObjectUpdate("OpenUpdate", updateFuncOpen, 0)
	server.RegisterObjectUpdate("BreakAndRemoveUpdate", updateFuncBreakAndRemove, 0)
	server.RegisterObjectUpdate("ChakramInMotionUpdate", updateFuncChakramInMotion, 28)
	server.RegisterObjectUpdate("FlagUpdate", updateFuncFlag, 12)
	server.RegisterObjectUpdate("TrapDoorUpdate", updateFuncTrapDoor, 0)
	server.RegisterObjectUpdate("BallUpdate", updateFuncGameBall, 32)
	server.RegisterObjectUpdate("CrownUpdate", updateFuncCrown, 12)
	server.RegisterObjectUpdate("UndeadKillerUpdate", updateFuncUndeadKiller, 0)
	server.RegisterObjectUpdate("HarpoonUpdate", updateFuncHarpoon, 4)
	server.RegisterObjectUpdate("MonsterGeneratorUpdate", updateFuncMonsterGenerator, 164)

	parseTrigger := wrapObjectUpdateParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_5365B0(s, (*server.TriggerUpdateData)(data))
	})
	server.RegisterObjectUpdateParse("PushUpdate", wrapObjectUpdateParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536550(s, (*uint32)(data))
	}))
	server.RegisterObjectUpdateParse("TriggerUpdate", parseTrigger)
	server.RegisterObjectUpdateParse("ToggleUpdate", parseTrigger)
	server.RegisterObjectUpdateParse("LoopAndDamageUpdate", wrapObjectUpdateParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536580(s, int32(uintptr(data)))
	}))
	server.RegisterObjectUpdateParse("LifetimeUpdate", wrapObjectUpdateParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_536600(s, int32(uintptr(data)))
	}))
	server.RegisterObjectUpdateParse("SkullUpdate", wrapObjectUpdateParse(func(s *int8, data unsafe.Pointer) int32 {
		return sub_5364E0(s, int32(uintptr(data)))
	}))
}

func nox_xxx_updatePlayer_4F8100(up *nox_object_t) { Nox_xxx_updatePlayer_4F8100(asObjectS(up)) }

func nox_xxx_objectApplyForce_52DF80(vec *float32, obj *nox_object_t, force float32) {
	GetServer().ApplyForce(asObjectS(obj), AsPointf(unsafe.Pointer(vec)), float64(force))
}

func nox_xxx_updatePixie_53CD20(cobj *nox_object_t) { Nox_xxx_updatePixie_53CD20(asObjectS(cobj)) }

func nox_xxx_enemyAggro_5335D0(cobj *nox_object_t, r float32) *nox_object_t {
	return asObjectC(GetServer().S().EnemyAggroYyy(asObjectS(cobj), r))
}

func sub_5336D0(cobj *nox_object_t) float64 {
	return float64(GetServer().S().Sub5336D0(asObjectS(cobj)))
}

func nox_xxx_updatePlayerObserver_4E62F0(a1p *nox_object_t) {
	Nox_xxx_updatePlayerObserver_4E62F0(asObjectS(a1p))
}

func nox_xxx_updateProjectile_53AC10(a1 *nox_object_t) {
	Nox_xxx_updateProjectile_53AC10(asObjectS(a1))
}

func nox_xxx_updateDeathBall_53D080(a1 *nox_object_t) {
	Nox_xxx_updateDeathBall_53D080(asObjectS(a1))
}

func nox_xxx___mkgmtime_538280(a1 *nox_object_t) {
	Nox_xxx___mkgmtime_538280(asObjectS(a1))
}

func Get_nox_xxx___mkgmtime_538280() *server.UpdateFunc {
	return updateFuncMkgmtime
}

func wrapObjectUpdateParse(fn func(*int8, unsafe.Pointer) int32) server.ObjectParseFunc {
	return func(objt *server.ObjectType, args []string) error {
		cstr := CString(strings.Join(args, " "))
		defer StrFree(cstr)
		if fn(cstr, objt.UpdateData) == 0 {
			return fmt.Errorf("cannot parse update data for %q", objt.ID())
		}
		return nil
	}
}

func Nox_server_doPlayersAutoRespawn_40A5F0() int {
	return int(nox_server_doPlayersAutoRespawn_40A5F0())
}
func Sub_4E4100() uint32 {
	return uint32(sub_4E4100())
}
func Nox_xxx_questCheckSecretArea_421C70(a1 *server.Object) {
	nox_xxx_questCheckSecretArea_421C70(asObjectC(a1))
}
func Nox_xxx_playerCanMove_4F9BC0(a1 *server.Object) int {
	return int(nox_xxx_playerCanMove_4F9BC0(asObjectC(a1)))
}
func Sub_4F9AB0(a1 *server.Object) int {
	return int(sub_4F9AB0(asObjectC(a1)))
}
func Nox_xxx_playerConfusedGetDirection_4F7A40(a1 *server.Object) server.Dir16 {
	return server.Dir16(nox_xxx_playerConfusedGetDirection_4F7A40(asObjectC(a1)))
}
func Nox_xxx_playerAttack_538960(a1 *server.Object) int {
	return int(nox_xxx_playerAttack_538960(asObjectC(a1)))
}
func Nox_xxx_playerRespawn_4F7EF0(a1 *server.Object) {
	nox_xxx_playerRespawn_4F7EF0(asObjectC(a1))
}
func Sub_4F9E10(a1 *server.Object) int {
	return int(sub_4F9E10(asObjectC(a1)))
}
func Sub_4F9A80(a1 *server.Object) int {
	return int(sub_4F9A80(asObjectC(a1)))
}
func Nox_xxx_monsterTestBlockShield_533E70(a1 *server.Object) int {
	return int(nox_xxx_monsterTestBlockShield_533E70(asObjectC(a1)))
}
func Nox_common_mapPlrActionToStateId_4FA2B0(a1 *server.Object) int {
	return int(nox_common_mapPlrActionToStateId_4FA2B0(asObjectC(a1)))
}
func Nox_xxx_playerCanAttack_4F9C40(a1 *server.Object) int {
	return int(nox_xxx_playerCanAttack_4F9C40(asObjectC(a1)))
}
func Nox_xxx_checkWinkFlags_4F7DF0(a1 *server.Object) int {
	return int(nox_xxx_checkWinkFlags_4F7DF0(asObjectC(a1)))
}
func Nox_xxx_playerInputAttack_4F9C70(a1 *server.Object) {
	nox_xxx_playerInputAttack_4F9C70(asObjectC(a1))
}
func Nox_xxx_playerSubStamina_4F7D30(a1 *server.Object, a2 int) int {
	return int(nox_xxx_playerSubStamina_4F7D30(asObjectC(a1), int32(a2)))
}
func Nox_xxx_playerDoSchedSpell_4FB0E0(a1 *server.Object, a2 *server.Object) {
	nox_xxx_playerDoSchedSpell_4FB0E0(asObjectC(a1), asObjectC(a2))
}
func Nox_xxx_playerDoSchedSpellQueue_4FB1D0(a1 *server.Object, a2 *server.Object) {
	nox_xxx_playerDoSchedSpellQueue_4FB1D0(asObjectC(a1), asObjectC(a2))
}
func Sub_4E7540(a1 *server.Object, a2 *server.Object) {
	sub_4E7540(asObjectC(a1), asObjectC(a2))
}
func Nox_xxx_playerCheckStrength_4F3180(a1 *server.Object, a2 *server.Object) bool {
	return bool(nox_xxx_playerCheckStrength_4F3180(asObjectC(a1), asObjectC(a2)))
}
func Nox_xxx_unitDamageClear_4EE5E0(a1 *server.Object, a2 int) {
	nox_xxx_unitDamageClear_4EE5E0(asObjectC(a1), int32(a2))
}
func Nox_xxx_unitAdjustHP_4EE460(a1 *server.Object, a2 int) {
	nox_xxx_unitAdjustHP_4EE460(asObjectC(a1), int32(a2))
}
func Sub_509CF0(a1 *byte, a2 player.Class, a3 uint32) int {
	return int(sub_509CF0((*int8)(unsafe.Pointer(a1)), int8(a2), int32(a3)))
}
func Sub_4D79C0(a1 *server.Object) {
	sub_4D79C0(asObjectC(a1))
}
func Sub_4D7480(a1 *server.Object) {
	sub_4D7480(asObjectC(a1))
}
