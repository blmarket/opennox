package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME5_2.h"
#include "client__audio__audevent.h"
#include "client__drawable__drawable.h"
#include "client__gui__guibrief.h"
#include "client__gui__guisave.h"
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
		AsDrawableP(unsafe.Pointer(v)).ObjFlags |= 0x1000000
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
		(*C.nox_window)(unsafe.Pointer(uintptr(*ptr831236()))).draw_data.bg_color = C.uint32_t(C.nox_color_black_2650656)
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
	pl := asPlayerS((*nox_playerInfo)(unsafe.Pointer(uintptr(C.dword_8531A0_2576))))
	*memmap.PtrUint32(0x5D4594, 832488) = 0
	*memmap.PtrUint32(0x5D4594, 832472) = 0
	C.dword_5d4594_831256 = 0
	*memmap.PtrUint8(0x5D4594, 831252) = uint8(v3 + 1)
	var v4 int32
	if C.dword_8531A0_2576 != 0 {
		v4 = int32(pl.PlayerClass())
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

	C.g320_set_draw_44E6F0(C.int(uintptr(unsafe.Pointer(v5))))
	C.dword_5d4594_831220 = C.uint32_t(a2)
	v15 := (**C.wchar2_t)(unsafe.Pointer(v5.widget_data))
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
	C.nox_xxx_drawGetStringSize_43F840(v5.draw_data.font, *v15, nil, (*C.int)(memmap.PtrOff(0x5D4594, 831280)), 480)
	C.sub_46AB20((*C.uint)(unsafe.Pointer(v5)), 640, C.int(*memmap.PtrInt32(0x5D4594, 831280)))
	if v3 == 255 {
		C.dword_5d4594_831276 = 1140457472
		*memmap.PtrInt32(0x5D4594, 831280) = -20 - *memmap.PtrInt32(0x5D4594, 831280)
	} else {
		*memmap.PtrInt32(0x5D4594, 831280) = (480 - int32(C.nox_xxx_guiFontHeightMB_43F320(v5.draw_data.font)) - *memmap.PtrInt32(0x5D4594, 831280)) / 2
		C.dword_5d4594_831276 = C.uint32_t(math.Float32bits(float32(float64(*memmap.PtrInt32(0x5D4594, 831280)))))
	}
	C.sub_431290()
	C.dword_5d4594_831224 = 0
	if a2 != 0 || v3 == 255 {
		if v3 != 254 {
			C.dword_5d4594_831224 = 1
		}
	} else if pl != nil && uint32(v3) < uint32(len(pl.Briefings)) {
		if pl.Briefings[v3] != 0 {
			C.nox_xxx_wndClearCaptureMain_46ADE0(w831236)
			C.dword_5d4594_831256 = 1
			C.nox_savegame_sub_46D580()
			C.nox_xxx_wndSetWindowProc_46B300(C.int(*ptr831236()), nil)
		} else {
			C.dword_5d4594_831224 = 1
			pl.Briefings[v3] = 1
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
	events := soundEvents()
	for i := range events {
		e := &events[i]
		C.sub_451920((*C.uint32_t)(unsafe.Pointer(e)))
		e.Name = (*byte)(unsafe.Pointer(C.nox_xxx_getSndName_40AF80(C.int(i))))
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
	(*C.nox_audio_channel_t)(intPtr(a2)).field_184 = memmap.PtrOff(0x5D4594, 1045228)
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
	head := (*soundInstance)(memmap.PtrOff(0x5D4594, 840612))
	generation := memmap.PtrUint32(0x5D4594, 1045440)
	*generation++
	for s := head.Next; s != head; s = s.Next {
		if s.Event.Generation != *generation {
			C.nox_common_list_clear_425760((*C.nox_list_item_t)(unsafe.Pointer(&s.Event.List)))
			s.Event.Active = 0
			s.Event.Generation = *generation
		}
		C.sub_486520(s.Timers.C())
		if s.State != 4 {
			C.sub_451BE0(C.int(uintptr(unsafe.Pointer(s))))
		}
	}
	for s := head.Next; s != head; s = s.Next {
		C.sub_452510(C.int(uintptr(unsafe.Pointer(s))))
	}
	v3 := int32(0)
	first := head.Next
	C.sub_452010()
	for s := first; s != head; {
		next := s.Next
		if s.Voice == nil || uint32(uintptr(unsafe.Pointer(s))) != uint32((*C.nox_audio_voice_t)(s.Voice).field_152) {
			C.sub_4523D0(unsafe.Pointer(s))
		}
		if s.Flags&1 != 0 {
			C.sub_451FE0(C.int(uintptr(unsafe.Pointer(s))))
		} else {
			v3 += int32((33 * (s.Event.Volume.Current >> 16)) >> 14)
			sub_452050((*C.uint32_t)(unsafe.Pointer(s)))
		}
		s = next
	}
	if v3 <= 100 {
		C.sub_486350(memmap.PtrOff(0x5D4594, 1045228), 0x4000)
	} else {
		C.sub_486350(memmap.PtrOff(0x5D4594, 1045228), C.int(uint32(0x190000)/uint32(v3)))
	}
	C.sub_486520(memmap.PtrOff(0x5D4594, 1045228))
	for s := head.Next; s != head; {
		next := s.Next
		if s.State == 1 {
			addr := C.int(uintptr(unsafe.Pointer(s)))
			ptr := (*C.uint32_t)(unsafe.Pointer(s))
			C.sub_451DC0(addr)
			s.Ready = uint32(sub_451CA0(ptr))
			for s.Ready == 0 && C.sub_452120(addr) != nil {
				next = s.Next
				C.sub_451DC0(addr)
				s.Ready = uint32(sub_451CA0(ptr))
			}
			s.Ready = uint32(sub_451CA0(ptr))
			if s.Ready == 0 || C.sub_452490(ptr) == 0 {
				C.sub_4523D0(unsafe.Pointer(s))
				C.sub_451FE0(addr)
			}
		}
		s = next
	}
	*memmap.PtrUint32(0x5D4594, 1045448) = 0
}

func soundEvents() *[1023]soundEvent { return memmap.PtrT[[1023]soundEvent](0x5D4594, 840628) }
func soundRanks() *[6][10]C.nox_list_item_t {
	return memmap.PtrT[[6][10]C.nox_list_item_t](0x5D4594, 839892)
}

//export sub_451CA0
func sub_451CA0(a1 *C.uint32_t) C.int {
	s := (*soundInstance)(unsafe.Pointer(a1))
	s.Remaining = s.Count
	if s.Count == 0 || s.Count > uint32(len(s.Order)) {
		return 0
	}
	for i := range s.Order[:s.Count] {
		s.Order[i] = uint32(i)
	}
	s.Index = ^uint32(0)
	return C.sub_451CF0(a1)
}

//export sub_451F30
func sub_451F30(a1 C.int, a2 C.int) C.int {
	s := (*soundInstance)(intPtr(a1))
	if s.Count >= uint32(len(s.Samples)) || uint32(a2) >= uint32(len(s.Event.Samples)) {
		return 0
	}
	id := s.Event.Samples[a2]
	res := C.sub_4BD470((*C.nox_audio_sample_cache_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1045424))), C.int(id))
	s.Samples[s.Count] = unsafe.Pointer(res)
	if res == nil {
		return 0
	}
	C.sub_4BD650(C.int(uintptr(unsafe.Pointer(res))))
	s.Count++
	return C.int(s.Count)
}

//export sub_452050
func sub_452050(a1 *C.uint32_t) {
	s := (*soundInstance)(unsafe.Pointer(a1))
	e := s.Event
	rank := e.Priority + s.Priority
	bucket := (s.Timers.Timers[0].Current >> 16) / 0x666
	ranks := soundRanks()
	if uint32(rank) >= uint32(len(ranks)) || bucket >= uint32(len(ranks[0])) {
		return
	}
	frame := memmap.Uint32(0x5D4594, 1045444)
	link := (*C.nox_list_item_t)(unsafe.Pointer(&e.Link))
	if e.Frame == frame {
		if rank < e.Rank || rank == e.Rank && bucket <= e.Bucket {
			return
		}
		C.nox_common_list_remove_425920(unsafe.Pointer(link))
	} else {
		e.Frame = frame
		C.sub_425770(unsafe.Pointer(link))
	}
	e.Rank, e.Bucket = rank, bucket
	C.nox_common_list_append_4258E0(&ranks[rank][bucket], link)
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
	inst := (*soundInstance)(unsafe.Pointer(v1))
	inst.Event = (*soundEvent)(unsafe.Pointer(a1))
	C.sub_425770(unsafe.Pointer(v1))
	C.sub_4864A0(inst.Timers.C())
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 840612)), (*C.nox_list_item_t)(unsafe.Pointer(v1)))
	cnt := memmap.PtrUint32(0x587000, 127000)
	inst.ID = *cnt
	*cnt++
	return (*C.uint32_t)(unsafe.Pointer(v1))
}

