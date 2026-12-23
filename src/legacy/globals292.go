package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME5_2.h"
#include "client__gui__guivote.h"
#include "client__network__cdecode.h"
#include "client__network__deathmsg.h"
#include "common__net_list.h"

extern uint32_t dword_5d4594_1197308;
extern uint32_t dword_5d4594_1197316;
extern uint32_t dword_5d4594_1197320;
extern uint32_t dword_5d4594_1197324;
extern uint32_t dword_5d4594_1197328;
extern uint32_t dword_5d4594_1197352;
extern uint32_t dword_5d4594_1197356;
extern uint32_t dword_5d4594_1197372;
extern void* nox_alloc_chat_1197364;
extern uint32_t dword_5d4594_1203832;
extern uint32_t dword_5d4594_1203836;
extern uint32_t dword_5d4594_1203840;
extern uint32_t nox_color_white_2523948;
extern int nox_win_width;
extern int nox_win_height;
*/
import "C"
import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_guiKick_48D0A0
func nox_xxx_guiKick_48D0A0(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 != 16391 {
		return 0
	}
	v4 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) - 4311
	if v4 != 0 {
		if v4 == 1 {
			C.sub_48CAD0()
		}
	} else {
		if C.dword_5d4594_1197308 != 4 {
			if C.dword_5d4594_1197308 == 2 {
				C.sub_48D340()
				C.sub_48CAD0()
			} else if C.dword_5d4594_1197308 == 0 || C.dword_5d4594_1197308 == 1 || C.dword_5d4594_1197308 == 3 {
				sub_48D120()
				C.sub_48CAD0()
			}
		} else {
			sub_48D410()
		}
	}
	C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	return 1
}

//export sub_48D120
func sub_48D120() C.int {
	C.dword_5d4594_1197328 = C.dword_5d4594_1197324
	copy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1195512)), 0x700),
		unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1193720)), 0x700))
	C.dword_5d4594_1197324 = 0
	win := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1197316)))
	for _, i := range selectedPlayers(win) {
		v4 := (*C.wchar2_t)(unsafe.Pointer(uintptr(C.nox_window_call_field_94_fnc(win, 16406, C.int(i), 0, nil, 0))))
		if v4 != nil {
			dst := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, uintptr(1193720+56*C.dword_5d4594_1197324)))
			C.nox_wcscpy(dst, v4)
			C.dword_5d4594_1197324++
		}

	}
	oldCnt := int32(C.dword_5d4594_1197328)
	for v0 := int32(0); v0 < oldCnt; v0++ {
		v5 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, uintptr(1195512+56*v0)))
		curCnt := int32(C.dword_5d4594_1197324)
		if curCnt <= 0 {
			nox_xxx_voteSend_48D260(v5)
		} else {
			found := false
			for v6 := int32(0); v6 < curCnt; v6++ {
				v7 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, uintptr(1193720+56*v6)))
				if C.nox_wcscmp(v5, v7) == 0 {
					found = true
					break
				}
			}
			if !found {
				nox_xxx_voteSend_48D260(v5)
			}
		}
	}
	result := C.int(C.dword_5d4594_1197324)
	for v9 := int32(0); v9 < int32(C.dword_5d4594_1197324); v9++ {
		v10 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, uintptr(1193720+56*v9)))
		oCnt := int32(C.dword_5d4594_1197328)
		if oCnt <= 0 {
			nox_xxx_netSendRenameMb_48D2D0(v10)
		} else {
			found := false
			for v11 := int32(0); v11 < oCnt; v11++ {
				v12 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, uintptr(1195512+56*v11)))
				if C.nox_wcscmp(v10, v12) == 0 {
					found = true
					break
				}
			}
			if !found {
				nox_xxx_netSendRenameMb_48D2D0(v10)
			}
		}
		result = C.int(C.dword_5d4594_1197324)
	}
	return result
}

//export nox_xxx_voteSend_48D260
func nox_xxx_voteSend_48D260(a1 *C.wchar2_t) *C.char {
	result := unsafe.Pointer(C.nox_common_playerInfoGetFirst_416EA0())
	for result != nil {
		if C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&AsPlayerP(result).NameFinal[0])), a1) == 0 {
			pkt, free := alloc.New(playerNameRequest{})
			defer free()
			pkt.Op, pkt.Action = 0xee, 2
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), a1)
			return (*C.char)(intPtr(C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(unsafe.Pointer(pkt)), 52)))
		}
		result = unsafe.Pointer(C.nox_common_playerInfoGetNext_416EE0((*C.nox_playerInfo)(result)))
	}
	return nil
}

