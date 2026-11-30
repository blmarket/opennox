package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "client__draw__animdraw.h"
#include "client__draw__armordraw.h"
#include "client__draw__basedraw.h"
#include "client__draw__flagdraw.h"
#include "client__draw__fx.h"
#include "client__draw__lvupdraw.h"
#include "client__draw__parse__parse.h"
#include "client__draw__partrain.h"
#include "client__draw__slavedraw.h"
#include "client__draw__staticdraw.h"
#include "client__draw__triggerdraw.h"
#include "client__draw__weapondraw.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guicon.h"
#include "client__gui__guimsg.h"
#include "client__gui__servopts__advserv.h"
#include "client__system__parsecmd.h"
#include "noxstring.h"

extern uint32_t dword_5d4594_1316972;
extern uint32_t dword_5d4594_1193712;
extern uint32_t dword_5d4594_825744;
extern uint32_t dword_5d4594_825736;
extern uint32_t dword_8531A0_2572;
extern uint32_t nox_color_black_2650656;
extern int nox_win_width;
extern int nox_win_height;
extern int nox_server_gameSettingsUpdated;

int sub_48C9F0(int* a1);

static int nox_go_swprintf_275_int(wchar2_t* dst, wchar2_t* fmt, int a1) {
	return nox_swprintf(dst, fmt, a1);
}
static void nox_go_sub_440A20_275_int(wchar2_t* fmt, int a1) {
	sub_440A20(fmt, a1);
}
static int nox_go_netSendLineMessage_275_int(int a1, wchar2_t* fmt, int v) {
	return nox_xxx_netSendLineMessage_4D9EB0(a1, fmt, v);
}
static int nox_go_console_printf_275_wstr(unsigned char cl, wchar2_t* fmt, wchar2_t* arg) {
	return nox_gui_console_Printf_450C00(cl, fmt, arg);
}
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_thing_base_draw
func nox_thing_base_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	C.nox_thing_weapon_draw(a1, dr)
	return 1
}

//export nox_thing_armor_draw
func nox_thing_armor_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	sub_4B96F0(dr)
	return nox_thing_static_draw((*C.uint32_t)(unsafe.Pointer(a1)), dr)
}

//export nox_thing_armor_animate_draw
func nox_thing_armor_animate_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	sub_4B96F0(dr)
	return C.nox_thing_animate_draw((*C.uint32_t)(unsafe.Pointer(a1)), dr)
}

//export nox_thing_slave_draw
func nox_thing_slave_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	d := (*C.nox_thing_static_random_draw_t)(dr.field_76)
	img := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(d.images), uintptr(dr.field_77)*unsafe.Sizeof(unsafe.Pointer(nil))))
	C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
	return 1
}

//export nox_things_slave_draw_parse
func nox_things_slave_draw_parse(obj *C.nox_thing, f *C.nox_memfile, attr_value *C.char) C.bool {
	obj.draw_func = (*[0]byte)(C.nox_thing_slave_draw)
	v3 := C.nox_xxx_spriteLoadStaticRandomData_44C000(attr_value, f)
	obj.field_5c = v3
	obj.field_60 = 0
	return v3 != nil
}

//export nox_thing_static_draw
func nox_thing_static_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	if dr.flags28&0x40000 == 0 || dr.flags30&0x1000000 != 0 {
		d := (*C.nox_thing_static_draw_t)(dr.field_76)
		C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, unsafe.Pointer(d.img))
	}
	return 1
}

