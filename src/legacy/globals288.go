package legacy

/*
#include "defs.h"
#include "client__system__parsecmd.h"
#include "client__gui__guicon.h"
#include "client__gui__guimsg.h"
#include "client__gui__servopts__general.h"
#include "client__gui__servopts__guiserv.h"
#include "common__strman.h"
#include "common__system__settings.h"
#include "server__script__script.h"
#include "common__system__team.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "client__shell__noxworld.h"
#include "client__gui__window.h"
#include "common__object__armrlook.h"
#include "common__object__weaplook.h"
#include "input_common.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__shell__mainmenu.h"
#include "client__shell__selchar.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"

extern uint32_t nox_server_connectionType_3596;
extern unsigned int dword_5d4594_2650652;
extern unsigned int nox_player_netCode_85319C;
extern nox_playerInfo* nox_console_playerWhoSent_823692;
extern unsigned int nox_client_consoleIsServer_823684;

extern uint32_t dword_5d4594_815096;
extern uint32_t dword_5d4594_815052;
extern uint32_t dword_5d4594_815100;
extern unsigned int dword_5d4594_814548;
extern uint32_t dword_5d4594_814992;
extern uint32_t nox_client_connError_814552;
extern uint32_t dword_5d4594_815056;
extern void* dword_5d4594_814996;
extern uint32_t dword_5d4594_814988;
extern uint32_t dword_587000_87408;
extern uint64_t qword_5d4594_814956;
extern uint64_t qword_5d4594_815068;
extern uint32_t dword_5d4594_815044;
extern uint32_t nox_wol_server_result_cnt_815088;
extern void* dword_5d4594_814624;
extern uint32_t dword_5d4594_815032;
extern uint32_t dword_5d4594_815020;
extern uint32_t dword_5d4594_815024;
extern uint32_t dword_5d4594_815028;
extern void* dword_5d4594_814984;
extern uint32_t dword_5d4594_815016;
extern uint32_t nox_game_createOrJoin_815048;
extern int dword_587000_87412;
extern void* dword_5d4594_815000;
extern uint32_t nox_wol_wnd_gameList_815012;
extern nox_window* dword_5d4594_815004;
extern nox_window* nox_wol_wnd_world_814980;
extern int dword_5d4594_815104;
extern nox_gui_animation* nox_wnd_xxx_815040;

static void c288_conPrintf0(unsigned char cl, wchar2_t* fmt) {
	nox_gui_console_Printf_450C00(cl, fmt);
}
static void c288_conPrintf1p(unsigned char cl, wchar2_t* fmt, void* a1) {
	nox_gui_console_Printf_450C00(cl, fmt, a1);
}
static void c288_conPrintf2p(unsigned char cl, wchar2_t* fmt, void* a1, void* a2) {
	nox_gui_console_Printf_450C00(cl, fmt, a1, a2);
}
static void c288_printToAll(int a1, wchar2_t* a2) {
	nox_xxx_printToAll_4D9FD0(a1, a2);
}
*/
import "C"
import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// =============================================================================
// client__system__parsecmd.c
// =============================================================================

const parsecmdFile288 = "C:\\NoxPost\\src\\Client\\System\\parsecmd.c"
const noxworldFile288 = "C:\\NoxPost\\src\\client\\shell\\noxworld.c"

func sub_440A20_0(fmt *C.wchar2_t) {
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 822660))
	c288_swprintf0(dst, fmt)
	C.nox_xxx_printCentered_445490(dst)
}

func sub_440A20_1i(fmt *C.wchar2_t, a1 C.int) {
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 822660))
	c288_swprintf1i(dst, fmt, a1)
	C.nox_xxx_printCentered_445490(dst)
}

func tokAt288(tokens **C.wchar2_t, i int) *C.wchar2_t {
	return *(**C.wchar2_t)(unsafe.Add(unsafe.Pointer(tokens), uintptr(i)*unsafe.Sizeof(uintptr(0))))
}

func wcsIcmpLit288(a *C.wchar2_t, b string) bool {
	return strings.EqualFold(alloc.GoString16((*uint16)(unsafe.Pointer(a))), b)
}

//export nox_cmd_set_cycle
func nox_cmd_set_cycle(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt == 3 {
		t := tokAt288(tokens, int(tokInd))
		if wcsIcmpLit288(t, "on") {
			C.sub_4D0D90(1)
			v3 := C.nox_strman_loadString_40F1D0(internCStr("MapCycleOn"), nil, internCStr(parsecmdFile288), 2614)
			C.c288_conPrintf0(C.NOX_CONSOLE_RED, v3)
			C.sub_4AD840()
			return 1
		}
		if wcsIcmpLit288(t, "off") {
			C.sub_4D0D90(0)
			v3 := C.nox_strman_loadString_40F1D0(internCStr("MapCycleOff"), nil, internCStr(parsecmdFile288), 2621)
			C.c288_conPrintf0(C.NOX_CONSOLE_RED, v3)
			C.sub_4AD840()
			return 1
		}
	}
	return 0
}

//export nox_cmd_set_weapons
func nox_cmd_set_weapons(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt == 3 {
		t := tokAt288(tokens, int(tokInd))
		if wcsIcmpLit288(t, "on") {
			C.sub_409E70(1)
			C.nox_server_gameSettingsUpdated_40A670()
			v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:on"), nil, internCStr(parsecmdFile288), 2644)
			v3 := C.nox_strman_loadString_40F1D0(internCStr("weapons"), nil, internCStr(parsecmdFile288), 2645)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
			return 1
		}
		if wcsIcmpLit288(t, "off") {
			C.sub_409EC0(1)
			C.nox_server_gameSettingsUpdated_40A670()
			v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:off"), nil, internCStr(parsecmdFile288), 2652)
			v3 := C.nox_strman_loadString_40F1D0(internCStr("weapons"), nil, internCStr(parsecmdFile288), 2653)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
			return 1
		}
	}
	return 0
}

//export nox_cmd_set_staffs
func nox_cmd_set_staffs(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt == 3 {
		t := tokAt288(tokens, int(tokInd))
		if wcsIcmpLit288(t, "on") {
			C.sub_409E70(16)
			C.nox_server_gameSettingsUpdated_40A670()
			v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:on"), nil, internCStr(parsecmdFile288), 2674)
			v3 := C.nox_strman_loadString_40F1D0(internCStr("staffs"), nil, internCStr(parsecmdFile288), 2675)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
			return 1
		}
		if wcsIcmpLit288(t, "off") {
			C.sub_409EC0(16)
			C.nox_server_gameSettingsUpdated_40A670()
			v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:off"), nil, internCStr(parsecmdFile288), 2682)
			v3 := C.nox_strman_loadString_40F1D0(internCStr("staffs"), nil, internCStr(parsecmdFile288), 2683)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
			return 1
		}
	}
	return 0
}

//export nox_cmd_set_name
func nox_cmd_set_name(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt < 3 {
		return 0
	}
	v13Buf, freeV13 := alloc.Malloc(128)
	defer freeV13()
	v14Buf, freeV14 := alloc.Malloc(128)
	defer freeV14()
	v13 := unsafe.Slice((*byte)(v13Buf), 128)
	v13[0] = 0
	pos := 0
	if tokInd < tokCnt {
		for v3 := int(tokInd); v3 < int(tokCnt); v3++ {
			c288_sprintf_W((*C.char)(v14Buf), tokAt288(tokens, v3))
			s := alloc.GoString((*byte)(v14Buf))
			n := copy(v13[pos:], s)
			pos += n
			if pos < len(v13) {
				v13[pos] = 0
			}
			if v3+1 < int(tokCnt) && pos+2 <= len(v13) {
				*(*uint16)(unsafe.Pointer(&v13[pos])) = memmap.Uint16(0x587000, 104484)
				for pos < len(v13) && v13[pos] != 0 {
					pos++
				}
			}
		}
		if v13[0] != 0 {
			C.nox_xxx_gameSetServername_40A440((*C.char)(v13Buf))
			v11 := C.nox_strman_loadString_40F1D0(internCStr("setgamename"), nil, internCStr(parsecmdFile288), 2766)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v11, v13Buf)
		}
	}
	return 1
}

//export nox_cmd_set_mnstrs
func nox_cmd_set_mnstrs(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt == 3 || tokCnt == 4 {
		tokRespawn := *(**C.wchar2_t)(memmap.PtrOff(0x587000, 94468+4*6))
		if C._nox_wcsicmp(tokAt288(tokens, 2), tokRespawn) != 0 {
			t := tokAt288(tokens, int(tokInd))
			if wcsIcmpLit288(t, "on") {
				C.sub_409E70(4)
				C.nox_server_gameSettingsUpdated_40A670()
				v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:on"), nil, internCStr(parsecmdFile288), 2810)
				v3 := C.nox_strman_loadString_40F1D0(internCStr("monsters"), nil, internCStr(parsecmdFile288), 2811)
				C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
				return 1
			}
			if wcsIcmpLit288(t, "off") {
				C.sub_409EC0(4)
				C.nox_server_gameSettingsUpdated_40A670()
				v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:off"), nil, internCStr(parsecmdFile288), 2818)
				v3 := C.nox_strman_loadString_40F1D0(internCStr("monsters"), nil, internCStr(parsecmdFile288), 2819)
				C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
				return 1
			}
		} else if tokCnt != 3 {
			t3 := tokAt288(tokens, 3)
			if wcsIcmpLit288(t3, "on") {
				C.sub_409E70(8)
				C.nox_server_gameSettingsUpdated_40A670()
				v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:on"), nil, internCStr(parsecmdFile288), 2788)
				v3 := C.nox_strman_loadString_40F1D0(internCStr("monsterrespawn"), nil, internCStr(parsecmdFile288), 2789)
				C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
				return 1
			}
			if wcsIcmpLit288(t3, "off") {
				C.sub_409E70(8)
				C.nox_server_gameSettingsUpdated_40A670()
				v5 := C.nox_strman_loadString_40F1D0(internCStr("cmd_token:off"), nil, internCStr(parsecmdFile288), 2796)
				v3 := C.nox_strman_loadString_40F1D0(internCStr("monsterrespawn"), nil, internCStr(parsecmdFile288), 2797)
				C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(v5))
				return 1
			}
		}
	}
	return 0
}