//export nox_xxx_netSendRenameMb_48D2D0
func nox_xxx_netSendRenameMb_48D2D0(a1 *C.wchar2_t) *C.char {
	result := unsafe.Pointer(C.nox_common_playerInfoGetFirst_416EA0())
	for result != nil {
		if C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&AsPlayerP(result).NameFinal[0])), a1) == 0 {
			pkt, free := alloc.New(playerNameRequest{})
			defer free()
			pkt.Op, pkt.Action = 0xee, 0
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), a1)
			return (*C.char)(intPtr(C.nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(unsafe.Pointer(pkt)), 52)))
		}
		result = unsafe.Pointer(C.nox_common_playerInfoGetNext_416EE0((*C.nox_playerInfo)(result)))
	}
	return nil
}

//export sub_48D410
func sub_48D410() *C.uint32_t {
	win := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1197320)))
	result := C.nox_window_call_field_94_fnc(win, 16404, 0, 0, nil, 0)
	if result == 0 {
		return (*C.uint32_t)(unsafe.Pointer(C.sub_48CB10(2)))
	}
	if result == 1 {
		return (*C.uint32_t)(unsafe.Pointer(C.sub_48CB10(3)))
	}
	return (*C.uint32_t)(unsafe.Pointer(uintptr(result)))
}

//export sub_48D5A0
func sub_48D5A0(a1 C.int) *C.uint32_t {
	p1 := (*sequenceMessage)(intPtr(a1))
	seq := p1.Seq.value()
	res := intPtr(C.sub_48D4F0(C.ushort(memmap.Uint16(0x5D4594, 1197360)), C.ushort(seq)))
	if res == nil {
		res = intPtr(C.sub_48D560(C.ushort(seq)))
		if res == nil {
			n := int(p1.Size)
			v2 := C.calloc(C.size_t(n+32), 1)
			if v2 == nil {
				return nil
			}
			C.sub_425770(v2)
			packet := (*queuedPacket)(v2)
			packet.Seq = uint32(seq)
			packet.Size = uint16(n)
			packet.Ticks = uint64(C.nox_platform_get_ticks())
			copy(unsafe.Slice(&packet.Payload[0], n), unsafe.Slice(&p1.Payload[0], n))
			if memmap.Uint16(0x5D4594, 1197360) == seq {
				C.dword_5d4594_1197352 = C.uint32_t(uintptr(v2))
			}
			res = intPtr(C.sub_425790((*C.int)(memmap.PtrOff(0x5D4594, 1197340)), (*C.uint32_t)(v2)))
		}
	}
	return (*C.uint32_t)(res)
}

//export sub_48D660
func sub_48D660() C.int {
	v0 := uint64(C.dword_5d4594_1197352)
	if C.dword_5d4594_1197352 == 0 && C.dword_5d4594_1197356 != 0 {
		p56 := u32Ptr(uint32(C.dword_5d4594_1197356))
		v0 = uint64(C.nox_platform_get_ticks()) - (*queuedPacket)(p56).Ticks
		if v0 > 0x7530 {
			*memmap.PtrUint16(0x5D4594, 1197360) = uint16((*queuedPacket)(p56).Seq)
			C.dword_5d4594_1197352 = C.dword_5d4594_1197356
			next := C.nox_common_list_getNextSafe_4258A0((*C.nox_list_item_t)(p56))
			v0 = uint64(uintptr(unsafe.Pointer(next)))
			C.dword_5d4594_1197356 = C.uint32_t(v0)
		}
	}
	v1 := u32Ptr(uint32(C.dword_5d4594_1197352))
	for v1 != nil {
		v0 = uint64((*queuedPacket)(v1).Seq)
		if uint32(v0) != uint32(memmap.Uint16(0x5D4594, 1197360)) {
			break
		}
		v2 := unsafe.Pointer(C.nox_common_list_getNextSafe_4258A0((*C.nox_list_item_t)(v1)))
		if v2 == nil {
			v2 = unsafe.Pointer(C.nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1197340))))
			if v2 == v1 {
				v2 = nil
			}
		}
		C.nox_xxx_netOnPacketRecvCli_48EA70(31, (*C.uchar)(unsafe.Pointer(&(*queuedPacket)(v1).Payload[0])), C.int((*queuedPacket)(v1).Size))
		*memmap.PtrUint16(0x5D4594, 1197360)++
		C.nox_common_list_remove_425920(v1)
		C.free(v1)
		v1 = v2
	}
	C.dword_5d4594_1197356 = C.uint32_t(uintptr(v1))
	C.dword_5d4594_1197352 = 0
	return C.int(uint32(v0))
}

type textBubblePacket292 struct {
	Op        byte
	NetCode   wireUint16
	Field3    byte
	PosPacked wireUint32
	Length    byte
	Duration  wireUint16
}

