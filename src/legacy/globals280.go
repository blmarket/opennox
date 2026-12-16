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
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "GameEx.h"
#include "client__draw__magicdrw.h"
#include "client__drawable__drawable.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guiinput.h"
#include "client__gui__guimsg.h"
#include "client__gui__guitrade.h"
#include "client__gui__servopts__spelllst.h"
#include "client__gui__window.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "common__system__team.h"
#include "server__gamemech__explevel.h"
#include "server__magic__plyrspel.h"
#include "server__script__activator.h"
#include "server__script__builtin.h"
#include "server__script__internal.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_1313804;
extern uint32_t nox_color_white_2523948;
extern int dword_5d4594_2386848;
extern unsigned int dword_5d4594_2386852;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1320940;
extern int nox_win_width;
extern int nox_win_height;
extern nox_window* dword_5d4594_1321236;
extern nox_window* dword_5d4594_1321240;
extern nox_window* dword_5d4594_1321244;
extern nox_window* dword_5d4594_1321248;
extern uint32_t dword_5d4594_1321252;
extern uint32_t dword_5d4594_1321232;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1045508;
extern uint32_t dword_5d4594_1045480;
extern uint32_t dword_5d4594_1045484;
extern unsigned int dword_5d4594_2650652;

static int nox_go_window_call_94_280(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static nox_window* nox_go_new_wnd_280(const char* name, void* fn) {
	return nox_new_window_from_file((char*)name, fn);
}
static void nox_go_wnd_set_all_funcs_280(nox_window* w, void* f1, void* f2, void* f3) {
	nox_window_set_all_funcs(w, f1, f2, f3);
}
static void nox_go_wnd_set_proc_280(int w, void* f) {
	nox_xxx_wndSetProc_46B2C0(w, f);
}
static void nox_go_wnd_set_wproc_280(int w, void* f) {
	nox_xxx_wndSetWindowProc_46B300(w, f);
}
static void nox_go_wnd_set_draw_280(int w, void* f) {
	nox_xxx_wndSetDrawFn_46B340(w, f);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd280U8(p, off uintptr) uint8       { return *(*uint8)(unsafe.Pointer(p + off)) }
func wr280U8(p, off uintptr, v uint8)    { *(*uint8)(unsafe.Pointer(p + off)) = v }
func rd280U16(p, off uintptr) uint16     { return *(*uint16)(unsafe.Pointer(p + off)) }
func rd280I16(p, off uintptr) int16      { return *(*int16)(unsafe.Pointer(p + off)) }
func rd280U32(p, off uintptr) uint32     { return *(*uint32)(unsafe.Pointer(p + off)) }
func wr280U32(p, off uintptr, v uint32)  { *(*uint32)(unsafe.Pointer(p + off)) = v }
func rd280F32(p, off uintptr) float32    { return *(*float32)(unsafe.Pointer(p + off)) }
func wr280F32(p, off uintptr, v float32) { *(*float32)(unsafe.Pointer(p + off)) = v }

// ============================================================================
// 1. GameEx.c
// ============================================================================

//export nox_CharToOemW
func nox_CharToOemW(pSrc *C.wchar2_t, pDst *C.char) C.int {
	return nox_go_sprintf_oem_280(pDst, pSrc)
}

//export playerInfoStructParser_0
func playerInfoStructParser_0(a1p unsafe.Pointer) C.char {
	a1 := uintptr(a1p)
	if int32(a1) == -2 {
		return 0
	}
	v1 := C.nox_common_playerInfoGetFirst_416EA0()
	if v1 == nil {
		return 0
	}
	pDst, freeDst := alloc.Malloc(64)
	defer freeDst()
	for {
		v1p := uintptr(unsafe.Pointer(v1))
		nox_CharToOemW((*C.wchar2_t)(unsafe.Pointer(v1p+4704)), (*C.char)(pDst))
		if C.strcmp((*C.char)(pDst), (*C.char)(unsafe.Pointer(a1+2))) == 0 {
			break
		}
		v1 = C.nox_common_playerInfoGetNext_416EE0(v1)
		if v1 == nil {
			return 0
		}
	}
	v1p := uintptr(unsafe.Pointer(v1))
	team := uintptr(unsafe.Pointer(C.nox_xxx_objGetTeamByNetCode_418C80(C.int(rd280U32(v1p, 515*4)))))
	wr280U8(a1, 1, rd280U8(team, 4))
	wr280U8(a1, 0, rd280U8(v1p, 2251))
	return 1
}

//export playerInfoStructParser_1
func playerInfoStructParser_1(a1p unsafe.Pointer, a3 *C.int) C.char {
	a1 := uintptr(a1p)
	if int32(a1) == -2 {
		return 0
	}
	v3 := C.nox_common_playerInfoGetFirst_416EA0()
	if v3 == nil {
		return 0
	}
	pDst, freeDst := alloc.Malloc(64)
	defer freeDst()
	for {
		v3p := uintptr(unsafe.Pointer(v3))
		nox_CharToOemW((*C.wchar2_t)(unsafe.Pointer(v3p+4704)), (*C.char)(pDst))
		if C.strcmp((*C.char)(pDst), (*C.char)(unsafe.Pointer(a1+2))) == 0 {
			break
		}
		v3 = C.nox_common_playerInfoGetNext_416EE0(v3)
		if v3 == nil {
			return 0
		}
	}
	v3p := uintptr(unsafe.Pointer(v3))
	v6 := uintptr(unsafe.Pointer(C.nox_xxx_objGetTeamByNetCode_418C80(C.int(rd280U32(v3p, 2060)))))
	*a3 = C.int(v6)
	wr280U8(a1, 1, rd280U8(v6, 4))
	wr280U8(a1, 0, rd280U8(v3p, 2251))
	return 1
}

//export mix_MouseKeyboardWeaponRoll
func mix_MouseKeyboardWeaponRoll(playerObjP *C.nox_object_t, a2 C.char) C.char {
	playerObj := uintptr(unsafe.Pointer(playerObjP))
	v16 := C.char(0)
	v2 := uintptr(rd280U32(playerObj, 748))
	if (rd280U8(uintptr(rd280U32(v2, 276)), 3680)&3) == 0 && rd280U8(v2, 88) != 1 {
		cur := uintptr(rd280U32(v2, 104))
		v4 := uintptr(496)
		if a2 == 0 {
			v4 = 500
		}
		if cur != 0 {
			next := cur
			for {
				next = uintptr(rd280U32(next, v4))
				if next == 0 {
					break
				}
				weapFlags := C.nox_xxx_weaponInventoryEquipFlags_415820((*C.nox_object_t)(unsafe.Pointer(next)))
				if weapFlags != 0 && weapFlags != 2 {
					pCls := rd280U8(uintptr(rd280U32(uintptr(rd280U32(playerObj, 748)), 276)), 2251)
					if C.nox_xxx_playerClassCanUseItem_57B3D0((*C.nox_object_t)(unsafe.Pointer(next)), C.int8_t(pCls)) != 0 {
						if bool(C.nox_xxx_playerCheckStrength_4F3180(playerObjP, (*C.nox_object_t)(unsafe.Pointer(next)))) {
							if C.nox_xxx_playerTryDequip_4F2FB0(playerObjP, (*C.nox_object_t)(unsafe.Pointer(cur))) != 0 &&
								C.nox_xxx_playerTryEquip_4F2F70(playerObjP, (*C.nox_object_t)(unsafe.Pointer(next))) != 0 {
								v16 = 1
							}
							return v16
						}
					}
				}
			}
		} else {
			for i := uintptr(rd280U32(playerObj, 504)); i != 0; i = uintptr(rd280U32(i, 496)) {
				v6 := C.nox_xxx_weaponInventoryEquipFlags_415820((*C.nox_object_t)(unsafe.Pointer(i)))
				if v6 != 0 && v6 != 2 {
					pCls := rd280U8(uintptr(rd280U32(uintptr(rd280U32(playerObj, 0x2EC)), 0x114)), 0x8CB)
					if C.nox_xxx_playerClassCanUseItem_57B3D0((*C.nox_object_t)(unsafe.Pointer(i)), C.int8_t(pCls)) != 0 {
						if bool(C.nox_xxx_playerCheckStrength_4F3180(playerObjP, (*C.nox_object_t)(unsafe.Pointer(i)))) {
							if C.nox_xxx_playerTryEquip_4F2F70(playerObjP, (*C.nox_object_t)(unsafe.Pointer(i))) != 0 {
								v16 = 1
							}
							return v16
						}
					}
				}
			}
		}
	}
	return v16
}

//export playerDropATrap
func playerDropATrap(playerObj C.int) C.char {
	if playerObj == 0 {
		return 0
	}
	p := uintptr(uint32(playerObj))
	v2 := uintptr(rd280U32(uintptr(rd280U32(p, 0x2EC)), 0x114))
	pos, freePos := alloc.New(C.float2{})
	defer freePos()
	pos.field_0 = C.float(rd280F32(v2, 0xE30))
	pos.field_4 = C.float(rd280F32(v2, 0xE34))
	if (rd280U8(v2, 0xE60)&3) == 0 && rd280U8(uintptr(rd280U32(p, 0x2EC)), 0x58) != 1 {
		for i := uintptr(rd280U32(p, 0x1F8)); i != 0; i = uintptr(rd280U32(i, 0x1F0)) {
			if rd280U8(i, 0xA) == 17 {
				C.nox_xxx_drop_4ED810(C.int(p), C.int(i), (*C.float)(unsafe.Pointer(pos)))
				return 1
			}
		}
	}
	return 0
}

// ============================================================================
// 2. client__draw__magicdrw.c
// ============================================================================

//export nox_thing_magic_draw
func nox_thing_magic_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	if C.dword_5d4594_1313804 == 0 {
		*memmap.PtrUint32(0x5D4594, 1313808) = uint32(C.nox_color_rgb_4344A0(0, 200, 255))
		*memmap.PtrUint32(0x5D4594, 1313812) = uint32(C.nox_color_rgb_4344A0(255, 255, 50))
		C.dword_5d4594_1313804 = 1
	}
	v2 := int32(rd280U32(a1p, 0))
	v3 := int32(rd280U32(a1p, 4))
	v4 := v2 + int32(rd280U32(a2, 12)) - int32(rd280U32(a1p, 16))
	v5 := int32(rd280U32(a2, 16)) - int32(rd280I16(a2, 106)) - int32(rd280I16(a2, 104)) - int32(rd280U32(a1p, 20))
	v6 := v3 + v5
	if v4-10 >= v2 && v6-10 >= v3 && v4+10 < int32(rd280U32(a1p, 8)) && v6+10 < int32(rd280U32(a1p, 12)) {
		v10, freeV10 := alloc.New(C.int2{field_0: C.int(v4), field_4: C.int(v6)})
		v7 := int32(nox_common_randomIntMinMax_415FF0(1, 4, nil, 48))
		C.sub_4B6720(v10, C.int(*memmap.PtrUint32(0x5D4594, 1313808)), C.int(2*v7+1), C.char((v7>>1)+3))
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v4-(v7>>1)), C.int(v6-(v7>>1)), C.int(v7), C.int(v7))
		freeV10()
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(a2+136)), 200, 200, 255)
		v9 := nox_common_randomFloatXxx_416090(0.0, 100.0)
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(a2+136), C.float(v9))
	}
	return 1
}

