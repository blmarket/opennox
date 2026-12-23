package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"

extern uint32_t dword_5d4594_1307716;
extern uint32_t dword_5d4594_1307720;

static int g311_wnd_call94(int wnd, int a, int b, int c) {
	return nox_window_call_field_94((nox_window*)wnd, a, b, c);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_4A2560
func sub_4A2560(a1 *C.uint32_t, a2 C.int) C.int {
	p1 := (*C.int2)(unsafe.Pointer(a1))
	entry := (*Nox_gui_server_ent_t)(unsafe.Pointer(uintptr(uint32(a2))))
	v2 := float64(int32(entry.Field_11_0) - int32(p1.field_0))
	v3 := float64(int32(entry.Field_11_2) - int32(p1.field_4))
	if math.Sqrt(v3*v3+v2*v2) <= *memmap.PtrFloat64(0x581450, 9720) {
		return 1
	}
	return 0
}

//export sub_4A25C0
func sub_4A25C0(a1 *C.uint32_t, a2 *C.int) C.int {
	var v2 C.int
	for v3 := C.nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(unsafe.Pointer(a2))); v3 != nil; v3 = C.nox_common_list_getNextSafe_4258A0(v3) {
		if sub_4A2560(a1, C.int(uintptr(unsafe.Pointer(v3)))) != 0 {
			v2++
		}
	}
	return v2
}

//export sub_4A2610
func sub_4A2610(a1 C.int, a2 *C.uint32_t, a3 *C.int) C.int {
	C.dword_5d4594_1307720 = 0
	for i := C.nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(unsafe.Pointer(a3))); i != nil; i = C.nox_common_list_getNextSafe_4258A0(i) {
		if sub_4A2560(a2, C.int(uintptr(unsafe.Pointer(i)))) != 0 {
			v4 := uintptr(C.dword_5d4594_1307720)
			*memmap.PtrUint32(0x5D4594, 1307316+4*v4) = uint32(uintptr(unsafe.Pointer(i)))
			C.dword_5d4594_1307720++
		}
	}
	if int32(C.dword_5d4594_1307720) > 0 {
		fn, freeFn := alloc.CString("proxlist.wnd")
		cb := unsafe.Pointer((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))).field_94)
		w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(fn)), cb)
		freeFn()
		C.dword_5d4594_1307716 = C.uint32_t(uintptr(unsafe.Pointer(w)))
		a2s := (*C.int2)(unsafe.Pointer(a2))
		var v15 [2]C.uint32_t
		C.sub_4A2830(C.int(uint32(a2s.field_0)+216), C.int(uint32(a2s.field_4)+27), &v15[0])
		C.nox_window_setPos_46A9B0(w, C.int(v15[0]), C.int(v15[1]))
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1307716), a1)
		v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10064)
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10062)
		v13 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10063)
		v7 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10061)
		v8 := (*listBoxState)(v7.widget_data)
		s1, freeS1 := alloc.CString("UISlider")
		v14 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s1)))
		freeS1()
		s2, freeS2 := alloc.CString("UISliderLit")
		v9 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s2)))
		freeS2()
		C.sub_4B5700(v5, nil, nil, unsafe.Pointer(v14), unsafe.Pointer(v9), unsafe.Pointer(v9))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v5))), C.int(uintptr(unsafe.Pointer(v7))))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v6))), C.int(uintptr(unsafe.Pointer(v7))))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v13))), C.int(uintptr(unsafe.Pointer(v7))))
		v8.Slider = uint32(uintptr(unsafe.Pointer(v5)))
		v8.Up = uint32(uintptr(unsafe.Pointer(v6)))
		v8.Down = uint32(uintptr(unsafe.Pointer(v13)))
		v5d := v5.field_100
		v5d.width = 16
		v5d.height = 10
		var v16 [64]C.char
		var v17 [128]C.wchar2_t
		for v10 := int32(0); v10 < int32(C.dword_5d4594_1307720); v10++ {
			item := (*Nox_gui_server_ent_t)(*memmap.PtrPtr(0x5D4594, 1307316+4*uintptr(v10)))
			if item.ServerNameBuf[0] != 0 {
				C.strncpy(&v16[0], (*C.char)(unsafe.Pointer(&item.ServerNameBuf[0])), 15)
				v16[15] = 0
			} else {
				C.nox_sprintAddrPort_43BC80((*C.char)(unsafe.Pointer(&item.AddrBuf[0])), C.uint16_t(item.Port()), &v16[0])
			}
			g311_swprintf_ms(&v17[0], &v16[0], C.int(item.PingVal))
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(v7))), 16397, C.int(uintptr(unsafe.Pointer(&v17[0]))), -1)
		}
	}
	return C.int(C.dword_5d4594_1307716)
}

