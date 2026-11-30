package legacy

/*
#include <stdlib.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__system__parsecmd.h"
#include "common__object__armrlook.h"
#include "common__object__weaplook.h"
#include "common__system__team.h"
#include "client__gui__servopts__playrlst.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"
#include "common__binfile.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "common__strman.h"
#include "client__gui__window.h"
#include "client__io__win95__focus.h"
#include "input_common.h"

extern uint32_t dword_5d4594_527656;
extern uint32_t dword_5d4594_526276;
extern uint32_t dword_5d4594_251744;
extern uint32_t dword_5d4594_371692;
extern unsigned int nox_player_netCode_85319C;

static void c290_qsort_memdump(void* base, size_t nmemb) {
	qsort(base, nmemb, 0x54u, (int (*)(const void*, const void*))sub_413F60);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_410390
func sub_410390(a1 C.int, a2 C.int, a3 C.int) *C.uint32_t {
	v3 := (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_wall_4105E0(a2, a3)))
	var result *C.uint32_t
	if v3 == nil {
		result = (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_wallCreateAt_410250(a2, a3)))
		v3 = result
		if v3 == nil {
			return nil
		}
	}
	p1 := uintptr(uint32(a1))
	p3 := unsafe.Pointer(v3)
	var v7 C.int2
	v7.field_0 = *(*C.int)(unsafe.Pointer(p1 + 12))
	v7.field_4 = *(*C.int)(unsafe.Pointer(p1 + 16))
	*(*uint32)(unsafe.Add(p3, 8*4)) = uint32(a1)
	*(*uint8)(unsafe.Add(p3, 4)) |= 0x10
	poly := unsafe.Pointer(C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v7, 0))
	if poly == nil {
		poly = unsafe.Pointer(C.sub_421990(&v7, 10.0, 0))
	}
	if poly != nil {
		*(*uint8)(unsafe.Add(p3, 8)) = *(*uint8)(unsafe.Add(poly, 130))
	} else {
		*(*uint8)(unsafe.Add(p3, 8)) = 1
	}
	return (*C.uint32_t)(poly)
}

//export sub_413920
func sub_413920() C.int {
	C.sub_42EBB0(1, unsafe.Pointer(C.sub_413900), 0, internCStr("Pause"))
	C.sub_42EBB0(2, unsafe.Pointer(C.sub_4138E0), 0, internCStr("Pause"))
	C.dword_5d4594_251744 = 0
	return 1
}

//export nox_xxx_gameLoopMemDump_413E30
func nox_xxx_gameLoopMemDump_413E30() {
	v0 := 0
	for off := uintptr(252364); off < 338380; off += 84 {
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	for v3 := uintptr(memmap.Uint32(0x5D4594, 338304)); v3 != 0; v3 = *(*uintptr)(unsafe.Pointer(v3 + 4)) {
		name := alloc.GoString((*byte)(unsafe.Pointer(v3 + 20)))
		v4 := 0
		for v4 < v0 {
			existing := alloc.GoString((*byte)(memmap.PtrOff(0x5D4594, uintptr(252284+84*v4))))
			if existing == name {
				*memmap.PtrUint32(0x5D4594, uintptr(252364+84*v4)) += *(*uint32)(unsafe.Pointer(v3 + 16))
				break
			}
			v4++
		}
		if v4 == v0 {
			*memmap.PtrUint32(0x5D4594, uintptr(252364+84*v4)) = *(*uint32)(unsafe.Pointer(v3 + 16))
			alloc.StrCopy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, uintptr(252284+84*v4))), 80), name)
			v0++
		}
	}
	C.c290_qsort_memdump(memmap.PtrOff(0x5D4594, 252284), C.size_t(v0))
}

//export nox_thing_read_audio_415660
func nox_thing_read_audio_415660(a1p *C.nox_memfile, a2 *C.char) C.int {
	p1 := unsafe.Pointer(a1p)
	v3 := *(*uintptr)(unsafe.Add(p1, 8))
	v4 := int(*(*int32)(unsafe.Pointer(v3)))
	*(*uintptr)(unsafe.Add(p1, 8)) = v3 + 4
	if v4 <= 0 {
		return 1
	}
	for v2 := 0; v2 < v4; v2++ {
		if C.sub_452BD0(C.int(uintptr(p1)), a2) == 0 {
			return 0
		}
	}
	return 1
}

//export sub_415960
func sub_415960(a1 *C.wchar2_t) C.int {
	if memmap.Uint32(0x587000, 33392) == 0 {
		return 0
	}
	for v1 := 0; ; v1++ {
		w := *(**C.wchar2_t)(memmap.PtrOff(0x587000, uintptr(33392+12*v1)))
		if C._nox_wcsicmp(a1, w) == 0 {
			return C.int(memmap.Uint32(0x587000, uintptr(33400+12*v1)))
		}
		if memmap.Uint32(0x587000, uintptr(33392+12*(v1+1))) == 0 {
			return 0
		}
	}
}

//export sub_415DA0
func sub_415DA0(a1 *C.wchar2_t) C.int {
	if memmap.Uint32(0x587000, 35496) == 0 {
		return 0
	}
	for v1 := 0; ; v1++ {
		w := *(**C.wchar2_t)(memmap.PtrOff(0x587000, uintptr(35496+12*v1)))
		if C._nox_wcsicmp(a1, w) == 0 {
			return C.int(memmap.Uint32(0x587000, uintptr(35504+12*v1)))
		}
		if memmap.Uint32(0x587000, uintptr(35496+12*(v1+1))) == 0 {
			return 0
		}
	}
}

//export sub_4161E0
func sub_4161E0() C.int {
	v15Buf, freeV15 := alloc.Malloc(20)
	defer freeV15()
	v11Buf, freeV11 := alloc.Malloc(4)
	defer freeV11()
	v15 := unsafe.Slice((*uint32)(v15Buf), 5)
	v11 := unsafe.Slice((*byte)(v11Buf), 4)

	C.sub_454040((*C.uint32_t)(v15Buf))
	C.sub_4536B0((*C.uint32_t)(v11Buf))
	v12 := uint32(C.sub_453710())
	v0 := int(C.nox_common_playerInfoCount_416F40())
	v1 := int(C.nox_xxx_servGetPlrLimit_409FA0())
	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		v0--
		v1--
	}
	if memmap.Uint8(0x5D4594, 371516+103) != uint8(v0) {
		*memmap.PtrUint8(0x5D4594, 371516+103) = uint8(v0)
		C.dword_5d4594_371692 = 1
	}
	if memmap.Uint8(0x5D4594, 371516+104) != uint8(v1) {
		*memmap.PtrUint8(0x5D4594, 371516+104) = uint8(v1)
		C.dword_5d4594_371692 = 1
	}
	if (memmap.Uint8(0x5D4594, 371516+102) & 0xEF) != uint8(sub_43BE50_get_video_mode_id()) {
		v2 := uint8(sub_43BE50_get_video_mode_id())
		C.dword_5d4594_371692 = 1
		*memmap.PtrUint8(0x5D4594, 371516+102) = (memmap.Uint8(0x5D4594, 371516+102) & 0x80) | v2
	}
	v3 := uint16(C.nox_common_gameFlags_getVal_40A5B0())
	v4 := memmap.Uint16(0x5D4594, 371380+52)
	if ((v4 ^ v3) & 0xFFF0) != 0 {
		*memmap.PtrUint16(0x5D4594, 371380+52) = uint16(C.nox_common_gameFlags_getVal_40A5B0())
		v4 = memmap.Uint16(0x5D4594, 371380+52)
		C.dword_5d4594_371692 = 1
	}
	if memmap.Uint16(0x5D4594, 371380+54) != uint16(C.nox_xxx_servGamedataGet_40A020(C.short(v4))) {
		*memmap.PtrUint16(0x5D4594, 371380+54) = uint16(C.nox_xxx_servGamedataGet_40A020(C.short(memmap.Int16(0x5D4594, 371380+52))))
		C.dword_5d4594_371692 = 1
	}
	if memmap.Uint8(0x5D4594, 371380+56) != uint8(C.sub_40A180(C.short(memmap.Int16(0x5D4594, 371380+52)))) {
		*memmap.PtrUint8(0x5D4594, 371380+56) = uint8(C.sub_40A180(C.short(memmap.Int16(0x5D4594, 371380+52))))
		C.dword_5d4594_371692 = 1
	}
	curSrv := alloc.GoStringS(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380+9)), 15))
	newSrv := alloc.GoString((*byte)(unsafe.Pointer(C.nox_xxx_serverOptionsGetServername_40A4C0())))
	if len(newSrv) > 15 {
		newSrv = newSrv[:15]
	}
	if curSrv != newSrv {
		dst := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380+9)), 15)
		clear(dst)
		copy(dst, newSrv)
		C.dword_5d4594_371692 = 1
	}
	curMap := alloc.GoStringS(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380)), 12))
	newMap := alloc.GoString((*byte)(unsafe.Pointer(C.nox_xxx_mapGetMapName_409B40())))
	if len(newMap) > 12 {
		newMap = newMap[:12]
	}
	if curMap != newMap {
		dst := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380)), 12)
		clear(dst)
		copy(dst, newMap)
		C.dword_5d4594_371692 = 1
	}
	diffSpells := false
	for k := 0; k < 5; k++ {
		if memmap.Uint32(0x5D4594, uintptr(371380+24+4*k)) != v15[k] {
			diffSpells = true
			break
		}
	}
	if diffSpells {
		C.dword_5d4594_371692 = 1
		copy(unsafe.Slice((*uint32)(memmap.PtrOff(0x5D4594, 371380+24)), 5), v15)
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		return C.int(C.dword_5d4594_371692)
	}
	if memmap.Uint32(0x5D4594, 371380+48) != v12 {
		*memmap.PtrUint32(0x5D4594, 371380+48) = v12
		C.dword_5d4594_371692 = 1
	}
	diffWeap := false
	for k := 0; k < 4; k++ {
		if memmap.Uint8(0x5D4594, uintptr(371380+44+k)) != v11[k] {
			diffWeap = true
			break
		}
	}
	if !diffWeap {
		return C.int(C.dword_5d4594_371692)
	}
	*memmap.PtrUint32(0x5D4594, 371380+44) = *(*uint32)(v11Buf)
	C.dword_5d4594_371692 = 1
	return 1
}

//export sub_416690
func sub_416690() {}

//export sub_416770
func sub_416770(a1 C.int, a2 *C.wchar2_t, a3 *C.char) *C.int {
	v3 := (*C.nox_banned_user_t)(C.calloc(1, C.sizeof_nox_banned_user_t))
	C.sub_425770(unsafe.Pointer(v3))
	C.nox_wcscpy(&v3.name[0], a2)
	if a3 != nil {
		alloc.StrCopy(unsafe.Slice((*byte)(unsafe.Pointer(&v3.serial[0])), len(v3.serial)), alloc.GoString((*byte)(unsafe.Pointer(a3))))
	} else {
		v3.serial[0] = 0
	}
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 371500)), &v3.list)
	if a1 != 0 {
		v3.until = C.uint64_t(uint64(60000*int(a1)) + uint64(nox_platform_get_ticks()))
	} else {
		v3.until = 0
	}
	return C.sub_455800()
}

//export sub_4168A0
func sub_4168A0(a1 *C.wchar2_t) *C.int {
	v1 := (*C.nox_allowed_user_t)(C.calloc(1, C.sizeof_nox_allowed_user_t))
	C.sub_425770(unsafe.Pointer(v1))
	C.nox_wcscpy(&v1.name[0], a1)
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 371364)), &v1.list)
	return C.sub_455800()
}

//export sub_416920
func sub_416920() C.int {
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 371364)))
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 371500)))
	return C.sub_4E41B0((*C.char)(memmap.PtrOff(0x587000, 54280)))
}

//export sub_416950
func sub_416950() *C.nox_banned_user_t {
	C.sub_4E43F0(internCStr("ban.txt"))
	for v0 := C.sub_4168E0(); v0 != nil; {
		v1 := C.sub_4168F0(v0)
		C.nox_common_list_remove_425920(unsafe.Pointer(v0))
		C.free(unsafe.Pointer(v0))
		v0 = v1
	}
	result := C.sub_416900()
	for v3 := result; v3 != nil; {
		v4 := C.sub_416910(v3)
		C.nox_common_list_remove_425920(unsafe.Pointer(v3))
		C.free(unsafe.Pointer(v3))
		v3 = v4
	}
	return result
}

//export nox_xxx_playerByName_4170D0
func nox_xxx_playerByName_4170D0(a1 *C.wchar2_t) *C.char {
	if a1 == nil {
		return nil
	}
	for v1 := C.nox_common_playerInfoGetFirst_416EA0(); v1 != nil; v1 = C.nox_common_playerInfoGetNext_416EE0(v1) {
		if C._nox_wcsicmp((*C.wchar2_t)(unsafe.Add(unsafe.Pointer(v1), 2352*2)), a1) == 0 {
			return (*C.char)(unsafe.Pointer(v1))
		}
	}
	return nil
}

//export nox_xxx_cliPlayerRespawn_417680
func nox_xxx_cliPlayerRespawn_417680(a1 C.int, a2 C.char) {
	v2 := uintptr(uint32(a1))
	if v2 == 0 {
		return
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		*(*uint32)(unsafe.Pointer(v2 + 4)) = 0
	}
	for i := 0; i < 27; i++ {
		off := v2 + 2328 + uintptr(i*24)
		*(*uint32)(unsafe.Pointer(off - 4)) = 0
		*(*uint32)(unsafe.Pointer(off)) = 0
		*(*uint32)(unsafe.Pointer(off + 4)) = 0
		*(*uint32)(unsafe.Pointer(off + 8)) = 0
		*(*uint32)(unsafe.Pointer(off + 12)) = 0
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		*(*uint32)(unsafe.Pointer(v2)) = 0
	}
	for i := 0; i < 26; i++ {
		off := v2 + 2976 + uintptr(i*24)
		*(*uint32)(unsafe.Pointer(off - 4)) = 0
		*(*uint32)(unsafe.Pointer(off)) = 0
		*(*uint32)(unsafe.Pointer(off + 4)) = 0
		*(*uint32)(unsafe.Pointer(off + 8)) = 0
		*(*uint32)(unsafe.Pointer(off + 12)) = 0
	}
	v9 := C.nox_xxx_modifGetIdByName_413290(internCStr("UserColor1"))
	v10 := unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v9))
	if v10 == nil {
		return
	}
	baseColorID := *(*uint32)(unsafe.Add(v10, 4))
	modBuf, freeMod := alloc.Malloc(4)
	defer freeMod()
	mb := unsafe.Slice((*uint8)(modBuf), 4)
	netCode := C.int(*(*uint32)(unsafe.Pointer(v2 + 2060)))

	if *(*uint8)(unsafe.Pointer(v2 + 2251)) != 0 || bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		mb[0] = 0xFF
		v11 := unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(C.int(baseColorID + uint32(*(*uint8)(unsafe.Pointer(v2 + 2269))))))
		v12 := uint32(*(*uint8)(unsafe.Pointer(v2 + 2270)))
		mb[1] = *(*uint8)(unsafe.Add(v11, 4))
		mb[2] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(C.int(baseColorID+v12))), 4))
		mb[3] = 0xFF
		if (a2 & 1) != 0 {
			C.nox_xxx_clientEquipWeaponArmor_417AA0(82, netCode, 1024, C.int(uintptr(modBuf)))
		}
	}
	mb[0] = 0xFF
	mb[1] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(C.int(baseColorID+uint32(*(*uint8)(unsafe.Pointer(v2+2268)))))), 4))
	mb[2] = 0xFF
	mb[3] = 0xFF
	if (a2 & 2) != 0 {
		C.nox_xxx_clientEquipWeaponArmor_417AA0(82, netCode, 4, C.int(uintptr(modBuf)))
	}
	mb[0] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(C.int(baseColorID+uint32(*(*uint8)(unsafe.Pointer(v2+2272)))))), 4))
	mb[1] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(C.int(baseColorID+uint32(*(*uint8)(unsafe.Pointer(v2+2271)))))), 4))
	mb[2] = 0xFF
	mb[3] = 0xFF
	if (a2 & 4) != 0 {
		C.nox_xxx_clientEquipWeaponArmor_417AA0(82, netCode, 1, C.int(uintptr(modBuf)))
	}
	pClass := *(*uint8)(unsafe.Pointer(v2 + 2251))
	*(*int32)(modBuf) = -1
	if pClass == 1 {
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (a2 & 8) != 0 {
				v16 := C.nox_xxx_modifGetIdByName_413290(internCStr("ArmorQuality1"))
				mb[0] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v16)), 4))
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 0x8000, C.int(uintptr(modBuf)))
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*(*int32)(modBuf) = -1
			v17 := C.nox_xxx_modifGetIdByName_413290(internCStr("Replenishment1"))
			mb[2] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v17)), 4))
			C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 0x10000, C.int(uintptr(modBuf)))
		} else if (a2 & 0x10) != 0 {
			C.nox_xxx_clientEquipWeaponArmor_417AA0(79, netCode, 0x4000, C.int(uintptr(modBuf)))
		}
	}
	if pClass == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (a2 & 0x20) != 0 {
				v18 := C.nox_xxx_modifGetIdByName_413290(internCStr("ArmorQuality1"))
				_ = C.nox_xxx_modifGetDescById_413330(v18)
				v19 := C.nox_xxx_modifGetIdByName_413290(internCStr("Material1"))
				mb[0] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v19)), 4))
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 256, C.int(uintptr(modBuf)))
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*(*int32)(modBuf) = -1
			C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 256, C.int(uintptr(modBuf)))
		} else {
			if (a2 & 0x40) != 0 {
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 512, C.int(uintptr(modBuf)))
			}
			if int8(a2) < 0 {
				C.nox_xxx_clientEquipWeaponArmor_417AA0(79, netCode, 0x1000000, C.int(uintptr(modBuf)))
			}
		}
	}
	if pClass == 2 {
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (a2 & 8) != 0 {
				v22 := C.nox_xxx_modifGetIdByName_413290(internCStr("ArmorQuality1"))
				mb[0] = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v22)), 4))
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 0x8000, C.int(uintptr(modBuf)))
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*(*int32)(modBuf) = -1
			C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 4, C.int(uintptr(modBuf)))
		}
	}
}

//export nox_xxx_mapInfoSetCapflag_417EA0
func nox_xxx_mapInfoSetCapflag_417EA0() C.int {
	v1 := C.int(bool2int(bool(sub_417EC0())))
	if v1 != 0 {
		C.sub_455A50(2)
	}
	return v1
}

//export sub_417EC0
func sub_417EC0() C.bool {
	C.dword_5d4594_526276 = 0
	for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
		if (*(*uint32)(unsafe.Add(unsafe.Pointer(i), 8)) & 0x10000000) != 0 {
			C.dword_5d4594_526276++
		}
	}
	if int32(C.dword_5d4594_526276) > 0 && !bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
		sub_4181F0(0)
	}
	return C.bool(int32(C.dword_5d4594_526276) > 0)
}

//export nox_xxx_mapInfoSetFlagball_417F30
func nox_xxx_mapInfoSetFlagball_417F30() C.char {
	if !bool(sub_417EC0()) {
		return 0
	}
	C.sub_455F60()
	return C.char(sub_417F50(0))
}

//export sub_417F50
func sub_417F50(a1 C.int) C.int {
	if C.dword_5d4594_527656 == 0 {
		C.dword_5d4594_527656 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0(internCStr("GameBallStart")))
	}
	v1 := 0
	for v2 := C.nox_server_getFirstObject_4DA790(); v2 != nil; v2 = C.nox_server_getNextObject_4DA7A0(v2) {
		if uint32(*(*uint16)(unsafe.Add(unsafe.Pointer(v2), 4))) == uint32(C.dword_5d4594_527656) {
			v1++
		}
	}
	if v1 == 0 {
		return 0
	}
	v3 := nox_common_randomInt_415FA0(0, v1-1)
	var v4 *C.nox_object_t
	for cur := C.nox_server_getFirstObject_4DA790(); cur != nil; cur = C.nox_server_getNextObject_4DA7A0(cur) {
		if uint32(*(*uint16)(unsafe.Add(unsafe.Pointer(cur), 4))) == uint32(C.dword_5d4594_527656) {
			if v3 == 0 {
				v4 = cur
				break
			}
			v3--
		}
	}
	if v4 == nil {
		return 0
	}
	v7 := C.nox_xxx_newObjectByTypeID_4E3810(internCStr("GameBall"))
	if v7 == nil {
		return 0
	}
	p7 := unsafe.Pointer(v7)
	v8 := *(*uintptr)(unsafe.Add(p7, 187*4))
	*(*uint64)(unsafe.Pointer(v8 + 8)) = uint64(nox_platform_get_ticks())
	v10 := C.nox_xxx_gamedataGetFloat_419D40(internCStr("FlagballPossDuration"))
	*(*uint32)(unsafe.Pointer(v8 + 20)) = uint32(C.nox_float2int(C.float(v10)))
	*(*float32)(unsafe.Pointer(v8 + 24)) = float32(C.nox_xxx_gamedataGetFloat_419D40(internCStr("FlagballResetVel")))
	C.nox_xxx_netMarkMinimapForAll_4174B0(C.int(uintptr(p7)), 1)
	C.nox_xxx_createAt_4DAA50(v7, nil, 0.0, 0.0)
	C.nox_xxx_unitClearOwner_4EC300(v7)
	C.sub_4EB9B0(C.int(uintptr(p7)), 0)
	C.sub_4E8290(0, 0)
	C.nox_xxx_unitMove_4E7010(v7, (*C.float2)(unsafe.Add(unsafe.Pointer(v4), 56)))
	*(*uint32)(unsafe.Add(p7, 20*4)) = 0
	*(*uint32)(unsafe.Add(p7, 21*4)) = 0
	*(*uint32)(unsafe.Add(p7, 22*4)) = 0
	*(*uint32)(unsafe.Add(p7, 25*4)) = 0
	if a1 != 0 {
		for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			ud := *(*uintptr)(unsafe.Add(unsafe.Pointer(i), 748))
			pl := *(*uintptr)(unsafe.Pointer(ud + 276))
			if *(*uint32)(unsafe.Pointer(pl + 3628)) == uint32(a1) {
				C.nox_xxx_playerCameraUnlock_4E6040(i)
				C.nox_xxx_playerCameraFollow_4E6060(i, v7)
			}
		}
		C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a1)))))
	}
	return 1
}

//export sub_4181F0
func sub_4181F0(a1 C.int) {
	if a1 != 0 {
		for i := C.nox_server_teamFirst_418B10(); i != nil; i = C.nox_server_teamNext_418B60(i) {
			C.sub_418D80(C.int(uintptr(unsafe.Pointer(i))))
		}
	}
	var v22 [32]uintptr
	v1 := 0
	for v4 := C.nox_common_playerInfoGetFirst_416EA0(); v4 != nil; v4 = C.nox_common_playerInfoGetNext_416EE0(v4) {
		p4 := unsafe.Pointer(v4)
		v5 := *(*uintptr)(unsafe.Add(p4, 514*4))
		if v5 != 0 && (*(*uint32)(unsafe.Add(p4, 515*4)) != uint32(C.nox_player_netCode_85319C) ||
			!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) {
			v6 := *(*uint32)(unsafe.Add(p4, 920*4))
			if ((v6&1) == 0 || (v6&0x20) != 0) && C.nox_xxx_servObjectHasTeam_419130(C.int(v5+48)) == 0 {
				v22[v1] = v5
				v1++
			}
		}
	}
	if v1 == 0 {
		return
	}
	if v1 > 1 {
		for k := 0; k < 50; k++ {
			i1 := nox_common_randomInt_415FA0(0, v1-1)
			i2 := nox_common_randomInt_415FA0(0, v1-1)
			v22[i1], v22[i2] = v22[i2], v22[i1]
		}
	}
	for k := 0; k < v1; k++ {
		v15 := v22[k]
		v16 := *(*uintptr)(unsafe.Pointer(v15 + 748))
		if C.sub_40A740() != 0 {
			v17 := *(*uintptr)(unsafe.Pointer(v16 + 276))
			tid := *(*uint32)(unsafe.Pointer(v17 + 2068))
			if tid != 0 {
				if t := C.nox_server_teamByXxx_418AE0(C.int(tid)); t != nil {
					C.nox_xxx_createAtImpl_4191D0(C.uchar(*(*uint8)(unsafe.Add(unsafe.Pointer(t), 57))), unsafe.Pointer(v15+48), 1, C.int(*(*uint32)(unsafe.Pointer(v15 + 36))), 0)
				}
			}
		} else {
			v18 := C.sub_4189D0()
			C.nox_xxx_createAtImpl_4191D0(C.uchar(*(*uint8)(unsafe.Add(unsafe.Pointer(v18), 57))), unsafe.Pointer(v15+48), 1, C.int(*(*uint32)(unsafe.Pointer(v15 + 36))), 1)
		}
	}
}

//export sub_418390
func sub_418390() C.int {
	if C.nox_xxx_getTeamCounter_417DD0() == 0 {
		return 0
	}
	C.nox_xxx_SetGameplayFlag_417D50(2)
	sub_4181F0(0)
	return 1
}

//export sub_4183C0
func sub_4183C0() C.int {
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		pi := unsafe.Pointer(i)
		v2 := *(*uintptr)(unsafe.Add(pi, 748))
		ok := v2 == 0
		if !ok {
			v3 := *(*uintptr)(unsafe.Pointer(v2 + 276))
			v4 := *(*uint32)(unsafe.Pointer(v3 + 3680))
			if (*(*uint32)(unsafe.Pointer(v3+2060)) != uint32(C.nox_player_netCode_85319C) ||
				!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) &&
				((v4&1) == 0 || (v4&0x20) != 0) {
				ok = true
			}
		}
		if ok {
			v5 := C.nox_xxx_getTeamByID_418AB0(C.int(*(*uint8)(unsafe.Add(pi, 52))))
			var best *C.nox_team_t
			v12 := float32(1000000000.0)
			for v7 := C.nox_server_teamFirst_418B10(); v7 != nil; v7 = C.nox_server_teamNext_418B60(v7) {
				v8 := *(*uintptr)(unsafe.Add(unsafe.Pointer(v7), 18*4))
				if v8 != 0 {
					dy := float64(*(*float32)(unsafe.Pointer(v8 + 60))) - float64(*(*float32)(unsafe.Add(pi, 60)))
					dx := float64(*(*float32)(unsafe.Pointer(v8 + 56))) - float64(*(*float32)(unsafe.Add(pi, 56)))
					d2 := dx*dx + dy*dy
					if d2 < float64(v12) {
						v12 = float32(d2)
						best = v7
					}
				}
			}
			if best != nil {
				if v5 != nil {
					if best != v5 {
						C.sub_4196D0(unsafe.Add(pi, 48), unsafe.Pointer(best), C.int(*(*uint32)(unsafe.Add(pi, 36))), 0)
					}
				} else {
					C.nox_xxx_createAtImpl_4191D0(C.uchar(*(*uint8)(unsafe.Add(unsafe.Pointer(best), 57))), unsafe.Add(pi, 48), 1, C.int(*(*uint32)(unsafe.Add(pi, 36))), 0)
				}
			}
		}
	}
	return 0
}

//export sub_4184D0
func sub_4184D0(a1p *C.nox_team_t) {
	if a1p == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	a1 := (*C.wchar2_t)(p1)
	C.sub_457230(a1)
	var v3 [18]byte
	*(*uint16)(unsafe.Pointer(&v3[0])) = 196
	*(*uint32)(unsafe.Pointer(&v3[2])) = uint32(*(*uint8)(unsafe.Add(p1, 57)))
	*(*uint32)(unsafe.Pointer(&v3[6])) = *(*uint32)(unsafe.Add(p1, 15*4))
	*(*uint32)(unsafe.Pointer(&v3[10])) = *(*uint32)(unsafe.Add(p1, 13*4))
	v3[14] = 0
	v3[16] = *(*uint8)(unsafe.Add(p1, 56))
	v3[17] = *(*uint8)(unsafe.Add(p1, 68))
	if bool(C.nox_common_gameFlags_check_40A5C0(512)) {
		v3[14] = 1
	}
	wlen := uint8(C.nox_wcslen(a1))
	v3[15] = wlen
	v1 := 2 * int(wlen)
	v2Buf, freeV2 := alloc.Malloc(uintptr(v1 + 18))
	copy(unsafe.Slice((*byte)(v2Buf), 18), v3[:])
	copy(unsafe.Slice((*byte)(unsafe.Add(v2Buf, 18)), v1), unsafe.Slice((*byte)(p1), v1))
	C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(v2Buf)), C.int(v1+18), 0, 1)
	freeV2()
}

//export nox_xxx_wndGuiTeamCreate_4185B0
func nox_xxx_wndGuiTeamCreate_4185B0() C.int {
	C.nox_xxx_SetGameplayFlag_417D50(4)
	C.nox_xxx_teamCreate_4186D0(0)
	C.nox_xxx_teamCreate_4186D0(0)
	for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
		pi := unsafe.Pointer(i)
		if (*(*uint32)(unsafe.Add(pi, 8)) & 0x10000000) != 0 {
			if v2 := C.nox_xxx_getTeamByID_418AB0(C.int(*(*uint8)(unsafe.Add(pi, 52)))); v2 != nil {
				v3 := C.sub_4ECBD0(C.int(uintptr(pi)))
				if v5 := C.nox_server_teamTitle_418C20(v3); v5 != nil {
					C.sub_418800((*C.wchar2_t)(unsafe.Pointer(v2)), v5, 1)
				}
				*(*uint8)(unsafe.Add(unsafe.Pointer(v2), 56)) = uint8(v3)
				sub_4184D0(v2)
				*(*uint32)(unsafe.Add(unsafe.Pointer(v2), 18*4)) = uint32(uintptr(pi))
			}
		}
	}
	return 0
}
