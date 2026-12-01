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
#include "client__gui__guibook.h"
#include "client__gui__guispell.h"
#include "client__gui__window.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "input_common.h"

extern uint32_t dword_8531A0_2576;
extern int nox_win_height;
extern uint32_t nox_color_white_2523948;
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1049496;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1049504;
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1049512;
extern uint32_t dword_5d4594_1049520;
extern uint32_t dword_5d4594_1049532;
extern uint32_t dword_5d4594_1049536;
extern uint32_t dword_5d4594_1049692;
extern uint32_t dword_5d4594_1049696;
extern void* nox_xxx_aClosewoodengat_587000_133480;

static inline void g325_set_qb_proc(int win) {
	nox_xxx_wndSetWindowProc_46B300(win, nox_xxx_quickbar_45F8D0);
}
static inline void g325_set_all_funcs(nox_window* w, int a6, int a7) {
	nox_window_set_all_funcs(w, (int(*)(nox_window*, int, int, int))(uintptr_t)a6, (int(*)(nox_window*, nox_window_data*))(uintptr_t)a7, 0);
}
static inline int g325_fread(void* p, size_t n) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread((unsigned char*)p, n);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_quickBarWnd_45EF50
func nox_xxx_quickBarWnd_45EF50(a1 C.int, a2 C.int, a3 C.uint) C.int {
	v3 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 368)))
	p8 := uintptr(*memmap.PtrUint32(0x852978, 8))
	if p8 != 0 && (*(*uint8)(unsafe.Pointer(p8+120))&2) == 2 {
		return 1
	}
	v4 := int32(0)
	for v4 < 5 {
		if int32(*(*uint32)(unsafe.Pointer(v3 + uintptr(53+v4)*4))) == int32(a1) {
			break
		}
		v4++
	}
	if v4 == 5 {
		return 0
	}
	v7 := int32(uint16(a3))
	v8 := uintptr(8 * v4)
	v15 := int32(uint32(a3) >> 16)
	v3_51 := uintptr(*(*uint32)(unsafe.Pointer(v3 + 51*4)))
	slotPtr := v3_51 + v8
	w1 := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1))))
	cleanup := func() C.int {
		if *memmap.PtrUint32(0x5D4594, 1047928) == 0 && C.dword_5d4594_1047932 == 0 {
			C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
			C.dword_5d4594_1049532 = 0
		}
		C.nox_xxx_bookSpellDnDclear_477660()
		return 1
	}
	switch a2 {
	case 5:
		sp := *(*uint32)(unsafe.Pointer(slotPtr))
		if sp == 0 || *memmap.PtrUint32(0x5D4594, 1047928) != 0 || C.dword_5d4594_1047932 != 0 || C.nox_xxx_get_57AF20() != 0 ||
			(*(*uint8)(unsafe.Pointer(uintptr(C.dword_8531A0_2576)+2251)) != 0 && !bool(C.nox_xxx_spellIsEnabled_424B70(C.int(sp)))) {
			return 1
		}
		C.nox_xxx_wndSetCaptureMain_46ADC0(w1)
		C.nox_xxx_bookSaveSpellForDragDrop_477640(C.int(sp), 2)
		C.dword_5d4594_1049692 = C.uint32_t(v3)
		C.dword_5d4594_1049696 = C.uint32_t(v3_51)
		nox_xxx_clientPlaySoundSpecial_452D80(793, 100)
		return 1
	case 6, 7:
		if C.nox_xxx_wndGetCaptureMain_46AE00() == nil {
			return 1
		}
		if C.nox_xxx_get_57AF20() != 0 {
			return cleanup()
		}
		v10 := C.nox_xxx_spellBoxPointToWnd_45DE60(C.int(v3), C.int(v7), C.int(v15))
		if C.dword_5d4594_1047932 != 0 {
			if v10 < 0 {
				C.sub_4611B0()
			}
			C.dword_5d4594_1047932 = 0
			return cleanup()
		}
		if *memmap.PtrUint32(0x5D4594, 1047928) != 0 {
			if v10 < 0 {
				C.nox_xxx_guiSpellTargetClickSet_45D9D0(C.int(*memmap.PtrInt32(0x5D4594, 1047556)))
			}
			*memmap.PtrUint32(0x5D4594, 1047928) = 0
			if C.dword_5d4594_1047932 == 0 {
				C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
				C.dword_5d4594_1049532 = 0
			}
			C.nox_xxx_bookSpellDnDclear_477660()
			return 1
		}
		trapBox := uintptr(memmap.PtrOff(0x5D4594, 1047940))
		if v10 < 0 {
			v12 := uint32(nox_xxx_bookSpellDrop_45DCA0(
				C.int(*(*uint32)(unsafe.Pointer(slotPtr))),
				C.char(*(*uint8)(unsafe.Pointer(slotPtr + 4))),
				C.int(v7), C.int(v15), (*C.int)(unsafe.Pointer(v3)),
			))
			if v12>>16 == 137 {
				var pt C.int2
				pt.field_0 = C.int(v7)
				pt.field_4 = C.int(v15)
				v13 := C.nox_xxx_pointInRect_4281F0(&pt, (*C.int4)(memmap.PtrOff(0x587000, 133656)))
				if v13 != 0 || (C.dword_5d4594_1049696 != 0 && uintptr(C.dword_5d4594_1049696) != v3_51) {
					return cleanup()
				}
				*(*uint32)(unsafe.Pointer(slotPtr)) = 0
				*(*uint8)(unsafe.Pointer(slotPtr + 4)) = 0
				if v3 == trapBox {
					return cleanup()
				}
			} else {
				*(*uint32)(unsafe.Pointer(slotPtr)) = v12 >> 16
				*(*uint8)(unsafe.Pointer(slotPtr + 4)) = uint8(v12)
				if v3 == trapBox {
					return cleanup()
				}
			}
		} else {
			if C.dword_5d4594_1049692 != 0 &&
				uintptr(C.dword_5d4594_1049692) == v3 &&
				uintptr(C.dword_5d4594_1049692) == uintptr(C.nox_xxx_aClosewoodengat_587000_133480) &&
				C.dword_5d4594_1049696 != 0 &&
				uintptr(C.dword_5d4594_1049696) != v3_51 {
				C.sub_45F390(C.int(C.dword_5d4594_1049696), C.int(v3_51), C.int(v4), v10)
				nox_xxx_clientPlaySoundSpecial_452D80(794, 100)
				C.nox_xxx_updateSpellIcons_45DDF0(C.int(v3))
				return cleanup()
			}
			if int32(v10) == v4 {
				C.dword_5d4594_1049532 = C.uint32_t(a1)
				if C.dword_8531A0_2576 == 0 || v3 == trapBox {
					C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
					C.dword_5d4594_1049532 = 0
					C.nox_xxx_bookSpellDnDclear_477660()
					return 1
				}
				sp := C.int(*(*uint32)(unsafe.Pointer(slotPtr)))
				if *(*uint8)(unsafe.Pointer(uintptr(C.dword_8531A0_2576) + 2251)) != 0 {
					if bool(C.nox_xxx_spellIsEnabled_424B70(sp)) {
						nox_xxx_guiSpellSetCursor_45DF60(sp, C.char(*(*uint8)(unsafe.Pointer(slotPtr + 4))))
						C.nox_xxx_clientStoreLastButton_45DAD0(C.int(v4))
					}
				} else {
					sub_45DFC0(sp)
					C.nox_xxx_clientStoreLastButton_45DAD0(C.int(v4))
				}
				return cleanup()
			}
			C.nox_xxx_clientSwapQuickbarKeys_45F300(C.int(v3), C.int(v4), v10)
			nox_xxx_clientPlaySoundSpecial_452D80(794, 100)
			if v3 == trapBox {
				return cleanup()
			}
		}
		C.nox_xxx_updateSpellIcons_45DDF0(C.int(v3))
		return cleanup()
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

//export nox_xxx_quickbarButtonBookWnd_45F450
func nox_xxx_quickbarButtonBookWnd_45F450(a1 C.int, a2 C.uint) C.int {
	if a2 >= 5 {
		if a2 <= 6 {
			return 1
		}
		if a2 == 7 {
			nox_client_toggleSpellbook_45AC70()
			return 1
		}
	}
	return 0
}

//export sub_45F520
func sub_45F520(a1 C.int, a2 C.uint) C.int {
	raw := *(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 368))
	v2 := uintptr((raw >> 16) << 8)
	v3 := int32(uint16(raw))
	v4 := uintptr(*memmap.PtrUint32(0x5D4594, 1048400+v2))
	v5 := v4 + uintptr(8*v3)
	v6 := C.int(*(*uint32)(unsafe.Pointer(v5)))
	if v6 == 0 {
		return 0
	}
	if a2 != 5 {
		if a2 > 5 && a2 <= 7 {
			return 1
		}
		return 0
	}
	if bool(C.nox_xxx_spellHasFlags_424A50(v6, 0x200400)) {
		nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
	} else {
		*(*uint8)(unsafe.Pointer(v5 + 4)) ^= 1
		C.nox_xxx_updateSpellIconDir_45DE10(C.int(v3), C.int(uintptr(memmap.PtrOff(0x5D4594, 1048196+v2))))
		nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	}
	return 1
}

