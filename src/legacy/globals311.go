package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "compat.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__animdraw.h"
#include "client__drawable__drawable.h"
#include "client__video__draw_common.h"
#include "common__system__team.h"
#include "client__gui__guicon.h"
#include "client__gui__guiquit.h"
#include "client__gui__window.h"
#include "client__shell__mainmenu.h"
#include "client__shell__noxworld.h"
#include "client__shell__optsback.h"
#include "client__shell__selchar.h"
#include "client__shell__selclass.h"
#include "client__shell__selcolor.h"
#include "client__draw__drawrays.h"
#include "client__draw__fx.h"
#include "client__draw__lvupdraw.h"
#include "common/fs/nox_fs.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "input.h"
#include "input_common.h"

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

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_4A2560
func sub_4A2560(a1 *C.uint32_t, a2 C.int) C.int {
	p1 := (*[2]uint32)(unsafe.Pointer(a1))
	p2 := uintptr(uint32(a2))
	v2 := float64(int32(*(*int16)(unsafe.Pointer(p2 + 44))) - int32(p1[0]))
	v3 := float64(int32(*(*int16)(unsafe.Pointer(p2 + 46))) - int32(p1[1]))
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
		cb := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 376))))
		w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(fn)), cb)
		freeFn()
		C.dword_5d4594_1307716 = C.uint32_t(uintptr(unsafe.Pointer(w)))
		a2s := (*[2]uint32)(unsafe.Pointer(a2))
		var v15 [2]C.uint32_t
		C.sub_4A2830(C.int(a2s[0]+216), C.int(a2s[1]+27), &v15[0])
		C.nox_window_setPos_46A9B0(w, C.int(v15[0]), C.int(v15[1]))
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1307716), a1)
		v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10064)
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10062)
		v13 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10063)
		v7 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10061)
		v8 := (*[10]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(v7), 32)))))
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
		v8[9] = uint32(uintptr(unsafe.Pointer(v5)))
		v8[7] = uint32(uintptr(unsafe.Pointer(v6)))
		v8[8] = uint32(uintptr(unsafe.Pointer(v13)))
		v5d := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(v5), 400)))
		*(*uint32)(unsafe.Pointer(v5d + 8)) = 16
		*(*uint32)(unsafe.Pointer(v5d + 12)) = 10
		var v16 [64]C.char
		var v17 [128]C.wchar2_t
		for v10 := int32(0); v10 < int32(C.dword_5d4594_1307720); v10++ {
			item := uintptr(*memmap.PtrUint32(0x5D4594, 1307316+4*uintptr(v10)))
			if *(*uint8)(unsafe.Pointer(item + 120)) != 0 {
				C.strncpy(&v16[0], (*C.char)(unsafe.Pointer(item+120)), 15)
				v16[15] = 0
			} else {
				C.nox_sprintAddrPort_43BC80((*C.char)(unsafe.Pointer(item+12)), C.uint16_t(*(*uint16)(unsafe.Pointer(item + 109))), &v16[0])
			}
			g311_swprintf_ms(&v17[0], &v16[0], C.int(*(*uint32)(unsafe.Pointer(item + 96))))
			C.g311_wnd_call94(C.int(uintptr(unsafe.Pointer(v7))), 16397, C.int(uintptr(unsafe.Pointer(&v17[0]))), -1)
		}
	}
	return C.int(C.dword_5d4594_1307716)
}

