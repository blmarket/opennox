package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "MixPatch.h"
#include "client/audio/ail/compat_mss.h"
#include "client__draw__fx.h"
#include "client__gui__guimsg.h"
#include "client__gui__guiquit.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "common__strman.h"
#include "input_common.h"
#include "server__system__trade.h"

void nox_client_gui_set_flag_815132(int v);
char* nox_client_getChatMap_49FF40(short* a1);
void nox_client_drawResetPoints_49F5A0();

extern uint32_t dword_5d4594_816412;
extern uint32_t dword_5d4594_825736;
extern uint32_t dword_5d4594_826028;
extern uint32_t dword_5d4594_826032;
extern nox_window* nox_wnd_quitMenu_825760;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_black_2650656;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t dword_5d4594_1046852;
extern uint32_t dword_5d4594_1046652;
extern uint32_t dword_5d4594_1047524;
extern uint32_t dword_5d4594_1046944;
extern uint32_t dword_5d4594_1046648;
extern uint32_t dword_5d4594_1046640;
extern uint32_t dword_8531A0_2576;
extern float2 obj_5d4594_1046620;
extern uint32_t dword_5d4594_1046932;
extern uint32_t dword_5d4594_1046948;
extern uint32_t dword_5d4594_1046636;
extern uint32_t dword_5d4594_1046928;
extern uint32_t dword_5d4594_1047512;
extern uint32_t dword_5d4594_1046656;
extern uint32_t dword_5d4594_1046924;
extern uint32_t dword_5d4594_1047520;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132132;
extern uint32_t dword_5d4594_1046936;
extern uint32_t dword_5d4594_1046872;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1046868;

extern uint32_t dword_5d4594_1316452;
extern uint32_t dword_5d4594_1316448;
extern uint32_t dword_5d4594_1316456;
extern uint32_t nox_xxx_lightningSteps_587000_178216;
extern uint32_t dword_5d4594_1316484;
extern uint32_t dword_5d4594_1316472;
extern uint32_t dword_5d4594_1316436;
extern uint32_t dword_5d4594_1316476;
extern uint32_t dword_5d4594_1316492;

static int nox_go_window_call_94_284(int w, int a2, int a3, int a4) {
	return nox_window_call_field_94(w, a2, a3, a4);
}
static int nox_go_call_fn_u32_284(uint32_t fn, uint32_t arg) {
	return (*(int (**)(uint32_t))(uintptr_t)fn)(arg);
}
static void nox_go_call_vfn_int_284(uint32_t fn, int arg) {
	(*(void (**)(int))(uintptr_t)fn)(arg);
}
static void nox_go_call_collide_284(uint32_t fn, int a, int b, uint32_t c) {
	((void (*)(int, int, uint32_t))(uintptr_t)fn)(a, b, c);
}
*/
import "C"
import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func loadStr284(key, file string, line int) *C.wchar2_t {
	ck, freeK := alloc.CString(key)
	defer freeK()
	cf, freeF := alloc.CString(file)
	defer freeF()
	return C.nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(ck)), nil, (*C.char)(unsafe.Pointer(cf)), C.int(line))
}

// ============================================================
// GAME1_3.c
// ============================================================

//export nox_client_xxx_switchChatMap_43B510
func nox_client_xxx_switchChatMap_43B510() {
	C.nox_client_gui_set_flag_815132(0)
	C.nox_xxx_setGameFlags_40A4D0(5)
	C.nox_xxx_setMouseBounds_430A70(0, C.nox_win_width-1, 0, C.nox_win_height-1)
	v6p, freeV6 := alloc.New(uint32(0))
	defer freeV6()
	*v6p = *memmap.PtrUint32(0x5D4594, 814916)
	v7, freeV7 := alloc.New([80]byte{})
	defer freeV7()
	C.strcpy((*C.char)(unsafe.Pointer(&v7[0])), C.nox_client_getChatMap_49FF40((*C.short)(unsafe.Pointer(v6p))))
	if C.strchr((*C.char)(unsafe.Pointer(&v7[0])), '.') == nil {
		C.sub_409B50((*C.char)(unsafe.Pointer(&v7[0])))
		suffix := C.strlen((*C.char)(unsafe.Pointer(&v7[0])))
		copy(v7[suffix:], unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 90856)), 4))
		v7[suffix+4] = 0
		if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_REPLAY_READ)) {
			C.nox_xxx_gameSetMapPath_409D70((*C.char)(unsafe.Pointer(&v7[0])))
		}
		C.nox_common_gameFlags_unset_40A540(55280)
		C.nox_xxx_setGameFlags_40A4D0(128)
		settings := (*server.Settings2)(unsafe.Pointer(C.sub_4165D0(0)))
		settings.Field52 = settings.Field52&0x280f | 0x80
	}
}

//export sub_43BC10
func sub_43BC10(a1 *C.wchar2_t, a2 C.uchar) *C.ushort {
	chars := unsafe.Slice(a1, int(C.nox_wcslen(a1))+1)
	var a1v C.int
	for i := len(chars) - 1; i >= 0; i-- {
		C.nox_xxx_drawGetStringSize_43F840(nil, a1, &a1v, nil, 0)
		chars[i] = 0
		if int32(a1v)+5 <= int32(uint8(a2)) {
			break
		}
	}
	return (*C.ushort)(unsafe.Pointer(a1))
}

//export nox_sprintAddrPort_43BC80
func nox_sprintAddrPort_43BC80(addr *C.char, port C.ushort, dst *C.char) C.int {
	return nox_go_sprintf_addrport_284(dst, addr, port)
}

//export nox_xxx_gui_43E1A0
func nox_xxx_gui_43E1A0(a1 C.int) *C.uint32_t {
	if a1 != 0 {
		result := C.nox_window_new(nil, 552, 0, 0, C.nox_win_width, C.nox_win_height, nil)
		C.dword_5d4594_816412 = C.uint32_t(uintptr(unsafe.Pointer(result)))
		result.draw_data.bg_color = C.uint32_t(C.nox_color_black_2650656)
		return (*C.uint32_t)(unsafe.Pointer(result))
	}
	result := (*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_816412)))
	if C.dword_5d4594_816412 != 0 {
		result = (*C.uint32_t)(unsafe.Pointer(uintptr(C.nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_816412)))))))
		C.dword_5d4594_816412 = 0
	}
	return result
}

//export sub_43EDB0
func sub_43EDB0(a1 C.HSAMPLE) {
	sample := (*AudioSample)(C.AIL_sample_user_data(a1))
	if sample.Flag7 == 0 {
		v := (*AudioVoice)(sample.Field1)
		C.nox_go_call_fn_u32_284(C.uint32_t(uintptr(unsafe.Pointer(&v.field_284))), C.uint32_t(uintptr(sample.Field1)))
		sample.Flag7 = 1
	}
}

func refillVoice(v *AudioVoice) {
	arg := C.int(uintptr(unsafe.Pointer(v)))
	C.nox_go_call_vfn_int_284(C.uint32_t(uintptr(unsafe.Pointer(&v.field_276))), arg)
	if v.field_300 == 0 {
		C.nox_go_call_vfn_int_284(C.uint32_t(uintptr(unsafe.Pointer(&v.field_280))), arg)
	}
}

//export sub_43EE00
func sub_43EE00(a1p unsafe.Pointer) C.int {
	sample := (*AudioSample)(a1p)
	for {
		index := sample.Smp.BufferReady()
		if index < 0 || index > 1 {
			return -1
		}
		block := sample.nextBlock(index, refillVoice)
		sample.Smp.LoadBuffer(uint32(index), block)
	}
}

//export sub_4417E0
func sub_4417E0(a1 *C.wchar2_t, a2 *C.char) {
	if a2 == nil {
		return
	}
	v4, freeV4 := alloc.New([64]byte{})
	defer freeV4()
	v5, freeV5 := alloc.New([64]uint16{})
	defer freeV5()
	C.strcpy((*C.char)(unsafe.Pointer(&v4[0])), a2)
	copy(v4[C.strlen((*C.char)(unsafe.Pointer(&v4[0]))):], unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 103292)), 5))
	nox_go_swprintf_4417E0_284((*C.wchar2_t)(unsafe.Pointer(&v5[0])), (*C.char)(unsafe.Pointer(&v4[0])))
	C.nox_wcscat(a1, (*C.wchar2_t)(unsafe.Pointer(&v5[0])))
}

