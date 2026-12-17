package legacy

/*
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"

extern void* nox_alloc_hit_2491548;
extern uint32_t dword_5d4594_2491544;
extern uint32_t dword_5d4594_2491552;
*/
import "C"
import (
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

func u32Ptr(v uint32) unsafe.Pointer {
	return unsafe.Pointer(uintptr(v))
}

//export nox_xxx_mobActionConfuse_545140
func nox_xxx_mobActionConfuse_545140(a1 C.int) C.char {
	if nox_common_randomInt_415FA0(0, 100) >= 15 {
		return nox_xxx_mobActionRandomWalk_545020(a1)
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	if nox_xxx_monsterCanMelee_534220(a1) != 0 {
		if nox_xxx_monsterCanShoot_534280(a1) == 0 || nox_common_randomInt_415FA0(0, 100) < 50 {
			v1 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 16, internCStr("GAME5.c"), 78)
			return C.char(int8(uintptr(v1)))
		}
	} else {
		v1 := nox_xxx_monsterCanShoot_534280(a1)
		if v1 == 0 {
			return 0
		}
	}
	v1 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 17, internCStr("GAME5.c"), 87)
	if v1 != nil {
		dir := int(int16(obj1.Direction1))
		stF32(v1, 4, float32(float64(memmap.Float32(0x587000, uintptr(194136+8*dir)))*10.0+float64(obj1.PosVec.X)))
		v2 := float64(memmap.Float32(0x587000, uintptr(194140+8*dir)))*10.0 + float64(obj1.PosVec.Y)
		stU32(v1, 12, 0)
		stF32(v1, 8, float32(v2))
	}
	return C.char(int8(uintptr(v1)))
}

//export nox_xxx_mobActionRetreat_545440
func nox_xxx_mobActionRetreat_545440(a1 C.int) C.char {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	var v2 uintptr
	if sub_545580(a1) != 0 {
		if ldU32(v1, 1196) != 0 {
			if nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29) != 0 || func() bool { v2 = uintptr(uint32(nox_xxx_mobCastRelated_541050(a1))); return v2 == 0 }() {
				v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 41, internCStr("GAME5.c"), 195)
				if v3 != nil {
					fps := int(gameFPS())
					stU32(v3, 4, gameFrame()+uint32(nox_common_randomInt_415FA0(4*fps, 6*fps)))
				}
				p2 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 24, internCStr("GAME5.c"), 199)
				v2 = uintptr(p2)
				if p2 != nil {
					v4 := ldPtr(v1, 1196)
					stU32(p2, 4, ldU32(v4, 56))
					v5 := ldU32(v4, 60)
					stU32(p2, 12, 0)
					stU32(p2, 8, v5)
				}
			}
		} else {
			v2 = uintptr(uint32(nox_xxx_monsterCanResumeAttack_545520(a1)))
			if v2 == 0 {
				v2 = uintptr(unsafe.Pointer(nox_xxx_mobRetreatCheckEdibles_5455E0(a1)))
			}
		}
	} else {
		v2 = uintptr(uint8(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))))
	}
	return C.char(int8(v2))
}

//export sub_545580
func sub_545580(a1 C.int) C.int {
	if nox_xxx_monsterCanResumeAttack_545520(a1) == 0 || nox_xxx_monsterCanCast2_5455B0(a1) != 0 {
		return 1
	}
	return 0
}

//export nox_xxx_mobRetreatCheckEdibles_5455E0
func nox_xxx_mobRetreatCheckEdibles_5455E0(a1 C.int) *C.int {
	p1 := intPtr(a1)
	var v6 float32 = 250.0
	if nox_common_gameFlags_check_40A5C0(4096) {
		v6 = 640.0
	}
	v1 := intPtr(nox_xxx_mobSearchEdible_544A00((*nox_object_t)(p1), C.float(v6)))
	if v1 != nil {
		nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 64, internCStr("GAME5.c"), 246)
		nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 56, internCStr("GAME5.c"), 247)
		v2 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 48, internCStr("GAME5.c"), 248)
		if v2 != nil {
			stU32(v2, 4, ldU32(v1, 56))
			stU32(v2, 8, ldU32(v1, 60))
			stU32(v2, 12, uint32(uintptr(v1)))
		}
		v3 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 11, internCStr("GAME5.c"), 254)
		if v3 != nil {
			stU32(v3, 4, uint32(uintptr(v1)))
		}
		res := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 7, internCStr("GAME5.c"), 258)
		if res != nil {
			stU32(res, 4, ldU32(v1, 56))
			v5 := ldU32(v1, 60)
			stU32(res, 12, uint32(uintptr(v1)))
			stU32(res, 8, v5)
		}
		return (*C.int)(res)
	}
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 64, internCStr("GAME5.c"), 266)
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 56, internCStr("GAME5.c"), 267)
	nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 58, internCStr("GAME5.c"), 268)
	res := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 10, internCStr("GAME5.c"), 269)
	if res != nil {
		stU32(res, 4, 0)
		stU8(res, 12, 0x80)
	}
	return (*C.int)(res)
}

