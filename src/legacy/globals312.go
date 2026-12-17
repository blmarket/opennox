package legacy

/*
#include <wctype.h>
#include <math.h>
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
#include "GAME4.h"
#include "common__crypt.h"

extern uint32_t dword_5d4594_1307724;
extern uint32_t dword_5d4594_1307736;
extern nox_gui_animation* nox_wnd_xxx_1307732;
extern uint32_t dword_5d4594_1308084;
extern uint32_t dword_5d4594_1308096;
extern uint32_t dword_5d4594_1308100;
extern uint32_t dword_5d4594_1308104;
extern uint32_t dword_5d4594_1308108;
extern uint32_t dword_5d4594_1308112;
extern uint32_t dword_5d4594_1308116;
extern uint32_t dword_5d4594_1308120;
extern uint32_t dword_5d4594_1308124;
extern uint32_t dword_5d4594_1308128;
extern uint32_t dword_5d4594_1308132;
extern uint32_t dword_5d4594_1308136;
extern uint32_t dword_5d4594_1308140;
extern uint32_t dword_5d4594_1308144;
extern uint32_t dword_5d4594_1308148;
extern uint32_t dword_5d4594_1308152;
extern uint32_t dword_587000_171388;
extern uint32_t dword_5d4594_1307784;
extern uint32_t dword_5d4594_1307792;
extern nox_gui_animation* nox_wnd_xxx_1308092;
extern void* dword_5d4594_1309720;
extern uint32_t dword_5d4594_1309728;
extern uint32_t dword_5d4594_1309732;
extern uint32_t dword_5d4594_1309736;
extern nox_gui_animation* nox_wnd_xxx_1309740;
extern void* dword_587000_127004;
extern void* dword_587000_122852;
extern void* dword_587000_93164;
extern uint32_t nox_xxx_normalWndBits_587000_172880;
extern uint32_t dword_5d4594_1309756;
extern uint32_t dword_5d4594_1309748;
extern unsigned int dword_5d4594_2650652;
extern int nox_win_width;
extern int nox_win_height;

extern void sub_4A5E90_A();
extern void nox_video_setMenuOptions(nox_window* root);
extern int nox_gui_menu_proc_ext(int id);
extern void sub_4AA650();
extern int nox_video_getFullScreen();
extern void nox_video_setFullScreen(int v);
extern void nox_video_setGammaSlider(int v);
extern void nox_input_setSensitivity(float v);
extern void nox_shape_box_calc(nox_shape* s);
extern int sub_4A24C0(int a1);
extern void sub_43B750();
extern void sub_4A19F0(char* a1);
extern wchar2_t* sub_4A68C0();
extern int sub_4A75C0();
extern int sub_4A4A20(int a1, int a2, int* a3, int a4);
extern int sub_4A18E0(void* a1, int a2, int a3, int a4);

static void* g312_fn_4A4A20() { return (void*)&sub_4A4A20; }
static void* g312_fn_4A18E0() { return (void*)&sub_4A18E0; }
static void* g312_fn_4A4970() { return (void*)&sub_4A4970; }
static void* g312_fn_4A49A0() { return (void*)&sub_4A49A0; }
static void* g312_fn_4A49D0() { return (void*)&sub_4A49D0; }
static void* g312_fn_4AABE0() { return (void*)&sub_4AABE0; }
static void* g312_fn_4AA9C0() { return (void*)&sub_4AA9C0; }
static void* g312_fn_4AAA10() { return (void*)&sub_4AAA10; }
static void* g312_fn_4AB0C0() { return (void*)&sub_4AB0C0; }
static void* g312_fn_4CB880() { return (void*)&sub_4CB880; }
static void* g312_fn_4AB420() { return (void*)&sub_4AB420; }
static void* g312_fn_4AB390() { return (void*)&sub_4AB390; }
static void* g312_fn_4AB340() { return (void*)&sub_4AB340; }

static int g312_wnd_call94(int w, int a2, int a3, int a4) {
	return nox_window_call_field_94(w, a2, a3, a4);
}
static int g312_iswspace(wchar2_t c) {
	return iswspace(c) ? 1 : 0;
}
static void g312_call_fn372(uint32_t win, int a2, int a3, int a4) {
	void (*fn)(uint32_t, int, int, int) = *(void (**)(uint32_t, int, int, int))(win + 372);
	if (fn) {
		fn(win, a2, a3, a4);
	}
}
static int g312_fread(void* p, uint32_t n) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)p, n);
}
static int g312_is_readonly() {
	return nox_crypt_IsReadOnly() ? 1 : 0;
}
static float g312_powf10(int a4) {
	return powf(10.0f, a4 / 50.0f - 1.0f);
}
*/
import "C"
import (
	"fmt"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/opennox/opennox/v1/server"
)