//export nox_xxx_wndListboxProcWithoutData10_4A28E0
func nox_xxx_wndListboxProcWithoutData10_4A28E0(a1 *C.uint32_t, a2 C.int, a3 C.uint, a4 C.int) C.int {
	v4 := unsafe.Pointer(a1)
	win := (*C.nox_window)(v4)
	draw := &win.draw_data
	v5 := (*listBoxState)(win.widget_data)
	switch a2 {
	case 5, 17, 18:
		return 1
	case 6, 7:
		prevSel := v5.Selection
		v13 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60(win, &wx, &wy)
		if draw.text[0] != 0 {
			wy += C.uint(C.nox_xxx_guiFontHeightMB_43F320(draw.font) + 1)
		}
		v15 := int32(0)
		v5.Selection = -2
		items := v5.rows()
		visH := int32(v5.VisibleHeight)
		scrTop := int32(v5.ScrollTop)
		cnt := int32(v5.Used)
		for v16 := uintptr(0); ; v16++ {
			if (v16 > 0 && items[v16-1].Bottom > visH+scrTop) || v15 == cnt {
				v5.Selection = -1
				break
			}
			if items[v16].Bottom <= v13+scrTop-int32(wy) {
				v15++
				continue
			}
			break
		}
		if v15 == prevSel && v5.RequireSelection == 0 {
			v5.Selection = -1
		}
		if v5.Selection == -2 && v15 < cnt {
			v5.Selection = v15
		}
		if v5.Selection < 0 && v5.RequireSelection != 0 {
			v5.Selection = prevSel
		}
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, C.int(uintptr(v4)), C.int(v5.Selection))
		return 1
	case 8:
		if (draw.style & 0x100) != 0 {
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 0x4000, C.int(uintptr(v4)), 0)
		}
		return 1
	case 10, 11:
		v18 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60(win, &wx, &wy)
		if draw.text[0] != 0 {
			wy += C.uint(C.nox_xxx_guiFontHeightMB_43F320(draw.font) + 1)
		}
		items := v5.rows()
		visH := int32(v5.VisibleHeight)
		scrTop := int32(v5.ScrollTop)
		cnt := int32(v5.Used)
		v20 := int32(0)
		for v21 := uintptr(0); (v21 <= 0 || items[v21-1].Bottom <= visH+scrTop) && v20 != cnt; v21++ {
			if items[v21].Bottom > v18+scrTop-int32(wy) {
				C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16401, C.int(uintptr(v4)), C.int(v20))
				return 1
			}
			v20++
		}
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16401, C.int(uintptr(v4)), -1)
		return 1
	case 19:
		v8 := v5.Selection
		if v8 == -1 {
			v5.Selection = 0
			nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
		} else if v8 > 0 {
			v11 := v8 - 1
			v5.Selection = v11
			items := v5.rows()
			if items[v11].Bottom < int32(v5.ScrollTop) {
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), -1, 1)
			}
		}
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, C.int(uintptr(v4)), C.int(v5.Selection))
		return 1
	case 20:
		v7 := v5.Selection
		if v7 == -1 {
			v5.Selection = 0
			nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
		} else if v7 < int32(v5.Used)-1 {
			v9 := v7 + 1
			v10 := int32(v5.VisibleHeight) + int32(v5.ScrollTop)
			v5.Selection = v9
			items := v5.rows()
			if items[v9].Bottom > v10 {
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 1, 1)
			}
		}
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, C.int(uintptr(v4)), C.int(v5.Selection))
		return 1
	case 21:
		switch a3 {
		case 0xF, 0xCD:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_46A8A0()
			}
			return 1
		case 0x1C, 0x39:
			if a4 == 1 {
				C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, C.int(uintptr(v4)), C.int(v5.Selection))
			}
			return 1
		case 0xC8:
			if a4 != 2 {
				return 1
			}
			v8 := v5.Selection
			if v8 == -1 {
				v5.Selection = 0
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
			} else if v8 > 0 {
				v11 := v8 - 1
				v5.Selection = v11
				items := v5.rows()
				if items[v11].Bottom < int32(v5.ScrollTop) {
					nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), -1, 1)
				}
			}
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, C.int(uintptr(v4)), C.int(v5.Selection))
			return 1
		case 0xCB:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_0_46A8B0()
			}
			return 1
		case 0xD0:
			if a4 != 2 {
				return 1
			}
			v7 := v5.Selection
			if v7 == -1 {
				v5.Selection = 0
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
			} else if v7 < int32(v5.Used)-1 {
				v9 := v7 + 1
				v10 := int32(v5.VisibleHeight) + int32(v5.ScrollTop)
				v5.Selection = v9
				items := v5.rows()
				if items[v9].Bottom > v10 {
					nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 1, 1)
				}
			}
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, C.int(uintptr(v4)), C.int(v5.Selection))
			return 1
		default:
			return 0
		}
	default:
		return 0
	}
}

