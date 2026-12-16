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
#include "GAME5_2.h"
#include "client__audio__audevent.h"
#include "client__draw__fx.h"
#include "client__gui__gadgets__listbox.h"
#include "client__gui__guicon.h"
#include "client__gui__guijourn.h"
#include "client__gui__guimsg.h"
#include "client__gui__guivote.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "common__magic__speltree.h"
#include "common__system__team.h"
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

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd279U8(p, off uintptr) uint8     { return *(*uint8)(unsafe.Pointer(p + off)) }
func wr279U8(p, off uintptr, v uint8)  { *(*uint8)(unsafe.Pointer(p + off)) = v }
func rd279U16(p, off uintptr) uint16   { return *(*uint16)(unsafe.Pointer(p + off)) }
func wr279U16(p, off uintptr, v uint16) { *(*uint16)(unsafe.Pointer(p + off)) = v }
func rd279U32(p, off uintptr) uint32   { return *(*uint32)(unsafe.Pointer(p + off)) }
func wr279U32(p, off uintptr, v uint32) { *(*uint32)(unsafe.Pointer(p + off)) = v }
func rd279F32(p, off uintptr) float32  { return *(*float32)(unsafe.Pointer(p + off)) }

// ============================================================================
// 1. client__draw__fx.c
// ============================================================================