//export nox_thing_magic_missle_draw
func nox_thing_magic_missle_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	if C.dword_5d4594_1313804 == 0 {
		*memmap.PtrUint32(0x5D4594, 1313808) = uint32(C.nox_color_rgb_4344A0(0, 200, 255))
		*memmap.PtrUint32(0x5D4594, 1313812) = uint32(C.nox_color_rgb_4344A0(255, 255, 50))
		C.dword_5d4594_1313804 = 1
	}
	v2 := int32(rd280U32(a1p, 0))
	v3 := int32(rd280U32(a1p, 4))
	v4 := v2 + int32(rd280U32(a2, 12)) - int32(rd280U32(a1p, 16))
	v5 := int32(rd280U32(a2, 16)) - int32(rd280I16(a2, 106)) - int32(rd280I16(a2, 104)) - int32(rd280U32(a1p, 20))
	v6 := v3 + v5
	if v4-10 >= v2 && v6-10 >= v3 && v4+10 < int32(rd280U32(a1p, 8)) && v6+10 < int32(rd280U32(a1p, 12)) {
		v10, freeV10 := alloc.New(C.int2{field_0: C.int(v4), field_4: C.int(v6)})
		v7 := int32(nox_common_randomIntMinMax_415FF0(1, 4, nil, 91))
		C.sub_4B6720(v10, C.int(*memmap.PtrUint32(0x5D4594, 1313812)), C.int(2*v7+1), C.char((v7>>1)+3))
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v4-(v7>>1)), C.int(v6-(v7>>1)), C.int(v7), C.int(v7))
		freeV10()
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(a2+136)), 255, 180, 50)
		v9 := nox_common_randomFloatXxx_416090(0.0, 100.0)
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(a2+136), C.float(v9))
	}
	return 1
}

