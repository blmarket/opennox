package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the deaths of monsters (of their sounds, script callbacks and the callbacks of their
// defs), and of the summons cast by units, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export nox_xxx_mobGenericDeath_544C40
func nox_xxx_mobGenericDeath_544C40(a1 C.int) C.int {
	// Starts the death of the monster a1: of the sound of its sound set (at 60), its script
	// callback (at 1264 of its data), and the callback of its def (at 228 of the one at 484), of
	// its result (or 0).
	p := intPtr(a1)
	obj := (*nox_object_t)(p)
	ud := AsObjectP(p).UpdateData
	if set := nox_xxx_monsterGetSoundSet_424300(obj); set != nil {
		nox_xxx_aud_501960(int32((*monsterSoundSet)(set).die_sound), obj, 0, 0)
	}
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.MonsterUpdateData)(ud).ScriptDeath), nil, p, 7)
	if fn := (*[58]unsafe.Pointer)(unsafe.Pointer(asMonsterUpdate(ud).MonsterDef))[57]; fn != nil {
		return C.int(ccall.CallIntInt(fn, int(a1)))
	}
	return 0
}

//export sub_540D40
func sub_540D40(a1 C.int) C.int {
	// Whether the unit a1 is the caster (at 16) of a duration spell of a summon (at 4).
	for p := nox_xxx_spellCastedFirst_4FE930(); p != nil; p = nox_xxx_spellCastedNext_4FE940(p) {
		if sub_540D20(C.int((*[2]uint32)(p)[1])) != 0 && uint32(AsObjectP(p).ObjFlags) == uint32(a1) {
			return 1
		}
	}
	return 0
}