func readSoundString(f *nox_memfile, dst *C.char, n int) {
	nox_memfile_read(unsafe.Pointer(dst), 1, C.int(n), f)
	endCStr(dst, n)
}

func readSoundSamples(f *nox_memfile, dst *C.char, e *soundEvent, stripExtension bool) {
	e.Count = 0
	for {
		n := int(nox_memfile_read_u8(f))
		if n == 0 {
			return
		}
		readSoundString(f, dst, n)
		if stripExtension {
			if dot := C.strrchr(dst, 46); dot != nil {
				*dot = 0
			}
		}
		if e.Count < uint32(len(e.Samples)) {
			e.addSample(int16(C.sub_486A10(C.int(C.dword_5d4594_1045420), unsafe.Pointer(dst))))
		}
	}
}

func findSoundEvent(f *nox_memfile, dst *C.char) *soundEvent {
	readSoundString(f, dst, int(nox_memfile_read_u8(f)))
	id := C.nox_xxx_utilFindSound_40AF50(dst)
	if id == 0 {
		return nil
	}
	return (*soundEvent)(unsafe.Pointer(C.nox_xxx_draw_452270(id)))
}

//export nox_thing_read_AVNT_452890
func nox_thing_read_AVNT_452890(f *C.nox_memfile, a2 unsafe.Pointer) C.int {
	dst := (*C.char)(a2)
	e := findSoundEvent(f, dst)
	if e == nil {
		C.nox_thing_skip_AVNT_inner_452B30(f)
		return 1
	}
	for {
		switch nox_memfile_read_u8(f) {
		case 0:
			e.Enabled = 1
			return 1
		case 1:
			e.Priority = int32(nox_memfile_read_u8(f))
		case 2:
			e.Mode = int32(nox_memfile_read_u8(f))
		case 3:
			C.sub_4862E0(e.Volume.C(), 163*C.int(nox_memfile_read_u8(f)))
		case 4:
			e.Field56 = int32(nox_memfile_read_u8(f))
		case 5:
			e.Field60 = int32(nox_memfile_read_u8(f))
		case 6:
			e.Field76 = int32(nox_memfile_read_i8(f))
			e.Field80 = int32(nox_memfile_read_i8(f))
		case 7:
			readSoundSamples(f, dst, e, false)
		case 8:
			e.Field68 = uint32(nox_memfile_read_u32(f))
			e.Field72 = uint32(nox_memfile_read_u32(f))
		case 9:
			if delay := nox_memfile_read_i16(f); delay > 0 {
				e.Delay = 15 * uint32(delay)
			}
		case 10:
			e.Field8 = int32(nox_memfile_read_i16(f))
		default:
			return 0
		}
	}
}