//export sub_45F5D0
func sub_45F5D0(a1 *C.uint32_t) C.int {
	v1 := C.int(*(*uint32)(unsafe.Add(unsafe.Pointer(a1), 92*4)))
	var vx, vy C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &vx, &vy)
	v2 := C.sub_42E8E0(v1+28, 1)
	if v2 != nil {
		C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
		C.nox_xxx_drawString_43F6E0(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1049684))), v2, C.int(vx), C.int(vy))
	}
	return 1
}

//export nox_xxx_quickbarTrapUpDownProc_45F630
func nox_xxx_quickbarTrapUpDownProc_45F630(a1 C.int, a2 C.uint) C.int {
	v2 := *(*int32)(unsafe.Pointer(uintptr(uint32(a1)) + 368))
	p8 := uintptr(*memmap.PtrUint32(0x852978, 8))
	if (p8 == 0 || (*(*uint8)(unsafe.Pointer(p8+120))&2) != 2) && C.sub_4AE3D0() == 0 {
		if a2 == 5 {
			switch v2 {
			case 0:
				*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1049508) + 60)) = 0
				nox_client_spellSetPrev_460540()
			case 1:
				*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1049508) + 60)) = 0
				nox_client_spellSetNext_4604F0()
			case 2:
				*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1049508) + 60)) = 0
				sub_460920()
			case 3:
				nox_client_trapSetPrev_4603F0()
			case 4:
				nox_client_trapSetNext_4603A0()
			}
			*memmap.PtrUint32(0x5D4594, 1049700) = 2
			*memmap.PtrUint32(0x5D4594, 1049704) = uint32(v2)
		} else if a2 <= 5 || a2 > 7 {
			return 0
		}
	}
	return 1
}