//export sub_5456D0
func sub_5456D0(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if ldU32(p1, 508) != 0 && sub_545580(a1) != 0 {
		v2 := unsafe.Pointer(obj1.ObjOwner)
		v3 := float64(obj1.PosVec.X - AsObjectP(v2).PosVec.X)
		v4 := float64(obj1.PosVec.Y - AsObjectP(v2).PosVec.Y)
		r := float64(ldF32(v1, 1316)) + 30.0
		if r*r < v4*v4+v3*v3 {
			v5 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 49, internCStr("GAME5.c"), 294)
			if v5 != nil {
				stU32(v5, 4, ldU32(v1, 1316))
				stU32(v5, 12, ldU32(p1, 508))
			}
			v6 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 7, internCStr("GAME5.c"), 299)
			if v6 != nil {
				v7 := unsafe.Pointer(obj1.ObjOwner)
				stU32(v6, 4, ldU32(v7, 56))
				stU32(v6, 8, ldU32(v7, 60))
				stU32(v6, 12, ldU32(p1, 508))
			}
		}
	} else {
		nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))
	}
}

//export nox_xxx_mobActionEscort_546430
func nox_xxx_mobActionEscort_546430(a1 *C.int) C.char {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	a1i := C.int(uintptr(p1))
	v1 := obj1.UpdateData
	mud := (*server.MonsterUpdateData)(v1)
	v2 := unsafe.Pointer(&mud.AIStack[mud.AIStackInd])
	if ldU32(v2, 12) == 0 {
		v3 := uint32(nox_xxx_monsterGetObjEscortName_546600(a1i))
		stU32(v2, 12, v3)
		if v3 == 0 {
			return C.char(int8(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))))
		}
		p3 := u32Ptr(v3)
		stU32(v2, 4, ldU32(p3, 56))
		stU32(v2, 8, ldU32(p3, 60))
	}
	if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
		if ldU32(v1, 1196) != 0 {
			v4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 15, internCStr("GAME5.c"), 680)
			if v4 != nil {
				v5 := ldPtr(v1, 1196)
				stU32(v4, 4, ldU32(v5, 56))
				stU32(v4, 8, ldU32(v5, 60))
				stU32(v4, 12, gameFrame())
			}
			return C.char(int8(uintptr(v4)))
		}
		if v4 := nox_xxx_monsterLookAtDamager_5466B0(a1i); v4 != 0 {
			return C.char(v4)
		}
	} else if sub_5343C0(a1i) != 0 {
		if v4 := sub_545E60((*nox_object_t)(p1)); v4 != 0 {
			return C.char(v4)
		}
		if v4 := nox_xxx_monsterLookAtDamager_5466B0(a1i); v4 != 0 {
			return C.char(v4)
		}
	}
	v6 := ldPtr(v2, 12)
	v7 := float64(obj1.PosVec.X - ldF32(v6, 56))
	v8 := float64(obj1.PosVec.Y - ldF32(v6, 60))
	r := float64(ldF32(v1, 1316)) + 30.0
	var v4 uintptr
	if r*r >= v8*v8+v7*v7 {
		if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) == 0 || func() bool { v4 = uintptr(uint32(sub_5466F0((*nox_object_t)(p1)))); return v4 == 0 }() {
			v4 = uintptr(uint32(nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(p1), 29)))
			if v4 == 0 {
				v4 = uintptr(uint8(nox_xxx_mobHealSomeone_5411A0((*nox_object_t)(p1))))
			}
		}
	} else {
		if sub_5343C0(a1i) != 0 || nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
			nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 44, internCStr("GAME5.c"), 715)
		}
		if nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(p1)) != 0 {
			nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 56, internCStr("GAME5.c"), 718)
		}
		v9 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 49, internCStr("GAME5.c"), 720)
		if v9 != nil {
			stU32(v9, 4, ldU32(v1, 1316))
			stU32(v9, 12, ldU32(v2, 12))
		}
		p4 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 7, internCStr("GAME5.c"), 725)
		v4 = uintptr(p4)
		if p4 != nil {
			v10 := ldPtr(v2, 12)
			stU32(p4, 4, ldU32(v10, 56))
			stU32(p4, 8, ldU32(v10, 60))
			stU32(p4, 12, ldU32(v2, 12))
		}
	}
	return C.char(int8(v4))
}

