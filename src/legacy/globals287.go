package legacy

/*
#include "client__gui__servopts__guiserv.h"
#include "common__strman.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "server__script__activator.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__servopts__playrlst.h"
#include "client__system__parsecmd.h"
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
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"

extern nox_window* dword_5d4594_1046512;
extern uint32_t dword_587000_129656;
extern uint32_t dword_5d4594_1046360;
extern uint32_t dword_5d4594_1046524;
extern uint32_t dword_5d4594_1046356;
extern uint32_t dword_5d4594_1046540;
extern uint32_t dword_5d4594_1046536;
extern uint32_t dword_5d4594_1046528;
extern uint32_t dword_5d4594_1046500;
extern uint32_t dword_5d4594_1046520;
extern uint32_t dword_5d4594_1046504;
extern uint32_t dword_5d4594_1046516;
extern uint32_t dword_5d4594_1046532;
extern uint32_t dword_5d4594_1046508;
extern uint32_t dword_5d4594_1046496;
extern unsigned int dword_5d4594_1046492;
extern int nox_win_width;
extern uint32_t nox_color_white_2523948;

extern uint32_t nox_xxx_respawnAllow_587000_205200;
extern uint32_t dword_5d4594_1568028;
extern uint32_t dword_5d4594_600116;
extern uint32_t dword_5d4594_1568300;
extern uint32_t dword_5d4594_1563096;
extern uint32_t dword_5d4594_608316;
extern uint32_t dword_5d4594_1568024;
extern uint32_t dword_5d4594_1599656;
*/
import "C"
import (
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// =============================================================================
// client__gui__servopts__guiserv.c
// =============================================================================

type noxGuiGamemode287 struct {
	name  string
	title *C.wchar2_t
	mode  uint32
	hide  bool
}

var noxGuiGamemodes287 = []noxGuiGamemode287{
	{name: "CTF", mode: 0x20, hide: false},
	{name: "Arena", mode: 0x100, hide: false},
	{name: "Highlander", mode: 0x400, hide: false},
	{name: "KotR", mode: 0x10, hide: false},
	{name: "Flagball", mode: 0x40, hide: false},
	{name: "Quest", mode: 0x1000, hide: true},
	{name: "Noxworld.c:Chat", mode: 0x80, hide: false},
}

var noxGuiGamemodeLoaded287 bool

const guiservFile287 = "C:\\NoxPost\\src\\client\\Gui\\ServOpts\\guiserv.c"

func nox_gui_gamemode_load_457410() {
	if noxGuiGamemodeLoaded287 {
		return
	}
	for i := range noxGuiGamemodes287 {
		p := &noxGuiGamemodes287[i]
		if p.name == "" {
			break
		}
		p.title = C.nox_strman_loadString_40F1D0(internCStr(p.name), nil, internCStr(guiservFile287), 212)
	}
	noxGuiGamemodeLoaded287 = true
}

//export nox_xxx_guiServerOptionsGetGametypeName_4573C0
func nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode C.short) *C.wchar2_t {
	m := uint32(uint16(mode) & 0x17F0)
	if !noxGuiGamemodeLoaded287 {
		nox_gui_gamemode_load_457410()
	}
	for i := range noxGuiGamemodes287 {
		if noxGuiGamemodes287[i].mode == m {
			return noxGuiGamemodes287[i].title
		}
	}
	return noxGuiGamemodes287[1].title
}

func sub_457A10() {
	v0 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10120)
	v1 := unsafe.Slice((*uint32)(unsafe.Pointer(v0)), 64)

	maxW := C.int(0)
	cnt := C.int(0)
	for i := range noxGuiGamemodes287 {
		p := &noxGuiGamemodes287[i]
		if p.hide {
			continue
		}
		cnt++
		var w C.int
		C.nox_xxx_drawGetStringSize_43F840(unsafe.Pointer(uintptr(v1[59])), p.title, &w, nil, 0)
		if w > maxW {
			maxW = w
		}
	}
	v3 := cnt * (C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(v1[59]))) + 1)
	v1[7] = v1[5] + uint32(v3) + 2
	v1[3] = uint32(v3) + 2
	v6 := uint32(maxW) + 7
	v7 := v1[6] - v6
	v1[2] = v6
	v1[4] = v7
}

func sub_459650(title *C.wchar2_t) int {
	for i := range noxGuiGamemodes287 {
		p := &noxGuiGamemodes287[i]
		if C.nox_wcscmp(p.title, title) == 0 {
			return int(p.mode)
		}
	}
	return 0
}

//export sub_459C10
func sub_459C10() C.int {
	v0 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10119)
	if v0 == nil {
		return 0
	}
	return C.int(sub_459650(&v0.draw_data.text[0]))
}

func nox_xxx_windowServerOptionsFillGametypeList_4596A0() {
	v0 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10120)
	C.nox_window_call_field_94_fnc(v0, 16399, 0, 0, nil, 0)
	for i := range noxGuiGamemodes287 {
		p := &noxGuiGamemodes287[i]
		if !p.hide {
			C.nox_window_call_field_94_fnc(v0, 16397, C.int(uintptr(unsafe.Pointer(p.title))), -1, nil, 0)
		}
	}
}

