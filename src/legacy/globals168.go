package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the unsets of the statuses of the players, the first items of the lists of the
// table, and the winks of the balls, ported to Go. They keep their C names and signatures, for the
// C code that calls them.

//export nox_xxx_playerUnsetStatus_417530
func nox_xxx_playerUnsetStatus_417530(a1p *nox_playerInfo, a2 C.int) C.char {
	// Unsets the statuses a2 (at 3680) of the player a1p, for the flag 1 of the game: of the bit
	// 1 (of no flag 128, of players playing, of no limit, of a timeout of the mode), sets the
	// timeout of the mode and the limit, and of the bits 0x423, reports the statuses. Its result
	// is the result of the report (of the bit 1 too), or whether of the flag 1 of the game.
	p := unsafe.Pointer(a1p)
	AsPlayerP(p).Field3680 = AsPlayerP(p).Field3680 &^ uint32(a2)
	if !nox_common_gameFlags_check_40A5C0(1) {
		return 0
	}
	if a2&1 != 0 && !nox_common_gameFlags_check_40A5C0(128) && nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 &&
		sub_40A220() == 0 && sub_40A180(C.short(nox_common_gameFlags_getVal_40A5B0())) != 0 {
		sub_40A250()
		sub_40A1F0(1)
	}
	if a2&0x423 != 0 {
		return C.char(nox_xxx_netReportPlayerStatus_417630(a1p))
	}
	return 1
}

//export sub_4521A0
func sub_4521A0(a1 C.int) *C.int {
	// The block (of the item at 112) of the first item of the 10 lists (of 12 bytes) of the first a1
	// rows (of 120 bytes) of the table at 839892, or none.
	for v1 := 0; v1 < int(a1); v1++ {
		for v3 := 0; v3 < 10; v3++ {
			list := &soundRanks()[v1][v3]
			if v5 := nox_common_list_getFirstSafe_425890(list); v5 != nil {
				return (*C.int)(unsafe.Add(unsafe.Pointer(v5), -int(unsafe.Offsetof(soundEvent{}.Link)))) //pointeraudit:ignore Intrusive list returns only the embedded node, without its enclosing block.
			}
		}
	}
	return nil
}

type ballObj168 struct {
	_        [520]byte
	Field130 uint32 // 130, 520
}

var _ = [1]struct{}{}[520-unsafe.Offsetof(ballObj168{}.Field130)]

//export nox_xxx_checkWinkFlags_4F7DF0
func nox_xxx_checkWinkFlags_4F7DF0(a1p *nox_object_t) C.int {
	// Drops the first ball (of its type at 1568872) of the objects owned (at 516, of the next at
	// 512) by a1p: of the flag 0x40 (at 16) unset, of a force (from a1p), of the field 520 reset,
	// of no owner, of its sound, and of its event. Whether of a ball.
	v1 := memmap.Uint32(0x5D4594, 1568872)
	if v1 == 0 {
		v1 = objectTypeIndByIDC(internCStr("GameBall"))
		*memmap.PtrUint32(0x5D4594, 1568872) = v1
	}
	p := unsafe.Pointer(a1p)
	v2 := unsafe.Pointer(AsObjectP(p).Field129)
	for v2 != nil && uint32(AsObjectP(v2).TypeInd) != v1 {
		v2 = unsafe.Pointer(AsObjectP(v2).Field128)
	}
	if v2 == nil {
		return 0
	}
	AsObjectP(v2).ObjFlags = object.Flags(uint32(AsObjectP(v2).ObjFlags) &^ 0x40)
	nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&AsObjectP(p).PosVec)), (*nox_object_t)(v2), 100.0)
	(*ballObj168)(v2).Field130 = 0
	nox_xxx_unitClearOwner_4EC300((*nox_object_t)(v2))
	nox_xxx_aud_501960(926, a1p, 0, 0)
	sub_4E8290(1, 0)
	return 1
}
