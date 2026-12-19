package legacy

/*
#include <string.h>
#include "common/fs/nox_fs.h"
#include "GAME1.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME5_2.h"
#include "server__script__script.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mobGenUpdate339 struct {
	_       [48]byte
	Event48 uint32
}

//export sub_4E22A0
func sub_4E22A0(a1, a2, a3, a4 C.int, a5 C.float, a6 C.int) C.int {
	p1 := intPtr(a1)
	var i uintptr
	for i = uintptr(unsafe.Pointer(AsObjectP(p1).InvFirstItem)); i != 0; i = uintptr(unsafe.Pointer(AsObjectP(unsafe.Pointer(i)).InvNextItem)) {
		pi := unsafe.Pointer(i)
		if (*[5]uint32)(pi)[4]&0x100 != 0 && uint32(a4)&(*[5]uint32)(pi)[3] != 0 {
			break
		}
	}
	v7 := a3
	if v7 == 0 {
		v7 = a2
	}
	nox_xxx_playerDamageWeapon_4E1560(C.int(i), a1, a2, v7, a5, a6)
	if uint32(AsObjectP(unsafe.Pointer(i)).ObjFlags)&0x20 == 0 {
		return 0
	}
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 13)
	} else {
		C.nox_xxx_monsterPopAction_50A160((*C.nox_object_t)(p1))
	}
	return 1
}

//export sub_4E23C0
func sub_4E23C0(a1, a2, a3, a4, a5 C.int) C.int {
	p1 := intPtr(a1)
	s := GetServer().S()
	if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 23) != 0 {
		if uint8(s.Frame())&3 == 0 {
			nox_xxx_aud_501960(71, (*C.nox_object_t)(p1), 0, 0)
		}
		return 1
	}
	if a2 != 0 {
		a3a, freeA3a := alloc.New(C.float2{})
		defer freeA3a()
		if a3 == 0 {
			p2 := intPtr(a2)
			a3a.field_0 = C.float((*[20]float32)(p2)[18])
			a3a.field_4 = C.float((*[20]float32)(p2)[19])
		} else {
			p3 := intPtr(a3)
			a3a.field_0 = C.float((*[20]float32)(p3)[18])
			a3a.field_4 = C.float((*[20]float32)(p3)[19])
		}
		if C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)), C.int(int16(uint16(AsObjectP(p1).Direction1))), a3a)&1 != 0 {
			v8 := AsObjectP(p1).UpdateData
			if C.nox_xxx_mobActionGet_50A020(a1) == 21 && uint32((*[482]uint8)(v8)[481]) > uint32((*[482]uint8)(v8)[480]>>1) {
				nox_xxx_aud_501960(878, (*C.nox_object_t)(p1), 0, 0)
				return 1
			}
		}
	}
	return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5)
}

//export sub_4E24B0
func sub_4E24B0(a1, a2, a3, a4, a5 C.int) C.int {
	return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5)
}

//export sub_4E24E0
func sub_4E24E0(a1, a2, a3, a4, a5 C.int) C.int {
	v5 := a4
	if a5 == 9 || a5 == 17 {
		v5 = 2 * a4
	}
	return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, v5, a5)
}

//export nox_xxx_damageFlammable_4E2520
func nox_xxx_damageFlammable_4E2520(a1, a2, a3, a4, a5 C.int) C.int {
	v5 := a4
	if a5 == 1 || a5 == 12 || a5 == 7 {
		v5 = 9999999
	}
	return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, v5, a5)
}

//export nox_xxx_damageBlackPowder_4E2560
func nox_xxx_damageBlackPowder_4E2560(a1, a2, a3, a4, a5 C.int) C.int {
	if a5 != 1 && a5 != 12 && a5 != 2 && a5 != 0 {
		return 0
	}
	return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, 999999, a5)
}

//export nox_xxx_damageMonsterGen_4E27D0
func nox_xxx_damageMonsterGen_4E27D0(a1, a2, a3, a4, a5 C.int) C.int {
	p1 := intPtr(a1)
	s := GetServer().S()
	v5 := AsObjectP(p1).UpdateData
	if uint32(AsObjectP(p1).ObjFlags)&0x8020 != 0 {
		return 0
	}
	if s.Frame()-AsObjectP(p1).Frame134 > 0x14 || s.Frame()%0x1E == 0 {
		if a3 != 0 {
			p3 := intPtr(a3)
			a1a, freeA1a := alloc.New(C.float2{})
			defer freeA1a()
			a1a.field_0 = C.float(float32(float64(AsObjectP(p3).PosVec.X-AsObjectP(p1).PosVec.X) + 0.0099999998))
			a1a.field_4 = C.float(float32(float64(AsObjectP(p3).PosVec.Y-AsObjectP(p1).PosVec.Y) + 0.0099999998))
			C.nox_xxx_utilNormalizeVector_509F20(a1a)
			a1a.field_0 = C.float(float32(float64(a1a.field_0)*22.0 + float64(AsObjectP(p1).PosVec.X)))
			a1a.field_4 = C.float(float32(float64(a1a.field_4)*22.0 + float64(AsObjectP(p1).PosVec.Y)))
			C.sub_523150(C.char(-16), 26, &a1a.field_0)
		} else {
			C.sub_523150(C.char(-16), 26, (*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec.X)))
		}
		nox_xxx_aud_501960(1001, (*C.nox_object_t)(p1), 0, 0)
	}
	v7 := int32(uint16(nox_xxx_unitGetHP_4EE780((*C.nox_object_t)(p1))))
	v17 := nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5)
	if int32(uint16(nox_xxx_unitGetHP_4EE780((*C.nox_object_t)(p1)))) < v7 {
		C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*mobGenUpdate339)(v5).Event48), intPtr(a2), p1, 23)
	}
	v8 := uint32(AsObjectP(p1).ObjFlags)
	if v8&0x8000 == 0 && v8&0x20 == 0 {
		v9 := unsafe.Pointer(AsObjectP(p1).HealthData)
		v10 := int32(*(*uint16)(v9))
		v14 := float32(float64((*[3]uint16)(v9)[2]) * 0.333)
		if v10 > int32(nox_float2int(C.float(v14))) {
			v15 := float32(float64(AsObjectP(p1).HealthData.Max) * 0.66600001)
			if v10 <= int32(nox_float2int(C.float(v15))) {
				if AsObjectP(p1).Field5&0x100 == 0 {
					nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(p1), 0x100)
				}
			}
		} else {
			if AsObjectP(p1).Field5&0x100 != 0 {
				nox_xxx_unitUnsetXStatus_4E4780((*nox_object_t)(p1), 256)
			}
			if AsObjectP(p1).Field5&0x200 == 0 {
				nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(p1), 0x200)
			}
		}
	}
	return v17
}

//export sub_4E3DD0
func sub_4E3DD0() C.short {
	s := GetServer().S()
	v21 := float32(s.Balance.Float("GeneratorMaxHealth"))
	v23 := uint16(nox_float2int(C.float(v21)))
	if memmap.Uint32(0x5D4594, 1563932) == 0 {
		*memmap.PtrFloat32(0x5D4594, 1563908) = float32(s.Balance.Float("PlayerDamageDiffInit"))
		*memmap.PtrFloat32(0x5D4594, 1563916) = float32(s.Balance.Float("SystemHealthDiffInit"))
		*memmap.PtrFloat32(0x5D4594, 1563920) = float32(s.Balance.Float("PlayerDamageDiffCoeff"))
		*memmap.PtrFloat32(0x5D4594, 1563924) = float32(s.Balance.Float("SystemHealthDiffCoeff"))
		*memmap.PtrUint32(0x5D4594, 1563932) = 1
	}
	v19 := float32((float64(sub_4E3CA0())-1.0)*float64(memmap.Float32(0x5D4594, 1563920)) + float64(memmap.Float32(0x5D4594, 1563908)))
	sub_4E4080(C.float(v19))
	v20 := float32((float64(sub_4E3CA0())-1.0)*float64(memmap.Float32(0x5D4594, 1563924)) + float64(memmap.Float32(0x5D4594, 1563916)))
	C.sub_4E40C0(C.float(v20))
	v0p := nox_server_getFirstObject_4DA790()
	v0 := uint32(uintptr(unsafe.Pointer(v0p)))
	v1 := v0p
	for v1 != nil {
		v2 := nox_server_getNextObject_4DA7A0(v1)
		p1 := unsafe.Pointer(v1)
		v0 = uint32(AsObjectP(p1).ObjClass)
		if v0&0x20000 != 0 && uint32(AsObjectP(p1).ObjFlags)&0x8000 == 0 {
			hpPtr := unsafe.Pointer(AsObjectP(p1).HealthData)
			v0 = uint32(uintptr(hpPtr))
			v4 := (*[3]uint16)(hpPtr)[2]
			if v4 != 0 {
				cur := *(*uint16)(hpPtr)
				v0 = (v0 & 0xFFFF0000) | uint32(cur)
				if cur != 0 && cur == v4 {
					v5 := nox_xxx_objectTypeByIndHealthData(int(AsObjectP(p1).TypeInd))
					v15 := float32(float64(C.sub_4E40F0()) * float64((*[3]uint16)(v5)[2]))
					v6 := uint16(nox_float2int16_abs(C.float(v15)))
					v16 := float32(float64(C.sub_4E40F0()) * float64(*(*uint16)(v5)))
					v7 := uint16(nox_float2int16_abs(C.float(v16)))
					if v7 == 0 {
						v7 = 1
					}
					if v6 == 0 {
						v6 = 1
					}
					if v7 > v23 {
						v7 = v23
					}
					if v6 > v23 {
						v6 = v23
					}
					v0 = (v0 & 0xFFFF0000) | uint32(uint16(nox_xxx_unitSetHP_4E4560((*nox_object_t)(p1), C.ushort(v7))))
					AsObjectP(p1).HealthData.Max = v6
				}
			}
		} else if v0&2 != 0 {
			v0 = uint32(AsObjectP(p1).ObjFlags)
			if v0&0x8000 == 0 {
				hpPtr := unsafe.Pointer(AsObjectP(p1).HealthData)
				v0 = uint32(uintptr(hpPtr))
				v8 := (*[3]uint16)(hpPtr)[2]
				if v8 != 0 {
					cur := *(*uint16)(hpPtr)
					v0 = (v0 & 0xFFFF0000) | uint32(cur)
					if cur != 0 && cur == v8 {
						v0a := nox_xxx_objectTypeByIndHealthData(int(AsObjectP(p1).TypeInd))
						v9 := AsObjectP(p1).UpdateData
						v10 := unsafe.Pointer(asMonsterUpdate(v9).MonsterDef)
						var baseHP uint16
						if v10 != nil {
							baseHP = (*[37]uint16)(v10)[36]
						} else {
							baseHP = (*[3]uint16)(v0a)[2]
						}
						v0 = (v0 & 0xFFFF0000) | uint32(baseHP)
						if int8(uint8(asMonsterUpdate(v9).StatusFlags)) >= 0 {
							v22 := float64(baseHP)
							v17 := float32(float64(C.sub_4E40F0()) * v22)
							v11 := uint16(nox_float2int16_abs(C.float(v17)))
							v18 := float32(float64(C.sub_4E40F0()) * v22)
							v12 := uint16(nox_float2int16_abs(C.float(v18)))
							if v12 == 0 {
								v12 = 1
							}
							if v11 == 0 {
								v11 = 1
							}
							nox_xxx_unitSetHP_4E4560((*nox_object_t)(p1), C.ushort(v12))
							AsObjectP(p1).HealthData.Max = v11
							curHP := *(*uint16)(unsafe.Pointer(AsObjectP(p1).HealthData))
							for k := 0; k < 32; k++ {
								asMonsterUpdate(v9).HealthGraph103[k] = curHP
							}
							v0 = uint32(uintptr(unsafe.Pointer(&(*server.MonsterUpdateData)(v9).Field119)))
						}
					}
				}
			}
		}
		v1 = v2
	}
	return C.short(int16(v0))
}

//export sub_4E41B0
func sub_4E41B0(a1 *C.char) C.int {
	v1 := C.nox_fs_open_text(a1)
	if v1 == nil {
		return 0
	}
	buf := (*C.char)(memmap.PtrOff(0x5D4594, 1563936))
	delim, freeDelim := alloc.CString("\r\t\n")
	defer freeDelim()
	banned, freeBanned := alloc.CString("[Banned Users]")
	defer freeBanned()
	allowed, freeAllowed := alloc.CString("[Allowed Users]")
	defer freeAllowed()
	for {
		for {
			for {
				if !bool(C.nox_fs_fgets(v1, buf, 1024)) {
					C.nox_fs_close(v1)
					return 1
				}
				if C.strtok(buf, (*C.char)(unsafe.Pointer(delim))) != nil {
					break
				}
			}
			if C.strcmp(buf, (*C.char)(unsafe.Pointer(banned))) != 0 {
				break
			}
			if sub_4E42C0(v1) == 0 {
				C.nox_fs_close(v1)
				return 0
			}
		}
		if C.strcmp(buf, (*C.char)(unsafe.Pointer(allowed))) == 0 && sub_4E4390(v1) == 0 {
			C.nox_fs_close(v1)
			return 0
		}
	}
}

//export sub_4E42C0
func sub_4E42C0(a1 *C.FILE) C.int {
	buf := (*C.char)(memmap.PtrOff(0x5D4594, 1563936))
	delim, freeDelim := alloc.CString("\r\t\n")
	defer freeDelim()
	zeroStr, freeZero := alloc.CString("0")
	defer freeZero()
	v4, freeV4 := alloc.New([26]C.wchar2_t{})
	defer freeV4()
	for {
		if !bool(C.nox_fs_fgets(a1, buf, 1024)) {
			return 1
		}
		v1 := C.strtok(buf, (*C.char)(unsafe.Pointer(delim)))
		if v1 == nil {
			return 1
		}
		g339_swprintf_S(&v4[0], v1)
		if !bool(C.nox_fs_fgets(a1, buf, 1024)) {
			return 1
		}
		v2 := C.strtok(buf, (*C.char)(unsafe.Pointer(delim)))
		if v2 == nil {
			return 0
		}
		if C.strcmp(v2, (*C.char)(unsafe.Pointer(zeroStr))) == 0 {
			sub_416770(0, &v4[0], nil)
		} else {
			sub_416770(0, &v4[0], v2)
		}
	}
}

//export sub_4E4390
func sub_4E4390(a1 *C.FILE) C.int {
	buf := (*C.char)(memmap.PtrOff(0x5D4594, 1563936))
	delim, freeDelim := alloc.CString("\r\t\n")
	defer freeDelim()
	v3, freeV3 := alloc.New([26]C.wchar2_t{})
	defer freeV3()
	for bool(C.nox_fs_fgets(a1, buf, 1024)) {
		v1 := C.strtok(buf, (*C.char)(unsafe.Pointer(delim)))
		if v1 == nil {
			break
		}
		g339_swprintf_S(&v3[0], v1)
		sub_4168A0(&v3[0])
	}
	return 1
}

//export sub_4E43F0
func sub_4E43F0(a1 *C.char) *C.FILE {
	v2 := C.nox_fs_create_text(a1)
	if v2 == nil {
		return nil
	}
	fmtSN, freeFmtSN := alloc.CString("%s\n")
	defer freeFmtSN()
	fmtWSN, freeFmtWSN := alloc.CString("%S\n")
	defer freeFmtWSN()
	fmtNSN, freeFmtNSN := alloc.CString("\n%s\n")
	defer freeFmtNSN()
	zeroN, freeZeroN := alloc.CString("0\n")
	defer freeZeroN()

	g339_fprintf_s(v2, (*C.char)(unsafe.Pointer(fmtSN)), (*C.char)(memmap.PtrOff(0x587000, 202212)))
	for i := sub_416900(); i != nil; i = C.sub_416910(i) {
		if i.until == 0 {
			g339_fprintf_S(v2, (*C.char)(unsafe.Pointer(fmtWSN)), &i.name[0])
			if i.serial[0] != 0 {
				g339_fprintf_s(v2, (*C.char)(unsafe.Pointer(fmtSN)), &i.serial[0])
			} else {
				g339_fprintf_0(v2, (*C.char)(unsafe.Pointer(zeroN)))
			}
		}
	}
	g339_fprintf_s(v2, (*C.char)(unsafe.Pointer(fmtNSN)), (*C.char)(memmap.PtrOff(0x587000, 202228)))
	for j := C.sub_4168E0(); j != nil; j = C.sub_4168F0(j) {
		g339_fprintf_S(v2, (*C.char)(unsafe.Pointer(fmtWSN)), &j.name[0])
	}
	C.nox_fs_close(v2)
	return (*C.FILE)(unsafe.Pointer(uintptr(1)))
}

//export nox_xxx_unitSetHP_4E4560
func nox_xxx_unitSetHP_4E4560(obj *nox_object_t, amount C.ushort) C.int {
	p := unsafe.Pointer(obj)
	healthData := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).HealthData))))
	if healthData != 0 {
		nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p))
		other := unsafe.Pointer(AsObjectP(p).InvHolder)
		if other != nil && uint8(AsObjectP(other).ObjClass)&4 != 0 {
			nox_xxx_protect_56FC50(C.int(asPlayerUpdate(AsObjectP(other).UpdateData).Player.Prot4632), obj)
		}
		*(*uint16)(unsafe.Pointer(AsObjectP(p).HealthData)) = uint16(amount)
		if uint8(AsObjectP(p).ObjClass)&4 != 0 {
			nox_xxx_protectPlayerHPMana_56F870(C.int(asPlayerUpdate(AsObjectP(p).UpdateData).Player.ProtUnitHPCur), amount)
		}
		unitFlags := uint32(AsObjectP(p).ObjClass)
		if unitFlags&2 != 0 && uint8(AsObjectP(p).ObjSubClass)&0x80 != 0 {
			if unitFlags&0x20400004 != 0 {
				for k := 0; k < 32; k++ {
					v7 := AsObjectP(p).Field140[k]
					AsObjectP(p).Field140[k] = (v7 & 0xFFFFF000) | 0x20000
				}
			} else {
				v8 := sub_4E4C90(obj, 2)
				sub_4E4500((*C.nox_object_t)(p), 0x20000, 2, C.int(v8))
			}
		}
		healthData = int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p).InvHolder))))
		if healthData != 0 {
			hp := intPtr(C.int(healthData))
			if uint8(AsObjectP(hp).ObjClass)&4 != 0 {
				healthData = int32(C.nox_xxx_protect_56FBF0(C.int(asPlayerUpdate(AsObjectP(hp).UpdateData).Player.Prot4632), (*C.nox_object_t)(p)))
			}
		}
	}
	return C.int(healthData)
}

//export nox_xxx_setUnitBuffFlags_4E48F0
func nox_xxx_setUnitBuffFlags_4E48F0(a1, a2 C.int) *C.int {
	p1 := intPtr(a1)
	nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p1))
	v2 := uint8(AsObjectP(p1).ObjClass)
	AsObjectP(p1).Buffs = uint32(a2)
	if v2&4 != 0 {
		C.nox_xxx_playerResetProtectionCRC_56F7D0(C.int(asPlayerUpdate(AsObjectP(p1).UpdateData).Player.ProtUnitBuffs), a2)
	}
	if uint32(AsObjectP(p1).ObjClass)&0x20400004 != 0 {
		for k := 0; k < 32; k++ {
			v5 := AsObjectP(p1).Field140[k]
			AsObjectP(p1).Field140[k] = 0x800000 | (v5 & 0xFFFFF000)
		}
		return (*C.int)(unsafe.Pointer(&AsObjectP(p1).Init))
	}
	v6 := sub_4E4C90((*nox_object_t)(p1), 0x80)
	return sub_4E4500((*C.nox_object_t)(p1), 0x800000, 128, C.int(v6))
}

func g339_swprintf_S(dst *C.wchar2_t, src *C.char) {
	noxSwprintfG(unsafe.Pointer(dst), "%S", src)
}

func g339_fprintf_s(f *C.FILE, fmt *C.char, s *C.char) {
	nox_fs_fprintf(f, fmt, s)
}

func g339_fprintf_S(f *C.FILE, fmt *C.char, s *C.wchar2_t) {
	nox_fs_fprintf(f, fmt, s)
}

func g339_fprintf_0(f *C.FILE, s *C.char) {
	nox_fs_fprintf(f, "%s", s)
}
