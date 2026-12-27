package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_2.h"
int nox_objectCollideDefault(int a1, int a2, float* a3);
void sub_57C790(float4* a1, float2* a2, float2* a3, float a4);
extern uint64_t qword_581450_10256;

static int callObjDamage263(void* fn, int a1, int a2, int a3, int a4, int a5) {
	return ((int (*)(int, int, int, int, int))fn)(a1, a2, a3, a4, a5);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of fire, electricity, and poison protection, unit freeze, default object collision,
// projectile, spark, sulphur shot, death ball fragment, wall-reflect spark, trapdoor, and teleport
// wake collisions, gold initialization, field guide damage bonus, spell phoneme audio broadcast,
// distance threshold check, and point-on-line projection, ported to Go.

func checkModifProtect263(p1, targetFn unsafe.Pointer, cap1 float64, cap1Inclusive bool, buff C.char, tableKey string, cap2 float64) C.double {
	if p1 == nil {
		return 0.0
	}
	v1 := 0.0
	v12 := float32(0.0)
	obj := AsObjectP(p1)
	add := func(item *server.Object) {
		if item.ObjClass&0x13001000 == 0 {
			return
		}
		for _, mod := range (*server.ModifierInitData)(item.InitData).Modifiers {
			if mod != nil && mod.Engage112 == targetFn {
				v1 += float64(mod.EngageFloat120)
			}
		}
	}
	for it := obj.InvFirstItem; it != nil; it = it.InvNextItem {
		if it.ObjFlags&0x100 != 0 {
			add(it)
		}
	}
	add(obj)
	v12 = float32(v1)
	if (cap1Inclusive && v1 >= cap1) || (!cap1Inclusive && v1 > cap1) {
		v12 = float32(cap1)
	}
	var result float64
	if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), buff) != 0 {
		v11 := uint8(nox_xxx_buffGetPower_4FF570((*nox_object_t)(p1), C.int(buff)))
		result = float64(nox_xxx_gamedataGetFloatTable_419D70(internCStr(tableKey), int(uint32(v11)-1))) + float64(v12)
	} else {
		result = float64(v12)
	}
	if result > cap2 {
		result = cap2
	}
	return C.double(result)
}

//export nox_xxx_checkFireProtect_4DFE40
func nox_xxx_checkFireProtect_4DFE40(a1 *C.uint32_t) C.double {
	return checkModifProtect263(unsafe.Pointer(a1), unsafe.Pointer(C.sub_4DFD10), 0.5, false, 17, "FireSpellProtection", 0.60000002)
}

//export nox_xxx_checkElectrProtect_4DFF40
func nox_xxx_checkElectrProtect_4DFF40(a1 *C.uint32_t) C.double {
	return checkModifProtect263(unsafe.Pointer(a1), unsafe.Pointer(C.nox_xxx_buff_4DFD80), 0.5, true, 20, "ElectricitySpellProtection", 0.60000002)
}

//export nox_xxx_getPoisonDmg_4E0040
func nox_xxx_getPoisonDmg_4E0040(a1 *C.uint32_t) C.double {
	return checkModifProtect263(unsafe.Pointer(a1), unsafe.Pointer(C.nox_xxx_checkPoisonProtectEnch_4DFDE0), 0.69999999, false, 18, "PoisonSpellProtection", 0.89999998)
}

//export nox_xxx_unitFreeze_4E79C0
func nox_xxx_unitFreeze_4E79C0(obj *nox_object_t, a2 C.int) C.char {
	p1 := unsafe.Pointer(obj)
	v2 := uint32(AsObjectP(p1).ObjFlags)
	if v2&2 == 0 {
		v2 = (v2 &^ 0xFF) | uint32(uint8(v2)|2)
		AsObjectP(p1).ObjFlags = object.Flags(v2)
		if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
			if memmap.Uint32(0x5D4594, 1567712) == 0 {
				*memmap.PtrUint32(0x5D4594, 1567712) = uint32(a2)
			}
			nox_xxx_netReportPlrStatus_4D8270(C.int(uintptr(p1)))
			nox_xxx_playerSetState_4FA020(obj, 13)
			nox_xxx_unitRaise_4E46F0(obj, 0.0)
			sub_50B510()
			for i := unsafe.Pointer(AsObjectP(p1).Field129); i != nil; i = unsafe.Pointer(AsObjectP(i).Field128) {
				if uint8(AsObjectP(i).ObjClass)&2 != 0 && uint8(asMonsterUpdate(AsObjectP(i).UpdateData).StatusFlags)&0x80 != 0 {
					nox_xxx_unitFreeze_4E79C0((*nox_object_t)(i), a2)
				}
			}
		}
		v2 = (v2 &^ 0xFF) | uint32(uint8(AsObjectP(p1).ObjClass))
		if uint8(v2)&2 != 0 {
			v2 = uint32(AsObjectP(p1).ObjFlags)
			if v2&0x8000 == 0 {
				res := nox_xxx_monsterPushAction_50A260_impl(obj, 0, internCStr("GAME3_3.c"), 1256)
				v2 = (v2 &^ 0xFF) | uint32(uint8(uintptr(res)))
			}
		}
	}
	return C.char(int8(uint8(v2)))
}