//export nox_xxx_guiServerOptsLoad_457500
func nox_xxx_guiServerOptsLoad_457500() C.int {
	if C.nox_gui_xxx_check_446360() == 0 {
		if C.dword_5d4594_1046492 != 0 {
			C.nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
			C.nox_xxx_guiServerOptionsTryHide_4574D0()
			return 1
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.sub_459D50(1)
			if C.dword_587000_129656 != 0 {
				C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045956)))
			}
		}
		v1 := int(C.nox_strman_get_lang_code())
		if C.nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
			v1 = 2
		}
		fname := *(**C.char)(memmap.PtrOff(0x587000, uintptr(129760+4*v1)))
		root := C.nox_new_window_from_file(fname, unsafe.Pointer(C.nox_xxx_guiServerOptionsProcPre_4585D0))
		rootI := C.int(uintptr(unsafe.Pointer(root)))
		C.dword_5d4594_1046492 = C.uint(uintptr(unsafe.Pointer(root)))
		C.nox_draw_setTabWidth_43FE20(100)
		rootW := uint32(root.width)
		C.nox_window_setPos_46A9B0(root, C.int(int32(C.nox_win_width)-int32(rootW)-10), 0)
		C.nox_xxx_wndSetWindowProc_46B300(rootI, (*[0]byte)(C.nox_xxx_guiServerOptionsProc_458590))
		C.nox_xxx_wndSetDrawFn_46B340(rootI, (*[0]byte)(C.nox_xxx_windowServerOptionsDrawProc_458500))
		C.dword_5d4594_1046512 = C.nox_xxx_wndGetChildByID_46B0C0(root, 10101)
		C.dword_5d4594_1046496 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10114))))
		C.dword_5d4594_1046500 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10183))))
		C.dword_5d4594_1046504 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10197))))
		C.dword_5d4594_1046508 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10199))))
		C.dword_5d4594_1046524 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10150))))
		C.dword_5d4594_1046516 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10134))))
		C.dword_5d4594_1046520 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10135))))
		C.dword_5d4594_1046536 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, 10153))))
		v2 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10331)
		C.nox_gui_winSetFunc96_46B070(v2, unsafe.Pointer(C.nox_xxx_options_457AA0))
		v3 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10333)
		C.nox_gui_winSetFunc96_46B070(v3, unsafe.Pointer(C.nox_xxx_options_457B00))

		w500 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046500)))
		w508 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046508)))
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1046524), rootI)
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1046532), rootI)
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1046536), rootI)
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1046500), rootI)
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1046504), rootI)
		C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1046508), rootI)
		C.nox_xxx_wndSetProc_46B2C0(C.int(C.dword_5d4594_1046524), (*[0]byte)(C.nox_xxx_guiServerOptionsProcPre_4585D0))
		C.nox_xxx_wndSetProc_46B2C0(C.int(C.dword_5d4594_1046532), (*[0]byte)(C.nox_xxx_guiServerOptionsProcPre_4585D0))
		C.nox_xxx_wndSetProc_46B2C0(C.int(C.dword_5d4594_1046536), (*[0]byte)(C.nox_xxx_guiServerOptionsProcPre_4585D0))
		C.nox_xxx_wndSetProc_46B2C0(C.int(C.dword_5d4594_1046500), (*[0]byte)(C.nox_xxx_guiServerOptionsProcPre_4585D0))
		C.nox_xxx_wndSetProc_46B2C0(C.int(C.dword_5d4594_1046504), (*[0]byte)(C.nox_xxx_guiServerOptionsProcPre_4585D0))
		C.nox_xxx_wndSetProc_46B2C0(C.int(C.dword_5d4594_1046508), (*[0]byte)(C.nox_xxx_guiServerOptionsProcPre_4585D0))

		*memmap.PtrUint32(0x5D4594, 1046352) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970(internCStr("UITabs1")))))
		C.dword_5d4594_1046356 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970(internCStr("UITabs2")))))
		C.dword_5d4594_1046360 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970(internCStr("UITabs3")))))

		w496 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046496)))
		v4 := (*listBoxState)(w496.widget_data)
		v14 := C.nox_xxx_gLoadImg_42F970(internCStr("UISlider"))
		v5 := C.nox_xxx_gLoadImg_42F970(internCStr("UISliderLit"))
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(w500, 10182)
		v7 := C.nox_xxx_wndGetChildByID_46B0C0(w500, 10180)
		v15 := C.nox_xxx_wndGetChildByID_46B0C0(w500, 10181)
		v6Field100 := v6.field_100
		v6Field100.width = 16
		v6Field100.height = 10
		C.sub_4B5700(v6, nil, nil, unsafe.Pointer(v14), unsafe.Pointer(v5), unsafe.Pointer(v5))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v6))), C.int(C.dword_5d4594_1046496))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v7))), C.int(C.dword_5d4594_1046496))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v15))), C.int(C.dword_5d4594_1046496))
		v4.Slider = uint32(uintptr(unsafe.Pointer(v6)))
		v4.Up = uint32(uintptr(unsafe.Pointer(v7)))
		v4.Down = uint32(uintptr(unsafe.Pointer(v15)))

		v8 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10160)
		v8.draw_data.field_0 |= 4
		v9 := C.sub_4165D0(0)
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.sub_4161E0()
		}
		nox_gui_gamemode_load_457410()
		C.sub_457B60(C.int(uintptr(unsafe.Pointer(v9))))
		sub_457A10()
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.sub_4165F0(0, 1)
			C.sub_4165D0(1)
		} else {
			v10 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10159)
			v11 := C.nox_strman_loadString_40F1D0(internCStr("servopts.wnd:teams"), nil, internCStr(guiservFile287), 1811)
			C.nox_window_call_field_94_fnc(v10, 16385, C.int(uintptr(unsafe.Pointer(v11))), -1, nil, 0)
			v12 := C.nox_strman_loadString_40F1D0(internCStr("servopts.wnd:TeamTT"), nil, internCStr(guiservFile287), 1812)
			C.nox_xxx_wndWddSetTooltip_46B000(&v10.draw_data, v12)
			v13 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10149)
			C.nox_window_set_hidden(v13, 0)
			C.nox_window_set_hidden(w508, 1)
			C.sub_46ACE0((*C.uint)(unsafe.Pointer(root)), 10145, 10146, 1)
		}
		if C.dword_587000_129656 != 0 {
			if C.sub_4D6F30() != 0 || C.nox_xxx_isQuest_4D6F50() != 0 {
				s, freeS := alloc.CString16("execrul OTQuest.rul")
				C.nox_server_parseCmdText_443C80((*C.wchar2_t)(unsafe.Pointer(s)), 1)
				freeS()
			} else if C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING) {
				s, freeS := alloc.CString16("execrul server.rul")
				C.nox_server_parseCmdText_443C80((*C.wchar2_t)(unsafe.Pointer(s)), 1)
				freeS()
			}
		}
		C.dword_587000_129656 = 0
	}
	return 1
}

//export nox_xxx_options_457AA0
func nox_xxx_options_457AA0(a1 C.int, a2 *C.uint8_t) C.int {
	var v2 *C.wchar2_t
	if (*a2 & 4) != 0 {
		v2 = C.nox_strman_loadString_40F1D0(internCStr("AutoAssignOnTT"), nil, internCStr(guiservFile287), 446)
	} else {
		v2 = C.nox_strman_loadString_40F1D0(internCStr("AutoAssignOffTT"), nil, internCStr(guiservFile287), 450)
	}
	C.nox_xxx_cursorSetTooltip_4776B0(v2)
	return 1
}

//export nox_xxx_options_457B00
func nox_xxx_options_457B00(a1 C.int, a2 *C.uint8_t) C.int {
	var v2 *C.wchar2_t
	if (*a2 & 4) != 0 {
		v2 = C.nox_strman_loadString_40F1D0(internCStr("TeamDamageOnTT"), nil, internCStr(guiservFile287), 465)
	} else {
		v2 = C.nox_strman_loadString_40F1D0(internCStr("TeamDamageOffTT"), nil, internCStr(guiservFile287), 469)
	}
	C.nox_xxx_cursorSetTooltip_4776B0(v2)
	return 1
}

//export sub_457FE0
func sub_457FE0() C.int {
	v0 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10210)
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1045700))
	if bool(C.nox_common_gameFlags_check_40A5C0(0x4000)) {
		v5 := C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:Individual"), nil, internCStr(guiservFile287), 380)
		v1 := C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:Ladder"), nil, internCStr(guiservFile287), 379)
		c287_swprintf2w(dst, v1, v5)
	} else if bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
		v6 := C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:Clan"), nil, internCStr(guiservFile287), 385)
		v2 := C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:Ladder"), nil, internCStr(guiservFile287), 384)
		c287_swprintf2w(dst, v2, v6)
	} else {
		v3 := C.nox_strman_loadString_40F1D0(internCStr("WindowDir:Empty"), nil, internCStr(guiservFile287), 389)
		c287_swprintf0(dst, v3)
	}
	return C.int(C.nox_window_call_field_94_fnc(v0, 16385, C.int(uintptr(unsafe.Pointer(dst))), -1, nil, 0))
}

//export sub_4580E0
func sub_4580E0(a1 C.int) C.int {
	dst1 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1045968))
	dst2 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1046096))
	dst3 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1046224))

	v1 := C.nox_strman_loadString_40F1D0(internCStr("SettingsMsg"), nil, internCStr(guiservFile287), 736)
	c287_swprintf1i(dst1, v1, a1)
	if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		v2 := C.nox_strman_loadString_40F1D0(internCStr("GameType"), nil, internCStr(guiservFile287), 739)
		c287_swprintf0(dst2, v2)
	} else {
		v3 := C.short(C.nox_common_gameFlags_getVal_40A5B0())
		v10 := nox_xxx_guiServerOptionsGetGametypeName_4573C0(v3)
		v4 := C.nox_strman_loadString_40F1D0(internCStr("GameTypeIs"), nil, (*C.char)(memmap.PtrOff(0x587000, 131072)), 743)
		c287_swprintf1i(dst2, v4, C.int(uintptr(unsafe.Pointer(v10))))
	}
	var v5 *C.wchar2_t
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		v5 = C.nox_strman_loadString_40F1D0(internCStr("GoMessage"), nil, internCStr(guiservFile287), 748)
	} else {
		v5 = C.nox_strman_loadString_40F1D0(internCStr("OptsMessage"), nil, internCStr(guiservFile287), 752)
	}
	c287_swprintf0(dst3, v5)
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492)))
	v6 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10121)
	C.nox_window_call_field_94_fnc(v6, 16385, C.int(uintptr(unsafe.Pointer(dst1))), -1, nil, 0)
	v7 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10118)
	C.nox_window_call_field_94_fnc(v7, 16385, C.int(uintptr(unsafe.Pointer(dst2))), -1, nil, 0)
	v8 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10117)
	return C.int(C.nox_window_call_field_94_fnc(v8, 16385, C.int(uintptr(unsafe.Pointer(dst3))), -1, nil, 0))
}

