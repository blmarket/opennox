package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_5d4594_1045604;
extern uint32_t dword_5d4594_1045636;
extern void* nox_gui_itemAmount_dialog_1319228;
extern uint32_t dword_5d4594_1319232;
extern uint32_t dword_5d4594_1319236;
extern uint32_t dword_5d4594_1319264;
extern int nox_win_width;
extern int nox_win_height;
int sub_455CD0(uint8_t* a1, uint32_t* a2);
int sub_4BFDD0(uint32_t* a1, int a2, unsigned int a3);
int sub_4C0030(int a1);
int sub_4C01C0(int a1, int a2, int* a3, int a4);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the masks of the disabled spells, the flags of the CTF (their window and tooltips),
// the tooltips of the balls, and the init of the dialog of the amounts of items, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export sub_454040
func sub_454040(a1 *C.uint32_t) C.int {
	// Sets the masks (5 words, of the spells from 1 to 136, from the bit 1 of the first word) of
	// the spells: all set, but for the valid spells of a class (the flags 0x7000000) that are
	// disabled. Returns the last value of the C code: the validity, the flags or the enabled state
	// of the spell 136, or the address of the last word.
	m := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 5)
	v1 := uint32(1)
	m[0] = 0xFFFFFFFF
	v4 := uint8(0)
	m[1] = 0xFFFFFFFF
	m[2] = 0xFFFFFFFF
	m[3] = 0xFFFFFFFF
	m[4] = 0xFFFFFFFF
	var result C.int
	for v2 := 1; v2 < 137; v2++ {
		if v1 == 0x80000000 {
			v1 = 1
			v4++
		} else {
			v1 *= 2
		}
		result = C.int(bool2int(bool(nox_xxx_spellIsValid_424B50(v2))))
		if result == 0 {
			continue
		}
		result = C.int(nox_xxx_spellFlags_424A70(v2))
		if result&0x7000000 == 0 {
			continue
		}
		result = C.int(bool2int(bool(nox_xxx_spellIsEnabled_424B70(v2))))
		if result == 0 {
			result = C.int(uintptr(unsafe.Pointer(&m[v4])))
			m[v4] &= ^v1
		}
	}
	return result
}

// ctfSrcFile is the source file of the strings of the flags of the CTF.
const ctfSrcFile = "C:\\NoxPost\\src\\client\\Gui\\GUI_CTF.c"

//export sub_455D80
func sub_455D80(a1 C.uchar, a2 C.char) {
	// Sets the state (at 1045611 + a1) of the flag a1 of the CTF, and the tooltip of its window (the
	// child 8810 + a1 of the window of the flags, if any) by the state and the flag 0x20 of the
	// window (of the flag of the team): at home, carried or away (and none for other states).
	*memmap.PtrUint8(0x5D4594, 1045611+uintptr(a1)) = uint8(a2)
	win := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1045604), int(a1)+8810)
	if win == nil {
		return
	}
	var name string
	var line int
	if win.flags&0x20 != 0 {
		switch a2 {
		case 0:
			name, line = "FlagHomeTT", 242
		case 1:
			name, line = "YourFlagCarriedTT", 234
		case 2:
			name, line = "FlagAwayTT", 238
		default:
			return
		}
	} else {
		switch a2 {
		case 0:
			name, line = "FlagHomeTT", 260
		case 1:
			name, line = "TheirFlagCarriedTT", 252
		case 2:
			name, line = "FlagAwayTT", 256
		default:
			return
		}
	}
	v4 := nox_strman_loadString_40F1D0(internCStr(name), nil, internCStr(ctfSrcFile), line)
	nox_xxx_wndWddSetTooltip_46B000(&win.draw_data, v4)
}

type ballDrawData178 struct {
	_       [24]byte
	BgImage uint32 // 6, 24
}

var _ = [1]struct{}{}[24-unsafe.Offsetof(ballDrawData178{}.BgImage)]