//export sub_499950
func sub_499950(a1 C.int, a2, a3 *C.int2, a4 C.ushort, a5 C.char) C.int {
	res := uintptr(unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(a1, a2.field_0, a2.field_4)))
	if res != 0 {
		wr279U32(res, 104, uint32(a4))
		wr279U8(res, 296, uint8(a5))
		wr279U16(res, 440, uint16(a4))
		wr279U8(res, 442, uint8(nox_common_randomIntMinMax_415FF0(3, 10, nil, 406)))
		*(*C.int2)(unsafe.Pointer(res + 432)) = *a3
		C.nox_xxx_sprite_45A110_drawable((*C.nox_drawable)(unsafe.Pointer(res)))
	}
	return C.int(res)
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
			p := uintptr(unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(a1, C.int(v9), C.int(v10))))
			if p != 0 {
				if int32(p) != -432 {
					wr279U32(p, 432, uint32(v9<<12))
					wr279U32(p, 436, uint32(v10<<12))
					wr279U8(p, 299, uint8(nox_common_randomIntMinMax_415FF0(0, 255, nil, 458)))
					wr279U32(p, 440, uint32(nox_common_randomIntMinMax_415FF0(1, 3000, nil, 461)))
					wr279U32(p, 448, uint32(C.gameFrame())+uint32(nox_common_randomIntMinMax_415FF0(5, 20, nil, 464)))
					wr279U32(p, 444, uint32(C.gameFrame()))
				}
				wr279U16(p, 104, uint16(nox_common_randomIntMinMax_415FF0(15, 30, nil, 471)))
				wr279U8(p, 296, uint8(nox_common_randomIntMinMax_415FF0(-4, 4, nil, 472)))
				C.nox_xxx_sprite_45A110_drawable((*C.nox_drawable)(unsafe.Pointer(p)))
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
			p := uintptr(unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(a2, a1.field_0, a1.field_4)))
			if p != 0 {
				if int32(p) != -432 {
					wr279U32(p, 432, rd279U32(p, 12)<<12)
					wr279U32(p, 436, rd279U32(p, 16)<<12)
					wr279U8(p, 299, uint8(nox_common_randomIntMinMax_415FF0(0, 255, nil, 822)))
					wr279U32(p, 440, uint32(nox_common_randomIntMinMax_415FF0(1, int(v3), nil, 825)))
					wr279U32(p, 448, uint32(C.gameFrame())+uint32(nox_common_randomIntMinMax_415FF0(int(v5), 96, nil, 828)))
					wr279U32(p, 444, uint32(C.gameFrame()))
				}
				wr279U16(p, 104, uint16(nox_common_randomIntMinMax_415FF0(5, 15, nil, 834)))
				wr279U16(p, 106, 0)
				wr279U8(p, 296, uint8(nox_common_randomIntMinMax_415FF0(0, 8, nil, 836)))
				C.nox_xxx_sprite_45A110_drawable((*C.nox_drawable)(unsafe.Pointer(p)))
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
	a1 := uintptr(unsafe.Pointer(a1p))
	if (rd279U8(a1, 8) & 4) == 0 {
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
	v7 := uintptr(rd279U32(a1, 748))
	pInfo := uintptr(rd279U32(v7, 276))
	spellOff := uintptr(4*v6 + 3696)
	curLvl := rd279U32(pInfo, spellOff)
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
			if rd279U32(pInfo, spellOff) != 0 {
				k, freeK := alloc.CString("MaxSpellLevel")
				v8 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 386)
				freeK()
				nox_go_netSendLineMessage_279(C.int(a1), v8)
				return 0
			}
		}
	}
	lvl := rd279U32(pInfo, spellOff) + 1
	if lvl > 5 {
		lvl = 5
	}
	wr279U32(pInfo, spellOff, lvl)
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		pInfo = uintptr(rd279U32(v7, 276))
		if rd279U32(pInfo, spellOff) > 3 {
			wr279U32(pInfo, spellOff, 3)
		}
	}
	if a5 != 0 {
		wr279U32(uintptr(rd279U32(v7, 276)), spellOff, uint32(a5))
	}
	pInfo = uintptr(rd279U32(v7, 276))
	C.nox_xxx_playerAwardSpellProtectionCRC_56FCE0(C.int(rd279U32(pInfo, 4636)), a2, C.int(rd279U32(pInfo, spellOff)))

	var v20 C.int
	if bool(C.nox_xxx_spellHasFlags_424A50(a2, 4096)) {
		v20 = 0x2000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x4000)) {
		v20 = 0x8000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x10000)) {
		v20 = 0x20000
	}
	if v20 != 0 {
		v11 := C.int(1)
		for v12 := uintptr(3700); v12 < 4244; v12 += 4 {
			if bool(C.nox_xxx_spellHasFlags_424A50(v11, v20)) && bool(C.nox_xxx_spellIsValid_424B50(v11)) {
				pInfo = uintptr(rd279U32(v7, 276))
				var nv uint32
				if a5 != 0 {
					nv = uint32(a5)
				} else {
					nv = rd279U32(pInfo, v12) + 1
				}
				if nv > 5 {
					nv = 5
				}
				wr279U32(pInfo, v12, nv)
				if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					pInfo = uintptr(rd279U32(v7, 276))
					if rd279U32(pInfo, spellOff) > 3 {
						wr279U32(pInfo, spellOff, 3)
					}
				}
				pInfo = uintptr(rd279U32(v7, 276))
				C.nox_xxx_playerAwardSpellProtectionCRC_56FCE0(C.int(rd279U32(pInfo, 4636)), a2, C.int(rd279U32(pInfo, v12)))
			}
			v11++
		}
	}
	if a3 != 0 {
		v15 := true
		C.nox_xxx_aud_501960(226, a1p, 0, 0)
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) && (v6 == 34 || bool(C.nox_xxx_spellHasFlags_424A50(a2, 86016))) {
			v15 = false
		}
		if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) || rd279U32(uintptr(rd279U32(v7, 276)), 4792) != 0 {
			if v15 {
				C.nox_xxx_netSendRewardNotify_4FAD50(C.int(a1), 0, C.int(a1), C.char(a2))
				if C.sub_419E60(a1p) == 0 {
					for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
						v17 := rd279U32(uintptr(unsafe.Pointer(i)), 514*4)
						if uintptr(v17) != a1 && v17 != 0 {
							C.nox_xxx_netSendRewardNotify_4FAD50(C.int(v17), 0, C.int(a1), C.char(a2))
						}
					}
				}
			}
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) && a3 == 1 && a4 == 1 {
		v18 := rd279U32(v7, 280)
		if v18 != 0 {
			C.nox_xxx_shopExit_50F4C0((*C.nox_trade_session_t)(unsafe.Pointer(uintptr(v18))))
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
	v0 := uintptr(C.dword_8531A0_2576)
	if v0 == 0 {
		return
	}
	v1 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v2 := uintptr(rd279U32(v0, 3644))
	v12Ptr, freeV12 := alloc.New(C.int(0))
	defer freeV12()
	i := -v1
	for v2 != 0 {
		key := "Journal:" + GoString((*C.char)(unsafe.Pointer(v2)))
		if len(key) > 75 {
			key = key[:75]
		}
		var prefix string
		switch rd279U16(v2, 72) {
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
		v2 = uintptr(rd279U32(v2, 64))
	}
	if i <= 0 {
		*memmap.PtrUint32(0x5D4594, 1064848) = 0
	} else {
		*memmap.PtrUint32(0x5D4594, 1064848) = uint32(i)
	}
}

//export nox_xxx_guiDrawJournal_469D40
func nox_xxx_guiDrawJournal_469D40(xLeft, yTop, a3 C.int) {
	v3 := uintptr(C.dword_8531A0_2576)
	v4 := int32(yTop) - int32(a3)
	if v3 == 0 {
		return
	}
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
	C.nox_client_drawRectFilledOpaque_49CE30(xLeft, yTop, 260, 150)
	v5 := uintptr(rd279U32(v3, 3644))
	if v5 == 0 {
		return
	}
	for next := uintptr(rd279U32(v5, 64)); next != 0; next = uintptr(rd279U32(next, 64)) {
		v5 = next
	}
	v14 := int32(C.nox_xxx_guiFontHeightMB_43F320(nil))
	v15Ptr, freeV15 := alloc.New(C.int(0))
	defer freeV15()
	for v5 != 0 {
		key := "Journal:" + GoString((*C.char)(unsafe.Pointer(v5)))
		var v8 uint32
		var prefix string
		switch rd279U16(v5, 72) {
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
		v5 = uintptr(rd279U32(v5, 68))
	}
}

// ============================================================================
// 4. client__audio__audevent.c
// ============================================================================

//export sub_451CF0
func sub_451CF0(a1 *C.uint32_t) C.int {
	p := uintptr(unsafe.Pointer(a1))
	v1 := uintptr(rd279U32(p, 9*4))
	result := int32(rd279U32(p, 108*4))
	v3 := rd279U32(v1, 4)
	if result != 0 {
		if (v3 & 2) != 0 {
			v5 := int32(nox_common_randomIntMinMax_415FF0(0, int(result-1), nil, 376))
			v6 := int32(rd279U32(p, 108*4)) - 1
			wr279U32(p, 43*4, rd279U32(p, uintptr(v5+76)*4))
			for v7 := v5; v7 < v6; v7++ {
				wr279U32(p, uintptr(v7+76)*4, rd279U32(p, uintptr(v7+77)*4))
				v6 = int32(rd279U32(p, 108*4)) - 1
			}
		} else {
			wr279U32(p, 43*4, rd279U32(p, 43*4)+1)
		}
		v9 := int32(rd279U32(p, 43*4))
		wr279U32(p, 108*4, rd279U32(p, 108*4)-1)
		return C.sub_4BD710(C.int(rd279U32(p, uintptr(v9+10)*4)))
	} else if (v3 & 1) != 0 {
		if rd279U32(v1, 60) != 0 {
			v4 := int32(rd279U32(p, 109*4)) + 1
			wr279U32(p, 109*4, uint32(v4))
			if v4 >= int32(rd279U32(v1, 60)) {
				return 0
			}
		}
		return C.sub_451CA0(a1)
	}
	return C.int(result)
}

//export sub_451DC0
func sub_451DC0(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	v1 := uintptr(rd279U32(p, 36))
	result := int32(rd279U32(p, 168))
	v3 := rd279U32(v1, 4)
	if result != 0 {
		if rd279U32(v1, 17*4) < 0x21 {
			return C.int(result)
		}
		C.sub_451F90(a1)
	}
	if (v3 & 4) != 0 {
		if rd279U32(v1, 17*4) >= 0x21 {
			v5 := C.sub_451E80(a1)
			return C.sub_451F30(a1, v5)
		}
		res := int32(rd279U32(v1, 48*4))
		for i := int32(0); i < res; i++ {
			C.sub_451F30(a1, C.int(i))
			res = int32(rd279U32(v1, 48*4))
		}
		return C.int(res)
	} else if (v3 & 2) != 0 {
		v6 := C.int(nox_common_randomIntMinMax_415FF0(0, int(int32(rd279U32(v1, 48*4))-1), nil, 536))
		return C.sub_451F30(a1, v6)
	}
	return C.sub_451F30(a1, 0)
}

//export sub_452580
func sub_452580(a1 *C.uint32_t) C.int {
	p := uintptr(unsafe.Pointer(a1))
	v1 := uintptr(rd279U32(p, 9*4))
	if rd279U32(v1, 192) == 0 {
		return 0
	}
	v3 := rd279U32(p, 75*4)
	wr279U32(p, 109*4, 0)
	res := uintptr(unsafe.Pointer(C.sub_452810(C.int(rd279U32(v1, 48)+v3), 0)))
	wr279U32(p, 44*4, uint32(res))
	if res != 0 {
		r := res
		v4 := C.int(nox_common_randomIntMinMax_415FF0(int(int32(rd279U32(v1, 76))), int(int32(rd279U32(v1, 80))), nil, 1482))
		C.sub_486320(unsafe.Pointer(r+48), v4+100)
		C.sub_4BDB20(C.int(r))
		wr279U32(r, 152, uint32(p))
		wr279U32(r, 140, uint32(uintptr(C.sub_452770)))
		wr279U32(r, 144, uint32(uintptr(C.sub_4526F0)))
		wr279U32(r, 148, uint32(uintptr(C.sub_4526D0)))
		wr279U32(p, 7*4, 1)
		wr279U32(r, 112, uint32(p+46*4))
		if (rd279U8(v1, 4) & 8) != 0 {
			v5 := int32(nox_common_randomIntMinMax_415FF0(int(int32(rd279U32(v1, 68))), int(int32(rd279U32(v1, 72))), nil, 1497))
			if v5 > 33 {
				C.sub_452690(C.int(p), C.longlong(v5), 1)
			}
		}
		return 1
	}
	return C.int(res)
}

//export sub_452770
func sub_452770(a1 *C.uint32_t) C.int {
	p := uintptr(unsafe.Pointer(a1))
	v1 := (*C.uint32_t)(unsafe.Pointer(uintptr(rd279U32(p, 38*4))))
	v1p := uintptr(unsafe.Pointer(v1))
	v2 := sub_451CF0(v1)
	if rd279U32(uintptr(rd279U32(v1p, 9*4)), 72) < 0x21 {
		C.sub_4BDB90((*C.nox_audio_voice_t)(unsafe.Pointer(a1)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v2)))))
		return 0
	}
	C.sub_4BDB90((*C.nox_audio_voice_t)(unsafe.Pointer(a1)), nil)
	v4 := uintptr(rd279U32(v1p, 9*4))
	if (rd279U8(v4, 4)&8) == 0 || v2 != 0 || rd279U32(v1p, 142*4) != 0 {
		v5 := uint32(nox_common_randomIntMinMax_415FF0(int(int32(rd279U32(v4, 68))), int(int32(rd279U32(v4, 72))), nil, 706))
		if v5 < 0x21 {
			C.sub_4BDB90((*C.nox_audio_voice_t)(unsafe.Pointer(a1)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v2)))))
			return 0
		}
		wr279U32(v1p, 71*4, v5)
		wr279U32(v1p, 74*4, uint32(v2))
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
		if C.dword_8531A0_2576 != 0 && rd279U32(uintptr(C.dword_8531A0_2576), 4792) == 0 {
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
			v15 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
			v16 := C.nox_xxx_getTeamByID_418AB0(C.int(rd279U8(uintptr(unsafe.Pointer(v15)), 4)))
			if v16 != nil {
				teamID := rd279U8(uintptr(unsafe.Pointer(v16)), 57)
				for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
					ip := uintptr(unsafe.Pointer(i))
					if ip != uintptr(C.dword_8531A0_2576) {
						v18 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(rd279U32(ip, 515*4)))
						if v18 != nil && C.nox_xxx_teamCompare2_419180(unsafe.Pointer(v18), C.uchar(teamID)) != 0 {
							col := *memmap.PtrUint32(0x587000, 156400+8*uintptr(teamID%10))
							C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16397, C.int(ip+4704), C.int(col))
							if int32(C.dword_5d4594_1197324) > 0 {
								v20 := uintptr(memmap.PtrOff(0x5D4594, 1193720))
								for v19 := int32(0); v19 < int32(C.dword_5d4594_1197324); v19++ {
									if C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(v20)), (*C.wchar2_t)(unsafe.Pointer(ip+4704))) == 0 {
										C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16405, v25, 0)
									}
									v20 += 28 * 2
								}
							}
							v25++
						}
					}
				}
			}
		} else {
			for j := C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
				jp := uintptr(unsafe.Pointer(j))
				if jp != uintptr(C.dword_8531A0_2576) {
					C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16397, C.int(jp+4704), 4)
					if int32(C.dword_5d4594_1197324) > 0 {
						v23 := uintptr(memmap.PtrOff(0x5D4594, 1193720))
						for v22 := int32(0); v22 < int32(C.dword_5d4594_1197324); v22++ {
							if C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(v23)), (*C.wchar2_t)(unsafe.Pointer(jp+4704))) == 0 {
								C.nox_go_window_call_94_279(C.int(C.dword_5d4594_1197316), 16405, v25, 0)
							}
							v23 += 28 * 2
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
	a2 := uintptr(a2p)
	if a2 == 0 {
		return
	}
	v6 := C.nox_xxx_getTeamByID_418AB0(C.int(a1))
	if v6 != nil {
		if C.nox_xxx_teamCompare2_419180(a2p, a1) != 0 {
			return
		}
	} else {
		v6 = C.nox_xxx_teamCreate_4186D0(C.char(a1))
	}
	v6p := uintptr(unsafe.Pointer(v6))
	teamID := rd279U8(v6p, 57)
	wr279U8(a2, 4, teamID)
	wr279U32(a2, 0, rd279U32(v6p, 11*4))
	wr279U32(v6p, 11*4, uint32(a2))
	if uint32(a4) == uint32(C.nox_player_netCode_85319C) {
		C.sub_455E70(C.uchar(teamID))
	}
	v24, freeV24 := alloc.Malloc(256)
	defer freeV24()
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
			v7 := uintptr(unsafe.Pointer(C.nox_server_getObjectFromNetCode_4ECCB0(a4)))
			v8 := C.nox_common_playerInfoGetByID_417040(a4)
			if v8 != nil {
				if bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
					C.sub_425ED0(C.int(uintptr(unsafe.Pointer(v8))), 1)
				}
				if v7 != 0 && (rd279U8(v7, 8)&4) != 0 {
					if a5 == 1 && !bool(C.nox_xxx_CheckGameplayFlags_417DA0(2)) && bool(C.nox_common_gameFlags_check_40A5C0(128)) {
						v21, freeV21 := alloc.Malloc(16)
						sub_4ED970(50.0, (*C.float2)(unsafe.Pointer(uintptr(rd279U32(v6p, 18*4))+56)), (*C.float2)(v21))
						C.nox_xxx_unitMove_4E7010((*C.nox_object_t)(unsafe.Pointer(v7)), (*C.float2)(v21))
						freeV21()
					}
					v9 := C.nox_common_playerInfoGetByID_417040(a4)
					if v9 != nil {
						v9p := uintptr(unsafe.Pointer(v9))
						if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
							k, freeK := alloc.CString("GeneralPrint:PlayerJoinQuest")
							v10 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1848)
							freeK()
							nox_go_swprintf_1_279((*C.wchar2_t)(v24), v10, unsafe.Pointer(v9p+4704))
						} else {
							k, freeK := alloc.CString("NewMember")
							v11 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1850)
							freeK()
							nox_go_swprintf_2_279((*C.wchar2_t)(v24), v11, unsafe.Pointer(v9p+4704), unsafe.Pointer(v6p))
						}
						nox_xxx_printCentered_445490((*C.wchar2_t)(v24))
					}
				}
			}
			if a3 != 0 && v7 != 0 && (v8 != nil || uint32(rd279U16(v7, 4)) == uint32(C.dword_5d4594_527660)) {
				v12 := rd279U16(v7, 4)
				v13 := uint32(rd279U8(v6p, 57))
				pkt, freePkt := alloc.Malloc(12)
				pktP := uintptr(pkt)
				wr279U16(pktP, 0, 452)
				wr279U32(pktP, 2, v13)
				wr279U16(pktP, 6, uint16(a4))
				wr279U16(pktP, 8, v12)
				C.sub_4571A0(a4, C.int(v13))
				C.nox_xxx_netSendPacket1_4E5390(159, C.int(pktP), 10, 0, 1)
				freePkt()
			}
		}
	} else {
		v14 := C.nox_xxx_netSpriteByCodeDynamic_45A6F0(a4)
		if v14 != nil && (rd279U32(uintptr(unsafe.Pointer(v14)), 28*4)&4) != 0 {
			v15 := C.nox_common_playerInfoGetByID_417040(a4)
			if v15 != nil {
				v15p := uintptr(unsafe.Pointer(v15))
				if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					k, freeK := alloc.CString("GeneralPrint:PlayerJoinQuest")
					v16 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1889)
					freeK()
					nox_go_swprintf_1_279((*C.wchar2_t)(v24), v16, unsafe.Pointer(v15p+4704))
				} else {
					k, freeK := alloc.CString("NewMember")
					v17 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1891)
					freeK()
					nox_go_swprintf_2_279((*C.wchar2_t)(v24), v17, unsafe.Pointer(v15p+4704), unsafe.Pointer(v6p))
				}
				nox_xxx_printCentered_445490((*C.wchar2_t)(v24))
			}
		}
	}
	wr279U32(v6p, 12*4, rd279U32(v6p, 12*4)+1)
	v18 := uintptr(unsafe.Pointer(C.nox_xxx_getFirstPlayerUnit_4DA7C0()))
	if v18 == 0 {
		return
	}
	for rd279U32(v18, 9*4) != uint32(a4) {
		v18 = uintptr(unsafe.Pointer(C.nox_xxx_getNextPlayerUnit_4DA7F0((*C.nox_object_t)(unsafe.Pointer(v18)))))
		if v18 == 0 {
			return
		}
	}
	v19 := uintptr(rd279U32(v18, 187*4))
	pIdx := rd279U8(uintptr(rd279U32(v19, 276)), 2064)
	C.sub_4D97E0(C.int(pIdx))
	C.sub_4E8110(C.int(pIdx))
	C.nox_xxx_monsterMarkUpdate_4E8020((*C.nox_object_t)(unsafe.Pointer(v18)))
	for i := uintptr(rd279U32(v18, 129*4)); i != 0; i = uintptr(rd279U32(i, 512)) {
		if (rd279U8(i, 8) & 6) != 0 {
			C.nox_xxx_monsterMarkUpdate_4E8020((*C.nox_object_t)(unsafe.Pointer(i)))
		}
	}
}