//export sub_5466F0
func sub_5466F0(a1p *nox_object_t) C.int {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	a1i := C.int(uintptr(p1))
	v1 := obj1.UpdateData
	if ldU32(v1, 388) == 0 || gameFrame()-ldU32(v1, 404) >= 3*gameFPS() {
		return 0
	}
	v2 := unsafe.Pointer(&(*server.MonsterUpdateData)(v1).Field99X)
	if sub_534020(a1i) != 0 || nox_xxx_tileNFromPoint_411160((*C.float2)(v2)) != 6 {
		if sub_50B810(a1p, (*C.float2)(v2)) != 0 {
			var v9 C.float4
			v9.field_0 = C.float(obj1.PosVec.X)
			v9.field_4 = C.float(obj1.PosVec.Y)
			v9.field_8 = C.float(ldF32(v2, 0))
			v9.field_C = C.float(ldF32(v1, 400))
			if nox_xxx_mapTraceRay_535250(&v9, nil, nil, 9) != 0 {
				sub_545DA0(a1i)
			} else {
				nox_xxx_monsterPushAction_50A260_impl(a1p, 59, internCStr("GAME5.c"), 766)
				nox_xxx_monsterPushAction_50A260_impl(a1p, 56, internCStr("GAME5.c"), 767)
				nox_xxx_monsterPushAction_50A260_impl(a1p, 70, internCStr("GAME5.c"), 768)
				v6 := nox_xxx_monsterPushAction_50A260_impl(a1p, 69, internCStr("GAME5.c"), 769)
				if v6 != nil {
					stU32(v6, 4, ldU32(v2, 0))
					stU32(v6, 8, ldU32(v1, 400))
				}
				v7 := nox_xxx_monsterPushAction_50A260_impl(a1p, 7, internCStr("GAME5.c"), 774)
				if v7 != nil {
					stU32(v7, 4, ldU32(v2, 0))
					stU32(v7, 8, ldU32(v1, 400))
					stU32(v7, 12, 0)
				}
			}
		}
	}
	stU32(v1, 388, 0)
	return 1
}

//export nox_xxx_mobAction_5469B0
func nox_xxx_mobAction_5469B0(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	a1i := C.int(uintptr(p1))
	v1 := obj1.UpdateData
	if byte(obj1.ObjClass)&2 != 0 {
		if nox_xxx_monsterCanAttackAtWill_534390(a1p) == 0 && ldU32(v1, 1196) == 0 && float64(ldF32(v1, 524)) <= 300.0 {
			v2 := nox_xxx_mobActionGet_50A020(a1i)
			if (v2 == 0 || v2 == 4) && int32(gameFrame()) >= ldI32(v1, 528) {
				fps := int(gameFPS())
				stU32(v1, 528, gameFrame()+uint32(nox_common_randomInt_415FA0(20*fps, 60*fps)))
				v3 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(p1))
				if v3 != nil {
					nox_xxx_aud_501960(int32((*monsterSoundSet)(v3).idle_sound), a1p, 0, 0)
				}
			}
		}
	}
}

//export nox_xxx_monsterCheckDodgeables_547C50
func nox_xxx_monsterCheckDodgeables_547C50(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v3 := int(int16(obj1.Direction1))
	v4 := float64(memmap.Float32(0x587000, uintptr(194140+8*v3)))
	v12 := float64(memmap.Float32(0x587000, uintptr(194136+8*v3)))
	v11 := float64(float32(-v4))
	var v13 C.float4
	v13.field_0 = C.float(obj1.PosVec.X)
	v13.field_4 = C.float(obj1.PosVec.Y)
	for v2 := 0; ; {
		v6 := float64(nox_common_randomFloat_416030(2.0, 3.0)) * float64(obj1.Shape.Circle.R)
		v14 := float32(v6)
		if v6 > 15.0 {
			v14 = 15.0
		}
		v7 := float64(v14)
		if nox_common_randomInt_415FA0(0, 100) < 50 {
			v7 = -v7
		}
		v13.field_8 = C.float(v7*v11 + float64(obj1.PosVec.X))
		v13.field_C = C.float(v7*v12 + float64(obj1.PosVec.Y))
		if nox_xxx_mapTraceRay_535250(&v13, nil, nil, 1) != 0 {
			if nox_xxx_mapTraceObstacles_50B580((*nox_object_t)(p1), &v13) != 0 &&
				nox_xxx_tileNFromPoint_411160((*C.float2)(unsafe.Pointer(&v13.field_8))) != 6 {
				break
			}
		}
		v2++
		if v2 >= 5 {
			return 0
		}
	}
	nox_xxx_monsterPopAttackActions_5471B0(a1)
	v9 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 41, internCStr("GAME5.c"), 1217)
	if v9 != nil {
		stU32(v9, 4, gameFrame()+gameFPS())
	}
	v10 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 9, internCStr("GAME5.c"), 1221)
	if v10 != nil {
		stF32(v10, 4, float32(v13.field_8))
		stF32(v10, 8, float32(v13.field_C))
		stU32(v10, 12, 0)
	}
	return 1
}