//export nox_xxx_quickbarTrapButtonProc_45F7A0
func nox_xxx_quickbarTrapButtonProc_45F7A0(a1 *C.uint32_t, a2 C.uint, a3 C.uint) C.int {
	w504 := C.int(C.dword_5d4594_1049504)
	if a2 < 5 {
		C.sub_46AE10(w504, 0)
		return 0
	}
	if a2 <= 6 {
		return 1
	}
	if a2 != 7 {
		C.sub_46AE10(w504, 0)
		return 0
	}
	w1 := (*C.nox_window)(unsafe.Pointer(a1))
	if *memmap.PtrUint32(0x5D4594, 1047928) != 0 {
		if !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(a1)), C.int(uint16(a3)), C.int(uint32(a3)>>16))) {
			C.nox_client_buildTrap_45E040()
		}
		C.nox_xxx_wndClearCaptureMain_46ADE0(w1)
		C.dword_5d4594_1049532 = 0
		*memmap.PtrUint32(0x5D4594, 1047928) = 0
		return 1
	}
	C.sub_46AE10(w504, 1)
	if C.dword_8531A0_2576 == 0 {
		return 1
	}
	if *(*uint8)(unsafe.Pointer(uintptr(C.dword_8531A0_2576) + 2251)) == 1 && C.sub_45F890() != 0 {
		C.nox_xxx_wndSetCaptureMain_46ADC0(w1)
		C.dword_5d4594_1049532 = C.uint32_t(uintptr(unsafe.Pointer(a1)))
		*memmap.PtrUint32(0x5D4594, 1047928) = 1
		return 1
	}
	C.nox_client_buildTrap_45E040()
	return 1
}