// ============================================================================
// 7. client__gui__gadgets__listbox.c
// ============================================================================

//export nox_gui_newScrollListBox_4A4310
func nox_gui_newScrollListBox_4A4310(a1p *C.nox_window, a2, a3, a4, a5, a6, a7 C.int, opts *C.nox_scrollListBox_data) *C.nox_window {
	a7p := uintptr(uint32(a7))
	a8p := uintptr(unsafe.Pointer(opts))
	v21 := false
	fh := int32(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(rd279U32(a7p, 200)))))
	if int32(opts.line_height) < fh {
		opts.line_height = C.uint16_t(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(rd279U32(a7p, 200)))))
	}
	if rd279U16(a7p, 72) != 0 {
		v21 = true
	}
	if (rd279U8(a7p, 8) & 0x20) == 0 {
		return nil
	}
	v8 := C.nox_window_new(a1p, a2, a3, a4, a5, a6, (*[0]byte)(C.nox_xxx_wndListboxProcPre_4A30D0))
	C.nox_xxx_wndListboxInit_4A3C00(C.int(uintptr(unsafe.Pointer(v8))), C.int(a8p))
	if v8 == nil {
		return nil
	}
	v8p := uintptr(unsafe.Pointer(v8))
	if rd279U32(a7p, 16) == 0 {
		wr279U32(a7p, 16, uint32(v8p))
	}
	C.nox_gui_windowCopyDrawData_46AF80(v8, unsafe.Pointer(a7p))
	v9 := C.calloc(C.size_t(opts.count), C.sizeof_nox_scrollListBox_item)
	wr279U32(a8p, 6*4, uint32(uintptr(v9)))
	if v9 == nil {
		return nil
	}
	C.memset(v9, 0, C.size_t(524*int32(opts.count)))
	v10 := int32(a6)
	wr279U16(a8p, 26*2, uint16(a6))
	if v21 {
		wr279U16(a8p, 26*2, uint16(int16(rd279U16(a8p, 26*2))-int16(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(rd279U32(a7p, 200)))))))
	}
	v11 := rd279U32(a8p, 4*4)
	wr279U16(a8p, 27*2, 0)
	wr279U32(a8p, 12*4, 0xFFFFFFFF)
	wr279U16(a8p, 23*2, 0)
	wr279U16(a8p, 22*2, 0)
	wr279U32(a8p, 10*4, 0)
	if v11 != 0 {
		v12 := C.calloc(C.size_t(opts.count), 4)
		wr279U32(a8p, 12*4, uint32(uintptr(v12)))
		if v12 == nil {
			C.free(unsafe.Pointer(uintptr(rd279U32(a8p, 6*4))))
			return nil
		}
		C.memset(v12, 0xFF, C.size_t(4*int32(opts.count)))
		v10 = int32(a6)
	}
	if rd279U32(a8p, 3*4) != 0 {
		v24, freeV24 := alloc.Malloc(16)
		defer freeV24()
		v25, freeV25 := alloc.Malloc(332)
		defer freeV25()
		v24p := uintptr(v24)
		v25p := uintptr(v25)
		C.memset(v24, 0, 16)
		v26 := uint32(a2) & 0xFFFFEFEF
		v15 := int32(C.nox_xxx_guiFontHeightMB_43F320(unsafe.Pointer(uintptr(rd279U32(a7p, 200)))))
		var v22 int32
		if v21 {
			v22 = v15 + 1
			v10 = v10 - v15 - 1
		}
		C.memset(v25, 0, 332)
		var v23 int32
		if int8(rd279U8(v8p, 4)) >= 0 {
			wr279U32(v25p, 20, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 44, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 28, uint32(C.nox_color_orange_2614256))
			wr279U32(v25p, 36, uint32(C.nox_color_white_2523948))
			wr279U32(v25p, 52, uint32(C.nox_color_yellow_2589772))
			wr279U32(v25p, 68, uint32(C.nox_color_orange_2614256))
			k, freeK := alloc.CString("WindowDir:Up")
			v16 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1483)
			freeK()
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(v25p+72)), v16)
			v23 = 10
		} else {
			loadImg := func(name string) uint32 {
				k, freeK := alloc.CString(name)
				defer freeK()
				return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k))))))
			}
			wr279U32(v25p, 24, loadImg("DefaultLBUpButton"))
			wr279U32(v25p, 40, loadImg("DefaultLBUpButtonLit"))
			wr279U32(v25p, 48, loadImg("DefaultLBUpButtonDis"))
			wr279U32(v25p, 56, loadImg("DefaultLBUpButtonLit"))
			wr279U32(v25p, 32, 0)
			v23 = 13
		}
		v17 := C.int(v26 | 9)
		wr279U32(v25p, 16, uint32(v8p))
		wr279U32(v25p, 8, 1)
		wr279U32(a8p, 7*4, uint32(uintptr(unsafe.Pointer(C.nox_gui_newButtonOrCheckbox_4A91A0(v8, v17, a5-10, C.int(v22), 10, C.int(v23), (*C.nox_window_data)(v25))))))

		C.memset(v25, 0, 332)
		if int8(rd279U8(v8p, 4)) >= 0 {
			wr279U32(v25p, 20, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 44, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 28, uint32(C.nox_color_orange_2614256))
			wr279U32(v25p, 36, uint32(C.nox_color_white_2523948))
			wr279U32(v25p, 52, uint32(C.nox_color_yellow_2589772))
			wr279U32(v25p, 68, uint32(C.nox_color_orange_2614256))
			k, freeK := alloc.CString("WindowDir:Down")
			v18 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1519)
			freeK()
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(v25p+72)), v18)
		} else {
			loadImg := func(name string) uint32 {
				k, freeK := alloc.CString(name)
				defer freeK()
				return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k))))))
			}
			wr279U32(v25p, 24, loadImg("DefaultLBDownButton"))
			wr279U32(v25p, 40, loadImg("DefaultLBDownButtonLit"))
			wr279U32(v25p, 48, loadImg("DefaultLBDownButtonDis"))
			wr279U32(v25p, 56, loadImg("DefaultLBDownButtonLit"))
			wr279U32(v25p, 32, 0)
		}
		wr279U32(v25p, 8, 1)
		wr279U32(v25p, 16, uint32(v8p))
		wr279U32(a8p, 8*4, uint32(uintptr(unsafe.Pointer(C.nox_gui_newButtonOrCheckbox_4A91A0(v8, v17, a5-10, C.int(v22+v10-v23), 10, C.int(v23), (*C.nox_window_data)(v25))))))

		C.memset(v25, 0, 332)
		var v19 int32
		if int8(rd279U8(v8p, 4)) >= 0 {
			wr279U32(v25p, 20, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 44, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 36, uint32(C.nox_color_black_2650656))
			wr279U32(v25p, 28, uint32(C.nox_color_orange_2614256))
			wr279U32(v25p, 52, uint32(C.nox_color_orange_2614256))
			v19 = 10
		} else {
			loadImg := func(name string) uint32 {
				k, freeK := alloc.CString(name)
				defer freeK()
				return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k))))))
			}
			wr279U32(v25p, 24, loadImg("DefaultSliderThumb"))
			wr279U32(v25p, 40, loadImg("DefaultSliderThumbLit"))
			wr279U32(v25p, 48, loadImg("DefaultSliderThumbDis"))
			wr279U32(v25p, 56, loadImg("DefaultSliderThumbLit"))
			wr279U32(v25p, 32, 0)
			v19 = 9
		}
		wr279U32(v24p, 0, 0)
		wr279U32(v24p, 4, 0)
		wr279U32(v24p, 8, 0)
		wr279U32(v24p, 12, 0)
		wr279U32(v25p, 8, 8)
		wr279U32(v25p, 16, uint32(v8p))
		wr279U32(a8p, 9*4, uint32(uintptr(unsafe.Pointer(C.nox_gui_newSlider_4B4EE0(C.int(v8p), v17, a5-C.int(v19), C.int(v22+v23), C.int(v19), C.int(v10-2*v23), (*C.uint32_t)(v25), (*C.float)(v24))))))
	}
	v20 := C.calloc(1, C.sizeof_nox_scrollListBox_data)
	C.memcpy(v20, unsafe.Pointer(opts), C.sizeof_nox_scrollListBox_data)
	wr279U32(v8p, 8*4, uint32(uintptr(v20)))
	return v8
}