//export nox_objectCollideDefault
func nox_objectCollideDefault(a1, a2 C.int, a3 *C.float) C.int {
	return 0
}

//export nox_xxx_collideProjectileGeneric_4E87B0
func nox_xxx_collideProjectileGeneric_4E87B0(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := AsObjectP(p1).CollideData
	if memmap.Uint32(0x5D4594, 1567948) == 0 {
		*memmap.PtrUint32(0x5D4594, 1567948) = objectTypeIndByIDC(internCStr("ThrowingStone"))
		*memmap.PtrUint32(0x5D4594, 1567952) = objectTypeIndByIDC(internCStr("ImpShot"))
	}
	v3 := uint32(AsObjectP(p1).TypeInd)
	var v5 int32
	if v3 == memmap.Uint32(0x5D4594, 1567948) {
		v8 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("UrchinStoneDamage")))
		v5 = int32(nox_float2int(v8))
	} else if v3 == memmap.Uint32(0x5D4594, 1567952) {
		v8 := C.float(nox_xxx_gamedataGetFloat_419D40(internCStr("ImpShotDamage")))
		v5 = int32(nox_float2int(v8))
	} else {
		v5 = int32(*(*uint32)(v2))
	}
	if a2 != 0 {
		p2 := intPtr(a2)
		v6 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		if uint8(C.callObjDamage263(AsObjectP(p2).Damage, a2, v6, a1, C.int(v5), 11)) == 0 {
			return
		}
	} else {
		v7 := (*C.int2)(intPtr(C.int(sub_537760())))
		if v7 != nil {
			nox_xxx_damageToMap_534BC0(int(v7.field_0), int(v7.field_4), int(v5), 11, (*nox_object_t)(p1))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			return
		}
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_collideProjectileSpark_4E8880
func nox_xxx_collideProjectileSpark_4E8880(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v2 := obj1.CollideData
	if a2 != 0 {
		p2 := intPtr(a2)
		v9 := C.int(int32(*(*uint32)(v2)))
		v3 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		if uint8(C.callObjDamage263(AsObjectP(p2).Damage, a2, v3, a1, v9, 11)) != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		}
	} else {
		v8 := int(int32(*(*uint32)(v2)))
		v6 := C.float(float64(obj1.NewPos.Y) * 0.043478262)
		v7 := int(nox_float2int(v6))
		v5 := C.float(float64(obj1.NewPos.X) * 0.043478262)
		v4 := int(nox_float2int(v5))
		nox_xxx_damageToMap_534BC0(v4, v7, v8, 11, (*nox_object_t)(p1))
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_collideSulphurShot2_4E9D80
func nox_xxx_collideSulphurShot2_4E9D80(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v3 := obj1.CollideData
	if a2 != 0 {
		p2 := intPtr(a2)
		if nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(p1), (*nox_object_t)(p2)) == 0 {
			v5 := int32(*(*uint32)(v3))
			if nox_common_gameFlags_check_40A5C0(4096) && AsObjectP(p1).Collide == unsafe.Pointer(C.nox_xxx_collideSulphurShot_4E9E50) {
				v5 = 3 * v5
			}
			v6 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
			if C.callObjDamage263(AsObjectP(p2).Damage, a2, v6, a1, C.int(v5), 11) != 0 {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			}
		}
	} else if a3 != nil {
		nox_xxx_collideReflect_57B810(a3, C.int(uintptr(unsafe.Pointer(&obj1.VelVec))))
		v10 := int(int32(*(*uint32)(v3)))
		v8 := C.float(float64(obj1.NewPos.Y) * 0.043478262)
		v9 := int(nox_float2int(v8))
		v7 := C.float(float64(obj1.NewPos.X) * 0.043478262)
		v4 := int(nox_float2int(v7))
		nox_xxx_damageToMap_534BC0(v4, v9, v10, 11, (*nox_object_t)(p1))
	}
}

//export nox_xxx_collideDeathBallFragment_4E9FE0
func nox_xxx_collideDeathBallFragment_4E9FE0(a1, a2 C.int, a3 *C.float) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	if a2 != 0 {
		p2 := intPtr(a2)
		v4 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		C.callObjDamage263(AsObjectP(p2).Damage, a2, v4, a1, 20, 2)
	} else if a3 != nil {
		nox_xxx_collideReflect_57B810(a3, C.int(uintptr(unsafe.Pointer(&obj1.VelVec))))
		nox_xxx_aud_501960(37, (*nox_object_t)(p1), 0, 0)
		v6 := C.float(float64(obj1.NewPos.Y) * 0.043478262)
		v7 := int(nox_float2int(v6))
		v5 := C.float(float64(obj1.NewPos.X) * 0.043478262)
		v3 := int(nox_float2int(v5))
		nox_xxx_damageToMap_534BC0(v3, v7, 20, 2, (*nox_object_t)(p1))
		return
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_collideWallReflectSpark_4EA200
func nox_xxx_collideWallReflectSpark_4EA200(a1, a2 C.int, a3 *C.float2) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v3 := obj1.CollideData
	if a2 != 0 {
		p2 := intPtr(a2)
		v14 := C.int(int32(*(*uint32)(v3)))
		v9 := C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(p1)))))
		if C.callObjDamage263(AsObjectP(p2).Damage, a2, v9, a1, v14, 11) != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		}
	} else if a3 != nil {
		v5 := float64(obj1.VelVec.X)
		f0 := float64(a3.field_0)
		f4 := float64(a3.field_4)
		v84 := obj1.VelVec.Y
		if f0*f4 <= 0.0 {
			obj1.VelVec.X = v84
		} else {
			obj1.VelVec.X = -v84
			v5 = -v5
		}
		obj1.VelVec.Y = float32(v5)
		v13 := int(int32(*(*uint32)(v3)))
		v11 := C.float(float64(obj1.NewPos.Y) * 0.043478262)
		v12 := int(nox_float2int(v11))
		v10 := C.float(float64(obj1.NewPos.X) * 0.043478262)
		v8 := int(nox_float2int(v10))
		nox_xxx_damageToMap_534BC0(v8, v12, v13, 11, (*nox_object_t)(p1))
	}
}