//export sub_45F8F0
func sub_45F8F0() C.int {
	sub_45F900()
	return 1
}

//export sub_45F900
func sub_45F900() {
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	if pack == nil {
		return
	}
	seq := uint32(C.nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	if C.dword_5d4594_1049496 != 0 {
		if *memmap.PtrUint32(0x5D4594, 1049492) == seq {
			return
		}
		C.dword_5d4594_1049496 = 0
	} else {
		if *memmap.PtrUint32(0x5D4594, 1049492) != seq {
			return
		}
		C.dword_5d4594_1049496 = 1
	}
	for i := C.int(0); i < 5; i++ {
		arr := uintptr(*(*uint32)(unsafe.Add(pack, 204)))
		slot := arr + uintptr(8*int32(i))
		sp := C.int(*(*uint32)(unsafe.Pointer(slot)))
		if sp != 0 && !bool(C.nox_xxx_spellHasFlags_424A50(sp, 0x200400)) {
			*(*uint8)(unsafe.Pointer(slot + 4)) ^= 1
			C.nox_xxx_updateSpellIconDir_45DE10(i, C.int(uintptr(pack)))
		}
	}
	C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack)))
	nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
}

//export nox_xxx_quickbarTrapProc_45FB90
func nox_xxx_quickbarTrapProc_45FB90(a1 C.int, a2 C.uint, a3, a4 C.int) C.int {
	if a2 >= 5 {
		if a2 <= 6 {
			return 1
		}
		if a2 == 7 {
			if C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1))))) == 0 {
				C.sub_461060()
			}
			return 1
		}
	}
	return 0
}

//export nox_xxx_quickbarDrawFn_460000
func nox_xxx_quickbarDrawFn_460000() C.int {
	p504 := uintptr(C.dword_5d4594_1049504)
	w504 := (*C.nox_window)(unsafe.Pointer(p504))
	v0 := *(*int32)(unsafe.Pointer(p504 + 20))
	v1 := v0 - int32(C.dword_5d4594_1049536)
	if v1 > 0 {
		C.nox_window_setPos_46A9B0(w504, C.int(*(*int32)(unsafe.Pointer(p504 + 16))), C.int(v0-1))
	} else if v1 < 0 {
		C.nox_window_setPos_46A9B0(w504, C.int(*(*int32)(unsafe.Pointer(p504 + 16))), C.int(v0+1))
	} else if uint32(C.dword_5d4594_1049536) > uint32(C.nox_win_height) {
		C.sub_460070()
		C.dword_5d4594_1049536 = C.uint32_t(C.nox_win_height - 74)
	}
	return 1
}

//export nox_xxx_quickBarInitWindow_4601F0
func nox_xxx_quickBarInitWindow_4601F0(a1, a2, a3, a4, a5, a6, a7 C.int) C.int {
	p1 := uintptr(uint32(a1))
	base := C.nox_window_new(nil, 1224, a2-10, a3-15, 199, 59, nil)
	*(*uint32)(unsafe.Pointer(p1 + 208)) = uint32(uintptr(unsafe.Pointer(base)))
	s, freeS := alloc.CString("QuickBarBase")
	v8 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s)))
	freeS()
	C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(base))), C.int(uintptr(unsafe.Pointer(v8))))
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(base))), -61, -18)
	C.g325_set_qb_proc(C.int(uintptr(unsafe.Pointer(base))))
	v9 := a5 + 10
	for i := int32(0); i < int32(a4); i++ {
		w := C.nox_window_new(base, 1032, v9, 15, 34, 34, nil)
		*(*uint32)(unsafe.Pointer(p1 + 212 + uintptr(4*i))) = uint32(uintptr(unsafe.Pointer(w)))
		C.g325_set_all_funcs(w, a6, a7)
		*(*uint32)(unsafe.Add(unsafe.Pointer(w), 368)) = uint32(a1)
		v9 += C.int(*memmap.PtrUint32(0x587000, uintptr(133488+4*i)))
	}
	res := int32(*(*uint8)(unsafe.Pointer(p1 + 200)))
	*(*uint32)(unsafe.Pointer(p1 + 204)) = uint32(p1) + uint32(40*res)
	return C.int(res)
}