//export nox_xxx_wndListBox_4A2D10
func nox_xxx_wndListBox_4A2D10(a1, a2, a3 C.int) C.int {
	v3 := (*listBoxState)((*gui.Window)(unsafe.Pointer(uintptr(uint32(a1)))).WidgetData)
	v4 := int32(a2) + int32(C.sub_4A4800(C.int(uintptr(unsafe.Pointer(v3)))))
	if v4 >= 0 {
		v5 := int32(v3.Used)
		if v4 >= v5 {
			v4 = v5 - 1
		}
	} else {
		v4 = 0
	}
	if a3 != 0 {
		if v4 <= 0 {
			v3.ScrollTop = 0
		} else {
			items := v3.rows()
			v3.ScrollTop = int16(items[v4-1].Bottom) + 1
		}
	}
	slider := uintptr(v3.Slider)
	if slider == 0 {
		return 0
	}
	sliderWin := (*C.nox_window)(unsafe.Pointer(slider))
	sdata := (*C.nox_slider_data)(sliderWin.widget_data)
	v7 := v3.TotalHeight - int32(v3.VisibleHeight) + 3
	if v7 < 0 {
		v7 = 0
	}
	sdata.max = C.uint32_t(v7)
	thumb := sliderWin.field_100
	num := sliderWin.height - thumb.height
	sdata.scale = C.float(float64(num) / float64(v7))
	if a3 != 0 {
		return C.g311_wnd_call94(C.int(slider), 16394, C.int(v7-int32(v3.ScrollTop)), 0)
	}
	return C.int(uintptr(unsafe.Pointer(sdata)))
}

//export nox_xxx_wndListboxProcWithData10_4A2DE0
func nox_xxx_wndListboxProcWithData10_4A2DE0(a1, a2 C.int, a3 C.uint, a4 C.int) C.int {
	p1 := uintptr(uint32(a1))
	draw := &(*C.nox_window)(unsafe.Pointer(p1)).draw_data
	v5 := (*listBoxState)((*gui.Window)(unsafe.Pointer(p1)).WidgetData)
	switch a2 {
	case 5, 17, 18:
		return 1
	case 6, 7:
		v7 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p1)), &wx, &wy)
		v9 := int32(wy)
		if draw.text[0] != 0 {
			v9 += int32(C.nox_xxx_guiFontHeightMB_43F320(draw.font)) + 1
		}
		items := v5.rows()
		visH := int32(v5.VisibleHeight)
		scrTop := int32(v5.ScrollTop)
		cnt := int32(v5.Used)
		v10 := int32(0)
		for v11 := uintptr(0); ; v11++ {
			if v11 > 0 && items[v11-1].Bottom > visH+scrTop {
				v10 = -1
				break
			}
			if v10 == cnt {
				v10 = -1
				break
			}
			if items[v11].Bottom <= v7+scrTop-v9 {
				v10++
				continue
			}
			break
		}
		v5.toggleSelection(v10)
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16400, a1, C.int(v10))
		return 1
	case 8:
		if (draw.style & 0x100) != 0 {
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 0x4000, a1, 0)
		}
		return 1
	case 10, 11:
		v16 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p1)), &wx, &wy)
		v18 := int32(wy)
		if draw.text[0] != 0 {
			v18 += int32(C.nox_xxx_guiFontHeightMB_43F320(draw.font)) + 1
		}
		items := v5.rows()
		visH := int32(v5.VisibleHeight)
		scrTop := int32(v5.ScrollTop)
		cnt := int32(v5.Used)
		v19 := int32(0)
		for v20 := uintptr(0); ; v20++ {
			if v20 > 0 && items[v20-1].Bottom > visH+scrTop {
				C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16401, a1, -1)
				return 1
			}
			if v19 == cnt {
				break
			}
			if items[v20].Bottom <= v16+scrTop-v18 {
				v19++
				continue
			}
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16401, a1, C.int(v19))
			return 1
		}
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(draw.win))), 16401, a1, -1)
		return 1
	case 19:
		if v5.Up != 0 && v5.ScrollTop > 0 {
			nox_xxx_wndListBox_4A2D10(a1, -1, 1)
		}
		return 1
	case 20:
		if v5.Down != 0 && int32(v5.VisibleHeight)+int32(v5.ScrollTop) <= v5.TotalHeight {
			nox_xxx_wndListBox_4A2D10(a1, 1, 1)
		}
		return 1
	case 21:
		if a3 != 15 {
			return 0
		}
		if a4 == 2 {
			C.nox_xxx_wndRetNULL_46A8A0()
		}
		return 1
	default:
		return 0
	}
}

