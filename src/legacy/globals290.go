package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "client__gui__servopts__playrlst.h"
#include "client__io__win95__focus.h"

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
	"github.com/opennox/opennox/v1/server"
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
	d := AsDrawableP(intPtr(a1))
	wall := (*server.Wall)(unsafe.Pointer(v3))
	var v7 C.int2
	v7.field_0 = C.int(d.PosVec.X)
	v7.field_4 = C.int(d.PosVec.Y)
	wall.Field32 = uint32(a1)
	wall.Flags4 |= 0x10
	poly := unsafe.Pointer(C.nox_xxx_polygonIsPlayerInPolygon_4217B0(&v7, 0))
	if poly == nil {
		poly = unsafe.Pointer(C.sub_421990(&v7, 10.0, 0))
	}
	if poly != nil {
		*(*byte)(unsafe.Pointer(&wall.Field8)) = (*mapPolygon)(poly).Region
	} else {
		*(*byte)(unsafe.Pointer(&wall.Field8)) = 1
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
	rows := memmap.PtrT[[1024]memorySummary](0x5D4594, 252284)
	for i := range rows {
		rows[i].Size = 0
	}
	n := 0
	for node := *memmap.PtrT[*memoryAllocation](0x5D4594, 338304); node != nil; node = node.Next {
		name := alloc.GoString(&node.Name)
		i := 0
		for i < n && alloc.GoStringS(rows[i].Name[:]) != name {
			i++
		}
		if i == n {
			if n == len(rows) {
				continue
			}
			alloc.StrCopyZero(rows[i].Name[:], name)
			n++
		}
		rows[i].Size += node.Size
	}
	C.c290_qsort_memdump(unsafe.Pointer(rows), C.size_t(n))
}

//export nox_thing_read_audio_415660
func nox_thing_read_audio_415660(a1p *C.nox_memfile, a2 *C.char) C.int {
	// The audio loader also accepts a cursor without a backing-file base.
	v4 := int(*(*int32)(memfileAdvance(a1p, 4)))
	if v4 <= 0 {
		return 1
	}
	for v2 := 0; v2 < v4; v2++ {
		if sub_452BD0(C.int(uintptr(unsafe.Pointer(a1p))), a2) == 0 {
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
	spells, freeSpells := alloc.New(server.Settings3{})
	defer freeSpells()
	weapons, freeWeapons := alloc.New([4]byte{})
	defer freeWeapons()
	C.sub_454040((*C.uint32_t)(unsafe.Pointer(spells)))
	C.sub_4536B0((*C.uint32_t)(unsafe.Pointer(weapons)))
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
		if memmap.Uint32(0x5D4594, uintptr(371380+24+4*k)) != spells.Vals[k] {
			diffSpells = true
			break
		}
	}
	if diffSpells {
		C.dword_5d4594_371692 = 1
		*memmap.PtrT[server.Settings3](0x5D4594, 371380+24) = *spells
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
		if memmap.Uint8(0x5D4594, uintptr(371380+44+k)) != weapons[k] {
			diffWeap = true
			break
		}
	}
	if !diffWeap {
		return C.int(C.dword_5d4594_371692)
	}
	*memmap.PtrT[[4]byte](0x5D4594, 371380+44) = *weapons
	C.dword_5d4594_371692 = 1
	return 1
}

//export sub_416690
func sub_416690() {}

//export sub_416770
func sub_416770(a1 C.int, a2 *C.wchar2_t, a3 *C.char) *C.int {
	v3 := nativeAlloc[C.nox_banned_user_t]()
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
	v1 := nativeAlloc[C.nox_allowed_user_t]()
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
		if C._nox_wcsicmp((*C.wchar2_t)(unsafe.Pointer(&AsPlayerP(unsafe.Pointer(v1)).NameFinal[0])), a1) == 0 {
			return (*C.char)(unsafe.Pointer(v1))
		}
	}
	return nil
}

