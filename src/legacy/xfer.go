package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_xfer_saveObj51DF90        func(cf *cryptfile.CryptFile, a1p *server.Object) int
	Nox_xxx_XFerDefault4F49A0         func(cf *cryptfile.CryptFile, v1 *server.Object, a2 unsafe.Pointer) error
	Nox_xxx_XFer_ReadShopItem_52A840  func(a1 unsafe.Pointer, a2 int)
	Nox_xxx_XFer_WriteShopItem_52A5F0 func(a1 unsafe.Pointer)
)

// Canonical permanent descriptors for server.Object.Xfer callbacks.
var (
	xferFuncDefault           = server.NewXfer("nox_xxx_XFerDefault_4F49A0", xferDefaultAdapter)
	xferFuncSpellPagePedestal = server.NewXfer("nox_xxx_XFerSpellPagePedistal_4F4A20", xferSpellPagePedestalAdapter)
	xferFuncSpellReward       = server.NewXfer("nox_xxx_XFerSpellReward_4F5F30", xferSpellRewardAdapter)
	xferFuncAbilityReward     = server.NewXfer("nox_xxx_XFerAbilityReward_4F6240", xferAbilityRewardAdapter)
	xferFuncFieldGuide        = server.NewXfer("nox_xxx_XFerFieldGuide_4F6390", xferFieldGuideAdapter)
	xferFuncReadable          = server.NewXfer("nox_xxx_XFerReadable_4F4AB0", xferReadableAdapter)
	xferFuncExit              = server.NewXfer("nox_xxx_XFerExit_4F4B90", xferExitAdapter)
	xferFuncDoor              = server.NewXfer("nox_xxx_XFerDoor_4F4CB0", xferDoorAdapter)
	xferFuncTrigger           = server.NewXfer("nox_xxx_unitTriggerXfer_4F4E50", xferTriggerAdapter)
	xferFuncMonster           = server.NewXfer("nox_xxx_XFerMonster_528DB0", xferMonsterAdapter)
	xferFuncHole              = server.NewXfer("nox_xxx_XFerHole_4F51D0", xferHoleAdapter)
	xferFuncTransporter       = server.NewXfer("nox_xxx_XFerTransporter_4F5300", xferTransporterAdapter)
	xferFuncElevator          = server.NewXfer("nox_xxx_XFerElevator_4F53D0", xferElevatorAdapter)
	xferFuncElevatorShaft     = server.NewXfer("nox_xxx_XFerElevatorShaft_4F54A0", xferElevatorShaftAdapter)
	xferFuncMover             = server.NewXfer("nox_xxx_XFerMover_4F5730", xferMoverAdapter)
	xferFuncGlyph             = server.NewXfer("nox_xxx_XFerGlyph_4F5890", xferGlyphAdapter)
	xferFuncInvLight          = server.NewXfer("nox_xxx_XFerInvLight_4F5AA0", xferInvLightAdapter)
	xferFuncSentry            = server.NewXfer("nox_xxx_XFerSentry_4F5E50", xferSentryAdapter)
	xferFuncWeapon            = server.NewXfer("nox_xxx_XFerWeapon_4F64A0", xferWeaponAdapter)
	xferFuncArmor             = server.NewXfer("nox_xxx_XFerArmor_4F6860", xferArmorAdapter)
	xferFuncTeam              = server.NewXfer("nox_xxx_XFerTeam_4F6D20", xferTeamAdapter)
	xferFuncGold              = server.NewXfer("nox_xxx_XFerGold_4F6EC0", xferGoldAdapter)
	xferFuncAmmo              = server.NewXfer("nox_xxx_XFerAmmo_4F6B20", xferAmmoAdapter)
	xferFuncNPC               = server.NewXfer("nox_xxx_XFerNPC_52ADE0", xferNPCAdapter)
	xferFuncObelisk           = server.NewXfer("nox_xxx_XFerObelisk_4F6F60", xferObeliskAdapter)
	xferFuncToxicCloud        = server.NewXfer("nox_xxx_XFerToxicCloud_4F70A0", xferToxicCloudAdapter)
	xferFuncMonsterGen        = server.NewXfer("nox_xxx_XFerMonsterGen_4F7130", xferMonsterGenAdapter)
	xferFuncRewardMarker      = server.NewXfer("nox_xxx_XFerRewardMarker_4F74D0", xferRewardMarkerAdapter)
)

