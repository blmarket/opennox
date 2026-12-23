package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME3_3.h"
#include "GAME5_2.h"
#include "client__draw__fx.h"
#include "client__gui__gui_ctf.h"
#include "client__gui__guibrief.h"
#include "client__gui__guiggovr.h"
#include "client__gui__guiinv.h"
#include "client__gui__guijourn.h"
#include "client__gui__guimsg.h"
#include "client__gui__guishop.h"
#include "client__gui__guitrade.h"
#include "client__shell__noxworld.h"
#include "common__magic__speltree.h"
#include "common__strman.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t nox_client_gui_flag_1556112;
extern unsigned int nox_player_netCode_85319C;

void sub_456140(unsigned char a1);
void sub_41CC00(char* s);
void nox_npc_set_328(int id, int a2);

static wchar2_t* g304c_loadstr(const char* id, int line) {
	return nox_strman_loadString_40F1D0((char*)id, 0, "C:\\NoxPost\\src\\Client\\Network\\cdecode.c", line);
}
static int g304c_get_tt(const char* name) {
	return nox_xxx_getTTByNameSpriteMB_44CFC0((char*)name);
}
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerView304c struct {
	_         [2148]byte
	Latency   uint16
	_         [2666]byte
	Field4816 uint8
	_         [3]byte
	Field4820 uint32
	Field4824 uint8
	Field4825 uint8
}

var (
	_ = [1]struct{}{}[2148-unsafe.Offsetof(playerView304c{}.Latency)]
	_ = [1]struct{}{}[4816-unsafe.Offsetof(playerView304c{}.Field4816)]
	_ = [1]struct{}{}[4820-unsafe.Offsetof(playerView304c{}.Field4820)]
	_ = [1]struct{}{}[4824-unsafe.Offsetof(playerView304c{}.Field4824)]
	_ = [1]struct{}{}[4825-unsafe.Offsetof(playerView304c{}.Field4825)]
)

func g304cLoadStr(id string, line C.int) *C.wchar2_t {
	cs, freeCs := alloc.CString(id)
	defer freeCs()
	return C.g304c_loadstr((*C.char)(unsafe.Pointer(cs)), line)
}

func g304cGetTT(name string) uint32 {
	cs, freeCs := alloc.CString(name)
	defer freeCs()
	return uint32(C.g304c_get_tt((*C.char)(unsafe.Pointer(cs))))
}

