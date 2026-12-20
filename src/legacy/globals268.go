package legacy

/*
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "server__ability__ability.h"
#include "server__magic__plyrgide.h"
#include "server__magic__plyrspel.h"
#include "server__object__health.h"

extern uint64_t qword_581450_9512;
extern uint32_t dword_5d4594_2489160;
extern uint32_t dword_5d4594_3835348;
extern uint32_t dword_5d4594_3835352;
extern uint32_t dword_5d4594_3835356;
extern uint32_t dword_5d4594_3835360;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_updateWaterBarrel_53CB90
func nox_xxx_updateWaterBarrel_53CB90(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := gameFrame() - AsObjectP(p1).Field32
	if v1 == 8 {
		*memmap.PtrUint32(0x5D4594, 2488664) = 0
		var a1a C.float4
		a1a.field_0 = C.float(float64(obj1.PosVec.X) - 40.0)
		a1a.field_4 = C.float(float64(obj1.PosVec.Y) - 40.0)
		a1a.field_8 = C.float(float64(obj1.PosVec.X) + 40.0)
		a1a.field_C = C.float(float64(obj1.PosVec.Y) + 40.0)
		nox_xxx_getUnitsInRect_517C10(&a1a, unsafe.Pointer(C.nox_xxx_waterBarrel_53CC30), unsafe.Pointer(&obj1.PosVec))
		if memmap.Uint32(0x5D4594, 2488664) != 0 {
			nox_xxx_aud_501960(283, (*nox_object_t)(p1), 0, 0)
		}
	} else if v1 >= 0x1E {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_waterBarrel_53CC30
func nox_xxx_waterBarrel_53CC30(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	p2 := (*types.Pointf)(intPtr(a2))
	if uint32(obj1.ObjClass)&0x2000 != 0 {
		v3 := float64(p2.X - obj1.PosVec.X)
		v4 := float64(p2.Y - obj1.PosVec.Y)
		if math.Sqrt(v4*v4+v3*v3)-float64(obj1.Shape.Circle.R) <= 40.0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			*memmap.PtrUint32(0x5D4594, 2488664) = 1
		}
	}
}

//export nox_xxx_updateMoonglow_53D270
func nox_xxx_updateMoonglow_53D270(a1 C.int) {
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(AsObjectP(p1).ObjOwner)
	if v1 != nil {
		if byte(AsObjectP(v1).ObjClass)&4 != 0 {
			v2 := AsObjectP(v1).UpdateData
			if byte(AsObjectP(v1).ObjFlags)&0x20 != 0 || gameFrame()-AsObjectP(p1).Field32 > 300*gameFPS() {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
				nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner)), 1)
			} else {
				pi := unsafe.Pointer(asPlayerUpdate(v2).Player)
				var v3 C.float2
				v3.field_0 = C.float(float64(int32(AsPlayerP(pi).CursorVec.X)))
				v3.field_4 = C.float(float64(int32(AsPlayerP(pi).CursorVec.Y)))
				if sub_517590(float32(v3.field_0), float32(v3.field_4)) != 0 {
					nox_xxx_unitMove_4E7010((*nox_object_t)(p1), &v3)
				}
			}
		}
	} else {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_updateTelekinesis_53D330
func nox_xxx_updateTelekinesis_53D330(a1 C.int) {
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(AsObjectP(p1).ObjOwner)
	v2 := AsObjectP(v1).UpdateData
	if uint32(AsObjectP(v1).ObjFlags)&0x8020 != 0 || gameFrame()-AsObjectP(p1).Field32 > 20*gameFPS() {
		v4 := (*nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner))
		v3 := nox_xxx_spellGetAud44_424800(127, 2)
		nox_xxx_aud_501960(int32(v3), v4, 0, 0)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner)), 24)
	} else {
		pi := unsafe.Pointer(asPlayerUpdate(v2).Player)
		var v5 C.float4
		v5.field_8 = C.float(float64(int32(AsPlayerP(pi).CursorVec.X)))
		v5.field_C = C.float(float64(int32(AsPlayerP(pi).CursorVec.Y)))
		v5.field_0 = C.float(AsObjectP(v1).PosVec.X)
		v5.field_4 = C.float(AsObjectP(v1).PosVec.Y)
		if nox_xxx_mapTraceRay_535250(&v5, nil, nil, 5) != 0 {
			nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&v5.field_8)))
		}
	}
}

//export nox_xxx_updateFist_53D400
func nox_xxx_updateFist_53D400(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	if obj1.ZVal <= 0.0 && int32(AsObjectP(p1).ObjFlags) >= 0 {
		nox_xxx_aud_501960(48, (*nox_object_t)(p1), 0, 0)
		C.nox_xxx_sMakeScorch_537AF0((*C.float)(unsafe.Pointer(&obj1.PosVec)), 2)
		v1 := float64(obj1.Shape.Circle.R + obj1.PosVec.X)
		AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) | 0x80000000)
		var a2 C.float2
		a2.field_4 = C.float(obj1.PosVec.Y)
		a2.field_0 = C.float(v1)
		C.nox_xxx_netSendPointFx_522FF0(C.char(138-256), &a2)
		v2 := float64(obj1.PosVec.X - obj1.Shape.Circle.R)
		a2.field_4 = C.float(obj1.PosVec.Y)
		a2.field_0 = C.float(v2)
		C.nox_xxx_netSendPointFx_522FF0(C.char(138-256), &a2)
		v3 := float64(obj1.Shape.Circle.R + obj1.PosVec.Y)
		a2.field_0 = C.float(obj1.PosVec.X)
		a2.field_4 = C.float(v3)
		C.nox_xxx_netSendPointFx_522FF0(C.char(138-256), &a2)
		nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&obj1.PosVec)), 30)
	}
	if obj1.ZVal >= 200.0 && int32(AsObjectP(p1).ObjFlags) < 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
	if gameFrame()-AsObjectP(p1).Field32 > 3*gameFPS() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_updateFlameCleanse_53D510
func nox_xxx_updateFlameCleanse_53D510(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	var v4 C.float4
	v4.field_0 = C.float(AsObjectP(p1).Pos39.X)
	v4.field_4 = C.float(AsObjectP(p1).Pos39.Y)
	v4.field_8 = C.float(obj1.PosVec.X)
	v4.field_C = C.float(obj1.PosVec.Y)
	if int32(gameFrame()) >= int32(AsObjectP(p1).Field34) ||
		nox_xxx_mapTraceRay_535250(&v4, nil, nil, 65) == 0 ||
		gameFrame()-AsObjectP(p1).Field32 > 3 && obj1.PrevPos.X == obj1.PosVec.X && obj1.PrevPos.Y == obj1.PosVec.Y {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_updateToxicCloud_53D850
func nox_xxx_updateToxicCloud_53D850(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if AsObjectP(p1).Field34 < gameFrame() {
		nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&obj1.PosVec)), 75.0, unsafe.Pointer(C.sub_53D8C0), p1)
		AsObjectP(p1).Field34 = gameFrame() + uint32(nox_common_randomInt_415FA0(5, 10))
	}
	if c := *(*uint32)(v1); c != 0 {
		*(*uint32)(v1) = c - 1
	}
	if *(*uint32)(v1) == 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export sub_53D8C0
func sub_53D8C0(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj1.ObjClass)&6 != 0 {
		var v8 C.float4
		v8.field_0 = C.float(obj2.PosVec.X)
		v8.field_4 = C.float(obj2.PosVec.Y)
		v8.field_8 = C.float(obj1.PosVec.X)
		v8.field_C = C.float(obj1.PosVec.Y)
		if nox_xxx_mapTraceRay_535250(&v8, nil, nil, 5) != 0 {
			v7 := nox_common_randomInt_415FA0(3, 10)
			v5 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p2))
			ccall.CallVoidUPtr5(AsObjectP(p1).Damage, uintptr(p1), uintptr(unsafe.Pointer(v5)), uintptr(p2), uintptr(v7), 5)
			v6 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p2))
			if nox_xxx_unitIsEnemyTo_5330C0(v6, (*nox_object_t)(p1)) != 0 {
				C.nox_xxx_activatePoison_4EE7E0(a1, 1, 1)
			}
		}
	}
}

//export nox_xxx_updateSmallToxicCloud_53D960
func nox_xxx_updateSmallToxicCloud_53D960(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if AsObjectP(p1).Field34 < gameFrame() {
		nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&obj1.PosVec)), 35.0, unsafe.Pointer(C.nox_xxx_toxicCloudPoison_53D9D0), p1)
		AsObjectP(p1).Field34 = gameFrame() + uint32(nox_common_randomInt_415FA0(5, 10))
	}
	if c := *(*uint32)(v1); c != 0 {
		*(*uint32)(v1) = c - 1
	}
	if *(*uint32)(v1) == 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_toxicCloudPoison_53D9D0
func nox_xxx_toxicCloudPoison_53D9D0(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj1.ObjClass)&6 != 0 {
		var v7 C.float4
		v7.field_0 = C.float(obj2.PosVec.X)
		v7.field_4 = C.float(obj2.PosVec.Y)
		v7.field_8 = C.float(obj1.PosVec.X)
		v7.field_C = C.float(obj1.PosVec.Y)
		if nox_xxx_mapTraceRay_535250(&v7, nil, nil, 5) != 0 {
			v5 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p2))
			ccall.CallVoidUPtr5(AsObjectP(p1).Damage, uintptr(p1), uintptr(unsafe.Pointer(v5)), uintptr(p2), 0, 5)
			v6 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p2))
			if nox_xxx_unitIsEnemyTo_5330C0(v6, (*nox_object_t)(p1)) != 0 {
				C.nox_xxx_activatePoison_4EE7E0(a1, 1, 1)
			}
		}
	}
}

//export nox_xxx_updateFlag_53DDF0
func nox_xxx_updateFlag_53DDF0(a1 C.int) C.int {
	type flagUpdateData struct {
		Pos   types.Pointf
		Frame uint32
	}
	v1 := intPtr(a1)
	v2 := (*flagUpdateData)(AsObjectP(v1).UpdateData)
	result := C.int(v2.Frame)
	if result != 0 {
		v4 := sub_4ECBD0(a1)
		v5 := v2.Frame
		v7 := uint8(AsObjectP(v1).TeamVal.ID)
		result = C.int(3 * gameFPS())
		if gameFrame()-v5 > 30*gameFPS() {
			nox_xxx_aud_501960(305, (*nox_object_t)(v1), 0, 0)
			v2.Frame = 0
			sub_4E82C0(C.uchar(v7), 0, C.char(v4), 0)
			nox_xxx_unitMove_4E7010((*nox_object_t)(v1), (*C.float2)(unsafe.Pointer(&v2.Pos)))
			result = nox_xxx_netInformTextMsg2_4DA180(8, (*C.uchar)(unsafe.Pointer(&v4)))
		}
	}
	return result
}

//export nox_xxx_updateCrown_53E1D0
func nox_xxx_updateCrown_53E1D0(a1 C.int) {
	type crownUpdateData struct {
		Prev   *server.Object
		Holder *server.Object
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := (*crownUpdateData)(obj1.UpdateData)
	v2 := v1.Holder
	if v2 == nil || uint32(v2.ObjFlags)&0x8020 != 0 {
		if p0 := v1.Prev; p0 != nil && uint8(p0.ObjFlags)&0x20 != 0 {
			v1.Prev = nil
		}
		v3 := unsafe.Pointer(obj1.ObjOwner)
		if v3 != nil {
			if uint32(AsObjectP(v3).ObjFlags)&0x8020 != 0 {
				nox_xxx_unitClearOwner_4EC300((*nox_object_t)(p1))
			} else {
				v4 := float64(AsObjectP(v3).Shape.Circle.R + obj1.Shape.Circle.R)
				var v6 C.float4
				v6.field_0 = C.float(AsObjectP(v3).PosVec.X)
				v6.field_4 = C.float(AsObjectP(v3).PosVec.Y)
				v5 := v4 + 10.0
				dir := int(int16(AsObjectP(v3).Direction1))
				v6.field_8 = C.float(v5*float64(memmap.Float32(0x587000, uintptr(194136+8*dir))) + float64(AsObjectP(v3).PosVec.X))
				v6.field_C = C.float(v5*float64(memmap.Float32(0x587000, uintptr(194140+8*dir))) + float64(AsObjectP(v3).PosVec.Y))
				if nox_xxx_mapTraceRay_535250(&v6, nil, nil, 5) != 0 {
					nox_xxx_unitMove_4E7010((*nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&v6.field_8)))
				}
			}
		}
	} else {
		C.sub_4F3400(C.int(uintptr(unsafe.Pointer(v2))), a1, 1)
	}
}

//export nox_xxx_recalculateArmorVal_53E300
func nox_xxx_recalculateArmorVal_53E300(a1 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	var v4 float32
	for i := unsafe.Pointer(AsObjectP(p1).InvFirstItem); i != nil; i = unsafe.Pointer(AsObjectP(i).InvNextItem) {
		if uint32(AsObjectP(i).ObjClass)&0x2000000 != 0 && uint32(AsObjectP(i).ObjFlags)&0x100 != 0 {
			v4 = float32(float64(nox_xxx_itemApplyDefendEffect_415C00(C.int(uintptr(i)))) + float64(v4))
		}
	}
	if float64(v4) > math.Float64frombits(uint64(C.qword_581450_9512)) {
		v4 = 1.0
	}
	result := uint32(obj1.ObjClass)
	if result&4 != 0 {
		result = uint32(uintptr(obj1.UpdateData))
		asPlayerUpdate(obj1.UpdateData).Field57 = math.Float32bits(v4)
	} else if result&2 != 0 {
		result = math.Float32bits(v4)
		asMonsterUpdate(obj1.UpdateData).Field518 = result
	}
	return C.int(result)
}

//export sub_53F930
func sub_53F930(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	if byte(obj1.ObjClass)&4 == 0 {
		return 0
	}
	v2 := obj1.UpdateData
	v3 := int(nox_xxx_guide_427010((*C.char)(AsObjectP(p2).UseData.Ptr)))
	pi := unsafe.Pointer(asPlayerUpdate(v2).Player)
	if nox_common_gameFlags_check_40A5C0(4096) && uint8(AsPlayerP(pi).PlayerClass()) != 2 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), internCStr("pickup.c:ObjectEquipClassFail"), 0)
		return 0
	}
	if AsPlayerP(pi).BeastScrollLvl[v3] != 0 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), internCStr("objcoll.c:AlreadyHaveGuide"), 0)
		return 0
	}
	C.nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(a1, C.int(v3), 1)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p2))
	return 1
}

//export nox_xxx_useSpellReward_53F9E0
func nox_xxx_useSpellReward_53F9E0(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	v2 := AsObjectP(p2).UseData.Ptr
	v3 := 0
	v4 := obj1.UpdateData
	if byte(obj1.ObjClass)&4 == 0 {
		return 0
	}
	v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)
	v6 := uint8(AsPlayerP(v5).PlayerClass())
	if v6 != 1 && v6 != 2 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), internCStr("use.c:SpellRewardClassFail"), 0)
		nox_xxx_aud_501960(925, (*nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		return 0
	}
	sp := int(*(*uint8)(v2))
	if nox_xxx_playerCheckSpellClass_57AEA0(C.int(v6), C.int(sp)) != 0 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), internCStr("use.c:SpellRewardClassFail"), 0)
		nox_xxx_aud_501960(925, (*nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		return 0
	}
	if nox_common_gameFlags_check_40A5C0(6144) && AsPlayerP(v5).SpellLvl[sp] == 0 {
		v3 = 1
	}
	if C.nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(p1), C.int(sp), 1, C.int(v3), 0) != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p2))
	} else {
		nox_xxx_aud_501960(925, (*nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
	}
	return 1
}

//export nox_xxx_useAbilityReward_53FAE0
func nox_xxx_useAbilityReward_53FAE0(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	v2 := AsObjectP(p2).UseData.Ptr
	v3 := 0
	v4 := obj1.UpdateData
	if byte(obj1.ObjClass)&4 == 0 {
		return 0
	}
	pi := unsafe.Pointer(asPlayerUpdate(v4).Player)
	if uint8(AsPlayerP(pi).PlayerClass()) != 0 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), internCStr("pickup.c:ObjectEquipClassFail"), 0)
		nox_xxx_aud_501960(925, (*nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
		return 0
	}
	ab := int(*(*uint8)(v2))
	if nox_common_gameFlags_check_40A5C0(6144) && AsPlayerP(pi).SpellLvl[ab] == 0 {
		v3 = 1
	}
	if C.nox_xxx_abilityRewardServ_4FB9C0_ability(a1, C.int(ab), C.int(v3)) != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p2))
	} else {
		nox_xxx_aud_501960(925, (*nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
	}
	return 1
}

var corpsePartPrefixes = [11]string{
	"CorpseSkull",
	"CorpseRibCage",
	"CorpsePelvis",
	"CorpseLeftLowerLeg",
	"CorpseLeftUpperLeg",
	"CorpseLeftLowerArm",
	"CorpseLeftUpperArm",
	"CorpseRightLowerLeg",
	"CorpseRightUpperLeg",
	"CorpseRightLowerArm",
	"CorpseRightUpperArm",
}

//export nox_xxx_createCorpse_53FCA0
func nox_xxx_createCorpse_53FCA0() {
	for i := 0; i < 9; i++ {
		var off uintptr
		switch i {
		case 0:
			off = 281216
		case 1:
			off = 281220
		case 2:
			off = 281224
		case 3:
			off = 281228
		case 5:
			off = 281232
		case 6:
			off = 281236
		case 7:
			off = 281240
		case 8:
			off = 281244
		default:
			continue
		}
		suf := GoString((*C.char)(memmap.PtrOff(0x587000, off)))
		for j, pref := range corpsePartPrefixes {
			var buf [32]byte
			n := copy(buf[:31], pref)
			n += copy(buf[n:31], suf)
			buf[n] = 0
			*memmap.PtrUint32(0x5D4594, uintptr(2488740+4*j+44*i)) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(&buf[0]))))
		}
	}
	*memmap.PtrUint32(0x5D4594, 2488736) = 1
}

//export nox_xxx_mobHealSomeone_5411A0
func nox_xxx_mobHealSomeone_5411A0(a3p *nox_object_t) C.int {
	p3 := unsafe.Pointer(a3p)
	v1 := AsObjectP(p3).UpdateData
	if uint32(AsObjectP(p3).ObjFlags)&0x1000000 == 0 || nox_xxx_monsterCanCast_534300(a3p) == 0 ||
		uint8(gameFrame())&0x1F != 0 || sub_5408A0(C.int(uintptr(p3))) != 0 {
		return 0
	}
	v2 := uint32(asMonsterUpdate(v1).StatusFlags)
	if v2&0x800 != 0 {
		v3 := AsObjectP(p3).HealthData
		v4 := v3.Max
		if v4 != 0 && v3.Cur < v4>>1 {
			nox_xxx_monsterCast_540A30(a3p, 41, a3p)
			return 0
		}
	}
	if v2&0x1000 == 0 {
		return 0
	}
	v6 := nox_common_gameFlags_check_40A5C0(4096)
	C.dword_5d4594_2489160 = 0
	v7 := 250.0
	if v6 {
		v7 = 640.0
	}
	var a1 C.float4
	a1.field_0 = C.float(float64(AsObjectP(p3).PosVec.X) - v7)
	a1.field_4 = C.float(float64(AsObjectP(p3).PosVec.Y) - v7)
	a1.field_8 = C.float(v7 + float64(AsObjectP(p3).PosVec.X))
	a1.field_C = C.float(v7 + float64(AsObjectP(p3).PosVec.Y))
	nox_xxx_getUnitsInRect_517C10(&a1, unsafe.Pointer(C.nox_xxx_mobMayHealThis_5412A0), p3)
	if C.dword_5d4594_2489160 == 0 {
		return 0
	}
	nox_xxx_monsterCast_540A30(a3p, 41, (*nox_object_t)(intPtr(C.int(C.dword_5d4594_2489160))))
	return 1
}

//export nox_xxx_mobMayHealThis_5412A0
func nox_xxx_mobMayHealThis_5412A0(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	p2 := intPtr(a2)
	if p2 != p1 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p2), (*nox_object_t)(p1)) == 0 {
		if hp := unsafe.Pointer(AsObjectP(p1).HealthData); hp != nil && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 {
			if nox_xxx_unitCanInteractWith_5370E0((*nox_object_t)(p2), (*nox_object_t)(p1), 0) != 0 {
				if *(*uint16)(hp) < (*server.HealthData)(hp).Max>>1 {
					C.dword_5d4594_2489160 = C.uint32_t(uintptr(p1))
				}
			}
		}
	}
}

//export nox_xxx_tileSubtile_544310
func nox_xxx_tileSubtile_544310(a1 *C.float2) C.int {
	C.dword_5d4594_3835352 = 1
	v1 := float64(a1.field_0) + 11.5
	var v8 [8]uint32
	v8[1] = uint32(C.dword_5d4594_3835348)
	v8[0] = memmap.Uint32(0x973F18, 35912)
	v8[2] = 0
	v8[5] = 0
	v8[3] = ^uint32(0)
	v8[4] = ^uint32(0)
	v8[6] = uint32(C.dword_5d4594_3835356)
	v8[7] = uint32(C.dword_5d4594_3835360)
	v2 := float64(a1.field_4) + 11.5
	v3 := C.int(int64(v1 * 0.021739131))
	v9 := float32(v2)
	v4 := C.int(int64(v2 * 0.021739131))
	v5 := C.int(int32(int64(v1)) % 46)
	v6 := C.int(int64(v9) % 46)
	var result C.int
	if memmap.Uint32(0x973F18, 35912) == 255 {
		result = sub_51D9C0(v3, v4, v5, v6, 0)
	} else {
		result = sub_51D9C0(v3, v4, v5, v6, C.int(uintptr(unsafe.Pointer(&v8[0]))))
	}
	C.dword_5d4594_3835352 = 0
	return result
}

//export nox_xxx_mobActionMoveTo_5443F0
func nox_xxx_mobActionMoveTo_5443F0(a1 C.int) C.char {
	v1 := intPtr(a1)
	v2 := AsObjectP(v1).UpdateData
	if nox_xxx_monsterIsMoveing_534320(a1) == 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(v1)))
	}
	mud := (*server.MonsterUpdateData)(v2)
	act4 := &mud.AIStack[mud.AIStackInd]
	if sub_50A040(a1) == 3 {
		v5 := float64(asMonsterUpdate(v2).Field329) * 3.0
		v14 := float64(float32(v5))
		v6 := v5 + 30.0
		v7 := float64(math.Float32frombits(uint32(act4.Args[0])) - AsObjectP(v1).PosVec.X)
		v8 := float64(math.Float32frombits(uint32(act4.Args[1])) - AsObjectP(v1).PosVec.Y)
		v9 := v8*v8 + v7*v7
		if v9 >= v14*v14 {
			if v9 > v6*v6 {
				sub_534750(a1)
			}
		} else {
			sub_534780(a1)
		}
	}
	if C.nox_xxx_creatureSetMovePath_50D5A0(a1) == 1 {
		v10 := uint8(asMonsterUpdate(v2).Field71)
		v11 := v10 == 2 || v10 == 1 && gameFrame()-asMonsterUpdate(v2).Field135 < 5*gameFPS()
		if v10 == 1 {
			asMonsterUpdate(v2).Field135 = gameFrame()
		}
		if v10 == 0 && sub_547F10() == 0 && act4.Args[2] == 0 {
			C.nox_xxx_mobCalcDir_533CC0(a1, (*C.float)(unsafe.Pointer(&act4.Args[0])))
			nox_xxx_monsterPopAction_50A160((*nox_object_t)(v1))
		}
		if v11 {
			if v12 := pushAction(v1, 41, "GAME4_3.c"); v12 != nil {
				(*server.AIStackItem)(v12).Args[0] = uintptr(gameFrame() + uint32(nox_common_randomInt_415FA0(int(2*gameFPS()), int(4*gameFPS()))))
			}
			pushAction(v1, 29, "GAME4_3.c")
			asMonsterUpdate(v2).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(v2).StatusFlags) | 0x200000)
		}
		if uint8(asMonsterUpdate(v2).Field71) != 0 {
			if v13 := pushAction(v1, 1, "GAME4_3.c"); v13 != nil {
				(*server.AIStackItem)(v13).Args[0] = uintptr(gameFrame() + uint32(nox_common_randomInt_415FA0(int(gameFPS()>>1), int(gameFPS()))))
			}
		}
	}
	return nox_xxx_monsterMoveAudio_534030(a1)
}

//export nox_xxx_mobActionMoveToFar_5445C0
func nox_xxx_mobActionMoveToFar_5445C0(a1 *C.int) C.char {
	p1 := unsafe.Pointer(a1)
	v1 := AsObjectP(p1).UpdateData
	var v2 int
	if sub_5343C0(C.int(uintptr(p1))) == 0 && nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) == 0 || func() bool {
		v2 = sub_545E60((*nox_object_t)(p1))
		return v2 == 0
	}() {
		if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
			if asMonsterUpdate(v1).CurrentEnemy != nil {
				if v3 := pushAction(p1, 15, "GAME4_3.c"); v3 != nil {
					v4 := unsafe.Pointer(asMonsterUpdate(v1).CurrentEnemy)
					(*server.AIStackItem)(v3).Args[0] = uintptr(math.Float32bits(AsObjectP(v4).PosVec.X))
					(*server.AIStackItem)(v3).Args[1] = uintptr(math.Float32bits(AsObjectP(v4).PosVec.Y))
					(*server.AIStackItem)(v3).Args[2] = uintptr(gameFrame())
				}
			}
		}
		return nox_xxx_mobActionMoveTo_5443F0(C.int(uintptr(p1)))
	}
	return C.char(v2)
}

//export nox_xxx_mobActionDodge_544640
func nox_xxx_mobActionDodge_544640(a1 C.int) {
	v1 := intPtr(a1)
	v2 := AsObjectP(v1).UpdateData
	if nox_xxx_monsterIsMoveing_534320(a1) != 0 {
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(v1), 3) == 0 &&
			nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(v1), 5) == 0 &&
			nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(v1), 28) == 0 {
			mud := (*server.MonsterUpdateData)(v2)
			act := &mud.AIStack[mud.AIStackInd]
			v3 := float64(math.Float32frombits(uint32(act.Args[0])) - AsObjectP(v1).PosVec.X)
			v4 := float64(math.Float32frombits(uint32(act.Args[1])) - AsObjectP(v1).PosVec.Y)
			v7 := float64(float32(v4))
			v5 := math.Sqrt(v4*v7+v3*v3) + 0.000099999997
			v8 := float64(float32(v5))
			if v5 >= 8.0 {
				v6 := float64(asMonsterUpdate(v2).MonsterDef.RunMultiplier96) * float64(AsObjectP(v1).SpeedCur)
				AsObjectP(v1).SpeedCur = float32(v6)
				AsObjectP(v1).ForceVec.X = float32(v6 * v3 / v8)
				AsObjectP(v1).ForceVec.Y = float32(v7 * float64(AsObjectP(v1).SpeedCur) / v8)
			} else {
				nox_xxx_monsterPopAction_50A160((*nox_object_t)(v1))
			}
		}
	} else {
		nox_xxx_monsterPopAction_50A160((*nox_object_t)(v1))
	}
}

//export sub_544950
func sub_544950(a1 C.int) C.char {
	return nox_xxx_mobActionMoveTo_5443F0(a1)
}

//export nox_xxx_mobSearchEdible_544A00
func nox_xxx_mobSearchEdible_544A00(a1 *nox_object_t, a2 C.float) C.int {
	p1 := unsafe.Pointer(a1)
	*memmap.PtrUint32(0x5D4594, 2489452) = 0
	*memmap.PtrUint32(0x5D4594, 2489444) = 1259902592
	nox_xxx_unitsGetInCircle_517F90((*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)), a2, unsafe.Pointer(C.nox_xxx_mobSearchEdible2_544A40), p1)
	return C.int(memmap.Uint32(0x5D4594, 2489452))
}

//export nox_xxx_mobSearchEdible2_544A40
func nox_xxx_mobSearchEdible2_544A40(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj1.ObjClass)&0x10 != 0 {
		v2 := uint32(obj1.ObjSubClass)
		if v2&4 == 0 && (v2&0x80 == 0 || nox_xxx_isNotPoisoned_5347F0(a2) != 0) {
			v3 := uint32(obj1.ObjSubClass)
			if v3&8 == 0 || v3&0x10 != 0 && nox_common_gameFlags_check_40A5C0(0x2000) && byte(obj2.ObjSubClass)&0x10 != 0 {
				if nox_xxx_unitCanInteractWith_5370E0((*nox_object_t)(p2), (*nox_object_t)(p1), 0) != 0 {
					v4 := float64(obj1.PosVec.X - obj2.PosVec.X)
					v5 := float64(obj1.PosVec.Y - obj2.PosVec.Y)
					v6 := v5*v5 + v4*v4
					if v6 < float64(memmap.Float32(0x5D4594, 2489444)) {
						*memmap.PtrFloat32(0x5D4594, 2489444) = float32(v6)
						*memmap.PtrUint32(0x5D4594, 2489452) = uint32(a1)
					}
				}
			}
		}
	}
}

//export nox_xxx_mobActionPickupObject_544B90
func nox_xxx_mobActionPickupObject_544B90(a1 C.int) C.char {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	mud := (*server.MonsterUpdateData)(v1)
	v2 := &mud.AIStack[mud.AIStackInd]
	v3 := unsafe.Pointer(v2.Args[0])
	target := AsObjectP(v3)
	if v3 != nil {
		v4 := float64(target.PosVec.X - obj1.PosVec.X)
		v5 := float64(target.PosVec.Y - obj1.PosVec.Y)
		if v5*v5+v4*v4 < 5625.0 {
			if nox_xxx_unitCanInteractWith_5370E0((*nox_object_t)(p1), (*nox_object_t)(v3), 0) != 0 {
				nox_xxx_inventoryServPlace_4F36F0((*nox_object_t)(p1), (*nox_object_t)(v3), 1, 1)
				if byte(target.ObjSubClass)&0x10 != 0 {
					nox_xxx_useByNetCode_53F8E0(a1, C.int(uintptr(v3)))
				}
			}
		}
	}
	return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1)))
}

//export nox_xxx_zombieBurnDeleteCheck_544CA0
func nox_xxx_zombieBurnDeleteCheck_544CA0(a1 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	v1 := AsObjectP(p1).UpdateData
	if nox_xxx_unitIsZombie_534A40(C.int(uintptr(p1))) != 0 {
		if uint32(asMonsterUpdate(v1).StatusFlags)&0x80000 != 0 {
			nox_xxx_zombieBurnDelete_544CE0(a1)
		}
	}
}

//export nox_xxx_zombieBurnDelete_544CE0
func nox_xxx_zombieBurnDelete_544CE0(a1 *C.uint32_t) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	v1 := unsafe.Pointer(obj1.ObjOwner)
	if v1 != nil && byte(AsObjectP(v1).ObjClass)&4 != 0 {
		v2 := uint32(obj1.ObjSubClass) &^ 0x80
		v3 := AsObjectP(v1).UpdateData
		AsObjectP(p1).ObjSubClass = object.SubClass(v2)
		pi := unsafe.Pointer(asPlayerUpdate(v3).Player)
		nox_xxx_netFxShield_0_4D9200(C.int(AsPlayerP(pi).PlayerInd), C.int(uintptr(p1)))
		nox_xxx_netUnmarkMinimapObj_417300(int(AsPlayerP(pi).PlayerInd), (*nox_object_t)(p1), 1)
	}
	C.nox_xxx_soloMonsterKillReward_4EE500_obj_health(C.int(uintptr(p1)))
	C.nox_xxx_sMakeScorch_537AF0((*C.float)(unsafe.Pointer(&obj1.PosVec)), 1)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_mobActionDead2_544EC0
func nox_xxx_mobActionDead2_544EC0(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if nox_xxx_unitIsZombie_534A40(a1) != 0 {
		v2 := uint32(asMonsterUpdate(v1).StatusFlags)
		if v2&0x80000 != 0 {
			C.nox_xxx_netSparkExplosionFx_5231B0((*C.float)(unsafe.Pointer(&obj1.PosVec)), 100)
			nox_xxx_zombieBurnDelete_544CE0((*C.uint32_t)(p1))
		} else if gameFrame()-asMonsterUpdate(v1).Field137 > asMonsterUpdate(v1).Field123 && v2&0x100000 == 0 {
			if asMonsterUpdate(v1).CurrentEnemy != nil {
				nox_xxx_mobRaiseZombie_534AB0(a1)
			}
		}
	} else {
		nox_xxx_unitRemoveFromUpdatable_4DA920((*nox_object_t)(p1))
		obj1.Update = nil
		sub_544F70(a1)
		if byte(asMonsterUpdate(v1).MonsterDef.StatusFlags92)&1 != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		}
	}
}
