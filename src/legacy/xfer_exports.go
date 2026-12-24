package legacy

/*
#include <stdint.h>
#include "defs.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

//export nox_xxx_xfer_4F3E30
func nox_xxx_xfer_4F3E30(a1 C.ushort, a2p *C.nox_object_t, a3 C.int) C.int {
	return C.int(legacyXFerCodec.ReadInventory(uint16(a1), asObjectS(a2p), int(a3)))
}

//export nox_xxx_servMapLoadPlaceObj_4F3F50
func nox_xxx_servMapLoadPlaceObj_4F3F50(a1p *C.nox_object_t, a2 C.int, a3p unsafe.Pointer) C.int {
	var off *xfer.Int2
	if a3p != nil {
		off = (*xfer.Int2)(a3p)
	}
	return C.int(legacyXFerCodec.PlaceLoadedObject(asObjectS(a1p), AsObjectP(intPtr(a2)), off))
}

//export nox_xxx_readObjectOldVer_4F4170
func nox_xxx_readObjectOldVer_4F4170(a1, a2, a3 C.int) C.int {
	return C.int(legacyXFerCodec.ReadObjectOldVer(AsObjectP(intPtr(a1)), int32(a2), int32(a3)))
}

//export nox_xxx_mapReadWriteObjData_4F4530
func nox_xxx_mapReadWriteObjData_4F4530(a1p *C.nox_object_t, a2 C.int) C.int {
	return C.int(legacyXFerCodec.ReadWriteObjData(asObjectS(a1p), int32(a2)))
}

//export nox_xxx_XFerSpellPagePedistal_4F4A20
func nox_xxx_XFerSpellPagePedistal_4F4A20(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerSpellPagePedestal(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerReadable_4F4AB0
func nox_xxx_XFerReadable_4F4AB0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerReadable(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerExit_4F4B90
func nox_xxx_XFerExit_4F4B90(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerExit(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerDoor_4F4CB0
func nox_xxx_XFerDoor_4F4CB0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerDoor(AsObjectP(intPtr(a1))))
}

//export nox_xxx_unitTriggerXfer_4F4E50
func nox_xxx_unitTriggerXfer_4F4E50(a1 C.float) C.int {
	p := unsafe.Pointer(uintptr(math.Float32bits(float32(a1))))
	return C.int(legacyXFerCodec.XFerTrigger(AsObjectP(p)))
}

//export nox_xxx_XFerHole_4F51D0
func nox_xxx_XFerHole_4F51D0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerHole(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerTransporter_4F5300
func nox_xxx_XFerTransporter_4F5300(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerTransporter(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerElevator_4F53D0
func nox_xxx_XFerElevator_4F53D0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerElevator(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerElevatorShaft_4F54A0
func nox_xxx_XFerElevatorShaft_4F54A0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerElevatorShaft(AsObjectP(intPtr(a1))))
}

//export sub_4F5540
func sub_4F5540(a1 C.int) C.int {
	return C.int(legacyXFerCodec.ReadLegacyScriptHandler((*server.ScriptCallback)(intPtr(a1))))
}

//export nox_xxx_xferReadScriptHandler_4F5580
func nox_xxx_xferReadScriptHandler_4F5580(a1 C.int, a2 *C.char) C.int {
	return C.int(legacyXFerCodec.ReadWriteScriptHandler((*server.ScriptCallback)(intPtr(a1)), (*byte)(unsafe.Pointer(a2))))
}

//export nox_xxx_XFerMover_4F5730
func nox_xxx_XFerMover_4F5730(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerMover(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerGlyph_4F5890
func nox_xxx_XFerGlyph_4F5890(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerGlyph(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerInvLight_4F5AA0
func nox_xxx_XFerInvLight_4F5AA0(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerInvLight(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerSentry_4F5E50
func nox_xxx_XFerSentry_4F5E50(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerSentry(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerSpellReward_4F5F30
func nox_xxx_XFerSpellReward_4F5F30(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerSpellReward(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerAbilityReward_4F6240
func nox_xxx_XFerAbilityReward_4F6240(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerAbilityReward(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerFieldGuide_4F6390
func nox_xxx_XFerFieldGuide_4F6390(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerFieldGuide(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerWeapon_4F64A0
func nox_xxx_XFerWeapon_4F64A0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerWeapon(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerArmor_4F6860
func nox_xxx_XFerArmor_4F6860(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerArmor(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerAmmo_4F6B20
func nox_xxx_XFerAmmo_4F6B20(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerAmmo(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerTeam_4F6D20
func nox_xxx_XFerTeam_4F6D20(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerTeam(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerGold_4F6EC0
func nox_xxx_XFerGold_4F6EC0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerGold(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerObelisk_4F6F60
func nox_xxx_XFerObelisk_4F6F60(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerObelisk(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerToxicCloud_4F70A0
func nox_xxx_XFerToxicCloud_4F70A0(a1 C.int) C.int {
	return C.int(legacyXFerCodec.XFerToxicCloud(AsObjectP(intPtr(a1))))
}

//export nox_xxx_XFerMonsterGen_4F7130
func nox_xxx_XFerMonsterGen_4F7130(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerMonsterGen(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_XFerRewardMarker_4F74D0
func nox_xxx_XFerRewardMarker_4F74D0(a1 *C.int) C.int {
	return C.int(legacyXFerCodec.XFerRewardMarker(AsObjectP(unsafe.Pointer(a1))))
}

//export nox_xxx_interesting_xfer_4D0010
func nox_xxx_interesting_xfer_4D0010(a1 *C.uint32_t, a2 C.int) C.int {
	return C.int(legacyXFerCodec.InterestingXFer((*xfer.Int2)(unsafe.Pointer(a1)), int32(a2)))
}

//export nox_xxx_xferDirectionToAngle_509E00
func nox_xxx_xferDirectionToAngle_509E00(a1 *C.uint32_t) C.int {
	p := (*xfer.Int2)(unsafe.Pointer(a1))
	return C.int(legacyXFerCodec.DirectionToAngle(uint32(p.X), uint32(p.Y)))
}

//export nox_xxx_xferIndexedDirection_509E20
func nox_xxx_xferIndexedDirection_509E20(a1 C.int, a2 *C.int2) C.int {
	return C.int(legacyXFerCodec.IndexedDirection(int32(a1), (*xfer.Int2)(unsafe.Pointer(a2))))
}

//export nox_xxx_XFer_ReadMonsterBuffs_52AAB0
func nox_xxx_XFer_ReadMonsterBuffs_52AAB0(ptr *C.uint32_t) C.int {
	return C.int(legacyXFerCodec.XFerReadMonsterBuffs(AsObjectP(unsafe.Pointer(ptr))))
}

//export sub_52A440
func sub_52A440(a1, a2, a3 C.int) C.int {
	return C.int(legacyXFerCodec.XFerActionItem((*server.AIStackItem)(intPtr(a2)), int32(a3)))
}

//export nox_xxx_XFer_ActionData_529CE0
func nox_xxx_XFer_ActionData_529CE0(unit C.int) C.int {
	return C.int(legacyXFerCodec.XFerActionData(AsObjectP(intPtr(unit))))
}

//export nox_xxx_XFerMonster_528DB0
func nox_xxx_XFerMonster_528DB0(obj *C.nox_object_t) C.int {
	return C.int(legacyXFerCodec.XFerMonster(asObjectS(obj)))
}

//export nox_xxx_XFerNPC_52ADE0
func nox_xxx_XFerNPC_52ADE0(obj *C.nox_object_t) C.int {
	return C.int(legacyXFerCodec.XFerNPC(asObjectS(obj)))
}
