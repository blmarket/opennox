package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the checks of the mana of the lists of spells (of their costs, and of the costs of
// the summons), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

func nox_xxx_spellCheckSmth_4FCEF0(a1 int32, a2 *int32, a3 int32) int32 {
	// Checks the mana of the unit a1 for the a3 spells of the list a2 (of their costs as traps, or
	// of the summons, for the ids 75 to 114): 1 when enough (and of god mode, the owned monsters
	// of the class 2, and of no spells), 0 when not, and of no unit, list or count.
	if a1 == 0 || a2 == nil || a3 == 0 {
		return 0
	}
	if noxflags.HasEngine(noxflags.EngineGodMode) {
		return 1
	}
	if uint8(AsObjectP(intPtr(a1)).ObjClass)&2 != 0 {
		return 1
	}
	mana := int32(uint16(nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(a1)))))
	for i := int32(0); i < int32(a3); i++ {
		id := int32(unsafe.Slice((*uint32)(unsafe.Pointer(a2)), a3)[i])
		var cost int32
		if id < 75 || id > 114 {
			cost = int32(nox_xxx_spellManaCost_4249A0(int(id), 2))
		} else {
			cost = int32(sub_500CA0(int32(id), (*server.Object)(intPtr(a1))))
		}
		if cost > mana {
			return 0
		}
		mana -= cost
	}
	return 1
}