//export nox_xxx_wndListboxProcPre_4A30D0
func nox_xxx_wndListboxProcPre_4A30D0(win *C.nox_window, ev C.uint, a3 C.uint32_t, a4 C.int) C.int {
	wp := uintptr(unsafe.Pointer(win))
	sd := (*listBoxState)(asWindow(win).WidgetData)
	winInt := C.int(wp)
	if ev > 16402 {
		cnt := int32(sd.Capacity)
		multi := sd.Multi != 0
		items := sd.rows()
		switch ev {
		case 0x4013:
			ind := int32(a3)
			if ind < 0 || ind >= cnt {
				if multi {
					sd.resetSelections()
					return 0
				}
				sd.Selection = -1
				return 0
			}
			v37 := &items[ind]
			if v37.Text[0] == 0 {
				return 0
			}
			if multi {
				sel := sd.selections()
				sel[0] = ind
				if len(sel) > 1 {
					sel[1] = -1
				}
				return 0
			}
			v38 := int32(sd.ScrollTop)
			sd.Selection = ind
			if v37.Bottom < v38 {
				C.g311_wnd_call94(winInt, 16412, C.int(ind), 0)
				return 0
			}
			v39 := int32(sd.VisibleHeight)
			if v37.Bottom > v38+v39 {
				if ind <= 0 {
					sd.ScrollTop = 0
				} else {
					sd.ScrollTop = int16(v37.Bottom) - int16(v39)
				}
				nox_xxx_wndListBox_4A2D10(winInt, 0, 1)
			}
			return 0
		case 0x4014:
			return C.int(sd.Selection)
		case 0x4015:
			ind := int32(a3)
			if ind < 0 || ind >= cnt {
				if multi {
					sd.resetSelections()
				}
				return 0
			}
			if items[ind].Text[0] == 0 || !multi {
				return 0
			}
			sd.toggleSelection(ind)
			return 0
		case 0x4016:
			ind := int32(a3)
			if ind < 0 || ind >= cnt {
				return 0
			}
			return C.int(uintptr(unsafe.Pointer(&items[ind].Text[0])))
		case 0x4017:
			ind := int32(a4)
			wstr := (*C.wchar2_t)(unsafe.Pointer(uintptr(a3)))
			if ind < 0 || ind >= cnt {
				return 0
			}
			dst := (*C.wchar2_t)(unsafe.Pointer(&items[ind].Text[0]))
			C.nox_wcsncpy(dst, wstr, 255)
			items[ind].Text[min(255, int(C.nox_wcslen(wstr)))] = 0
			return 0
		case 0x4018:
			sd.Up = uint32(a3)
			return 0
		case 0x4019:
			sd.Down = uint32(a3)
			return 0
		case 0x401A:
			sd.Slider = uint32(a3)
			return 0
		case 0x401B:
			ind := int32(a3)
			v40 := int32(sd.Used)
			if ind < 0 || v40 < ind {
				return 0
			}
			copy(items, items[ind:v40])
			sd.Used -= int16(ind)
			sd.Cursor = sd.Used
			if multi {
				sel := sd.selections()
				for v42 := int32(0); int(v42) < len(sel) && sel[v42] >= 0; v42++ {
					v43 := sel[v42]
					if ind < v43 {
						C.sub_4A3090((*C.short)(unsafe.Pointer(sd)), C.int(v42))
						v42--
					} else {
						sel[v42] = v43 - ind
					}
					sel = sd.selections()
				}
			} else {
				v44 := sd.Selection
				if v44 > 0 {
					sd.Selection = v44 - ind
				}
			}
			if sd.ScrollTop > 0 {
				nox_xxx_wndListBox_4A2D10(winInt, C.int(-ind), 1)
			}
			nox_xxx_wndListBox_4A3A70(winInt)
			return 1
		case 0x401C:
			ind := int32(a3)
			if ind-1 >= 0 && ind-1 < cnt {
				sd.ScrollTop = int16(items[ind-1].Bottom) + 1
			} else {
				sd.ScrollTop = 0
			}
			v45 := int32(sd.VisibleHeight)
			v46 := sd.TotalHeight
			if int32(sd.ScrollTop)+v45 >= v46 {
				sd.ScrollTop = int16(v46 - v45)
			}
			nox_xxx_wndListBox_4A2D10(winInt, 0, 1)
			return 0
		default:
			return 0
		}
	}
	if ev == 16402 {
		if int32(a3) >= 0 {
			v32 := sd.Used
			if int32(a3) <= int32(v32) {
				sd.Cursor = int16(a3)
			} else {
				sd.Cursor = v32
			}
		} else {
			sd.Cursor = 0
		}
		return 0
	}
	if ev > 0x4007 {
		cnt := int32(sd.Capacity)
		multi := sd.Multi != 0
		items := sd.rows()
		switch ev {
		case 0x4009:
			v29 := int32(sd.VisibleHeight)
			slider := uintptr(sd.Slider)
			sliderMax := int32(uint16((*C.nox_slider_data)((*C.nox_window)(unsafe.Pointer(slider)).widget_data).max))
			v30 := sliderMax - int32(a4)
			v31 := sd.TotalHeight - v29 + 1
			if v30 > v31 {
				v30 = v31
			}
			if v30 < 0 {
				v30 = 0
			}
			sd.ScrollTop = int16(v30)
			nox_xxx_wndListBox_4A2D10(winInt, 0, 0)
			return 0
		case 16397:
			v18 := int32(sd.Cursor)
			v19 := int32(sd.Used)
			if v18 != v19 {
				if v19 < cnt {
					for v20 := v19 - 1; v20 >= int32(sd.Cursor); v20-- {
						items[v20+1] = items[v20]
					}
					nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
				} else {
					if sd.DropOldest == 0 {
						return 0
					}
					C.g311_wnd_call94(winInt, 16411, 1, 0)
					for v23 := int32(sd.Used) - 1; v23 >= int32(sd.Cursor); v23-- {
						items[v23+1] = items[v23]
					}
					nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
				}
			} else if v18 >= cnt {
				if sd.DropOldest == 0 {
					return 0
				}
				C.g311_wnd_call94(winInt, 16411, 1, 0)
				nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
			} else {
				nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
			}
			if sd.AutoScroll != 0 {
				for items[int32(sd.Cursor)-1].Bottom >= int32(sd.ScrollTop)+int32(sd.VisibleHeight) {
					nox_xxx_wndListBox_4A2D10(winInt, 1, 1)
				}
			}
			if multi {
				sel := sd.selections()
				for v27 := int32(0); int(v27) < len(sel) && sel[v27] >= 0; v27++ {
					v28 := sel[v27]
					if int32(sd.Cursor) < v28 {
						sel[v27] = v28 + 1
					}
					sel = sd.selections()
				}
			} else if int32(sd.Cursor) < sd.Selection {
				sd.Selection++
			}
			return 1
		case 0x400E:
			ind := int32(a3)
			v12 := int32(sd.Used)
			if ind < 0 || ind >= v12 {
				return 0
			}
			for i := ind; i < v12-1; i++ {
				items[i] = items[i+1]
			}
			sd.Used--
			v13 := int32(sd.Used)
			items[v13] = listBoxRow{}
			sd.Cursor = int16(v13)

			if multi {
				sel := sd.selections()
				for v15 := int32(0); int(v15) < len(sel) && sel[v15] >= 0; v15++ {
					v16 := sel[v15]
					if ind >= v16 {
						if ind == v16 {
							C.sub_4A3090((*C.short)(unsafe.Pointer(sd)), C.int(v15))
							v15--
						}
					} else {
						sel[v15] = v16 - 1
					}
					sel = sd.selections()
				}
			} else {
				v17 := sd.Selection
				if ind < v17 {
					sd.Selection = v17 - 1
				} else if ind == v17 {
					sd.Selection = -1
				}
			}
			nox_xxx_wndListBox_4A3A70(winInt)
			return 0
		case 0x400F:
			clear(items)
			if a3 != 1 {
				sd.ScrollTop = 0
			}
			if multi {
				sd.resetSelections()
			} else {
				sd.Selection = -1
			}
			sd.Cursor = 0
			sd.Used = 0
			sd.TotalHeight = 0
			nox_xxx_wndListBox_4A2D10(winInt, 0, 1)
			return 0
		default:
			return 0
		}
	}
	if ev == 16391 || ev == 0x4000 {
		if uint32(a3) == sd.Up {
			if sd.ScrollTop > 0 {
				nox_xxx_wndListBox_4A2D10(winInt, -1, 1)
			}
		} else if uint32(a3) == sd.Down && int32(sd.VisibleHeight)+int32(sd.ScrollTop) <= sd.TotalHeight {
			nox_xxx_wndListBox_4A2D10(winInt, 1, 1)
		}
		return 0
	}
	if ev == 16385 {
		wstr := (*C.wchar2_t)(unsafe.Pointer(uintptr(a3)))
		C.nox_wcsncpy(&win.draw_data.text[0], wstr, 63)
		win.draw_data.text[C.nox_wcslen(wstr)] = 0
		return 0
	}
	if ev == 16388 {
		if v9 := uintptr(sd.Up); v9 != 0 {
			C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(v9)), C.int(int32(a3)-int32((*C.nox_window)(unsafe.Pointer(v9)).width)), 0)
		}
		if v10 := uintptr(sd.Down); v10 != 0 {
			C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(v10)), C.int(int32(a3)-int32((*C.nox_window)(unsafe.Pointer(v10)).width)), C.int(int32(a4)-int32((*C.nox_window)(unsafe.Pointer(v10)).height)))
		}
		if v11 := uintptr(sd.Slider); v11 != 0 {
			v7h := (*C.nox_window)(unsafe.Pointer(uintptr(sd.Up))).height
			C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(v11)), C.int(int32(a3)-int32((*C.nox_window)(unsafe.Pointer(v11)).width)), C.int(v7h))
			th := int32((*C.nox_window)(unsafe.Pointer(v11)).field_100.height)
			C.sub_46AB20((*C.uint)(unsafe.Pointer(v11)), C.int(int32((*C.nox_window)(unsafe.Pointer(v11)).width)), C.int(int32(a4)-2*th))
		}
		sd.VisibleHeight = int16(a4)
		if win.draw_data.text[0] != 0 {
			sd.VisibleHeight -= int16(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(win.draw_data.font)))
		}
		return 0
	}
	if ev == 2 {
		if sd != nil {
			C.free(unsafe.Pointer(sd.Items))
			if sd.Multi != 0 {
				C.free(unsafe.Pointer(uintptr(uint32(sd.Selection))))
			}
			C.free(unsafe.Pointer(sd))
		}
		asWindow(win).WidgetData = nil
		return 0
	}
	if ev == 23 {
		if a3 != 0 {
			win.draw_data.field_0 |= 2
		} else {
			win.draw_data.field_0 &^= 2
		}
		v7 := C.nox_xxx_wndGetID_46B0A0(win)
		C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16387, C.int(a3), v7)
		return 1
	}
	return 0
}

