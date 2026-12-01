package legacy

/*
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
#include "GAME5_2.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guibook.h"
#include "client__gui__guispell.h"
#include "client__gui__window.h"
#include "common__gamemech__pausefx.h"
#include "common__magic__speltree.h"
#include "input_common.h"

extern uint32_t dword_8531A0_2576;
extern unsigned int nox_player_netCode_85319C;
extern int nox_win_width;
extern nox_window* nox_win_unk1;
extern float2 obj_5d4594_1046620;
extern uint32_t dword_5d4594_1046636;
extern uint32_t dword_5d4594_1046640;
extern uint32_t dword_5d4594_1046648;
extern uint32_t dword_5d4594_1046652;
extern uint32_t dword_5d4594_1046852;
extern uint32_t dword_5d4594_1046868;
extern uint32_t dword_5d4594_1046872;
extern uint32_t dword_5d4594_1046956;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1047520;
extern uint32_t dword_5d4594_1047524;
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1047936;
extern uint32_t dword_5d4594_1049496;
extern void* nox_xxx_aClosewoodengat_587000_133480;

static inline void g324_call_4BEDE0(int2* p1, int2* p2, int2* p3, int2* p4) {
	sub_4BEDE0(p1, p2, p3, p4, 19, 0.0f, sub_45D7D0, 0);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_netSpellRewardCli_45CFE0
func nox_xxx_netSpellRewardCli_45CFE0(a1, a2, a3, a4 C.int) {
	v4 := uintptr(C.dword_8531A0_2576)
	if v4 == 0 {
		return
	}
	if C.nox_xxx_playerCheckSpellClass_57AEA0(C.int(*(*uint8)(unsafe.Pointer(v4 + 2251))), a1) == 9 {
		return
	}
	*(*uint32)(unsafe.Pointer(v4 + uintptr(4*int32(a1)) + 3696)) = uint32(a2)
	var flag C.int
	if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x1000)) {
		flag = 0x2000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x4000)) {
		flag = 0x8000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x10000)) {
		flag = 0x20000
	}
	if flag != 0 {
		for v6 := C.int(1); v6 < 137; v6++ {
			if bool(C.nox_xxx_spellHasFlags_424A50(v6, flag)) && bool(C.nox_xxx_spellIsValid_424B50(v6)) {
				*(*uint32)(unsafe.Pointer(v4 + 3696 + uintptr(4*int32(v6)))) = uint32(a2)
			}
		}
	}
	C.dword_5d4594_1046868 = 0
	C.dword_5d4594_1046872 = 0
	nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Pointer(v4 + 2251))))
	if a1 == 34 {
		v8 := C.int(1)
		if *(*uint32)(unsafe.Pointer(v4 + 3832)) != 1 || a3 == 0 {
			v8 = 0
		}
		C.nox_xxx_quickbarAddTrap_460EC0(v8)
	} else if a3 != 0 {
		v9 := int32(0)
		for v9 < 137 {
			if *memmap.PtrInt32(0x5D4594, uintptr(1046960+4*v9)) == int32(a1) {
				break
			}
			v9++
		}
		if v9 != 137 {
			nox_xxx_bookHideMB_45ACA0(0)
			nox_xxx_bookMoveToPage_45B930(C.int(v9))
			nox_xxx_book_45B010(0)
			C.nox_xxx_bookRewardCli_499CF0((*C.int)(unsafe.Pointer(uintptr(2))), a1, a4)
		}
	}
}

//export nox_xxx_netGuideRewardCli_45D140
func nox_xxx_netGuideRewardCli_45D140(a1, a2 C.int) {
	v2 := uintptr(C.dword_8531A0_2576)
	if v2 == 0 {
		return
	}
	*(*uint32)(unsafe.Pointer(v2 + uintptr(4*int32(a1)) + 4244)) = 1
	for off := uintptr(132124); ; off += 4 {
		p := uintptr(*memmap.PtrUint32(0x587000, off))
		if p == 0 {
			break
		}
		if int32(*(*uint32)(unsafe.Pointer(p))) == int32(a1) {
			for q := p + 4; ; q += 4 {
				v5 := *(*uint32)(unsafe.Pointer(q))
				if v5 == 0 {
					break
				}
				*(*uint32)(unsafe.Pointer(v2 + uintptr(4*v5) + 4244)) = 1
			}
		}
	}
	C.dword_5d4594_1046868 = 1
	C.dword_5d4594_1046872 = 1
	nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Pointer(v2 + 2251))))
	if a2 != 0 {
		v8 := int32(0)
		for v8 < 41 {
			if *memmap.PtrInt32(0x5D4594, uintptr(1046960+4*v8)) == int32(a1) {
				break
			}
			v8++
		}
		if v8 != 41 {
			nox_xxx_bookHideMB_45ACA0(0)
			nox_xxx_bookMoveToPage_45B930(C.int(v8))
			nox_xxx_book_45B010(0)
			C.nox_xxx_bookRewardCli_499CF0((*C.int)(unsafe.Pointer(uintptr(4))), a1, 0)
		}
	}
}

//export nox_xxx_bookSetForward_45D200
func nox_xxx_bookSetForward_45D200(a1 *C.int, a2 C.int, a3 *C.int2) *C.int {
	C.nox_xxx_bookShowMB_45AD70(1)
	C.nox_window_setPos_46A9B0(C.nox_win_unk1, a3.field_0, a3.field_4)
	kind := uintptr(unsafe.Pointer(a1))
	if kind == 2 || kind == 4 {
		v5 := int32(0)
		for v5 < 137 {
			if *memmap.PtrInt32(0x5D4594, uintptr(1046960+4*v5)) == int32(a2) {
				break
			}
			v5++
		}
		if v5 != 137 {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(nox_xxx_bookMoveToPage_45B930(C.int(v5))))))
		}
		return (*C.int)(memmap.PtrOff(0x5D4594, 1047508))
	}
	if kind == 3 {
		v4 := int32(0)
		for v4 < 6 {
			if *memmap.PtrInt32(0x5D4594, uintptr(1046960+4*v4)) == int32(a2) {
				break
			}
			v4++
		}
		if v4 != 6 {
			return (*C.int)(unsafe.Pointer(uintptr(uint32(nox_xxx_bookMoveToPage_45B930(C.int(v4))))))
		}
		return (*C.int)(memmap.PtrOff(0x5D4594, 1046984))
	}
	return a1
}

//export nox_xxx_abilityReward_45D290
func nox_xxx_abilityReward_45D290(a1 C.int, a2 *C.char, a3 C.int) {
	res := C.nox_common_playerInfoGetByID_417040(C.int(C.nox_player_netCode_85319C))
	if res == nil {
		return
	}
	C.dword_5d4594_1046868 = 0
	C.dword_5d4594_1046872 = 0
	nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Add(unsafe.Pointer(res), 2251))))
	if a2 != nil {
		v4 := int32(0)
		for v4 < 6 {
			if *memmap.PtrInt32(0x5D4594, uintptr(1046960+4*v4)) == int32(a1) {
				break
			}
			v4++
		}
		if v4 != 6 {
			nox_xxx_bookHideMB_45ACA0(0)
			nox_xxx_bookMoveToPage_45B930(C.int(v4))
			nox_xxx_book_45B010(0)
			if a3 != 0 {
				C.nox_xxx_bookRewardCli_499CF0((*C.int)(unsafe.Pointer(uintptr(3))), a1, a3)
			}
		}
	}
}

//export sub_45D320
func sub_45D320(a1 C.int) C.int {
	v1 := uintptr(C.dword_8531A0_2576)
	result := nox_xxx_bookHideMB_45ACA0(1)
	if v1 == 0 {
		return result
	}
	*(*uint32)(unsafe.Pointer(v1 + uintptr(4*int32(a1)) + 3696)) = 0
	C.sub_461360(a1)
	var v3 C.int
	if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x1000)) {
		v3 = 0x2000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x4000)) {
		v3 = 0x8000
	} else if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x10000)) {
		v3 = 0x20000
	} else {
		return nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Pointer(v1 + 2251))))
	}
	for v4 := C.int(1); v4 < 137; v4++ {
		if bool(C.nox_xxx_spellHasFlags_424A50(v4, v3)) && bool(C.nox_xxx_spellIsValid_424B50(v4)) {
			*(*uint32)(unsafe.Pointer(v1 + 3696 + uintptr(4*int32(v4)))) = 0
			C.sub_461360(v4)
		}
	}
	return nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Pointer(v1 + 2251))))
}

//export sub_45D400
func sub_45D400(a1 C.int) C.int {
	v1 := uintptr(C.dword_8531A0_2576)
	result := nox_xxx_bookHideMB_45ACA0(1)
	if v1 == 0 {
		return result
	}
	*(*uint32)(unsafe.Pointer(v1 + uintptr(4*int32(a1)) + 4244)) = 0
	C.sub_461360(a1 + 74)
	for off := uintptr(132124); ; off += 4 {
		p := uintptr(*memmap.PtrUint32(0x587000, off))
		if p == 0 {
			break
		}
		if int32(*(*uint32)(unsafe.Pointer(p))) == int32(a1) {
			for q := p + 4; ; q += 4 {
				v5 := *(*uint32)(unsafe.Pointer(q))
				if v5 == 0 {
					break
				}
				*(*uint32)(unsafe.Pointer(v1 + uintptr(4*v5) + 4244)) = 0
				C.sub_461360(C.int(v5) + 74)
			}
		}
	}
	return nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Pointer(v1 + 2251))))
}

//export nox_xxx_clientQuestDisableAbility_45D4A0
func nox_xxx_clientQuestDisableAbility_45D4A0(a1 C.int) *C.char {
	nox_xxx_bookHideMB_45ACA0(1)
	C.nox_xxx_netAbilityRewardCli_4611E0(a1, 0, nil)
	if C.dword_5d4594_1047516 != 0 {
		*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + uintptr(4*int32(a1)) + 3696)) = 0
	}
	C.sub_461360(a1)
	res := C.nox_common_playerInfoGetByID_417040(C.int(C.nox_player_netCode_85319C))
	if res != nil {
		return (*C.char)(unsafe.Pointer(uintptr(uint32(nox_xxx_guiSpellSortList_45ADF0(C.int(*(*uint8)(unsafe.Add(unsafe.Pointer(res), 2251))))))))
	}
	return nil
}

//export nox_xxx_bookFillAll_45D570
func nox_xxx_bookFillAll_45D570(a1, a2 C.int) {
	if C.dword_5d4594_1047520 == 1 {
		return
	}
	C.nox_xxx_quickBarClose_4606B0()
	*memmap.PtrUint32(0x5D4594, 1046612) = uint32(C.nox_xxx_buttonsGetSelectedRow_45E180())
	if a1 == 2 && bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x15000)) {
		return
	}
	if C.nox_xxx_buttonHaveSpellInBarMB_4612D0(a2) == 1 {
		return
	}
	var slot C.int
	if a1 == 2 || a1 == 4 {
		slot = C.nox_xxx_buttonFindFirstEmptySlot_461250()
	} else if a1 == 3 {
		slot = C.sub_4612A0()
	} else {
		return
	}
	C.dword_5d4594_1046852 = C.uint32_t(slot)
	if slot == -1 {
		return
	}
	C.dword_5d4594_1047520 = 1
	if a1 == 2 || a1 == 3 {
		C.dword_5d4594_1046868 = 0
		C.dword_5d4594_1046872 = 0
	} else {
		C.dword_5d4594_1046868 = 1
		C.dword_5d4594_1046872 = 1
	}
	C.sub_45D550((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1046844)))
	C.dword_5d4594_1046636 = C.uint32_t(math.Float32bits(float32(float64(*memmap.PtrInt32(0x5D4594, 1046844)))))
	C.dword_5d4594_1046640 = C.uint32_t(math.Float32bits(float32(float64(*memmap.PtrInt32(0x5D4594, 1046848)))))
	w956 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046956)))
	C.nox_window_setPos_46A9B0(w956, C.int(*memmap.PtrInt32(0x5D4594, 1046844)), C.int(*memmap.PtrInt32(0x5D4594, 1046848)))
	C.nox_xxx_buttonSetImgMB_461320(C.int(C.dword_5d4594_1046852), (*C.uint32_t)(memmap.PtrOff(0x5D4594, 1046668)))
	var p3, p4 C.int2
	p3.field_0 = 400
	p3.field_4 = -500
	p4.field_0 = 350
	p4.field_4 = 400
	C.dword_5d4594_1047524 = C.uint32_t(a2)
	if a1 == 3 {
		C.dword_5d4594_1046652 = 1
	} else {
		C.dword_5d4594_1046652 = 0
	}
	*memmap.PtrUint32(0x5D4594, 1046676) = uint32(a1)
	C.nox_client_setRenderGUI(1)
	*memmap.PtrUint32(0x5D4594, 1046680) = 0
	C.g324_call_4BEDE0((*C.int2)(memmap.PtrOff(0x5D4594, 1046844)), (*C.int2)(memmap.PtrOff(0x5D4594, 1046668)), &p3, &p4)
	*memmap.PtrUint32(0x5D4594, 1046628) = 0
	C.obj_5d4594_1046620.field_0 = C.float(*memmap.PtrFloat32(0x5D4594, 1046692) - *memmap.PtrFloat32(0x5D4594, 1046684))
	C.obj_5d4594_1046620.field_4 = C.float(*memmap.PtrFloat32(0x5D4594, 1046696) - *memmap.PtrFloat32(0x5D4594, 1046688))
	C.nox_xxx_utilNormalizeVector_509F20(&C.obj_5d4594_1046620)
	v3 := 10.0
	if C.nox_win_width < 1000 {
		if C.nox_win_width < 750 {
			v3 = 6.0
		} else {
			v3 = 8.0
		}
	}
	C.obj_5d4594_1046620.field_0 = C.float(float64(C.obj_5d4594_1046620.field_0) * v3)
	C.obj_5d4594_1046620.field_4 = C.float(float64(C.obj_5d4594_1046620.field_4) * v3)
	C.nox_window_set_hidden(w956, 0)
	C.nox_xxx_wndShowModalMB_46A8C0(w956)
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		C.sub_57AF30(0, a1)
	}
	C.dword_5d4594_1046648 = C.uint32_t(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) || C.nox_gui_xxx_check_446360() == 1 || C.nox_xxx_gameGet_4DB1B0() == 1 {
		C.sub_45D870()
	}
}

//export sub_45D7D0
func sub_45D7D0(a1 *C.int, a2 *C.int) C.int {
	cnt := *memmap.PtrInt32(0x5D4594, 1046680)
	if cnt < 20 {
		cnt++
		p1 := (*[2]int32)(unsafe.Pointer(a1))
		p2 := (*[2]int32)(unsafe.Pointer(a2))
		off := uintptr(8 * cnt)
		*memmap.PtrFloat32(0x5D4594, 1046676+off) = float32(float64(p1[0]))
		*memmap.PtrFloat32(0x5D4594, 1046680+off) = float32(float64(p1[1]))
		*memmap.PtrFloat32(0x5D4594, 1046684+off) = float32(float64(p2[0]))
		*memmap.PtrInt32(0x5D4594, 1046680) = cnt
		*memmap.PtrFloat32(0x5D4594, 1046688+off) = float32(float64(p2[1]))
	}
	return C.int(cnt)
}

//export sub_45D810
func sub_45D810() {
	if C.dword_5d4594_1047520 != 0 {
		C.dword_5d4594_1047520 = 0
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046956))), 1)
		C.dword_5d4594_1046648 = 0
		nox_xxx_clientUpdateButtonRow_45E110(C.int(*memmap.PtrInt32(0x5D4594, 1046612)))
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			C.sub_57B0A0()
			C.sub_413A00(0)
		}
	}
}

//export nox_xxx_book_45DBE0
func nox_xxx_book_45DBE0(a1 unsafe.Pointer, a2, a3 C.int) unsafe.Pointer {
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	nox_xxx_spellKeyPackSetSpell_45DC40(C.int(uintptr(pack)), a2, a3)
	if uintptr(a1) == 2 {
		arr := uintptr(*(*uint32)(unsafe.Add(pack, 204)))
		if a2 != 0 && bool(C.nox_xxx_spellHasFlags_424A50(a2, 0x600)) {
			*(*uint8)(unsafe.Pointer(arr + uintptr(8*int32(a3)) + 4)) = 1
			return unsafe.Pointer(uintptr(1))
		}
		*(*uint8)(unsafe.Pointer(arr + uintptr(8*int32(a3)) + 4)) = 0
		return pack
	}
	return a1
}

//export nox_xxx_spellKeyPackSetSpell_45DC40
func nox_xxx_spellKeyPackSetSpell_45DC40(a1, a2, a3 C.int) {
	p := uintptr(uint32(a1))
	arr := uintptr(*(*uint32)(unsafe.Pointer(p + 204)))
	*(*uint32)(unsafe.Pointer(arr + uintptr(8*int32(a3)))) = uint32(a2)
	slotWin := uintptr(*(*uint32)(unsafe.Pointer(p + uintptr(4*int32(a3)) + 212)))
	if slotWin != 0 {
		v3 := C.nox_xxx_spellTitle_424930(a2)
		C.nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(unsafe.Pointer(slotWin+36)), v3)
	}
	if C.dword_8531A0_2576 != 0 {
		nox_xxx_clientPlaySoundSpecial_452D80(794, 100)
	}
}

//export nox_xxx_bookSpellDrop_45DCA0
func nox_xxx_bookSpellDrop_45DCA0(a1 C.int, a2 C.char, a3, a4 C.int, a5 *C.int) C.int {
	v5 := uint16(0)
	v14 := uint16(137)
	v13 := uint16(0)
	box0 := (*C.int)(memmap.PtrOff(0x5D4594, 1047940))
	w8148 := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1048148))))
	if (C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w8148) != 0 || C.nox_xxx_spellPutInBox_45DEB0(box0, a1, a3, a4) == 0) && a5 != box0 {
		v6 := int32(4)
		if *memmap.PtrUint32(0x5D4594, 1049476) != 0 {
			v6 = 0
		}
		for {
			off := uintptr(1048196 + 256*v6)
			if off >= 1049476 {
				break
			}
			v7 := (*C.int)(memmap.PtrOff(0x5D4594, off))
			v9 := C.nox_xxx_spellBoxPointToWnd_45DE60(C.int(uintptr(unsafe.Pointer(v7))), a3, a4)
			if v9 >= 0 {
				v10 := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(v7), 51*4)))
				v14 = *(*uint16)(unsafe.Pointer(v10 + uintptr(8*int32(v9))))
				v13 = uint16(*(*uint8)(unsafe.Pointer(v10 + uintptr(8*int32(v9)) + 4)))
			}
			if C.nox_xxx_spellPutInBox_45DEB0(v7, a1, a3, a4) != 0 {
				v11 := uintptr(v6 << 8)
				dst := (*uint8)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1048400+v11)) + uintptr(8*int32(v9)) + 4))
				if C.nox_xxx_bookGetSpellDnDType_477670() == 1 {
					if bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x600)) {
						*dst = 1
					} else {
						*dst = 0
					}
				} else {
					*dst = uint8(a2)
				}
				C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1048196+v11))))
				break
			}
			v6++
		}
		v5 = v13
	}
	return C.int(uint32(v5) | (uint32(v14) << 16))
}

//export nox_xxx_guiSpellSetCursor_45DF60
func nox_xxx_guiSpellSetCursor_45DF60(a1 C.int, a2 C.char) C.int {
	if a1 == 0 {
		*memmap.PtrUint32(0x5D4594, 1047928) = 0
		return 0
	}
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	if (uint8(a2)&1) == 0 || bool(C.nox_xxx_spellHasFlags_424A50(a1, 0x2000)) {
		*memmap.PtrUint32(0x5D4594, 1047556) = uint32(a1)
		*memmap.PtrUint32(0x5D4594, 1047928) = 1
		return 0
	}
	C.nox_xxx_guiSpell_45DA10(a1)
	return 1
}

//export sub_45DFC0
func sub_45DFC0(a1 C.int) C.int {
	if a1 == 0 {
		C.dword_5d4594_1047932 = 0
		C.dword_5d4594_1047936 = 0
		return 0
	}
	v2 := *memmap.PtrInt32(0x5D4594, uintptr(1047764+24*int32(a1)+4))
	if v2 != 0 {
		C.dword_5d4594_1047932 = 0
		C.dword_5d4594_1047936 = 0
		C.nox_xxx_clientSendAbil_45DAF0(a1)
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return C.int(v2)
	}
	v3 := *memmap.PtrUint32(0x5D4594, uintptr(1047764+24*int32(a1)))
	C.dword_5d4594_1047932 = 1
	C.dword_5d4594_1047936 = C.uint32_t(v3)
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	return 0
}

//export nox_xxx_clientUpdateButtonRow_45E110
func nox_xxx_clientUpdateButtonRow_45E110(a1 C.int) C.int {
	if a1 >= 0 && a1 < 5 && *memmap.PtrUint32(0x5D4594, 1049476) == 0 && C.dword_5d4594_1049496 == 0 {
		pack := C.nox_xxx_aClosewoodengat_587000_133480
		*(*uint8)(unsafe.Add(pack, 200)) = uint8(a1)
		*(*uint32)(unsafe.Add(pack, 204)) = uint32(uintptr(pack)) + 40*uint32(*(*uint8)(unsafe.Add(pack, 200)))
		if C.dword_8531A0_2576 != 0 {
			nox_xxx_clientPlaySoundSpecial_452D80(798, 100)
		}
		return C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack)))
	}
	return a1
}