//export sub_4602F0
func sub_4602F0() unsafe.Pointer {
	nox_xxx_quickBarClose_4606B0()
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	for row := 0; row < 5; row++ {
		memOff := uintptr(1048196 + 256*row)
		for slot := 0; slot < 5; slot++ {
			pSlot := unsafe.Add(pack, 40*row+8*slot)
			*(*uint32)(pSlot) = 0
			*(*uint8)(unsafe.Add(pSlot, 4)) = 0
			*memmap.PtrUint32(0x5D4594, memOff+uintptr(8*slot)) = 0
			*memmap.PtrUint8(0x5D4594, memOff+uintptr(8*slot)+4) = 0
		}
	}
	for row := 0; row < 3; row++ {
		baseOff := uintptr(1047940 + 40*row)
		for slot := 0; slot < 3; slot++ {
			*memmap.PtrUint32(0x5D4594, baseOff+uintptr(8*slot)) = 0
			*memmap.PtrUint8(0x5D4594, baseOff+uintptr(8*slot)+4) = 0
		}
	}
	if *(*uint32)(unsafe.Add(pack, 232)) != 0 {
		return unsafe.Pointer(uintptr(uint32(C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack))))))
	}
	return pack
}

//export sub_460380
func sub_460380() unsafe.Pointer {
	for off := uintptr(1047764 + 24 + 16); off < 1047924; off += 24 {
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	return sub_4602F0()
}

//export nox_client_trapSetNext_4603A0
func nox_client_trapSetNext_4603A0() {
	p := memmap.PtrUint8(0x5D4594, 1048140)
	if *p == 2 {
		*p = 0
	} else {
		*p++
	}
	*memmap.PtrUint32(0x5D4594, 1048144) = uint32(uintptr(memmap.PtrOff(0x5D4594, uintptr(1047940+40*int(*p)))))
	nox_xxx_clientPlaySoundSpecial_452D80(798, 100)
}

//export nox_client_trapSetPrev_4603F0
func nox_client_trapSetPrev_4603F0() {
	p := memmap.PtrUint8(0x5D4594, 1048140)
	if *p != 0 {
		*p--
	} else {
		*p = 2
	}
	*memmap.PtrUint32(0x5D4594, 1048144) = uint32(uintptr(memmap.PtrOff(0x5D4594, uintptr(1047940+40*int(*p)))))
	nox_xxx_clientPlaySoundSpecial_452D80(798, 100)
}

//export nox_client_spellSetNext_4604F0
func nox_client_spellSetNext_4604F0() C.int {
	if *memmap.PtrUint32(0x5D4594, 1049476) != 0 {
		return C.int(*memmap.PtrUint32(0x5D4594, 1049476))
	}
	if C.dword_5d4594_1049496 != 0 {
		return C.int(C.dword_5d4594_1049496)
	}
	res := C.nox_xxx_get_57AF20()
	if res != 0 {
		return res
	}
	C.nox_xxx_clientStoreLastButton_45DAD0(-1)
	v1 := int32(*(*uint8)(unsafe.Add(C.nox_xxx_aClosewoodengat_587000_133480, 200))) + 1
	if v1 > 4 {
		v1 = 0
	}
	return nox_xxx_clientUpdateButtonRow_45E110(C.int(v1))
}

//export nox_client_spellSetPrev_460540
func nox_client_spellSetPrev_460540() C.int {
	if *memmap.PtrUint32(0x5D4594, 1049476) != 0 {
		return C.int(*memmap.PtrUint32(0x5D4594, 1049476))
	}
	if C.dword_5d4594_1049496 != 0 {
		return C.int(C.dword_5d4594_1049496)
	}
	res := C.nox_xxx_get_57AF20()
	if res != 0 {
		return res
	}
	C.nox_xxx_clientStoreLastButton_45DAD0(-1)
	v1 := int32(*(*uint8)(unsafe.Add(C.nox_xxx_aClosewoodengat_587000_133480, 200))) - 1
	if v1 < 0 {
		v1 = 4
	}
	return nox_xxx_clientUpdateButtonRow_45E110(C.int(v1))
}

//export nox_client_spellSetSelect_460590
func nox_client_spellSetSelect_460590() {
	if *memmap.PtrUint32(0x5D4594, 1049476) != 0 || C.dword_5d4594_1049496 != 0 {
		return
	}
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	var row uint8
	if bool(C.nox_xxx_checkKeybTimeout_4160F0(7, C.uint(uint32(C.gameFPS())>>1))) {
		*memmap.PtrUint32(0x5D4594, 1049712) = 0
		row = 0
	} else {
		v := *memmap.PtrInt32(0x5D4594, 1049712) + 1
		*memmap.PtrInt32(0x5D4594, 1049712) = v
		if v >= 5 {
			*(*uint8)(unsafe.Add(pack, 200)) = 4
			return
		}
		row = uint8(v)
	}
	*(*uint8)(unsafe.Add(pack, 200)) = row
	*(*uint32)(unsafe.Add(pack, 204)) = uint32(uintptr(pack)) + 40*uint32(row)
	C.nox_xxx_setKeybTimeout_4160D0(7)
	nox_xxx_clientPlaySoundSpecial_452D80(798, 100)
	C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack)))
}