//export nox_thing_magic_missle_tail_link_draw
func nox_thing_magic_missle_tail_link_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	v3 := int32(rd280U32(a2, 12)) + int32(rd280U32(a1p, 0)) - int32(rd280U32(a1p, 16))
	v4 := int32(rd280U32(a2, 16)) + int32(rd280U32(a1p, 4)) - int32(rd280I16(a2, 106)) - int32(rd280I16(a2, 104)) - int32(rd280U32(a1p, 20))
	v12 := int32(rd280U32(a1p, 4)) - int32(rd280I16(a2, 106)) - int32(rd280I16(a2, 104)) - int32(rd280U32(a1p, 20)) + int32(rd280U32(a2, 436))
	v5 := int32(rd280U32(a2, 356)) - int32(C.gameFrame())
	v11 := int32(rd280U32(a1p, 0)) - int32(rd280U32(a1p, 16)) + int32(rd280U32(a2, 432))
	if v5 > 0 {
		v13 := int32(uint32(C.gameFPS()) / 3)
		v6 := (v5 << 6) / v13
		if v6 >= 64 {
			v6 = 63
		}
		v7 := *memmap.PtrUint32(0x5D4594, 1312756+4*uintptr(v6))
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(a2+136)), 255, 128, 50)
		v10 := float32(float64(v5) * 20.0 / float64(v13))
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(a2+136), C.float(v10))
		C.nox_client_drawSetColor_434460(C.int(v7))
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(0x80)
		C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v4))
		C.nox_client_drawAddPoint_49F500(C.int(v11), C.int(v12))
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawEnableAlpha_434560(0)
	}
	return 1
}

//export nox_thing_magic_tail_link_draw
func nox_thing_magic_tail_link_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	v3 := int32(rd280U32(a2, 12)) + int32(rd280U32(a1p, 0)) - int32(rd280U32(a1p, 16))
	v4 := int32(rd280U32(a2, 16)) + int32(rd280U32(a1p, 4)) - int32(rd280I16(a2, 106)) - int32(rd280I16(a2, 104)) - int32(rd280U32(a1p, 20))
	v13 := int32(rd280U32(a1p, 0)) - int32(rd280U32(a1p, 16)) + int32(rd280U32(a2, 432))
	v5 := int32(rd280U32(a2, 356)) - int32(C.gameFrame())
	v14 := int32(rd280U32(a1p, 4)) - int32(rd280I16(a2, 106)) - int32(rd280I16(a2, 104)) - int32(rd280U32(a1p, 20)) + int32(rd280U32(a2, 436))
	if v5 > 0 {
		fps := uint32(C.gameFPS())
		v7 := int32(uint32(v5<<6) / fps)
		if v7 >= 64 {
			v7 = 63
		}
		v9 := *memmap.PtrUint32(0x5D4594, 1312500+4*uintptr(v7))
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(a2+136)), 128, 128, 255)
		v12 := float32(float64(v5) * 20.0 / float64(int32(fps)))
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(a2+136), C.float(v12))
		C.nox_client_drawSetColor_434460(C.int(v9))
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(0x80)
		C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v4))
		C.nox_client_drawAddPoint_49F500(C.int(v13), C.int(v14))
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawEnableAlpha_434560(0)
	}
	return 1
}

