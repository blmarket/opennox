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
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__fx.h"
#include "client__draw__glowdraw.h"
#include "client__gui__guiquit.h"
#include "client__gui__guisave.h"
#include "client__gui__guivote.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"
#include "client__gui__tooltip.h"
#include "client__gui__window.h"
#include "client__system__parsecmd.h"
#include "common__magic__speltree.h"
#include "common__system__team.h"

extern unsigned int nox_player_netCode_85319C;
extern nox_window* nox_wnd_quitMenu_825760;
extern uint32_t dword_5d4594_1045692;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1313564;
extern uint32_t dword_5d4594_1313692;
extern uint32_t dword_5d4594_1313532;
extern uint32_t dword_5d4594_1313536;
extern uint32_t dword_5d4594_1313540;
extern uint32_t nox_color_white_2523948;

static int nox_go_window_call_94_282(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static nox_window* nox_go_new_wnd_282(const char* name, void* fn) {
	return nox_new_window_from_file((char*)name, fn);
}
static void nox_go_wnd_set_draw_282(int w, void* f) {
	nox_xxx_wndSetDrawFn_46B340(w, f);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func rd282U8(p, off uintptr) uint8       { return *(*uint8)(unsafe.Pointer(p + off)) }
func rd282I8(p, off uintptr) int8        { return *(*int8)(unsafe.Pointer(p + off)) }
func rd282U16(p, off uintptr) uint16     { return *(*uint16)(unsafe.Pointer(p + off)) }
func rd282I16(p, off uintptr) int16      { return *(*int16)(unsafe.Pointer(p + off)) }
func wr282U16(p, off uintptr, v uint16)  { *(*uint16)(unsafe.Pointer(p + off)) = v }
func rd282U32(p, off uintptr) uint32     { return *(*uint32)(unsafe.Pointer(p + off)) }
func wr282U32(p, off uintptr, v uint32)  { *(*uint32)(unsafe.Pointer(p + off)) = v }

func loadStr282(key, file string, line int) *C.wchar2_t {
	k, freeK := alloc.CString(key)
	f, freeF := alloc.CString(file)
	s := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, (*C.char)(unsafe.Pointer(f)), line)
	freeK()
	freeF()
	return s
}

// ============================================================================
// 1. client__gui__guiquit.c
// ============================================================================

//export nox_xxx_menuGameOnButton_445840
func nox_xxx_menuGameOnButton_445840(a1 *C.uint32_t, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 != 16391 {
		return 0
	}
	v3 := int32(C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	a3p := uintptr(unsafe.Pointer(a3))
	clearFlag := func() {
		wr282U32(a3p, 9*4, rd282U32(a3p, 9*4)&^2)
	}
	switch v3 {
	case 9001:
		sub_445C40()
		C.sub_413A00(1)
		if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) || C.nox_xxx_playerAnimCheck_4372B0() != 0 {
			C.sub_445B40()
		} else {
			v23 := loadStr282("GUIQuit.c:ReallyLoadMessage", `C:\NoxPost\src\client\Gui\guiquit.c`, 199)
			v15 := loadStr282("SelChar.c:LoadLabel", `C:\NoxPost\src\client\Gui\guiquit.c`, 198)
			C.nox_xxx_dialogMsgBoxCreate_449A10(nil, v15, v23, 56, C.sub_445B40, C.sub_445BA0)
		}
		clearFlag()
		return 0
	case 9002:
		v18 := rd282U32(uintptr(*memmap.PtrUint32(0x852978, 8)), 120)
		if (v18 & 0x8000) == 0 {
			sub_445C40()
			if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
				k, freeK := alloc.CString("AUTOSAVE")
				C.nox_setSaveFileName_4DB130((*C.char)(unsafe.Pointer(k)))
				freeK()
				C.sub_4DB170(1, nil, 0)
			}
			clearFlag()
			return 0
		}
		v19 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(a1)), C.int(v3))
		C.nox_xxx_wnd_46ABB0(v19, 0)
		clearFlag()
		return 0
	case 9003:
		sub_445C40()
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			C.nox_savegame_sub_46D580()
		} else {
			C.nox_xxx_netSavePlayer_41CE00()
		}
		if C.sub_43C6E0() == 0 {
			C.sub_43CF70()
		}
		clearFlag()
		return 0
	case 9004:
		C.nox_xxx_wndClearCaptureMain_46ADE0(C.nox_wnd_quitMenu_825760)
		v22 := loadStr282("GUIQuit.c:ReallyQuitMessage", `C:\NoxPost\src\client\Gui\guiquit.c`, 185)
		v13 := loadStr282("GUIQuit.c:ReallyQuitTitle", `C:\NoxPost\src\client\Gui\guiquit.c`, 184)
		C.nox_xxx_dialogMsgBoxCreate_449A10(C.nox_wnd_quitMenu_825760, v13, v22, 56, C.nox_xxx_quitDialogYes_445B20, C.nox_xxx_quitDialogNo_445B30)
		clearFlag()
		return 0
	case 9005:
		sub_445C40()
		C.sub_4ADA40()
		clearFlag()
		return 0
	case 9006:
		sub_445C40()
		clearFlag()
		return 0
	case 9007:
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			v8 := C.nox_common_playerInfoGetByID_417040(C.int(C.nox_player_netCode_85319C))
			C.nox_xxx_serverHandleClientConsole_443E90(v8, 0, nil)
		} else {
			C.nox_xxx_netServerCmd_440950_empty()
		}
		sub_445C40()
		clearFlag()
		return 0
	case 9008:
		sub_445C40()
		C.nox_xxx_guiServerOptsLoad_457500()
		clearFlag()
		return 0
	case 9009:
		sub_445C40()
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			sub_48CB10(4)
		} else {
			sub_48CB10(0)
		}
		clearFlag()
		return 0
	default:
		clearFlag()
		return 0
	}
}

