package legacy

/*
#include "defs.h"
extern nox_window_yyy nox_windows_arr_1093036[7];
extern uint32_t dword_5d4594_1096264;
extern unsigned int nox_gameDisableMapDraw_5d4594_2650672;
extern uint32_t nox_color_violet_2598268;
extern uint32_t nox_color_black_2650656;
extern int nox_win_width;
extern int nox_win_height;
extern void* nox_alloc_healthChange_1301772;
extern uint32_t dword_5d4594_1301780;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the draws of the bars of the health and the mana, of the allocations of the changes
// of the health, and of the images of the summons, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_drawHealthManaBar_471C00
func nox_xxx_drawHealthManaBar_471C00(a1 C.int) C.int {
	// Draws the bar of the window a1 (of the index of its bar at 32, signed: of the health for 0),
	// but for an observer, no draws of the map or the game flags 0x900000: its background (black,
	// of 2 by 48, right of the middle of the screen, of 15 for the health and 21 otherwise, and 48
	// above it), its fill (of the color at 12 of the bar, of 48 of its value at 4 of its maximum at
	// 8, signed, from the bottom) and its border around them (of the color at 944 of 0x85B3FC for
	// another bar than the health, at 984 for the flag at 1096264, and violet otherwise).
	ind := int32((*[9]uint32)(intPtr(a1))[8])
	bars := unsafe.Slice((*[20]byte)(unsafe.Pointer(&C.nox_windows_arr_1093036)), 16)
	bar := unsafe.Pointer(&bars[ind][0])
	if nox_xxx_clientIsObserver_4372E0() != 0 || C.nox_gameDisableMapDraw_5d4594_2650672 != 0 ||
		bool(nox_common_gameFlags_check_40A5C0(0x900000)) {
		return 1
	}
	x := int32(C.nox_win_width/2 + 15)
	if ind != 0 {
		x = int32(C.nox_win_width/2 + 21)
	}
	y := int32(C.nox_win_height/2 - 48)
	h := 48 * int32((*[4]uint32)(bar)[1]) / int32((*[4]uint32)(bar)[2])
	nox_client_drawSetColor_434460(int(int32(C.nox_color_black_2650656)))
	nox_client_drawRectFilledOpaque_49CE30(int(x), int(y), 2, 48)
	nox_client_drawSetColor_434460(int(int32((*[4]uint32)(bar)[3])))
	nox_client_drawRectFilledOpaque_49CE30(int(x), int(y-h+48), 2, int(h))
	switch {
	case ind != 0:
		nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 944)))
	case C.dword_5d4594_1096264 != 0:
		nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 984)))
	default:
		nox_client_drawSetColor_434460(int(int32(C.nox_color_violet_2598268)))
	}
	nox_client_drawBorderLines_49CC70(int(x-1), int(y-1), 4, 50)
	return 1
}

//export nox_xxx_allocArrayHealthChanges_49A5F0
func nox_xxx_allocArrayHealthChanges_49A5F0() C.int {
	// Makes the class of the changes of the health (of 32), and finds the font of the numbers of
	// them. Its result is 1, or 0 for no class (of none: the classes are never nil).
	C.nox_alloc_healthChange_1301772 = newAllocClass("HealthChange", C.sizeof_nox_health_change_t, 32)
	if C.nox_alloc_healthChange_1301772 == nil {
		return 0
	}
	C.dword_5d4594_1301780 = C.uint32_t(uintptr(nox_xxx_guiFontPtrByName_43F360(internCStr("numbers"))))
	return 1
}

//export nox_xxx_guiDrawSummon_4C2440
func nox_xxx_guiDrawSummon_4C2440(a1 C.int) C.int {
	// The image of the creature of the guide of the name of the type of things a1, or 0 for no
	// type.
	name := nox_get_thing_name(int(a1))
	if name == nil {
		return 0
	}
	return sub_427430(nox_xxx_guide_427010(name))
}
