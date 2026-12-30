package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func ctest289SpritePickup(a1, a2 int, a3 *server.ModifierInitData) int {
	return int(nox_xxx_spritePickup_461660(int32(a1), int32(a2), a3))
}
func ctest289Sub461A80(a1 int) { sub_461A80(int32(a1)) }
func ctest289Sub462040(a1 int) { sub_462040(int32(a1)) }
func ctest289Sub462740() int   { return int(sub_462740()) }
func ctest289Sub4627F0(a1 *uint32) int {
	return int(sub_4627F0((*uint32)(unsafe.Pointer(a1))))
}
func ctest289MakePlayerStatsDlg(a1 *int32) {
	nox_client_makePlayerStatsDlg_463880((*int32)(unsafe.Pointer(a1)))
}
func ctest289Sub4649B0(a1 *client.Drawable, a2 int, a3 int) int {
	return int(sub_4649B0(a1, int32(a2), int32(a3)))
}
func ctest289Sub464BD0(a1, a2 int, a3 uint32) int {
	return int(sub_464BD0(int32(a1), int32(a2), uint32(a3)))
}
func ctest289CliInventorySpriteUpd() { nox_xxx_cliInventorySpriteUpd_465A30() }
func ctest289Sub466160() int         { return int(sub_466160()) }
func ctest289Sub4661D0() int         { return int(sub_4661D0()) }
func ctest289Sub466660(a1 int, pt *int2) *uint16 {
	return (*uint16)(unsafe.Pointer(sub_466660(int32(a1), pt)))
}
func ctest289OnHoverSub(a1, a2 int, a3 uint32) int {
	return int(nox_xxx_inventroryOnHovewerSub_4667E0(int32(a1), int32(a2), uint32(a3)))
}
func ctest289Sub466E20(a1 *uint32) int {
	return int(sub_466E20((*uint32)(unsafe.Pointer(a1))))
}
func ctest289NameSignInit() int { return int(nox_xxx_inventoryNameSignInit_4671E0()) }
func ctest289Sub467750(a1 int, a2 int8) int {
	return int(sub_467750(int32(a1), int8(a2)))
}

func ctest289SetPlayerPtr(p uint32)  { dword_8531A0_2576 = uint32(p) }
func ctest289GetPlayerPtr() uint32   { return uint32(dword_8531A0_2576) }
func ctest289SetQuestLevel(v uint32) { dword_5d4594_1049844 = uint32(v) }
func ctest289SetInvWins(wMain, wID uint32) {
	dword_5d4594_1062456 = uint32(wMain)
	dword_5d4594_1062476 = uint32(wID)
}
func ctest289SetInvState(altWep, altID, skipID, mode, idItem, idPrev uint32) {
	dword_5d4594_1062480 = uint32(altWep)
	dword_5d4594_1062484 = uint32(altID)
	dword_5d4594_1062560 = uint32(skipID)
	dword_5d4594_1049864 = uint32(mode)
	dword_5d4594_1063116 = uint32(idItem)
	dword_5d4594_1063120 = uint32(idPrev)
}
func ctest289GetIDState() (uint32, uint32, uint32) {
	return uint32(dword_5d4594_1063116), uint32(dword_5d4594_1063120), uint32(dword_5d4594_1049864)
}
func ctest289ClearGrid() {
	for i := range nox_client_inventory_grid_1050020 {
		nox_client_inventory_grid_1050020[i] = nox_inventory_cell_t{}
	}
	for i := range array_5D4594_1049872 {
		array_5D4594_1049872[i] = 0
	}
	dword_5d4594_1049796_inventory_click_column_index = 0
	dword_5d4594_1049800_inventory_click_row_index = 0
	dword_5d4594_1063636 = 0
}
func ctest289GridCellPtr(idx int) unsafe.Pointer {
	return unsafe.Pointer(&nox_client_inventory_grid_1050020[idx])
}