//export nox_xxx_wndListBox_4A3A70
func nox_xxx_wndListBox_4A3A70(a1 C.int) C.int {
	v3 := (*listBoxState)((*gui.Window)(unsafe.Pointer(uintptr(uint32(a1)))).WidgetData)
	cnt := int32(v3.Used)
	items := v3.rows()
	v2 := int32(0)
	for v1 := int32(0); v1 < cnt; v1++ {
		v5 := &items[v1]
		v2 += int32(v5.Height) + 1
		v5.Bottom = v2
	}
	v3.TotalHeight = v2
	return nox_xxx_wndListBox_4A2D10(a1, 0, 1)
}

//export nox_xxx_wndListBoxAddLine_4A3AC0
func nox_xxx_wndListBoxAddLine_4A3AC0(a1 *C.wchar2_t, a2 C.int, a3 *C.uint32_t) C.int {
	win := (*C.nox_window)(unsafe.Pointer(a3))
	v4 := (*listBoxState)(win.widget_data)
	v5 := int32(win.width) - 7
	if v4.HasSlider != 0 {
		v5 = int32(win.width) - 17
	}
	cur := int32(v4.Cursor)
	items := v4.rows()
	item := &items[cur]
	if a2 >= 17 || a2 < 0 {
		item.Color = uint32(win.draw_data.text_color)
	} else {
		pColor := uintptr(*memmap.PtrUint32(0x85B3FC, 132+4*uintptr(a2)))
		item.Color = *(*uint32)(unsafe.Pointer(pColor))
	}
	v6 := (*C.wchar2_t)(unsafe.Pointer(&item.Text[0]))
	if a1 != nil {
		C.nox_wcsncpy(v6, a1, 0xFF)
		item.Text[255] = 0
		if ln := C.nox_wcslen(v6); ln > 0 {
			last := &item.Text[ln-1]
			if *last == 10 {
				*last = 0
			}
		}
	} else {
		item.Text[0] = 32
		item.Text[1] = 0
	}
	font := win.draw_data.font
	if (uint32(win.flags) & 0x4000) == 0x4000 {
		item.Height = uint8(C.nox_xxx_guiFontHeightMB_43F320(font))
	} else {
		var h C.int
		C.nox_xxx_drawGetStringSize_43F840(font, v6, nil, &h, C.int(v5))
		item.Height = uint8(h)
	}
	v4.Cursor++
	v4.Used++
	return nox_xxx_wndListBox_4A3A70(C.int(uintptr(unsafe.Pointer(a3))))
}

