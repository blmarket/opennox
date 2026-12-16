package legacy

/*
#include <stdlib.h>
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
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guimeter.h"
#include "client__gui__guimsg.h"
#include "client__gui__tooltip.h"
#include "client__gui__window.h"
#include "client__network__inform.h"
#include "client__shell__optsback.h"
#include "client__shell__selcolor.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__magic__speltree.h"
#include "common__system__team.h"
#include "server__ability__ability.h"
#include "server__magic__plyrspel.h"

int get_dword_5d4594_3799468();

extern uint32_t dword_5d4594_1308136;
extern uint32_t dword_5d4594_1308104;
extern uint32_t dword_5d4594_1308096;
extern uint32_t dword_5d4594_1308112;
extern uint32_t dword_5d4594_1308148;
extern uint32_t dword_587000_171388;
extern uint32_t dword_5d4594_1308140;
extern uint32_t dword_5d4594_1308144;
extern uint32_t dword_5d4594_1308152;
extern uint32_t dword_5d4594_1308116;
extern uint32_t dword_5d4594_1308100;
extern uint32_t dword_5d4594_1308132;
extern uint32_t dword_5d4594_1308108;
extern uint32_t dword_5d4594_1308120;
extern uint32_t dword_5d4594_1308128;
extern uint32_t dword_5d4594_1308124;
extern nox_gui_animation* nox_wnd_xxx_1308092;
extern uint32_t dword_5d4594_1308088;
extern uint32_t dword_5d4594_1308084;
extern uint32_t dword_5d4594_1307784;

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1090828;
extern uint32_t dword_5d4594_1096272;
extern uint32_t dword_5d4594_1090292;
extern uint32_t dword_5d4594_1091364;
extern uint32_t dword_5d4594_1096276;
extern uint32_t dword_5d4594_1096264;
extern uint32_t dword_5d4594_1096256;
extern uint32_t dword_5d4594_1096280;
extern uint32_t dword_5d4594_1096260;
extern uint32_t dword_5d4594_1096284;
extern uint32_t dword_5d4594_1096288;
extern uint32_t dword_5d4594_1096252;
extern uint32_t nox_client_renderBubbles_80844;
extern uint32_t dword_5d4594_1090276;
extern int nox_win_width;
extern int nox_win_height;
extern nox_window_yyy nox_windows_arr_1093036[7];
extern uint32_t nox_color_black_2650656;

static int nox_go_window_call_94_283(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static nox_window* nox_go_new_wnd_283(const char* name, void* fn) {
	return nox_new_window_from_file((char*)name, fn);
}
static void nox_go_wnd_set_all_funcs_283(nox_window* w, void* f1, void* f2, void* f3) {
	nox_window_set_all_funcs(w, f1, f2, f3);
}
static void nox_go_wnd_set_proc_283(int w, void* f) {
	nox_xxx_wndSetProc_46B2C0(w, f);
}
static void nox_go_wnd_set_wproc_283(int w, void* f) {
	nox_xxx_wndSetWindowProc_46B300(w, f);
}
static void nox_go_wnd_set_draw_283(int w, void* f) {
	nox_xxx_wndSetDrawFn_46B340(w, f);
}
static void nox_go_set_anim_283(nox_gui_animation* a, void* f12, void* fout) {
	a->field_12 = f12;
	a->fnc_done_out = fout;
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd283U8(p, off uintptr) uint8       { return *(*uint8)(unsafe.Pointer(p + off)) }
func wr283U8(p, off uintptr, v uint8)    { *(*uint8)(unsafe.Pointer(p + off)) = v }
func rd283U16(p, off uintptr) uint16     { return *(*uint16)(unsafe.Pointer(p + off)) }
func wr283U16(p, off uintptr, v uint16)  { *(*uint16)(unsafe.Pointer(p + off)) = v }
func rd283U32(p, off uintptr) uint32     { return *(*uint32)(unsafe.Pointer(p + off)) }
func wr283U32(p, off uintptr, v uint32)  { *(*uint32)(unsafe.Pointer(p + off)) = v }

func loadStr283(key, file string, line int) *C.wchar2_t {
	k, freeK := alloc.CString(key)
	f, freeF := alloc.CString(file)
	s := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, (*C.char)(unsafe.Pointer(f)), line)
	freeK()
	freeF()
	return s
}

// ============================================================================
// 1. client__shell__selcolor.c
// ============================================================================

//export nox_game_showSelColor_4A5D00
func nox_game_showSelColor_4A5D00() C.int {
	C.nox_game_addStateCode_43BDD0(700)
	v0 := unsafe.Pointer(C.nox_xxx_getHostInfoPtr_431770())
	C.dword_5d4594_1307784 = C.uint32_t(uintptr(v0))
	wr283U8(uintptr(v0), 67, 0)
	fn, freeFn := alloc.CString("SelColor.wnd")
	w := C.nox_go_new_wnd_283((*C.char)(unsafe.Pointer(fn)), C.sub_4A7330)
	freeFn()
	C.dword_5d4594_1308084 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	if w == nil {
		return 0
	}
	C.nox_go_wnd_set_wproc_283(C.int(C.dword_5d4594_1308084), C.sub_4A18E0)
	anim := C.nox_gui_makeAnimation_43C5B0(w, 0, 0, 0, -440, 0, 20, 0, -40)
	C.nox_wnd_xxx_1308092 = anim
	if anim == nil {
		return 0
	}
	anim.field_0 = 700
	C.nox_go_set_anim_283(anim, C.sub_4A6890, C.sub_4A6C90)
	C.sub_4A5E90()
	for i := C.int(720); i <= 729; i++ {
		v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, i)
		C.nox_go_wnd_set_draw_283(C.int(uintptr(unsafe.Pointer(v3))), C.sub_4A6D20)
	}
	for j := C.int(761); j <= 792; j++ {
		v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, j)
		C.nox_go_wnd_set_draw_283(C.int(uintptr(unsafe.Pointer(v5))), C.sub_4A6D20)
	}
	if C.dword_587000_171388 != 0 {
		v6 := loadStr283("DefaultName", `C:\NoxPost\src\client\shell\SelColor.c`, 1138)
		C.nox_go_window_call_94_283(C.int(C.dword_5d4594_1308152), 16414, C.int(uintptr(unsafe.Pointer(v6))), 0)
	}
	C.nox_xxx_wndRetNULL_46A8A0()
	w88 := C.nox_xxx_wndGetChildByID_46B0C0(w, 760)
	C.dword_5d4594_1308088 = C.uint32_t(uintptr(unsafe.Pointer(w88)))
	C.nox_go_wnd_set_proc_283(C.int(C.dword_5d4594_1308088), C.sub_4A7330)
	C.nox_go_wnd_set_wproc_283(C.int(C.dword_5d4594_1308088), C.sub_4A7270)
	C.sub_46B120(w88, nil)
	C.sub_4BFAD0()
	v7 := C.nox_xxx_wndGetChildByID_46B0C0(w, 740)
	C.nox_go_wnd_set_draw_283(C.int(uintptr(unsafe.Pointer(v7))), C.sub_4A6DC0)
	return 1
}

func selColorRGB283(wnd uint32) (uint16, uint8) {
	val := rd283U32(uintptr(wnd), 32)
	idx := uintptr((val >> 16) + 32*(val&0xFFFF))
	return *memmap.PtrUint16(0x5D4594, 1307796+3*idx), *memmap.PtrUint8(0x5D4594, 1307798+3*idx)
}

//export sub_4A68C0
func sub_4A68C0() *C.wchar2_t {
	v0 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_283(C.int(C.dword_5d4594_1308152), 16413, 0, 0)))))
	if *(*uint16)(unsafe.Pointer(v0)) == 0 {
		v1 := loadStr283("DefaultName", `C:\NoxPost\src\client\shell\SelColor.c`, 225)
		C.nox_wcscpy(v0, v1)
	}
	dst := uintptr(C.dword_5d4594_1307784)
	C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(dst)), v0)
	if C.sub_4A6B50((*C.wchar2_t)(unsafe.Pointer(dst))) == 0 {
		v2 := loadStr283("DefaultName", `C:\NoxPost\src\client\shell\SelColor.c`, 232)
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(dst)), v2)
	}
	base16, base8 := selColorRGB283(uint32(C.dword_5d4594_1308096))
	wr283U16(dst, 71, base16)
	wr283U8(dst, 73, base8)

	copyPart := func(chkWnd, colWnd uint32, off uintptr) {
		if (rd283U8(uintptr(chkWnd), 4) & 8) != 0 {
			c16, c8 := selColorRGB283(colWnd)
			wr283U16(dst, off, c16)
			wr283U8(dst, off+2, c8)
		} else {
			wr283U16(dst, off, rd283U16(dst, 71))
			wr283U8(dst, off+2, rd283U8(dst, 73))
		}
	}
	copyPart(uint32(C.dword_5d4594_1308136), uint32(C.dword_5d4594_1308100), 68)
	copyPart(uint32(C.dword_5d4594_1308140), uint32(C.dword_5d4594_1308104), 74)
	copyPart(uint32(C.dword_5d4594_1308144), uint32(C.dword_5d4594_1308108), 77)
	copyPart(uint32(C.dword_5d4594_1308148), uint32(C.dword_5d4594_1308112), 80)

	wr283U8(dst, 83, uint8(rd283U32(uintptr(C.dword_5d4594_1308116), 32)>>16))
	wr283U8(dst, 84, uint8(rd283U32(uintptr(C.dword_5d4594_1308120), 32)>>16))
	wr283U8(dst, 85, uint8(rd283U32(uintptr(C.dword_5d4594_1308124), 32)>>16))
	wr283U8(dst, 86, uint8(rd283U32(uintptr(C.dword_5d4594_1308128), 32)>>16))
	wr283U8(dst, 87, uint8(rd283U32(uintptr(C.dword_5d4594_1308132), 32)>>16))
	return (*C.wchar2_t)(unsafe.Pointer(dst))
}

//export sub_4A75C0
func sub_4A75C0() C.int {
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		k, freeK := alloc.CString("WORKING")
		C.nox_savegame_rm_4DBE10((*C.char)(unsafe.Pointer(k)), 0)
		freeK()
	}
	v25, freeV25 := alloc.Malloc(uintptr(C.sizeof_nox_savegame_xxx))
	defer freeV25()
	v25p := uintptr(v25)
	C.memset(v25, 0, 0x4FC)
	wr283U16(v25p, 1276, 0)

	v0 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_283(C.int(C.dword_5d4594_1308152), 16413, 0, 0)))))
	if *(*uint16)(unsafe.Pointer(v0)) == 0 {
		v1 := loadStr283("DefaultName", `C:\NoxPost\src\client\shell\SelColor.c`, 605)
		C.nox_wcscpy(v0, v1)
	}
	C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(v25p+1224)), v0)
	if C.sub_4A6B50((*C.wchar2_t)(unsafe.Pointer(v25p+1224))) == 0 {
		v2 := loadStr283("DefaultName", `C:\NoxPost\src\client\shell\SelColor.c`, 612)
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(v25p+1224)), v2)
	}
	wr283U8(v25p, 1276, 1)
	wr283U8(v25p, 1274, rd283U8(uintptr(C.dword_5d4594_1307784), 66))

	base16, base8 := selColorRGB283(uint32(C.dword_5d4594_1308096))
	wr283U16(v25p, 1204, base16)
	wr283U8(v25p, 1206, base8)

	copyPart := func(chkWnd, colWnd uint32, off uintptr) {
		if (rd283U8(uintptr(chkWnd), 4) & 8) != 0 {
			c16, c8 := selColorRGB283(colWnd)
			wr283U16(v25p, off, c16)
			wr283U8(v25p, off+2, c8)
		} else {
			wr283U16(v25p, off, base16)
			wr283U8(v25p, off+2, base8)
		}
	}
	copyPart(uint32(C.dword_5d4594_1308136), uint32(C.dword_5d4594_1308100), 1207)
	copyPart(uint32(C.dword_5d4594_1308140), uint32(C.dword_5d4594_1308104), 1210)
	copyPart(uint32(C.dword_5d4594_1308144), uint32(C.dword_5d4594_1308108), 1213)
	copyPart(uint32(C.dword_5d4594_1308148), uint32(C.dword_5d4594_1308112), 1216)

	wr283U8(v25p, 1219, uint8(rd283U32(uintptr(C.dword_5d4594_1308116), 32)>>16))
	wr283U8(v25p, 1220, uint8(rd283U32(uintptr(C.dword_5d4594_1308120), 32)>>16))
	wr283U8(v25p, 1221, uint8(rd283U32(uintptr(C.dword_5d4594_1308124), 32)>>16))
	wr283U8(v25p, 1222, uint8(rd283U32(uintptr(C.dword_5d4594_1308128), 32)>>16))
	wr283U8(v25p, 1223, uint8(rd283U32(uintptr(C.dword_5d4594_1308132), 32)>>16))

	pathPtr := (*C.char)(unsafe.Pointer(v25p + 4))
	C.strcpy(pathPtr, C.nox_fs_root())
	v16 := v25p + 4 + uintptr(C.strlen(pathPtr))
	wr283U32(v16, 0, *memmap.PtrUint32(0x587000, 171764))
	wr283U16(v16, 4, *memmap.PtrUint16(0x587000, 171768))
	wr283U8(v16, 6, *memmap.PtrUint8(0x587000, 171770))
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		v18 := v25p + 4 + uintptr(C.strlen(pathPtr))
		wr283U32(v18, 0, *memmap.PtrUint32(0x587000, 171772))
		wr283U32(v18, 4, *memmap.PtrUint32(0x587000, 171776))
		v18b := v25p + 4 + uintptr(C.strlen(pathPtr))
		wr283U16(v18b, 0, *memmap.PtrUint16(0x587000, 171780))
	}
	C.nox_fs_mkdir(pathPtr)
	C.nox_fs_set_workdir(pathPtr)
	v24, freeV24 := alloc.Malloc(32)
	defer freeV24()
	i := C.int(0)
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		k, freeK := alloc.CString("Player.plr")
		C.strcpy((*C.char)(v24), (*C.char)(unsafe.Pointer(k)))
		freeK()
	} else {
		for i = 0; i < 100; i++ {
			nox_go_sprintf_plr_283((*C.char)(v24), unsafe.Pointer(v25p+1224), i)
			f := C.nox_fs_open((*C.char)(v24))
			if f == nil {
				break
			}
			C.nox_fs_close(f)
		}
	}
	C.nox_fs_set_workdir(C.nox_fs_root())
	if i > 99 {
		return 0
	}
	C.strcat(pathPtr, (*C.char)(v24))
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		var mp string
		switch rd283U8(v25p, 1274) {
		case 0:
			mp = "war01a.map"
		case 1:
			mp = "wiz01a.map"
		case 2:
			mp = "con01a.map"
		}
		if mp != "" {
			k, freeK := alloc.CString(mp)
			C.nox_xxx_gameSetMapPath_409D70((*C.char)(unsafe.Pointer(k)))
			freeK()
		}
	}
	return C.sub_41CEE0(v25, 1)
}

// ============================================================================
// 2. client__network__inform.c
// ============================================================================

//export nox_client_handlePacketInform_4C9BF0
func nox_client_handlePacketInform_4C9BF0(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	const fn = `C:\NoxPost\src\client\Network\inform.c`
	v62, free62 := alloc.Malloc(512)
	defer free62()
	v63, free63 := alloc.Malloc(512)
	defer free63()
	w62 := (*C.wchar2_t)(v62)
	w63 := (*C.wchar2_t)(v63)

	switch rd283U8(p, 1) {
	case 0:
		nox_xxx_abilGetError_4FB0B0_magic_plyrspel(C.int(rd283U32(p, 2)))
		return 6
	case 1:
		v50 := C.nox_xxx_spellTitle_424930(C.int(rd283U32(p, 2)))
		v10 := loadStr283("plyrspel.c:SpellCastSuccess", fn, 117)
		nox_go_swprintf_1_283(w62, v10, unsafe.Pointer(v50))
		nox_xxx_printCentered_445490(w62)
		return 6
	case 2:
		C.nox_xxx_abilGetSuccess_4FB960_ability(C.int(rd283U32(p, 2)))
		return 6
	case 3:
		v13 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v13 != nil {
			v14 := loadStr283("netserv.c:PlayerTimeout", fn, 147)
			nox_go_swprintf_1_283(w62, v14, unsafe.Pointer(uintptr(unsafe.Pointer(v13))+4704))
			nox_xxx_printCentered_445490(w62)
		}
		return 6
	case 4:
		v15 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v15 != nil {
			v16 := loadStr283("objcoll.c:FlagRetrieveNotice", fn, 164)
			nox_go_swprintf_1_283(w62, v16, unsafe.Pointer(uintptr(unsafe.Pointer(v15))+4704))
			nox_xxx_printCentered_445490(w62)
			C.nox_xxx_clientPlaySoundSpecial_452D80(305, 100)
		}
		return 6
	case 5:
		v18 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v18 != nil {
			v54 := C.nox_server_teamTitle_418C20(C.int(rd283U32(p, 6)))
			v19 := loadStr283("objcoll.c:FlagCaptureNotice", fn, 196)
			nox_go_swprintf_2_283(w62, v19, unsafe.Pointer(uintptr(unsafe.Pointer(v18))+4704), unsafe.Pointer(v54))
			nox_xxx_printCentered_445490(w62)
			C.nox_xxx_clientPlaySoundSpecial_452D80(306, 100)
		}
		return 10
	case 6:
		v20 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v20 != nil {
			v55 := C.nox_server_teamTitle_418C20(C.int(rd283U32(p, 6)))
			v21 := loadStr283("objcoll.c:FlagPickupNotice", fn, 213)
			nox_go_swprintf_2_283(w62, v21, unsafe.Pointer(uintptr(unsafe.Pointer(v20))+4704), unsafe.Pointer(v55))
			nox_xxx_printCentered_445490(w62)
			C.nox_xxx_clientPlaySoundSpecial_452D80(303, 100)
		}
		return 10
	case 7:
		v22 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v22 != nil {
			v56 := C.nox_server_teamTitle_418C20(C.int(rd283U32(p, 6)))
			v23 := loadStr283("drop.c:FlagDropNotice", fn, 230)
			nox_go_swprintf_2_283(w62, v23, unsafe.Pointer(uintptr(unsafe.Pointer(v22))+4704), unsafe.Pointer(v56))
			nox_xxx_printCentered_445490(w62)
			C.nox_xxx_clientPlaySoundSpecial_452D80(304, 100)
		}
		return 10
	case 8:
		v53 := C.nox_server_teamTitle_418C20(C.int(rd283U32(p, 2)))
		v17 := loadStr283("update.c:FlagRespawnNotice", fn, 179)
		nox_go_swprintf_1_283(w62, v17, unsafe.Pointer(v53))
		nox_xxx_printCentered_445490(w62)
		C.nox_xxx_clientPlaySoundSpecial_452D80(305, 100)
		return 6
	case 9:
		v38 := C.nox_xxx_getTeamByID_418AB0(C.int(rd283U32(p, 6)))
		v39 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v39 == nil {
			if v38 != nil {
				v41 := loadStr283("objcoll.c:FlagBallUnknownNotice", fn, 374)
				nox_go_swprintf_1_283(w62, v41, unsafe.Pointer(v38))
				nox_xxx_printCentered_445490(w62)
			}
			return 10
		}
		if v38 != nil {
			v40 := loadStr283("objcoll.c:FlagBallNotice", fn, 365)
			nox_go_swprintf_2_283(w62, v40, unsafe.Pointer(uintptr(unsafe.Pointer(v39))+4704), unsafe.Pointer(v38))
			nox_xxx_printCentered_445490(w62)
		}
		return 10
	case 10:
		v34 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		v35 := C.nox_xxx_getTeamByID_418AB0(C.int(rd283U32(p, 6)))
		if v34 != nil {
			if v35 != nil {
				v36 := loadStr283("pickup.c:PickUpTeamCrown", fn, 334)
				nox_go_swprintf_2_283(w62, v36, unsafe.Pointer(uintptr(unsafe.Pointer(v34))+4704), unsafe.Pointer(v35))
			} else {
				v37 := loadStr283("pickup.c:PickUpCrown", fn, 343)
				nox_go_swprintf_1_283(w62, v37, unsafe.Pointer(uintptr(unsafe.Pointer(v34))+4704))
			}
			nox_xxx_printCentered_445490(w62)
		}
		return 10
	case 11:
		v30 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		v31 := C.nox_xxx_getTeamByID_418AB0(C.int(rd283U32(p, 6)))
		if v30 != nil {
			if v31 != nil {
				v32 := loadStr283("drop.c:DropTeamCrown", fn, 303)
				nox_go_swprintf_2_283(w62, v32, unsafe.Pointer(uintptr(unsafe.Pointer(v30))+4704), unsafe.Pointer(v31))
			} else {
				v33 := loadStr283("drop.c:DropCrown", fn, 312)
				nox_go_swprintf_1_283(w62, v33, unsafe.Pointer(uintptr(unsafe.Pointer(v30))+4704))
			}
			nox_xxx_printCentered_445490(w62)
		}
		return 10
	case 12:
		nox_xxx_printCentered_445490(loadStr283("Netserv.c:InObservationMode", fn, 128))
		if rd283U32(p, 2) != 0 {
			nox_xxx_printCentered_445490(loadStr283("Netserv.c:PressJump", fn, 132))
		}
		return 6
	case 13:
		switch rd283U32(p, 2) {
		case 0:
			nox_xxx_printCentered_445490(loadStr283("atckexec.c:PlayerStunned", fn, 27))
		case 1:
			nox_xxx_printCentered_445490(loadStr283("atckexec.c:PlayerConfused", fn, 31))
		case 2:
			nox_xxx_printCentered_445490(loadStr283("atckexec.c:PlayerPoisoned", fn, 35))
		case 3:
			nox_xxx_printCentered_445490(loadStr283("player.c:TooHeavy", fn, 39))
		}
		return 6
	case 14:
		C.sub_495210(a1)
		return 11
	case 15:
		v42 := C.int(C.strlen((*C.char)(unsafe.Pointer(p+3)))) + 1
		if C.nox_xxx_gameGetPlayState_4356B0() != 3 {
			return v42 + 3
		}
		f, freeF := alloc.CString(fn)
		if rd283U8(p, 2) != 0 {
			v47 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(p+3)), nil, (*C.char)(unsafe.Pointer(f)), 397)
			v43 := loadStr283("use.c:SignSays", fn, 396)
			nox_go_swprintf_1_283(w63, v43, unsafe.Pointer(v47))
			nox_xxx_printCentered_445490(w63)
		} else {
			v44 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(p+3)), nil, (*C.char)(unsafe.Pointer(f)), 402)
			nox_xxx_printCentered_445490(v44)
		}
		freeF()
		return v42 + 3
	case 16:
		v49 := C.nox_server_teamTitle_418C20(C.int(rd283U32(p, 2)))
		v9 := loadStr283("pickup.c:WrongTeam", fn, 105)
		nox_go_swprintf_1_283(w62, v9, unsafe.Pointer(v49))
		nox_xxx_printCentered_445490(w62)
		return 6
	case 17:
		v45 := loadStr283("Noxworld.c:ErrChangedClass", fn, 51)
		v6 := loadStr283("guiserv.c:Notice", fn, 50)
		C.nox_xxx_dialogMsgBoxCreate_449A10(nil, v6, v45, 33, nil, nil)
		return 2
	case 18:
		v24 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v24 != nil {
			v25 := loadStr283("objcoll.c:PlayerExited", fn, 247)
			nox_go_swprintf_1_283(w62, v25, unsafe.Pointer(uintptr(unsafe.Pointer(v24))+4704))
			nox_xxx_printCentered_445490(w62)
		}
		return 6
	case 19:
		v26 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v26 != nil {
			v27 := loadStr283("objcoll.c:PlayerExitedWarp", fn, 265)
			nox_go_swprintf_1_283(w62, v27, unsafe.Pointer(uintptr(unsafe.Pointer(v26))+4704))
			nox_xxx_printCentered_445490(w62)
		}
		return 6
	case 20:
		v7 := C.nox_common_playerInfoGetByID_417040(C.int(rd283U32(p, 2)))
		if v7 != nil {
			v8 := loadStr283("GeneralPrint:SecretFoundOther", fn, 90)
			nox_go_swprintf_1_283(w62, v8, unsafe.Pointer(uintptr(unsafe.Pointer(v7))+4704))
			nox_xxx_printCentered_445490(w62)
		}
		return 6
	case 21:
		v28 := loadStr283("GeneralPrint:AdvanceToStage1", fn, 281)
		nox_go_swprintf_int_283(w62, v28, C.int(rd283U32(p, 2)))
		v29 := loadStr283("use.c:SignSays", fn, 282)
		nox_go_swprintf_1_283(w63, v29, unsafe.Pointer(w62))
		nox_xxx_printCentered_445490(w63)
		return 6
	default:
		return 0
	}
}

// ============================================================================
// 3. client__gui__guimeter.c
// ============================================================================

//export sub_4710B0
func sub_4710B0() C.int {
	v0 := uintptr(uint32(C.sub_4615C0()))
	if v0 != 0 {
		v2 := nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(unsafe.Pointer(v0)))
		dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1091968))
		C.nox_wcscpy(dst, v2)
		if (rd283U16(v0, 58*2) & 0xC) != 0 {
			v3 := *memmap.PtrUint32(0x5D4594, 1096292)
			if v3 == 0 {
				k, freeK := alloc.CString("Quiver")
				v3 = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(k))))
				freeK()
				*memmap.PtrUint32(0x5D4594, 1096292) = v3
			}
			v4 := uintptr(uint32(C.sub_461600(C.int(v3))))
			if v4 != 0 {
				nl, freeNl := alloc.CString16("\n")
				C.nox_wcscat(dst, (*C.wchar2_t)(unsafe.Pointer(nl)))
				freeNl()
				v5 := nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(unsafe.Pointer(v4)))
				C.nox_wcscat(dst, v5)
			}
		}
		C.nox_xxx_cursorSetTooltip_4776B0(dst)
		return 1
	}
	v7 := loadStr283("ToolTipCurWeapon", `C:\NoxPost\src\Client\Gui\guimeter.c`, 881)
	C.nox_xxx_cursorSetTooltip_4776B0(v7)
	return 1
}

//export sub_471160
func sub_471160(a1, a2, a3, a4, a5 C.int) C.int {
	p := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1))))
	w5 := C.nox_window_new(p, 1032, a2, a3, a4, a5, nil)
	w6 := C.nox_window_new(p, 1032, a2-17, a3-15, 15, 15, nil)
	C.nox_windows_arr_1093036[5].win = w5
	C.nox_windows_arr_1093036[6].win = w6
	C.nox_go_wnd_set_all_funcs_283(w5, nil, C.sub_471250, nil)
	v5 := loadStr283("ToolTipCharges", `C:\NoxPost\src\Client\Gui\guimeter.c`, 921)
	C.nox_xxx_wndWddSetTooltip_46B000(&w5.draw_data, v5)
	C.nox_go_wnd_set_all_funcs_283(w6, nil, C.sub_471450, nil)
	v6 := loadStr283("ToolTipCharges", `C:\NoxPost\src\Client\Gui\guimeter.c`, 925)
	C.nox_xxx_wndWddSetTooltip_46B000(&w6.draw_data, v6)
	w5.widget_data = unsafe.Pointer(uintptr(5))
	w6.widget_data = unsafe.Pointer(uintptr(6))
	return C.int(uintptr(unsafe.Pointer(w5)))
}

//export nox_xxx_guiHealthManaInit_4714E0
func nox_xxx_guiHealthManaInit_4714E0() C.int {
	if C.dword_8531A0_2576 == 0 {
		return 0
	}
	const fn = `C:\NoxPost\src\Client\Gui\guimeter.c`
	loadImg := func(name string) uint32 {
		s, freeS := alloc.CString(name)
		defer freeS()
		return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
	}
	getTT := func(name string) uint32 {
		s, freeS := alloc.CString(name)
		defer freeS()
		return uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s))))
	}
	sm, freeSm := alloc.CString("small")
	C.dword_5d4594_1096288 = C.uint32_t(uintptr(C.nox_xxx_guiFontPtrByName_43F360((*C.char)(unsafe.Pointer(sm)))))
	freeSm()
	C.dword_5d4594_1096264 = 0
	C.dword_5d4594_1096256 = 0
	C.dword_5d4594_1096260 = 0
	*memmap.PtrUint32(0x5D4594, 1091908) = 0
	*memmap.PtrUint32(0x5D4594, 1091912) = 0
	*memmap.PtrUint32(0x5D4594, 1091916) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1091920) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1091940) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1091944) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1091924) = 0
	*memmap.PtrUint32(0x5D4594, 1091928) = 0
	v15, free15 := alloc.Malloc(32)
	for v2i := 0; v2i < 10; v2i++ {
		nox_go_sprintf_hm_283((*C.char)(v15), C.int(v2i+1))
		*memmap.PtrUint32(0x5D4594, 1092996+4*uintptr(v2i)) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(v15)))))
	}
	free15()
	if *memmap.PtrUint32(0x5D4594, 1096268) == 0 {
		*memmap.PtrUint32(0x5D4594, 1096268) = getTT("RedPotion")
		C.dword_5d4594_1096272 = C.uint32_t(getTT("BluePotion"))
		C.dword_5d4594_1096276 = C.uint32_t(getTT("CurePoisonPotion"))
		C.dword_5d4594_1096280 = C.uint32_t(getTT("RedApple"))
		C.dword_5d4594_1096284 = C.uint32_t(getTT("Meat"))
	}
	wRoot := C.nox_window_new(nil, 136, C.nox_win_width-91, C.nox_win_height-201, 91, 201, nil)
	C.dword_5d4594_1090276 = C.uint32_t(uintptr(unsafe.Pointer(wRoot)))
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1090276), C.int(*memmap.PtrUint32(0x5D4594, 1092996)))

	wPoison := C.nox_window_new(wRoot, 8, 6, 166, 28, 30, nil)
	C.dword_5d4594_1091364 = C.uint32_t(uintptr(unsafe.Pointer(wPoison)))
	C.nox_go_wnd_set_all_funcs_283(wPoison, C.nox_xxx_guiBottleSlotProc_471B90, C.nox_xxx_guiBottleSlotDrawFn_471A80, nil)
	C.nox_xxx_wndWddSetTooltip_46B000(&wPoison.draw_data, loadStr283("CurePoisonSlotTT", fn, 1029))
	wPoison.widget_data = unsafe.Pointer(uintptr(2))
	*memmap.PtrUint16(0x5D4594, 1091384) = 0
	if t4 := C.nox_get_thing(C.int(C.dword_5d4594_1096276)); t4 != nil {
		C.nox_drawable_link_thing((*C.nox_drawable)(memmap.PtrOff(0x5D4594, 1091388)), t4.field_1c)
		*memmap.PtrUint32(0x5D4594, 1091368) = uint32(uintptr(memmap.PtrOff(0x5D4594, 1091388)))
		*memmap.PtrUint32(0x5D4594, 1091508) |= 0x40000000
	} else {
		*memmap.PtrUint32(0x5D4594, 1091368) = 0
	}
	*memmap.PtrUint32(0x5D4594, 1091380) = uint32(C.dword_5d4594_1096276)

	wHealth := C.nox_window_new(wRoot, 8, 34, 166, 28, 30, nil)
	C.dword_5d4594_1090292 = C.uint32_t(uintptr(unsafe.Pointer(wHealth)))
	C.nox_go_wnd_set_all_funcs_283(wHealth, C.nox_xxx_guiBottleSlotProc_471B90, C.nox_xxx_guiBottleSlotDrawFn_471A80, nil)
	C.nox_xxx_wndWddSetTooltip_46B000(&wHealth.draw_data, loadStr283("HealthSlotTT", fn, 1060))
	wHealth.widget_data = nil
	*memmap.PtrUint16(0x5D4594, 1090312) = 0
	*memmap.PtrUint32(0x5D4594, 1090296) = 0
	*memmap.PtrUint32(0x5D4594, 1090308) = 0

	if rd283U8(uintptr(C.dword_8531A0_2576), 2251) != 0 {
		wMana := C.nox_window_new(wRoot, 8, 62, 166, 28, 30, nil)
		C.dword_5d4594_1090828 = C.uint32_t(uintptr(unsafe.Pointer(wMana)))
		C.nox_go_wnd_set_all_funcs_283(wMana, C.nox_xxx_guiBottleSlotProc_471B90, C.nox_xxx_guiBottleSlotDrawFn_471A80, nil)
		C.nox_xxx_wndWddSetTooltip_46B000(&wMana.draw_data, loadStr283("ManaSlotTT", fn, 1083))
		wMana.widget_data = unsafe.Pointer(uintptr(1))
		*memmap.PtrUint16(0x5D4594, 1090848) = 0
		if t7 := C.nox_get_thing(C.int(C.dword_5d4594_1096272)); t7 != nil {
			C.nox_drawable_link_thing((*C.nox_drawable)(memmap.PtrOff(0x5D4594, 1090852)), t7.field_1c)
			*memmap.PtrUint32(0x5D4594, 1090832) = uint32(uintptr(memmap.PtrOff(0x5D4594, 1090852)))
			*memmap.PtrUint32(0x5D4594, 1090972) |= 0x40000000
		} else {
			*memmap.PtrUint32(0x5D4594, 1090832) = 0
		}
		*memmap.PtrUint32(0x5D4594, 1090844) = uint32(C.dword_5d4594_1096272)
		*memmap.PtrUint32(0x5D4594, 1091900) = loadImg("PoisonTube")
		v8 := C.nox_window_new(wRoot, 136, 0, 0, 91, 159, nil)
		C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v8))), C.int(loadImg("HealthManaTubes")))

		w1 := C.nox_window_new(v8, 8, 60, 34, 25, 125, nil)
		C.nox_windows_arr_1093036[1].win = w1
		C.nox_go_wnd_set_all_funcs_283(w1, C.nox_xxx_guiHealthManaTubeProc_472100, C.nox_xxx_guiHealthManaTubeDraw_471D10, nil)
		C.nox_xxx_wndWddSetTooltip_46B000(&w1.draw_data, loadStr283("ToolTipMana", fn, 1122))
		w1.widget_data = unsafe.Pointer(uintptr(1))

		w0 := C.nox_window_new(v8, 8, 34, 34, 25, 125, nil)
		C.nox_windows_arr_1093036[0].win = w0
		C.nox_go_wnd_set_all_funcs_283(w0, C.nox_xxx_guiHealthManaTubeProc_472100, C.nox_xxx_guiHealthManaTubeDraw_471D10, nil)
		C.nox_xxx_wndWddSetTooltip_46B000(&w0.draw_data, loadStr283("ToolTipHealth", fn, 1135))
		w0.widget_data = nil

		w2 := C.nox_window_new(nil, 8, 0, 0, 0, 0, nil)
		C.nox_windows_arr_1093036[2].win = w2
		C.nox_go_wnd_set_all_funcs_283(w2, nil, C.nox_xxx_drawHealthManaBar_471C00, nil)
		w2.widget_data = nil

		w3 := C.nox_window_new(nil, 8, 0, 0, 0, 0, nil)
		C.nox_windows_arr_1093036[3].win = w3
		C.nox_go_wnd_set_all_funcs_283(w3, nil, C.nox_xxx_drawHealthManaBar_471C00, nil)
		w3.widget_data = unsafe.Pointer(uintptr(1))
		*memmap.PtrUint32(0x5D4594, 1093176) = 1
	} else {
		*memmap.PtrUint32(0x5D4594, 1091900) = loadImg("WarriorPoisonTube")
		v12 := C.nox_window_new(wRoot, 136, 0, 0, 91, 159, nil)
		C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v12))), C.int(loadImg("WarriorHealthTube")))

		w0 := C.nox_window_new(v12, 8, 34, 34, 25, 125, nil)
		C.nox_windows_arr_1093036[0].win = w0
		C.nox_go_wnd_set_all_funcs_283(w0, C.nox_xxx_guiHealthManaTubeProc_472100, C.nox_xxx_guiHealthManaTubeDraw_471D10, nil)
		C.nox_xxx_wndWddSetTooltip_46B000(&w0.draw_data, loadStr283("ToolTipHealth", fn, 1173))
		w0.widget_data = nil

		w2 := C.nox_window_new(nil, 24, 0, 0, 0, 0, nil)
		C.nox_windows_arr_1093036[2].win = w2
		C.nox_go_wnd_set_all_funcs_283(w2, nil, C.nox_xxx_drawHealthManaBar_471C00, nil)
		w2.widget_data = nil
	}
	C.sub_472280()
	C.nox_xxx_guiHealthManaColorInit_470B00()
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.dword_5d4594_1096252 = 1
	} else {
		C.dword_5d4594_1096252 = 0
		C.nox_window_set_hidden(C.nox_windows_arr_1093036[2].win, 1)
		C.nox_window_set_hidden(C.nox_windows_arr_1093036[3].win, 1)
	}
	return 1
}

//export nox_xxx_guiHealthManaTubeDraw_471D10
func nox_xxx_guiHealthManaTubeDraw_471D10(xLeftArg C.int) C.int {
	v1 := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(xLeftArg))))
	v18 := int32(rd283U32(uintptr(uint32(xLeftArg)), 32))
	v3 := uintptr(unsafe.Pointer(&C.nox_windows_arr_1093036[v18]))
	xPtr, freeX := alloc.New(C.uint(0))
	defer freeX()
	yPtr, freeY := alloc.New(C.uint(0))
	defer freeY()
	if v18 == 0 && C.dword_5d4594_1096264 != 0 {
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1090276))), xPtr, yPtr)
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1091900)))), C.int(*xPtr), C.int(*yPtr))
	}
	C.nox_client_wndGetPosition_46AA60(v1, xPtr, yPtr)
	xLeft := int32(*xPtr) + 5
	yTop := int32(*yPtr)
	if C.get_dword_5d4594_3799468() != 0 {
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(xLeft), C.int(yTop), 15, 125)
	}
	v4 := int32(rd283U32(v3, 8))
	if v4 == 0 {
		C.nox_client_drawRectFilledAlpha_49CF10(C.int(xLeft), C.int(yTop), 15, 125)
		return 1
	}
	v6 := 125 * int32(rd283U32(v3, 4)) / v4
	C.nox_client_drawRectFilledAlpha_49CF10(C.int(xLeft), C.int(yTop), 15, C.int(125-v6))
	C.nox_client_drawSetColor_434460(C.int(rd283U32(v3, 12)))
	C.nox_client_drawEnableAlpha_434560(1)
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(xLeft), C.int(yTop-v6+125), 15, C.int(v6))
	C.nox_client_drawEnableAlpha_434560(0)
	C.nox_client_drawAddPoint_49F500(C.int(xLeft), C.int(yTop-v6+125))
	C.nox_xxx_rasterPointRel_49F570(14, 0)
	C.nox_client_drawLineFromPoints_49E4B0()
	if v18 < 2 && C.nox_client_renderBubbles_80844 == 1 {
		base := uintptr(1093188) + 1536*uintptr(v18)
		for k := uintptr(0); k < 64; k++ {
			off := base + 24*k
			if *memmap.PtrUint32(0x5D4594, off+8) != 0 {
				v8 := int32(*memmap.PtrUint32(0x5D4594, off-4)) >> 4
				if v8 >= 125-v6 {
					if C.dword_5d4594_1096264 != 0 {
						C.nox_client_drawSetColor_434460(C.int(rd283U32(v3, 12)))
					} else {
						C.nox_client_drawSetColor_434460(C.int(*memmap.PtrUint32(0x5D4594, off+12)))
					}
					sz := int32(*memmap.PtrUint32(0x5D4594, off))
					bx := xLeft + int32(*memmap.PtrUint32(0x5D4594, off-8))
					if sz <= 2 {
						C.nox_client_drawRectFilledOpaque_49CE30(C.int(bx), C.int(yTop+v8), C.int(sz), C.int(sz))
					} else {
						C.sub_4720C0(C.int(bx), C.int(yTop+v8))
					}
					*memmap.PtrUint32(0x5D4594, off-4) = uint32(int32(*memmap.PtrUint32(0x5D4594, off-4)) - int32(*memmap.PtrUint32(0x5D4594, off+4)))
				} else {
					*memmap.PtrUint32(0x5D4594, off+8) = 0
				}
			}
		}
		if v6 > 1 {
			for k := uintptr(0); k < 64; k++ {
				off := base + 24*k
				if *memmap.PtrUint32(0x5D4594, off+8) == 0 {
					v11 := nox_common_randomIntMinMax_415FF0(1, 100, nil, 668)
					var sz int32
					if v11 >= 80 {
						if v11 >= 95 {
							sz = 3
						} else {
							sz = 2
						}
					} else {
						sz = 1
					}
					*memmap.PtrUint32(0x5D4594, off) = uint32(sz)
					v12 := int32(nox_common_randomIntMinMax_415FF0(0, 14, nil, 676))
					if sz+v12 > 15 {
						v12 = 15 - sz
					}
					*memmap.PtrUint32(0x5D4594, off-8) = uint32(v12)
					*memmap.PtrUint32(0x5D4594, off-4) = uint32(16 * (125 - sz))
					*memmap.PtrUint32(0x5D4594, off+4) = uint32(nox_common_randomIntMinMax_415FF0(4, 48, nil, 684))
					*memmap.PtrUint32(0x5D4594, off+8) = 1
					c := C.int(uint8(nox_common_randomIntMinMax_415FF0(0, 64, nil, 688)))
					if v18 != 0 {
						*memmap.PtrUint32(0x5D4594, off+12) = uint32(C.nox_color_rgb_4344A0(c, c, 255))
					} else {
						*memmap.PtrUint32(0x5D4594, off+12) = uint32(C.nox_color_rgb_4344A0(255, c, c))
					}
				}
			}
		}
	}
	if v18 == 0 {
		var v16 uint32
		if int32(C.dword_5d4594_1096260) <= 0 {
			v16 = uint32(int32(C.dword_5d4594_1096256) >> 3)
		} else {
			v15 := int32(C.dword_5d4594_1096260) + int32(C.dword_5d4594_1096256)
			C.dword_5d4594_1096256 = C.uint32_t(v15)
			C.dword_5d4594_1096260--
			v16 = uint32(v15 >> 3)
			if int32(v16) >= 10 {
				v16 = 0
				C.dword_5d4594_1096256 = 0
			}
		}
		C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1090276), C.int(*memmap.PtrUint32(0x5D4594, 1092996+4*uintptr(v16))))
	}
	C.sub_472080()
	return 1
}

func nox_go_sprintf_plr_283(dst *C.char, name unsafe.Pointer, idx C.int) {
	noxSprintfG(unsafe.Pointer(dst), "%.6s%2.2d.plr", name, idx)
}

func nox_go_sprintf_hm_283(dst *C.char, idx C.int) {
	noxSprintfG(unsafe.Pointer(dst), "HealthMana%d", idx)
}

func nox_go_swprintf_1_283(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}

func nox_go_swprintf_2_283(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer, a2 unsafe.Pointer) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1, a2)
}

func nox_go_swprintf_int_283(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}