//export sub_547DB0
func sub_547DB0(a1 C.int, a2 *C.float2) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	shape := ldU32(p1, 172)
	if shape == 1 {
		return 0
	}
	if shape != 2 {
		if shape == 3 {
			v5 := ldF32(p1, 192) + obj1.NewPos.X
			v6 := ldF32(p1, 196) + obj1.NewPos.Y
			p0 := float32(a2.field_0)
			p4 := float32(a2.field_4)
			if float64(v6-v5+p0-p4)*0.70709997 < 0.0 &&
				float64(ldF32(p1, 204)+obj1.NewPos.Y-(ldF32(p1, 200)+obj1.NewPos.X)+p0-p4)*0.70709997 > 0.0 {
				v7 := ldF32(p1, 208) + obj1.NewPos.X
				v8 := ldF32(p1, 212) + obj1.NewPos.Y
				if float64(v8+v7-p0-p4)*0.70709997 > 0.0 &&
					float64(v6+v5-p0-p4)*0.70709997 < 0.0 {
					return 1
				}
			}
		}
		return 0
	}
	v3 := float64(obj1.NewPos.X - float32(a2.field_0))
	v4 := float64(obj1.NewPos.Y - float32(a2.field_4))
	if v4*v4+v3*v3 > float64(obj1.Shape.Circle.R2) {
		return 0
	}
	return 1
}

//export nox_xxx_collSysAddCollision_548630
func nox_xxx_collSysAddCollision_548630(a1 C.int, a2 C.uint, a3 *C.float2) {
	p1 := intPtr(a1)
	u1 := uint32(a1)
	u2 := uint32(a2)
	v3 := int32(ldU32(p1, 36))
	if u2 > 6 {
		v3 += int32(ldU32(u32Ptr(u2), 36))
	}
	v4 := int(v3 % 256)
	for v5 := (*C.nox_collide_hit_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(2490520+4*v4)))); v5 != nil; v5 = v5.next_bucket {
		v6 := uint32(v5.obj1)
		if v6 == u1 && uint32(v5.obj2) == u2 {
			return
		}
		if v6 == u2 && uint32(v5.obj2) == u1 {
			return
		}
	}
	v7 := (*C.nox_collide_hit_t)(nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_hit_2491548)))
	if v7 != nil {
		v7.obj1 = C.uint32_t(u1)
		v7.obj2 = C.uint32_t(u2)
		v7.normal = *a3
		v7.bucket = C.uint32_t(v4)
		v7.next_bucket = (*C.nox_collide_hit_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(2490520+4*v4))))
		v8 := C.dword_5d4594_2491544
		*memmap.PtrUint32(0x5D4594, uintptr(2490520+4*v4)) = uint32(uintptr(unsafe.Pointer(v7)))
		v7.next = (*C.nox_collide_hit_t)(u32Ptr(uint32(v8)))
		C.dword_5d4594_2491544 = C.uint32_t(uintptr(unsafe.Pointer(v7)))
	}
}

//export nox_xxx_collide_548740
func nox_xxx_collide_548740() {
	for i := (*C.nox_collide_hit_t)(u32Ptr(uint32(C.dword_5d4594_2491544))); i != nil; i = i.next {
		u1 := uint32(i.obj1)
		p1 := u32Ptr(u1)
		v1 := uint32(i.obj2)
		if v1 > 6 || v1 == 0 {
			ccall.CallIntInt3(ldPtr(p1, 696), int(u1), int(v1), int(uintptr(unsafe.Pointer(&i.normal))))
			if i.obj2 != 0 {
				C.nox_xxx_collide_4FDF90(C.int(u1), C.int(i.obj2))
			}
		}
		v2 := uint32(i.obj2)
		if v2 == 6 {
			ccall.CallVoidUPtr5(ldPtr(p1, 716), uintptr(u1), 0, 0, 2, 12)
			nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
		} else if v2 != 0 {
			p2 := u32Ptr(v2)
			var v3 C.float2
			v3.field_0 = -i.normal.field_0
			v3.field_4 = -i.normal.field_4
			ccall.CallIntInt3(ldPtr(p2, 696), int(v2), int(u1), int(uintptr(unsafe.Pointer(&v3))))
			C.nox_xxx_collide_4FDF90(C.int(v2), C.int(u1))
			if ldU8(p1, 16)&8 != 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
			} else if ldU8(p2, 16)&8 != 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
			}
		}
	}
}

