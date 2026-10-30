package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Functions of the messages of the new players (of all the players, and their items) to a player,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_newPlayerSendAllPlayers_4DE300
func nox_xxx_newPlayerSendAllPlayers_4DE300(a1 C.int) *C.char {
	// Sends the new players (of 129 bytes, and their items) of all the players but a1 (and the host
	// of 31, of no rendering) to the player a1. Its result is of the end of the list. (The C code
	// sends the bytes of its stack past the names of fewer than 9 bytes: of the buffer of the last
	// player, or of 0 here.)
	var buf [132]byte
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		ind := ldU8(unsafe.Pointer(it), 2064)
		if C.int(ind) == a1 || ind == 31 && noxflags.HasEngine(noxflags.EngineNoRendering) {
			continue
		}
		nox_xxx_netNewPlayerMakePacket_4DDA90((*C.uchar)(unsafe.Pointer(&buf[0])), it)
		nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&buf[0]), 129, 0, 0, 1)
		sub_4DDE10(a1, it)
	}
	return nil
}