//export nox_cmd_set_spell
func nox_cmd_set_spell(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt == 4 {
		t2 := tokAt288(tokens, 2)
		if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
			v3 := C.nox_strman_loadString_40F1D0(internCStr("NotInChat"), nil, internCStr(parsecmdFile288), 3293)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(t2))
			return 1
		}
		v4 := C.nox_xxx_spellByTitle_424960(t2)
		if v4 == 0 {
			v10Buf, freeV10 := alloc.Malloc(100)
			c288_sprintf_W((*C.char)(v10Buf), t2)
			v4 = C.nox_xxx_spellNameToN_4243F0((*C.char)(v10Buf))
			freeV10()
		}
		if v4 != 0 {
			t3 := tokAt288(tokens, 3)
			if wcsIcmpLit288(t3, "on") {
				v5 := unsafe.Pointer(C.sub_4165B0())
				if (bool(C.nox_common_gameFlags_check_40A5C0(64)) || (*(*uint8)(unsafe.Add(v5, 52))&0x40) != 0) && v4 == 132 {
					return 1
				}
				if bool(C.nox_xxx_spellIsEnabled_424B70(v4)) {
					return 1
				}
				C.nox_xxx_spellEnable_424B90(v4)
				C.nox_server_gameSettingsUpdated_40A670()
				v3 := C.nox_strman_loadString_40F1D0(internCStr("spellenabled"), nil, internCStr(parsecmdFile288), 3324)
				C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(t2))
				return 1
			}
			if wcsIcmpLit288(t3, "off") {
				if !bool(C.nox_xxx_spellIsEnabled_424B70(v4)) {
					return 1
				}
				C.nox_xxx_spellDisable_424BB0(v4)
				C.nox_server_gameSettingsUpdated_40A670()
				v3 := C.nox_strman_loadString_40F1D0(internCStr("spelldisabled"), nil, internCStr(parsecmdFile288), 3333)
				C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v3, unsafe.Pointer(t2))
				return 1
			}
		} else {
			v7 := C.nox_strman_loadString_40F1D0(internCStr("invalidspell"), nil, internCStr(parsecmdFile288), 3342)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v7, unsafe.Pointer(t2))
		}
	}
	return 0
}

//export nox_cmd_ban
func nox_cmd_ban(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	v4 := tokAt288(tokens, int(tokInd))
	v6 := C.nox_xxx_playerByName_4170D0(v4)
	var v7 *C.wchar2_t
	var v9 C.int
	if v6 != nil {
		p6 := unsafe.Pointer(v6)
		if *(*uint8)(unsafe.Add(p6, 2064)) == 31 {
			v8 := C.nox_strman_loadString_40F1D0(internCStr("cantbanyourself"), nil, internCStr(parsecmdFile288), 3580)
			sub_440A20_0(v8)
			return 1
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			C.sub_4DCFB0((*C.nox_object_t)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p6, 514*4)))))
		} else {
			C.nox_xxx_playerDisconnByPlrID_4DEB00(C.int(*(*uint8)(unsafe.Add(p6, 2064))))
		}
		C.sub_416770(0, v4, (*C.char)(unsafe.Add(p6, 2112)))
		v9 = C.int(uintptr(unsafe.Add(p6, 4704)))
		v7 = C.nox_strman_loadString_40F1D0(internCStr("banned"), nil, internCStr(parsecmdFile288), 3577)
	} else {
		C.sub_416770(0, v4, nil)
		v9 = C.int(uintptr(unsafe.Pointer(v4)))
		v7 = C.nox_strman_loadString_40F1D0(internCStr("banDisallow"), nil, internCStr(parsecmdFile288), 3585)
	}
	sub_440A20_1i(v7, v9)
	return 1
}

//export nox_cmd_kick
func nox_cmd_kick(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	v5 := C.nox_xxx_playerByName_4170D0(tokAt288(tokens, int(tokInd)))
	if v5 == nil {
		return 1
	}
	p5 := unsafe.Pointer(v5)
	if *(*uint8)(unsafe.Add(p5, 2064)) == 31 {
		v7 := C.nox_strman_loadString_40F1D0(internCStr("cantkickyourself"), nil, internCStr(parsecmdFile288), 3745)
		sub_440A20_0(v7)
		return 1
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.sub_4DCFB0((*C.nox_object_t)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p5, 514*4)))))
	} else {
		C.nox_xxx_playerCallDisconnect_4DEAB0(C.int(*(*uint8)(unsafe.Add(p5, 2064))), 4)
		v6 := C.nox_strman_loadString_40F1D0(internCStr("kicked"), nil, internCStr(parsecmdFile288), 3739)
		sub_440A20_1i(v6, C.int(uintptr(unsafe.Add(p5, 4704))))
	}
	return 1
}

//export nox_cmd_set_players
func nox_cmd_set_players(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	v3 := C.int(0)
	if tokCnt != 3 {
		return 0
	}
	if v5 := tokAt288(tokens, 2); v5 != nil {
		v6 := C.int(C.nox_wcstol(v5, nil, 10))
		v3 = v6
		if v6 >= 0 {
			if v6 > 999 {
				v3 = 999
			}
		} else {
			v3 = 0
		}
		if C.nox_xxx_servGetPlrLimit_409FA0() == v3 {
			return 1
		}
		C.nox_xxx_servSetPlrLimit_409F80(v3)
		C.sub_455800()
	}
	v7 := C.nox_strman_loadString_40F1D0(internCStr("playersset"), nil, internCStr(parsecmdFile288), 3779)
	sub_440A20_1i(v7, v3)
	return 1
}

//export nox_cmd_list_users
func nox_cmd_list_users(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	v0 := C.nox_strman_loadString_40F1D0(internCStr("userslist"), nil, internCStr(parsecmdFile288), 3839)
	C.c288_conPrintf0(C.NOX_CONSOLE_RED, v0)
	v5Buf, freeV5 := alloc.Malloc(256)
	defer freeV5()
	wComma, freeComma := alloc.CString16(", ")
	defer freeComma()
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		pi := unsafe.Pointer(i)
		*(*uint16)(v5Buf) = 0
		C.nox_wcscat((*C.wchar2_t)(v5Buf), (*C.wchar2_t)(unsafe.Add(pi, 2352*2)))
		if C.nox_client_consoleIsServer_823684 != 0 && (*(*uint8)(unsafe.Add(pi, 3680))&4) != 0 {
			C.nox_wcscat((*C.wchar2_t)(v5Buf), (*C.wchar2_t)(unsafe.Pointer(wComma)))
			v2 := C.nox_strman_loadString_40F1D0(internCStr("SysMuted"), nil, internCStr(parsecmdFile288), 3851)
			C.nox_wcscat((*C.wchar2_t)(v5Buf), v2)
		}
		if (*(*uint8)(unsafe.Add(pi, 3680)) & 8) != 0 {
			C.nox_wcscat((*C.wchar2_t)(v5Buf), (*C.wchar2_t)(unsafe.Pointer(wComma)))
			v3 := C.nox_strman_loadString_40F1D0(internCStr("ClientMuted"), nil, internCStr(parsecmdFile288), 3857)
			C.nox_wcscat((*C.wchar2_t)(v5Buf), v3)
		}
		C.c288_conPrintf1p(C.NOX_CONSOLE_RED, (*C.wchar2_t)(memmap.PtrOff(0x587000, 106604)), v5Buf)
	}
	return 1
}

//export sub_57A0F0
func sub_57A0F0(a1 *C.wchar2_t) C.int {
	if !bool(C.nox_common_gameFlags_check_40A5C0(2)) || a1 == nil {
		return 0
	}
	v1 := C.nox_xxx_playerByName_4170D0(a1)
	if v1 == nil {
		return 0
	}
	C.nox_xxx_playerUnsetStatus_417530((*C.nox_playerInfo)(unsafe.Pointer(v1)), 8)
	return 1
}

//export sub_57A130
func sub_57A130(a1 *C.wchar2_t) C.int {
	if a1 == nil {
		return 0
	}
	v1 := C.nox_xxx_playerByName_4170D0(a1)
	if v1 == nil {
		return 0
	}
	C.nox_xxx_playerUnsetStatus_417530((*C.nox_playerInfo)(unsafe.Pointer(v1)), 4)
	return 1
}

//export nox_cmd_unmute
func nox_cmd_unmute(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt < 2 || tokCnt > 3 {
		return 0
	}
	v3 := tokAt288(tokens, int(tokInd))
	var v5 C.int
	if C.nox_client_consoleIsServer_823684 == 0 {
		v5 = sub_57A0F0(v3)
	} else {
		tok7 := *(**C.wchar2_t)(memmap.PtrOff(0x587000, 94468+4*7))
		if C._nox_wcsicmp(v3, tok7) != 0 {
			v5 = sub_57A0F0(v3)
		} else {
			if tokInd+1 != tokCnt-1 {
				return 0
			}
			v3 = tokAt288(tokens, int(tokInd+1))
			v5 = sub_57A130(v3)
		}
	}
	var v6 *C.wchar2_t
	if v5 != 0 {
		v6 = C.nox_strman_loadString_40F1D0(internCStr("UnMuted"), nil, internCStr(parsecmdFile288), 3923)
	} else {
		v6 = C.nox_strman_loadString_40F1D0(internCStr("UserNotFound"), nil, internCStr(parsecmdFile288), 3921)
	}
	C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v6, unsafe.Pointer(v3))
	return 1
}

//export sub_57A080
func sub_57A080(a1 *C.wchar2_t) C.int {
	if !bool(C.nox_common_gameFlags_check_40A5C0(2)) || a1 == nil {
		return 0
	}
	v1 := C.nox_xxx_playerByName_4170D0(a1)
	if v1 == nil || *(*uint8)(unsafe.Add(unsafe.Pointer(v1), 2064)) == 31 {
		return 0
	}
	C.nox_xxx_netNeedTimestampStatus_4174F0((*C.nox_playerInfo)(unsafe.Pointer(v1)), 8)
	return 1
}