//export nox_xxx_drawMessageLines_445530
func nox_xxx_drawMessageLines_445530() C.int {
	v13 := 0
	rdr := C.nox_draw_getViewport_437250()
	v1 := int32(3*rdr.height/4 + rdr.y1 - 15)
	i := int32(C.dword_5d4594_825736)
	var result int32
	for {
		v5 := uintptr(4 * 161 * i)
		result = int32(C.gameFrame())
		if *memmap.PtrUint32(0x5D4594, 824440+v5) < uint32(C.gameFrame()) {
			break
		}
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_black_2650656))
		v6 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 823804+v5))
		var v14 C.int
		C.nox_xxx_drawGetStringSize_43F840(nil, v6, &v14, nil, 0)
		v7 := int32(C.nox_win_width - v14)
		v9 := v7 / 2
		for off := uintptr(107848); off < 107880; off += 8 {
			dx := *memmap.PtrInt32(0x587000, off)
			dy := *memmap.PtrInt32(0x587000, off+4)
			C.nox_xxx_drawString_43F6E0(nil, v6, C.int(v9+dx), C.int(v1+dy))
		}
		v10 := v13
		if v13 != 0 {
			C.nox_xxx_drawSetTextColor_434390(C.int(*memmap.PtrInt32(0x5D4594, 2597996)))
		} else {
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		}
		C.nox_xxx_drawString_43F6E0(nil, v6, C.int(v7/2), C.int(v1))
		v11 := -4 - int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
		result = i
		v1 += v11
		if i != 0 {
			i--
		} else {
			i = 2
		}
		v13++
		if v10+1 >= 3 {
			break
		}
	}
	return C.int(result)
}

//export nox_xxx_quitDialogYes_445B20
func nox_xxx_quitDialogYes_445B20() {
	C.nox_client_quit_4460C0()
	C.sub_445C40()
}

//export sub_445C20
func sub_445C20() {
	v := C.nox_xxx_wndGetFlags_46ADA0(C.int(uintptr(unsafe.Pointer(C.nox_wnd_quitMenu_825760))))
	if (v & 0x10) == 0 {
		C.sub_445C40()
	}
}

//export sub_4466C0
func sub_4466C0(a1, a2, a3, a4 C.int) C.int {
	if a2 == 16391 {
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		C.sub_446780()
	}
	return 0
}

//export nox_xxx_motdAddSomeTextMB_446730
func nox_xxx_motdAddSomeTextMB_446730(a1 *C.uint8_t) *C.uint8_t {
	result := a1
	if *a1 != 0 {
		v2, freeV2 := alloc.New([256]uint16{})
		defer freeV2()
		nox_go_swprintf_S_284((*C.wchar2_t)(unsafe.Pointer(&v2[0])), a1)
		r := C.nox_go_window_call_94_284(C.int(C.dword_5d4594_826032), 16397, C.int(uintptr(unsafe.Pointer(v2))), -1)
		result = (*C.uint8_t)(unsafe.Pointer(uintptr(uint32(r))))
	}
	return result
}

//export nox_xxx_motd_4467F0
func nox_xxx_motd_4467F0() {
	if C.nox_gui_xxx_check_446360() != 0 {
		return
	}
	if C.nox_xxx_isQuest_4D6F50() != 0 && bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		return
	}
	if !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		if (C.nox_xxx_wndGetFlags_46ADA0(C.int(C.dword_5d4594_826028)) & 0x10) != 0 {
			if C.sub_44A4A0() == 0 && C.sub_49C810() == 0 && C.sub_49CB40() == 0 {
				C.nox_xxx_wndShowModalMB_46A8C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_826028))))
				v1 := C.nox_xxx_wndGetChildByID_46B0C0(nil, 4100)
				if v1 != nil {
					C.nox_xxx_wndShowModalMB_46A8C0(v1)
				}
				(*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_826028))).flags |= 8
				(*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_826032))).flags |= 8
				v4, freeV4 := alloc.New([256]byte{})
				defer freeV4()
				v2 := (*C.char)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 826060))))
				if v2 != nil {
					for {
						v2 = C.sub_4466F0(v2, (*C.uint8_t)(unsafe.Pointer(&v4[0])))
						if v2 == nil {
							break
						}
						if v4[0] == 0 {
							v4[0] = ' '
							v4[1] = 0
						}
						nox_xxx_motdAddSomeTextMB_446730((*C.uint8_t)(unsafe.Pointer(&v4[0])))
					}
					if v4[0] != 0 {
						nox_xxx_motdAddSomeTextMB_446730((*C.uint8_t)(unsafe.Pointer(&v4[0])))
					}
				}
				v3 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_826028))), 4202)
				C.nox_xxx_windowFocus_46B500(v3)
			}
		}
	}
	*memmap.PtrUint32(0x5D4594, 826068) = 0
}

// ============================================================
// server__network__sdecode.c
// ============================================================