// ============================================================================
// 3. server__script__builtin.c
// ============================================================================

//export nox_xxx_playerCanCarryItem_513B00
func nox_xxx_playerCanCarryItem_513B00(a1p, a2p *C.nox_object_t) {
	a1 := uintptr(unsafe.Pointer(a1p))
	a2 := uintptr(unsafe.Pointer(a2p))
	if *memmap.PtrUint32(0x5D4594, 2386856) == 0 {
		k, freeK := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 2386856) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(k))))
		freeK()
	}
	if int32(C.sub_467B00(C.int(rd280U16(a2, 4)), 1))-int32(C.dword_5d4594_2386848) <= 0 {
		var v2 uintptr
		v3 := int32(999999)
		v4 := uintptr(uint32(C.nox_xxx_inventoryGetFirst_4E7980(C.int(a1))))
		if v4 != 0 {
			for v4 != 0 {
				if (rd280U8(v4, 8) & 0x10) == 0 {
					v5 := rd280U32(v4, 16)
					if (v5&0x100) == 0 && uint32(rd280U16(v4, 4)) != *memmap.PtrUint32(0x5D4594, 2386856) &&
						C.nox_xxx_ItemIsDroppable_53EBF0(C.int(v4)) == 0 {
						v6 := int32(C.nox_xxx_shopGetItemCost_50E3D0(1, nil, C.float(math.Float32frombits(uint32(v4)))))
						if v6 < v3 {
							v3 = v6
							v2 = v4
						}
					}
				}
				v4 = uintptr(uint32(C.nox_xxx_inventoryGetNext_4E7990(C.int(v4))))
			}
			if v2 != 0 {
				v7, freeV7 := alloc.New(C.float2{})
				sub_4ED970(50.0, (*C.float2)(unsafe.Pointer(a1+56)), v7)
				C.nox_xxx_drop_4ED790(a1p, (*C.nox_object_t)(unsafe.Pointer(v2)), v7)
				freeV7()
				if C.dword_5d4594_2386852 == 0 {
					k, freeK := alloc.CString("pickup.c:CarryingTooMuch")
					C.nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(k)), 0)
					freeK()
					C.dword_5d4594_2386852 = 1
				}
			}
		}
	}
}

//export nox_server_gotoHome
func nox_server_gotoHome(obj *C.nox_object_t) {
	v2 := uintptr(unsafe.Pointer(obj))
	if (rd280U8(v2, 8) & 2) == 0 {
		return
	}
	if (rd280U32(v2, 16) & 0x8000) != 0 {
		return
	}
	v4 := uintptr(rd280U32(v2, 748))
	C.nox_xxx_monsterClearActionStack_50A3A0(obj)
	v5 := uintptr(C.nox_xxx_monsterPushAction_50A260_impl(obj, 32, nil, 100))
	if v5 != 0 {
		wr280U32(v5, 4, 37)
	}
	v6 := uintptr(C.nox_xxx_monsterPushAction_50A260_impl(obj, 25, nil, 104))
	if v6 != 0 {
		dirIdx := uintptr(rd280U32(v4, 94*4))
		wr280F32(v6, 4, *memmap.PtrFloat32(0x587000, 194136+8*dirIdx)*10.0+rd280F32(v2, 56))
		wr280F32(v6, 8, *memmap.PtrFloat32(0x587000, 194140+8*dirIdx)*10.0+rd280F32(v2, 60))
	}
	v7 := uintptr(C.nox_xxx_monsterPushAction_50A260_impl(obj, 37, nil, 109))
	if v7 != 0 {
		wr280U32(v7, 4, rd280U32(v4, 95*4))
		wr280U32(v7, 8, rd280U32(v4, 96*4))
		wr280U32(v7, 12, 0)
	}
}

//export nox_script_JournalDelete_515550
func nox_script_JournalDelete_515550() C.int {
	v0 := C.nox_script_pop()
	v1 := C.nox_script_pop()
	if v1 != 0 {
		v2 := C.nox_server_scriptValToObjectPtr_511B60(v1)
		if v2 != nil {
			C.nox_xxx_comJournalEntryRemove_427630(C.int(uintptr(unsafe.Pointer(v2))), C.nox_script_getString_512E40(v0))
			return 0
		}
	} else {
		C.nox_xxx_comRemoveEntryAll_427680(C.nox_script_getString_512E40(v0))
	}
	return 0
}

//export nox_script_GiveExp_516190
func nox_script_GiveExp_516190() C.int {
	v0 := C.nox_script_pop()
	v1 := C.nox_script_pop()
	v2 := C.nox_server_scriptValToObjectPtr_511B60(v1)
	if v2 != nil {
		C.nox_xxx_plyrGiveExp_4EF3A0_exp_level(C.int(uintptr(unsafe.Pointer(v2))), C.float(math.Float32frombits(uint32(v0))))
	}
	return 0
}

