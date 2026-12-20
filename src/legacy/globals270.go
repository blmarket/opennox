package legacy

/*
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME5.h"

extern uint32_t dword_587000_292488;
extern uint32_t dword_587000_292492;
extern uint32_t dword_5d4594_2491676;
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

//export sub_545210
func sub_545210(a1 C.int) C.char {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	mud := (*server.MonsterUpdateData)(v1)
	return C.sub_545240(a1, (*C.float)(unsafe.Pointer(&mud.AIStack[mud.AIStackInd].Args[0])))
}

//export sub_545300
func sub_545300(a1 C.int) C.char {
	p1 := intPtr(a1)
	v0 := AsObjectP(p1).UpdateData
	v1 := unsafe.Pointer(currentMonsterAction(v0).Args[0])
	if v1 != nil {
		return C.sub_545240(a1, (*C.float)(unsafe.Pointer(&AsObjectP(v1).PosVec)))
	}
	return C.char(int8(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p1))))
}

//export sub_5481C0
func sub_5481C0(a1 C.int) {
	p1 := intPtr(a1)
	AsObjectP(p1).Pos24.X = 0
	AsObjectP(p1).Pos24.Y = 0
	if uint8(AsObjectP(p1).ObjFlags)&0x60 == 0 {
		nox_xxx_getUnitsInRect_517C10((*C.float4)(unsafe.Pointer(&AsObjectP(p1).CollideP1)), unsafe.Pointer(C.sub_548220), p1)
		if uint8(AsObjectP(p1).ObjFlags)&8 == 0 {
			switch uint32(AsObjectP(p1).Shape.Kind) {
			case 2:
				sub_54FEF0(a1)
			case 3:
				sub_5504B0(a1)
			}
		}
	}
}

//export sub_548220
func sub_548220(a1 *C.int, a2 *C.float) {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(a2)
	u1 := C.int(uintptr(p1))
	u2 := C.int(uintptr(p2))
	if sub_548360(u2, u1) != 0 {
		v2 := uint32(AsObjectP(p2).ObjClass)
		if v2&0x4000 != 0 {
			C.sub_551AE0(u2, u1, 0)
		} else {
			v3 := uint32(AsObjectP(p1).ObjClass)
			if v3&0x4000 != 0 {
				C.sub_551AE0(u1, u2, 1)
			} else if v2&0x8000 == 0 {
				if v3&0x8000 == 0 {
					if v2&0x80 == 0 {
						if uint32(AsObjectP(p2).Shape.Kind) == 2 {
							if v3&0x80 == 0 {
								if uint32(AsObjectP(p1).Shape.Kind) == 2 {
									C.nox_xxx_collisionCheckCircleCircle_550D00(u2, u1)
								} else if uint32(AsObjectP(p1).Shape.Kind) == 3 {
									sub_54AD50(u2, u1, 0)
								}
							} else {
								sub_5488B0(a1, a2, 1)
							}
						} else if uint32(AsObjectP(p2).Shape.Kind) == 3 {
							if v3&0x80 == 0 {
								if uint32(AsObjectP(p1).Shape.Kind) == 2 {
									sub_54AD50(u1, u2, 1)
								} else if uint32(AsObjectP(p1).Shape.Kind) == 3 {
									C.sub_550F80(a2, u1)
								}
							} else {
								C.sub_551250(C.uint(uintptr(p1)), a2, 1)
							}
						}
					} else {
						v4 := uint32(AsObjectP(p1).Shape.Kind)
						if v4 == 2 {
							sub_5488B0((*C.int)(p2), (*C.float)(p1), 0)
						} else if v4 == 3 {
							C.sub_551250(C.uint(uintptr(p2)), (*C.float)(p1), 0)
						}
					}
				} else {
					C.sub_551C40(u1, u2)
				}
			} else {
				C.sub_551C40(u2, u1)
			}
		}
	}
}

//export sub_5488B0
func sub_5488B0(a1 *C.int, a2 *C.float, a3 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	v4 := obj1.UpdateData
	var a1a C.float4
	a1a.field_0 = C.float(obj1.NewPos.X)
	a1a.field_4 = C.float(obj1.NewPos.Y)
	v6 := int(int16((*server.DoorUpdateData)(v4).Direction)) + 160
	if v6 >= 256 {
		v6 = int(int16((*server.DoorUpdateData)(v4).Direction)) - 96
	}
	v25 := memmap.Int32(0x587000, uintptr(192088+8*v6))
	v26 := memmap.Int32(0x587000, uintptr(192092+8*v6))
	v30 := 2 * v26
	a1a.field_8 = C.float(float32(float64(2*v25) + float64(a1a.field_0)))
	a1a.field_C = C.float(float32(float64(v30) + float64(a1a.field_4)))
	var a3a C.float2
	sub_57C790(&a1a, (*C.float2)(unsafe.Pointer(&obj2.NewPos)), &a3a, 32.0)
	v9 := float64(obj2.NewPos.X - float32(a3a.field_0))
	v10 := float64(obj2.NewPos.Y - float32(a3a.field_4))
	var v27 C.float2
	v27.field_4 = C.float(float32(v10))
	v11 := math.Sqrt(v10*float64(v27.field_4) + v9*v9)
	v31 := float32(v11)
	if v11 == 0.0 {
		v31 = 0.1
	}
	if float64(v31) < float64(obj2.Shape.Circle.R) {
		v27.field_0 = C.float(float32(v9 / float64(v31)))
		v27.field_4 = C.float(float32(float64(v27.field_4) / float64(v31)))
		nox_xxx_collSysAddCollision_548630(C.int(uintptr(p2)), C.uint(uintptr(p1)), &v27)
		(*server.DoorUpdateData)(v4).Field44 = gameFrame()
		if a3 == 1 {
			v32 := obj2.Shape.Circle.R - v31
			v24 := float32(-(float64(v27.field_4) * float64(obj2.VelVec.Y)) - float64(v27.field_0)*float64(obj2.VelVec.X))
			v12 := float64(nox_xxx_objectGetMass_4E4A70(C.int(uintptr(p2))))
			v13 := math.Float32frombits(uint32(C.dword_587000_292492))
			v14 := math.Sqrt(v12 * float64(v13) * 4.0)
			v15 := math.Float32frombits(uint32(C.dword_587000_292492))
			v16 := v14*float64(v24)*0.25 + float64(v15)*float64(v32)
			v22 := float32(v16 * float64(v27.field_4))
			v21 := float32(v16 * float64(v27.field_0))
			sub_548600((*nox_object_t)(p2), C.float(v21), C.float(v22))
		}
		v17 := uint32(obj2.ObjFlags)
		if v17&0x8000000 != 0 {
			if v17&8 == 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
			}
			AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
		}
		nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
		if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p1)+48)) == 0 || (*server.DoorUpdateData)(v4).Angle != (*server.DoorUpdateData)(v4).TargetAngle ||
			nox_xxx_servCompareTeams_419150(C.int(uintptr(p1)+48), C.int(uintptr(p2)+48)) != 0 {
			if a3 == 0 && (*server.DoorUpdateData)(v4).Lock == 0 {
				v18 := unsafe.Pointer(obj1.ObjOwner)
				if v18 == nil || v18 == p2 {
					v33 := obj2.Shape.Circle.R - v31
					v19 := float64(v33) * float64(obj2.Mass)
					var v20 float64
					if float64(v25)*float64(obj2.NewPos.Y-obj1.NewPos.Y)-
						float64(v26)*float64(obj2.NewPos.X-obj1.NewPos.X) <= 0.0 {
						v20 = v19 + float64((*server.DoorUpdateData)(v4).Velocity)
					} else {
						v20 = float64((*server.DoorUpdateData)(v4).Velocity) - v19
					}
					(*server.DoorUpdateData)(v4).Velocity = float32(v20)
					sub_548830(C.int(uintptr(v4)))
					nox_xxx_unitAddToUpdatable_4DA8D0((*nox_object_t)(p1))
				}
			}
		} else if gameFrame() > AsObjectP(p1).Field34 {
			v23 := uint8(AsObjectP(p1).TeamVal.ID)
			AsObjectP(p1).Field34 = gameFrame() + gameFPS()
			nox_xxx_getTeamByID_418AB0(int(v23))
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), internCStr("objcoll.c:GateLockedMechanism"), 0)
		}
	}
}

//export sub_549E90
func sub_549E90(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	nox_xxx_aud_501960(494, (*nox_object_t)(p1), 0, 0)
	C.nox_xxx_netSendPointFx_522FF0(C.char(138-256), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))
	for off := uintptr(287976); memmap.Uint32(0x587000, off) != 0; off += 4 {
		id := memmap.Uint32(0x587000, off)
		v3 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(u32Ptr(id)))
		if v3 == nil {
			break
		}
		p3 := unsafe.Pointer(v3)
		var a3 C.float2
		sub_4ED970(30.0, (*C.float2)(unsafe.Pointer(&obj1.PosVec)), &a3)
		nox_xxx_createAt_4DAA50(v3, nil, a3.field_0, a3.field_4)
		v9 := nox_common_randomFloat_416030(10.0, 70.0)
		nox_xxx_unitRaise_4E46F0(v3, C.float(v9))
		v4 := float32(nox_common_randomFloat_416030(-2.0, 0.0))
		v5 := uint32(AsObjectP(p3).ObjFlags)
		AsObjectP(p3).Field27 = v4
		AsObjectP(p3).Field29 = math.Float32bits(2.0)
		AsObjectP(p3).ObjFlags = object.Flags(0x800000 | v5)
		v6 := nox_common_randomInt_415FA0(10, 20)
		nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(p3), C.int(int(gameFPS())*v6))
	}
	return 1
}

//export sub_54A310
func sub_54A310(a1 C.int) C.int {
	v1 := nox_common_randomInt_415FA0(0, 100)
	C.sub_54A4C0(a1)
	if v1 > 20 {
		if v1 <= 50 {
			sub_54A390(a1, internCStr("Sword"), internCStr("WeaponPower1"), internCStr("Material2"), nil, nil, 0)
			return 1
		}
		sub_54A390(a1, internCStr("WoodenShield"), nil, internCStr("Material2"), nil, nil, 0)
	}
	return 1
}

//export sub_54A390
func sub_54A390(a1 C.int, a2, a3, a4, a5, a6 *C.char, a7 C.int) {
	if nox_common_gameFlags_check_40A5C0(2048) {
		v8 := nox_xxx_newObjectByTypeID_4E3810(a2)
		if v8 != nil {
			p1 := intPtr(a1)
			p8 := unsafe.Pointer(v8)
			u8 := C.int(uintptr(p8))
			var a3a C.float2
			sub_4ED970(50.0, (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)), &a3a)
			nox_xxx_createAt_4DAA50(v8, nil, a3a.field_0, a3a.field_4)
			if uint32(AsObjectP(p8).ObjClass)&0x13001000 != 0 && (a3 != nil || a4 != nil || a5 != nil || a6 != nil) {
				var v14 [4]C.int
				v14[0] = C.int(uintptr(nox_xxx_modifGetDescById_413330(nox_xxx_modifGetIdByName_413290(a3))))
				v14[1] = C.int(uintptr(nox_xxx_modifGetDescById_413330(nox_xxx_modifGetIdByName_413290(a4))))
				v14[2] = C.int(uintptr(nox_xxx_modifGetDescById_413330(nox_xxx_modifGetIdByName_413290(a5))))
				v14[3] = C.int(uintptr(nox_xxx_modifGetDescById_413330(nox_xxx_modifGetIdByName_413290(a6))))
				nox_xxx_modifSetItemAttrs_4E4990(v8, &v14[0])
			}
			if a7 != 0 && uint32(AsObjectP(p8).ObjClass)&0x1000000 != 0 && uint8(AsObjectP(p8).ObjSubClass)&0x82 != 0 {
				type potionUseData struct {
					_     byte
					Level uint8
				}
				(*potionUseData)(AsObjectP(p8).UseData.Ptr).Level = uint8(a7)
			}
			res := uint32(AsObjectP(p8).ObjClass)
			if res&0x2000000 != 0 {
				sub_53EAE0(u8)
			} else if res&0x1001000 != 0 {
				sub_53AAB0(u8)
			}
		}
	}
}

//export sub_54A750
func sub_54A750(a1 C.int) C.int {
	v1 := nox_common_randomInt_415FA0(0, 100)
	C.sub_54A4C0(a1)
	if v1 > 20 {
		if v1 <= 50 {
			sub_54A390(a1, internCStr("Sword"), internCStr("WeaponPower1"), internCStr("Material2"), nil, nil, 0)
			return 1
		}
		sub_54A390(a1, internCStr("SteelShield"), nil, internCStr("Material2"), nil, nil, 0)
	}
	return 1
}

//export sub_54A7D0
func sub_54A7D0(a1 C.int) C.int {
	v1 := nox_common_randomInt_415FA0(0, 100)
	if v1 > 20 {
		if v1 <= 50 {
			sub_54A390(a1, internCStr("Sword"), internCStr("WeaponPower1"), internCStr("Material1"), nil, nil, 0)
			return 1
		}
		sub_54A390(a1, internCStr("WoodenShield"), nil, internCStr("Material1"), nil, nil, 0)
	}
	return 1
}

//export sub_54A890
func sub_54A890(a1 C.int) C.int {
	v1 := nox_common_randomInt_415FA0(0, 100)
	if v1 > 20 {
		if v1 <= 50 {
			sub_54A390(a1, internCStr("Bow"), nil, nil, nil, nil, 0)
			return 1
		}
		sub_54A390(a1, internCStr("Quiver"), nil, nil, nil, nil, 0)
	}
	return 1
}

//export sub_54AD50
func sub_54AD50(a1, a2, a3 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v5 := 1
	var a4 C.float2
	v6 := float64(C.sub_54A990((*C.float2)(unsafe.Pointer(&obj1.NewPos)), C.float(obj1.Shape.Circle.R), a2, &a4))
	if v6 >= 0.0 {
		var a1a C.float4
		if uint32(obj1.ObjClass)&0x2204 == 0 || uint32(obj2.ObjClass)&0x2204 == 0 || func() bool {
			a1a.field_0 = C.float(obj1.PosVec.X)
			a1a.field_4 = C.float(obj1.PosVec.Y)
			a1a.field_8 = C.float(obj2.PosVec.X)
			a1a.field_C = C.float(obj2.PosVec.Y)
			return nox_xxx_mapTraceRay_535250(&a1a, nil, nil, 0) != 0
		}() {
			nox_xxx_collSysAddCollision_548630(a1, C.uint(a2), &a4)
			if byte(obj1.ObjFlags)&8 == 8 || byte(obj2.ObjFlags)&8 == 8 {
				v5 = 0
			}
			if a3 != 0 || byte(obj1.ObjClass)&6 == 0 || uint32(obj2.ObjFlags)&0x2000 == 0 {
				if v5 != 0 {
					a3c := float32(v6)
					v12 := float64(math.Float32frombits(uint32(C.dword_587000_292488))) * float64(a3c)
					f4 := float32(a4.field_0)
					v22 := float32(float64(a4.field_0) * v12)
					a3a := float32(float64(a4.field_4) * v12)
					v13 := float64(obj1.VelVec.X - obj2.VelVec.X)
					v14 := float64(obj1.VelVec.Y - obj2.VelVec.Y)
					f0 := float32(-a4.field_4)
					v19 := float32(float64(f0)*v13 + v14*float64(a4.field_0))
					v27 := float32(nox_xxx_objectGetMass_4E4A70(a1))
					var v15 float64
					if float64(nox_xxx_objectGetMass_4E4A70(a2)) <= float64(v27) {
						v15 = float64(nox_xxx_objectGetMass_4E4A70(a2))
					} else {
						v15 = float64(nox_xxx_objectGetMass_4E4A70(a1))
					}
					v16 := v15 * float64(v19)
					v23 := float32(float64(v22) - v16*float64(f0)*0.69999999)
					a3b := float32(float64(a3a) - v16*float64(f4)*0.69999999)
					if a3 != 0 {
						sub_548600((*nox_object_t)(p2), C.float(-v23), C.float(-a3b))
					} else {
						sub_548600((*nox_object_t)(p1), C.float(v23), C.float(a3b))
					}
				}
			}
			if uint32(obj1.ObjFlags)&0x8000000 != 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p1))
				AsObjectP(p1).ObjFlags = object.Flags(uint32(obj1.ObjFlags) & 0xF7FFFFFF)
			}
			if uint32(obj2.ObjFlags)&0x8000000 != 0 {
				nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(p2))
				AsObjectP(p2).ObjFlags = object.Flags(uint32(obj2.ObjFlags) & 0xF7FFFFFF)
			}
		}
	}
}

//export nox_xxx_monsterAutoSpells_54C0C0
func nox_xxx_monsterAutoSpells_54C0C0(a1p *nox_object_t) C.short {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if memmap.Uint32(0x5D4594, 2491640) == 0 {
		*memmap.PtrUint32(0x5D4594, 2491624) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("UrchinShaman")))
		*memmap.PtrUint32(0x5D4594, 2491628) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Wizard")))
		*memmap.PtrUint32(0x5D4594, 2491632) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("WizardWhite")))
		*memmap.PtrUint32(0x5D4594, 2491636) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Beholder")))
		*memmap.PtrUint32(0x5D4594, 2491640) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Lich")))
		*memmap.PtrUint32(0x5D4594, 2491644) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("LichLord")))
		*memmap.PtrUint32(0x5D4594, 2491648) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Demon")))
		*memmap.PtrUint32(0x5D4594, 2491652) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("WizardGreen")))
		*memmap.PtrUint32(0x5D4594, 2491656) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("WillOWisp")))
	}
	v2 := uint32(obj1.TypeInd)
	if v2 != memmap.Uint32(0x5D4594, 2491624) {
		if v2 == memmap.Uint32(0x5D4594, 2491628) || v2 == memmap.Uint32(0x5D4594, 2491632) {
			asMonsterUpdate(v1).Field510 = 3
			asMonsterUpdate(v1).Field385 = 0x8000000
			asMonsterUpdate(v1).Field410 = 0x8000000
			v2 = 0
			asMonsterUpdate(v1).Field411 = 0x10000000
			asMonsterUpdate(v1).Field444 = 0x20000000
			asMonsterUpdate(v1).Field399 = 0x40000000
			asMonsterUpdate(v1).Field422 = 0x40000000
			asMonsterUpdate(v1).Field415 = 0x40000000
			asMonsterUpdate(v1).Field396 = 0x40000000
			asMonsterUpdate(v1).Field376 = 2147483648
		} else if v2 == memmap.Uint32(0x5D4594, 2491636) {
			asMonsterUpdate(v1).Field510 = 3
			asMonsterUpdate(v1).Field396 = 0x40000000
			if !nox_common_gameFlags_check_40A5C0(4096) {
				asMonsterUpdate(v1).Field376 = 2147483648
				asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
				return 0
			}
			v2 = 1
		} else {
			if v2 == memmap.Uint32(0x5D4594, 2491640) {
				asMonsterUpdate(v1).Field510 = 3
				asMonsterUpdate(v1).Field385 = 0x8000000
				asMonsterUpdate(v1).Field410 = 0x8000000
				asMonsterUpdate(v1).Field443 = 0x10000000
				asMonsterUpdate(v1).Field444 = 0x20000000
				asMonsterUpdate(v1).Field405 = 0x20000000
				asMonsterUpdate(v1).Field411 = 2147483648
				asMonsterUpdate(v1).Field399 = 0x40000000
				asMonsterUpdate(v1).Field415 = 0x40000000
				asMonsterUpdate(v1).Field396 = 0x40000000
				asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
				return 0
			}
			if v2 == memmap.Uint32(0x5D4594, 2491644) {
				asMonsterUpdate(v1).Field510 = 3
				asMonsterUpdate(v1).Field385 = 0x8000000
				asMonsterUpdate(v1).Field410 = 0x8000000
				asMonsterUpdate(v1).Field443 = 0x10000000
				asMonsterUpdate(v1).Field368_0 = 3 * uint16(gameFPS())
				fps := uint16(gameFPS())
				asMonsterUpdate(v1).Field403 = 0x40000000
				asMonsterUpdate(v1).Field411 = 2147483648
				asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
				asMonsterUpdate(v1).Field368_2 = 5 * fps
				return C.short(int16(fps))
			}
			if v2 == memmap.Uint32(0x5D4594, 2491648) {
				asMonsterUpdate(v1).Field510 = 3
				asMonsterUpdate(v1).Field385 = 0x8000000
				asMonsterUpdate(v1).Field446 = 0x20000000
				asMonsterUpdate(v1).Field399 = 0x40000000
				asMonsterUpdate(v1).Field382 = 0x40000000
				asMonsterUpdate(v1).Field411 = 2147483648
				asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
				return 0
			}
			if v2 == memmap.Uint32(0x5D4594, 2491652) {
				asMonsterUpdate(v1).Field510 = 3
				asMonsterUpdate(v1).Field410 = 0x8000000
				asMonsterUpdate(v1).Field384 = 0x20000000
				asMonsterUpdate(v1).Field430 = 0x40000000
				asMonsterUpdate(v1).Field432 = 0x40000000
				asMonsterUpdate(v1).Field422 = 0x40000000
				asMonsterUpdate(v1).Field376 = 2147483648
				asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
				return 0
			}
			if v2 == memmap.Uint32(0x5D4594, 2491656) {
				asMonsterUpdate(v1).Field510 = 3
				asMonsterUpdate(v1).Field415 = 0x40000000
				asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
				return C.short(int16(v2))
			}
		}
		asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
		return C.short(int16(v2))
	}
	asMonsterUpdate(v1).Field510 = 2
	asMonsterUpdate(v1).Field410 = 0x8000000
	asMonsterUpdate(v1).Field362_0 = 0
	asMonsterUpdate(v1).Field362_2 = uint16(gameFPS() >> 1)
	asMonsterUpdate(v1).Field384 = 0x20000000
	asMonsterUpdate(v1).Field366_0 = 3 * uint16(gameFPS())
	v3 := uint16(gameFPS())
	asMonsterUpdate(v1).Field368_0 = 0
	asMonsterUpdate(v1).Field366_2 = 5 * v3
	asMonsterUpdate(v1).Field430 = 0x40000000
	asMonsterUpdate(v1).Field424 = 0x40000000
	v4 := uint16(gameFPS())
	asMonsterUpdate(v1).Field438 = 2147483648
	asMonsterUpdate(v1).Field368_2 = 3 * v4
	asMonsterUpdate(v1).Field370_0 = uint16(gameFPS())
	fps := uint16(gameFPS())
	asMonsterUpdate(v1).Field509 = asMonsterUpdate(v1).Field509&^0xff | 1
	asMonsterUpdate(v1).Field370_2 = 3 * fps
	return C.short(int16(fps))
}

//export sub_54C950
func sub_54C950(a1 C.int) *C.uint32_t {
	p1 := intPtr(a1)
	result := nox_xxx_equipClothFindDefByTT_413270(int32(AsObjectP(p1).TypeInd))
	if result != nil {
		v3 := unsafe.Pointer(AsObjectP(p1).HealthData)
		if v3 != nil {
			dur := uint16((*server.Modifier)(result).Durability52)
			*(*uint16)(v3) = dur
			AsObjectP(p1).HealthData.Max = dur
			var q uint32
			if nox_common_gameFlags_check_40A5C0(4096) {
				q = 1
			}
			result = u32Ptr(q)
			if q != 0 {
				v6 := float32(nox_xxx_gamedataGetFloat_419D40(internCStr("QuestDurabilityMultiplier")))
				v4 := float32(float64(*(*uint16)(unsafe.Pointer(AsObjectP(p1).HealthData))) * float64(v6))
				*(*uint16)(unsafe.Pointer(AsObjectP(p1).HealthData)) = uint16(nox_float2int(C.float(v4)))
				v5 := float32(float64(AsObjectP(p1).HealthData.Max) * float64(v6))
				r := uint32(nox_float2int(C.float(v5)))
				result = u32Ptr(r)
				AsObjectP(p1).HealthData.Max = uint16(r)
			}
		}
	}
	return (*C.uint32_t)(result)
}

//export sub_54CBD0
func sub_54CBD0(a1 C.int) {
	p1 := intPtr(a1)
	v1 := AsObjectP(p1).UpdateData
	v2 := uint32(nox_xxx_playerGetGold_4FA6B0(a1))
	C.nox_xxx_playerSubGold_4FA5D0(a1, C.uint(v2>>1))
	sub_54D080(a1)
	sub_54CC40(a1)
	sub_54CD30(a1)
	if uint8(asPlayerUpdate(v1).Player.PlayerClass()) == 0 {
		sub_54CD30(a1)
	}
	sub_54CE00(a1)
	sub_54CE00(a1)
	sub_54CEE0(a1)
	sub_54CEE0(a1)
	sub_54CFB0(a1)
}

//export sub_54D080
func sub_54D080(a1 C.int) {
	var v1 uint8
	var v17, v13, v15 int32
	if C.dword_5d4594_2491676 == 0 {
		C.dword_5d4594_2491676 = C.uint32_t(nox_xxx_getNameId_4E3AA0(internCStr("Diamond")))
		*memmap.PtrUint32(0x5D4594, 2491680) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Emerald")))
		*memmap.PtrUint32(0x5D4594, 2491684) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Ruby")))
	}
	for i := nox_xxx_inventoryGetFirst_4E7980(a1); i != 0; i = nox_xxx_inventoryGetNext_4E7990(i) {
		v4 := uint32(AsObjectP(intPtr(i)).TypeInd)
		if v4 == uint32(C.dword_5d4594_2491676) {
			v17++
		} else if v4 == memmap.Uint32(0x5D4594, 2491680) {
			v13++
		} else if v4 == memmap.Uint32(0x5D4594, 2491684) {
			v15++
		}
	}
	v5 := v17
	if v17&1 != 0 {
		v5 = v17 - 1
		v1 = 1
	}
	if v13&1 != 0 {
		v1 |= 2
		v13--
	}
	v6 := v15
	if v15&1 != 0 {
		v6 = v15 - 1
		v1 |= 4
	}
	v14 := v13 / 2
	v7 := v5 / 2
	v18 := v5 / 2
	v16 := v6 / 2
	v8 := nox_xxx_inventoryGetFirst_4E7980(a1)
	if v8 != 0 {
		for {
			v19 := nox_xxx_inventoryGetNext_4E7990(v8)
			p8 := intPtr(v8)
			v9 := uint32(AsObjectP(p8).TypeInd)
			if v9 == uint32(C.dword_5d4594_2491676) {
				if v1&1 != 0 {
					v10 := int32(C.nox_xxx_shopGetItemCost_50E3D0(1, nil, C.float(math.Float32frombits(uint32(v8)))))
					nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p8))
					C.nox_xxx_playerAddGold_4FA590(a1, C.int(v10/2))
					v1 &^= 1
				} else if v7 > 0 {
					nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p8))
					v18 = v7 - 1
				}
			} else if v9 == memmap.Uint32(0x5D4594, 2491680) {
				if v1&2 != 0 {
					v11 := int32(C.nox_xxx_shopGetItemCost_50E3D0(1, nil, C.float(math.Float32frombits(uint32(v8)))))
					nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p8))
					C.nox_xxx_playerAddGold_4FA590(a1, C.int(v11/2))
					v1 &^= 2
				} else if v14 > 0 {
					nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p8))
					v14--
				}
			} else if v9 == memmap.Uint32(0x5D4594, 2491684) {
				if v1&4 != 0 {
					v12 := int32(C.nox_xxx_shopGetItemCost_50E3D0(1, nil, C.float(math.Float32frombits(uint32(v8)))))
					nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p8))
					C.nox_xxx_playerAddGold_4FA590(a1, C.int(v12/2))
					v1 &^= 4
				} else if v16 > 0 {
					nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p8))
					v16--
				}
			}
			v8 = v19
			if v19 == 0 {
				break
			}
			v7 = v18
		}
	}
}

//export nox_xxx_dieCreateObject_54E010
func nox_xxx_dieCreateObject_54E010(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.DeathData
	v2 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(v1))
	if v2 != nil {
		nox_xxx_createAt_4DAA50(v2, nil, C.float(obj1.PosVec.X), C.float(obj1.PosVec.Y))
	}
	type dieCreateDeathData struct {
		Type  [128]byte
		Sound int32
	}
	v3 := (*dieCreateDeathData)(v1).Sound
	if v3 != 0 {
		nox_xxx_aud_501960(v3, (*nox_object_t)(p1), 0, 0)
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_dieSpawnObject_54E070
func nox_xxx_dieSpawnObject_54E070(a1 C.int) C.short {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.DeathData
	v2 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(v1))
	if v2 != nil {
		nox_xxx_createAt_4DAA50(v2, nil, C.float(obj1.PosVec.X), C.float(obj1.PosVec.Y))
	}
	type dieCreateDeathData struct {
		Type  [128]byte
		Sound int32
	}
	v3 := (*dieCreateDeathData)(v1).Sound
	if v3 != 0 {
		nox_xxx_aud_501960(v3, (*nox_object_t)(p1), 0, 0)
	}
	v4 := uint32(obj1.ObjFlags) | 0x8000
	AsObjectP(p1).ObjFlags = object.Flags(v4)
	return C.short(int16(v4))
}

//export nox_xxx_dieMonsterGen_54E630
func nox_xxx_dieMonsterGen_54E630(a1 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	sub_4D71E0(C.int(gameFrame()))
	C.sub_4D7520(0)
	type genUpdate270 struct {
		_       [56]byte
		Event56 uint32
	}
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*genUpdate270)(v1).Event56), unsafe.Pointer(obj1.Obj130), p1, 3)
	nox_xxx_aud_501960(1000, (*nox_object_t)(p1), 0, 0)
	C.nox_xxx_sendGeneratorBreakFX_523200((*C.float)(unsafe.Pointer(&obj1.PosVec)), C.char(200-256))
	if nox_common_gameFlags_check_40A5C0(4096) {
		if AsObjectP(p1).Obj130 != nil {
			v2 := unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(unsafe.Pointer(obj1.Obj130))))
			if byte(AsObjectP(v2).ObjClass)&4 != 0 {
				sub_4D61B0(C.int(uintptr(v2)))
			}
		}
	}
	v3 := nox_xxx_newObjectByTypeID_4E3810(internCStr("DestroyedGenerator"))
	if v3 != nil {
		nox_xxx_createAt_4DAA50(v3, nil, C.float(obj1.PosVec.X), C.float(obj1.PosVec.Y))
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export sub_54E850
func sub_54E850(a1, a2 C.int) {
	type rayTargetScan struct {
		Ignore C.int
		Target uint32
		Start  *types.Pointf
		End    *types.Pointf
	}
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	scan := (*rayTargetScan)(intPtr(a2))
	if int8(byte(obj1.ObjClass)) >= 0 {
		if sub_54E730(scan.Ignore, a1) != 0 && sub_547DB0(a1, (*C.float2)(unsafe.Pointer(scan.End))) != 0 {
			scan.Target = uint32(a1)
		}
	} else {
		v2 := (*shootingTrapUpdateData)(obj1.UpdateData)
		if byte(obj1.ObjSubClass)&4 == 0 {
			v3 := scan.Start
			v4 := scan.End
			var a1a, a2a C.float4
			a1a.field_0 = C.float(v3.X)
			a1a.field_4 = C.float(v3.Y)
			a1a.field_8 = C.float(v4.X)
			a1a.field_C = C.float(v4.Y)
			a2a.field_0 = C.float(obj1.PosVec.X)
			a2a.field_4 = C.float(obj1.PosVec.Y)
			dir := uintptr(v2.Dir)
			a2a.field_8 = C.float(float32(float64(memmap.Int32(0x587000, 196184+8*dir)) + float64(a2a.field_0)))
			a2a.field_C = C.float(float32(float64(memmap.Int32(0x587000, 196188+8*dir)) + float64(a2a.field_4)))
			if sub_427980(&a1a, &a2a) != 0 {
				*scan.End = *scan.Start
				scan.Target = uint32(a1)
			}
		}
	}
}

//export sub_54EF60
func sub_54EF60(a1 *C.float, a2 C.int) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	if uint32(obj1.ObjClass)&0x20000 == 0 {
		if obj1.Field5&0x800 == 0 && sub_547DB0(C.int(uintptr(p1)), (*C.float2)(intPtr(a2))) == 1 {
			*memmap.PtrUint32(0x5D4594, 2491708) = 1
		}
	}
}

//export sub_54EF90
func sub_54EF90(a1 C.float, a2, a3, a4 C.int) C.int {
	p2 := (*types.Pointf)(intPtr(a2))
	p3 := (*types.Pointf)(intPtr(a3))
	obj4 := AsObjectP(intPtr(a4))
	v6 := C.char(1)
	var v12 C.float4
	v12.field_0 = C.float(p2.X)
	v12.field_4 = C.float(p2.Y)
	v13 := float32(nox_common_randomFloat_416030(-3.1415927, 3.1415927))
	if uint32(obj4.ObjFlags)&0x4000 != 0 {
		v6 = 5
	}
	v8 := 0
	for {
		v9 := float64(v13) + 1.8849558
		v13 = float32(v9)
		v12.field_8 = C.float(float32(math.Cos(v9)*float64(a1) + float64(p2.X)))
		v12.field_C = C.float(float32(math.Sin(float64(v13))*float64(a1) + float64(p2.Y)))
		if nox_xxx_mapTraceRay_535250(&v12, nil, nil, v6) != 0 {
			if sub_54EF00(&v12.field_8) == 0 && nox_xxx_mapTileAllowTeleport_411A90((*C.float2)(unsafe.Pointer(&v12.field_8))) == 0 {
				break
			}
		}
		v8++
		if v8 >= 32 {
			return 0
		}
	}
	p3.X = float32(v12.field_8)
	p3.Y = float32(v12.field_C)
	return 1
}

type shootingTrapUpdateData struct {
	ScanTimer uint32
	FireTimer uint32
	HasTarget uint8
	_         [3]byte
	Dir       uint32
	_         [32]byte
	Active    uint8
}

//export nox_xxx_updateShootingTrap_54F9A0
func nox_xxx_updateShootingTrap_54F9A0(a1 C.int) C.int {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	result := C.int(uint32(obj1.ObjFlags))
	v2 := (*shootingTrapUpdateData)(obj1.UpdateData)
	if uint32(result)&0x1000000 != 0 {
		if v2.Active == 0 {
			v2.ScanTimer = 0
			v2.FireTimer = 0
		}
		v3 := v2.ScanTimer
		v2.Active = 1
		if v3 == 0 {
			sub_54FBB0(a1)
			v2.ScanTimer = gameFPS()
		}
		if v2.HasTarget == 1 && v2.FireTimer == 0 {
			if memmap.Uint32(0x5D4594, 2491780) == 0 {
				*memmap.PtrUint32(0x5D4594, 2491780) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("ArrowTrap1")))
				*memmap.PtrUint32(0x5D4594, 2491784) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("ArrowTrap2")))
			}
			C.nox_xxx_createArrowTrapProjectile_54FA80(a1, C.int(v2.Dir))
			v4 := uint32(obj1.TypeInd)
			if v4 == memmap.Uint32(0x5D4594, 2491780) {
				C.nox_xxx_sendArrowTrapFX_5238A0((*C.float)(unsafe.Pointer(&obj1.PosVec)), 1)
			} else if v4 == memmap.Uint32(0x5D4594, 2491784) {
				C.nox_xxx_sendArrowTrapFX_5238A0((*C.float)(unsafe.Pointer(&obj1.PosVec)), 2)
			}
			v2.FireTimer = 30
		}
		if c0 := v2.ScanTimer; c0 != 0 {
			v2.ScanTimer = c0 - 1
		}
		result = C.int(v2.FireTimer)
		if result != 0 {
			result--
			v2.FireTimer = uint32(result)
		}
	} else {
		v2.Active = 0
	}
	return result
}

//export sub_54FBB0
func sub_54FBB0(a1 C.int) {
	p1 := intPtr(a1)
	v1 := (*shootingTrapUpdateData)(AsObjectP(p1).UpdateData)
	if sub_54FBF0(a1) != 0 {
		if v1.HasTarget != 1 {
			v1.HasTarget = 1
			v1.FireTimer = 0
		}
	} else {
		v1.HasTarget = 0
	}
}

//export nox_xxx_unitIsAttackReachable_54FC50
func nox_xxx_unitIsAttackReachable_54FC50(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if byte(obj1.ObjClass)&6 != 0 && uint32(obj1.ObjFlags)&0x8020 == 0 && nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(p2), (*nox_object_t)(p1)) != 0 &&
		nox_xxx_mapCheck_537110((*nox_object_t)(p1), (*nox_object_t)(p2)) != 0 {
		if nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&obj2.PosVec)), C.int(int16(obj2.Direction1)), (*C.float2)(unsafe.Pointer(&obj1.PosVec)))&1 != 0 {
			*memmap.PtrUint32(0x5D4594, 2491764) = 1
		}
	}
}

//export nox_xxx_collideTrigger_54FCD0
func nox_xxx_collideTrigger_54FCD0(a1, a2 C.int) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	v2 := (*server.TriggerUpdateData)(obj1.UpdateData)
	if uint32(obj1.ObjFlags)&0x1000000 != 0 {
		if v2.Field8 != 5 {
			if a2 != 0 {
				p2 := intPtr(a2)
				obj2 := AsObjectP(p2)
				if float64(nox_xxx_objectGetMass_4E4A70(a2)) > 0.0 {
					v4 := v2.Field44
					if v4 == 0 || v4&uint32(obj2.ObjClass) != 0 {
						v5 := v2.Field48
						if v5 == 0 || v5&uint32(obj2.ObjClass) == 0 {
							v6 := v2.Field52
							if v6 == 0 || uint8(obj2.TeamVal.ID) == v6 {
								v7 := v2.Field53
								if (v7 == 0 || uint8(obj2.TeamVal.ID) != v7) &&
									(v2.First.Func == -1 ||
										*(*uint32)(nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&v2.First), p2, p1, 1)) != 0) {
									v2.Field4 = uint32(a2)
									v2.Field0 |= 1
								}
							}
						}
					}
				}
			}
		}
	} else {
		v2.Field4 = 0
		v2.Field0 &^= 1
	}
}

//export nox_xxx_createSpark_54FD80
func nox_xxx_createSpark_54FD80(a1, a2 C.float, a3, a4 C.int, a5, a6, a7 C.float, a8 C.int) *C.float {
	type sparkUpdateData struct {
		Timer    uint32
		MaxTimer uint32
		_        uint32
		Kind     uint32
	}
	v8 := nox_xxx_newObjectByTypeID_4E3810(internCStr("Spark"))
	if v8 == nil {
		return nil
	}
	p8 := unsafe.Pointer(v8)
	v9 := AsObjectP(p8).CollideData
	v10 := (*sparkUpdateData)(AsObjectP(p8).UpdateData)
	nox_xxx_createAt_4DAA50(v8, (*nox_object_t)(intPtr(a8)), a1, a2)
	AsObjectP(p8).Field34 = gameFrame()
	v10.Timer = uint32(a4)
	v10.MaxTimer = uint32(a4)
	v10.Kind = uint32(a3)
	v11 := uint32(AsObjectP(p8).ObjClass) &^ 0x2000
	v12 := v11 | 0x80000
	v13 := uint32(math.Float32frombits(uint32(AsObjectP(p8).ObjFlags))) & 0xFF7FFFBF
	AsObjectP(p8).ObjClass = object.Class(v12)
	AsObjectP(p8).ObjFlags = object.Flags(v13)
	switch a3 {
	case 0:
		AsObjectP(p8).ObjFlags = object.Flags(v13 | 0x40)
		AsObjectP(p8).ObjClass = object.Class(v12 & 0xFFF7FFFF)
	case 1:
		v12 |= 0x2000
		AsObjectP(p8).ObjClass = object.Class(v12)
		AsObjectP(p8).ObjFlags = object.Flags(0x800000 | v13)
		*(*uint32)(v9) = 3
		nox_xxx_unitRaise_4E46F0(v8, 28.0)
		AsObjectP(p8).Field27 = float32(a7)
		AsObjectP(p8).Field29 = math.Float32bits(7.0)
		AsObjectP(p8).VelVec.X = float32(a5)
		AsObjectP(p8).VelVec.Y = float32(a6)
		return (*C.float)(p8)
	case 2:
		AsObjectP(p8).ObjFlags = object.Flags(0x800040 | v13)
		*(*uint32)(v9) = 0
		nox_xxx_unitRaise_4E46F0(v8, 28.0)
		AsObjectP(p8).Field27 = float32(a7)
		AsObjectP(p8).Field29 = math.Float32bits(7.0)
		AsObjectP(p8).VelVec.X = float32(a5)
		AsObjectP(p8).VelVec.Y = float32(a6)
		return (*C.float)(p8)
	case 4:
		AsObjectP(p8).ObjClass = object.Class(v12 & 0xFFF7FFFF)
	}
	*(*uint32)(v9) = 0
	nox_xxx_unitRaise_4E46F0(v8, 28.0)
	AsObjectP(p8).Field27 = float32(a7)
	AsObjectP(p8).Field29 = math.Float32bits(0.0)
	AsObjectP(p8).VelVec.X = float32(a5)
	AsObjectP(p8).VelVec.Y = float32(a6)
	return (*C.float)(p8)
}

//export sub_54FEF0
func sub_54FEF0(a2 C.int) {
	obj2 := AsObjectP(intPtr(a2))
	if uint32(obj2.ObjClass)&0x400000 == 0 {
		a2a := int32(nox_float2int(C.float(float32(float64(obj2.CollideP1.X) * 0.043478262))))
		v2 := int32(nox_float2int(C.float(float32(float64(obj2.CollideP1.Y) * 0.043478262))))
		v3 := int32(nox_float2int(C.float(float32(float64(obj2.CollideP2.X) * 0.043478262))))
		v4 := int32(nox_float2int(C.float(float32(float64(obj2.CollideP2.Y) * 0.043478262))))
		var a1 C.int2
		for i := v2; i <= v4; i++ {
			a1.field_4 = C.int(i)
			for v6 := a2a; v6 <= v3; v6++ {
				a1.field_0 = C.int(v6)
				if C.sub_54FFC0(&a1, a2) != 0 {
					C.sub_548100(&a1, a2)
				}
			}
		}
	}
}

//export sub_550380
func sub_550380(a1, a2 C.int, a3 *C.float2) C.int {
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	v4 := float64(obj2.NewPos.X - float32(a3.field_0))
	v5 := float64(obj2.NewPos.Y - float32(a3.field_4))
	v15 := float32(v5)
	v6 := math.Sqrt(v5*float64(v15) + v4*v4)
	v14 := float32(v6)
	if v6 == 0.0 {
		v14 = 0.0099999998
	}
	if float64(v14) >= float64(obj2.Shape.Circle.R) {
		return 0
	}
	var v13 C.float2
	v13.field_0 = C.float(float32(v4 / float64(v14)))
	v7 := float64(v15) / float64(v14)
	v13.field_4 = C.float(float32(v7))
	v8 := -v7*float64(obj2.VelVec.Y) + -float64(v13.field_0)*float64(obj2.VelVec.X)
	v16 := float32(v8)
	if v8 > 0.0 && sub_550480(a2) == 0 {
		obj2.VelVec.X = float32(float64(v16)*float64(v13.field_0) + float64(obj2.VelVec.X))
		obj2.VelVec.Y = float32(float64(v16)*float64(v13.field_4) + float64(obj2.VelVec.Y))
	}
	v9 := float64(obj2.Shape.Circle.R-v14) * float64(math.Float32frombits(uint32(C.dword_587000_292492)))
	v12 := float32(v9 * float64(v13.field_4))
	v11 := float32(v9 * float64(v13.field_0))
	sub_548600((*nox_object_t)(p2), C.float(v11), C.float(v12))
	nox_xxx_collSysAddCollision_548630(a2, 0, &v13)
	return 1
}

//export sub_5504B0
func sub_5504B0(a2 C.int) {
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if uint32(obj2.ObjClass)&0x400000 == 0 {
		a2a := int32(nox_float2int(C.float(float32(float64(obj2.CollideP1.X) * 0.043478262))))
		v2 := int32(nox_float2int(C.float(float32(float64(obj2.CollideP1.Y) * 0.043478262))))
		v3 := int32(nox_float2int(C.float(float32(float64(obj2.CollideP2.X) * 0.043478262))))
		v4 := int32(nox_float2int(C.float(float32(float64(obj2.CollideP2.Y) * 0.043478262))))
		var a1 C.int2
		for i := v2; i <= v4; i++ {
			a1.field_4 = C.int(i)
			for v6 := a2a; v6 <= v3; v6++ {
				a1.field_0 = C.int(v6)
				if C.sub_550580(&a1, (*C.float)(p2)) != 0 {
					C.sub_548100(&a1, a2)
				}
			}
		}
	}
}