//export nox_xxx_createTextBubble_48D880
func nox_xxx_createTextBubble_48D880(a1p unsafe.Pointer, a2 *C.wchar2_t) {
	pkt := (*textBubblePacket292)(a1p)
	netCode := pkt.NetCode.value()
	v2 := (*C.nox_chat_bubble_t)(intPtr(C.nox_xxx_netCode2ChatBubble_48D850(C.int(netCode))))
	v3 := false
	if v2 == nil {
		v2 = (*C.nox_chat_bubble_t)(C.nox_alloc_class_new_obj_zero((*C.nox_alloc_class)(C.nox_alloc_chat_1197364)))
		if v2 == nil {
			return
		}
		v3 = true
	}
	C.nox_wcscpy(&v2.text[0], a2)
	v2.field_636 = C.uint32_t(pkt.Length)
	*(*uint32)(unsafe.Pointer(&v2.field_644)) = binary.LittleEndian.Uint32(pkt.PosPacked[:])
	v2.net_code = C.uint32_t(netCode)
	var v6 uint32
	if dur := pkt.Duration.value(); dur != 0 {
		v6 = uint32(dur)
	} else {
		v5 := int32(v2.field_636) / 8
		if v5 >= 8 {
			v5 = 8
		}
		v6 = uint32(C.gameFPS()) * uint32(v5+2)
	}
	v2.frame = C.uint32_t(uint32(C.gameFrame()) + v6)
	if v3 {
		if memmap.Uint32(0x5D4594, 1197368) != 0 {
			tail := (*C.nox_chat_bubble_t)(u32Ptr(uint32(C.dword_5d4594_1197372)))
			tail.next = v2
			v2.prev = tail
			v2.next = nil
			C.dword_5d4594_1197372 = C.uint32_t(uintptr(unsafe.Pointer(v2)))
		} else {
			*memmap.PtrUint32(0x5D4594, 1197368) = uint32(uintptr(unsafe.Pointer(v2)))
			C.dword_5d4594_1197372 = C.uint32_t(uintptr(unsafe.Pointer(v2)))
			v2.prev = nil
			v2.next = nil
		}
	}
}

//export sub_48D990
func sub_48D990(a1p *C.nox_draw_viewport_t) {
	v22 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v1 := v22 / 2
	C.sub_437260()
	sub_48DCF0((*C.uint32_t)(unsafe.Pointer(a1p)))
	v2 := (*C.nox_chat_bubble_t)(u32Ptr(memmap.Uint32(0x5D4594, 1197368)))
	if v2 == nil {
		C.sub_437290()
		return
	}
	for v2 != nil {
		v30 := v2
		if v2.visible != 0 {
			v3 := u32Ptr(uint32(v2.drawable))
			v21 := C.int(C.nox_color_white_2523948)
			var v20 *C.uint16_t
			if v3 != nil && uint8(AsDrawableP(v3).ObjClass)&4 != 0 {
				v4 := unsafe.Pointer(C.nox_xxx_objGetTeamByNetCode_418C80(C.int(AsDrawableP(v3).NetCode32)))
				v5 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(v2.net_code)))
				if v5 != nil {
					v20 = (*C.uint16_t)(unsafe.Pointer(&AsPlayerP(v5).NameFinal[0]))
				}
				if v4 != nil {
					v6 := unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int((*server.ObjectTeam)(v4).ID)))
					if v6 != nil {
						v21 = C.int(C.nox_xxx_materialGetTeamColor_418D50((*C.nox_team_t)(v6)))
					}
				}
			}
			v8 := int32(v2.x)
			v18 := int32(v2.y)
			for i := 0; i < 2; i++ {
				var v9 C.int
				if i != 0 {
					v9 = C.int(memmap.Uint32(0x85B3FC, 956))
					v8--
					v18--
				} else {
					v9 = C.int(memmap.Uint32(0x852978, 4))
				}
				C.nox_client_drawSetColor_434460(v9)
				v23 := v8 - v1
				C.nox_client_drawAddPoint_49F500(C.int(v8), C.int(v18-v1))
				C.nox_client_drawAddPoint_49F500(C.int(v8-v1), C.int(v18))
				C.nox_client_drawLineFromPoints_49E4B0()
				v10 := int32(v30.width)
				v11 := v10 + v8
				v24 := v10 + v8
				C.nox_client_drawAddPoint_49F500(C.int(v8), C.int(v18-v1))
				C.nox_client_drawAddPoint_49F500(C.int(v11), C.int(v18-v1))
				C.nox_client_drawLineFromPoints_49E4B0()
				v12 := v1 + v11
				C.nox_client_drawAddPoint_49F500(C.int(v12), C.int(v18))
				C.nox_client_drawAddPoint_49F500(C.int(v24), C.int(v18-v1))
				C.nox_client_drawLineFromPoints_49E4B0()
				v25 := v12
				v27 := v18 + int32(v30.height)
				C.nox_client_drawAddPoint_49F500(C.int(v12), C.int(v18))
				C.nox_client_drawAddPoint_49F500(C.int(v12), C.int(v27))
				C.nox_client_drawLineFromPoints_49E4B0()
				v13 := v1 + v27
				v14 := v12 - v1
				C.nox_client_drawAddPoint_49F500(C.int(v14), C.int(v1+v27))
				C.nox_client_drawAddPoint_49F500(C.int(v25), C.int(v27))
				C.nox_client_drawLineFromPoints_49E4B0()
				if v30.field_664 != 0 {
					v28 := v1 + v27
					v26 := v1 + v8 + int32(v30.width)/2
					C.nox_client_drawAddPoint_49F500(C.int(v14), C.int(v13))
					C.nox_client_drawAddPoint_49F500(C.int(v26), C.int(v13))
					C.nox_client_drawLineFromPoints_49E4B0()
					v15 := v22 + v13
					v29 := v8 + int32(v30.width)/2
					C.nox_client_drawAddPoint_49F500(C.int(v29), C.int(v15))
					C.nox_client_drawAddPoint_49F500(C.int(v26), C.int(v28))
					C.nox_client_drawLineFromPoints_49E4B0()
					v16 := v8 + int32(v30.width)/2 - v1
					C.nox_client_drawAddPoint_49F500(C.int(v29), C.int(v15))
					v13 = v28
					C.nox_client_drawAddPoint_49F500(C.int(v16), C.int(v28))
					C.nox_client_drawLineFromPoints_49E4B0()
					C.nox_client_drawAddPoint_49F500(C.int(v8), C.int(v28))
					C.nox_client_drawAddPoint_49F500(C.int(v16), C.int(v28))
				} else {
					C.nox_client_drawAddPoint_49F500(C.int(v8), C.int(v13))
					C.nox_client_drawAddPoint_49F500(C.int(v14), C.int(v13))
				}
				C.nox_client_drawLineFromPoints_49E4B0()
				C.nox_client_drawAddPoint_49F500(C.int(v8), C.int(v13))
				C.nox_client_drawAddPoint_49F500(C.int(v23), C.int(v13-v1))
				C.nox_client_drawLineFromPoints_49E4B0()
				C.nox_client_drawAddPoint_49F500(C.int(v23), C.int(v13-v1-int32(v30.height)))
				C.nox_client_drawAddPoint_49F500(C.int(v23), C.int(v13-v1))
				C.nox_client_drawLineFromPoints_49E4B0()
			}
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			C.nox_xxx_drawSetColor_4343E0(C.int(memmap.Int32(0x852978, 4)))
			C.nox_xxx_drawStringWrapHL_43FD00(nil, (*C.wchar2_t)(unsafe.Pointer(&v30.text[0])), C.int(v8), C.int(v18), 128, 0)
			if v20 != nil {
				C.nox_xxx_drawSetTextColor_434390(v21)
				C.nox_xxx_drawStringWrapHL_43FD00(nil, (*C.wchar2_t)(unsafe.Pointer(v20)), C.int(v8), C.int(v18-v22-1), 128, 0)
			}
		}
		v2 = v30.next
	}
	C.sub_437290()
}

