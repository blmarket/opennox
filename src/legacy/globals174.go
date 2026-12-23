package legacy

/*
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the settings of the games to the clients, and the winners of the teams, ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_netGameSettings_4DEF00
func nox_xxx_netGameSettings_4DEF00() C.int {
	// Sends the settings of the game (of the settings 0 at 371380) to all but the player 31: the
	// frame, the version, the flags, the sub flags, the limit of the players and those of the
	// mode, then the name of the server, the settings (of 28 bytes at 24) and the time left of the
	// timeout of the mode (of a limit, of the flag 3592 or minutes of the mode). The bytes of the
	// second past the name up to the settings, unset by the C code, are 0.
	v0 := (*server.Settings2)(unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0)))
	var v2 [20]byte
	v2[0] = 0xAF
	binary.LittleEndian.PutUint32(v2[1:], gameFrame())
	binary.LittleEndian.PutUint32(v2[9:], uint32(nox_common_gameFlags_getVal_40A5B0())&0x7FFF0)
	binary.LittleEndian.PutUint32(v2[13:], uint32(nox_xxx_getServerSubFlags_409E60()))
	binary.LittleEndian.PutUint32(v2[5:], uint32(C.NOX_CLIENT_VERS_CODE))
	v2[17] = byte(nox_xxx_servGetPlrLimit_409FA0())
	v2[18] = byte(nox_xxx_servGamedataGet_40A020(C.short(v0.Field52)))
	v2[19] = byte(sub_40A180(C.short(v0.Field52)))
	var v3 [49]byte
	v3[0] = 0xB0
	name := unsafe.Pointer(nox_xxx_serverOptionsGetServername_40A4C0())
	copy(v3[1:], unsafe.Slice((*byte)(name), C.strlen((*C.char)(name))+1))
	copy(v3[17:45], unsafe.Slice((*byte)(unsafe.Pointer(&v0.Field24)), 28))
	if sub_40A220() != 0 && (sub_40A300() != 0 || sub_40A180(C.short(v0.Field52)) != 0) {
		binary.LittleEndian.PutUint32(v3[45:], uint32(sub_40A230()))
	}
	netSend(159, v2[:], 0, true)
	return netSend(159, v3[:], 0, true)
}

//export sub_5099B0
func sub_5099B0() C.int {
	// Sets the flag 8 of the game, and reports the winner (of the highest score at 52, of the
	// signed compares) of the active teams, or none of ties: of the flagballs of the flag 64.
	var v0 *nox_team_t
	v1 := false
	v2 := int32(-1)
	for i := nox_server_teamFirst_418B10(); i != nil; i = nox_server_teamNext_418B60(i) {
		if v4 := int32(asTeam(i).Lessons); v4 >= v2 {
			v1 = v4 == v2 && v0 != nil
			v2 = v4
			v0 = i
		}
	}
	nox_xxx_setGameFlags_40A4D0(8)
	var win C.int
	if v0 != nil && !v1 {
		win = C.int(uintptr(unsafe.Pointer(v0)))
	}
	if nox_common_gameFlags_check_40A5C0(64) {
		return nox_xxx_netFlagballWinner_4D8C40(win)
	}
	return nox_xxx_netFlagWinner_4D8C40_4D8C80(win, 1)
}
