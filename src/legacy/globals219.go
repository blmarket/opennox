package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "client__gui__window.h"
extern uint32_t dword_587000_145672;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t dword_5d4594_1316708;
extern int (*func_587000_154944)(int, int);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the draws of the points of the ranks, of the free teams, of the settings of the
// advanced servers, and of the draws of the edges of the tiles, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_418A10
func sub_418A10() *C.char {
	// The first team of no word at 60, or a new team (of a free id) if there is none.
	t := nox_server_teamFirst_418B10()
	for t != nil && asTeam(t).Ind60() != 0 {
		t = nox_server_teamNext_418B60(t)
	}
	if t == nil {
		return (*C.char)(unsafe.Pointer(nox_xxx_teamCreate_4186D0(0)))
	}
	return (*C.char)(unsafe.Pointer(t))
}

//export sub_46FAE0
func sub_46FAE0() {
	// A yellow point (of a radius of 3) right of the window of the heading of the ranks (of the
	// windows at 1090060, of the index at 1088996), at the middle of the row (at 145672 of 0x587000)
	// of its list (of the height of its rows at 2 of its data at 32, signed).
	win := *memmap.PtrPtr(0x5D4594, uintptr(1090060+4*memmap.Uint32(0x5D4594, 1088996)))
	var x, y C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(win), &x, &y)
	h := int32(int16((*gui.ScrollListBoxData)(AsWindowP(win).WidgetData).Line_height))
	y += C.uint(uint32(C.dword_587000_145672)*uint32(h) + uint32(h/2))
	nox_client_drawSetColor_434460(int(C.nox_color_yellow_2589772))
	nox_xxx_drawPointMB_499B70(int(int32(x+1)), int(int32(y)), 3)
}

//export sub_4BDF70
func sub_4BDF70(a1 *C.int) C.int {
	// Sets the settings of the servers of a1 (by sub_4BDF90, of its result) if there is the window
	// of the advanced servers (at 1316708); else 0.
	if C.dword_5d4594_1316708 == 0 {
		return 0
	}
	return sub_4BDF90(a1)
}

//export nox_xxx_tileCallDrawEdges_481BF0
func nox_xxx_tileCallDrawEdges_481BF0(a1, a2 C.int) {
	// Calls the function of the draws of the edges (at func_587000_154944, read for each call) of
	// a1 and each edge of the list from a2 (of their nexts at 16, read after each call).
	for i := a2; i != 0; i = C.int(uintptr(unsafe.Pointer((*C.nox_tile_t)(intPtr(i)).next))) {
		ccall.CallIntInt2(unsafe.Pointer(C.func_587000_154944), int(a1), int(i))
	}
}