//export sub_57A0C0
func sub_57A0C0(a1 *C.wchar2_t) C.int {
	if a1 == nil {
		return 0
	}
	v1 := C.nox_xxx_playerByName_4170D0(a1)
	if v1 == nil {
		return 0
	}
	C.nox_xxx_netNeedTimestampStatus_4174F0((*C.nox_playerInfo)(unsafe.Pointer(v1)), 4)
	return 1
}

//export nox_cmd_mute
func nox_cmd_mute(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt < 2 || tokCnt > 3 {
		return 0
	}
	v3 := tokAt288(tokens, int(tokInd))
	var v5 C.int
	if C.nox_client_consoleIsServer_823684 == 0 {
		v5 = sub_57A080(v3)
	} else {
		tok7 := *(**C.wchar2_t)(memmap.PtrOff(0x587000, 94468+4*7))
		if C._nox_wcsicmp(v3, tok7) != 0 {
			v5 = sub_57A080(v3)
		} else {
			if tokInd+1 != tokCnt-1 {
				return 0
			}
			v3 = tokAt288(tokens, int(tokInd+1))
			v5 = sub_57A0C0(v3)
		}
	}
	var v6 *C.wchar2_t
	if v5 != 0 {
		v6 = C.nox_strman_loadString_40F1D0(internCStr("Muted"), nil, internCStr(parsecmdFile288), 3961)
	} else {
		v6 = C.nox_strman_loadString_40F1D0(internCStr("UserNotFound"), nil, internCStr(parsecmdFile288), 3959)
	}
	C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v6, unsafe.Pointer(v3))
	return 1
}

//export nox_xxx_serverHandleClientConsole_443E90
func nox_xxx_serverHandleClientConsole_443E90(pl *C.nox_playerInfo, a2 C.char, a3 *C.wchar2_t) C.int {
	if pl == nil || pl.playerUnit == nil {
		return 0
	}
	buf818228 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 818228))
	if a3 != nil {
		C.nox_wcscpy(buf818228, a3)
	} else {
		*memmap.PtrUint16(0x5D4594, 818228) = 0
	}
	pPl := unsafe.Pointer(pl)
	C.nox_console_playerWhoSent_823692 = pl
	if a2 != 4 && a2 != 5 && a2 != 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(49152)) {
			return 1
		}
	}
	switch a2 {
	case 0:
		if bool(C.nox_common_gameFlags_check_40A5C0(8)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) ||
			(*(*uint8)(unsafe.Add(pPl, 3680))&1) != 0 {
			C.nox_console_playerWhoSent_823692 = nil
			return 1
		}
		v5 := C.int(bool2int(memmap.Int16(0x5D4594, 818228) == -4083 && memmap.Int16(0x5D4594, 818230) == -3923 && memmap.Uint16(0x5D4594, 818232) == 0))
		if C.nox_xxx_playerGoObserver_4E6860(pl, v5, 0) != 1 {
			C.nox_console_playerWhoSent_823692 = nil
			return 1
		}
		v6 := C.nox_strman_loadString_40F1D0(internCStr("set"), nil, internCStr(parsecmdFile288), 4287)
		if C.nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 {
			if v5 == 0 {
				C.nox_xxx_netNeedTimestampStatus_4174F0(pl, 256)
			}
			if bool(C.nox_common_gameFlags_check_40A5C0(1024)) && C.sub_40A770() == 1 {
				C.sub_5095E0()
			}
		}
		if pl.playerUnit != nil {
			C.nox_xxx_netChangeTeamMb_419570(unsafe.Add(unsafe.Pointer(pl.playerUnit), 48), C.int(pl.netCode))
		}
		v9 := C.nox_strman_loadString_40F1D0(internCStr("observermode"), nil, internCStr(parsecmdFile288), 4308)
		C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v9, unsafe.Pointer(v6))
		C.nox_console_playerWhoSent_823692 = nil
		return 1
	case 1:
		if C.sub_4D12A0(C.int(pl.playerInd)) == 0 && C.uint(pl.playerInd) != C.nox_player_netCode_85319C &&
			!bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			C.nox_console_playerWhoSent_823692 = nil
			return 1
		}
		wSp, freeSp := alloc.CString16(" ")
		C.nox_wcstok(buf818228, (*C.wchar2_t)(unsafe.Pointer(wSp)))
		v10 := C.nox_wcstok(nil, (*C.wchar2_t)(unsafe.Pointer(wSp)))
		freeSp()
		v22Buf, freeV22 := alloc.Malloc(128)
		c288_sprintf_W((*C.char)(v22Buf), v10)
		v11 := C.nox_script_indexByEvent((*C.char)(v22Buf))
		freeV22()
		if v11 != -1 && C.nox_console_playerWhoSent_823692 != nil {
			v12 := C.nox_strman_loadString_40F1D0(internCStr("ExecutingFunction"), nil, internCStr(parsecmdFile288), 4332)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v12, unsafe.Pointer(v10))
			u := unsafe.Pointer(C.nox_console_playerWhoSent_823692.playerUnit)
			C.nox_script_callByIndex_507310(v11, u, u)
			C.nox_console_playerWhoSent_823692 = nil
		} else {
			v9 := C.nox_strman_loadString_40F1D0(internCStr("InvalidFunction"), nil, internCStr(parsecmdFile288), 4329)
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, v9, unsafe.Pointer(v10))
			C.nox_console_playerWhoSent_823692 = nil
		}
		return 1
	case 2:
		if C.sub_4D12A0(C.int(pl.playerInd)) == 0 && C.uint(pl.playerInd) != C.nox_player_netCode_85319C &&
			!bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			C.nox_console_playerWhoSent_823692 = nil
			return 1
		}
		v19 := unsafe.Add(unsafe.Pointer(C.nox_console_playerWhoSent_823692), 4704)
		v13 := C.nox_strman_loadString_40F1D0(internCStr("RemoteSysop"), nil, internCStr(parsecmdFile288), 4345)
		C.c288_conPrintf2p(C.NOX_CONSOLE_RED, v13, v19, unsafe.Pointer(a3))
		C.nox_server_parseCmdText_443C80(a3, 0)
		C.nox_console_playerWhoSent_823692 = nil
		return 1
	case 3:
		C.c288_printToAll(0, a3)
		C.nox_console_playerWhoSent_823692 = nil
		return 1
	case 4:
		if (*(*uint8)(unsafe.Add(pPl, 3680))&1) == 0 && !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_REPLAY_READ)) {
			if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
				v16 := C.nox_strman_loadString_40F1D0(internCStr("notinobserver"), nil, internCStr(parsecmdFile288), 4392)
				C.c288_conPrintf0(C.NOX_CONSOLE_RED, v16)
			}
			C.nox_console_playerWhoSent_823692 = nil
			return 1
		}
		if *(*uint16)(unsafe.Pointer(a3)) == 0 {
			C.nox_xxx_playerCameraUnlock_4E6040(pl.playerUnit)
			C.nox_console_playerWhoSent_823692 = nil
			return 1
		}
		for v17 := C.nox_common_playerInfoGetFirst_416EA0(); v17 != nil; v17 = C.nox_common_playerInfoGetNext_416EE0(v17) {
			if C._nox_wcsicmp(a3, (*C.wchar2_t)(unsafe.Add(unsafe.Pointer(v17), 2352*2))) == 0 {
				C.nox_xxx_playerCameraFollow_4E6060(C.nox_console_playerWhoSent_823692.playerUnit, v17.playerUnit)
			}
		}
		C.nox_console_playerWhoSent_823692 = nil
		return 1
	case 5:
		C.c288_printToAll(16, a3)
		for v14 := C.nox_common_playerInfoGetFirst_416EA0(); v14 != nil; v14 = C.nox_common_playerInfoGetNext_416EE0(v14) {
			if v14.playerUnit != nil {
				C.nox_xxx_aud_501960(902, v14.playerUnit, 0, 0)
			}
		}
		C.nox_console_playerWhoSent_823692 = nil
		return 1
	default:
		v18 := C.nox_strman_loadString_40F1D0(internCStr("invalidattempt"), nil, internCStr(parsecmdFile288), 4400)
		C.c288_conPrintf2p(C.NOX_CONSOLE_RED, v18, unsafe.Add(pPl, 4704), unsafe.Pointer(a3))
		C.nox_console_playerWhoSent_823692 = nil
		return 1
	}
}

//export nox_cmd_offonly1
func nox_cmd_offonly1(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	C.nox_xxx_wndGuiTeamCreate_4185B0()
	return 1
}

//export nox_cmd_offonly2
func nox_cmd_offonly2(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 3 {
		return 0
	}
	v4 := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(1))
	v5 := *(**C.wchar2_t)(memmap.PtrOff(0x587000, 94400))
	v6 := 0
	if memmap.Uint32(0x587000, 94400) != 0 {
		v7 := memmap.PtrOff(0x587000, 94400)
		for C._nox_wcsicmp(v5, tokAt288(tokens, int(tokInd))) != 0 {
			v5 = *(**C.wchar2_t)(unsafe.Add(v7, 8))
			v7 = unsafe.Add(v7, 8)
			v6++
			if v5 == nil {
				return 1
			}
		}
		p26 := (*uint16)(unsafe.Add(v4, 26*2))
		*p26 &= 0xE80F
		*p26 |= memmap.Uint16(0x587000, uintptr(94404+8*v6))
	}
	return 1
}

//export nox_cmd_show_info
func nox_cmd_show_info(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	C.sub_435F60()
	return 1
}

//export nox_cmd_show_mem
func nox_cmd_show_mem(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.nox_server_currentMapGetFilename_409B30()
	C.nox_xxx_gameLoopMemDump_413E30()
	return 1
}

//export nox_cmd_show_motd
func nox_cmd_show_motd(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	C.nox_xxx_motd_4467F0()
	return 1
}