//export nox_xxx_collideSpark_4EA300
func nox_xxx_collideSpark_4EA300(a1, a2 C.int, a3 *C.float) {
	type sparkUpdate263 struct {
		_    [12]byte
		Kind uint32
	}
	p1 := intPtr(a1)
	ud1 := (*sparkUpdate263)(AsObjectP(p1).UpdateData)
	if ud1.Kind != 4 {
		if ud1.Kind == 5 {
			if a2 != 0 {
				p2 := intPtr(a2)
				nox_xxx_aud_501960(351, (*nox_object_t)(p1), 0, 0)
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
				v3 := uint8(AsObjectP(p2).ObjClass)
				AsObjectP(p2).Field541 = AsObjectP(p2).Field541 + 1
				AsObjectP(p2).Field542 = 1000
				if v3&4 != 0 {
					nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), internCStr("objcoll.c:WebbingSlow"), 0)
				}
			}
		} else {
			nox_xxx_collideSulphurShot2_4E9D80(a1, a2, a3)
		}
	}
}

func trapDoorApply263(door, unit *server.Object, dest *holeDestination) {
	if nox_xxx_map_57B850((*C.float2)(unsafe.Pointer(&door.PosVec)), (*C.float)(unsafe.Pointer(&door.Shape)), (*C.float2)(unsafe.Pointer(&unit.PosVec))) != 0 {
		unit.ObjFlags |= 0x60000
		setTeleportPoint(unit, int32(dest.X), int32(dest.Y))
		unit.Pos39 = door.PosVec
	}
}

func setTeleportPoint(unit *server.Object, x, y int32) *types.Pointf {
	pos := (*types.Pointf)(unsafe.Pointer(&unit.Field41))
	pos.X, pos.Y = float32(x), float32(y)
	return pos
}

