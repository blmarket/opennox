package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_2.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guimsg.h"
#include "client__gui__guispell.h"
#include "common__magic__speltree.h"
#include "common__strman.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_587000_122956;
extern uint32_t nox_xxx_aSpellphoneme_3_587000_123008;
extern uint32_t dword_5d4594_832480;
extern uint32_t dword_5d4594_832520;
extern uint32_t dword_5d4594_832500;
extern uint32_t dword_5d4594_832528;
extern uint32_t dword_5d4594_832524;
extern uint32_t dword_5d4594_832512;
extern uint32_t dword_5d4594_832496;
extern uint32_t dword_5d4594_832516;
extern uint32_t dword_5d4594_832508;
extern uint32_t dword_5d4594_832504;
extern uint32_t dword_5d4594_832492;
extern uint32_t dword_5d4594_832532;
extern uint32_t dword_5d4594_832536;
extern uint32_t nox_wnd_briefing_831232;
extern uint32_t dword_5d4594_832476;
extern uint32_t dword_5d4594_832484;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_green_2614268;
extern uint32_t nox_color_black_2650656;
extern uint32_t nox_color_orange_2614256;

extern uint32_t dword_5d4594_1049516;
extern uint32_t dword_5d4594_1049524;
extern uint32_t dword_5d4594_1049536;
extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1047552;
extern uint32_t dword_5d4594_1049512;
extern uint32_t dword_5d4594_1047548;
extern uint32_t dword_5d4594_1049520;
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1049504;
extern void* nox_xxx_aClosewoodengat_587000_133480;

static void nox_go_call_dr300_286(void* vp, uint32_t dr) {
	(*(void (**)(void*, uint32_t))(uintptr_t)(dr + 300))(vp, dr);
}
static void nox_go_qsort_450960_286(void* base, size_t n) {
	qsort(base, n, 0x10u, (int (*)(const void*, const void*))sub_450960);
}
static void nox_go_qb_init_war_286(int a1, int a2, int a3, int a4, int a5) {
	nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, (int)(uintptr_t)nox_xxx_quickBarWnd_45EF50, (int)(uintptr_t)nox_xxx_quickBarWarriorDraw_45FDE0);
}
static void nox_go_qb_init_fn_286(int a1, int a2, int a3, int a4, int a5) {
	nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, (int)(uintptr_t)nox_xxx_quickBarWnd_45EF50, (int)(uintptr_t)nox_xxx_quickBarDrawFn_45FBD0);
}
static void nox_go_set_wproc_45F8D0_286(int w) {
	nox_xxx_wndSetWindowProc_46B300(w, (int (*)(int, int, int, int))nox_xxx_quickbar_45F8D0);
}
static void nox_go_set_wproc_45FB90_286(int w) {
	nox_xxx_wndSetWindowProc_46B300(w, (int (*)(int, int, int, int))nox_xxx_quickbarTrapProc_45FB90);
}
static void nox_go_set_drawfn_45EF30_286(int w) {
	nox_xxx_wndSetDrawFn_46B340(w, (int (*)(int, int))nox_xxx_quickbarButtonBookDraw_45EF30);
}
static int nox_go_set_drawfn_null_286(int w) {
	return nox_xxx_wndSetDrawFn_46B340(w, 0);
}
static void nox_go_set_all_trapbtn_286(uint32_t w) {
	nox_window_set_all_funcs((nox_window*)(uintptr_t)w, (void*)nox_xxx_quickbarTrapButtonProc_45F7A0, (void*)nox_xxx_quickbarDrawFn_460000, 0);
}
static void nox_go_set_all_45FAC0_286(nox_window* w) {
	nox_window_set_all_funcs(w, 0, (void*)nox_xxx_quickbarDraw_45FAC0, 0);
}
static void nox_go_set_all_updown_286(nox_window* w) {
	nox_window_set_all_funcs(w, (void*)nox_xxx_quickbarTrapUpDownProc_45F630, (void*)nox_xxx_quickbarTrapUpDownDraw_45F6F0, 0);
}
static void nox_go_set_all_45F8D0_updown_286(uint32_t w) {
	nox_window_set_all_funcs((nox_window*)(uintptr_t)w, (void*)nox_xxx_quickbar_45F8D0, (void*)nox_xxx_quickbarTrapUpDownDraw_45F6F0, 0);
}
static void nox_go_set_all_bookbtn_286(uint32_t w) {
	nox_window_set_all_funcs((nox_window*)(uintptr_t)w, (void*)nox_xxx_quickbarButtonBookWnd_45F450, (void*)nox_xxx_quickbarButtonBookDraw_45EF30, (void*)nox_xxx_quickbarButtonBook_45F3F0);
}
static void nox_go_set_all_45EF40_286(uint32_t w) {
	nox_window_set_all_funcs((nox_window*)(uintptr_t)w, (void*)sub_45EF40, (void*)sub_45F8F0, 0);
}
static void nox_go_set_all_45F9B0_286(nox_window* w) {
	nox_window_set_all_funcs(w, 0, (void*)sub_45F9B0, 0);
}
static void nox_go_set_all_45F8D0_only_286(nox_window* w) {
	nox_window_set_all_funcs(w, (void*)nox_xxx_quickbar_45F8D0, 0, 0);
}
static void nox_go_set_all_45F520_286(nox_window* w) {
	nox_window_set_all_funcs(w, (void*)sub_45F520, (void*)nox_xxx_quickbarButtonBookDraw_45EF30, (void*)sub_45F480);
}
static void nox_go_set_all_45F5D0_286(nox_window* w) {
	nox_window_set_all_funcs(w, 0, (void*)sub_45F5D0, 0);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd286U8(base, off uintptr) uint8   { return *(*uint8)(unsafe.Pointer(base + off)) }
func rd286U16(base, off uintptr) uint16 { return *(*uint16)(unsafe.Pointer(base + off)) }
func rd286U32(base, off uintptr) uint32 { return *(*uint32)(unsafe.Pointer(base + off)) }
func wr286U8(base, off uintptr, v uint8) {
	*(*uint8)(unsafe.Pointer(base + off)) = v
}
func wr286U32(base, off uintptr, v uint32) {
	*(*uint32)(unsafe.Pointer(base + off)) = v
}

func loadStr286(key, file string, line int) *C.wchar2_t {
	ck, freeK := alloc.CString(key)
	defer freeK()
	cf, freeF := alloc.CString(file)
	defer freeF()
	return C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(ck)), nil, (*C.char)(unsafe.Pointer(cf)), C.int(line))
}

func loadImg286(name string) C.int {
	cs, freeCS := alloc.CString(name)
	defer freeCS()
	return C.int(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(cs))))))
}

// ============================================================
// client__gui__guibrief.c
// ============================================================

//export sub_44E410
func sub_44E410() *C.wchar2_t {
	v8, freeV8 := alloc.New([64]byte{})
	defer freeV8()
	fmtBegin, freeFB := alloc.CString("Briefing:%sChapterBegin%d")
	defer freeFB()
	fmtLoss, freeFL := alloc.CString("Briefing:%sChapterLoss%d")
	defer freeFL()
	fileC, freeFile := alloc.CString(`C:\NoxPost\src\client\Gui\GUIBrief.c`)
	defer freeFile()

	for i := int32(1); i <= 11; i++ {
		v0 := i - 1
		for v1 := int32(0); v1 < 3; v1++ {
			var v3 uint32
			if v0 != 0 {
				if v0 == 1 {
					if v1 == 0 {
						v3 = 4
					} else if v1 == 1 {
						v3 = 2
					} else {
						v3 = 3
					}
				} else {
					v3 = uint32(v0 + 3)
				}
			} else {
				v3 = 1
			}
			clsStr := *memmap.PtrUint32(0x587000, 122944+uintptr(4*v1))
			nox_go_sprintf_chap_286((*C.char)(unsafe.Pointer(&v8[0])), (*C.char)(unsafe.Pointer(fmtBegin)), C.uint32_t(clsStr), C.int(i))
			v4 := uintptr(32 * (v1 + v0 + 10*v1))
			*memmap.PtrUint32(0x5D4594, 831300+v4) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(&v8[9]))))))
			s1 := C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(&v8[0])), (**C.char)(memmap.PtrOff(0x5D4594, 831308+v4)), (*C.char)(unsafe.Pointer(fileC)), 1221)
			*memmap.PtrUint32(0x5D4594, 831304+v4) = uint32(uintptr(unsafe.Pointer(s1)))
			*memmap.PtrUint32(0x5D4594, 831312+v4) = v3

			clsStr2 := *memmap.PtrUint32(0x587000, 122944+uintptr(4*v1))
			nox_go_sprintf_chap_286((*C.char)(unsafe.Pointer(&v8[0])), (*C.char)(unsafe.Pointer(fmtLoss)), C.uint32_t(clsStr2), C.int(i))
			*memmap.PtrUint32(0x5D4594, 831316+v4) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(&v8[9]))))))
			s2 := C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(&v8[0])), (**C.char)(memmap.PtrOff(0x5D4594, 831324+v4)), (*C.char)(unsafe.Pointer(fileC)), 1227)
			*memmap.PtrUint32(0x5D4594, 831320+v4) = uint32(uintptr(unsafe.Pointer(s2)))
			*memmap.PtrUint32(0x5D4594, 831328+v4) = v3
		}
	}
	*memmap.PtrUint32(0x5D4594, 831264) = uint32(loadImg286("CreditsImage"))
	credKey, freeCK := alloc.CString("Nox:Credits")
	defer freeCK()
	result := C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(credKey)), (**C.char)(memmap.PtrOff(0x5D4594, 831272)), (*C.char)(unsafe.Pointer(fileC)), 1233)
	*memmap.PtrUint32(0x5D4594, 831268) = uint32(uintptr(unsafe.Pointer(result)))
	return result
}