//export nox_xxx_wndListboxProcWithoutData10_4A28E0
func nox_xxx_wndListboxProcWithoutData10_4A28E0(a1 *C.uint32_t, a2 C.int, a3 C.uint, a4 C.int) C.int {
	v4 := unsafe.Pointer(a1)
	v4u := (*[64]uint32)(v4)
	v5 := uintptr(v4u[8])
	switch a2 {
	case 5, 17, 18:
		return 1
	case 6, 7:
		prevSel := *(*int32)(unsafe.Pointer(v5 + 48))
		v13 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(v4), &wx, &wy)
		if *(*uint16)(unsafe.Add(v4, 108)) != 0 {
			wy += C.uint(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(v4u[59]))) + 1)
		}
		v15 := int32(0)
		*(*int32)(unsafe.Pointer(v5 + 48)) = -2
		items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
		visH := int32(*(*int16)(unsafe.Pointer(v5 + 52)))
		scrTop := int32(*(*int16)(unsafe.Pointer(v5 + 54)))
		cnt := int32(*(*int16)(unsafe.Pointer(v5 + 44)))
		for v16 := uintptr(0); ; v16 += 524 {
			if (v16 > 0 && *(*int32)(unsafe.Pointer(items+v16-524)) > visH+scrTop) || v15 == cnt {
				*(*int32)(unsafe.Pointer(v5 + 48)) = -1
				break
			}
			if *(*int32)(unsafe.Pointer(items + v16)) <= v13+scrTop-int32(wy) {
				v15++
				continue
			}
			break
		}
		if v15 == prevSel && *(*uint32)(unsafe.Pointer(v5 + 20)) == 0 {
			*(*int32)(unsafe.Pointer(v5 + 48)) = -1
		}
		if *(*int32)(unsafe.Pointer(v5 + 48)) == -2 && v15 < cnt {
			*(*int32)(unsafe.Pointer(v5 + 48)) = v15
		}
		if *(*int32)(unsafe.Pointer(v5 + 48)) < 0 && *(*uint32)(unsafe.Pointer(v5 + 20)) != 0 {
			*(*int32)(unsafe.Pointer(v5 + 48)) = prevSel
		}
		C.g311_wnd_call94(C.int(v4u[13]), 16400, C.int(uintptr(v4)), C.int(*(*int32)(unsafe.Pointer(v5 + 48))))
		return 1
	case 8:
		if (v4u[11] & 0x100) != 0 {
			C.g311_wnd_call94(C.int(v4u[13]), 0x4000, C.int(uintptr(v4)), 0)
		}
		return 1
	case 10, 11:
		v18 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(v4), &wx, &wy)
		if *(*uint16)(unsafe.Add(v4, 108)) != 0 {
			wy += C.uint(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(v4u[59]))) + 1)
		}
		items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
		visH := int32(*(*int16)(unsafe.Pointer(v5 + 52)))
		scrTop := int32(*(*int16)(unsafe.Pointer(v5 + 54)))
		cnt := int32(*(*int16)(unsafe.Pointer(v5 + 44)))
		v20 := int32(0)
		for v21 := uintptr(0); (v21 <= 0 || *(*int32)(unsafe.Pointer(items+v21-524)) <= visH+scrTop) && v20 != cnt; v21 += 524 {
			if *(*int32)(unsafe.Pointer(items + v21)) > v18+scrTop-int32(wy) {
				C.g311_wnd_call94(C.int(v4u[13]), 16401, C.int(uintptr(v4)), C.int(v20))
				return 1
			}
			v20++
		}
		C.g311_wnd_call94(C.int(v4u[13]), 16401, C.int(uintptr(v4)), -1)
		return 1
	case 19:
		v8 := *(*int32)(unsafe.Pointer(v5 + 48))
		if v8 == -1 {
			*(*int32)(unsafe.Pointer(v5 + 48)) = 0
			nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
		} else if v8 > 0 {
			v11 := v8 - 1
			*(*int32)(unsafe.Pointer(v5 + 48)) = v11
			items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
			if *(*int32)(unsafe.Pointer(items + 524*uintptr(v11))) < int32(*(*int16)(unsafe.Pointer(v5 + 54))) {
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), -1, 1)
			}
		}
		C.g311_wnd_call94(C.int(v4u[13]), 16400, C.int(uintptr(v4)), C.int(*(*int32)(unsafe.Pointer(v5 + 48))))
		return 1
	case 20:
		v7 := *(*int32)(unsafe.Pointer(v5 + 48))
		if v7 == -1 {
			*(*int32)(unsafe.Pointer(v5 + 48)) = 0
			nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
		} else if v7 < int32(*(*int16)(unsafe.Pointer(v5 + 44)))-1 {
			v9 := v7 + 1
			v10 := int32(*(*int16)(unsafe.Pointer(v5 + 52))) + int32(*(*int16)(unsafe.Pointer(v5 + 54)))
			*(*int32)(unsafe.Pointer(v5 + 48)) = v9
			items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
			if *(*int32)(unsafe.Pointer(items + 524*uintptr(v9))) > v10 {
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 1, 1)
			}
		}
		C.g311_wnd_call94(C.int(v4u[13]), 16400, C.int(uintptr(v4)), C.int(*(*int32)(unsafe.Pointer(v5 + 48))))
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
				C.g311_wnd_call94(C.int(v4u[13]), 16400, C.int(uintptr(v4)), C.int(*(*int32)(unsafe.Pointer(v5 + 48))))
			}
			return 1
		case 0xC8:
			if a4 != 2 {
				return 1
			}
			v8 := *(*int32)(unsafe.Pointer(v5 + 48))
			if v8 == -1 {
				*(*int32)(unsafe.Pointer(v5 + 48)) = 0
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
			} else if v8 > 0 {
				v11 := v8 - 1
				*(*int32)(unsafe.Pointer(v5 + 48)) = v11
				items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
				if *(*int32)(unsafe.Pointer(items + 524*uintptr(v11))) < int32(*(*int16)(unsafe.Pointer(v5 + 54))) {
					nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), -1, 1)
				}
			}
			C.g311_wnd_call94(C.int(v4u[13]), 16400, C.int(uintptr(v4)), C.int(*(*int32)(unsafe.Pointer(v5 + 48))))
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
			v7 := *(*int32)(unsafe.Pointer(v5 + 48))
			if v7 == -1 {
				*(*int32)(unsafe.Pointer(v5 + 48)) = 0
				nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 0, 1)
			} else if v7 < int32(*(*int16)(unsafe.Pointer(v5 + 44)))-1 {
				v9 := v7 + 1
				v10 := int32(*(*int16)(unsafe.Pointer(v5 + 52))) + int32(*(*int16)(unsafe.Pointer(v5 + 54)))
				*(*int32)(unsafe.Pointer(v5 + 48)) = v9
				items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
				if *(*int32)(unsafe.Pointer(items + 524*uintptr(v9))) > v10 {
					nox_xxx_wndListBox_4A2D10(C.int(uintptr(v4)), 1, 1)
				}
			}
			C.g311_wnd_call94(C.int(v4u[13]), 16400, C.int(uintptr(v4)), C.int(*(*int32)(unsafe.Pointer(v5 + 48))))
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
	v3 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 32)))
	v4 := int32(a2) + int32(C.sub_4A4800(C.int(v3)))
	if v4 >= 0 {
		v5 := int32(*(*int16)(unsafe.Pointer(v3 + 44)))
		if v4 >= v5 {
			v4 = v5 - 1
		}
	} else {
		v4 = 0
	}
	if a3 != 0 {
		if v4 <= 0 {
			*(*uint16)(unsafe.Pointer(v3 + 54)) = 0
		} else {
			items := uintptr(*(*uint32)(unsafe.Pointer(v3 + 24)))
			*(*uint16)(unsafe.Pointer(v3 + 54)) = *(*uint16)(unsafe.Pointer(items + 524*uintptr(v4) - 524)) + 1
		}
	}
	slider := uintptr(*(*uint32)(unsafe.Pointer(v3 + 36)))
	if slider == 0 {
		return 0
	}
	sdata := uintptr(*(*uint32)(unsafe.Pointer(slider + 32)))
	v7 := *(*int32)(unsafe.Pointer(v3 + 40)) - int32(*(*int16)(unsafe.Pointer(v3 + 52))) + 3
	if v7 < 0 {
		v7 = 0
	}
	*(*int32)(unsafe.Pointer(sdata + 4)) = v7
	thumb := uintptr(*(*uint32)(unsafe.Pointer(slider + 400)))
	num := *(*int32)(unsafe.Pointer(slider + 12)) - *(*int32)(unsafe.Pointer(thumb + 12))
	*(*float32)(unsafe.Pointer(sdata + 8)) = float32(float64(num) / float64(v7))
	if a3 != 0 {
		return C.g311_wnd_call94(C.int(slider), 16394, C.int(v7-int32(*(*int16)(unsafe.Pointer(v3 + 54)))), 0)
	}
	return C.int(sdata)
}

