package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "client__gui__servopts__general.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"
#include "common__system__settings.h"
#include "common__magic__speltree.h"
#include "input_common.h"

extern uint32_t dword_8531A0_2576;
extern unsigned int nox_player_netCode_85319C;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045692;
extern uint32_t dword_5d4594_1046356;
extern uint32_t dword_5d4594_1046360;
extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1046496;
extern uint32_t dword_5d4594_1046504;
extern uint32_t dword_5d4594_1046508;
extern nox_window* dword_5d4594_1046512;
extern uint32_t dword_5d4594_1046516;
extern uint32_t dword_5d4594_1046520;
extern uint32_t dword_5d4594_1046528;
extern uint32_t dword_5d4594_1046532;
extern uint32_t dword_5d4594_1046536;
extern uint32_t dword_5d4594_1046540;

void sub_4537F0();

static inline int g322_call_field_94(nox_window* win, int a2, uintptr_t a3, uintptr_t a4) {
	return nox_window_call_field_94(win, a2, (int)a3, (int)a4);
}
static inline wchar2_t* g322_wcstok_tab(wchar2_t* s) {
	return nox_wcstok(s, L"\t\n\r");
}
static inline wchar2_t* g322_wcstok_sp(wchar2_t* s) {
	return nox_wcstok(s, L" \t\n\r");
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export sub_456BB0
func sub_456BB0(a1 C.int) {
	p2576 := AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576)))
	if p2576 == nil || ((p2576.WeaponEquip&1) == 0 && (p2576.Field3680&1) == 0) {
		v2 := C.nox_common_gameFlags_check_40A5C0(1)
		v1 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		if v1 != nil {
			v3 := C.int(uintptr(unsafe.Pointer(v1)))
			if C.nox_xxx_servObjectHasTeam_419130(v3) != 0 {
				if !bool(v2) {
					C.sub_419960(a1, v3, C.short(C.nox_player_netCode_85319C))
					*memmap.PtrUint32(0x5D4594, 1045696)++
					return
				}
				C.sub_4196D0(unsafe.Pointer(v1), unsafe.Pointer(uintptr(uint32(a1))), C.int(C.nox_player_netCode_85319C), 1)
				if !bool(C.nox_common_gameFlags_check_40A5C0(128)) {
					v4 := C.nox_common_playerInfoGetByID_417040(C.int(C.nox_player_netCode_85319C))
					if v4 != nil {
						var v6 C.float2
						u := (*C.nox_object_t)(unsafe.Pointer(AsPlayerP(unsafe.Pointer(v4)).PlayerUnit))
						C.nox_xxx_mapFindPlayerStart_4F7AB0(&v6, u)
						C.nox_xxx_unitMove_4E7010(u, &v6)
						*memmap.PtrUint32(0x5D4594, 1045696)++
						return
					}
				}
			} else {
				if bool(v2) {
					C.nox_xxx_createAtImpl_4191D0(C.uchar((*server.Team)(intPtr(a1)).IDVal), unsafe.Pointer(v1), 1, C.int(C.nox_player_netCode_85319C), 1)
					*memmap.PtrUint32(0x5D4594, 1045696)++
					return
				}
				C.sub_419900(a1, v3, C.short(C.nox_player_netCode_85319C))
			}
			*memmap.PtrUint32(0x5D4594, 1045696)++
		}
	}
}

//export sub_456D00
func sub_456D00(a1 C.int, a2 *C.wchar2_t) *C.wchar2_t {
	v6, freeV6 := alloc.New([56]C.wchar2_t{})
	defer freeV6()
	v2 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684))), 10502)
	v3 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g322_call_field_94(v2, 16406, C.uintptr_t(uint32(a1)), 0)))))
	C.nox_wcscpy(&v6[0], v3)
	v4 := C.g322_wcstok_tab(&v6[0])
	return C.nox_wcscpy(a2, v4)
}