//export sub_44E8E0
func sub_44E8E0(a1, a2 C.int) C.int {
	a2p := uintptr(uint32(a2))
	font := unsafe.Pointer(uintptr(rd286U32(a2p, 200)))
	wcs, freeWcs := alloc.New([12]uint16{})
	defer freeWcs()
	v55, freeV55 := alloc.New([257]uint16{})
	defer freeV55()
	v56, freeV56 := alloc.New([256]uint16{})
	defer freeV56()
	v57, freeV57 := alloc.New([256]uint16{})
	defer freeV57()
	v55_1 := (*C.wchar2_t)(unsafe.Pointer(&v55[1]))

	v49 := (int32(C.nox_win_width) - 640) / 2
	v50 := (int32(C.nox_win_height) - 480) / 2
	v2 := int32(C.nox_win_width) / 2
	v3 := int32(C.nox_win_height) / 2
	v47 := int32(0)
	v45 := int32(0)

	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v4 := loadStr286("GUIBrief.c:GauntletStatTitle", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 449)
	C.nox_wcscpy(v55_1, v4)
	v5 := loadStr286("Noxworld.c:Stage", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 451)
	C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&v56[0])), v5)
	wsXX1, freeXX1 := alloc.CString16(" XX1 ")
	C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v56[0])), (*C.wchar2_t)(unsafe.Pointer(wsXX1)))
	freeXX1()
	C.nox_itow(C.int(*memmap.PtrInt32(0x5D4594, 831228)), (*C.wchar2_t)(unsafe.Pointer(&wcs[0])), 10)
	C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v56[0])), (*C.wchar2_t)(unsafe.Pointer(&wcs[0])))
	nox_go_swprintf_dash_286((*C.wchar2_t)(unsafe.Pointer(&v57[0])), v55_1, (*C.wchar2_t)(unsafe.Pointer(&v56[0])))
	var v38, v39, v44, v53 C.int
	C.nox_xxx_drawGetStringSize_43F840(font, (*C.wchar2_t)(unsafe.Pointer(&v57[0])), &v39, &v38, 0)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	C.nox_xxx_drawString_43F6E0(font, (*C.wchar2_t)(unsafe.Pointer(&v57[0])), C.int(v2-int32(v39)/2), C.int(int32(v38)+v3-240))

	v40 := int32(*memmap.PtrUint32(0x587000, 122968) - *memmap.PtrUint32(0x587000, 122964))
	v41 := int32(float32(float64(v38) * 1.5))
	v43 := int32(0)
	v42 := int32(0)
	v6Off := uintptr(122964)
	v7Off := uintptr(832364)
	for v6Off < 123012 {
		v8 := *memmap.PtrInt32(0x587000, v6Off) + v3 - 240
		v9 := *memmap.PtrUint32(0x5D4594, v7Off)
		v10 := *memmap.PtrInt32(0x587000, v6Off-4) + v2 - 320
		if v9 != 0 {
			v43++
			if v9 == uint32(C.dword_8531A0_2576) {
				v47 = int32(*memmap.PtrUint16(0x5D4594, v7Off+10))
			} else {
				v45 += int32(*memmap.PtrUint16(0x5D4594, v7Off+10))
			}
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
			nox_go_swprintf_rank_name_286(v55_1, C.int(v42+1), C.uint32_t(v9+4704))
			v46 := int32(*memmap.PtrUint32(0x587000, 122968)-*memmap.PtrUint32(0x587000, 122960)) + v10 - 16
			C.nox_xxx_drawGetStringSize_43F840(font, v55_1, &v44, &v53, 0)
			for v10+int32(v44) >= v46 {
				v12 := int32(C.nox_wcslen(v55_1))
				if v12 <= 5 {
					break
				}
				v55[v12] = 0
				C.nox_xxx_drawGetStringSize_43F840(font, v55_1, &v44, &v53, 0)
			}
			C.nox_xxx_drawStringWrap_43FAF0(font, v55_1, C.int(v10), C.int(v8), C.int(v40-8), v38)
			v13 := v41 + v41/2 + v8
			d476 := int32(C.dword_5d4594_832476)
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			v14 := loadStr286("GUIBrief.c:GeneratorsDestroyed", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 529)
			C.nox_xxx_drawStringWrap_43FAF0(font, v14, C.int(v10), C.int(v13), C.int(d476), v38)
			nox_go_swprintf_space_d_286(v55_1, C.int(*memmap.PtrUint16(0x5D4594, v7Off+6)))
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_green_2614268))
			C.nox_xxx_drawStringWrap_43FAF0(font, v55_1, C.int(v10+d476), C.int(v13), C.int(v40-d476-8), v38)

			v15 := v41 + v13
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			v16 := loadStr286("GUIBrief.c:numSecretsFound", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 541)
			C.nox_xxx_drawStringWrap_43FAF0(font, v16, C.int(v10), C.int(v15), C.int(d476), v38)
			nox_go_swprintf_space_d_286(v55_1, C.int(*memmap.PtrUint16(0x5D4594, v7Off+8)))
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_green_2614268))
			C.nox_xxx_drawStringWrap_43FAF0(font, v55_1, C.int(v10+d476), C.int(v15), C.int(v40-d476-8), v38)

			v17 := v41 + v15
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			v18 := loadStr286("GUIBrief.c:Kills", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 553)
			C.nox_xxx_drawStringWrap_43FAF0(font, v18, C.int(v10), C.int(v17), C.int(d476), v38)
			nox_go_swprintf_space_d_286(v55_1, C.int(*memmap.PtrUint16(0x5D4594, v7Off+4)))
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_green_2614268))
			C.nox_xxx_drawStringWrap_43FAF0(font, v55_1, C.int(v10+d476), C.int(v17), C.int(v40-d476-8), v38)

			v19 := v41 + v17
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			v20 := loadStr286("GUIBrief.c:TotalScore", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 565)
			C.nox_xxx_drawStringWrap_43FAF0(font, v20, C.int(v10), C.int(v19), C.int(d476), v38)
			nox_go_swprintf_space_d_286(v55_1, C.int(*memmap.PtrUint32(0x5D4594, v7Off+12)))
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_blue_2650684))
			C.nox_xxx_drawStringWrap_43FAF0(font, v55_1, C.int(v10+d476), C.int(v19), C.int(v40-d476-8), v38)
		}
		v6Off += 8
		v7Off += 16
		v42++
	}

	v21 := loadStr286("GeneralPrint:SecretsTotal", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 583)
	nox_go_swprintf_fmt_int_286(v55_1, v21, C.int(*memmap.PtrUint32(0x5D4594, 832356)))
	C.nox_xxx_drawGetStringSize_43F840(font, v55_1, &v39, &v38, 0)
	v23 := v49 - int32(v39)/2 + 320
	v24 := v50 + 2*(150-int32(v38)) + 150 - int32(v38)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(font, v55_1, C.int(v23), C.int(v24))

	if v47 != 0 {
		v25 := loadStr286("GeneralPrint:SecretsFound", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 593)
		nox_go_swprintf_fmt_int_286(v55_1, v25, C.int(v47))
	} else {
		v26 := loadStr286("GeneralPrint:SecretsNoneFound", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 596)
		nox_go_swprintf_fmt_0_286(v55_1, v26)
	}
	if v43 <= 1 {
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&v57[0])), v55_1)
	} else {
		if v45 != 0 {
			v28 := loadStr286("GeneralPrint:SecretsFoundByFriends", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 606)
			if v28 != nil {
				nox_go_swprintf_fmt_int_286((*C.wchar2_t)(unsafe.Pointer(&v56[0])), v28, C.int(v45))
			}
		} else {
			v29 := loadStr286("GeneralPrint:SecretsNoneFoundByFriends", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 612)
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&v56[0])), v29)
		}
		nox_go_swprintf_dash_286((*C.wchar2_t)(unsafe.Pointer(&v57[0])), v55_1, (*C.wchar2_t)(unsafe.Pointer(&v56[0])))
	}
	C.nox_xxx_drawGetStringSize_43F840(font, (*C.wchar2_t)(unsafe.Pointer(&v57[0])), &v39, &v38, 0)
	v30 := v49 - int32(v39)/2 + 320
	v31 := v50 + 2*(225-int32(v38))
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(font, (*C.wchar2_t)(unsafe.Pointer(&v57[0])), C.int(v30), C.int(v31))

	gf := uint32(C.gameFrame())
	result := C.int(gf / 0x1E)
	if (gf % 0x1E) != 0 {
		if C.dword_587000_122956 != 1 {
			return result
		}
	} else {
		if C.dword_587000_122956 == 1 {
			C.dword_587000_122956 = C.uint32_t(gf % 0x1E)
			return 1
		}
		C.dword_587000_122956 = 1
	}
	v34 := loadStr286("GeneralPrint:QuestSplash12", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 642)
	C.nox_xxx_drawGetStringSize_43F840(font, v34, &v39, nil, 0)
	v35 := v49 - int32(v39)/2 + 320
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	return C.nox_xxx_drawString_43F6E0(font, v34, C.int(v35), C.int(v50+450))
}