//export nox_xxx_wndListboxInit_4A3C00
func nox_xxx_wndListboxInit_4A3C00(a1, a2 C.int) {
	if a1 == 0 {
		return
	}
	p1 := uintptr(uint32(a1))
	if int8((*gui.Window)(unsafe.Pointer(p1)).Flags) >= 0 {
		C.nox_xxx_wndSetDrawFn_46B340(a1, (*[0]byte)(C.nox_xxx_wndListboxDrawNoImage_4A3C50))
	} else {
		C.nox_xxx_wndSetDrawFn_46B340(a1, (*[0]byte)(C.nox_xxx_wndListboxDrawWithImage_4A3FC0))
	}
	if (*listBoxState)(unsafe.Pointer(uintptr(uint32(a2)))).Multi != 0 {
		C.nox_xxx_wndSetWindowProc_46B300(a1, (*[0]byte)(C.nox_xxx_wndListboxProcWithData10_4A2DE0))
	} else {
		C.nox_xxx_wndSetWindowProc_46B300(a1, (*[0]byte)(C.nox_xxx_wndListboxProcWithoutData10_4A28E0))
	}
}

func g311DrawListboxItems(a1 *C.uint32_t, a2 *C.nox_window_data, v2 *listBoxState, xLeft, yTop, v22 C.int) {
	if uint32(a2.text_color) == 0x80000000 {
		return
	}
	win := (*C.nox_window)(unsafe.Pointer(a1))
	scrTop := int32(v2.ScrollTop)
	visH := int32(v2.VisibleHeight)
	cnt := int32(v2.Used)
	items := v2.rows()
	font := a2.font
	v21 := int32(yTop) - scrTop
	var v30 [256]C.wchar2_t
	for v24, v9 := int32(0), uintptr(0); ; v24, v9 = v24+1, v9+1 {
		if (v9 > 0 && items[v9-1].Bottom > scrTop+visH) || v24 == cnt {
			break
		}
		v10 := &items[v9]
		if v10.Bottom < scrTop {
			v21 += int32(v10.Height) + 1
			continue
		}
		v12 := int32(v10.Height) + 1
		C.nox_xxx_drawSetTextColor_434390(C.int(v10.Color))
		selected := false
		if v2.Multi != 0 {
			sel := v2.selections()
			for _, val := range sel {
				if val < 0 {
					break
				}
				if val == v24 {
					selected = true
					break
				}
			}
		} else if v24 == v2.Selection {
			selected = true
		}
		if selected && uint32(a2.sel_color) != 0x80000000 {
			C.nox_client_drawSetColor_434460(C.int(uint32(a2.sel_color)))
			C.nox_client_drawRectFilledOpaque_49CE30(xLeft, C.int(v21), v22, C.int(v12))
		}
		C.nox_xxx_drawSetTextColor_434390(C.int(v10.Color))
		if (uint32(win.flags) & 0x4000) == 0x4000 {
			C.nox_wcscpy(&v30[0], (*C.wchar2_t)(unsafe.Pointer(&v10.Text[0])))
			ln := int(C.nox_wcslen(&v30[0]))
			v16 := int32(v22) - 7
			var w C.int
			for {
				v30[ln] = 0
				ln--
				C.nox_xxx_drawGetStringSize_43F840(font, &v30[0], &w, nil, 0)
				if int32(w) <= v16 || ln < 0 {
					break
				}
			}
			C.nox_xxx_drawStringWrap_43FAF0(font, &v30[0], xLeft+5, C.int(v21+2), C.int(v16), C.int(v12))
		} else {
			C.nox_xxx_drawStringWrap_43FAF0(font, (*C.wchar2_t)(unsafe.Pointer(&v10.Text[0])), xLeft+5, C.int(v21+2), v22-7, C.int(v12))
		}
		v21 += v12
	}
}

