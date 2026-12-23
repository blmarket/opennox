package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_587000_122848;
extern uint32_t dword_5d4594_831092;
extern uint32_t dword_587000_126996;
extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1047520;
extern uint32_t dword_5d4594_1046868;
extern uint32_t dword_5d4594_1046872;
extern nox_window* nox_win_unk1;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_5d4594_1045436;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME2.c that use globals, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export sub_44D960
func sub_44D960() { C.dword_587000_122848 = 0 }

//export sub_44D970
func sub_44D970() C.int {
	if C.dword_5d4594_831092 != 0 {
		C.dword_587000_122848 = 1
	}
	return C.int(C.dword_5d4594_831092)
}

//export sub_44D990
func sub_44D990() C.int { return C.int(C.dword_587000_122848) }

// Sounds: a list at 0x5D4594+840612, with a free list (at dword_5d4594_1045436) for their entries.

//export sub_451FE0
func sub_451FE0(a1 C.int) C.int {
	nox_common_list_remove_425920(intPtr(a1))
	(*soundInstance)(intPtr(a1)).ID = 0
	return sub_4BD300((*C.uint32_t)(intPtr(C.int(C.dword_5d4594_1045436))), a1)
}

//export sub_452230
func sub_452230() *****C.int {
	// Frees the sounds with the flag 1 (at 24).
	if C.dword_5d4594_1045432 == 0 {
		return nil
	}
	head := memmap.PtrOff(0x5D4594, 840612)
	res := *(*unsafe.Pointer)(head)
	if res != head {
		for {
			next := *(*unsafe.Pointer)(res)
			if (*soundInstance)(res).Flags&1 != 0 {
				sub_451FE0(C.int(uintptr(res)))
			}
			res = next
			if next == head {
				break
			}
		}
	}
	return (*****C.int)(res)
}

//export nox_xxx_draw_452270
func nox_xxx_draw_452270(a1 C.int) *C.char {
	if C.dword_5d4594_1045432 == 0 || a1 < 0 || a1 >= 1023 {
		return nil
	}
	return (*C.char)(unsafe.Pointer(&soundEvents()[a1]))
}

//export sub_4522A0
func sub_4522A0(a1 C.int) C.int {
	if C.dword_5d4594_1045432 == 0 {
		return 0
	}
	return C.int((*soundEvent)(intPtr(a1)).Delay)
}

//export sub_453050
func sub_453050() { C.dword_587000_126996 = 0 }

//export nox_xxx____setargv_9_453060
func nox_xxx____setargv_9_453060() { C.dword_587000_126996 = 1 }

//export sub_453070
func sub_453070() C.int { return C.int(C.dword_587000_126996) }

//export sub_459DA0
func sub_459DA0() C.int { return C.int(bool2int(C.dword_5d4594_1046492 != 0)) }

//export nox_xxx_bookClickSpell_45B1F0
func nox_xxx_bookClickSpell_45B1F0() C.int {
	C.dword_5d4594_1046868 = 0
	C.dword_5d4594_1046872 = 0
	return 0
}

//export nox_xxx_bookClickCreature_45B200
func nox_xxx_bookClickCreature_45B200() C.int {
	C.dword_5d4594_1046868 = 1
	C.dword_5d4594_1046872 = 1
	return 1
}

//export sub_45CFC0
func sub_45CFC0() C.int {
	// Whether the window is shown (not of the flag 0x10).
	return C.int(uint8(^nox_xxx_wndGetFlags_46ADA0(C.int(uintptr(unsafe.Pointer(C.nox_win_unk1))))) >> 4 & 1)
}

//export sub_45D9B0
func sub_45D9B0() C.int { return C.int(C.dword_5d4594_1047520) }

//export nox_xxx_buttonsGetSelectedRow_45E180
func nox_xxx_buttonsGetSelectedRow_45E180() C.int {
	return C.int((*quickBar)(C.nox_xxx_aClosewoodengat_587000_133480).Selected)
}