//export nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch
func nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(a1 C.int, data *C.uchar, dsz C.int, v8p *C.nox_playerInfo, unitp *C.nox_object_t, v10p unsafe.Pointer) C.int {
	if data == nil || dsz <= 0 {
		return -1
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(data)), int(dsz))
	if n := serverMessageSize(b); n < 0 || len(b) < n {
		return -1
	}
	unit := uintptr(unsafe.Pointer(unitp))
	obj := asObjectS(unitp)
	ud := (*server.PlayerUpdateData)(v10p)
	op := b[0]
	switch op {
	case 0x40: // MSG_PLAYER_SET_WAYPOINT
		v84 := float32(float64(binary.LittleEndian.Uint16(b[5:])))
		v83 := float32(float64(binary.LittleEndian.Uint16(b[3:])))
		C.nox_xxx_playerSetCustomWP_4F79A0(C.int(unit), C.int(math.Float32bits(v83)), C.int(math.Float32bits(v84)))
		return 7
	case 0x72: // MSG_TRY_DROP
		code := binary.LittleEndian.Uint16(b[1:])
		v19 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		v7 := ud.Player
		if (v7.Field3680&3) == 0 && ud.Trade70 == nil && ud.DialogWith == nil && (obj.ObjFlags&2) == 0 {
			v20 := C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), v19)
			if v20 != 0 {
				var v94 C.float2
				v94.field_0 = C.float(float64(binary.LittleEndian.Uint16(b[3:])))
				v94.field_4 = C.float(float64(binary.LittleEndian.Uint16(b[5:])))
				C.nox_xxx_drop_4ED810(C.int(unit), v20, (*C.float)(unsafe.Pointer(&v94)))
			}
		}
		return 7
	case 0x73: // MSG_TRY_GET
		code := binary.LittleEndian.Uint16(b[1:])
		v22 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if C.nox_xxx_gameGet_4DB1B0() == 0 {
			v7 := ud.Player
			if !((v7.Field3680&3) != 0 || ud.Trade70 != nil || ud.DialogWith != nil || (obj.ObjFlags&2) != 0) {
				v23 := C.nox_server_getObjectFromNetCode_4ECCB0(v22)
				if v23 != nil {
					var v24 int32
					for i := C.nox_xxx_inventoryGetFirst_4E7980(C.int(unit)); i != 0; i = C.nox_xxx_inventoryGetNext_4E7990(i) {
						v24 += int32(AsObjectP(intPtr(C.int(i))).Weight)
					}
					if v24+int32(AsObjectP(unsafe.Pointer(v23)).Weight) <= int32(obj.CarryCapacity) {
						C.OnLibraryNotice_420(C.uint32_t(unit), C.uint32_t(uintptr(unsafe.Pointer(v23))), C.uint32_t(unit), C.uint32_t(uintptr(unsafe.Pointer(v23))))
					} else {
						cs, freeCS := alloc.CString("pickup.c:CarryingTooMuch")
						C.nox_xxx_netPriMsgToPlayer_4DA2C0(unitp, (*C.char)(unsafe.Pointer(cs)), 0)
						freeCS()
					}
				}
			}
		}
		return 3
	case 0x74: // MSG_TRY_USE
		code := binary.LittleEndian.Uint16(b[1:])
		v26 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if C.nox_xxx_gameGet_4DB1B0() == 0 {
			v7 := ud.Player
			if (v7.Field3680 & 3) == 0 {
				v27 := C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), v26)
				if v27 != 0 {
					C.nox_xxx_useByNetCode_53F8E0(C.int(unit), v27)
				}
			}
		}
		return 3
	case 0x75: // MSG_TRY_EQUIP
		code := binary.LittleEndian.Uint16(b[1:])
		v15 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if C.nox_xxx_gameGet_4DB1B0() == 0 {
			if (ud.Player.Field3680 & 3) == 0 {
				v16 := C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), v15)
				if v16 != 0 {
					C.nox_xxx_playerTryEquip_4F2F70(unitp, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v16)))))
				}
			}
		}
		return 3
	case 0x76: // MSG_TRY_DEQUIP
		code := binary.LittleEndian.Uint16(b[1:])
		v17 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if (ud.Player.Field3680 & 3) == 0 {
			v18 := C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), v17)
			if v18 != 0 {
				v18p := uintptr(uint32(v18))
				if !(ud.State == 1 && (AsObjectP(unsafe.Pointer(v18p)).ObjClass&0x1000000) != 0 && (AsObjectP(unsafe.Pointer(v18p)).ObjSubClass&8) != 0) {
					C.nox_xxx_playerTryDequip_4F2FB0(unitp, (*C.nox_object_t)(unsafe.Pointer(v18p)))
				}
			}
		}
		return 3
	case 0x78: // MSG_TRY_CREATURE_COMMAND
		code := binary.LittleEndian.Uint16(b[1:])
		v31 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if (ud.Player.Field3680 & 1) == 0 {
			if code != 0 {
				v32 := C.nox_server_getObjectFromNetCode_4ECCB0(v31)
				if v32 != nil {
					C.nox_xxx_orderUnit_533900(unitp, v32, C.int(b[3]))
				}
			} else {
				C.nox_xxx_orderUnit_533900(unitp, nil, C.int(b[3]))
			}
		}
		return 4
	case 0x79: // MSG_TRY_SPELL
		v34 := true
		plPtr := ud.Player
		if (plPtr.Field3680 & 1) != 0 {
			cs, freeCS := alloc.CString("GeneralPrint:NoSpellWarningGeneral")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(unitp, (*C.char)(unsafe.Pointer(cs)), 0)
			freeCS()
			v34 = false
		}
		if (plPtr.Field3680 & 2) != 0 {
			cs, freeCS := alloc.CString("GeneralPrint:ConjureNoSpellWarning1")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(unitp, (*C.char)(unsafe.Pointer(cs)), 0)
			freeCS()
			v34 = false
		}
		if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			if (obj.ObjFlags & 0x4000) != 0 {
				v34 = false
			}
		}
		if !bool(C.nox_common_gameFlags_check_40A5C0(128)) && v34 {
			var v37 int32
			for k := uintptr(0); k < 5; k++ {
				if binary.LittleEndian.Uint32(b[1+4*k:]) != 0 {
					v37++
				}
			}
			firstSpell := C.int(int32(binary.LittleEndian.Uint32(b[1:])))
			target := uintptr(unsafe.Pointer(ud.CursorObj))
			canCast := v37 != 1 ||
				!bool(C.nox_xxx_spellHasFlags_424A50(firstSpell, 32)) ||
				target == 0 ||
				C.nox_xxx_unitIsEnemyTo_5330C0(unitp, (*C.nox_object_t)(unsafe.Pointer(uintptr(target)))) != 0 ||
				bool(C.nox_common_gameFlags_check_40A5C0(4096))
			if canCast && C.nox_xxx_spellByBookInsert_4FE340(C.int(unit), (*C.int)(unsafe.Pointer(&b[1])), C.int(v37), 3, C.int(b[21])) == 0 && v37 == 1 {
				for k := uintptr(0); k < 5; k++ {
					sp := int32(binary.LittleEndian.Uint32(b[1+4*k:]))
					if sp != 0 {
						C.nox_xxx_netReportSpellStat_4D9630(C.int(ud.Player.PlayerInd), C.int(sp), 0)
					}
				}
			}
		}
		return 22
	case 0x7B: // MSG_TRY_COLLIDE
		code := binary.LittleEndian.Uint16(b[1:])
		v28 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if (ud.Player.Field3680&3) == 0 && ud.Trade70 == nil && ud.DialogWith == nil {
			v29 := C.nox_server_getObjectFromNetCode_4ECCB0(v28)
			if v29 != nil {
				v30 := uintptr(AsObjectP(unsafe.Pointer(v29)).Collide)
				if v30 != 0 {
					C.nox_go_call_collide_284(C.uint32_t(v30), C.int(uintptr(unsafe.Pointer(v29))), C.int(unit), 0)
				}
			}
		}
		return 3
	case 0xA5: // MSG_NEW_ALIAS
		if !readPlayerAlias(AsPlayerP(unsafe.Pointer(v8p)), b) {
			return -1
		}
		return 10
	case 0xE0: // MSG_REPORT_SECONDARY_WEAPON
		code := binary.LittleEndian.Uint16(b[1:])
		v58 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		if code != 0 {
			v59 := C.nox_server_getObjectFromNetCode_4ECCB0(v58)
			C.sub_53AB90(C.int(unit), C.int(uintptr(unsafe.Pointer(v59))))
		} else {
			C.sub_53AB90(C.int(unit), 0)
		}
		return 3
	case 0xE2: // MSG_INFO_BOOK_DATA
		code := binary.LittleEndian.Uint16(b[1:])
		v60 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
		if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
			C.nox_xxx_netTestHighBit_578B70(C.uint(code))
		}
		v61 := uintptr(uint32(C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), v60)))
		if v61 == 0 {
			v61 = uintptr(uint32(C.sub_510DE0(C.int(unit), v60)))
		}
		if v61 == 0 {
			v61 = uintptr(unsafe.Pointer(C.nox_server_getObjectFromNetCode_4ECCB0(v60)))
		}
		if v61 != 0 {
			request, freeV88 := alloc.New(guideRequest{})
			defer freeV88()
			request.setUnit(uint16(C.nox_xxx_netGetUnitCodeServ_578AC0((*C.nox_object_t)(unsafe.Pointer(v61)))))
			v62 := b[3]
			f736 := AsObjectP(unsafe.Pointer(v61)).UseData.Ptr
			if v62 == 2 {
				request.Kind = uint8(C.nox_xxx_guide_427010((*C.char)(unsafe.Pointer(f736))))
			} else {
				request.Kind = *(*byte)(f736)
			}
			C.nox_xxx_netSendPacket0_4E5420(C.int(ud.Player.PlayerInd), unsafe.Pointer(request), 4, 0, 1)
		}
		return 4
	case 0xEE: // MSG_VOTE
		switch b[1] {
		case 0:
			c1 := C.int(0)
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				c1 = 3
			}
			C.sub_506870(c1, C.int(unit), (*C.wchar2_t)(unsafe.Pointer(&b[2])))
			return 52
		case 1:
			C.sub_506870(1, C.int(unit), (*C.wchar2_t)(unsafe.Pointer(&b[2])))
			return 52
		case 2:
			c2 := C.int(0)
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				c2 = 3
			}
			C.sub_506C90(c2, C.int(unit), (*C.wchar2_t)(unsafe.Pointer(&b[2])))
			return 52
		case 3:
			C.sub_506C90(1, C.int(unit), (*C.wchar2_t)(unsafe.Pointer(&b[2])))
			return 52
		case 4:
			C.sub_506870(2, C.int(unit), nil)
			return 2
		case 5:
			C.sub_506C90(2, C.int(unit), nil)
			return 2
		default:
			return -1
		}
	case 0xC9: // MSG_TRADE
		switch b[1] {
		case 0x0E:
			if t := uintptr(unsafe.Pointer(ud.Trade70)); t != 0 {
				C.sub_50F3A0((*C.nox_trade_session_t)(unsafe.Pointer(uintptr(t))))
			}
			return 2
		case 0x0F:
			code := binary.LittleEndian.Uint16(b[2:])
			v67 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(code))
			}
			v68 := C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), v67)
			if v68 != 0 {
				if v69 := uintptr(unsafe.Pointer(ud.Trade70)); v69 != 0 {
					v68f := math.Float32frombits(uint32(v68))
					if C.nox_xxx_tradeP2PAddOffer2_50F820_trade((*C.nox_trade_session_t)(unsafe.Pointer(uintptr(v69))), C.int(unit), C.float(v68f)) == 1 {
						C.sub_4ED0C0(unitp, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v68)))))
					}
				}
			}
			return 4
		case 0x10:
			code := binary.LittleEndian.Uint16(b[2:])
			v70 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(code))
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_ENABLE_NET_DEBUG)) {
				C.nox_xxx_netTestHighBit_578B70(C.uint(code))
			}
			if v71 := uintptr(unsafe.Pointer(ud.Trade70)); v71 != 0 {
				C.nox_xxx_tradeP2PAddOfferMB_50FE20((*C.nox_trade_session_t)(unsafe.Pointer(uintptr(v71))), v70)
			}
			return 4
		case 0x11:
			if v66 := uintptr(unsafe.Pointer(ud.Trade70)); v66 != 0 {
				C.nox_xxx_tradeAccept_50F5A0((*C.nox_trade_session_t)(unsafe.Pointer(uintptr(v66))), C.int(unit))
			}
			return 2
		case 0x12:
			if t := uintptr(unsafe.Pointer(ud.Trade70)); t != 0 {
				C.nox_xxx_shopExit_50F4C0((*C.nox_trade_session_t)(unsafe.Pointer(uintptr(t))))
			}
			return 2
		case 0x15:
			if C.nox_xxx_gameGet_4DB1B0() == 0 && (ud.Player.Field3680&3) == 0 {
				v64 := C.nox_xxx_packetDynamicUnitCode_578B40(C.int(binary.LittleEndian.Uint16(b[2:])))
				v65 := C.nox_server_getObjectFromNetCode_4ECCB0(v64)
				if v65 != nil && (AsObjectP(unsafe.Pointer(v65)).ObjSubClass&8) != 0 {
					C.nox_xxx_servShopStart_50EF10_trade(C.int(unit), C.int(uintptr(unsafe.Pointer(v65))))
				}
			}
			return 4
		case 0x16:
			if v72 := uintptr(unsafe.Pointer(ud.Trade70)); v72 != 0 {
				C.sub_5100C0_trade(C.int(unit), (*C.nox_trade_session_t)(unsafe.Pointer(uintptr(v72))), C.int(binary.LittleEndian.Uint16(b[2:])))
			}
			return 4
		case 0x17:
			if v73 := uintptr(unsafe.Pointer(ud.Trade70)); v73 != 0 {
				C.sub_510640_trade(C.int(unit), (*C.nox_trade_session_t)(unsafe.Pointer(uintptr(v73))), C.int(binary.LittleEndian.Uint16(b[2:])), (*C.float)(unsafe.Pointer(uintptr(b[4]))))
			}
			return 5
		case 0x18:
			if v74 := uintptr(unsafe.Pointer(ud.Trade70)); v74 != 0 {
				C.sub_510BE0_trade((*C.int)(unsafe.Pointer(unitp)), C.int(v74), (*C.uint32_t)(unsafe.Pointer(uintptr(binary.LittleEndian.Uint16(b[2:])))))
			}
			return 4
		case 0x19:
			if v76 := uintptr(unsafe.Pointer(ud.Trade70)); v76 != 0 {
				C.sub_510D10((*C.int)(unsafe.Pointer(unitp)), C.int(v76), C.int(binary.LittleEndian.Uint16(b[2:])), C.uint(b[4]))
			}
			return 5
		case 0x1A:
			if v75 := uintptr(unsafe.Pointer(ud.Trade70)); v75 != 0 {
				C.sub_510AE0((*C.int)(unsafe.Pointer(unitp)), C.int(v75), (*C.uint32_t)(unsafe.Pointer(uintptr(binary.LittleEndian.Uint16(b[2:])))))
			}
			return 4
		case 0x1C:
			if v77 := uintptr(unsafe.Pointer(ud.Trade70)); v77 != 0 {
				C.sub_5109C0_trade((*C.int)(unsafe.Pointer(unitp)), C.int(v77), (*C.uint32_t)(unsafe.Pointer(uintptr(binary.LittleEndian.Uint16(b[2:])))))
			}
			return 4
		case 0x1E:
			if v78 := uintptr(unsafe.Pointer(ud.Trade70)); v78 != 0 {
				C.sub_5108D0(C.int(unit), C.int(v78), C.int(binary.LittleEndian.Uint16(b[2:])))
			}
			return 4
		default:
			return -1
		}
	case 0xF0: // MSG_GAUNTLET
		v79 := b[1]
		if v79 == 3 {
			v80 := ud.Player
			v81 := v80.PlayerUnit
			if v81 != nil && (v81.ObjFlags&0x8000) != 0 {
				ud.Field137 = 0
				C.nox_xxx_playerRespawn_4F7EF0((*C.nox_object_t)(unsafe.Pointer(v81)))
			}
		} else {
			if v79 != 27 {
				return -1
			}
			C.sub_4DD0B0(unitp)
		}
		return 2
	case 0xF1: // MSG_INVENTORY_FAIL
		v63 := C.nox_xxx_equipedItemByCode_4F7920(C.int(unit), C.int(binary.LittleEndian.Uint16(b[1:])))
		if v63 != 0 {
			C.nox_xxx_drop_4ED790(unitp, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(v63)))), (*C.float2)(unsafe.Pointer(&obj.PosVec)))
			cs, freeCS := alloc.CString("pickup.c:CarryingTooMuch")
			C.nox_xxx_netPriMsgToPlayer_4DA2C0(unitp, (*C.char)(unsafe.Pointer(cs)), 0)
			freeCS()
		}
		return 3
	default:
		return -1
	}
}