//export nox_xxx_collideTrapDoor_4EAB60
func nox_xxx_collideTrapDoor_4EAB60(a1, a2 C.int) {
	p1 := intPtr(a1)
	door := AsObjectP(p1)
	v2 := (*holeDestination)(door.CollideData)
	if a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	unit := AsObjectP(p2)
	v3 := unit.ObjClass
	if v3&0x80 != 0 {
		return
	}
	if door.ObjFlags&0x1000000 != 0 {
		v4 := unit.Shape.Kind
		if v4 == 3 {
			if door.Shape.Box.W < unit.Shape.Box.W ||
				door.Shape.Box.H < unit.Shape.Box.H {
				return
			}
			trapDoorApply263(door, unit, v2)
			return
		}
		if v4 != 2 {
			trapDoorApply263(door, unit, v2)
			return
		}
		r2 := unit.Shape.Circle.R
		v5 := float64(r2) + float64(r2)
		if v5 <= float64(door.Shape.Box.W) && v5 <= float64(door.Shape.Box.H) {
			trapDoorApply263(door, unit, v2)
		}
	} else if v2.Field24 == 0 && (v3&4 == 0 || nox_common_playerIsAbilityActive_4FC250((*nox_object_t)(p2), 4) == 0) {
		if d := v2.Field20; d != 0 {
			v2.Field16 = gameFrame() + uint32(d)
		}
		nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(v2), p2, p1, 20)
		v2.Field24 = 1
	}
}

//export sub_4EACA0
func sub_4EACA0(a1, a2 C.int) {
	p1 := intPtr(a1)
	v3 := (*C.int2)(AsObjectP(p1).CollideData)
	if a2 != 0 {
		p2 := intPtr(a2)
		if int8(byte(AsObjectP(p2).ObjClass)) >= 0 {
			nox_xxx_netSendPointFx_522FF0(C.char(138-256), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
			nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
			point := setTeleportPoint(AsObjectP(p2), int32(v3.field_0), int32(v3.field_4))
			nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p2), (*C.float)(unsafe.Pointer(point)))
			nox_xxx_netSendPointFx_522FF0(C.char(137-256), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
			nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
		}
	}
}

//export nox_xxx_collideTeleportWake_4EAE30
func nox_xxx_collideTeleportWake_4EAE30(a1, a2 C.int) {
	p1 := intPtr(a1)
	v2 := (*C.float)(AsObjectP(p1).CollideData)
	if a2 != 0 {
		p2 := intPtr(a2)
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 14) == 0 {
			v3 := AsObjectP(p1).ObjOwner
			if !nox_common_gameFlags_check_40A5C0(4096) || v3 == nil || uint8(v3.ObjClass)&4 != 0 {
				if uint32(AsObjectP(p2).ObjClass)&0x3001016 != 0 {
					if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 0) == 0 {
						nox_xxx_netSendPointFx_522FF0(C.char(138-256), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
					}
					nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
					nox_xxx_teleportToMB_4E7190((*C.uint8_t)(p2), v2)
					if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p2), 0) == 0 {
						nox_xxx_netSendPointFx_522FF0(C.char(137-256), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
					}
					nox_xxx_aud_501960(147, (*nox_object_t)(p2), 0, 0)
				}
			}
		}
	}
}

//export nox_xxx_unitInitGold_4F04B0
func nox_xxx_unitInitGold_4F04B0(a1 C.int) C.int {
	result := a1
	p1 := intPtr(a1)
	v2 := AsObjectP(p1).InitData
	if *(*uint32)(v2) == 0 {
		v4 := int32(0)
		v8 := float32(0.0)
		for v3 := nox_common_playerInfoGetFirst_416EA0(); v3 != nil; v3 = nox_common_playerInfoGetNext_416EE0(v3) {
			if v5 := AsPlayerP(unsafe.Pointer(v3)).PlayerUnit; v5 != nil {
				v8 = float32(float64(v8) + float64(v5.Experience))
			}
			v4++
		}
		v9 := float64(float32(float64(v8) / float64(v4)))
		d256 := math.Float64frombits(uint64(qword_581450_10256))
		d264 := *memmap.PtrFloat64(0x581450, 10264)
		d248 := *memmap.PtrFloat64(0x581450, 10248)
		v6 := int32(nox_common_randomInt_415FA0(int(int32(int64(v9*d256))), int(int32(int64(v9*d264))))) - int32(int64(v9*d248))
		result = C.int(nox_common_randomInt_415FA0(15, 30))
		*(*uint32)(v2) = uint32(int32(result) + v6)
	}
	return result
}

//export sub_4FB050
func sub_4FB050(a1, a2 C.int, a3 *C.int) C.int {
	result := sub_4FB000(a1, a2)
	if result != 0 {
		v4 := C.float(float64(nox_xxx_gamedataGetFloat_419D40(internCStr("FieldGuideDamageBonus")))*float64(*a3) + 0.5)
		result = C.int(nox_float2int(v4))
		*a3 = result
	}
	return result
}

