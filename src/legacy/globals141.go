package legacy

/*
#include <stdint.h>
#include <string.h>
#include "client__gui__window.h"
extern void* nox_xxx_aClosewoodengat_587000_133480;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the swaps of the keys and the slots of the spell bars (of their tooltips), and the
// checks of the official games, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

// swapSlots swaps the slots (of 8 bytes) a2 and a3 of the slots p1 and p2.
func swapSlots(p1 unsafe.Pointer, a2 int, p2 unsafe.Pointer, a3 int) {
	v4, v5 := ldU32(p1, 8*a2), ldU32(p1, 8*a2+4)
	stU32(p1, 8*a2, ldU32(p2, 8*a3))
	stU32(p1, 8*a2+4, ldU32(p2, 8*a3+4))
	stU32(p2, 8*a3, v4)
	stU32(p2, 8*a3+4, v5)
}

// setSlotTooltip sets the tooltip of the window of the slot a2 (at 212) of the bar p to the title of
// the spell v.
func setSlotTooltip(p unsafe.Pointer, a2 int, v uint32) {
	title := nox_xxx_spellTitle_424930(int(v))
	nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Add(ldPtr(p, 212+4*a2), 36)), title)
}

//export nox_xxx_clientSwapQuickbarKeys_45F300
func nox_xxx_clientSwapQuickbarKeys_45F300(a1, a2, a3 C.int) {
	// Swaps the slots a2 and a3 (of the slots at 204) of the bar a1, and sets their tooltips.
	p := intPtr(a1)
	swapSlots(ldPtr(p, 204), int(a2), ldPtr(p, 204), int(a3))
	setSlotTooltip(p, int(a2), ldU32(ldPtr(p, 204), 8*int(a2)))
	setSlotTooltip(p, int(a3), ldU32(ldPtr(p, 204), 8*int(a3)))
}

//export sub_45F390
func sub_45F390(a1, a2, a3, a4 C.int) {
	// Swaps the slot a3 of the slots a1 and the slot a4 of the slots a2, and sets the tooltip of
	// the latter (of the spell bar).
	swapSlots(intPtr(a2), int(a4), intPtr(a1), int(a3))
	setSlotTooltip(C.nox_xxx_aClosewoodengat_587000_133480, int(a4), ldU32(intPtr(a2), 8*int(a4)))
}

//export nox_xxx_officialStringCmp_41FDE0
func nox_xxx_officialStringCmp_41FDE0() C.int {
	// Clears the info at 10308, and sets the names (of the index at 60044) of the game (at 534812,
	// if any), and its flag 0x1000000 for its name of the mode Official (after a colon).
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x85B3FC, 10308)), 0x6C))
	var v3, v4 C.uint32_t
	if sub_41FBE0(&v3, &v4) != 1 {
		return 0
	}
	if v0 := sub_4207E0(); v0 != 0 {
		p := intPtr(v0)
		s3, s4 := (*C.char)(intPtr(C.int(v3))), (*C.char)(intPtr(C.int(v4)))
		C.strcpy((*C.char)(unsafe.Add(p, 228)), s3)
		C.strcpy((*C.char)(unsafe.Add(p, 238)), s4)
		sub_41FA50(s3)
		v1 := C.strcspn((*C.char)(unsafe.Add(p, 24)), internCStr(":"))
		if C.strncmp(internCStr("Official"), (*C.char)(unsafe.Add(p, 25+int(v1))), 8) == 0 {
			nox_xxx_setGameFlags_40A4D0(0x1000000)
		} else {
			nox_common_gameFlags_unset_40A540(0x1000000)
		}
	}
	return 1
}