// ============================================================
// client__gui__guibook.c
// ============================================================

//export nox_xxx_bookShowMB_45AD70
func nox_xxx_bookShowMB_45AD70(a1 C.int) {
	if C.nox_xxx_guiCursor_477600() != 0 {
		return
	}
	if C.nox_xxx_playerAnimCheck_4372B0() != 0 && bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		return
	}
	if C.dword_8531A0_2576 == 0 ||
		C.nox_xxx_guiSpellSortList_45ADF0(C.int(AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576))).Info().PlayerClass())) != 0 {
		C.nox_xxx_book_45B010(a1)
	} else {
		v2 := loadStr284("EmptyBook", `C:\NoxPost\src\Client\Gui\guibook.c`, 377)
		C.nox_xxx_printCentered_445490(v2)
		C.nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
	}
}

//export nox_xxx_bookDrawList_45BD40
func nox_xxx_bookDrawList_45BD40(a1 C.int) C.int {
	var v65, v68, v70 C.int
	var v66, v67 C.uint
	height, freeHeight := alloc.New(C.int(0))
	defer freeHeight()
	wcsBuf, freeWcs := alloc.New([4]C.wchar2_t{})
	defer freeWcs()
	v71, freeV71 := alloc.New([256]uint16{})
	defer freeV71()

	C.nox_gui_getWindowOffs_46AA20((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), &v66, &v67)
	v1 := int32(v66) - 24
	v2 := int32(v67) - 76
	v3 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	C.dword_5d4594_1046656 = C.uint32_t(v3 + 2)
	C.nox_xxx_drawSetTextColor_434390(C.int(*memmap.PtrInt32(0x5D4594, 1046880)))
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1046856)))), C.int(v1), C.int(v2))
	if C.dword_5d4594_1046872 != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1046660)))), C.int(v1), C.int(v2))
	} else {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1046644)))), C.int(v1), C.int(v2))
	}

	if C.dword_5d4594_1046868 == 3 {
		C.nox_video_drawAnimatedImageOrCursorAt_4BE6D0(C.int(C.dword_5d4594_1046928), C.int(v1), C.int(v2))
	} else if C.dword_5d4594_1046868 == 2 {
		C.nox_video_drawAnimatedImageOrCursorAt_4BE6D0(C.int(C.dword_5d4594_1046924), C.int(v1), C.int(v2))
	} else if C.nox_xxx_aNox_cfg_0_587000_132132 != 0 {
		v4 := int32(C.dword_5d4594_1046936)
		perCol := int32(141/uint32(C.dword_5d4594_1046656)) - 1
		*height = C.int(perCol)
		if C.dword_5d4594_1046936 == 0 {
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046944))), 1)
			v4 = int32(C.dword_5d4594_1046936)
		}
		v5 := int32(0)
		v6 := int32(v66) + 78
		v7 := int32(v67) + 19
		if 2*perCol > 0 {
			for {
				v8 := v5 + 2*perCol*v4
				if v8 >= *memmap.PtrInt32(0x5D4594, 1047508)-int32(C.dword_5d4594_1047512) {
					break
				}
				if v5 == perCol {
					v6 = int32(v66) + 199
					v7 = int32(v67) + 19
				}
				C.nox_xxx_drawSetTextColor_434390(C.int(*memmap.PtrInt32(0x5D4594, 1046880)))
				v9 := bookPlayer().Info().PlayerClass()
				entry := *memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*v8))
				var v11 *C.wchar2_t
				if C.dword_5d4594_1046868 == 1 {
					if v9 == 2 && !bool(C.nox_xxx_spellIsEnabled_424B70(C.int(entry+74))) {
						C.nox_xxx_drawSetTextColor_434390(C.int(*memmap.PtrInt32(0x5D4594, 1046884)))
					}
					v10 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(C.int(entry))))))
					C.nox_xxx_drawGetStringSize_43F840(nil, v10, &v65, nil, 128)
					v11 = (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(C.int(entry))))))
				} else if v9 != 0 {
					if !bool(C.nox_xxx_spellIsEnabled_424B70(C.int(entry))) {
						C.nox_xxx_drawSetTextColor_434390(C.int(*memmap.PtrInt32(0x5D4594, 1046884)))
					}
					v13 := C.nox_xxx_spellTitle_424930(C.int(entry))
					C.nox_xxx_drawGetStringSize_43F840(nil, v13, &v65, nil, 128)
					v11 = C.nox_xxx_spellTitle_424930(C.int(entry))
				} else {
					v12 := C.nox_xxx_abilityGetName_0_425260(C.int(entry))
					C.nox_xxx_drawGetStringSize_43F840(nil, v12, &v65, nil, 128)
					v11 = C.nox_xxx_abilityGetName_0_425260(C.int(entry))
				}
				C.nox_xxx_drawString_43F6E0(nil, v11, C.int(v6-int32(v65)/2), C.int(v7))
				v7 += int32(C.dword_5d4594_1046656)
				v5++
				if v5 >= 2*perCol {
					break
				}
				v4 = int32(C.dword_5d4594_1046936)
			}
		}
	} else if C.dword_5d4594_1046868 == 1 {
		v14 := int32(v67) + 51
		v15 := loadStr284("Size", `C:\NoxPost\src\Client\Gui\guibook.c`, 978)
		nox_go_swprintf_s_space_284((*C.wchar2_t)(unsafe.Pointer(&v71[0])), v15)
		curID := *memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))
		v16 := int32(C.nox_xxx_guideGetUnitSize_427460(C.int(curID))) - 1
		var v18, v20 int32
		if v16 != 0 {
			v17 := v16 - 1
			if v17 != 0 {
				if v17 == 2 {
					v18 = 76
					v19 := loadStr284("Large", `C:\NoxPost\src\Client\Gui\guibook.c`, 995)
					C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v71[0])), v19)
					v20 = 0
				} else {
					v18 = int32(*height)
					v20 = int32(*height)
				}
			} else {
				v18 = 38
				v21 := loadStr284("Medium", `C:\NoxPost\src\Client\Gui\guibook.c`, 989)
				C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v71[0])), v21)
				v20 = 0
			}
		} else {
			v18 = 38
			v22 := loadStr284("Small", `C:\NoxPost\src\Client\Gui\guibook.c`, 983)
			C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v71[0])), v22)
			v20 = 19
		}
		if bookPlayer().Info().PlayerClass() == 2 &&
			(bookPlayer().SpellLvl[134] != 0 ||
				(bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)))) {
			C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(&v71[0])), &v70, nil, 0)
			C.nox_xxx_drawStringWrap_43FAF0(nil, (*C.wchar2_t)(unsafe.Pointer(&v71[0])), C.int((108-int32(v70))/2+int32(v66)+24), C.int(v14), 128, 0)
		}
		v23 := v14 + v3 + 2
		v24 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))))))
		C.nox_xxx_bookGetStringSize_43FA80(nil, v24, &v70, &v68, 108)
		v25 := int32(v66) + 24
		if int32(v68) <= v3 {
			v25 = (108-int32(v70))/2 + int32(v66) + 24
		}
		v26 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))))))
		C.nox_xxx_bookDrawString_43FA80_43FD80(nil, v26, C.int(v25), C.int(v23), 128, 0)
		v63 := v23 + v20 + int32(v68) + 2
		v61 := (108-v18)/2 + int32(v66) + 24
		v27 := C.nox_xxx_bookGetCreatureImg_427400(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(uint32(v27)))), C.int(v61), C.int(v63))
		v28 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guideGetDescById_4272E0(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))))))
		v30 := int32(v67) + 52
		if v28 != nil {
			C.nox_xxx_drawGetStringSize_43F840(nil, v28, nil, height, 92)
			v31 := int32(*height)
			v37 := (141-v31)/2 + int32(v67) + 17
			if v37 > v30 {
				v37 = v30
			}
			C.nox_xxx_drawStringWrap_43FAF0(nil, v28, C.int(int32(v66)+153), C.int(v37), 92, 0)
		}
	} else if bookPlayer().Info().PlayerClass() == 0 {
		curID := C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932)))
		C.sub_425450(curID)
		v33 := C.nox_xxx_abilityGetName_0_425260(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))
		C.nox_xxx_bookGetStringSize_43FA80(nil, v33, &v70, &v68, 108)
		v34 := int32(v66) + 24
		if int32(v68) <= v3 {
			v34 = (108-int32(v70))/2 + int32(v66) + 24
		}
		v35 := C.nox_xxx_abilityGetName_0_425260(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))
		C.nox_xxx_bookDrawString_43FA80_43FD80(nil, v35, C.int(v34), C.int(int32(v67)+53), 128, 0)
		v36 := C.sub_4252F0(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))
		v30 := int32(v67) + 52
		if v36 != nil {
			C.nox_xxx_drawGetStringSize_43F840(nil, v36, nil, height, 92)
			v31 := int32(*height)
			v37 := (141-v31)/2 + int32(v67) + 17
			if v37 > v30 {
				v37 = v30
			}
			C.nox_xxx_drawStringWrap_43FAF0(nil, v36, C.int(int32(v66)+153), C.int(v37), 92, 0)
		}
	} else {
		curID := C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932)))
		v38 := int16(C.nox_xxx_spellFlags_424A70(curID))
		v39 := C.nox_xxx_spellTitle_424930(curID)
		C.nox_xxx_bookGetStringSize_43FA80(nil, v39, &v65, &v68, 108)
		v40 := int32(v66) + 24
		if int32(v68) <= v3 {
			v40 = (108-int32(v65))/2 + int32(v66) + 24
		}
		v41 := int32(v67) + 53
		v42 := C.nox_xxx_spellTitle_424930(curID)
		C.nox_xxx_bookDrawString_43FA80_43FD80(nil, v42, C.int(v40), C.int(v41), 128, 0)
		v43 := v41 + int32(v68) + 2
		v44 := C.nox_xxx_spellManaCost_4249A0(curID, 1)
		v45 := loadStr284("ManaCost", `C:\NoxPost\src\Client\Gui\guibook.c`, 1115)
		nox_go_swprintf_s_space_284((*C.wchar2_t)(unsafe.Pointer(&v71[0])), v45)
		if v44 != 0 {
			C.nox_itow(v44, &wcsBuf[0], 10)
			C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v71[0])), &wcsBuf[0])
		} else if bool(C.nox_xxx_spellHasFlags_424A50(curID, 0x800000)) {
			ws0, free0 := alloc.CString16("0")
			C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v71[0])), (*C.wchar2_t)(unsafe.Pointer(ws0)))
			free0()
		} else {
			wsStar, freeStar := alloc.CString16("*")
			C.nox_wcscat((*C.wchar2_t)(unsafe.Pointer(&v71[0])), (*C.wchar2_t)(unsafe.Pointer(wsStar)))
			freeStar()
		}
		C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(&v71[0])), &v65, nil, 0)
		v46 := v43 + 2
		C.nox_xxx_drawStringWrap_43FAF0(nil, (*C.wchar2_t)(unsafe.Pointer(&v71[0])), C.int((108-int32(v65))/2+int32(v66)+24), C.int(v46), 128, 0)
		v47 := v46 + v3 + 2
		if (v38 & 0x100) != 0 {
			v48 := loadStr284("SpellInstant", `C:\NoxPost\src\Client\Gui\guibook.c`, 1173)
			C.nox_xxx_drawGetStringSize_43F840(nil, v48, &v65, nil, 0)
			C.nox_xxx_drawStringWrap_43FAF0(nil, v48, C.int((108-int32(v65))/2+int32(v66)+24), C.int(v47), 128, 0)
			v47 += v3
		}
		if (v38 & 4) != 0 {
			v49 := loadStr284("SpellTargeted", `C:\NoxPost\src\Client\Gui\guibook.c`, 1181)
			C.nox_xxx_drawGetStringSize_43F840(nil, v49, &v65, nil, 0)
			C.nox_xxx_drawStringWrap_43FAF0(nil, v49, C.int((108-int32(v65))/2+int32(v66)+24), C.int(v47), 128, 0)
			v47 += v3
		}
		if (v38 & 8) != 0 {
			v50 := loadStr284("SpellAtLocation", `C:\NoxPost\src\Client\Gui\guibook.c`, 1189)
			C.nox_xxx_drawGetStringSize_43F840(nil, v50, &v65, nil, 0)
			C.nox_xxx_drawStringWrap_43FAF0(nil, v50, C.int((108-int32(v65))/2+int32(v66)+24), C.int(v47), 128, 0)
			v47 += v3
		}
		if (v38 & 0x20) != 0 {
			v51 := loadStr284("SpellHostile", `C:\NoxPost\src\Client\Gui\guibook.c`, 1197)
			C.nox_xxx_drawGetStringSize_43F840(nil, v51, &v65, nil, 0)
			C.nox_xxx_drawStringWrap_43FAF0(nil, v51, C.int((108-int32(v65))/2+int32(v66)+24), C.int(v47), 128, 0)
			v47 += v3
		}
		v64 := int32(bookPlayer().SpellLvl[memmap.Uint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))])
		v52 := loadStr284("PowerLevel", `C:\NoxPost\src\Client\Gui\guibook.c`, 1206)
		nox_go_swprintf_fmt_int_284((*C.wchar2_t)(unsafe.Pointer(&v71[0])), v52, C.int(v64))
		C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(&v71[0])), &v65, nil, 0)
		C.nox_xxx_drawStringWrap_43FAF0(nil, (*C.wchar2_t)(unsafe.Pointer(&v71[0])), C.int((108-int32(v65))/2+int32(v66)+24), C.int(v3+v47), 128, 0)
		v53 := C.nox_xxx_spellDescription_424A30(C.int(*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*C.dword_5d4594_1046932))))
		v30 := int32(v67) + 52
		if v53 != nil {
			C.nox_xxx_drawGetStringSize_43F840(nil, v53, nil, height, 92)
			v37 := (141-int32(*height))/2 + int32(v67) + 17
			if v37 > v30 {
				v37 = v30
			}
			C.nox_xxx_drawStringWrap_43FAF0(nil, v53, C.int(int32(v66)+153), C.int(v37), 92, 0)
		}
	}

	if C.nox_xxx_aNox_cfg_0_587000_132132 == 0 &&
		int32(C.dword_5d4594_1046932) >= *memmap.PtrInt32(0x5D4594, 1047508)-int32(C.dword_5d4594_1047512)-1 {
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046948))), 1)
	}
	return 1
}