//export nox_game_showSelClass_4A4840
func nox_game_showSelClass_4A4840() C.int {
	s1, free1 := alloc.CString("*:*")
	C.sub_5007E0((*C.char)(unsafe.Pointer(s1)))
	free1()
	C.sub_4A1BE0(1)
	C.dword_5d4594_1307724 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_getHostInfoPtr_431770())))
	C.nox_game_addStateCode_43BDD0(600)
	s2, free2 := alloc.CString("SelClass.wnd")
	w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s2)), C.g312_fn_4A4A20())
	free2()
	C.dword_5d4594_1307736 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	if w == nil {
		return 0
	}
	C.nox_xxx_wndSetWindowProc_46B300(C.int(C.dword_5d4594_1307736), (*[0]byte)(C.g312_fn_4A18E0()))
	anim := C.nox_gui_makeAnimation_43C5B0(w, 0, 0, 0, -460, 0, 20, 0, -40)
	C.nox_wnd_xxx_1307732 = anim
	if anim == nil {
		return 0
	}
	anim.field_0 = 600
	anim.field_12 = (*[0]byte)(C.g312_fn_4A4970())
	anim.fnc_done_out = (*[0]byte)(C.g312_fn_4A49A0())
	v1 := C.nox_xxx_wndGetChildByID_46B0C0(w, 601)
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v1))), (*[0]byte)(C.g312_fn_4A49D0()))
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(w, 603)
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v2))), (*[0]byte)(C.g312_fn_4A49D0()))
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, 602)
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v3))), (*[0]byte)(C.g312_fn_4A49D0()))
	*memmap.PtrUint32(0x5D4594, 1307728) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 610))))
	C.nox_xxx_wndRetNULL_46A8A0()
	*memmap.PtrUint32(0x5D4594, 1307740) = 0
	s3, free3 := alloc.CString("OptsBack.wnd:Back")
	C.sub_4A19F0((*C.char)(unsafe.Pointer(s3)))
	free3()
	C.sub_4602F0()
	return 1
}

//export sub_4A4970
func sub_4A4970() C.int {
	C.nox_wnd_xxx_1307732.state = C.NOX_GUI_ANIM_OUT
	C.sub_43BE40(2)
	C.nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

// Color selectors store a packed value in the widget data slot.
func setSelectorValue(win *C.nox_window, value uint32) {
	*(*uint32)(unsafe.Pointer(&win.widget_data)) = value
}

//export sub_4A5E90
func sub_4A5E90() C.int {
	C.sub_4A5E90_A()
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308084)))
	v1 := C.nox_xxx_wndGetChildByID_46B0C0(root, 720)
	C.dword_5d4594_1308096 = C.uint32_t(uintptr(unsafe.Pointer(v1)))
	setSelectorValue(v1, 131074)
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(root, 721)
	C.dword_5d4594_1308100 = C.uint32_t(uintptr(unsafe.Pointer(v2)))
	setSelectorValue(v2, 589825)
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(root, 722)
	C.dword_5d4594_1308104 = C.uint32_t(uintptr(unsafe.Pointer(v3)))
	setSelectorValue(v3, 589825)
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(root, 723)
	C.dword_5d4594_1308108 = C.uint32_t(uintptr(unsafe.Pointer(v4)))
	setSelectorValue(v4, 589825)
	v5 := C.nox_xxx_wndGetChildByID_46B0C0(root, 724)
	C.dword_5d4594_1308112 = C.uint32_t(uintptr(unsafe.Pointer(v5)))
	setSelectorValue(v5, 589825)
	v6 := C.nox_xxx_wndGetChildByID_46B0C0(root, 725)
	C.dword_5d4594_1308116 = C.uint32_t(uintptr(unsafe.Pointer(v6)))
	setSelectorValue(v6, uint32(*memmap.PtrUint16(0x587000, 171372))<<16)
	v7 := C.nox_xxx_wndGetChildByID_46B0C0(root, 726)
	C.dword_5d4594_1308120 = C.uint32_t(uintptr(unsafe.Pointer(v7)))
	setSelectorValue(v7, uint32(*memmap.PtrUint16(0x587000, 171374))<<16)
	v8 := C.nox_xxx_wndGetChildByID_46B0C0(root, 727)
	C.dword_5d4594_1308124 = C.uint32_t(uintptr(unsafe.Pointer(v8)))
	setSelectorValue(v8, uint32(*memmap.PtrUint16(0x587000, 171376))<<16)
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(root, 728)
	C.dword_5d4594_1308128 = C.uint32_t(uintptr(unsafe.Pointer(v9)))
	setSelectorValue(v9, uint32(*memmap.PtrUint16(0x587000, 171378))<<16)
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(root, 729)
	C.dword_5d4594_1308132 = C.uint32_t(uintptr(unsafe.Pointer(v10)))
	setSelectorValue(v10, uint32(*memmap.PtrUint16(0x587000, 171380))<<16)
	C.dword_5d4594_1308136 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 711))))
	C.dword_5d4594_1308140 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 712))))
	C.dword_5d4594_1308144 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 713))))
	C.dword_5d4594_1308148 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 714))))
	C.dword_5d4594_1308152 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 751))))
	result := C.int(C.dword_587000_171388)
	if result == 0 {
		colors := &(*server.PlayerInfo)(unsafe.Pointer(uintptr(C.dword_5d4594_1307784))).Colors
		C.g312_wnd_call94(C.int(C.dword_5d4594_1308152), 16414, C.int(C.dword_5d4594_1307784), 0)
		C.sub_4A61E0((*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1308096))), 2, (*C.uint8_t)(unsafe.Pointer(&colors.Skin)))
		C.sub_4A61E0((*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1308100))), 1, (*C.uint8_t)(unsafe.Pointer(&colors.Hair)))
		C.sub_4A61E0((*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1308104))), 1, (*C.uint8_t)(unsafe.Pointer(&colors.Mustache)))
		C.sub_4A61E0((*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1308108))), 1, (*C.uint8_t)(unsafe.Pointer(&colors.Goatee)))
		C.sub_4A61E0((*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1308112))), 1, (*C.uint8_t)(unsafe.Pointer(&colors.Beard)))
		setSelectorValue((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308116))), uint32(colors.Pants)<<16)
		setSelectorValue((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308120))), uint32(colors.Shirt1)<<16)
		setSelectorValue((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308124))), uint32(colors.Shirt2)<<16)
		setSelectorValue((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308128))), uint32(colors.Shoes1)<<16)
		res := uint32(colors.Shoes2) << 16
		setSelectorValue((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308132))), res)
		result = C.int(res)
	}
	return result
}