//export sub_456EA0
func sub_456EA0(a1 *C.wchar2_t) C.int {
	if C.dword_5d4594_1045684 == 0 {
		return 0
	}
	v2 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684))), 10502)
	v4 := sub_456F10(a1, 1)
	if v4 != -1 {
		C.sub_4258C0((**C.uint32_t)(memmap.PtrOff(0x5D4594, 1045668)), v4)
		C.g322_call_field_94(v2, 16404, 0, 0)
		C.g322_call_field_94(v2, 16398, C.uintptr_t(uint32(v4)), 0)
	}
	return sub_456500()
}

//export sub_456F10
func sub_456F10(a1 *C.wchar2_t, a2 C.int) C.int {
	v6, freeV6 := alloc.New([56]C.wchar2_t{})
	defer freeV6()
	v2 := (*C.nox_playrlst_item_t)(unsafe.Pointer(C.nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668)))))
	v3 := C.int(0)
	if v2 == nil {
		return -1
	}
	for {
		C.nox_wcscpy(&v6[0], &v2.name[0])
		v4 := C.g322_wcstok_sp(&v6[0])
		if C._nox_wcsicmp(v4, a1) == 0 {
			break
		}
		v2 = (*C.nox_playrlst_item_t)(unsafe.Pointer(C.nox_common_list_getNextSafe_4258A0((*C.nox_list_item_t)(unsafe.Pointer(v2)))))
		v3++
		if v2 == nil {
			return -1
		}
	}
	if a2 != 0 {
		C.nox_common_list_remove_425920(unsafe.Pointer(v2))
		C.free(unsafe.Pointer(v2))
	}
	return v3
}

//export sub_456FA0
func sub_456FA0() C.int {
	if C.dword_5d4594_1045684 == 0 {
		return 0
	}
	v1 := C.nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668)))
	for v1 != nil {
		v2 := C.nox_common_list_getNextSafe_4258A0(v1)
		C.nox_common_list_remove_425920(unsafe.Pointer(v1))
		C.free(unsafe.Pointer(v1))
		v1 = v2
	}
	C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045688))), 0)
	C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045692))), 0)
	return sub_456500()
}

//export sub_457140
func sub_457140(a1 C.int, a2 *C.wchar2_t) C.int {
	if C.dword_5d4594_1045684 == 0 {
		return 0
	}
	v3 := nativeAlloc[C.nox_playrlst_item_t]()
	C.sub_425770(unsafe.Pointer(v3))
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045652)), (*C.nox_list_item_t)(unsafe.Pointer(v3)))
	C.nox_wcscpy(&v3.name[0], a2)
	v3.field_60 = C.uint32_t(a1)
	v4 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684))), 10501)
	return C.g322_call_field_94(v4, 16397, C.uintptr_t(uintptr(unsafe.Pointer(a2))), 3)
}

//export sub_4573A0
func sub_4573A0() C.int {
	if C.dword_5d4594_1045684 == 0 {
		return 0
	}
	return sub_456500()
}

//export sub_457460
func sub_457460(a1 C.int) C.int {
	wideBuf, freeWide := alloc.New([16]C.wchar2_t{})
	defer freeWide()
	p := uintptr(uint32(a1))
	C.nox_itow(C.int((*server.Settings2)(unsafe.Pointer(p)).Field54), &wideBuf[0], 10)
	C.g322_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046516))), 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
	C.nox_itow(C.int((*server.Settings2)(unsafe.Pointer(p)).Field56), &wideBuf[0], 10)
	return C.g322_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046520))), 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
}

//export nox_xxx_guiServerOptionsTryHide_4574D0
func nox_xxx_guiServerOptionsTryHide_4574D0() C.int {
	if C.dword_5d4594_1046492 == 0 {
		return 0
	}
	C.nox_xxx_guiServerOptionsHide_4597E0(0)
	C.dword_5d4594_1046492 = 0
	return 1
}

