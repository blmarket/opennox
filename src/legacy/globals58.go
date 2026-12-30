package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions of tables of the client (of 32 entries of ids), kinds of items and objects (armors and
// game balls), players that can talk, and resets of the quests of players, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

type allyEntry58 struct {
	ID     uint32
	Field4 uint8
	_      byte
	X      uint16
	Y      uint16
	_      [2]byte
	Active uint32
}

func sub_495120(a1 int32, a2, a3 int16) int32 {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	e := (*allyEntry58)(p)
	e.X = uint16(a2)
	e.Y = uint16(a3)
	return 1
}

func sub_495180(a1 int32, a2, a3 *uint16, a4 *uint8) int32 {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	e := (*allyEntry58)(p)
	*a2 = uint16(e.X)
	*a3 = uint16(e.Y)
	*a4 = uint8(e.Field4)
	return 1
}

func sub_53E2D0(a1 int32) int32 {
	// Whether the item is not an armor of the flags 0xC0D.
	if uint32(AsObjectP(intPtr(a1)).ObjClass)&0x2000000 == 0 {
		return 1
	}
	return bool2Cint(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(intPtr(a1)))&0xC0D == 0)
}

func sub_550480(a1 *server.Object) int32 {
	return bool2Cint(typeOf(a1) == typeID(2491788, internCStr("GameBall")))
}

func nox_xxx_playerCanTalkMB_57A160(a1 *server.Player) int32 {
	if a1 == nil || !nox_common_gameFlags_check_40A5C0(2) {
		return 0
	}
	return int32(a1.Field3680 >> 3 & 1)
}

func sub_4D6000(a1p *nox_object_t) int32 {
	// Resets the quest of the player of the unit (at 4652 of its info), of the quest stage.
	if a1p == nil {
		return 0
	}
	pi := asPlayerUpdate(AsObjectP(unsafe.Pointer(a1p)).UpdateData).Player
	pi.Field4652, pi.Field4656, pi.Field4660 = 0, 0, 0
	pi.Field4664, pi.Field4668, pi.Field4672 = 0, 0, 0
	pi.Field4676, pi.Field4680, pi.Field4684 = 0, 0, 0
	pi.Field4688 = uint32(nox_game_getQuestStage_4E3CC0())
	pi.Field4692 = 63
	return int32(uintptr(unsafe.Pointer(pi)))
}

func sub_4D60B0() int32 {
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		sub_4D6000(u)
	}
	return 0
}
