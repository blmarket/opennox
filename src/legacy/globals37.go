package legacy

/*
static char* nox_go_str_teambase_4D92D0() { return "TeamBase"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that report team bases, walls, and the units of players to players, as important
// messages, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_netReportTeamBase_4D92D0
func nox_xxx_netReportTeamBase_4D92D0(a1, a2 C.int) C.int {
	// Reports the modifiers of the item (or team base) a2.
	p := intPtr(a2)
	res := C.int(memmap.Uint32(0x5D4594, 1556320))
	if res == 0 {
		res = C.int(nox_xxx_getNameId_4E3AA0(C.nox_go_str_teambase_4D92D0()))
		*memmap.PtrUint32(0x5D4594, 1556320) = uint32(res)
	}
	if AsObjectP(p).ObjClass&0x13001000 == 0 && C.int(AsObjectP(p).TypeInd) != res {
		return res
	}
	mods, _ := itemMods(p)
	return netSend(a1, append(pkt([]byte{103}, unitCode(p)), mods...), 1, false)
}

// sendToPlayerUnits queues the important message to the players of all of the units of players.
func sendToPlayerUnits(b []byte) C.int {
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		netSend(unitPlayer(unsafe.Pointer(u)), b, 1, false)
	}
	return 0
}

//export nox_xxx_wallSendDestroyed_4DF0A0
func nox_xxx_wallSendDestroyed_4DF0A0(a1, a2 C.int) C.int {
	// Reports the wall a1 destroyed to the player a2 (or all, for 32).
	b := pkt([]byte{58}, (*server.Wall)(intPtr(a1)).Field10)
	if a2 != 32 {
		return netSend(a2, b, 1, false)
	}
	return sendToPlayerUnits(b)
}

//export nox_xxx_sendAllPlayerIDs_4DE270
func nox_xxx_sendAllPlayerIDs_4DE270(a1 C.int) C.int {
	// Reports the units of the other players (of a value at 260) to the player a1.
	pi := intPtr(a1)
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		p := unsafe.Pointer(u)
		if AsObjectP(p).NetCode != AsPlayerP(pi).NetCodeVal && asPlayerUpdate(AsObjectP(p).UpdateData).IsCamping != 0 {
			b := pkt([]byte{0xD2}, unitCode(p), AsObjectP(p).TypeInd, uint8(1), uint8(2))
			netSend(C.int(AsPlayerP(pi).PlayerInd), b, 1, false)
		}
	}
	return 0
}

//export sub_4DF120
func sub_4DF120(a1 unsafe.Pointer) C.int {
	return sendToPlayerUnits(pkt([]byte{59}, (*server.Wall)(a1).Field10))
}

//export sub_4DF180
func sub_4DF180(a1 unsafe.Pointer) C.int {
	return sendToPlayerUnits(pkt([]byte{60}, (*server.Wall)(a1).Field10))
}