//export sub_4A6890
func sub_4A6890() C.int {
	C.nox_wnd_xxx_1308092.state = C.NOX_GUI_ANIM_OUT
	C.sub_43BE40(2)
	C.nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	C.sub_4A68C0()
	return 1
}

//export sub_4A6B50
func sub_4A6B50(a1 *C.wchar2_t) C.int {
	v2 := C.int(0)
	v3 := 1
	v10 := 0
	v4 := int(C.nox_wcslen(a1))
	if v4 >= 1 {
		var v12 [26]uint16
		src := unsafe.Slice((*uint16)(unsafe.Pointer(a1)), v4+1)
		for i := 0; i < v4; i++ {
			ch := src[i]
			if C.g312_iswspace(C.wchar2_t(ch)) != 0 {
				if v3 == 0 {
					v12[v10] = ch
					v10++
				}
			} else {
				if v3 == 1 {
					if ch == 42 || ch == 63 || ch == 60 || ch == 62 || ch == 92 || ch == 47 || ch == 58 || ch == 34 || ch == 124 {
						src[i] = 45
						ch = 45
					}
				}
				v12[v10] = ch
				v10++
				v3 = 0
				v2 = 1
			}
		}
		v12[v10] = 0
		if v2 != 0 {
			C.nox_wcscpy(a1, (*C.wchar2_t)(unsafe.Pointer(&v12[0])))
			v7 := int(C.nox_wcslen((*C.wchar2_t)(unsafe.Pointer(&v12[0])))) - 1
			if v7 >= 0 {
				for C.g312_iswspace(C.wchar2_t(src[v7])) != 0 {
					v7--
					if v7 < 0 {
						return v2
					}
				}
				src[v7+1] = 0
			}
		}
	}
	return v2
}

//export sub_4A7270
func sub_4A7270(a1 C.int, a2 C.int, a3 C.uint, a4 C.int) C.int {
	if a2 != 5 {
		return 0
	}
	var v5 C.int2
	v5.field_4 = C.int(a3 >> 16)
	v5.field_0 = C.int(uint16(a3))
	if C.nox_xxx_pointInRect_4281F0(&v5, (*C.int4)(unsafe.Pointer(&(*C.nox_window)(intPtr(a1)).off_x))) != 0 {
		return 0
	}
	C.sub_4A72D0(0xDEAD)
	return 1
}

//export sub_4A7330
func sub_4A7330(a1 C.int, a2 C.int, a3 *C.int, a4 C.uint) C.int {
	if a2 == 16389 {
		C.nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	}
	if a2 != 16391 {
		return 0
	}
	v5 := C.int(a4 >> 16)
	v6 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	switch v6 {
	case 720:
		C.dword_5d4594_1307792 = C.uint32_t(v6)
		C.sub_4A7530(2)
		C.sub_4A7580(C.int(uint16(a4)), v5)
	case 721, 722, 723, 724:
		C.dword_5d4594_1307792 = C.uint32_t(v6)
		C.sub_4A7530(1)
		C.sub_4A7580(C.int(uint16(a4)), v5)
	case 725, 726, 727, 728, 729:
		C.dword_5d4594_1307792 = C.uint32_t(v6)
		C.sub_4A7530(0)
		C.sub_4A7580(C.int(uint16(a4)), v5)
	case 731, 732, 733, 734:
		v7 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1308084))), v6-20)
		if v7 != nil {
			flags := uint32(v7.flags)
			C.nox_xxx_wnd_46ABB0(v7, C.int((^flags>>3)&1))
		}
	case 799:
		if *memmap.PtrUint32(0x5D4594, 1308168) == 1 {
			C.nox_game_decStateInd_43BDC0()
		}
		C.nox_game_decStateInd_43BDC0()
		C.nox_game_decStateInd_43BDC0()
		C.dword_587000_171388 = 1
		if C.sub_4A75C0() != 0 {
			cls := (*server.PlayerInfo)(unsafe.Pointer(uintptr(C.dword_5d4594_1307784))).PlayerClass()
			var mp string
			switch cls {
			case 0:
				mp = "war01a.map"
			case 1:
				mp = "wiz01a.map"
			case 2:
				mp = "con01a.map"
			}
			if mp != "" {
				cs, freeCS := alloc.CString(mp)
				C.nox_xxx_gameSetMapPath_409D70((*C.char)(unsafe.Pointer(cs)))
				freeCS()
			}
			C.sub_4A24C0(0)
			sub_4A6890()
			C.nox_wnd_xxx_1308092.field_13 = nil
		}
	default:
		if v6 >= 761 && v6 <= 792 {
			C.sub_4A72D0(C.ushort(v6 - 761))
		}
	}
	C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	return 1
}

func clearRadioSiblings(win, parent *C.nox_window) {
	if parent == nil {
		return
	}
	for sibling := parent.field_100; sibling != nil; sibling = sibling.prev {
		if sibling != win && sibling.draw_data.group == win.draw_data.group {
			sibling.draw_data.field_0 &^= 4
		}
	}
}