//export sub_445C40
func sub_445C40() {
	qm := C.nox_wnd_quitMenu_825760
	qmp := uintptr(unsafe.Pointer(qm))
	if (C.nox_xxx_wndGetFlags_46ADA0(C.int(qmp)) & 0x10) != 0 {
		host := *memmap.PtrUint32(0x852978, 8)
		if host != 0 && bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			st := rd282U32(uintptr(host), 276)
			if st == 2 || st == 1 || st == 51 {
				return
			}
		}
		if C.sub_45D9B0() == 1 {
			return
		}
		if C.nox_xxx_checkGameFlagPause_413A50() == 1 {
			return
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		C.nox_xxx_wndShowModalMB_46A8C0(qm)
		qm.flags |= 8
		C.nox_xxx_wndSetCaptureMain_46ADC0(qm)
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			v20 := loadStr282("SoloSaveLabel", `C:\NoxPost\src\client\Gui\guiquit.c`, 396)
			v1 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9003)
			C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v1))), C.int(uintptr(unsafe.Pointer(v20))))
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9001), 0)
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9002), 0)
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9007), 1)
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9008), 1)
			v6 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9009)
			C.nox_window_set_hidden(v6, 1)
			v7 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9004)
			v6p := uintptr(unsafe.Pointer(v6))
			C.nox_window_setPos_46A9B0(v7, C.int(rd282U32(v6p, 16)), C.int(rd282U32(v6p, 20)))
			C.sub_413A00(1)
			C.sub_46AB20((*C.uint)(unsafe.Pointer(qm)), 220, 285)
		} else {
			v21 := loadStr282("MultiplayerSaveLabel", `C:\NoxPost\src\client\Gui\guiquit.c`, 427)
			v8 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9003)
			C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v8))), C.int(uintptr(unsafe.Pointer(v21))))
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9001), 1)
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9002), 1)
			v11 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9007)
			C.nox_window_set_hidden(v11, 0)
			C.nox_xxx_wnd_46ABB0(v11, 1)
			C.nox_window_set_hidden(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9008), 0)
			v13 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9009)
			if v13 != nil {
				C.nox_window_set_hidden(v13, 0)
				C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v13))), C.int(uintptr(memmap.PtrOff(0x5D4594, 825772))))
				if bool(C.nox_common_gameFlags_check_40A5C0(49152)) || C.nox_xxx_getTeamCounter_417DD0() == 0 {
					C.nox_xxx_wnd_46ABB0(v13, 0)
				} else {
					C.nox_xxx_wnd_46ABB0(v13, 1)
				}
				v14 := C.nox_xxx_wndGetChildByID_46B0C0(qm, 9004)
				v13p := uintptr(unsafe.Pointer(v13))
				C.nox_window_setPos_46A9B0(v14, C.int(rd282U32(v13p, 16)), C.int(rd282U32(v13p, 20)+45))
			}
			C.sub_46AB20((*C.uint)(unsafe.Pointer(qm)), 220, 330)
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9007), 0)
				C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9003), 0)
			}
			if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
				C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9007), 0)
				C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9005), 0)
				C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(qm, 9003), 0)
			}
		}
	} else {
		C.nox_xxx_windowFocus_46B500(nil)
		C.nox_xxx_wndClearCaptureMain_46ADE0(qm)
		C.nox_window_set_hidden(qm, 1)
		qm.flags &^= 8
		C.sub_413A00(0)
	}
}

// ============================================================================
// 2. client__gui__servopts__playrlst.c
// ============================================================================