//export sub_548B60
func sub_548B60() {
	v0 := u32Ptr(uint32(C.dword_5d4594_2491552))
	for v0 != nil {
		f32 := ldF32(v0, 32)
		v9 := float32(float64(f32+f32) + 0.5)
		v1 := int32(nox_float2int(C.float(v9)))
		v2 := v1
		if v1 < 0 {
			v2 = -v1
		}
		if v2 > 4 {
			v2 = int32(uint32(v2)&0xFFFF0000 | 4)
		}
		if float64(f32) >= -0.0099999998 {
			if float64(f32) > 0.0099999998 && ldU32(v0, 12) != (ldU32(v0, 4)+12)%32 {
				v5 := ldI16(v0, 40) + int16(v2)
				stU16(v0, 40, uint16(v5))
				if v5 >= 256 {
					stU16(v0, 40, uint16(v5-256))
				}
			}
		} else {
			d := ldI32(v0, 4) - 12
			if d < 0 {
				d += 32
			}
			if ldI32(v0, 12) != d {
				v3 := ldI16(v0, 40) - int16(v2)
				stU16(v0, 40, uint16(v3))
				if v3 < 0 {
					stU16(v0, 40, uint16(v3+256))
				}
			}
		}
		v6 := 32 * int32(ldI16(v0, 40)) / 256
		stU32(v0, 12, uint32(v6))
		if v6 < 0 {
			for {
				v7 := ldI32(v0, 12) + 32
				stU32(v0, 12, uint32(v7))
				if v7 >= 0 {
					break
				}
			}
		}
		if ldU32(v0, 12) >= 32 {
			for {
				v8 := ldI32(v0, 12) - 32
				stU32(v0, 12, uint32(v8))
				if v8 < 32 {
					break
				}
			}
		}
		stU32(v0, 28, 0)
		stU32(v0, 32, 0)
		v0 = ldPtr(v0, 36)
	}
	C.dword_5d4594_2491552 = 0
}

func loadMonsterDefFnTable(a2 *C.char, tabOff uintptr) (unsafe.Pointer, bool) {
	s2 := GoString(a2)
	if strings.EqualFold("NULL", s2) {
		return nil, true
	}
	v3 := memmap.Uint32(0x587000, tabOff)
	if v3 == 0 {
		return nil, false
	}
	for v4 := uintptr(0); ; v4++ {
		if s2 == GoStringP(u32Ptr(v3)) {
			return u32Ptr(memmap.Uint32(0x587000, tabOff+4+8*v4)), true
		}
		v3 = memmap.Uint32(0x587000, tabOff+8*(v4+1))
		if v3 == 0 {
			return nil, false
		}
	}
}

//export nox_xxx_monsterLoadStrikeFn_549040
func nox_xxx_monsterLoadStrikeFn_549040(a1 *C.nox_monsterDef_t, a2 *C.char) C.int {
	fn, ok := loadMonsterDefFnTable(a2, 287096)
	if !ok {
		return 0
	}
	a1.meleeStrikeFunc = fn
	return 1
}

//export nox_xxx_monsterLoadDieFn_5490E0
func nox_xxx_monsterLoadDieFn_5490E0(a1 *C.nox_monsterDef_t, a2 *C.char) C.int {
	fn, ok := loadMonsterDefFnTable(a2, 287280)
	if !ok {
		return 0
	}
	a1.dieFunc = fn
	return 1
}

//export nox_xxx_monsterLoadDeadFn_549180
func nox_xxx_monsterLoadDeadFn_549180(a1 *C.nox_monsterDef_t, a2 *C.char) C.int {
	fn, ok := loadMonsterDefFnTable(a2, 287192)
	if !ok {
		return 0
	}
	a1.deadFunc = fn
	return 1
}

