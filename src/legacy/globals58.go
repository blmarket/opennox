package legacy

/*
#include <stdint.h>
static char* nox_go_str_gameball_550480() { return "GameBall"; }
*/
import "C"
import "unsafe"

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

//export sub_495120
func sub_495120(a1 C.int, a2, a3 C.short) C.int {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	e := (*allyEntry58)(p)
	e.X = uint16(a2)
	e.Y = uint16(a3)
	return 1
}

//export sub_495180
func sub_495180(a1 C.int, a2, a3 *C.uint16_t, a4 *C.uint8_t) C.int {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	e := (*allyEntry58)(p)
	*a2 = C.uint16_t(e.X)
	*a3 = C.uint16_t(e.Y)
	*a4 = C.uint8_t(e.Field4)
	return 1
}

//export sub_53E2D0
func sub_53E2D0(a1 C.int) C.int {
	// Whether the item is not an armor of the flags 0xC0D.
	if uint32(AsObjectP(intPtr(a1)).ObjClass)&0x2000000 == 0 {
		return 1
	}
	return C.int(bool2int(nox_xxx_unitArmorInventoryEquipFlags_415C70((*nox_object_t)(intPtr(a1)))&0xC0D == 0))
}

//export sub_550480
func sub_550480(a1 C.int) C.int {
	return C.int(bool2int(typeOf(a1) == typeID(2491788, C.nox_go_str_gameball_550480())))
}

//export nox_xxx_playerCanTalkMB_57A160
func nox_xxx_playerCanTalkMB_57A160(a1 C.int) C.int {
	if a1 == 0 || !nox_common_gameFlags_check_40A5C0(2) {
		return 0
	}
	return C.int(AsPlayerP(intPtr(a1)).Field3680 >> 3 & 1)
}

//export sub_4D6000
func sub_4D6000(a1p *nox_object_t) C.int {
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
	return C.int(uintptr(unsafe.Pointer(pi)))
}

//export sub_4D60B0
func sub_4D60B0() C.int {
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		sub_4D6000(u)
	}
	return 0
}