//export nox_xxx_guiServerPlayersLoad_456270
func nox_xxx_guiServerPlayersLoad_456270(a1 C.int) C.int {
	v1 := int32(nox_strman_get_lang_code())
	if int32(C.nox_xxx_guiFontHeightMB_43F320(nil)) > 10 {
		v1 = 2
	}
	if C.dword_5d4594_1045684 != 0 {
		return 0
	}
	wndName := *(*(*C.char))(memmap.PtrOff(0x587000, 129048+4*uintptr(v1)))
	w := C.nox_go_new_wnd_282(wndName, C.sub_4567C0)
	C.dword_5d4594_1045684 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	C.dword_5d4594_1045688 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10507))))
	C.dword_5d4594_1045692 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10509))))
	C.sub_46B120(w, (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))))
	C.nox_go_wnd_set_draw_282(C.int(C.dword_5d4594_1045684), C.sub_456640)
	C.nox_xxx_wndRetNULL_46A8A0()
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045652)))
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668)))

	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10501)
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10502)
	v3p := uintptr(unsafe.Pointer(v3))
	v4p := uintptr(unsafe.Pointer(v4))
	v14 := uintptr(rd282U32(v3p, 8*4))
	k1, free1 := alloc.CString("UISlider")
	v13 := unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k1))))
	free1()
	k2, free2 := alloc.CString("UISliderLit")
	v5 := unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(k2))))
	free2()

	setupList := func(parent *C.nox_window, parentP, dataP uintptr, idSl, idUp, idDn C.int) {
		sl := C.nox_xxx_wndGetChildByID_46B0C0(w, idSl)
		up := C.nox_xxx_wndGetChildByID_46B0C0(w, idUp)
		dn := C.nox_xxx_wndGetChildByID_46B0C0(w, idDn)
		slp := uintptr(unsafe.Pointer(sl))
		slChild := uintptr(rd282U32(slp, 100*4))
		wr282U32(slChild, 8, 16)
		wr282U32(slChild, 12, 10)
		C.sub_4B5700(sl, nil, nil, v13, v5, v5)
		C.nox_xxx_wnd_46B280(C.int(slp), C.int(parentP))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(up))), C.int(parentP))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(dn))), C.int(parentP))
		wr282U32(dataP, 9*4, uint32(slp))
		wr282U32(dataP, 7*4, uint32(uintptr(unsafe.Pointer(up))))
		wr282U32(dataP, 8*4, uint32(uintptr(unsafe.Pointer(dn))))
	}
	setupList(v3, v3p, v14, 10517, 10515, 10516)
	setupList(v4, v4p, uintptr(rd282U32(v4p, 8*4)), 10520, 10518, 10519)

	C.sub_456500()
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10504)
	if bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		v10 := loadStr282("Title1", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 631)
		C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v9))), 16385, C.int(uintptr(unsafe.Pointer(v10))), -1)
	}
	return C.int(C.dword_5d4594_1045684)
}

//export sub_4567C0
func sub_4567C0(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	wRoot := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684)))
	w88 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045688)))
	w92 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045692)))
	a3w := (*C.nox_window)(unsafe.Pointer(a3))
	if a2 != 16391 {
		if a2 != 16400 {
			return 0
		}
		if C.nox_xxx_wndGetID_46B0A0(a3w) == 10502 {
			v3 := uintptr(unsafe.Pointer(C.sub_4165B0()))
			if C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(a3))), 16404, 0, 0) < 0 {
				C.nox_xxx_wnd_46ABB0(w88, 0)
				C.nox_xxx_wnd_46ABB0(w92, 0)
			} else if bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) || rd282I8(v3, 53) < 0 {
				C.nox_xxx_wnd_46ABB0(w88, 0)
				C.nox_xxx_wnd_46ABB0(w92, 0)
			} else {
				if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
					C.nox_xxx_wnd_46ABB0(w92, 1)
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(128)) || *memmap.PtrUint32(0x5D4594, 1045696) == 0 {
					C.nox_xxx_wnd_46ABB0(w88, 1)
				} else {
					C.nox_xxx_wnd_46ABB0(w88, 0)
				}
			}
			if bool(C.nox_common_gameFlags_check_40A5C0(1)) && bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
				C.nox_xxx_wnd_46ABB0(w88, 0)
			}
		}
	}
	v4 := int32(C.nox_xxx_wndGetID_46B0A0(a3w))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	if v4 > 10507 {
		if v4 == 10509 {
			v28 := loadStr282("NewName", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 504)
			v27 := loadStr282("Rename", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 504)
			C.nox_xxx_dialogMsgBoxCreate_449A10(wRoot, v27, v28, 163, nil, nil)
		}
		return 0
	}
	v30, freeV30 := alloc.Malloc(112)
	defer freeV30()
	if v4 == 10507 {
		v24 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10502)
		v25 := C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v24))), 16404, 0, 0)
		C.sub_456D00(v25, (*C.wchar2_t)(v30))
		v26 := C.sub_418A40((*C.wchar2_t)(v30))
		if v26 != nil {
			C.sub_456BB0(C.int(uintptr(unsafe.Pointer(v26))))
		}
		return 0
	}
	if v4 == 4001 {
		v20 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10502)
		v21 := C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v20))), 16404, 0, 0)
		C.sub_456D00(v21, (*C.wchar2_t)(v30))
		v22 := C.sub_418A40((*C.wchar2_t)(v30))
		if v22 != nil {
			v23 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.sub_449E60(C.char(int8(-88)))))))
			if C.sub_4190F0(v23) == 0 {
				C.nox_xxx_teamRenameMB_418CD0((*C.wchar2_t)(unsafe.Pointer(v22)), v23)
			}
		}
		return 0
	}
	if v4 != 10503 {
		return 0
	}
	v5 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10502)
	v6 := C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v5))), 16404, 0, 0)
	if v6 >= 0 {
		C.sub_456D00(v6, (*C.wchar2_t)(v30))
		v29 := C.sub_418A40((*C.wchar2_t)(v30))
		if v29 != nil {
			v7 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10501)
			v8 := C.int(uintptr(unsafe.Pointer(v7)))
			v10 := uintptr(uint32(C.nox_go_window_call_94_282(v8, 16404, 0, 0)))
			for i := int32(rd282U32(v10, 0)); i >= 0; {
				v12 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_282(v8, 16406, C.int(i), 0)))))
				v13 := C.nox_xxx_playerByName_4170D0(v12)
				if v13 != nil {
					v13p := uintptr(unsafe.Pointer(v13))
					if (rd282U8(v13p, 3680)&1) == 0 && (rd282U8(v13p, 4)&1) == 0 {
						netCode := C.int(rd282U32(v13p, 515*4))
						v15 := C.nox_xxx_objGetTeamByNetCode_418C80(netCode)
						if v15 != nil {
							if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v15)))) != 0 {
								C.sub_4196D0(unsafe.Pointer(v15), unsafe.Pointer(v29), netCode, 1)
							} else {
								nox_xxx_createAtImpl_4191D0(C.uchar(rd282U8(uintptr(unsafe.Pointer(v29)), 57)), unsafe.Pointer(v15), 1, netCode, 1)
							}
						}
					}
				}
				v10 += 4
				i = int32(rd282U32(v10, 0))
			}
		}
	}
	v17 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10502)
	C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v17))), 16403, -1, 0)
	v18 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10501)
	C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v18))), 16403, -1, 0)
	return 0
}