//export nox_script_OblivionGive_516890
func nox_script_OblivionGive_516890() C.int {
	pi := uintptr(unsafe.Pointer(C.nox_common_playerInfoFromNum_417090(31)))
	v0 := uintptr(rd280U32(pi, 514*4))
	v1 := uint32(0)
	v2 := int32(C.nox_script_pop())
	for v3 := uintptr(rd280U32(v0, 126*4)); v3 != 0; v3 = uintptr(rd280U32(v3, 124*4)) {
		if (rd280U32(v3, 2*4)&0x1000000) != 0 && (rd280U32(v3, 3*4)&0x7800000) != 0 {
			v1 = (rd280U32(v3, 4*4) >> 8) & 1
			C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(unsafe.Pointer(v3)))
			break
		}
	}
	namePtr := *(*(*C.char))(memmap.PtrOff(0x587000, 247336+4*uintptr(v2)))
	v4 := C.nox_xxx_playerRespawnItem_4EF750((*C.nox_object_t)(unsafe.Pointer(v0)), namePtr, nil, 1, 1)
	if v1 != 0 {
		C.nox_xxx_playerTryEquip_4F2F70((*C.nox_object_t)(unsafe.Pointer(v0)), v4)
	}
	return 0
}

// ============================================================================
// 4. client__gui__guitrade.c
// ============================================================================

//export sub_4C09D0
func sub_4C09D0() C.int {
	fn, freeFn := alloc.CString("Trade.wnd")
	v0 := C.nox_go_new_wnd_280((*C.char)(unsafe.Pointer(fn)), C.sub_4C0C90)
	freeFn()
	C.dword_5d4594_1320940 = C.uint32_t(uintptr(unsafe.Pointer(v0)))
	if v0 == nil {
		return 0
	}
	C.nox_go_wnd_set_all_funcs_280(v0, C.sub_4C0630, C.sub_4C0D00, nil)

	setTip := func(w *C.nox_window, key string, line int) {
		k, freeK := alloc.CString(key)
		s := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, line)
		freeK()
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(uintptr(unsafe.Pointer(w))+36)), s)
	}
	setTip(v0, "TradeMain", 692)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3702), "TradePlayerName", 695)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3703), "TradeVendorName", 698)
	C.nox_gui_winSetFunc96_46B070(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3704), C.sub_4C1120)
	C.nox_gui_winSetFunc96_46B070(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3705), C.sub_4C1120)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3708), "TradePlayerAccept", 709)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3709), "TradeVendorAccept", 712)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3710), "TradeCancel", 715)
	C.nox_window_set_hidden(v0, 1)
	C.nox_xxx_wnd_46ABB0(v0, 0)

	for base := uintptr(1319288); base < 1319568; base += 140 {
		for k := uintptr(0); k < 2; k++ {
			off := base + k*280
			*memmap.PtrUint32(0x5D4594, off-4) = 0
			*memmap.PtrUint32(0x5D4594, off) = 0
		}
	}
	for base := uintptr(1320312); base < 1320592; base += 140 {
		for k := uintptr(0); k < 2; k++ {
			off := base + k*280
			*memmap.PtrUint32(0x5D4594, off-4) = 0
			*memmap.PtrUint32(0x5D4594, off) = 0
		}
	}
	k, freeK := alloc.CString("TotalValueLabel")
	v21 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 749)
	freeK()
	C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319972)), v21)
	*memmap.PtrUint32(0x5D4594, 1320188) = 0
	*memmap.PtrUint32(0x5D4594, 1320192) = 0
	*memmap.PtrUint32(0x5D4594, 1320196) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1320200) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1320220) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1320224) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1320204) = 0
	*memmap.PtrUint32(0x5D4594, 1320208) = 0
	loadImg := func(name string) uint32 {
		s, freeS := alloc.CString(name)
		defer freeS()
		return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
	}
	*memmap.PtrUint32(0x5D4594, 1320164) = loadImg("TradeBase")
	*memmap.PtrUint32(0x5D4594, 1320168) = loadImg("TradeLeftAcceptPushed")
	*memmap.PtrUint32(0x5D4594, 1320172) = loadImg("TradeLeftAcceptLit")
	*memmap.PtrUint32(0x5D4594, 1320176) = loadImg("TradeRightAcceptLit")
	*memmap.PtrUint32(0x5D4594, 1320180) = loadImg("TradeCancelLit")
	*memmap.PtrUint32(0x5D4594, 1320184) = loadImg("TradeGold")
	return 1
}

//export sub_4C15D0
func sub_4C15D0(a1 C.int) C.int {
	if C.dword_5d4594_1320964 == 0 {
		return 0
	}
	itemID := C.int(rd280U16(uintptr(uint32(a1)), 2))
	var v6 uintptr
	found := false
	for v2 := uintptr(0); v2 < 2 && !found; v2++ {
		for v4 := uintptr(0); v4 < 2; v4++ {
			off := uintptr(1319284) + 140*(v2+2*v4)
			p := uintptr(memmap.PtrOff(0x5D4594, off))
			if C.sub_4C1760(C.int(p), itemID) != 0 {
				v6 = p
				found = true
				break
			}
		}
	}
	if !found {
		for v7 := uintptr(0); v7 < 2 && !found; v7++ {
			for v9 := uintptr(0); v9 < 2; v9++ {
				off := uintptr(1320308) + 140*(v7+2*v9)
				p := uintptr(memmap.PtrOff(0x5D4594, off))
				if C.sub_4C1760(C.int(p), itemID) != 0 {
					v6 = p
					found = true
					break
				}
			}
		}
		if !found {
			k, freeK := alloc.CString("TradeGUIItemNotFound")
			v11 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1141)
			freeK()
			nox_xxx_printCentered_445490(v11)
		}
	}
	cnt := rd280U32(v6, 4)
	wr280U32(v6, 34*4, rd280U32(v6, 34*4)-rd280U32(v6, 34*4)/cnt)
	C.sub_4C1710(C.int(v6), itemID)
	res := int32(rd280U32(v6, 4)) - 1
	wr280U32(v6, 4, uint32(res))
	if res == 0 {
		res = int32(C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(unsafe.Pointer(uintptr(rd280U32(v6, 0))))))
		wr280U32(v6, 0, 0)
	}
	return C.int(res)
}