//export nox_xxx_wndRadioButtonProc_4A84E0
func nox_xxx_wndRadioButtonProc_4A84E0(a1 *C.uint32_t, a2 C.int, a3 C.int, a4 C.int) C.int {
	win := (*C.nox_window)(unsafe.Pointer(a1))
	switch a2 {
	case 5:
		return 1
	case 6, 7:
		v9 := win.draw_data.field_0
		v10 := win.parent
		if (v9 & 4) != 0 {
			if (v9 & 2) != 0 {
				return 1
			}
			return 0
		}
		C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16391, C.int(uintptr(unsafe.Pointer(a1))), a3)
		clearRadioSiblings(win, v10)
		win.draw_data.field_0 |= 4
		return 1
	case 8:
		C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 0x4000, C.int(uintptr(unsafe.Pointer(a1))), a3)
		return 1
	case 17:
		if (win.draw_data.style & 0x100) == 0 {
			return 1
		}
		win.draw_data.field_0 |= 2
		C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16389, C.int(uintptr(unsafe.Pointer(a1))), a3)
		C.nox_xxx_windowFocus_46B500((*C.nox_window)(unsafe.Pointer(a1)))
		return 1
	case 18:
		if (win.draw_data.style & 0x100) == 0 {
			return 1
		}
		win.draw_data.field_0 &^= 2
		C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16390, C.int(uintptr(unsafe.Pointer(a1))), a3)
		return 1
	case 21:
		switch a3 {
		case 15, 205, 208:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_46A8A0()
			}
			return 1
		case 28, 57:
			if a4 != 2 {
				return 1
			}
			v13 := win.parent
			if (win.draw_data.field_0 & 4) != 0 {
				return 1
			}
			C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16391, C.int(uintptr(unsafe.Pointer(a1))), 0)
			clearRadioSiblings(win, v13)
			win.draw_data.field_0 ^= 4
			return 1
		case 200, 203:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_0_46A8B0()
			}
			return 1
		default:
			return 0
		}
	default:
		return 0
	}
}

//export nox_xxx_wndRadioButtonProcPre_4A93C0
func nox_xxx_wndRadioButtonProcPre_4A93C0(a1 C.int, a2 C.int, a3 *C.wchar2_t, a4 C.int) C.int {
	win := (*C.nox_window)(intPtr(a1))
	if a2 != 23 {
		if a2 == 16385 {
			C.nox_wcsncpy(&win.draw_data.text[0], a3, 0x3F)
			win.draw_data.text[63] = 0
		} else if a2 == 16392 {
			v3 := win.parent
			if (win.draw_data.field_0 & 4) == 0 {
				if uintptr(unsafe.Pointer(a3)) == 1 {
					C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16391, a1, 0)
				}
				clearRadioSiblings(win, v3)
				win.draw_data.field_0 |= 4
				return 0
			}
		}
		return 0
	}
	if a3 == nil {
		win.draw_data.field_0 &^= 2
	}
	v8 := C.nox_xxx_wndGetID_46B0A0(win)
	C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(win.draw_data.win))), 16387, C.int(uintptr(unsafe.Pointer(a3))), v8)
	return 1
}

//export nox_xxx_compassGenStrings_4A9C80
func nox_xxx_compassGenStrings_4A9C80() C.int {
	*memmap.PtrUint32(0x5D4594, 1309664) = 0
	for i := 0; i < 4; i++ {
		s, freeS := alloc.CString(fmt.Sprintf("Compass%d", i+1))
		*memmap.PtrUint32(0x5D4594, 1309644+4*uintptr(i)) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
		freeS()
	}
	for i := 0; i < 32; i++ {
		s, freeS := alloc.CString(fmt.Sprintf("CompassMainArrow%d", i+1))
		*memmap.PtrUint32(0x5D4594, 1309516+4*uintptr(i)) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
		freeS()
	}
	return 1
}

//export nox_game_showOptions_4AA6B0
func nox_game_showOptions_4AA6B0() C.int {
	C.nox_game_addStateCode_43BDD0(300)
	s1, free1 := alloc.CString("Options.wnd")
	w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s1)), C.g312_fn_4AABE0())
	free1()
	C.dword_5d4594_1309720 = unsafe.Pointer(w)
	if w == nil {
		return 0
	}
	if C.nox_client_advVideoOpts_New_4CB590(w) == 0 {
		return 0
	}
	C.nox_xxx_wndSetWindowProc_46B300(C.int(uintptr(C.dword_5d4594_1309720)), (*[0]byte)(C.g312_fn_4A18E0()))
	C.nox_draw_setTabWidth_43FE20(15)
	anim := C.nox_gui_makeAnimation_43C5B0(w, 0, 0, 0, -480, 0, 20, 0, -40)
	C.nox_wnd_xxx_1309740 = anim
	if anim == nil {
		return 0
	}
	anim.field_0 = 300
	anim.field_12 = (*[0]byte)(C.g312_fn_4AA9C0())
	anim.fnc_done_out = (*[0]byte)(C.g312_fn_4AAA10())

	loadSlider := func(id C.int, volPtr unsafe.Pointer) {
		v := C.nox_xxx_wndGetChildByID_46B0C0(w, id)
		d := v.field_100
		d.width = 24
		d.height = 20
		sl, freeSl := alloc.CString("OptionsVolumeSliderLit")
		sn, freeSn := alloc.CString("OptionsVolumeSlider")
		imgLit1 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sl)))
		imgLit2 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sl)))
		imgNorm := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sn)))
		freeSl()
		freeSn()
		C.sub_4B5700(v, nil, nil, unsafe.Pointer(imgNorm), unsafe.Pointer(imgLit2), unsafe.Pointer(imgLit1))
		C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(v))), 16395, 0, 0x4000)
		vol := (*timer.Timer)(volPtr).Current >> 16
		C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(v))), 16394, C.int(vol), 0)
	}
	setCheck := func(dst *C.uint32_t, id C.int, on C.int) {
		ch := C.nox_xxx_wndGetChildByID_46B0C0(w, id)
		*dst = C.uint32_t(uintptr(unsafe.Pointer(ch)))
		f := ch.draw_data.field_0
		if on == 1 {
			f |= 4
		} else {
			f &^= 4
		}
		ch.draw_data.field_0 = f
	}

	loadSlider(351, C.dword_587000_127004)
	setCheck(&C.dword_5d4594_1309728, 361, C.sub_453070())
	loadSlider(352, C.dword_587000_122852)
	setCheck(&C.dword_5d4594_1309732, 362, C.sub_44D990())
	loadSlider(353, C.dword_587000_93164)
	setCheck(&C.dword_5d4594_1309736, 363, C.sub_43DC30())

	C.nox_xxx_wndRetNULL_46A8A0()
	s2, free2 := alloc.CString("OptsBack.wnd:Back")
	C.sub_4A19F0((*C.char)(unsafe.Pointer(s2)))
	free2()
	C.sub_4A1A40(0)
	sub_4AAA70()
	return 1
}