//export nox_client_guiserv_updateMapList_458230
func nox_client_guiserv_updateMapList_458230(mode C.int, current *C.char, a3 C.bool) {
	base, freeV19 := alloc.New(server.Settings2{})
	defer freeV19()
	custom, freeV20 := alloc.New(server.Settings2{})
	defer freeV20()
	v21Buf, freeV21 := alloc.New([100]uint16{})
	defer freeV21()

	w496 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046496)))

	C.nox_window_call_field_94_fnc(w496, 16399, 0, 0, nil, 0)
	v18 := -1
	*memmap.PtrUint32(0x5D4594, 1046552) = uint32(mode)
	v17 := 0
	for it := C.nox_common_maplist_first_4D09B0(); it != nil; it = C.nox_common_maplist_next_4D09C0(it) {
		if it.field_6 == 0 {
			continue
		}
		if (C.sub_4CFFC0(C.int(uintptr(unsafe.Pointer(it)))) & mode) == 0 {
			continue
		}
		alloc.StrCopy(base.Field0[:], alloc.GoString((*byte)(unsafe.Pointer(&it.name[0]))))
		*custom = *base
		C.sub_57A1E0((*C.int)(unsafe.Pointer(base)), nil, nil, 1, C.short(mode))
		C.sub_57A1E0((*C.int)(unsafe.Pointer(custom)), internCStr("user.rul"), nil, 3, C.short(mode))
		v6 := C.int(-1)
		if !sameRuleMasks(base, custom) {
			v6 = 6
		}
		v16 := C.int(it.field_8_1)
		v15 := C.int(it.field_8_0)
		v9 := C.nox_strman_loadString_40F1D0(internCStr("RecPlayers"), nil, internCStr(guiservFile287), 823)
		c287_swprintf_sii((*C.wchar2_t)(unsafe.Pointer(&v21Buf[0])), v9, &it.name[0], v15, v16)
		C.nox_window_call_field_94_fnc(w496, 16397, C.int(uintptr(unsafe.Pointer(v21Buf))), v6, nil, 0)
		if C.nox_strcmpi(current, &it.name[0]) == 0 {
			v18 = v17
			C.nox_window_call_field_94_fnc(w496, 16403, C.int(v17), 0, nil, 0)
			C.nox_window_call_field_94_fnc(w496, 16412, C.int(v17), 0, nil, 0)
		}
		v17++
	}
	if v18 < 0 {
		C.nox_window_call_field_94_fnc(w496, 16403, 0, 0, nil, 0)
		C.nox_window_call_field_94_fnc(w496, 16412, 0, 0, nil, 0)
	}
	if !bool(a3) {
		return
	}
	v11 := C.sub_4165B0()
	v12 := C.int(C.nox_window_call_field_94_fnc(w496, 16404, 0, 0, nil, 0))
	if v12 < 0 {
		*(*byte)(unsafe.Pointer(v11)) = 0
	} else {
		v13 := C.int(C.nox_window_call_field_94_fnc(w496, 16406, v12, 0, nil, 0))
		c287_sprintf_W((*C.char)(unsafe.Pointer(&v21Buf[0])), v13)
		s := alloc.GoString((*byte)(unsafe.Pointer(&v21Buf[0])))
		if idx := strings.IndexByte(s, '\t'); idx >= 0 {
			s = s[:idx]
		}
		if s == "" {
			*(*byte)(unsafe.Pointer(v11)) = 0
		} else {
			alloc.StrCopy(unsafe.Slice((*byte)(unsafe.Pointer(v11)), 256), s)
		}
	}
	C.sub_57A1E0((*C.int)(unsafe.Pointer(v11)), internCStr("user.rul"), nil, 7, C.short(mode))
	sub_459880(C.int(uintptr(unsafe.Pointer(v11))))
}