//export nox_xxx_wndListboxProcWithData10_4A2DE0
func nox_xxx_wndListboxProcWithData10_4A2DE0(a1, a2 C.int, a3 C.uint, a4 C.int) C.int {
	p1 := uintptr(uint32(a1))
	v5 := uintptr(*(*uint32)(unsafe.Pointer(p1 + 32)))
	switch a2 {
	case 5, 17, 18:
		return 1
	case 6, 7:
		v7 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p1)), &wx, &wy)
		v9 := int32(wy)
		if *(*uint16)(unsafe.Pointer(p1 + 108)) != 0 {
			v9 += int32(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 236)))))) + 1
		}
		items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
		visH := int32(*(*int16)(unsafe.Pointer(v5 + 52)))
		scrTop := int32(*(*int16)(unsafe.Pointer(v5 + 54)))
		cnt := int32(*(*int16)(unsafe.Pointer(v5 + 44)))
		v10 := int32(0)
		for v11 := uintptr(0); ; v11 += 524 {
			if v11 > 0 && *(*int32)(unsafe.Pointer(items+v11-524)) > visH+scrTop {
				v10 = -1
				break
			}
			if v10 == cnt {
				v10 = -1
				break
			}
			if *(*int32)(unsafe.Pointer(items + v11)) <= v7+scrTop-v9 {
				v10++
				continue
			}
			break
		}
		v12 := uintptr(*(*uint32)(unsafe.Pointer(v5 + 48)))
		v13 := int32(0)
		for {
			v14 := *(*int32)(unsafe.Pointer(v12 + 4*uintptr(v13)))
			if v14 < 0 {
				break
			}
			if v14 == v10 {
				C.sub_4A3090((*C.short)(unsafe.Pointer(v5)), C.int(v13))
				C.g311_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p1 + 52))), 16400, a1, C.int(v10))
				return 1
			}
			v13++
		}
		*(*int32)(unsafe.Pointer(v12 + 4*uintptr(v13))) = v10
		*(*int32)(unsafe.Pointer(v12 + 4*uintptr(v13) + 4)) = -1
		C.g311_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p1 + 52))), 16400, a1, C.int(v10))
		return 1
	case 8:
		if (*(*uint32)(unsafe.Pointer(p1 + 44)) & 0x100) != 0 {
			C.g311_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p1 + 52))), 0x4000, a1, 0)
		}
		return 1
	case 10, 11:
		v16 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p1)), &wx, &wy)
		v18 := int32(wy)
		if *(*uint16)(unsafe.Pointer(p1 + 108)) != 0 {
			v18 += int32(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 236)))))) + 1
		}
		items := uintptr(*(*uint32)(unsafe.Pointer(v5 + 24)))
		visH := int32(*(*int16)(unsafe.Pointer(v5 + 52)))
		scrTop := int32(*(*int16)(unsafe.Pointer(v5 + 54)))
		cnt := int32(*(*int16)(unsafe.Pointer(v5 + 44)))
		v19 := int32(0)
		for v20 := uintptr(0); ; v20 += 524 {
			if v20 > 0 && *(*int32)(unsafe.Pointer(items+v20-524)) > visH+scrTop {
				C.g311_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p1 + 52))), 16401, a1, -1)
				return 1
			}
			if v19 == cnt {
				break
			}
			if *(*int32)(unsafe.Pointer(items + v20)) <= v16+scrTop-v18 {
				v19++
				continue
			}
			C.g311_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p1 + 52))), 16401, a1, C.int(v19))
			return 1
		}
		C.g311_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p1 + 52))), 16401, a1, -1)
		return 1
	case 19:
		if *(*uint32)(unsafe.Pointer(v5 + 28)) != 0 && *(*int16)(unsafe.Pointer(v5 + 54)) > 0 {
			nox_xxx_wndListBox_4A2D10(a1, -1, 1)
		}
		return 1
	case 20:
		if *(*uint32)(unsafe.Pointer(v5 + 32)) != 0 && int32(*(*int16)(unsafe.Pointer(v5 + 52)))+int32(*(*int16)(unsafe.Pointer(v5 + 54))) <= *(*int32)(unsafe.Pointer(v5 + 40)) {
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
	sd := uintptr(*(*uint32)(unsafe.Pointer(wp + 32)))
	winInt := C.int(wp)
	if ev > 16402 {
		cnt := int32(*(*uint16)(unsafe.Pointer(sd + 0)))
		multi := *(*uint32)(unsafe.Pointer(sd + 16)) != 0
		items := uintptr(*(*uint32)(unsafe.Pointer(sd + 24)))
		switch ev {
		case 0x4013:
			ind := int32(a3)
			if ind < 0 || ind >= cnt {
				if multi {
					C.memset(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))), 0xFF, C.size_t(4*cnt))
					return 0
				}
				*(*int32)(unsafe.Pointer(sd + 48)) = -1
				return 0
			}
			v37 := items + 524*uintptr(ind)
			if *(*uint16)(unsafe.Pointer(v37 + 4)) == 0 {
				return 0
			}
			if multi {
				sel := uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				*(*int32)(unsafe.Pointer(sel)) = ind
				*(*int32)(unsafe.Pointer(sel + 4)) = -1
				return 0
			}
			v38 := int32(*(*int16)(unsafe.Pointer(sd + 54)))
			*(*int32)(unsafe.Pointer(sd + 48)) = ind
			if *(*int32)(unsafe.Pointer(v37)) < v38 {
				C.g311_wnd_call94(winInt, 16412, C.int(ind), 0)
				return 0
			}
			v39 := int32(*(*int16)(unsafe.Pointer(sd + 52)))
			if *(*int32)(unsafe.Pointer(v37)) > v38+v39 {
				if ind <= 0 {
					*(*int16)(unsafe.Pointer(sd + 54)) = 0
				} else {
					*(*int16)(unsafe.Pointer(sd + 54)) = int16(*(*uint16)(unsafe.Pointer(v37))) - int16(v39)
				}
				nox_xxx_wndListBox_4A2D10(winInt, 0, 1)
			}
			return 0
		case 0x4014:
			return C.int(*(*int32)(unsafe.Pointer(sd + 48)))
		case 0x4015:
			ind := int32(a3)
			if ind < 0 || ind >= cnt {
				if multi {
					C.memset(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))), 0xFF, C.size_t(4*cnt))
				}
				return 0
			}
			if *(*uint16)(unsafe.Pointer(items+524*uintptr(ind)+4)) == 0 || !multi {
				return 0
			}
			sel := uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
			for v34 := int32(0); ; v34++ {
				v35 := *(*int32)(unsafe.Pointer(sel + 4*uintptr(v34)))
				if v35 < 0 {
					*(*int32)(unsafe.Pointer(sel + 4*uintptr(v34))) = ind
					*(*int32)(unsafe.Pointer(sel + 4*uintptr(v34) + 4)) = -1
					return 0
				}
				if v35 == ind {
					C.sub_4A3090((*C.short)(unsafe.Pointer(sd)), C.int(v34))
					return 0
				}
			}
		case 0x4016:
			ind := int32(a3)
			if ind < 0 || ind >= cnt {
				return 0
			}
			return C.int(items + 524*uintptr(ind) + 4)
		case 0x4017:
			ind := int32(a4)
			wstr := (*C.wchar2_t)(unsafe.Pointer(uintptr(a3)))
			if ind < 0 || ind >= cnt {
				return 0
			}
			dst := (*C.wchar2_t)(unsafe.Pointer(items + 524*uintptr(ind) + 4))
			C.nox_wcsncpy(dst, wstr, 255)
			*(*uint16)(unsafe.Add(unsafe.Pointer(dst), 2*uintptr(C.nox_wcslen(wstr)))) = 0
			return 0
		case 0x4018:
			*(*uint32)(unsafe.Pointer(sd + 28)) = uint32(a3)
			return 0
		case 0x4019:
			*(*uint32)(unsafe.Pointer(sd + 32)) = uint32(a3)
			return 0
		case 0x401A:
			*(*uint32)(unsafe.Pointer(sd + 36)) = uint32(a3)
			return 0
		case 0x401B:
			ind := int32(a3)
			v40 := int32(*(*int16)(unsafe.Pointer(sd + 44)))
			if v40 < ind {
				return 0
			}
			C.memmove(unsafe.Pointer(items), unsafe.Pointer(items+524*uintptr(ind)), C.size_t(524*(v40-ind)))
			*(*int16)(unsafe.Pointer(sd + 44)) -= int16(ind)
			*(*int16)(unsafe.Pointer(sd + 46)) = *(*int16)(unsafe.Pointer(sd + 44))
			if multi {
				sel := uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				for v42 := int32(0); *(*int32)(unsafe.Pointer(sel + 4*uintptr(v42))) >= 0; v42++ {
					v43 := *(*int32)(unsafe.Pointer(sel + 4*uintptr(v42)))
					if ind < v43 {
						C.sub_4A3090((*C.short)(unsafe.Pointer(sd)), C.int(v42))
						v42--
					} else {
						*(*int32)(unsafe.Pointer(sel + 4*uintptr(v42))) = v43 - ind
					}
					sel = uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				}
			} else {
				v44 := *(*int32)(unsafe.Pointer(sd + 48))
				if v44 > 0 {
					*(*int32)(unsafe.Pointer(sd + 48)) = v44 - ind
				}
			}
			if *(*int16)(unsafe.Pointer(sd + 54)) > 0 {
				nox_xxx_wndListBox_4A2D10(winInt, C.int(-ind), 1)
			}
			nox_xxx_wndListBox_4A3A70(winInt)
			return 1
		case 0x401C:
			ind := int32(a3)
			if ind-1 >= 0 && ind-1 < cnt {
				*(*int16)(unsafe.Pointer(sd + 54)) = int16(*(*uint32)(unsafe.Pointer(items+524*uintptr(ind-1)))) + 1
			} else {
				*(*int16)(unsafe.Pointer(sd + 54)) = 0
			}
			v45 := int32(*(*int16)(unsafe.Pointer(sd + 52)))
			v46 := *(*int32)(unsafe.Pointer(sd + 40))
			if int32(*(*int16)(unsafe.Pointer(sd + 54)))+v45 >= v46 {
				*(*int16)(unsafe.Pointer(sd + 54)) = int16(v46 - v45)
			}
			nox_xxx_wndListBox_4A2D10(winInt, 0, 1)
			return 0
		default:
			return 0
		}
	}
	if ev == 16402 {
		if int32(a3) >= 0 {
			v32 := *(*int16)(unsafe.Pointer(sd + 44))
			if int32(a3) <= int32(v32) {
				*(*int16)(unsafe.Pointer(sd + 46)) = int16(a3)
			} else {
				*(*int16)(unsafe.Pointer(sd + 46)) = v32
			}
		} else {
			*(*int16)(unsafe.Pointer(sd + 46)) = 0
		}
		return 0
	}
	if ev > 0x4007 {
		cnt := int32(*(*uint16)(unsafe.Pointer(sd + 0)))
		multi := *(*uint32)(unsafe.Pointer(sd + 16)) != 0
		items := uintptr(*(*uint32)(unsafe.Pointer(sd + 24)))
		switch ev {
		case 0x4009:
			v29 := int32(*(*int16)(unsafe.Pointer(sd + 52)))
			slider := uintptr(*(*uint32)(unsafe.Pointer(sd + 36)))
			sliderMax := int32(*(*uint16)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(slider + 32))) + 4)))
			v30 := sliderMax - int32(a4)
			v31 := *(*int32)(unsafe.Pointer(sd + 40)) - v29 + 1
			if v30 > v31 {
				v30 = v31
			}
			if v30 < 0 {
				v30 = 0
			}
			*(*int16)(unsafe.Pointer(sd + 54)) = int16(v30)
			nox_xxx_wndListBox_4A2D10(winInt, 0, 0)
			return 0
		case 16397:
			v18 := int32(*(*int16)(unsafe.Pointer(sd + 46)))
			v19 := int32(*(*int16)(unsafe.Pointer(sd + 44)))
			if v18 != v19 {
				if v19 < cnt {
					for v20 := v19 - 1; v20 >= int32(*(*int16)(unsafe.Pointer(sd + 46))); v20-- {
						src := items + 524*uintptr(v20)
						C.memcpy(unsafe.Pointer(src+524), unsafe.Pointer(src), 524)
					}
					nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
				} else {
					if *(*uint32)(unsafe.Pointer(sd + 8)) == 0 {
						return 0
					}
					C.g311_wnd_call94(winInt, 16411, 1, 0)
					for v23 := int32(*(*int16)(unsafe.Pointer(sd + 44))) - 1; v23 >= int32(*(*int16)(unsafe.Pointer(sd + 46))); v23-- {
						src := items + 524*uintptr(v23)
						C.memcpy(unsafe.Pointer(src+524), unsafe.Pointer(src), 524)
					}
					nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
				}
			} else if v18 >= cnt {
				if *(*uint32)(unsafe.Pointer(sd + 8)) == 0 {
					return 0
				}
				C.g311_wnd_call94(winInt, 16411, 1, 0)
				nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
			} else {
				nox_xxx_wndListBoxAddLine_4A3AC0((*C.wchar2_t)(unsafe.Pointer(uintptr(a3))), a4, (*C.uint32_t)(unsafe.Pointer(win)))
			}
			if *(*uint32)(unsafe.Pointer(sd + 4)) != 0 {
				for *(*int32)(unsafe.Pointer(items+524*uintptr(int32(*(*int16)(unsafe.Pointer(sd + 46)))-1))) >= int32(*(*int16)(unsafe.Pointer(sd + 54)))+int32(*(*int16)(unsafe.Pointer(sd + 52))) {
					nox_xxx_wndListBox_4A2D10(winInt, 1, 1)
				}
			}
			if multi {
				sel := uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				for v27 := int32(0); *(*int32)(unsafe.Pointer(sel + 4*uintptr(v27))) >= 0; v27++ {
					v28 := *(*int32)(unsafe.Pointer(sel + 4*uintptr(v27)))
					if int32(*(*int16)(unsafe.Pointer(sd + 46))) < v28 {
						*(*int32)(unsafe.Pointer(sel + 4*uintptr(v27))) = v28 + 1
					}
					sel = uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				}
			} else if int32(*(*int16)(unsafe.Pointer(sd + 46))) < *(*int32)(unsafe.Pointer(sd + 48)) {
				*(*int32)(unsafe.Pointer(sd + 48))++
			}
			return 1
		case 0x400E:
			ind := int32(a3)
			v12 := int32(*(*int16)(unsafe.Pointer(sd + 44)))
			if ind < 0 || ind >= v12 {
				return 0
			}
			for i := ind; i < v12-1; i++ {
				C.memcpy(unsafe.Pointer(items+524*uintptr(i)), unsafe.Pointer(items+524*uintptr(i+1)), 524)
			}
			*(*int16)(unsafe.Pointer(sd + 44))--
			v13 := int32(*(*int16)(unsafe.Pointer(sd + 44)))
			C.memset(unsafe.Pointer(items+524*uintptr(v13)), 0, 524)
			*(*int16)(unsafe.Pointer(sd + 46)) = int16(v13)
			*(*uint16)(unsafe.Pointer(items + 524*uintptr(v13) + 4)) = 0
			if multi {
				sel := uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				for v15 := int32(0); *(*int32)(unsafe.Pointer(sel + 4*uintptr(v15))) >= 0; v15++ {
					v16 := *(*int32)(unsafe.Pointer(sel + 4*uintptr(v15)))
					if ind >= v16 {
						if ind == v16 {
							C.sub_4A3090((*C.short)(unsafe.Pointer(sd)), C.int(v15))
							v15--
						}
					} else {
						*(*int32)(unsafe.Pointer(sel + 4*uintptr(v15))) = v16 - 1
					}
					sel = uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))
				}
			} else {
				v17 := *(*int32)(unsafe.Pointer(sd + 48))
				if ind < v17 {
					*(*int32)(unsafe.Pointer(sd + 48)) = v17 - 1
				} else if ind == v17 {
					*(*int32)(unsafe.Pointer(sd + 48)) = -1
				}
			}
			nox_xxx_wndListBox_4A3A70(winInt)
			return 0
		case 0x400F:
			C.memset(unsafe.Pointer(items), 0, C.size_t(524*cnt))
			if a3 != 1 {
				*(*int16)(unsafe.Pointer(sd + 54)) = 0
			}
			if multi {
				C.memset(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))), 0xFF, C.size_t(4*cnt))
			} else {
				*(*int32)(unsafe.Pointer(sd + 48)) = -1
			}
			*(*int16)(unsafe.Pointer(sd + 46)) = 0
			*(*int16)(unsafe.Pointer(sd + 44)) = 0
			*(*int32)(unsafe.Pointer(sd + 40)) = 0
			nox_xxx_wndListBox_4A2D10(winInt, 0, 1)
			return 0
		default:
			return 0
		}
	}
	if ev == 16391 || ev == 0x4000 {
		if uint32(a3) == *(*uint32)(unsafe.Pointer(sd + 28)) {
			if *(*int16)(unsafe.Pointer(sd + 54)) > 0 {
				nox_xxx_wndListBox_4A2D10(winInt, -1, 1)
			}
		} else if uint32(a3) == *(*uint32)(unsafe.Pointer(sd + 32)) && int32(*(*int16)(unsafe.Pointer(sd + 52)))+int32(*(*int16)(unsafe.Pointer(sd + 54))) <= *(*int32)(unsafe.Pointer(sd + 40)) {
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
		if v9 := uintptr(*(*uint32)(unsafe.Pointer(sd + 28))); v9 != 0 {
			C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(v9)), C.int(int32(a3)-*(*int32)(unsafe.Pointer(v9+8))), 0)
		}
		if v10 := uintptr(*(*uint32)(unsafe.Pointer(sd + 32))); v10 != 0 {
			C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(v10)), C.int(int32(a3)-*(*int32)(unsafe.Pointer(v10+8))), C.int(int32(a4)-*(*int32)(unsafe.Pointer(v10+12))))
		}
		if v11 := uintptr(*(*uint32)(unsafe.Pointer(sd + 36))); v11 != 0 {
			v7h := *(*int32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(sd + 28))) + 12))
			C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(v11)), C.int(int32(a3)-*(*int32)(unsafe.Pointer(v11+8))), C.int(v7h))
			th := *(*int32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v11 + 400))) + 12))
			C.sub_46AB20((*C.uint)(unsafe.Pointer(v11)), C.int(*(*int32)(unsafe.Pointer(v11+8))), C.int(int32(a4)-2*th))
		}
		*(*int16)(unsafe.Pointer(sd + 52)) = int16(a4)
		if win.draw_data.text[0] != 0 {
			*(*int16)(unsafe.Pointer(sd + 52)) -= int16(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(win.draw_data.font)))
		}
		return 0
	}
	if ev == 2 {
		if sd != 0 {
			C.free(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(sd + 24)))))
			if *(*uint32)(unsafe.Pointer(sd + 16)) != 0 {
				C.free(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(sd + 48)))))
			}
			C.free(unsafe.Pointer(sd))
		}
		*(*uint32)(unsafe.Pointer(wp + 32)) = 0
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
	v3 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 32)))
	cnt := int32(*(*int16)(unsafe.Pointer(v3 + 44)))
	items := uintptr(*(*uint32)(unsafe.Pointer(v3 + 24)))
	v2 := int32(0)
	for v1 := int32(0); v1 < cnt; v1++ {
		v5 := items + 524*uintptr(v1)
		v2 += int32(*(*uint8)(unsafe.Pointer(v5 + 520))) + 1
		*(*int32)(unsafe.Pointer(v5)) = v2
	}
	*(*int32)(unsafe.Pointer(v3 + 40)) = v2
	return nox_xxx_wndListBox_4A2D10(a1, 0, 1)
}