//export sub_4AAA70
func sub_4AAA70() *C.uint32_t {
	root := (*C.nox_window)(C.dword_5d4594_1309720)
	C.nox_video_setMenuOptions(root)
	var v1 *C.nox_window
	if C.nox_video_getFullScreen() == 0 {
		v1 = C.nox_xxx_wndGetChildByID_46B0C0(root, 331)
	} else {
		v1 = C.nox_xxx_wndGetChildByID_46B0C0(root, 332)
	}
	C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(v1))), 16392, 1, 0)
	v4 := C.nox_video_getCutSize_4766D0()
	*memmap.PtrUint32(0x587000, 172884) = uint32(v4)
	var id C.int
	if v4 > 69 {
		if v4 <= 79 {
			id = 312
		} else if v4 <= 89 {
			id = 313
		} else {
			id = 314
		}
	} else {
		id = 311
	}
	res := C.nox_xxx_wndGetChildByID_46B0C0(root, id)
	if res != nil {
		return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(C.g312_wnd_call94(C.int(uintptr(unsafe.Pointer(res))), 16392, 1, 0)))))
	}
	return nil
}

//export sub_4AABE0
func sub_4AABE0(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	switch a2 {
	case 16389:
		C.nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	case 16391:
		v4 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		if v4 >= 380 {
			return C.nox_gui_menu_proc_ext(v4)
		}
		if v4 > 341 {
			if v4 > 363 {
				if v4 == 2099 {
					sub_4AAA70()
				}
			} else if v4 == 363 {
				if C.sub_43DC30() == 1 {
					C.sub_43DC00()
				} else {
					C.sub_43DC10()
					vol := (*timer.Timer)(C.dword_587000_93164).Current >> 16
					C.sub_486320(C.dword_587000_93164, C.int(vol))
				}
			} else {
				v5 := v4 - 361
				if v5 != 0 {
					if v5 == 1 {
						if C.sub_44D990() == 1 {
							C.sub_44D960()
						} else {
							C.sub_44D970()
						}
					}
				} else if C.sub_453070() == 1 {
					C.sub_453050()
				} else {
					C.nox_xxx____setargv_9_453060()
				}
			}
		} else if v4 == 341 {
			C.sub_4AA9C0()
			C.nox_wnd_xxx_1309740.fnc_done_out = (*[0]byte)(C.g312_fn_4AB0C0())
			C.nox_wnd_xxx_1309740.field_13 = (*[0]byte)(C.g312_fn_4CB880())
		} else {
			switch v4 {
			case 311:
				C.nox_video_setCutSize_4766A0(65)
			case 312:
				C.nox_video_setCutSize_4766A0(75)
			case 313:
				C.nox_video_setCutSize_4766A0(85)
			case 314:
				C.nox_video_setCutSize_4766A0(100)
			case 332:
				C.nox_xxx_normalWndBits_587000_172880 = 16
				C.nox_video_setFullScreen(1)
			case 333:
				C.nox_video_setFullScreen(1)
			case 331:
				C.nox_xxx_normalWndBits_587000_172880 = 8
				C.nox_video_setFullScreen(0)
			case 334:
				C.nox_video_setFullScreen(0)
			}
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	case 16393:
		v7 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		v8 := C.nox_client_getWin1064916_46C720()
		switch v7 {
		case 351:
			C.sub_486320(C.dword_587000_127004, a4)
			if v8 != nil && unsafe.Pointer((*C.nox_window)(unsafe.Pointer(v8)).parent) == unsafe.Pointer(a3) {
				return 0
			}
			if a4 != 0 {
				if C.sub_453070() == 0 {
					C.g312_call_fn372(C.dword_5d4594_1309728, 21, 28, 2)
				}
				C.nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
				return 0
			}
			if C.sub_453070() == 1 {
				C.g312_call_fn372(C.dword_5d4594_1309728, 21, 28, 2)
			}
			return 0
		case 352:
			C.sub_486320(C.dword_587000_122852, a4)
			if a4 != 0 {
				if C.sub_44D990() == 0 {
					C.g312_call_fn372(C.dword_5d4594_1309732, 21, 28, 2)
				}
				C.sub_4AA650()
				return 0
			}
			if C.sub_44D990() == 1 {
				C.g312_call_fn372(C.dword_5d4594_1309732, 21, 28, 2)
			}
			return 0
		case 353:
			C.sub_486320(C.dword_587000_93164, a4)
			if a4 != 0 {
				if C.sub_43DC30() == 0 {
					C.g312_call_fn372(C.dword_5d4594_1309736, 21, 28, 2)
				}
			} else {
				if C.sub_43DC30() == 1 {
					C.g312_call_fn372(C.dword_5d4594_1309736, 21, 28, 2)
				}
			}
			return 0
		case 316:
			C.nox_video_setGammaSlider(a4)
			return 0
		case 318:
			C.nox_input_setSensitivity(C.g312_powf10(a4))
			return 0
		default:
			return 0
		}
	case 16396:
		v17 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) - 351
		if v17 != 0 {
			if v17 != 1 {
				return 0
			}
			C.sub_486320(C.dword_587000_122852, a4)
			if a4 != 0 {
				if C.sub_44D990() == 0 {
					C.g312_call_fn372(C.dword_5d4594_1309732, 21, 28, 2)
				}
				C.sub_4AA650()
				return 0
			}
			if C.sub_44D990() == 1 {
				C.g312_call_fn372(C.dword_5d4594_1309732, 21, 28, 2)
			}
			return 0
		}
		C.sub_486320(C.dword_587000_127004, a4)
		if a4 != 0 {
			if C.sub_453070() == 0 {
				C.g312_call_fn372(C.dword_5d4594_1309728, 21, 28, 2)
			}
			C.nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
			return 0
		}
		if C.sub_453070() == 1 {
			C.g312_call_fn372(C.dword_5d4594_1309728, 21, 28, 2)
		}
		return 0
	default:
		return 0
	}
}