//export nox_thing_static_random_draw
func nox_thing_static_random_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	d := (*C.nox_thing_static_random_draw_t)(dr.field_76)
	img := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(d.images), uintptr(dr.field_77)*unsafe.Sizeof(unsafe.Pointer(nil))))
	C.nox_xxx_drawObject_4C4770_draw((*C.nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
	return 1
}

//export nox_things_static_random_draw_parse
func nox_things_static_random_draw_parse(obj *C.nox_thing, f *C.nox_memfile, attr_value *C.char) C.bool {
	obj.draw_func = (*[0]byte)(C.nox_thing_static_random_draw)
	obj.field_5c = C.nox_xxx_spriteLoadStaticRandomData_44C000(attr_value, f)
	return obj.field_5c != nil
}

//export nox_thing_falling_sparks_draw_4B7740
func nox_thing_falling_sparks_draw_4B7740(a1, a2 C.int, dr *C.nox_drawable) *C.uint32_t {
	pDr := unsafe.Pointer(dr)
	p2 := intPtr(a2)
	v3 := (*C.int2)(unsafe.Add(pDr, 12))
	a2aP, freeA2a := alloc.Malloc(8)
	defer freeA2a()
	a2a := (*C.int2)(a2aP)
	file := internCStr("C:\\NoxPost\\src\\client\\Draw\\LvUpDraw.c")
	var result C.int
	for v4 := 2; v4 > 0; v4-- {
		a2a.field_0 = v3.field_0 + C.int(nox_common_randomIntMinMax_415FF0(-15, 15, file, 35))
		v5 := int32(ldU32(pDr, 16)) + int32(nox_common_randomIntMinMax_415FF0(-15, 15, file, 36))
		a2a.field_4 = C.int(v5)
		v6 := v5 - int32(ldU32(p2, 20))
		v7 := int8(nox_common_randomIntMinMax_415FF0(8, 12, file, 40))
		result = C.sub_499950(a1, a2a, v3, C.ushort(v6), C.char(-v7))
	}
	return (*C.uint32_t)(intPtr(result))
}

//export nox_thing_levelup_draw
func nox_thing_levelup_draw(a1 C.int, dr *C.nox_drawable) C.int {
	p := memmap.PtrUint32(0x5D4594, 1313708)
	v2 := *p
	if v2 == 0 {
		v2 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("RainOrbWhite")))
		*p = v2
	}
	nox_thing_falling_sparks_draw_4B7740(C.int(v2), a1, dr)
	return 1
}

//export nox_thing_oblivion_up_draw
func nox_thing_oblivion_up_draw(a1 C.int, dr *C.nox_drawable) C.int {
	p := memmap.PtrUint32(0x5D4594, 1313712)
	v2 := *p
	if v2 == 0 {
		v2 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("RainOrbBlue")))
		*p = v2
	}
	nox_thing_falling_sparks_draw_4B7740(C.int(v2), a1, dr)
	return 1
}

//export nox_thing_flag_draw
func nox_thing_flag_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	C.nox_thing_weapon_animate_draw(a1, dr)
	if noxflags.HasGame(noxflags.GameFlag(128)) {
		pDr := unsafe.Pointer(dr)
		if ldU32(pDr, 120)&0x1000000 != 0 {
			p1 := unsafe.Pointer(a1)
			v3 := int32(ldU32(p1, 0)) + int32(ldU32(pDr, 12)) - int32(ldU32(p1, 16))
			v4 := int32(ldU32(pDr, 16)) + int32(ldU32(p1, 4)) - int32(int16(ldU16(pDr, 104))) -
				int32(int64(ldF32(pDr, 100))) - int32(ldU32(p1, 20))
			v5 := sub_4B94E0(dr)
			v6 := (*wchar2_t)(unsafe.Pointer(sub_418A80(v5)))
			if v6 != nil {
				nox_xxx_drawSetTextColor_434390(int(int32(C.dword_8531A0_2572)))
				var w C.int
				nox_xxx_drawGetStringSize_43F840(nil, v6, &w, nil, 0)
				nox_xxx_drawString_43F6E0(nil, v6, int(int32(w)/-2+v3), int(v4))
			}
		}
	}
	return 1
}