//export sub_456140
func sub_456140(a1 C.uchar) {
	// Sets the state (at 1045644) of the ball, and the image (at 24 of its data) and the tooltip of
	// its window (at 1045636) by the state: at home, away, red or blue (and none for other states).
	*memmap.PtrUint8(0x5D4594, 1045644) = uint8(a1)
	v2 := unsafe.Pointer(&(*C.nox_window)(intPtr(C.int(C.dword_5d4594_1045636))).draw_data)
	var img, name string
	var line int
	switch a1 {
	case 0:
		img, name, line = "BallAtHome", "BallHomeTT", 165
	case 1:
		img, name, line = "BallAway", "BallAwayTT", 170
	case 2:
		img, name, line = "BallRed", "BallRedTT", 175
	case 4:
		img, name, line = "BallBlue", "BallBlueTT", 180
	default:
		return
	}
	(*ballDrawData178)(v2).BgImage = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr(img)))))
	v3 := nox_strman_loadString_40F1D0(internCStr(name), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\guifb.c"), line)
	nox_xxx_wndWddSetTooltip_46B000((*C.nox_window_data)(v2), v3)
}

//export sub_455C30
func sub_455C30() C.int {
	// Inits the window of the flags of the CTF (at 1045604), once: loads it, sets the draws and the
	// tooltips (at home) of its children of the ids 8811 to 8826, hides it, and loads the image of
	// the borders of the flags (at 1045632).
	if C.dword_5d4594_1045604 != 0 {
		return 1
	}
	result := nox_new_window_from_file(internCStr("GUI_CTF.wnd"), nil)
	C.dword_5d4594_1045604 = C.uint32_t(uintptr(unsafe.Pointer(result)))
	if result == nil {
		return 0
	}
	for v1 := 8811; ; {
		v2 := nox_xxx_wndGetChildByID_46B0C0(result, v1)
		nox_window_set_all_funcs_go(v2, nil, unsafe.Pointer(C.sub_455CD0), nil)
		v3 := nox_strman_loadString_40F1D0(internCStr("FlagHomeTT"), nil, internCStr(ctfSrcFile), 201)
		nox_xxx_wndWddSetTooltip_46B000(&v2.draw_data, v3)
		v1++
		if v1 > 8826 {
			break
		}
		result = winAt(C.dword_5d4594_1045604)
	}
	sub_455A00(0)
	*memmap.PtrUint32(0x5D4594, 1045632) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("FlagTeamBorder")))))
	return 1
}

//export nox_gui_itemAmount_init_4BFEF0
func nox_gui_itemAmount_init_4BFEF0() C.int {
	// Inits the dialog of the amounts of items (at 1319228): loads it (of its functions, and its
	// draw), finds its fields (3601 and 3607), hides it (and clears the flag 8 of its windows),
	// and sets its rectangles (of the size of the screen) and loads its images.
	C.dword_5d4594_1319264 = 0
	// (As a word: the stores of Go pointers see the old values, which can be of no pointers.)
	*(*uintptr)(unsafe.Pointer(&C.nox_gui_itemAmount_dialog_1319228)) = uintptr(unsafe.Pointer(nox_new_window_from_file(internCStr("MultMove.wnd"), unsafe.Pointer(C.sub_4C01C0))))
	if C.nox_gui_itemAmount_dialog_1319228 == nil {
		return 0
	}
	dlg := func() *nox_window { return (*nox_window)(C.nox_gui_itemAmount_dialog_1319228) }
	nox_window_set_all_funcs_go(dlg(), unsafe.Pointer(C.sub_4BFDD0), unsafe.Pointer(C.sub_4C0030), nil)
	C.dword_5d4594_1319232 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(dlg(), 3601))))
	C.dword_5d4594_1319236 = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(dlg(), 3607))))
	nox_window_set_hidden(dlg(), 1)
	nox_xxx_wnd_46ABB0(dlg(), 0)
	*memmap.PtrUint32(0x5D4594, 1319108) = 0
	*memmap.PtrUint32(0x5D4594, 1319112) = 0
	*memmap.PtrUint32(0x5D4594, 1319116) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1319120) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1319140) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1319144) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1319124) = 0
	*memmap.PtrUint32(0x5D4594, 1319128) = 0
	for i, name := range []string{
		"MultiMoveBase", "MultiMoveUpLit", "MultiMoveDownLit", "MultiMoveYesPressed", "MultiMoveNoPressed",
		"MultiMoveBaseNoTag", "MultiMoveYesPressedNoTag", "MultiMoveNoPressedNoTag",
	} {
		*memmap.PtrUint32(0x5D4594, 1319196+4*uintptr(i)) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr(name)))))
	}
	return 1
}