// ============================================================================
// 5. client__gui__guiinput.c
// ============================================================================

//export sub_4C3620
func sub_4C3620() *C.char {
	w40 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)))
	w44 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321244)))
	w48 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321248)))
	v0 := uintptr(rd280U32(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)), 32))
	C.sub_42CD90()
	v12, freeV12 := alloc.Malloc(256)
	defer freeV12()
	for i := int32(0); i < int32(rd280I16(v0, 44)); i++ {
		v2 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w40, 16406, C.int(i), 0)))))
		v3 := C.nox_xxx_bindevent_bindNameByTitle_42EA40(v2)
		v4 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w44, 16406, C.int(i), 0)))))
		v5 := C.nox_xxx_keybind_nameByTitle_42E960(v4)
		v6 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w48, 16406, C.int(i), 0)))))
		v7 := C.nox_xxx_keybind_nameByTitle_42E960(v6)
		if v7 != nil {
			nox_go_sprintf_bind_280((*C.char)(v12), v7, v3)
			C.nox_client_parseConfigHotkeysLine_42CF50((*C.char)(v12))
		}
		if v5 != nil {
			nox_go_sprintf_bind_280((*C.char)(v12), v5, v3)
			C.nox_client_parseConfigHotkeysLine_42CF50((*C.char)(v12))
		}
	}
	k1, free1 := alloc.CString("bindevent:ToggleQuitMenu")
	v8 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 191)
	free1()
	v9 := C.nox_xxx_bindevent_bindNameByTitle_42EA40(v8)
	k2, free2 := alloc.CString("keybind:Esc")
	v10 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 192)
	free2()
	res := C.nox_xxx_keybind_nameByTitle_42E960(v10)
	if res != nil {
		nox_go_sprintf_bind_280((*C.char)(v12), res, v9)
		return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_client_parseConfigHotkeysLine_42CF50((*C.char)(v12))))))
	}
	return res
}

//export sub_4C3760
func sub_4C3760() C.int {
	fn, freeFn := alloc.CString("InputCfg.wnd")
	w := C.nox_go_new_wnd_280((*C.char)(unsafe.Pointer(fn)), C.sub_4C3A90)
	freeFn()
	C.dword_5d4594_1321228 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	if w == nil {
		return 0
	}
	C.dword_5d4594_1321236 = C.nox_xxx_wndGetChildByID_46B0C0(w, 910)
	C.dword_5d4594_1321240 = C.nox_xxx_wndGetChildByID_46B0C0(w, 911)
	C.dword_5d4594_1321244 = C.nox_xxx_wndGetChildByID_46B0C0(w, 912)
	C.dword_5d4594_1321248 = C.nox_xxx_wndGetChildByID_46B0C0(w, 913)
	if C.dword_5d4594_1321236 == nil {
		return 0
	}
	w36 := uintptr(unsafe.Pointer(C.dword_5d4594_1321236))
	v1 := uintptr(rd280U32(w36, 32))
	wr280U32(uintptr(rd280U32(v1, 7*4)), 0, 921)
	wr280U32(uintptr(rd280U32(v1, 8*4)), 0, 922)
	wr280U32(uintptr(rd280U32(v1, 9*4)), 0, 920)
	C.nox_go_wnd_set_proc_280(C.int(w36), C.sub_4C3CD0)
	C.sub_46B120(C.dword_5d4594_1321240, C.dword_5d4594_1321236)
	C.sub_46B120(C.dword_5d4594_1321244, C.dword_5d4594_1321236)
	C.sub_46B120(C.dword_5d4594_1321248, C.dword_5d4594_1321236)
	w40 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)))
	w44 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321244)))
	w48 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321248)))
	C.nox_go_wnd_set_wproc_280(w44, C.sub_4C3A60)
	C.nox_go_wnd_set_wproc_280(w48, C.sub_4C3A60)
	v2 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 921))))
	C.nox_go_window_call_94_280(w40, 16408, v2, 0)
	C.nox_go_window_call_94_280(w44, 16408, v2, 0)
	C.nox_go_window_call_94_280(w48, 16408, v2, 0)
	v3 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 922))))
	C.nox_go_window_call_94_280(w40, 16409, v3, 0)
	C.nox_go_window_call_94_280(w44, 16409, v3, 0)
	C.nox_go_window_call_94_280(w48, 16409, v3, 0)
	v5 := int32(C.sub_47DBC0()) + 971
	for v4 := int32(971); v4 < v5; v4++ {
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(w, C.int(v4))
		C.nox_xxx_wnd_46ABB0(v6, 1)
	}
	v7 := C.nox_client_mousePriKey_430AF0()
	v8 := C.nox_xxx_wndGetChildByID_46B0C0(w, v7+971)
	C.nox_go_window_call_94_280(C.int(uintptr(unsafe.Pointer(v8))), 16392, 1, 0)
	wp := uintptr(unsafe.Pointer(w))
	C.nox_window_setPos_46A9B0(w, C.int((int32(C.nox_win_width)-int32(rd280U32(wp, 8)))/2), 0)
	w32 := C.nox_xxx_wndGetChildByID_46B0C0(w, 980)
	w32p := uintptr(unsafe.Pointer(w32))
	C.dword_5d4594_1321232 = C.uint32_t(w32p)
	C.sub_46B120(w32, nil)
	C.nox_go_wnd_set_proc_280(C.int(w32p), C.sub_4C3A90)
	C.nox_go_wnd_set_wproc_280(C.int(w32p), C.sub_4C3EB0)
	C.nox_window_set_hidden(w32, 1)
	C.nox_window_setPos_46A9B0(w32, C.int((int32(C.nox_win_width)-int32(rd280U32(w32p, 8)))/2), C.int(rd280U32(w32p, 20)))
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(w32, 981)
	C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1321256))))
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(w, 932)
	C.nox_xxx_wnd_46ABB0(v10, 1)
	C.nox_window_set_hidden(w, 1)
	return 1
}