//export nox_xxx_netOnPacketRecvCli_48EA70_switch
func nox_xxx_netOnPacketRecvCli_48EA70_switch(a1 C.int, op C.int, data *C.uchar, sz C.int) C.int {
	if res, ok := cdecodePartA(a1, op, data, sz); ok {
		return res
	}
	if res, ok := cdecodePartB(a1, op, data, sz); ok {
		return res
	}
	dp := unsafe.Pointer(data)
	switch op {
	case 0xC5: // MSG_KICK_NOTIFICATION
		C.sub_43B6E0()
		return 1

	case 0xC6: // MSG_TIMEOUT_NOTIFICATION
		C.sub_43B750()
		return 1

	case 0xC9: // MSG_SERVER_QUIT_ACK
		msg := unsafe.Slice((*byte)(dp), 14)
		switch msg[1] {
		case 1:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_4C1590()
			}
			return 2
		case 2:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_479280()
			}
			return 2
		case 3:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_4C1BC0(C.int(uintptr(dp)))
			}
			return 3
		case 4:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_tradeClientAddItem_4C1790(C.int(uintptr(dp)))
			}
			return 15
		case 5:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_4C15D0(C.int(uintptr(dp)))
			}
			return 4
		case 6:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_4C1B50(C.int(uintptr(dp)))
			}
			return 14
		case 7:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_prepareP2PTrade_4C1BF0()
			}
			return 2
		case 8:
			if C.nox_client_isConnected_43C700() != 0 {
				pkt := unsafe.Slice((*byte)(dp), 18)
				C.sub_479300(C.int(binary.LittleEndian.Uint16(msg[2:])), C.int(binary.LittleEndian.Uint16(msg[4:])), C.int(binary.LittleEndian.Uint32(msg[6:])), C.short(binary.LittleEndian.Uint32(msg[10:])), C.int(uintptr(unsafe.Pointer(&pkt[14]))))
			}
			return 18
		case 9:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_479480(C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 4
		case 0xC:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_netP2PStartTrade_4C1320(C.int(uintptr(dp)))
			}
			return 52
		case 0xD:
			if C.nox_client_isConnected_43C700() != 0 {
				pkt := unsafe.Slice((*byte)(dp), 86)
				C.nox_xxx_cliStartShopDlg_478FD0((*C.wchar2_t)(unsafe.Pointer(&pkt[4])), (*C.char)(unsafe.Pointer(&pkt[54])), C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 86
		case 0x1B:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_479520(C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 4
		case 0x1D:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_4795E0(C.int(binary.LittleEndian.Uint16(msg[2:])), C.int(binary.LittleEndian.Uint32(msg[4:])))
			}
			return 8
		case 0x1F:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_479740(C.int(binary.LittleEndian.Uint16(msg[2:])), C.uint(binary.LittleEndian.Uint32(msg[4:])))
			}
			return 8
		default:
			return -1
		}

	case 0xCA: // MSG_CHAT_KILL
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			if int16(binary.LittleEndian.Uint16(msg[1:])) == -8531 {
				C.sub_48E940()
			} else {
				C.sub_48E8E0(C.int(binary.LittleEndian.Uint16(msg[1:])))
			}
		}
		return 3

	case 0xCB: // MSG_MESSAGES_KILL
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_445450()
		}
		return 1

	case 0xCC: // MSG_SEQ_IMPORTANT
		msg := unsafe.Slice((*byte)(dp), 4)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_48D5A0(C.int(uintptr(dp)))
		}
		return C.int(msg[3]) + 4

	case 0xCD: // MSG_REPORT_ABILITY_AWARD
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			v87 := int8(msg[2])
			v86 := uintptr(0)
			if v87 < 0 {
				v86 = 1
			}
			C.nox_xxx_netAbilityRewardCli_4611E0(C.int(msg[1]), C.int(msg[2]&0x7F), (*C.char)(unsafe.Pointer(v86)))
		}
		return 3

	case 0xCE: // MSG_REPORT_ABILITY_STATE
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_461090(C.int(msg[1]), C.int(msg[2]))
		}
		return 3

	case 0xCF: // MSG_REPORT_ACTIVE_ABILITIES
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_461120(C.int(msg[1]), C.int(msg[2]))
		}
		return 3

	case 0xD1: // MSG_REPORT_GUIDE_AWARD
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_xxx_netGuideRewardCli_45D140(C.int(msg[1]), C.int(msg[2]&0x7F))
		}
		return 3

	case 0xD2: // MSG_INTERESTING_ID
		msg := unsafe.Slice((*byte)(dp), 7)
		v282 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7
		}
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v283 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v283))
		} else {
			v284 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v284))
		}
		if msg[5] == 1 {
			if v5 == nil {
				v5 = C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(v282), 0, 0)
			}
			if v5 != nil {
				C.sub_459DD0(v5, C.uchar(msg[6]))
			}
		} else if v5 != nil {
			C.nox_xxx_cliRemoveHealthbar_459E30(v5, C.uchar(msg[6]))
		}
		return 7

	case 0xD3: // MSG_TIMER_STATUS
		msg := unsafe.Slice((*byte)(dp), 13)
		if C.nox_client_isConnected_43C700() == 0 {
			return 13
		}
		if uint32(C.gameFrame())-binary.LittleEndian.Uint32(msg[9:]) >= 0x1E {
			request, freeB := newTimerRequest()
			defer freeB()
			C.nox_xxx_netClientSend2_4E53C0(31, unsafe.Pointer(request), 1, 0, 1)
			return 13
		}
		if binary.LittleEndian.Uint32(msg[1:]) != 0 {
			C.sub_40A1F0(1)
			C.sub_40A310(C.int(binary.LittleEndian.Uint32(msg[5:])))
		} else {
			C.sub_40A1F0(0)
		}
		return 13

	case 0xD5: // MSG_JOURNAL_MSG
		msg := unsafe.Slice((*byte)(dp), 68)
		v296 := C.dword_8531A0_2576
		switch msg[1] {
		case 1:
			if C.nox_client_isConnected_43C700() != 0 {
				if v296 != 0 {
					C.nox_xxx_journalEntryAdd_427490((*C.nox_playerInfo)(intPtr(C.int(v296))), (*C.char)(unsafe.Pointer(&msg[2])), C.short(binary.LittleEndian.Uint16(msg[66:])))
				}
				C.nox_xxx_cliBuildJournalString_469BC0()
			}
			return 68
		case 2:
			if C.nox_client_isConnected_43C700() != 0 {
				if v296 != 0 {
					C.nox_xxx_journalEntryRemove_427590((*C.nox_playerInfo)(intPtr(C.int(v296))), (*C.char)(unsafe.Pointer(&msg[2])))
				}
				C.nox_xxx_cliBuildJournalString_469BC0()
			}
			return 68
		case 3:
			if C.nox_client_isConnected_43C700() != 0 && v296 != 0 {
				C.nox_xxx_journalUpdateEntry_4276B0((*C.nox_playerInfo)(intPtr(C.int(v296))), (*C.char)(unsafe.Pointer(&msg[2])), C.short(binary.LittleEndian.Uint16(msg[66:])))
			}
			return 68
		}
		return -1

	case 0xD6: // MSG_CHAPTER_END
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.nox_client_lockScreenBriefing_450160(C.int(msg[1]), C.int(msg[2]), 0)
		}
		return 3

	case 0xD7: // MSG_REPORT_ALL_LATENCY
		msg := unsafe.Slice((*byte)(dp), 5)
		v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[1:])))
		if v5 != nil {
			(*playerView304c)(unsafe.Pointer(v5)).Latency = binary.LittleEndian.Uint16(msg[3:])
		}
		return 5

	case 0xD8: // MSG_REPORT_FLAG_STATUS
		msg := unsafe.Slice((*byte)(dp), 6)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_455D80(C.uchar(msg[2]), C.char(msg[1]))
			C.sub_4705F0(C.char(msg[1]), C.char(msg[3]), C.short(binary.LittleEndian.Uint16(msg[4:])))
		}
		return 6

	case 0xD9: // MSG_REPORT_BALL_STATUS
		msg := unsafe.Slice((*byte)(dp), 4)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_456140(C.uchar(msg[1]))
			C.sub_470650(C.char(msg[1]), C.short(binary.LittleEndian.Uint16(msg[2:])))
		}
		return 4

	case 0xDA: // MSG_REPORT_OBJECT_POISON
		msg := unsafe.Slice((*byte)(dp), 4)
		v138 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			if C.nox_xxx_unitSpriteCheckAlly_4951F0(C.int(v138)) != 0 {
				C.sub_4950F0(C.int(v138), C.char(msg[3]))
			}
			C.nox_npc_set_328(C.int(v138), C.int(msg[3]))
		}
		return 4

	case 0xDB: // MSG_REPORT_MONITOR_CREATURE
		msg := unsafe.Slice((*byte)(dp), 5)
		v194 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() != 0 {
			var v195 *C.nox_drawable
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
				v195 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v194))
			} else {
				v195 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v194))
			}
			if v195 == nil {
				v195 = C.nox_xxx_spriteCreate_48E970(C.int(binary.LittleEndian.Uint16(msg[3:])), C.ushort(v194), 0, 0)
			}
			if v195 != nil {
				C.sub_459DD0(v195, 1)
			}
			C.sub_495060(C.int(v194), 0, 0)
		}
		return 5

	case 0xDC: // MSG_REPORT_UNMONITOR_CREATURE
		msg := unsafe.Slice((*byte)(dp), 3)
		v197 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 3
		}
		C.sub_4950C0(C.int(binary.LittleEndian.Uint16(msg[1:])))
		var v5 *C.nox_drawable
		if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			v5 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v197))
		} else {
			v5 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v197))
		}
		if v5 != nil {
			C.nox_xxx_cliRemoveHealthbar_459E30(v5, 1)
		}
		return 3

	case 0xDD: // MSG_REPORT_TOTAL_HEALTH
		msg := unsafe.Slice((*byte)(dp), 7)
		v91 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if uint32(v91) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_cliSetTotalHealth_470C80(C.int(binary.LittleEndian.Uint16(msg[3:])), C.int(binary.LittleEndian.Uint16(msg[5:])))
		} else if C.nox_xxx_unitSpriteCheckAlly_4951F0(C.int(binary.LittleEndian.Uint16(msg[1:]))) != 0 {
			C.sub_495120(C.int(binary.LittleEndian.Uint16(msg[1:])), C.short(binary.LittleEndian.Uint16(msg[3:])), C.short(binary.LittleEndian.Uint16(msg[5:])))
		}
		return 7

	case 0xDE: // MSG_REPORT_TOTAL_MANA
		msg := unsafe.Slice((*byte)(dp), 7)
		v95 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if C.nox_client_isConnected_43C700() == 0 {
			return 7
		}
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if uint32(v95) == uint32(C.nox_player_netCode_85319C) {
			C.nox_xxx_cliSetManaAndMax_470CE0(C.int(binary.LittleEndian.Uint16(msg[3:])), C.int(binary.LittleEndian.Uint16(msg[5:])))
		}
		return 7

	case 0xDF: // MSG_REPORT_SPELL_STAT
		msg := unsafe.Slice((*byte)(dp), 6)
		C.sub_460EB0(C.int(binary.LittleEndian.Uint32(msg[1:])), C.char(msg[5]))
		return 6

	case 0xE0: // MSG_REPORT_SECONDARY_WEAPON
		msg := unsafe.Slice((*byte)(dp), 4)
		v292 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		if binary.LittleEndian.Uint16(msg[1:]) != 0 {
			C.sub_467750(C.int(v292), C.char(msg[3]))
		} else {
			C.sub_467750(0, C.char(msg[3]))
		}
		return 4

	case 0xE1: // MSG_REPORT_LAST_QUIVER
		msg := unsafe.Slice((*byte)(dp), 3)
		v293 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		C.sub_467740(C.int(v293))
		return 3

	case 0xE2: // MSG_INFO_BOOK_DATA
		msg := unsafe.Slice((*byte)(dp), 4)
		v295 := C.nox_xxx_netClearHighBit_578B30(C.short(binary.LittleEndian.Uint16(msg[1:])))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:])))
		}
		v5 := intPtr(C.sub_478080(C.int(v295)))
		if v5 == nil {
			v5 = intPtr(C.sub_4676D0(C.int(v295)))
		}
		if v5 == nil {
			if C.nox_xxx_netTestHighBit_578B70(C.uint(binary.LittleEndian.Uint16(msg[1:]))) == 0 {
				v5 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v295)))
			} else {
				v5 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v295)))
			}
		}
		if v5 != nil {
			AsDrawableP(v5).UnionEffect().Field_108 = uint32(msg[3])
		}
		return 4

	case 0xE5: // MSG_MUSIC_EVENT
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_43D9B0(C.int(msg[1]), C.int(msg[2]))
		}
		return 3

	case 0xE6: // MSG_MUSIC_PUSH_EVENT
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_43DA80()
		}
		return 3

	case 0xE7: // MSG_MUSIC_POP_EVENT
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_43DAD0()
		}
		return 3

	case 0xE8: // MSG_PLAYER_DIED
		msg := unsafe.Slice((*byte)(dp), 3)
		if C.nox_client_isConnected_43C700() != 0 {
			v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[1:])))
			if v5 != nil {
				v111 := unsafe.Pointer(v5)
				if uint32(uintptr(v111)) == uint32(C.dword_8531A0_2576) {
					C.sub_4BFE40()
					C.sub_478000()
				}
				v112 := C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(binary.LittleEndian.Uint16(msg[1:])))
				if v112 != nil {
					C.nox_xxx_cliRemoveHealthbar_459E30(v112, 3)
				}
				if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					clearClientEquipment(AsPlayerP(v111))
				}
			}
		}
		return 3

	case 0xE9: // MSG_PLAYER_RESPAWN
		msg := unsafe.Slice((*byte)(dp), 9)
		if C.nox_client_isConnected_43C700() != 0 {
			if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
				if uint32(binary.LittleEndian.Uint16(msg[1:])) == uint32(C.nox_player_netCode_85319C) {
					C.sub_45A670(C.uint(binary.LittleEndian.Uint32(msg[3:])))
				}
			}
			if (msg[8] & 1) != 0 {
				v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[1:])))
				if v5 != nil {
					C.nox_xxx_cliPlayerRespawn_417680(C.int(uintptr(unsafe.Pointer(v5))), C.char(msg[7]))
				}
			}
		}
		return 9

	case 0xEA: // MSG_FORGET_DRAWABLES
		msg := unsafe.Slice((*byte)(dp), 5)
		if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
			C.sub_45A670(C.uint(binary.LittleEndian.Uint32(msg[1:])))
		}
		return 5

	case 0xEB: // MSG_RESET_ABILITIES
		msg := unsafe.Slice((*byte)(dp), 2)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_4610D0(C.uchar(msg[1]))
		}
		return 2

	case 0xED: // MSG_REPORT_CREATURE_CMD
		msg := unsafe.Slice((*byte)(dp), 2)
		if C.nox_client_isConnected_43C700() != 0 {
			C.sub_4C1CA0(C.int(msg[1]))
		}
		return 2

	case 0xEE: // MSG_VOTE
		msg := unsafe.Slice((*byte)(dp), 3)
		if msg[1] == 6 {
			C.sub_48D4B0(C.int(msg[2]))
			return 3
		} else if msg[1] == 7 {
			C.sub_48D4A0()
			return 2
		}
		return -1

	case 0xF0: // MSG_GAUNTLET
		msg := unsafe.Slice((*byte)(dp), 52)
		switch msg[1] {
		case 0:
			if C.nox_client_isConnected_43C700() == 1 {
				if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
					C.sub_460380()
					C.nox_xxx_cliPrepareGameplay1_460E60()
					C.sub_41CC00((*C.char)(memmap.PtrOff(0x85B3FC, 10984)))
					C.nox_xxx_plrLoad_41A480((*C.char)(memmap.PtrOff(0x85B3FC, 10984)))
				}
				C.nox_xxx_cliShowHideTubes_470AA0(1)
				C.sub_48D4A0()
				C.nox_xxx_cliPrepareGameplay2_4721D0()
				C.sub_4705B0()
			}
			return 2
		case 1:
			if C.nox_client_isConnected_43C700() == 1 {
				C.nox_xxx_clientPlaySoundSpecial_452D80(1008, 100)
				v299 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[2:])))
				if v299 != nil && !bool(C.nox_common_gameFlags_check_40A5C0(1)) {
					AsPlayerP(unsafe.Pointer(v299)).Field4792 = 1
				}
			}
			return 4
		case 2:
			if C.nox_client_isConnected_43C700() == 1 {
				C.sub_49B4B0((*C.ushort)(dp))
			}
			return 14
		case 4:
			if C.nox_client_isConnected_43C700() != 0 {
				v300 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[3:])))
				if v300 != nil {
					(*playerView304c)(unsafe.Pointer(v300)).Field4816 = msg[2]
				}
				if uint32(binary.LittleEndian.Uint16(msg[3:])) == uint32(C.nox_player_netCode_85319C) {
					C.sub_463420(C.int(msg[2]))
				}
			}
			return 5
		case 5, 6, 7, 8, 9, 0xA:
			C.nox_client_isConnected_43C700()
			return 4
		case 0xB:
			C.nox_client_isConnected_43C700()
			return 16
		case 0xC:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_clientQuestWinScreen_450770(C.int(uintptr(dp)))
			}
			C.nox_client_gui_flag_1556112 = 0
			return 90
		case 0xD:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_client_showQuestBriefing2_450980(C.int(uintptr(dp)), C.int(msg[4]&1))
			}
			C.nox_client_gui_flag_1556112 = 0
			return 69
		case 0xE:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_client_showQuestBriefing_450A30(C.int(uintptr(dp)), 1)
			}
			C.nox_client_gui_flag_1556112 = 0
			return 69
		case 0xF:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(binary.LittleEndian.Uint16(msg[2:])))
				if v5 != nil {
					drawableEffectBytes(unsafe.Pointer(v5))[0] = 0
				}
			}
			return 4
		case 0x10:
			if memmap.Uint32(0x5D4594, 1200904) == 0 {
				*memmap.PtrUint32(0x5D4594, 1200904) = g304cGetTT("GreenZap")
			}
			if C.nox_client_isConnected_43C700() != 0 {
				v301 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200904)), C.int(binary.LittleEndian.Uint16(msg[6:])), C.int(binary.LittleEndian.Uint16(msg[8:])))
				vp := unsafe.Pointer(v301)
				drawableEffectBytes(vp)[0] = 0
				binary.LittleEndian.PutUint32(drawableEffectBytes(vp)[5:], binary.LittleEndian.Uint32(msg[2:]))
				binary.LittleEndian.PutUint32(drawableEffectBytes(vp)[9:], binary.LittleEndian.Uint32(msg[6:]))
				binary.LittleEndian.PutUint32(drawableEffectBytes(vp)[1:], uint32(binary.LittleEndian.Uint16(msg[10:])))
				C.nox_xxx_spriteTransparentDecay_49B950(v301, C.int(binary.LittleEndian.Uint16(msg[10:])))
			}
			return 12
		case 0x11:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_45D320(C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 4
		case 0x12:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_clientQuestDisableAbility_45D4A0(C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 4
		case 0x13:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_45D400(C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 4
		case 0x14:
			if C.nox_client_isConnected_43C700() == 1 && C.sub_470580() == 0 {
				C.sub_4705B0()
			}
			return 2
		case 0x15:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[6:])))
				if v5 != nil {
					(*playerView304c)(unsafe.Pointer(v5)).Field4820 = binary.LittleEndian.Uint32(msg[2:])
				}
			}
			return 8
		case 0x16:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[3:])))
				if v5 != nil {
					(*playerView304c)(unsafe.Pointer(v5)).Field4824 = msg[2]
				}
			}
			return 5
		case 0x17:
			if C.nox_client_isConnected_43C700() != 0 {
				v5 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[3:])))
				if v5 != nil {
					(*playerView304c)(unsafe.Pointer(v5)).Field4825 = msg[2]
				}
			}
			return 5
		case 0x18:
			if C.nox_client_isConnected_43C700() == 1 {
				C.sub_4BFBB0((*C.uint32_t)(unsafe.Pointer(uintptr(msg[2]))))
			}
			return 3
		case 0x19:
			if memmap.Uint32(0x5D4594, 1200908) == 0 {
				*memmap.PtrUint32(0x5D4594, 1200908) = g304cGetTT("GreenSpark")
				*memmap.PtrUint32(0x5D4594, 1200912) = g304cGetTT("FireBoom")
			}
			v302 := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(memmap.Int32(0x5D4594, 1200912)), C.int(int16(binary.LittleEndian.Uint16(msg[2:]))), C.int(int16(binary.LittleEndian.Uint16(msg[4:]))))
			if v302 != nil {
				C.nox_xxx_sprite_45A110_drawable(v302)
			}
			if C.nox_client_isConnected_43C700() != 0 {
				var v380 C.int2
				v380.field_0 = C.int(int16(binary.LittleEndian.Uint16(msg[2:])))
				v380.field_4 = C.int(int16(binary.LittleEndian.Uint16(msg[4:])))
				C.sub_49A150(&v380, C.int(memmap.Int32(0x5D4594, 1200908)), C.uchar(msg[6]))
			}
			return 7
		case 0x1A:
			if C.nox_client_isConnected_43C700() != 0 {
				C.nox_xxx_makePointFxCli_499610(C.int(memmap.Int32(0x5D4594, 1200788)), 25, 500, 25, C.int(int16(binary.LittleEndian.Uint16(msg[2:]))), C.int(int16(binary.LittleEndian.Uint16(msg[4:]))))
			}
			return 6
		case 0x1C:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_41D1A0(C.int(msg[2]))
			}
			return 3
		case 0x1D:
			if C.nox_client_isConnected_43C700() != 0 {
				C.sub_465DE0(C.int(binary.LittleEndian.Uint16(msg[2:])))
			}
			return 4
		case 0x1E:
			v303 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[3:])))
			if C.nox_client_isConnected_43C700() != 0 && v303 != nil {
				p303 := unsafe.Pointer(v303)
				v405, free405 := newMessageText()
				defer free405()
				if uint32(uintptr(p303)) == uint32(C.dword_8531A0_2576) {
					v348 := C.nox_xxx_spellTitle_424930(C.int(msg[2]))
					v304 := g304cLoadStr("plyrspel.c:AwardSpell", 8112)
					g304c_swprintf1(&v405[0], v304, unsafe.Pointer(v348))
				} else {
					v349 := C.nox_xxx_spellTitle_424930(C.int(msg[2]))
					v305 := g304cLoadStr("plyrspel.c:AwardSpellToOther", 8115)
					g304c_swprintf2(&v405[0], v305, unsafe.Pointer(&(*server.Player)(p303).NameFinal[0]), unsafe.Pointer(v349))
				}
				C.nox_xxx_printCentered_445490(&v405[0])
			}
			return 5
		case 0x1F:
			v306 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[3:])))
			if C.nox_client_isConnected_43C700() != 0 && v306 != nil {
				p306 := unsafe.Pointer(v306)
				v403, free403 := newMessageText()
				defer free403()
				if uint32(uintptr(p306)) == uint32(C.dword_8531A0_2576) {
					v350 := C.nox_xxx_guiCreatureGetName_427240(C.int(msg[2]))
					v307 := g304cLoadStr("PlyrGide.c:AwardGuide", 8145)
					g304c_swprintf1(&v403[0], v307, intPtr(v350))
				} else {
					v351 := C.nox_xxx_guiCreatureGetName_427240(C.int(msg[2]))
					v308 := g304cLoadStr("PlyrGide.c:AwardGuideToOther", 8148)
					g304c_swprintf2(&v403[0], v308, unsafe.Pointer(&(*server.Player)(p306).NameFinal[0]), intPtr(v351))
				}
				C.nox_xxx_printCentered_445490(&v403[0])
			}
			return 5
		case 0x20:
			v309 := C.nox_common_playerInfoGetByID_417040(C.int(binary.LittleEndian.Uint16(msg[3:])))
			if C.nox_client_isConnected_43C700() != 0 && v309 != nil {
				p309 := unsafe.Pointer(v309)
				v404, free404 := newMessageText()
				defer free404()
				if uint32(uintptr(p309)) == uint32(C.dword_8531A0_2576) {
					v352 := C.nox_xxx_abilityGetName_0_425260(C.int(msg[2]))
					v310 := g304cLoadStr("ComAblty.c:AwardAbility", 8178)
					g304c_swprintf1(&v404[0], v310, unsafe.Pointer(v352))
				} else {
					v353 := C.nox_xxx_abilityGetName_0_425260(C.int(msg[2]))
					v311 := g304cLoadStr("ComAblty.c:AwardAbilityToOther", 8181)
					g304c_swprintf2(&v404[0], v311, unsafe.Pointer(&(*server.Player)(p309).NameFinal[0]), unsafe.Pointer(v353))
				}
				C.nox_xxx_printCentered_445490(&v404[0])
			}
			return 5
		case 0x21:
			if C.nox_client_isConnected_43C700() != 0 {
				v383 := [5]unsafe.Pointer{
					memmap.PtrOff(0x587000, 160948),
					memmap.PtrOff(0x587000, 160988),
					memmap.PtrOff(0x587000, 161028),
					memmap.PtrOff(0x587000, 161068),
					memmap.PtrOff(0x587000, 161112),
				}
				v354 := C.g304c_loadstr((*C.char)(v383[msg[51]]), 8217)
				v312 := C.g304c_loadstr((*C.char)(unsafe.Pointer(&msg[2])), 8216)
				v402, free402 := newMessageText()
				defer free402()
				g304c_swprintf1(&v402[0], v312, unsafe.Pointer(v354))
				C.nox_xxx_printCentered_445490(&v402[0])
			}
			return 52
		default:
			return -1
		}
	default:
		return -1
	}
}

func g304c_swprintf1(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1))
}

func g304c_swprintf2(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer, a2 unsafe.Pointer) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1, a2))
}