//export nox_xxx_guiServerOptionsProcPre_4585D0
func nox_xxx_guiServerOptionsProcPre_4585D0(a1 C.int, a2 C.uint, a3 C.int, a4 C.int) C.int {
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492)))
	wA3 := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a3))))

	if a2 > 16391 {
		if a2 == 16400 {
			v28 := C.nox_xxx_wndGetID_46B0A0(wA3) - 10114
			if v28 != 0 {
				if v28 == 6 {
					v29 := unsafe.Pointer(C.sub_4165B0())
					v30 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10119)
					v31 := C.int(C.nox_window_call_field_94_fnc(wA3, 16404, 0, 0, nil, 0))
					data32 := (*listBoxState)(wA3.widget_data)
					cnt := data32.Used
					if v31 >= 0 && int16(v31) < cnt {
						v32 := (*C.wchar2_t)(unsafe.Pointer(uintptr(C.nox_window_call_field_94_fnc(wA3, 16406, a4, 0, nil, 0))))
						C.nox_window_call_field_94_fnc(v30, 16385, C.int(uintptr(unsafe.Pointer(v32))), -1, nil, 0)
						p26 := &(*server.Settings2)(v29).Field52
						v33 := *p26 & 0x17F0
						*p26 &= 0xE80F
						*p26 |= uint16(sub_459650(v32))
						if v33 != (*p26 & 0x17F0) {
							nox_client_guiserv_updateMapList_458230(C.int(*p26), (*C.char)(memmap.PtrOff(0x5D4594, 1046556)), true)
						}
						C.nox_window_set_hidden(wA3, 1)
						C.nox_xxx_wndClearCaptureMain_46ADE0(wA3)
						(*server.Settings2)(v29).Field54 = uint16(C.nox_xxx_servGamedataGet_40A020(C.short(*p26)))
						(*server.Settings2)(v29).Field56 = uint8(C.sub_40A180(C.short(*p26)))
						C.sub_457460(C.int(uintptr(v29)))
						C.sub_459D50(1)
						if (*p26 & 0x1000) != 0 {
							C.nox_xxx_spellEnableAll_424BD0()
							sub_4537F0()
							C.sub_459700()
						}
						v34 := uint32(*p26)
						C.sub_457F30(C.int((v34 >> 12) & 1))
						return 1
					}
				}
			} else if C.int(C.nox_window_call_field_94_fnc(wA3, 16404, 0, 0, nil, 0)) >= 0 {
				v35 := C.int(C.nox_window_call_field_94_fnc(wA3, 16406, a4, 0, nil, 0))
				v42Buf, freeV42 := alloc.New([100]byte{})
				defer freeV42()
				c287_sprintf_W((*C.char)(unsafe.Pointer(&v42Buf[0])), v35)
				s := alloc.GoString((*byte)(unsafe.Pointer(&v42Buf[0])))
				if idx := strings.IndexByte(s, '\t'); idx >= 0 {
					s = s[:idx]
				}
				v37 := unsafe.Pointer(C.sub_4165B0())
				alloc.StrCopy(unsafe.Slice((*byte)(v37), 256), s)
				C.sub_57A1E0((*C.int)(v37), internCStr("user.rul"), nil, 7, C.short((*server.Settings2)(v37).Field52))
				sub_459880(C.int(uintptr(v37)))
				C.sub_459D50(1)
			}
		}
		return 1
	}

	if a2 == 16391 {
		v9 := C.nox_xxx_wndGetID_46B0A0(wA3)
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch v9 {
		case 10119:
			v26 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10120)
			C.nox_window_set_hidden(v26, 0)
			C.nox_xxx_wndSetCaptureMain_46ADC0(v26)
			C.nox_xxx_wndShowModalMB_46A8C0(v26)
			nox_xxx_windowServerOptionsFillGametypeList_4596A0()
			return 1
		case 10122:
			v27 := C.int(bool2int((wA3.draw_data.field_0 & 4) != 0))
			if !bool(C.nox_common_gameFlags_check_40A5C0(49152)) {
				C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046500))), v27)
				C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046504))), v27)
			}
			C.sub_459D50(1)
			return 1
		case 10141:
			C.sub_459700()
			return 1
		case 10145:
			v18 := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(1))
			C.sub_459AA0(v18)
			C.sub_4165F0(1, 0)
			v19 := int(C.nox_xxx_getTeamCounter_417DD0())
			if bool(C.nox_common_gameFlags_check_40A5C0(128)) && ((*server.Settings2)(v18).Field52&0x60) != 0 {
				v20 := int16((*server.Settings2)(v18).Field52)
				v21 := v19 <= 2
				if v20 >= 0 && v19 < 2 {
					v22 := C.nox_strman_loadString_40F1D0(internCStr("NeedTeams"), nil, internCStr(guiservFile287), 1363)
					C.nox_xxx_dialogMsgBoxCreate_449A10(root, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1046560)), v22, 56, unsafe.Pointer(C.sub_459150), nil)
					C.sub_44A360(1)
					return 1
				}
				if !v21 {
					v38 := C.nox_strman_loadString_40F1D0(internCStr("TooManyTeams"), nil, internCStr(guiservFile287), 1371)
					v23 := C.nox_strman_loadString_40F1D0(internCStr("Notice"), nil, internCStr(guiservFile287), 1370)
					C.nox_xxx_dialogMsgBoxCreate_449A10(root, v23, v38, 33, nil, nil)
					C.sub_44A360(1)
					return 1
				}
			} else if bool(C.nox_common_gameFlags_check_40A5C0(128)) && bool(C.nox_common_gameFlags_check_40A5C0(16)) &&
				bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) && v19 > 2 {
				v39 := C.nox_strman_loadString_40F1D0(internCStr("TooManyTeams"), nil, internCStr(guiservFile287), 1384)
				v24 := C.nox_strman_loadString_40F1D0(internCStr("Notice"), nil, internCStr(guiservFile287), 1383)
				C.nox_xxx_dialogMsgBoxCreate_449A10(root, v24, v39, 33, nil, nil)
				C.sub_44A360(1)
				return 1
			}
			C.sub_459150()
			return 1
		case 10146:
			v25 := unsafe.Pointer(C.sub_4165B0())
			if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
				if (*server.Settings2)(v25).Field52&0x8000 != 0 {
					C.nox_server_teamsZzz_419030(1)
				}
				(*server.Settings2)(v25).Field52 &= 0x3FFF
			}
			C.nox_xxx_guiServerOptionsHide_4597E0(0)
			return 1
		case 10149:
			C.nox_xxx_guiServerOptionsHide_4597E0(0)
			return 1
		case 10152:
			v10 := (*C.int)(unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(1)))
			C.nox_xxx_loadAdvancedWnd_4BDC10(v10)
			return 1
		case 10159:
			v11 := uintptr(unsafe.Pointer(wA3.parent))
			C.sub_46B120(wA3, nil)
			C.sub_46B120(wA3, (*C.nox_window)(unsafe.Pointer(v11)))
			v12 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10196)
			if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				C.nox_window_set_hidden(v12, 0)
				C.sub_46ACE0((*C.uint)(unsafe.Pointer(root)), 10161, 10163, 0)
				C.sub_46AD20((*C.uint)(unsafe.Pointer(root)), 10161, 10163, 1)
				C.sub_4593B0(0)
				v13 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10163)
				v13.draw_data.field_0 |= 4
				v14 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10161)
				v14.draw_data.field_0 &^= 4
				v15 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10162)
				v15.draw_data.field_0 &^= 4
				C.sub_46ACE0((*C.uint)(unsafe.Pointer(root)), 10141, 10141, 1)
			} else {
				C.nox_window_set_hidden(v12, 1)
				C.dword_5d4594_1046532 = C.uint32_t(C.nox_xxx_guiServerPlayersLoad_456270(C.int(uintptr(unsafe.Pointer(root)))))
				C.sub_46ACE0((*C.uint)(unsafe.Pointer(root)), 10141, 10141, 1)
			}
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046524))), 1)
			return 1
		case 10160:
			v16 := uintptr(unsafe.Pointer(wA3.parent))
			C.sub_46B120(wA3, nil)
			C.sub_46B120(wA3, (*C.nox_window)(unsafe.Pointer(v16)))
			if C.dword_5d4594_1046532 != 0 {
				C.sub_456D60(1)
				C.dword_5d4594_1046532 = 0
			}
			if C.dword_5d4594_1046528 != 0 {
				C.sub_4557D0(1)
				C.dword_5d4594_1046528 = 0
			}
			if C.dword_5d4594_1046536 != 0 {
				C.sub_4AD820()
				C.dword_5d4594_1046540 = 0
			}
			C.sub_46ACE0((*C.uint)(unsafe.Pointer(root)), 10161, 10163, 1)
			if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				C.sub_46ACE0((*C.uint)(unsafe.Pointer(root)), 10141, 10141, 0)
			}
			v17 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10196)
			C.nox_window_set_hidden(v17, 1)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046524))), 0)
			return 1
		case 10161:
			C.sub_4593B0(1)
			return 1
		case 10162:
			C.sub_4593B0(2)
			return 1
		case 10163:
			C.sub_4593B0(0)
			return 1
		case 10330:
			w508 := (*C.uint)(unsafe.Pointer(uintptr(C.dword_5d4594_1046508)))
			if bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
				C.nox_xxx_toggleAllTeamFlags_418690(0)
				C.nox_server_teamsZzz_419030(1)
				C.sub_46AD20(w508, 10331, 10333, 0)
			} else {
				C.nox_xxx_wndGuiTeamCreate_4185B0()
				if bool(C.nox_xxx_CheckGameplayFlags_417DA0(2)) {
					C.sub_4181F0(0)
				} else {
					C.nox_xxx_toggleAllTeamFlags_418690(1)
				}
				C.sub_46AD20(w508, 10331, 10333, 1)
			}
			return 1
		case 10331:
			if bool(C.nox_xxx_CheckGameplayFlags_417DA0(2)) {
				C.nox_xxx_UnsetGameplayFlags_417D70(2)
				C.nox_xxx_toggleAllTeamFlags_418690(1)
			} else {
				C.nox_xxx_toggleAllTeamFlags_418690(0)
				C.sub_418390()
			}
			return 1
		case 10332:
			C.sub_4181F0(1)
			return 1
		case 10333:
			if bool(C.nox_xxx_CheckGameplayFlags_417DA0(1)) {
				C.nox_xxx_UnsetGameplayFlags_417D70(1)
			} else {
				C.nox_xxx_SetGameplayFlag_417D50(1)
			}
			return 1
		default:
			return 1
		}
	}

	if a2 == 23 {
		return 0
	}
	if a2 != 16387 {
		return 1
	}
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(root, a4)
	v5 := unsafe.Pointer(C.sub_4165B0())
	if v4 == nil {
		return 0
	}
	if uint16(a3) == 1 {
		if a4 == 10101 {
			v4.draw_data.text_color = C.uint32_t(C.nox_color_white_2523948)
			return 1
		}
		return 1
	}
	v7 := C.int(C.nox_window_call_field_94_fnc(v4, 16413, 0, 0, nil, 0))
	v41Buf, freeV41 := alloc.New([100]byte{})
	defer freeV41()
	c287_sprintf_W((*C.char)(unsafe.Pointer(&v41Buf[0])), v7)
	if v41Buf[0] == 0 {
		return 1
	}
	s41 := alloc.GoString((*byte)(unsafe.Pointer(&v41Buf[0])))
	v8 := parseAtoi287(s41)
	if v8 < 0 {
		v8 = 0
	}
	if a4 == 10101 {
		v4.draw_data.text_color = C.uint32_t(C.nox_color_rgb_4344A0(230, 165, 65))
		alloc.StrCopy((*server.Settings2)(v5).Field0[9:], s41)
		C.nox_xxx_gameSetServername_40A440((*C.char)(unsafe.Pointer(&v41Buf[0])))
		return 1
	}
	if a4 == 10134 {
		(*server.Settings2)(v5).Field54 = uint16(v8)
		C.sub_459D50(1)
		return 1
	}
	if a4 != 10135 {
		return 1
	}
	if v8 > 255 {
		v8 = 255
		w255, freeW255 := alloc.CString16("255")
		C.nox_window_call_field_94_fnc(v4, 16414, C.int(uintptr(unsafe.Pointer(w255))), -1, nil, 0)
		freeW255()
	}
	(*server.Settings2)(v5).Field56 = uint8(v8)
	C.sub_459D50(1)
	return 1
}

func parseAtoi287(s string) int {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	if s == "" {
		return 0
	}
	i := 0
	if s[0] == '+' || s[0] == '-' {
		i = 1
	}
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || (i == 1 && (s[0] == '+' || s[0] == '-')) {
		return 0
	}
	v, _ := strconv.Atoi(s[:i])
	return v
}

