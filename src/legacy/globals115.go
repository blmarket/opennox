package legacy

/*
#include <string.h>
*/
import "C"
import "unsafe"

// Functions of the messages of the lists of the net (of the chats of all the players, the sends of
// clients, and the private messages to players), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_destroyEveryChatMB_528D60
func nox_xxx_destroyEveryChatMB_528D60() C.int {
	// Sends the destroy of the chats (0xCA, of 0xDEAD) to all the units of players. Its result is
	// of the end of the list.
	buf := [3]byte{0xCA, 0xAD, 0xDE}
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		ind := AsPlayerP(unitPlayerInfo(unsafe.Pointer(u))).PlayerInd
		nox_netlist_addToMsgListCli_40EBC0(int(ind), 1, (*C.uchar)(unsafe.Pointer(&buf[0])), 3)
	}
	return 0
}

//export nox_xxx_netClientSend2_4E53C0
func nox_xxx_netClientSend2_4E53C0(a1 C.int, a2 unsafe.Pointer, a3, a4, a5 C.int) C.int {
	// Sends the data a2 (of a3 bytes) to the player a1: to its list (of the kind 0) for the flag 1
	// of the game, and else as an important message, but for all (255, or of 0x80).
	if nox_common_gameFlags_check_40A5C0(1) {
		nox_netlist_addToMsgListCli_40EBC0(int(a1), 0, (*C.uchar)(a2), int(a3))
		return 1
	}
	if a1 == 255 || uint32(a1)&0x80 != 0 {
		return 0
	}
	return nox_xxx_netSendPacket0_4E5420(a1, a2, a3, a4, a5)
}

//export nox_xxx_netPriMsgToPlayer_4DA2C0
func nox_xxx_netPriMsgToPlayer_4DA2C0(a1p *nox_object_t, a2 *C.char, a3 C.char) {
	// Sends the private message a2 (of 1 to 48 bytes, of the kind a3) to the player a1 (but of
	// sub_419E60).
	p := unsafe.Pointer(a1p)
	if p == nil || uint8(AsObjectP(p).ObjClass)&4 == 0 || a2 == nil || sub_419E60(a1p) != 0 {
		return
	}
	n := int(C.strlen(a2))
	if n == 0 || n > 0x30 {
		return
	}
	var buf [52]byte
	buf[0] = 0xA9
	buf[1] = 15
	buf[2] = byte(a3)
	copy(buf[3:], unsafe.Slice((*byte)(unsafe.Pointer(a2)), n+1))
	ind := AsPlayerP(unitPlayerInfo(p)).PlayerInd
	nox_netlist_addToMsgListCli_40EBC0(int(ind), 1, (*C.uchar)(unsafe.Pointer(&buf[0])), n+4)
}