//export nox_xxx_quickBarClose_4606B0
func nox_xxx_quickBarClose_4606B0() C.int {
	if *memmap.PtrUint32(0x5D4594, 1049476) != 1 {
		return 0
	}
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	for row := 0; row < 4; row++ {
		baseOff := uintptr(1048196 + 256*row)
		for slot := 0; slot < 5; slot++ {
			dst := unsafe.Add(pack, 40*row+8*slot)
			*(*uint32)(dst) = *memmap.PtrUint32(0x5D4594, baseOff+uintptr(8*slot))
			*(*uint8)(unsafe.Add(dst, 4)) = *memmap.PtrUint8(0x5D4594, baseOff+uintptr(8*slot)+4)
			w := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, baseOff+232+uintptr(4*slot)))))
			C.nox_window_set_hidden(w, 1)
		}
		wBase := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, baseOff+208))))
		C.nox_window_set_hidden(wBase, 1)
	}
	row := *memmap.PtrUint8(0x5D4594, 1047908)
	*(*uint8)(unsafe.Add(pack, 200)) = row
	*(*uint32)(unsafe.Add(pack, 204)) = uint32(uintptr(pack)) + 40*uint32(row)
	C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack)))
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1049512))), 0)
	nox_xxx_clientPlaySoundSpecial_452D80(800, 100)
	*memmap.PtrUint32(0x5D4594, 1049476) = 0
	return 1
}

//export sub_460920
func sub_460920() {
	if *memmap.PtrUint32(0x5D4594, 1049476) != 0 {
		nox_xxx_quickBarClose_4606B0()
		return
	}
	if C.dword_5d4594_1049496 != 0 || C.nox_xxx_get_57AF20() != 0 {
		return
	}
	if C.dword_5d4594_1049484 == 1 {
		C.sub_461010()
	}
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	for row := 0; row < 4; row++ {
		baseOff := uintptr(1048196 + 256*row)
		for slot := 0; slot < 5; slot++ {
			src := unsafe.Add(pack, 40*row+8*slot)
			*memmap.PtrUint32(0x5D4594, baseOff+uintptr(8*slot)) = *(*uint32)(src)
			*memmap.PtrUint8(0x5D4594, baseOff+uintptr(8*slot)+4) = *(*uint8)(unsafe.Add(src, 4))
			w := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, baseOff+232+uintptr(4*slot)))))
			C.nox_window_set_hidden(w, 0)
		}
		wBase := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, baseOff+208))))
		C.nox_window_set_hidden(wBase, 0)
		C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(memmap.PtrOff(0x5D4594, baseOff))))
	}
	*memmap.PtrUint32(0x5D4594, 1047912) = uint32(*(*uint8)(unsafe.Add(pack, 200)))
	*(*uint8)(unsafe.Add(pack, 200)) = 4
	*(*uint32)(unsafe.Add(pack, 204)) = uint32(uintptr(pack)) + 40*4
	C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack)))
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1049512))), 1)
	nox_xxx_clientPlaySoundSpecial_452D80(799, 100)
	*memmap.PtrUint32(0x5D4594, 1049476) = 1
}