//export sub_4AB260
func sub_4AB260() C.int {
	s1, free1 := alloc.CString("DisconnectIcon")
	icon := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s1)))
	free1()
	*memmap.PtrUint32(0x5D4594, 1309752) = uint32(uintptr(unsafe.Pointer(icon)))
	w1 := C.nox_window_new(nil, 136, C.nox_win_width-50, C.nox_win_height/2+3, 50, 50, nil)
	C.dword_5d4594_1309756 = C.uint32_t(uintptr(unsafe.Pointer(w1)))
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1309756), C.int(*memmap.PtrInt32(0x5D4594, 1309752)))
	C.nox_window_set_all_funcs(w1, nil, (*[0]byte)(C.g312_fn_4AB420()), nil)
	s2, free2 := alloc.CString("discon.wnd")
	w2 := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s2)), C.g312_fn_4AB390())
	free2()
	C.dword_5d4594_1309748 = C.uint32_t(uintptr(unsafe.Pointer(w2)))
	C.nox_xxx_wndSetWindowProc_46B300(C.int(C.dword_5d4594_1309748), (*[0]byte)(C.g312_fn_4AB340()))
	C.sub_46B120(w2, nil)
	w2w := uint32(w2.end_x)
	w2h := uint32(w2.end_y)
	C.nox_window_setPos_46A9B0(w2, C.nox_win_width/2-C.int(w2w/2), C.nox_win_height/2-C.int(w2h/2))
	return 1
}

//export sub_4AB390
func sub_4AB390(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 23 {
		return 1
	}
	if a2 != 16391 {
		return 0
	}
	v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) - 576
	if v3 == 0 {
		C.sub_43CF40()
		return 0
	}
	if v3 != 1 {
		return 0
	}
	C.sub_446380()
	if C.dword_5d4594_2650652 != 0 && C.sub_41E2F0() == 9 {
		C.sub_41F4B0()
		C.sub_41EC30()
		C.sub_446490(0)
		C.nox_xxx____setargv_4_44B000()
		C.sub_4AB4D0(0)
	} else {
		C.sub_43B750()
		C.sub_4AB4D0(0)
	}
	return 0
}

//export sub_4ABDA0
func sub_4ABDA0(a1 C.int, a2 C.short, a3 C.short, a4 *C.uint32_t) C.int {
	var v10 uint8
	var v11 float32
	var v12 uint32
	var v13 [2]int32
	var v14 float32
	var v15 uint32
	var v16 uint32
	var v17 float32
	var v18 uint32
	var v19 [256]byte

	C.g312_fread(unsafe.Pointer(&v15), 4)
	*a4 += 4
	C.g312_fread(unsafe.Pointer(&v16), 4)
	*a4 += 4
	if a3 < 40 || a2 < 4 {
		C.g312_fread(unsafe.Pointer(&v13[0]), 8)
		*a4 += 8
	} else {
		C.g312_fread(unsafe.Pointer(&v11), 4)
		*a4 += 4
		C.g312_fread(unsafe.Pointer(&v17), 4)
		*a4 += 4
		v13[0] = int32(C.nox_float2int(C.float(v11)))
		v13[1] = int32(C.nox_float2int(C.float(v17)))
	}
	if a3 >= 10 {
		C.g312_fread(unsafe.Pointer(&v12), 1)
		*a4++
		n := uint32(uint8(v12))
		C.g312_fread(unsafe.Pointer(&v19[0]), C.uint32_t(n))
		*a4 += C.uint32_t(n)
	}
	if a3 >= 20 {
		C.g312_fread(unsafe.Pointer(&v10), 1)
		*a4++
	}
	if a3 >= 30 {
		C.g312_fread(unsafe.Pointer(&v12), 1)
		*a4++
	}
	if a3 >= 40 {
		C.nox_xxx_cryptSeekCur_40E0A0(4)
		*a4 += 4
		if a2 >= 2 {
			if a2 < 5 {
				C.g312_fread(unsafe.Pointer(&v14), 4)
				*a4 += 4
				v11 = v14
			} else {
				C.g312_fread(unsafe.Pointer(&v11), 2)
				*a4 += 2
			}
			low := uint16(math.Float32bits(v11))
			v4 := uint32(uint16(4 * low))
			C.nox_xxx_cryptSeekCur_40E0A0(C.int(v4))
			*a4 += C.uint32_t(v4)
		}
		if a2 >= 3 {
			C.g312_fread(unsafe.Pointer(&v18), 4)
			*a4 += 4
		}
	}
	res := C.nox_xxx_spriteLoadAdd_45A360_drawable(a1, C.int(v13[0]), C.int(v13[1]))
	if res == nil {
		return 0
	}
	d := AsDrawableP(unsafe.Pointer(res))
	setMapObjectFlags(d, v16)
	setMapAnimationFlags(d, v18)
	d.NetCode32 = v15
	d.TeamVal.ID = server.TeamID(v10)
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) && d.TeamVal.ID != 0 &&
		((d.ObjClass&0x10000000) == 0 || !bool(C.nox_common_gameFlags_check_40A5C0(128))) {
		C.nox_xxx_createAtImpl_4191D0(C.uint8_t(d.TeamVal.ID), unsafe.Pointer(&d.TeamVal), 0, C.int(d.NetCode32), 0)
	}
	return C.int(uintptr(unsafe.Pointer(d)))
}