//export nox_xxx_book_45CF00
func nox_xxx_book_45CF00(a1 *C.uint32_t) C.int {
	if *a1 == 1310 {
		if bookPlayer().Info().PlayerClass() == 0 {
			v3 := loadStr284("ToolTipAbilityTab", `C:\NoxPost\src\Client\Gui\guibook.c`, 1640)
			C.nox_xxx_cursorSetTooltip_4776B0(v3)
			return 1
		}
		v4 := loadStr284("ToolTipSpellTab", `C:\NoxPost\src\Client\Gui\guibook.c`, 1644)
		C.nox_xxx_cursorSetTooltip_4776B0(v4)
	} else if *a1 == 1320 {
		v1 := loadStr284("ToolTipGuideTab", `C:\NoxPost\src\Client\Gui\guibook.c`, 1649)
		C.nox_xxx_cursorSetTooltip_4776B0(v1)
		return 1
	}
	return 1
}

//export nox_xxx_bookDrawFn_45C7D0
func nox_xxx_bookDrawFn_45C7D0(a1 *C.uint32_t) C.int {
	v1 := C.int(0)
	if C.dword_5d4594_1046652 != 0 {
		v1 = 3
	}
	if C.dword_5d4594_1047520 == 0 {
		return 1
	}
	if C.dword_5d4594_1046648 != 0 &&
		uint32(nox_xxx_bookGet_430B40_get_mouse_prev_seq())-uint32(C.dword_5d4594_1046648) < uint32(2*C.gameFPS()) {
		return 1
	}
	var v24u, v25u C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &v25u, &v24u)
	v24, v25 := C.int(v24u), C.int(v25u)
	if C.dword_5d4594_1046648 != 0 {
		for v3 := 50; v3 > 0; v3-- {
			v19 := C.char(nox_common_randomIntMinMax_415FF0(3, 6, nil, 1287))
			v17 := C.char(nox_common_randomIntMinMax_415FF0(2, 5, nil, 1286))
			v16 := C.int(nox_common_randomIntMinMax_415FF0(-10, -1, nil, 1284))
			v15 := C.int(nox_common_randomIntMinMax_415FF0(-10, 10, nil, 1283))
			v4 := C.int(nox_common_randomIntMinMax_415FF0(0, 30, nil, 1282))
			v13 := v24 + v4
			v5 := C.int(nox_common_randomIntMinMax_415FF0(0, 30, nil, 1281))
			C.nox_client_newScreenParticle_431540(v1, v25+v5, v13, v15, v16, 1, v17, v19, 2, 1)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(795, 100)
		C.dword_5d4594_1046648 = 0
	}
	for v6 := 2; v6 > 0; v6-- {
		v20 := C.char(nox_common_randomIntMinMax_415FF0(2, 4, nil, 1331))
		v18 := C.char(nox_common_randomIntMinMax_415FF0(1, 2, nil, 1330))
		v7 := C.int(nox_common_randomIntMinMax_415FF0(0, 30, nil, 1326))
		v14 := v24 + v7
		v8 := C.int(nox_common_randomIntMinMax_415FF0(0, 30, nil, 1325))
		C.nox_client_newScreenParticle_431540(v1, v25+v8, v14, 0, 0, 0, v18, v20, 1, 1)
	}
	var v9 *C.nox_video_bag_image_t
	if C.dword_5d4594_1046652 == 1 {
		v9 = C.nox_xxx_spellGetAbilityIcon_425310(C.int(C.dword_5d4594_1047524), 0)
	} else {
		v9 = (*C.nox_video_bag_image_t)(C.nox_xxx_spellIcon_424A90(C.int(C.dword_5d4594_1047524)))
	}
	C.nox_client_drawImageAt_47D2C0(v9, v25, v24)

	f636 := math.Float32frombits(uint32(C.dword_5d4594_1046636)) + float32(C.obj_5d4594_1046620.field_0)
	f640 := math.Float32frombits(uint32(C.dword_5d4594_1046640)) + float32(C.obj_5d4594_1046620.field_4)
	C.dword_5d4594_1046636 = C.uint32_t(math.Float32bits(f636))
	C.dword_5d4594_1046640 = C.uint32_t(math.Float32bits(f640))

	if float64(*memmap.PtrInt32(0x5D4594, 1046668)) <= float64(f636) &&
		float64(*memmap.PtrInt32(0x5D4594, 1046672)) <= float64(f640) {
		C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1046676))), C.int(C.dword_5d4594_1047524), C.int(C.dword_5d4594_1046852))
		C.sub_45D810()
	} else if float64(f636) > float64(*memmap.PtrFloat32(0x5D4594, 1046692+8*uintptr(*memmap.PtrUint32(0x5D4594, 1046628)))) {
		v10 := int32(*memmap.PtrUint32(0x5D4594, 1046628)) + 1
		*memmap.PtrUint32(0x5D4594, 1046628) = uint32(v10)
		if v10 < *memmap.PtrInt32(0x5D4594, 1046680) {
			if v10 <= *memmap.PtrInt32(0x5D4594, 1046680)-1 {
				C.obj_5d4594_1046620.field_0 = C.float(*memmap.PtrFloat32(0x5D4594, 1046692+8*uintptr(v10)) - *memmap.PtrFloat32(0x5D4594, 1046684+8*uintptr(v10)))
				C.obj_5d4594_1046620.field_4 = C.float(*memmap.PtrFloat32(0x5D4594, 1046696+8*uintptr(v10)) - *memmap.PtrFloat32(0x5D4594, 1046688+8*uintptr(v10)))
				C.nox_xxx_utilNormalizeVector_509F20(&C.obj_5d4594_1046620)
				var v11 float64
				if C.nox_win_width < 1000 {
					if C.nox_win_width < 750 {
						v11 = 6.0
					} else {
						v11 = 8.0
					}
				} else {
					v11 = 10.0
				}
				C.obj_5d4594_1046620.field_0 = C.float(float64(C.obj_5d4594_1046620.field_0) * v11)
				C.obj_5d4594_1046620.field_4 = C.float(float64(C.obj_5d4594_1046620.field_4) * v11)
			}
		} else {
			C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1046676))), C.int(C.dword_5d4594_1047524), C.int(C.dword_5d4594_1046852))
			C.sub_45D810()
		}
	}
	v23 := C.int(int32(math.Float32frombits(uint32(C.dword_5d4594_1046640))))
	v12 := C.int(int32(math.Float32frombits(uint32(C.dword_5d4594_1046636))))
	C.nox_window_setPos_46A9B0((*C.nox_window)(unsafe.Pointer(a1)), v12, v23)
	return 1
}