//export sub_44F0F0
func sub_44F0F0(a1, a2 C.int) C.int {
	font := unsafe.Pointer(uintptr(rd286U32(uintptr(uint32(a2)), 200)))
	v13, freeV13 := alloc.New([256]uint16{})
	defer freeV13()
	v14, freeV14 := alloc.New([256]uint16{})
	defer freeV14()
	var v10, v11 C.int

	v2 := int32(C.nox_win_width) / 2
	v3 := int32(C.nox_win_height) / 2
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v4 := loadStr286("Noxworld.c:Stage", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 668)
	C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&v13[0])), v4)
	wsD, freeD := alloc.CString16(" %d")
	C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v13[0])), (*C.wchar2_t)(unsafe.Pointer(wsD)))
	freeD()
	nox_go_swprintf_fmt_int_286((*C.wchar2_t)(unsafe.Pointer(&v14[0])), (*C.wchar2_t)(unsafe.Pointer(&v13[0])), C.nox_gui_getQuestStage_450B10())
	C.nox_xxx_drawGetStringSize_43F840(font, (*C.wchar2_t)(unsafe.Pointer(&v14[0])), &v10, &v11, 0)
	C.nox_xxx_drawString_43F6E0(font, (*C.wchar2_t)(unsafe.Pointer(&v14[0])), C.int(v2-int32(v10)/2), C.int(v3+2*(int32(v11)-80)+int32(v11)-80))
	if sub := *memmap.PtrUint32(0x5D4594, 832464); sub != 0 {
		subPtr := (*C.wchar2_t)(unsafe.Pointer(uintptr(sub)))
		C.nox_xxx_drawGetStringSize_43F840(font, subPtr, &v10, &v11, 0)
		C.nox_xxx_drawString_43F6E0(font, subPtr, C.int(v2-int32(v10)/2), C.int(v3+2*(80-int32(v11))+80-int32(v11)))
	}
	gf := uint32(C.gameFrame())
	result := C.int(gf / 0x1E)
	if (gf % 0x1E) != 0 {
		if C.nox_xxx_aSpellphoneme_3_587000_123008 != 1 {
			return result
		}
	} else {
		if C.nox_xxx_aSpellphoneme_3_587000_123008 == 1 {
			C.nox_xxx_aSpellphoneme_3_587000_123008 = C.uint32_t(gf % 0x1E)
			return 1
		}
		C.nox_xxx_aSpellphoneme_3_587000_123008 = 1
	}
	v6 := (int32(C.nox_win_width) - 640) / 2
	v7 := (int32(C.nox_win_height) - 480) / 2
	v8 := loadStr286("GeneralPrint:QuestSplash12", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 714)
	C.nox_xxx_drawGetStringSize_43F840(font, v8, &v10, nil, 0)
	v9 := v6 - int32(v10)/2 + 320
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	return C.nox_xxx_drawString_43F6E0(font, v8, C.int(v9), C.int(v7+462))
}

