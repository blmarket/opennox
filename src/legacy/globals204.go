package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern nox_window* nox_wol_wnd_world_814980;
extern void* dword_5d4594_815000;
extern uint32_t dword_5d4594_815044;
extern uint32_t dword_5d4594_815096;
extern uint32_t dword_5d4594_815100;
extern uint32_t nox_client_connError_814552;
*/
import "C"
import (
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the dialogs of the shell of the Nox world (of the attempts of the connections, of
// the kicks and the timeouts of the clients, and of the errors of the connections), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

const noxworldFile = "C:\\NoxPost\\src\\client\\shell\\noxworld.c"

// noxworldString is the string of the name, of the shell of the Nox world (of the line).
func noxworldString(name string, line int) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(name), nil, internCStr(noxworldFile), line)
}

//export sub_43B630
func sub_43B630() *C.uint32_t {
	// Pops the window at 815000 off the stack of the windows, then shows the dialog of the attempt
	// of the connection (of the flags 34) over the window of the world.
	nox_xxx_wnd_46C6E0((*nox_window)(C.dword_5d4594_815000))
	v0 := noxworldString("AttemptingConn", 1284)
	return (*C.uint32_t)(nox_xxx_dialogMsgBoxCreate_449A10(C.nox_wol_wnd_world_814980, nil, v0, 34, nil, nil))
}

// noxworldNotify shows the notification of the text (of the flags 33, of no window) and sets the
// dialog (of 1), then clears the flag, if there is a window of the world; else it sets the flag,
// for its notification later.
func noxworldNotify(name string, line int, flag *C.uint32_t) {
	if C.nox_wol_wnd_world_814980 != nil {
		v2 := noxworldString(name, line)
		v1 := noxworldString("Notification", line)
		nox_xxx_dialogMsgBoxCreate_449A10(nil, v1, v2, 33, nil, nil)
		sub_44A360(1)
		*flag = 0
	} else {
		*flag = 1
	}
}

//export sub_43B6E0
func sub_43B6E0() {
	// The notification of the kick of the client (of the flag at 815096).
	noxworldNotify("Kicked", 3331, &C.dword_5d4594_815096)
}

//export sub_43B750
func sub_43B750() {
	// The notification of the timeout of the client (of the flag at 815100).
	noxworldNotify("Timeout", 3351, &C.dword_5d4594_815100)
}

//export sub_438BD0
func sub_438BD0() C.int {
	// Shows the dialog of the error of the connection: of a new dialog over the window of the world
	// if none, of the title of the errors (but of the errors 8, 9 and 10) and of the text of the
	// error (of the names of their strings at 87416, of the error read again after the title).
	// Clears the flag at 815044, sets the dialog (of 1) and returns the result of sub_4A24C0.
	if sub_44A4A0() == 0 {
		nox_xxx_dialogMsgBoxCreate_449A10(C.nox_wol_wnd_world_814980, nil, nil, 0, nil, nil)
	}
	v0 := C.nox_client_connError_814552
	if v0 != 8 && v0 != 9 && v0 != 10 {
		sub_449E00(noxworldString("ConnError", 1262))
		v0 = C.nox_client_connError_814552
	}
	v2 := nox_strman_loadString_40F1D0((*C.char)(*memmap.PtrPtr(0x587000, 87416+4*uintptr(v0))), nil,
		internCStr(noxworldFile), 1265)
	sub_449E30(v2)
	C.dword_5d4594_815044 = 0
	sub_449EA0(1)
	sub_44A360(1)
	return C.int(sub_4A24C0(1))
}