//export sub_549270
func sub_549270(a1, a2 C.int) {
	if a2 == a1 {
		return
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v3 := obj2.UpdateData
	v7 := ldPtr(v3, 484)
	v4 := float64(obj1.PosVec.X - obj2.PosVec.X)
	v5 := float64(obj1.PosVec.Y - obj2.PosVec.Y)
	f5 := float32(v5)
	v13 := float32(math.Sqrt(v5*float64(f5)+v4*v4) + 0.0099999998)
	if v13-(obj1.Shape.Circle.R+obj2.Shape.Circle.R) <= ldF32(v7, 112) {
		dir := int(int16(obj2.Direction1))
		vx := float64(memmap.Float32(0x587000, uintptr(194136+8*dir)))
		vy := float64(memmap.Float32(0x587000, uintptr(194140+8*dir)))
		if float64(f5)/float64(v13)*vy+v4/float64(v13)*vx > 0.40000001 {
			var v12 C.float4
			v12.field_0 = C.float(obj2.PosVec.X)
			v12.field_4 = C.float(obj2.PosVec.Y)
			v12.field_8 = C.float(obj1.PosVec.X)
			v12.field_C = C.float(obj1.PosVec.Y)
			if nox_xxx_mapTraceRay_535250(&v12, nil, nil, 5) != 0 {
				def := ldPtr(v3, 484)
				ccall.CallVoidUPtr5(ldPtr(p1, 716), uintptr(p1), uintptr(p2), uintptr(p2), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
				def = ldPtr(v3, 484)
				nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj2.PosVec)), (*nox_object_t)(p1), C.float(ldF32(def, 120)))
				*memmap.PtrUint32(0x5D4594, 2491556) = 1
			}
		}
	}
}

//export nox_xxx_strikeMonsterDefault_549380
func nox_xxx_strikeMonsterDefault_549380(a1 C.float) C.int {
	u1 := math.Float32bits(float32(a1))
	p1 := u32Ptr(u1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := intPtr(nox_xxx_monsterPickMeleeTarget_549440(C.int(u1), 0))
	target := AsObjectP(v3)
	if v3 != nil {
		var v8 C.float4
		v8.field_0 = C.float(obj1.PosVec.X)
		v8.field_4 = C.float(obj1.PosVec.Y)
		v8.field_8 = C.float(target.PosVec.X)
		v8.field_C = C.float(target.PosVec.Y)
		result := nox_xxx_mapTraceRay_535250(&v8, nil, nil, 5)
		if result == 0 {
			return 0
		}
		def := ldPtr(v2, 484)
		ccall.CallVoidUPtr5(ldPtr(v3, 716), uintptr(v3), uintptr(u1), uintptr(u1), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
		v9 := ldF32(ldPtr(v2, 484), 120)
		if float64(v9) > 0.0 {
			nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj1.PosVec)), (*nox_object_t)(v3), C.float(v9))
		}
	}
	return 1
}

//export nox_xxx_strikeScorpion_5495B0
func nox_xxx_strikeScorpion_5495B0(a1 C.float) C.int {
	u1 := math.Float32bits(float32(a1))
	p1 := u32Ptr(u1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := intPtr(nox_xxx_monsterPickMeleeTarget_549440(C.int(u1), 0))
	target := AsObjectP(v3)
	if v3 != nil {
		var v8 C.float4
		v8.field_0 = C.float(obj1.PosVec.X)
		v8.field_4 = C.float(obj1.PosVec.Y)
		v8.field_8 = C.float(target.PosVec.X)
		v8.field_C = C.float(target.PosVec.Y)
		result := nox_xxx_mapTraceRay_535250(&v8, nil, nil, 5)
		if result == 0 {
			return 0
		}
		def := ldPtr(v2, 484)
		ccall.CallVoidUPtr5(ldPtr(v3, 716), uintptr(v3), uintptr(u1), uintptr(u1), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
		v9 := ldF32(ldPtr(v2, 484), 120)
		if float64(v9) > 0.0 {
			nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj1.PosVec)), (*nox_object_t)(v3), C.float(v9))
		}
		if sub_549690(C.int(u1), C.int(uintptr(v3))) != 0 {
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(v3), internCStr("aifunc.c:PoisonedByScorpion"), 0)
		}
	}
	return 1
}

//export sub_549690
func sub_549690(a1, a2 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v2 := ldPtr(obj1.UpdateData, 484)
	if ldU32(v2, 136) != 0 {
		v3 := ldPtr(obj1.UpdateData, 484)
		if int32(nox_common_randomInt_415FA0(1, 100)) <= ldI32(v2, 136) {
			if C.nox_xxx_activatePoison_4EE7E0(a2, C.int(ldU32(v3, 140)), C.int(ldU32(v3, 144))) != 0 {
				return 1
			}
		}
	}
	return 0
}