// ============================================================================
// 8. server__mapgen__generate__populate.c
// ============================================================================

//export nox_xxx_mapgen_522AD0
func nox_xxx_mapgen_522AD0(a1 *C.float, a2 C.int) *C.float {
	a1p := uintptr(unsafe.Pointer(a1))
	a2p := uintptr(uint32(a2))
	v2 := int32(rd279U32(a2p, 60))
	if rd279U8(a1p, uintptr(v2+216)) != 0 {
		return nil
	}
	a1a, freeA1a := alloc.New(C.float2{})
	defer freeA1a()
	switch v2 {
	case 0:
		a1a.field_0 = C.float(float64(rd279F32(a1p, 7*4))*0.5 + float64(rd279F32(a1p, 9*4)) + 1.0)
		a1a.field_4 = C.float(float64(rd279F32(a1p, 10*4)) + 10.0)
	case 1:
		a1a.field_0 = C.float(float64(rd279F32(a1p, 7*4))*0.5 + float64(rd279F32(a1p, 9*4)) + 1.0)
		a1a.field_4 = C.float(float64(rd279F32(a1p, 12*4)) - 10.0)
	case 2:
		a1a.field_0 = C.float(float64(rd279F32(a1p, 11*4)) - 10.0)
		a1a.field_4 = C.float(float64(rd279F32(a1p, 8*4))*0.5 + float64(rd279F32(a1p, 10*4)) + 1.0)
	case 3:
		a1a.field_0 = C.float(float64(rd279F32(a1p, 9*4)) + 10.0)
		a1a.field_4 = C.float(float64(rd279F32(a1p, 8*4))*0.5 + float64(rd279F32(a1p, 10*4)) + 1.0)
	}
	C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(a2p)))
	v6 := C.nox_xxx_mapGenPlaceObj_5279B0(a1a)
	if v6 != nil {
		a2a, freeA2a := alloc.New(C.int2{})
		defer freeA2a()
		C.nox_xxx_mapGenRoundFloatToPtr_520DF0(a1a, (*C.uint32_t)(unsafe.Pointer(a2a)))
		var v13 float32
		var v7 float64
		switch rd279U32(a2p, 60) {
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
		C.sub_521BC0((*C.nox_mapgen_room_t)(unsafe.Pointer(a1p)), v15, a3, a4)
	}
	return v6
}