//export sub_457010
func sub_457010(a1 C.int, a2 *C.wchar2_t) C.int {
	v2 := uintptr(unsafe.Pointer(C.sub_4165B0()))
	if C.dword_5d4594_1045684 == 0 {
		return 0
	}
	wRoot := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684)))
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10502)
	v4i := C.int(uintptr(unsafe.Pointer(v4)))
	v5 := C.nox_go_window_call_94_282(v4i, 16404, 0, 0)
	v9, freeV9 := alloc.Malloc(112)
	defer freeV9()
	C.nox_wcscpy((*C.wchar2_t)(v9), a2)
	if bool(C.nox_common_gameFlags_check_40A5C0(96)) || (rd282U8(v2, 52)&0x60) != 0 {
		v6 := rd282U8(uintptr(uint32(a1)), 57)
		if v6 < 3 {
			var v8 *C.wchar2_t
			if v6 == 1 {
				v8 = loadStr282("RedFlag", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 778)
			} else {
				v8 = loadStr282("BlueFlag", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 782)
			}
			C.nox_wcscat((*C.wchar2_t)(v9), v8)
		}
	}
	C.nox_go_window_call_94_282(v4i, 16398, v5, 0)
	C.nox_go_window_call_94_282(v4i, 16402, v5, 0)
	v7 := C.int(uint8(C.sub_457120(a1)))
	C.nox_go_window_call_94_282(v4i, 16397, C.int(uintptr(v9)), v7)
	return C.nox_go_window_call_94_282(v4i, 16403, v5, 0)
}

//export sub_457230
func sub_457230(a1 *C.wchar2_t) *C.char {
	v1 := uintptr(unsafe.Pointer(C.sub_4165B0()))
	if C.dword_5d4594_1045684 == 0 {
		return nil
	}
	v3 := (*C.nox_playrlst_item_t)(C.calloc(1, C.sizeof_nox_playrlst_item_t))
	v4 := C.sub_418A40(a1)
	if v4 == nil {
		return nil
	}
	v4p := uintptr(unsafe.Pointer(v4))
	v3.field_60 = C.uint32_t(rd282U8(v4p, 57))
	v3.field_68 = C.uint32_t(rd282U8(v4p, 56))
	v3.field_64 = C.uint8_t(C.sub_457120(C.int(v4p)))
	C.sub_425770(unsafe.Pointer(v3))
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668)), (*C.nox_list_item_t)(unsafe.Pointer(v3)))
	C.nox_wcscpy(&v3.name[0], a1)
	v8, freeV8 := alloc.Malloc(112)
	defer freeV8()
	C.nox_wcscpy((*C.wchar2_t)(v8), a1)
	if bool(C.nox_common_gameFlags_check_40A5C0(96)) || (rd282U8(v1, 52)&0x60) != 0 {
		v5 := rd282U8(v4p, 57)
		if v5 < 3 {
			var v7 *C.wchar2_t
			if v5 == 1 {
				v7 = loadStr282("RedFlag", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 893)
			} else {
				v7 = loadStr282("BlueFlag", `C:\NoxPost\src\client\Gui\ServOpts\playrlst.c`, 897)
			}
			C.nox_wcscat((*C.wchar2_t)(v8), v7)
		}
	}
	wRoot := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684)))
	v6 := C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 10502)
	return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_282(C.int(uintptr(unsafe.Pointer(v6))), 16397, C.int(uintptr(v8)), C.int(v3.field_64))))))
}

// ============================================================================
// 3. client__gui__tooltip.c
// ============================================================================

