package legacy

/*
#include <stdlib.h>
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
#include "input_common.h"
#include "client__drawable__drawable.h"
#include "client__gui__guibook.h"
#include "client__gui__guispell.h"
#include "client__gui__window.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"

extern uint32_t dword_8531A0_2576;
extern int nox_win_width;
extern int nox_win_height;
extern nox_window* nox_win_unk1;
extern uint32_t dword_5d4594_1046656;
extern uint32_t dword_5d4594_1046864;
extern uint32_t dword_5d4594_1046868;
extern uint32_t dword_5d4594_1046872;
extern uint32_t dword_5d4594_1046924;
extern uint32_t dword_5d4594_1046928;
extern uint32_t dword_5d4594_1046932;
extern uint32_t dword_5d4594_1046936;
extern uint32_t dword_5d4594_1046944;
extern uint32_t dword_5d4594_1046948;
extern uint32_t dword_5d4594_1046952;
extern uint32_t dword_5d4594_1046956;
extern uint32_t dword_5d4594_1047512;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1047520;
extern uint32_t dword_5d4594_1047528;
extern uint32_t dword_5d4594_1047532;
extern uint32_t dword_5d4594_1047536;
extern uint32_t dword_5d4594_1047540;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132132;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132136;

static int g323_qsort_cmp(const void* a, const void* b) {
	return nox_xxx_guiSpellSortFn_45ABC0((void*)a, (void*)b);
}
static void g323_qsort_spells(void* base, size_t n) {
	qsort(base, n, 4, g323_qsort_cmp);
}
static inline uint32_t g323_fn_click_creature(void) {
	return (uint32_t)(uintptr_t)nox_xxx_bookClickCreature_45B200;
}
static inline uint32_t g323_fn_click_spell(void) {
	return (uint32_t)(uintptr_t)nox_xxx_bookClickSpell_45B1F0;
}
static inline void g323_set_book_funcs_main(nox_window* w) {
	nox_window_set_all_funcs(w, (int(*)(nox_window*, int, int, int))nox_xxx_bookListWndProc_45B5F0, (int(*)(nox_window*, nox_window_data*))nox_xxx_bookDrawList_45BD40, 0);
}
static inline void g323_set_book_funcs_tab(nox_window* w) {
	nox_window_set_all_funcs(w, (int(*)(nox_window*, int, int, int))nox_xxx_bookChildWndProcMB_45B360, (int(*)(nox_window*, nox_window_data*))nox_xxx_book_45BD30, (int(*)(nox_window*, nox_window_data*, int))nox_xxx_book_45CF00);
}
static inline void g323_set_book_funcs_prev(nox_window* w) {
	nox_window_set_all_funcs(w, (int(*)(nox_window*, int, int, int))nox_xxx_book_45B210, 0, 0);
}
static inline void g323_set_book_funcs_next(nox_window* w) {
	nox_window_set_all_funcs(w, (int(*)(nox_window*, int, int, int))nox_xxx_bookWndProc_45B070, 0, 0);
}
static inline void g323_set_book_funcs_icon(nox_window* w) {
	nox_window_set_all_funcs(w, (int(*)(nox_window*, int, int, int))nox_xxx_bookWndFn_45CC10, (int(*)(nox_window*, nox_window_data*))nox_xxx_bookDrawIconFn_45CB30, 0);
}
static inline void g323_set_book_funcs_drag(nox_window* w) {
	nox_window_set_all_funcs(w, 0, (int(*)(nox_window*, nox_window_data*))nox_xxx_bookDrawFn_45C7D0, 0);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_45A9B0
func sub_45A9B0(a1p *C.nox_drawable, a2p *C.nox_drawable) {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	v3 := int32(0)
	v16 := int32(0)
	v17 := C.nox_xxx_draw_452270(C.int(*(*uint32)(unsafe.Add(p1, 492))))
	v18p := C.nox_draw_getViewport_437250()
	if v17 == nil || v18p == nil {
		return
	}
	v18 := (*[8]int32)(unsafe.Pointer(v18p))
	if (*(*uint32)(unsafe.Add(p1, 120))&0x1000000) != 0 && (*(*uint8)(unsafe.Add(p1, 280))&0xC) == 0 {
		v7 := *(*int32)(unsafe.Add(p2, 12)) - *(*int32)(unsafe.Add(p1, 12))
		v8 := *(*int32)(unsafe.Add(p2, 16)) - *(*int32)(unsafe.Add(p1, 16))
		v10 := int32(C.sub_4522A0(C.int(uintptr(unsafe.Pointer(v17)))))
		if v7 < v10 && v8 < v10 && v10 > 0 {
			v11 := int32(int64(math.Sqrt(float64(v8*v8 + v7*v7 + 1))))
			if v11 < v10 {
				v12 := 100 * (v10 - v11) / v10
				v3 = v12
				if v12 <= 100 {
					if v12 < 0 {
						v3 = 0
					}
				} else {
					v3 = 100
				}
				v16 = 50 * (*(*int32)(unsafe.Add(p1, 12)) - v18[6] - v18[0]) / (int32(C.nox_win_width) / 2)
			}
		}
	}
	v13 := (*C.int)(unsafe.Add(p1, 496))
	v14 := C.sub_452EB0(v13)
	if v3 != 0 {
		if v14 != 0 {
			C.sub_452FE0(v14, C.int(v16))
			C.sub_452F50(v14, C.int(v3))
		} else {
			v15 := nox_xxx_draw_452300((*C.uint32_t)(unsafe.Pointer(v17)))
			if v15 != nil {
				C.sub_452EE0(C.int(uintptr(unsafe.Pointer(v15))), C.int(v3))
				C.sub_452F80(C.int(uintptr(unsafe.Pointer(v15))), C.int(v16))
				C.sub_452E90((*C.uint32_t)(unsafe.Pointer(v13)), C.int(uintptr(unsafe.Pointer(v15))))
			}
		}
	} else if v14 != 0 {
		C.sub_4523D0(unsafe.Pointer(uintptr(uint32(v14))))
	}
}

//export nox_xxx_guiSpellSortFn_45ABC0
func nox_xxx_guiSpellSortFn_45ABC0(a1 unsafe.Pointer, a2 unsafe.Pointer) C.int {
	v1 := C.int(*(*uint32)(a1))
	v2 := C.int(*(*uint32)(a2))
	var v3, v4 *C.wchar2_t
	if C.dword_5d4594_1046868 == 1 {
		v3 = (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(v1)))))
		v4 = (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(v2)))))
	} else if *(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251)) != 0 {
		v3 = C.nox_xxx_spellTitle_424930(v1)
		v4 = C.nox_xxx_spellTitle_424930(v2)
	} else {
		v3 = C.nox_xxx_abilityGetName_0_425260(v1)
		v4 = C.nox_xxx_abilityGetName_0_425260(v2)
	}
	if v3 != nil && v4 != nil {
		return C._nox_wcsicmp(v3, v4)
	}
	return 0
}

//export nox_client_toggleSpellbook_45AC70
func nox_client_toggleSpellbook_45AC70() {
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(C.nox_win_unk1) != 0 {
		C.nox_xxx_bookShowMB_45AD70(0)
	} else {
		nox_xxx_bookHideMB_45ACA0(0)
	}
}

//export nox_xxx_bookHideMB_45ACA0
func nox_xxx_bookHideMB_45ACA0(a1 C.int) C.int {
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(C.nox_win_unk1) != 0 || C.dword_5d4594_1047520 == 1 {
		return 0
	}
	C.dword_5d4594_1046864 = 0
	C.set_dword_5d4594_3799468(1)
	if C.dword_5d4594_1046872 != 0 {
		C.dword_5d4594_1046868 = 1
	} else {
		C.dword_5d4594_1046868 = 0
	}
	if C.nox_xxx_wndGetCaptureMain_46AE00() == C.nox_win_unk1 {
		C.nox_xxx_wndClearCaptureMain_46ADE0(C.nox_win_unk1)
	}
	C.nox_window_set_hidden(C.nox_win_unk1, 1)
	nox_xxx_clientPlaySoundSpecial_452D80(787, 100)
	if a1 != 0 {
		C.nox_xxx_aNox_cfg_0_587000_132132 = 1
		C.dword_5d4594_1046936 = 0
		C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 1)
	}
	if C.nox_xxx_bookGetSpellDnDType_477670() == 1 {
		C.nox_xxx_bookSpellDnDclear_477660()
	}
	return 1
}

//export nox_xxx_guiSpellSortList_45ADF0
func nox_xxx_guiSpellSortList_45ADF0(a1 C.int) C.int {
	v1 := C.int(0)
	C.dword_5d4594_1046656 = C.uint32_t(C.nox_xxx_guiFontHeightMB_43F320(nil) + 2)
	*memmap.PtrUint32(0x5D4594, 1047508) = 0
	C.dword_5d4594_1047512 = 0
	v9 := 2*(141/uint32(C.dword_5d4594_1046656)) - 2
	allAllowed := bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096))
	if C.dword_5d4594_1046868 == 1 {
		for i := C.nox_xxx_bookGetFirstCreMB_427300(); i != 0; i = C.nox_xxx_bookGetNextCre_427320(i) {
			if allAllowed || *(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + uintptr(4*int32(i)) + 4244)) != 0 {
				if C.nox_xxx_bookCreatureTest_4D70C0(i) != 0 {
					cnt := *memmap.PtrUint32(0x5D4594, 1047508)
					v1 = 1
					*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*cnt)) = uint32(i)
					*memmap.PtrUint32(0x5D4594, 1047508) = cnt + 1
				}
			}
		}
	} else if a1 != 0 {
		for j := C.nox_xxx_spellFirstValid_424AD0(); j != 0; j = C.nox_xxx_spellNextValid_424AF0(j) {
			if j != 34 && C.nox_xxx_playerCheckSpellClass_57AEA0(a1, j) == 0 &&
				(allAllowed || *(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + uintptr(4*int32(j)) + 3696)) != 0) {
				if bool(C.nox_xxx_spellHasFlags_424A50(j, 0x15000)) {
					C.dword_5d4594_1047512++
				}
				if !bool(C.nox_xxx_spellHasFlags_424A50(j, 0x2000)) {
					cnt := *memmap.PtrUint32(0x5D4594, 1047508)
					v1 = 1
					*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*cnt)) = uint32(j)
					*memmap.PtrUint32(0x5D4594, 1047508) = cnt + 1
				}
			}
		}
	} else {
		for k := C.nox_xxx_bookFirstKnownAbil_425330(); k != 0; k = C.nox_xxx_bookNextKnownAbil_425350(k) {
			if allAllowed || *(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + uintptr(4*int32(k)) + 3696)) != 0 {
				cnt := *memmap.PtrUint32(0x5D4594, 1047508)
				v1 = 1
				*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*cnt)) = uint32(k)
				*memmap.PtrUint32(0x5D4594, 1047508) = cnt + 1
			}
		}
	}
	n := *memmap.PtrUint32(0x5D4594, 1047508) - uint32(C.dword_5d4594_1047512)
	*memmap.PtrUint32(0x5D4594, 1046940) = n/v9 + 1
	C.g323_qsort_spells(memmap.PtrOff(0x5D4594, 1046960), C.size_t(n))
	return v1
}

//export nox_xxx_book_45B010
func nox_xxx_book_45B010(a1 C.int) {
	if C.nox_gui_xxx_check_446360() != 0 || C.sub_4AE3D0() != 0 {
		return
	}
	if a1 != 0 || C.nox_xxx_get_57AF20() == 0 {
		C.dword_5d4594_1046864 = 1
		if C.dword_5d4594_1046872 != 0 {
			C.dword_5d4594_1046868 = 1
		} else {
			C.dword_5d4594_1046868 = 0
		}
		C.nox_xxx_wndShowModalMB_46A8C0(C.nox_win_unk1)
		nox_xxx_clientPlaySoundSpecial_452D80(786, 100)
	}
}

func g323BookBlocked() bool {
	p := uintptr(*memmap.PtrUint32(0x852978, 8))
	return p != 0 && C.sub_478030() == 0 && C.sub_47A260() == 0 && (*(*uint8)(unsafe.Pointer(p+120))&2) == 2
}

func g323SetAnim(animGlobal C.uint32_t, fn uint32, mode C.uint32_t) {
	sub := uintptr(*(*uint32)(unsafe.Pointer(uintptr(animGlobal) + 96)))
	*(*uint32)(unsafe.Pointer(sub)) = fn
	C.dword_5d4594_1046868 = mode
	*(*uint32)(unsafe.Pointer(sub + 12)) = uint32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
}

//export nox_xxx_bookWndProc_45B070
func nox_xxx_bookWndProc_45B070(a1, a2 C.int) C.int {
	if C.dword_5d4594_1047520 == 1 {
		return 1
	}
	if a2 == 10 {
		nox_client_toggleSpellbook_45AC70()
		return 1
	}
	if g323BookBlocked() {
		return 1
	}
	if a2 != 5 {
		return 0
	}
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046944))), 0)
	fn := uint32(C.g323_fn_click_spell())
	if C.dword_5d4594_1046872 != 0 {
		fn = uint32(C.g323_fn_click_creature())
	}
	if C.nox_xxx_aNox_cfg_0_587000_132132 != 0 {
		if uint32(C.dword_5d4594_1046936)+1 < *memmap.PtrUint32(0x5D4594, 1046940) {
			C.dword_5d4594_1046936++
		} else {
			C.dword_5d4594_1046932 = 0
			C.nox_xxx_aNox_cfg_0_587000_132132 = 0
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 0)
		}
		g323SetAnim(C.dword_5d4594_1046924, fn, 2)
		nox_xxx_clientPlaySoundSpecial_452D80(788, 100)
		return 1
	}
	if uint32(C.dword_5d4594_1046932) < *memmap.PtrUint32(0x5D4594, 1047508)-uint32(C.dword_5d4594_1047512)-1 {
		C.dword_5d4594_1046932++
		g323SetAnim(C.dword_5d4594_1046924, fn, 2)
		nox_xxx_clientPlaySoundSpecial_452D80(788, 100)
		return 1
	}
	return 1
}

//export nox_xxx_book_45B210
func nox_xxx_book_45B210(a1, a2 C.int) C.int {
	if C.dword_5d4594_1047520 == 1 {
		return 1
	}
	if a2 == 10 {
		nox_client_toggleSpellbook_45AC70()
		return 1
	}
	if g323BookBlocked() {
		return 1
	}
	if a2 != 5 {
		return 0
	}
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046948))), 0)
	if C.nox_xxx_aNox_cfg_0_587000_132132 == 0 {
		if int32(C.dword_5d4594_1046932) < *memmap.PtrInt32(0x5D4594, 1047508)-int32(C.dword_5d4594_1047512) {
			if int32(C.dword_5d4594_1046932) <= 0 {
				C.nox_xxx_aNox_cfg_0_587000_132132 = 1
				C.dword_5d4594_1046936 = C.uint32_t(*memmap.PtrUint32(0x5D4594, 1046940) - 1)
				C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 1)
			} else {
				C.dword_5d4594_1046932--
			}
		} else {
			C.nox_xxx_aNox_cfg_0_587000_132132 = 1
			C.dword_5d4594_1046936 = 0
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 1)
		}
	} else {
		if C.dword_5d4594_1046936 == 0 {
			return 1
		}
		C.dword_5d4594_1046936--
	}
	fn := uint32(C.g323_fn_click_spell())
	if C.dword_5d4594_1046872 != 0 {
		fn = uint32(C.g323_fn_click_creature())
	}
	g323SetAnim(C.dword_5d4594_1046928, fn, 3)
	nox_xxx_clientPlaySoundSpecial_452D80(788, 100)
	return 1
}

//export nox_xxx_bookChildWndProcMB_45B360
func nox_xxx_bookChildWndProcMB_45B360(a1 *C.uint32_t, a2 C.uint) C.int {
	v2 := 0
	if C.dword_5d4594_1047520 == 1 || g323BookBlocked() {
		return 1
	}
	if a2 != 5 {
		if a2 <= 5 || a2 > 7 {
			return 0
		}
		return 1
	}
	id := *a1
	if id == 1310 {
		if C.dword_5d4594_1046872 != 0 {
			pclass := C.int(*(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251)))
			C.dword_5d4594_1046868 = 0
			C.dword_5d4594_1046872 = 0
			if nox_xxx_guiSpellSortList_45ADF0(pclass) == 0 {
				C.dword_5d4594_1046868 = 1
				C.dword_5d4594_1046872 = 1
				nox_xxx_guiSpellSortList_45ADF0(pclass)
				nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
				return 1
			}
			v2 = 1
		}
		if C.nox_xxx_aNox_cfg_0_587000_132132 == 0 || C.dword_5d4594_1046936 != 0 || v2 == 1 {
			C.nox_xxx_aNox_cfg_0_587000_132132 = 1
			C.dword_5d4594_1046936 = 0
			nox_xxx_clientPlaySoundSpecial_452D80(788, 100)
			g323SetAnim(C.dword_5d4594_1046928, uint32(C.g323_fn_click_spell()), 3)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 1)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046948))), 0)
			C.nox_xxx_wndClearCaptureMain_46ADE0(C.nox_win_unk1)
			C.nox_xxx_bookSpellDnDclear_477660()
		}
		return 1
	}
	if id != 1320 {
		return 1
	}
	if C.dword_5d4594_1046872 != 1 {
		pclass := C.int(*(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251)))
		C.dword_5d4594_1046868 = 1
		C.dword_5d4594_1046872 = 1
		if nox_xxx_guiSpellSortList_45ADF0(pclass) == 0 {
			C.dword_5d4594_1046868 = 0
			C.dword_5d4594_1046872 = 0
			nox_xxx_guiSpellSortList_45ADF0(pclass)
			nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
			return 1
		}
		v2 = 1
	}
	if C.nox_xxx_aNox_cfg_0_587000_132132 != 0 && C.dword_5d4594_1046936 == 0 && v2 != 1 {
		return 1
	}
	C.nox_xxx_aNox_cfg_0_587000_132132 = 1
	C.dword_5d4594_1046936 = 0
	nox_xxx_clientPlaySoundSpecial_452D80(788, 100)
	if v2 == 1 {
		g323SetAnim(C.dword_5d4594_1046924, uint32(C.g323_fn_click_creature()), 2)
	} else {
		g323SetAnim(C.dword_5d4594_1046928, uint32(C.g323_fn_click_creature()), 3)
	}
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 1)
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046948))), 0)
	C.nox_xxx_wndClearCaptureMain_46ADE0(C.nox_win_unk1)
	C.nox_xxx_bookSpellDnDclear_477660()
	return 1
}

//export nox_xxx_bookListWndProc_45B5F0
func nox_xxx_bookListWndProc_45B5F0(a1 C.int, a2 C.uint, a3 C.uint) C.int {
	v3 := int32(uint32(a3) >> 16)
	v4 := int32(uint16(a3))
	if C.dword_5d4594_1047520 == 1 || g323BookBlocked() {
		return 1
	}
	if C.nox_xxx_aNox_cfg_0_587000_132132 == 0 {
		if a2 >= 5 {
			if a2 <= 8 {
				return 1
			}
			if a2 == 11 {
				nox_client_toggleSpellbook_45AC70()
				return 1
			}
		}
		return 0
	}
	C.dword_5d4594_1046656 = C.uint32_t(C.nox_xxx_guiFontHeightMB_43F320(nil) + 2)
	v5 := int32(141/uint32(C.dword_5d4594_1046656) - 1)
	var v14, ay C.uint
	w1 := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1))))
	C.nox_gui_getWindowOffs_46AA20(w1, &v14, &ay)
	switch a2 {
	case 5:
		p8 := uintptr(*memmap.PtrUint32(0x852978, 8))
		if p8 != 0 && (*(*uint8)(unsafe.Pointer(p8+120))&2) == 2 {
			return 1
		}
		C.dword_5d4594_1047536 = C.uint32_t(v3)
		v8 := -19 - int32(ay) + v3
		C.dword_5d4594_1047532 = C.uint32_t(v4)
		if v8 < 0 {
			C.nox_xxx_aNox_cfg_0_587000_132136 = ^C.uint32_t(0)
			return 1
		}
		v9 := v8 / int32(C.dword_5d4594_1046656)
		if v9 >= v5 {
			C.nox_xxx_aNox_cfg_0_587000_132136 = ^C.uint32_t(0)
			return 1
		}
		if v4-int32(v14) > 145 {
			v9 += v5
		}
		C.nox_xxx_aNox_cfg_0_587000_132136 = C.uint32_t(2*v5*int32(C.dword_5d4594_1046936) + v9)
		C.nox_xxx_wndSetCaptureMain_46ADC0(w1)
		v10 := uint32(C.nox_xxx_aNox_cfg_0_587000_132136)
		if v10 >= *memmap.PtrUint32(0x5D4594, 1047508)-uint32(C.dword_5d4594_1047512) {
			C.nox_xxx_aNox_cfg_0_587000_132136 = ^C.uint32_t(0)
			return 1
		}
		v11 := *(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251))
		if v11 == 0 && C.dword_5d4594_1046868 == 0 {
			C.dword_5d4594_1047528 = C.uint32_t(*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*v10)))
			C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(C.dword_5d4594_1047528), 1)
			nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
			return 1
		}
		if v11 != 2 || C.dword_5d4594_1046868 != 1 {
			if C.dword_5d4594_1046868 != 0 {
				return 1
			}
			C.dword_5d4594_1047528 = C.uint32_t(*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*v10)))
			C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(C.dword_5d4594_1047528), 1)
			nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
			return 1
		}
		if *(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 4232)) == 0 {
			if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
				nox_xxx_bookMoveToPage_45B930(C.int(C.nox_xxx_aNox_cfg_0_587000_132136))
				C.dword_5d4594_1047528 = 0
				C.nox_xxx_aNox_cfg_0_587000_132136 = ^C.uint32_t(0)
				return 1
			}
			v10 = uint32(C.nox_xxx_aNox_cfg_0_587000_132136)
		}
		C.dword_5d4594_1047528 = C.uint32_t(*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*v10)) + 74)
		C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(C.dword_5d4594_1047528), 1)
		nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
		return 1
	case 6, 7:
		if int32(C.nox_xxx_aNox_cfg_0_587000_132136) >= 0 {
			dx := int32(C.dword_5d4594_1047532) - v4
			if dx < 0 {
				dx = -dx
			}
			dy := int32(C.dword_5d4594_1047536) - v3
			if dy < 0 {
				dy = -dy
			}
			if dx >= 5 || dy >= 5 {
				C.nox_xxx_bookSpellDrop_45DCA0(C.int(C.dword_5d4594_1047528), 0, C.int(v4), C.int(v3), nil)
			} else {
				nox_xxx_bookMoveToPage_45B930(C.int(C.nox_xxx_aNox_cfg_0_587000_132136))
			}
		}
		if C.nox_xxx_wndGetCaptureMain_46AE00() != nil {
			C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
		}
		C.nox_xxx_bookSpellDnDclear_477660()
		return 1
	case 8:
		return 1
	case 11:
		nox_client_toggleSpellbook_45AC70()
		return 1
	default:
		return 0
	}
}

//export nox_xxx_bookMoveToPage_45B930
func nox_xxx_bookMoveToPage_45B930(a1 C.int) C.int {
	C.nox_xxx_aNox_cfg_0_587000_132132 = 0
	C.dword_5d4594_1046932 = C.uint32_t(a1)
	C.dword_5d4594_1046936 = 99
	fn := uint32(C.g323_fn_click_spell())
	if C.dword_5d4594_1046872 != 0 {
		fn = uint32(C.g323_fn_click_creature())
	}
	g323SetAnim(C.dword_5d4594_1046924, fn, 2)
	nox_xxx_clientPlaySoundSpecial_452D80(788, 100)
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046952))), 0)
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046944))), 0)
	return C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1046948))), 0)
}

//export nox_xxx_bookInit_45B9D0
func nox_xxx_bookInit_45B9D0() C.int {
	C.dword_5d4594_1047516 = C.dword_8531A0_2576
	loadImg := func(name string, off uintptr) bool {
		s, freeS := alloc.CString(name)
		res := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s)))
		freeS()
		*memmap.PtrUint32(0x5D4594, off) = uint32(uintptr(unsafe.Pointer(res)))
		return res != nil
	}
	imgs := []struct {
		name string
		off  uintptr
	}{
		{"ArrowNW", 1046888},
		{"ArrowN", 1046892},
		{"ArrowNE", 1046896},
		{"ArrowW", 1046900},
		{"ArrowE", 1046908},
		{"ArrowSW", 1046912},
		{"ArrowS", 1046916},
		{"ArrowSE", 1046920},
		{"BookOfKnowledge", 1046856},
		{"GuideTabLit", 1046660},
		{"SpellTabLit", 1046644},
	}
	for _, im := range imgs {
		if !loadImg(im.name, im.off) {
			return 0
		}
	}
	sFwd, freeFwd := alloc.CString("BookPageForward")
	aFwd := C.nox_xxx_gLoadAnim_42FA20((*C.char)(unsafe.Pointer(sFwd)))
	freeFwd()
	C.dword_5d4594_1046924 = C.uint32_t(uintptr(unsafe.Pointer(aFwd)))
	if aFwd == nil {
		return 0
	}
	*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(aFwd), 96))))) = uint32(C.g323_fn_click_spell())

	sBack, freeBack := alloc.CString("BookPageBackward")
	aBack := C.nox_xxx_gLoadAnim_42FA20((*C.char)(unsafe.Pointer(sBack)))
	freeBack()
	C.dword_5d4594_1046928 = C.uint32_t(uintptr(unsafe.Pointer(aBack)))
	if aBack == nil {
		return 0
	}
	*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(aBack), 96))))) = uint32(C.g323_fn_click_spell())

	C.nox_win_unk1 = C.nox_window_new(nil, 1196, 5, C.nox_win_height-323, 285, 168, nil)
	C.g323_set_book_funcs_main(C.nox_win_unk1)
	C.nox_window_set_hidden(C.nox_win_unk1, 1)

	v1 := C.nox_window_new(C.nox_win_unk1, 8, 257, 15, 27, 40, nil)
	if v1 == nil {
		return 0
	}
	C.g323_set_book_funcs_tab(v1)
	v1.id = 1320

	v2 := C.nox_window_new(C.nox_win_unk1, 8, 253, 61, 27, 40, nil)
	if v2 == nil {
		return 0
	}
	C.g323_set_book_funcs_tab(v2)
	v2.id = 1310

	w944 := C.nox_window_new(C.nox_win_unk1, 136, 24, 138, 20, 20, nil)
	C.dword_5d4594_1046944 = C.uint32_t(uintptr(unsafe.Pointer(w944)))
	C.g323_set_book_funcs_prev(w944)
	sAW, freeAW := alloc.CString("ArrowW")
	v3 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sAW)))
	freeAW()
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1046944), C.int(uintptr(unsafe.Pointer(v3))))

	w948 := C.nox_window_new(C.nox_win_unk1, 136, 233, 138, 20, 20, nil)
	C.dword_5d4594_1046948 = C.uint32_t(uintptr(unsafe.Pointer(w948)))
	C.g323_set_book_funcs_next(w948)
	sAE, freeAE := alloc.CString("ArrowE")
	v4 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sAE)))
	freeAE()
	C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1046948), C.int(uintptr(unsafe.Pointer(v4))))

	w952 := C.nox_window_new(C.nox_win_unk1, 8, 63, 19, 30, 30, nil)
	C.dword_5d4594_1046952 = C.uint32_t(uintptr(unsafe.Pointer(w952)))
	C.g323_set_book_funcs_icon(w952)
	C.nox_window_set_hidden(w952, 1)

	w956 := C.nox_window_new(nil, 40, 0, 0, 30, 30, nil)
	C.dword_5d4594_1046956 = C.uint32_t(uintptr(unsafe.Pointer(w956)))
	C.g323_set_book_funcs_drag(w956)
	C.nox_window_set_hidden(w956, 1)

	C.dword_5d4594_1046868 = 0
	C.dword_5d4594_1046872 = 0
	C.nox_xxx_aNox_cfg_0_587000_132132 = 1
	C.dword_5d4594_1046936 = 0
	return 1
}

//export nox_xxx_bookWndFn_45CC10
func nox_xxx_bookWndFn_45CC10(a1 *C.uint32_t, a2 C.int, a3 C.uint) C.int {
	p8 := uintptr(*memmap.PtrUint32(0x852978, 8))
	if p8 != 0 && (*(*uint8)(unsafe.Pointer(p8+120))&2) == 2 {
		return 1
	}
	v4 := int32(uint32(a3) >> 16)
	if C.dword_5d4594_1046868 == 1 {
		v5 := *(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251))
		if v5 == 1 || v5 == 0 ||
			(!bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) &&
				*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516)+4232)) == 0) {
			return 0
		}
	}
	w1 := (*C.nox_window)(unsafe.Pointer(a1))
	switch a2 {
	case 5:
		if C.nox_xxx_wndGetCaptureMain_46AE00() != nil || C.dword_5d4594_1047540 != 0 {
			return 1
		}
		v6 := *(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251))
		if v6 == 0 && C.dword_5d4594_1046868 == 0 {
			C.dword_5d4594_1047540 = C.uint32_t(*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*C.dword_5d4594_1046932)))
			C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(C.dword_5d4594_1047540), 1)
			C.nox_xxx_wndSetCaptureMain_46ADC0(w1)
			nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
			return 1
		}
		if v6 == 2 && C.dword_5d4594_1046868 == 1 {
			C.dword_5d4594_1047540 = C.uint32_t(*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*C.dword_5d4594_1046932)) + 74)
			C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(C.dword_5d4594_1047540), 1)
			C.nox_xxx_wndSetCaptureMain_46ADC0(w1)
			nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
			return 1
		}
		if C.dword_5d4594_1046868 != 0 {
			return 1
		}
		C.dword_5d4594_1047540 = C.uint32_t(*memmap.PtrUint32(0x5D4594, uintptr(1046960+4*C.dword_5d4594_1046932)))
		if !bool(C.nox_xxx_spellHasFlags_424A50(C.int(C.dword_5d4594_1047540), 0x15000)) {
			C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(C.dword_5d4594_1047540), 1)
			C.nox_xxx_wndSetCaptureMain_46ADC0(w1)
			nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
			return 1
		}
		C.dword_5d4594_1047540 = 0
		return 1
	case 6, 7:
		if C.dword_5d4594_1047540 == 0 {
			return 1
		}
		if !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(a1)), C.int(uint16(a3)), C.int(v4))) {
			if C.nox_xxx_guiSpell_460650() != 0 {
				C.nox_xxx_guiSpellTargetClickSet_45D9D0(C.int(C.dword_5d4594_1047540))
			} else if C.sub_4611A0() != 0 {
				C.sub_4611B0()
			} else {
				C.nox_xxx_bookSpellDrop_45DCA0(C.int(C.dword_5d4594_1047540), 0, C.int(uint16(a3)), C.int(v4), nil)
			}
			C.dword_5d4594_1047540 = 0
			C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
			C.nox_xxx_bookSpellDnDclear_477660()
			return 1
		}
		if *(*uint8)(unsafe.Pointer(uintptr(C.dword_5d4594_1047516) + 2251)) != 0 {
			if C.nox_xxx_guiSpell_460650() != 0 {
				C.nox_xxx_guiSpellSetCursor_45DF60(0, 0)
				C.dword_5d4594_1047540 = 0
				C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
				C.nox_xxx_bookSpellDnDclear_477660()
				return 1
			}
			if !bool(C.nox_xxx_spellHasFlags_424A50(C.int(C.dword_5d4594_1047540), 0x600)) {
				C.nox_xxx_guiSpellSetCursor_45DF60(C.int(C.dword_5d4594_1047540), 0)
				C.nox_xxx_bookSpellDnDclear_477660()
				return 1
			}
			if C.nox_xxx_guiSpellSetCursor_45DF60(C.int(C.dword_5d4594_1047540), 1) != 0 {
				C.dword_5d4594_1047540 = 0
				C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
				C.nox_xxx_bookSpellDnDclear_477660()
				return 1
			}
		} else {
			if C.sub_4611A0() != 0 {
				C.sub_45DFC0(0)
				C.dword_5d4594_1047540 = 0
				C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
				C.nox_xxx_bookSpellDnDclear_477660()
				return 1
			}
			if C.sub_45DFC0(C.int(C.dword_5d4594_1047540)) != 0 {
				C.dword_5d4594_1047540 = 0
				C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
				C.nox_xxx_bookSpellDnDclear_477660()
				return 1
			}
		}
		C.nox_xxx_bookSpellDnDclear_477660()
		return 1
	case 8:
		return 1
	default:
		return 0
	}
}