//export sub_457B60
func sub_457B60(a1 C.int) C.int {
	wideBuf, freeWide := alloc.New([16]C.wchar2_t{})
	defer freeWide()
	v20, freeV20 := alloc.New([100]C.wchar2_t{})
	defer freeV20()

	v1 := C.nox_xxx_serverOptionsGetServername_40A4C0()
	g322_swprintf_S(&v20[0], v1)
	C.g322_call_field_94(C.dword_5d4594_1046512, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&v20[0]))), 0)
	C.sub_459CD0()
	w492 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492)))
	w508 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046508)))
	w516 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046516)))
	w520 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046520)))
	var v2 *C.nox_window
	if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		v2 = C.nox_xxx_wndGetChildByID_46B0C0(w492, 10122)
	} else {
		v2 = C.nox_xxx_wndGetChildByID_46B0C0(w492, 10119)
	}
	C.nox_window_set_hidden(v2, 1)

	var v5 unsafe.Pointer
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		C.nox_xxx_wnd_46ABB0(w508, 1)
		if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
			v3 := C.nox_xxx_cliGamedataGet_416590(1)
			v4 := (*server.Settings2)(unsafe.Pointer(v3)).Field52 & 0x17F0
			C.nox_client_guiserv_updateMapList_458230(C.int(v4), v3, true)
			v5 = unsafe.Pointer(C.sub_4165B0())
			(*server.Settings2)(unsafe.Pointer(v5)).Field52 = v4 | ((*server.Settings2)(unsafe.Pointer(v5)).Field52 & 0xE80F)
			if C.sub_40A740() != 0 {
				C.nox_xxx_wnd_46ABB0(w508, 0)
			} else if bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
				v6 := C.nox_xxx_wndGetChildByID_46B0C0(w508, 10330)
				v6.draw_data.field_0 |= 4
			} else {
				C.sub_46AD20((*C.uint)(unsafe.Pointer(w508)), 10331, 10333, 0)
			}
		} else {
			if bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
				C.sub_46AD20((*C.uint)(unsafe.Pointer(w508)), 10330, 10331, 0)
			} else {
				C.sub_46AD20((*C.uint)(unsafe.Pointer(w508)), 10330, 10333, 0)
			}
			v5 = unsafe.Pointer(uintptr(uint32(a1)))
			C.nox_client_guiserv_updateMapList_458230(C.int((*server.Settings2)(unsafe.Pointer(v5)).Field52), (*C.char)(v5), false)
		}
		v7 := uint16(C.nox_xxx_servGamedataGet_40A020(C.short((*server.Settings2)(unsafe.Pointer(v5)).Field52)))
		C.nox_itow(C.int(v7), &wideBuf[0], 10)
		C.g322_call_field_94(w516, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
		v8 := uint8(C.sub_40A180(C.short((*server.Settings2)(unsafe.Pointer(v5)).Field52)))
		C.nox_itow(C.int(v8), &wideBuf[0], 10)
		C.g322_call_field_94(w520, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
		C.sub_4580E0(C.int(uintptr(v5)))
	} else {
		v9 := C.nox_xxx_wndGetChildByID_46B0C0(w492, 10161)
		C.nox_xxx_wnd_46ABB0(v9, 0)
		w536 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046536)))
		C.nox_xxx_wnd_46ABB0(w536, 0)
		(*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046536))).flags |= 8
		w504 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046504)))
		C.nox_xxx_wnd_46ABB0(w504, 1)
		C.sub_46AD20((*C.uint)(unsafe.Pointer(w504)), 10134, 10135, 0)
		C.sub_46ACE0((*C.uint)(unsafe.Pointer(w492)), 10141, 10141, 1)
		v5 = unsafe.Pointer(uintptr(uint32(a1)))
		C.nox_client_guiserv_updateMapList_458230(C.int((*server.Settings2)(unsafe.Pointer(v5)).Field52), (*C.char)(v5), false)
		C.nox_itow(C.int((*server.Settings2)(unsafe.Pointer(v5)).Field54), &wideBuf[0], 10)
		C.g322_call_field_94(w516, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
		C.nox_itow(C.int((*server.Settings2)(unsafe.Pointer(v5)).Field56), &wideBuf[0], 10)
		C.g322_call_field_94(w520, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
	}
	v11 := C.nox_xxx_wndGetChildByID_46B0C0(w508, 10331)
	if bool(C.nox_xxx_CheckGameplayFlags_417DA0(2)) {
		v11.draw_data.field_0 |= 4
	}
	v13 := C.nox_xxx_wndGetChildByID_46B0C0(w508, 10333)
	if bool(C.nox_xxx_CheckGameplayFlags_417DA0(1)) {
		v13.draw_data.field_0 |= 4
	}
	v15 := C.nox_xxx_wndGetChildByID_46B0C0(w492, 10119)
	v16 := C.nox_xxx_guiServerOptionsGetGametypeName_4573C0(C.short((*server.Settings2)(unsafe.Pointer(v5)).Field52))
	C.g322_call_field_94(v15, 16385, C.uintptr_t(uintptr(unsafe.Pointer(v16))), 0)
	C.sub_459880(C.int(uintptr(v5)))
	v17 := uint32((*server.Settings2)(unsafe.Pointer(v5)).Field52)
	return C.sub_457F30(C.int((v17 >> 12) & 1))
}