//export sub_452BD0
func sub_452BD0(a1 C.int, dst *C.char) C.int {
	f := (*nox_memfile)(intPtr(a1))
	e := findSoundEvent(f, dst)
	if e == nil {
		memfileAdvance(f, 9)
		for {
			n := nox_memfile_read_u8(f)
			if n == 0 {
				return 1
			}
			memfileAdvance(f, uintptr(n))
		}
	}
	e.Mode = 2
	e.Field8 = int32(nox_memfile_read_i16(f))
	C.sub_4862E0(e.Volume.C(), 163*C.int(nox_memfile_read_u8(f)))
	if delay := nox_memfile_read_i16(f); delay > 0 {
		e.Delay = 15 * uint32(delay)
	}
	e.Field56 = int32(nox_memfile_read_i8(f))
	e.Field76 = int32(nox_memfile_read_i8(f))
	e.Field80 = int32(nox_memfile_read_i8(f))
	e.Priority = int32(nox_memfile_read_i8(f))
	if e.Priority >= 3 {
		return 0
	}
	readSoundSamples(f, dst, e, true)
	e.Enabled = 1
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
	(*soundInstance)(unsafe.Pointer(v4)).Priority = 2
	C.sub_452510(C.int(uintptr(unsafe.Pointer(v4))))
}