//export nox_xxx_wndListBoxAddLine_4A3AC0
func nox_xxx_wndListBoxAddLine_4A3AC0(a1 *C.wchar2_t, a2 C.int, a3 *C.uint32_t) C.int {
	v3 := (*[64]uint32)(unsafe.Pointer(a3))
	v4 := uintptr(v3[8])
	v5 := int32(v3[2]) - 7
	if *(*uint32)(unsafe.Pointer(v4 + 12)) != 0 {
		v5 = int32(v3[2]) - 17
	}
	cur := int32(*(*int16)(unsafe.Pointer(v4 + 46)))
	items := uintptr(*(*uint32)(unsafe.Pointer(v4 + 24)))
	item := items + 524*uintptr(cur)
	if a2 >= 17 || a2 < 0 {
		*(*uint32)(unsafe.Pointer(item + 516)) = v3[26]
	} else {
		pColor := uintptr(*memmap.PtrUint32(0x85B3FC, 132+4*uintptr(a2)))
		*(*uint32)(unsafe.Pointer(item + 516)) = *(*uint32)(unsafe.Pointer(pColor))
	}
	v6 := (*C.wchar2_t)(unsafe.Pointer(item + 4))
	if a1 != nil {
		C.nox_wcsncpy(v6, a1, 0xFF)
		*(*uint16)(unsafe.Pointer(item + 4 + 255*2)) = 0
		if ln := C.nox_wcslen(v6); ln > 0 {
			last := (*uint16)(unsafe.Pointer(item + 4 + uintptr(ln-1)*2))
			if *last == 10 {
				*last = 0
			}
		}
	} else {
		*(*uint16)(unsafe.Pointer(item + 4)) = 32
		*(*uint16)(unsafe.Pointer(item + 6)) = 0
	}
	font := unsafe.Pointer(uintptr(v3[59]))
	if (v3[1] & 0x4000) == 0x4000 {
		*(*uint8)(unsafe.Pointer(item + 520)) = uint8(C.nox_xxx_guiFontHeightMB_43F320(font))
	} else {
		var h C.int
		C.nox_xxx_drawGetStringSize_43F840(font, v6, nil, &h, C.int(v5))
		*(*uint8)(unsafe.Pointer(item + 520)) = uint8(h)
	}
	*(*uint16)(unsafe.Pointer(v4 + 46))++
	*(*uint16)(unsafe.Pointer(v4 + 44))++
	return nox_xxx_wndListBox_4A3A70(C.int(uintptr(unsafe.Pointer(a3))))
}