//export nox_xxx_spriteLoadFromMap_4AC020
func nox_xxx_spriteLoadFromMap_4AC020(thingInd C.int, a2 C.short, a3 *C.uint32_t) C.int {
	var v23 uint32 = 1
	if a2 < 40 {
		return sub_4ABDA0(thingInd, 1, a2, a3)
	}
	C.g312_fread(unsafe.Pointer(&v23), 2)
	v5 := C.short(int16(v23))
	*a3 += 2
	if v5 < 61 {
		return sub_4ABDA0(thingInd, v5, a2, a3)
	}
	var v24, v25, v26, v27, v28, v29 uint32
	var v30, v31 float32
	C.g312_fread(unsafe.Pointer(&v25), 4)
	*a3 += 4
	C.g312_fread(unsafe.Pointer(&v29), 4)
	*a3 += 4
	C.g312_fread(unsafe.Pointer(&v30), 4)
	*a3 += 4
	C.g312_fread(unsafe.Pointer(&v31), 4)
	*a3 += 4
	v22 := C.nox_float2int(C.float(v31))
	v7 := C.nox_float2int(C.float(v30))
	dr := C.nox_xxx_spriteLoadAdd_45A360_drawable(thingInd, v7, v22)
	if dr == nil {
		return 0
	}
	d := AsDrawableP(unsafe.Pointer(dr))
	d.NetCode32 = v25
	var flag uint8
	C.g312_fread(unsafe.Pointer(&flag), 1)
	*a3++
	if flag != 0 {
		C.g312_fread(unsafe.Pointer(&v26), 4)
		*a3 += 4
		setMapObjectFlags(d, v26)
		var skip1 uint8
		C.g312_fread(unsafe.Pointer(&skip1), 1)
		*a3++
		C.nox_xxx_cryptSeekCur_40E0A0(C.int(skip1))
		*a3 += C.uint32_t(skip1)
		var b28 uint8
		C.g312_fread(unsafe.Pointer(&b28), 1)
		*a3++
		d.TeamVal.ID = server.TeamID(b28)
		var skip2 uint8
		C.g312_fread(unsafe.Pointer(&skip2), 1)
		*a3++
		C.g312_fread(unsafe.Pointer(&v27), 2)
		v14 := 4 * uint32(uint16(v27))
		*a3 += 2
		C.nox_xxx_cryptSeekCur_40E0A0(C.int(v14))
		*a3 += C.uint32_t(v14)
		C.g312_fread(unsafe.Pointer(&v28), 4)
		*a3 += 4
		setMapAnimationFlags(d, v28)
		if int16(v23) >= 63 {
			C.nox_xxx_cryptSeekCur_40E0A0(2)
			*a3 += 2
			C.g312_fread(unsafe.Pointer(&v24), 4)
			*a3 += 4
			C.nox_xxx_cryptSeekCur_40E0A0(C.int(v24))
			*a3 += C.uint32_t(v24)
			C.nox_xxx_cryptSeekCur_40E0A0(4)
			*a3 += 4
		}
		if int16(v23) >= 64 {
			C.nox_xxx_cryptSeekCur_40E0A0(4)
			*a3 += 4
		}
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		v17 := *memmap.PtrUint32(0x5D4594, 1309788)
		if v17 == 0 {
			s, freeS := alloc.CString("FlagMarker")
			v17 = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s))))
			freeS()
			*memmap.PtrUint32(0x5D4594, 1309788) = v17
		}
		v18 := d.TeamVal.ID
		if v18 != 0 && d.TypeIDVal != v17 {
			C.nox_xxx_createAtImpl_4191D0(C.uint8_t(v18), unsafe.Pointer(&d.TeamVal), 0, C.int(d.NetCode32), 0)
		}
	}
	return C.int(uintptr(unsafe.Pointer(d)))
}

//export nox_client_mapSpecialRWObjectData_4AC610
func nox_client_mapSpecialRWObjectData_4AC610() C.int {
	var v4 uint16
	var v5 int32
	var v6 int16 = 1
	C.g312_fread(unsafe.Pointer(&v6), 2)
	if v6 > 1 {
		return 0
	}
	if C.g312_is_readonly() == 0 {
		return 0
	}
	C.g312_fread(unsafe.Pointer(&v4), 2)
	for v4 != 0 {
		C.nox_xxx_fileCryptReadCrcMB_426C20((*C.uint8_t)(unsafe.Pointer(&v5)), 4)
		v1 := C.nox_xxx_objectTOCgetTT_42C2B0(C.uint16_t(v4))
		if v1 == 0 {
			return 0
		}
		if C.sub_44D090(C.int(v1)) != 0 {
			v5 -= int32(nox_xxx_clientLoadSomeObject_4AC6E0(C.ushort(v1)))
		}
		if v5 > 0 {
			C.nox_xxx_cryptSeekCur_40E0A0(C.int(v5))
		}
		C.g312_fread(unsafe.Pointer(&v4), 2)
	}
	return 1
}

