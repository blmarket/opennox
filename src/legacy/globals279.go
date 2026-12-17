package legacy

/*
#include <stdlib.h>
#include <string.h>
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
#include "GAME5_2.h"
#include "client__audio__audevent.h"
#include "common__magic__speltree.h"
#include "server__magic__plyrspel.h"
#include "server__mapgen__generate__populate.h"

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_black_2650656;
extern uint32_t nox_color_orange_2614256;
extern uint32_t dword_8531A0_2576;
extern uint32_t dword_8531A0_2572;
extern uint32_t dword_5d4594_1197308;
extern uint32_t dword_5d4594_1197332;
extern uint32_t dword_5d4594_1197316;
extern uint32_t dword_5d4594_1197320;
extern uint32_t dword_5d4594_1197324;
extern uint32_t dword_5d4594_1197312;
extern uint32_t dword_5d4594_527660;
extern unsigned int nox_player_netCode_85319C;
extern uint32_t dword_5d4594_2487580;

static int nox_go_window_call_94_279(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenParams279 struct {
	_             [60]byte
	DebugCrystals uint32
	_             [152]byte
	Exits         [4]C.nox_mapgen_prefabName_t
	ExitCnt       uint32
	ExitName      [60]C.char
	Field536      C.int
}

// ============================================================================
// 1. client__draw__fx.c
// ============================================================================

//export sub_499950
func sub_499950(a1 C.int, a2, a3 *C.int2, a4 C.ushort, a5 C.char) C.int {
	res := C.nox_xxx_spriteLoadAdd_45A360_drawable(a1, a2.field_0, a2.field_4)
	if res != nil {
		d := asDrawable(res)
		d.ZVal = uint16(a4)
		d.ZVal2 = 0
		d.VelZ = int8(a5)
		u := d.UnionEffect()
		u.Field_108 = uint32(a3.field_0)
		u.Field_109 = uint32(a3.field_4)
		rad := uint32(uint8(nox_common_randomIntMinMax_415FF0(3, 10, nil, 406)))
		u.Field_110 = (u.Field_110 & 0xff000000) | (rad << 16) | uint32(uint16(a4))
		C.nox_xxx_sprite_45A110_drawable(res)
	}
	return C.int(uintptr(unsafe.Pointer(res)))
}

//export nox_xxx_makeLightningParticles_4999D0
func nox_xxx_makeLightningParticles_4999D0(a1 C.int, a2, a3 *C.int2) C.int {
	v4 := int32(a3.field_0) - int32(a2.field_0)
	v5 := int32(a3.field_4) - int32(a2.field_4)
	v6 := int64(math.Sqrt(float64(v4*v4 + v5*v5)))
	v7 := int32(v6)
	ret := int32(v6)
	if v7 > 0 {
		ret = int32(nox_common_randomIntMinMax_415FF0(0, int(v7), nil, 437))
		v17 := ret
		for v17 <= v7 {
			v9 := int32(a2.field_0) + v4*v17/v7
			v10 := int32(a2.field_4) + v5*v17/v7
			pc := C.nox_xxx_spriteLoadAdd_45A360_drawable(a1, C.int(v9), C.int(v10))
			if pc != nil {
				d := asDrawable(pc)
				if int32(uintptr(unsafe.Pointer(pc))) != -432 {
					u := d.UnionEffect()
					u.Field_108 = uint32(v9 << 12)
					u.Field_109 = uint32(v10 << 12)
					d.Field_74_4 = uint8(nox_common_randomIntMinMax_415FF0(0, 255, nil, 458))
					u.Field_110 = uint32(nox_common_randomIntMinMax_415FF0(1, 3000, nil, 461))
					u.Field_112 = uint32(C.gameFrame()) + uint32(nox_common_randomIntMinMax_415FF0(5, 20, nil, 464))
					u.Field_111 = uint32(C.gameFrame())
				}
				d.ZVal = uint16(nox_common_randomIntMinMax_415FF0(15, 30, nil, 471))
				d.VelZ = int8(nox_common_randomIntMinMax_415FF0(-4, 4, nil, 472))
				C.nox_xxx_sprite_45A110_drawable(pc)
			}
			ret = int32(nox_common_randomIntMinMax_415FF0(8, 100, nil, 439))
			v17 += ret
		}
	}
	return C.int(ret)
}

//export sub_49A150
func sub_49A150(a1 *C.int2, a2 C.int, a3 C.uchar) C.int {
	ua3 := int32(uint8(a3))
	v3 := 2400*ua3/255 + 200
	result := 84215050 * ua3
	v5 := 10*ua3/255 + 5
	v8 := 180*ua3/255 + 10
	if v8 > 0 {
		for {
			pc := C.nox_xxx_spriteLoadAdd_45A360_drawable(a2, a1.field_0, a1.field_4)
			if pc != nil {
				d := asDrawable(pc)
				if int32(uintptr(unsafe.Pointer(pc))) != -432 {
					u := d.UnionEffect()
					u.Field_108 = uint32(d.PosVec.X) << 12
					u.Field_109 = uint32(d.PosVec.Y) << 12
					d.Field_74_4 = uint8(nox_common_randomIntMinMax_415FF0(0, 255, nil, 822))
					u.Field_110 = uint32(nox_common_randomIntMinMax_415FF0(1, int(v3), nil, 825))
					u.Field_112 = uint32(C.gameFrame()) + uint32(nox_common_randomIntMinMax_415FF0(int(v5), 96, nil, 828))
					u.Field_111 = uint32(C.gameFrame())
				}
				d.ZVal = uint16(nox_common_randomIntMinMax_415FF0(5, 15, nil, 834))
				d.ZVal2 = 0
				d.VelZ = int8(nox_common_randomIntMinMax_415FF0(0, 8, nil, 836))
				C.nox_xxx_sprite_45A110_drawable(pc)
			}
			v8--
			result = v8
			if v8 == 0 {
				break
			}
		}
	}
	return C.int(result)
}

// ============================================================================
// 2. server__magic__plyrspel.c
// ============================================================================

//export nox_xxx_abilGetError_4FB0B0_magic_plyrspel
func nox_xxx_abilGetError_4FB0B0_magic_plyrspel(a1 C.int) {
	keyPtr := *(*(*C.char))(memmap.PtrOff(0x587000, 216380+4*uintptr(int32(a1))))
	v1 := nox_strman_loadString_40F1D0(keyPtr, nil, nil, 86)
	nox_xxx_printCentered_445490(v1)
}

//export nox_xxx_spellGrantToPlayer_4FB550
func nox_xxx_spellGrantToPlayer_4FB550(a1p *C.nox_object_t, a2, a3, a4, a5 C.int) C.int {
	obj := asObjectS(a1p)
	a1 := uintptr(unsafe.Pointer(a1p))
	if !obj.Class().Has(object.ClassPlayer) {
		return 0
	}
	v6 := int32(a2)
	if v6 <= 0 || v6 >= 137 {
		k, freeK := alloc.CString("AwardSpellError")
		v8 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 339)
		freeK()
		nox_go_netSendLineMessage_279(C.int(a1), v8)
		return 0
	}
	v7 := obj.UpdateDataPlayer()
	pInfo := v7.Player
	curLvl := pInfo.SpellLvl[v6]
	if (bool(C.nox_common_gameFlags_check_40A5C0(6144)) && curLvl == 3) || curLvl == 5 {
		k, freeK := alloc.CString("MaxSpellLevel")
		v8 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 351)
		freeK()
		nox_go_netSendLineMessage_279(C.int(a1), v8)
		return 0
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		switch v6 {
		case 19, 34, 45, 46, 47, 48, 49, 117, 118, 119, 120, 121, 122, 123, 124, 125, 134:
			if pInfo.SpellLvl[v6] != 0 {
				k, freeK := alloc.CString("MaxSpellLevel")
				v8 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 386)
				freeK()
				nox_go_netSendLineMessage_279(C.int(a1), v8)
				return 0
			}
		}
	}
	lvl := pInfo.SpellLvl[v6] + 1
	if lvl > 5 {
		lvl = 5
	}
	pInfo.SpellLvl[v6] = lvl
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		pInfo = v7.Player
		if pInfo.SpellLvl[v6] > 3 {
			pInfo.SpellLvl[v6] = 3
		}
	}
	if a5 != 0 {
		v7.Player.SpellLvl[v6] = uint32(a5)
	}
	pInfo = v7.Player
	C.nox_xxx_playerAwardSpellProtectionCRC_56FCE0(C.int(pInfo.Prot4636), a2, C.int(pInfo.SpellLvl[v6]))

	var v20 C.int
	if bool(C.nox_xxx_spellHasFlags_424A50(a2, 4096)) {
		v20 = 0x2000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x4000)) {
		v20 = 0x8000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x10000)) {
		v20 = 0x20000
	}
	if v20 != 0 {
		for v11 := C.int(1); v11 < 137; v11++ {
			if bool(C.nox_xxx_spellHasFlags_424A50(v11, v20)) && bool(C.nox_xxx_spellIsValid_424B50(v11)) {
				pInfo = v7.Player
				var nv uint32
				if a5 != 0 {
					nv = uint32(a5)
				} else {
					nv = pInfo.SpellLvl[v11] + 1
				}
				if nv > 5 {
					nv = 5
				}
				pInfo.SpellLvl[v11] = nv
				if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					pInfo = v7.Player
					if pInfo.SpellLvl[v6] > 3 {
						pInfo.SpellLvl[v6] = 3
					}
				}
				pInfo = v7.Player
				C.nox_xxx_playerAwardSpellProtectionCRC_56FCE0(C.int(pInfo.Prot4636), a2, C.int(pInfo.SpellLvl[v11]))
			}
		}
	}
	if a3 != 0 {
		v15 := true
		C.nox_xxx_aud_501960(226, a1p, 0, 0)
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) && (v6 == 34 || bool(C.nox_xxx_spellHasFlags_424A50(a2, 86016))) {
			v15 = false
		}
		if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) || v7.Player.Field4792 != 0 {
			if v15 {
				C.nox_xxx_netSendRewardNotify_4FAD50(C.int(a1), 0, C.int(a1), C.char(a2))
				if C.sub_419E60(a1p) == 0 {
					for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
						v17 := asPlayerS(i).PlayerUnit
						if v17 != obj && v17 != nil {
							C.nox_xxx_netSendRewardNotify_4FAD50(C.int(uintptr(unsafe.Pointer(v17))), 0, C.int(a1), C.char(a2))
						}
					}
				}
			}
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) && a3 == 1 && a4 == 1 {
		if v7.Trade70 != nil {
			C.nox_xxx_shopExit_50F4C0((*C.nox_trade_session_t)(unsafe.Pointer(v7.Trade70)))
		}
	}
	C.nox_xxx_netSendSpellAward_4D7F90(C.int(a1), a2, C.char(a3), a4)
	return 1
}

// ============================================================================
// 3. client__gui__guijourn.c
// ============================================================================

//export nox_xxx_cliBuildJournalString_469BC0
func nox_xxx_cliBuildJournalString_469BC0() {
	v0 := AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576)))
	if v0 == nil {
		return
	}
	v1 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v2 := v0.Journal
	v12Ptr, freeV12 := alloc.New(C.int(0))
	defer freeV12()
	i := -v1
	for v2 != nil {
		key := "Journal:" + GoString((*C.char)(unsafe.Pointer(&v2.EntryBuf[0])))
		if len(key) > 75 {
			key = key[:75]
		}
		var prefix string
		switch v2.Field3 {
		case 2:
			k, freeK := alloc.CString("Journal:QuestLabel")
			prefix = GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 56))
			freeK()
		case 4:
			k, freeK := alloc.CString("Journal:CompletedLabel")
			prefix = GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 60))
			freeK()
		case 8:
			k, freeK := alloc.CString("Journal:HintLabel")
			prefix = GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 64))
			freeK()
		}
		kc, freeKC := alloc.CString(key)
		body := GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(kc)), nil, nil, 74))
		freeKC()
		full := prefix + " " + body
		wfull, freeW := alloc.CString16(full)
		C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(wfull)), nil, v12Ptr, 240)
		freeW()
		i += v1 + int32(*v12Ptr)
		v2 = v2.Next
	}
	if i <= 0 {
		*memmap.PtrUint32(0x5D4594, 1064848) = 0
	} else {
		*memmap.PtrUint32(0x5D4594, 1064848) = uint32(i)
	}
}

//export nox_xxx_guiDrawJournal_469D40
func nox_xxx_guiDrawJournal_469D40(xLeft, yTop, a3 C.int) {
	v3 := AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576)))
	v4 := int32(yTop) - int32(a3)
	if v3 == nil {
		return
	}
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
	C.nox_client_drawRectFilledOpaque_49CE30(xLeft, yTop, 260, 150)
	v5 := v3.Journal
	if v5 == nil {
		return
	}
	for next := v5.Next; next != nil; next = next.Next {
		v5 = next
	}
	v14 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v15Ptr, freeV15 := alloc.New(C.int(0))
	defer freeV15()
	for v5 != nil {
		key := "Journal:" + GoString((*C.char)(unsafe.Pointer(&v5.EntryBuf[0])))
		var v8 uint32
		var prefix string
		switch v5.Field3 {
		case 1:
			v8 = uint32(C.nox_color_white_2523948)
		case 2:
			v8 = *memmap.PtrUint32(0x85B3FC, 940)
			k, freeK := alloc.CString("Journal:QuestLabel")
			prefix = GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 135))
			freeK()
		case 4:
			v8 = *memmap.PtrUint32(0x85B3FC, 956)
			k, freeK := alloc.CString("Journal:CompletedLabel")
			prefix = GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 140))
			freeK()
		case 8:
			v8 = uint32(C.nox_color_yellow_2589772)
			k, freeK := alloc.CString("Journal:HintLabel")
			prefix = GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 145))
			freeK()
		default:
			v8 = uint32(C.dword_8531A0_2572)
		}
		kc, freeKC := alloc.CString(key)
		body := GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(kc)), nil, nil, 155))
		freeKC()
		full := prefix + " " + body
		wfull, freeW := alloc.CString16(full)
		C.nox_xxx_drawGetStringSize_43F840(nil, (*C.wchar2_t)(unsafe.Pointer(wfull)), nil, v15Ptr, 240)
		v13 := int32(*v15Ptr) + v4
		if v13 > int32(yTop) {
			C.nox_xxx_drawSetTextColor_434390(C.int(v8))
			C.nox_xxx_drawStringWrap_43FAF0(nil, (*C.wchar2_t)(unsafe.Pointer(wfull)), xLeft+10, C.int(v4), 240, 0)
		}
		freeW()
		v4 = v13 + v14
		if v4 > int32(yTop)+150 {
			break
		}
		v5 = v5.Prev
	}
}

// ============================================================================
// 4. client__audio__audevent.c
// ============================================================================

//export sub_451CF0
func sub_451CF0(a1 *C.uint32_t) C.int {
	inst := (*soundInstance)(unsafe.Pointer(a1))
	v1 := inst.Event
	result := int32(inst.Remaining)
	v3 := uint32(v1.Mode)
	if result != 0 {
		if (v3 & 2) != 0 {
			v5 := int32(nox_common_randomIntMinMax_415FF0(0, int(result-1), nil, 376))
			v6 := int32(inst.Remaining) - 1
			inst.Index = inst.Order[v5]
			for v7 := v5; v7 < v6; v7++ {
				inst.Order[v7] = inst.Order[v7+1]
				v6 = int32(inst.Remaining) - 1
			}
		} else {
			inst.Index++
		}
		v9 := int32(inst.Index)
		inst.Remaining--
		return C.sub_4BD710(C.int(uintptr(inst.Samples[v9])))
	} else if (v3 & 1) != 0 {
		if v1.Field60 != 0 {
			v4 := int32(inst.LoopCount) + 1
			inst.LoopCount = uint32(v4)
			if v4 >= v1.Field60 {
				return 0
			}
		}
		return C.sub_451CA0(a1)
	}
	return C.int(result)
}

//export sub_451DC0
func sub_451DC0(a1 C.int) C.int {
	inst := (*soundInstance)(unsafe.Pointer(uintptr(uint32(a1))))
	v1 := inst.Event
	result := int32(inst.Count)
	v3 := uint32(v1.Mode)
	if result != 0 {
		if v1.Field68 < 0x21 {
			return C.int(result)
		}
		C.sub_451F90(a1)
	}
	if (v3 & 4) != 0 {
		if v1.Field68 >= 0x21 {
			v5 := C.sub_451E80(a1)
			return C.sub_451F30(a1, v5)
		}
		res := int32(v1.Count)
		for i := int32(0); i < res; i++ {
			C.sub_451F30(a1, C.int(i))
			res = int32(v1.Count)
		}
		return C.int(res)
	} else if (v3 & 2) != 0 {
		v6 := C.int(nox_common_randomIntMinMax_415FF0(0, int(int32(v1.Count)-1), nil, 536))
		return C.sub_451F30(a1, v6)
	}
	return C.sub_451F30(a1, 0)
}

//export sub_452580
func sub_452580(a1 *C.uint32_t) C.int {
	inst := (*soundInstance)(unsafe.Pointer(a1))
	v1 := inst.Event
	if v1.Count == 0 {
		return 0
	}
	v3 := inst.Priority
	inst.LoopCount = 0
	r := (*C.nox_audio_voice_t)(unsafe.Pointer(C.sub_452810(C.int(v1.Priority+v3), 0)))
	inst.Voice = unsafe.Pointer(r)
	if r != nil {
		v4 := C.int(nox_common_randomIntMinMax_415FF0(int(v1.Field76), int(v1.Field80), nil, 1482))
		C.sub_486320(unsafe.Pointer(&r.field_16[8]), v4+100)
		C.sub_4BDB20(C.int(uintptr(unsafe.Pointer(r))))
		r.field_152 = C.uint32_t(uintptr(unsafe.Pointer(inst)))
		r.field_140 = unsafe.Pointer(C.sub_452770)
		r.field_144 = unsafe.Pointer(C.sub_4526F0)
		r.field_148 = unsafe.Pointer(C.sub_4526D0)
		inst.State = 1
		r.field_112 = unsafe.Pointer(&inst.Timers)
		if (v1.Mode & 8) != 0 {
			v5 := int32(nox_common_randomIntMinMax_415FF0(int(int32(v1.Field68)), int(int32(v1.Field72)), nil, 1497))
			if v5 > 33 {
				C.sub_452690(C.int(uintptr(unsafe.Pointer(inst))), C.longlong(v5), 1)
			}
		}
		return 1
	}
	return 0
}

//export sub_452770
func sub_452770(a1 *C.uint32_t) C.int {
	voice := (*C.nox_audio_voice_t)(unsafe.Pointer(a1))
	inst := (*soundInstance)(unsafe.Pointer(uintptr(voice.field_152)))
	v1 := (*C.uint32_t)(unsafe.Pointer(inst))
	v2 := sub_451CF0(v1)
	if inst.Event.Field72 < 0x21 {
		C.sub_4BDB90(voice, (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v2)))))
		return 0
	}
	C.sub_4BDB90(voice, nil)
	v4 := inst.Event
	if (v4.Mode&8) == 0 || v2 != 0 || inst.Field568 != 0 {
		v5 := uint32(nox_common_randomIntMinMax_415FF0(int(int32(v4.Field68)), int(int32(v4.Field72)), nil, 706))
		if v5 < 0x21 {
			C.sub_4BDB90(voice, (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v2)))))
			return 0
		}
		inst.Delay = v5
		inst.Ready = uint32(v2)
	}
	return 0
}

// ============================================================================
// 5. client__gui__guivote.c
// ============================================================================

//export sub_48CB10
func sub_48CB10(a1 C.int) *C.uint32_t {
	v25 := C.int(0)
	C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16399, 0, 0)
	C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16399, 0, 0)
	C.dword_5d4594_1197308 = C.uint32_t(a1)
	switch a1 {
	case 4:
		if C.dword_8531A0_2576 != 0 && AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576))).Field4792 == 0 {
			k1, free1 := alloc.CString("GUIVote.c:NotAllowedVote")
			v24 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 452)
			free1()
			k2, free2 := alloc.CString("guiquit.c:Vote")
			v2 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 451)
			free2()
			return (*C.uint32_t)(C.nox_xxx_dialogMsgBoxCreate_449A10(nil, v2, v24, 33, nil, nil))
		}
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197316))), 1)
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197320))), 0)
		v3 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197312))), 4301)
		k, freeK := alloc.CString("SelectVoteTopic")
		v4 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 465)
		freeK()
		C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v3))), C.int(uintptr(unsafe.Pointer(v4))))

		k1, free1 := alloc.CString("VoteTopicLabel")
		s1 := GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 468))
		free1()
		k2, free2 := alloc.CString("VoteResetServer")
		s2 := GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 470))
		free2()
		w1, freeW1 := alloc.CString16(s1 + " " + s2)
		C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16397, C.int(uintptr(unsafe.Pointer(w1))), 4)
		freeW1()

		k3, free3 := alloc.CString("VoteTopicLabel")
		s3 := GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k3)), nil, nil, 474))
		free3()
		k4, free4 := alloc.CString("VoteKickPlayer")
		s4 := GoWString(nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k4)), nil, nil, 476))
		free4()
		w2, freeW2 := alloc.CString16(s3 + " " + s4)
		C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16397, C.int(uintptr(unsafe.Pointer(w2))), 4)
		freeW2()

		return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_wndShowModalMB_46A8C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197312))))))))
	case 2:
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197316))), 1)
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197320))), 0)
		v9 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197312))), 4301)
		k1, free1 := alloc.CString("Vote:ResetQuest")
		v10 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 491)
		free1()
		C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(unsafe.Pointer(v10))))

		k2, free2 := alloc.CString("WindowDir:Yes")
		v11 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 495)
		free2()
		C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16397, C.int(uintptr(unsafe.Pointer(v11))), 4)

		k3, free3 := alloc.CString("WindowDir:No")
		v12 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k3)), nil, nil, 498)
		free3()
		C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16397, C.int(uintptr(unsafe.Pointer(v12))), 4)

		if C.dword_5d4594_1197332 == 1 {
			C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16403, 0, 0)
		} else {
			C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197320), 16403, 1, 0)
		}
		return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_wndShowModalMB_46A8C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197312))))))))
	case 0, 1, 3:
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197316))), 0)
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197320))), 1)
		v13 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197312))), 4301)
		k, freeK := alloc.CString("VoteKickPlayer")
		v14 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 520)
		freeK()
		C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v13))), C.int(uintptr(unsafe.Pointer(v14))))
		if C.nox_xxx_getTeamCounter_417DD0() != 0 {
			v15 := (*server.ObjectTeam)(unsafe.Pointer(C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))))
			v16 := asTeam(C.nox_xxx_getTeamByID_418AB0(C.int(v15.ID)))
			if v16 != nil {
				teamID := byte(v16.IDVal)
				voters := memmap.PtrT[[64][28]uint16](0x5D4594, 1193720)
				for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
					ip := uintptr(unsafe.Pointer(i))
					if ip != uintptr(C.dword_8531A0_2576) {
						pl := asPlayerS(i)
						v18 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(pl.NetCodeVal))
						if v18 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v18), C.uchar(teamID)) != 0 {
							col := *memmap.PtrUint32(0x587000, 156400+8*uintptr(teamID%10))
							name := (*C.wchar2_t)(unsafe.Pointer(&pl.NameFinal[0]))
							C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16397, C.int(uintptr(unsafe.Pointer(name))), C.int(col))
							for v19 := int32(0); v19 < int32(C.dword_5d4594_1197324); v19++ {
								if C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&voters[v19][0])), name) == 0 {
									C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16405, v25, 0)
								}
							}
							v25++
						}
					}
				}
			}
		} else {
			voters := memmap.PtrT[[64][28]uint16](0x5D4594, 1193720)
			for j := C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
				jp := uintptr(unsafe.Pointer(j))
				if jp != uintptr(C.dword_8531A0_2576) {
					name := (*C.wchar2_t)(unsafe.Pointer(&asPlayerS(j).NameFinal[0]))
					C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16397, C.int(uintptr(unsafe.Pointer(name))), 4)
					for v22 := int32(0); v22 < int32(C.dword_5d4594_1197324); v22++ {
						if C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&voters[v22][0])), name) == 0 {
							C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16405, v25, 0)
						}
					}
					v25++
				}
			}
		}
		return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_wndShowModalMB_46A8C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1197312))))))))
	}
	return (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(a1))))
}

// ============================================================================
// 6. common__system__team.c
// ============================================================================

//export nox_xxx_createAtImpl_4191D0
func nox_xxx_createAtImpl_4191D0(a1 C.uchar, a2p unsafe.Pointer, a3, a4, a5 C.int) {
	if C.dword_5d4594_527660 == 0 {
		k, freeK := alloc.CString("GameBall")
		C.dword_5d4594_527660 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(k))))
		freeK()
	}
	a2t := (*server.ObjectTeam)(a2p)
	if a2t == nil {
		return
	}
	v6c := C.nox_xxx_getTeamByID_418AB0(C.int(a1))
	if v6c != nil {
		if C.nox_xxx_teamCompare2_419180(a2p, a1) != 0 {
			return
		}
	} else {
		v6c = C.nox_xxx_teamCreate_4186D0(C.char(a1))
	}
	v6 := asTeam(v6c)
	teamID := v6.IDVal
	a2t.ID = teamID
	a2t.Field0 = v6.Field44
	v6.Field44 = uint32(uintptr(a2p))
	if uint32(a4) == uint32(C.nox_player_netCode_85319C) {
		C.sub_455E70(C.uchar(teamID))
	}
	v24, freeV24 := alloc.New([128]C.wchar2_t{})
	defer freeV24()
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
			v7 := asObjectS(C.nox_server_getObjectFromNetCode_4ECCB0(a4))
			v8 := C.nox_common_playerInfoGetByID_417040(a4)
			if v8 != nil {
				if bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
					C.sub_425ED0(C.int(uintptr(unsafe.Pointer(v8))), 1)
				}
				if v7 != nil && v7.Class().Has(object.ClassPlayer) {
					if a5 == 1 && !bool(C.nox_xxx_CheckGameplayFlags_417DA0(2)) && bool(C.nox_common_gameFlags_check_40A5C0(128)) {
						v21, freeV21 := alloc.New(C.float2{})
						sub_4ED970(50.0, (*C.float2)(unsafe.Pointer(&AsObjectP(v6.Field_72).PosVec)), v21)
						C.nox_xxx_unitMove_4E7010(asObjectC(v7), v21)
						freeV21()
					}
					v9 := asPlayerS(C.nox_common_playerInfoGetByID_417040(a4))
					if v9 != nil {
						if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
							k, freeK := alloc.CString("GeneralPrint:PlayerJoinQuest")
							v10 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1848)
							freeK()
							nox_go_swprintf_1_279(&v24[0], v10, unsafe.Pointer(&v9.NameFinal[0]))
						} else {
							k, freeK := alloc.CString("NewMember")
							v11 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1850)
							freeK()
							nox_go_swprintf_2_279(&v24[0], v11, unsafe.Pointer(&v9.NameFinal[0]), unsafe.Pointer(v6c))
						}
						nox_xxx_printCentered_445490(&v24[0])
					}
				}
			}
			if a3 != 0 && v7 != nil && (v8 != nil || uint32(v7.TypeInd) == uint32(C.dword_5d4594_527660)) {
				v12 := v7.TypeInd
				v13 := uint32(v6.IDVal)
				pkt, freePkt := alloc.New(teamMemberPacket{})
				*pkt = teamMemberPacket{teamCommand: makeTeamCommand(1, v13), Member: uint16(a4), TypeID: v12}
				C.sub_4571A0(a4, C.int(v13))
				C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
				freePkt()
			}
		}
	} else {
		v14 := asDrawable(C.nox_xxx_netSpriteByCodeDynamic_45A6F0(a4))
		if v14 != nil && (uint32(v14.ObjClass)&4) != 0 {
			v15 := asPlayerS(C.nox_common_playerInfoGetByID_417040(a4))
			if v15 != nil {
				if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					k, freeK := alloc.CString("GeneralPrint:PlayerJoinQuest")
					v16 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1889)
					freeK()
					nox_go_swprintf_1_279(&v24[0], v16, unsafe.Pointer(&v15.NameFinal[0]))
				} else {
					k, freeK := alloc.CString("NewMember")
					v17 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1891)
					freeK()
					nox_go_swprintf_2_279(&v24[0], v17, unsafe.Pointer(&v15.NameFinal[0]), unsafe.Pointer(v6c))
				}
				nox_xxx_printCentered_445490(&v24[0])
			}
		}
	}
	v6.Field48++
	v18 := asObjectS(C.nox_xxx_getFirstPlayerUnit_4DA7C0())
	if v18 == nil {
		return
	}
	for v18.Extent != uint32(a4) {
		v18 = asObjectS(C.nox_xxx_getNextPlayerUnit_4DA7F0(asObjectC(v18)))
		if v18 == nil {
			return
		}
	}
	pIdx := (*server.PlayerUpdateData)(v18.UpdateData).Player.PlayerInd
	C.sub_4D97E0(C.int(pIdx))
	C.sub_4E8110(C.int(pIdx))
	C.nox_xxx_monsterMarkUpdate_4E8020(asObjectC(v18))
	for i := v18.Field129; i != nil; i = i.Field128 {
		if (uint32(i.ObjClass) & 6) != 0 {
			C.nox_xxx_monsterMarkUpdate_4E8020(asObjectC(i))
		}
	}
}

// ============================================================================
// 7. client__gui__gadgets__listbox.c
// ============================================================================

//export nox_gui_newScrollListBox_4A4310
func nox_gui_newScrollListBox_4A4310(a1p *C.nox_window, a2, a3, a4, a5, a6, a7 C.int, opts *C.nox_scrollListBox_data) *C.nox_window {
	draw := (*C.nox_window_data)(intPtr(a7))
	a8p := uintptr(unsafe.Pointer(opts))
	v21 := false
	fh := int32(C.nox_xxx_guiFontHeightMB_43F320(draw.font))
	if int32(opts.line_height) < fh {
		opts.line_height = C.uint16_t(C.nox_xxx_guiFontHeightMB_43F320(draw.font))
	}
	if draw.text[0] != 0 {
		v21 = true
	}
	if (draw.style & 0x20) == 0 {
		return nil
	}
	v8 := C.nox_window_new(a1p, a2, a3, a4, a5, a6, (*[0]byte)(C.nox_xxx_wndListboxProcPre_4A30D0))
	C.nox_xxx_wndListboxInit_4A3C00(C.int(uintptr(unsafe.Pointer(v8))), C.int(a8p))
	if v8 == nil {
		return nil
	}
	v8p := uintptr(unsafe.Pointer(v8))
	if draw.win == nil {
		draw.win = v8
	}
	C.nox_gui_windowCopyDrawData_46AF80(v8, unsafe.Pointer(draw))
	v9 := C.calloc(C.size_t(opts.count), C.sizeof_nox_scrollListBox_item)
	opts.items = (*C.nox_scrollListBox_item)(v9)
	if v9 == nil {
		return nil
	}
	C.memset(v9, 0, C.size_t(524*int32(opts.count)))
	v10 := int32(a6)
	opts.field_13_0 = C.uint16_t(a6)
	if v21 {
		opts.field_13_0 -= C.uint16_t(C.nox_xxx_guiFontHeightMB_43F320(draw.font))
	}
	v11 := opts.field_4
	opts.field_13_1 = 0
	opts.field_12 = (*C.uint32_t)(intPtr(-1))
	opts.field_11_1 = 0
	opts.field_11_0 = 0
	opts.field_10 = 0
	if v11 != 0 {
		v12 := C.calloc(C.size_t(opts.count), 4)
		opts.field_12 = (*C.uint32_t)(v12)
		if v12 == nil {
			C.free(unsafe.Pointer(opts.items))
			return nil
		}
		C.memset(v12, 0xFF, C.size_t(4*int32(opts.count)))
		v10 = int32(a6)
	}
	if opts.field_3 != 0 {
		slider, freeSlider := alloc.New(gui.SliderData{})
		defer freeSlider()
		control, freeControl := alloc.New(C.nox_window_data{})
		defer freeControl()
		v26 := uint32(a2) & 0xFFFFEFEF
		v15 := int32(C.nox_xxx_guiFontHeightMB_43F320(draw.font))
		var v22 int32
		if v21 {
			v22 = v15 + 1
			v10 = v10 - v15 - 1
		}
		*control = C.nox_window_data{}
		var v23 int32
		if int8(v8.flags) >= 0 {
			control.bg_color = C.uint32_t(C.nox_color_black_2650656)
			control.dis_color = C.uint32_t(C.nox_color_black_2650656)
			control.en_color = C.uint32_t(C.nox_color_orange_2614256)
			control.hl_color = C.uint32_t(C.nox_color_white_2523948)
			control.sel_color = C.uint32_t(C.nox_color_yellow_2589772)
			control.text_color = C.uint32_t(C.nox_color_orange_2614256)
			k, freeK := alloc.CString("WindowDir:Up")
			v16 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1483)
			freeK()
			C.nox_wcscpy(&control.text[0], v16)
			v23 = 10
		} else {
			loadImg := func(name string) unsafe.Pointer {
				k, freeK := alloc.CString(name)
				defer freeK()
				return unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k))))
			}
			control.bg_image = loadImg("DefaultLBUpButton")
			control.hl_image = loadImg("DefaultLBUpButtonLit")
			control.dis_image = loadImg("DefaultLBUpButtonDis")
			control.sel_image = loadImg("DefaultLBUpButtonLit")
			control.en_image = nil
			v23 = 13
		}
		v17 := C.int(v26 | 9)
		control.win = v8
		control.style = 1
		opts.field_7 = unsafe.Pointer(C.nox_gui_newButtonOrCheckbox_4A91A0(v8, v17, a5-10, C.int(v22), 10, C.int(v23), control))

		*control = C.nox_window_data{}
		if int8(v8.flags) >= 0 {
			control.bg_color = C.uint32_t(C.nox_color_black_2650656)
			control.dis_color = C.uint32_t(C.nox_color_black_2650656)
			control.en_color = C.uint32_t(C.nox_color_orange_2614256)
			control.hl_color = C.uint32_t(C.nox_color_white_2523948)
			control.sel_color = C.uint32_t(C.nox_color_yellow_2589772)
			control.text_color = C.uint32_t(C.nox_color_orange_2614256)
			k, freeK := alloc.CString("WindowDir:Down")
			v18 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1519)
			freeK()
			C.nox_wcscpy(&control.text[0], v18)
		} else {
			loadImg := func(name string) unsafe.Pointer {
				k, freeK := alloc.CString(name)
				defer freeK()
				return unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k))))
			}
			control.bg_image = loadImg("DefaultLBDownButton")
			control.hl_image = loadImg("DefaultLBDownButtonLit")
			control.dis_image = loadImg("DefaultLBDownButtonDis")
			control.sel_image = loadImg("DefaultLBDownButtonLit")
			control.en_image = nil
		}
		control.style = 1
		control.win = v8
		opts.field_8 = unsafe.Pointer(C.nox_gui_newButtonOrCheckbox_4A91A0(v8, v17, a5-10, C.int(v22+v10-v23), 10, C.int(v23), control))

		*control = C.nox_window_data{}
		var v19 int32
		if int8(v8.flags) >= 0 {
			control.bg_color = C.uint32_t(C.nox_color_black_2650656)
			control.dis_color = C.uint32_t(C.nox_color_black_2650656)
			control.hl_color = C.uint32_t(C.nox_color_black_2650656)
			control.en_color = C.uint32_t(C.nox_color_orange_2614256)
			control.sel_color = C.uint32_t(C.nox_color_orange_2614256)
			v19 = 10
		} else {
			loadImg := func(name string) unsafe.Pointer {
				k, freeK := alloc.CString(name)
				defer freeK()
				return unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k))))
			}
			control.bg_image = loadImg("DefaultSliderThumb")
			control.hl_image = loadImg("DefaultSliderThumbLit")
			control.dis_image = loadImg("DefaultSliderThumbDis")
			control.sel_image = loadImg("DefaultSliderThumbLit")
			control.en_image = nil
			v19 = 9
		}
		control.style = 8
		control.win = v8
		opts.field_9 = unsafe.Pointer(C.nox_gui_newSlider_4B4EE0(C.int(v8p), v17, a5-C.int(v19), C.int(v22+v23), C.int(v19), C.int(v10-2*v23), (*C.uint32_t)(unsafe.Pointer(control)), (*C.float)(unsafe.Pointer(slider))))
	}
	data := nativeAlloc[C.nox_scrollListBox_data]()
	*data = *opts
	v8.widget_data = unsafe.Pointer(data)
	return v8
}

// ============================================================================
// 8. server__mapgen__generate__populate.c
// ============================================================================

//export nox_xxx_mapgen_522AD0
func nox_xxx_mapgen_522AD0(a1 *C.float, a2 C.int) *C.float {
	room := (*C.nox_mapgen_room_t)(unsafe.Pointer(a1))
	prefab := (*C.nox_mapgen_prefabName_t)(unsafe.Pointer(uintptr(uint32(a2))))
	v2 := int32(prefab.flags)
	if room.links_cnt[v2] != 0 {
		return nil
	}
	a1a, freeA1a := alloc.New(C.float2{})
	defer freeA1a()
	switch v2 {
	case 0:
		a1a.field_0 = C.float(float64(room.size.field_0)*0.5 + float64(room.rect.field_0) + 1.0)
		a1a.field_4 = C.float(float64(room.rect.field_4) + 10.0)
	case 1:
		a1a.field_0 = C.float(float64(room.size.field_0)*0.5 + float64(room.rect.field_0) + 1.0)
		a1a.field_4 = C.float(float64(room.rect.field_C) - 10.0)
	case 2:
		a1a.field_0 = C.float(float64(room.rect.field_8) - 10.0)
		a1a.field_4 = C.float(float64(room.size.field_4)*0.5 + float64(room.rect.field_4) + 1.0)
	case 3:
		a1a.field_0 = C.float(float64(room.rect.field_0) + 10.0)
		a1a.field_4 = C.float(float64(room.size.field_4)*0.5 + float64(room.rect.field_4) + 1.0)
	}
	C.nox_xxx_mapGenGetObjID_527940(&prefab.name[0])
	v6 := C.nox_xxx_mapGenPlaceObj_5279B0(a1a)
	if v6 != nil {
		a2a, freeA2a := alloc.New(C.int2{})
		defer freeA2a()
		C.nox_xxx_mapGenRoundFloatToPtr_520DF0(a1a, (*C.uint32_t)(unsafe.Pointer(a2a)))
		var v13 float32
		var v7 float64
		switch prefab.flags {
		case 0:
			v13 = 3.0
			v7 = 2.0
			a2a.field_0--
		case 1:
			v7 = 2.0
			a2a.field_0--
			a2a.field_4 -= 2
			v13 = 3.0
		case 2:
			a2a.field_0 -= 2
			v13 = 2.0
			v7 = 3.0
			a2a.field_4--
		case 3:
			v13 = 2.0
			v7 = 3.0
			a2a.field_4--
		}
		v15, freeV15 := alloc.New(C.float2{})
		defer freeV15()
		v15.field_0 = C.float(float64(a2a.field_0) * 32.526913)
		v15.field_4 = C.float(float64(a2a.field_4) * 32.526913)
		a4 := C.float(v7 * 32.526913)
		a3 := C.float(float64(v13) * 32.526913)
		C.sub_521BC0(room, v15, a3, a4)
	}
	return v6
}

//export nox_xxx_mapGenMakeExit_522A40
func nox_xxx_mapGenMakeExit_522A40(a1 C.int) C.int {
	params := (*mapgenParams279)(unsafe.Pointer(uintptr(uint32(a1))))
	if params.ExitCnt == 0 {
		return 1
	}
	for v2 := (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(uint32(C.sub_5259E0())))); v2 != nil; v2 = v2.dist_prev {
		if v2.kind != 1 {
			continue
		}
		for v3 := int32(0); v3 < int32(params.ExitCnt); v3++ {
			v5 := nox_xxx_mapgen_522AD0((*C.float)(unsafe.Pointer(v2)), C.int(uintptr(unsafe.Pointer(&params.Exits[v3]))))
			if v5 != nil {
				C.sub_527D50(C.int(uintptr(unsafe.Pointer(v5))), &params.ExitName[0])
				return 1
			}
		}
	}
	return 0
}

//export sub_5259D0
func sub_5259D0() C.double {
	return C.double(math.Float32frombits(uint32(C.dword_5d4594_2487580)))
}

//export nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate
func nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(a1 C.int) {
	params := (*mapgenParams279)(unsafe.Pointer(uintptr(uint32(a1))))
	C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(-99)))
	if nox_xxx_mapGenMakeExit_522A40(a1) == 0 {
		k, freeK := alloc.CString("NoExit")
		for _, ln := range []int{848, 849, 850} {
			v := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, ln)
			nox_go_printToAll_279(0, v)
		}
		freeK()
	}
	sub_5259D0()
	for i := (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(uint32(C.sub_4D42C0())))); i != nil; i = i.dist_next {
		C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(-99)))
		if i.decor != nil && (i.flags&2) == 0 {
			C.nox_xxx_mapgen_522340(a1, i)
		}
		if params.DebugCrystals != 0 {
			for j := i.objs; j != nil; j = j.next {
				var name string
				if j.kind != 0 {
					name = "CrystalBlue"
				} else {
					name = "CrystalRed"
				}
				k, freeK := alloc.CString(name)
				C.nox_xxx_tileGetDefByName_51D4D0((*C.char)(unsafe.Pointer(k)))
				freeK()
				w := int64((float64(j.max.field_0) - float64(j.min.field_0) + 0.5) * 0.030743772)
				h := int64((float64(j.max.field_4) - float64(j.min.field_4) + 0.5) * 0.030743772)
				C.sub_5245A0(a1, (*C.float)(unsafe.Pointer(&j.min)), C.int(w), C.int(h))
			}
		}
	}
	v6 := (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(uint32(C.sub_4D42C0()))))
	pos, freePos := alloc.New(C.float2{})
	defer freePos()
	pos.field_0 = C.float((float64(v6.rect.field_8) + float64(v6.rect.field_0)) * 0.5)
	pos.field_4 = C.float((float64(v6.rect.field_C) + float64(v6.rect.field_4)) * 0.5)
	k, freeK := alloc.CString("PlayerStart")
	C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(k)))
	freeK()
	C.nox_xxx_mapGenPlaceObj_5279B0(pos)
	C.sub_469B90(&params.Field536)
	C.sub_526A90()
}

func nox_go_swprintf_1_279(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}

func nox_go_swprintf_2_279(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer, a2 unsafe.Pointer) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1, a2)
}

func nox_go_netSendLineMessage_279(a1 C.int, msg *C.wchar2_t) {
	nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), msg)
}

func nox_go_printToAll_279(a1 C.int, msg *C.wchar2_t) {
	nox_xxx_printToAll_4D9FD0(int8(a1), msg)
}