//export nox_xxx_wndListboxDrawNoImage_4A3C50
func nox_xxx_wndListboxDrawNoImage_4A3C50(a1 *C.uint32_t, a2 C.int) C.int {
	win := (*C.nox_window)(unsafe.Pointer(a1))
	v2 := (*listBoxState)(win.widget_data)
	p2 := (*C.nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))
	v20 := uint32(p2.en_color)
	v23 := uint32(p2.bg_color)
	var wxu, wyu C.uint
	C.nox_client_wndGetPosition_46AA60(win, &wxu, &wyu)
	xLeft, yTop := C.int(wxu), C.int(wyu)
	font := p2.font
	v3 := C.nox_xxx_guiFontHeightMB_43F320(font)
	v4 := win.height
	v22 := win.width
	if (uint32(win.flags) & 0x2000) == 0x2000 {
		C.nox_draw_enableTextSmoothing_43F670(1)
	}
	C.nox_xxx_wndDraw_49F7F0()
	if v2.HasSlider != 0 {
		v22 -= 10
	}
	if p2.text[0] != 0 {
		C.nox_xxx_drawSetTextColor_434390(C.int(uint32(p2.text_color)))
		C.nox_xxx_drawStringWrap_43FAF0(font, &p2.text[0], xLeft+1, yTop, v22, v3)
		v4 += -1 - v3
		yTop += v3 + 1
	}
	var v5, v6 uint32
	if (uint32(win.flags) & 8) != 0 {
		v5 = v23
		if (p2.field_0 & 2) != 0 {
			v6 = uint32(p2.hl_color)
		} else {
			v6 = v20
		}
	} else {
		v5 = uint32(p2.dis_color)
		v6 = v20
	}
	if v5 != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v5))
		C.nox_client_drawRectFilledOpaque_49CE30(xLeft, yTop, v22, v4)
	}
	if v6 != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v6))
		C.nox_client_drawBorderLines_49CC70(xLeft, yTop, v22, v4)
	}
	C.nox_client_copyRect_49F6F0(xLeft, yTop, v22, v4)
	g311DrawListboxItems(a1, p2, v2, xLeft, yTop, v22)
	C.sub_49F860()
	C.nox_draw_enableTextSmoothing_43F670(0)
	return 1
}