//export nox_xxx_clientAskInfoMb_4BF050
func nox_xxx_clientAskInfoMb_4BF050(a1p *C.nox_drawable) *C.wchar2_t {
	out := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1317000))
	*memmap.PtrUint16(0x5D4594, 1317000) = 0
	C.nox_wcscpy(out, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319048)))
	if a1p == nil {
		return out
	}
	v1 := uintptr(unsafe.Pointer(a1p))
	v2 := rd282U32(v1, 28*4)
	wSpace, freeSpace := alloc.CString16(" ")
	defer freeSpace()
	wSpaceC := (*C.wchar2_t)(unsafe.Pointer(wSpace))

	if (v2 & 0x13001000) == 0 {
		if (v2 & 0x100) == 0 {
			res := C.nox_get_thing_pretty_name(C.int(rd282U32(v1, 27*4)))
			if res != nil {
				return res
			}
			return out
		}
		v18 := rd282U32(v1, 29*4)
		pkt, freePkt := alloc.Malloc(4)
		defer freePkt()
		pktP := uintptr(pkt)
		*(*uint8)(unsafe.Pointer(pktP)) = 0xF3 // -13
		sendReq := func(kind uint8) {
			*(*uint8)(unsafe.Pointer(pktP)) = 0xE2 // -30
			*(*uint16)(unsafe.Pointer(pktP + 1)) = uint16(C.nox_xxx_netGetUnitCodeCli_578B00(C.int(v1)))
			*(*uint8)(unsafe.Pointer(pktP + 3)) = kind
		}
		if (v18 & 1) != 0 {
			v19 := int32(rd282U32(v1, 108*4))
			if v19 == 0 {
				sendReq(1)
				wr282U32(v1, 108*4, 137)
			} else if v19 == 137 {
				return out
			} else {
				if nox_strman_get_lang_code() != 6 {
					v22 := loadStr282("BookOf", `C:\NoxPost\src\client\Gui\ToolTip.c`, 292)
					nox_go_swprintf_s_space_282(out, v22)
					C.nox_wcscat(out, C.nox_xxx_spellTitle_424930(C.int(v19)))
				} else {
					C.nox_wcscat(out, C.nox_xxx_spellTitle_424930(C.int(v19)))
					C.nox_wcscat(out, wSpaceC)
					C.nox_wcscat(out, loadStr282("BookOf", `C:\NoxPost\src\client\Gui\ToolTip.c`, 288))
				}
			}
		} else if (v18 & 2) != 0 {
			v24 := int32(rd282U32(v1, 108*4))
			if v24 == 0 {
				sendReq(2)
				wr282U32(v1, 108*4, 41)
			} else if v24 == 41 {
				return out
			} else {
				lang := nox_strman_get_lang_code()
				if lang == 3 || lang == 5 {
					C.nox_wcscat(out, loadStr282("LoreScroll", `C:\NoxPost\src\client\Gui\ToolTip.c`, 313))
					C.nox_wcscat(out, wSpaceC)
					C.nox_wcscat(out, (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(C.int(v24)))))))
				} else {
					nox_go_swprintf_s_space_282(out, (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_guiCreatureGetName_427240(C.int(v24)))))))
					C.nox_wcscat(out, loadStr282("LoreScroll", `C:\NoxPost\src\client\Gui\ToolTip.c`, 320))
				}
			}
		} else if (v18 & 4) != 0 {
			v29 := int32(rd282U32(v1, 108*4))
			if v29 == 0 {
				sendReq(4)
				wr282U32(v1, 108*4, 6)
			} else if v29 == 6 {
				return out
			} else if nox_strman_get_lang_code() == 6 {
				C.nox_wcscat(out, C.nox_xxx_abilityGetName_0_425260(C.int(v29)))
				C.nox_wcscat(out, wSpaceC)
				C.nox_wcscat(out, loadStr282("BookOf", `C:\NoxPost\src\client\Gui\ToolTip.c`, 342))
			} else {
				nox_go_swprintf_s_space_282(out, loadStr282("BookOf", `C:\NoxPost\src\client\Gui\ToolTip.c`, 346))
				C.nox_wcscat(out, C.nox_xxx_abilityGetName_0_425260(C.int(v29)))
			}
		} else {
			if res := C.nox_get_thing_pretty_name(C.int(rd282U32(v1, 27*4))); res != nil {
				return res
			}
		}
		if *(*uint8)(unsafe.Pointer(pktP)) != 0xF3 {
			C.nox_xxx_netClientSend2_4E53C0(31, pkt, 4, 0, 1)
		}
		return out
	}

	var v4 unsafe.Pointer
	if (v2 & 0x11001000) != 0 {
		v4 = unsafe.Pointer(C.nox_xxx_getProjectileClassById_413250(C.int(rd282U32(v1, 27*4))))
	} else {
		v4 = unsafe.Pointer(C.nox_xxx_equipClothFindDefByTT_413270(C.int(rd282U32(v1, 27*4))))
	}
	if v4 == nil {
		v33 := C.nox_get_thing_name(C.int(rd282U32(v1, 27*4)))
		v5 := loadStr282("NoArmsInfo", `C:\NoxPost\src\client\Gui\ToolTip.c`, 53)
		nox_go_swprintf_fmt_1_282(out, v5, unsafe.Pointer(v33))
		return out
	}
	var v3, v34, v35, vA1 *C.wchar2_t
	v7 := v2 & 0x1000000
	if v7 == 0 || (rd282U32(v1, 29*4)&0x7800000) == 0 {
		if v8 := uintptr(rd282U32(v1, 108*4)); v8 != 0 {
			if p := rd282U32(v8, 8); p != 0 {
				v3 = (*C.wchar2_t)(unsafe.Pointer(uintptr(p)))
			}
		}
		if v10 := uintptr(rd282U32(v1, 109*4)); v10 != 0 {
			if p := rd282U32(v10, 8); p != 0 {
				v34 = (*C.wchar2_t)(unsafe.Pointer(uintptr(p)))
			}
		}
		if v13 := uintptr(rd282U32(v1, 110*4)); v13 != 0 {
			if p := rd282U32(v13, 8); p != 0 {
				v35 = (*C.wchar2_t)(unsafe.Pointer(uintptr(p)))
			}
		}
		if v15 := uintptr(rd282U32(v1, 111*4)); v15 != 0 {
			if p := rd282U32(v15, 12); p != 0 {
				vA1 = (*C.wchar2_t)(unsafe.Pointer(uintptr(p)))
			}
		}
	}
	v12 := (*C.wchar2_t)(unsafe.Pointer(uintptr(rd282U32(uintptr(v4), 8))))
	switch nox_strman_get_lang_code() {
	case 2:
		C.nox_wcscat(out, v12)
		if v35 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v35)
		}
		if vA1 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, vA1)
		}
		if v34 != nil {
			C.nox_wcscat(out, v34)
			C.nox_wcscat(out, wSpaceC)
		}
		if v3 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v3)
		}
	case 3:
		if v3 != nil {
			C.nox_wcscat(out, v3)
			C.nox_wcscat(out, wSpaceC)
		}
		C.nox_wcscat(out, v12)
		if v34 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v34)
		}
		if v35 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v35)
		}
		if vA1 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, vA1)
		}
	case 5:
		C.nox_wcscat(out, v12)
		if v34 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v34)
		}
		if v3 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v3)
		}
		if v35 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v35)
		}
		if vA1 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, vA1)
		}
	case 6:
		if v3 != nil {
			C.nox_wcscat(out, v3)
			C.nox_wcscat(out, wSpaceC)
		}
		if v35 != nil {
			C.nox_wcscat(out, v35)
			C.nox_wcscat(out, wSpaceC)
		}
		if vA1 != nil {
			C.nox_wcscat(out, vA1)
			C.nox_wcscat(out, wSpaceC)
		}
		if v34 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v34)
		}
		C.nox_wcscat(out, v12)
	default:
		if v3 != nil {
			C.nox_wcscat(out, v3)
			C.nox_wcscat(out, wSpaceC)
		}
		if v34 != nil {
			C.nox_wcscat(out, v34)
			C.nox_wcscat(out, wSpaceC)
		}
		C.nox_wcscat(out, v12)
		if v35 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, v35)
		}
		if vA1 != nil {
			C.nox_wcscat(out, wSpaceC)
			C.nox_wcscat(out, vA1)
		}
	}
	return out
}