//export sub_459880
func sub_459880(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := (*server.Settings2)(p).Field52
	w516 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046516)))
	w520 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046520)))
	var v2 *C.wchar2_t
	if (v1 & 0x20) != 0 {
		if (*server.Settings2)(p).Field57 == 0 && bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_wnd_46ABB0(w516, 1)
			C.nox_xxx_wnd_46ABB0(w520, 1)
		}
		v2 = C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:CaptureLimit"), nil, internCStr(guiservFile287), 1900)
	} else {
		lo := (*server.Settings2)(p).Field57
		if (v1 & 0x400) != 0 {
			if lo == 0 && bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				C.nox_xxx_wnd_46ABB0(w516, 1)
				C.nox_xxx_wnd_46ABB0(w520, 1)
			}
			v2 = C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:DeathLimit"), nil, internCStr(guiservFile287), 1912)
		} else {
			if lo == 0 && bool(C.nox_common_gameFlags_check_40A5C0(1)) && !bool(C.nox_common_gameFlags_check_40A5C0(49152)) {
				C.nox_xxx_wnd_46ABB0(w516, 1)
				C.nox_xxx_wnd_46ABB0(w520, 1)
			}
			v2 = C.nox_strman_loadString_40F1D0(internCStr("Servopts.wnd:KillLimit"), nil, internCStr(guiservFile287), 1926)
		}
	}
	C.nox_wcscpy(&w516.draw_data.text[0], v2)
	sub_4580E0(a1)
	C.sub_459A40((*C.char)(unsafe.Pointer(&(*server.Settings2)(p).Field0[9])))
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) && !bool(C.nox_common_gameFlags_check_40A5C0(49152)) {
		en := C.int(bool2int((*server.Settings2)(p).Field57 == 0))
		C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046500))), en)
		C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046504))), en)
	}
	v4 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10122)
	f9 := &v4.draw_data.field_0
	if (*server.Settings2)(p).Field57 != 0 {
		*f9 |= 4
	} else {
		*f9 &^= 4
	}
	C.sub_453F70(unsafe.Pointer(&(*server.Settings2)(p).Field24))
	C.sub_4535E0((*C.int)(unsafe.Pointer(&(*server.Settings2)(p).Field44)))
	return C.sub_4535F0(C.int((*server.Settings2)(p).Field48))
}

//export sub_459CD0
func sub_459CD0() C.int {
	result := C.int(C.dword_5d4594_1046492)
	if C.dword_5d4594_1046492 != 0 {
		var v1 uint8
		if C.sub_40A740() != 0 || bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
			v1 = uint8(C.sub_417DE0())
		} else {
			v1 = uint8(C.nox_xxx_getTeamCounter_417DD0())
		}
		v2 := C.nox_strman_loadString_40F1D0(internCStr("NumTeamsMsg"), nil, internCStr(guiservFile287), 2071)
		dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1046364))
		c287_swprintf1i(dst, v2, C.int(v1))
		v3 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10110)
		result = C.int(C.nox_window_call_field_94_fnc(v3, 16385, C.int(uintptr(unsafe.Pointer(dst))), -1, nil, 0))
	}
	return result
}

// =============================================================================
// server__system__server.c
// =============================================================================

//export sub_426060
func sub_426060() {
	C.dword_5d4594_608316 = 0
	C.dword_5d4594_600116 = C.uint32_t(time.Now().Unix())
	v7 := C.sub_5545A0()
	v0 := C.sub_554230()
	C.sub_4282D0(v0, C.int(v7))
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			v5 := unsafe.Pointer(C.sub_416640())
			v6 := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(0))
			*memmap.PtrUint16(0x5D4594, 739396) = uint16(C.sub_40A770())
			*memmap.PtrUint32(0x5D4594, 739400) = (*server.Settings)(v5).Field40
			*memmap.PtrUint32(0x5D4594, 739404) = uint32(C.sub_4200E0())
			*memmap.PtrUint8(0x5D4594, 739412) = uint8(bool2int(((*server.Settings2)(v6).Field52 & 0xC000) != 0))
			*memmap.PtrUint32(0x5D4594, 739408) = 5
			copy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 739676)), 15), (*server.Settings2)(v6).Field0[9:])
			*memmap.PtrUint8(0x5D4594, 739691) = 0
			copy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 739420)), 8), unsafe.Slice((*byte)(v6), 8))
			*memmap.PtrUint8(0x5D4594, 739428) = 0
			C.sub_4289D0((*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 739396)))
		}
	} else {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			asPlayerS(i).Field4648 = -1
		}
		if v2 := C.nox_common_playerInfoFromNum_417090(31); v2 != nil {
			C.sub_425F10(v2)
		}
		for j := C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
			if asPlayerS(j).PlayerInd != 31 {
				C.sub_425F10(j)
			}
		}
		C.sub_426150()
		C.sub_428810(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), 0)
		*memmap.PtrUint16(0x5D4594, 599482) = 0
	}
}

//export sub_4D2160
func sub_4D2160() {
	v5 := int(C.nox_common_playerInfoCount_416F40())
	for i := C.nox_server_teamFirst_418B10(); i != nil; i = C.nox_server_teamNext_418B60(i) {
		team := asTeamP(unsafe.Pointer(i))
		p19 := team.Field76
		if AsObjectP(unsafe.Pointer(uintptr(p19))).InvHolder == nil && C.sub_418BC0(C.int(uintptr(unsafe.Pointer(i)))) != 0 {
			var j *C.nox_playerInfo
			for {
				v2 := nox_common_randomInt_415FA0(0, v5-1)
				for j = C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
					if v2 == 0 {
						break
					}
					v2--
				}
				v4 := asPlayerS(j).PlayerUnit
				if v4 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(&v4.TeamVal), C.uchar(team.IDVal)) != 0 {
					break
				}
			}
			C.sub_4F3400(C.int(uintptr(unsafe.Pointer(asPlayerS(j).PlayerUnit))), C.int(p19), 1)
		}
	}
}

//export sub_4D22B0
func sub_4D22B0() {
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		pl := asPlayerS(i)
		unit := pl.PlayerUnit
		if unit != nil {
			ud := (*server.PlayerUpdateData)(unit.UpdateData)
			if s280 := ud.Trade70; s280 != nil {
				C.nox_xxx_shopCancelSession_510DC0(unsafe.Pointer(s280))
			}
			ud.Trade70 = nil
			C.nox_xxx_playerResetControlBuffer_51AC30(C.int(pl.PlayerInd))
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				v4 := pl.Field4676
				pl.Field4676 = 0
				pl.Field4680 = v4
			}
			if C.nox_xxx_playerSetState_4FA020(asObjectC(unit), 13) == 0 ||
				!bool(C.nox_common_gameFlags_check_40A5C0(512)) {
				pl.Field4700 = 0
				v6 := (uint32(C.sub_4CFE00()) >> 1) & 1
				v5 := C.nox_xxx_gameIsSwitchToSolo_4DB240()
				C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(uintptr(unsafe.Pointer(unit))), C.int(bool2int(v5 == 0)), C.int(v6))
			}
			if (pl.Field3680 & 0x20) != 0 {
				C.nox_xxx_playerLeaveObserver_0_4E6AA0(i)
				C.nox_xxx_playerCameraUnlock_4E6040(asObjectC(unit))
			}
			unit.Field34 = gameFrame()
		}
	}
}