//export nox_xxx_wndListboxInit_4A3C00
func nox_xxx_wndListboxInit_4A3C00(a1, a2 C.int) {
	if a1 == 0 {
		return
	}
	p1 := uintptr(uint32(a1))
	if int8(*(*uint8)(unsafe.Pointer(p1 + 4))) >= 0 {
		C.nox_xxx_wndSetDrawFn_46B340(a1, (*[0]byte)(C.nox_xxx_wndListboxDrawNoImage_4A3C50))
	} else {
		C.nox_xxx_wndSetDrawFn_46B340(a1, (*[0]byte)(C.nox_xxx_wndListboxDrawWithImage_4A3FC0))
	}
	if *(*uint32)(unsafe.Pointer(uintptr(uint32(a2)) + 16)) != 0 {
		C.nox_xxx_wndSetWindowProc_46B300(a1, (*[0]byte)(C.nox_xxx_wndListboxProcWithData10_4A2DE0))
	} else {
		C.nox_xxx_wndSetWindowProc_46B300(a1, (*[0]byte)(C.nox_xxx_wndListboxProcWithoutData10_4A28E0))
	}
}

func g311DrawListboxItems(a1 *C.uint32_t, a2 uintptr, v2 uintptr, xLeft, yTop, v22 C.int) {
	if *(*uint32)(unsafe.Pointer(a2 + 68)) == 0x80000000 {
		return
	}
	a1u := (*[8]uint32)(unsafe.Pointer(a1))
	scrTop := int32(*(*int16)(unsafe.Pointer(v2 + 54)))
	visH := int32(*(*int16)(unsafe.Pointer(v2 + 52)))
	cnt := int32(*(*int16)(unsafe.Pointer(v2 + 44)))
	items := uintptr(*(*uint32)(unsafe.Pointer(v2 + 24)))
	font := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(a2 + 200))))
	v21 := int32(yTop) - scrTop
	var v30 [256]C.wchar2_t
	for v24, v9 := int32(0), uintptr(0); ; v24, v9 = v24+1, v9+524 {
		if (v9 > 0 && *(*int32)(unsafe.Pointer(items+v9-524)) > scrTop+visH) || v24 == cnt {
			break
		}
		v10 := items + v9
		if *(*int32)(unsafe.Pointer(v10)) < scrTop {
			v21 += int32(*(*uint8)(unsafe.Pointer(v10 + 520))) + 1
			continue
		}
		v12 := int32(*(*uint8)(unsafe.Pointer(v10 + 520))) + 1
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(v10 + 516))))
		selected := false
		if *(*uint32)(unsafe.Pointer(v2 + 16)) != 0 {
			sel := uintptr(*(*uint32)(unsafe.Pointer(v2 + 48)))
			for idx := uintptr(0); ; idx += 4 {
				val := *(*int32)(unsafe.Pointer(sel + idx))
				if val < 0 {
					break
				}
				if val == v24 {
					selected = true
					break
				}
			}
		} else if v24 == *(*int32)(unsafe.Pointer(v2 + 48)) {
			selected = true
		}
		if selected && *(*uint32)(unsafe.Pointer(a2 + 52)) != 0x80000000 {
			C.nox_client_drawSetColor_434460(C.int(*(*uint32)(unsafe.Pointer(a2 + 52))))
			C.nox_client_drawRectFilledOpaque_49CE30(xLeft, C.int(v21), v22, C.int(v12))
		}
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(v10 + 516))))
		if (a1u[1] & 0x4000) == 0x4000 {
			C.nox_wcscpy(&v30[0], (*C.wchar2_t)(unsafe.Pointer(v10+4)))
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
			C.nox_xxx_drawStringWrap_43FAF0(font, (*C.wchar2_t)(unsafe.Pointer(v10+4)), xLeft+5, C.int(v21+2), v22-7, C.int(v12))
		}
		v21 += v12
	}
}