// ============================================================================
// 4. client__draw__glowdraw.c
// ============================================================================

//export sub_4B6770
func sub_4B6770(a1 *C.int, dr *C.nox_drawable, a3, a4 C.int) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	v4 := uintptr(unsafe.Pointer(dr))
	v5 := int32(rd282U32(v4, 444))
	v6 := int32(rd282U32(v4, 448)) - v5
	v7 := int32(rd282U32(v4, 448)) - int32(C.gameFrame())
	if v7 == v6 {
		v7--
	}
	if v7 <= 0 {
		C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return 0
	}
	v9 := int32(rd282U32(a1p, 0))
	v10 := int32(rd282U32(a1p, 4))
	v11 := v9 + int32(rd282U32(v4, 12)) - int32(rd282U32(a1p, 16))
	v12 := int32(rd282U32(v4, 16)) - int32(rd282I16(v4, 106)) - int32(rd282I16(v4, 104)) - int32(rd282U32(a1p, 20))
	v13 := v10 + v12
	if v11-10 >= v9 && v13-10 >= v10 && v11+10 < int32(rd282U32(a1p, 8)) && v13+10 < int32(rd282U32(a1p, 12)) {
		v14 := v7 * int32(nox_common_randomIntMinMax_415FF0(0, 4, nil, 213)) / v6
		if v14 != 0 {
			xLeft, freeX := alloc.New(C.int2{field_0: C.int(v11), field_4: C.int(v13)})
			C.sub_4B6720(xLeft, a4, C.int(2*v14+1), C.char(v14+1))
			freeX()
			C.nox_client_drawSetColor_434460(a3)
			C.nox_xxx_drawPointMB_499B70(C.int(v11), C.int(v13), C.int(v14))
		}
	}
	return 1
}

//export nox_thing_magic_sparkle_draw
func nox_thing_magic_sparkle_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	if nox_common_randomIntMinMax_415FF0(0, 10, nil, 317) >= 5 {
		return sub_4B6770(a1, dr, C.int(C.nox_color_white_2523948), C.int(C.dword_5d4594_1313540))
	}
	return sub_4B6770(a1, dr, C.int(C.dword_5d4594_1313540), C.int(C.dword_5d4594_1313536))
}