//export nox_thing_trigger_draw
func nox_thing_trigger_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	p1 := unsafe.Pointer(a1)
	v2 := int32(ldU32(p1, 0)) - int32(ldU32(p1, 16))
	v3 := int32(ldU32(p1, 4)) - int32(ldU32(p1, 20))

	px := int32(dr.pos.x)
	py := int32(dr.pos.y)
	v4 := int(px + v2 + int32(nox_float2int(dr.shape.box_left_top)))
	v12 := int(py + v3 + int32(nox_float2int(dr.shape.box_left_bottom)))
	v7 := int(px + v2 + int32(nox_float2int(dr.shape.box_right_bottom_2)))
	v8 := int(py + v3 + int32(nox_float2int(dr.shape.box_right_top_2)))
	v9 := int(px + v2 + int32(nox_float2int(dr.shape.box_left_bottom_2)))
	v10 := int(py + v3 + int32(nox_float2int(dr.shape.box_left_top_2)))
	v11 := int(px + v2 + int32(nox_float2int(dr.shape.box_right_top)))
	v5 := int(py + v3 + int32(nox_float2int(dr.shape.box_right_bottom)))

	nox_client_drawSetColor_434460(int(int32(C.nox_color_black_2650656)))
	nox_client_drawEnableAlpha_434560(1)
	nox_client_drawAddPoint_49F500(v4, v12)
	nox_client_drawAddPoint_49F500(v11, v5)
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawAddPoint_49F500(v7, v8)
	nox_client_drawAddPoint_49F500(v11, v5)
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawAddPoint_49F500(v4, v12)
	nox_client_drawAddPoint_49F500(v9, v10)
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawAddPoint_49F500(v7, v8)
	nox_client_drawAddPoint_49F500(v9, v10)
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawEnableAlpha_434560(0)
	return 1
}

//export sub_409FB0_settings
func sub_409FB0_settings(a1 C.short, a2 C.ushort) {
	v2 := int32(sub_409A70(a1))
	v3 := uint16(a2)
	ptr := memmap.PtrUint16(0x5D4594, uintptr(3488+2*v2))
	if *ptr != v3 {
		if v3 > 0x3E7 {
			v3 = 999
		}
		*ptr = v3
		C.nox_server_gameSettingsUpdated = 1
		if nox_client_isConnected_43C700() != 0 {
			v4 := nox_strman_loadString_40F1D0(internCStr("parsecmd.c:lessonsset"), nil,
				internCStr("C:\\NoxPost\\src\\Common\\System\\settings.c"), 389)
			C.nox_go_sub_440A20_275_int(v4, C.int(v3))
		}
	}
}

//export nox_xxx_pickupGold_4F3A60_obj_pickup
func nox_xxx_pickupGold_4F3A60_obj_pickup(a1, a2, a3 C.int) C.int {
	p1 := intPtr(a1)
	if ldU8(p1, 8)&4 != 0 {
		v3 := ldPtr(intPtr(a2), 692)
		val := C.int(ldU32(v3, 0))
		C.nox_xxx_playerAddGold_4FA590(a1, val)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a2)))
		v4 := nox_strman_loadString_40F1D0(internCStr("GoldPickup"), nil,
			internCStr("C:\\NoxPost\\src\\Server\\Object\\pickdrop\\pickup.c"), 709)
		C.nox_go_netSendLineMessage_275_int(a1, v4, val)
		nox_xxx_aud_501960(307, (*nox_object_t)(p1), 0, 0)
		return 1
	}
	v6 := nox_xxx_pickupDefault_4F31E0((*nox_object_t)(p1), (*nox_object_t)(intPtr(a2)), int(a3))
	if v6 != 0 {
		nox_xxx_aud_501960(307, (*nox_object_t)(p1), 0, 0)
	}
	return C.int(v6)
}

//export nox_xxx_clientPickup_46C140
func nox_xxx_clientPickup_46C140(a1p *C.nox_drawable) {
	if memmap.Uint32(0x5D4594, 1064928) == 0 {
		*memmap.PtrUint32(0x5D4594, 1064928) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Gold")))
		*memmap.PtrUint32(0x5D4594, 1064932) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("QuestGoldPile")))
		*memmap.PtrUint32(0x5D4594, 1064936) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("QuestGoldChest")))
	}
	if a1p != nil {
		p1 := unsafe.Pointer(a1p)
		v2 := ldU32(p1, 108)
		if v2 == memmap.Uint32(0x5D4594, 1064928) ||
			v2 == memmap.Uint32(0x5D4594, 1064932) ||
			v2 == memmap.Uint32(0x5D4594, 1064936) ||
			sub_467B00(C.int(v2), 1) != 0 {
			var v4 [4]byte
			v4[0] = 115
			binary.LittleEndian.PutUint16(v4[1:], uint16(nox_xxx_netGetUnitCodeCli_578B00(C.int(uintptr(p1)))))
			nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(unsafe.Pointer(&v4[0])), 3)
		} else {
			C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
			v3 := nox_strman_loadString_40F1D0(internCStr("pickup.c:CarryingTooMuch"), nil,
				internCStr("C:\\NoxPost\\src\\Client\\Gui\\GameWin\\gamewin.c"), 83)
			nox_xxx_printCentered_445490(v3)
		}
	}
}