//export sub_4DBA30
func sub_4DBA30(a1 C.int) {
	v2 := C.nox_common_playerInfoFromNum_417090(31)
	if v2 == nil {
		return
	}
	v4 := asPlayerS(v2).PlayerUnit
	if v4 == nil {
		return
	}
	if *memmap.PtrUint32(0x5D4594, 1563128) == 0 {
		*memmap.PtrUint32(0x5D4594, 1563128) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("SaveGameLocation")))
		*memmap.PtrUint32(0x5D4594, 1563132) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("Glyph")))
	}
	if a1 == 1 {
		for v5 := C.nox_server_getFirstObject_4DA790(); v5 != nil; {
			v26 := C.nox_server_getNextObject_4DA7A0(v5)
			p5 := unsafe.Pointer(v5)
			if uint32(AsObjectP(p5).TypeInd) == *memmap.PtrUint32(0x5D4594, 1563128) {
				C.nox_xxx_unitMove_4E7010(asObjectC(v4), (*C.float2)(unsafe.Pointer(&AsObjectP(p5).PosVec)))
				v4.ScriptIDVal = AsObjectP(p5).ScriptIDVal
				AsObjectP(p5).ScriptIDVal = 0
				C.nox_xxx_delayedDeleteObject_4E5CC0(v5)
			} else {
				v6 := uint32(AsObjectP(p5).ObjClass)
				if (v6 & 2) != 0 {
					mon := (*server.MonsterUpdateData)(AsObjectP(p5).UpdateData)
					if mon.Field282_1 != 0 {
						for v8 := 0; v8 < int(mon.Field282_1); v8++ {
							p9 := (*C.int)(unsafe.Pointer(&mon.ObjectRefs[v8]))
							v10 := C.sub_4ECF10(*p9)
							*p9 = v10
							if v10 == 0 {
								mon.Field282_1 = 0
							}
						}
					}
					mon.CurrentEnemy = AsObjectP(intPtr(C.sub_4ECF10(C.int(uintptr(unsafe.Pointer(mon.CurrentEnemy))))))
					if int32(AsObjectP(p5).ObjFlags) >= 0 {
						C.sub_52BAF0(C.int(uintptr(p5)))
					}
					if v11 := C.sub_4ECF10(C.int(mon.Field98)); v11 != 0 {
						mon.Field98 = AsObjectP(intPtr(v11)).NetCode
					} else {
						mon.Field98 = 0
					}
					if v12 := C.sub_4ECF10(C.int(mon.Field300)); v12 != 0 {
						mon.Field300 = AsObjectP(intPtr(v12)).NetCode
					} else {
						mon.Field300 = 0
					}
					mon.Field304 = uint32(C.sub_4ECF10(C.int(mon.Field304)))
					if mon.Field543_0 != 0 {
						for v13 := 0; v13 < int(mon.Field543_0); v13++ {
							p14 := (*C.int)(unsafe.Pointer(&mon.Field535[v13]))
							if v15 := C.sub_4ECF10(*p14); v15 != 0 {
								*p14 = C.int(AsObjectP(intPtr(v15)).NetCode)
							} else {
								mon.Field543_0 = 0
							}
						}
					}
				} else if (v6 & 0x4000) != 0 {
					ud := AsObjectP(p5).UpdateData
					if (*elevatorState)(ud).State != 0 {
						C.nox_xxx_unitNeedSync_4E44F0(v5)
					}
				} else if (v6 & 0x8000) == 0 {
					if (v6 & 0x80) != 0 {
						ud := AsObjectP(p5).UpdateData
						if (*server.DoorUpdateData)(ud).Angle != (*server.DoorUpdateData)(ud).TargetAngle {
							C.nox_xxx_unitAddToUpdatable_4DA8D0(v5)
						}
					}
				} else {
					ud := AsObjectP(p5).UpdateData
					v23 := (*elevatorShaftState)(ud).Elevator
					if v23 != nil && (*elevatorState)(v23.UpdateData).State != 0 {
						C.nox_xxx_unitNeedSync_4E44F0(v5)
					}
				}
			}
			v5 = v26
		}
		C.nox_script_activatorResolveObjs_51B0C0()
		C.sub_516FC0()
		if C.dword_5d4594_1563096 != 0 {
			for v16 := C.nox_server_getFirstObject_4DA790(); v16 != nil; {
				next := C.nox_server_getNextObject_4DA7A0(v16)
				p16 := unsafe.Pointer(v16)
				if int32(AsObjectP(p16).ObjFlags) >= 0 && C.nox_xxx_isUnit_4E5B50(v16) != 0 {
					if (uint32(AsObjectP(p16).ObjClass)&2) != 0 && (uint32(AsObjectP(p16).ObjSubClass)&0x2000) != 0 {
						for v18 := C.nox_xxx_inventoryGetFirst_4E7980(C.int(uintptr(p16))); v18 != 0; {
							v19 := C.nox_xxx_inventoryGetNext_4E7990(v18)
							if uint32(AsObjectP(intPtr(v18)).TypeInd) == *memmap.PtrUint32(0x5D4594, 1563132) {
								C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v18)))))
							}
							v18 = v19
						}
					}
					C.nox_xxx_delayedDeleteObject_4E5CC0(v16)
				}
				v16 = next
			}
			for obj := C.nox_xxx_getFirstUpdatable2Object_4DA840(); obj != nil; {
				v21 := C.nox_xxx_getNextUpdatable2Object_4DA850(obj)
				if int32(obj.obj_flags) >= 0 && C.sub_4E5B80(obj) != 0 {
					C.nox_xxx_delayedDeleteObject_4E5CC0(obj)
				}
				obj = v21
			}
		}
	}
	pInd := C.int(asPlayerS(v2).PlayerInd)
	for i := v4.Field129; i != nil; i = i.Field128 {
		if (i.ObjClass & 2) != 0 {
			ud := (*server.MonsterUpdateData)(i.UpdateData)
			if (ud.StatusFlags & 0x80) != 0 {
				C.nox_xxx_netReportAcquireCreature_4D91A0(pInd, asObjectC(i))
				C.nox_xxx_netMarkMinimapObject_417190(pInd, asObjectC(i), 1)
				continue
			}
			if (i.ObjSubClass & 0x80) != 0 {
				C.nox_xxx_netMonitorCreature_4D9250(pInd, C.int(uintptr(unsafe.Pointer(i))))
				C.nox_xxx_netMarkMinimapObject_417190(pInd, asObjectC(i), 1)
				continue
			}
		}
	}
	C.nox_xxx_gameSetSwitchSolo_4DB220(0)
	C.dword_5d4594_1563096 = 0
	C.nox_ticks_reset_416D40()
}

//export sub_4E4170
func sub_4E4170() {
	if gameFrame()%(5*gameFPS()) == 0 {
		v0 := C.sub_4E3CA0()
		C.sub_4E3D50()
		if C.sub_4E3CA0() != v0 {
			C.sub_4E3DD0()
		}
	}
}