//export sub_48DCF0
func sub_48DCF0(a1 *C.uint32_t) {
	v24 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v2 := (*C.nox_chat_bubble_t)(u32Ptr(memmap.Uint32(0x5D4594, 1197368)))
	p3 := unsafe.Pointer(a1)
	vp := asViewportP(p3)
	v4 := int32(0)
	for v2 != nil {
		v5 := C.int(v2.net_code)
		v25 := v2.next
		v2.index = C.uint32_t(v4)
		v4++
		v2.drawable = 0
		var v8 unsafe.Pointer
		if C.nox_xxx_netTestHighBit_578B70(C.uint(v5)) != 0 {
			v7 := C.nox_xxx_netClearHighBit_578B30(C.short(v2.net_code))
			v8 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(v7)))
		} else {
			v9 := C.nox_xxx_netClearHighBit_578B30(C.short(v2.net_code))
			v8 = unsafe.Pointer(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(C.int(v9)))
		}
		v2.drawable = C.uint32_t(uintptr(v8))
		if v8 != nil {
			v2.field_644 = C.uint16_t(AsDrawableP(v8).PosVec.X)
			v2.field_646 = C.uint16_t(AsDrawableP(v8).PosVec.Y)
		}
		v2.x = C.uint32_t(int32(vp.Screen.Min.X) + int32(v2.field_644) - int32(vp.World.Min.X))
		v2.y = C.uint32_t(int32(vp.Screen.Min.Y) + int32(v2.field_646) - int32(vp.World.Min.Y))
		C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(&v2.text[0])), (*C.int)(unsafe.Pointer(&v2.width)), (*C.int)(unsafe.Pointer(&v2.height)), 128)
		if v2.width > 128 {
			v2.width = 128
		}
		v2.x = C.uint32_t(int32(v2.x) + int32(v2.width)/-2)
		v2.y = C.uint32_t(int32(v2.y) - 64 - int32(v2.height))
		v2.visible = 1
		v2.field_664 = 1
		if C.nox_common_gameFlags_check_40A5C0(2048) {
			v14 := int32(v2.x)
			v15 := int32(v2.y) - 64
			if v14 < int32(vp.Screen.Min.X) || v14 > int32(vp.Screen.Max.X) || v15 < int32(vp.Screen.Min.Y) || v15 > int32(vp.Screen.Max.Y) {
				v2.visible = 0
				v2.field_664 = 0
			}
		}
		if v2.visible != 0 {
			v16 := int32(vp.Screen.Min.X) + v24
			v17 := int32(v2.x)
			if v17 < v16 {
				v2.x = C.uint32_t(v16)
				v2.field_664 = 0
			} else {
				v18 := int32(vp.Screen.Max.X)
				if v24+v17+int32(v2.width) > v18 {
					v2.x = C.uint32_t(v18 - int32(v2.width) - v24)
					v2.field_664 = 0
				}
			}
			v19 := int32(vp.Screen.Min.Y) + 2*v24 + 2
			v20 := int32(v2.y)
			if v20 < v19 {
				v2.y = C.uint32_t(v19)
				v2.field_664 = 0
			} else {
				v21 := int32(vp.Screen.Max.Y)
				if v24+int32(v2.height)+v20 > v21 {
					v2.y = C.uint32_t(v21 - int32(v2.height) - v24)
					v2.field_664 = 0
				}
			}
			var a1a C.int4
			a1a.field_0 = C.int(v2.x)
			a1a.field_4 = C.int(v2.y)
			a1a.field_8 = C.int(int32(v2.x) + int32(v2.width))
			a1a.field_C = C.int(int32(v2.height) + int32(v2.y))
			sub_48E000(&a1a, &v2.field_664)
			v2.x = C.uint32_t(a1a.field_0)
			v2.y = C.uint32_t(a1a.field_4)
		}
		if int32(C.gameFrame()) > int32(v2.frame) {
			v22 := v2.prev
			if v22 != nil {
				v22.next = v2.next
			} else {
				*memmap.PtrUint32(0x5D4594, 1197368) = uint32(uintptr(unsafe.Pointer(v2.next)))
			}
			v23 := v2.next
			if v23 != nil {
				v23.prev = v2.prev
			} else {
				C.dword_5d4594_1197372 = C.uint32_t(uintptr(unsafe.Pointer(v2.prev)))
			}
			C.nox_alloc_class_free_obj_first((*C.nox_alloc_class)(C.nox_alloc_chat_1197364), unsafe.Pointer(v2))
		}
		v2 = v25
	}
	v2 = (*C.nox_chat_bubble_t)(u32Ptr(memmap.Uint32(0x5D4594, 1197368)))
	for v2 != nil {
		sub_48E240(C.int(uintptr(p3)), v2)
		v2 = v2.next
	}
}