//export nox_cmd_list_maps
func nox_cmd_list_maps(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	buf := memmap.PtrOff(0x5D4594, 822404)
	clear(unsafe.Slice((*byte)(buf), 0x100))
	i := 1
	for v0 := C.nox_common_maplist_first_4D09B0(); v0 != nil; v0 = C.nox_common_maplist_next_4D09C0(v0) {
		C.sub_4417E0((*C.wchar2_t)(buf), (*C.char)(unsafe.Add(unsafe.Pointer(v0), 12)))
		if i%4 == 0 {
			C.c288_conPrintf1p(C.NOX_CONSOLE_RED, (*C.wchar2_t)(memmap.PtrOff(0x587000, 103276)), buf)
			*(*uint16)(buf) = 0
		}
		i++
	}
	if (i-1)%4 != 0 {
		C.c288_conPrintf1p(C.NOX_CONSOLE_RED, (*C.wchar2_t)(memmap.PtrOff(0x587000, 103284)), buf)
	}
	return 1
}

//export nox_cmd_cheat_level
func nox_cmd_cheat_level(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		if tokCnt < 3 {
			return 0
		}
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			if i.playerUnit != nil {
				v5 := C.uchar(uint8(C.nox_wcstol(tokAt288(tokens, 2), nil, 10)))
				C.sub_4EF410(C.int(uintptr(unsafe.Pointer(i.playerUnit))), v5)
			}
		}
	}
	return 1
}

//export nox_cmd_window
func nox_cmd_window(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt > 1 {
		v3 := tokAt288(tokens, int(tokInd))
		ch := *(*uint16)(unsafe.Pointer(v3))
		if ch != '+' && ch != '-' {
			v4 := C.int(C.nox_wcstol(v3, nil, 10))
			nox_draw_setCutSize_476700(v4, 0)
			return 1
		}
		v6 := int(C.nox_wcstol(v3, nil, 10))
		nox_draw_setCutSize_476700(0, v6)
	}
	return 1
}

//export nox_cmd_set_qual_modem
func nox_cmd_set_qual_modem(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.dword_5d4594_2650652 = 1
	v0 := C.sub_40A710(4)
	C.nox_xxx_rateUpdate_40A6D0(v0)
	C.nox_server_connectionType_3596 = 4
	C.sub_4AD840()
	return 1
}

//export nox_cmd_set_qual_isdn
func nox_cmd_set_qual_isdn(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.dword_5d4594_2650652 = 1
	v0 := C.sub_40A710(3)
	C.nox_xxx_rateUpdate_40A6D0(v0)
	C.nox_server_connectionType_3596 = 3
	C.sub_4AD840()
	return 1
}

//export nox_cmd_set_qual_cable
func nox_cmd_set_qual_cable(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.dword_5d4594_2650652 = 1
	v0 := C.sub_40A710(2)
	C.nox_xxx_rateUpdate_40A6D0(v0)
	C.nox_server_connectionType_3596 = 2
	C.sub_4AD840()
	return 1
}

//export nox_cmd_set_qual_t1
func nox_cmd_set_qual_t1(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.dword_5d4594_2650652 = 1
	v0 := C.sub_40A710(1)
	C.nox_xxx_rateUpdate_40A6D0(v0)
	C.nox_server_connectionType_3596 = 1
	C.sub_4AD840()
	return 1
}

//export nox_cmd_set_qual_lan
func nox_cmd_set_qual_lan(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.dword_5d4594_2650652 = 0
	v0 := C.sub_40A710(1)
	C.nox_xxx_rateUpdate_40A6D0(v0)
	C.nox_server_connectionType_3596 = 1
	C.sub_4AD840()
	return 1
}

//export nox_cmd_set_time
func nox_cmd_set_time(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 3 {
		return 0
	}
	v4 := unsafe.Pointer(C.sub_4165B0())
	if v5 := tokAt288(tokens, 2); v5 != nil {
		v6 := C.uchar(uint8(C.nox_wcstol(v5, nil, 10)))
		sub_40A040_settings(C.short(*(*uint16)(unsafe.Add(v4, 26*2))), v6)
	}
	return 1
}

//export nox_cmd_set_lessons
func nox_cmd_set_lessons(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if tokCnt != 3 {
		return 0
	}
	v4 := tokAt288(tokens, 2)
	v5 := unsafe.Pointer(C.sub_4165B0())
	if v4 != nil {
		v6 := C.ushort(uint16(C.nox_wcstol(v4, nil, 10)))
		sub_409FB0_settings(C.short(*(*uint16)(unsafe.Add(v5, 26*2))), v6)
	}
	return 1
}

//export nox_cmd_menu_options
func nox_cmd_menu_options(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	if !bool(C.nox_common_gameFlags_check_40A5C0(8)) && bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		nox_xxx_guiServerOptsLoad_457500()
	}
	return 1
}

//export nox_cmd_menu_vidopt
func nox_cmd_menu_vidopt(tokInd C.int, tokCnt C.int, tokens **C.wchar2_t) C.int {
	C.sub_4ADA40()
	return 1
}

// =============================================================================
// client__shell__noxworld.c
// =============================================================================

