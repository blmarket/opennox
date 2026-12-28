package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

func nox_xxx_xfer_4F3E30(a1 uint16, a2p *nox_object_t, a3 int32) int32 {
	return int32(legacyXFerCodec.ReadInventory(uint16(a1), asObjectS(a2p), int(a3)))
}

func nox_xxx_servMapLoadPlaceObj_4F3F50(a1p *nox_object_t, a2 int32, a3p unsafe.Pointer) int32 {
	var off *xfer.Int2
	if a3p != nil {
		off = (*xfer.Int2)(a3p)
	}
	return int32(legacyXFerCodec.PlaceLoadedObject(asObjectS(a1p), AsObjectP(intPtr(a2)), off))
}

func nox_xxx_readObjectOldVer_4F4170(a1, a2, a3 int32) int32 {
	return int32(legacyXFerCodec.ReadObjectOldVer(AsObjectP(intPtr(a1)), int32(a2), int32(a3)))
}

func nox_xxx_mapReadWriteObjData_4F4530(a1p *nox_object_t, a2 int32) int32 {
	return int32(legacyXFerCodec.ReadWriteObjData(asObjectS(a1p), int32(a2)))
}

func nox_xxx_XFerSpellPagePedistal_4F4A20(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerSpellPagePedestal(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerReadable_4F4AB0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerReadable(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerExit_4F4B90(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerExit(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerDoor_4F4CB0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerDoor(AsObjectP(intPtr(a1))))
}

func nox_xxx_unitTriggerXfer_4F4E50(p unsafe.Pointer) int32 {
	return int32(legacyXFerCodec.XFerTrigger(AsObjectP(p)))
}

func nox_xxx_XFerHole_4F51D0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerHole(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerTransporter_4F5300(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerTransporter(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerElevator_4F53D0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerElevator(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerElevatorShaft_4F54A0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerElevatorShaft(AsObjectP(intPtr(a1))))
}

func sub_4F5540(a1 int32) int32 {
	return int32(legacyXFerCodec.ReadLegacyScriptHandler((*server.ScriptCallback)(intPtr(a1))))
}

func nox_xxx_xferReadScriptHandler_4F5580(a1 int32, a2 *int8) int32 {
	return int32(legacyXFerCodec.ReadWriteScriptHandler((*server.ScriptCallback)(intPtr(a1)), (*byte)(unsafe.Pointer(a2))))
}

func nox_xxx_XFerMover_4F5730(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerMover(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerGlyph_4F5890(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerGlyph(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerInvLight_4F5AA0(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerInvLight(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerSentry_4F5E50(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerSentry(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerSpellReward_4F5F30(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerSpellReward(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerAbilityReward_4F6240(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerAbilityReward(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerFieldGuide_4F6390(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerFieldGuide(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerWeapon_4F64A0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerWeapon(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerArmor_4F6860(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerArmor(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerAmmo_4F6B20(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerAmmo(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerTeam_4F6D20(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerTeam(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerGold_4F6EC0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerGold(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerObelisk_4F6F60(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerObelisk(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerToxicCloud_4F70A0(a1 int32) int32 {
	return int32(legacyXFerCodec.XFerToxicCloud(AsObjectP(intPtr(a1))))
}

func nox_xxx_XFerMonsterGen_4F7130(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerMonsterGen(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_XFerRewardMarker_4F74D0(a1 *int32) int32 {
	return int32(legacyXFerCodec.XFerRewardMarker(AsObjectP(unsafe.Pointer(a1))))
}

func nox_xxx_interesting_xfer_4D0010(a1 *uint32, a2 int32) int32 {
	return int32(legacyXFerCodec.InterestingXFer((*xfer.Int2)(unsafe.Pointer(a1)), int32(a2)))
}

func nox_xxx_xferDirectionToAngle_509E00(a1 *uint32) int32 {
	p := (*xfer.Int2)(unsafe.Pointer(a1))
	return int32(legacyXFerCodec.DirectionToAngle(uint32(p.X), uint32(p.Y)))
}

func nox_xxx_xferIndexedDirection_509E20(a1 int32, a2 *int2) int32 {
	return int32(legacyXFerCodec.IndexedDirection(int32(a1), (*xfer.Int2)(unsafe.Pointer(a2))))
}

func nox_xxx_XFer_ReadMonsterBuffs_52AAB0(ptr *uint32) int32 {
	return int32(legacyXFerCodec.XFerReadMonsterBuffs(AsObjectP(unsafe.Pointer(ptr))))
}

func sub_52A440(a1, a2, a3 int32) int32 {
	return int32(legacyXFerCodec.XFerActionItem((*server.AIStackItem)(intPtr(a2)), int32(a3)))
}

func nox_xxx_XFer_ActionData_529CE0(unit int32) int32 {
	return int32(legacyXFerCodec.XFerActionData(AsObjectP(intPtr(unit))))
}

func nox_xxx_XFerMonster_528DB0(obj *nox_object_t) int32 {
	return int32(legacyXFerCodec.XFerMonster(asObjectS(obj)))
}

func nox_xxx_XFerNPC_52ADE0(obj *nox_object_t) int32 {
	return int32(legacyXFerCodec.XFerNPC(asObjectS(obj)))
}