//export sub_48E000
func sub_48E000(a1 *C.int4, a2 *C.uint32_t) C.bool {
	if a1.field_0 < 0 || a1.field_4 < 0 || a1.field_8 > C.nox_win_width || a1.field_C > C.nox_win_height {
		*a2 = 0
	}
	var v11 C.int4
	v11.field_0 = 0
	v11.field_4 = 0
	v11.field_8 = 563
	var v3 C.int
	if C.sub_467C80() != 0 {
		v11.field_C = 279
		v3 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v11)
		if v3 != 0 || func() bool {
			v3 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(&a1.field_8)), &v11)
			return v3 != 0
		}() {
			a1.field_4 = 279
			*a2 = 0
		}
	} else {
		v11.field_C = 55
		v3 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v11)
		if v3 != 0 {
			a1.field_4 = 55
			*a2 = 0
		} else {
			v3 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(&a1.field_8)), &v11)
			if v3 != 0 {
				a1.field_4 = 55
				*a2 = 0
			}
		}
	}
	if C.nox_client_getRenderGUI() != 0 {
		v11.field_0 = 0
		v11.field_C = C.nox_win_height
		v11.field_8 = 111
		v11.field_4 = C.nox_win_height - 127
		if C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v11) != 0 ||
			C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(&a1.field_8)), &v11) != 0 {
			a1.field_4 += v11.field_4 - a1.field_C
			*a2 = 0
		}
		v11.field_4 = C.nox_win_height - 74
		v11.field_0 = C.nox_win_width/2 - 160
		v11.field_8 = v11.field_0 + 320
		v11.field_C = C.nox_win_height
		if C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v11) != 0 ||
			C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(&a1.field_8)), &v11) != 0 {
			a1.field_4 += v11.field_4 - a1.field_C
			*a2 = 0
		}
		v11.field_8 = C.nox_win_width
		v11.field_0 = C.nox_win_width - 91
		v11.field_C = C.nox_win_height
		v11.field_4 = C.nox_win_height - 201
		if C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v11) != 0 ||
			C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(&a1.field_8)), &v11) != 0 {
			a1.field_4 += v11.field_4 - a1.field_C
			*a2 = 0
		}
		v3 = C.sub_4C3260()
		if v3 != 0 {
			v11.field_0 = C.nox_win_width - 87
			v11.field_4 = 0
			v11.field_8 = C.nox_win_width
			v11.field_C = 145
			v3 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), &v11)
			if v3 != 0 || func() bool {
				v3 = C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(&a1.field_8)), &v11)
				return v3 != 0
			}() {
				a1.field_4 = 145
				*a2 = 0
			}
		}
	}
	return v3 != 0
}