//export sub_44F300
func sub_44F300(a1, a2 C.int) C.int {
	v2 := unsafe.Pointer(C.nox_draw_getViewport_437250())
	fontA2 := unsafe.Pointer(uintptr(rd286U32(uintptr(uint32(a2)), 200)))
	font84 := unsafe.Pointer(uintptr(C.dword_5d4594_832484))
	C.sub_44E110()
	C.nox_client_resetScreenParticles_431510()
	C.nox_xxx_bookHideMB_45ACA0(1)
	C.sub_446780()
	v3 := (int32(C.nox_win_width) - 640) / 2
	v4 := (int32(C.nox_win_height) - 480) / 2

	var v27, v28, v31 C.int
	var v34 C.int2

	v5 := loadStr286("GeneralPrint:QuestSplash1", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 765)
	C.nox_xxx_drawGetStringSize_43F840(fontA2, v5, &v31, nil, 0)
	tx := v3 - int32(v31)/2 + 320
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_black_2650656))
	C.nox_xxx_drawString_43F6E0(fontA2, v5, C.int(tx-1), C.int(v4+19))
	C.nox_xxx_drawString_43F6E0(fontA2, v5, C.int(tx+1), C.int(v4+19))
	C.nox_xxx_drawString_43F6E0(fontA2, v5, C.int(tx-1), C.int(v4+21))
	C.nox_xxx_drawString_43F6E0(fontA2, v5, C.int(tx+1), C.int(v4+21))
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(fontA2, v5, C.int(tx), C.int(v4+20))

	drawDr := func(x, y int32, dr C.uint32_t) {
		v34.field_0 = C.int(x)
		v34.field_4 = C.int(y)
		C.sub_473A10((*C.uint32_t)(v2), &v34, (*C.uint32_t)(unsafe.Pointer(uintptr(dr)+12)))
		C.nox_go_call_dr300_286(v2, dr)
	}

	drawDr(v3+73, v4+123, C.dword_5d4594_832492)
	v34.field_0 = C.int(v3 + 109)
	v34.field_4 = C.int(v4 + 76)
	v6 := loadStr286("GeneralPrint:QuestSplash2a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 792)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(font84, v6, v34.field_0, v34.field_4)
	C.nox_xxx_drawGetStringSize_43F840(font84, v6, &v27, nil, 0)
	v34.field_0 += v27 + 4
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v7 := loadStr286("GeneralPrint:QuestSplash2b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 799)
	C.nox_xxx_drawStringWrap_43FAF0(font84, v7, v34.field_0, v34.field_4, C.int(v3-int32(v34.field_0)+520), 0)

	drawDr(v3+565, v4+117, C.dword_5d4594_832496)
	v29 := loadStr286("GeneralPrint:QuestSplash3a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 809)
	C.nox_xxx_drawGetStringSize_43F840(font84, v29, &v27, nil, 0)
	v30 := loadStr286("GeneralPrint:QuestSplash3b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 811)
	C.nox_xxx_drawGetStringSize_43F840(font84, v30, &v28, nil, 0)
	v8 := v3 + 520
	if int32(v28)+int32(v27) <= 390 {
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, v29, C.int(v8-int32(v28)-int32(v27)-4), C.int(v4+115))
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawString_43F6E0(font84, v30, C.int(v8-int32(v28)), C.int(v4+115))
	} else {
		x := v3 + 199
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, v29, C.int(x), C.int(v4+115))
		x += int32(v27) + 4
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawStringWrap_43FAF0(font84, v30, C.int(x), C.int(v4+115), C.int(v8-x), 0)
	}

	drawDr(v3+133, v4+192, C.dword_5d4594_832504)
	v34.field_0 = C.int(v3 + 157)
	v34.field_4 = C.int(v4 + 156)
	v9 := loadStr286("GeneralPrint:QuestSplash4a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 862)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(font84, v9, v34.field_0, v34.field_4)
	C.nox_xxx_drawGetStringSize_43F840(font84, v9, &v27, nil, 0)
	v34.field_0 += v27 + 4
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v10 := loadStr286("GeneralPrint:QuestSplash4b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 869)
	C.nox_xxx_drawStringWrap_43FAF0(font84, v10, v34.field_0, v34.field_4, C.int(v4-int32(v34.field_0)+630), 0)

	drawDr(v3+525, v4+222, C.dword_5d4594_832500)
	v29 = loadStr286("GeneralPrint:QuestSplash7a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 879)
	C.nox_xxx_drawGetStringSize_43F840(font84, v29, &v27, nil, 0)
	v30 = loadStr286("GeneralPrint:QuestSplash7b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 881)
	C.nox_xxx_drawGetStringSize_43F840(font84, v30, &v28, nil, 0)
	v11 := v3 + 500
	if int32(v28)+int32(v27) <= 215 {
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, v29, C.int(v11-int32(v28)-int32(v27)-4), C.int(v4+198))
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawString_43F6E0(font84, v30, C.int(v11-int32(v28)), C.int(v4+198))
	} else {
		x := v3 + 250
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, v29, C.int(x), C.int(v4+198))
		x += int32(v27) + 4
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawStringWrap_43FAF0(font84, v30, C.int(x), C.int(v4+198), C.int(v11-x), 0)
	}

	drawDr(v3+182, v4+262, C.dword_5d4594_832528)
	drawDr(v3+201, v4+251, C.dword_5d4594_832536)
	drawDr(v3+185, v4+234, C.dword_5d4594_832532)
	v34.field_0 = C.int(v3 + 221)
	v34.field_4 = C.int(v4 + 240)
	v12 := loadStr286("GeneralPrint:QuestSplash5a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 942)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(font84, v12, v34.field_0, v34.field_4)
	C.nox_xxx_drawGetStringSize_43F840(font84, v12, &v27, nil, 0)
	v34.field_0 += v27 + 4
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v13 := loadStr286("GeneralPrint:QuestSplash5b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 949)
	C.nox_xxx_drawStringWrap_43FAF0(font84, v13, v34.field_0, v34.field_4, C.int(v3-int32(v34.field_0)+470), 0)

	drawDr(v3+484, v4+278, C.dword_5d4594_832516)
	drawDr(v3+503, v4+303, C.dword_5d4594_832520)
	v29 = loadStr286("GeneralPrint:QuestSplash6a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 964)
	C.nox_xxx_drawGetStringSize_43F840(font84, v29, &v27, nil, 0)
	v30 = loadStr286("GeneralPrint:QuestSplash6b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 966)
	C.nox_xxx_drawGetStringSize_43F840(font84, v30, &v28, nil, 0)
	v14 := v3 + 462
	if int32(v28)+int32(v27) <= 350 {
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, v29, C.int(v14-int32(v28)-int32(v27)-4), C.int(v4+286))
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawString_43F6E0(font84, v30, C.int(v14-int32(v28)), C.int(v4+286))
	} else {
		x := v3 + 113
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, v29, C.int(x), C.int(v4+286))
		x += int32(v27) + 4
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawStringWrap_43FAF0(font84, v30, C.int(x), C.int(v4+286), C.int(v14-x), 0)
	}

	drawDr(v3+186, v4+333, C.dword_5d4594_832512)
	drawDr(v3+219, v4+345, C.dword_5d4594_832508)
	drawDr(v3+220, v4+322, C.dword_5d4594_832524)
	v34.field_0 = C.int(v3 + 241)
	v34.field_4 = C.int(v4 + 330)
	v15 := loadStr286("GeneralPrint:QuestSplash8a", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 1027)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
	C.nox_xxx_drawString_43F6E0(font84, v15, v34.field_0, v34.field_4)
	C.nox_xxx_drawGetStringSize_43F840(font84, v15, &v27, nil, 0)
	v34.field_0 += v27 + 4
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	v16 := loadStr286("GeneralPrint:QuestSplash8b", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 1034)
	C.nox_xxx_drawStringWrap_43FAF0(font84, v16, v34.field_0, v34.field_4, C.int(v3-int32(v34.field_0)+550), 0)

	drawPair := func(ka string, la int, kb string, lb int, yOff int32) {
		sa := loadStr286(ka, `C:\NoxPost\src\client\Gui\GUIBrief.c`, la)
		sb := loadStr286(kb, `C:\NoxPost\src\client\Gui\GUIBrief.c`, lb)
		C.nox_xxx_drawGetStringSize_43F840(font84, sa, &v27, nil, 0)
		C.nox_xxx_drawGetStringSize_43F840(font84, sb, &v28, nil, 0)
		x := v3 - (int32(v27)+int32(v28))/2 + 320
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_orange_2614256))
		C.nox_xxx_drawString_43F6E0(font84, sa, C.int(x), C.int(v4+yOff))
		x += int32(v27) + 4
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawString_43F6E0(font84, sb, C.int(x), C.int(v4+yOff))
	}
	drawPair("GeneralPrint:QuestSplash9a", 1040, "GeneralPrint:QuestSplash9b", 1041, 370)
	drawPair("GeneralPrint:QuestSplash10a", 1055, "GeneralPrint:QuestSplash10b", 1056, 395)
	drawPair("GeneralPrint:QuestSplash11a", 1070, "GeneralPrint:QuestSplash11b", 1071, 420)

	gf := uint32(C.gameFrame())
	result := C.int(gf / 0x1E)
	if (gf % 0x1E) != 0 {
		if *memmap.PtrUint32(0x587000, 123012) != 1 {
			return result
		}
	} else {
		if *memmap.PtrUint32(0x587000, 123012) == 1 {
			*memmap.PtrUint32(0x587000, 123012) = gf % 0x1E
			return 1
		}
		*memmap.PtrUint32(0x587000, 123012) = 1
	}
	v25 := loadStr286("GeneralPrint:QuestSplash12", `C:\NoxPost\src\client\Gui\GUIBrief.c`, 1097)
	C.nox_xxx_drawGetStringSize_43F840(font84, v25, &v27, nil, 0)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	return C.nox_xxx_drawString_43F6E0(fontA2, v25, C.int(v3-int32(v27)/2+320), C.int(v4+450))
}

//export nox_xxx_clientQuestWinScreen_450770
func nox_xxx_clientQuestWinScreen_450770(a1 C.int) C.int {
	a1p := uintptr(uint32(a1))
	C.memset(memmap.PtrOff(0x5D4594, 832364), 0, 0x60)
	*memmap.PtrUint32(0x5D4594, 832356) = uint32(rd286U16(a1p, 2))
	*memmap.PtrUint32(0x5D4594, 831228) = uint32(rd286U16(a1p, 4))
	v1 := C.size_t(0)
	v2Off := uintptr(832368)
	v3p := a1p + 6
	for v2Off < 832464 {
		id := rd286U16(v3p, 0)
		if id != 0 {
			pl := C.nox_common_playerInfoGetByID_417040(C.int(id))
			*memmap.PtrUint32(0x5D4594, v2Off-4) = uint32(uintptr(unsafe.Pointer(pl)))
			*memmap.PtrUint16(0x5D4594, v2Off) = rd286U16(v3p, 8)
			*memmap.PtrUint16(0x5D4594, v2Off+2) = rd286U16(v3p, 2)
			*memmap.PtrUint16(0x5D4594, v2Off+4) = rd286U16(v3p, 4)
			*memmap.PtrUint16(0x5D4594, v2Off+6) = rd286U16(v3p, 6)
			*memmap.PtrUint32(0x5D4594, v2Off+8) = rd286U32(v3p, 10)
			v1++
		}
		v2Off += 16
		v3p += 14
	}
	C.nox_go_qsort_450960_286(memmap.PtrOff(0x5D4594, 832364), v1)
	if C.dword_5d4594_832476 == 0 {
		v4 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wnd_briefing_831232))), 1010)
		font := unsafe.Pointer(uintptr(rd286U32(uintptr(unsafe.Pointer(v4)), 59*4)))
		var w C.int
		for _, it := range []struct {
			key  string
			line int
		}{
			{"GUIBrief.c:GeneratorsDestroyed", 1656},
			{"GUIBrief.c:Kills", 1660},
			{"GUIBrief.c:numSecretsFound", 1664},
			{"GUIBrief.c:TotalScore", 1668},
		} {
			s := loadStr286(it.key, `C:\NoxPost\src\client\Gui\GUIBrief.c`, it.line)
			C.nox_xxx_drawGetStringSize_43F840(font, s, &w, nil, 0)
			if int32(w) > int32(C.dword_5d4594_832476) {
				C.dword_5d4594_832476 = C.uint32_t(w)
			}
		}
		if int32(C.dword_5d4594_832476) > 85 {
			C.dword_5d4594_832476 = 85
		}
	}
	return C.nox_client_lockScreenBriefing_450160(254, 1, 1)
}

//export nox_client_showQuestBriefing2_450980
func nox_client_showQuestBriefing2_450980(a1, a2 C.int) C.int {
	a1p := uintptr(uint32(a1))
	C.dword_5d4594_832480 = 0
	C.nox_client_resetScreenParticles_431510()
	C.nox_xxx_bookHideMB_45ACA0(1)
	C.sub_446780()
	v2 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(a1p + 5)))
	C.sub_450AD0((*C.char)(unsafe.Pointer(v2)))
	if C.strlen((*C.char)(unsafe.Pointer(a1p+37))) != 0 {
		fileC, freeF := alloc.CString(`C:\NoxPost\src\client\Gui\GUIBrief.c`)
		v3 := C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(a1p+37)), nil, (*C.char)(unsafe.Pointer(fileC)), 1714)
		freeF()
		C.sub_450AF0(C.int(uintptr(unsafe.Pointer(v3))))
	} else {
		C.sub_450AF0(C.int(uintptr(memmap.PtrOff(0x5D4594, 832544))))
	}
	C.nox_gui_setQuestStage_450B00(C.int(rd286U16(a1p, 2)))
	if (rd286U8(a1p, 4) & 2) != 0 {
		C.dword_5d4594_832480 = 1
	}
	if a2 != 0 {
		return C.nox_client_lockScreenBriefing_450160(254, 1, 2)
	}
	return a2
}