//export sub_4C3CD0
func sub_4C3CD0(a1 C.int, a2 C.uint, a3, a4 C.int) C.int {
	w40 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)))
	w44 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321244)))
	w48 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321248)))
	if uint32(a2) > 0x4007 {
		if uint32(a2) == 16393 {
			v7 := C.int(rd280U32(uintptr(uint32(a1)), 32))
			C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), 0x4009, C.uint32_t(a3), a4)
			v8 := C.sub_4A4800(v7)
			C.nox_go_window_call_94_280(w40, 16412, v8, 0)
			C.nox_go_window_call_94_280(w44, 16412, v8, 0)
			C.nox_go_window_call_94_280(w48, 16412, v8, 0)
		} else if uint32(a2) == 16400 {
			v5 := uintptr(rd280U32(uintptr(uint32(a3)), 32))
			sel := int32(rd280U32(v5, 48))
			if sel >= 0 {
				C.dword_5d4594_1321252 = C.uint32_t(a3)
				v9 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w40, 16406, C.int(sel), 0)))))
				k, freeK := alloc.CString("InputCfg.wnd:PressKey")
				v6 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 436)
				freeK()
				nox_go_swprintf_presskey_280((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1321256)), v6, v9)
				w32 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1321232)))
				C.nox_xxx_wndShowModalMB_46A8C0(w32)
				C.nox_xxx_windowFocus_46B500(w32)
				C.sub_46C690(w32)
				return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), 0x4010, C.uint32_t(a3), a4)
			}
		}
	} else {
		if uint32(a2) != 16391 {
			if uint32(a2) == 23 {
				return 1
			}
			if uint32(a2) != 0x4000 {
				return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2, C.uint32_t(a3), a4)
			}
		}
		w28 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1321228)))
		c921 := uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w28, 921)))
		c922 := uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w28, 922)))
		if uintptr(uint32(a3)) == c921 || uintptr(uint32(a3)) == c922 {
			C.nox_go_window_call_94_280(w40, C.int(a2), a3, 0)
			C.nox_go_window_call_94_280(w44, C.int(a2), a3, 0)
			C.nox_go_window_call_94_280(w48, C.int(a2), a3, 0)
			return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2, C.uint32_t(a3), a4)
		}
	}
	return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2, C.uint32_t(a3), a4)
}

// ============================================================================
// 6. client__gui__servopts__spelllst.c
// ============================================================================

//export nox_xxx_guiSpelllistLoad_453850
func nox_xxx_guiSpelllistLoad_453850(a1 C.int) C.int {
	fn, freeFn := alloc.CString("spelllst.wnd")
	w := C.nox_go_new_wnd_280((*C.char)(unsafe.Pointer(fn)), C.sub_453C00)
	freeFn()
	C.dword_5d4594_1045484 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	C.nox_go_wnd_set_draw_280(C.int(C.dword_5d4594_1045484), C.sub_453B80)
	C.sub_46B120(w, (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))))
	C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1045484), a1)
	C.dword_5d4594_1045480 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1110))))
	C.dword_5d4594_1045508 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1112))))
	C.sub_453B00()
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16399, 0, 0)
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16399, 0, 0)
	wbuf, freeWbuf := alloc.Malloc(128)
	defer freeWbuf()
	for i := C.int(1); i < 137; i++ {
		if !bool(C.nox_xxx_spellIsValid_424B50(i)) {
			continue
		}
		flags := uint32(C.nox_xxx_spellFlags_424A70(i))
		if (flags & 0x15000) != 0 {
			continue
		}
		if (flags&0x1000000) != 0 || ((flags&0x2000000) != 0 && (flags&0x4000000) != 0) {
			k, freeK := alloc.CString("Common")
			v7 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 307)
			freeK()
			C.nox_wcscpy((*C.wchar2_t)(wbuf), v7)
		} else {
			if (flags & 0x6000000) == 0 {
				continue
			}
			*(*uint16)(wbuf) = 0
			if (flags & 0x2000000) != 0 {
				k, freeK := alloc.CString("SpellWizard")
				v5 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 314)
				freeK()
				C.nox_wcscat((*C.wchar2_t)(wbuf), v5)
			}
			if (flags & 0x4000000) != 0 {
				k, freeK := alloc.CString("SpellConjurer")
				v6 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 318)
				freeK()
				C.nox_wcscat((*C.wchar2_t)(wbuf), v6)
			}
		}
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16397, C.int(uintptr(wbuf)), -1)
		title := C.nox_xxx_spellTitle_424930(i)
		C.nox_wcsncpy((*C.wchar2_t)(wbuf), title, 63)
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16397, C.int(uintptr(wbuf)), -1)
	}
	v9 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1113))))
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16408, v9, 0)
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16408, v9, 0)
	v10 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1114))))
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16409, v10, 0)
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16409, v10, 0)
	C.sub_454040((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1045488)))
	C.sub_454120()
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) || bool(C.nox_common_gameFlags_check_40A5C0(49152)) {
		C.sub_46AD20((*C.uint)(unsafe.Pointer(w)), 1115, 1133, 0)
	}
	return C.int(C.dword_5d4594_1045484)
}

