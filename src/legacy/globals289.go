package legacy

/*
#include "client__drawable__drawable.h"
#include "client__gui__guimsg.h"
#include "client__gui__tooltip.h"
#include "common__magic__speltree.h"
#include "common__object__modifier.h"
#include "common__strman.h"
#include "input_common.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME5_2.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1049844;
extern uint32_t dword_5d4594_1049808;
extern uint32_t dword_5d4594_1062484;
extern uint32_t dword_5d4594_1062556;
extern uint32_t dword_5d4594_1062564;
extern uint32_t dword_5d4594_1062560;
extern uint32_t dword_5d4594_1049804;
extern uint32_t dword_5d4594_1062496;
extern uint32_t dword_5d4594_1063120;
extern uint32_t dword_5d4594_1062488;
extern uint32_t dword_5d4594_1062516;
extern uint32_t dword_5d4594_1062476;
extern uint32_t dword_5d4594_1049856;
extern uint32_t dword_5d4594_1049800_inventory_click_row_index;
extern uint32_t dword_5d4594_1062456;
extern uint32_t dword_5d4594_1063636;
extern uint32_t dword_5d4594_1049796_inventory_click_column_index;
extern uint32_t dword_5d4594_1062512;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1063116;
extern uint32_t dword_5d4594_1062480;
extern uint32_t array_5D4594_1049872[9];
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_red_2589776;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_cyan_2649820;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_violet_2598268;
extern uint32_t nox_color_black_2650656;
extern uint32_t nox_color_orange_2614256;

extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const guiinvFile289 = "C:\\NoxPost\\src\\Client\\Gui\\guiinv.c"

//export nox_xxx_spritePickup_461660
func nox_xxx_spritePickup_461660(a1 C.int, a2 C.int, a3 unsafe.Pointer) C.int {
	var a4 C.int2
	u2 := uint32(a2)
	if u2 != uint32(C.dword_5d4594_1062560) &&
		u2 != memmap.Uint32(0x5D4594, 1049728) &&
		u2 != memmap.Uint32(0x5D4594, 1049724) &&
		u2 != uint32(C.dword_5d4594_1062556) &&
		u2 != uint32(C.dword_5d4594_1062564) {
		v3 := C.sub_461970(a1, a2)
		if v3 != nil {
			drPtr := *(*uintptr)(unsafe.Pointer(v3))
			if (*(*uint8)(unsafe.Pointer(drPtr + 112)) & 0x10) != 0 {
				C.sub_472310()
			}
		} else {
			if sub_4617C0(a1, a2, a3, &a4) == 0 {
				v4 := C.nox_strman_loadString_40F1D0(internCStr("InventoryFull"), nil, internCStr(guiinvFile289), 682)
				C.nox_xxx_printCentered_445490(v4)
				return 0
			}
			v6 := int(a4.field_0)
			v7 := int(a4.field_4)
			if (C.nox_client_inventory_grid_1050020[v7+C.NOX_INVENTORY_ROW_COUNT*v6].field_0.flags28 & 0x10) != 0 {
				C.sub_472310()
				v7 = int(a4.field_4)
				v6 = int(a4.field_0)
			}
			if (C.nox_client_inventory_grid_1050020[v7+C.NOX_INVENTORY_ROW_COUNT*v6].field_0.flags28 & 0x3001000) != 0 {
				C.dword_5d4594_1062516 = 0
				if v7 >= 3 {
					C.dword_5d4594_1062516 = C.uint32_t(10 * (5*v7 - 10))
				}
			}
		}
		v8 := C.nox_get_thing(a2)
		if v8 != nil {
			if (*(*uint32)(unsafe.Add(unsafe.Pointer(v8), 32)) & 0x1001000) != 0 {
				C.sub_4673F0(a4.field_0, a4.field_4)
			}
		}
	}
	return 1
}

//export sub_4617C0
func sub_4617C0(a1 C.int, a2 C.int, a3 unsafe.Pointer, a4 *C.int2) C.int {
	for v4 := 0; v4 < 20; v4++ {
		for i := 0; i < 4; i++ {
			cell := &C.nox_client_inventory_grid_1050020[v4+C.NOX_INVENTORY_ROW_COUNT*i]
			if cell.field_140 == 0 {
				v9 := unsafe.Pointer(cell)
				v10 := C.nox_new_drawable_for_thing(a2)
				*(*uintptr)(v9) = uintptr(unsafe.Pointer(v10))
				if v10 == nil {
					v11 := C.nox_strman_loadString_40F1D0(internCStr("DrawablesExhausted"), nil, internCStr(guiinvFile289), 550)
					C.nox_xxx_printCentered_445490(v11)
					return 0
				}
				p10 := unsafe.Pointer(v10)
				*(*uint32)(unsafe.Add(p10, 30*4)) |= 0x40000000
				*(*uint32)(unsafe.Add(v9, 4)) = uint32(a1)
				*(*uint8)(unsafe.Add(v9, 140)) = 1
				if (*(*uint32)(unsafe.Add(p10, 112)) & 0x13001000) != 0 {
					setPickupData((*client.Drawable)(p10), (*server.ModifierInitData)(a3))
				}
				if a4 != nil {
					a4.field_0 = C.int(i)
					a4.field_4 = C.int(v4)
				}
				if C.sub_461930() != 0 && C.dword_5d4594_1062480 == 0 {
					v13 := *(*uintptr)(v9)
					v14 := *(*uint32)(unsafe.Pointer(v13 + 112))
					if ((v14&0x1000000) != 0 && (*(*uint8)(unsafe.Pointer(v13 + 116))&2) == 0) || (v14&0x1000) != 0 {
						v15 := C.nox_xxx_getProjectileClassById_413250(C.int(*(*uint32)(unsafe.Pointer(v13 + 108))))
						plr := uintptr(C.dword_8531A0_2576)
						if v15 == nil || ((uint8(1)<<*(*uint8)(unsafe.Pointer(plr + 2251)))&*(*uint8)(unsafe.Add(unsafe.Pointer(v15), 62))) != 0 {
							C.nox_xxx_clientSetAltWeapon_461550(C.int(uintptr(v9)))
							*(*uint32)(unsafe.Add(v9, 34*4)) = 1
						}
					}
				}
				return 1
			}
		}
	}
	return 0
}

//export sub_461A80
func sub_461A80(a1 C.int) {
	v1 := false
	v2 := unsafe.Pointer(C.sub_461EF0(a1))
	if v2 != nil {
		cellPtr := *(*uintptr)(v2)
		drPtr := *(*uintptr)(unsafe.Pointer(cellPtr))
		if (*(*uint8)(unsafe.Pointer(drPtr + 112)) & 0x10) != 0 {
			v1 = true
		}
		C.sub_461E60((***C.uint64_t)(v2))
		*(*uint32)(unsafe.Pointer(cellPtr + 132)) = 0
		C.sub_461B50()
		if v3 := C.sub_461F90(a1); v3 != 0 {
			C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(unsafe.Pointer(uintptr(uint32(v3)))))
		}
		if v1 {
			C.sub_472310()
		}
	} else {
		pDrag := memmap.Uint32(0x5D4594, 1049848)
		if pDrag != 0 && *(*uint32)(unsafe.Pointer(uintptr(pDrag) + 128)) == uint32(a1) {
			if (*(*uint8)(unsafe.Pointer(uintptr(pDrag) + 112)) & 0x10) != 0 {
				C.sub_472310()
				pDrag = memmap.Uint32(0x5D4594, 1049848)
			}
			C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(unsafe.Pointer(uintptr(pDrag))))
			*memmap.PtrUint32(0x5D4594, 1049848) = 0
			C.dword_5d4594_1049856 = 0
			C.nox_xxx_cursorResetDraggedItem_4776A0()
		} else {
			v5 := C.nox_strman_loadString_40F1D0(internCStr("DroppedNotFound"), nil, internCStr(guiinvFile289), 1439)
			C.nox_xxx_printCentered_445490(v5)
		}
	}
}

//export sub_462040
func sub_462040(a1 C.int) {
	v2 := unsafe.Pointer(C.sub_461EF0(a1))
	var v20 C.int
	var v3 uintptr
	if v2 != nil {
		v3 = *(*uintptr)(unsafe.Pointer(*(*uintptr)(v2)))
		v20 = C.sub_4622E0(C.int(v3))
	} else {
		pDrag := uintptr(memmap.Uint32(0x5D4594, 1049848))
		if pDrag == 0 || *(*uint32)(unsafe.Pointer(pDrag + 128)) != uint32(a1) {
			v7 := C.nox_strman_loadString_40F1D0(internCStr("EquippedNotFound"), nil, internCStr(guiinvFile289), 1605)
			C.nox_xxx_printCentered_445490(v7)
			return
		}
		v20 = C.sub_4622E0(C.int(pDrag))
		v3 = pDrag
	}
	v4 := unsafe.Pointer(v3 + 432)
	v19 := *(*uint16)(unsafe.Pointer(v3 + 294))
	v18 := *(*uint16)(unsafe.Pointer(v3 + 292))
	if v20 == 9 {
		v7 := C.nox_strman_loadString_40F1D0(internCStr("TooManyEquipped"), nil, internCStr(guiinvFile289), 1701)
		C.nox_xxx_printCentered_445490(v7)
		return
	}
	v6 := C.nox_new_drawable_for_thing(C.int(*(*uint32)(unsafe.Pointer(v3 + 108))))
	if v6 == nil {
		v7 := C.nox_strman_loadString_40F1D0(internCStr("DrawablesExhausted"), nil, internCStr(guiinvFile289), 1619)
		C.nox_xxx_printCentered_445490(v7)
		return
	}
	p6 := unsafe.Pointer(v6)
	*(*uint32)(unsafe.Add(p6, 32*4)) = uint32(a1)
	*(*uint32)(unsafe.Add(p6, 30*4)) |= 0x40000000
	copy(unsafe.Slice((*byte)(unsafe.Add(p6, 108*4)), 0x18), unsafe.Slice((*byte)(v4), 0x18))
	*(*uint16)(unsafe.Add(p6, 146*2)) = v18
	*(*uint16)(unsafe.Add(p6, 147*2)) = v19
	C.sub_4623E0((*C.uint32_t)(unsafe.Pointer(v6)), v20)
	if v2 != nil {
		cellPtr := *(*uintptr)(v2)
		*(*uint32)(unsafe.Pointer(cellPtr + 132)) = 1
		if *(*uint32)(unsafe.Pointer(cellPtr + 136)) != 0 {
			C.nox_xxx_clientSetAltWeapon_461550(0)
			*(*uint32)(unsafe.Pointer(cellPtr + 136)) = 0
		}
	}
	if (*(*uint32)(unsafe.Add(p6, 28*4))&0x1000000) != 0 && (*(*uint32)(unsafe.Add(p6, 29*4))&0xC) != 0 {
		v10 := true
		if C.dword_5d4594_1062488 != 0 {
			if v11 := unsafe.Pointer(C.sub_461EF0(C.int(C.dword_5d4594_1062488))); v11 != nil {
				cellPtr := *(*uintptr)(v11)
				drPtr := *(*uintptr)(unsafe.Pointer(cellPtr))
				*(*uint32)(unsafe.Pointer(drPtr + 128)) = *(*uint32)(unsafe.Pointer(cellPtr + 4))
				C.nox_xxx_clientEquip_4623B0(C.int(drPtr))
				v10 = false
			}
		}
		if v10 {
			for v9 := 0; v9 < C.NOX_INVENTORY_ROW_COUNT-1 && v10; v9++ {
				for v13 := 0; v13 < 4; v13++ {
					v15 := v9 + C.NOX_INVENTORY_ROW_COUNT*v13
					cell := &C.nox_client_inventory_grid_1050020[v15]
					if cell.field_140 == 0 {
						continue
					}
					drPtr := unsafe.Pointer(cell.field_0)
					if (*(*uint8)(unsafe.Add(drPtr, 115))&1) != 0 && *(*uint32)(unsafe.Add(drPtr, 116)) == 2 {
						cell.field_0.field_32 = cell.field_4
						C.nox_xxx_clientEquip_4623B0(C.int(uintptr(unsafe.Pointer(cell.field_0))))
						v10 = false
						break
					}
				}
			}
		}
	}
	if v20 == 0 {
		C.dword_5d4594_1062488 = C.uint32_t(*(*uint32)(unsafe.Add(p6, 32*4)))
	}
	v16 := *(*int16)(unsafe.Add(p6, 224*2))
	if v16 >= 0 {
		C.sub_470D90(C.int(v16), C.int(*(*int16)(unsafe.Add(p6, 225*2))))
	}
	if C.dword_5d4594_1062496 != 0 {
		if v17 := unsafe.Pointer(C.sub_461EF0(C.int(C.dword_5d4594_1062496))); v17 != nil {
			cellPtr := *(*uintptr)(v17)
			*(*uint32)(unsafe.Pointer(cellPtr + 136)) = 1
			C.nox_xxx_clientSetAltWeapon_461550(C.int(cellPtr))
			C.dword_5d4594_1062496 = 0
		}
	}
}

//export sub_462740
func sub_462740() C.int {
	w476 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1062476)))
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w476) != 0 {
		return 0
	}
	C.nox_window_set_hidden(w476, 1)
	C.dword_5d4594_1063116 = 0
	C.dword_5d4594_1063120 = 0
	v0 := C.nox_strman_loadString_40F1D0(internCStr("thing.db:IdentifyDescription"), nil, internCStr(guiinvFile289), 2361)
	C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1063124)), v0)
	v1 := C.nox_xxx_wndGetChildByID_46B0C0(w476, 9156)
	C.nox_window_call_field_94_fnc(v1, 16399, 0, 0, nil, 0)
	C.nox_xxx_wndClearCaptureMain_46ADE0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1062456))))
	C.dword_5d4594_1049864 = 0
	C.nox_client_setCursorType_477610(0)
	return 1
}

//export sub_4627F0
func sub_4627F0(a1 *C.uint32_t) C.int {
	v73 := 1
	v2 := 0
	mpos := C.nox_client_getMousePos_4309F0()
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
	a1s := unsafe.Slice(a1, 2)
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(a1s[0]+11), C.int(a1s[1]+15), 200, 200)

	var v74 C.int2
	C.sub_463370((*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1062456))), &mpos, (*C.uint32_t)(unsafe.Pointer(&v74)))
	setCur := C.int(6)
	if C.nox_xxx_pointInRect_4281F0(&v74, (*C.int4)(memmap.PtrOff(0x587000, 136352))) != 0 ||
		C.nox_xxx_pointInRect_4281F0(&v74, (*C.int4)(memmap.PtrOff(0x587000, 136368))) != 0 {
		if C.nox_xxx_pointInRect_4281F0(&v74, (*C.int4)(memmap.PtrOff(0x587000, 136368))) != 0 && (v74.field_4-13)/50 != 1 {
			setCur = 7
		}
	} else if C.nox_xxx_pointInRect_4281F0(&v74, (*C.int4)(memmap.PtrOff(0x587000, 136336))) != 0 {
		setCur = 0
	} else if C.sub_478030() == 0 {
		setCur = 7
	} else if C.sub_479870() == 0 || !bool(C.sub_479880((*C.uint32_t)(unsafe.Pointer(&v74)))) {
		setCur = 7
	}
	C.nox_client_setCursorType_477610(setCur)

	w476 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1062476)))
	result := C.int(C.dword_5d4594_1063116)
	if C.dword_5d4594_1063116 == 0 {
		if C.dword_5d4594_1063120 != 0 {
			C.dword_5d4594_1063120 = 0
			v5 := C.nox_strman_loadString_40F1D0(internCStr("thing.db:IdentifyDescription"), nil, internCStr(guiinvFile289), 2529)
			C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1063124)), v5)
			v6 := C.nox_xxx_wndGetChildByID_46B0C0(w476, 9156)
			result = C.nox_window_call_field_94_fnc(v6, 16399, 0, 0, nil, 0)
		}
		return result
	}
	if C.dword_5d4594_1063120 == C.dword_5d4594_1063116 {
		return result
	}
	C.dword_5d4594_1063120 = C.dword_5d4594_1063116

	v75Buf, freeV75 := alloc.New([256]uint16{})
	defer freeV75()
	v76Buf, freeV76 := alloc.New([256]uint16{})
	defer freeV76()
	v75 := (*C.wchar2_t)(unsafe.Pointer(&v75Buf[0]))
	v76 := (*C.wchar2_t)(unsafe.Pointer(&v76Buf[0]))

	v7 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyItem"), nil, internCStr(guiinvFile289), 2545)
	dst1063124 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1063124))
	c289_swprintf_sp(dst1063124, v7)
	v8 := C.nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(unsafe.Pointer(uintptr(C.dword_5d4594_1063116))))
	C.nox_wcsncpy(v75, v8, 256)
	if C.nox_wcscmp(v75, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1063652))) == 0 {
		C.dword_5d4594_1063120 = 0
	}
	C.nox_wcscat(dst1063124, v75)
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(w476, 9151)
	C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(unsafe.Pointer(dst1063124))))
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(w476, 9156)
	C.nox_window_call_field_94_fnc(v10, 16399, 0, 0, nil, 0)

	pItem := uintptr(C.dword_5d4594_1063116)
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		if *(*uint16)(unsafe.Pointer(pItem + 294)) != 0 {
			var v71, v68 C.float
			C.sub_4633B0(C.int(pItem), &v71, &v68)
			v11 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurability"), nil, internCStr(guiinvFile289), 2575)
			c289_swprintf2i(v75, v11, C.int(v71), C.int(v68))
		} else {
			v12 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurabilityIndestructable"), nil, internCStr(guiinvFile289), 2583)
			C.nox_wcsncpy(v75, v12, 256)
		}
	} else {
		switch C.sub_57B190(C.ushort(*(*uint16)(unsafe.Pointer(pItem + 292))), C.ushort(*(*uint16)(unsafe.Pointer(pItem + 294)))) {
		case 0:
			v13 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurabilityNoDamage"), nil, internCStr(guiinvFile289), 2595)
			c289_swprintf0(v75, v13)
		case 1:
			v52 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurabilitySlight"), nil, internCStr(guiinvFile289), 2599)
			c289_swprintf0(v75, v52)
		case 2:
			v53 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurabilityModerate"), nil, internCStr(guiinvFile289), 2603)
			c289_swprintf0(v75, v53)
		case 3:
			v13 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurabilitySevere"), nil, internCStr(guiinvFile289), 2607)
			c289_swprintf0(v75, v13)
		case 4:
			v51 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyDurabilityIndestructable"), nil, internCStr(guiinvFile289), 2591)
			c289_swprintf0(v75, v51)
		}
	}
	C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
	C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(memmap.PtrOff(0x5D4594, 1063656))), -1, nil, 0)
	v64 := C.int(*(*uint8)(unsafe.Pointer(pItem + 298)))
	v14 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyWeight"), nil, internCStr(guiinvFile289), 2620)
	c289_swprintf1i(v75, v14, v64)
	C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
	C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(memmap.PtrOff(0x5D4594, 1063660))), -1, nil, 0)

	v15 := uintptr(C.dword_5d4594_1063116)
	v16 := *(*uint32)(unsafe.Pointer(v15 + 112))
	if (v16 & 0x2000000) != 0 {
		v17 := (*float32)(unsafe.Pointer(C.nox_xxx_equipClothFindDefByTT_413270(C.int(*(*uint32)(unsafe.Pointer(v15 + 108))))))
		v18 := 1.0
		v19 := *(*uintptr)(unsafe.Pointer(v15 + 432))
		if v19 != 0 && *(*unsafe.Pointer)(unsafe.Pointer(v19 + 76)) == unsafe.Pointer(C.sub_4E0370) {
			v18 = float64(*(*float32)(unsafe.Pointer(v19 + 80)))
		}
		v65 := float32(v18*float64(*(*float32)(unsafe.Add(unsafe.Pointer(v17), 16*4)))*1000.0 + 0.5)
		v20 := C.nox_float2int(C.float(v65))
		if (*(*uint8)(unsafe.Pointer(v15 + 116)) & 2) != 0 {
			v21 := C.nox_strman_loadString_40F1D0(internCStr("ArmorValueLabelNA"), nil, internCStr(guiinvFile289), 2647)
			c289_swprintf0(v75, v21)
		} else {
			v22 := C.nox_strman_loadString_40F1D0(internCStr("ArmorValueLabel"), nil, internCStr(guiinvFile289), 2649)
			c289_swprintf1i(v75, v22, v20)
		}
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(memmap.PtrOff(0x5D4594, 1063664))), -1, nil, 0)
	} else if (v16 & 0x1001000) != 0 {
		v23 := uintptr(C.dword_8531A0_2576)
		pMod := v15 + 432
		v69 := float32(1.0)
		pPlr := v23
		if memmap.Uint32(0x5D4594, 1063644) == 0 {
			*memmap.PtrUint32(0x5D4594, 1063644) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("ArcherArrow")))
			*memmap.PtrUint32(0x5D4594, 1063648) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("ArcherBolt")))
			v23 = uintptr(C.dword_8531A0_2576)
			v15 = uintptr(C.dword_5d4594_1063116)
		}
		var v26 *C.uint32_t
		if v23 != 0 && (*(*uint8)(unsafe.Pointer(v15 + 116))&2) != 0 {
			v25 := *(*uint32)(unsafe.Pointer(v23 + 4))
			if (v25 & 4) != 0 {
				v26 = (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_getProjectileClassById_413250(C.int(memmap.Int32(0x5D4594, 1063644)))))
				v2 = 4
			} else if (v25 & 8) != 0 {
				v26 = (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_getProjectileClassById_413250(C.int(memmap.Int32(0x5D4594, 1063648)))))
				v2 = 8
			}
		}
		if v26 == nil {
			v15 = uintptr(C.dword_5d4594_1063116)
			v26 = (*C.uint32_t)(unsafe.Pointer(C.nox_xxx_getProjectileClassById_413250(C.int(*(*uint32)(unsafe.Pointer(v15 + 108))))))
		}
		v71 := float32(C.sub_4626C0(C.int(C.dword_5d4594_1063116)))
		v72 := float32(C.sub_462700(C.int(C.dword_5d4594_1063116)))
		v27 := *(*uintptr)(unsafe.Pointer(pMod))
		if v27 != 0 && *(*unsafe.Pointer)(unsafe.Pointer(v27 + 40)) == unsafe.Pointer(C.nox_xxx_effectDamageMultiplier_4E04C0) {
			v69 = *(*float32)(unsafe.Pointer(v27 + 44))
		}
		v28 := float64(C.nox_xxx_calcBoltDamage_4EF1E0(C.int(*(*uint32)(unsafe.Pointer(pPlr + 2239))), C.int(uintptr(unsafe.Pointer(v26)))))
		v29 := *(*uint32)(unsafe.Add(unsafe.Pointer(v26), 4))
		v70 := float32(v28*float64(v69) + float64(v71) + float64(v72))
		var v30 float64
		if v29 == memmap.Uint32(0x5D4594, 1063648) && bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			v30 = float64(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(memmap.PtrOff(0x587000, 137632))))
		} else {
			v30 = float64(*(*uint16)(unsafe.Add(unsafe.Pointer(v26), 36*2)))
		}
		v68 := float32(v30 * float64(v69))
		v31 := float64(v70) - float64(v68) - float64(v72) - float64(v71)
		v69 = float32(v31)
		if v31 < 0.0 {
			v32 := float64(v70) - float64(v69)
			v69 = 0.0
			v70 = float32(v32)
		}
		v33 := *(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1063116) + 116))
		if (v33 & 0xC) != 0 {
			v34 := C.nox_strman_loadString_40F1D0(internCStr("WeaponDamageLabelNA"), nil, internCStr(guiinvFile289), 2770)
			c289_swprintf0(v75, v34)
		} else if (v33&2) == 0 || v2 != 0 {
			v55 := C.nox_strman_loadString_40F1D0(internCStr("WeaponDamageLabel"), nil, internCStr(guiinvFile289), 2776)
			c289_swprintf1d(v75, v55, C.double(v70))
		} else {
			v54 := C.nox_strman_loadString_40F1D0(internCStr("WeaponDamageLabelUnknownPlus"), nil, internCStr(guiinvFile289), 2773)
			c289_swprintf1d(v75, v54, C.double(v70))
		}
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		alloc.StrCopy16(v75Buf[:], "  ")
		v35 := C.nox_strman_loadString_40F1D0(internCStr("BaseDamageLabel"), nil, internCStr(guiinvFile289), 2785)
		c289_swprintf1d(v76, v35, C.double(v68))
		C.nox_wcscat(v75, v76)
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		alloc.StrCopy16(v75Buf[:], "  ")
		v36 := C.nox_strman_loadString_40F1D0(internCStr("StrengthDamageLabel"), nil, internCStr(guiinvFile289), 2792)
		c289_swprintf1d(v76, v36, C.double(v69))
		C.nox_wcscat(v75, v76)
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		if v72 > 0.0 {
			alloc.StrCopy16(v75Buf[:], "  ")
			v37 := C.nox_strman_loadString_40F1D0(internCStr("FireDamageLabel"), nil, internCStr(guiinvFile289), 2801)
			c289_swprintf1d(v76, v37, C.double(v72))
			C.nox_wcscat(v75, v76)
			C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		}
		if v71 > 0.0 {
			alloc.StrCopy16(v75Buf[:], "  ")
			v38 := C.nox_strman_loadString_40F1D0(internCStr("ElectricalDamageLabel"), nil, internCStr(guiinvFile289), 2811)
			c289_swprintf1d(v76, v38, C.double(v71))
			C.nox_wcscat(v75, v76)
			C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		}
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(memmap.PtrOff(0x5D4594, 1063668))), -1, nil, 0)
	}

	v15 = uintptr(C.dword_5d4594_1063116)
	v39 := *(*uint32)(unsafe.Pointer(v15 + 112))
	if (v39 & 0x13001000) != 0 {
		var v40 unsafe.Pointer
		if (v39 & 0x11001000) != 0 {
			v40 = unsafe.Pointer(C.nox_xxx_getProjectileClassById_413250(C.int(*(*uint32)(unsafe.Pointer(v15 + 108)))))
		} else {
			v40 = unsafe.Pointer(C.nox_xxx_equipClothFindDefByTT_413270(C.int(*(*uint32)(unsafe.Pointer(v15 + 108)))))
		}
		if v40 != nil {
			v15 = uintptr(C.dword_5d4594_1063116)
			v43 := v15 + 432
			if (*(*uint32)(unsafe.Pointer(v15 + 112)) & 0x10000000) == 0 {
				v44 := *(*uintptr)(unsafe.Pointer(v15 + 440))
				var v46 int
				if v44 != 0 && *(*uintptr)(unsafe.Pointer(v44 + 16)) != 0 {
					v45 := C.nox_strman_loadString_40F1D0(internCStr("IdentifySpecialAttributes"), nil, internCStr(guiinvFile289), 2851)
					c289_swprintf0(v75, v45)
					C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
					v46 = 0
					alloc.StrCopy16(v75Buf[:], "  ")
					c289_swprintf0(v76, *(**C.wchar2_t)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(v43 + 8)) + 16)))
					C.nox_wcscat(v75, v76)
					C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
					v15 = uintptr(C.dword_5d4594_1063116)
				} else {
					v46 = v73
				}
				v47 := *(*uintptr)(unsafe.Pointer(v43 + 12))
				if v47 != 0 && *(*uintptr)(unsafe.Pointer(v47 + 16)) != 0 {
					if v46 == 1 {
						v48 := C.nox_strman_loadString_40F1D0(internCStr("IdentifySpecialAttributes"), nil, internCStr(guiinvFile289), 2868)
						c289_swprintf0(v75, v48)
						C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
						v73 = 0
						v46 = 0
					}
					alloc.StrCopy16(v75Buf[:], "  ")
					c289_swprintf0(v76, *(**C.wchar2_t)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(v43 + 12)) + 16)))
					C.nox_wcscat(v75, v76)
					C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
					v15 = uintptr(C.dword_5d4594_1063116)
				}
				if v46 == 0 {
					C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(memmap.PtrOff(0x5D4594, 1063672))), -1, nil, 0)
				}
			}
		} else {
			v41 := C.nox_strman_loadString_40F1D0(internCStr("IdentifySpecialAttributes"), nil, internCStr(guiinvFile289), 2835)
			c289_swprintf0(v75, v41)
			C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
			v42 := C.nox_strman_loadString_40F1D0(internCStr("IdentifyUnknown"), nil, internCStr(guiinvFile289), 2837)
			c289_swprintf0(v75, v42)
			C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v75Buf))), -1, nil, 0)
		}
		v15 = uintptr(C.dword_5d4594_1063116)
	}
	if v49 := C.nox_get_thing_desc(C.int(*(*uint32)(unsafe.Pointer(v15 + 108)))); v49 != nil {
		C.nox_window_call_field_94_fnc(v10, 16397, C.int(uintptr(unsafe.Pointer(v49))), -1, nil, 0)
	}
	v67 := C.nox_get_thing_pretty_image(C.int(*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1063116) + 108))))
	v50 := C.nox_xxx_wndGetChildByID_46B0C0(w476, 9155)
	return C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v50))), v67)
}

//export nox_client_makePlayerStatsDlg_463880
func nox_client_makePlayerStatsDlg_463880(a1 *C.int) {
	v77Buf, freeV77 := alloc.New([256]uint16{})
	defer freeV77()
	v77 := (*C.wchar2_t)(unsafe.Pointer(&v77Buf[0]))

	fontSmall := unsafe.Pointer(uintptr(C.dword_5d4594_1063636))
	v1 := int(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v2 := int(C.nox_xxx_guiFontHeightMB_43F320(fontSmall))
	v51 := float32(float64(v1-v2)*0.5 + 0.5)
	v73 := int(C.nox_float2int(C.float(v51)))
	v72 := C.int(C.nox_color_white_2523948)
	a1s := unsafe.Slice(a1, 2)
	v6 := int(a1s[0])
	v7 := int(a1s[1])
	v4 := uintptr(C.dword_8531A0_2576)
	if v4 == 0 {
		return
	}
	C.sub_57B350()
	v70a := C.nox_xxx_plrGetMaxVarsPtr_57B360(C.int(*(*uint8)(unsafe.Pointer(v4 + 2251))))
	v71a := C.nox_xxx_plrGetMaxVarsPtr_57B360(0)
	v70 := [4]float32{float32(v70a.field_0), float32(v70a.field_4), float32(v70a.field_8), float32(v70a.field_C)}
	v71 := [4]float32{float32(v71a.field_0), float32(v71a.field_4), float32(v71a.field_8), float32(v71a.field_C)}

	v8 := v6 + 11
	v9 := v7 + 15
	C.nox_xxx_drawSetTextColor_434390(v72)
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v8), C.int(v9), 200, 200)
	v10 := v8 + 2
	v11 := v9 + 2*v1 + 3
	v52 := C.int(*(*int8)(unsafe.Pointer(v4 + 3684)))
	v12 := C.nox_strman_loadString_40F1D0(internCStr("StatsLevel"), nil, internCStr(guiinvFile289), 1878)
	c289_swprintf1i(v77, v12, v52)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v77, C.int(v10), C.int(v11), 200, 0)
	v13 := v11 + v1 + 1
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		v53 := C.int(int64(C.nox_xxx_gamedataGetFloatTable_419D70(internCStr("XPTable"), C.int(int(*(*int8)(unsafe.Pointer(v4 + 3684)))+1))))
		v41 := C.int(memmap.Uint32(0x5D4594, 1062544))
		v14 := C.nox_strman_loadString_40F1D0(internCStr("StatsEXP"), nil, internCStr(guiinvFile289), 1886)
		c289_swprintf2i(v77, v14, v41, v53)
		C.nox_xxx_drawStringWrap_43FAF0(nil, v77, C.int(v10), C.int(v13), 200, 0)
	}
	v15 := 2*v1 + 2 + v13
	v16 := C.nox_strman_loadString_40F1D0(internCStr("StatsHealth"), nil, internCStr(guiinvFile289), 1896)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v16, C.int(v10), C.int(v15), 200, 0)
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_violet_2598268))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v15), 90, C.int(v1))
	v54 := float32(float64(int32(90**(*uint32)(unsafe.Pointer(v4+2247)))) / float64(v70[0]))
	var v67 C.int
	v67 = C.nox_float2int(C.float(v54))
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_red_2589776))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v15), v67, C.int(v1))
	v68 := 90 * int(C.sub_470CC0())
	v55 := float32(float64(v68) / float64(v70[0]))
	v67 = C.nox_float2int(C.float(v55))
	C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 940)))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v15), v67, C.int(v1))
	v56 := C.nox_float2int(C.float(v70[0]))
	v42 := C.int(*(*uint32)(unsafe.Pointer(v4 + 2247)))
	v17 := C.nox_strman_loadString_40F1D0(internCStr("MinMaxFormat"), nil, internCStr(guiinvFile289), 1914)
	c289_swprintf2i(v77, v17, v42, v56)
	C.nox_xxx_drawGetStringSize_43F840(fontSmall, v77, &v67, nil, 0)
	C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10-int(v67)+193), C.int(v15+v73), 200, 0)
	v18 := C.sub_470CC0()
	c289_swprintf_d(v77, v18)
	C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10+45), C.int(v15+v73), 200, 0)

	v19 := v15 + v1 + 1
	if *(*uint8)(unsafe.Pointer(v4 + 2251)) != 0 {
		C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 944)))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v19), 90, C.int(v1))
		v68 = 90 * int(*(*uint32)(unsafe.Pointer(v4 + 2243)))
		v57 := float32(float64(v68) / float64(v70[1]))
		v67 = C.nox_float2int(C.float(v57))
		v20 := C.nox_strman_loadString_40F1D0(internCStr("StatsMana"), nil, internCStr(guiinvFile289), 1941)
		C.nox_xxx_drawStringWrap_43FAF0(nil, v20, C.int(v10), C.int(v19), 200, 0)
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_blue_2650684))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v19), v67, C.int(v1))
		v68 = 90 * int(C.nox_xxx_cliGetMana_470DD0())
		v58 := float32(float64(v68) / float64(v70[1]))
		v67 = C.nox_float2int(C.float(v58))
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_cyan_2649820))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v19), v67, C.int(v1))
		v59 := C.nox_float2int(C.float(v70[1]))
		v43 := C.int(*(*uint32)(unsafe.Pointer(v4 + 2243)))
		v21 := C.nox_strman_loadString_40F1D0(internCStr("MinMaxFormat"), nil, internCStr(guiinvFile289), 1952)
		c289_swprintf2i(v77, v21, v43, v59)
		C.nox_xxx_drawGetStringSize_43F840(fontSmall, v77, &v67, nil, 0)
		C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10-int(v67)+193), C.int(v19+v73), 200, 0)
		v22 := C.nox_xxx_cliGetMana_470DD0()
		c289_swprintf_d(v77, v22)
		C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10+45), C.int(v19+v73), 200, 0)
		v19 += v1 + 1
	}

	C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 956)))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v19), 90, C.int(v1))
	v68 = 90 * int(*(*uint32)(unsafe.Pointer(v4 + 2239)))
	v60 := float32(float64(v68) / float64(v70[3]))
	v67 = C.nox_float2int(C.float(v60))
	v23 := C.nox_strman_loadString_40F1D0(internCStr("StatsStrength"), nil, internCStr(guiinvFile289), 1975)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v23, C.int(v10), C.int(v19), 200, 0)
	C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x5D4594, 2597996)))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v19), v67, C.int(v1))
	v61 := C.nox_float2int(C.float(v70[3]))
	v44 := C.int(*(*uint32)(unsafe.Pointer(v4 + 2239)))
	v24 := C.nox_strman_loadString_40F1D0(internCStr("MinMaxFormat"), nil, internCStr(guiinvFile289), 1982)
	c289_swprintf2i(v77, v24, v44, v61)
	C.nox_xxx_drawGetStringSize_43F840(fontSmall, v77, &v67, nil, 0)
	C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10-int(v67)+193), C.int(v19+v73), 200, 0)
	c289_swprintf_d(v77, C.int(*(*uint32)(unsafe.Pointer(v4 + 2239))))
	C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10+45), C.int(v19+v73), 200, 0)

	v25 := v19 + v1 + 1
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_orange_2614256))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v25), 90, C.int(v1))
	v68 = 90 * int(*(*uint32)(unsafe.Pointer(v4 + 2235)))
	v62 := float32(float64(v68)/float64(v70[2]) + 0.5)
	v67 = C.nox_float2int(C.float(v62))
	v26 := C.nox_strman_loadString_40F1D0(internCStr("StatsSpeed"), nil, internCStr(guiinvFile289), 2006)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v26, C.int(v10), C.int(v25), 200, 0)
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_yellow_2589772))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v10+60), C.int(v25), v67, C.int(v1))
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))

	v69 := float32(float64(memmap.Float32(0x5D4594, 1063100)) / (float64(v71[2]) * 0.000001))
	if (memmap.Uint8(0x5D4594, 1062541) & 2) != 0 {
		v69 = float32((float64(v67)+float64(v69))*1.25 - float64(v67))
	}
	if (memmap.Uint8(0x5D4594, 1062540) & 0x10) != 0 {
		v69 = float32((float64(v67)+float64(v69))*0.5 - float64(v67))
	}
	if v69 >= 0.0 {
		if v69 > 0.0 {
			w := int(C.nox_float2int(C.float(v69)))
			if int(v67)+w > 90 {
				w = 90 - int(v67)
			}
			C.nox_client_drawSetColor_434460(C.int(C.nox_color_yellow_2589772))
			C.nox_client_drawRectFilledOpaque_49CE30(C.int(int(v67)+v10+60), C.int(v25), C.int(w), C.int(v1))
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_blue_2650684))
		}
	} else {
		C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x85B3FC, 944)))
		v46 := C.nox_float2int(C.float(-v69))
		v27 := C.nox_float2int(C.float(v69))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(int(v67)+int(v27)+v10+60), C.int(v25), v46, C.int(v1))
	}
	v68f := float32(float64(v69) * 100.0 * 0.011111111)
	v63 := float32(float64(v70[2]) * 100.0 / float64(v71[2]))
	v64 := C.nox_float2int(C.float(v63))
	v47 := float32(float64(*(*int32)(unsafe.Pointer(v4+2235)))*100.0/float64(v71[2]) + float64(v68f) + 0.5)
	v48 := C.nox_float2int(C.float(v47))
	v28 := C.nox_strman_loadString_40F1D0(internCStr("MinMaxFormat"), nil, internCStr(guiinvFile289), 2045)
	c289_swprintf2i(v77, v28, v48, v64)
	var v76 C.int
	C.nox_xxx_drawGetStringSize_43F840(fontSmall, v77, &v76, nil, 0)
	C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10-int(v76)+193), C.int(v25+v73), 200, 0)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v65 := float32(float64(*(*int32)(unsafe.Pointer(v4+2235)))*100.0/float64(v71[2]) + float64(v68f) + 0.5)
	v29 := C.nox_float2int(C.float(v65))
	c289_swprintf_d(v77, v29)
	C.nox_xxx_drawStringWrap_43FAF0(fontSmall, v77, C.int(v10+45), C.int(v25+v73), 200, 0)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))

	v30 := 2*v1 + 2 + v25
	if C.nox_strman_get_lang_code() == 6 || C.nox_strman_get_lang_code() == 8 {
		v10 += 39
	}
	C.nox_xxx_drawSetTextColor_434390(v72)
	v31 := C.nox_strman_loadString_40F1D0(internCStr("StatsArmorLabel"), nil, internCStr(guiinvFile289), 2072)
	C.nox_wcsncpy(v77, v31, 256)
	var v75 C.int
	C.nox_xxx_drawGetStringSize_43F840(nil, v77, &v75, nil, 0)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v77, C.int(v10), C.int(v30), 0, 0)
	v49 := float32(float64(memmap.Float32(0x5D4594, 1062548))*1000.0 + 0.5)
	v50 := C.nox_float2int(C.float(v49))
	v32 := C.nox_strman_loadString_40F1D0(internCStr("MinMaxFormat"), nil, internCStr(guiinvFile289), 2076)
	c289_swprintf2i(v77, v32, v50, 1000)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v77, C.int(int(v75)+v10+5), C.int(v30), 0, 0)

	v74 := v30 + v1 + 1
	itemsWeight := 0
	for i := 0; i < C.NOX_INVENTORY_ROW_COUNT; i++ {
		for j := 0; j < C.NOX_INVENTORY_COL_COUNT; j++ {
			cell := &C.nox_client_inventory_grid_1050020[i+C.NOX_INVENTORY_ROW_COUNT*j]
			if cell.field_140 != 0 {
				itemsWeight += int(cell.field_140) * int(*(*uint8)(unsafe.Add(unsafe.Pointer(cell.field_0), 298)))
			}
		}
	}
	C.nox_xxx_drawSetTextColor_434390(v72)
	v35 := C.nox_strman_loadString_40F1D0(internCStr("DollWeight"), nil, internCStr(guiinvFile289), 2098)
	C.nox_xxx_drawGetStringSize_43F840(nil, v35, &v67, nil, 0)
	v37 := C.nox_strman_loadString_40F1D0(internCStr("DollWeight"), nil, internCStr(guiinvFile289), 2099)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v37, C.int(v10+int(v75)-int(v67)), C.int(v74), 0, 0)
	if itemsWeight > int(*(*uint16)(unsafe.Pointer(v4 + 3652))) {
		v72 = C.int(memmap.Uint32(0x85B3FC, 940))
	}
	C.nox_xxx_drawSetTextColor_434390(v72)
	v66 := C.int(*(*uint16)(unsafe.Pointer(v4 + 3652)))
	v38 := C.nox_strman_loadString_40F1D0(internCStr("MinMaxFormat"), nil, internCStr(guiinvFile289), 2107)
	c289_swprintf2i(v77, v38, C.int(itemsWeight), v66)
	C.nox_xxx_drawStringWrap_43FAF0(nil, v77, C.int(int(v75)+v10+5), C.int(v74), 0, 0)
}

//export sub_4649B0
func sub_4649B0(a1 C.int, a2 C.int, a3 C.int) C.int {
	if C.sub_464B40(a2, a3) == 0 {
		return 0
	}
	p1 := uintptr(uint32(a1))
	cell := &C.nox_client_inventory_grid_1050020[int(a3)+C.NOX_INVENTORY_ROW_COUNT*int(a2)]
	v4 := unsafe.Pointer(cell)
	v5 := cell.field_140
	if v5 != 0 {
		if (*(*uint32)(unsafe.Pointer(p1 + 112)) & 0x4000000) != 0 {
			return 0
		}
		if *(*uint32)(unsafe.Add(unsafe.Pointer(cell.field_0), 108)) != *(*uint32)(unsafe.Pointer(p1 + 108)) {
			return 0
		}
	}
	if v5 >= 0x20 {
		return 0
	}
	if v5 == 0 {
		v6 := C.nox_new_drawable_for_thing(C.int(*(*uint32)(unsafe.Pointer(p1 + 108))))
		cell.field_0 = v6
		if v6 == nil {
			v7 := C.nox_strman_loadString_40F1D0(internCStr("DrawablesExhausted"), nil, internCStr(guiinvFile289), 898)
			C.nox_xxx_printCentered_445490(v7)
			return 0
		}
		p6 := unsafe.Pointer(v6)
		*(*uint32)(unsafe.Add(p6, 30*4)) |= 0x40000000
		copy(unsafe.Slice((*byte)(unsafe.Add(p6, 432)), 0x18), unsafe.Slice((*byte)(unsafe.Pointer(p1+432)), 0x18))
		*(*uint16)(unsafe.Add(p6, 292)) = *(*uint16)(unsafe.Pointer(p1 + 292))
		*(*uint16)(unsafe.Add(p6, 294)) = *(*uint16)(unsafe.Pointer(p1 + 294))
	}
	idx := cell.field_140
	cell.field_140++
	*(*uint32)(unsafe.Add(v4, uintptr(4*uint32(idx)+4))) = *(*uint32)(unsafe.Pointer(p1 + 128))
	*(*uint32)(unsafe.Add(v4, 33*4)) = 0
	for k := 0; k < 9; k++ {
		for v9 := uintptr(C.array_5D4594_1049872[k]); v9 != 0; v9 = *(*uintptr)(unsafe.Pointer(v9 + 368)) {
			if *(*uint32)(unsafe.Pointer(v9 + 128)) == *(*uint32)(unsafe.Pointer(p1 + 128)) {
				*(*uint32)(unsafe.Add(v4, 33*4)) = 1
				if *(*uint32)(unsafe.Add(v4, 34*4)) != 0 {
					C.nox_xxx_clientSetAltWeapon_461550(0)
					*(*uint32)(unsafe.Add(v4, 34*4)) = 0
				}
				return 1
			}
		}
	}
	return 1
}

//export sub_464BD0
func sub_464BD0(a1 C.int, a2 C.int, a3 C.uint) C.int {
	var v56, v57, v58, v59 C.int2
	v59.field_4 = C.int(a3 >> 16)
	v59.field_0 = C.int(uint16(a3))
	w456 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1062456)))
	C.sub_463370((*C.uint32_t)(unsafe.Pointer(w456)), (*C.nox_point)(unsafe.Pointer(&v59)), (*C.uint32_t)(unsafe.Pointer(&v56)))
	if C.sub_45D9B0() != 0 || memmap.Uint8(0x5D4594, 1049868) != 2 {
		return 1
	}

	finishDrag := func() C.int {
		C.nox_xxx_cursorResetDraggedItem_4776A0()
		if C.dword_5d4594_1049856 == 0 {
			C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 1049848)))))
		}
		*memmap.PtrUint32(0x5D4594, 1049848) = 0
		C.dword_5d4594_1049856 = 0
		return 1
	}

	switch a2 {
	case 5:
		if C.nox_xxx_playerAnimCheck_4372B0() != 0 {
			return 1
		}
		if C.dword_5d4594_1049864 == 5 {
			if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136352))) != 0 {
				v9 := (v56.field_0 - 314) / 50
				v10 := (C.int(C.dword_5d4594_1062512) + v56.field_4 - 13) / 50
				if C.sub_464B40(v9, v10) == 0 {
					return 1
				}
				v11 := int(v10) + C.NOX_INVENTORY_ROW_COUNT*int(v9)
				if C.nox_client_inventory_grid_1050020[v11].field_140 != 0 {
					dr := C.nox_client_inventory_grid_1050020[v11].field_0
					C.dword_5d4594_1063116 = C.uint32_t(uintptr(unsafe.Pointer(dr)))
					dr.field_32 = C.nox_client_inventory_grid_1050020[v11].field_4
				} else {
					C.dword_5d4594_1063116 = 0
				}
				return 1
			}
			if C.sub_478030() != 0 && C.sub_479870() != 0 && bool(C.sub_479880((*C.uint32_t)(unsafe.Pointer(&v56)))) {
				C.dword_5d4594_1063116 = C.uint32_t(C.sub_4798A0((*C.uint32_t)(unsafe.Pointer(&v56))))
				return 1
			}
		} else if C.dword_5d4594_1049864 == 6 {
			if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136352))) != 0 {
				v16 := (v56.field_0 - 314) / 50
				v17 := (C.int(C.dword_5d4594_1062512) + v56.field_4 - 13) / 50
				if C.sub_464B40(v16, v17) != 0 {
					v18 := int(v17) + C.NOX_INVENTORY_ROW_COUNT*int(v16)
					if C.nox_client_inventory_grid_1050020[v18].field_140 != 0 {
						v19 := C.nox_client_inventory_grid_1050020[v18].field_0
						v20 := C.nox_client_inventory_grid_1050020[v18].field_4
						v19.field_32 = v20
						if v19 != nil {
							C.nox_xxx_trade_4657B0(C.short(v20))
							return 1
						}
					}
				}
			}
		} else if memmap.Uint8(0x5D4594, 1049870) != 1 ||
			C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136336))) != 1 {
			if memmap.Uint8(0x5D4594, 1049869) != 0 ||
				C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136384))) != 0 ||
				C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136400))) != 0 {
				if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136384))) == 1 {
					return 0
				}
				if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136400))) == 1 {
					return 0
				}
			} else {
				C.nox_xxx_wndSetCaptureMain_46ADC0(w456)
				if C.sub_479590() == 3 {
					C.nox_xxx_clientTradeMB_4657E0((*C.uint32_t)(unsafe.Pointer(&v56)))
				} else {
					C.sub_4658A0(C.int(C.dword_5d4594_1062456), &v56)
				}
				if memmap.Uint32(0x5D4594, 1049848) != 0 {
					C.nox_xxx_cursorSetDraggedItem_477690((*C.nox_drawable)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 1049848)))))
					C.nox_xxx_setKeybTimeout_4160D0(0)
					*(*C.int2)(memmap.PtrOff(0x5D4594, 1062572)) = v56
					C.nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
					return 1
				}
			}
		}
		return 1

	case 7:
		if C.nox_xxx_playerAnimCheck_4372B0() != 0 || C.dword_5d4594_1049864 == 6 {
			return 1
		}
		if memmap.Uint8(0x5D4594, 1049869) == 0 {
			if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136368))) != 0 {
				if (v56.field_4-13)/50 == 1 {
					if C.dword_5d4594_1049864 != 5 {
						C.sub_465CA0()
						return 1
					}
					sub_462740()
					return 1
				}
			}
		}
		fallthrough

	case 6:
		if C.nox_xxx_playerAnimCheck_4372B0() != 0 || C.dword_5d4594_1049864 == 6 {
			return 1
		}
		if C.dword_5d4594_1049864 == 5 {
			if C.nox_xxx_cursorGetTypePrev_477630() == 7 {
				sub_462740()
				return 1
			}
		} else {
			C.nox_xxx_wndClearCaptureMain_46ADE0(w456)
		}
		if C.dword_5d4594_1049864 == 4 {
			v58 = v59
			sub_473970(&v58, &v58)
			v28 := C.nox_drawable_find_49ABF0((*C.nox_point)(unsafe.Pointer(&v58)), 20)
			var v29 *C.wchar2_t
			if v28 != nil {
				v57.field_0 = C.nox_win_width / 2
				v57.field_4 = C.nox_win_height / 2
				sub_473970(&v57, &v57)
				dx := int32(v57.field_0) - *(*int32)(unsafe.Add(unsafe.Pointer(v28), 3*4))
				dy := int32(v57.field_4) - *(*int32)(unsafe.Add(unsafe.Pointer(v28), 4*4))
				if dx*dx+dy*dy <= 5625 {
					C.dword_5d4594_1049864 = 0
					return 1
				}
				v29 = C.nox_strman_loadString_40F1D0(internCStr("ObjectTooFar"), nil, internCStr(guiinvFile289), 3858)
			} else {
				v29 = C.nox_strman_loadString_40F1D0(internCStr("NoObject"), nil, internCStr(guiinvFile289), 3869)
			}
			C.nox_xxx_printCentered_445490(v29)
			C.dword_5d4594_1049864 = 0
			return 1
		}
		pDrag := memmap.Uint32(0x5D4594, 1049848)
		if pDrag == 0 {
			return 1
		}
		if !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(w456)), v59.field_0, v59.field_4)) ||
			C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136384))) != 0 ||
			C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136400))) != 0 {
			v58 = v59
			sub_473970(&v58, &v57)
			if C.dword_5d4594_1049856 == 1 {
				if C.sub_4C12C0() == 0 {
					C.nox_xxx_clientDrop_465BE0(&v57)
				}
			} else {
				v47 := int(C.dword_5d4594_1049800_inventory_click_row_index) + 21*int(C.dword_5d4594_1049796_inventory_click_column_index)
				v48 := int(C.nox_client_inventory_grid_1050020[v47].field_140)
				if v48 != 0 {
					var v49 unsafe.Pointer
					C.nox_xxx_wndClearCaptureMain_46ADE0(w456)
					if (*(*uint32)(unsafe.Pointer(uintptr(pDrag) + 112)) & 0x13001000) != 0 {
						v49 = unsafe.Pointer(uintptr(pDrag) + 432)
					}
					C.sub_4C05F0(0, 0)
					v53 := C.int(*(*uint32)(unsafe.Pointer(uintptr(pDrag) + 108)))
					v52 := C.int(*(*uint32)(unsafe.Pointer(uintptr(pDrag) + 128)))
					v50 := C.nox_strman_loadString_40F1D0(internCStr("DropLabel"), nil, internCStr(guiinvFile289), 4148)
					C.nox_gui_itemAmountDialog_4C0430(v50, v58.field_0, v58.field_4, v52, v53, v49, C.int(v48+1), 0, unsafe.Pointer(C.sub_465CD0), nil)
				} else if C.sub_4C12C0() == 0 {
					C.nox_xxx_clientDrop_465BE0(&v57)
				}
			}
			if C.dword_5d4594_1049856 == 0 {
				sub_4649B0(C.int(memmap.Int32(0x5D4594, 1049848)), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			}
			return finishDrag()
		}

		v32 := int32(memmap.Uint32(0x5D4594, 1062572)) - int32(v56.field_0)
		v33 := int32(memmap.Uint32(0x5D4594, 1062576)) - int32(v56.field_4)
		if !bool(C.nox_xxx_checkKeybTimeout_4160F0(0, C.uint(gameFPS()/3))) && v32*v32+v33*v33 < 100 {
			if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136352))) == 0 {
				return finishDrag()
			}
			if C.sub_4C12C0() == 0 {
				if (*(*uint32)(unsafe.Pointer(uintptr(pDrag) + 112)) & 0x3001000) != 0 {
					v35 := int(C.dword_5d4594_1049800_inventory_click_row_index) + C.NOX_INVENTORY_ROW_COUNT*int(C.dword_5d4594_1049796_inventory_click_column_index)
					if C.nox_client_inventory_grid_1050020[v35].field_136 != 0 {
						C.nox_xxx_clientSetAltWeapon_461550(0)
						C.nox_client_inventory_grid_1050020[v35].field_136 = 0
					} else if C.nox_client_inventory_grid_1050020[v35].field_132 != 0 {
						C.nox_xxx_clientDequip_464B70(C.int(pDrag))
					} else {
						C.nox_xxx_clientKeyEquip_465C30(C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
					}
				} else {
					C.nox_xxx_clientUse_465C70(C.int(pDrag))
				}
			}
			sub_4649B0(C.int(memmap.Int32(0x5D4594, 1049848)), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			return finishDrag()
		}

		if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136336))) != 0 && memmap.Uint8(0x5D4594, 1049870) == 0 {
			if C.dword_5d4594_1049856 == 0 {
				C.nox_xxx_clientEquip_4623B0(C.int(pDrag))
				sub_4649B0(C.int(memmap.Int32(0x5D4594, 1049848)), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			}
			return finishDrag()
		}
		if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136352))) == 0 {
			sub_4649B0(C.int(memmap.Int32(0x5D4594, 1049848)), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			return finishDrag()
		}
		v38 := *(*uint32)(unsafe.Pointer(uintptr(pDrag) + 108))
		if v38 == uint32(C.dword_5d4594_1062560) || v38 == memmap.Uint32(0x5D4594, 1049728) ||
			v38 == memmap.Uint32(0x5D4594, 1049724) || v38 == uint32(C.dword_5d4594_1062556) || v38 == uint32(C.dword_5d4594_1062564) {
			sub_4649B0(C.int(memmap.Int32(0x5D4594, 1049848)), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			return finishDrag()
		}
		C.dword_5d4594_1049804 = C.uint32_t((v56.field_0 - 314) / 50)
		C.dword_5d4594_1049808 = C.uint32_t((C.int(C.dword_5d4594_1062512) + v56.field_4 - 13) / 50)
		if C.sub_464B40(C.int(C.dword_5d4594_1049804), C.int(C.dword_5d4594_1049808)) == 0 {
			return finishDrag()
		}
		if C.dword_5d4594_1049856 != 0 {
			v39 := int(C.dword_5d4594_1049808) + C.NOX_INVENTORY_ROW_COUNT*int(C.dword_5d4594_1049804)
			v40 := C.nox_client_inventory_grid_1050020[v39].field_0
			if C.nox_client_inventory_grid_1050020[v39].field_140 != 0 && v40 != nil &&
				(((*(*uint32)(unsafe.Add(unsafe.Pointer(v40), 28*4))&0x2000000) != 0 &&
					(*(*uint32)(unsafe.Pointer(uintptr(pDrag)+112))&0x2000000) != 0 &&
					*(*uint32)(unsafe.Add(unsafe.Pointer(v40), 29*4)) == *(*uint32)(unsafe.Pointer(uintptr(pDrag)+116))) ||
					((*(*uint32)(unsafe.Add(unsafe.Pointer(v40), 28*4))&0x1001000) != 0 &&
						(*(*uint32)(unsafe.Pointer(uintptr(pDrag)+112))&0x1001000) != 0)) {
				*memmap.PtrUint32(0x5D4594, 1049860) = 1
				v40.field_32 = C.nox_client_inventory_grid_1050020[v39].field_4
				C.nox_xxx_clientEquip_4623B0(C.int(uintptr(unsafe.Pointer(v40))))
			} else {
				*memmap.PtrUint32(0x5D4594, 1049860) = 1
				C.nox_xxx_clientDequip_464B70(C.int(pDrag))
			}
			return finishDrag()
		}
		oldIdx := int(C.dword_5d4594_1049800_inventory_click_row_index) + C.NOX_INVENTORY_ROW_COUNT*int(C.dword_5d4594_1049796_inventory_click_column_index)
		if C.nox_client_inventory_grid_1050020[oldIdx].field_140 != 0 {
			sub_4649B0(C.int(pDrag), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			return finishDrag()
		}
		if sub_4649B0(C.int(pDrag), C.int(C.dword_5d4594_1049804), C.int(C.dword_5d4594_1049808)) == 0 {
			sub_4649B0(C.int(pDrag), C.int(C.dword_5d4594_1049796_inventory_click_column_index), C.int(C.dword_5d4594_1049800_inventory_click_row_index))
			return finishDrag()
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(792, 100)
		if v45 := C.nox_client_inventory_grid_1050020[oldIdx].field_136; v45 != 0 {
			v46 := int(C.dword_5d4594_1049808) + C.NOX_INVENTORY_ROW_COUNT*int(C.dword_5d4594_1049804)
			C.nox_client_inventory_grid_1050020[v46].field_136 = v45
			C.nox_client_inventory_grid_1050020[oldIdx].field_136 = 0
			C.dword_5d4594_1062480 = C.uint32_t(uintptr(unsafe.Pointer(&C.nox_client_inventory_grid_1050020[v46])))
		}
		C.sub_461B50()
		return finishDrag()

	case 8:
		return 1
	case 9:
		if C.dword_5d4594_1049864 == 5 {
			sub_462740()
			return 1
		}
		return 0
	case 19:
		if C.nox_xxx_playerAnimCheck_4372B0() != 0 {
			return 1
		}
		if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136384))) != 0 ||
			C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136400))) != 0 {
			if C.dword_5d4594_1049864 == 5 {
				return 1
			}
			return 0
		}
		C.nox_window_call_field_94_fnc(w456, 16391, C.int(memmap.Int32(0x5D4594, 1062500)), 0, nil, 0)
		return 1
	case 20:
		if C.nox_xxx_playerAnimCheck_4372B0() != 0 {
			return 1
		}
		if C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136384))) != 0 ||
			C.nox_xxx_pointInRect_4281F0(&v56, (*C.int4)(memmap.PtrOff(0x587000, 136400))) != 0 {
			if C.dword_5d4594_1049864 == 5 {
				return 1
			}
			return 0
		}
		C.nox_window_call_field_94_fnc(w456, 16391, C.int(memmap.Int32(0x5D4594, 1062504)), 0, nil, 0)
		return 1
	default:
		if C.dword_5d4594_1049864 == 5 {
			return 1
		}
		return 0
	}
}

//export nox_xxx_cliInventorySpriteUpd_465A30
func nox_xxx_cliInventorySpriteUpd_465A30() {
	idx := int(C.dword_5d4594_1049800_inventory_click_row_index) + C.NOX_INVENTORY_ROW_COUNT*int(C.dword_5d4594_1049796_inventory_click_column_index)
	cell := &C.nox_client_inventory_grid_1050020[idx]
	if cell.field_140 == 0 {
		return
	}
	v1 := C.nox_new_drawable_for_thing(C.int(cell.field_0.field_27))
	*memmap.PtrUint32(0x5D4594, 1049848) = uint32(uintptr(unsafe.Pointer(v1)))
	if v1 == nil {
		v2 := C.nox_strman_loadString_40F1D0(internCStr("DrawablesExhausted"), nil, internCStr(guiinvFile289), 1123)
		C.nox_xxx_printCentered_445490(v2)
		return
	}
	p1 := unsafe.Pointer(v1)
	*(*uint32)(unsafe.Add(p1, 30*4)) |= 0x40000000
	*(*uint32)(unsafe.Add(p1, 128)) = uint32(cell.field_4)
	copy(unsafe.Slice((*byte)(unsafe.Add(p1, 432)), 24), unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(cell.field_0), 432)), 24))
	*(*uint16)(unsafe.Add(p1, 292)) = uint16(cell.field_0.field_73_1)
	*(*uint16)(unsafe.Add(p1, 294)) = uint16(cell.field_0.field_73_2)
	selection, freeV3 := alloc.New(inventorySelection{})
	selection.Cell = unsafe.Pointer(cell)
	C.sub_461E60((***C.uint64_t)(unsafe.Pointer(selection)))
	freeV3()
}

//export sub_466160
func sub_466160() C.int {
	var v0 *C.wchar2_t
	if memmap.Uint8(0x5D4594, 1049868) == 2 {
		v0 = C.nox_strman_loadString_40F1D0(internCStr("CloseInventoryTT"), nil, internCStr(guiinvFile289), 410)
	} else {
		v0 = C.nox_strman_loadString_40F1D0(internCStr("OpenInventoryTT"), nil, internCStr(guiinvFile289), 414)
	}
	C.nox_xxx_cursorSetTooltip_4776B0(v0)
	return 1
}

//export sub_4661D0
func sub_4661D0() C.int {
	if C.dword_5d4594_1062480 != 0 {
		dr := *(**C.nox_drawable)(unsafe.Pointer(uintptr(C.dword_5d4594_1062480)))
		v0 := C.nox_xxx_clientAskInfoMb_4BF050(dr)
		C.nox_xxx_cursorSetTooltip_4776B0(v0)
	} else {
		v2 := C.nox_strman_loadString_40F1D0(internCStr("ToolTipWeapon2Area"), nil, internCStr(guiinvFile289), 3331)
		C.nox_xxx_cursorSetTooltip_4776B0(v2)
	}
	return 1
}

//export sub_466660
func sub_466660(a1 C.int, a2 *C.int2) *C.wchar2_t {
	if C.nox_xxx_pointInRect_4281F0(a2, (*C.int4)(memmap.PtrOff(0x587000, 136336))) == 0 {
		if memmap.Uint8(0x5D4594, 1049869) == 0 {
			var v8, v9 C.int
			if C.nox_xxx_pointInRect_4281F0(a2, (*C.int4)(memmap.PtrOff(0x587000, 136368))) != 0 {
				v8 = (a2.field_4 - 13) / 50
				v9 = 20
				C.dword_5d4594_1049796_inventory_click_column_index = C.uint32_t(v8)
			} else {
				if C.nox_xxx_pointInRect_4281F0(a2, (*C.int4)(memmap.PtrOff(0x587000, 136352))) == 0 {
					return nil
				}
				v8 = (a2.field_0 - 314) / 50
				C.dword_5d4594_1049796_inventory_click_column_index = C.uint32_t(v8)
				v9 = (a2.field_4 + C.int(C.dword_5d4594_1062512) - 13) / 50
			}
			C.dword_5d4594_1049800_inventory_click_row_index = C.uint32_t(v9)
			if C.sub_464B40(v8, v9) != 0 {
				v12 := int(C.dword_5d4594_1049800_inventory_click_row_index) + C.NOX_INVENTORY_ROW_COUNT*int(C.dword_5d4594_1049796_inventory_click_column_index)
				if C.nox_client_inventory_grid_1050020[v12].field_140 != 0 {
					v13 := C.nox_client_inventory_grid_1050020[v12].field_0
					v13.field_32 = C.nox_client_inventory_grid_1050020[v12].field_4
					return C.nox_xxx_clientAskInfoMb_4BF050(v13)
				}
			}
		}
		return nil
	}
	if memmap.Uint8(0x5D4594, 1049870) == 1 {
		return nil
	}
	v3 := C.sub_465990((*C.uint32_t)(unsafe.Pointer(a2)))
	if v3 == -1 {
		return C.nox_strman_loadString_40F1D0(internCStr("DollRegionError"), nil, internCStr(guiinvFile289), 3155)
	}
	v5 := (*C.nox_drawable)(unsafe.Pointer(uintptr(C.array_5D4594_1049872[v3])))
	if v5 != nil {
		return C.nox_xxx_clientAskInfoMb_4BF050(v5)
	}
	return C.nox_strman_loadString_40F1D0(internCStr("ToolTipDrag"), nil, internCStr(guiinvFile289), 3159)
}

//export nox_xxx_inventroryOnHovewerSub_4667E0
func nox_xxx_inventroryOnHovewerSub_4667E0(a1 C.int, a2 C.int, a3 C.uint) C.int {
	var v15 C.int2
	v15.field_0 = C.int(uint16(a3))
	v15.field_4 = C.int(a3 >> 16)
	v3 := 40
	v4 := 0
	for v3 <= int(uint16(a3)) {
		v3 += 35
		v4++
	}
	v5 := 0
	enchMask := memmap.Uint32(0x5D4594, 1062540)
	for v5 < 32 {
		if ((uint32(1) << v5) & enchMask) != 0 && v5 != 31 {
			v4--
		}
		if v4 < 0 {
			break
		}
		v5++
	}
	if v5 != 32 {
		v6 := C.nox_xxx_getEnchantSpell_424920(C.int(v5))
		v7 := C.nox_xxx_spellTitle_424930(v6)
		C.nox_xxx_cursorSetTooltip_4776B0(v7)
		return 1
	}
	v9 := 0
	statMask := memmap.Uint8(0x5D4594, 1062536)
	for v9 < 6 {
		if ((uint8(1) << v9) & statMask) != 0 {
			v4--
		}
		if v4 < 0 {
			break
		}
		v9++
	}
	if v9 != 6 {
		v10 := C.sub_413480(C.char(1 << v9))
		C.nox_xxx_cursorSetTooltip_4776B0(v10)
		return 1
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.nox_xxx_cursorSetTooltip_4776B0(nil)
		return 1
	}
	if C.nox_xxx_pointInRect_4281F0(&v15, (*C.int4)(memmap.PtrOff(0x5D4594, 1049812))) == 1 {
		v12 := C.nox_strman_loadString_40F1D0(internCStr("thing.db:AnkhGUI"), nil, internCStr(guiinvFile289), 4385)
		C.nox_xxx_cursorSetTooltip_4776B0(v12)
		return 1
	}
	if C.nox_xxx_pointInRect_4281F0(&v15, (*C.int4)(memmap.PtrOff(0x5D4594, 1049828))) == 1 && C.sub_4BFD30() == 1 {
		v14 := C.nox_strman_loadString_40F1D0(internCStr("GeneralPrint:TooltipKeyIcon"), nil, internCStr(guiinvFile289), 4388)
		C.nox_xxx_cursorSetTooltip_4776B0(v14)
		return 1
	}
	C.nox_xxx_cursorSetTooltip_4776B0(nil)
	return 1
}

//export sub_466E20
func sub_466E20(a1 *C.uint32_t) C.int {
	var v1 *C.wchar2_t
	switch *a1 {
	case 0x2391:
		v1 = C.nox_strman_loadString_40F1D0(internCStr("JournalModeTT"), nil, internCStr(guiinvFile289), 424)
	case 0x2392:
		v1 = C.nox_strman_loadString_40F1D0(internCStr("InventoryModeTT"), nil, internCStr(guiinvFile289), 428)
	case 0x2393:
		v1 = C.nox_strman_loadString_40F1D0(internCStr("StatsModeTT"), nil, internCStr(guiinvFile289), 432)
	case 0x2394:
		v1 = C.nox_strman_loadString_40F1D0(internCStr("PaperDollModeTT"), nil, internCStr(guiinvFile289), 436)
	case 0x2397:
		v1 = C.nox_strman_loadString_40F1D0(internCStr("CloseInventoryTT"), nil, internCStr(guiinvFile289), 440)
	default:
		return 0
	}
	C.nox_xxx_cursorSetTooltip_4776B0(v1)
	return 1
}

//export nox_xxx_inventoryNameSignInit_4671E0
func nox_xxx_inventoryNameSignInit_4671E0() C.int {
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1062588))
	C.nox_wcscpy(dst, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1063676)))
	var result C.int
	var v1 uintptr
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) || C.nox_xxx_isQuest_4D6F50() != 0 || C.sub_4D6F70() != 0 {
		result = C.int(C.dword_5d4594_1049844)
		if result > C.NOX_PLAYER_MAX_LEVEL {
			result = C.NOX_PLAYER_MAX_LEVEL
		}
		v1 = uintptr(C.dword_8531A0_2576)
	} else {
		v1 = uintptr(C.dword_8531A0_2576)
		if v1 == 0 {
			return 0
		}
		result = C.int(*(*int8)(unsafe.Pointer(v1 + 3684)))
	}
	if v1 != 0 {
		v5Buf, freeV5 := alloc.New([100]byte{})
		clsName := *(**C.char)(memmap.PtrOff(0x587000, uintptr(29456+4*uint32(*(*uint8)(unsafe.Pointer(v1 + 2251))))))
		c289_sprintf_exp((*C.char)(unsafe.Pointer(&v5Buf[0])), clsName, result)
		v4 := C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(&v5Buf[0])), nil, internCStr(guiinvFile289), 4763)
		freeV5()
		v3 := C.int(uintptr(C.dword_8531A0_2576) + 4704)
		v2 := C.nox_strman_loadString_40F1D0(internCStr("ElaborateNameFormat"), nil, internCStr(guiinvFile289), 4761)
		c289_swprintf2i(dst, v2, v3, C.int(uintptr(unsafe.Pointer(v4))))
		result = C.int(C.nox_wcslen(dst))
	}
	return result
}

//export sub_467750
func sub_467750(a1 C.int, a2 C.char) C.int {
	if a1 != 0 {
		if v2 := unsafe.Pointer(C.sub_461EF0(a1)); v2 != nil {
			if C.dword_5d4594_1062480 != 0 {
				*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1062480) + 136)) = 0
			}
			C.dword_5d4594_1062480 = C.uint32_t(*(*uint32)(v2))
			*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1062480) + 136)) = 1
			return 1
		}
	} else {
		if C.dword_5d4594_1062480 != 0 {
			*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1062480) + 136)) = 0
			C.dword_5d4594_1062480 = 0
		}
	}
	if a2 != 0 {
		if a2 != 1 {
			return 0
		}
		v5 := C.nox_strman_loadString_40F1D0(internCStr("Weapon2CantUse"), nil, internCStr(guiinvFile289), 5379)
		C.nox_xxx_printCentered_445490(v5)
		if C.dword_5d4594_1062484 == 0 {
			return 0
		}
		if v6 := unsafe.Pointer(C.sub_461EF0(C.int(C.dword_5d4594_1062484))); v6 != nil {
			C.nox_xxx_clientSetAltWeapon_461550(C.int(*(*uint32)(v6)))
			return 0
		}
	}
	C.dword_5d4594_1062484 = 0
	return 0
}

func c289_swprintf0(dst *C.wchar2_t, fmt *C.wchar2_t) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt))
}

func c289_swprintf1i(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}

func c289_swprintf2i(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int, a2 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1, a2)
}

func c289_swprintf1d(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.double) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}

func c289_swprintf_sp(dst *C.wchar2_t, s *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s ", s)
}

func c289_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}

func c289_sprintf_exp(dst *C.char, cls *C.char, lvl C.int) {
	noxSprintfG(unsafe.Pointer(dst), "experience:%s%d", cls, lvl)
}