//export nox_xxx_strikeVileZombie_549700
func nox_xxx_strikeVileZombie_549700(a1 C.float) C.int {
	u1 := math.Float32bits(float32(a1))
	p1 := u32Ptr(u1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := intPtr(nox_xxx_monsterPickMeleeTarget_549440(C.int(u1), 0))
	target := AsObjectP(v3)
	if v3 != nil {
		var v8 C.float4
		v8.field_0 = C.float(obj1.PosVec.X)
		v8.field_4 = C.float(obj1.PosVec.Y)
		v8.field_8 = C.float(target.PosVec.X)
		v8.field_C = C.float(target.PosVec.Y)
		result := nox_xxx_mapTraceRay_535250(&v8, nil, nil, 5)
		if result == 0 {
			return 0
		}
		def := ldPtr(v2, 484)
		ccall.CallVoidUPtr5(ldPtr(v3, 716), uintptr(v3), uintptr(u1), uintptr(u1), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
		v9 := ldF32(ldPtr(v2, 484), 120)
		if float64(v9) > 0.0 {
			nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj1.PosVec)), (*nox_object_t)(v3), C.float(v9))
		}
		if sub_549690(C.int(u1), C.int(uintptr(v3))) != 0 {
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(v3), internCStr("aifunc.c:PoisonedByZombie"), 0)
		}
	}
	return 1
}

//export nox_xxx_monsterAttackAreaDamage_549860
func nox_xxx_monsterAttackAreaDamage_549860(a1 C.int, a2 C.float) {
	u2 := math.Float32bits(float32(a2))
	if u2 == uint32(a1) {
		return
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := u32Ptr(u2)
	obj2 := AsObjectP(p2)
	v8 := obj2.UpdateData
	if nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&obj2.PosVec)), C.int(int16(obj2.Direction1)), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))&1 != 0 {
		if float64(nox_xxx_calcDistance_4E6C00((*nox_object_t)(p2), (*nox_object_t)(p1))) <= float64(ldF32(ldPtr(v8, 484), 112)) {
			var v7 C.float4
			v7.field_0 = C.float(obj2.PosVec.X)
			v7.field_4 = C.float(obj2.PosVec.Y)
			v7.field_8 = C.float(obj1.PosVec.X)
			v7.field_C = C.float(obj1.PosVec.Y)
			if nox_xxx_mapTraceRay_535250(&v7, nil, nil, 5) != 0 {
				def := ldPtr(v8, 484)
				ccall.CallVoidUPtr5(ldPtr(p1, 716), uintptr(p1), uintptr(p2), uintptr(p2), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
				if byte(obj1.ObjClass)&6 != 0 {
					*memmap.PtrUint32(0x5D4594, 2491576) = 1
				}
				v9 := ldF32(ldPtr(v8, 484), 120)
				if float64(v9) > 0.0 {
					nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj2.PosVec)), (*nox_object_t)(p1), C.float(v9))
				}
			}
		}
	}
}

//export nox_xxx_strikeWasp_549980
func nox_xxx_strikeWasp_549980(a1 C.float) C.int {
	u1 := math.Float32bits(float32(a1))
	p1 := u32Ptr(u1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := intPtr(nox_xxx_monsterPickMeleeTarget_549440(C.int(u1), 0))
	target := AsObjectP(v3)
	if v3 == nil {
		return 0
	}
	var v8 C.float4
	v8.field_0 = C.float(obj1.PosVec.X)
	v8.field_4 = C.float(obj1.PosVec.Y)
	v8.field_8 = C.float(target.PosVec.X)
	v8.field_C = C.float(target.PosVec.Y)
	if nox_xxx_mapTraceRay_535250(&v8, nil, nil, 5) == 0 {
		return 0
	}
	def := ldPtr(v2, 484)
	ccall.CallVoidUPtr5(ldPtr(v3, 716), uintptr(v3), uintptr(u1), uintptr(u1), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
	if sub_549690(C.int(u1), C.int(uintptr(v3))) != 0 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(v3), internCStr("aifunc.c:PoisonedByWasp"), 0)
	}
	v9 := ldF32(ldPtr(v2, 484), 120)
	if float64(v9) > 0.0 {
		nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj1.PosVec)), (*nox_object_t)(v3), C.float(v9))
	}
	return 1
}