//export nox_xxx_windowServerOptionsDrawProc_458500
func nox_xxx_windowServerOptionsDrawProc_458500(a1 *C.uint32_t, a2 C.int) C.int {
	mpos := C.nox_client_getMousePos_4309F0()
	var xLeft, v5 C.uint
	w := (*C.nox_window)(unsafe.Pointer(a1))
	C.nox_client_wndGetPosition_46AA60(w, &xLeft, &v5)
	C.nox_client_drawRectFilledAlpha_49CF10(C.int(xLeft), C.int(v5)+25, w.width, w.height-25)
	v2 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10120)
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(v2) == 0 && !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(v2)), mpos.x, mpos.y)) {
		C.nox_xxx_wndClearCaptureMain_46ADE0(v2)
		C.nox_window_set_hidden(v2, 1)
	}
	return 1
}

//export nox_xxx_guiServerOptionsProc_458590
func nox_xxx_guiServerOptionsProc_458590(a1, a2, a3, a4 C.int) C.int {
	if a2 == 21 {
		if a3 != 1 {
			return 0
		}
		if a4 == 2 {
			nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
			C.nox_xxx_guiServerOptionsHide_4597E0(0)
		}
	}
	return 1
}

//export sub_459150
func sub_459150() C.char {
	v0 := unsafe.Pointer(C.sub_4165B0())
	if ((*server.Settings2)(unsafe.Pointer(v0)).Field52 & 0x60) != 0 {
		for i := int32(C.nox_xxx_getTeamCounter_417DD0()); i < 2; i++ {
			v2 := C.nox_xxx_teamCreate_4186D0(0)
			v3 := C.int(1)
			if i != 0 {
				v3 = 2
			}
			if C.sub_40A740() != 0 {
				C.sub_418800((*C.wchar2_t)(unsafe.Pointer(v2)), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1046564)), 0)
			} else {
				v4 := C.nox_server_teamTitle_418C20(v3)
				C.sub_418800((*C.wchar2_t)(unsafe.Pointer(v2)), v4, 1)
			}
			(*server.Team)(unsafe.Pointer(v2)).ColorInd = server.TeamColor(v3)
			C.sub_4184D0((*C.nox_team_t)(unsafe.Pointer(v2)))
		}
		C.nox_xxx_SetGameplayFlag_417D50(4)
	}
	v5b := (*server.Settings2)(unsafe.Pointer(v0)).Field57
	var v6 *C.char
	if v5b != 0 {
		v6 = C.sub_409B80()
		v5b = uint8(uintptr(unsafe.Pointer(v6)))
	} else {
		v6 = (*C.char)(v0)
	}
	if *v6 != 0 {
		v7 := C.nox_xxx_mapGetMapName_409B40()
		v8 := C.nox_strcmpi(v6, v7)
		C.sub_4165F0(1, 0)
		v9 := unsafe.Pointer(C.sub_4165D0(0))
		C.nox_xxx_gameSetServername_40A440((*C.char)(unsafe.Pointer(&(*server.Settings2)(v9).Field0[9])))
		flags := (*server.Settings2)(unsafe.Pointer(v9)).Field52
		if ((flags >> 8) & 0x10) == 0 {
			C.sub_409FB0_settings(C.short(flags), C.ushort((*server.Settings2)(unsafe.Pointer(v9)).Field54))
			C.sub_40A040_settings(C.short(flags), C.uchar((*server.Settings2)(unsafe.Pointer(v9)).Field56))
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
			C.nox_common_gameFlags_unset_40A540(49152)
			C.nox_xxx_setGameFlags_40A4D0(C.uint(flags & 0xC000))
		}
		(*server.Settings2)(unsafe.Pointer(v9)).Field57 = 0
		if v8 != 0 {
			v19, freeV19 := alloc.New([16]C.char{})
			defer freeV19()
			buf := unsafe.Slice((*byte)(unsafe.Pointer(&v19[0])), len(v19))
			alloc.StrCopyZeroP(buf, (*byte)(unsafe.Pointer(v6)))
			if !appendMapSuffix(buf, memmap.PtrT[[5]byte](0x587000, 131668)[:]) {
				return 0
			}
			C.nox_xxx_mapLoad_4D2450(&v19[0])
			C.sub_416690()
			C.sub_4165D0(1)
			return C.char(uintptr(unsafe.Pointer(C.nox_xxx_guiServerOptionsHide_4597E0(0))))
		}
		C.nox_xxx_spellEnableAll_424BD0()
		C.sub_4537F0()
		v17 := C.sub_459870()
		v12 := C.nox_xxx_cliGamedataGet_416590(1)
		sRul, freeRul := alloc.CString("user.rul")
		defer freeRul()
		C.sub_57AAA0((*C.char)(unsafe.Pointer(sRul)), v12, (*C.int)(unsafe.Pointer(v17)))
		v13 := C.nox_server_currentMapGetFilename_409B30()
		C.sub_57A950(v13)
		v18 := C.nox_common_gameFlags_getVal_40A5B0()
		v16 := C.sub_459870()
		v14 := C.nox_xxx_cliGamedataGet_416590(0)
		C.sub_57A1E0((*C.int)(unsafe.Pointer(v14)), (*C.char)(unsafe.Pointer(sRul)), (*C.int)(unsafe.Pointer(v16)), 3, C.short(v18))
		return C.char(uintptr(unsafe.Pointer(C.nox_xxx_guiServerOptionsHide_4597E0(0))))
	}
	return C.char(v5b)
}