//export sub_48E240
func sub_48E240(a1 C.int, a2 *C.nox_chat_bubble_t) C.char {
	v2 := C.int(memmap.Uint8(0x5D4594, 1197368))
	head := (*C.nox_chat_bubble_t)(u32Ptr(memmap.Uint32(0x5D4594, 1197368)))
	if a2 != head && head != nil {
		v4 := false
		v5 := head
		for {
			v2 = C.int(v5.visible)
			if v2 != 0 {
				v2 = C.int(v5.index)
				if int32(v2) >= int32(a2.index) {
					break
				}
				v2 = C.sub_48E480(a2, v5)
				if v2 != 0 {
					v4 = true
					break
				}
			}
			v5 = v5.next
			if v5 == nil {
				return C.char(v2)
			}
		}
		if v5 != nil && v4 {
			var v6, v15 byte
			switch C.sub_48E530(C.int(int32(a2.x)+int32(a2.width)/2), C.int(int32(a2.y)+int32(a2.height)/2)) {
			case 17:
				v6 = byte(0xA0) // -96
				v15 = 8
			case 18:
				v6 = 48
				v15 = byte(0x8A) // -118
			case 20:
				v6 = byte(0x90) // -112
				v15 = 2
			case 33:
				v6 = byte(0xC0) // -64
				v15 = 44
			case 34:
				v6 = byte(0xF0) // -16
				v15 = 15
			case 36:
				v6 = byte(0xC0) // -64
				v15 = 19
			case 65:
				v6 = 96
				v15 = 4
			case 66:
				v6 = 48
				v15 = 69
			case 68:
				v6 = 80
				v15 = 1
			}
			var v12, v13 C.int
			v7 := 0
			for v7 < 8 {
				mask := byte(1 << v7)
				v2 = C.int(mask)
				if mask&v6 != 0 {
					C.sub_48E6A0(C.char(mask), a2, v5, &v12, &v13)
					v2 = sub_48E5C0(a2, v12, v13)
					if v2 != 0 {
						a2.x = C.uint32_t(v12)
						a2.y = C.uint32_t(v13)
						break
					}
				}
				v7++
			}
			if v7 == 8 {
				for v9 := 0; v9 < 8; v9++ {
					mask := byte(1 << v9)
					v2 = C.int(mask)
					if mask&v15 != 0 {
						C.sub_48E6A0(C.char(mask), a2, v5, &v12, &v13)
						v2 = sub_48E5C0(a2, v12, v13)
						if v2 != 0 {
							a2.x = C.uint32_t(v12)
							a2.y = C.uint32_t(v13)
							return C.char(v2)
						}
					}
				}
			}
		}
	}
	return C.char(v2)
}

//export sub_48E5C0
func sub_48E5C0(a1 *C.nox_chat_bubble_t, a2, a3 C.int) C.int {
	a2a := C.uint32_t(1)
	C.nox_xxx_guiFontHeightMB_43F320(nil)
	var a1a C.int4
	a1a.field_0 = a2
	a1a.field_4 = a3
	a1a.field_8 = a2 + C.int(a1.width)
	a1a.field_C = a3 + C.int(a1.height)
	sub_48E000(&a1a, &a2a)
	if a2a == 0 {
		return 0
	}
	v6 := (*C.nox_chat_bubble_t)(u32Ptr(memmap.Uint32(0x5D4594, 1197368)))
	for v6 != nil {
		if a1.visible != 0 {
			if v6.index >= a1.index {
				return 1
			}
			v7 := a1.x
			v8 := a1.y
			a1.x = C.uint32_t(a2)
			a1.y = C.uint32_t(a3)
			v9 := C.sub_48E480(a1, v6)
			a1.x = v7
			a1.y = v8
			if v9 != 0 {
				return 0
			}
		}
		v6 = v6.next
	}
	return 1
}