//export sub_460940
func sub_460940(this unsafe.Pointer) C.int {
	if C.nox_crypt_IsReadOnly() == 0 && C.sub_461450() == 1 {
		C.sub_461400()
		C.sub_461440(0)
	}
	var v2 uint8
	if C.dword_8531A0_2576 != 0 {
		v2 = *(*uint8)(unsafe.Pointer(uintptr(C.dword_8531A0_2576) + 2251))
	} else {
		v2 = *(*uint8)(unsafe.Add(unsafe.Pointer(C.nox_xxx_getHostInfoPtr_431770()), 66))
	}
	C.g325_fread(unsafe.Pointer(&v2), 1)
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	if v2 == 0 {
		res := C.sub_460A10(C.int(uintptr(pack)), 5, 5, 0)
		if res == 0 {
			return 0
		}
		return 1
	}
	res := C.sub_460A10(C.int(uintptr(pack)), 5, 5, C.char(v2))
	if res != 0 {
		res = C.sub_460A10(C.int(uintptr(memmap.PtrOff(0x5D4594, 1047940))), 3, 3, C.char(v2))
		if res != 0 {
			if *(*uint32)(unsafe.Add(pack, 232)) != 0 {
				C.nox_xxx_updateSpellIcons_45DDF0(C.int(uintptr(pack)))
			}
			return 1
		}
	}
	return res
}

//export sub_460B90
func sub_460B90(a1 C.int) C.int {
	pack := C.nox_xxx_aClosewoodengat_587000_133480
	setH := func(p uint32, h C.int) C.int {
		return C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(p))), h)
	}
	if a1 != 0 {
		setH(uint32(C.dword_5d4594_1049500), 0)
		setH(uint32(C.dword_5d4594_1049504), 0)
		setH(uint32(C.dword_5d4594_1049520), 0)
		setH(uint32(C.dword_5d4594_1049508), 0)
		setH(uint32(C.dword_5d4594_1049512), 0)
		for i := uintptr(232); i < 252; i += 4 {
			setH(*(*uint32)(unsafe.Add(pack, i-20)), 0)
			setH(*(*uint32)(unsafe.Add(pack, i)), 0)
			if C.dword_5d4594_1049484 != 0 {
				setH(*memmap.PtrUint32(0x5D4594, 1047920+i), 0)
				setH(*memmap.PtrUint32(0x5D4594, 1047940+i), 0)
				setH(uint32(C.dword_5d4594_1049512), 1)
			}
		}
		if C.dword_5d4594_1049484 != 0 {
			setH(*memmap.PtrUint32(0x5D4594, 1048148), 0)
		}
		return setH(*(*uint32)(unsafe.Add(pack, 208)), 0)
	}
	if *memmap.PtrUint32(0x5D4594, 1049476) != 0 {
		sub_460920()
	}
	setH(uint32(C.dword_5d4594_1049500), 1)
	setH(uint32(C.dword_5d4594_1049504), 1)
	setH(uint32(C.dword_5d4594_1049520), 1)
	setH(uint32(C.dword_5d4594_1049508), 1)
	setH(uint32(C.dword_5d4594_1049512), 1)
	for j := uintptr(232); j < 252; j += 4 {
		setH(*(*uint32)(unsafe.Add(pack, j-20)), 1)
		setH(*(*uint32)(unsafe.Add(pack, j)), 1)
	}
	setH(*(*uint32)(unsafe.Add(pack, 208)), 1)
	return setH(*memmap.PtrUint32(0x5D4594, 1048148), 1)
}