//export sub_4593B0
func sub_4593B0(a1 C.int) C.int {
	w492 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492)))
	v1 := C.nox_xxx_wndGetChildByID_46B0C0(w492, 10163)
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(w492, 10161)
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w492, 10162)
	if a1 != 0 {
		if a1 == 1 {
			v1.draw_data.bg_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046360))
			v3.draw_data.bg_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046356))
			if C.dword_5d4594_1046532 != 0 {
				C.sub_456D60(1)
				C.dword_5d4594_1046532 = 0
			}
			if C.dword_5d4594_1046540 != 0 {
				C.sub_4AD820()
				C.dword_5d4594_1046540 = 0
			}
			C.dword_5d4594_1046528 = C.uint32_t(nox_xxx_guiServerAccessLoad_4541D0(C.int(C.dword_5d4594_1046492)))
			return C.sub_459560(10161)
		}
		if a1 == 2 {
			v1.draw_data.bg_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046360))
			if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				v2.draw_data.bg_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046360))
			} else {
				v2.draw_data.dis_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046360))
			}
			if C.dword_5d4594_1046528 != 0 {
				C.sub_4557D0(1)
				C.dword_5d4594_1046528 = 0
			}
			if C.dword_5d4594_1046540 != 0 {
				C.sub_4AD820()
				C.dword_5d4594_1046540 = 0
			}
			C.dword_5d4594_1046532 = C.uint32_t(C.nox_xxx_guiServerPlayersLoad_456270(C.int(C.dword_5d4594_1046492)))
			return C.sub_459560(10162)
		}
		return a1 - 2
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		v2.draw_data.bg_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046356))
	} else {
		v2.draw_data.dis_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046356))
	}
	v3.draw_data.bg_image = unsafe.Pointer(uintptr(C.dword_5d4594_1046356))
	if C.dword_5d4594_1046532 != 0 {
		C.sub_456D60(1)
		C.dword_5d4594_1046532 = 0
	} else if C.dword_5d4594_1046528 != 0 {
		C.sub_4557D0(1)
		C.dword_5d4594_1046528 = 0
	}
	C.dword_5d4594_1046540 = C.uint32_t(C.nox_xxx_gui_4AD320(C.int(C.dword_5d4594_1046492)))
	return C.sub_459560(10163)
}