//export sub_4948B0
func sub_4948B0(a1 C.int) C.int {
	p1 := intPtr(a1)
	var v2 uint32
	if C.nox_common_gameFlags_check_40A5C0(1) {
		v1 := C.nox_common_gameFlags_getVal_40A5B0()
		v2 = uint32(uint16(C.nox_xxx_servGamedataGet_40A020(C.short(v1))))
	} else {
		p := unsafe.Pointer(C.nox_xxx_cliGamedataGet_416590(0))
		v2 = uint32((*server.Settings2)(p).Field54)
	}
	for i := unsafe.Pointer(C.nox_server_teamFirst_418B10()); i != nil; i = unsafe.Pointer(C.nox_server_teamNext_418B60((*C.nox_team_t)(i))) {
		if i == p1 {
			if !C.nox_common_gameFlags_check_40A5C0(1024) {
				(*server.Team)(i).Lessons = int(v2)
			}
		} else if !C.nox_common_gameFlags_check_40A5C0(1024) && int32((*server.Team)(i).Lessons) >= int32(v2) {
			(*server.Team)(i).Lessons = int(v2 - 1)
		}
	}
	var result C.int
	if C.nox_common_gameFlags_check_40A5C0(1) {
		j := unsafe.Pointer(C.nox_xxx_getFirstPlayerUnit_4DA7C0())
		for j != nil {
			if C.nox_xxx_teamCompare2_419180(unsafe.Pointer(&AsObjectP(j).TeamVal), C.uchar((*server.Team)(p1).IDVal)) == 0 {
				v7 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(AsObjectP(j).NetCode)))
				if v7 != nil && AsPlayerP(v7).Field3680&1 == 0 {
					if C.nox_common_gameFlags_check_40A5C0(1024) {
						if int32(AsPlayerP(v7).Field2140) < int32(v2) {
							AsPlayerP(v7).Field2140 = v2
						}
					} else if AsPlayerP(v7).Lessons >= int32(v2) {
						AsPlayerP(v7).Lessons = int32(v2 - 1)
					}
				}
			}
			j = unsafe.Pointer(C.nox_xxx_getNextPlayerUnit_4DA7F0((*C.nox_object_t)(j)))
		}
		result = C.int(uintptr(j))
	} else {
		k := unsafe.Pointer(C.nox_xxx_cliGetSpritePlayer_45A000())
		for k != nil {
			if C.nox_xxx_teamCompare2_419180(unsafe.Pointer(&AsDrawableP(k).TeamVal), C.uchar((*server.Team)(p1).IDVal)) == 0 {
				v10 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(AsDrawableP(k).NetCode32)))
				if v10 != nil && AsPlayerP(v10).Field3680&1 == 0 {
					if C.nox_common_gameFlags_check_40A5C0(1024) {
						if int32(AsPlayerP(v10).Field2140) < int32(v2) {
							AsPlayerP(v10).Field2140 = v2
						}
					} else if AsPlayerP(v10).Lessons >= int32(v2) {
						AsPlayerP(v10).Lessons = int32(v2 - 1)
					}
				}
			}
			k = unsafe.Pointer(C.sub_45A010((*C.nox_drawable)(k)))
		}
		result = C.int(uintptr(k))
	}
	return result
}

//export nox_xxx_netCliProcUpdateStream_494A60
func nox_xxx_netCliProcUpdateStream_494A60(a1 *C.uchar, a2 C.int, a3 *C.uint32_t) C.int {
	r := clientUpdate{data: (*byte)(unsafe.Pointer(a1))}
	unit, typ := readUpdateAlias(&r, r.next(), a2, -1)
	pt := r.point(false)
	flags := r.next()
	var frame byte
	if flags&0x80 != 0 {
		frame = r.next()
	}
	anim := r.next()
	if unit != 0 || typ != 0 {
		sprite := C.nox_xxx_spriteCreate_48E970(C.int(typ), C.ushort(unit), C.int(pt.X), C.int(pt.Y))
		if sprite != nil {
			d := AsDrawableP(unsafe.Pointer(sprite))
			d.Field_72 = uint32(C.gameFrame())
			d.AnimDir = updateDirection(flags)
			updateAnimation(d, anim, uint32(C.gameFrame()))
			C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(sprite))), C.int(frame))
		}
	}
	*(*image.Point)(unsafe.Pointer(a3)) = pt
	C.nox_xxx_cliUpdateCameraPos_435600(C.int(pt.X), C.int(pt.Y))
	return C.int(r.used)
}

func readUpdateAlias(r *clientUpdate, alias byte, player, expiry C.int) (uint16, uint16) {
	entries := memmap.PtrT[[255]server.PlayerNetData](0x5D4594, 1198020)
	if alias != 0xff {
		return entries[alias].Field0, entries[alias].Field2
	}
	ids := r.point(false)
	unit, typ := uint16(ids.X), uint16(ids.Y)
	slot := byte(C.nox_xxx_cliGenerateAlias_57B9A0(C.int(uintptr(unsafe.Pointer(entries))), C.int(unit), C.int(typ), C.uint(C.gameFrame())))
	if slot != 0xff {
		C.sub_57BA10(C.int(uintptr(unsafe.Pointer(&entries[slot]))), C.short(unit), C.short(typ), expiry)
		pkt, free := alloc.New(aliasPacket{})
		defer free()
		*pkt = makeAliasPacket(slot, unit, typ, uint32(expiry))
		C.nox_netlist_addToMsgListCli_40EBC0(player, 0, (*C.uchar)(unsafe.Pointer(pkt)), 10)
	}
	return unit, typ
}