//export sub_453C00
func sub_453C00(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	wRoot := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045484)))
	if a2 == 0x4000 {
		if unsafe.Pointer(a3) == unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 1113)) ||
			unsafe.Pointer(a3) == unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 1114)) {
			C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 0x4000, C.int(uintptr(unsafe.Pointer(a3))), 0)
			C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 0x4000, C.int(uintptr(unsafe.Pointer(a3))), 0)
			C.sub_454120()
		}
		return 0
	}
	if a2 != 16391 {
		return 0
	}
	v3p := uintptr(unsafe.Pointer(a3))
	v4 := int32(C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))))
	switch v4 {
	case 1113, 1114:
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 0x4000, C.int(v3p), 0)
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 0x4000, C.int(v3p), 0)
		C.sub_454120()
		return 0
	case 1115, 1116:
		v5 := uintptr(rd280U32(uintptr(C.dword_5d4594_1045480), 32))
		v20 := uintptr(unsafe.Pointer(C.sub_4165B0()))
		n := int32(rd280I16(v5, 0))
		if n > 0 {
			for v6 := int32(0); v6 < n; v6++ {
				it := uintptr(rd280U32(v5, 6*4)) + uintptr(v6)*524
				if int32(it) != -4 {
					v8 := int32(C.nox_xxx_spellByTitle_424960((*C.wchar2_t)(unsafe.Pointer(it + 4))))
					if v8 != 0 {
						if v4 == 1115 {
							if (!bool(C.nox_common_gameFlags_check_40A5C0(64)) && (rd280U8(v20, 52)&0x40) == 0) || v8 != 132 {
								C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v8), 1)
							}
						} else {
							C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v8), 0)
						}
					}
				}
			}
		}
		if C.dword_5d4594_2650652 != 0 {
			v19, freeV19 := alloc.Malloc(15 * 4)
			C.sub_57A1E0((*C.int)(v19), nil, nil, 4, 6128)
			for i := uintptr(0); i < 5; i++ {
				*memmap.PtrUint32(0x5D4594, 1045488+i*4) &= rd280U32(uintptr(v19), (i+6)*4)
			}
			freeV19()
		}
		C.sub_454120()
		C.sub_459D50(1)
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return 0
	case 1120, 1121, 1122, 1123, 1124, 1125, 1126, 1127, 1128, 1129, 1130, 1131, 1132, 1133:
		v11 := uintptr(rd280U32(uintptr(C.dword_5d4594_1045480), 32))
		idx := int32(C.sub_4A4800(C.int(v11))) + v4 - 1120
		v12 := uintptr(rd280U32(v11, 24)) + uintptr(524*idx) + 4
		if v12 == 0 {
			C.sub_459D50(1)
			C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		}
		v13 := int32(C.nox_xxx_spellByTitle_424960((*C.wchar2_t)(unsafe.Pointer(v12))))
		if v13 == 0 {
			C.sub_459D50(1)
			C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		}
		allowed := true
		if C.dword_5d4594_2650652 != 0 {
			v19, freeV19 := alloc.Malloc(15 * 4)
			C.sub_57A1E0((*C.int)(v19), nil, nil, 4, 6128)
			allowed = C.sub_454000(C.int(uintptr(v19)+6*4), C.int(v13)) != 0
			freeV19()
		}
		if allowed {
			v15 := uintptr(unsafe.Pointer(C.sub_4165B0()))
			if (bool(C.nox_common_gameFlags_check_40A5C0(64)) || (rd280U8(v15, 52)&0x40) != 0) && v13 == 132 {
				wr280U32(v3p, 9*4, rd280U32(v3p, 9*4)^4)
				k1, free1 := alloc.CString("plyrspel.c:Illegal")
				v18 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 226)
				free1()
				k2, free2 := alloc.CString("Notice")
				v16 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 225)
				free2()
				C.nox_xxx_dialogMsgBoxCreate_449A10(wRoot, v16, v18, 33, nil, nil)
				C.sub_44A360(1)
			} else {
				if (rd280U32(v3p, 9*4) & 4) != 0 {
					C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v13), 0)
				} else {
					C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v13), 1)
				}
				C.sub_459D50(1)
				C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
				return 0
			}
		} else {
			wr280U32(v3p, 9*4, rd280U32(v3p, 9*4)^4)
			k1, free1 := alloc.CString("NotInternet")
			v17 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 211)
			free1()
			k2, free2 := alloc.CString("Notice")
			v14 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 210)
			free2()
			C.nox_xxx_dialogMsgBoxCreate_449A10(wRoot, v14, v17, 33, nil, nil)
			C.sub_44A360(1)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return 0
	default:
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return 0
	}
}

func nox_go_sprintf_oem_280(dst *C.char, src *C.wchar2_t) C.int {
	return C.int(noxSprintfG(unsafe.Pointer(dst), "%S", src))
}

func nox_go_sprintf_bind_280(dst *C.char, a *C.char, b *C.char) {
	noxSprintfG(unsafe.Pointer(dst), "%s = %s", a, b)
}

func nox_go_swprintf_presskey_280(dst *C.wchar2_t, a *C.wchar2_t, b *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s\n'%s'", a, b)
}