func xferDefaultAdapter(obj *server.Object, a2 unsafe.Pointer) int {
	return nox_xxx_XFerDefault_4F49A0(asObjectC(obj), a2)
}
func xferSpellPagePedestalAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerSpellPagePedistal_4F4A20(obj))
}
func xferSpellRewardAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerSpellReward_4F5F30(obj))
}
func xferAbilityRewardAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerAbilityReward_4F6240(obj))
}
func xferFieldGuideAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerFieldGuide_4F6390(obj))
}
func xferReadableAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerReadable_4F4AB0(obj))
}
func xferExitAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerExit_4F4B90(obj))
}
func xferDoorAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerDoor_4F4CB0(obj))
}
func xferTriggerAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_unitTriggerXfer_4F4E50(obj))
}
func xferMonsterAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerMonster_528DB0(asObjectC(obj)))
}
func xferHoleAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerHole_4F51D0(obj))
}
func xferTransporterAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerTransporter_4F5300(obj))
}
func xferElevatorAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerElevator_4F53D0(obj))
}
func xferElevatorShaftAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerElevatorShaft_4F54A0(obj))
}
func xferMoverAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerMover_4F5730(obj))
}
func xferGlyphAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerGlyph_4F5890(obj))
}
func xferInvLightAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerInvLight_4F5AA0(obj))
}
func xferSentryAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerSentry_4F5E50(obj))
}
func xferWeaponAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerWeapon_4F64A0(obj))
}
func xferArmorAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerArmor_4F6860(obj))
}
func xferTeamAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerTeam_4F6D20(obj))
}
func xferGoldAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerGold_4F6EC0(obj))
}
func xferAmmoAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerAmmo_4F6B20(obj))
}
func xferNPCAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerNPC_52ADE0(asObjectC(obj)))
}
func xferObeliskAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerObelisk_4F6F60(obj))
}
func xferToxicCloudAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerToxicCloud_4F70A0(obj))
}
func xferMonsterGenAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerMonsterGen_4F7130(obj))
}
func xferRewardMarkerAdapter(obj *server.Object, _ unsafe.Pointer) int {
	return int(nox_xxx_XFerRewardMarker_4F74D0(obj))
}

func init() {
	server.RegisterObjectXfer("DefaultXfer", xferFuncDefault)
	server.RegisterObjectXfer("SpellPagePedestalXfer", xferFuncSpellPagePedestal)
	server.RegisterObjectXfer("SpellRewardXfer", xferFuncSpellReward)
	server.RegisterObjectXfer("AbilityRewardXfer", xferFuncAbilityReward)
	server.RegisterObjectXfer("FieldGuideXfer", xferFuncFieldGuide)
	server.RegisterObjectXfer("ReadableXfer", xferFuncReadable)
	server.RegisterObjectXfer("ExitXfer", xferFuncExit)
	server.RegisterObjectXfer("DoorXfer", xferFuncDoor)
	server.RegisterObjectXfer("TriggerXfer", xferFuncTrigger)
	server.RegisterObjectXfer("MonsterXfer", xferFuncMonster)
	server.RegisterObjectXfer("HoleXfer", xferFuncHole)
	server.RegisterObjectXfer("TransporterXfer", xferFuncTransporter)
	server.RegisterObjectXfer("ElevatorXfer", xferFuncElevator)
	server.RegisterObjectXfer("ElevatorShaftXfer", xferFuncElevatorShaft)
	server.RegisterObjectXfer("MoverXfer", xferFuncMover)
	server.RegisterObjectXfer("GlyphXfer", xferFuncGlyph)
	server.RegisterObjectXfer("InvisibleLightXfer", xferFuncInvLight)
	server.RegisterObjectXfer("SentryXfer", xferFuncSentry)
	server.RegisterObjectXfer("WeaponXfer", xferFuncWeapon)
	server.RegisterObjectXfer("ArmorXfer", xferFuncArmor)
	server.RegisterObjectXfer("TeamXfer", xferFuncTeam)
	server.RegisterObjectXfer("GoldXfer", xferFuncGold)
	server.RegisterObjectXfer("AmmoXfer", xferFuncAmmo)
	server.RegisterObjectXfer("NPCXfer", xferFuncNPC)
	server.RegisterObjectXfer("ObeliskXfer", xferFuncObelisk)
	server.RegisterObjectXfer("ToxicCloudXfer", xferFuncToxicCloud)
	server.RegisterObjectXfer("MonsterGeneratorXfer", xferFuncMonsterGen)
	server.RegisterObjectXfer("RewardMarkerXfer", xferFuncRewardMarker)
}

func nox_xxx_xfer_saveObj_51DF90(a1 *nox_object_t) int {
	return Nox_xxx_xfer_saveObj51DF90(cryptfile.Global(), asObjectS(a1))
}

func nox_xxx_XFerDefault_4F49A0(a1p *nox_object_t, a2 unsafe.Pointer) int {
	if err := Nox_xxx_XFerDefault4F49A0(cryptfile.Global(), asObjectS(a1p), a2); err != nil {
		mapLog.Println("nox_xxx_XFerDefault_4F49A0:", err)
		return 0
	}
	return 1
}

func nox_xxx_XFer_ReadShopItem_52A840(a1 unsafe.Pointer, a2 int) {
	Nox_xxx_XFer_ReadShopItem_52A840(a1, a2)
}

func nox_xxx_XFer_WriteShopItem_52A5F0(a1 unsafe.Pointer) {
	Nox_xxx_XFer_WriteShopItem_52A5F0(a1)
}

func Get_nox_xxx_XFerFieldGuide_4F6390() *server.XferFunc {
	return xferFuncFieldGuide
}

func Get_nox_xxx_XFerAbilityReward_4F6240() *server.XferFunc {
	return xferFuncAbilityReward
}
func Nox_xxx_mapReadWriteObjData_4F4530(a1 *server.Object, a2 int) int {
	return int(nox_xxx_mapReadWriteObjData_4F4530(asObjectC(a1), int32(a2)))
}
func Nox_xxx_xfer_4F3E30(a1 int, a2 *server.Object, a3 uint32) int {
	return int(nox_xxx_xfer_4F3E30(uint16(a1), asObjectC(a2), int32(a3)))
}