//export nox_xxx_cliPlayerRespawn_417680
func nox_xxx_cliPlayerRespawn_417680(a1 C.int, a2 C.char) {
	pl := AsPlayerP(intPtr(a1))
	if pl == nil {
		return
	}
	resetPlayerEquipment(pl, bool(C.nox_common_gameFlags_check_40A5C0(1)))
	v9 := C.nox_xxx_modifGetIdByName_413290(internCStr("UserColor1"))
	v10 := unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v9))
	if v10 == nil {
		return
	}
	baseColorID := uint32((*server.ModifierEff)(v10).Index())
	modIndex := func(id C.int) byte {
		return byte((*server.ModifierEff)(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(id))).Index())
	}
	colorIndex := func(color byte) byte { return modIndex(C.int(baseColorID + uint32(color))) }

	colors := &pl.Info().Colors
	mb, freeMod := alloc.New([4]byte{})
	defer freeMod()

	netCode := C.int(pl.NetCodeVal)

	if byte(pl.Info().PlayerClass()) != 0 || bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		mb[0] = 0xFF
		mb[1] = colorIndex(colors.Shirt1)
		mb[2] = colorIndex(colors.Shirt2)
		mb[3] = 0xFF
		if (a2 & 1) != 0 {
			C.nox_xxx_clientEquipWeaponArmor_417AA0(82, netCode, 1024, C.int(uintptr(unsafe.Pointer(mb))))
		}
	}
	mb[0] = 0xFF
	mb[1] = colorIndex(colors.Pants)
	mb[2] = 0xFF
	mb[3] = 0xFF
	if (a2 & 2) != 0 {
		C.nox_xxx_clientEquipWeaponArmor_417AA0(82, netCode, 4, C.int(uintptr(unsafe.Pointer(mb))))
	}
	mb[0] = colorIndex(colors.Shoes2)
	mb[1] = colorIndex(colors.Shoes1)
	mb[2] = 0xFF
	mb[3] = 0xFF
	if (a2 & 4) != 0 {
		C.nox_xxx_clientEquipWeaponArmor_417AA0(82, netCode, 1, C.int(uintptr(unsafe.Pointer(mb))))
	}
	pClass := byte(pl.Info().PlayerClass())
	*mb = [4]byte{255, 255, 255, 255}
	if pClass == 1 {
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (a2 & 8) != 0 {
				v16 := C.nox_xxx_modifGetIdByName_413290(internCStr("ArmorQuality1"))
				mb[0] = modIndex(v16)
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 0x8000, C.int(uintptr(unsafe.Pointer(mb))))
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*mb = [4]byte{255, 255, 255, 255}
			v17 := C.nox_xxx_modifGetIdByName_413290(internCStr("Replenishment1"))
			mb[2] = modIndex(v17)
			C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 0x10000, C.int(uintptr(unsafe.Pointer(mb))))
		} else if (a2 & 0x10) != 0 {
			C.nox_xxx_clientEquipWeaponArmor_417AA0(79, netCode, 0x4000, C.int(uintptr(unsafe.Pointer(mb))))
		}
	}
	if pClass == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (a2 & 0x20) != 0 {
				v18 := C.nox_xxx_modifGetIdByName_413290(internCStr("ArmorQuality1"))
				_ = C.nox_xxx_modifGetDescById_413330(v18)
				v19 := C.nox_xxx_modifGetIdByName_413290(internCStr("Material1"))
				mb[0] = modIndex(v19)
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 256, C.int(uintptr(unsafe.Pointer(mb))))
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*mb = [4]byte{255, 255, 255, 255}
			C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 256, C.int(uintptr(unsafe.Pointer(mb))))
		} else {
			if (a2 & 0x40) != 0 {
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 512, C.int(uintptr(unsafe.Pointer(mb))))
			}
			if int8(a2) < 0 {
				C.nox_xxx_clientEquipWeaponArmor_417AA0(79, netCode, 0x1000000, C.int(uintptr(unsafe.Pointer(mb))))
			}
		}
	}
	if pClass == 2 {
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (a2 & 8) != 0 {
				v22 := C.nox_xxx_modifGetIdByName_413290(internCStr("ArmorQuality1"))
				mb[0] = modIndex(v22)
				C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 0x8000, C.int(uintptr(unsafe.Pointer(mb))))
			}
		} else if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*mb = [4]byte{255, 255, 255, 255}
			C.nox_xxx_clientEquipWeaponArmor_417AA0(80, netCode, 4, C.int(uintptr(unsafe.Pointer(mb))))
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
		if (asObjectS(i).ObjClass & 0x10000000) != 0 {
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
		if uint32(asObjectS(v2).TypeInd) == uint32(C.dword_5d4594_527656) {
			v1++
		}
	}
	if v1 == 0 {
		return 0
	}
	v3 := nox_common_randomInt_415FA0(0, v1-1)
	var v4 *C.nox_object_t
	for cur := C.nox_server_getFirstObject_4DA790(); cur != nil; cur = C.nox_server_getNextObject_4DA7A0(cur) {
		if uint32(asObjectS(cur).TypeInd) == uint32(C.dword_5d4594_527656) {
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
	ball := asObjectS(v7)
	v8 := (*flagBallUpdate)(ball.UpdateData)
	v8.Start = uint64(nox_platform_get_ticks())
	v10 := C.nox_xxx_gamedataGetFloat_419D40(internCStr("FlagballPossDuration"))
	v8.Duration = uint32(C.nox_float2int(C.float(v10)))
	v8.ResetVelocity = float32(C.nox_xxx_gamedataGetFloat_419D40(internCStr("FlagballResetVel")))
	C.nox_xxx_netMarkMinimapForAll_4174B0(C.int(uintptr(p7)), 1)
	C.nox_xxx_createAt_4DAA50(v7, nil, 0.0, 0.0)
	C.nox_xxx_unitClearOwner_4EC300(v7)
	C.sub_4EB9B0(C.int(uintptr(p7)), 0)
	C.sub_4E8290(0, 0)
	C.nox_xxx_unitMove_4E7010(v7, (*C.float2)(unsafe.Pointer(&asObjectS(v4).PosVec)))
	ball.VelVec.X = 0
	ball.VelVec.Y = 0
	ball.ForceVec.X = 0
	ball.Pos24.Y = 0
	if a1 != 0 {
		for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			ud := (*server.PlayerUpdateData)(asObjectS(i).UpdateData)
			pl := ud.Player
			if pl.CameraFollowObj == AsObjectP(intPtr(a1)) {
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
	var v22 [32]*server.Object
	v1 := 0
	for v4 := C.nox_common_playerInfoGetFirst_416EA0(); v4 != nil; v4 = C.nox_common_playerInfoGetNext_416EE0(v4) {
		p4 := AsPlayerP(unsafe.Pointer(v4))
		v5 := p4.PlayerUnit
		if v5 != nil && (p4.NetCodeVal != uint32(C.nox_player_netCode_85319C) ||
			!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) {
			v6 := p4.Field3680
			if ((v6&1) == 0 || (v6&0x20) != 0) && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&v5.TeamVal)))) == 0 {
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
		v16 := (*server.PlayerUpdateData)(v15.UpdateData)
		if C.sub_40A740() != 0 {
			v17 := v16.Player
			tid := v17.Field2068
			if tid != 0 {
				if t := C.nox_server_teamByXxx_418AE0(C.int(tid)); t != nil {
					C.nox_xxx_createAtImpl_4191D0(C.uchar((*server.Team)(unsafe.Pointer(t)).IDVal), unsafe.Pointer(&v15.TeamVal), 1, C.int(v15.NetCode), 0)
				}
			}
		} else {
			v18 := C.sub_4189D0()
			C.nox_xxx_createAtImpl_4191D0(C.uchar((*server.Team)(unsafe.Pointer(v18)).IDVal), unsafe.Pointer(&v15.TeamVal), 1, C.int(v15.NetCode), 1)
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
		pi := asObjectS(i)
		v2 := (*server.PlayerUpdateData)(pi.UpdateData)
		ok := v2 == nil
		if !ok {
			v3 := v2.Player
			v4 := v3.Field3680
			if (v3.NetCodeVal != uint32(C.nox_player_netCode_85319C) ||
				!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) &&
				((v4&1) == 0 || (v4&0x20) != 0) {
				ok = true
			}
		}
		if ok {
			v5 := C.nox_xxx_getTeamByID_418AB0(C.int(pi.TeamVal.ID))
			var best *C.nox_team_t
			v12 := float32(1000000000.0)
			for v7 := C.nox_server_teamFirst_418B10(); v7 != nil; v7 = C.nox_server_teamNext_418B60(v7) {
				v8 := AsObjectP((*server.Team)(unsafe.Pointer(v7)).Field_72)
				if v8 != nil {
					dy := float64(v8.PosVec.Y) - float64(pi.PosVec.Y)
					dx := float64(v8.PosVec.X) - float64(pi.PosVec.X)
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
						C.sub_4196D0(unsafe.Pointer(&pi.TeamVal), unsafe.Pointer(best), C.int(pi.NetCode), 0)
					}
				} else {
					C.nox_xxx_createAtImpl_4191D0(C.uchar((*server.Team)(unsafe.Pointer(best)).IDVal), unsafe.Pointer(&pi.TeamVal), 1, C.int(pi.NetCode), 0)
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
	name := unsafe.Slice((*uint16)(p1), uint8(C.nox_wcslen(a1)))
	packet := teamCreatePacket((*server.Team)(p1), name, bool(C.nox_common_gameFlags_check_40A5C0(512)))
	buf, free := alloc.Malloc(uintptr(len(packet)))
	defer free()
	copy(unsafe.Slice((*byte)(buf), len(packet)), packet)
	C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(buf)), C.int(len(packet)), 0, 1)
}

//export nox_xxx_wndGuiTeamCreate_4185B0
func nox_xxx_wndGuiTeamCreate_4185B0() C.int {
	C.nox_xxx_SetGameplayFlag_417D50(4)
	C.nox_xxx_teamCreate_4186D0(0)
	C.nox_xxx_teamCreate_4186D0(0)
	for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
		pi := asObjectS(i)
		if (pi.ObjClass & 0x10000000) != 0 {
			if v2 := C.nox_xxx_getTeamByID_418AB0(C.int(pi.TeamVal.ID)); v2 != nil {
				v3 := C.sub_4ECBD0(C.int(uintptr(unsafe.Pointer(pi))))
				if v5 := C.nox_server_teamTitle_418C20(v3); v5 != nil {
					C.sub_418800((*C.wchar2_t)(unsafe.Pointer(v2)), v5, 1)
				}
				(*server.Team)(unsafe.Pointer(v2)).ColorInd = server.TeamColor(v3)
				sub_4184D0(v2)
				(*server.Team)(unsafe.Pointer(v2)).Field_72 = unsafe.Pointer(pi)
			}
		}
	}
	return 0
}