//export sub_4EC720
func sub_4EC720() {
	if C.dword_5d4594_1568028 == 0 {
		C.dword_5d4594_1568028 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0(internCStr("Crown")))
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4608)) {
		return
	}
	C.nox_xxx_respawnAllow_587000_205200 = 0
	for v0 := (*C.nox_respawn_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1568024))); v0 != nil; v0 = v0.next {
		if v0.pending == 0 {
			v1 := AsObjectP(unsafe.Pointer(uintptr(v0.obj)))
			v2 := false
			if v1 == nil {
				v0.pending = 1
				v0.frame = C.uint32_t(gameFrame() + 30*gameFPS())
			} else {
				v3 := uint32(v1.ObjClass)
				if (v3 & 2) != 0 {
					v4 := uint32(v1.ObjFlags)
					if (v4 & 0x20) != 0 {
						v0.obj = 0
						v0.pending = 1
						v0.frame = C.uint32_t(gameFrame() + 30*gameFPS())
					} else if (v4 & 0x8000) != 0 {
						v0.pending = 1
						v0.frame = C.uint32_t(gameFrame() + 30*gameFPS())
					}
				} else if (uint32(v1.ObjFlags) & 0x20) != 0 {
					if C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(v1.TypeInd)) != 0 {
						v2 = true
					}
					v0.obj = 0
					if v2 {
						v0.pending = 1
						v0.frame = C.uint32_t(gameFrame() + 30*gameFPS())
					}
				} else if (v3&0x3001000) != 0 || uint32(v1.TypeInd) == uint32(C.dword_5d4594_1568028) {
					if v1.InvHolder != nil || C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(v1.TypeInd)) == 0 {
						v18 := AsObjectP(unsafe.Pointer(uintptr(v0.obj)))
						if v18.InvHolder != nil &&
							C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(v18.TypeInd)) != 0 &&
							uint32(v18.TypeInd) != uint32(C.dword_5d4594_1568028) &&
							C.sub_409F40(2) != 0 {
							v0.pending = 1
							v0.frame = C.uint32_t(gameFrame() + 30*gameFPS())
						}
					} else {
						v10 := AsObjectP(unsafe.Pointer(uintptr(v0.obj)))
						if gameFrame() > 5*gameFPS()+v10.Field32 {
							v11 := float64(v0.pos.field_0) - float64(v10.PosVec.X)
							v12 := float64(v0.pos.field_4) - float64(v10.PosVec.Y)
							if v12*v12+v11*v11 > 2500.0 {
								C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-127)), (*C.float2)(unsafe.Pointer(&v10.PosVec)))
								C.nox_xxx_audCreate_501A30(283, (*C.float2)(unsafe.Pointer(&v10.PosVec)), 0, 0)
								C.nox_xxx_unitMove_4E7010(asObjectC(v10), &v0.pos)
								v13 := AsObjectP(unsafe.Pointer(uintptr(v0.obj)))
								v14 := uint32(v13.ObjClass)
								if (v14 & 0x1000) != 0 {
									C.nox_xxx_rechargeItem_53C520(C.int(uintptr(unsafe.Pointer(v13))), 100)
								} else if (v14&0x1000000) != 0 && (C.nox_xxx_weaponInventoryEquipFlags_415820(asObjectC(v13))&0x82) != 0 {
									v15 := v13.UseData.Ptr
									(*[2]byte)(v15)[1] = uint8(v0.field_48)
									(*[2]byte)(v15)[0] = uint8(v0.field_49)
								}
								v16 := AsObjectP(unsafe.Pointer(uintptr(v0.obj)))
								if v17 := v16.HealthData; v17 != nil {
									C.nox_xxx_unitSetHP_4E4560(asObjectC(v16), C.ushort(v17.Max))
								}
								C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-127)), &v0.pos)
								C.nox_xxx_audCreate_501A30(283, &v0.pos, 0, 0)
							}
						}
					}
				} else if v1.InvHolder != nil {
					v0.pending = 1
					v0.frame = C.uint32_t(gameFrame() + 30*gameFPS())
				}
			}
			if v0.pending == 0 {
				continue
			}
		}
		if !(int32(gameFrame()) >= int32(v0.frame) && C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(v0.type_id)) != 0) {
			continue
		}
		v5 := C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v0.type_id))
		v6 := asObjectS(v5)
		if v5 != nil {
			C.nox_xxx_createAt_4DAA50(v5, nil, v0.pos.field_0, v0.pos.field_4)
			C.nox_xxx_netSendPointFx_522FF0(C.char(int8(-127)), &v0.pos)
			v7 := server.Dir16(v0.dir)
			v6.Direction1 = v7
			v6.Direction2 = v7
			if (uint32(v6.ObjClass) & 0x13001000) != 0 {
				C.nox_xxx_modifSetItemAttrs_4E4990(v5, (*C.int)(unsafe.Pointer(&v0.modifiers[0])))
			}
			if (uint32(v6.ObjClass)&0x1000000) != 0 && (C.nox_xxx_weaponInventoryEquipFlags_415820(v5)&0x82) != 0 {
				v8 := v6.UseData.Ptr
				(*[2]byte)(v8)[1] = uint8(v0.field_48)
				(*[2]byte)(v8)[0] = uint8(v0.field_49)
			}
			C.nox_xxx_aud_501960(283, v5, 0, 0)
		}
		if v9 := AsObjectP(unsafe.Pointer(uintptr(v0.obj))); v9 != nil {
			if (uint32(v9.ObjClass) & 2) != 0 {
				C.nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(v9))
			}
		}
		v0.pending = 0
		v0.obj = C.uint32_t(uintptr(unsafe.Pointer(v6)))
	}
}

//export sub_4EDD70
func sub_4EDD70() C.int {
	var a3 C.float2
	var result *C.nox_object_t
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		v2 := asObjectS(i).InvFirstItem
		for v2 != nil {
			v3 := v2.InvNextItem
			if (v2.ObjClass & 0x10000000) != 0 {
				sub_4ED970(50.0, (*C.float2)(unsafe.Pointer(&asObjectS(i).PosVec)), &a3)
				C.nox_xxx_drop_4ED790(i, asObjectC(v2), &a3)
			}
			v2 = v3
		}
		result = nil
	}
	return C.int(uintptr(unsafe.Pointer(result)))
}

//export sub_4F1F20
func sub_4F1F20() {
	var a3 C.float2
	v9 := C.nox_game_getQuestStage_4E3CC0()
	if C.dword_5d4594_1568300 == 0 {
		C.dword_5d4594_1568300 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0(internCStr("RewardMarker")))
		*memmap.PtrUint32(0x5D4594, 1568304) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("RewardMarkerPlus")))
	}
	C.sub_4F2110()
	C.sub_4F2210()
	for v0 := C.nox_server_getFirstObject_4DA790(); v0 != nil; {
		v10 := C.nox_server_getNextObject_4DA7A0(v0)
		p0 := unsafe.Pointer(v0)
		v1 := uint32(AsObjectP(p0).TypeInd)
		if v1 == uint32(C.dword_5d4594_1568300) || v1 == *memmap.PtrUint32(0x5D4594, 1568304) {
			p692 := AsObjectP(p0).InitData
			if ((*rewardMarkerInit)(p692).Flags & 0x80) != 0 {
				v7 := C.nox_server_rewardgen_activateMarker_4F0720(C.int(uintptr(p0)), C.uint(v9))
				if v7 != nil {
					C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(unsafe.Pointer(v7)), nil, C.float(AsObjectP(p0).PosVec.X), C.float(AsObjectP(p0).PosVec.Y))
					p7 := unsafe.Pointer(v7)
					if (uint32(AsObjectP(p7).ObjClass)&0x1000000) != 0 && (uint32(AsObjectP(p7).ObjSubClass)&0xC) != 0 {
						if v8 := C.nox_xxx_newObjectByTypeID_4E3810(internCStr("Quiver")); v8 != nil {
							pos7 := (*C.float2)(unsafe.Pointer(&AsObjectP(p7).PosVec))
							a3 = *pos7
							sub_4ED970(30.0, pos7, &a3)
							C.nox_xxx_createAt_4DAA50(v8, nil, a3.field_0, a3.field_4)
						}
					}
				}
			}
			C.nox_xxx_delayedDeleteObject_4E5CC0(v0)
		} else if AsObjectP(p0).Init == unsafe.Pointer(C.nox_xxx_initChest_4F0400) {
			for v2 := C.nox_xxx_inventoryGetFirst_4E7980(C.int(uintptr(p0))); v2 != 0; {
				v3 := C.nox_xxx_inventoryGetNext_4E7990(v2)
				v4 := uint32(AsObjectP(intPtr(v2)).TypeInd)
				if v4 == uint32(C.dword_5d4594_1568300) || v4 == *memmap.PtrUint32(0x5D4594, 1568304) {
					v5 := C.nox_server_rewardgen_activateMarker_4F0720(v2, C.uint(v9+1))
					v2Obj := (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v2))))
					C.sub_4ED0C0(v0, v2Obj)
					C.nox_xxx_delayedDeleteObject_4E5CC0(v2Obj)
					if v5 != nil {
						C.nox_xxx_inventoryPutImpl_4F3070(v0, (*C.nox_object_t)(unsafe.Pointer(v5)), 0)
						p5 := unsafe.Pointer(v5)
						if (uint32(AsObjectP(p5).ObjClass)&0x1000000) != 0 && (uint32(AsObjectP(p5).ObjSubClass)&0xC) != 0 {
							if v6 := C.nox_xxx_newObjectByTypeID_4E3810(internCStr("Quiver")); v6 != nil {
								C.nox_xxx_inventoryPutImpl_4F3070(v0, v6, 0)
							}
						}
					}
				}
				v2 = v3
			}
		}
		v0 = v10
	}
}

//export nox_xxx_voteUptate_506F30
func nox_xxx_voteUptate_506F30() {
	for result := (*C.nox_vote_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1599656))); result != nil; {
		v1 := result.next
		switch result.kind {
		case 0, 1:
			C.sub_506F80(result)
		case 2:
			C.sub_507090(result)
		case 3:
			C.sub_507100(result)
		}
		result = v1
	}
}

//export sub_50D890
func sub_50D890() C.uint {
	if gameFrame()%(5*gameFPS()) == 0 {
		C.sub_50D8D0()
	}
	result := C.uint(gameFrame() / 15)
	if gameFrame()%15 == 0 {
		result = C.uint(C.sub_50D960())
	}
	return result
}

