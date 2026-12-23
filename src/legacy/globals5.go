package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_1098620;
extern uint32_t dword_5d4594_1123520;
extern uint32_t nox_xxx_waypointCounterMB_587000_154948;
extern void* dword_587000_155144;
extern uint32_t dword_5d4594_1193188;
extern uint32_t dword_5d4594_3798804;
extern void* dword_5d4594_1096640;
extern uint32_t dword_5d4594_1305680;
extern uint32_t dword_5d4594_1305684;
extern nox_list_item_t nox_gui_wol_servers_list;
extern nox_render_data_t* nox_draw_curDrawData_3799572;
extern uint32_t dword_5d4594_1197332;
extern uint32_t dword_5d4594_1197336;
extern uint32_t dword_5d4594_1197352;
extern uint32_t dword_5d4594_1197356;
extern uint32_t dword_5d4594_1305748;
extern uint32_t dword_5d4594_1203864;
extern uint32_t dword_5d4594_1049864;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME2_2.c and GAME2_3.c that use globals, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_packetGetMarshall_476F40
func nox_xxx_packetGetMarshall_476F40() C.uint {
	if C.dword_5d4594_1096640 == nil {
		return 0
	}
	return nox_xxx_netGetUnitCodeCli_578B00(C.int(uintptr(C.dword_5d4594_1096640)))
}

//export sub_478030
func sub_478030() C.int { return C.int(C.dword_5d4594_1098624) }

//export sub_478080
func sub_478080(a1 C.int) C.int {
	if C.dword_5d4594_1098624 == 0 {
		return 0
	}
	if v := sub_4780A0(a1); v != nil {
		return C.int(*(*uint32)(unsafe.Pointer(v)))
	}
	return 0
}

//export sub_4780A0
func sub_4780A0(a1 C.int) *C.char {
	// The first entry with a1 in its 32 ints (at 8), of the entries in use (at 4) of the 6 rows of
	// 10 entries (of 140 bytes) at 0x5D4594+1098636.
	type entry4780A0 struct {
		Val  uint32
		Used uint32
		IDs  [32]int32
		_    [4]byte
	}
	grid := memmap.PtrT[[6][10]entry4780A0](0x5D4594, 1098636)
	for v1 := 0; v1 < 10; v1++ {
		for v3 := 0; v3 < 6; v3++ {
			e := &grid[v3][v1]
			if e.Used != 0 {
				for v5 := 0; v5 < 32; v5++ {
					if C.int(e.IDs[v5]) == a1 {
						return (*C.char)(unsafe.Pointer(e))
					}
				}
			}
		}
	}
	return nil
}

//export sub_479590
func sub_479590() C.int { return C.int(C.dword_5d4594_1098628) }

//export sub_4795A0
func sub_4795A0(a1 C.int) {
	if C.dword_5d4594_1098628 == 4 && a1 != 4 {
		sub_467680()
	}
	C.dword_5d4594_1098628 = C.uint32_t(a1)
}

//export sub_479810
func sub_479810() { C.dword_5d4594_1098620 = 0 }

//export sub_479870
func sub_479870() C.int { return C.int(bool2int(C.dword_5d4594_1098628 == 2)) }

//export sub_47A260
func sub_47A260() C.int { return C.int(C.dword_5d4594_1123520) }

//export sub_481410
func sub_481410() { C.nox_xxx_waypointCounterMB_587000_154948 = 0xFFFFFFFF }

//export nox_xxx_tile_486060
func nox_xxx_tile_486060() C.int {
	C.dword_5d4594_1193188 = 1
	res := 45 * uint32(C.dword_5d4594_3798804)
	*memmap.PtrUint32(0x973CE0, 376) = res + 46<<(memmap.Uint8(0x973F18, 7696)&31)
	return C.int(res)
}

// Audio channels: the driver at dword_587000_155144 has lists of drivers (at 0) and of channels
// (at 12), and a lock count (at 24).

//export sub_4870E0
func sub_4870E0(a1 *C.int) *C.int {
	res := (*C.int)(unsafe.Pointer(nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(C.dword_587000_155144))))
	*a1 = C.int(uintptr(unsafe.Pointer(res)))
	return res
}

type audioDriver5 struct {
	Drivers  C.nox_list_item_t
	Channels C.nox_list_item_t
	LockCnt  uint32
}

//export sub_4875B0
func sub_4875B0(a1 *C.int) *C.int {
	res := (*C.int)(unsafe.Pointer(nox_common_list_getFirstSafe_425890(&(*audioDriver5)(C.dword_587000_155144).Channels)))
	*a1 = C.int(uintptr(unsafe.Pointer(res)))
	return res
}