//export sub_459700
func sub_459700() C.int {
	v5, freeV5 := alloc.New([256]C.wchar2_t{})
	defer freeV5()
	C.sub_416580()
	v0 := C.sub_4165B0()
	w496 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046496)))
	v2 := C.g322_call_field_94(w496, 16404, 0, 0)
	v3 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g322_call_field_94(w496, 16406, C.uintptr_t(uint32(v2)), 0)))))
	if v3 != nil {
		C.nox_wcsncpy(&v5[0], v3, 255)
		v5[255] = 0
	} else {
		v5[0] = 0
	}
	C.g322_call_field_94(w496, 16398, C.uintptr_t(uint32(v2)), 0)
	C.g322_call_field_94(w496, 16402, C.uintptr_t(uint32(v2)), 0)
	C.g322_call_field_94(w496, 16397, C.uintptr_t(uintptr(unsafe.Pointer(&v5[0]))), ^C.uintptr_t(0))
	C.g322_call_field_94(w496, 16403, C.uintptr_t(uint32(v2)), 0)
	sRul, freeRul := alloc.CString("user.rul")
	defer freeRul()
	C.sub_57A9F0(v0, (*C.char)(unsafe.Pointer(sRul)))
	C.sub_57A1E0((*C.int)(unsafe.Pointer(v0)), (*C.char)(unsafe.Pointer(sRul)), nil, 5, C.short((*server.Settings2)(unsafe.Pointer(v0)).Field52))
	C.sub_459880(C.int(uintptr(unsafe.Pointer(v0))))
	return C.sub_459D50(1)
}

//export sub_459A40
func sub_459A40(a1 *C.char) C.int {
	v2, freeV2 := alloc.New([100]C.char{})
	defer freeV2()
	v3, freeV3 := alloc.New([100]C.wchar2_t{})
	defer freeV3()
	C.strncpy(&v2[0], a1, 15)
	v2[15] = 0
	g322_swprintf_S(&v3[0], &v2[0])
	return C.g322_call_field_94(C.dword_5d4594_1046512, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&v3[0]))), 0)
}