//export nox_client_showQuestBriefing_450A30
func nox_client_showQuestBriefing_450A30(a1, a2 C.int) C.int {
	a1p := uintptr(uint32(a1))
	C.dword_5d4594_832480 = 0
	C.nox_client_resetScreenParticles_431510()
	C.nox_xxx_bookHideMB_45ACA0(1)
	C.sub_446780()
	v2 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(a1p + 5)))
	C.sub_450AD0((*C.char)(unsafe.Pointer(v2)))
	if C.strlen((*C.char)(unsafe.Pointer(a1p+37))) != 0 {
		fileC, freeF := alloc.CString(`C:\NoxPost\src\client\Gui\GUIBrief.c`)
		v3 := C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(a1p+37)), nil, (*C.char)(unsafe.Pointer(fileC)), 1756)
		freeF()
		C.sub_450AF0(C.int(uintptr(unsafe.Pointer(v3))))
	} else {
		C.sub_450AF0(C.int(uintptr(memmap.PtrOff(0x5D4594, 832548))))
	}
	C.nox_gui_setQuestStage_450B00(C.int(rd286U16(a1p, 2)))
	if a2 != 0 {
		return C.nox_client_lockScreenBriefing_450160(254, 1, 4)
	}
	return a2
}

// ============================================================
// client__gui__guispell.c
// ============================================================

//export nox_xxx_spellPutInBox_45DEB0
func nox_xxx_spellPutInBox_45DEB0(a1 *C.int, a2, a3, a4 C.int) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	v4 := C.nox_xxx_spellBoxPointToWnd_45DE60(C.int(a1p), a3, a4)
	if v4 >= 0 {
		if unsafe.Pointer(a1) != memmap.PtrOff(0x5D4594, 1047940) {
			C.nox_xxx_spellKeyPackSetSpell_45DC40(C.int(a1p), a2, v4)
			return 1
		}
		var v5 *C.wchar2_t
		if bool(C.nox_xxx_spellCanUseInTrap_424BF0(a2)) {
			v6 := uintptr(rd286U32(a1p, 51*4))
			dup := false
			for v7 := uintptr(0); v7 < 3; v7++ {
				if rd286U32(v6, v7*8) == uint32(a2) {
					dup = true
					break
				}
			}
			if !dup {
				C.nox_xxx_spellKeyPackSetSpell_45DC40(C.int(a1p), a2, v4)
				return 1
			}
			v5 = loadStr286("OneSpellPerTrap", `C:\NoxPost\src\Client\Gui\guispell.c`, 504)
		} else {
			v5 = loadStr286("RestrictedTrapSpell", `C:\NoxPost\src\Client\Gui\guispell.c`, 496)
		}
		C.nox_xxx_printCentered_445490(v5)
		C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
	}
	return 0
}

//export nox_client_buildTrap_45E040
func nox_client_buildTrap_45E040() {
	v0 := uintptr(*memmap.PtrUint32(0x5D4594, 1048144))
	hasAny := false
	for i := uintptr(0); i < 3; i++ {
		if rd286U32(v0, i*8) != 0 {
			hasAny = true
			break
		}
	}
	if !hasAny {
		if C.dword_8531A0_2576 != 0 && rd286U32(uintptr(C.dword_8531A0_2576), 3832) != 0 {
			v5 := loadStr286("TrapError", `C:\NoxPost\src\Client\Gui\guispell.c`, 1145)
			C.nox_xxx_printCentered_445490(v5)
			C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
		}
		return
	}
	*memmap.PtrUint8(0x5D4594, 1049488) = 0
	spells, freeV9 := alloc.New([5]uint32{})
	defer freeV9()

	v2 := uintptr(0)
	for i := uintptr(0); i < 3; i++ {
		if val := rd286U32(v0, i*8); val != 0 {
			spells[v2] = val
			v2++
		}
	}
	if v2 < 5 {
		v8 := C.char(*memmap.PtrUint8(0x5D4594, 1047924))
		spells[v2] = 34
		C.nox_xxx_clientSendSpell_45DB20((*C.char)(unsafe.Pointer(spells)), C.int(v2+1), v8)
		*memmap.PtrUint32(0x5D4594, 1047916) = 0
		*memmap.PtrUint32(0x5D4594, 1049480) = 0
	}
}