//export sub_45D870
func sub_45D870() {
	if C.dword_5d4594_1047520 == 0 {
		return
	}
	v1 := C.int(0)
	if C.dword_5d4594_1046652 == 1 {
		v1 = 3
	}
	v3 := int32(math.Float32frombits(uint32(C.dword_5d4594_1046636)))
	v4 := int32(math.Float32frombits(uint32(C.dword_5d4594_1046640)))
	v9 := (*memmap.PtrInt32(0x5D4594, 1046668) - v3) / 50
	v10 := (*memmap.PtrInt32(0x5D4594, 1046672) - v4) / 50
	for v5 := 50; v5 > 0; v5-- {
		v8 := C.char(nox_common_randomIntMinMax_415FF0(3, 4, nil, 2483))
		v7 := v4 - int32(nox_common_randomIntMinMax_415FF0(0, 30, nil, 2479))
		v6 := int32(nox_common_randomIntMinMax_415FF0(0, 30, nil, 2478))
		C.nox_client_newScreenParticle_431540(v1, C.int(v3+v6), C.int(v7), 0, 0, 1, v8, 0, 0, 1)
		v3 += v9
		v4 += v10
	}
	C.nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1046676))), C.int(C.dword_5d4594_1047524), C.int(C.dword_5d4594_1046852))
	C.sub_45D810()
}

// ============================================================
// client__draw__lightning.c
// ============================================================