//export sub_459AA0
func sub_459AA0(a1p unsafe.Pointer) *C.char {
	settings := (*server.Settings2)(a1p)
	v7, freeV7 := alloc.New([100]C.char{})
	defer freeV7()
	v1 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g322_call_field_94(C.dword_5d4594_1046512, 16413, 0, 0)))))
	g322_sprintf_S(&v7[0], v1)
	C.strncpy((*C.char)(unsafe.Pointer(&settings.Field0[9])), &v7[0], 15)
	settings.Field52 = uint16(C.sub_459C10())
	settings.Field24 = *(*server.Settings3)(unsafe.Pointer(C.sub_453F90()))
	copy(settings.Field44[:], unsafe.Slice((*byte)(unsafe.Pointer(C.sub_453600())), len(settings.Field44)))
	settings.Field48 = uint32(C.sub_453610())
	v2 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g322_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046516))), 16413, 0, 0)))))
	if *v2 != 0 {
		settings.Field54 = uint16(C.nox_wcstol(v2, nil, 10))
	}
	v3 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g322_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046520))), 16413, 0, 0)))))
	if *v3 != 0 {
		settings.Field56 = uint8(C.nox_wcstol(v3, nil, 10))
	}
	c122 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10122)
	settings.Field57 = uint8((uint32(c122.draw_data.field_0) >> 2) & 1)
	w496 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046496)))
	res := C.g322_call_field_94(w496, 16404, 0, 0)
	if res >= 0 {
		v5 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g322_call_field_94(w496, 16406, C.uintptr_t(uint32(res)), 0)))))
		g322_sprintf_S(&v7[0], v5)
		sep, freeSep := alloc.CString("\t")
		tok := C.strtok(&v7[0], (*C.char)(unsafe.Pointer(sep)))
		freeSep()
		if tok != nil {
			C.strcpy((*C.char)(unsafe.Pointer(&settings.Field0[0])), tok)
			return nil
		}
		*(*uint8)(a1p) = 0
		return nil
	}
	*(*uint8)(a1p) = 0
	return (*C.char)(unsafe.Pointer(uintptr(uint32(res))))
}

//export sub_459C30
func sub_459C30() C.int {
	v0 := C.nox_xxx_cliGamedataGet_416590(1)
	C.sub_453F70(unsafe.Pointer(&(*server.Settings2)(unsafe.Pointer(v0)).Field24))
	C.sub_4535E0((*C.int)(unsafe.Pointer(&(*server.Settings2)(unsafe.Pointer(v0)).Field44)))
	C.sub_4535F0(C.int((*server.Settings2)(unsafe.Pointer(v0)).Field48))
	if C.dword_5d4594_1046492 == 0 {
		return 0
	}
	C.sub_459880(C.int(uintptr(unsafe.Pointer(v0))))
	C.sub_4BDF70((*C.int)(unsafe.Pointer(v0)))
	C.nox_client_guiserv_updateMapList_458230(C.int((*server.Settings2)(unsafe.Pointer(v0)).Field52), v0, false)
	sub_457460(C.int(uintptr(unsafe.Pointer(v0))))
	v2 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046492))), 10119)
	v3 := C.nox_xxx_guiServerOptionsGetGametypeName_4573C0(C.short((*server.Settings2)(unsafe.Pointer(v0)).Field52))
	return C.g322_call_field_94(v2, 16385, C.uintptr_t(uintptr(unsafe.Pointer(v3))), 0)
}

//export nox_xxx_cliNextMinimapObj_459EC0
func nox_xxx_cliNextMinimapObj_459EC0(a1 C.int) C.int {
	next := C.int(uintptr(unsafe.Pointer(AsDrawableP(intPtr(a1)).Field_102)))
	if a1 != 0 && a1 == next {
		panic("nox_xxx_cliNextMinimapObj_459EC0: infinite loop!")
	}
	return next
}

func g322_swprintf_S(dst *C.wchar2_t, src *C.char) {
	noxSwprintfG(unsafe.Pointer(dst), "%S", src)
}

func g322_sprintf_S(dst *C.char, src *C.wchar2_t) {
	noxSprintfG(unsafe.Pointer(dst), "%S", src)
}