//export nox_xxx_strikeGhost_549A60
func nox_xxx_strikeGhost_549A60(a1 C.float) C.int {
	u1 := math.Float32bits(float32(a1))
	p1 := u32Ptr(u1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := intPtr(nox_xxx_monsterPickMeleeTarget_549440(C.int(u1), 0))
	target := AsObjectP(v3)
	if v3 != nil {
		var v11 C.float4
		v11.field_0 = C.float(obj1.PosVec.X)
		v11.field_4 = C.float(obj1.PosVec.Y)
		v11.field_8 = C.float(target.PosVec.X)
		v11.field_C = C.float(target.PosVec.Y)
		result := nox_xxx_mapTraceRay_535250(&v11, nil, nil, 5)
		if result == 0 {
			return 0
		}
		def := ldPtr(v2, 484)
		ccall.CallVoidUPtr5(ldPtr(v3, 716), uintptr(v3), uintptr(u1), uintptr(u1), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
		v12 := ldF32(ldPtr(v2, 484), 120)
		if float64(v12) > 0.0 {
			nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj1.PosVec)), (*nox_object_t)(v3), C.float(v12))
		}
		C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(v3), 5, C.short(2*uint16(gameFPS())), 3)
		v8 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 25, internCStr("GAME5.c"), 2183)
		if v8 != nil {
			stU32(v8, 4, ldU32(v3, 56))
			stU32(v8, 8, ldU32(v3, 60))
		}
		v9 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 41, internCStr("GAME5.c"), 2188)
		if v9 != nil {
			fps := int(gameFPS())
			stU32(v9, 4, gameFrame()+uint32(nox_common_randomInt_415FA0(2*fps, 4*fps)))
		}
		v10 := nox_xxx_monsterPushAction_50A260_impl((*nox_object_t)(p1), 24, internCStr("GAME5.c"), 2192)
		if v10 != nil {
			stU32(v10, 4, ldU32(v3, 56))
			stU32(v10, 8, ldU32(v3, 60))
			stU32(v10, 12, 0)
		}
	}
	return 1
}

//export nox_xxx_strikeSpider_549BC0
func nox_xxx_strikeSpider_549BC0(a1 C.float) C.int {
	u1 := math.Float32bits(float32(a1))
	p1 := u32Ptr(u1)
	obj1 := AsObjectP(p1)
	v2 := obj1.UpdateData
	v3 := intPtr(nox_xxx_monsterPickMeleeTarget_549440(C.int(u1), 0))
	target := AsObjectP(v3)
	if v3 == nil {
		return 0
	}
	var v8 C.float4
	v8.field_0 = C.float(obj1.PosVec.X)
	v8.field_4 = C.float(obj1.PosVec.Y)
	v8.field_8 = C.float(target.PosVec.X)
	v8.field_C = C.float(target.PosVec.Y)
	if nox_xxx_mapTraceRay_535250(&v8, nil, nil, 5) == 0 {
		return 0
	}
	def := ldPtr(v2, 484)
	ccall.CallVoidUPtr5(ldPtr(v3, 716), uintptr(v3), uintptr(u1), uintptr(u1), uintptr(ldU32(def, 116)), uintptr(ldU32(def, 124)))
	v9 := ldF32(ldPtr(v2, 484), 120)
	if float64(v9) > 0.0 {
		nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&obj1.PosVec)), (*nox_object_t)(v3), C.float(v9))
	}
	if sub_549690(C.int(u1), C.int(uintptr(v3))) != 0 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(v3), internCStr("aifunc.c:Poisoned"), 0)
	}
	return 1
}

//export nox_xxx_strikeSpittingSpider_549CA0
func nox_xxx_strikeSpittingSpider_549CA0(a1 C.float) C.int {
	return nox_xxx_strikeSpider_549BC0(a1)
}

//export sub_549D80
func sub_549D80(a1 C.int) C.int {
	p1 := intPtr(a1)
	v1 := 96
	if nox_common_gameFlags_check_40A5C0(2048) {
		v1 = 30
	}
	pos := unsafe.Pointer(&AsObjectP(p1).PosVec)
	C.nox_xxx_mapPushUnitsAround_52E040(pos, 96.0, 10.0, 100.0, (*C.nox_object_t)(p1), 0, 0)
	nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(pos), 96.0, 10.0, v1, 7, (*nox_object_t)(p1), nil)
	C.nox_xxx_netSparkExplosionFx_5231B0((*C.float)(pos), C.char(-128))
	nox_xxx_aud_501960(42, (*nox_object_t)(p1), 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	return 1
}

//export sub_54A850
func sub_54A850(a1 C.int) C.int {
	if nox_common_randomInt_415FA0(0, 100) > 25 {
		sub_54A390(a1, internCStr("StaffWooden"), internCStr("WeaponPower1"), nil, nil, nil, 0)
	}
	return 1
}

//export sub_54A900
func sub_54A900(a1 C.int) C.int {
	if nox_common_randomInt_415FA0(0, 100) > 25 {
		sub_54A390(a1, internCStr("OgreAxe"), internCStr("WeaponPower1"), internCStr("Material2"), nil, nil, 0)
	}
	return 1
}

//export sub_54A950
func sub_54A950(a1 C.int) C.int {
	if nox_common_randomInt_415FA0(0, 100) > 25 {
		sub_54A390(a1, internCStr("FanChakram"), nil, nil, nil, nil, 5)
	}
	return 1
}
