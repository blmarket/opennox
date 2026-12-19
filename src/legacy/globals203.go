package legacy

/*
#include "client__gui__guicon.h"
*/
import "C"
import "unsafe"

// Functions of the commands of the console of the sets of the sysop password, the allows of the
// users and the IPs, and the sets of the points of the spells, ported to Go. They keep their C
// names and signatures, for the command table that calls them.

// consolePrintf203 prints the format fmt (of no arguments) to the console in the color cl.
func consolePrintf203(cl C.uchar, fmt *wchar2_t) C.int {
	return nox_gui_console_Printf_450C00(cl, fmt)
}

//export nox_cmd_set_sysop
func nox_cmd_set_sysop(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	// Sets the sysop password to the token tokInd (of 3 tokens), and prints the message of it.
	if tokCnt != 3 {
		return 0
	}
	var token *wchar2_t
	if tokInd < 0 {
		token = *(**wchar2_t)(unsafe.Add(unsafe.Pointer(tokens), int(tokInd)*int(unsafe.Sizeof(*tokens)))) //pointeraudit:ignore Native console passes an interior token pointer and accepts negative indices.
	} else {
		token = unsafe.Slice(tokens, int(tokInd)+1)[tokInd]
	}
	nox_xxx_sysopSetPass_40A610(token)
	s := nox_strman_loadString_40F1D0(internCStr("sysoppasswordset"), nil, internCStr("C:\\NoxPost\\src\\Client\\System\\parsecmd.c"), 1352)
	consolePrintf203(C.NOX_CONSOLE_RED, s)
	return 1
}

//export nox_cmd_allow_user
func nox_cmd_allow_user(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	// Prints the message of the command not implemented.
	s := nox_strman_loadString_40F1D0(internCStr("notyetimplemented"), nil, internCStr("C:\\NoxPost\\src\\Client\\System\\parsecmd.c"), 3698)
	consolePrintf203(C.NOX_CONSOLE_RED, s)
	return 1
}

//export nox_cmd_allow_ip
func nox_cmd_allow_ip(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	// Prints the message of the command not implemented.
	s := nox_strman_loadString_40F1D0(internCStr("notyetimplemented"), nil, internCStr("C:\\NoxPost\\src\\Client\\System\\parsecmd.c"), 3704)
	consolePrintf203(C.NOX_CONSOLE_RED, s)
	return 1
}

//export nox_cmd_set_spellpts
func nox_cmd_set_spellpts(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	// Prints the message of the command not implemented.
	s := nox_strman_loadString_40F1D0(internCStr("notyetimplemented"), nil, internCStr("C:\\NoxPost\\src\\Client\\System\\parsecmd.c"), 3830)
	consolePrintf203(C.NOX_CONSOLE_RED, s)
	return 1
}
