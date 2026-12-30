package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the units of players, and of important messages that replace others, ported to
// Go. They keep their C names and signatures, for the C code that calls them.

// playerUnitFrom is the first unit (at 2056) of the players from the player info p, or nil.
func playerUnitFrom(p *nox_playerInfo) *nox_object_t {
	for ; p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
		if u := unsafe.Pointer(AsPlayerP(unsafe.Pointer(p)).PlayerUnit); u != nil {
			return (*nox_object_t)(u)
		}
	}
	return nil
}

func nox_xxx_getFirstPlayerUnit_4DA7C0() *nox_object_t {
	return playerUnitFrom(nox_common_playerInfoGetFirst_416EA0())
}

func nox_xxx_getNextPlayerUnit_4DA7F0(obj *nox_object_t) *nox_object_t {
	p := unsafe.Pointer(obj)
	if p == nil || AsObjectP(p).ObjClass&4 == 0 {
		return nil
	}
	pi := (*nox_playerInfo)(unitPlayerInfo((*server.Object)(p)).C())
	return playerUnitFrom(nox_common_playerInfoGetNext_416EE0(pi))
}

func sub_516570() int32 {
	// Ends the chapter, for the observer (or the last player of a unit).
	var pi *server.Player
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		if pi = unitPlayerInfo((*server.Object)(unsafe.Pointer(u))); pi.PlayerInd == 31 {
			break
		}
	}
	Set_nox_gameDisableMapDraw_5d4594_2650672(1)
	if pi == nil {
		return 0
	}
	return nox_xxx_netSendChapterEnd_4D9560(int32(pi.PlayerInd), int8(memmap.Uint8(0x5D4594, 2386828)), int32(memmap.Int32(0x5D4594, 2386832)))
}

func sub_4E5450(a1 int32, a2 *int8, a3, a4, a5 int32) int32 {
	// Removes (or acks, for the player a1) the important messages of the op of the data, then
	// sends it.
	// (Of the op as a signed byte, and the data as unsigned: none of 0x80 and over are equal.)
	op := int(*a2)
	for m := (*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565512))); m != nil; {
		next := m.next
		if op == int(m.data[0]) {
			if a1 == 255 || a1&0x80 != 0 {
				sub_4E4FC0(m)
			} else {
				// (x86 shifts by the count modulo 32.)
				sub_4E54D0(1<<(uint32(a1)&31), m, a1)
			}
		}
		m = next
	}
	return nox_xxx_netSendPacket0_4E5420(a1, unsafe.Pointer(a2), a3, a4, a5)
}