//export nox_thing_pixie_draw
func nox_thing_pixie_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	v3 := rd282I16(a2, 104)
	if nox_common_randomIntMinMax_415FF0(0, 100, nil, 503) < 50 {
		if v3 > 0 {
			wr282U16(a2, 104, uint16(v3-1))
		}
	} else if v3 < 35 {
		wr282U16(a2, 104, uint16(v3+1))
	}
	v5 := int32(rd282U32(a1p, 0))
	v6 := int32(rd282U32(a1p, 4))
	v7 := v5 + int32(rd282U32(a2, 12)) - int32(rd282U32(a1p, 16))
	v8 := v6 + int32(rd282U32(a2, 16)) - int32(rd282I16(a2, 106)) - int32(rd282I16(a2, 104)) - int32(rd282U32(a1p, 20))
	if v7-10 >= v5 && v8-10 >= v6 && v7+10 < int32(rd282U32(a1p, 8)) && v8+10 < int32(rd282U32(a1p, 12)) {
		v15, freeV15 := alloc.New(C.int2{field_0: C.int(v7), field_4: C.int(v8)})
		C.sub_4B6720(v15, C.int(*memmap.PtrUint32(0x5D4594, 1313560)), 10, 4)
		freeV15()
		v9 := v5 + int32(rd282U32(a2, 32)) - int32(rd282U32(a1p, 16))
		v10 := v6 + int32(rd282U32(a2, 36)) - int32(rd282I16(a2, 104)) - int32(rd282U32(a1p, 20))
		v11 := v7 - v9
		v12 := v8 - v10
		if v11*v11+v12*v12 > 400 {
			v13 := int32(int64(math.Sqrt(float64(v11*v11 + v12*v12))))
			v9 = v7 - 20*v11/v13
			v10 = v8 - 20*v12/v13
		}
		C.nox_client_drawSetColor_434460(C.int(C.dword_5d4594_1313564))
		C.nox_client_drawAddPoint_49F500(C.int(v7), C.int(v8))
		C.nox_client_drawAddPoint_49F500(C.int(v9), C.int(v10))
		C.nox_client_drawLineFromPoints_49E4B0()
	}
	return 1
}

//export nox_thing_pixie_dust_draw
func nox_thing_pixie_dust_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	if nox_common_randomIntMinMax_415FF0(0, 10, nil, 554) >= 5 {
		return sub_4B6770(a1, dr, C.int(C.nox_color_white_2523948), C.int(C.dword_5d4594_1313564))
	}
	return sub_4B6770(a1, dr, C.int(C.dword_5d4594_1313564), C.int(*memmap.PtrUint32(0x5D4594, 1313560)))
}

//export nox_thing_blue_rain_spark_draw
func nox_thing_blue_rain_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	a2 := uintptr(unsafe.Pointer(dr))
	res := C.sub_4B6970(a1, dr, C.int(C.nox_color_white_2523948), C.int(C.dword_5d4594_1313540))
	if res == 1 && rd282U8(a2, 296) >= 5 {
		v3 := *memmap.PtrUint32(0x5D4594, 1313688)
		if v3 == 0 {
			k, freeK := alloc.CString("WhiteSpark")
			v3 = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(k))))
			freeK()
			*memmap.PtrUint32(0x5D4594, 1313688) = v3
		}
		v4 := uintptr(unsafe.Pointer(C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(v3), C.int(rd282U32(a2, 12)), C.int(rd282U32(a2, 16)))))
		if v4 != 0 {
			if int32(v4) != -432 {
				wr282U32(v4, 432, rd282U32(a2, 12)<<12)
				wr282U32(v4, 436, rd282U32(a2, 16)<<12)
				*(*uint8)(unsafe.Pointer(v4 + 299)) = uint8(nox_common_randomIntMinMax_415FF0(0, 255, nil, 605))
				wr282U32(v4, 440, uint32(nox_common_randomIntMinMax_415FF0(1, 1611, nil, 608)))
				wr282U32(v4, 448, uint32(C.gameFrame())+uint32(nox_common_randomIntMinMax_415FF0(10, 96, nil, 611)))
				wr282U32(v4, 444, uint32(C.gameFrame()))
			}
			wr282U16(v4, 104, uint16(nox_common_randomIntMinMax_415FF0(5, 15, nil, 618)))
			wr282U16(v4, 106, 0)
			*(*uint8)(unsafe.Pointer(v4 + 296)) = uint8(nox_common_randomIntMinMax_415FF0(0, 8, nil, 620))
			C.nox_xxx_sprite_45A110_drawable((*C.nox_drawable)(unsafe.Pointer(v4)))
		}
		C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return 0
	}
	return res
}

