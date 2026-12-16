package legacy

/*
#include <stdio.h>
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
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "client__draw__debugdraw.h"
#include "client__draw__fx.h"
#include "client__draw__plasma.h"
#include "client__drawable__drawable.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guimsg.h"
#include "client__gui__guishop.h"
#include "client__gui__guisumn.h"
#include "client__gui__window.h"
#include "client__video__draw_common.h"
#include "common__net_list.h"
#include "input_common.h"

extern uint64_t qword_581450_9544;
extern uint64_t qword_581450_9552;
extern uint32_t dword_5d4594_1098456;
extern uint32_t dword_5d4594_1098620;
extern uint32_t dword_5d4594_1098596;
extern uint32_t dword_5d4594_1098604;
extern uint32_t dword_5d4594_1098592;
extern uint32_t dword_5d4594_1098580;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_1098576;
extern uint32_t dword_5d4594_1321196;
extern uint32_t dword_5d4594_1321036;
extern uint32_t dword_5d4594_1321024;
extern uint32_t dword_5d4594_1320988;
extern uint32_t dword_5d4594_1321208;
extern uint32_t dword_5d4594_1321032;
extern uint32_t dword_5d4594_1321044;
extern uint32_t nox_xxx_screenWidth_587000_184452;
extern uint32_t dword_5d4594_1320992;
extern uint32_t dword_5d4594_1321204;
extern uint32_t dword_5d4594_1321040;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_black_2650656;
extern uint32_t dword_5d4594_1316408;

static int nox_go_sscanf_int_281(const char* s, int* out) {
	return sscanf(s, "%d", out);
}
static int nox_go_window_call_94_281(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static void nox_go_wnd_set_all_funcs_281(nox_window* w, void* f1, void* f2, void* f3) {
	nox_window_set_all_funcs(w, f1, f2, f3);
}
static int nox_go_item_amount_dlg_281(wchar2_t* title, int x, int y, int a4, int a5, const void* a6, int a7, int a8, void* f1, void* f2) {
	return nox_gui_itemAmountDialog_4C0430(title, x, y, a4, a5, a6, a7, a8, f1, f2);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd281U8(p, off uintptr) uint8      { return *(*uint8)(unsafe.Pointer(p + off)) }
func rd281U16(p, off uintptr) uint16    { return *(*uint16)(unsafe.Pointer(p + off)) }
func rd281U32(p, off uintptr) uint32    { return *(*uint32)(unsafe.Pointer(p + off)) }
func wr281U32(p, off uintptr, v uint32) { *(*uint32)(unsafe.Pointer(p + off)) = v }

// ============================================================================
// 1. client__drawable__drawdb.c
// ============================================================================

//export nox_parse_thing_light_dir
func nox_parse_thing_light_dir(obj *C.nox_thing, f *C.nox_memfile, attr_value *C.char) C.bool {
	var deg C.int
	if C.nox_go_sscanf_int_281(attr_value, &deg) != 1 {
		return false
	}
	if deg < 0 || deg >= 360 {
		return false
	}
	q52 := math.Float64frombits(uint64(C.qword_581450_9552))
	q44 := math.Float64frombits(uint64(C.qword_581450_9544))
	obj.light_dir = C.uint16_t(int64(float64(deg)*(*memmap.PtrFloat64(0x581450, 9560))*q52 + q44))
	obj.field_10 = 0
	return true
}

//export nox_parse_thing_light_penumbra
func nox_parse_thing_light_penumbra(obj *C.nox_thing, f *C.nox_memfile, attr_value *C.char) C.bool {
	var deg C.int
	if C.nox_go_sscanf_int_281(attr_value, &deg) != 1 {
		return false
	}
	if deg < 0 || deg >= 180 {
		return false
	}
	q52 := math.Float64frombits(uint64(C.qword_581450_9552))
	q44 := math.Float64frombits(uint64(C.qword_581450_9544))
	obj.light_penumbra = C.uint16_t(int64(float64(deg)*(*memmap.PtrFloat64(0x581450, 9560))*q52 + q44))
	return true
}

//export nox_parse_thing_client_update
func nox_parse_thing_client_update(obj *C.nox_thing, f *C.nox_memfile, attr_value *C.char) C.bool {
	delim, freeDelim := alloc.CString(" \t\n\r")
	v3 := C.strtok(attr_value, (*C.char)(unsafe.Pointer(delim)))
	freeDelim()
	v5 := uintptr(0)
	for {
		v4 := *(*(*C.char))(memmap.PtrOff(0x587000, 175072+8*v5))
		if v4 == nil {
			break
		}
		if C.strcmp(v4, v3) == 0 {
			break
		}
		v5++
	}
	if *memmap.PtrUint32(0x587000, 175072+8*v5) == 0 {
		return false
	}
	obj.client_update = C.uint32_t(*memmap.PtrUint32(0x587000, 175076+8*v5))
	return true
}

//export sub_4F0640
func sub_4F0640() C.int {
	for off := uintptr(208180); ; off += 20 {
		v0 := *(*(*C.char))(memmap.PtrOff(0x587000, off))
		if v0 == nil {
			break
		}
		v3 := v0
		if *(*byte)(unsafe.Pointer(v0)) == 35 {
			v3 = (*C.char)(unsafe.Add(unsafe.Pointer(v3), 1))
		}
		*memmap.PtrUint32(0x587000, off+4) = uint32(C.nox_xxx_getNameId_4E3AA0(v3))
	}
	resolveModifs := func(base uintptr) {
		for off := base; ; off += 24 {
			s := *(*(*C.char))(memmap.PtrOff(0x587000, off))
			if s == nil {
				break
			}
			id := C.nox_xxx_modifGetIdByName_413290(s)
			*memmap.PtrUint32(0x587000, off-4) = uint32(uintptr(C.nox_xxx_modifGetDescById_413330(id)))
		}
	}
	resolveModifs(210712)
	resolveModifs(210856)
	resolveModifs(211000)
	resolveModifs(209344)
	return 0
}

//export nox_xxx_draw_44C650_free_kind
func nox_xxx_draw_44C650_free_kind(lpMem unsafe.Pointer, kind C.int) {
	p := uintptr(lpMem)
	switch kind {
	case 2, 3:
		if v := rd281U32(p, 4); v != 0 {
			C.free(unsafe.Pointer(uintptr(v)))
		}
		C.free(lpMem)
	case 4:
		for i := uintptr(0); i < 5; i++ {
			if v := rd281U32(p, 4+i*4); v != 0 {
				C.free(unsafe.Pointer(uintptr(v)))
			}
		}
		C.free(lpMem)
	case 5:
		C.nox_xxx_draw_44C780(C.int(p + 4))
		C.free(lpMem)
	case 6:
		C.sub_44C7B0(C.int(p))
		C.free(lpMem)
	case 7:
		for i := uintptr(0); i < 16; i++ {
			C.nox_xxx_draw_44C780(C.int(p + 8 + i*48))
		}
		C.free(lpMem)
	case 8:
		for i := uintptr(0); i < 3; i++ {
			C.nox_xxx_draw_44C780(C.int(p + 8 + i*48))
		}
		C.free(lpMem)
	default:
		C.free(lpMem)
	}
}

// ============================================================================
// 2. client__gui__guishop.c
// ============================================================================

//export sub_478730
func sub_478730(a1 *C.int) {
	a1p := uintptr(unsafe.Pointer(a1))
	ax := int32(rd281U32(a1p, 0))
	ay := int32(rd281U32(a1p, 4))
	v1 := (ax - int32(*memmap.PtrUint32(0x5D4594, 1098380))) / 50
	v2 := (ay - int32(*memmap.PtrUint32(0x5D4594, 1098384)) + int32(C.dword_5d4594_1107036)) / 50
	if v1 >= 6 {
		v1 = 5
	}
	if v2 >= 10 {
		v2 = 9
	}
	v3 := uintptr(v2 + 10*v1)
	if *memmap.PtrUint32(0x5D4594, 1098640+140*v3) == 0 {
		return
	}
	v5 := uintptr(memmap.PtrOff(0x5D4594, 1098636+140*v3))
	v6 := uint32(C.sub_4674A0())
	v7 := rd281U32(v5, 34*4)
	v8 := int32(rd281U32(v5, 4))
	if v6 < uint32(v8)*v7 {
		v8 = int32(v6 / v7)
	}
	if v8 == 0 {
		sub_479520(C.int(v7 - v6))
		return
	}
	var v9 unsafe.Pointer
	dr := uintptr(rd281U32(v5, 0))
	if (rd281U32(dr, 112) & 0x13001000) != 0 {
		v9 = unsafe.Pointer(dr + 432)
	}
	C.sub_4C05F0(1, C.int(v7))
	v14 := C.int(rd281U32(dr, 108))
	v13 := C.int(rd281U32(v5, 4*uintptr(rd281U32(v5, 4))+4))
	k, freeK := alloc.CString("BuyLabel")
	v10 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 328)
	freeK()
	C.nox_go_item_amount_dlg_281(v10, C.int(ax), C.int(ay), v13, v14, v9, C.int(v8), 0, C.sub_478850, nil)
}

//export nox_client_tradeXxxBuyAccept_478880
func nox_client_tradeXxxBuyAccept_478880(a1 C.int, a2 C.short) {
	if C.sub_467B00(a1, 1) != 0 {
		buf, freeBuf := alloc.Malloc(4)
		p := uintptr(buf)
		*(*uint16)(unsafe.Pointer(p)) = 5833
		*(*uint16)(unsafe.Pointer(p + 2)) = uint16(a2)
		C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(buf), 4)
		freeBuf()
	} else {
		C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
		k, freeK := alloc.CString("pickup.c:CarryingTooMuch")
		v2 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 207)
		freeK()
		nox_xxx_printCentered_445490(v2)
	}
}

//export sub_4788F0
func sub_4788F0(a1, a2 C.int) {
	if C.sub_467B00(a1, a2) != 0 {
		buf, freeBuf := alloc.Malloc(8)
		p := uintptr(buf)
		*(*uint8)(unsafe.Pointer(p)) = 0xC9 // -55
		*(*uint8)(unsafe.Pointer(p + 1)) = 23
		*(*uint16)(unsafe.Pointer(p + 2)) = uint16(a1)
		*(*uint8)(unsafe.Pointer(p + 4)) = uint8(a2)
		C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(buf), 5)
		freeBuf()
	} else {
		C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
		k, freeK := alloc.CString("pickup.c:CarryingTooMuch")
		v2 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 233)
		freeK()
		nox_xxx_printCentered_445490(v2)
	}
}

//export sub_478B10
func sub_478B10(a1 *C.int2) *C.wchar2_t {
	v1 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1098576))), 3806)
	v5, free5 := alloc.New(C.uint(0))
	defer free5()
	v6, free6 := alloc.New(C.uint(0))
	defer free6()
	v4, free4 := alloc.New(C.int(0))
	defer free4()
	v3, free3 := alloc.New(C.int(0))
	defer free3()
	C.nox_client_wndGetPosition_46AA60(v1, v5, v6)
	C.nox_window_get_size(v1, v4, v3)
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1098456))), a1.field_0, a1.field_4)
	res := (*C.wchar2_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1098596)))
	if res == nil {
		k, freeK := alloc.CString("SellInstructions")
		res = nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 597)
		freeK()
		C.dword_5d4594_1098596 = C.uint32_t(uintptr(unsafe.Pointer(res)))
	}
	if res != nil {
		return (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_drawStringWrap_43FAF0(nil, res, C.int(*v5)+8, C.int(*v6)+8, *v4-16, *v3-16)))))
	}
	return nil
}

//export nox_xxx_cliStartShopDlg_478FD0
func nox_xxx_cliStartShopDlg_478FD0(a1 *C.wchar2_t, a2 *C.char, a3 C.int) C.int {
	w576 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1098576)))
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w576, 3810)
	C.sub_445C20()
	C.dword_5d4594_1098624 = 1
	C.dword_5d4594_1098628 = 1
	C.nox_window_set_hidden(w576, 0)
	C.nox_xxx_wnd_46ABB0(w576, 1)
	C.nox_xxx_wndShowModalMB_46A8C0(w576)
	*memmap.PtrUint32(0x5D4594, 1098612) = uint32(C.nox_client_getRenderGUI())
	C.nox_client_setRenderGUI(0)
	C.sub_467BB0()
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1097300))
	if a1 != nil {
		C.nox_wcscpy(dst, a1)
	} else {
		C.nox_wcscpy(dst, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1107044)))
	}
	C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v3))), C.int(uintptr(unsafe.Pointer(dst))))
	if C.strlen(a2) != 0 {
		s := nox_strman_loadString_40F1D0(a2, (**C.char)(memmap.PtrOff(0x5D4594, 1098608)), nil, 1128)
		C.dword_5d4594_1098604 = C.uint32_t(uintptr(unsafe.Pointer(s)))
	} else {
		C.dword_5d4594_1098604 = 0
		*memmap.PtrUint32(0x5D4594, 1098608) = 0
	}
	C.nox_xxx_getShopPic_4790F0(a3)
	if v := *memmap.PtrUint32(0x5D4594, 1098608); v != 0 {
		C.nox_xxx_playDialogFile_44D900((*C.uchar)(unsafe.Pointer(uintptr(v))), 100)
	}
	C.dword_5d4594_1107036 = 0
	return C.nox_go_window_call_94_281(C.int(C.dword_5d4594_1098580), 16394, C.int(C.dword_5d4594_1098592), 0)
}

//export sub_479520
func sub_479520(a1 C.int) {
	k1, free1 := alloc.CString("NotEnoughGold")
	v1 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 1346)
	free1()
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1097352))
	nox_go_swprintf_int_281(dst, v1, a1)
	k2, free2 := alloc.CString("ShopInformationTitle")
	v2 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 1350)
	free2()
	C.nox_xxx_dialogMsgBoxCreate_449A10((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1098576))), v2, dst, 33, nil, nil)
	C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
}

//export sub_479740
func sub_479740(a1 C.int, a2 C.uint) {
	mpos := C.nox_client_getMousePos_4309F0()
	v10 := uint32(C.sub_4674A0())
	if C.dword_5d4594_1098620 == 1 {
		return
	}
	v4 := uintptr(uint32(C.sub_4676D0(a1)))
	if v4 == 0 {
		return
	}
	var v2 unsafe.Pointer
	if (rd281U32(v4, 112) & 0x13001000) != 0 {
		v2 = unsafe.Pointer(v4 + 432)
	}
	C.sub_4C05F0(1, C.int(a2))
	if uint32(a2) > v10 {
		sub_479520(C.int(uint32(a2) - v10))
		C.sub_467680()
	} else {
		v9 := C.int(rd281U32(v4, 108))
		k, freeK := alloc.CString("RepairLabel")
		v6 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1580)
		freeK()
		C.nox_go_item_amount_dlg_281(v6, mpos.x, mpos.y, a1, v9, v2, 1, 0, C.sub_479820, C.sub_479810)
		C.dword_5d4594_1098620 = 1
	}
}

// ============================================================================
// 3. client__gui__guisumn.c
// ============================================================================

//export nox_xxx_guiSummonCreatureLoad_4C1D80
func nox_xxx_guiSummonCreatureLoad_4C1D80() C.int {
	loadImg := func(name string) uint32 {
		s, freeS := alloc.CString(name)
		defer freeS()
		return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
	}
	*memmap.PtrUint32(0x5D4594, 1321004) = 0
	neg145 := int32(-145)
	*memmap.PtrUint32(0x5D4594, 1321000) = uint32(neg145)
	C.dword_5d4594_1320988 = C.uint32_t(int32(C.nox_win_width) - 95)
	C.dword_5d4594_1320992 = C.uint32_t(uint32(neg145))
	w32 := C.nox_window_new(nil, 8, C.nox_win_width-95, -145, 87, 115, nil)
	C.dword_5d4594_1321032 = C.uint32_t(uintptr(unsafe.Pointer(w32)))
	C.nox_go_wnd_set_all_funcs_281(w32, C.sub_4C2BD0, C.sub_4C24A0, nil)
	w36 := C.nox_window_new(w32, 136, 5, 38, 76, 76, nil)
	C.dword_5d4594_1321036 = C.uint32_t(uintptr(unsafe.Pointer(w36)))
	C.nox_go_wnd_set_all_funcs_281(w36, C.nox_xxx_wndSummonProc_4C2B10, C.nox_xxx_guiDrawSummonBox_4C1FE0, C.sub_4C2C20)
	k, freeK := alloc.CString("ToolTipSummon")
	v0 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 818)
	freeK()
	C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(C.dword_5d4594_1321036)+36)), v0)
	*memmap.PtrUint32(0x5D4594, 1320996) = loadImg("CreatureCageBottom")
	v1 := C.nox_window_new(w36, 160, 0, 0, 1, 1, nil)
	v2 := loadImg("CreatureCageTop")
	C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(v1))), C.int(v2))
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(v1))), -5, -38)
	v3 := C.nox_window_new(w32, 8, 19, 0, 48, 39, nil)
	C.nox_go_wnd_set_all_funcs_281(v3, C.sub_4C2BE0, C.sub_4C24A0, nil)
	*memmap.PtrUint32(0x5D4594, 1321008) = loadImg("CreatureCageHuntButtonLit")
	*memmap.PtrUint32(0x5D4594, 1321012) = loadImg("CreatureCageHuntButton")
	*memmap.PtrUint32(0x5D4594, 1321016) = loadImg("CreatureCageGuardButtonLit")
	*memmap.PtrUint32(0x5D4594, 1321020) = loadImg("CreatureCageGuardButton")
	C.dword_5d4594_1321024 = C.uint32_t(loadImg("CreatureCageEscortButtonLit"))
	*memmap.PtrUint32(0x5D4594, 1321028) = loadImg("CreatureCageEscortButton")
	v4 := C.nox_window_new(nil, 168, C.int(C.dword_5d4594_1320988)+27, C.int(C.dword_5d4594_1320992)+12, 34, 34, nil)
	C.dword_5d4594_1321040 = C.uint32_t(uintptr(unsafe.Pointer(v4)))
	v4p := uintptr(unsafe.Pointer(v4))
	wr281U32(v4p, 11*4, rd281U32(v4p, 11*4)|0x100)
	C.nox_go_wnd_set_all_funcs_281(v4, C.nox_xxx_wndSummonBigButtonProc_4C24B0, nil, C.sub_4C2CE0)
	C.nox_xxx_wndSetIcon_46AE60(C.int(v4p), C.int(*memmap.PtrUint32(0x5D4594, 1321028)))
	C.sub_46AEC0(C.int(v4p), C.int(C.dword_5d4594_1321024))
	C.nox_xxx_wndSetIconLit_46AEA0(C.int(v4p), C.int(C.dword_5d4594_1321024))
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(v4p), -27, -12)
	*memmap.PtrUint8(0x5D4594, 1321200) = 0
	C.nox_window_set_hidden(w32, 1)
	C.nox_window_set_hidden(v4, 1)
	for off := uintptr(1321060); off < 1321188; off += 32 {
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	C.sub_4C2BF0()
	C.dword_5d4594_1321044 = 0
	C.dword_5d4594_1321204 = 0
	C.dword_5d4594_1321196 = 0
	return 1
}

//export nox_xxx_wndSummonCreateList_4C2560
func nox_xxx_wndSummonCreateList_4C2560(a1 *C.int2) {
	C.nox_xxx_screenWidth_587000_184452 = 0
	v12, free12 := alloc.New(C.int(0))
	defer free12()
	v13, free13 := alloc.New(C.int(0))
	defer free13()
	fName, freeFName := alloc.CString(`C:\NoxPost\src\Client\Gui\guisumn.c`)
	defer freeFName()
	for off := uintptr(184344); off < 184368; off += 4 {
		if off != 184352 {
			keyPtr := *(*(*C.char))(memmap.PtrOff(0x587000, off))
			v2 := nox_strman_loadString_40F1D0(keyPtr, nil, (*C.char)(unsafe.Pointer(fName)), 588)
			C.nox_xxx_drawGetStringSize_43F840(nil, v2, v12, v13, C.nox_win_width)
			if int32(C.nox_xxx_screenWidth_587000_184452) < int32(*v12) {
				C.nox_xxx_screenWidth_587000_184452 = C.uint32_t(*v12)
			}
		}
	}
	C.nox_xxx_screenWidth_587000_184452 += 8
	sw := int32(C.nox_xxx_screenWidth_587000_184452)
	v3 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil)) + 2
	v5 := int32(a1.field_0) - sw/2
	v6 := 5*v3 + 12
	if v5 < 0 {
		v5 = 0
	} else if sw+v5 >= int32(C.nox_win_width) {
		v5 = int32(C.nox_win_width) - sw - 1
	}
	v7 := int32(a1.field_4) - v6/2
	if v7 < 0 {
		v7 = 0
	} else if v6+v7 >= int32(C.nox_win_height) {
		v7 = int32(C.nox_win_width) - v6 - 1
	}
	w44 := C.nox_window_new(nil, 40, C.int(v5), C.int(v7), C.int(sw), C.int(v6), nil)
	C.dword_5d4594_1321044 = C.uint32_t(uintptr(unsafe.Pointer(w44)))
	C.nox_go_wnd_set_all_funcs_281(w44, nil, C.sub_4C26F0, nil)
	C.nox_xxx_wndShowModalMB_46A8C0(w44)
	v8 := int32(0)
	for i := int32(0); i < 6; i++ {
		if i != 2 {
			v10 := C.nox_window_new(w44, 8, 0, C.int(v8), C.int(sw), C.int(v3+1), nil)
			C.nox_go_wnd_set_all_funcs_281(v10, C.nox_xxx_clientOrderCreature_4C2A60, C.sub_4C27F0, nil)
			wr281U32(uintptr(unsafe.Pointer(v10)), 8*4, uint32(i))
			v8 += v3 + 2
		}
	}
	C.nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
}

//export sub_4C27F0
func sub_4C27F0(a1 *C.uint32_t) C.int {
	if C.dword_5d4594_1321208 == 0 {
		k, freeK := alloc.CString("CarnivorousPlant")
		C.dword_5d4594_1321208 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(k))))
		freeK()
	}
	a1p := uintptr(unsafe.Pointer(a1))
	idx := rd281U32(a1p, 8*4)
	if C.dword_5d4594_1321204 == 0 && idx == 1 {
		return 1
	}
	keyPtr := *(*(*C.char))(memmap.PtrOff(0x587000, 184344+4*uintptr(idx)))
	v2 := nox_strman_loadString_40F1D0(keyPtr, nil, nil, 446)
	v11, free11 := alloc.New(C.uint(0))
	defer free11()
	v10, free10 := alloc.New(C.uint(0))
	defer free10()
	v12, free12 := alloc.New(C.int(0))
	defer free12()
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), v11, v10)
	C.nox_xxx_drawGetStringSize_43F840(nil, v2, v12, nil, 0)
	mpos := C.nox_client_getMousePos_4309F0()
	C.nox_xxx_guiFontHeightMB_43F320(nil)
	v4 := (int32(C.nox_xxx_screenWidth_587000_184452)-int32(*v12))/2 + 1
	px := C.int(int32(*v11) + v4)
	py := C.int(int32(*v10) + 3)
	s2 := (*C.short)(unsafe.Pointer(v2))
	if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(a1)), mpos.x, mpos.y)) {
		C.sub_4C2A00(px, py, C.int(C.nox_color_yellow_2589772), C.int(C.nox_color_black_2650656), s2)
		if idx != *memmap.PtrUint32(0x587000, 184552) {
			*memmap.PtrUint32(0x587000, 184552) = idx
			C.nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		}
		return 1
	}
	var col C.int
	if C.dword_5d4594_1321204 != 0 {
		if C.sub_4C2DD0(C.int(C.dword_5d4594_1321204)) != 0 || (idx != 4 && idx != 5) {
			col = C.int(C.nox_color_white_2523948)
		} else {
			col = C.int(*memmap.PtrUint32(0x85B3FC, 956))
		}
	} else {
		if (idx != 4 && idx != 5) || C.sub_4C2E00() != 0 {
			col = C.int(C.nox_color_blue_2650684)
		} else {
			col = C.int(*memmap.PtrUint32(0x85B3FC, 956))
		}
	}
	C.sub_4C2A00(px, py, col, C.int(C.nox_color_black_2650656), s2)
	return 1
}

//export sub_4C2CE0
func sub_4C2CE0() C.int {
	var key string
	var line int
	switch *memmap.PtrUint32(0x587000, 184448) {
	case 3:
		key, line = "ccs:GUARD", 785
	case 4:
		key, line = "ccs:ESCORT", 782
	case 5:
		key, line = "ccs:HUNT", 788
	default:
		return 1
	}
	k, freeK := alloc.CString(key)
	v := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, line)
	freeK()
	C.nox_xxx_cursorSetTooltip_4776B0(v)
	return 1
}

// ============================================================================
// 4. client__draw__plasma.c
// ============================================================================

//export sub_4BA230
func sub_4BA230(a1, a2, a3, a4, a5 C.int) C.int {
	if *memmap.PtrUint32(0x5D4594, 1316404) == 0 {
		*memmap.PtrUint32(0x5D4594, 1313828) = uint32(C.nox_color_rgb_4344A0(40, 180, 255))
		*memmap.PtrUint32(0x5D4594, 1313832) = uint32(C.nox_color_rgb_4344A0(255, 255, 255))
		*memmap.PtrUint32(0x5D4594, 1313836) = uint32(C.nox_color_rgb_4344A0(40, 180, 255))
		*memmap.PtrUint32(0x5D4594, 1313844) = 8
		*memmap.PtrUint32(0x5D4594, 1313852) = 8
		*memmap.PtrUint32(0x5D4594, 1313856) = 0
		*memmap.PtrUint32(0x5D4594, 1313860) = 0
		*memmap.PtrUint8(0x5D4594, 1313840) = 16
		*memmap.PtrUint8(0x5D4594, 1313842) = 16
		*memmap.PtrUint32(0x5D4594, 1313848) = 12
		*memmap.PtrUint8(0x5D4594, 1313841) = 24
		*memmap.PtrUint32(0x5D4594, 1313864) = 0
		for off := uintptr(1313900); off < 1316420; off += 28 {
			*memmap.PtrUint32(0x5D4594, off-8) = 0
			*memmap.PtrUint32(0x5D4594, off-4) = 0
			*memmap.PtrUint32(0x5D4594, off) = 0
			*memmap.PtrUint32(0x5D4594, off+4) = 0
			*memmap.PtrUint32(0x5D4594, off+8) = 0
		}
		*memmap.PtrUint32(0x5D4594, 1316404) = 1
	}
	C.sub_4BA670(a1, a2, a3, a4, a5)
	var result int32
	for i := uintptr(0); i < 3; i++ {
		result = int32(C.dword_5d4594_1316408)
		if result+1 <= 0 {
			continue
		}
		for v10 := int32(0); v10 < int32(C.dword_5d4594_1316408)+1; v10++ {
			v11 := 28 * (30*i + uintptr(v10))
			v12 := int32(*memmap.PtrUint32(0x5D4594, 1313900+v11)) + int32(*memmap.PtrUint32(0x5D4594, 1313896+v11))
			if v12 >= 256 {
				v12 -= 256
			} else if v12 < 0 {
				v12 += 255
			}
			*memmap.PtrUint32(0x5D4594, 1313896+v11) = uint32(v12)
			if v10 == 0 {
				*memmap.PtrUint32(0x5D4594, 1313896+840*i) = uint32(a1)
			}
			v14 := int32(*memmap.PtrUint32(0x5D4594, 1313904+v11)) + int32(*memmap.PtrUint32(0x5D4594, 1313900+v11))
			if i == 1 {
				if v14 > 10 {
					v14 = 10
				} else if v14 < -10 {
					v14 = -10
				}
			} else {
				if v14 > 25 {
					v14 = 25
				} else if v14 < -25 {
					v14 = -25
				}
			}
			*memmap.PtrUint32(0x5D4594, 1313900+v11) = uint32(v14)
			v15 := int32(*memmap.PtrUint32(0x5D4594, 1313908+v11)) - 1
			*memmap.PtrUint32(0x5D4594, 1313908+v11) = uint32(v15)
			if v15 <= 0 {
				*memmap.PtrUint32(0x5D4594, 1313908+v11) = uint32(nox_common_randomIntMinMax_415FF0(10, 90, nil, 378))
				acc := int32(nox_common_randomIntMinMax_415FF0(4, 8, nil, 382))
				if nox_common_randomIntMinMax_415FF0(0, 1, nil, 385) != 0 {
					acc = -acc
				}
				*memmap.PtrUint32(0x5D4594, 1313904+v11) = uint32(acc)
				if i == 1 {
					*memmap.PtrUint32(0x5D4594, 1314732+28*uintptr(v10)) = uint32(nox_common_randomIntMinMax_415FF0(40, 50, nil, 392))
				} else {
					*memmap.PtrUint32(0x5D4594, 1313892+v11) = uint32(nox_common_randomIntMinMax_415FF0(80, 110, nil, 395))
					if v10 < 4 && nox_common_randomIntMinMax_415FF0(0, 100, nil, 402) > 90 {
						*memmap.PtrUint32(0x5D4594, 1313892+v11) = uint32(nox_common_randomIntMinMax_415FF0(150, 200, nil, 407))
						*memmap.PtrUint32(0x5D4594, 1313908+v11) *= 2
					}
				}
			}
			result = int32(C.dword_5d4594_1316408)
		}
	}
	a1a, freeA1a := alloc.New(C.int2{})
	defer freeA1a()
	a2a, freeA2a := alloc.New(C.int2{})
	defer freeA2a()
	a3a, freeA3a := alloc.New(C.int2{})
	defer freeA3a()
	a4a, freeA4a := alloc.New(C.int2{})
	defer freeA4a()
	for j := uintptr(0); j < 3; j++ {
		if result <= 0 {
			continue
		}
		v17 := uintptr(memmap.PtrOff(0x5D4594, 1313896+840*j))
		for v5 := int32(0); v5 < int32(C.dword_5d4594_1316408); v5++ {
			v36 := int32(rd281U32(v17-4, 0))
			v18 := uintptr(rd281U32(v17, 0))
			a1a.field_0 = C.int(rd281U32(v17-12, 0))
			a1a.field_4 = C.int(rd281U32(v17-8, 0))
			v37 := float32(float64(v36))
			a3a.field_0 = C.int(int32(v37 * (*memmap.PtrFloat32(0x587000, 194136+8*v18))))
			a3a.field_4 = C.int(int32(v37 * (*memmap.PtrFloat32(0x587000, 194140+8*v18))))
			a2a.field_0 = C.int(rd281U32(v17, 4*4))
			a2a.field_4 = C.int(rd281U32(v17, 5*4))
			v27 := uintptr(rd281U32(v17, 7*4))
			a4a.field_0 = C.int(int32(float32(float64(v37) * float64(*memmap.PtrFloat32(0x587000, 194136+8*v27)))))
			a4a.field_4 = C.int(int32(v37 * (*memmap.PtrFloat32(0x587000, 194140+8*v27))))
			col := C.int(*memmap.PtrUint32(0x5D4594, 1313828+4*j))
			C.sub_4BE800(col)
			C.sub_4BE810(1, col, C.int(*memmap.PtrUint32(0x5D4594, 1313844+4*j)), C.char(*memmap.PtrUint8(0x5D4594, 1313840+j)))
			if j == 1 {
				C.sub_4BEAD0(a1a, a2a, a3a, a4a, 8, 1)
			} else {
				C.sub_4BEAD0(a1a, a2a, a3a, a4a, 8, 0)
			}
			result = int32(C.dword_5d4594_1316408)
			v17 += 28
		}
	}
	return C.int(result)
}

//export nox_thing_plasma_draw
func nox_thing_plasma_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	mpos := C.nox_client_getMousePos_4309F0()
	var v9, y1, v10, v11 int32
	var v26 uint8
	if rd281U8(a2, 432) != 0 {
		getSprite := func(code uint32) uintptr {
			cl := C.nox_xxx_netClearHighBit_578B30(C.short(code))
			if C.nox_xxx_netTestHighBit_578B70(C.uint(code)) != 0 {
				return uintptr(unsafe.Pointer(C.nox_xxx_netSpriteByCodeStatic_45A720(cl)))
			}
			return uintptr(unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(cl)))
		}
		v15 := getSprite(rd281U32(a2, 437))
		v19 := getSprite(rd281U32(a2, 441))
		var ax int32
		if v15 != 0 && v19 != 0 {
			v20 := int32(rd281U32(a1p, 20))
			v21 := int32(rd281U32(a1p, 16))
			v22 := int32(rd281U32(a1p, 0))
			v23 := int32(rd281U32(a1p, 4))
			v9 = v22 + int32(rd281U32(v15, 12)) - v21
			ax = v9
			y1 = int32(rd281U32(v15, 16)) - v20 + v23 - 20
			v10 = v22 + int32(rd281U32(v19, 12)) - v21
			v11 = int32(rd281U32(v19, 16)) - v20 + v23 - 20
		} else {
			v9 = int32(a2)
			ax = int32(a2)
			y1 = int32(a1p)
			v10 = int32(a1p)
			v11 = int32(a1p)
		}
		v25, free25 := alloc.New(C.float2{
			field_0: C.float(float64(mpos.x) - float64(ax)),
			field_4: C.float(float64(mpos.y) - float64(y1)),
		})
		v26 = uint8(C.nox_xxx_math_509ED0(v25))
		free25()
	} else {
		v4 := int32(rd281U16(a2, 439))
		v26 = rd281U8(a2, 433)
		v5 := int32(rd281U32(a1p, 20))
		v6 := int32(rd281U32(a1p, 16))
		v7 := int32(rd281U32(a1p, 0))
		v8 := int32(rd281U32(a1p, 4))
		v9 = v7 + int32(rd281U16(a2, 437)) - v6
		y1 = v4 - v5 + v8 - 20
		v10 = v7 + int32(rd281U16(a2, 441)) - v6
		v11 = int32(rd281U16(a2, 443)) - v5 + v8 - 20
	}
	sub_4BA230(C.int(v26), C.int(v9), C.int(y1), C.int(v10), C.int(v11))
	return 1
}

func nox_go_swprintf_int_281(dst *C.wchar2_t, fmt *C.wchar2_t, a1 C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}
