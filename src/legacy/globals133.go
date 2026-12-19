package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1045516;
extern uint32_t dword_5d4594_1062516;
extern uint32_t dword_5d4594_1062508;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_826028;
extern uint32_t dword_5d4594_826032;
extern uint32_t dword_5d4594_1064856;
extern uint32_t dword_5d4594_1064860;
extern uint32_t dword_5d4594_1064868;
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the calls of the windows of the options, the inventory and the spells, the hides of
// the windows of the dialogs and the chats, and the commands of the console of the debugs of the
// net, the ranks, the reentries and the sequences, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_455920
func sub_455920(a1 *wchar2_t) C.int {
	// Sets the text a1 (of 3) of the child 10200 of the window of the options (at 1045516).
	res := C.int(C.dword_5d4594_1045516)
	if res != 0 {
		v2 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1045516), 10200)
		res = C.int(callField94(v2, 16397, int(uintptr(unsafe.Pointer(a1))), 3))
	}
	return res
}

//export sub_46DB80
func sub_46DB80() C.int {
	// Calls the windows of the slots (at 1090060, of 10) with the event 16399, of 1, in the order of
	// the pairs. Its result is of the last.
	var res int
	for i := uintptr(0); i < 8; i += 4 {
		for _, off := range []uintptr{1090060, 1090068, 1090076, 1090084, 1090092} {
			res = callField94(winAt(C.uint32_t(memmap.Uint32(0x5D4594, off+i))), 16399, 1, 0)
		}
	}
	return C.int(res)
}

//export sub_467CA0
func sub_467CA0() C.int {
	// Unless of the modes 1 and 2 of the inventory, resets the flag at 1062516, and calls the window
	// of the inventory (at 1062508, if any) with the event 16394, of the value at 4 of its widget.
	res := sub_467C80()
	if res == 0 {
		C.dword_5d4594_1062516 = 0
		res = C.int(C.dword_5d4594_1062508)
		if res != 0 {
			p := intPtr(res)
			res = C.int(callField94((*nox_window)(p), 16394, int((*[2]uint32)((*[9]unsafe.Pointer)(p)[8])[1]), 0))
		}
	}
	return res
}

//export sub_456DF0
func sub_456DF0(a1 C.int) C.int {
	// Removes the option a1 of the players (of the list at 1045652), and calls the child 10501 of its
	// window (at 1045684) with the event 16398, of its index.
	res := C.int(C.dword_5d4594_1045684)
	if res != 0 {
		res = sub_456E40(a1, 1)
		if res != -1 {
			v3 := nox_xxx_wndGetChildByID_46B0C0(winAt(C.dword_5d4594_1045684), 10501)
			res = C.int(callField94(v3, 16398, int(res), 0))
		}
	}
	return res
}

//export sub_446780
func sub_446780() C.int {
	// Hides the window of the dialog (at 826028), unless hidden, with its flags 8 and the ones of
	// the window at 826032 reset, and calls the latter with the event 16399.
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(winAt(C.dword_5d4594_826028)) != 0 {
		return 0
	}
	nox_xxx_windowFocus_46B500(nil)
	nox_window_set_hidden(winAt(C.dword_5d4594_826028), 1)
	p, p2 := intPtr(C.int(C.dword_5d4594_826028)), intPtr(C.int(C.dword_5d4594_826032))
	(*[2]uint32)(p)[1] = (*[2]uint32)(p)[1] & 0xFFFFFFF7
	(*[2]uint32)(p2)[1] = (*[2]uint32)(p2)[1] & 0xFFFFFFF7
	callField94(winAt(C.dword_5d4594_826032), 16399, 0, 0)
	return 1
}

//export sub_46A6A0
func sub_46A6A0() C.int {
	// Hides the window of the chat (at 1064856), unless hidden, out of the focus (of the window at
	// 1064860) and the stack, with its flags 8 and the ones of the window at 1064860 reset.
	if wndIsShown_nox_xxx_wndIsShown_46ACC0(winAt(C.dword_5d4594_1064856)) != 0 {
		return 0
	}
	if uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetFocus_46B4F0()))) == uint32(C.dword_5d4594_1064860) {
		nox_xxx_windowFocus_46B500(nil)
	}
	nox_xxx_wnd_46C6E0(winAt(C.dword_5d4594_1064856))
	nox_window_set_hidden(winAt(C.dword_5d4594_1064856), 1)
	p, p2 := intPtr(C.int(C.dword_5d4594_1064856)), intPtr(C.int(C.dword_5d4594_1064860))
	(*[2]uint32)(p)[1] = (*[2]uint32)(p)[1] & 0xFFFFFFF7
	(*[2]uint32)(p2)[1] = (*[2]uint32)(p2)[1] & 0xFFFFFFF7
	set_dword_5d4594_3799468(1)
	C.dword_5d4594_1064868 = 0
	return 1
}

//export nox_cmd_set_net_debug
func nox_cmd_set_net_debug(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	noxflags.SetEngine(noxflags.EngineNetDebug)
	return 1
}

//export nox_cmd_unset_net_debug
func nox_cmd_unset_net_debug(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	noxflags.UnsetEngine(noxflags.EngineNetDebug)
	return 1
}

//export nox_cmd_show_rank
func nox_cmd_show_rank(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	if noxflags.HasGame(0x2000) {
		sub_4703F0()
	}
	return 1
}

//export nox_cmd_show_seq
func nox_cmd_show_seq(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	if tokCnt != 2 {
		return 0
	}
	sub_48D7B0()
	return 1
}

//export nox_cmd_reenter
func nox_cmd_reenter(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	if !noxflags.HasGame(0x2000) {
		sub_40AA60(1)
	}
	return 1
}