//export nox_xxx_quickBarCreate_45E190
func nox_xxx_quickBarCreate_45E190() C.int {
	*memmap.PtrUint32(0x5D4594, 1047916) = 0
	*memmap.PtrUint8(0x5D4594, 1047920) = 0
	C.sub_416170(5)
	*memmap.PtrUint32(0x5D4594, 1047924) = 0
	*memmap.PtrUint32(0x5D4594, 1047928) = 0
	*memmap.PtrUint32(0x5D4594, 1049480) = 0
	*memmap.PtrUint8(0x5D4594, 1049488) = 0
	v68 := C.nox_xxx_guiFontHeightMB_43F320(nil)
	C.dword_5d4594_1047548 = C.uint32_t((C.nox_win_width - 320) / 2)
	C.dword_5d4594_1047552 = C.uint32_t(C.nox_win_height - 74)
	smallCS, freeSmall := alloc.CString("small")
	*memmap.PtrUint32(0x5D4594, 1049684) = uint32(uintptr(C.nox_xxx_guiFontPtrByName_43F360((*C.char)(unsafe.Pointer(smallCS)))))
	freeSmall()
	*memmap.PtrUint32(0x587000, 133656) = uint32(C.dword_5d4594_1047548)
	v1 := int32(C.dword_5d4594_1047548) + 69
	*memmap.PtrUint32(0x587000, 133660) = uint32(C.dword_5d4594_1047552) - 17
	v2 := int32(C.dword_5d4594_1047552) + 32
	*memmap.PtrUint32(0x587000, 133664) = uint32(C.dword_5d4594_1047548) + 320
	*memmap.PtrUint32(0x587000, 133668) = uint32(C.nox_win_height)
	if C.dword_8531A0_2576 == 0 {
		return 0
	}
	plCls := rd286U8(uintptr(C.dword_8531A0_2576), 2251)
	if plCls != 0 {
		C.nox_go_qb_init_war_286(C.int(uintptr(C.nox_xxx_aClosewoodengat_587000_133480)), C.int(v1), C.int(v2), 5, 0)
	} else {
		C.nox_go_qb_init_fn_286(C.int(uintptr(C.nox_xxx_aClosewoodengat_587000_133480)), C.int(v1), C.int(v2), 5, 0)
	}
	for off := uintptr(1048964); off >= 1048196; off -= 256 {
		v2 -= 60
		v4 := uintptr(memmap.PtrOff(0x5D4594, off))
		C.nox_go_qb_init_war_286(C.int(v4), C.int(v1), C.int(v2), 5, 0)
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(rd286U32(v4, 52*4)))), 1)
		wr286U8(v4, 200, 0)
		wr286U32(v4, 51*4, uint32(v4))
		if off == 1048196 {
			break
		}
	}
	if plCls != 0 {
		w504 := C.nox_window_new(nil, 1160, C.int(C.dword_5d4594_1047548)+260, C.int(C.dword_5d4594_1047552), 45, 66, nil)
		C.dword_5d4594_1049504 = C.uint32_t(uintptr(unsafe.Pointer(w504)))
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(C.dword_5d4594_1049504), -263, 0)
		C.dword_5d4594_1049536 = C.uint32_t(C.nox_win_height - 74)
		C.nox_go_set_wproc_45F8D0_286(C.int(C.dword_5d4594_1049504))
		w520 := C.nox_window_new(w504, 1032, 9, 33, 32, 32, nil)
		C.dword_5d4594_1049520 = C.uint32_t(uintptr(unsafe.Pointer(w520)))
		C.nox_go_set_all_trapbtn_286(C.dword_5d4594_1049520)
		w500 := C.nox_window_new(w504, 1160, 0, 19, 12, 12, nil)
		C.dword_5d4594_1049500 = C.uint32_t(uintptr(unsafe.Pointer(w500)))
		C.nox_go_set_wproc_45FB90_286(C.int(C.dword_5d4594_1049500))
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(C.dword_5d4594_1049500), -265, -23)
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049500), loadImg286("QuickBarTrapButton"))
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049500), loadImg286("QuickBarTrapButtonLit"))
	} else {
		w504 := C.nox_window_new(nil, 1672, C.int(C.dword_5d4594_1047548)+260, C.int(C.dword_5d4594_1047552), 45, 66, nil)
		C.dword_5d4594_1049504 = C.uint32_t(uintptr(unsafe.Pointer(w504)))
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(C.dword_5d4594_1049504), -263, 0)
		C.dword_5d4594_1049536 = C.uint32_t(C.nox_win_height - 74)
		C.nox_go_set_wproc_45F8D0_286(C.int(C.dword_5d4594_1049504))
	}
	noTrap := (C.dword_8531A0_2576 == 0 || rd286U32(uintptr(C.dword_8531A0_2576), 3832) == 0) &&
		(!bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) ||
			C.nox_xxx_isQuest_4D6F50() != 0 || C.sub_4D6F70() != 0)
	if plCls == 1 {
		if noTrap {
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarWarriorRight"))
			C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarWarriorRight"))
			C.nox_xxx_wndClearFlag_46AD80(C.int(C.dword_5d4594_1049520), 8)
			C.nox_xxx_wndClearFlag_46AD80(C.int(C.dword_5d4594_1049500), 8)
			C.nox_go_set_drawfn_45EF30_286(C.int(C.dword_5d4594_1049500))
		} else {
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarTrap"))
			C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarTrapHit"))
			C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049520)+36)), loadStr286("ToolTipLayTrap", `C:\NoxPost\src\Client\Gui\guispell.c`, 1805))
			C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049520), 8)
			C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049500)+36)), loadStr286("ToolTipTrapConstruct", `C:\NoxPost\src\Client\Gui\guispell.c`, 1808))
			C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049500), 8)
		}
	} else if plCls == 2 {
		if noTrap {
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarWarriorRight"))
			C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarWarriorRight"))
			C.nox_xxx_wndClearFlag_46AD80(C.int(C.dword_5d4594_1049520), 8)
			C.nox_xxx_wndClearFlag_46AD80(C.int(C.dword_5d4594_1049500), 8)
			C.nox_go_set_drawfn_45EF30_286(C.int(C.dword_5d4594_1049500))
		} else {
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarBomber"))
			C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarBomberHit"))
			C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049520)+36)), loadStr286("ToolTipSummonBomber", `C:\NoxPost\src\Client\Gui\guispell.c`, 1838))
			C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049520), 8)
			C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049500)+36)), loadStr286("ToolTipTrapConstruct", `C:\NoxPost\src\Client\Gui\guispell.c`, 1841))
			C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049500), 8)
		}
	} else if plCls == 0 {
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarWarriorRight"))
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarWarriorRight"))
	}

	if plCls != 0 {
		C.nox_go_qb_init_war_286(C.int(uintptr(memmap.PtrOff(0x5D4594, 1047940))), C.int(C.dword_5d4594_1047548)+122, C.int(C.dword_5d4594_1047552)-17, 3, 21)
		wTray := C.int(*memmap.PtrInt32(0x5D4594, 1048148))
		wTrayPtr := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(wTray))))
		C.nox_xxx_wndSetIcon_46AE60(wTray, loadImg286("QuickBarTrapTray"))
		C.nox_xxx_wndSetOffsetMB_46AE40(wTray, -40, -20)
		*memmap.PtrUint8(0x5D4594, 1048192) |= 1
		C.nox_window_set_hidden(wTrayPtr, 1)
		C.dword_5d4594_1049484 = 0
		v23 := C.nox_window_new(wTrayPtr, 1032, 20, -7, 110, v68, nil)
		C.nox_go_set_all_45FAC0_286(v23)
		v24 := C.nox_window_new(wTrayPtr, 1032, 15, 12, 10, 14, nil)
		C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v24))), 0)
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(uintptr(unsafe.Pointer(v24))), loadImg286("QuickBarTrapTrayUpLit"))
		C.nox_go_set_all_updown_286(v24)
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(v24))), -55, -32)
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(unsafe.Pointer(v24))+36)), loadStr286("ToolTipPrevTrap", `C:\NoxPost\src\Client\Gui\guispell.c`, 1883))
		wr286U32(uintptr(unsafe.Pointer(v24)), 92*4, 3)

		v27 := C.nox_window_new(wTrayPtr, 1032, 15, 32, 10, 14, nil)
		C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v27))), 0)
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(uintptr(unsafe.Pointer(v27))), loadImg286("QuickBarTrapTrayDownLit"))
		C.nox_go_set_all_updown_286(v27)
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(v27))), -55, -52)
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(unsafe.Pointer(v27))+36)), loadStr286("ToolTipNextTrap", `C:\NoxPost\src\Client\Gui\guispell.c`, 1892))
		wr286U32(uintptr(unsafe.Pointer(v27)), 92*4, 4)

		w508 := C.nox_window_new(nil, 1032, C.int(C.dword_5d4594_1047548)-1, C.int(C.dword_5d4594_1047552)+26, 61, 48, nil)
		C.dword_5d4594_1049508 = C.uint32_t(uintptr(unsafe.Pointer(w508)))
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(C.dword_5d4594_1049508), 1, -26)
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049508), loadImg286("QuickBarSpellSetBase"))
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049508), loadImg286("QuickBarSpellSetBase"))
		wr286U32(uintptr(C.dword_5d4594_1049508), 368, 5)
		C.nox_go_set_all_45F8D0_updown_286(C.dword_5d4594_1049508)
	} else {
		w508 := C.nox_window_new(nil, 1032, C.int(C.dword_5d4594_1047548)-1, C.int(C.dword_5d4594_1047552)+26, 61, 48, nil)
		C.dword_5d4594_1049508 = C.uint32_t(uintptr(unsafe.Pointer(w508)))
		C.nox_xxx_wndSetOffsetMB_46AE40(C.int(C.dword_5d4594_1049508), 1, -26)
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049508), loadImg286("QuickBarWarriorLeft"))
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049508), loadImg286("QuickBarWarriorLeft"))
		C.nox_go_set_all_45F8D0_updown_286(C.dword_5d4594_1049508)
	}
	w508Ptr := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1049508)))
	w524 := C.nox_window_new(w508Ptr, 1160, 0, 9, 29, 30, nil)
	C.dword_5d4594_1049524 = C.uint32_t(uintptr(unsafe.Pointer(w524)))
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049524), loadImg286("SpellbookButton"))
	C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049524), loadImg286("SpellbookButtonLit"))
	w528 := C.nox_window_new(w524, 1064, 1, 2, 28, 28, nil)
	*memmap.PtrUint32(0x5D4594, 1049528) = uint32(uintptr(unsafe.Pointer(w528)))
	C.nox_go_set_all_bookbtn_286(C.uint32_t(*memmap.PtrUint32(0x5D4594, 1049528)))
	C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1049528))+36)), loadStr286("OpenSpellBookTT", `C:\NoxPost\src\Client\Gui\guispell.c`, 1931))

	if plCls != 0 {
		mkArrow := func(x, y, w, h, ox, oy C.int, img, tt string, line int, tag uint32) {
			wn := C.nox_window_new(w508Ptr, 1032, x, y, w, h, nil)
			C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(wn))), ox, oy)
			C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(wn))), 0)
			C.nox_xxx_wndSetIconLit_46AEA0(C.int(uintptr(unsafe.Pointer(wn))), loadImg286(img))
			C.nox_go_set_all_updown_286(wn)
			wr286U32(uintptr(unsafe.Pointer(wn)), 92*4, tag)
			C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(unsafe.Pointer(wn))+36)), loadStr286(tt, `C:\NoxPost\src\Client\Gui\guispell.c`, line))
		}
		mkArrow(30, 0, 15, 19, -29, -26, "QuickBarSpellSetUpLit", "ToolTipPrevSpellSet", 1943, 0)
		mkArrow(30, 29, 15, 19, -29, -55, "QuickBarSpellSetDownLit", "ToolTipNextSpellSet", 1953, 1)
		mkArrow(48, 16, 13, 17, -47, -42, "QuickBarSpellSetMaxLit", "ToolTipAllSpellSets", 1963, 2)

		w516 := C.nox_window_new(nil, 1032, 0, 0, 1, 1, nil)
		C.dword_5d4594_1049516 = C.uint32_t(uintptr(unsafe.Pointer(w516)))
		C.nox_go_set_all_45EF40_286(C.dword_5d4594_1049516)
		w512 := C.nox_window_new(nil, 1152, C.int(C.dword_5d4594_1047548), C.int(C.dword_5d4594_1047552), 2, 2, nil)
		C.dword_5d4594_1049512 = C.uint32_t(uintptr(unsafe.Pointer(w512)))
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049512), loadImg286("QuickBarTitle"))
		v47 := C.nox_window_new(w512, 8, 115, 6, 101, 14, nil)
		C.nox_go_set_all_45F9B0_286(v47)
	}

	v72, freeV72 := alloc.New([32]byte{})
	defer freeV72()
	fmtNug, freeFN := alloc.CString("QuickBarNugget%d")
	defer freeFN()
	fmtWarNug, freeFWN := alloc.CString("QuickBarWarriorNugget%d")
	defer freeFWN()

	for v64 := uint16(0); v64 < 5; v64++ {
		v0 := int32(0)
		v65 := int32(0)
		v48 := uintptr(v64) << 8
		v49 := uintptr(*memmap.PtrUint32(0x5D4594, 1048404+v48))
		v71 := uintptr(memmap.PtrOff(0x5D4594, 1048196+v48))
		v50Off := uintptr(1048428 + v48)
		v51 := int32(rd286U32(v49, 16)) + 10
		v52 := int32(rd286U32(v49, 20)) + 5
		for k := uintptr(0); k < 5; k++ {
			v53 := C.nox_window_new(nil, 1160, C.int(v51), C.int(v52), 30, 10, nil)
			if plCls != 0 {
				nox_go_sprintf_nugget_286((*C.char)(unsafe.Pointer(&v72[0])), (*C.char)(unsafe.Pointer(fmtNug)), C.int(v0+1))
				v54 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(&v72[0])))
				C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v53))), C.int(uintptr(unsafe.Pointer(v54))))
				slen := uintptr(C.strlen((*C.char)(unsafe.Pointer(&v72[0]))))
				wr286U32(uintptr(unsafe.Pointer(v72)), slen, *memmap.PtrUint32(0x587000, 134996))
				v55 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(&v72[0])))
				C.nox_xxx_wndSetIconLit_46AEA0(C.int(uintptr(unsafe.Pointer(v53))), C.int(uintptr(unsafe.Pointer(v55))))
			} else {
				nox_go_sprintf_nugget_286((*C.char)(unsafe.Pointer(&v72[0])), (*C.char)(unsafe.Pointer(fmtWarNug)), C.int(v0+1))
				v56 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(&v72[0])))
				C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v53))), C.int(uintptr(unsafe.Pointer(v56))))
				v57 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(&v72[0])))
				C.nox_xxx_wndSetIconLit_46AEA0(C.int(uintptr(unsafe.Pointer(v53))), C.int(uintptr(unsafe.Pointer(v57))))
			}
			C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(v53))), C.int(-70-v65), -23)
			C.nox_go_set_all_45F8D0_only_286(v53)
			*memmap.PtrUint32(0x5D4594, v50Off+4*k) = uint32(uintptr(unsafe.Pointer(v53)))
			C.nox_xxx_updateSpellIconDir_45DE10(C.int(v0), C.int(v71))
			if plCls != 0 {
				v58 := C.nox_window_new(v53, 1032, 12, 0, 10, 10, nil)
				C.nox_go_set_all_45F520_286(v58)
				wr286U32(uintptr(unsafe.Pointer(v58)), 92*4, uint32(v0)|(uint32(v64)<<16))
			}
			if v64 == 4 {
				parent59 := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1049452+4*k))))
				v59 := C.nox_window_new(parent59, 1032, 13, 39, 10, 10, nil)
				C.nox_go_set_all_45F5D0_286(v59)
				wr286U32(uintptr(unsafe.Pointer(v59)), 92*4, uint32(v0))
				v0++
			} else {
				C.nox_window_set_hidden(v53, 1)
			}
			v60 := int32(*memmap.PtrUint32(0x587000, 133488+4*k))
			v51 += v60
			v65 += v60
		}
	}
	if plCls == 0 {
		for j := uintptr(0); j < 120; j += 24 {
			*memmap.PtrUint32(0x5D4594, 1047764+24+j) = *memmap.PtrUint32(0x587000, 133536+j)
			*memmap.PtrUint32(0x5D4594, 1047764+24+4+j) = *memmap.PtrUint32(0x587000, 133536+4+j)
			*memmap.PtrUint32(0x5D4594, 1047764+24+8+j) = *memmap.PtrUint32(0x587000, 133536+8+j)
			*memmap.PtrUint32(0x5D4594, 1047764+24+12+j) = *memmap.PtrUint32(0x587000, 133536+12+j)
			*memmap.PtrUint32(0x5D4594, 1047764+24+16+j) = *memmap.PtrUint32(0x587000, 133536+16+j)
			*memmap.PtrUint32(0x5D4594, 1047764+24+20+j) = 0
		}
	}
	C.nox_xxx_clientUpdateButtonRow_45E110(0)
	return 1
}