//export sub_4FC960
func sub_4FC960(a1 C.int, a2 C.char) C.int {
	p1 := intPtr(a1)
	res := nox_xxx_getFirstPlayerUnit_4DA7C0()
	for i := res; res != nil; i = res {
		pi := unsafe.Pointer(i)
		if pi != p1 {
			v5 := int32(AsObjectP(pi).NetCode)
			v4 := int32(nox_xxx_spellGetPhoneme_4FE1C0(C.int(int32(AsObjectP(p1).NetCode)), a2))
			nox_xxx_aud_501960(v4, (*nox_object_t)(p1), 2, v5)
		}
		res = nox_xxx_getNextPlayerUnit_4DA7F0(i)
	}
	return C.int(uintptr(unsafe.Pointer(res)))
}

//export sub_4FEA70
func sub_4FEA70(a1 C.int, a2 *C.float2) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)

	v2 := float64(float32(a2.field_0)) - float64(obj1.PosVec.X)
	if v2 < 0.0 {
		v2 = -v2
	}
	v5 := float32(v2)
	v3 := float64(float32(a2.field_4)) - float64(obj1.PosVec.Y)
	if v3 < 0.0 {
		v3 = -v3
	}
	return bool2Cint(v5 >= 5.0 || v3 >= 5.0)
}

//export sub_57C790
func sub_57C790(a1 *C.float4, a2, a3 *C.float2, a4 C.float) {

	f0 := float32(a1.field_0)
	f4 := float32(a1.field_4)
	f8 := float32(a1.field_8)
	fC := float32(a1.field_C)
	p20 := float32(a2.field_0)
	p24 := float32(a2.field_4)

	v8 := float32(float64(f8) - float64(f0))
	v4 := float64(fC) - float64(f4)
	v9 := float32(v4)
	v5 := v4*(float64(p24)-float64(f4)) + float64(v8)*(float64(p20)-float64(f0))
	v6 := float64(a4) * float64(a4)
	v10 := float32(v5 * float64(v8) / v6)
	out0 := float32(float64(v10) + float64(f0))
	out4 := float32(v5*float64(v9)/v6 + float64(f4))

	var v12, v13 float32
	if f0 >= f8 {
		v12 = f0
		v13 = f8
	} else {
		v13 = f0
		v12 = f8
	}
	var v7 float64
	var v11 float32
	if f4 >= fC {
		v7 = float64(fC)
		v11 = f4
	} else {
		v7 = float64(f4)
		v11 = fC
	}
	if out0 >= v13 {
		if out0 > v12 {
			out0 = v12
		}
	} else {
		out0 = v13
	}
	if v7 <= float64(out4) {
		if out4 > v11 {
			out4 = v11
		}
	} else {
		out4 = float32(v7)
	}
	a3.field_0 = C.float(out0)
	a3.field_4 = C.float(out4)
}

//export nox_xxx_mathPointOnTheLine_57C8A0
func nox_xxx_mathPointOnTheLine_57C8A0(a1 *C.float4, a2, a3 *C.float2) C.int {

	f0 := float32(a1.field_0)
	f4 := float32(a1.field_4)
	f8 := float32(a1.field_8)
	fC := float32(a1.field_C)
	p20 := float32(a2.field_0)
	p24 := float32(a2.field_4)

	v5 := float64(f8) - float64(f0)
	v6 := float64(fC) - float64(f4)
	v12 := float32(v6)
	v10 := float32(v6*float64(v12) + v5*v5)
	v7 := (float64(p24)-float64(f4))*float64(v12) + (float64(p20)-float64(f0))*v5
	v14 := float32(v7)
	v13 := float32(float64(v14) * float64(v12) / float64(v10))
	out0 := float32(v5*v7/float64(v10) + float64(f0))
	v15 := float32(float64(v13) + float64(f4))
	a3.field_0 = C.float(out0)
	a3.field_4 = C.float(v15)

	var v8 float64
	var v16 float32
	if f0 >= f8 {
		v8 = float64(f8)
		v16 = f0
	} else {
		v8 = float64(f0)
		v16 = f8
	}
	var v11, v17 float32
	if f4 >= fC {
		v11 = f4
		v17 = fC
	} else {
		v17 = f4
		v11 = fC
	}
	return bool2Cint(v8 <= float64(out0) && out0 <= v16 && v15 >= v17 && v15 <= v11)
}