//export nox_xxx_netCliUpdateStream2_494C30
func nox_xxx_netCliUpdateStream2_494C30(a1 *C.uchar, a2 C.int, a3 *C.int) *C.uchar {
	r := clientUpdate{data: (*byte)(unsafe.Pointer(a1))}
	alias := r.next()
	absolute := alias == 0
	if absolute {
		alias = r.next()
		if alias == 0 && unsafe.Slice(r.data, 3)[2] == 0 {
			return (*C.uchar)(u32Ptr(0xfffffffd))
		}
	}
	unit, typ := readUpdateAlias(&r, alias, a2, C.int(C.gameFrame()+60))
	pos := (*image.Point)(unsafe.Pointer(a3))
	if absolute {
		*pos = r.point(true)
	} else {
		*pos = pos.Add(r.delta())
	}
	if pos.X < 0 || pos.X > 6000 || pos.Y < 0 || pos.Y > 6000 {
		return (*C.uchar)(u32Ptr(uint32(-r.used)))
	}
	sprite := C.nox_xxx_spriteCreate_48E970(C.int(typ), C.ushort(unit), C.int(pos.X), C.int(pos.Y))
	if sprite == nil {
		return (*C.uchar)(u32Ptr(uint32(-r.used)))
	}
	d := AsDrawableP(unsafe.Pointer(sprite))
	d.Field_72 = uint32(C.gameFrame())
	if d.ObjClass&0x200000 != 0 {
		b := r.next()
		d.AnimDir = updateDirection(b)
		if b&0x80 != 0 {
			C.nox_xxx_spriteSetFrameMB_45AB80(C.int(uintptr(unsafe.Pointer(sprite))), C.int(r.next()))
		}
		anim := b & 0xf
		if d.ObjClass&4 != 0 {
			anim = r.next()
		}
		updateAnimation(d, anim, uint32(C.gameFrame()))
	} else {
		C.nox_xxx_sprite_49AA00_drawable((*C.nox_drawable)(unsafe.Pointer(sprite)))
	}
	*pos = d.PosVec
	return (*C.uchar)(u32Ptr(uint32(r.used)))
}

//export sub_495210
func sub_495210(a1 C.int) C.int {
	p1 := intPtr(a1)
	rep := (*deathReport)(p1)
	v1 := int32(C.dword_5d4594_1203836)
	if (v1+1)%100 == int32(C.dword_5d4594_1203840) {
		C.dword_5d4594_1203840 = C.uint32_t((int32(C.dword_5d4594_1203840) + 1) % 100)
	}
	if rep.Kind == 1 {
		v2 := uint32(rep.Cause)
		if v2 == memmap.Uint32(0x5D4594, 1203844) {
			rep.Cause = memmap.Uint16(0x5D4594, 1203856)
			v1 = int32(C.dword_5d4594_1203836)
		} else if v2 == memmap.Uint32(0x5D4594, 1203848) {
			rep.Cause = memmap.Uint16(0x5D4594, 1203852)
			v1 = int32(C.dword_5d4594_1203836)
		}
	}
	v3 := uintptr(24 * v1)
	*memmap.PtrUint32(0x5D4594, 1201428+v3) = uint32(rep.Killer)
	*memmap.PtrUint32(0x5D4594, 1201432+v3) = uint32(rep.Assist)
	*memmap.PtrUint32(0x5D4594, 1201436+v3) = uint32(rep.Victim)
	*memmap.PtrUint32(0x5D4594, 1201440+v3) = uint32(rep.Cause)
	*memmap.PtrUint32(0x5D4594, 1201444+v3) = uint32(rep.Kind)
	*memmap.PtrUint32(0x5D4594, 1201448+v3) = uint32(C.gameFrame())
	C.dword_5d4594_1203836 = C.uint32_t((v1 + 1) % 100)
	return C.sub_4952E0((*C.uint16_t)(p1))
}

//export sub_495430
func sub_495430() C.int {
	C.dword_5d4594_1203832 = 0
	C.nox_client_drawEnableAlpha_434560(0)
	C.sub_4345F0(0)
	C.nox_xxx_draw_434600(0)
	v0 := int32(C.dword_5d4594_1203840)
	v1 := int32(C.dword_5d4594_1203840)
	result := C.int(C.dword_5d4594_1203836)
	limit := int32(C.nox_win_height) / 4 / 36
	for v1 != int32(C.dword_5d4594_1203836) {
		if int32(C.dword_5d4594_1203832) > limit {
			break
		}
		if uint32(C.gameFrame())-memmap.Uint32(0x5D4594, uintptr(1201448+24*v0)) <= 0x5A {
			C.sub_495500((*C.int)(memmap.PtrOff(0x5D4594, uintptr(1201428+24*v1))))
			v0 = int32(C.dword_5d4594_1203840)
			C.dword_5d4594_1203832++
		} else {
			v0 = (v0 + 1) % 100
			C.dword_5d4594_1203840 = C.uint32_t(v0)
		}
		result = C.int(C.dword_5d4594_1203836)
		v1 = (v1 + 1) % 100
	}
	return result
}
