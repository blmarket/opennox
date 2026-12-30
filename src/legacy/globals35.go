package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions that report the interesting units of players to players (as important messages), and
// of the settings of the game that reset them, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func nox_xxx_netSendInterestingId_4D7BE0(a1 int32) int32 {
	p := intPtr(a1)
	b := pkt([]byte{0xD2}, unitCode((*nox_object_t)(p)), AsObjectP(p).TypeInd, uint8(2), uint8(2))
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		netSend(unitPlayer((*server.Object)(unsafe.Pointer(u))), b, 1, false)
	}
	return 0
}

func sub_4D7E50(a1 *nox_object_t) int32 {
	// Resets the interesting unit of the player unit, reporting it (of a value at 260).
	p := unsafe.Pointer(a1)
	res := int32(uintptr(p))
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return res
	}
	ud := asPlayerUpdate(AsObjectP(p).UpdateData)
	ud.Field62 = 0
	ud.Field63 = 0
	ud.Field64 = gameFrame()
	if ud.IsCamping != 0 {
		res = nox_xxx_netSendInterestingId_4D7BE0(res)
	}
	ud.IsCamping = 0
	return res
}

func sub_4D7EA0() int32 {
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		sub_4D7E50(u)
	}
	return 0
}

func sub_409E70(a1 int32) int32 {
	// Sets the settings of the game a1 (resetting the interesting units of the server for 0x2000).
	res := a1 & int32(dword_5d4594_3484)
	if res != a1 {
		dword_5d4594_3484 |= uint32(a1)
		res = bool2Cint(nox_common_gameFlags_check_40A5C0(1))
		if res != 0 && a1&0x2000 != 0 {
			res = sub_4D7EA0()
		}
		nox_server_gameSettingsUpdated = 1
	}
	return res
}

func sub_409EF0(a1 int32) int32 {
	// Toggles the settings of the game a1 (resetting the interesting units of the server for a set
	// 0x2000).
	dword_5d4594_3484 ^= uint32(a1)
	res := bool2Cint(nox_common_gameFlags_check_40A5C0(1))
	if res != 0 && a1&0x2000 != 0 {
		res = int32(dword_5d4594_3484)
		if res&0x2000 != 0 {
			res = sub_4D7EA0()
		}
	}
	nox_server_gameSettingsUpdated = 1
	return res
}