//export nox_game_showGameSel_4379F0
func nox_game_showGameSel_4379F0() C.int {
	C.nox_xxx_setQuest_4D6F60(0)
	C.sub_4D6F80(0)
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000000)) && C.sub_4D6F30() == 0 {
		C.nox_game_createOrJoin_815048 = 0
		C.dword_587000_87412 = -1
	}
	*memmap.PtrUint32(0x5D4594, 815076) = 0
	*memmap.PtrUint32(0x5D4594, 815080) = 0
	*memmap.PtrUint32(0x5D4594, 815084) = 0
	C.nox_game_addStateCode_43BDD0(10000)
	C.sub_4A24C0(1)
	C.sub_4A1BE0(0)
	if C.dword_587000_87412 != -1 {
		C.sub_49FDB0(0)
	}
	if C.nox_wol_wnd_world_814980 != nil {
		C.dword_5d4594_815044 = 0
		C.nox_wnd_xxx_815040.state = C.NOX_GUI_ANIM_IN
		C.nox_wnd_xxx_815040.fnc_done_out = (*[0]byte)(C.sub_438330)
		C.sub_43BE40(3)
		C.nox_xxx_clientPlaySoundSpecial_452D80(922, 100)
		C.nox_window_set_hidden(C.nox_wol_wnd_world_814980, 0)
		C.nox_window_set_hidden((*C.nox_window)(C.dword_5d4594_815000), 0)
		C.nox_xxx_wnd_46ABB0((*C.nox_window)(C.dword_5d4594_814984), 1)
		if C.nox_game_createOrJoin_815048 != 0 {
			C.sub_4375C0(0)
		}
		C.sub_46ACE0((*C.uint)(unsafe.Pointer(C.nox_wol_wnd_world_814980)), 10047, 10051, C.int(bool2int(C.dword_587000_87408 == 0)))
		if C.sub_4D6FA0() == 2 {
			v25 := C.nox_xxx_wndGetChildByID_46B0C0(C.nox_wol_wnd_world_814980, 10010)
			C.nox_window_call_field_94_fnc(C.nox_wol_wnd_world_814980, 16391, C.int(uintptr(unsafe.Pointer(v25))), 0, nil, 0)
			v26 := C.nox_xxx_wndGetChildByID_46B0C0(C.nox_wol_wnd_world_814980, 10010)
			C.nox_window_call_field_94_fnc(C.nox_wol_wnd_world_814980, 16391, C.int(uintptr(unsafe.Pointer(v26))), 0, nil, 0)
		}
		return 1
	}
	world := C.nox_new_window_from_file(internCStr("noxworld.wnd"), unsafe.Pointer(C.nox_xxx_windowMultiplayerSub_439E70))
	C.nox_wol_wnd_world_814980 = world
	if world == nil {
		return 0
	}
	C.sub_49FF20()
	C.nox_xxx_wndShowModalMB_46A8C0(world)
	C.nox_window_set_all_funcs(world, (*[0]byte)(C.sub_439D00), nil, nil)
	anim := C.nox_gui_makeAnimation_43C5B0(world, 0, 0, 0, -480, 0, 20, 0, -40)
	C.nox_wnd_xxx_815040 = anim
	if anim == nil {
		return 0
	}
	anim.field_0 = 10000
	anim.field_12 = (*[0]byte)(C.sub_438370)
	anim.fnc_done_out = (*[0]byte)(C.sub_438330)

	w984 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10020)
	w988 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10021)
	C.dword_5d4594_814984 = unsafe.Pointer(w984)
	C.dword_5d4594_814988 = C.uint32_t(uintptr(unsafe.Pointer(w988)))
	C.nox_xxx_wndSetWindowProc_46B300(C.int(uintptr(unsafe.Pointer(w984))), (*[0]byte)(C.sub_439D00))
	C.nox_xxx_wndSetWindowProc_46B300(C.int(uintptr(unsafe.Pointer(w988))), (*[0]byte)(C.sub_439D00))
	C.nox_xxx_wndSetProc_46B2C0(C.int(uintptr(unsafe.Pointer(w988))), (*[0]byte)(C.nox_xxx_windowMultiplayerSub_439E70))

	w996 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10011)
	C.dword_5d4594_814996 = unsafe.Pointer(w996)
	wGL := C.nox_xxx_wndGetChildByID_46B0C0(world, 10037)
	C.nox_wol_wnd_gameList_815012 = C.uint32_t(uintptr(unsafe.Pointer(wGL)))
	w5004 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10034)
	C.dword_5d4594_815004 = w5004
	w5000 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10033)
	C.dword_5d4594_815000 = unsafe.Pointer(w5000)
	C.dword_5d4594_814992 = C.uint32_t(uintptr(unsafe.Pointer(C.sub_489B80(C.int(uintptr(unsafe.Pointer(world)))))))
	*memmap.PtrUint32(0x5D4594, 815008) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(world, 10001))))
	C.dword_5d4594_815016 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(world, 10038))))
	C.dword_5d4594_815020 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(world, 10039))))
	C.dword_5d4594_815024 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(world, 10040))))
	C.dword_5d4594_815028 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(world, 10041))))
	C.dword_5d4594_815032 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(world, 10042))))

	v2 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10002)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x1000000)) {
		C.nox_xxx_wnd_46ABB0(v2, 0)
	}
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10003)
	*(*uint32)(unsafe.Add(unsafe.Pointer(v3), 9*4)) &^= 4
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10046)
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v4))), (*[0]byte)(C.sub_438C80))
	C.nox_xxx_wndSetProc_46B2C0(C.int(C.nox_wol_wnd_gameList_815012), (*[0]byte)(C.nox_xxx_windowMultiplayerSub_439E70))
	C.nox_window_set_hidden(wGL, 1)
	C.nox_window_set_hidden(w5000, 1)
	C.nox_xxx_wnd_46B280(C.int(memmap.Uint32(0x5D4594, 815008)), C.int(uintptr(unsafe.Pointer(world))))

	C.dword_587000_87412 = 0
	C.nox_window_set_hidden(w988, 1)
	v5 := C.nox_strman_loadString_40F1D0(internCStr("JoinServer"), nil, internCStr(noxworldFile288), 2517)
	C.nox_window_call_field_94_fnc(w996, 16385, C.int(uintptr(unsafe.Pointer(v5))), 0, nil, 0)
	C.sub_46ACE0((*C.uint)(C.dword_5d4594_814984), 10620, 10631, 1)
	C.sub_49FDB0(0)

	loadImg := func(off uintptr, name string) {
		*memmap.PtrUint32(0x5D4594, off) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970(internCStr(name)))))
	}
	loadImg(814556, "NWGameIconLargeGreen")
	loadImg(814560, "NWGameIconLargeGreenLit")
	loadImg(814564, "NWGameIconSmallGreen")
	loadImg(814568, "NWGameIconSmallGreenLit")
	loadImg(814572, "NWGameIconLargeYellow")
	loadImg(814576, "NWGameIconLargeYellowLit")
	loadImg(814580, "NWGameIconSmallYellow")
	loadImg(814584, "NWGameIconSmallYellowLit")
	loadImg(814588, "NWGameIconLargeRed")
	loadImg(814592, "NWGameIconLargeRedLit")
	loadImg(814596, "NWGameIconSmallRed")
	loadImg(814600, "NWGameIconSmallRedLit")
	loadImg(814900, "NWMapULLg")
	loadImg(814904, "NWMapURLg")
	loadImg(814908, "NWMapLLLg")
	loadImg(814912, "NWMapLRLg")

	v8 := C.nox_xxx_wndGetChildByID_46B0C0(wGL, 10053)
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(wGL, 10043)
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(wGL, 10044)
	v11 := unsafe.Slice(*(**uint32)(unsafe.Add(unsafe.Pointer(wGL), 32)), 16)
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v8))), C.int(uintptr(unsafe.Pointer(wGL))))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(unsafe.Pointer(wGL))))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v10))), C.int(uintptr(unsafe.Pointer(wGL))))
	v11[9] = uint32(uintptr(unsafe.Pointer(v8)))
	v11[7] = uint32(uintptr(unsafe.Pointer(v9)))
	v11[8] = uint32(uintptr(unsafe.Pointer(v10)))
	v8f100 := *(*uintptr)(unsafe.Add(unsafe.Pointer(v8), 100*4))
	*(*uint32)(unsafe.Pointer(v8f100 + 8)) = 16
	*(*uint32)(unsafe.Pointer(v8f100 + 12)) = 12
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(v8f100), 0, -15)

	v12 := C.nox_xxx_wndGetChildByID_46B0C0(w5000, 10032)
	v13 := C.nox_xxx_wndGetChildByID_46B0C0(w5000, 10035)
	v14 := C.nox_xxx_wndGetChildByID_46B0C0(w5000, 10036)
	v15 := unsafe.Slice(*(**uint32)(unsafe.Add(unsafe.Pointer(w5004), 32)), 16)
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v12))), C.int(uintptr(unsafe.Pointer(w5004))))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v13))), C.int(uintptr(unsafe.Pointer(w5004))))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v14))), C.int(uintptr(unsafe.Pointer(w5004))))
	v15[9] = uint32(uintptr(unsafe.Pointer(v12)))
	v15[7] = uint32(uintptr(unsafe.Pointer(v13)))
	v15[8] = uint32(uintptr(unsafe.Pointer(v14)))
	v12f100 := *(*uintptr)(unsafe.Add(unsafe.Pointer(v12), 100*4))
	*(*uint32)(unsafe.Pointer(v12f100 + 8)) = 16
	*(*uint32)(unsafe.Pointer(v12f100 + 12)) = 10

	C.sub_438480()
	v16 := C.nox_xxx_servGetPort_40A430()
	C.sub_40A3C0(C.uint(v16))
	C.nox_game_createOrJoin_815048 = 0
	C.dword_5d4594_815044 = 0
	C.dword_5d4594_815052 = 0
	C.dword_5d4594_814548 = 0
	C.qword_5d4594_815068 = C.uint64_t(uint64(nox_platform_get_ticks()) + 1000)
	if C.dword_587000_87408 == 1 {
		sub_4383A0()
	}
	C.nox_xxx_createSocketLocal_554B40(0)
	C.nox_wol_server_result_cnt_815088 = 0
	C.nox_xxx_loadModifyers_4158C0()
	C.nox_xxx_loadLook_415D50()
	C.sub_430C30_set_video_max(C.NOX_MAX_WIDTH, C.NOX_MAX_HEIGHT)
	C.nox_client_setCursorType_477610(0)
	if C.dword_5d4594_815096 != 0 {
		v27 := C.nox_strman_loadString_40F1D0(internCStr("Kicked"), nil, internCStr(noxworldFile288), 2616)
		v17 := C.nox_strman_loadString_40F1D0(internCStr("Notification"), nil, internCStr(noxworldFile288), 2616)
		C.nox_xxx_dialogMsgBoxCreate_449A10(nil, v17, v27, 33, nil, nil)
		C.sub_44A360(1)
		C.dword_5d4594_815096 = 0
	} else if C.dword_5d4594_815100 != 0 {
		v28 := C.nox_strman_loadString_40F1D0(internCStr("Timeout"), nil, internCStr(noxworldFile288), 2623)
		v18 := C.nox_strman_loadString_40F1D0(internCStr("Notification"), nil, internCStr(noxworldFile288), 2623)
		C.nox_xxx_dialogMsgBoxCreate_449A10(nil, v18, v28, 33, nil, nil)
		C.sub_44A360(1)
		C.dword_5d4594_815100 = 0
	}
	C.sub_43DE40(unsafe.Pointer(C.sub_438770))
	if C.sub_44A4A0() != 0 {
		C.sub_44A4B0()
	}
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(C.dword_5d4594_814984)), (*[0]byte)(C.sub_438E30))
	for _, cid := range []C.int{10054, 10055, 10056, 10057} {
		ch := C.nox_xxx_wndGetChildByID_46B0C0(world, cid)
		C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(ch))), (*[0]byte)(C.sub_438E30))
	}
	if C.dword_587000_87408 == 0 {
		C.sub_46ACE0((*C.uint)(unsafe.Pointer(world)), 10047, 10051, 1)
	}
	if C.sub_4D6FA0() == 1 {
		v23 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10002)
		C.nox_window_call_field_94_fnc(world, 16391, C.int(uintptr(unsafe.Pointer(v23))), 0, nil, 0)
		C.nox_xxx_setQuest_4D6F60(1)
		v24 := C.nox_xxx_wndGetChildByID_46B0C0(world, 10020)
		nox_window_call_field_93(v24, 5, 15663512, 0)
	}
	return 1
}

//export sub_4383A0
func sub_4383A0() C.int {
	w992 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814992)))
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w992) == 0 {
		C.nox_window_set_hidden(w992, 1)
		C.sub_489870()
	}
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wol_wnd_gameList_815012))), 0)
	C.nox_window_set_hidden((*C.nox_window)(C.dword_5d4594_814984), 1)
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814988))), 1)
	C.sub_46AD20((*C.uint)(unsafe.Pointer(C.nox_wol_wnd_world_814980)), 10006, 10007, 1)
	C.sub_46ACE0((*C.uint)(unsafe.Pointer(C.nox_wol_wnd_world_814980)), 10047, 10051, 0)
	v0 := C.nox_strman_loadString_40F1D0(internCStr("ListJoinServer"), nil, internCStr(noxworldFile288), 418)
	C.nox_window_call_field_94_fnc((*C.nox_window)(C.dword_5d4594_814996), 16385, C.int(uintptr(unsafe.Pointer(v0))), 0, nil, 0)
	C.dword_587000_87408 = 1
	return 0
}

