package legacy

/*
#include "defs.h"
#include "client__gui__window.h"
extern uint32_t dword_5d4594_1307716;
extern uint32_t dword_5d4594_1319056;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1599596;
extern uint32_t dword_5d4594_1599656;
extern uint32_t dword_5d4594_2488604;
extern uint32_t dword_5d4594_2523804;
extern uint32_t dword_5d4594_1550916;
extern uint32_t dword_5d4594_2487576;
extern uint32_t dword_5d4594_1321800;
extern uint32_t dword_5d4594_2386564;
extern uint32_t dword_5d4594_2487244;
extern uint32_t dword_5d4594_1098616;
extern void* dword_5d4594_1599540;
extern uint32_t dword_5d4594_2487560;
extern uint32_t dword_5d4594_2488620;
extern uint32_t dword_587000_171388;
extern uint32_t dword_5d4594_1556136;
extern uint32_t dword_5d4594_3835364;
extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_1319260;
extern uint32_t dword_5d4594_1319264;
extern uint32_t dword_5d4594_1556128;
extern uint32_t dword_5d4594_2489436;
extern uint32_t dword_5d4594_251572;
extern uint32_t dword_5d4594_3835356;
extern uint32_t dword_5d4594_3835360;
extern uint32_t dword_5d4594_1307720;
extern uint32_t dword_5d4594_1599576;
extern uint32_t dword_5d4594_2487672;
extern uint32_t dword_5d4594_2491552;
extern uint32_t dword_5d4594_2386212;
extern unsigned int dword_5d4594_1599628;
extern uint32_t dword_5d4594_1313788;
extern nox_server_netCodeCacheStruct nox_server_netCodeCache;
extern void* dword_5d4594_1599592;
extern nox_list_item_t nox_common_maplist;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME3.c to GAME5_2.c (and some others) that use globals, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export nox_gui_getWindowOffs_46AA20
func nox_gui_getWindowOffs_46AA20(win *C.nox_window, px, py *C.uint) C.int {
	if win == nil {
		*px = 0
		*py = 0
		return -2
	}
	*px = C.uint(win.off_x)
	*py = C.uint(win.off_y)
	return 0
}

//export sub_479680
func sub_479680() { C.dword_5d4594_1098616 = 0 }

//export sub_4A28B0
func sub_4A28B0() C.int { return C.int(bool2int(C.dword_5d4594_1307716 != 0)) }

//export sub_4A28C0
func sub_4A28C0(a1 C.int) C.int {
	if int32(a1) >= int32(C.dword_5d4594_1307720) {
		return 0
	}
	return C.int(memmap.Uint32(0x5D4594, uintptr(uint32(1307316+4*a1))))
}

//export sub_4A7A60
func sub_4A7A60(a1 C.int) C.int {
	C.dword_587000_171388 = C.uint32_t(a1)
	return a1
}

//export nox_xxx_spriteScanForShield_4B81E0
func nox_xxx_spriteScanForShield_4B81E0(a1, a2 C.int) {
	// Sets dword_5d4594_1313788 if the drawable a1 is of a type of the 9 at 0x5D4594+1313748 and
	// has the value at a2.
	end := memmap.PtrOff(0x5D4594, 1313784)
	for v2 := memmap.PtrOff(0x5D4594, 1313748); ; {
		if ldU32(intPtr(a1), 108) == ldU32(v2, 0) && ldU32(intPtr(a1), 432) == ldU32(intPtr(a2), 0) {
			C.dword_5d4594_1313788 = 1
		}
		v2 = unsafe.Add(v2, 4)
		if int32(uintptr(v2)) >= int32(uintptr(end)) {
			break
		}
	}
}

//export sub_4BFD30
func sub_4BFD30() C.int { return C.int(C.dword_5d4594_1319056) }

//export sub_4C05F0
func sub_4C05F0(a1, a2 C.int) C.int {
	C.dword_5d4594_1319264 = C.uint32_t(a1)
	C.dword_5d4594_1319260 = C.uint32_t(a2)
	return a1
}

//export sub_4C12C0
func sub_4C12C0() C.int { return C.int(C.dword_5d4594_1320964) }

//export sub_4C5020
func sub_4C5020(a1 C.int) C.int {
	// Adds the pair of the ints at a1+1 to the 32 at 0x5D4594+1321540.
	res := C.int(C.dword_5d4594_1321800)
	if res < 32 {
		res++
		*memmap.PtrUint32(0x5D4594, uintptr(uint32(1321532+8*res))) = ldU32(intPtr(a1), 1)
		*memmap.PtrUint32(0x5D4594, uintptr(uint32(1321536+8*res))) = ldU32(intPtr(a1), 5)
		C.dword_5d4594_1321800 = C.uint32_t(res)
	}
	return res
}

//export sub_4C5050
func sub_4C5050() { C.dword_5d4594_1321800 = 0 }

//export nox_common_maplist_first_4D09B0
func nox_common_maplist_first_4D09B0() *C.nox_map_list_item {
	return (*C.nox_map_list_item)(unsafe.Pointer(nox_common_list_getFirstSafe_425890(&C.nox_common_maplist)))
}

//export sub_4D42C0
func sub_4D42C0() C.int { return C.int(C.dword_5d4594_1550916) }

//export sub_4D71E0
func sub_4D71E0(a1 C.int) C.int {
	C.dword_5d4594_1556136 = C.uint32_t(a1)
	return a1
}

//export sub_4D72D0
func sub_4D72D0(a1 C.int) C.int {
	res := C.dword_5d4594_1556128
	*memmap.PtrUint32(0x5D4594, 1556132) = uint32(res)
	C.dword_5d4594_1556128 = C.uint32_t(a1)
	return C.int(res)
}

//export nox_server_netCodeCache_nextUnused_4ECEF0
func nox_server_netCodeCache_nextUnused_4ECEF0() C.int {
	res := C.nox_server_netCodeCache.firstFreeObject
	if res == nil {
		return 0
	}
	C.nox_server_netCodeCache.firstFreeObject = (*C.nox_dblLinkedList)(res.prev)
	return C.int(uintptr(unsafe.Pointer(res)))
}

//export sub_5029F0
func sub_5029F0(a1 C.int) C.int {
	if a1 < 0 || int32(a1) > int32(C.dword_5d4594_1599596) {
		return 0
	}
	return C.int(C.dword_5d4594_1599576) + 76*a1
}

//export sub_502A20
func sub_502A20() C.int { return C.int(C.dword_5d4594_1599596) }

//export sub_502AB0
func sub_502AB0(a1 *C.char) C.int {
	dst := C.dword_5d4594_1599592
	if a1 == nil {
		stU8(dst, 0, memmap.Uint8(0x5D4594, 1599612))
		return 0
	}
	// strncpy of 0x7FF bytes: the string, then zeros.
	src := unsafe.Pointer(a1)
	i := 0
	for ; i < 0x7FF && ldU8(src, i) != 0; i++ {
		stU8(dst, i, ldU8(src, i))
	}
	for ; i < 0x7FF; i++ {
		stU8(dst, i, 0)
	}
	return 1
}

//export sub_5049D0
func sub_5049D0() unsafe.Pointer { return C.dword_5d4594_1599540 }

//export nox_xxx_voteAddMB_506AD0
func nox_xxx_voteAddMB_506AD0(a1 *C.nox_vote_t) C.int {
	a1.prev = nil
	a1.next = (*C.nox_vote_t)(intPtr(C.int(C.dword_5d4594_1599656)))
	if a1.next != nil {
		a1.next.prev = a1
	}
	C.dword_5d4594_1599656 = C.uint32_t(uintptr(unsafe.Pointer(a1)))
	return C.int(uintptr(unsafe.Pointer(a1)))
}

//export sub_5071C0
func sub_5071C0() C.int { return C.int(bool2int(C.dword_5d4594_1599656 != 0)) }

//export sub_50E110
func sub_50E110(a1 *C.nox_spawn_t) C.int {
	a1.prev = nil
	a1.next = (*C.nox_spawn_t)(intPtr(C.int(C.dword_5d4594_2386212)))
	if a1.next != nil {
		a1.next.prev = a1
	}
	C.dword_5d4594_2386212 = C.uint32_t(uintptr(unsafe.Pointer(a1)))
	return C.int(uintptr(unsafe.Pointer(a1)))
}

//export sub_510E50
func sub_510E50() { C.dword_5d4594_2386564 = 0 }

//export sub_512E80
func sub_512E80(a1 *C.wchar2_t) C.int {
	// Adds the string to the 1024 of the script at 0x973F18+26664.
	v := C.dword_5d4594_1599628
	if int32(v) < 1024 {
		*memmap.PtrUint32(0x973F18, uintptr(uint32(26664+4*v))) = uint32(uintptr(unsafe.Pointer(a1)))
		v++
		C.dword_5d4594_1599628 = v
	}
	return C.int(v - 1)
}

//export sub_51D0E0
func sub_51D0E0() { C.dword_5d4594_2487244 = 0 }

//export nox_xxx_mapGenGetTopRoom_521710
func nox_xxx_mapGenGetTopRoom_521710() *C.nox_mapgen_room_t {
	return (*C.nox_mapgen_room_t)(intPtr(C.int(C.dword_5d4594_2487560)))
}

//export sub_5259E0
func sub_5259E0() C.int { return C.int(C.dword_5d4594_2487576) }

//export sub_526AA0
func sub_526AA0(a1 C.int) *C.nox_mapgen_prefabName_t {
	return (*C.nox_mapgen_prefabName_t)(unsafe.Add(intPtr(C.int(C.dword_5d4594_2487672)), 64*int(a1)))
}

//export sub_526C40
func sub_526C40(a1 C.int) C.int {
	if a1 != 1 && a1 != 0 {
		return 0
	}
	C.dword_5d4594_3835364 = C.uint32_t(a1)
	return 1
}

//export sub_526C80
func sub_526C80(a1 C.int) C.int {
	if a1 != 1 && a1 != 0 {
		return 0
	}
	C.dword_5d4594_3835368 = C.uint32_t(a1)
	return 1
}

//export sub_537740
func sub_537740() C.int { return C.int(C.dword_5d4594_2488604) }

//export sub_537760
func sub_537760() C.uint {
	if C.dword_5d4594_2488620 == 0 {
		return 0
	}
	return C.uint(uintptr(memmap.PtrOff(0x5D4594, 2488612)))
}

//export nox_xxx_tileCheckByte3_544070
func nox_xxx_tileCheckByte3_544070(a1 C.int) C.int {
	if a1 < 0 || int32(a1) >= int32(C.dword_5d4594_251572) {
		return 0
	}
	C.dword_5d4594_3835356 = C.uint32_t(a1)
	C.dword_5d4594_2489436 = 1
	return 1
}

//export nox_xxx_tileCheckByte4_5440A0
func nox_xxx_tileCheckByte4_5440A0(a1 C.int) C.int {
	if C.dword_5d4594_2489436 == 0 {
		return 1
	}
	if int32(C.dword_5d4594_3835356) == -1 || a1 < 0 || int32(a1) >= int32(memmap.Uint16(0x85B3FC, uintptr(uint32(28688+60*a1)))) {
		return 0
	}
	C.dword_5d4594_3835360 = C.uint32_t(a1)
	return 1
}

//export sub_548830
func sub_548830(a1 C.int) {
	p := intPtr(a1)
	if ldU32(p, 28) == 0 {
		stU32(p, 36, uint32(C.dword_5d4594_2491552))
		C.dword_5d4594_2491552 = C.uint32_t(a1)
		stU32(p, 28, 1)
	}
}

//export nox_xxx_get_57AF20
func nox_xxx_get_57AF20() C.int { return C.int(C.dword_5d4594_2523804) }