//export nox_xxx_quickbarButtonBook_45F3F0
func nox_xxx_quickbarButtonBook_45F3F0() C.int {
	var v0 *C.wchar2_t
	if C.sub_45CFC0() != 0 {
		v0 = loadStr286("CloseSpellbookTT", `C:\NoxPost\src\Client\Gui\guispell.c`, 901)
	} else {
		v0 = loadStr286("OpenSpellbookTT", `C:\NoxPost\src\Client\Gui\guispell.c`, 905)
	}
	C.nox_xxx_cursorSetTooltip_4776B0(v0)
	return 1
}

//export sub_45F480
func sub_45F480(a1 C.int) C.int {
	tag := rd286U32(uintptr(uint32(a1)), 368)
	var v1 *C.wchar2_t
	if C.sub_45F500(C.int(uint16(tag)), C.int(uintptr(memmap.PtrOff(0x5D4594, 1048196+256*uintptr(uint16(tag>>16)))))) != 0 {
		v1 = loadStr286("ToolTipCastOnMe", `C:\NoxPost\src\Client\Gui\guispell.c`, 941)
	} else {
		v1 = loadStr286("ToolTipCastAtOther", `C:\NoxPost\src\Client\Gui\guispell.c`, 945)
	}
	C.nox_xxx_cursorSetTooltip_4776B0(v1)
	return 1
}

//export sub_45F9B0
func sub_45F9B0(a1 *C.uint32_t) C.int {
	if *memmap.PtrUint32(0x5D4594, 1049476) == 0 {
		var v6u, yTopu C.uint
		var v7, v8, v9, v10 C.int
		w := (*C.nox_window)(unsafe.Pointer(a1))
		C.nox_client_wndGetPosition_46AA60(w, &v6u, &yTopu)
		C.nox_window_get_size(w, &v7, &v9)
		v5 := int32(rd286U8(uintptr(C.nox_xxx_aClosewoodengat_587000_133480), 200)) + 1
		v2 := loadStr286("SpellSet", `C:\NoxPost\src\Client\Gui\guispell.c`, 1276)
		v11, freeV11 := alloc.New([32]uint16{})
		defer freeV11()
		nox_go_swprintf_fmt_int_286((*C.wchar2_t)(unsafe.Pointer(&v11[0])), v2, C.int(v5))
		C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(&v11[0])), &v8, &v10, 0)
		y := int32(yTopu) - int32(C.nox_xxx_guiFontHeightMB_43F320(nil)) +
			int32(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1049684))))) + 1
		x := int32(v6u) + (int32(v7)-int32(v8))/2
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawSetColor_4343E0(C.int(*memmap.PtrInt32(0x852978, 4)))
		C.nox_draw_drawStringHL_43F730(nil, (*C.wchar2_t)(unsafe.Pointer(&v11[0])), C.int(x), C.int(y))
	}
	return 1
}

//export nox_xxx_quickbarDraw_45FAC0
func nox_xxx_quickbarDraw_45FAC0(a1 *C.uint32_t) C.int {
	var xLeftu, v7u C.uint
	var v5, v6, v8 C.int
	w := (*C.nox_window)(unsafe.Pointer(a1))
	C.nox_client_wndGetPosition_46AA60(w, &xLeftu, &v7u)
	C.nox_window_get_size(w, &v5, &v8)
	v4 := int32(*memmap.PtrUint8(0x5D4594, 1048140)) + 1
	v2 := loadStr286("TrapSet", `C:\NoxPost\src\Client\Gui\guispell.c`, 1299)
	v9, freeV9 := alloc.New([32]uint16{})
	defer freeV9()
	nox_go_swprintf_fmt_int_286((*C.wchar2_t)(unsafe.Pointer(&v9[0])), v2, C.int(v4))
	C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(&v9[0])), &v6, nil, 0)
	x := int32(xLeftu) + (int32(v5)-int32(v6))/2
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
	C.nox_xxx_drawSetColor_4343E0(C.int(*memmap.PtrInt32(0x852978, 4)))
	C.nox_draw_drawStringHL_43F730(nil, (*C.wchar2_t)(unsafe.Pointer(&v9[0])), C.int(x), C.int(v7u))
	return 1
}