//export nox_thing_rain_orb_draw
func nox_thing_rain_orb_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	a1p := uintptr(unsafe.Pointer(a1))
	a2 := uintptr(unsafe.Pointer(dr))
	if C.dword_5d4594_1313692 == 0 {
		k1, free1 := alloc.CString("RainOrbWhite")
		C.dword_5d4594_1313692 = C.uint32_t(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(k1))))
		free1()
		k2, free2 := alloc.CString("RainOrbBlue")
		*memmap.PtrUint32(0x5D4594, 1313696) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(k2))))
		free2()
	}
	v3 := rd282I16(a2, 104)
	if v3 > 0 {
		xLeft, freeX := alloc.New(C.int2{
			field_0: C.int(int32(rd282U32(a1p, 0)) + int32(rd282U32(a2, 12)) - int32(rd282U32(a1p, 16))),
			field_4: C.int(int32(rd282U32(a2, 16)) + int32(rd282U32(a1p, 4)) - int32(rd282U32(a1p, 20)) - int32(v3)),
		})
		v17 := *memmap.PtrUint32(0x5D4594, 1313588)
		if rd282U32(a2, 108) != uint32(C.dword_5d4594_1313692) {
			v17 = uint32(C.dword_5d4594_1313536)
		}
		C.sub_4B6720(xLeft, C.int(v17), C.int(rd282U8(a2, 442)), 5)
		v19 := int32(rd282I16(a2, 104)) - int32(rd282I16(a2, 440))
		C.nox_client_drawSetColor_434460(C.int(v17))
		C.nox_client_drawAddPoint_49F500(xLeft.field_0, xLeft.field_4)
		C.nox_xxx_rasterPointRel_49F570(0, C.int(v19))
		C.nox_client_drawLineFromPoints_49E4B0()
		wr282U16(a2, 440, rd282U16(a2, 104))
		wr282U16(a2, 104, uint16(rd282I16(a2, 104)+int16(rd282I8(a2, 296))))
		C.nox_client_drawSetColor_434460(C.int(*memmap.PtrUint32(0x5D4594, 1313592)))
		C.nox_xxx_drawPointMB_499B70(xLeft.field_0, xLeft.field_4, C.int(int32(rd282U8(a2, 442))/3))
		freeX()
		return 1
	}
	if *memmap.PtrUint32(0x5D4594, 1313700) == 0 {
		k1, free1 := alloc.CString("WhiteMoveOrb")
		*memmap.PtrUint32(0x5D4594, 1313700) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(k1))))
		free1()
		k2, free2 := alloc.CString("BlueMoveOrb")
		*memmap.PtrUint32(0x5D4594, 1313704) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(k2))))
		free2()
	}
	v4 := int32(rd282U32(a2, 12))
	v5 := int32(rd282U32(a2, 16))
	v24, free24 := alloc.New(C.float2{
		field_0: C.float(float64(v4 - int32(rd282U32(a2, 108*4)))),
		field_4: C.float(float64(v5 - int32(rd282U32(a2, 436)))),
	})
	v7 := uintptr(C.nox_xxx_math_509ED0(v24))
	free24()
	v23, free23 := alloc.Malloc(8)
	v23p := uintptr(v23)
	wr282U16(v23p, 0, uint16(int16(float32(float64(*memmap.PtrFloat32(0x587000, 194136+8*v7))*150.0+float64(int32(rd282U32(a2, 108*4)))))))
	wr282U16(v23p, 2, uint16(int16(float32(float64(*memmap.PtrFloat32(0x587000, 194140+8*v7))*150.0+float64(int32(rd282U32(a2, 109*4)))))))
	wr282U16(v23p, 4, uint16(v4))
	wr282U16(v23p, 6, uint16(v5+20))
	v11 := *memmap.PtrUint32(0x5D4594, 1313700)
	if rd282U32(a2, 27*4) != uint32(C.dword_5d4594_1313692) {
		v11 = *memmap.PtrUint32(0x5D4594, 1313704)
	}
	v12 := C.char(nox_common_randomIntMinMax_415FF0(6, 8, nil, 793))
	C.sub_499490(C.int(v11), (*C.uint16_t)(v23), 0, 0, v12, 1)
	free23()
	C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

//export nox_thing_red_spark_draw
func nox_thing_red_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(C.dword_5d4594_1313532), C.int(*memmap.PtrUint32(0x5D4594, 1313528)))
}

//export nox_thing_blue_spark_draw
func nox_thing_blue_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(C.dword_5d4594_1313540), C.int(C.dword_5d4594_1313536))
}

//export nox_thing_cyan_spark_draw
func nox_thing_cyan_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(*memmap.PtrUint32(0x5D4594, 1313548)), C.int(*memmap.PtrUint32(0x5D4594, 1313544)))
}

//export nox_thing_green_spark_draw
func nox_thing_green_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(*memmap.PtrUint32(0x5D4594, 1313584)), C.int(*memmap.PtrUint32(0x5D4594, 1313580)))
}

//export nox_thing_yellow_spark_draw
func nox_thing_yellow_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(C.dword_5d4594_1313532), C.int(*memmap.PtrUint32(0x5D4594, 1313576)))
}

//export nox_thing_violet_spark_draw
func nox_thing_violet_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(*memmap.PtrUint32(0x5D4594, 1313556)), C.int(*memmap.PtrUint32(0x5D4594, 1313552)))
}

//export nox_thing_death_ball_spark_draw
func nox_thing_death_ball_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(*memmap.PtrUint32(0x5D4594, 1313572)), C.int(*memmap.PtrUint32(0x5D4594, 1313568)))
}

//export nox_thing_white_spark_draw
func nox_thing_white_spark_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	return C.sub_4B6970(a1, dr, C.int(C.nox_color_white_2523948), C.int(C.dword_5d4594_1313540))
}

//export nox_thing_glow_orb_draw
func nox_thing_glow_orb_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	return C.sub_4B6B80(a1, dr, 0)
}

//export nox_thing_glow_orb_move_draw
func nox_thing_glow_orb_move_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	return C.sub_4B6B80(a1, dr, 1)
}

func nox_go_swprintf_s_space_282(dst *C.wchar2_t, s *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s ", s)
}

func nox_go_swprintf_fmt_1_282(dst *C.wchar2_t, fmt *C.wchar2_t, a1 unsafe.Pointer) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1)
}
