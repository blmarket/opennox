package legacy

/*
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
#include "client__draw__animdraw.h"
#include "client__gui__guiinv.h"
#include "client__gui__guimsg.h"
#include "client__video__draw_common.h"
#include "common__strman.h"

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
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerView304a struct {
	_           [2160]byte
	Field2160   uint32
	_           [79]byte
	Field2243   [4]byte
	Field2247   [4]byte
	_           [1401]byte
	Field3652Lo uint16
}

var (
	_ = [1]struct{}{}[2160-unsafe.Offsetof(playerView304a{}.Field2160)]
	_ = [1]struct{}{}[2243-unsafe.Offsetof(playerView304a{}.Field2243)]
	_ = [1]struct{}{}[2247-unsafe.Offsetof(playerView304a{}.Field2247)]
	_ = [1]struct{}{}[3652-unsafe.Offsetof(playerView304a{}.Field3652Lo)]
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
		msg := unsafe.Slice((*byte)(dp), 9)
		C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			v5 := C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(binary.LittleEndian.Uint16(msg[1:])), C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			if v5 != nil {
				AsDrawableP(unsafe.Pointer(v5)).Field_72 = uint32(C.gameFrame())
			}
		}
		return 9, true

	case 48: // MSG_COMPLEX_OBJ
		msg := unsafe.Slice((*byte)(dp), 11)
		C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 11, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if binary.LittleEndian.Uint16(msg[3:]) != 0 || binary.LittleEndian.Uint16(msg[1:]) != 0 {
			v5 := C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(binary.LittleEndian.Uint16(msg[1:])), C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			if v5 != nil {
				v29 := unsafe.Pointer(v5)
				AsDrawableP(v29).Field_72 = uint32(C.gameFrame())
				C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(msg[10]))
				dir := (msg[9] >> 4) & 7
				AsDrawableP(v29).AnimDir = dir
				if dir > 3 {
					AsDrawableP(v29).AnimDir = dir + 1
				}
				v30 := msg[9] & 0xF
				msg[9] = v30
				if AsDrawableP(v29).AnimInd != uint32(v30) {
					AsDrawableP(v29).AnimStart = uint32(C.gameFrame())
					AsDrawableP(v29).AnimInd = uint32(msg[9])
				}
			}
			if uint32(binary.LittleEndian.Uint16(msg[1:])) == uint32(C.nox_player_netCode_85319C) && bool(C.sub_416120(9)) {
				C.nox_xxx_cliUpdateCameraPos_435600(C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			}
		} else {
			C.nox_xxx_cliUpdateCameraPos_435600(C.int(binary.LittleEndian.Uint16(msg[5:])), C.int(binary.LittleEndian.Uint16(msg[7:])))
			C.nox_xxx_setKeybTimeout_4160D0(9)
		}
		return 11, true

	case 50: // MSG_OBJECT_OUT_OF_SIGHT
		msg := unsafe.Slice((*byte)(dp), 3)
		v50 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ADDITIONAL_NETWORK_TEST)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v50))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v50))
		}
		if v5 == nil {
			return 3, true
		}
		v5p := unsafe.Pointer(v5)
		if uintptr(AsDrawableP(v5p).DrawFuncPtr) == uintptr(C.nox_thing_animate_draw) {
			if dd := (*client.AnimateDrawData)(AsDrawableP(v5p).DrawData); dd != nil && dd.Kind == client.AnimOneShotRemove {
				return 3, true
			}
		}
		if uint32(uintptr(v5p)) == memmap.Uint32(0x852978, 8) {
			return 3, true
		}
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			C.nox_xxx_cliDestroyObj_45A9A0(v5)
		} else {
			C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(v5)
		}
		return 3, true

	case 51: // MSG_OBJECT_IN_SHADOWS
		msg := unsafe.Slice((*byte)(dp), 3)
		v55 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v55))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v55))
		}
		if v5 == nil {
			return 3, true
		}
		v5p := unsafe.Pointer(v5)
		AsDrawableP(v5p).Field_121 = 1
		AsDrawableP(v5p).Field_120 = 1
		AsDrawableP(v5p).Field_122 = 1
		if C.nox_client_fadeObjects_80836 != 0 {
			if uint32(uintptr(v5p)) != memmap.Uint32(0x852978, 8) {
				C.nox_xxx_spriteTransparentDecay_49B950(v5, C.int(C.gameFPS()))
			}
		} else if uintptr(AsDrawableP(v5p).DrawFuncPtr) != uintptr(C.nox_thing_animate_draw) || AsDrawableP(v5p).DrawData == nil || (*client.AnimateDrawData)(AsDrawableP(v5p).DrawData).Kind != client.AnimOneShotRemove {
			if uint32(uintptr(v5p)) != memmap.Uint32(0x852978, 8) {
				if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
					C.nox_xxx_cliDestroyObj_45A9A0(v5)
				} else {
					C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(v5)
				}
				return 3, true
			}
		}
		return 3, true

	case 52: // MSG_OBJECT_FRIEND_ADD
		msg := unsafe.Slice((*byte)(dp), 3)
		v58 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_cliAddObjFriend_4959F0(C.int(v58))
		}
		return 3, true

	case 53: // MSG_OBJECT_FRIEND_REMOVE
		msg := unsafe.Slice((*byte)(dp), 3)
		v60 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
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
		msg := unsafe.Slice((*byte)(dp), 3)
		v63 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v63))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v63))
			}
			if v5 != nil {
				AsDrawableP(unsafe.Pointer(v5)).ObjFlags = object.Flags(uint32(AsDrawableP(unsafe.Pointer(v5)).ObjFlags) | 0x1000000)
			}
		}
		return 3, true

	case 56: // MSG_DISABLE_OBJECT
		msg := unsafe.Slice((*byte)(dp), 3)
		v65 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v65))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v65))
			}
			if v5 != nil {
				v5p := unsafe.Pointer(v5)
				if (uint32(AsDrawableP(v5p).ObjClass) & 0x40000) != 0 {
					AsDrawableP(v5p).DrawFuncPtr = nil
				}
				AsDrawableP(v5p).ObjFlags = object.Flags(uint32(AsDrawableP(v5p).ObjFlags) & 0xFEFFFFFF)
			}
		}
		return 3, true

	case 57: // MSG_DRAW_FRAME
		msg := unsafe.Slice((*byte)(dp), 4)
		v17 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 4, true
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v17))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v17))
		}
		if v5 != nil {
			C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(msg[3]))
		}
		return 4, true

	case 59: // MSG_OPEN_WALL
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 && !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			w := (*server.Wall)(intPtr(C.sub_410550(C.short(binary.LittleEndian.Uint16(msg[1:])))))
			if w != nil && (w.Flags4&4) != 0 {
				sec := (*server.SecretWallData)(w.Data)
				sec.Progress = 23
				sec.State = 3
			}
		}
		return 3, true

	case 60: // MSG_CLOSE_WALL
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 && !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			w := (*server.Wall)(intPtr(C.sub_410550(C.short(binary.LittleEndian.Uint16(msg[1:])))))
			if w != nil && (w.Flags4&4) != 0 {
				if sec := (*server.SecretWallData)(w.Data); sec != nil {
					sec.Progress = 0
					sec.State = 1
				}
			}
		}
		return 3, true

	case 61: // MSG_CHANGE_OR_ADD_WALL_MAGIC
		msg := unsafe.Slice((*byte)(dp), 6)
		if C.nox_client_isConnected_43C700() == 0 {
			return 6, true
		}
		v5 := C.nox_server_getWallAtGrid_410580(C.int(msg[4]), C.int(msg[5]))
		if v5 == nil {
			v5 = C.nox_xxx_wallCreateAt_410250(C.int(msg[4]), C.int(msg[5]))
			if v5 == nil {
				return 6, true
			}
		}
		w := (*server.Wall)(unsafe.Pointer(v5))
		w.Tile1 = msg[1]
		w.Dir0 = msg[2]
		w.Field2 = msg[3]
		return 6, true

	case 62: // MSG_REMOVE_WALL_MAGIC
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			v5 := C.nox_server_getWallAtGrid_410580(C.int(msg[1]), C.int(msg[2]))
			if v5 != nil {
				w := (*server.Wall)(unsafe.Pointer(v5))
				C.nox_xxx_mapDelWallAtPt_410430(C.int(w.X5), C.int(w.Y6))
			}
		}
		return 3, true

	case 65: // MSG_REPORT_HEALTH
		msg := unsafe.Slice((*byte)(dp), 4)
		C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 4, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if C.nox_xxx_unitSpriteCheckAlly_4951F0(C.int(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			C.sub_495150(C.int(binary.LittleEndian.Uint16(msg[1:])), C.short(2*int32(msg[3])))
		}
		return 4, true

	case 66: // MSG_REPORT_HEALTH_DELTA
		msg := unsafe.Slice((*byte)(dp), 5)
		C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 && bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		C.nox_xxx_cliAddHealthChange_49A650(C.int(binary.LittleEndian.Uint16(msg[1:])), C.short(binary.LittleEndian.Uint16(msg[3:])))
		return 5, true

	case 67: // MSG_REPORT_PLAYER_HEALTH
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_470CB0(C.int(int16(binary.LittleEndian.Uint16(msg[1:]))))
		}
		return 3, true

	case 68: // MSG_REPORT_ITEM_HEALTH
		msg := unsafe.Slice((*byte)(dp), 7)
		v93 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		C.sub_4675E0(C.int(v93), C.short(binary.LittleEndian.Uint16(msg[3:])), C.short(binary.LittleEndian.Uint16(msg[5:])))
		return 7, true

	case 69: // MSG_REPORT_MANA
		msg := unsafe.Slice((*byte)(dp), 5)
		v97 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if uint32(v97) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_cliSetMana_470D10(C.int(binary.LittleEndian.Uint16(msg[3:])))
		}
		return 5, true

	case 71: // MSG_REPORT_STAMINA
		msg := unsafe.Slice((*byte)(dp), 2)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_470D20(C.int(msg[1]), C.int(memmap.Int32(0x587000, 157092)))
		}
		return 2, true

	case 72: // MSG_REPORT_STATS
		msg := unsafe.Slice((*byte)(dp), 14)
		v100 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		v99 := C.dword_8531A0_2576
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			if uint32(v100) == uint32(C.nox_player_netCode_85319C) {
				if !bool(C.nox_common_gameFlags_check_40A5C0(1)) && v99 != 0 {
					p99 := intPtr(C.int(v99))
					pv := (*playerView304a)(p99)
					binary.LittleEndian.PutUint32(pv.Field2247[:], uint32(binary.LittleEndian.Uint16(msg[3:])))
					binary.LittleEndian.PutUint32(pv.Field2243[:], uint32(binary.LittleEndian.Uint16(msg[5:])))
					v332 := float32(float64(binary.LittleEndian.Uint16(msg[9:])))
					AsPlayerP(p99).Info().SetField2235(uint32(C.nox_float2int(C.float(v332))))
					AsPlayerP(p99).Info().SetField2239(uint32(binary.LittleEndian.Uint16(msg[11:])))
					pv.Field3652Lo = binary.LittleEndian.Uint16(msg[7:])
					AsPlayerP(p99).Level = msg[13]
				}
				C.nox_xxx_j_inventoryNameSignInit_467460()
			}
		}
		return 14, true

	case 73: // MSG_REPORT_ARMOR_VALUE
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467450(C.int(binary.LittleEndian.Uint32(msg[1:])))
		}
		return 5, true

	case 74: // MSG_REPORT_GOLD
		msg := unsafe.Slice((*byte)(dp), 5)
		v102 := binary.LittleEndian.Uint32(msg[1:])
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467490(C.int(v102))
		}
		return 5, true

	case 75: // MSG_REPORT_PICKUP
		report := (*pickupReport)(dp)
		v104 := C.nox_xxx_netClearHighBit_578B30(C.short(report.Unit.value()))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(report.Unit.value()))
		}
		pickup, freePickup := newPickupData()
		defer freePickup()
		if C.nox_xxx_spritePickup_461660(C.int(v104), C.int(report.TypeID.value()), unsafe.Pointer(pickup)) == 0 {
			C.nox_xxx_send2ServInvenFail_461630(C.short(v104))
		}
		return 5, true

	case 76: // MSG_REPORT_MODIFIABLE_PICKUP
		report := (*modifiablePickupReport)(dp)
		v106 := C.nox_xxx_netClearHighBit_578B30(C.short(report.Unit.value()))
		if C.nox_client_isConnected_43C700() == 0 {
			return 9, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(report.Unit.value()))
		}
		pickup, freePickup := newPickupData()
		defer freePickup()

		for i := range pickup.Modifiers {
			pickup.Modifiers[i] = (*server.ModifierEff)(C.nox_xxx_modifGetDescById_413330(C.int(report.Modifiers[i])))
		}
		if C.nox_xxx_spritePickup_461660(C.int(v106), C.int(report.TypeID.value()), unsafe.Pointer(pickup)) == 0 {
			C.nox_xxx_send2ServInvenFail_461630(C.short(v106))
		}
		return 9, true

	case 77: // MSG_REPORT_DROP
		msg := unsafe.Slice((*byte)(dp), 3)
		v110 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		C.sub_461A80(C.int(v110))
		return 5, true

	case 78: // MSG_REPORT_LESSON
		msg := unsafe.Slice((*byte)(dp), 11)
		v125 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		v126 := C.nox_xxx_cliGamedataGet_416590(0)
		if C.nox_client_isConnected_43C700() != 0 {
			v127 := C.nox_common_playerInfoGetByID_417040(C.int(v125))
			if v127 != nil {
				p127 := unsafe.Pointer(v127)
				if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
					AsPlayerP(p127).Lessons = int32(binary.LittleEndian.Uint32(msg[3:]))
					AsPlayerP(p127).Field2140 = binary.LittleEndian.Uint32(msg[7:])
					AsPlayerP(p127).Field2144 = uint32(C.gameFrame())
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
					if int32(binary.LittleEndian.Uint32(msg[7:])) >= int32((*server.Settings2)(unsafe.Pointer(v126)).Field54) {
						v128 := g304aLoadStr("Eliminated", 3452)
						v395, free395 := newMessageText()
						defer free395()
						g304a_swprintf1(&v395[0], v128, unsafe.Pointer(&(*server.Player)(p127).NameFinal[0]))
						C.nox_xxx_clientPlaySoundSpecial_452D80(312, 100)
						C.nox_xxx_printCentered_445490(&v395[0])
					}
				}
			}
		}
		return 11, true

	case 79, 80: // MSG_REPORT_MUNDANE_ARMOR_EQUIP, MSG_REPORT_MUNDANE_WEAPON_EQUIP
		msg := unsafe.Slice((*byte)(dp), 7)
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		raw := binary.LittleEndian.Uint16(msg[1:])
		modifiers, free367 := emptyModifierIDs()
		defer free367()
		binary.LittleEndian.PutUint16(msg[1:], raw&0x7FFF)
		if ((raw >> 15) & 1) == 1 {
			C.nox_xxx_clientEquipWeaponArmor_417AA0(C.char(msg[0]), C.int(binary.LittleEndian.Uint16(msg[1:])), C.int(binary.LittleEndian.Uint32(msg[3:])), C.int(uintptr(unsafe.Pointer(modifiers))))
		} else {
			C.nox_xxx_clientEquip_49A3D0(C.char(msg[0]), C.int(binary.LittleEndian.Uint16(msg[1:])), C.int(binary.LittleEndian.Uint32(msg[3:])), C.int(uintptr(unsafe.Pointer(modifiers))))
		}
		return 7, true

	case 81, 82: // MSG_REPORT_MODIFIABLE_WEAPON_EQUIP, MSG_REPORT_MODIFIABLE_ARMOR_EQUIP
		msg := unsafe.Slice((*byte)(dp), 11)
		if C.nox_client_isConnected_43C700() != 0 {
			raw := binary.LittleEndian.Uint16(msg[1:])
			v116 := binary.LittleEndian.Uint32(msg[3:])
			v118 := raw & 0x7FFF
			binary.LittleEndian.PutUint16(msg[1:], v118)
			v333 := unsafe.Pointer(&msg[7])
			if ((raw >> 15) & 1) == 1 {
				C.nox_xxx_clientEquipWeaponArmor_417AA0(C.char(msg[0]), C.int(v118), C.int(v116), C.int(uintptr(v333)))
			} else {
				C.nox_xxx_clientEquip_49A3D0(C.char(msg[0]), C.int(v118), C.int(v116), C.int(uintptr(v333)))
			}
		}
		return 11, true

	case 83, 84: // MSG_REPORT_ARMOR_DEQUIP, MSG_REPORT_WEAPON_DEQUIP
		msg := unsafe.Slice((*byte)(dp), 7)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_417B80(C.char(msg[0]), C.int(binary.LittleEndian.Uint16(msg[1:])), C.int(binary.LittleEndian.Uint32(msg[3:])))
		}
		return 7, true

	case 85: // MSG_REPORT_TREASURE_COUNT
		msg := unsafe.Slice((*byte)(dp), 7)
		v141 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			v142 := C.nox_common_playerInfoGetByID_417040(C.int(v141))
			if v142 != nil {
				p142 := unsafe.Pointer(v142)
				pv := (*playerView304a)(p142)
				if !bool(C.nox_common_gameFlags_check_40A5C0(1)) && uint32(C.gameFrame()) > pv.Field2160 {
					AsPlayerP(p142).Field2152 = uint32(binary.LittleEndian.Uint16(msg[3:]))
					AsPlayerP(p142).Field2156 = uint32(binary.LittleEndian.Uint16(msg[5:]))
					pv.Field2160 = uint32(C.gameFrame())
				}
				if AsPlayerP(p142).Field2152 == AsPlayerP(p142).Field2156-1 {
					v143 := g304aLoadStr("SH_NearVictory", 3729)
					v406, free406 := newMessageText()
					defer free406()
					g304a_swprintf1(&v406[0], v143, unsafe.Pointer(&(*server.Player)(p142).NameFinal[0]))
					C.nox_xxx_printCentered_445490(&v406[0])
				}
			}
		}
		return 7, true

	case 86: // MSG_REPORT_FLAG_BALL_WINNER
		msg := unsafe.Slice((*byte)(dp), 8)
		v144 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if int32(binary.LittleEndian.Uint32(msg[4:])) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(309, 100)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_setGameFlags_40A4D0(8)
		}
		C.nox_xxx_initTime_435570()
		if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			C.sub_470510()
		}
		v400, free400 := newMessageText()
		defer free400()
		v145 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		var v147 C.int
		if v145 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v145), C.uchar(msg[1])) != 0 {
			v146 := g304aLoadStr("TeamWon", 3776)
			g304a_swprintf0(&v400[0], v146)
			v147 = 0
		} else {
			v148 := g304aLoadStr("teamformat", 3781)
			g304a_swprintf1(&v400[0], v148, unsafe.Pointer(v144))
			v149 := g304aLoadStr("FB_Victory", 3782)
			g304a_swprintf1(&v400[0], v149, unsafe.Pointer(v400))
			v147 = 1
		}
		C.sub_435700(&v400[0], v147)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 87: // MSG_REPORT_FLAG_WINNER
		msg := unsafe.Slice((*byte)(dp), 8)
		v172 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if int32(binary.LittleEndian.Uint32(msg[4:])) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		v393, free393 := newMessageText()
		defer free393()
		v398, free398 := newMessageText()
		defer free398()
		if msg[3] == 1 {
			v173 := g304aLoadStr("TimeLimitReached", 4055)
			g304a_swprintf0(&v393[0], v173)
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
			g304a_swprintf1(&v398[0], v175, unsafe.Pointer(v172))
			if v174 == nil || C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v174), C.uchar(uint8(asTeamP(unsafe.Pointer(v172)).IDVal))) == 0 {
				v176 = 1
			}
		} else {
			v177 := g304aLoadStr("CTF_Tie", 4083)
			g304a_swprintf0(&v398[0], v177)
		}
		C.nox_wcscat(&v393[0], &v398[0])
		C.sub_435700(&v393[0], v176)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 88: // MSG_REPORT_DEATHMATCH_WINNER
		msg := unsafe.Slice((*byte)(dp), 8)
		v150 := C.int(1)
		v389, free389 := newMessageText()
		defer free389()
		v392, free392 := newMessageText()
		defer free392()
		v391, free391 := newMessageText()
		defer free391()
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if int32(binary.LittleEndian.Uint32(msg[4:])) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		if msg[3] == 1 {
			v151 := g304aLoadStr("TimeLimitReached", 3823)
			g304a_swprintf0(&v391[0], v151)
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
		if binary.LittleEndian.Uint16(msg[1:]) != 0 {
			v372 = C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		}
		v153 := uint32(v372)
		v154 := C.nox_common_playerInfoGetByID_417040(C.int(v372))
		if !bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
			if binary.LittleEndian.Uint16(msg[1:]) != 0 {
				if v154 != nil {
					p154 := unsafe.Pointer(v154)
					if msg[3] == 0 {
						C.sub_4947E0(C.int(uintptr(p154)))
					}
					if v153 != uint32(C.nox_player_netCode_85319C) {
						v159 := g304aLoadStr("DM_Loss", 3899)
						g304a_swprintf1(&v389[0], v159, unsafe.Pointer(&(*server.Player)(p154).NameFinal[0]))
						v150 = 1
					} else if !AsPlayerP(p154).Info().IsFemale() {
						v314 := g304aLoadStr("DM_MaleVictory", 3905)
						g304a_swprintf0(&v389[0], v314)
						v150 = 0
					} else {
						v155 := g304aLoadStr("DM_FemaleVictory", 3907)
						g304a_swprintf0(&v389[0], v155)
						v150 = 0
					}
				}
			} else {
				v155 := g304aLoadStr("DM_Tie", 3884)
				g304a_swprintf0(&v389[0], v155)
				v150 = 0
			}
		} else {
			if binary.LittleEndian.Uint16(msg[1:]) == 0 {
				v155 := g304aLoadStr("HL_Tie", 3847)
				g304a_swprintf0(&v389[0], v155)
				v150 = 0
			} else {
				v156 := g304aLoadStr("HL_Header", 3852)
				g304a_swprintf0(&v389[0], v156)
				if v153 == uint32(C.nox_player_netCode_85319C) {
					v334 := g304aLoadStr("HL_You", 3855)
					v157 := g304aLoadStr("HL_Victory", 3855)
					g304a_swprintf1(&v392[0], v157, unsafe.Pointer(v334))
					C.nox_wcscat(&v389[0], &v392[0])
					v150 = 0
				} else {
					if v154 != nil {
						p154 := unsafe.Pointer(v154)
						v158 := g304aLoadStr("HL_Victory", 3863)
						g304a_swprintf1(&v392[0], v158, unsafe.Pointer(&(*server.Player)(p154).NameFinal[0]))
						if msg[3] == 0 {
							C.sub_4947E0(C.int(uintptr(p154)))
						}
					}
					C.nox_wcscat(&v389[0], &v392[0])
					v150 = 1
				}
			}
		}
		C.nox_wcscat(&v391[0], &v389[0])
		C.sub_435700(&v391[0], v150)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 89: // MSG_REPORT_DEATHMATCH_TEAM_WINNER
		msg := unsafe.Slice((*byte)(dp), 8)
		v160 := C.nox_xxx_getTeamByID_418AB0(C.int(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if int32(binary.LittleEndian.Uint32(msg[4:])) <= int32(C.dword_5d4594_1200804) {
			return 8, true
		}
		v394, free394 := newMessageText()
		defer free394()
		v390, free390 := newMessageText()
		defer free390()
		v388, free388 := newMessageText()
		defer free388()
		v396, free396 := newMessageText()
		defer free396()
		if msg[3] == 1 {
			v161 := g304aLoadStr("TimeLimitReached", 3945)
			g304a_swprintf0(&v394[0], v161)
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
				g304a_swprintf0(&v390[0], v163)
				v164 = 0
			} else {
				v165 := g304aLoadStr("HL_Header", 3969)
				g304a_swprintf0(&v390[0], v165)
				if v162 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v162), C.uchar(uint8(asTeamP(unsafe.Pointer(v160)).IDVal))) != 0 {
					v335 := g304aLoadStr("HL_YourTeam", 3973)
					v166 := g304aLoadStr("HL_Victory", 3973)
					g304a_swprintf1(&v388[0], v166, unsafe.Pointer(v335))
					C.nox_wcscat(&v390[0], &v388[0])
					v164 = 0
				} else {
					v336 := g304aLoadStr("Team", 3980)
					v167 := g304aLoadStr("HL_Victory", 3980)
					g304a_swprintf1(&v388[0], v167, unsafe.Pointer(v336))
					g304a_swprintf1(&v396[0], &v388[0], unsafe.Pointer(v160))
					C.nox_wcscat(&v390[0], &v396[0])
					v164 = 1
				}
				if msg[3] == 0 {
					C.sub_4948B0(C.int(uintptr(unsafe.Pointer(v160))))
				}
			}
		} else {
			if v160 == nil {
				v168 := g304aLoadStr("DM_Tie", 3999)
				g304a_swprintf0(&v390[0], v168)
				v164 = 0
			} else {
				if v162 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v162), C.uchar(uint8(asTeamP(unsafe.Pointer(v160)).IDVal))) != 0 {
					v169 := g304aLoadStr("DM_TeamVictory", 4006)
					g304a_swprintf0(&v390[0], v169)
					v164 = 0
				} else {
					v170 := g304aLoadStr("Team", 4011)
					g304a_swprintf1(&v388[0], v170, unsafe.Pointer(v160))
					v171 := g304aLoadStr("DM_Loss", 4012)
					g304a_swprintf1(&v390[0], v171, unsafe.Pointer(v388))
					v164 = 1
				}
				if msg[3] == 0 {
					C.sub_4948B0(C.int(uintptr(unsafe.Pointer(v160))))
				}
			}
		}
		C.nox_wcscat(&v394[0], &v390[0])
		C.sub_435700(&v394[0], v164)
		C.nox_xxx_guiServerOptionsHide_4597E0(0)
		return 8, true

	case 90: // MSG_REPORT_ENCHANTMENT
		msg := unsafe.Slice((*byte)(dp), 7)
		v133 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v133))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v133))
		}
		if v5 == nil {
			return 7, true
		}
		v134 := unsafe.Pointer(v5)
		v135 := bool(C.nox_client_drawable_testBuff_4356C0(v5, 15))
		AsDrawableP(v134).Buffs = binary.LittleEndian.Uint32(msg[3:])
		if uint32(uintptr(v134)) == memmap.Uint32(0x852978, 8) {
			C.sub_467410(C.int(binary.LittleEndian.Uint32(msg[3:])))
		}
		if !v135 || bool(C.nox_client_drawable_testBuff_4356C0(v5, 15)) ||
			(uint32(uintptr(v134)) == memmap.Uint32(0x852978, 8) && (uint8(C.sub_467430())&8) != 0) {
			return 7, true
		}
		v136 := C.nox_get_thing(C.int(AsDrawableP(v134).TypeIDVal))
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(v134)+136), v136.light_intensity)
		return 7, true

	case 91: // MSG_REPORT_ITEM_ENCHANTMENT
		msg := unsafe.Slice((*byte)(dp), 2)
		if C.nox_client_isConnected_43C700() != 0 {
			v130 := (uint8(C.sub_467430()) >> 3) & 1
			C.sub_467420(C.char(msg[1]))
			dr := memmap.Uint32(0x852978, 8)
			if v130 == 1 && (uint8(C.sub_467430())&8) == 0 && dr != 0 &&
				!bool(C.nox_client_drawable_testBuff_4356C0((*C.nox_drawable)(intPtr(C.int(dr))), 15)) {
				v131 := C.nox_get_thing(C.int(AsDrawableP(intPtr(C.int(dr))).TypeIDVal))
				C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(dr+136), v131.light_intensity)
			}
		}
		return 2, true

	case 92: // MSG_REPORT_LIGHT_COLOR
		msg := unsafe.Slice((*byte)(dp), 6)
		v89 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 6, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v89))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v89))
		}
		if v5 != nil {
			C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&asDrawable(v5).LightFlags)), C.int(msg[3]), C.int(msg[4]), C.int(msg[5]))
		}
		return 6, true

	case 93: // MSG_REPORT_LIGHT_INTENSITY
		msg := unsafe.Slice((*byte)(dp), 7)
		v85 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v85))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v85))
		}
		if v5 != nil {
			C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(unsafe.Pointer(v5))+136), C.float(math.Float32frombits(binary.LittleEndian.Uint32(msg[3:]))))
		}
		return 7, true

	case 94: // MSG_REPORT_Z_PLUS
		msg := unsafe.Slice((*byte)(dp), 4)
		v179 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v179))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v179))
			}
			if v5 != nil {
				AsDrawableP(unsafe.Pointer(v5)).ZVal = uint16(msg[3])
			}
		}
		return 4, true

	case 95: // MSG_REPORT_Z_MINUS
		msg := unsafe.Slice((*byte)(dp), 4)
		v181 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v181))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v181))
			}
			if v5 != nil {
				AsDrawableP(unsafe.Pointer(v5)).ZVal = uint16(-int16(msg[3]))
			}
		}
		return 4, true

	case 96: // MSG_REPORT_EQUIP
		msg := unsafe.Slice((*byte)(dp), 3)
		v121 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			C.sub_462040(C.int(v121))
		}
		return 3, true

	case 97: // MSG_REPORT_DEQUIP
		msg := unsafe.Slice((*byte)(dp), 3)
		v123 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			C.sub_4624D0(C.int(v123))
		}
		return 3, true

	case 100: // MSG_REPORT_CHARGES
		msg := unsafe.Slice((*byte)(dp), 5)
		v183 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467930(C.int(v183), C.int(msg[3]), C.int(msg[4]))
		}
		return 5, true

	case 101: // MSG_REPORT_X_STATUS
		msg := unsafe.Slice((*byte)(dp), 7)
		v72 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v72))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v72))
			}
			if v5 != nil {
				v73 := unsafe.Pointer(v5)
				v74 := AsDrawableP(v73).Flags70Val
				AsDrawableP(v73).Flags70Val = binary.LittleEndian.Uint32(msg[3:])
				if (uint32(AsDrawableP(v73).ObjClass) & 0x20000) != 0 {
					if (v74&0x400) == 0 && (AsDrawableP(v73).Flags70Val&0x400) == 1024 {
						C.sub_4BC720(C.int(uintptr(v73)))
					}
					if (AsDrawableP(v73).Flags70Val & 0x800) != 0 {
						AsDrawableP(v73).ObjClass = object.Class(uint32(AsDrawableP(v73).ObjClass) & 0xFFF7FFFF)
						AsDrawableP(v73).ObjFlags = object.Flags(uint32(AsDrawableP(v73).ObjFlags) & 0xDFFFFFFF)
					}
				}
			}
		}
		return 7, true

	case 102: // MSG_REPORT_PLAYER_STATUS
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 && memmap.Uint32(0x852978, 8) != 0 {
			AsDrawableP(intPtr(C.int(memmap.Uint32(0x852978, 8)))).ObjFlags = object.Flags(binary.LittleEndian.Uint32(msg[1:]))
		}
		return 5, true

	case 103: // MSG_REPORT_MODIFIER
		msg := unsafe.Slice((*byte)(dp), 7)
		v78 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
			}
			var v5 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v78))
			} else {
				v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v78))
			}
			if v5 != nil {
				v5p := unsafe.Pointer(v5)
				for i := 0; i < 4; i++ {
					teamBaseData(AsDrawableP(v5p)).Modifiers[i] = uint32(uintptr(C.nox_xxx_modifGetDescById_413330(C.int(msg[3+i]))))
				}
				drawableEffectWords(v5p)[8] = 0xFFFF
				drawableEffectWords(v5p)[9] = 0xFFFF
			}
		}
		return 7, true

	case 104: // MSG_REPORT_STAT_MODIFIER
		msg := unsafe.Slice((*byte)(dp), 8)
		v83 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 8, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if uint32(v83) == uint32(C.nox_player_netCode_85319C) {
			C.sub_467470(C.int(msg[7]), C.float(math.Float32frombits(binary.LittleEndian.Uint32(msg[3:]))))
		}
		return 8, true

	case 105: // MSG_REPORT_NPC
		msg := unsafe.Slice((*byte)(dp), 21)
		if C.nox_client_isConnected_43C700() != 0 {
			raw := binary.LittleEndian.Uint16(msg[1:])
			v285 := raw & 0x7FFF
			binary.LittleEndian.PutUint16(msg[1:], v285)
			v287 := uint32(raw >> 15)
			v288 := unsafe.Pointer(C.nox_npc_by_id(C.int(v285)))
			if v288 != nil {
				C.nox_init_npc(v288, C.int(binary.LittleEndian.Uint16(msg[1:])))
			} else {
				v288 = C.nox_new_npc(C.int(binary.LittleEndian.Uint16(msg[1:])))
			}
			if v288 != nil {
				for idx := 0; idx < 6; idx++ {
					off := 3 + idx*3
					col := C.nox_color_rgb_4344A0(C.int(msg[off]), C.int(msg[off+1]), C.int(msg[off+2]))
					(*server.NPC)(v288).Color8[idx] = uint32(col)
				}
				(*server.NPC)(v288).Field1312 = v287
			}
		}
		return 21, true

	case 106: // MSG_REPORT_CLIENT_STATUS
		msg := unsafe.Slice((*byte)(dp), 7)
		v119 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[1:])))
		if v119 == nil {
			return 7, true
		}
		p119 := unsafe.Pointer(v119)
		if !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			C.nox_xxx_playerUnsetStatus_417530(v119, 1059)
			C.nox_xxx_netNeedTimestampStatus_4174F0(v119, C.int(binary.LittleEndian.Uint32(msg[3:])&0x423))
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) ||
			uint32(binary.LittleEndian.Uint16(msg[1:])) != uint32(C.nox_player_netCode_85319C) {
			return 7, true
		}
		C.nox_client_onClientStatusA(C.int(int8(uint8(AsPlayerP(p119).Field3680))))
		C.sub_470C40(C.int((AsPlayerP(p119).Field3680 >> 10) & 1))
		return 7, true

	case 107: // MSG_REPORT_ANIMATION_FRAME
		msg := unsafe.Slice((*byte)(dp), 7)
		v70 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7, true
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v70))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v70))
		}
		if v5 != nil {
			C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(v5))), C.int(binary.LittleEndian.Uint32(msg[3:])))
		}
		return 7, true

	case 108: // MSG_REPORT_ACQUIRE_CREATURE
		msg := unsafe.Slice((*byte)(dp), 5)
		v185 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 5, true
		}
		raw := binary.LittleEndian.Uint16(msg[3:])
		v186 := raw & 0x7FFF
		binary.LittleEndian.PutUint16(msg[3:], v186)
		C.nox_xxx_cliSummonCreat_4C2E50(C.int(binary.LittleEndian.Uint16(msg[1:])), C.int(v186), C.int(raw&0x8000))
		var v188 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v188 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v185))
		} else {
			v188 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v185))
		}
		if v188 == nil {
			v188 = C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(v185), 0, 0)
		}
		if v188 != nil {
			C.sub_459DD0(v188, 1)
		}
		C.sub_495060(C.int(binary.LittleEndian.Uint16(msg[1:])), 0, 0)
		return 5, true

	case 109: // MSG_REPORT_LOSE_CREATURE
		msg := unsafe.Slice((*byte)(dp), 3)
		v190 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3, true
		}
		raw := binary.LittleEndian.Uint16(msg[1:])
		v191 := raw & 0x7FFF
		binary.LittleEndian.PutUint16(msg[1:], v191)
		C.nox_xxx_cliSummonOnDieOrBanish_4C3140(C.int(v191), unsafe.Pointer(uintptr(raw&0x8000))) //pointeraudit:ignore The second C argument carries the high bit of the network code.
		C.sub_4950C0(C.int(binary.LittleEndian.Uint16(msg[1:])))
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v190))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v190))
		}
		if v5 != nil {
			C.nox_xxx_cliRemoveHealthbar_459E30(v5, 1)
		}
		return 3, true

	case 110: // MSG_REPORT_EXPERIENCE
		msg := unsafe.Slice((*byte)(dp), 5)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_467440(C.int(binary.LittleEndian.Uint32(msg[1:])))
		}
		return 5, true

	case 111: // MSG_REPORT_SPELL_AWARD
		msg := unsafe.Slice((*byte)(dp), 4)
		if C.nox_client_isConnected_43C700() != 0 {
			v139 := C.int(0)
			if (msg[3] & 0x80) != 0 {
				v139 = 1
			}
			C.nox_xxx_netSpellRewardCli_45CFE0(C.int(msg[1]), C.int(msg[2]), C.int(msg[3]&0x7F), v139)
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

// The count in the team packet is one byte, leaving room for the terminator.
type messageText [256]C.wchar2_t

func newMessageText() (*messageText, func()) { return alloc.New(messageText{}) }

func (dst *messageText) setTeamName(src []byte) {
	n := len(src) / 2
	for i := 0; i < n; i++ {
		dst[i] = C.wchar2_t(binary.LittleEndian.Uint16(src[2*i:]))
	}
	dst[n] = 0
}
