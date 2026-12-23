package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1062552;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1062488;
extern uint32_t dword_5d4594_1064868;
extern uint32_t dword_5d4594_1096252;
extern uint32_t dword_5d4594_1049508;
extern nox_window* dword_5d4594_1062452;
extern nox_window* dword_5d4594_1090048;
extern uint32_t dword_5d4594_1090120;
extern uint32_t nox_xxx_minimap_587000_149232;
extern uint32_t dword_5d4594_1062480;
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];
extern nox_window_yyy nox_windows_arr_1093036[7];
extern uint32_t dword_5d4594_1096260;
extern uint32_t dword_5d4594_1096264;
extern uint32_t dword_5d4594_1090280;
extern uint32_t dword_5d4594_1090284;
extern uint32_t dword_8531A0_2576;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME2_1.c that use globals, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export sub_460D40
func sub_460D40() C.int { return C.int(bool2int(C.dword_5d4594_1049508 != 0)) }

//export sub_4611A0
func sub_4611A0() C.int { return C.int(C.dword_5d4594_1047932) }

//export sub_467490
func sub_467490(a1 C.int) C.int {
	C.dword_5d4594_1062552 = C.uint32_t(a1)
	return a1
}

//export sub_4674A0
func sub_4674A0() C.int { return C.int(C.dword_5d4594_1062552) }

//export sub_467590
func sub_467590() C.int {
	pl := intPtr(C.int(C.dword_8531A0_2576))
	if pl == nil {
		return 1
	}
	return C.int(int8(AsPlayerP(pl).Level))
}

//export sub_4675B0
func sub_4675B0() C.int { return C.int(C.dword_5d4594_1049864) }

//export sub_467680
func sub_467680() {
	if C.dword_5d4594_1049864 == 6 {
		C.dword_5d4594_1049864 = 0
	}
}

//export nox_xxx_wndGetHandle_4676A0
func nox_xxx_wndGetHandle_4676A0() *C.nox_window { return C.dword_5d4594_1062452 }

//export sub_467740
func sub_467740(a1 C.int) C.int {
	C.dword_5d4594_1062488 = C.uint32_t(a1)
	return a1
}

//export sub_467810
func sub_467810(a1, a2 C.int) C.int {
	if a1 < 0 || a2 < 0 || a1 >= 4 || a2 >= 20 {
		return 0
	}
	return C.int(C.nox_client_inventory_grid_1050020[a2+C.NOX_INVENTORY_ROW_COUNT*a1].field_140)
}

//export sub_467870
func sub_467870(a1, a2 C.int) *C.char {
	if a1 < 0 || a2 < 0 || a1 >= 4 || a2 >= 20 {
		return nil
	}
	return (*C.char)(unsafe.Pointer(&C.nox_client_inventory_grid_1050020[a2+C.NOX_INVENTORY_ROW_COUNT*a1].field_4))
}

type playerStats4 struct {
	_         [2243]byte
	MaxMana   [4]byte
	MaxHealth [4]byte
}

//export sub_4678B0
func sub_4678B0() C.int {
	if C.dword_5d4594_1062480 == 0 {
		return 0
	}
	return C.int((*C.nox_inventory_cell_t)(intPtr(C.int(C.dword_5d4594_1062480))).field_4)
}

//export sub_4678C0
func sub_4678C0() C.int { return C.int(C.dword_5d4594_1062488) }

//export sub_46A4A0
func sub_46A4A0() C.int { return C.int(C.dword_5d4594_1064868) }

//export sub_4706A0
func sub_4706A0() C.int {
	return C.int(bool2int(C.dword_5d4594_1090048 != nil && C.dword_5d4594_1090120 != 0))
}

//export nox_xxx_playerGet_470A90
func nox_xxx_playerGet_470A90() C.int { return C.int(C.dword_5d4594_1096252) }

// The health (0) and mana (1) meters, at nox_windows_arr_1093036.

//export sub_470C40
func sub_470C40(a1 C.int) C.int {
	C.dword_5d4594_1096264 = C.uint32_t(a1)
	m := &C.nox_windows_arr_1093036[0]
	if a1 != 0 {
		res := memmap.Uint32(0x5D4594, 1091964)
		m.color_1 = C.uint32_t(res)
		m.color_2 = C.uint32_t(memmap.Uint32(0x5D4594, 1092992))
		return C.int(res)
	}
	m.color_1 = C.dword_5d4594_1090284
	m.color_2 = C.dword_5d4594_1090280
	return C.int(C.dword_5d4594_1090280)
}

//export nox_xxx_cliSetTotalHealth_470C80
func nox_xxx_cliSetTotalHealth_470C80(a1, a2 C.int) C.int {
	if pl := intPtr(C.int(C.dword_8531A0_2576)); pl != nil {
		binary.LittleEndian.PutUint32((*playerStats4)(pl).MaxHealth[:], uint32(a2))
	}
	C.nox_windows_arr_1093036[0].field_2 = C.uint32_t(a2)
	C.nox_windows_arr_1093036[0].field_1 = C.uint32_t(a1)
	C.dword_5d4594_1096260 = 32
	return a1
}

//export sub_470CB0
func sub_470CB0(a1 C.int) C.int {
	C.nox_windows_arr_1093036[0].field_1 = C.uint32_t(a1)
	return a1
}

//export sub_470CC0
func sub_470CC0() C.int { return C.int(C.nox_windows_arr_1093036[0].field_1) }

//export sub_470CD0
func sub_470CD0() C.int { return C.int(C.nox_windows_arr_1093036[0].field_2) }

//export nox_xxx_cliSetManaAndMax_470CE0
func nox_xxx_cliSetManaAndMax_470CE0(a1, a2 C.int) C.int {
	if pl := intPtr(C.int(C.dword_8531A0_2576)); pl != nil {
		binary.LittleEndian.PutUint32((*playerStats4)(pl).MaxMana[:], uint32(a2))
	}
	C.nox_windows_arr_1093036[1].field_2 = C.uint32_t(a2)
	C.nox_windows_arr_1093036[1].field_1 = C.uint32_t(a1)
	C.dword_5d4594_1096260 = 32
	return a1
}

//export nox_xxx_cliSetMana_470D10
func nox_xxx_cliSetMana_470D10(a1 C.int) C.int {
	C.nox_windows_arr_1093036[1].field_1 = C.uint32_t(a1)
	return a1
}

//export nox_xxx_cliGetMana_470DD0
func nox_xxx_cliGetMana_470DD0() C.int { return C.int(C.nox_windows_arr_1093036[1].field_1) }

//export nox_client_mapZoomIn_4724E0
func nox_client_mapZoomIn_4724E0() {
	C.nox_xxx_minimap_587000_149232 -= 10
	if int32(C.nox_xxx_minimap_587000_149232) < 500 {
		C.nox_xxx_minimap_587000_149232 = 500
	}
}

//export nox_client_mapZoomOut_472500
func nox_client_mapZoomOut_472500() {
	C.nox_xxx_minimap_587000_149232 += 10
	if C.nox_xxx_minimap_587000_149232 > 4000 {
		C.nox_xxx_minimap_587000_149232 = 4000
	}
}

//export nox_xxx_cliSetMinimapZoom_472520
func nox_xxx_cliSetMinimapZoom_472520(a1 C.int) C.int {
	C.nox_xxx_minimap_587000_149232 = C.uint32_t(a1)
	return a1
}
