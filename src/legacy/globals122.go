package legacy

/*
#include "defs.h"
extern unsigned int nox_player_netCode_85319C;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions of the saves of the player of the client, and the lines printed to all the players,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_netSavePlayer_41CE00
func nox_xxx_netSavePlayer_41CE00() C.int {
	// Sends the save (0xC1) of the player of the client (of its net code) to the host.
	var buf [3]byte
	buf[0] = 0xC1
	binary.LittleEndian.PutUint16(buf[1:], uint16(C.nox_player_netCode_85319C))
	nox_xxx_netClientSend2_4E53C0(31, unsafe.Pointer(&buf[0]), 3, 0, 1)
	return 1
}

//export nox_xxx_netPrintLineToAll_4DA390
func nox_xxx_netPrintLineToAll_4DA390(a1 *C.char) C.int {
	// Sends the private message a1 (of the kind 0) to all the units of players. Its result is of
	// the end of the list.
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		nox_xxx_netPriMsgToPlayer_4DA2C0(u, a1, 0)
	}
	return 0
}