//export sub_438770
func sub_438770() C.int {
	if C.dword_5d4594_814548 != 0 {
		switch C.dword_5d4594_814548 {
		case 2:
			C.sub_438BD0()
			C.sub_43AF90(1)
			return 1
		case 3:
			if uint64(nox_platform_get_ticks()) < uint64(C.qword_5d4594_814956) {
				return 1
			}
			C.nox_client_setConnError_43AFA0(8)
			return 1
		case 4:
			C.sub_43AF90(3)
			v2 := C.nox_strman_loadString_40F1D0(internCStr("TestCon"), nil, internCStr(noxworldFile288), 1343)
			C.sub_449E30(v2)
			C.qword_5d4594_814956 = C.uint64_t(uint64(nox_platform_get_ticks()) + 20000)
			return 1
		case 5:
			v3 := C.nox_strman_loadString_40F1D0(internCStr("Password"), nil, internCStr(noxworldFile288), 1349)
			C.sub_449E00(v3)
			v4 := C.nox_strman_loadString_40F1D0(internCStr("PasswordRequired"), nil, internCStr(noxworldFile288), 1350)
			C.sub_449E30(v4)
			C.sub_449EA0(7)
			C.sub_44A360(0)
			C.sub_43AF90(6)
			C.sub_4A24C0(1)
			return 1
		case 7:
			C.sub_44A360(1)
			v5 := C.nox_strman_loadString_40F1D0(internCStr("Connected"), nil, internCStr(noxworldFile288), 1364)
			C.sub_449E30(v5)
			C.sub_449EA0(0)
			C.nox_game_SetCliDrawFunc(unsafe.Pointer(C.nox_xxx_cliDrawConnectedLoop_43B360))
			C.sub_43AF90(1)
			return 1
		case 8:
			v1 := uint64(nox_platform_get_ticks())
			C.dword_5d4594_814548 = 9
			*memmap.PtrUint64(0x5D4594, 814972) = v1 + 1000
			return 1
		case 9:
			if uint64(nox_platform_get_ticks()) <= memmap.Uint64(0x5D4594, 814972) {
				return 1
			}
			C.nox_client_joinGame_438A90()
			return 1
		case 0xA:
			v6 := (*uint16)(unsafe.Pointer(uintptr(uint32(C.sub_449E60(4)))))
			v7 := C.nox_xxx_wndGetChildByID_46B0C0(nil, 4001)
			if v6 != nil && *v6 != 0 {
				C.nox_xxx_wnd_46ABB0(v7, 1)
			} else {
				C.nox_xxx_wnd_46ABB0(v7, 0)
			}
			return 1
		default:
			return 1
		}
	} else {
		if (C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(C.dword_5d4594_814984)) == 0 ||
			C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814988)))) == 0 ||
			C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wol_wnd_gameList_815012)))) == 0) &&
			C.nox_game_createOrJoin_815048 == 0 && C.dword_5d4594_815044 == 0 && C.dword_5d4594_815052 == 0 &&
			C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(C.dword_5d4594_815000)) != 0 {
			if uint64(nox_platform_get_ticks()) > uint64(C.qword_5d4594_815068) {
				C.nox_client_refreshServerList_4378B0()
				return 1
			}
			sub_438770_waitList()
		}
		return 1
	}
}

//export nox_client_gui_serverInfoBlockCheckExp_439370
func nox_client_gui_serverInfoBlockCheckExp_439370(a1 *C.int2, a2 C.int) {
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	C.sub_439450(a1.field_0, a1.field_4, (*C.uint32_t)(unsafe.Pointer(a1)))
	w5000 := (*C.nox_window)(C.dword_5d4594_815000)
	C.sub_46B120(w5000, nil)
	C.nox_xxx_wndShowModalMB_46A8C0(w5000)
	C.sub_46C690(w5000)
	C.nox_window_setPos_46A9B0(w5000, a1.field_0, a1.field_4)
	nox_client_gui_serverInfoBlock_4394D0(a2)
	C.dword_5d4594_815056 = 1
	*memmap.PtrUint16(0x5D4594, 814604) = *(*uint16)(unsafe.Add(p2, 109))
	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(memmap.Uint32(0x5D4594, 815008)))), 0)
	}
}

//export nox_client_gui_serverInfoBlock_4394D0
func nox_client_gui_serverInfoBlock_4394D0(a1 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	bufPtr, freeBuf := alloc.Malloc(256)
	defer freeBuf()
	wbufPtr, freeWbuf := alloc.Malloc(1024)
	defer freeWbuf()
	buf := unsafe.Slice((*byte)(bufPtr), 256)
	wbuf := (*C.wchar2_t)(wbufPtr)
	w5004 := C.dword_5d4594_815004

	v36 := unsafe.Add(p1, 111)
	v1 := C.int(*(*uint8)(unsafe.Add(p1, 102)) & 0x7F)
	C.nox_window_call_field_94_fnc(w5004, 16399, 0, 0, nil, 0)
	nameTitle := C.nox_strman_loadString_40F1D0(internCStr("Name"), nil, internCStr(noxworldFile288), 749)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(nameTitle))), 14, nil, 0)
	if *(*uint8)(unsafe.Add(p1, 120)) != 0 {
		alloc.StrCopy(buf, alloc.GoString((*byte)(unsafe.Add(p1, 120))))
	} else {
		C.nox_sprintAddrPort_43BC80((*C.char)(unsafe.Add(p1, 12)), C.uint16_t(*(*uint16)(unsafe.Add(p1, 109))), (*C.char)(bufPtr))
	}
	buf[255] = 0
	c288_swprintf_S(wbuf, (*C.char)(bufPtr))
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(wbufPtr)), -1, nil, 0)

	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89396))), -1, nil, 0)
	pingTitle := C.nox_strman_loadString_40F1D0(internCStr("Ping"), nil, internCStr(noxworldFile288), 774)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(pingTitle))), 14, nil, 0)
	if *(*uint32)(unsafe.Add(p1, 96)) == 9999 {
		alloc.StrCopy16(unsafe.Slice((*uint16)(wbufPtr), 512), "--")
	} else {
		c288_swprintf_d(wbuf, C.int(*(*uint32)(unsafe.Add(p1, 96))))
	}
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(wbufPtr)), -1, nil, 0)

	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89464))), -1, nil, 0)
	modeTitle := C.nox_strman_loadString_40F1D0(internCStr("GameType"), nil, internCStr(noxworldFile288), 787)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(modeTitle))), 14, nil, 0)
	gameMode := C.nox_gui_wol_gameModeString_43BCB0(C.short(*(*uint16)(unsafe.Add(p1, 163))))
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(gameMode))), -1, nil, 0)

	if (*(*uint8)(unsafe.Add(p1, 164)) & 0x10) != 0 {
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89520))), -1, nil, 0)
		stageTitle := C.nox_strman_loadString_40F1D0(internCStr("Stage"), nil, internCStr(noxworldFile288), 794)
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(stageTitle))), 14, nil, 0)
		c288_swprintf_d(wbuf, C.int(*(*uint16)(unsafe.Add(p1, 165))))
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(wbufPtr)), -1, nil, 0)
	}

	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89580))), -1, nil, 0)
	mapTitle := C.nox_strman_loadString_40F1D0(internCStr("Map"), nil, internCStr(noxworldFile288), 801)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(mapTitle))), 14, nil, 0)
	alloc.StrCopy(buf, alloc.GoString((*byte)(unsafe.Add(p1, 111))))
	buf[255] = 0
	c288_swprintf_S(wbuf, (*C.char)(bufPtr))
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(wbufPtr)), -1, nil, 0)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89636))), -1, nil, 0)

	v9 := *(*uint16)(unsafe.Add(p1, 163))
	if (v9 & 0xC000) != 0 {
		var v33 *C.wchar2_t
		if (v9 & 0x4000) != 0 {
			v33 = C.nox_strman_loadString_40F1D0(internCStr("Individual"), nil, internCStr(noxworldFile288), 811)
		} else {
			v33 = C.nox_strman_loadString_40F1D0(internCStr("Clan"), nil, internCStr(noxworldFile288), 815)
		}
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v33))), 6, nil, 0)
		v10 := C.nox_strman_loadString_40F1D0(internCStr("Ladder"), nil, internCStr(noxworldFile288), 817)
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v10))), 6, nil, 0)
	}

	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89788))), -1, nil, 0)
	playersTitle := C.nox_strman_loadString_40F1D0(internCStr("Occupancy"), nil, internCStr(noxworldFile288), 822)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(playersTitle))), 14, nil, 0)
	c288_swprintf_dd_nl(wbuf, C.int(*(*uint8)(unsafe.Add(p1, 103))), C.int(*(*uint8)(unsafe.Add(p1, 104))))
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(wbufPtr)), -1, nil, 0)

	if (*(*uint8)(unsafe.Add(p1, 164)) & 0x20) == 0 {
		return
	}
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89860))), -1, nil, 0)
	resTitle := C.nox_strman_loadString_40F1D0(internCStr("Resolution"), nil, internCStr(noxworldFile288), 831)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(resTitle))), 14, nil, 0)
	rstr := C.get_video_mode_string(v1)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(rstr))), -1, nil, 0)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 89916))), -1, nil, 0)
	v14 := C.nox_strman_loadString_40F1D0(internCStr("DisabledSpells"), nil, internCStr(noxworldFile288), 836)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v14))), 14, nil, 0)

	v15 := false
	var v16 uint32 = 1
	var v34 uint8 = 0
	for v17 := C.int(1); v17 <= 136; v17++ {
		if v16 == 0x80000000 {
			v16 = 1
			v34++
		} else {
			v16 *= 2
		}
		if bool(C.nox_xxx_spellIsValid_424B50(v17)) &&
			(v16&*(*uint32)(unsafe.Add(v36, uintptr(4*uint32(v34)+24)))) == 0 &&
			(C.nox_xxx_spellFlags_424A70(v17)&0x7000000) != 0 {
			v15 = true
			v19 := C.nox_xxx_spellTitle_424930(v17)
			C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v19))), 4, nil, 0)
		}
	}
	if !v15 {
		v20 := C.nox_strman_loadString_40F1D0(internCStr("None"), nil, internCStr(noxworldFile288), 866)
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v20))), 4, nil, 0)
	}

	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 90024))), -1, nil, 0)
	v21 := false
	v22 := C.nox_strman_loadString_40F1D0(internCStr("DisabledWeapons"), nil, internCStr(noxworldFile288), 872)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v22))), 14, nil, 0)
	var v23 uint32 = 1
	var v35 uint8 = 0
	var v24 C.int = 1
	for v25 := 27; v25 > 0; v25-- {
		if (uint8(v23) & *(*uint8)(unsafe.Add(v36, uintptr(v35)+44))) == 0 {
			if v26 := C.sub_4159F0(v24); v26 != 0 {
				C.nox_window_call_field_94_fnc(w5004, 16397, v26, -1, nil, 0)
				v21 = true
			}
		}
		if v23 == 128 {
			v23 = 1
			v35++
		} else {
			v23 *= 2
		}
		v24 *= 2
	}
	if !v21 {
		v27 := C.nox_strman_loadString_40F1D0(internCStr("None"), nil, internCStr(noxworldFile288), 899)
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v27))), 4, nil, 0)
	}

	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(memmap.PtrOff(0x587000, 90132))), -1, nil, 0)
	v28 := false
	v29 := C.nox_strman_loadString_40F1D0(internCStr("DisabledArmor"), nil, internCStr(noxworldFile288), 905)
	C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v29))), 14, nil, 0)
	var v30 uint32 = 1
	for v31 := 26; v31 > 0; v31-- {
		if (v30 & *(*uint32)(unsafe.Add(p1, 159))) == 0 {
			if res := C.sub_415E80(C.int(v30)); res != 0 {
				v28 = true
				C.nox_window_call_field_94_fnc(w5004, 16397, res, -1, nil, 0)
			}
		}
		v30 *= 2
	}
	if !v28 {
		v32 := C.nox_strman_loadString_40F1D0(internCStr("None"), nil, internCStr(noxworldFile288), 920)
		C.nox_window_call_field_94_fnc(w5004, 16397, C.int(uintptr(unsafe.Pointer(v32))), 4, nil, 0)
	}
}

