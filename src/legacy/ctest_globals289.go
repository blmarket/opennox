package legacy

/*
#include "defs.h"
#include "client__gui__guiinv.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1049844;
extern uint32_t dword_5d4594_1062456;
extern uint32_t dword_5d4594_1062476;
extern uint32_t dword_5d4594_1062480;
extern uint32_t dword_5d4594_1062484;
extern uint32_t dword_5d4594_1062560;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1063116;
extern uint32_t dword_5d4594_1063120;
extern uint32_t dword_5d4594_1063636;
extern uint32_t dword_5d4594_1049796_inventory_click_column_index;
extern uint32_t dword_5d4594_1049800_inventory_click_row_index;
extern uint32_t array_5D4594_1049872[9];
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];
*/
import "C"
import "unsafe"

func ctest289SpritePickup(a1, a2 int, a3 unsafe.Pointer) int {
	return int(C.nox_xxx_spritePickup_461660(C.int(a1), C.int(a2), a3))
}
func ctest289Sub461A80(a1 int) { C.sub_461A80(C.int(a1)) }
func ctest289Sub462040(a1 int) { C.sub_462040(C.int(a1)) }
func ctest289Sub462740() int   { return int(C.sub_462740()) }
func ctest289Sub4627F0(a1 *uint32) int {
	return int(C.sub_4627F0((*C.uint32_t)(unsafe.Pointer(a1))))
}
func ctest289MakePlayerStatsDlg(a1 *int32) {
	C.nox_client_makePlayerStatsDlg_463880((*C.int)(unsafe.Pointer(a1)))
}
func ctest289Sub4649B0(a1, a2, a3 int) int {
	return int(C.sub_4649B0(C.int(a1), C.int(a2), C.int(a3)))
}
func ctest289Sub464BD0(a1, a2 int, a3 uint32) int {
	return int(C.sub_464BD0(C.int(a1), C.int(a2), C.uint(a3)))
}
func ctest289CliInventorySpriteUpd() { C.nox_xxx_cliInventorySpriteUpd_465A30() }
func ctest289Sub466160() int         { return int(C.sub_466160()) }
func ctest289Sub4661D0() int         { return int(C.sub_4661D0()) }
func ctest289Sub466660(a1 int, pt *int32) *uint16 {
	return (*uint16)(unsafe.Pointer(C.sub_466660(C.int(a1), (*C.int2)(unsafe.Pointer(pt)))))
}
func ctest289OnHoverSub(a1, a2 int, a3 uint32) int {
	return int(C.nox_xxx_inventroryOnHovewerSub_4667E0(C.int(a1), C.int(a2), C.uint(a3)))
}
func ctest289Sub466E20(a1 *uint32) int {
	return int(C.sub_466E20((*C.uint32_t)(unsafe.Pointer(a1))))
}
func ctest289NameSignInit() int { return int(C.nox_xxx_inventoryNameSignInit_4671E0()) }
func ctest289Sub467750(a1 int, a2 int8) int {
	return int(C.sub_467750(C.int(a1), C.char(a2)))
}

func ctest289SetPlayerPtr(p uint32)      { C.dword_8531A0_2576 = C.uint32_t(p) }
func ctest289GetPlayerPtr() uint32       { return uint32(C.dword_8531A0_2576) }
func ctest289SetQuestLevel(v uint32)     { C.dword_5d4594_1049844 = C.uint32_t(v) }
func ctest289SetInvWins(wMain, wID uint32) {
	C.dword_5d4594_1062456 = C.uint32_t(wMain)
	C.dword_5d4594_1062476 = C.uint32_t(wID)
}
func ctest289SetInvState(altWep, altID, skipID, mode, idItem, idPrev uint32) {
	C.dword_5d4594_1062480 = C.uint32_t(altWep)
	C.dword_5d4594_1062484 = C.uint32_t(altID)
	C.dword_5d4594_1062560 = C.uint32_t(skipID)
	C.dword_5d4594_1049864 = C.uint32_t(mode)
	C.dword_5d4594_1063116 = C.uint32_t(idItem)
	C.dword_5d4594_1063120 = C.uint32_t(idPrev)
}
func ctest289GetIDState() (uint32, uint32, uint32) {
	return uint32(C.dword_5d4594_1063116), uint32(C.dword_5d4594_1063120), uint32(C.dword_5d4594_1049864)
}
func ctest289ClearGrid() {
	for i := range C.nox_client_inventory_grid_1050020 {
		C.nox_client_inventory_grid_1050020[i] = C.nox_inventory_cell_t{}
	}
	for i := range C.array_5D4594_1049872 {
		C.array_5D4594_1049872[i] = 0
	}
	C.dword_5d4594_1049796_inventory_click_column_index = 0
	C.dword_5d4594_1049800_inventory_click_row_index = 0
	C.dword_5d4594_1063636 = 0
}
func ctest289GridCellPtr(idx int) unsafe.Pointer {
	return unsafe.Pointer(&C.nox_client_inventory_grid_1050020[idx])
}
