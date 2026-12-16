package legacy

/*
#include "GAME2_1.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "client__gui__window.h"
#include "client__gui__guiinv.h"
#include "client__gui__guicon.h"
#include "client__gui__guirank.h"
#include "client__gui__guimeter.h"
#include "client__video__draw_common.h"
#include "common__net_list.h"
#include "common__system__team.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1062552;
extern uint32_t dword_5d4594_1062520;
extern uint32_t dword_5d4594_1049976;
extern uint32_t dword_5d4594_1049992;
extern uint32_t dword_587000_145672;
extern uint32_t dword_5d4594_1049996;
extern uint32_t dword_5d4594_1062492;
extern uint32_t dword_5d4594_1062496;
extern uint32_t dword_587000_145664;
extern uint32_t dword_5d4594_1062488;
extern uint32_t dword_5d4594_1062468;
extern uint32_t dword_5d4594_1064860;
extern uint32_t dword_5d4594_1064864;
extern uint32_t dword_587000_136184;
extern uint32_t dword_5d4594_1062516;
extern uint64_t qword_581450_9544;
extern uint32_t dword_5d4594_1062476;
extern uint32_t dword_5d4594_1062528;
extern uint32_t dword_5d4594_1062524;
extern uint32_t dword_5d4594_1064856;
extern uint32_t dword_5d4594_1049856;
extern uint32_t dword_5d4594_1049800_inventory_click_row_index;
extern uint32_t dword_5d4594_1049796_inventory_click_column_index;
extern uint32_t dword_5d4594_1062512;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1062508;
extern uint32_t dword_5d4594_1090120;
extern uint32_t dword_5d4594_1062480;
extern unsigned int nox_player_netCode_85319C;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t array_5D4594_1049872[9];
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern nox_window_yyy nox_windows_arr_1093036[7];
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];

int nox_xxx_wndButtonProc_4A7F50(nox_window* win, int ev, int a3, int a4);

static int g302_wnd_call_94(int win, int a2, int a3, int a4) {
	return nox_window_call_field_94(win, a2, a3, a4);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_466950
func sub_466950(a1 C.int) C.int {
	v5Buf, freeV5 := alloc.Calloc(4, 4)
	defer freeV5()
	v6Buf, freeV6 := alloc.Calloc(1, 332)
	defer freeV6()

	stU32(v6Buf, 24, 0)
	stU32(v6Buf, 48, 0)
	stU32(v6Buf, 32, memmap.Uint32(0x5D4594, 1049940))
	stU32(v6Buf, 40, memmap.Uint32(0x5D4594, 1049944))
	stU32(v6Buf, 56, memmap.Uint32(0x5D4594, 1049944))
	stU32(v6Buf, 68, 0x80000000)
	stU32(v6Buf, 8, 1)
	stU16(v6Buf, 72, 0)
	stU32(v6Buf, 16, uint32(a1))
	v1 := C.nox_gui_newButtonOrCheckbox_4A91A0((*C.nox_window)(intPtr(a1)), 1161, 522, 2, 20, 25, (*C.nox_window_data)(v6Buf))
	*memmap.PtrUint32(0x5D4594, 1062500) = uint32(uintptr(unsafe.Pointer(v1)))
	if v1 == nil {
		return 0
	}
	C.nox_xxx_wndSetID_46B080(v1, 9102)

	alloc.Memset(v6Buf, 0, 332)
	stU32(v6Buf, 32, memmap.Uint32(0x5D4594, 1049948))
	stU32(v6Buf, 24, 0)
	stU32(v6Buf, 48, 0)
	stU32(v6Buf, 40, memmap.Uint32(0x5D4594, 1049952))
	stU32(v6Buf, 56, memmap.Uint32(0x5D4594, 1049952))
	stU32(v6Buf, 68, 0x80000000)
	stU32(v6Buf, 8, 1)
	stU16(v6Buf, 72, 0)
	stU32(v6Buf, 16, uint32(a1))
	v3 := C.nox_gui_newButtonOrCheckbox_4A91A0((*C.nox_window)(intPtr(a1)), 1161, 522, 148, 20, 25, (*C.nox_window_data)(v6Buf))
	*memmap.PtrUint32(0x5D4594, 1062504) = uint32(uintptr(unsafe.Pointer(v3)))
	if v3 == nil {
		return 0
	}
	C.nox_xxx_wndSetID_46B080(v3, 9103)

	alloc.Memset(v6Buf, 0, 332)
	stU32(v5Buf, 8, 0)
	stU32(v6Buf, 20, 0x80000000)
	stU32(v6Buf, 44, 0x80000000)
	stU32(v6Buf, 28, 0x80000000)
	stU32(v6Buf, 36, 0x80000000)
	stU32(v6Buf, 52, 0x80000000)
	stU32(v6Buf, 8, 8)
	stU32(v6Buf, 16, uint32(a1))
	stU32(v5Buf, 12, 0)
	stU32(v5Buf, 0, 0)
	stU32(v5Buf, 4, 850)
	v4 := C.nox_gui_newSlider_4B4EE0(a1, 1033, 524, 42, 16, 91, (*C.uint32_t)(v6Buf), (*C.float)(v5Buf))
	C.dword_5d4594_1062508 = C.uint32_t(uintptr(unsafe.Pointer(v4)))
	if v4 == nil {
		return 0
	}
	C.nox_xxx_wndSetWindowProc_46B300(C.int(uintptr(unsafe.Pointer(v4))), (*[0]byte)(C.sub_466BF0))
	child400 := ldU32(intPtr(C.int(C.dword_5d4594_1062508)), 400)
	C.nox_xxx_wndSetWindowProc_46B300(C.int(child400), (*[0]byte)(C.sub_466BA0))
	stU32(intPtr(C.int(child400)), 8, 16)
	stU32(intPtr(C.int(child400)), 12, 16)
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(child400), 0, -15)
	C.sub_4B5700((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062508))), nil, nil, intPtr(C.int(memmap.Int32(0x5D4594, 1049956))), intPtr(C.int(memmap.Int32(0x5D4594, 1049960))), intPtr(C.int(memmap.Int32(0x5D4594, 1049960))))
	return 1
}

//export sub_466BA0
func sub_466BA0(a1 *C.uint32_t, a2 C.int, a3 C.uint, a4 C.int) C.int {
	if memmap.Uint32(0x5D4594, 1049848) != 0 {
		return C.sub_464BD0(C.int(uintptr(unsafe.Pointer(a1))), a2, a3)
	}
	return C.nox_xxx_wndButtonProc_4A7F50((*C.nox_window)(unsafe.Pointer(a1)), a2, C.int(a3), a4)
}

//export sub_466BF0
func sub_466BF0(a1 C.int, a2 C.int, a3 C.uint, a4 C.int) C.int {
	if memmap.Uint32(0x5D4594, 1049848) != 0 {
		return C.sub_464BD0(a1, a2, a3)
	}
	return C.nox_xxx_wndScrollBoxDraw_4B4BA0(a1, a2, a3, a4)
}

//export sub_466ED0
func sub_466ED0(a1 C.int) C.int {
	fname, freeFname := alloc.CString("identify.wnd")
	defer freeFname()
	result := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(fname)), nil)
	C.dword_5d4594_1062476 = C.uint32_t(uintptr(unsafe.Pointer(result)))
	if result != nil {
		C.sub_46AB20((*C.uint32_t)(unsafe.Pointer(result)), 200, 200)
		C.sub_46B120((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062476))), (*C.nox_window)(intPtr(a1)))
		C.nox_window_setPos_46A9B0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062476))), 51, 15)
		v2 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062476))), 9155)
		C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v2))), (*[0]byte)(C.sub_466F50))
		return 1
	}
	return 0
}

//export nox_client_invAlterWeapon_4672C0
func nox_client_invAlterWeapon_4672C0() {
	if memmap.Uint32(0x852978, 8) == 0 {
		return
	}
	if C.nox_xxx_guiCursor_477600() != 0 {
		return
	}
	if C.sub_461160(1) != 0 {
		return
	}
	v1 := C.dword_8531A0_2576
	if v1 == 0 {
		return
	}
	if ldU32(intPtr(C.int(memmap.Uint32(0x852978, 8))), 276) == 34 {
		return
	}
	v2 := C.nox_xxx_pointInRect_4281F0((*C.int2)(memmap.PtrOff(0x5D4594, 1062572)), (*C.int4)(memmap.PtrOff(0x587000, 136336)))
	if v2 == 1 {
		C.nox_xxx_cursorSetDraggedItem_477690(nil)
	}
	v3 := C.dword_5d4594_1062480
	if v3 != 0 {
		p0 := ldU32(intPtr(C.int(v3)), 0)
		if C.nox_xxx_ammoCheck_415880(C.int(ldU32(intPtr(C.int(p0)), 108))) == 2 {
			v4 := C.sub_415840(2)
			result := C.sub_461600(v4)
			if result == 0 {
				return
			}
			C.dword_5d4594_1062492 = C.uint32_t(result)
			C.nox_xxx_clientDequip_464B70(result)
			C.nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
			return
		}
		v3 = C.dword_5d4594_1062480
	}
	for i := uint(1); i < 27; i++ {
		mask := uint32(1) << i
		if mask != 2 && (mask&ldU32(intPtr(C.int(v1)), 4)) != 0 {
			v6 := C.sub_415840(C.int(mask))
			result := C.sub_461600(v6)
			if result != 0 {
				C.dword_5d4594_1062492 = C.uint32_t(result)
				C.nox_xxx_clientDequip_464B70(result)
				C.nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
				return
			}
			v3 = C.dword_5d4594_1062480
		}
	}
	if v3 != 0 {
		p0 := ldU32(intPtr(C.int(v3)), 0)
		stU32(intPtr(C.int(p0)), 128, ldU32(intPtr(C.int(v3)), 4))
		C.nox_xxx_clientEquip_4623B0(C.int(ldU32(intPtr(C.int(C.dword_5d4594_1062480)), 0)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
	}
}

//export sub_467470
func sub_467470(a1 C.int, a2 C.float) C.int {
	idx := uint8(a1)
	*memmap.PtrFloat32(0x5D4594, uintptr(1063100+4*int(idx))) = float32(a2)
	return C.int(idx)
}

//export sub_467650
func sub_467650() C.int {
	C.sub_462740()
	C.dword_5d4594_1049864 = 6
	C.nox_client_setCursorType_477610(8)
	result := C.sub_467C80()
	if result == 0 {
		result = sub_467BB0()
	}
	return result
}

//export sub_467980
func sub_467980() C.int {
	cellSize := int(unsafe.Sizeof(C.nox_client_inventory_grid_1050020[0]))
	rowCount := int(C.NOX_INVENTORY_ROW_COUNT)
	base := unsafe.Pointer(&C.nox_client_inventory_grid_1050020[0])
	for col := 0; col < rowCount; col++ {
		for row := 0; row < 4; row++ {
			v1 := unsafe.Add(base, (col+row*rowCount)*cellSize)
			if ldU32(v1, 0) != 0 {
				C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(intPtr(C.int(ldU32(v1, 0)))))
				stU32(v1, 0, 0)
			}
			stU8(v1, 140, 0)
			stU32(v1, 132, 0)
			stU32(v1, 136, 0)
		}
	}
	C.sub_462740()
	C.dword_5d4594_1049864 = 0
	C.nox_xxx_clientSetAltWeapon_461550(0)
	C.dword_5d4594_1062488 = 0
	alloc.Memset(unsafe.Pointer(&C.array_5D4594_1049872[0]), 0, 0x24)
	C.dword_5d4594_1062492 = 0
	C.dword_5d4594_1062496 = 0
	*memmap.PtrUint8(0x5D4594, 1062536) = 0
	*memmap.PtrUint32(0x5D4594, 1062540) = 0
	*memmap.PtrUint32(0x5D4594, 1062544) = 0
	*memmap.PtrUint32(0x5D4594, 1062548) = 0
	C.dword_5d4594_1062552 = 0
	C.sub_472310()
	neg225 := int32(-225)
	C.dword_587000_136184 = C.uint32_t(neg225)
	*memmap.PtrUint8(0x5D4594, 1049868) = 0
	*memmap.PtrUint8(0x5D4594, 1049869) = 0
	C.dword_5d4594_1062516 = 0
	C.dword_5d4594_1062520 = 0
	C.dword_5d4594_1062512 = 0
	C.g302_wnd_call_94(C.int(C.dword_5d4594_1062508), 16395, 0, 850)
	w32 := ldU32(intPtr(C.int(C.dword_5d4594_1062508)), 32)
	C.g302_wnd_call_94(C.int(C.dword_5d4594_1062508), 16394, C.int(ldU32(intPtr(C.int(w32)), 4)-uint32(C.dword_5d4594_1062512)), 0)
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062528), 0)
	C.sub_46AEC0(C.int(C.dword_5d4594_1062528), C.int(C.dword_5d4594_1049976))
	C.nox_xxx_wndSetID_46B080((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062528))), 9105)
	*memmap.PtrUint8(0x5D4594, 1049870) = 0
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062524), C.int(C.dword_5d4594_1049992))
	C.sub_46AEC0(C.int(C.dword_5d4594_1062524), C.int(C.dword_5d4594_1049996))
	C.nox_xxx_wndSetID_46B080((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062524))), 9107)
	return C.nox_window_set_hidden((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1062468))), 0)
}

//export sub_467BB0
func sub_467BB0() C.int {
	result := C.int(C.nox_gui_xxx_check_446360())
	if result != 0 {
		return result
	}
	result = C.sub_4AE3D0()
	if result != 0 {
		return result
	}
	result = C.nox_xxx_guiCursor_477600()
	if result != 0 {
		return result
	}
	result = C.nox_xxx_playerAnimCheck_4372B0()
	if result != 0 {
		return result
	}
	result = C.nox_xxx_get_57AF20()
	if result != 0 {
		return result
	}
	b := memmap.Uint8(0x5D4594, 1049868)
	if b == 3 || b == 0 {
		*memmap.PtrUint8(0x5D4594, 1049868) = 1
		C.nox_xxx_clientPlaySoundSpecial_452D80(789, 100)
	}
	result = C.int(C.dword_5d4594_1062516)
	C.dword_5d4594_1062512 = C.dword_5d4594_1062516
	return result
}

//export sub_467C10
func sub_467C10() C.int {
	if C.dword_5d4594_1049864 == 6 {
		return 1
	}
	if C.sub_467C80() == 0 {
		return 0
	}
	*memmap.PtrUint8(0x5D4594, 1049868) = 3
	C.nox_xxx_clientPlaySoundSpecial_452D80(790, 100)
	if C.dword_5d4594_1049864 == 5 {
		C.sub_462740()
	}
	sub_467CD0()
	return 1
}

//export nox_client_toggleInventory_467C60
func nox_client_toggleInventory_467C60() C.int {
	if C.sub_467C80() != 0 {
		return sub_467C10()
	}
	return sub_467BB0()
}

//export sub_467CD0
func sub_467CD0() C.int {
	v0 := C.int(0)
	drag := memmap.Uint32(0x5D4594, 1049848)
	if drag != 0 {
		if C.dword_5d4594_1049856 == 0 &&
			C.sub_4649B0(C.int(drag), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index)) == 0 {
			dragPtr := intPtr(C.int(memmap.Uint32(0x5D4594, 1049848)))
			C.nox_xxx_spritePickup_461660(
				C.int(ldU32(dragPtr, 128)),
				C.int(ldU32(dragPtr, 108)),
				unsafe.Add(dragPtr, 432),
			)
			dragPtr = intPtr(C.int(memmap.Uint32(0x5D4594, 1049848)))
			v2 := C.sub_461EF0(C.int(ldU32(dragPtr, 128)))
			if v2 != nil {
				v2p := unsafe.Pointer(v2)
				v2Inner := intPtr(C.int(ldU32(v2p, 0)))
				stU32(v2Inner, 132, 0)
				for idx := 0; idx < 9; idx++ {
					v4 := uint32(C.array_5D4594_1049872[idx])
					if v4 != 0 {
						found := true
						for ldU32(intPtr(C.int(v4)), 128) != ldU32(intPtr(C.int(memmap.Uint32(0x5D4594, 1049848))), 128) {
							v4 = ldU32(intPtr(C.int(v4)), 368)
							if v4 == 0 {
								found = false
								break
							}
						}
						if found {
							v2Inner = intPtr(C.int(ldU32(v2p, 0)))
							stU32(v2Inner, 132, 1)
							if ldU32(v2Inner, 136) != 0 {
								C.nox_xxx_clientSetAltWeapon_461550(0)
								stU32(intPtr(C.int(ldU32(v2p, 0))), 136, 0)
							}
						}
					}
				}
			}
		}
		*memmap.PtrUint32(0x5D4594, 1049848) = 0
		C.dword_5d4594_1049856 = 0
		C.nox_xxx_cursorResetDraggedItem_4776A0()
		v0 = 1
	}
	v5 := C.nox_xxx_wndGetCaptureMain_46AE00()
	if C.nox_window_is_child(C.nox_xxx_wndGetHandle_4676A0(), v5) == 1 {
		v6 := C.nox_xxx_wndGetCaptureMain_46AE00()
		C.nox_xxx_wndClearCaptureMain_46ADE0(v6)
	}
	return v0
}

//export nox_xxx_cmdSayDo_46A4B0
func nox_xxx_cmdSayDo_46A4B0(a1 *C.wchar2_t, a2 C.int) C.size_t {
	v2 := C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(C.nox_player_netCode_85319C))
	spBuf, freeSp := alloc.Calloc(1, 4)
	defer freeSp()
	stU16(spBuf, 0, ' ')
	v3 := C.nox_wcsspn(a1, (*C.wchar2_t)(spBuf))
	result := C.nox_wcslen(a1)
	if v3 != result {
		v5 := (*C.wchar2_t)(unsafe.Add(unsafe.Pointer(a1), uintptr(v3)*2))
		v8Buf, freeV8 := alloc.Calloc(1, 520)
		defer freeV8()
		stU8(v8Buf, 0, uint8(0xA8)) // -88 = MSG_TEXT_MESSAGE
		stU16(v8Buf, 9, 0)
		stU16(v8Buf, 1, uint16(C.nox_player_netCode_85319C))
		stU8(v8Buf, 3, 0)
		var v6 uint8
		if C.nox_xxx_cliCanTalkMB_4100F0((*C.short)(unsafe.Pointer(a1))) != 0 {
			v6 = ldU8(v8Buf, 3) | 2
		} else {
			v6 = ldU8(v8Buf, 3) | 4
		}
		stU8(v8Buf, 3, v6)
		if a2 != 0 {
			stU8(v8Buf, 3, ldU8(v8Buf, 3)|1)
		}
		stU8(v8Buf, 8, uint8(C.nox_wcslen(v5)+1))
		var v7 C.int
		if (ldU8(v8Buf, 3) & 4) != 0 {
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Add(v8Buf, 11)), v5)
			v7 = 2
		} else {
			g302_nox_sprintf_S((*C.char)(unsafe.Add(v8Buf, 11)), v5)
			v7 = 1
		}
		if v2 != nil {
			v2p := unsafe.Pointer(v2)
			stU16(v8Buf, 4, ldU16(v2p, 12))
			stU16(v8Buf, 6, ldU16(v2p, 16))
		} else {
			stU16(v8Buf, 6, 0xFFFF)
			stU16(v8Buf, 4, 0xFFFF)
		}
		result = C.size_t(C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(v8Buf), v7*C.int(ldU8(v8Buf, 8))+11))
	}
	return result
}

//export sub_46A5D0
func sub_46A5D0(a1 *C.uint32_t, a2 C.int) C.int {
	var v5, v6 C.int
	C.nox_xxx_wndShowModalMB_46A8C0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1064856))))
	C.nox_xxx_windowFocus_46B500((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1064860))))
	C.nox_xxx_drawGetStringSize_43F840(nil, (*C.ushort)(intPtr(C.int(C.dword_5d4594_1064864))), &v5, nil, 0)
	C.nox_xxx_drawGetStringSize_43F840(nil, (*C.ushort)(intPtr(C.int(C.dword_5d4594_1064864+512))), &v6, nil, 0)
	v5 += v6 + 10
	v2 := v5
	if v5 < 100 {
		v2 = 100
		v5 = v2
	} else if v5 > 320 {
		v2 = 320
		v5 = v2
	}
	C.nox_window_setPos_46A9B0(
		(*C.nox_window)(intPtr(C.int(C.dword_5d4594_1064856))),
		(C.nox_win_width-v2)/2,
		C.int(ldU32(intPtr(C.int(C.dword_5d4594_1064856)), 20)),
	)
	C.sub_46AB20(a1, v5, 20)
	return C.nox_xxx_wndEditDrawNoImage_488160(C.int(uintptr(unsafe.Pointer(a1))), a2)
}

//export sub_46A730
func sub_46A730() *C.uint32_t {
	*memmap.PtrUint32(0x5D4594, 1064876) = uint32(int32(C.nox_win_width) / 2)
	*memmap.PtrUint32(0x5D4594, 1064880) = uint32(2 * int32(C.nox_win_height) / 3)
	fname, freeFname := alloc.CString("GuiChat.wnd")
	defer freeFname()
	result := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(fname)), C.sub_46A820)
	C.dword_5d4594_1064856 = C.uint32_t(uintptr(unsafe.Pointer(result)))
	if result != nil {
		C.nox_window_setPos_46A9B0(result, C.int(memmap.Int32(0x5D4594, 1064876)), C.int(memmap.Int32(0x5D4594, 1064880)))
		child := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1064856))), 9201)
		C.dword_5d4594_1064860 = C.uint32_t(uintptr(unsafe.Pointer(child)))
		if child != nil {
			C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(child))), (*[0]byte)(C.sub_46A5D0))
			C.nox_xxx_wndSetWindowProc_46B300(C.int(C.dword_5d4594_1064860), (*[0]byte)(C.sub_46A7E0))
			C.dword_5d4594_1064864 = C.uint32_t(ldU32(intPtr(C.int(C.dword_5d4594_1064860)), 32))
			return (*C.uint32_t)(intPtr(C.int(C.dword_5d4594_1064856)))
		}
		return nil
	}
	return nil
}

//export sub_46A7E0
func sub_46A7E0(a1 *C.uint32_t, a2 C.int, a3 C.int, a4 C.int) C.int {
	if a2 != 21 || a3 != 1 {
		return C.nox_xxx_wndEditProc_487D70((*C.nox_window)(unsafe.Pointer(a1)), a2, a3, a4)
	}
	if a4 == 2 {
		C.nox_xxx_consoleEsc_49B7A0()
	}
	return 1
}

//export sub_46A820
func sub_46A820(a1 C.int, a2 C.int, a3 C.int, a4 C.int) C.int {
	if a2 == 16415 {
		if ldU16(intPtr(C.int(C.dword_5d4594_1064864)), 1052) != 0 {
			nox_xxx_cmdSayDo_46A4B0((*C.wchar2_t)(intPtr(C.int(C.dword_5d4594_1064864))), C.int(memmap.Int32(0x5D4594, 1064872)))
		}
		C.sub_46A6A0()
	}
	return 0
}

//export sub_46DCC0
func sub_46DCC0() *C.char {
	if C.dword_5d4594_1090120 == 5 {
		v23 := uint32(C.nox_common_playerInfoCount_416F40())
		v43 := v23
		*memmap.PtrUint8(0x5D4594, 1090117) = 0
		*memmap.PtrUint8(0x5D4594, 1090118) = 0
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) &&
			bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			v23--
			v43 = v23
		}
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			ip := unsafe.Pointer(i)
			v25 := ldU32(ip, 920*4)
			if (v25&1) == 0 || (v25&0x20) != 0 {
				if ldU32(ip, 527*4) == 0 {
					stU32(ip, 527*4, 0x8000000)
				}
			} else {
				stU32(ip, 527*4, ldU32(ip, 527*4)|0x80000000)
			}
		}
		v26 := uint32(0)
		if uint32(memmap.Uint8(0x5D4594, 1090117)) < v23 {
			v27 := v43
			for {
				v28 := C.nox_common_playerInfoGetFirst_416EA0()
				j := uint32(0xFFFFFFFF)
				for ; v28 != nil; v28 = C.nox_common_playerInfoGetNext_416EE0(v28) {
					vp := unsafe.Pointer(v28)
					if (ldU8(vp, 2064) != 31 || !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) &&
						ldU32(vp, 527*4) >= v26 && C.sub_46E1E0(C.int(ldU32(vp, 515*4))) == 0 && ldU32(vp, 527*4) < j {
						j = ldU32(vp, 527*4)
						v27 = uint32(uintptr(vp))
					}
				}
				v27p := intPtr(C.int(v27))
				v30 := memmap.Uint8(0x5D4594, 1090117)
				v31 := uintptr(80 * int(v30))
				*memmap.PtrUint32(0x5D4594, 1084192+v31) = ldU32(v27p, 2060)
				v32 := ldU32(v27p, 3680)
				if (v32&1) == 0 || (v32&0x20) != 0 {
					v33 := ldU32(v27p, 2108)
					if v33 == 0x8000000 {
						*memmap.PtrUint32(0x5D4594, 1084196+v31) = 0
					} else {
						*memmap.PtrUint32(0x5D4594, 1084196+v31) = v33
						*memmap.PtrUint8(0x5D4594, 1090118)++
					}
				} else {
					*memmap.PtrUint32(0x5D4594, 1084196+v31) = ldU32(v27p, 2108) + 0x80000000
				}
				*memmap.PtrUint32(0x5D4594, 1084200+v31) = uint32(ldU16(v27p, 2148))
				*memmap.PtrUint32(0x5D4594, 1084208+v31) = ldU32(v27p, 3680)
				*memmap.PtrUint32(0x5D4594, 1084204+v31) = uint32(C.sub_46E080(C.int(v27)))
				C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084132+v31)), (*C.wchar2_t)(unsafe.Add(v27p, 4704)))
				sub_46E170((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084132+uintptr(80*int(memmap.Uint8(0x5D4594, 1090117))))))
				*memmap.PtrUint8(0x5D4594, 1084188+uintptr(80*int(memmap.Uint8(0x5D4594, 1090117)))) = ldU8(v27p, 2251)
				v35 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(ldU32(v27p, 2060)))
				var v39 uint8
				if v35 != nil && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v35)))) != 0 {
					v37 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(unsafe.Pointer(v35), 4)))
					if v37 != nil {
						v39 = memmap.Uint8(0x5D4594, 1090117)
						*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v39))) = uint32(ldU8(unsafe.Pointer(v37), 57))
					} else {
						v39 = memmap.Uint8(0x5D4594, 1090117)
						*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v39))) = 0xFFFFFFFF
					}
				} else {
					v39 = memmap.Uint8(0x5D4594, 1090117)
					*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v39))) = 0xFFFFFFFF
				}
				*memmap.PtrUint8(0x5D4594, 1090117) = v39 + 1
				v26 = j
				if uint32(uint8(v39+1)) >= v43 {
					break
				}
			}
		}
		var result *C.nox_playerInfo
		for result = C.nox_common_playerInfoGetFirst_416EA0(); result != nil; result = C.nox_common_playerInfoGetNext_416EE0(result) {
			rp := unsafe.Pointer(result)
			v40 := ldU32(rp, 920*4)
			if (v40&1) == 0 || (v40&0x20) != 0 {
				if ldU32(rp, 527*4) == 0x8000000 {
					stU32(rp, 527*4, 0)
				}
			} else {
				stU32(rp, 527*4, ldU32(rp, 527*4)&0x7FFFFFFF)
			}
		}
		return (*C.char)(unsafe.Pointer(result))
	}

	if bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
		v1 := int32(-0x80000000)
		v41 := uint32(C.nox_common_playerInfoCount_416F40())
		v2 := uint32(C.nox_xxx_getTeamCounter_417DD0())
		*memmap.PtrUint8(0x5D4594, 1090116) = 0
		v42 := v2
		*memmap.PtrUint8(0x5D4594, 1090117) = 0
		*memmap.PtrUint8(0x5D4594, 1090118) = 0
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) &&
			bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			v41--
		}
		if uint32(memmap.Uint8(0x5D4594, 1090116)) < v2 {
			v3 := v2
			for {
				v4 := int32(0x7FFFFFFF)
				for k := C.nox_server_teamFirst_418B10(); k != nil; k = C.nox_server_teamNext_418B60(k) {
					kp := unsafe.Pointer(k)
					score := ldI32(kp, 13*4)
					if score >= v1 && C.sub_46E130(C.int(ldU8(kp, 57))) == 0 && score < v4 {
						v4 = score
						v3 = uint32(uintptr(kp))
					}
				}
				v3p := intPtr(C.int(v3))
				v6 := uintptr(56 * int(memmap.Uint8(0x5D4594, 1090116)))
				*memmap.PtrUint32(0x5D4594, 1087252+v6) = ldU32(v3p, 52)
				*memmap.PtrUint32(0x5D4594, 1087248+v6) = uint32(ldU8(v3p, 57))
				*memmap.PtrUint8(0x5D4594, 1087256+v6) = ldU8(v3p, 56)
				C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1087204+v6)), (*C.wchar2_t)(v3p))
				sub_46E170((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1087204+uintptr(56*int(memmap.Uint8(0x5D4594, 1090116))))))
				*memmap.PtrUint8(0x5D4594, 1090116)++
				v1 = v4
				if uint32(memmap.Uint8(0x5D4594, 1090116)) >= v42 {
					break
				}
			}
		}
		for l := C.nox_common_playerInfoGetFirst_416EA0(); l != nil; l = C.nox_common_playerInfoGetNext_416EE0(l) {
			lp := unsafe.Pointer(l)
			v8 := ldU32(lp, 920*4)
			if (v8&1) != 0 && (v8&0x20) == 0 {
				stU32(lp, 535*4, ldU32(lp, 535*4)+0xFFFF)
			}
		}
		v9 := int32(-1)
		if uint32(memmap.Uint8(0x5D4594, 1090117)) < v41 {
			v10 := v42
			for {
				v11 := C.nox_common_playerInfoGetFirst_416EA0()
				m := int32(0x7FFFFFFF)
				for ; v11 != nil; v11 = C.nox_common_playerInfoGetNext_416EE0(v11) {
					vp := unsafe.Pointer(v11)
					val := ldI32(vp, 535*4)
					if (ldU8(vp, 2064) != 31 || !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) &&
						val >= v9 && C.sub_46E1E0(C.int(ldU32(vp, 515*4))) == 0 && val < m {
						m = val
						v10 = uint32(uintptr(vp))
					}
				}
				v10p := intPtr(C.int(v10))
				v13 := memmap.Uint8(0x5D4594, 1090117)
				v14 := uintptr(80 * int(v13))
				*memmap.PtrUint32(0x5D4594, 1084192+v14) = ldU32(v10p, 2060)
				v15 := ldU32(v10p, 3680)
				if (v15&1) == 0 || (v15&0x20) != 0 {
					*memmap.PtrUint32(0x5D4594, 1084196+v14) = ldU32(v10p, 2140)
					*memmap.PtrUint8(0x5D4594, 1090118)++
				} else {
					*memmap.PtrUint32(0x5D4594, 1084196+v14) = ldU32(v10p, 2140) - 0xFFFF
				}
				*memmap.PtrUint32(0x5D4594, 1084200+v14) = uint32(ldU16(v10p, 2148))
				*memmap.PtrUint32(0x5D4594, 1084208+v14) = ldU32(v10p, 3680)
				*memmap.PtrUint32(0x5D4594, 1084204+v14) = uint32(C.sub_46E080(C.int(v10)))
				C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084132+v14)), (*C.wchar2_t)(unsafe.Add(v10p, 4704)))
				sub_46E170((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084132+uintptr(80*int(memmap.Uint8(0x5D4594, 1090117))))))
				*memmap.PtrUint8(0x5D4594, 1084188+uintptr(80*int(memmap.Uint8(0x5D4594, 1090117)))) = ldU8(v10p, 2251)
				v17 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(ldU32(v10p, 2060)))
				var v21 uint8
				if v17 != nil && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v17)))) != 0 {
					v19 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(unsafe.Pointer(v17), 4)))
					if v19 != nil {
						v21 = memmap.Uint8(0x5D4594, 1090117)
						*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v21))) = uint32(ldU8(unsafe.Pointer(v19), 57))
					} else {
						v21 = memmap.Uint8(0x5D4594, 1090117)
						*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v21))) = 0xFFFFFFFF
					}
				} else {
					v21 = memmap.Uint8(0x5D4594, 1090117)
					*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v21))) = 0xFFFFFFFF
				}
				*memmap.PtrUint8(0x5D4594, 1090117) = v21 + 1
				v9 = m
				if uint32(uint8(v21+1)) >= v41 {
					break
				}
			}
		}
		var result *C.nox_playerInfo
		for result = C.nox_common_playerInfoGetFirst_416EA0(); result != nil; result = C.nox_common_playerInfoGetNext_416EE0(result) {
			rp := unsafe.Pointer(result)
			v22 := ldU32(rp, 920*4)
			if (v22&1) != 0 && (v22&0x20) == 0 {
				stU32(rp, 535*4, ldU32(rp, 535*4)-0xFFFF)
			}
		}
		return (*C.char)(unsafe.Pointer(result))
	}

	return sub_46E4E0()
}

//export sub_46E170
func sub_46E170(a1 *C.wchar2_t) *C.ushort {
	if a1 == nil || memmap.Int32(0x5D4594, 1084036) == 0 {
		return nil
	}
	v1 := (*C.ushort)(unsafe.Pointer(a1))
	v2 := C.nox_wcslen(a1)
	var a1a C.int
	C.nox_xxx_drawGetStringSize_43F840(nil, v1, &a1a, nil, 0)
	if a1a == 0 {
		return nil
	}
	if int32(a1a)+5 > memmap.Int32(0x5D4594, 1084036) {
		idx := int(v2)
		for {
			stU16(unsafe.Pointer(v1), idx*2, 0)
			idx--
			C.nox_xxx_drawGetStringSize_43F840(nil, v1, &a1a, nil, 0)
			if int32(a1a)+5 <= memmap.Int32(0x5D4594, 1084036) {
				break
			}
		}
	}
	return v1
}

//export sub_46E4E0
func sub_46E4E0() *C.char {
	v0 := int32(0x7FFFFFFF)
	v1 := uint32(C.nox_xxx_getTeamCounter_417DD0())
	v24 := v1
	v23 := uint32(C.nox_common_playerInfoCount_416F40())
	*memmap.PtrUint8(0x5D4594, 1090116) = 0
	*memmap.PtrUint8(0x5D4594, 1090117) = 0
	*memmap.PtrUint8(0x5D4594, 1090118) = 0
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) &&
		bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		v23--
	}
	if uint32(memmap.Uint8(0x5D4594, 1090116)) < v1 {
		v2 := v1
		for {
			v3 := int32(-0x80000000)
			for i := C.nox_server_teamFirst_418B10(); i != nil; i = C.nox_server_teamNext_418B60(i) {
				ip := unsafe.Pointer(i)
				score := ldI32(ip, 13*4)
				if score <= v0 && C.sub_46E130(C.int(ldU8(ip, 57))) == 0 && score > v3 {
					v3 = score
					v2 = uint32(uintptr(ip))
				}
			}
			v2p := intPtr(C.int(v2))
			v5 := uintptr(56 * int(memmap.Uint8(0x5D4594, 1090116)))
			*memmap.PtrUint32(0x5D4594, 1087252+v5) = ldU32(v2p, 52)
			*memmap.PtrUint32(0x5D4594, 1087248+v5) = uint32(ldU8(v2p, 57))
			*memmap.PtrUint8(0x5D4594, 1087256+v5) = ldU8(v2p, 56)
			C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1087204+v5)), (*C.wchar2_t)(v2p))
			sub_46E170((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1087204+uintptr(56*int(memmap.Uint8(0x5D4594, 1090116))))))
			*memmap.PtrUint8(0x5D4594, 1090116)++
			v0 = v3
			if uint32(memmap.Uint8(0x5D4594, 1090116)) >= v24 {
				break
			}
		}
	}
	for j := C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
		jp := unsafe.Pointer(j)
		v7 := ldU32(jp, 920*4)
		if (v7&1) != 0 && (v7&0x20) == 0 {
			stU32(jp, 534*4, ldU32(jp, 534*4)-0xFFFF)
		}
	}
	v8 := int32(0x7FFFFFFF)
	if uint32(memmap.Uint8(0x5D4594, 1090117)) < v23 {
		v9 := v24
		for {
			v10 := C.nox_common_playerInfoGetFirst_416EA0()
			k := int32(-0x80000000)
			for ; v10 != nil; v10 = C.nox_common_playerInfoGetNext_416EE0(v10) {
				vp := unsafe.Pointer(v10)
				val := ldI32(vp, 534*4)
				if (ldU8(vp, 2064) != 31 || !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) &&
					val <= v8 && C.sub_46E1E0(C.int(ldU32(vp, 515*4))) == 0 && val > k {
					k = val
					v9 = uint32(uintptr(vp))
				}
			}
			v9p := intPtr(C.int(v9))
			v12 := memmap.Uint8(0x5D4594, 1090117)
			v13 := uintptr(80 * int(v12))
			*memmap.PtrUint32(0x5D4594, 1084192+v13) = ldU32(v9p, 2060)
			v14 := ldU32(v9p, 3680)
			if (v14&1) == 0 || (v14&0x20) != 0 {
				*memmap.PtrUint32(0x5D4594, 1084196+v13) = ldU32(v9p, 2136)
				*memmap.PtrUint8(0x5D4594, 1090118)++
			} else {
				*memmap.PtrUint32(0x5D4594, 1084196+v13) = ldU32(v9p, 2136) + 0xFFFF
			}
			*memmap.PtrUint32(0x5D4594, 1084200+v13) = uint32(ldU16(v9p, 2148))
			*memmap.PtrUint32(0x5D4594, 1084204+v13) = uint32(C.sub_46E080(C.int(v9)))
			*memmap.PtrUint32(0x5D4594, 1084208+v13) = ldU32(v9p, 3680)
			C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084132+v13)), (*C.wchar2_t)(unsafe.Add(v9p, 4704)))
			sub_46E170((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1084132+uintptr(80*int(memmap.Uint8(0x5D4594, 1090117))))))
			*memmap.PtrUint8(0x5D4594, 1084188+uintptr(80*int(memmap.Uint8(0x5D4594, 1090117)))) = ldU8(v9p, 2251)
			v16 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(ldU32(v9p, 2060)))
			var v20 uint8
			if v16 != nil && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v16)))) != 0 {
				v18 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(unsafe.Pointer(v16), 4)))
				if v18 != nil {
					v20 = memmap.Uint8(0x5D4594, 1090117)
					*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v20))) = uint32(ldU8(unsafe.Pointer(v18), 57))
				} else {
					v20 = memmap.Uint8(0x5D4594, 1090117)
					*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v20))) = 0xFFFFFFFF
				}
			} else {
				v20 = memmap.Uint8(0x5D4594, 1090117)
				*memmap.PtrUint32(0x5D4594, 1084184+uintptr(80*int(v20))) = 0xFFFFFFFF
			}
			*memmap.PtrUint8(0x5D4594, 1090117) = v20 + 1
			v8 = k
			if uint32(uint8(v20+1)) >= v23 {
				break
			}
		}
	}
	var result *C.nox_playerInfo
	for result = C.nox_common_playerInfoGetFirst_416EA0(); result != nil; result = C.nox_common_playerInfoGetNext_416EE0(result) {
		rp := unsafe.Pointer(result)
		v22 := ldU32(rp, 920*4)
		if (v22&1) != 0 && (v22&0x20) == 0 {
			stU32(rp, 534*4, ldU32(rp, 534*4)+0xFFFF)
		}
	}
	return (*C.char)(unsafe.Pointer(result))
}

//export sub_46FFD0
func sub_46FFD0() C.uchar {
	C.sub_46DB80()
	C.sub_46F8F0(0, 0)
	result := C.uchar(memmap.Uint8(0x5D4594, 1090117))
	v23 := 0
	if result != 0 {
		v1 := 1
		v2 := memmap.PtrOff(0x5D4594, 1084184)
		for {
			v3 := C.nox_common_playerInfoGetByID_417040(C.int(ldU32(v2, 8)))
			v4 := unsafe.Pointer(v3)
			if v3 != nil && ldU32(v4, 1198*4) != 0 {
				var v21 uint8
				if (ldU8(v2, 24) & 1) != 0 {
					v21 = 9
				} else if ldI32(v2, 0) == -1 {
					v21 = 4
				} else {
					v5 := C.sub_46FE60(C.int(ldU32(v2, 0)))
					v21 = uint8(C.sub_46FEB0(v5))
				}
				if ldU32(v2, 8) == uint32(C.nox_player_netCode_85319C) {
					w32 := ldU32(intPtr(C.int(memmap.Uint32(0x5D4594, 1090060))), 32)
					C.dword_587000_145672 = C.uint32_t(int32(ldI16(intPtr(C.int(w32)), 46)))
					*memmap.PtrUint32(0x5D4594, 1088996) = 0
				}
				v6 := v21
				g302_sub_46DC30_ptr(C.int(memmap.Int32(0x5D4594, 1090060)), C.uchar(v21), (*C.wchar2_t)(memmap.PtrOff(0x587000, 147828)), unsafe.Add(v2, -52))
				g302_sub_46DC30_int(C.int(memmap.Int32(0x5D4594, 1090076)), C.uchar(v6), (*C.wchar2_t)(memmap.PtrOff(0x587000, 147836)), C.int(ldU8(v4, 4816)))
				v7 := ldU32(v2, 8)
				v8 := int32(ldU8(v4, 2282))
				v22 := uint8(4)
				if v7 == uint32(C.nox_player_netCode_85319C) {
					v9 := C.sub_470CD0()
					v25 := float32(float64(v9))
					v10 := C.sub_470CC0()
					v16 := float32(float64(v10) / float64(v25) * 100.0)
					v8 = int32(C.nox_float2int(C.float(v16)))
				}
				if v8 > 25 {
					if v8 <= 50 {
						v22 = 15
					}
				} else {
					v22 = 6
				}
				g302_sub_46DC30_int(C.int(memmap.Int32(0x5D4594, 1090084)), C.uchar(v22), (*C.wchar2_t)(memmap.PtrOff(0x587000, 147844)), C.int(v8))
				g302_sub_46DC30_int(C.int(memmap.Int32(0x5D4594, 1090092)), C.uchar(v6), (*C.wchar2_t)(memmap.PtrOff(0x587000, 147856)), C.int(memmap.Uint32(0x5D4594, uintptr(1084056+4*int(ldU8(v2, 4))))))
				var v26 C.uint8_t
				v11 := C.sub_46FB50(C.int(ldU32(v2, 20)), &v26)
				C.sub_46DC60(C.int(memmap.Int32(0x5D4594, 1090068)), C.uchar(v26), C.int(uintptr(unsafe.Pointer(v11))))
				if ldU8(v4, 4824) != 0 {
					var v19, v18 C.uint
					var v28, v27 C.int
					C.nox_client_wndGetPosition_46AA60((*C.nox_window)(intPtr(C.int(memmap.Uint32(0x5D4594, 1090068)))), &v19, &v18)
					C.nox_window_get_size((*C.nox_window)(intPtr(C.int(memmap.Uint32(0x5D4594, 1090068)))), &v28, &v27)
					v12 := ldU32(intPtr(C.int(memmap.Uint32(0x5D4594, 1090068))), 32)
					x := int32(v19) + 5
					lineH := int32(ldI16(intPtr(C.int(v12)), 2))
					y := int32(v18) + lineH/2 + lineH*int32(v1) - 1
					C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
					C.nox_video_drawCircleColored_4C3270(C.int(x), C.int(y), 2, C.int(C.nox_color_white_2523948))
					C.nox_client_drawAddPoint_49F500(C.int(x+2), C.int(y))
					C.nox_client_drawAddPoint_49F500(C.int(x+9), C.int(y))
					C.nox_client_drawLineFromPoints_49E4B0()
					C.nox_client_drawAddPoint_49F500(C.int(x+9), C.int(y))
					C.nox_client_drawAddPoint_49F500(C.int(x+9), C.int(y+3))
					C.nox_client_drawLineFromPoints_49E4B0()
					C.nox_client_drawAddPoint_49F500(C.int(x+7), C.int(y))
					C.nox_client_drawAddPoint_49F500(C.int(x+7), C.int(y+2))
					C.nox_client_drawLineFromPoints_49E4B0()
				}
				if ldU8(v4, 4825) != 0 {
					var v17, v20 C.uint
					var v30, v29 C.int
					C.nox_client_wndGetPosition_46AA60((*C.nox_window)(intPtr(C.int(memmap.Uint32(0x5D4594, 1090068)))), &v17, &v20)
					C.nox_window_get_size((*C.nox_window)(intPtr(C.int(memmap.Uint32(0x5D4594, 1090068)))), &v30, &v29)
					x := int32(v17) + 5
					v14 := ldU32(intPtr(C.int(memmap.Uint32(0x5D4594, 1090068))), 32)
					if ldU8(v4, 4824) == 1 {
						x += 15
					}
					lineH := int32(ldI16(intPtr(C.int(v14)), 2))
					y := int32(v20) + lineH/2 + lineH*int32(v1) - 1
					C.nox_client_drawSetColor_434460(C.int(C.nox_color_yellow_2589772))
					C.nox_video_drawCircleColored_4C3270(C.int(x), C.int(y), 2, C.int(C.nox_color_yellow_2589772))
					C.nox_client_drawAddPoint_49F500(C.int(x+2), C.int(y))
					C.nox_client_drawAddPoint_49F500(C.int(x+9), C.int(y))
					C.nox_client_drawLineFromPoints_49E4B0()
					C.nox_client_drawAddPoint_49F500(C.int(x+9), C.int(y))
					C.nox_client_drawAddPoint_49F500(C.int(x+9), C.int(y+3))
					C.nox_client_drawLineFromPoints_49E4B0()
					C.nox_client_drawAddPoint_49F500(C.int(x+7), C.int(y))
					C.nox_client_drawAddPoint_49F500(C.int(x+7), C.int(y+2))
					C.nox_client_drawLineFromPoints_49E4B0()
				}
				v1++
			}
			result = C.uchar(v23 + 1)
			v2 = unsafe.Add(v2, 80)
			v23++
			if v23 >= int(memmap.Uint8(0x5D4594, 1090117)) {
				break
			}
		}
		C.dword_587000_145664 = 1
	} else {
		C.dword_587000_145664 = 1
	}
	return result
}

//export sub_470DE0
func sub_470DE0() C.int {
	result := C.int(C.nox_player_netCode_85319C)
	if result != 0 {
		v1 := int32(C.nox_windows_arr_1093036[0].field_1)
		if v1 >= 1 {
			f2 := int32(C.nox_windows_arr_1093036[0].field_2)
			mul := int32(-858993458)
			result = C.int(mul * f2)
			v2 := (2 * f2) / 5
			v3 := v2
			if v1 < v2 {
				fps := uint32(C.gameFPS())
				*memmap.PtrUint32(0x5D4594, 1091960) = fps/3 + uint32(v1)*((3*fps)>>2)/uint32(v2)
				if bool(C.nox_xxx_checkKeybTimeout_4160F0(4, C.uint(memmap.Uint32(0x5D4594, 1091960)-1))) {
					result = 1
					C.nox_xxx_clientPlaySoundSpecial_452D80(896, C.int(66*(v3-v1)/v3+33))
					result = C.nox_xxx_setKeybTimeout_4160D0(4)
				} else {
					result = 0
				}
			}
		}
	}
	return result
}

//export sub_470E90
func sub_470E90(a1 C.int, a2 C.int) C.int {
	switch a2 {
	case 5:
		nox_client_invAlterWeapon_4672C0()
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

//export nox_win_init_cur_weapon
func nox_win_init_cur_weapon(a1 *C.nox_window, a2 C.int, a3 C.int, w C.int, h C.int) {
	C.nox_windows_arr_1093036[4].win = C.nox_window_new(a1, 0x408, a2, a3, w, h, nil)
	C.nox_window_set_all_funcs(C.nox_windows_arr_1093036[4].win, (*[0]byte)(C.sub_470E90), (*[0]byte)(C.sub_470F40_draw), C.sub_4710B0)
	C.nox_windows_arr_1093036[4].win.widget_data = unsafe.Pointer(uintptr(4))
}

//export sub_470F40_draw
func sub_470F40_draw(win *C.nox_window) C.int {
	v18 := 1
	idx := int(uintptr(win.widget_data))
	v3 := unsafe.Pointer(&C.nox_windows_arr_1093036[idx])
	var v14, v16 C.uint
	C.nox_client_wndGetPosition_46AA60(win, &v14, &v16)
	var w, h C.int
	C.nox_window_get_size(win, &w, &h)
	v4 := int32(w) / 2
	v17 := v4 + int32(v14)
	v5 := int32(h)/2 + int32(v16)

	v6 := ldI32(v3, 8)
	var v12 int32
	if v6 != 0 {
		v12 = (ldI32(v3, 4) << 8) / v6
	} else {
		v18 = 0
	}
	stU32(v3, 16, ldU32(v3, 12))
	if v18 == 0 {
		C.sub_465D50_draw(C.int(uintptr(unsafe.Pointer(win))))
		return 1
	}
	if v12 >= 256 {
		v7 := C.sub_4678D0()
		if v7 != 0 {
			v7p := intPtr(v7)
			v8 := float64(ldU16(v7p, 292))
			v9 := float64(ldU16(v7p, 294))
			if v8 < v9*memmap.Float64(0x581450, 9608) {
				stU32(v3, 16, memmap.Uint32(0x85B3FC, 940))
				v12 = 1
			} else if v8 < v9*math.Float64frombits(uint64(C.qword_581450_9544)) {
				stU32(v3, 16, uint32(C.nox_color_yellow_2589772))
				v12 = 1
			} else {
				v18 = 0
				v12 = 1
			}
		} else {
			v18 = 0
			v12 = 1
		}
	}
	if v18 != 0 {
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(0x40)
		C.sub_4AE6F0(C.int(v17), C.int(v5), C.int(v4), C.int(v12), C.int(ldU32(v3, 16)))
		C.nox_client_drawEnableAlpha_434560(0)
	}
	C.sub_465D50_draw(C.int(uintptr(unsafe.Pointer(win))))
	return 1
}

func g302_nox_sprintf_S(dst *C.char, src *C.wchar2_t) C.int {
	return C.int(noxSprintfG(unsafe.Pointer(dst), "%S", src))
}

func g302_sub_46DC30_ptr(a1 C.int, a2 C.uchar, fmt *C.wchar2_t, arg unsafe.Pointer) C.int {
	return C.int(sub_46DC30(C.int(a1), C.uchar(a2), fmt, arg))
}

func g302_sub_46DC30_int(a1 C.int, a2 C.uchar, fmt *C.wchar2_t, arg C.int) C.int {
	return C.int(sub_46DC30(C.int(a1), C.uchar(a2), fmt, arg))
}