//export nox_xxx_windowMultiplayerSub_439E70
func nox_xxx_windowMultiplayerSub_439E70(a1 C.int, a2 C.uint, a3 *C.int, a4 C.int) C.int {
	wA3 := (*C.nox_window)(unsafe.Pointer(a3))
	wCols := func(ev C.int, arg C.int) {
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815016))), ev, arg, 0, nil, 0)
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815020))), ev, arg, 0, nil, 0)
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815024))), ev, arg, 0, nil, 0)
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815028))), ev, arg, 0, nil, 0)
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815032))), ev, arg, 0, nil, 0)
	}

	if a2 > 0x4010 {
		if a2 == 16403 || a2 == 16412 {
			wCols(C.int(a2), C.int(uintptr(unsafe.Pointer(a3))))
		}
		return 0
	}
	switch a2 {
	case 0x4010:
		if C.nox_xxx_wndGetID_46B0A0(wA3) == 10061 {
			mpos := C.nox_client_getMousePos_4309F0()
			C.dword_5d4594_814624 = unsafe.Pointer(uintptr(uint32(C.sub_4A28C0(a4))))
			nox_client_gui_serverInfoBlockCheckExp_439370((*C.int2)(unsafe.Pointer(&mpos)), C.int(uintptr(C.dword_5d4594_814624)))
		}
		return 0
	case 0x17:
		return 1
	case 0x4000:
		v27 := C.nox_xxx_wndGetID_46B0A0(wA3)
		if v27 >= 10043 && v27 <= 10044 {
			wCols(0x4000, C.int(uintptr(unsafe.Pointer(a3))))
		}
		return 0
	}
	if a2 != 16391 {
		return 0
	}
	v5 := C.nox_xxx_wndGetID_46B0A0(wA3)
	if v5 != 10043 && v5 != 10044 && v5 != 10035 && v5 != 10036 {
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	}
	if v5 >= 10070 {
		mpos := C.nox_client_getMousePos_4309F0()
		var pt [2]C.uint32_t
		pt[0] = C.uint32_t(mpos.x - 216)
		pt[1] = C.uint32_t(mpos.y - 27)
		v6 := (*C.int)(unsafe.Pointer(C.sub_4A0020()))
		if C.sub_4A25C0(&pt[0], v6) >= 2 {
			v7 := (*C.int)(unsafe.Pointer(C.sub_4A0020()))
			*memmap.PtrUint32(0x5D4594, 815036) = uint32(C.sub_4A2610(C.int(uintptr(unsafe.Pointer(C.nox_wol_wnd_world_814980))), &pt[0], v7))
		} else {
			C.dword_5d4594_814624 = unsafe.Pointer(C.sub_4A0490(v5 - 10070))
			nox_client_gui_serverInfoBlockCheckExp_439370((*C.int2)(unsafe.Pointer(&mpos)), C.int(uintptr(C.dword_5d4594_814624)))
		}
		C.nox_xxx_cursorSetTooltip_4776B0((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 815112)))
	}
	if v5 > 10006 {
		switch v5 {
		case 10007:
			if C.nox_game_createOrJoin_815048 != 0 {
				C.sub_4373A0()
			}
			return 0
		case 10010:
			C.sub_4373A0()
			return 0
		case 10047, 10048, 10049, 10050, 10051:
			C.sub_4379C0()
			C.nox_wol_servers_sortBtnHandler_4A0290(v5)
			C.sub_4A0390()
			return 0
		case 10054, 10055, 10056, 10057:
			C.dword_587000_87412 = v5 - 10054
			sub_43A810()
			C.nox_client_refreshServerList_4378B0()
			if bool(C.nox_common_gameFlags_check_40A5C0(0x2000000)) {
				v24 := unsafe.Pointer(C.sub_4A7EF0())
				C.sub_439D90(C.uint(*(*uint32)(v24)+216), C.uint(*(*uint32)(unsafe.Add(v24, 4))+27))
			} else {
				C.sub_439D90(0x198, 0xEF)
			}
			return 0
		default:
			return 0
		}
	}
	if v5 == 10006 {
		C.nox_game_createOrJoin_815048 = 0
		C.nox_client_refreshServerList_4378B0()
		return 0
	}
	if v5 > 10002 {
		if v5 == 10004 {
			C.nox_game_createOrJoin_815048 = 0
			sub_4383A0()
			C.nox_client_refreshServerList_4378B0()
			return 0
		}
		if v5 == 10005 {
			C.nox_game_createOrJoin_815048 = 0
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wol_wnd_gameList_815012))), 1)
			C.nox_window_set_hidden((*C.nox_window)(C.dword_5d4594_814984), 1)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814988))), 1)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814992))), 0)
			C.sub_46AD20((*C.uint)(unsafe.Pointer(C.nox_wol_wnd_world_814980)), 10006, 10007, 0)
			C.sub_46ACE0((*C.uint)(unsafe.Pointer(C.nox_wol_wnd_world_814980)), 10047, 10051, 1)
			v21 := C.nox_strman_loadString_40F1D0(internCStr("FilterMsg"), nil, internCStr(noxworldFile288), 2186)
			C.nox_window_call_field_94_fnc((*C.nox_window)(C.dword_5d4594_814996), 16385, C.int(uintptr(unsafe.Pointer(v21))), 0, nil, 0)
			return 0
		}
		if v5 != 10003 {
			return 0
		}
		C.nox_game_createOrJoin_815048 = 1
		C.nox_common_gameFlags_unset_40A540(0x10000)
		C.nox_client_setMousePos_430B10(408, 239)
		C.sub_4375C0(0)
		if C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814992)))) == 0 {
			C.sub_489870()
		}
		C.nox_xxx_setQuest_4D6F60(1)
		C.nox_xxx_cliShowHideTubes_470AA0(1)
		C.dword_587000_87412 = 0
		v18 := C.nox_xxx_wndGetChildByID_46B0C0(C.nox_wol_wnd_world_814980, 10020)
		nox_window_call_field_93(v18, 5, 15663512, 0)
		return 0
	}
	if v5 == 10002 {
		if bool(C.nox_common_gameFlags_check_40A5C0(0x1000000)) {
			return 0
		}
		C.nox_game_createOrJoin_815048 = 1
		C.nox_xxx_setGameFlags_40A4D0(0x10000)
		C.nox_xxx_cliShowHideTubes_470AA0(0)
		C.nox_client_setMousePos_430B10(408, 239)
		C.sub_4375C0(0)
		if C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814992)))) == 0 {
			C.sub_489870()
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(0x2000000)) || C.sub_4D6F30() != 0 {
			return 0
		}
		C.dword_587000_87412 = 0
		v18 := C.nox_xxx_wndGetChildByID_46B0C0(C.nox_wol_wnd_world_814980, 10020)
		nox_window_call_field_93(v18, 5, 15663512, 0)
		return 0
	}
	if v5 == 4001 {
		if C.sub_43AF80() == 6 {
			v12 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.sub_449E60(4)))))
			bufPtr, freeBuf := alloc.Malloc(24)
			defer freeBuf()
			wbuf := (*C.wchar2_t)(unsafe.Add(bufPtr, 4))
			C.nox_wcsncpy(wbuf, v12, 9)
			*(*uint16)(unsafe.Add(bufPtr, 4+8*2)) = 0
			v28 := C.nox_client_getServerPort_43B320()
			v13 := C.nox_client_getServerAddr_43B300()
			C.sub_5550D0(C.int(v13), C.ushort(v28), (*C.char)(bufPtr))
			C.sub_43AF90(3)
			C.qword_5d4594_814956 = C.uint64_t(uint64(nox_platform_get_ticks()) + 20000)
			C.sub_449EA0(0)
			return 0
		}
		if C.sub_43AF80() == 10 {
			v14 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.sub_449E60(4)))))
			v35Buf, freeV35 := alloc.Malloc(72)
			c288_sprintf_W((*C.char)(v35Buf), v14)
			freeV35()
			v15 := C.nox_strman_loadString_40F1D0(internCStr("Finding"), nil, internCStr(noxworldFile288), 2209)
			C.sub_449E30(v15)
			C.sub_43AF90(11)
			C.sub_449EA0(0)
			return 0
		}
		if C.sub_43AF80() == 1 {
			C.sub_43A920()
			nox_game_showGameSel_4379F0()
			return 0
		}
		if C.dword_5d4594_815104 != 0 {
			C.qword_5d4594_815068 = C.uint64_t(uint64(nox_platform_get_ticks()) + 1000)
		}
		return 0
	}
	if v5 == 4002 {
		C.sub_43A920()
		nox_game_showGameSel_4379F0()
		return 0
	}
	if v5 != 10001 || C.dword_5d4594_815044 != 0 {
		return 0
	}
	v10 := C.sub_43B340()
	if (v10 & 0x1000) != 0 {
		C.sub_4D6F80(1)
		C.nox_xxx_cliShowHideTubes_470AA0(1)
	}
	C.sub_43B460()
	if C.sub_4D6F70() != 0 {
		if C.nox_client_countPlayerFiles04_4DC7D0() != 0 {
			C.sub_4A7A70(1)
			C.nox_game_showSelChar_4A4DB0()
			C.dword_5d4594_815044 = 1
			C.sub_4A2890()
			return 0
		}
	} else if C.nox_client_countPlayerFiles02_4DC630() != 0 {
		C.sub_4A7A70(1)
		C.nox_game_showSelChar_4A4DB0()
		C.dword_5d4594_815044 = 1
		C.sub_4A2890()
		return 0
	}
	C.sub_4A7A70(0)
	C.nox_game_showSelClass_4A4840()
	C.dword_5d4594_815044 = 1
	C.sub_4A2890()
	return 0
}