//export nox_xxx_mapGenMakeExit_522A40
func nox_xxx_mapGenMakeExit_522A40(a1 C.int) C.int {
	a1p := uintptr(uint32(a1))
	if rd279U32(a1p, 472) == 0 {
		return 1
	}
	for v2 := uintptr(uint32(C.sub_5259E0())); v2 != 0; v2 = uintptr(rd279U32(v2, 68)) {
		if rd279U32(v2, 0) != 1 {
			continue
		}
		v4 := a1p + 216
		for v3 := int32(0); v3 < int32(rd279U32(a1p, 472)); v3++ {
			v5 := nox_xxx_mapgen_522AD0((*C.float)(unsafe.Pointer(v2)), C.int(v4))
			if v5 != nil {
				C.sub_527D50(C.int(uintptr(unsafe.Pointer(v5))), (*C.char)(unsafe.Pointer(a1p+476)))
				return 1
			}
			v4 += 64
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
	a1p := uintptr(uint32(a1))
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
	for i := uintptr(uint32(C.sub_4D42C0())); i != 0; i = uintptr(rd279U32(i, 64)) {
		C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(-99)))
		if rd279U32(i, 372) != 0 && (rd279U8(i, 52)&2) == 0 {
			C.nox_xxx_mapgen_522340(a1, (*C.nox_mapgen_room_t)(unsafe.Pointer(i)))
		}
		if rd279U32(a1p, 60) != 0 {
			for j := uintptr(rd279U32(i, 368)); j != 0; j = uintptr(rd279U32(j, 24)) {
				var name string
				if rd279U32(j, 0) != 0 {
					name = "CrystalBlue"
				} else {
					name = "CrystalRed"
				}
				k, freeK := alloc.CString(name)
				C.nox_xxx_tileGetDefByName_51D4D0((*C.char)(unsafe.Pointer(k)))
				freeK()
				w := int64((float64(rd279F32(j, 12)) - float64(rd279F32(j, 4)) + 0.5) * 0.030743772)
				h := int64((float64(rd279F32(j, 16)) - float64(rd279F32(j, 8)) + 0.5) * 0.030743772)
				C.sub_5245A0(a1, (*C.float)(unsafe.Pointer(j+4)), C.int(w), C.int(h))
			}
		}
	}
	v6 := uintptr(uint32(C.sub_4D42C0()))
	pos, freePos := alloc.New(C.float2{})
	defer freePos()
	pos.field_0 = C.float((float64(rd279F32(v6, 11*4)) + float64(rd279F32(v6, 9*4))) * 0.5)
	pos.field_4 = C.float((float64(rd279F32(v6, 12*4)) + float64(rd279F32(v6, 10*4))) * 0.5)
	k, freeK := alloc.CString("PlayerStart")
	C.nox_xxx_mapGenGetObjID_527940((*C.char)(unsafe.Pointer(k)))
	freeK()
	C.nox_xxx_mapGenPlaceObj_5279B0(pos)
	C.sub_469B90((*C.int)(unsafe.Pointer(a1p + 536)))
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