//export sub_51A1F0
func sub_51A1F0(a1 C.int) {
	var v21 uint32
	v23 := 0
	v1 := int(C.nox_game_getQuestStage_4E3CC0())
	v22 := v1
	v19 := C.nox_xxx_gamedataGetFloat_419D40(internCStr("QuestHardcoreStage"))
	v24 := uint32(C.nox_float2int(C.float(v19)))
	if *memmap.PtrUint32(0x5D4594, 2388668) == 0 {
		*memmap.PtrUint32(0x5D4594, 2388668) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("HecubahMarker")))
		*memmap.PtrUint32(0x5D4594, 2388672) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("NecromancerMarker")))
	}
	if v2 := C.nox_server_getFirstObject_4DA790(); v2 != nil {
		v3 := int(a1)
		for v2 != nil {
			v25 := C.nox_server_getNextObject_4DA7A0(v2)
			p2 := unsafe.Pointer(v2)
			v5 := uint32(AsObjectP(p2).ObjClass)
			if (v5&0x20) != 0 && (uint32(AsObjectP(p2).ObjSubClass)&1) != 0 {
				v21++
			} else if uint32(AsObjectP(p2).TypeInd) == *memmap.PtrUint32(0x5D4594, 2388668) {
				v23++
			}
			if (v5 & 0x20000) != 0 {
				gen := (*server.MonsterGenUpdateData)(AsObjectP(p2).UpdateData)
				params := (*generatorLimits)(unsafe.Pointer(&gen.Field80))
				if uintptr(unsafe.Pointer(gen.Field0[4*v3])) != 0 {
					switch params.Difficulty[v3] {
					case 0:
						params.MaxActive = uint8(int64(C.nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesHigh"))))
					case 1:
						params.MaxActive = uint8(int64(C.nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesNormal"))))
					case 2:
						params.MaxActive = uint8(int64(C.nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesLow"))))
					case 3:
						params.MaxActive = uint8(int64(C.nox_xxx_gamedataGetFloat_419D40(internCStr("GeneratorMaxActiveCreaturesSingular"))))
					}
					if uint32(C.nox_game_getQuestStage_4E3CC0()) >= v24 && params.Difficulty[v3] != 3 {
						params.MaxActive *= 2
					}
					if v8 := C.sub_51A500(C.int(uintptr(unsafe.Pointer(gen.Field0[4*v3])))); v8 != 0 {
						AsObjectP(p2).TypeInd = uint16(v8)
					}
				} else {
					C.nox_xxx_delayedDeleteObject_4E5CC0(v2)
				}
			}
			v2 = v25
		}
		if v21 > 1 {
			v9 := nox_common_randomInt_415FA0(0, int(v21-1))
			v10 := 0
			for v11 := C.nox_server_getFirstObject_4DA790(); v11 != nil; {
				v12 := C.nox_server_getNextObject_4DA7A0(v11)
				p11 := unsafe.Pointer(v11)
				if (uint32(AsObjectP(p11).ObjClass)&0x20) != 0 && (uint32(AsObjectP(p11).ObjSubClass)&1) != 0 {
					if v10 != v9 {
						C.nox_xxx_delayedDeleteObject_4E5CC0(v11)
					}
					v10++
				}
				v11 = v12
			}
		}
		v1 = v22
	}
	C.sub_51A940(0)
	if v1 >= 5 {
		v20 := C.nox_xxx_gamedataGetFloat_419D40(internCStr("MinionsAlwaysStage"))
		v13 := int(C.nox_float2int(C.float(v20)))
		if v1 == 5 || v1 >= v13 || ((v1&1) != 0 && nox_common_randomInt_415FA0(1, 100) >= 50) {
			C.sub_51A940(1)
			if v23 != 0 {
				v14 := nox_common_randomInt_415FA0(1, v23)
				v15 := 0
				for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
					pi := unsafe.Pointer(i)
					if uint32(AsObjectP(pi).TypeInd) == *memmap.PtrUint32(0x5D4594, 2388668) {
						v15++
						if v15 == v14 {
							C.nox_xxx_spawnHecubahQuest_51A5A0((*C.int)(unsafe.Pointer(&AsObjectP(pi).PosVec)))
						}
					}
					if uint32(AsObjectP(pi).TypeInd) == *memmap.PtrUint32(0x5D4594, 2388672) &&
						nox_common_randomInt_415FA0(1, 100) >= 50 {
						C.nox_xxx_spawnNecroQuest_51A7A0((*C.int)(unsafe.Pointer(&AsObjectP(pi).PosVec)))
					}
				}
			}
		}
	}
	for v17 := C.nox_server_getFirstObject_4DA790(); v17 != nil; {
		v18 := C.nox_server_getNextObject_4DA7A0(v17)
		tid := uint32(AsObjectP(unsafe.Pointer(v17)).TypeInd)
		if tid == *memmap.PtrUint32(0x5D4594, 2388668) {
			C.nox_xxx_delayedDeleteObject_4E5CC0(v17)
		}
		if tid == *memmap.PtrUint32(0x5D4594, 2388672) {
			C.nox_xxx_delayedDeleteObject_4E5CC0(v17)
		}
		v17 = v18
	}
}

//export nox_xxx_updateUnits_51B100_D
func nox_xxx_updateUnits_51B100_D() {
	wall := (*server.SecretWallData)(C.nox_xxx_wallSecretGetFirstWall_410780())
	v33 := false
	for ; wall != nil; wall = wall.Next {
		switch wall.State {
		case 1:
			v47 := wall.Flags
			if !((v47&4) != 0 && (v47&8) == 8) {
				v33 = false
				break
			}
			v48 := wall.Ticks - 1
			wall.Ticks = v48
			if v48 != 0 {
				v33 = false
				break
			}
			v49 := wall.X
			wall.State = 4
			v51 := wall.Y
			v53 := wall.Wall
			var v64 C.float2
			v64.field_0 = C.float(23*v49 + 11)
			v64.field_4 = C.float(23*v51 + 11)
			v54 := C.nox_xxx_wallFindOpenSound_410EE0(C.int(v53.Tile1))
			v55 := C.nox_xxx_utilFindSound_40AF50(v54)
			C.nox_xxx_audCreate_501A30(v55, &v64, 0, 0)
			v33 = false
		case 2:
			v36 := wall.Progress - 1
			wall.Progress = v36
			if v36 == 0 {
				v37 := wall.Delay
				wall.State = 1
				wall.Ticks = gameFPS() * v37
			}
			v33 = true
		case 3:
			v38 := wall.Flags
			if (v38&4) != 0 && (v38&8) == 0 {
				v39 := wall.Ticks - 1
				wall.Ticks = v39
				if v39 == 0 {
					v40 := wall.X
					wall.State = 2
					v42 := wall.Y
					v44 := wall.Wall
					var v63 C.float2
					v63.field_0 = C.float(23*v40 + 11)
					v63.field_4 = C.float(23*v42 + 11)
					v45 := C.nox_xxx_wallFindCloseSound_410F20(C.int(v44.Tile1))
					v46 := C.nox_xxx_utilFindSound_40AF50(v45)
					C.nox_xxx_audCreate_501A30(v46, &v63, 0, 0)
				}
			}
			v33 = false
		case 4:
			v34 := wall.Progress + 1
			wall.Progress = v34
			if v34 == 23 {
				v35 := wall.Delay
				wall.State = 3
				wall.Ticks = gameFPS() * v35
			}
			v33 = true
		}
		if v33 {
			v56 := float64(int32(23*wall.X)) + 11.5
			v65 := float64(int32(23*wall.Y)) + 11.5
			var v66 C.float4
			v66.field_0 = C.float(v56 - 42.5)
			v66.field_4 = C.float(v65 - 42.5)
			v66.field_8 = C.float(v56 + 42.5)
			v66.field_C = C.float(v65 + 42.5)
			C.nox_xxx_getUnitsInRect_517C10(&v66, unsafe.Pointer(C.sub_51B860), nil)
		}
	}
}

func c287_swprintf0(dst *C.wchar2_t, fmt *C.wchar2_t) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt))
}

func c287_swprintf1i(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}

func c287_swprintf2w(dst *C.wchar2_t, a1 *C.wchar2_t, a2 *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s %s", a1, a2)
}

func c287_swprintf_sii(dst *C.wchar2_t, fmt *C.wchar2_t, s *C.char, a1 C.int, a2 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), s, a1, a2)
}

func c287_sprintf_W(dst *C.char, wptr C.int) {
	noxSprintfG(unsafe.Pointer(dst), "%S", wptr)
}