//export sub_43A810
func sub_43A810() {
	C.nox_window_set_hidden((*C.nox_window)(C.dword_5d4594_814984), 0)
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814988))), 1)
	C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(C.dword_5d4594_814984)), C.int(memmap.Uint32(0x5D4594, uintptr(814900+4*int(C.dword_587000_87412)))))
	var v2 *C.wchar2_t
	if C.nox_game_createOrJoin_815048 == 1 {
		v2 = C.nox_strman_loadString_40F1D0(internCStr("CreateMsg"), nil, internCStr(noxworldFile288), 377)
	} else {
		v2 = C.nox_strman_loadString_40F1D0(internCStr("JoinServer"), nil, internCStr(noxworldFile288), 382)
	}
	C.nox_window_call_field_94_fnc((*C.nox_window)(C.dword_5d4594_814996), 16385, C.int(uintptr(unsafe.Pointer(v2))), 0, nil, 0)
	C.sub_49FDB0(C.dword_587000_87412)
}

//export nox_gui_wol_newServerLine_43B7C0
func nox_gui_wol_newServerLine_43B7C0(srv *C.nox_gui_server_ent_t) {
	wbufPtr, freeWbuf := alloc.Malloc(256)
	defer freeWbuf()
	bufPtr, freeBuf := alloc.Malloc(332)
	defer freeBuf()
	wbuf := (*C.wchar2_t)(wbufPtr)
	buf := unsafe.Slice((*byte)(bufPtr), 332)

	if C.dword_587000_87408 != 0 {
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.nox_wol_wnd_gameList_815012))), 16397, C.int(uintptr(memmap.PtrOff(0x587000, 91164))), 4, nil, 0)

		pSrv := unsafe.Pointer(srv)
		srvPort := *(*uint16)(unsafe.Add(pSrv, 109))
		srvFlags := *(*uint16)(unsafe.Add(pSrv, 163))
		srvQuestLevel := *(*uint16)(unsafe.Add(pSrv, 165))
		srcName := unsafe.Slice((*byte)(unsafe.Pointer(&srv.server_name[0])), 15)
		copy(buf[:15], srcName)
		buf[15] = 0
		if buf[0] == memmap.Uint8(0x5D4594, 815120) {
			C.nox_sprintAddrPort_43BC80(&srv.addr[0], C.uint16_t(srvPort), (*C.char)(bufPtr))
		}
		c288_swprintf_S(wbuf, (*C.char)(bufPtr))
		C.sub_43BC10(wbuf, 100)
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815016))), 16397, C.int(uintptr(wbufPtr)), 4, nil, 0)

		c288_swprintf_dd(wbuf, C.int(srv.players), C.int(srv.max_players))
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815020))), 16397, C.int(uintptr(wbufPtr)), 4, nil, 0)

		v6 := C.nox_gui_wol_gameModeString_43BCB0(C.short(srvFlags))
		w5024 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815024)))
		if (srvFlags & 0x1000) != 0 {
			dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 814772))
			c288_swprintf_sd(dst, v6, C.int(srvQuestLevel))
			C.nox_window_call_field_94_fnc(w5024, 16397, C.int(uintptr(unsafe.Pointer(dst))), 4, nil, 0)
		} else {
			C.nox_window_call_field_94_fnc(w5024, 16397, C.int(uintptr(unsafe.Pointer(v6))), 4, nil, 0)
		}

		if srv.ping == 9999 {
			alloc.StrCopy16(unsafe.Slice((*uint16)(wbufPtr), 128), "--")
		} else {
			C.nox_itow(C.int(srv.ping), wbuf, 10)
		}
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815028))), 16397, C.int(uintptr(wbufPtr)), 4, nil, 0)

		*(*uint16)(wbufPtr) = 0
		if (srv.status & 0x20) != 0 {
			v9 := C.nox_strman_loadString_40F1D0(internCStr("Noxworld.wnd:private"), nil, internCStr(noxworldFile288), 3486)
			C.nox_wcscat(wbuf, v9)
		}
		if (srv.status & 0x10) != 0 {
			if *(*uint16)(wbufPtr) != 0 {
				wPlus, freePlus := alloc.CString16("+")
				C.nox_wcscat(wbuf, (*C.wchar2_t)(unsafe.Pointer(wPlus)))
				freePlus()
			}
			v10 := C.nox_strman_loadString_40F1D0(internCStr("Noxworld.wnd:closed"), nil, internCStr(noxworldFile288), 3494)
			C.nox_wcscat(wbuf, v10)
		}
		if *(*uint16)(wbufPtr) == 0 {
			var v11 *C.wchar2_t
			if srv.players < srv.max_players {
				v11 = C.nox_strman_loadString_40F1D0(internCStr("Open"), nil, internCStr(noxworldFile288), 3505)
			} else {
				v11 = C.nox_strman_loadString_40F1D0(internCStr("Full"), nil, internCStr(noxworldFile288), 3501)
			}
			C.nox_wcscat(wbuf, v11)
		}
		C.nox_window_call_field_94_fnc((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_815032))), 16397, C.int(uintptr(wbufPtr)), 4, nil, 0)
	} else {
		p1 := unsafe.Pointer(srv)
		clear(buf)
		*(*uint32)(unsafe.Pointer(&buf[8])) = 257
		*(*uint32)(unsafe.Pointer(&buf[16])) = uint32(uintptr(unsafe.Pointer(C.nox_wol_wnd_world_814980)))
		var v4 *C.nox_window
		p44 := (*uint16)(unsafe.Add(p1, 44))
		p46 := (*uint16)(unsafe.Add(p1, 46))
		if C.dword_587000_87412 == -1 {
			v1 := int(C.sub_437860(C.int(int16(*p44)), C.int(int16(*p46))))
			v2 := memmap.Uint16(0x587000, uintptr(87528+8*v1))
			v1 += 10054
			*p44 -= v2
			*p46 -= memmap.Uint16(0x587000, uintptr(7098+8*v1))
			*p44 >>= 1
			*p46 >>= 1
			v3 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_814988))), C.int(v1))
			v4 = C.nox_gui_newButtonOrCheckbox_4A91A0(v3, 1185, C.int(int16(*p44)-5), C.int(int16(*p46)-5), 10, 10, (*C.nox_window_data)(bufPtr))
		} else {
			*p44 -= memmap.Uint16(0x587000, uintptr(87528+8*int(C.dword_587000_87412)))
			*p46 -= memmap.Uint16(0x587000, uintptr(87530+8*int(C.dword_587000_87412)))
			v4 = C.nox_gui_newButtonOrCheckbox_4A91A0((*C.nox_window)(C.dword_5d4594_814984), 1192, C.int(int16(*p44)-10), C.int(int16(*p46)-10), 20, 20, (*C.nox_window_data)(bufPtr))
		}
		*(*uint32)(unsafe.Add(p1, 28)) = uint32(uintptr(unsafe.Pointer(v4)))
		C.sub_437320(C.int(uintptr(p1)))
		v13Buf, freeV13 := alloc.Malloc(32)
		defer freeV13()
		v13 := unsafe.Slice((*byte)(v13Buf), 32)
		if *(*uint8)(unsafe.Add(p1, 120)) != 0 {
			copy(v13[:15], unsafe.Slice((*byte)(unsafe.Add(p1, 120)), 15))
			v13[15] = 0
		} else {
			C.nox_sprintAddrPort_43BC80((*C.char)(unsafe.Add(p1, 12)), C.uint16_t(*(*uint16)(unsafe.Add(p1, 109))), (*C.char)(v13Buf))
		}
		if *(*uint32)(unsafe.Add(p1, 96)) == 9999 {
			c288_swprintf_S_dashms(wbuf, (*C.char)(v13Buf))
		} else {
			c288_swprintf_S_dms(wbuf, (*C.char)(v13Buf), C.int(*(*uint32)(unsafe.Add(p1, 96))))
		}
		wBtn := *(*uintptr)(unsafe.Add(p1, 28))
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(wBtn+36)), wbuf)
		C.nox_xxx_wndSetProc_46B2C0(C.int(wBtn), (*[0]byte)(C.nox_xxx_windowMultiplayerSub_439E70))
		*(*uint32)(unsafe.Pointer(wBtn)) = *(*uint32)(unsafe.Add(p1, 36)) + 10070
	}
}

func c288_swprintf0(dst *C.wchar2_t, fmt *C.wchar2_t) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt))
}

func c288_swprintf1i(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}

func c288_swprintf_S(dst *C.wchar2_t, s *C.char) {
	noxSwprintfG(unsafe.Pointer(dst), "%S", s)
}

func c288_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}

func c288_swprintf_dd_nl(dst *C.wchar2_t, a C.int, b C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d/%d\n", a, b)
}

func c288_swprintf_dd(dst *C.wchar2_t, a C.int, b C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d/%d", a, b)
}

func c288_swprintf_sd(dst *C.wchar2_t, s *C.wchar2_t, d C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%s %d", s, d)
}

func c288_swprintf_S_dashms(dst *C.wchar2_t, s *C.char) {
	noxSwprintfG(unsafe.Pointer(dst), "%S -- ms", s)
}

func c288_swprintf_S_dms(dst *C.wchar2_t, s *C.char, d C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%S %dms", s, d)
}

func c288_sprintf_W(dst *C.char, w *C.wchar2_t) {
	noxSprintfG(unsafe.Pointer(dst), "%S", w)
}
