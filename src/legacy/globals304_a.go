package legacy

/*
#include "client__network__cdecode.h"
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
#include "GAME3_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__draw__animdraw.h"
#include "client__gui__guiinv.h"
#include "client__gui__guimsg.h"
#include "client__gui__servopts__playrlst.h"
#include "client__video__draw_common.h"
#include "common__strman.h"
#include "common__system__team.h"
#include "defs.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1200804;
extern unsigned int nox_player_netCode_85319C;
extern unsigned int nox_client_fadeObjects_80836;

void nox_client_onClientStatusA(int v);
void* nox_new_npc(int id);
void nox_init_npc(void* ptr, int id);
void nox_xxx_cliDestroyObj_45A9A0(nox_drawable* a1);

static wchar2_t* g304a_loadstr(const char* id, int line) {
	return nox_strman_loadString_40F1D0((char*)id, 0, "C:\\NoxPost\\src\\Client\\Network\\cdecode.c", line);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func g304aLoadStr(id string, line C.int) *C.wchar2_t {
	cs, freeCs := alloc.CString(id)
	defer freeCs()
	return C.g304a_loadstr((*C.char)(unsafe.Pointer(cs)), line)
}

func cdecodePartA(a1, op C.int, data *C.uchar, sz C.int) (C.int, bool) {
	dp := unsafe.Pointer(data)
	switch op {
	case 47: // MSG_SIMPLE_OBJ
		C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			v5 := C.nox_xxx_spriteCreate_48E970(C.int(ldU16(dp, 3)), C.ushort(ldU16(dp, 1)), C.int(ldU16(dp, 5)), C.int(ldU16(dp, 7)))
			if v5 != nil {
				stU32(unsafe.Pointer(v5), 288, uint32(C.gameFrame()))
			}
		}
		return 9, true

	case 48: // MSG_COMPLEX_OBJ
		C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 11, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		if ldU16(dp, 3) != 0 || ldU16(dp, 1) != 0 {
			v5 := C.nox_xxx_spriteCreate_48E970(C.int(ldU16(dp, 3)), C.ushort(ldU16(dp, 1)), C.int(ldU16(dp, 5)), C.int(ldU16(dp, 7)))
			if v5 != nil {
				v29 := unsafe.Pointer(v5)
				stU32(v29, 288, uint32(C.gameFrame()))
				C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(ldU8(dp, 10)))
				dir := (ldU8(dp, 9) >> 4) & 7
				stU8(v29, 297, dir)
				if dir > 3 {
					stU8(v29, 297, dir+1)
				}
				v30 := ldU8(dp, 9) & 0xF
				stU8(dp, 9, v30)
				if ldU32(v29, 276) != uint32(v30) {
					stU32(v29, 316, uint32(C.gameFrame()))
					stU32(v29, 276, uint32(ldU8(dp, 9)))
				}
			}
			if uint32(ldU16(dp, 1)) == uint32(C.nox_player_netCode_85319C) && bool(C.sub_416120(9)) {
				C.nox_xxx_cliUpdateCameraPos_435600(C.int(ldU16(dp, 5)), C.int(ldU16(dp, 7)))
			}
		} else {
			C.nox_xxx_cliUpdateCameraPos_435600(C.int(ldU16(dp, 5)), C.int(ldU16(dp, 7)))
			C.nox_xxx_setKeybTimeout_4160D0(9)
		}
		return 11, true

	case 50: // MSG_OBJECT_OUT_OF_SIGHT
		v50 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v50))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v50))
		}
		if v5 == nil {
			return 3, true
		}
		v5p := unsafe.Pointer(v5)
		if uintptr(ldU32(v5p, 300)) == uintptr(C.nox_thing_animate_draw) {
			v52 := ldU32(v5p, 304)
			if v52 != 0 && ldU32(intPtr(C.int(v52)), 12) == 1 {
				return 3, true
			}
		}
		if uint32(uintptr(v5p)) == memmap.Uint32(0x852978, 8) {
			return 3, true
		}
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			C.nox_xxx_cliDestroyObj_45A9A0(v5)
		} else {
			C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(v5)
		}
		return 3, true

	case 51: // MSG_OBJECT_IN_SHADOWS
		v55 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v55))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v55))
		}
		if v5 == nil {
			return 3, true
		}
		v5p := unsafe.Pointer(v5)
		stU32(v5p, 484, 1)
		stU32(v5p, 480, 1)
		stU32(v5p, 488, 1)
		if C.nox_client_fadeObjects_80836 != 0 {
			if uint32(uintptr(v5p)) != memmap.Uint32(0x852978, 8) {
				C.nox_xxx_spriteTransparentDecay_49B950(v5, C.int(C.gameFPS()))
			}
		} else if uintptr(ldU32(v5p, 300)) != uintptr(C.nox_thing_animate_draw) || ldU32(v5p, 304) == 0 || ldU32(intPtr(C.int(ldU32(v5p, 304))), 12) != 1 {
			if uint32(uintptr(v5p)) != memmap.Uint32(0x852978, 8) {
				if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
					C.nox_xxx_cliDestroyObj_45A9A0(v5)
				} else {
					C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(v5)
				}
				return 3, true
			}
		}
		return 3, true

	case 52: // MSG_OBJECT_FRIEND_ADD
		v58 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_cliAddObjFriend_4959F0(C.int(v58))
		}
		return 3, true

	case 53: // MSG_OBJECT_FRIEND_REMOVE
		v60 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_495A20(C.int(v60))
		}
		return 3, true

	case 54: // MSG_RESET_FRIENDS
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_4959B0()
		}
		return 1, true

	case 55: // MSG_ENABLE_OBJECT
		v63 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v63))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v63))
			}
			if v5 != nil {
				stU32(unsafe.Pointer(v5), 120, ldU32(unsafe.Pointer(v5), 120)|0x1000000)
			}
		}
		return 3, true

	case 56: // MSG_DISABLE_OBJECT
		v65 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v65))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v65))
			}
			if v5 != nil {
				v5p := unsafe.Pointer(v5)
				if (ldU32(v5p, 112) & 0x40000) != 0 {
					stU32(v5p, 300, 0)
				}
				stU32(v5p, 120, ldU32(v5p, 120)&0xFEFFFFFF)
			}
		}
		return 3, true

	case 57: // MSG_DRAW_FRAME
		v17 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 4, true
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v17))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v17))
		}
		if v5 != nil {
			C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(ldU8(dp, 3)))
		}
		return 4, true

	case 59: // MSG_OPEN_WALL
		if C.nox_client_isConnected_43C700() != 0 && !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			v5 := intPtr(C.sub_410550(C.short(ldU16(dp, 1))))
			if v5 != nil && (ldU8(v5, 4)&4) != 0 {
				v67 := intPtr(C.int(ldU32(v5, 28)))
				stU8(v67, 22, 23)
				stU8(v67, 21, 3)
			}
		}
		return 3, true

	case 60: // MSG_CLOSE_WALL
		if C.nox_client_isConnected_43C700() != 0 && !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			v5 := intPtr(C.sub_410550(C.short(ldU16(dp, 1))))
			if v5 != nil && (ldU8(v5, 4)&4) != 0 {
				v68 := ldU32(v5, 28)
				if v68 != 0 {
					p68 := intPtr(C.int(v68))
					stU8(p68, 22, 0)
					stU8(p68, 21, 1)
				}
			}
		}
		return 3, true

	case 61: // MSG_CHANGE_OR_ADD_WALL_MAGIC
		if C.nox_client_isConnected_43C700() == 0 {
			return 6, true
		}
		v5 := C.nox_server_getWallAtGrid_410580(C.int(ldU8(dp, 4)), C.int(ldU8(dp, 5)))
		if v5 == nil {
			v5 = C.nox_xxx_wallCreateAt_410250(C.int(ldU8(dp, 4)), C.int(ldU8(dp, 5)))
			if v5 == nil {
				return 6, true
			}
		}
		v5p := unsafe.Pointer(v5)
		stU8(v5p, 1, ldU8(dp, 1))
		stU8(v5p, 0, ldU8(dp, 2))
		stU8(v5p, 2, ldU8(dp, 3))
		return 6, true

	case 62: // MSG_REMOVE_WALL_MAGIC
		if C.nox_client_isConnected_43C700() != 0 {
			v5 := C.nox_server_getWallAtGrid_410580(C.int(ldU8(dp, 1)), C.int(ldU8(dp, 2)))
			if v5 != nil {
				v5p := unsafe.Pointer(v5)
				C.nox_xxx_mapDelWallAtPt_410430(C.int(ldU8(v5p, 5)), C.int(ldU8(v5p, 6)))
			}
		}
		return 3, true

	case 65: // MSG_REPORT_HEALTH
		C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 4, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		if C.nox_xxx_unitSpriteCheckAlly_4951F0(C.int(ldU16(dp, 1))) != 0 {
			C.sub_495150(C.int(ldU16(dp, 1)), C.short(2*int32(ldU8(dp, 3))))
		}
		return 4, true

	case 66: // MSG_REPORT_HEALTH_DELTA
		C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 && bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		C.nox_xxx_cliAddHealthChange_49A650(C.int(ldU16(dp, 1)), C.short(ldU16(dp, 3)))
		return 5, true

	case 67: // MSG_REPORT_PLAYER_HEALTH
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_470CB0(C.int(ldI16(dp, 1)))
		}
		return 3, true

	case 68: // MSG_REPORT_ITEM_HEALTH
		v93 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		C.sub_4675E0(C.int(v93), C.short(ldU16(dp, 3)), C.short(ldU16(dp, 5)))
		return 7, true

	case 69: // MSG_REPORT_MANA
		v97 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		if uint32(v97) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_cliSetMana_470D10(C.int(ldU16(dp, 3)))
		}
		return 5, true

	case 71: // MSG_REPORT_STAMINA
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_470D20(C.int(ldU8(dp, 1)), C.int(memmap.Int32(0x587000, 157092)))
		}
		return 2, true

	case 72: // MSG_REPORT_STATS
		v100 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		v99 := C.dword_8531A0_2576
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			if uint32(v100) == uint32(C.nox_player_netCode_85319C) {
				if !bool(C.nox_common_gameFlags_check_40A5C0(1)) && v99 != 0 {
					p99 := intPtr(C.int(v99))
					stU32(p99, 2247, uint32(ldU16(dp, 3)))
					stU32(p99, 2243, uint32(ldU16(dp, 5)))
					v332 := float32(float64(ldU16(dp, 9)))
					stU32(p99, 2235, uint32(C.nox_float2int(C.float(v332))))
					stU32(p99, 2239, uint32(ldU16(dp, 11)))
					stU16(p99, 3652, ldU16(dp, 7))
					stU8(p99, 3684, ldU8(dp, 13))
				}
				C.nox_xxx_j_inventoryNameSignInit_467460()
			}
		}
		return 14, true

	case 73: // MSG_REPORT_ARMOR_VALUE
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467450(C.int(ldU32(dp, 1)))
		}
		return 5, true

	case 74: // MSG_REPORT_GOLD
		v102 := ldU32(dp, 1)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467490(C.int(v102))
		}
		return 5, true

	case 75: // MSG_REPORT_PICKUP
		v104 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		v381, free381 := alloc.Calloc(1, 20)
		defer free381()
		stU16(v381, 16, 0xFFFF)
		stU16(v381, 18, 0xFFFF)
		if C.nox_xxx_spritePickup_461660(C.int(v104), C.int(ldU16(dp, 3)), v381) == 0 {
			C.nox_xxx_send2ServInvenFail_461630(C.short(v104))
		}
		return 5, true

	case 76: // MSG_REPORT_MODIFIABLE_PICKUP
		v106 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 9, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		v385, free385 := alloc.Calloc(1, 20)
		defer free385()
		for i := 0; i < 4; i++ {
			stU32(v385, i*4, uint32(uintptr(C.nox_xxx_modifGetDescById_413330(C.int(ldU8(dp, 5+i))))))
		}
		stU16(v385, 16, 0xFFFF)
		stU16(v385, 18, 0xFFFF)
		if C.nox_xxx_spritePickup_461660(C.int(v106), C.int(ldU16(dp, 3)), v385) == 0 {
			C.nox_xxx_send2ServInvenFail_461630(C.short(v106))
		}
		return 9, true

	case 77: // MSG_REPORT_DROP
		v110 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		C.sub_461A80(C.int(v110))
		return 5, true

	case 78: // MSG_REPORT_LESSON
		v125 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		v126 := C.nox_xxx_cliGamedataGet_416590(0)
		if C.nox_client_isConnected_43C700() != 0 {
			v127 := C.nox_common_playerInfoGetByID_417040(C.int(v125))
			if v127 != nil {
				p127 := unsafe.Pointer(v127)
				if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
					stU32(p127, 534*4, ldU32(dp, 3))
					stU32(p127, 535*4, ldU32(dp, 7))
					stU32(p127, 536*4, uint32(C.gameFrame()))
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
					if ldI32(dp, 7) >= int32(ldU16(unsafe.Pointer(v126), 27*2)) {
						v128 := g304aLoadStr("Eliminated", 3452)
						v395, free395 := alloc.Calloc(256, 2)
						defer free395()
						g304a_swprintf1((*C.wchar2_t)(v395), v128, unsafe.Add(p127, 4704))
						C.nox_xxx_clientPlaySoundSpecial_452D80(312, 100)
						C.nox_xxx_printCentered_445490((*C.wchar2_t)(v395))
					}
				}
			}
		}
		return 11, true

	case 79, 80: // MSG_REPORT_MUNDANE_ARMOR_EQUIP, MSG_REPORT_MUNDANE_WEAPON_EQUIP
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		raw := ldU16(dp, 1)
		v367Buf, free367 := alloc.Calloc(1, 4)
		defer free367()
		stU32(v367Buf, 0, 0xFFFFFFFF)
		stU16(dp, 1, raw&0x7FFF)
		if ((raw >> 15) & 1) == 1 {
			C.nox_xxx_clientEquipWeaponArmor_417AA0(C.char(ldU8(dp, 0)), C.int(ldU16(dp, 1)), C.int(ldU32(dp, 3)), C.int(uintptr(v367Buf)))
		} else {
			C.nox_xxx_clientEquip_49A3D0(C.char(ldU8(dp, 0)), C.int(ldU16(dp, 1)), C.int(ldU32(dp, 3)), C.int(uintptr(v367Buf)))
		}
		return 7, true

	case 81, 82: // MSG_REPORT_MODIFIABLE_WEAPON_EQUIP, MSG_REPORT_MODIFIABLE_ARMOR_EQUIP
		if C.nox_client_isConnected_43C700() != 0 {
			raw := ldU16(dp, 1)
			v116 := ldU32(dp, 3)
			v118 := raw & 0x7FFF
			stU16(dp, 1, v118)
			v333 := unsafe.Add(dp, 7)
			if ((raw >> 15) & 1) == 1 {
				C.nox_xxx_clientEquipWeaponArmor_417AA0(C.char(ldU8(dp, 0)), C.int(v118), C.int(v116), C.int(uintptr(v333)))
			} else {
				C.nox_xxx_clientEquip_49A3D0(C.char(ldU8(dp, 0)), C.int(v118), C.int(v116), C.int(uintptr(v333)))
			}
		}
		return 11, true

	case 83, 84: // MSG_REPORT_ARMOR_DEQUIP, MSG_REPORT_WEAPON_DEQUIP
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_417B80(C.char(ldU8(dp, 0)), C.int(ldU16(dp, 1)), C.int(ldU32(dp, 3)))
		}
		return 7, true

	case 85: // MSG_REPORT_TREASURE_COUNT
		v141 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			v142 := C.nox_common_playerInfoGetByID_417040(C.int(v141))
			if v142 != nil {
				p142 := unsafe.Pointer(v142)
				if !bool(C.nox_common_gameFlags_check_40A5C0(1)) && uint32(C.gameFrame()) > ldU32(p142, 540*4) {
					stU32(p142, 538*4, uint32(ldU16(dp, 3)))
					stU32(p142, 539*4, uint32(ldU16(dp, 5)))
					stU32(p142, 540*4, uint32(C.gameFrame()))
				}
				if ldU32(p142, 538*4) == ldU32(p142, 539*4)-1 {
					v143 := g304aLoadStr("SH_NearVictory", 3729)
					v406, free406 := alloc.Calloc(256, 2)
					defer free406()
					g304a_swprintf1((*C.wchar2_t)(v406), v143, unsafe.Add(p142, 4704))
					C.nox_xxx_printCentered_445490((*C.wchar2_t)(v406))
				}
			}
		}
		return 7, true

	case 86: // MSG_REPORT_FLAG_BALL_WINNER
		v144 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if ldI32(dp, 4) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_setGameFlags_40A4D0(8)
		}
		C.nox_xxx_initTime_435570()
		if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			C.sub_470510()
		}
		v400, free400 := alloc.Calloc(256, 2)
		defer free400()
		v145 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		var v147 C.int
		if v145 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v145), C.uchar(ldU8(dp, 1))) != 0 {
			v146 := g304aLoadStr("TeamWon", 3776)
			g304a_swprintf0((*C.wchar2_t)(v400), v146)
			v147 = 0
		} else {
			v148 := g304aLoadStr("teamformat", 3781)
			g304a_swprintf1((*C.wchar2_t)(v400), v148, unsafe.Pointer(v144))
			v149 := g304aLoadStr("FB_Victory", 3782)
			g304a_swprintf1((*C.wchar2_t)(v400), v149, v400)
			v147 = 1
		}
		C.sub_435700((*C.wchar2_t)(v400), v147)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 87: // MSG_REPORT_FLAG_WINNER
		v172 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if ldI32(dp, 4) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		v393, free393 := alloc.Calloc(256, 2)
		defer free393()
		v398, free398 := alloc.Calloc(256, 2)
		defer free398()
		if ldU8(dp, 3) == 1 {
			v173 := g304aLoadStr("TimeLimitReached", 4055)
			g304a_swprintf0((*C.wchar2_t)(v393), v173)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_setGameFlags_40A4D0(8)
		}
		C.nox_xxx_initTime_435570()
		if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			C.sub_470510()
		}
		v174 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		v176 := C.int(0)
		if v172 != nil {
			v175 := g304aLoadStr("CTF_Victory", 4071)
			g304a_swprintf1((*C.wchar2_t)(v398), v175, unsafe.Pointer(v172))
			if v174 == nil || C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v174), C.uchar(ldU8(unsafe.Pointer(v172), 57))) == 0 {
				v176 = 1
			}
		} else {
			v177 := g304aLoadStr("CTF_Tie", 4083)
			g304a_swprintf0((*C.wchar2_t)(v398), v177)
		}
		C.nox_wcscat((*C.wchar2_t)(v393), (*C.wchar2_t)(v398))
		C.sub_435700((*C.wchar2_t)(v393), v176)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 88: // MSG_REPORT_DEATHMATCH_WINNER
		v150 := C.int(1)
		v389, free389 := alloc.Calloc(256, 2)
		defer free389()
		v392, free392 := alloc.Calloc(256, 2)
		defer free392()
		v391, free391 := alloc.Calloc(256, 2)
		defer free391()
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if ldI32(dp, 4) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		if ldU8(dp, 3) == 1 {
			v151 := g304aLoadStr("TimeLimitReached", 3823)
			g304a_swprintf0((*C.wchar2_t)(v391), v151)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_setGameFlags_40A4D0(8)
		}
		if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			C.sub_470510()
		}
		C.nox_xxx_initTime_435570()
		var v372 C.int
		if ldU16(dp, 1) != 0 {
			v372 = C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		}
		v153 := uint32(v372)
		v154 := C.nox_common_playerInfoGetByID_417040(C.int(v372))
		if !bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
			if ldU16(dp, 1) != 0 {
				if v154 != nil {
					p154 := unsafe.Pointer(v154)
					if ldU8(dp, 3) == 0 {
						C.sub_4947E0(C.int(uintptr(p154)))
					}
					if v153 != uint32(C.nox_player_netCode_85319C) {
						v159 := g304aLoadStr("DM_Loss", 3899)
						g304a_swprintf1((*C.wchar2_t)(v389), v159, unsafe.Add(p154, 4704))
						v150 = 1
					} else if ldU8(p154, 2252) == 0 {
						v314 := g304aLoadStr("DM_MaleVictory", 3905)
						g304a_swprintf0((*C.wchar2_t)(v389), v314)
						v150 = 0
					} else {
						v155 := g304aLoadStr("DM_FemaleVictory", 3907)
						g304a_swprintf0((*C.wchar2_t)(v389), v155)
						v150 = 0
					}
				}
			} else {
				v155 := g304aLoadStr("DM_Tie", 3884)
				g304a_swprintf0((*C.wchar2_t)(v389), v155)
				v150 = 0
			}
		} else {
			if ldU16(dp, 1) == 0 {
				v155 := g304aLoadStr("HL_Tie", 3847)
				g304a_swprintf0((*C.wchar2_t)(v389), v155)
				v150 = 0
			} else {
				v156 := g304aLoadStr("HL_Header", 3852)
				g304a_swprintf0((*C.wchar2_t)(v389), v156)
				if v153 == uint32(C.nox_player_netCode_85319C) {
					v334 := g304aLoadStr("HL_You", 3855)
					v157 := g304aLoadStr("HL_Victory", 3855)
					g304a_swprintf1((*C.wchar2_t)(v392), v157, unsafe.Pointer(v334))
					C.nox_wcscat((*C.wchar2_t)(v389), (*C.wchar2_t)(v392))
					v150 = 0
				} else {
					if v154 != nil {
						p154 := unsafe.Pointer(v154)
						v158 := g304aLoadStr("HL_Victory", 3863)
						g304a_swprintf1((*C.wchar2_t)(v392), v158, unsafe.Add(p154, 4704))
						if ldU8(dp, 3) == 0 {
							C.sub_4947E0(C.int(uintptr(p154)))
						}
					}
					C.nox_wcscat((*C.wchar2_t)(v389), (*C.wchar2_t)(v392))
					v150 = 1
				}
			}
		}
		C.nox_wcscat((*C.wchar2_t)(v391), (*C.wchar2_t)(v389))
		C.sub_435700((*C.wchar2_t)(v391), v150)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 89: // MSG_REPORT_DEATHMATCH_TEAM_WINNER
		v160 := C.nox_xxx_getTeamByID_418AB0(C.int(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if ldI32(dp, 4) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		v394, free394 := alloc.Calloc(256, 2)
		defer free394()
		v390, free390 := alloc.Calloc(256, 2)
		defer free390()
		v388, free388 := alloc.Calloc(256, 2)
		defer free388()
		v396, free396 := alloc.Calloc(256, 2)
		defer free396()
		if ldU8(dp, 3) == 1 {
			v161 := g304aLoadStr("TimeLimitReached", 3945)
			g304a_swprintf0((*C.wchar2_t)(v394), v161)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_setGameFlags_40A4D0(8)
		}
		C.nox_xxx_initTime_435570()
		if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			C.sub_470510()
		}
		v162 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		var v164 C.int
		if bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
			if v160 == nil {
				v163 := g304aLoadStr("HL_Tie", 3964)
				g304a_swprintf0((*C.wchar2_t)(v390), v163)
				v164 = 0
			} else {
				v165 := g304aLoadStr("HL_Header", 3969)
				g304a_swprintf0((*C.wchar2_t)(v390), v165)
				if v162 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v162), C.uchar(ldU8(unsafe.Pointer(v160), 57))) != 0 {
					v335 := g304aLoadStr("HL_YourTeam", 3973)
					v166 := g304aLoadStr("HL_Victory", 3973)
					g304a_swprintf1((*C.wchar2_t)(v388), v166, unsafe.Pointer(v335))
					C.nox_wcscat((*C.wchar2_t)(v390), (*C.wchar2_t)(v388))
					v164 = 0
				} else {
					v336 := g304aLoadStr("Team", 3980)
					v167 := g304aLoadStr("HL_Victory", 3980)
					g304a_swprintf1((*C.wchar2_t)(v388), v167, unsafe.Pointer(v336))
					g304a_swprintf1((*C.wchar2_t)(v396), (*C.wchar2_t)(v388), unsafe.Pointer(v160))
					C.nox_wcscat((*C.wchar2_t)(v390), (*C.wchar2_t)(v396))
					v164 = 1
				}
				if ldU8(dp, 3) == 0 {
					C.sub_4948B0(C.int(uintptr(unsafe.Pointer(v160))))
				}
			}
		} else {
			if v160 == nil {
				v168 := g304aLoadStr("DM_Tie", 3999)
				g304a_swprintf0((*C.wchar2_t)(v390), v168)
				v164 = 0
			} else {
				if v162 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v162), C.uchar(ldU8(unsafe.Pointer(v160), 57))) != 0 {
					v169 := g304aLoadStr("DM_TeamVictory", 4006)
					g304a_swprintf0((*C.wchar2_t)(v390), v169)
					v164 = 0
				} else {
					v170 := g304aLoadStr("Team", 4011)
					g304a_swprintf1((*C.wchar2_t)(v388), v170, unsafe.Pointer(v160))
					v171 := g304aLoadStr("DM_Loss", 4012)
					g304a_swprintf1((*C.wchar2_t)(v390), v171, v388)
					v164 = 1
				}
				if ldU8(dp, 3) == 0 {
					C.sub_4948B0(C.int(uintptr(unsafe.Pointer(v160))))
				}
			}
		}
		C.nox_wcscat((*C.wchar2_t)(v394), (*C.wchar2_t)(v390))
		C.sub_435700((*C.wchar2_t)(v394), v164)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 90: // MSG_REPORT_ENCHANTMENT
		v133 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v133))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v133))
		}
		if v5 == nil {
			return 7, true
		}
		v134 := unsafe.Pointer(v5)
		v135 := bool(C.nox_client_drawable_testBuff_4356C0(v5, 15))
		stU32(v134, 124, ldU32(dp, 3))
		if uint32(uintptr(v134)) == memmap.Uint32(0x852978, 8) {
			C.sub_467410(C.int(ldU32(dp, 3)))
		}
		if !v135 || bool(C.nox_client_drawable_testBuff_4356C0(v5, 15)) ||
			(uint32(uintptr(v134)) == memmap.Uint32(0x852978, 8) && (uint8(C.sub_467430())&8) != 0) {
			return 7, true
		}
		v136 := C.nox_get_thing(C.int(ldU32(v134, 108)))
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(v134)+136), v136.light_intensity)
		return 7, true

	case 91: // MSG_REPORT_ITEM_ENCHANTMENT
		if C.nox_client_isConnected_43C700() != 0 {
			v130 := (uint8(C.sub_467430()) >> 3) & 1
			C.sub_467420(C.char(ldU8(dp, 1)))
			dr := memmap.Uint32(0x852978, 8)
			if v130 == 1 && (uint8(C.sub_467430())&8) == 0 && dr != 0 &&
				!bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(intPtr(C.int(dr))), 15)) {
				v131 := C.nox_get_thing(C.int(ldU32(intPtr(C.int(dr)), 108)))
				C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(dr+136), v131.light_intensity)
			}
		}
		return 2, true

	case 92: // MSG_REPORT_LIGHT_COLOR
		v89 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 6, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v89))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v89))
		}
		if v5 != nil {
			C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Add(unsafe.Pointer(v5), 136)), C.int(ldU8(dp, 3)), C.int(ldU8(dp, 4)), C.int(ldU8(dp, 5)))
		}
		return 6, true

	case 93: // MSG_REPORT_LIGHT_INTENSITY
		v85 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v85))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v85))
		}
		if v5 != nil {
			C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(unsafe.Pointer(v5))+136), C.float(ldF32(dp, 3)))
		}
		return 7, true

	case 94: // MSG_REPORT_Z_PLUS
		v179 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v179))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v179))
			}
			if v5 != nil {
				stU16(unsafe.Pointer(v5), 104, uint16(ldU8(dp, 3)))
			}
		}
		return 4, true

	case 95: // MSG_REPORT_Z_MINUS
		v181 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v181))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v181))
			}
			if v5 != nil {
				stU16(unsafe.Pointer(v5), 104, uint16(-int16(ldU8(dp, 3))))
			}
		}
		return 4, true

	case 96: // MSG_REPORT_EQUIP
		v121 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			C.sub_462040(C.int(v121))
		}
		return 3, true

	case 97: // MSG_REPORT_DEQUIP
		v123 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			C.sub_4624D0(C.int(v123))
		}
		return 3, true

	case 100: // MSG_REPORT_CHARGES
		v183 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467930(C.int(v183), C.int(ldU8(dp, 3)), C.int(ldU8(dp, 4)))
		}
		return 5, true

	case 101: // MSG_REPORT_X_STATUS
		v72 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v72))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v72))
			}
			if v5 != nil {
				v73 := unsafe.Pointer(v5)
				v74 := ldU32(v73, 280)
				stU32(v73, 280, ldU32(dp, 3))
				if (ldU32(v73, 112) & 0x20000) != 0 {
					if (v74&0x400) == 0 && (ldU32(v73, 280)&0x400) == 1024 {
						C.sub_4BC720(C.int(uintptr(v73)))
					}
					if (ldU32(v73, 280) & 0x800) != 0 {
						stU32(v73, 112, ldU32(v73, 112)&0xFFF7FFFF)
						stU32(v73, 120, ldU32(v73, 120)&0xDFFFFFFF)
					}
				}
			}
		}
		return 7, true

	case 102: // MSG_REPORT_PLAYER_STATUS
		if C.nox_client_isConnected_43C700() != 0 && memmap.Uint32(0x852978, 8) != 0 {
			stU32(intPtr(C.int(memmap.Uint32(0x852978, 8))), 120, ldU32(dp, 1))
		}
		return 5, true

	case 103: // MSG_REPORT_MODIFIER
		v78 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v78))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v78))
			}
			if v5 != nil {
				v5p := unsafe.Pointer(v5)
				for i := 0; i < 4; i++ {
					stU32(v5p, 432+i*4, uint32(uintptr(C.nox_xxx_modifGetDescById_413330(C.int(ldU8(dp, 3+i))))))
				}
				stU16(v5p, 432+16, 0xFFFF)
				stU16(v5p, 432+18, 0xFFFF)
			}
		}
		return 7, true

	case 104: // MSG_REPORT_STAT_MODIFIER
		v83 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		if uint32(v83) == uint32(C.nox_player_netCode_85319C) {
			C.sub_467470(C.int(ldU8(dp, 7)), C.float(ldF32(dp, 3)))
		}
		return 8, true

	case 105: // MSG_REPORT_NPC
		if C.nox_client_isConnected_43C700() != 0 {
			raw := ldU16(dp, 1)
			v285 := raw & 0x7FFF
			stU16(dp, 1, v285)
			v287 := uint32(raw >> 15)
			v288 := unsafe.Pointer(C.nox_npc_by_id(C.int(v285)))
			if v288 != nil {
				C.nox_init_npc(v288, C.int(ldU16(dp, 1)))
			} else {
				v288 = C.nox_new_npc(C.int(ldU16(dp, 1)))
			}
			if v288 != nil {
				for idx := 0; idx < 6; idx++ {
					off := 3 + idx*3
					col := C.nox_color_rgb_4344A0(C.int(ldU8(dp, off)), C.int(ldU8(dp, off+1)), C.int(ldU8(dp, off+2)))
					stU32(v288, 8+idx*4, uint32(col))
				}
				stU32(v288, 328*4, v287)
			}
		}
		return 21, true

	case 106: // MSG_REPORT_CLIENT_STATUS
		v119 := C.nox_common_playerInfoGetByID_417040(C.int(ldU16(dp, 1)))
		if v119 == nil {
			return 7, true
		}
		p119 := unsafe.Pointer(v119)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_playerUnsetStatus_417530(v119, 1059)
			C.nox_xxx_netNeedTimestampStatus_4174F0(v119, C.int(ldU32(dp, 3)&0x423))
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) ||
			uint32(ldU16(dp, 1)) != uint32(C.nox_player_netCode_85319C) {
			return 7, true
		}
		C.nox_client_onClientStatusA(C.int(int8(ldU8(p119, 3680))))
		C.sub_470C40(C.int((ldU32(p119, 920*4) >> 10) & 1))
		return 7, true

	case 107: // MSG_REPORT_ANIMATION_FRAME
		v70 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1)))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v70))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v70))
		}
		if v5 != nil {
			C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(ldU32(dp, 3)))
		}
		return 7, true

	case 108: // MSG_REPORT_ACQUIRE_CREATURE
		v185 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		raw := ldU16(dp, 3)
		v186 := raw & 0x7FFF
		stU16(dp, 3, v186)
		C.nox_xxx_cliSummonCreat_4C2E50(C.int(ldU16(dp, 1)), C.int(v186), C.int(raw&0x8000))
		var v188 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v188 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v185))
		} else {
			v188 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v185))
		}
		if v188 == nil {
			v188 = C.nox_xxx_spriteCreate_48E970(C.int(ldU16(dp, 3)), C.ushort(v185), 0, 0)
		}
		if v188 != nil {
			C.sub_459DD0(v188, 1)
		}
		C.sub_495060(C.int(ldU16(dp, 1)), 0, 0)
		return 5, true

	case 109: // MSG_REPORT_LOSE_CREATURE
		v190 := C.nox_xxx_netClearHighBit_578B30(C.short(ldU16(dp, 1)))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3, true
		}
		raw := ldU16(dp, 1)
		v191 := raw & 0x7FFF
		stU16(dp, 1, v191)
		C.nox_xxx_cliSummonOnDieOrBanish_4C3140(C.int(v191), unsafe.Pointer(uintptr(raw&0x8000)))
		C.sub_4950C0(C.int(ldU16(dp, 1)))
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(ldU16(dp, 1))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v190))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v190))
		}
		if v5 != nil {
			C.nox_xxx_cliRemoveHealthbar_459E30(v5, 1)
		}
		return 3, true

	case 110: // MSG_REPORT_EXPERIENCE
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467440(C.int(ldU32(dp, 1)))
		}
		return 5, true

	case 111: // MSG_REPORT_SPELL_AWARD
		if C.nox_client_isConnected_43C700() != 0 {
			v139 := C.int(0)
			if (ldU8(dp, 3) & 0x80) != 0 {
				v139 = 1
			}
			C.nox_xxx_netSpellRewardCli_45CFE0(C.int(ldU8(dp, 1)), C.int(ldU8(dp, 2)), C.int(ldU8(dp, 3)&0x7F), v139)
		}
		return 4, true
	}
	return 0, false
}

func g304a_swprintf0(dst *C.wchar2_t, fmt *C.wchar2_t) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt)))
}

func g304a_swprintf1(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1))
}