//export sub_4BE2C0
func sub_4BE2C0(a1 C.int) C.int {
	stU32(sub_416640(), 74, uint32(a1))
	v1 := nox_strman_loadString_40F1D0(internCStr("AudCullDesc"), nil,
		internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\advserv.c"), 71)
	dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1316716))
	C.nox_go_swprintf_275_int(dst, v1, a1)
	v2 := nox_xxx_wndGetChildByID_46B0C0((*nox_window)(intPtr(C.int(C.dword_5d4594_1316972))), 2120)
	return C.int(nox_window_call_field_94_fnc(v2, 16385, int(uintptr(unsafe.Pointer(dst))), -1, internCStr("advserv.c"), 73))
}

//export sub_48C980
func sub_48C980() C.int {
	img := nox_xxx_gLoadImg_42F970(internCStr("ObserverIcon"))
	*memmap.PtrUint32(0x5D4594, 1193716) = uint32(uintptr(unsafe.Pointer(img)))
	w := nox_window_new_go(nil, 136, C.nox_win_width-50, C.nox_win_height/2-100, 50, 50, nil)
	C.dword_5d4594_1193712 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1193712), C.int(memmap.Uint32(0x5D4594, 1193716)))
	nox_window_set_all_funcs_go(w, nil, unsafe.Pointer(C.sub_48C9F0), nil)
	return 1
}

//export nox_xxx_guiChatIconLoad_445650
func nox_xxx_guiChatIconLoad_445650() C.int {
	img := nox_xxx_gLoadImg_42F970(internCStr("ChatIcon"))
	*memmap.PtrUint32(0x5D4594, 825748) = uint32(uintptr(unsafe.Pointer(img)))
	w := nox_window_new_go(nil, 136, C.nox_win_width-50, C.nox_win_height/2-50, 50, 50, nil)
	C.dword_5d4594_825744 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_825744), C.int(memmap.Uint32(0x5D4594, 825748)))
	nox_window_set_all_funcs_go(w, nil, unsafe.Pointer(C.nox_xxx_guiChatMode_4456E0), nil)
	v0 := nox_strman_loadString_40F1D0(internCStr("chatmode"), nil,
		internCStr("C:\\NoxPost\\src\\client\\Gui\\chaticon.c"), 73)
	nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Add(unsafe.Pointer(w), 36)), v0)
	return 1
}

//export nox_xxx_printCentered_445490
func nox_xxx_printCentered_445490(a1 *C.wchar2_t) {
	if a1 == nil {
		return
	}
	C.dword_5d4594_825736++
	v1 := uint32(C.dword_5d4594_825736)
	if v1 == 3 {
		v1 = 0
		C.dword_5d4594_825736 = 0
	}
	C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, uintptr(823804+644*v1))), a1)
	v2 := uintptr(644 * uint32(C.dword_5d4594_825736))
	*memmap.PtrUint32(0x5D4594, 824440+v2) = uint32(C.gameFrame() + 4*C.gameFPS() + C.gameFPS())
	*memmap.PtrUint8(0x5D4594, 824444+v2) = 0
	v3 := nox_strman_loadString_40F1D0(internCStr("systemmsg"), nil,
		internCStr("C:\\NoxPost\\src\\Client\\Gui\\guimsg.c"), 69)
	C.nox_go_console_printf_275_wstr(C.NOX_CONSOLE_RED, v3, a1)
}