//export nox_xxx_drawLightningStep_4BB070
func nox_xxx_drawLightningStep_4BB070(a1, a2 C.int) C.int {
	v2 := int32(C.dword_5d4594_1316492) + 1
	v3 := uint32(v2) == uint32(C.dword_5d4594_1316448)
	v23 := int32(0)
	C.dword_5d4594_1316492++
	if !v3 {
		v14 := int32(1)
		v15 := int32(1)
		if v2 > 1 {
			for v16 := v2 - 1; v16 > 0; v16-- {
				v14 *= int32(*memmap.PtrUint32(0x587000, 178212) + 9)
				v15 *= 10
			}
		}
		lo := uint16(v15*int32(nox_common_randomIntMinMax_415FF0(-int(int32(C.dword_5d4594_1316476)), int(int32(C.dword_5d4594_1316476)), nil, 193))/v14 +
			((int32(int16(a1)) + int32(int16(a2))) >> 1))
		hi := uint16(v15*int32(nox_common_randomIntMinMax_415FF0(-int(int32(C.dword_5d4594_1316476)), int(int32(C.dword_5d4594_1316476)), nil, 196))/v14 +
			((int32(int16(uint32(a1)>>16)) + int32(int16(uint32(a2)>>16))) >> 1))
		v24 := C.int(int32(uint32(lo) | (uint32(hi) << 16)))
		nox_xxx_drawLightningStep_4BB070(a1, v24)
		nox_xxx_drawLightningStep_4BB070(v24, a2)
		C.dword_5d4594_1316492--
		return C.int(C.dword_5d4594_1316492)
	}
	v4 := int32(int16(uint32(a1) >> 16))
	v5 := int32(int16(a1))
	v6 := int32(int16(uint32(a2) >> 16))
	v7 := int32(int16(a2))
	if *memmap.PtrUint32(0x5D4594, 1316508) != 0 {
		v23 = int32(*memmap.PtrUint8(0x5D4594, 1316420)) + 48
		C.nox_draw_set54RGB32_434040(C.int(*memmap.PtrInt32(0x5D4594, 1316440)))
		C.sub_434080(12)
		C.nox_client_drawAddPoint_49F500(C.int(v5), C.int(v4))
		C.nox_client_drawAddPoint_49F500(C.int(v7), C.int(v6))
		C.sub_49E4F0(C.int(v23))
		v23 = 1
	} else {
		C.nox_draw_set54RGB32_434040(C.int(C.dword_5d4594_1316472))
		C.sub_434080(3)
		C.nox_client_drawAddPoint_49F500(C.int(v5), C.int(v4))
		C.nox_client_drawAddPoint_49F500(C.int(v7), C.int(v6))
		C.sub_49E4F0(32)
	}
	C.nox_client_drawSetColor_434460(C.int(C.dword_5d4594_1316472))
	C.nox_client_drawAddPoint_49F500(C.int(v5), C.int(v4))
	C.nox_client_drawAddPoint_49F500(C.int(v7), C.int(v6))
	C.nox_client_drawLineFromPoints_49E4B0()
	if v23 == 0 {
		C.dword_5d4594_1316492--
		return C.int(C.dword_5d4594_1316492)
	}
	v8 := *memmap.PtrUint8(0x5D4594, 1316420)
	v25 := int32(1)
	if (v8 & 0xFE) > 2 {
		v19 := v7 + 1
		v21 := v5 + 1
		v17 := v4 + 1
		v27 := v6 + 1
		for {
			C.nox_client_drawResetPoints_49F5A0()
			v9 := v5 - v7
			if v9 < 0 {
				v9 = v7 - v5
			}
			v10 := v4 - v6
			if v10 < 0 {
				v10 = v6 - v4
			}
			if v9 <= v10 {
				C.nox_client_drawAddPoint_49F500(C.int(v19), C.int(v6))
				C.nox_client_drawAddPoint_49F500(C.int(v21), C.int(v4))
			} else {
				C.nox_client_drawAddPoint_49F500(C.int(v7), C.int(v27))
				C.nox_client_drawAddPoint_49F500(C.int(v5), C.int(v17))
			}
			C.nox_client_drawLineFromPoints_49E4B0()
			v27++
			v17++
			v21++
			v8 = *memmap.PtrUint8(0x5D4594, 1316420)
			v19++
			v25++
			if v25 >= int32(v8>>1) {
				break
			}
		}
	}
	v26 := int32(1)
	if (v8 & 0xFE) <= 2 {
		C.dword_5d4594_1316492--
		return C.int(C.dword_5d4594_1316492)
	}
	v20 := v7 - 1
	v18 := v5 - 1
	v22 := v4 - 1
	v28 := v6 - 1
	for {
		C.nox_client_drawResetPoints_49F5A0()
		v11 := v5 - v7
		if v11 < 0 {
			v11 = v7 - v5
		}
		v12 := v4 - v6
		if v12 < 0 {
			v12 = v6 - v4
		}
		if v11 <= v12 {
			C.nox_client_drawAddPoint_49F500(C.int(v20), C.int(v6))
			C.nox_client_drawAddPoint_49F500(C.int(v18), C.int(v4))
		} else {
			C.nox_client_drawAddPoint_49F500(C.int(v7), C.int(v28))
			C.nox_client_drawAddPoint_49F500(C.int(v5), C.int(v22))
		}
		C.nox_client_drawLineFromPoints_49E4B0()
		v28--
		v22--
		v18--
		v26++
		v20--
		if v26 >= int32(*memmap.PtrUint8(0x5D4594, 1316420)>>1) {
			break
		}
	}
	C.dword_5d4594_1316492--
	return C.int(C.dword_5d4594_1316492)
}

//export nox_xxx_lightningProc2_4BAE60
func nox_xxx_lightningProc2_4BAE60(a1, a2 *C.int2, a3 C.int, a4 *C.short, a5, a6, a7 C.int) C.int {
	v9 := int32(a1.field_0 - a2.field_0)
	if v9 < 0 {
		v9 = -v9
	}
	v11 := int32(a1.field_4 - a2.field_4)
	if v11 < 0 {
		v11 = -v11
	}
	v12 := int32(int64(math.Sqrt(float64(v9*v9 + v11*v11))))
	if v12 >= 512 {
		C.dword_5d4594_1316476 = C.uint32_t(*memmap.PtrUint32(0x587000, 178204))
		C.dword_5d4594_1316448 = C.nox_xxx_lightningSteps_587000_178216
	} else {
		m208 := *memmap.PtrUint32(0x587000, 178208)
		m204 := *memmap.PtrUint32(0x587000, 178204)
		C.dword_5d4594_1316476 = C.uint32_t(m208 + uint32(v12)*(m204-m208)/512)
		var v13 int32
		v13p := false
		if v12 < 64 {
			v13 = int32(C.nox_xxx_lightningSteps_587000_178216) - 3
		} else if v12 < 128 {
			v13 = int32(C.nox_xxx_lightningSteps_587000_178216) - 2
		} else if v12 < 256 {
			v13 = int32(C.nox_xxx_lightningSteps_587000_178216) - 1
		} else {
			v13 = int32(C.nox_xxx_lightningSteps_587000_178216)
			v13p = true
		}
		if v13 >= 1 || v13p {
			C.dword_5d4594_1316448 = C.uint32_t(v13)
		} else {
			C.dword_5d4594_1316448 = 1
		}
	}
	*memmap.PtrUint32(0x5D4594, 1316532) = uint32(a3)
	if a3 == 1 || a3 == 3 {
		a4p := (*C.int2)(unsafe.Pointer(a4))
		*memmap.PtrUint16(0x5D4594, 1316432) = uint16(a4p.field_0)
		*memmap.PtrUint16(0x5D4594, 1316434) = uint16(a4p.field_4)
		v14 := int32(a1.field_0)
		v15 := int32(a2.field_0)
		v16 := v14 - v15
		if v16 < 0 {
			v16 = v15 - v14
		}
		v17 := int32(a1.field_4)
		v18 := int32(a2.field_4)
		v19 := v17 - v18
		if v19 < 0 {
			v19 = v18 - v17
		}
		if v16 <= v19 {
			if v17 >= v18 {
				*memmap.PtrUint32(0x5D4594, 1316500) = 3
			} else {
				*memmap.PtrUint32(0x5D4594, 1316500) = 2
			}
		} else {
			if v14 >= v15 {
				*memmap.PtrUint32(0x5D4594, 1316500) = 1
			} else {
				*memmap.PtrUint32(0x5D4594, 1316500) = 0
			}
		}
	}
	v22 := C.int(int32(uint32(uint16(a1.field_0)) | (uint32(uint16(a1.field_4)) << 16)))
	v21 := C.int(int32(uint32(uint16(a2.field_0)) | (uint32(uint16(a2.field_4)) << 16)))
	if a6 != 0 {
		C.dword_5d4594_1316492 = 1
		C.dword_5d4594_1316472 = C.dword_5d4594_1316456
		*memmap.PtrUint32(0x5D4594, 1316508) = 0
		nox_xxx_drawLightningStep_4BB070(v22, v21)
		C.dword_5d4594_1316492 = 1
		C.dword_5d4594_1316472 = C.dword_5d4594_1316452
		nox_xxx_drawLightningStep_4BB070(v22, v21)
	}
	result := a7
	if a7 != 0 {
		C.dword_5d4594_1316492 = 1
		C.dword_5d4594_1316472 = C.dword_5d4594_1316436
		*memmap.PtrUint32(0x5D4594, 1316440) = uint32(C.dword_5d4594_1316484)
		*memmap.PtrUint32(0x5D4594, 1316508) = 1
		result = nox_xxx_drawLightningStep_4BB070(v22, v21)
	}
	return result
}