//export nox_xxx_quickBarDrawFn_45FBD0
func nox_xxx_quickBarDrawFn_45FBD0(yTop C.int) C.int {
	v1 := uintptr(uint32(yTop))
	v3 := uintptr(rd286U32(v1, 368)) + 212
	v2 := uintptr(0)
	for v2 < 5 {
		if uint32(yTop) == rd286U32(v3, v2*4) {
			break
		}
		v2++
	}
	if v2 == 5 {
		return 0
	}
	var xLeftu, yTopu C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(v1)), &xLeftu, &yTopu)
	xLeft, yT := C.int(xLeftu), C.int(yTopu)
	v5 := C.nox_xxx_guiFontHeightMB_43F320(nil)
	v6 := uintptr(rd286U32(uintptr(C.nox_xxx_aClosewoodengat_587000_133480), 204))
	v8 := int32(rd286U32(v6, 8*v2))
	if v8 != 0 {
		var v9 *C.nox_video_bag_image_t
		v19 := false
		if uint32(C.gameFrame()) <= 10 || uint32(v2) != *memmap.PtrUint32(0x587000, 133484) ||
			uint32(C.gameFrame())-*memmap.PtrUint32(0x5D4594, 1049540) >= 10 {
			v9 = C.nox_xxx_spellGetAbilityIcon_425310(C.int(v8), 0)
		} else {
			v9 = C.nox_xxx_spellGetAbilityIcon_425310(C.int(v8), 1)
			v19 = true
		}
		v10 := C.nox_xxx_abilityGetName_0_425260(C.int(v8))
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(v1+36)), v10)
		if v9 != nil {
			C.nox_client_drawImageAt_47D2C0(v9, xLeft, yT)
		} else {
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			line := 1401
			if *memmap.PtrUint32(0x5D4594, 1047764+12+uintptr(24*v8)) != 0 {
				line = 1388
			}
			v11 := loadStr286("NoIcon", `C:\NoxPost\src\Client\Gui\guispell.c`, line)
			C.nox_xxx_drawString_43F6E0(nil, v11, xLeft+6, yT+v5+2)
		}
		v13 := uintptr(24 * v8)
		if *memmap.PtrUint32(0x5D4594, 1047764+12+v13) != 0 ||
			*memmap.PtrUint32(0x5D4594, 1047764+8+v13) == 0 ||
			C.nox_xxx_playerAnimCheck_4372B0() != 0 {
			v14 := uint32(C.nox_xxx_abilityCooldown_4252D0(C.int(v8)))
			fps := uint32(C.gameFPS())
			if fps != 0 && v14/fps != 0 && !v19 {
				h := int32(34) - int32((uint32(C.gameFrame())-*memmap.PtrUint32(0x5D4594, 1047764+20+v13))/(v14/fps))
				C.nox_client_drawRectFilledAlpha_49CF10(xLeft, yT, 34, C.int(h))
			}
		}
	}
	return 1
}

//export nox_xxx_quickBarWarriorDraw_45FDE0
func nox_xxx_quickBarWarriorDraw_45FDE0(yTop C.int) C.int {
	v1 := uintptr(uint32(yTop))
	v3 := uintptr(rd286U32(v1, 368))
	v4 := uintptr(rd286U32(v3, 51*4))
	v5 := v3 + 212
	v2 := uintptr(0)
	for v2 < 5 {
		if uint32(yTop) == rd286U32(v5, v2*4) {
			break
		}
		v2++
	}
	if v2 == 5 {
		return 0
	}
	var xLeftu, yTopu C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(v1)), &xLeftu, &yTopu)
	xLeft, yT := C.int(xLeftu), C.int(yTopu)
	spID := int32(rd286U32(v4, 8*v2))
	if spID != 0 {
		var v9 unsafe.Pointer
		if uint32(C.gameFrame()) <= 10 || uint32(v2) != *memmap.PtrUint32(0x587000, 133484) ||
			uint32(C.gameFrame())-*memmap.PtrUint32(0x5D4594, 1049540) >= 10 {
			v9 = C.nox_xxx_spellIcon_424A90(C.int(spID))
		} else {
			v9 = C.nox_xxx_spellIconHighlight_424AB0(C.int(spID))
		}
		v10 := *memmap.PtrUint8(0x5D4594, 1049544+uintptr(spID))
		if int8(v10) > 0 {
			*memmap.PtrUint8(0x5D4594, 1049544+uintptr(spID)) = v10 - 1
		}
		v11 := C.nox_xxx_spellTitle_424930(C.int(spID))
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(v1+36)), v11)
		if v9 != nil {
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v9), xLeft, yT)
		} else {
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			v17 := C.nox_xxx_guiFontHeightMB_43F320(nil) + yT + 2
			v12 := loadStr286("NoIcon", `C:\NoxPost\src\Client\Gui\guispell.c`, 1491)
			C.nox_xxx_drawString_43F6E0(nil, v12, xLeft+6, v17)
		}
		v13 := int32(C.nox_xxx_cliGetMana_470DD0())
		v14 := int32(C.nox_xxx_spellManaCost_4249A0(C.int(spID), 1))
		if unsafe.Pointer(v3) == memmap.PtrOff(0x5D4594, 1047940) && v2 > 0 {
			for k := uintptr(0); k < v2; k++ {
				if prevSp := int32(rd286U32(v4, 8*k)); prevSp != 0 {
					v13 -= int32(C.nox_xxx_spellManaCost_4249A0(C.int(prevSp), 2))
				}
			}
		}
		if !bool(C.nox_xxx_spellIsEnabled_424B70(C.int(spID))) ||
			C.nox_xxx_playerAnimCheck_4372B0() != 0 ||
			bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x852978, 8)))), 29)) {
			C.nox_client_drawRectFilledAlpha_49CF10(xLeft, yT, 30, 30)
			return 1
		}
		if v13 < v14 && v14 != 0 {
			C.nox_client_drawRectFilledAlpha_49CF10(xLeft, yT, 30, C.int(30*(v14-v13)/v14))
			return 1
		}
	} else {
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(v1+36)), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1049716)))
	}
	return 1
}

//export sub_460070
func sub_460070() C.int {
	if C.dword_8531A0_2576 == 0 {
		return 0
	}
	cls := rd286U8(uintptr(C.dword_8531A0_2576), 2251)
	if cls == 1 {
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarTrap"))
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarTrapHit"))
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049520)+36)), loadStr286("ToolTipLayTrap", `C:\NoxPost\src\Client\Gui\guispell.c`, 1544))
		C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049520), 8)
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049500)+36)), loadStr286("ToolTipTrapConstruct", `C:\NoxPost\src\Client\Gui\guispell.c`, 1547))
		C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049500), 8)
		return C.nox_go_set_drawfn_null_286(C.int(C.dword_5d4594_1049500))
	}
	if cls == 2 {
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarBomber"))
		C.nox_xxx_wndSetIconLit_46AEA0(C.int(C.dword_5d4594_1049504), loadImg286("QuickBarBomberHit"))
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049520)+36)), loadStr286("ToolTipSummonBomber", `C:\NoxPost\src\Client\Gui\guispell.c`, 1559))
		C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049520), 8)
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1049500)+36)), loadStr286("ToolTipTrapConstruct", `C:\NoxPost\src\Client\Gui\guispell.c`, 1562))
		C.nox_xxx_wnd_46AD60(C.int(C.dword_5d4594_1049500), 8)
		return C.nox_go_set_drawfn_null_286(C.int(C.dword_5d4594_1049500))
	}
	return C.int(int32(cls) - 2)
}

//export nox_xxx_quickbarAddTrap_460EC0
func nox_xxx_quickbarAddTrap_460EC0(a1 C.int) *C.uint32_t {
	if a1 == 0 {
		return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(sub_460070()))))
	}
	result := (*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1049500)))
	if (rd286U8(uintptr(C.dword_5d4594_1049500), 4) & 8) == 0 {
		C.dword_5d4594_1049536 = C.uint32_t(C.nox_win_height + 1)
		baseX := int32(rd286U32(uintptr(C.dword_5d4594_1049504), 16)) + 10
		baseY := int32(rd286U32(uintptr(C.dword_5d4594_1049504), 20)) + 10
		for v2 := 50; v2 > 0; v2-- {
			v8 := C.char(nox_common_randomIntMinMax_415FF0(4, 6, nil, 2732))
			v7 := C.char(nox_common_randomIntMinMax_415FF0(3, 6, nil, 2731))
			v6 := C.int(nox_common_randomIntMinMax_415FF0(-20, -5, nil, 2729))
			v5 := C.int(nox_common_randomIntMinMax_415FF0(-5, 5, nil, 2728))
			v4 := C.int(nox_common_randomIntMinMax_415FF0(0, 20, nil, 2727)) + C.int(baseY)
			v3 := C.int(nox_common_randomIntMinMax_415FF0(0, 20, nil, 2726))
			result = (*C.uint32_t)(unsafe.Pointer(C.nox_client_newScreenParticle_431540(0, v3+C.int(baseX), v4, v5, v6, 1, v7, v8, 2, 1)))
		}
	}
	return result
}

func nox_go_sprintf_chap_286(dst *C.char, fmt *C.char, s C.uint32_t, i C.int) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), s, i)
}

func nox_go_sprintf_nugget_286(dst *C.char, fmt *C.char, i C.int) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), i)
}

func nox_go_swprintf_dash_286(dst *C.wchar2_t, a *C.wchar2_t, b *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s - %s", a, b)
}

func nox_go_swprintf_rank_name_286(dst *C.wchar2_t, idx C.int, namePtr C.uint32_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%d) %s", idx, namePtr)
}

func nox_go_swprintf_space_d_286(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), " %d", v)
}

func nox_go_swprintf_fmt_int_286(dst *C.wchar2_t, fmt *C.wchar2_t, v C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), v)
}

func nox_go_swprintf_fmt_0_286(dst *C.wchar2_t, fmt *C.wchar2_t) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt))
}
