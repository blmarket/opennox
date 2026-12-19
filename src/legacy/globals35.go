package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_3484;
extern int nox_server_gameSettingsUpdated;
*/
import "C"
import "unsafe"

// Functions that report the interesting units of players to players (as important messages), and
// of the settings of the game that reset them, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_netSendInterestingId_4D7BE0
func nox_xxx_netSendInterestingId_4D7BE0(a1 C.int) C.int {
	p := intPtr(a1)
	b := pkt([]byte{0xD2}, unitCode(p), (*[3]uint16)(p)[2], uint8(2), uint8(2))
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		netSend(unitPlayer(unsafe.Pointer(u)), b, 1, false)
	}
	return 0
}

//export sub_4D7E50
func sub_4D7E50(a1 *nox_object_t) C.int {
	// Resets the interesting unit of the player unit, reporting it (of a value at 260).
	p := unsafe.Pointer(a1)
	res := C.int(uintptr(p))
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return res
	}
	ud := AsObjectP(p).UpdateData
	(*[66]uint32)(ud)[62] = 0
	(*[66]uint32)(ud)[63] = 0
	(*[66]uint32)(ud)[64] = gameFrame()
	if (*[66]uint32)(ud)[65] != 0 {
		res = nox_xxx_netSendInterestingId_4D7BE0(res)
	}
	(*[66]uint32)(ud)[65] = 0
	return res
}

//export sub_4D7EA0
func sub_4D7EA0() C.int {
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		sub_4D7E50(u)
	}
	return 0
}

//export sub_409E70
func sub_409E70(a1 C.int) C.int {
	// Sets the settings of the game a1 (resetting the interesting units of the server for 0x2000).
	res := a1 & C.int(C.dword_5d4594_3484)
	if res != a1 {
		C.dword_5d4594_3484 |= C.uint32_t(a1)
		res = C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(1))))
		if res != 0 && a1&0x2000 != 0 {
			res = sub_4D7EA0()
		}
		C.nox_server_gameSettingsUpdated = 1
	}
	return res
}

//export sub_409EF0
func sub_409EF0(a1 C.int) C.int {
	// Toggles the settings of the game a1 (resetting the interesting units of the server for a set
	// 0x2000).
	C.dword_5d4594_3484 ^= C.uint32_t(a1)
	res := C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(1))))
	if res != 0 && a1&0x2000 != 0 {
		res = C.int(C.dword_5d4594_3484)
		if res&0x2000 != 0 {
			res = sub_4D7EA0()
		}
	}
	C.nox_server_gameSettingsUpdated = 1
	return res
}