//export nox_xxx_wndListboxDrawNoImage_4A3C50
func nox_xxx_wndListboxDrawNoImage_4A3C50(a1 *C.uint32_t, a2 C.int) C.int {
	a1u := (*[16]uint32)(unsafe.Pointer(a1))
	v2 := uintptr(a1u[8])
	p2 := uintptr(uint32(a2))
	v20 := *(*uint32)(unsafe.Pointer(p2 + 28))
	v23 := *(*uint32)(unsafe.Pointer(p2 + 20))
	var wxu, wyu C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &wxu, &wyu)
	xLeft, yTop := C.int(wxu), C.int(wyu)
	font := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p2 + 200))))
	v3 := C.nox_xxx_guiFontHeightMB_43F320(font)
	v4 := C.int(a1u[3])
	v22 := C.int(a1u[2])
	if (a1u[1] & 0x2000) == 0x2000 {
		C.nox_draw_enableTextSmoothing_43F670(1)
	}
	C.nox_xxx_wndDraw_49F7F0()
	if *(*uint32)(unsafe.Pointer(v2 + 12)) != 0 {
		v22 -= 10
	}
	if *(*uint16)(unsafe.Pointer(p2 + 72)) != 0 {
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
		C.nox_xxx_drawStringWrap_43FAF0(font, (*C.wchar2_t)(unsafe.Pointer(p2+72)), xLeft+1, yTop, v22, v3)
		v4 += -1 - v3
		yTop += v3 + 1
	}
	var v5, v6 uint32
	if (a1u[1] & 8) != 0 {
		v5 = v23
		if (*(*uint8)(unsafe.Pointer(p2)) & 2) != 0 {
			v6 = *(*uint32)(unsafe.Pointer(p2 + 36))
		} else {
			v6 = v20
		}
	} else {
		v5 = *(*uint32)(unsafe.Pointer(p2 + 44))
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
	a1u := (*[16]uint32)(unsafe.Pointer(a1))
	v3 := uintptr(a1u[8])
	p2 := uintptr(uint32(a2))
	imgA := *(*uint32)(unsafe.Pointer(p2 + 24))
	v28 := *(*uint32)(unsafe.Pointer(p2 + 28))
	var wxu, wyu C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &wxu, &wyu)
	xLeft, yTop := C.int(wxu), C.int(wyu)
	v4 := C.int(a1u[3])
	v22 := C.int(a1u[2])
	if (a1u[1] & 0x2000) == 0x2000 {
		C.nox_draw_enableTextSmoothing_43F670(1)
	}
	C.nox_xxx_wndDraw_49F7F0()
	if *(*uint32)(unsafe.Pointer(v3 + 12)) != 0 {
		v22 -= 10
	}
	v5 := imgA
	if (a1u[1] & 8) == 0 {
		v5 = *(*uint32)(unsafe.Pointer(p2 + 48))
	}
	if v5 != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(v5))), xLeft, yTop)
	}
	if *(*uint16)(unsafe.Pointer(p2 + 72)) != 0 {
		font := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p2 + 200))))
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
		C.nox_xxx_drawStringWrap_43FAF0(font, (*C.wchar2_t)(unsafe.Pointer(p2+72)), xLeft+1, yTop, v22, 0)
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