//export nox_xxx_wndListboxDrawWithImage_4A3FC0
func nox_xxx_wndListboxDrawWithImage_4A3FC0(a1 *C.uint32_t, a2 C.int) C.int {
	win := (*C.nox_window)(unsafe.Pointer(a1))
	v3 := (*listBoxState)(win.widget_data)
	p2 := (*C.nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))
	imgA := p2.bg_image
	v28 := uint32(p2.en_color)
	var wxu, wyu C.uint
	C.nox_client_wndGetPosition_46AA60(win, &wxu, &wyu)
	xLeft, yTop := C.int(wxu), C.int(wyu)
	v4 := win.height
	v22 := win.width
	if (uint32(win.flags) & 0x2000) == 0x2000 {
		C.nox_draw_enableTextSmoothing_43F670(1)
	}
	C.nox_xxx_wndDraw_49F7F0()
	if v3.HasSlider != 0 {
		v22 -= 10
	}
	v5 := imgA
	if (uint32(win.flags) & 8) == 0 {
		v5 = p2.dis_image
	}
	if v5 != nil {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v5), xLeft, yTop)
	}
	if p2.text[0] != 0 {
		font := p2.font
		C.nox_xxx_drawSetTextColor_434390(C.int(uint32(p2.text_color)))
		C.nox_xxx_drawStringWrap_43FAF0(font, &p2.text[0], xLeft+1, yTop, v22, 0)
		h := C.nox_xxx_guiFontHeightMB_43F320(font)
		yTop += h + 1
		v4 += -1 - C.nox_xxx_guiFontHeightMB_43F320(font)
	}
	if v28 != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v28))
		C.nox_client_drawBorderLines_49CC70(xLeft, yTop, v22, v4)
	}
	C.nox_client_copyRect_49F6F0(xLeft, yTop, v22, v4)
	g311DrawListboxItems(a1, p2, v3, xLeft, yTop, v22)
	C.sub_49F860()
	C.nox_draw_enableTextSmoothing_43F670(0)
	return 1
}

func g311_swprintf_ms(dst *C.wchar2_t, s *C.char, ms C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%S   %dms", s, ms)
}
