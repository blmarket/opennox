package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1098624;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the messages of the uses, collides, drops and closes of the clients, and the reports
// of NPCs and text messages to the players, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export sub_4D90E0
func sub_4D90E0(a1 C.int, a2 C.char) C.int {
	buf := [2]byte{0x97, byte(a2)}
	return C.int(nox_netlist_addToMsgListCli_40EBC0(int(a1), 1, (*C.uchar)(unsafe.Pointer(&buf[0])), 2))
}

//export nox_xxx_clientUse_465C70
func nox_xxx_clientUse_465C70(a1 C.int) {
	if a1 != 0 {
		clientList(withCode([]byte{116}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
	}
}

//export nox_xxx_clientCollideOrUse_42E810
func nox_xxx_clientCollideOrUse_42E810(a1p *nox_drawable) {
	// Sends the collide (or use) of the drawable a1, unless of the flags 3 (at 3680) of the player
	// of the client.
	if a1p == nil {
		return
	}
	if clientFree() {
		clientList(withCode([]byte{123}, uint16(nox_xxx_netGetUnitCodeCli_578B00(C.int(uintptr(unsafe.Pointer(a1p)))))))
	}
}

//export sub_478040
func sub_478040() C.int {
	// Sends the close (0xC9, 18) of the shown window, and resets its mode.
	if C.dword_5d4594_1098624 == 0 {
		return 0
	}
	clientList([]byte{0xC9, 0x12})
	sub_467680()
	return 1
}

//export nox_xxx_clientDrop_465BE0
func nox_xxx_clientDrop_465BE0(a1 *C.int2) C.int {
	// Sends the drop of the dragged item (at 1049848) at the position a1. Its result is of the send,
	// or 0.
	d := memmap.Uint32(0x5D4594, 1049848)
	if d == 0 {
		return 0
	}
	b := withCode([]byte{114}, uint16(nox_xxx_netGetUnitCodeCli_578B00(C.int(d))))
	b = binary.LittleEndian.AppendUint16(b, uint16(a1.field_0))
	b = binary.LittleEndian.AppendUint16(b, uint16(a1.field_4))
	return clientList(b)
}

//export nox_xxx_netSendReportNPC_4D93A0
func nox_xxx_netSendReportNPC_4D93A0(a1, a2 C.int) *C.uint32_t {
	// Sends the NPC a2 (of its net code at 36, of the flag 0x80 for the one at 540, and its 6
	// colors at 2076 of its data) to the player a1, and its items of the flag 0x100. Its result is
	// of the last report.
	p := intPtr(a2)
	var buf [21]byte
	buf[0] = 105
	binary.LittleEndian.PutUint16(buf[1:], uint16(AsObjectP(p).NetCode))
	if AsObjectP(p).Poison540 != 0 {
		buf[2] |= 0x80
	}
	copy(buf[3:], (*struct {
		_      [2076]byte
		Colors [18]byte
	})(AsObjectP(p).UpdateData).Colors[:])
	res := (*C.uint32_t)(intPtr(nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&buf[0]), 21, 0, 1, 1)))
	for it := unsafe.Pointer(AsObjectP(p).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		if uint32(AsObjectP(it).ObjFlags)&0x100 != 0 {
			res = sub_4D82F0(a1, (*C.uint32_t)(it))
		}
	}
	return res
}

//export nox_xxx_netInformTextMsg2_4DA180
func nox_xxx_netInformTextMsg2_4DA180(a1 C.int, a2 *C.uchar) C.int {
	// Sends the text message a1 (of the value a2, or of the message a2 of 10 or 11 bytes) to the
	// lists of all the units of players. Its result is of the end of the list, or a1 for the other
	// messages.
	var b unsafe.Pointer
	var n int
	switch a1 {
	case 3, 4, 8, 18, 19, 21:
		var buf [6]byte
		buf[0] = 0xA9
		buf[1] = byte(a1)
		copy(buf[2:], unsafe.Slice((*byte)(unsafe.Pointer(a2)), 4))
		b, n = unsafe.Pointer(&buf[0]), 6
	case 5, 6, 7, 9, 10, 11, 14:
		m := unsafe.Slice((*byte)(unsafe.Pointer(a2)), 2)
		m[0] = 0xA9
		m[1] = byte(a1)
		b, n = unsafe.Pointer(a2), 10
		if a1 == 14 {
			n = 11
		}
	default:
		return a1
	}
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		ind := AsPlayerP(unitPlayerInfo(unsafe.Pointer(u))).PlayerInd
		nox_netlist_addToMsgListCli_40EBC0(int(ind), 1, (*C.uchar)(b), n)
	}
	return 0
}