//export sub_4876A0
func sub_4876A0(a1 **C.uint32_t) unsafe.Pointer {
	d := C.dword_587000_155144
	drv := (*audioDriver5)(d)
	drv.LockCnt++
	nox_common_list_remove_425920(unsafe.Pointer(a1))
	res := drv.LockCnt - 1
	drv.LockCnt = res
	if int32(res) < 0 {
		drv.LockCnt = 0
		return d
	}
	return intPtr(C.int(res))
}

//export sub_48D4A0
func sub_48D4A0() C.int {
	C.dword_5d4594_1197332 = 0
	C.dword_5d4594_1197336 = 0
	return 0
}

//export sub_48D740
func sub_48D740() C.int {
	nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1197340)))
	C.dword_5d4594_1197352 = 0
	C.dword_5d4594_1197356 = 0
	*memmap.PtrUint16(0x5D4594, 1197360) = 0
	return 0
}

//export sub_495A80
func sub_495A80(a1 C.int) C.int {
	for f := (*C.nox_friend_list_t)(intPtr(C.int(C.dword_5d4594_1203864))); f != nil; f = f.next {
		if C.int(f.net_code) == a1 {
			return 1
		}
	}
	return 0
}

//export sub_49C810
func sub_49C810() C.int { return C.int(bool2int(C.dword_5d4594_1305680 != 0)) }

//export sub_49CB40
func sub_49CB40() C.int { return C.int(bool2int(C.dword_5d4594_1305684 != 0)) }

//export sub_49F6D0
func sub_49F6D0(a1 C.int) C.int {
	res := C.nox_draw_curDrawData_3799572.flag_0
	C.nox_draw_curDrawData_3799572.flag_0 = a1
	return res
}

//export nox_xxx_wndDraw_49F7F0
func nox_xxx_wndDraw_49F7F0() {
	// Saves the flag and the rectangles of the drawing data, once.
	if C.dword_5d4594_1305748 != 0 {
		return
	}
	d := C.nox_draw_curDrawData_3799572
	for _, v := range []struct {
		off uintptr
		val C.int
	}{
		{1305772, d.flag_0},
		{1305756, d.clip.min_x}, {1305760, d.clip.min_y}, {1305764, d.clip.max_x}, {1305768, d.clip.max_y},
		{1305732, d.rect2.min_x}, {1305736, d.rect2.min_y}, {1305740, d.rect2.max_x}, {1305744, d.rect2.max_y},
	} {
		*memmap.PtrUint32(0x5D4594, v.off) = uint32(v.val)
	}
	C.dword_5d4594_1305748 = 1
}

// Servers of WOL: a list at nox_gui_wol_servers_list, with names at 12, ids at 36 and ports at 109.

//export sub_4A0020
func sub_4A0020() *C.char { return (*C.char)(unsafe.Pointer(&C.nox_gui_wol_servers_list)) }

type wolServer5 struct {
	_    [12]byte
	Name [1]byte
	_    [23]byte
	ID   uint32
	_    [69]byte
	Port [2]byte
}

//export sub_4A0410
func sub_4A0410(a1 *C.char, a2 C.short) C.int {
	// Whether no server has the name a1 and the port a2.
	for s := nox_common_list_getFirstSafe_425890(&C.nox_gui_wol_servers_list); s != nil; s = nox_common_list_getNextSafe_4258A0(s) {
		srv := (*wolServer5)(unsafe.Pointer(s))
		if cstrEq(unsafe.Pointer(a1), unsafe.Pointer(&srv.Name[0])) && int32(a2) == int32(binary.LittleEndian.Uint16(srv.Port[:])) {
			return 0
		}
	}
	return 1
}

//export sub_4A0490
func sub_4A0490(a1 C.int) *C.int {
	for s := nox_common_list_getFirstSafe_425890(&C.nox_gui_wol_servers_list); s != nil; s = nox_common_list_getNextSafe_4258A0(s) {
		if C.int((*wolServer5)(unsafe.Pointer(s)).ID) == a1 {
			return (*C.int)(unsafe.Pointer(s))
		}
	}
	return nil
}

//export sub_4A04C0
func sub_4A04C0(a1 C.int) *C.int {
	s := nox_common_list_getFirstSafe_425890(&C.nox_gui_wol_servers_list)
	for i := C.int(0); s != nil && i != a1; i++ {
		s = nox_common_list_getNextSafe_4258A0(s)
	}
	return (*C.int)(unsafe.Pointer(s))
}
