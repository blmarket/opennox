package legacy

/*
#include "defs.h"
#include "client__gui__guicon.h"
static int nox_go_console_printf_203(unsigned char cl, wchar2_t* fmt) { return nox_gui_console_Printf_450C00(cl, fmt); }
*/
import "C"
import "unsafe"

// Functions of the commands of the console of the sets of the sysop password, the allows of the
// users and the IPs, and the sets of the points of the spells, ported to Go. They keep their C
// names and signatures, for the command table that calls them.

// consolePrintf203 prints the format fmt (of no arguments) to the console in the color cl, by the
// printf of the console of the C code (variadic: of a C wrapper for cgo).
func consolePrintf203(cl C.uchar, fmt *wchar2_t) C.int {
	return C.nox_go_console_printf_203(cl, fmt)
}

//export nox_cmd_set_sysop
func nox_cmd_set_sysop(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	// Sets the sysop password to the token tokInd (of 3 tokens), and prints the message of it.
	if tokCnt != 3 {
		return 0
	}
	nox_xxx_sysopSetPass_40A610((*wchar2_t)(ldPtr(unsafe.Pointer(tokens), 4*int(tokInd))))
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
