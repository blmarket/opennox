package legacy

/*
#include "defs.h"
#include <string.h>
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
extern void* dword_5d4594_1599592;
extern nox_list_item_t nox_common_maplist;
*/
import "C"
import (
	"encoding/binary"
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
	types := memmap.PtrT[[9]uint32](0x5D4594, 1313748)
	d := AsDrawableP(intPtr(a1))
	for _, typ := range types {
		if d.TypeIDVal == typ && d.UnionEffect().Field_108 == *(*uint32)(intPtr(a2)) {
			C.dword_5d4594_1313788 = 1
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
	type pairPkt6 struct {
		_ byte
		A [4]byte
		B [4]byte
	}
	res := C.int(C.dword_5d4594_1321800)
	if res < 32 {
		res++
		pkt := (*pairPkt6)(intPtr(a1))
		*memmap.PtrUint32(0x5D4594, uintptr(uint32(1321532+8*res))) = binary.LittleEndian.Uint32(pkt.A[:])
		*memmap.PtrUint32(0x5D4594, uintptr(uint32(1321536+8*res))) = binary.LittleEndian.Uint32(pkt.B[:])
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
	res := netCodeCache.firstFreeObject
	if res == 0 {
		return 0
	}
	netCodeCache.firstFreeObject = (*netCodeCacheEntry)(intPtr(C.int(res))).prev
	return C.int(res)
}

//export sub_5029F0
func sub_5029F0(a1 C.int) C.int {
	if a1 < 0 || int32(a1) > int32(C.dword_5d4594_1599596) {
		return 0
	}
	// The legacy API also accepts the address just past the final entry.
	return C.int(C.dword_5d4594_1599576) + C.int(unsafe.Sizeof(prefabEntries()[0]))*a1
}

//export sub_502A20
func sub_502A20() C.int { return C.int(C.dword_5d4594_1599596) }

//export sub_502AB0
func sub_502AB0(a1 *C.char) C.int {
	dst := (*mapPathBuffer)(C.dword_5d4594_1599592)
	if a1 == nil {
		dst[0] = memmap.Uint8(0x5D4594, 1599612)
		return 0
	}
	C.strncpy((*C.char)(unsafe.Pointer(&dst[0])), a1, C.size_t(len(dst)-1))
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
	// Legacy ABI permits signed/negative indices (e.g. -1) relative to the base pointer.
	return (*C.nox_mapgen_prefabName_t)(unsafe.Add(intPtr(C.int(C.dword_5d4594_2487672)), int(unsafe.Sizeof(C.nox_mapgen_prefabName_t{}))*int(a1))) //pointeraudit:ignore ABI permits negative indexes relative to an interior pointer.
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
	type doorListNode6 struct {
		_      [28]byte
		Active uint32
		_      [4]byte
		Next   uint32
	}
	d := (*doorListNode6)(intPtr(a1))
	if d.Active == 0 {
		d.Next = uint32(C.dword_5d4594_2491552)
		C.dword_5d4594_2491552 = C.uint32_t(a1)
		d.Active = 1
	}
}

//export nox_xxx_get_57AF20
func nox_xxx_get_57AF20() C.int { return C.int(C.dword_5d4594_2523804) }