//export nox_xxx_clientLoadSomeObject_4AC6E0
func nox_xxx_clientLoadSomeObject_4AC6E0(a1 C.ushort) C.int {
	if *memmap.PtrUint32(0x5D4594, 1309792) == 0 {
		loadTT := func(name string, off uintptr) {
			s, freeS := alloc.CString(name)
			*memmap.PtrUint32(0x5D4594, off) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s))))
			freeS()
		}
		loadTT("ColorLight", 1309792)
		loadTT("ColorLightMovable", 1309796)
		loadTT("TeamBase", 1309800)
		loadTT("PressurePlate", 1309804)
	}
	id := uint32(a1)
	if id == *memmap.PtrUint32(0x5D4594, 1309792) || id == *memmap.PtrUint32(0x5D4594, 1309796) {
		return nox_xxx_colorLightClientLoad_4AC980(C.int(a1))
	}
	if id == *memmap.PtrUint32(0x5D4594, 1309800) {
		return C.nox_xxx_cliLoadTeamBase_4ACE00(C.int(a1))
	}
	if id == *memmap.PtrUint32(0x5D4594, 1309804) {
		return C.sub_4ACEF0(C.int(a1))
	}
	if C.sub_44D060(C.int(a1)) != 0 {
		return C.sub_4AD040(C.int(a1))
	}
	if C.sub_44D040(C.int(a1)) != 0 {
		return sub_4AC7B0(C.int(a1))
	}
	return 0
}

//export sub_4AC7B0
func sub_4AC7B0(a1 C.int) C.int {
	var v11 C.uint32_t = 2
	var v12 int16
	var v13 uint32
	var v14 int32
	C.g312_fread(unsafe.Pointer(&v12), 2)
	v2 := nox_xxx_spriteLoadFromMap_4AC020(a1, C.short(v12), &v11)
	if v2 == 0 {
		C.nox_xxx_spriteLoadError_4356E0()
		return 0
	}
	d := AsDrawableP(unsafe.Pointer(uintptr(uint32(v2))))
	v4 := d.ObjClass
	if (v4 & 0x80) == 0 {
		if (v4 & 0x200) != 0 {
			var wInt int32
			C.g312_fread(unsafe.Pointer(&wInt), 4)
			C.g312_fread(unsafe.Pointer(&v14), 4)
			v11 += 8
			wF := float32(float64(wInt))
			hF := float32(float64(v14))
			d.Shape.Box.W = wF
			d.Shape.Box.H = hF
			if wF > 60.0 {
				d.Shape.Box.W = 60
			}
			if float64(v14) > 60.0 {
				d.Shape.Box.H = 60
			}
			C.nox_shape_box_calc((*C.nox_shape)(unsafe.Pointer(&d.Shape)))
		}
	} else {
		C.g312_fread(unsafe.Pointer(&v13), 4)
		v11 += 4
		C.g312_fread(unsafe.Pointer(&v14), 4)
		v11 += 4
		v5 := uint8(v14)
		d.UnionDoor().Field_108_1 = v5
		if v5 != 0 {
			d.UnionDoor().Field_108_0 = 1
		} else {
			d.UnionDoor().Field_108_0 = 0
		}
		v6 := v13
		if v12 >= 41 {
			var tmp uint32
			C.g312_fread(unsafe.Pointer(&tmp), 4)
			v6 = tmp
			v11 += 4
		}
		d.Field_74_4 = uint8(v13)
		v7 := int32(d.PosVec.X) + *memmap.PtrInt32(0x587000, 196184+8*uintptr(v6))/2
		v8 := int32(d.PosVec.Y) + *memmap.PtrInt32(0x587000, 196188+8*uintptr(v6))/2
		C.sub_410390(v2, C.int(v7/23), C.int(v8/23))
	}
	prepareMapSprite(d)
	C.nox_xxx_spriteSetActiveMB_45A990_drawable(v2)
	return C.int(v11)
}

//export nox_xxx_colorLightClientLoad_4AC980
func nox_xxx_colorLightClientLoad_4AC980(a1 C.int) C.int {
	var v7 C.uint32_t = 2
	var v8 int16
	C.g312_fread(unsafe.Pointer(&v8), 2)
	v2 := nox_xxx_spriteLoadFromMap_4AC020(a1, C.short(v8), &v7)
	if v2 == 0 {
		C.nox_xxx_spriteLoadError_4356E0()
		return 0
	}
	d := AsDrawableP(unsafe.Pointer(uintptr(uint32(v2))))
	readColorLight(d, v8, func(ptr unsafe.Pointer, n uint32) {
		C.g312_fread(ptr, C.uint32_t(n))
		v7 += C.uint32_t(n)
	})
	if C.g312_is_readonly() == 1 {
		if v8 < 2 && (d.LightIntensity > 63 || float64(int32(d.LightIntensityU16))*(*memmap.PtrFloat64(0x581450, 9752)) > *memmap.PtrFloat64(0x581450, 9744)) {
			C.sub_484CE0(C.int(uintptr(unsafe.Pointer(&d.LightFlags))), 63.0)
		}
		anim := lightAnimation(d)
		*lightCounts(d) = anim.counts()
		anim.Direction = uint16(int64(float64(d.LightDir) * (*memmap.PtrFloat64(0x581450, 9752)) * (*memmap.PtrFloat64(0x581450, 9736))))
	}
	prepareMapSprite(d)
	C.nox_xxx_spriteSetActiveMB_45A990_drawable(v2)
	return C.int(v7)
}