func lightningEndpoints284(a1 *C.int, dr *C.nox_drawable) (a1a, a2a, v18, a3 C.int2, ok bool) {
	vp := (*noxrender.Viewport)(unsafe.Pointer(a1))
	bolt := (*boltData)(unsafe.Pointer(&asDrawable(dr).Union))
	if bolt.Mode == 0 {
		v2 := int32(vp.Screen.Min.X)
		v3 := int32(vp.World.Min.X)
		v4 := int32(vp.World.Min.Y)
		v19 := int32(vp.Screen.Min.Y)
		v18.field_0 = C.int(binary.LittleEndian.Uint16(bolt.Endpoints[0:]))
		a1a.field_0 = C.int(int32(v18.field_0) + v2 - v3)
		v6 := int32(binary.LittleEndian.Uint16(bolt.Endpoints[4:]))
		v18.field_4 = C.int(binary.LittleEndian.Uint16(bolt.Endpoints[2:]))
		a1a.field_4 = C.int(v19 - v4 + int32(v18.field_4) - 20)
		a3.field_0 = C.int(v6)
		a2a.field_0 = C.int(v2 + v6 - v3)
		a3.field_4 = C.int(binary.LittleEndian.Uint16(bolt.Endpoints[6:]))
		a2a.field_4 = C.int(int32(a3.field_4) - v4 + v19 - 20)
		return a1a, a2a, v18, a3, true
	}
	c1 := binary.LittleEndian.Uint32(bolt.Endpoints[0:])
	var v8 *C.nox_drawable
	if C.nox_xxx_netTestHighBit_578B70(C.uint(c1)) != 0 {
		v8 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(c1))
	} else {
		v8 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(c1))
	}
	c2 := binary.LittleEndian.Uint32(bolt.Endpoints[4:])
	var v9 *C.nox_drawable
	if C.nox_xxx_netTestHighBit_578B70(C.uint(c2)) != 0 {
		v9 = C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(c2))
	} else {
		v9 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(c2))
	}
	if v8 == nil || v9 == nil {
		return a1a, a2a, v18, a3, false
	}
	v8p := asDrawable(v8).PosVec
	v9p := asDrawable(v9).PosVec
	v10 := int32(vp.World.Min.X)
	v11 := int32(vp.Screen.Min.X) - v10
	v12 := int32(vp.World.Min.Y)
	v13 := int32(vp.Screen.Min.Y)
	a1a.field_0 = C.int(int32(vp.Screen.Min.X) + int32(v8p.X) - v10)
	a1a.field_4 = C.int(v13 + int32(v8p.Y) - v12 - 20)
	v18.field_0 = C.int(int32(v8p.X))
	v18.field_4 = C.int(int32(v8p.Y))
	a2a.field_0 = C.int(int32(v9p.X) + v11)
	a2a.field_4 = C.int(int32(v9p.Y) - v12 + v13 - 20)
	a3.field_0 = C.int(int32(v9p.X))
	a3.field_4 = C.int(int32(v9p.Y))
	return a1a, a2a, v18, a3, true
}

//export nox_thing_lightning_draw
func nox_thing_lightning_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	a1a, a2a, v18, a3, ok := lightningEndpoints284(a1, dr)
	if !ok {
		return 1
	}
	C.dword_5d4594_1316452 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316428))
	C.dword_5d4594_1316436 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316464))
	C.dword_5d4594_1316456 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316424))
	C.dword_5d4594_1316484 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316488))
	*memmap.PtrUint8(0x5D4594, 1316420) = 1
	nox_xxx_lightningProc2_4BAE60(&a1a, &a2a, 2, nil, 1, 1, 1)
	if C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.nox_xxx_makeLightningParticles_4999D0(C.int(*memmap.PtrInt32(0x5D4594, 1316520)), &v18, &a3)
	}
	return 1
}

//export nox_thing_chain_lightning_bolt_draw
func nox_thing_chain_lightning_bolt_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	vp := (*noxrender.Viewport)(unsafe.Pointer(a1))
	bolt := (*boltData)(unsafe.Pointer(&asDrawable(dr).Union))
	var a1a, a2a, v19, a3 C.int2
	if bolt.Mode == 0 {
		v2 := int32(binary.LittleEndian.Uint16(bolt.Endpoints[0:]))
		v3 := int32(vp.Screen.Min.X)
		v4 := int32(vp.World.Min.X)
		v5 := int32(vp.World.Min.Y)
		v6 := int32(vp.Screen.Min.Y)
		v19.field_0 = C.int(v2)
		a1a.field_0 = C.int(v2 + v3 - v4)
		v7lo := int32(binary.LittleEndian.Uint16(bolt.Endpoints[2:]))
		a2a.field_0 = C.int(v3 + int32(binary.LittleEndian.Uint16(bolt.Endpoints[4:])) - v4)
		v19.field_4 = C.int(v7lo)
		v8 := int32(binary.LittleEndian.Uint16(bolt.Endpoints[6:]))
		a1a.field_4 = C.int(v6 - v5 + v7lo - 20)
		a3.field_0 = C.int(v8)
		a2a.field_4 = C.int(v8 - v5 + v6 - 20)
	} else {
		var ok bool
		a1a, a2a, v19, a3, ok = lightningEndpoints284(a1, dr)
		if !ok {
			return 1
		}
	}
	C.dword_5d4594_1316452 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316428))
	C.dword_5d4594_1316436 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316464))
	C.dword_5d4594_1316456 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316424))
	C.dword_5d4594_1316484 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316488))
	*memmap.PtrUint8(0x5D4594, 1316420) = 1
	nox_xxx_lightningProc2_4BAE60(&a1a, &a2a, 2, nil, 1, 1, 1)
	if C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.nox_xxx_makeLightningParticles_4999D0(C.int(*memmap.PtrInt32(0x5D4594, 1316520)), &v19, &a3)
	}
	return 1
}

//export nox_thing_energy_bolt_draw
func nox_thing_energy_bolt_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	v22 := int8((*boltData)(unsafe.Pointer(&asDrawable(dr).Union)).Lifetime[0])
	a1a, a2a, v20, a3, ok := lightningEndpoints284(a1, dr)
	if !ok {
		return 1
	}
	*memmap.PtrUint8(0x5D4594, 1316420) = uint8(2 * (int32(v22) + 127))
	C.dword_5d4594_1316436 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316496))
	C.dword_5d4594_1316484 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316468))
	nox_xxx_lightningProc2_4BAE60(&a1a, &a2a, 2, nil, 0, 0, 1)
	if C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.nox_xxx_makeLightningParticles_4999D0(C.int(*memmap.PtrInt32(0x5D4594, 1316524)), &v20, &a3)
	}
	return 1
}

//export nox_thing_green_bolt_draw
func nox_thing_green_bolt_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	bolt := (*boltData)(unsafe.Pointer(&asDrawable(dr).Union))
	if bolt.Mode == 0 {
		v2 := binary.LittleEndian.Uint32(bolt.Lifetime[:])
		if v2 != 0 {
			v3 := v2 - 1
			binary.LittleEndian.PutUint32(bolt.Lifetime[:], v3)
			if v3 == 0 {
				C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
				return 0
			}
		}
	}
	a1a, a2a, v20, a3, ok := lightningEndpoints284(a1, dr)
	if !ok {
		return 1
	}
	C.dword_5d4594_1316452 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316444))
	C.dword_5d4594_1316436 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316504))
	C.dword_5d4594_1316456 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316460))
	C.dword_5d4594_1316484 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1316480))
	*memmap.PtrUint8(0x5D4594, 1316420) = 1
	nox_xxx_lightningProc2_4BAE60(&a1a, &a2a, 2, nil, 1, 1, 1)
	if C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.nox_xxx_makeLightningParticles_4999D0(C.int(*memmap.PtrInt32(0x5D4594, 1316528)), &v20, &a3)
	}
	return 1
}

func nox_go_sprintf_addrport_284(dst *C.char, addr *C.char, port C.ushort) C.int {
	return C.int(noxSprintfG(unsafe.Pointer(dst), "%s:%d", addr, port))
}

func nox_go_swprintf_4417E0_284(dst *C.wchar2_t, s *C.char) {
	noxSwprintfG(unsafe.Pointer(dst), "%-20.20S\t\t", s)
}

func nox_go_swprintf_S_284(dst *C.wchar2_t, s *C.uint8_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%S", s)
}

func nox_go_swprintf_s_space_284(dst *C.wchar2_t, s *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s ", s)
}

func nox_go_swprintf_fmt_int_284(dst *C.wchar2_t, fmt *C.wchar2_t, v C.int) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), v)
}

type boltData struct {
	Mode      byte
	Lifetime  [4]byte
	Endpoints [8]byte
}
