package legacy

/*
#include <string.h>
#include "defs.h"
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
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__audio__audevent.h"
#include "client__drawable__drawable.h"
#include "client__gui__guibook.h"
#include "client__gui__guibrief.h"
#include "client__gui__guisave.h"
#include "client__gui__window.h"
#include "client__video__draw_common.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_832480;
extern uint32_t dword_5d4594_832484;
extern uint32_t dword_5d4594_832492;
extern uint32_t dword_5d4594_832496;
extern uint32_t dword_5d4594_832500;
extern uint32_t dword_5d4594_832504;
extern uint32_t dword_5d4594_832508;
extern uint32_t dword_5d4594_832512;
extern uint32_t dword_5d4594_832516;
extern uint32_t dword_5d4594_832520;
extern uint32_t dword_5d4594_832524;
extern uint32_t dword_5d4594_832528;
extern uint32_t dword_5d4594_832532;
extern uint32_t dword_5d4594_832536;

extern uint32_t dword_5d4594_831220;
extern uint32_t dword_5d4594_831224;
extern uint32_t nox_wnd_briefing_831232;
extern uint32_t dword_5d4594_831240;
extern uint32_t dword_5d4594_831244;
extern uint32_t dword_5d4594_831256;
extern uint32_t dword_5d4594_831260;
extern uint32_t dword_5d4594_831276;

extern uint32_t dword_5d4594_1045420;
extern uint32_t dword_5d4594_1045424;
extern uint32_t dword_5d4594_1045428;
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_5d4594_1045436;
extern uint32_t dword_587000_126996;
extern void* dword_587000_127004;

extern unsigned int nox_gameDisableMapDraw_5d4594_2650672;
extern uint32_t nox_color_black_2650656;
extern int nox_win_width;
extern int nox_win_height;

int nox_client_getBriefDuration();

static inline uint32_t* g320_new_window(int a1, int a2, int a3, int a4, int a5, int a6) {
	return (uint32_t*)nox_window_new((nox_window*)a1, a2, a3, a4, a5, a6, nox_xxx_wndProc_44E6E0);
}
static inline void g320_set_brief_proc(int win) {
	nox_xxx_wndSetWindowProc_46B300(win, nox_client_wndQuestBriefProc_44E630);
}
static inline void g320_set_draw_44E6F0(int win) {
	nox_xxx_wndSetDrawFn_46B340(win, sub_44E6F0);
}
static inline void g320_set_draw_44E8D0(int win) {
	nox_xxx_wndSetDrawFn_46B340(win, sub_44E8D0);
}
static inline void g320_fade_in_44E320(int dur) {
	nox_video_fadeInScreen_44DAB0(dur, 1, sub_44E320);
}
static inline void g320_fade_out_gmcap(int dur) {
	nox_video_fadeOutScreen_44DB30(dur, 1, nox_xxx_playGMCAPsmth_44E3E0);
}
static inline int g320_call_field_94(nox_window* win, int a2, uintptr_t a3, uintptr_t a4) {
	return nox_window_call_field_94(win, a2, (int)a3, (int)a4);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_44E110
func sub_44E110() *C.uint32_t {
	if C.dword_5d4594_832484 == 0 {
		s, freeS := alloc.CString("default")
		C.dword_5d4594_832484 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_guiFontPtrByName_43F360((*C.char)(unsafe.Pointer(s))))))
		freeS()
	}
	loadDr := func(dst *C.uint32_t, name string) *C.uint32_t {
		v := (*C.uint32_t)(unsafe.Pointer(uintptr(*dst)))
		if *dst == 0 {
			s, freeS := alloc.CString(name)
			tid := C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s)))
			freeS()
			v = (*C.uint32_t)(unsafe.Pointer(C.nox_new_drawable_for_thing(tid)))
			*dst = C.uint32_t(uintptr(unsafe.Pointer(v)))
		}
		*(*uint32)(unsafe.Add(unsafe.Pointer(v), 30*4)) |= 0x1000000
		return v
	}
	loadDr(&C.dword_5d4594_832496, "GauntletExitB")
	loadDr(&C.dword_5d4594_832492, "BeholderGenerator")
	loadDr(&C.dword_5d4594_832500, "Ankh")
	loadDr(&C.dword_5d4594_832504, "SoulGate")
	loadDr(&C.dword_5d4594_832508, "SilverKey")
	loadDr(&C.dword_5d4594_832512, "GoldKey")
	loadDr(&C.dword_5d4594_832516, "QuestGoldChest")
	loadDr(&C.dword_5d4594_832520, "QuestGoldPile")
	loadDr(&C.dword_5d4594_832524, "DunMirChest4")
	loadDr(&C.dword_5d4594_832528, "WarHammer")
	loadDr(&C.dword_5d4594_832532, "HastePotion")
	return loadDr(&C.dword_5d4594_832536, "ConjurerSpellBook")
}

func ptr831236() *uint32 {
	p, _ := ctestvar_dword_5d4594_831236()
	return (*uint32)(p)
}

//export sub_44E560
func sub_44E560() *C.uint32_t {
	*memmap.PtrInt32(0x5D4594, 831284) = (int32(C.nox_win_width) - 640) / 2
	*memmap.PtrInt32(0x5D4594, 831288) = (int32(C.nox_win_height) - 480) / 2
	result := C.g320_new_window(0, 56, 0, 0, C.nox_win_width, C.nox_win_height)
	*ptr831236() = uint32(uintptr(unsafe.Pointer(result)))
	if result != nil {
		C.g320_set_brief_proc(C.int(uintptr(unsafe.Pointer(result))))
		*(*uint32)(unsafe.Pointer(uintptr(*ptr831236()) + 56)) = uint32(C.nox_color_black_2650656)
		fn, freeFn := alloc.CString("Briefing.wnd")
		w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(fn)), nil)
		freeFn()
		C.nox_wnd_briefing_831232 = C.uint32_t(uintptr(unsafe.Pointer(w)))
		result = (*C.uint32_t)(unsafe.Pointer(w))
		if result != nil {
			C.sub_46B120((*C.nox_window)(unsafe.Pointer(result)), (*C.nox_window)(unsafe.Pointer(uintptr(*ptr831236()))))
			C.nox_window_setPos_46A9B0(
				(*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wnd_briefing_831232))),
				C.int(*memmap.PtrInt32(0x5D4594, 831284)),
				C.int(*memmap.PtrInt32(0x5D4594, 831288)),
			)
			v1 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wnd_briefing_831232))), 1010)
			C.g320_set_draw_44E6F0(C.int(uintptr(unsafe.Pointer(v1))))
			C.sub_44E410()
			result = (*C.uint32_t)(unsafe.Pointer(uintptr(*ptr831236())))
		}
	}
	return result
}

//export nox_client_wndQuestBriefProc_44E630
func nox_client_wndQuestBriefProc_44E630(a1, a2, a3, a4 C.int) C.int {
	if *memmap.PtrUint32(0x5D4594, 831248) != 0 && a2 != 18 && a2 != 17 && C.sub_41D1B0() != 1 {
		C.sub_450580()
		if C.dword_5d4594_831220 != 0 {
			if C.dword_5d4594_831220 == 255 {
				C.nox_gameDisableMapDraw_5d4594_2650672 = 0
				v2 := C.nox_client_getIntroScreenDuration_44E3B0()
				C.g320_fade_in_44E320(v2)
				C.nox_gameDisableMapDraw_5d4594_2650672 = 1
			}
		} else {
			C.nox_xxx_wndClearCaptureMain_46ADE0((*C.nox_window)(unsafe.Pointer(uintptr(*ptr831236()))))
			C.nox_xxx_windowFocus_46B500(nil)
			C.dword_5d4594_831256 = 1
			C.nox_savegame_sub_46D580()
		}
		C.nox_xxx_wndSetWindowProc_46B300(C.int(*ptr831236()), nil)
	}
	return 1
}

//export sub_44E6F0
func sub_44E6F0(a1 *C.uint32_t, xLeft C.int) C.int {
	f := float32(float64(math.Float32frombits(uint32(C.dword_5d4594_831276))) - float64(sub_44E8B0()))
	C.dword_5d4594_831276 = C.uint32_t(math.Float32bits(f))
	v2 := C.nox_float2int(C.float(f))
	C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(a1)), 0, v2)
	C.nox_client_copyRect_49F6F0(
		C.int(*memmap.PtrInt32(0x5D4594, 831284)),
		C.int(*memmap.PtrInt32(0x5D4594, 831288)),
		640, 480,
	)
	flags := *memmap.PtrUint8(0x5D4594, 832472)
	if (flags & 1) != 0 {
		C.sub_44E8E0(C.int(uintptr(unsafe.Pointer(a1))), xLeft)
	} else if (flags & 2) != 0 {
		C.sub_44F0F0(C.int(uintptr(unsafe.Pointer(a1))), xLeft)
	} else if (flags & 4) != 0 {
		C.sub_44F300(C.int(uintptr(unsafe.Pointer(a1))), xLeft)
	} else {
		C.nox_xxx_wndStaticDrawNoImage_488D00((*C.nox_window)(unsafe.Pointer(a1)), (*C.nox_window_data)(unsafe.Pointer(uintptr(uint32(xLeft)))))
	}
	C.nox_client_copyRect_49F6F0(0, 0, C.nox_getBackbufWidth(), C.nox_getBackbufHeight())
	if int64(math.Float32frombits(uint32(C.dword_5d4594_831276))) <= int64(*memmap.PtrInt32(0x5D4594, 831280)) &&
		C.dword_5d4594_831244 == 1 &&
		C.sub_44D930() == 0 &&
		(uint64(C.nox_platform_get_ticks())-*memmap.PtrUint64(0x5D4594, 831292)) > uint64(int64(C.nox_client_getBriefDuration())) &&
		(*memmap.PtrUint32(0x5D4594, 832488) == 1 || (*memmap.PtrUint8(0x5D4594, 832472)&5) == 0) {
		if (*memmap.PtrUint8(0x5D4594, 832472)&2) != 0 && C.dword_5d4594_832480 != 0 {
			nox_xxx_clientPlaySoundSpecial_452D80(582, 100)
		}
		C.sub_450580()
		if C.dword_5d4594_831220 != 0 {
			C.nox_gameDisableMapDraw_5d4594_2650672 = 0
			v3 := C.nox_client_getIntroScreenDuration_44E3B0()
			C.g320_fade_in_44E320(v3)
			C.nox_gameDisableMapDraw_5d4594_2650672 = 1
		} else if C.dword_5d4594_831256 == 0 {
			C.nox_xxx_wndClearCaptureMain_46ADE0((*C.nox_window)(unsafe.Pointer(uintptr(*ptr831236()))))
			C.dword_5d4594_831256 = 1
			C.nox_savegame_sub_46D580()
			C.nox_xxx_wndSetWindowProc_46B300(C.int(*ptr831236()), nil)
		}
		C.g320_set_draw_44E8D0(C.int(uintptr(unsafe.Pointer(a1))))
	}
	return 1
}

//export sub_44E8B0
func sub_44E8B0() C.double {
	if C.dword_5d4594_831220 == 255 {
		return 1.0
	}
	return 0.0
}

//export nox_client_lockScreenBriefing_450160
func nox_client_lockScreenBriefing_450160(a1 C.int, a2 C.int, a3 C.char) C.int {
	v3 := int32(a1)
	C.dword_5d4594_831260 = 1
	C.dword_5d4594_831244 = 1
	v14 := uintptr(C.dword_8531A0_2576)
	*memmap.PtrUint32(0x5D4594, 832488) = 0
	*memmap.PtrUint32(0x5D4594, 832472) = 0
	C.dword_5d4594_831256 = 0
	*memmap.PtrUint8(0x5D4594, 831252) = uint8(v3 + 1)
	var v4 int32
	if C.dword_8531A0_2576 != 0 {
		v4 = int32(*(*uint8)(unsafe.Pointer(v14 + 2251)))
	} else {
		v4 = int32(a2)
	}
	w831236 := (*C.nox_window)(unsafe.Pointer(uintptr(*ptr831236())))
	C.nox_xxx_wndShowModalMB_46A8C0(w831236)
	C.nox_xxx_wndSetCaptureMain_46ADC0(w831236)
	C.nox_xxx_windowFocus_46B500(w831236)
	C.g320_set_brief_proc(C.int(*ptr831236()))
	wBrief := (*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wnd_briefing_831232)))
	v5 := C.nox_xxx_wndGetChildByID_46B0C0(wBrief, 1010)
	v5u := (*[64]uint32)(unsafe.Pointer(v5))
	C.g320_set_draw_44E6F0(C.int(uintptr(unsafe.Pointer(v5))))
	C.dword_5d4594_831220 = C.uint32_t(a2)
	v15 := (**C.wchar2_t)(unsafe.Pointer(uintptr(v5u[8])))
	var v6 C.int
	if v3 == 255 {
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), 0)
		C.g320_call_field_94(v5, 16385, C.uintptr_t(*memmap.PtrUint32(0x5D4594, 831268)), 0)
		C.nox_xxx_wndClearFlag_46AD80(C.int(uintptr(unsafe.Pointer(v5))), 0x2000)
		C.dword_5d4594_831240 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_GetEndgameDialog_578D80())))
		v6 = 24
		C.dword_5d4594_831220 = 255
	} else if v3 == 254 {
		C.nox_server_currentMapGetFilename_409B30()
		s1, freeS1 := alloc.CString("GauntletStartMines")
		v7 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s1)))
		freeS1()
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), C.int(uintptr(unsafe.Pointer(v7))))
		C.g320_call_field_94(v5, 16385, C.uintptr_t(uintptr(memmap.PtrOff(0x5D4594, 832540))), 0)
		v6 = 0
		if (uint8(a3) & 1) != 0 {
			*memmap.PtrUint32(0x5D4594, 832472) = 1
			s2, freeS2 := alloc.CString("MenuSystemBG")
			v8 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s2)))
			freeS2()
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), C.int(uintptr(unsafe.Pointer(v8))))
			C.nox_client_resetScreenParticles_431510()
			C.nox_xxx_bookHideMB_45ACA0(1)
		} else if (uint8(a3) & 4) != 0 {
			*memmap.PtrUint32(0x5D4594, 832472) = 4
			s3, freeS3 := alloc.CString("GauntletInstructionBackground")
			v9 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s3)))
			freeS3()
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), C.int(uintptr(unsafe.Pointer(v9))))
			C.nox_client_resetScreenParticles_431510()
			C.nox_xxx_bookHideMB_45ACA0(1)
		} else {
			*memmap.PtrUint32(0x5D4594, 832472) = 2
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), C.int(*memmap.PtrInt32(0x5D4594, 832460)))
			if *memmap.PtrUint32(0x5D4594, 832464) != 0 {
				C.g320_call_field_94(v5, 16385, C.uintptr_t(*memmap.PtrUint32(0x5D4594, 832464)), 0)
			}
			C.nox_client_resetScreenParticles_431510()
			C.nox_xxx_bookHideMB_45ACA0(1)
		}
		C.sub_446780()
		C.dword_5d4594_831240 = 0
		C.dword_5d4594_831244 = 1
		C.dword_5d4594_831224 = 0
	} else {
		v10 := uintptr(32 * (v3 + v4 + 10*v4))
		var v11 C.uint32_t
		if a2 != 0 {
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), C.int(*memmap.PtrUint32(0x5D4594, 831300+v10)))
			C.g320_call_field_94(v5, 16385, C.uintptr_t(*memmap.PtrUint32(0x5D4594, 831304+v10)), 0)
			v11 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 831308+v10))
			v6 = C.int(*memmap.PtrUint32(0x5D4594, 831312+v10))
		} else {
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.nox_wnd_briefing_831232), C.int(*memmap.PtrUint32(0x5D4594, 831316+v10)))
			C.g320_call_field_94(v5, 16385, C.uintptr_t(*memmap.PtrUint32(0x5D4594, 831320+v10)), 0)
			v11 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 831324+v10))
			v6 = C.int(*memmap.PtrUint32(0x5D4594, 831328+v10))
		}
		C.dword_5d4594_831240 = v11
	}
	C.nox_xxx_drawGetStringSize_43F840(unsafe.Pointer(uintptr(v5u[59])), *v15, nil, (*C.int)(memmap.PtrOff(0x5D4594, 831280)), 480)
	C.sub_46AB20((*C.uint)(unsafe.Pointer(v5)), 640, C.int(*memmap.PtrInt32(0x5D4594, 831280)))
	if v3 == 255 {
		C.dword_5d4594_831276 = 1140457472
		*memmap.PtrInt32(0x5D4594, 831280) = -20 - *memmap.PtrInt32(0x5D4594, 831280)
	} else {
		*memmap.PtrInt32(0x5D4594, 831280) = (480 - int32(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(v5u[59])))) - *memmap.PtrInt32(0x5D4594, 831280)) / 2
		C.dword_5d4594_831276 = C.uint32_t(math.Float32bits(float32(float64(*memmap.PtrInt32(0x5D4594, 831280)))))
	}
	C.sub_431290()
	C.dword_5d4594_831224 = 0
	if a2 != 0 || v3 == 255 {
		if v3 != 254 {
			C.dword_5d4594_831224 = 1
		}
	} else if v3 != 254 {
		if *(*uint32)(unsafe.Pointer(v14 + uintptr(4*v3) + 4408)) != 0 {
			C.nox_xxx_wndClearCaptureMain_46ADE0(w831236)
			C.dword_5d4594_831256 = 1
			C.nox_savegame_sub_46D580()
			C.nox_xxx_wndSetWindowProc_46B300(C.int(*ptr831236()), nil)
		} else {
			C.dword_5d4594_831224 = 1
			*(*uint32)(unsafe.Pointer(v14 + uintptr(4*v3) + 4408)) = 1
		}
	}
	C.sub_43DD70(v6, 50)
	*memmap.PtrUint64(0x5D4594, 831292) = uint64(C.nox_platform_get_ticks())
	*memmap.PtrUint32(0x5D4594, 831248) = 0
	v12 := C.nox_client_getIntroScreenDuration_44E3B0()
	C.g320_fade_out_gmcap(v12)
	result := C.int(C.dword_5d4594_831224)
	if C.dword_5d4594_831224 != 0 {
		C.dword_5d4594_831244 = 0
	}
	return result
}

//export sub_451850
func sub_451850(a2 C.int, a3p unsafe.Pointer) C.int {
	a3 := C.uint32_t(uintptr(a3p))
	v2 := C.int(0)
	end := uintptr(memmap.PtrOff(0x5D4594, 1045312))
	for v3 := uintptr(memmap.PtrOff(0x5D4594, 840712)); v3 < end; v3 += 200 {
		C.sub_451920((*C.uint32_t)(unsafe.Pointer(v3 - 84)))
		*(*uint32)(unsafe.Pointer(v3)) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_getSndName_40AF80(v2))))
		v2++
	}
	C.dword_5d4594_1045420 = a3
	C.dword_5d4594_1045428 = C.uint32_t(a2)
	if a3 != 0 {
		C.dword_5d4594_1045424 = C.uint32_t(uintptr(unsafe.Pointer(C.sub_4BD340(C.int(a3), 0x100000, 200, 0x2000))))
		C.dword_5d4594_1045436 = C.uint32_t(uintptr(unsafe.Pointer(C.sub_4BD280(200, 576))))
	}
	if C.dword_5d4594_1045424 == 0 || C.dword_5d4594_1045420 == 0 || C.dword_5d4594_1045428 == 0 || C.dword_5d4594_1045436 == 0 {
		return 0
	}
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 840612)))
	C.sub_4864A0(memmap.PtrOff(0x5D4594, 1045228))
	*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1045428) + 184)) = uint32(uintptr(memmap.PtrOff(0x5D4594, 1045228)))
	C.dword_5d4594_1045432 = 1
	return 1
}

//export sub_4519C0
func sub_4519C0() {
	if C.dword_5d4594_1045432 == 0 {
		return
	}
	if *memmap.PtrUint32(0x5D4594, 1045448) != 0 {
		return
	}
	*memmap.PtrUint32(0x5D4594, 1045448) = 1
	C.sub_486520(C.dword_587000_127004)
	head := uintptr(memmap.PtrOff(0x5D4594, 840612))
	v1 := uintptr(*memmap.PtrUint32(0x5D4594, 840612))
	*memmap.PtrUint32(0x5D4594, 1045440)++
	if v1 != head {
		for {
			v2 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 36)))
			if *(*uint32)(unsafe.Pointer(v2 + 100)) != *memmap.PtrUint32(0x5D4594, 1045440) {
				C.nox_common_list_clear_425760((*C.nox_list_item_t)(unsafe.Pointer(v2 + 88)))
				v2b := uintptr(*(*uint32)(unsafe.Pointer(v1 + 36)))
				*(*uint32)(unsafe.Pointer(v2b + 52)) = 0
				*(*uint32)(unsafe.Pointer(v2b + 100)) = *memmap.PtrUint32(0x5D4594, 1045440)
			}
			C.sub_486520(unsafe.Pointer(v1 + 184))
			if *(*uint32)(unsafe.Pointer(v1 + 28)) != 4 {
				C.sub_451BE0(C.int(v1))
			}
			v1 = uintptr(*(*uint32)(unsafe.Pointer(v1)))
			if v1 == head {
				break
			}
		}
		v1 = uintptr(*memmap.PtrUint32(0x5D4594, 840612))
		if v1 != head {
			for {
				C.sub_452510(C.int(v1))
				v1 = uintptr(*(*uint32)(unsafe.Pointer(v1)))
				if v1 == head {
					break
				}
			}
			v1 = uintptr(*memmap.PtrUint32(0x5D4594, 840612))
		}
	}
	v3 := int32(0)
	C.sub_452010()
	if v1 != head {
		for {
			v4 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 176)))
			v5 := uintptr(*(*uint32)(unsafe.Pointer(v1)))
			if v4 == 0 || uint32(v1) != *(*uint32)(unsafe.Pointer(v4 + 152)) {
				C.sub_4523D0(unsafe.Pointer(v1))
			}
			if (*(*uint8)(unsafe.Pointer(v1 + 24)) & 1) != 0 {
				C.sub_451FE0(C.int(v1))
			} else {
				v3 += int32((33 * (*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v1 + 36))) + 20)) >> 16)) >> 14)
				sub_452050((*C.uint32_t)(unsafe.Pointer(v1)))
			}
			v1 = v5
			if v5 == head {
				break
			}
		}
	}
	if v3 <= 100 {
		C.sub_486350(memmap.PtrOff(0x5D4594, 1045228), 0x4000)
	} else {
		C.sub_486350(memmap.PtrOff(0x5D4594, 1045228), C.int(uint32(0x190000)/uint32(v3)))
	}
	C.sub_486520(memmap.PtrOff(0x5D4594, 1045228))
	v6 := uintptr(*memmap.PtrUint32(0x5D4594, 840612))
	if v6 != head {
		for {
			v7 := uintptr(*(*uint32)(unsafe.Pointer(v6)))
			if *(*uint32)(unsafe.Pointer(v6 + 28)) == 1 {
				C.sub_451DC0(C.int(v6))
				v8 := sub_451CA0((*C.uint32_t)(unsafe.Pointer(v6)))
				*(*uint32)(unsafe.Pointer(v6 + 74*4)) = uint32(v8)
				if v8 == 0 {
					for {
						if C.sub_452120(C.int(v6)) == nil {
							break
						}
						v7 = uintptr(*(*uint32)(unsafe.Pointer(v6)))
						C.sub_451DC0(C.int(v6))
						v9 := sub_451CA0((*C.uint32_t)(unsafe.Pointer(v6)))
						*(*uint32)(unsafe.Pointer(v6 + 74*4)) = uint32(v9)
						if v9 != 0 {
							break
						}
					}
				}
				v10 := sub_451CA0((*C.uint32_t)(unsafe.Pointer(v6)))
				*(*uint32)(unsafe.Pointer(v6 + 74*4)) = uint32(v10)
				if v10 == 0 || C.sub_452490((*C.uint32_t)(unsafe.Pointer(v6))) == 0 {
					C.sub_4523D0(unsafe.Pointer(v6))
					C.sub_451FE0(C.int(v6))
				}
			}
			v6 = v7
			if v7 == head {
				break
			}
		}
	}
	*memmap.PtrUint32(0x5D4594, 1045448) = 0
}

//export sub_451CA0
func sub_451CA0(a1 *C.uint32_t) C.int {
	u := (*[120]uint32)(unsafe.Pointer(a1))
	v1 := int32(u[42])
	u[108] = uint32(v1)
	if v1 == 0 {
		return 0
	}
	for v3 := int32(0); v3 < int32(u[108]); v3++ {
		u[76+v3] = uint32(v3)
	}
	u[43] = ^uint32(0)
	return C.sub_451CF0(a1)
}

//export sub_451F30
func sub_451F30(a1 C.int, a2 C.int) C.int {
	p1 := uintptr(uint32(a1))
	idx := *(*uint32)(unsafe.Pointer(p1 + 168))
	sEntry := uintptr(*(*uint32)(unsafe.Pointer(p1 + 36)))
	sampleID := *(*int16)(unsafe.Pointer(sEntry + uintptr(2*int32(a2)) + 128))
	res := C.sub_4BD470((*C.nox_audio_sample_cache_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1045424))), C.int(sampleID))
	*(*uint32)(unsafe.Pointer(p1 + uintptr(4*idx) + 40)) = uint32(uintptr(unsafe.Pointer(res)))
	v2 := *(*uint32)(unsafe.Pointer(p1 + 168))
	result := *(*uint32)(unsafe.Pointer(p1 + uintptr(4*v2) + 40))
	if result != 0 {
		C.sub_4BD650(C.int(result))
		result = *(*uint32)(unsafe.Pointer(p1 + 168)) + 1
		*(*uint32)(unsafe.Pointer(p1 + 168)) = result
	}
	return C.int(result)
}

//export sub_452050
func sub_452050(a1 *C.uint32_t) {
	a1u := (*[80]uint32)(unsafe.Pointer(a1))
	v1 := (*[36]uint32)(unsafe.Pointer(uintptr(a1u[9])))
	v2 := int32(v1[12]) + int32(a1u[75])
	v3 := (a1u[47] >> 16) / 0x666
	v4 := uintptr(memmap.PtrOff(0x5D4594, uintptr(839892+120*v2)))
	frame := *memmap.PtrUint32(0x5D4594, 1045444)
	if v1[26] == frame {
		prev := int32(v1[27])
		if v2 <= prev {
			if v2 == prev && v3 > v1[31] {
				v1[31] = v3
				v7 := (*C.nox_list_item_t)(unsafe.Pointer(&v1[28]))
				C.nox_common_list_remove_425920(unsafe.Pointer(v7))
				C.nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(v4+uintptr(12*v3))), v7)
			}
		} else {
			v1[27] = uint32(v2)
			v1[31] = v3
			v6 := (*C.nox_list_item_t)(unsafe.Pointer(&v1[28]))
			C.nox_common_list_remove_425920(unsafe.Pointer(v6))
			C.nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(v4+uintptr(12*v3))), v6)
		}
	} else {
		v1[26] = frame
		v1[27] = uint32(v2)
		v1[31] = v3
		v8 := (*C.nox_list_item_t)(unsafe.Pointer(&v1[28]))
		C.sub_425770(unsafe.Pointer(v8))
		C.nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(v4+uintptr(12*v3))), v8)
	}
}

//export nox_xxx_draw_452300
func nox_xxx_draw_452300(a1 *C.uint32_t) *C.uint32_t {
	if C.dword_5d4594_1045432 == 0 || C.dword_587000_126996 == 0 || *a1 == 0 {
		return nil
	}
	v1 := C.sub_4BD2E0((**C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1045436))))
	if v1 == nil {
		C.sub_452230()
		v1 = C.sub_4BD2E0((**C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1045436))))
		if v1 == nil {
			return nil
		}
	}
	C.memset(unsafe.Pointer(v1), 0, 0x240)
	v1u := (*[144]uint32)(unsafe.Pointer(v1))
	v1u[9] = uint32(uintptr(unsafe.Pointer(a1)))
	C.sub_425770(unsafe.Pointer(v1))
	v1u[7] = 0
	v1u[75] = 0
	v1u[142] = 0
	v1u[108] = 0
	v1u[42] = 0
	C.sub_4864A0(unsafe.Pointer(&v1u[46]))
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 840612)), (*C.nox_list_item_t)(unsafe.Pointer(v1)))
	cnt := memmap.PtrUint32(0x587000, 127000)
	v1u[70] = *cnt
	*cnt++
	return (*C.uint32_t)(unsafe.Pointer(v1))
}

//export nox_thing_read_AVNT_452890
func nox_thing_read_AVNT_452890(a1p *C.nox_memfile, a2 unsafe.Pointer) C.int {
	v2 := uintptr(unsafe.Pointer(a1p))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
	v28 := *(*uint8)(unsafe.Pointer(v3))
	*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v3 + 1)
	C.nox_memfile_read(a2, 1, C.int(v28), a1p)
	*(*uint8)(unsafe.Add(a2, int(v28))) = 0
	v4 := C.nox_xxx_utilFindSound_40AF50((*C.char)(a2))
	if v4 != 0 {
		v5p := C.nox_xxx_draw_452270(v4)
		if v5p != nil {
			v5 := uintptr(unsafe.Pointer(v5p))
			v5u := (*[50]uint32)(unsafe.Pointer(v5p))
			for {
				v6 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
				v7 := *(*int8)(unsafe.Pointer(v6))
				v8 := v6 + 1
				*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8)
				switch v7 {
				case 0:
					v5u[0] = 1
					return 1
				case 1:
					v23 := *(*uint8)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 1)
					v5u[12] = uint32(v23)
				case 2:
					v26 := *(*uint8)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 1)
					v5u[1] = uint32(v26)
				case 3:
					v27 := *(*uint8)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 1)
					C.sub_4862E0(unsafe.Pointer(v5+16), C.int(163*int32(v27)))
				case 4:
					v24 := *(*uint8)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 1)
					v5u[14] = uint32(v24)
				case 5:
					v25 := *(*uint8)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 1)
					v5u[15] = uint32(v25)
				case 6:
					v17 := int32(*(*int8)(unsafe.Pointer(v8)))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 1)
					v5u[19] = uint32(v17)
					v18 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
					v19 := int32(*(*int8)(unsafe.Pointer(v18)))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v18 + 1)
					v5u[20] = uint32(v19)
				case 7:
					v9 := int32(0)
					v22 := v5 + 128
					for {
						v10 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
						v29 := *(*uint8)(unsafe.Pointer(v10))
						*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v10 + 1)
						if v29 == 0 {
							break
						}
						C.nox_memfile_read(a2, 1, C.int(v29), a1p)
						*(*uint8)(unsafe.Add(a2, int(v29))) = 0
						if v9 < 32 {
							v11 := int16(C.sub_486A10(C.int(C.dword_5d4594_1045420), a2))
							*(*uint16)(unsafe.Pointer(v22)) = uint16(v11)
							if v11 != -1 {
								v9++
								v22 += 2
							}
						}
					}
					v5u[48] = uint32(v9)
				case 8:
					v12 := *(*uint32)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 4)
					v5u[17] = v12
					v13 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
					v14 := *(*uint32)(unsafe.Pointer(v13))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v13 + 4)
					v5u[18] = v14
				case 9:
					v15 := *(*int16)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 2)
					if v15 > 0 {
						v5u[16] = uint32(15 * int32(v15))
					}
				case 0xA:
					v16 := *(*int16)(unsafe.Pointer(v8))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 2)
					v5u[2] = uint32(int32(v16))
				default:
					return 0
				}
			}
		}
	}
	C.nox_thing_skip_AVNT_inner_452B30(a1p)
	return 1
}

//export sub_452BD0
func sub_452BD0(a1 C.int, a2 *C.char) C.int {
	v2 := uintptr(uint32(a1))
	a1p := (*C.nox_memfile)(unsafe.Pointer(v2))
	v4 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
	v5 := int32(*(*int8)(unsafe.Pointer(v4)))
	*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v4 + 1)
	C.nox_memfile_read(unsafe.Pointer(a2), 1, C.int(v5), a1p)
	*(*byte)(unsafe.Add(unsafe.Pointer(a2), int(v5))) = 0
	v6 := C.nox_xxx_utilFindSound_40AF50(a2)
	if v6 != 0 {
		v7p := C.nox_xxx_draw_452270(v6)
		if v7p != nil {
			v7 := uintptr(unsafe.Pointer(v7p))
			v7u := (*[50]uint32)(unsafe.Pointer(v7p))
			v8 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v9 := *(*int16)(unsafe.Pointer(v8))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v8 + 2)
			v7u[1] = 2
			v7u[2] = uint32(int32(v9))
			v10 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v30 := *(*uint8)(unsafe.Pointer(v10))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v10 + 1)
			C.sub_4862E0(unsafe.Pointer(v7+16), C.int(163*int32(v30)))
			v11 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v12 := *(*int16)(unsafe.Pointer(v11))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v11 + 2)
			if v12 > 0 {
				v7u[16] = uint32(15 * int32(v12))
			}
			v13 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v14 := int32(*(*int8)(unsafe.Pointer(v13)))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v13 + 1)
			v7u[14] = uint32(v14)
			v15 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v16 := int32(*(*int8)(unsafe.Pointer(v15)))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v15 + 1)
			v7u[19] = uint32(v16)
			v17 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v18 := int32(*(*int8)(unsafe.Pointer(v17)))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v17 + 1)
			v7u[20] = uint32(v18)
			v19 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
			v20 := *(*int8)(unsafe.Pointer(v19))
			*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v19 + 1)
			v7u[12] = uint32(int32(v20))
			if v20 < 3 {
				v32 := uint32(0)
				v31 := v7 + 128
				for {
					v22 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
					v23 := *(*int8)(unsafe.Pointer(v22))
					*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(v22 + 1)
					if v23 == 0 {
						break
					}
					v24 := int32(v23)
					C.nox_memfile_read(unsafe.Pointer(a2), 1, C.int(v24), a1p)
					*(*byte)(unsafe.Add(unsafe.Pointer(a2), int(v24))) = 0
					v25 := C.strrchr(a2, 46)
					if v25 != nil {
						*v25 = 0
					}
					v26 := int16(C.sub_486A10(C.int(C.dword_5d4594_1045420), unsafe.Pointer(a2)))
					*(*uint16)(unsafe.Pointer(v31)) = uint16(v26)
					if v26 != -1 {
						v32++
						v31 += 2
					}
				}
				v7u[0] = 1
				v7u[48] = v32
				return 1
			}
			return 0
		}
	}
	*(*uint32)(unsafe.Pointer(v2 + 8)) += 9
	for {
		v27 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 8)))
		v28 := *(*int8)(unsafe.Pointer(v27))
		v29 := uint32(v27 + 1)
		*(*uint32)(unsafe.Pointer(v2 + 8)) = v29
		if v28 == 0 {
			break
		}
		*(*uint32)(unsafe.Pointer(v2 + 8)) = uint32(int32(v29) + int32(v28))
	}
	return 1
}

//export nox_xxx_clientPlaySoundSpecial_452D80
func nox_xxx_clientPlaySoundSpecial_452D80(a1 C.int, a2 C.int) {
	result := C.nox_xxx_draw_452270(a1)
	if result == nil {
		return
	}
	v3 := nox_xxx_draw_452300((*C.uint32_t)(unsafe.Pointer(result)))
	if v3 == nil {
		return
	}
	C.sub_452EE0(C.int(uintptr(unsafe.Pointer(v3))), a2)
	C.sub_452510(C.int(uintptr(unsafe.Pointer(v3))))
}

//export sub_452DC0
func sub_452DC0(a1, a2, a3 C.int) {
	result := C.nox_xxx_draw_452270(a1)
	if result == nil {
		return
	}
	v4 := nox_xxx_draw_452300((*C.uint32_t)(unsafe.Pointer(result)))
	if v4 == nil {
		return
	}
	C.sub_452EE0(C.int(uintptr(unsafe.Pointer(v4))), a2)
	C.sub_452F80(C.int(uintptr(unsafe.Pointer(v4))), a3)
	C.sub_452510(C.int(uintptr(unsafe.Pointer(v4))))
}

//export sub_452E10
func sub_452E10(a1, a2, a3 C.int) {
	result := C.nox_xxx_draw_452270(a1)
	if result == nil {
		return
	}
	v4 := nox_xxx_draw_452300((*C.uint32_t)(unsafe.Pointer(result)))
	if v4 == nil {
		return
	}
	C.sub_452EE0(C.int(uintptr(unsafe.Pointer(v4))), a2)
	C.sub_452F80(C.int(uintptr(unsafe.Pointer(v4))), a3)
	*(*uint32)(unsafe.Add(unsafe.Pointer(v4), 75*4)) = 2
	C.sub_452510(C.int(uintptr(unsafe.Pointer(v4))))
}
