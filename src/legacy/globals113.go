package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the deaths of monsters (of their sounds, script callbacks and the callbacks of their
// defs), and of the summons cast by units, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

func nox_xxx_mobGenericDeath_544C40(a1 int32) int32 {
	// Starts the death of the monster a1: of the sound of its sound set (at 60), its script
	// callback (at 1264 of its data), and the callback of its def (at 228 of the one at 484), of
	// its result (or 0).
	p := intPtr(a1)
	obj := (*nox_object_t)(p)
	ud := AsObjectP(p).UpdateData
	if set := nox_xxx_monsterGetSoundSet_424300(obj); set != nil {
		nox_xxx_aud_501960(int32((*monsterSoundSet)(set).die_sound), obj, 0, 0)
	}
	nox_xxx_scriptCallByEventBlock_502490(&(*server.MonsterUpdateData)(ud).ScriptDeath, nil, (*server.Object)(p), 7)
	if fn := asMonsterUpdate(ud).MonsterDef.DieFunc228; fn != nil {
		return int32(ccall.CallIntInt(fn, int(a1)))
	}
	return 0
}

func sub_540D40(a1 int32) int32 {
	// Whether the unit a1 is the caster (at 16) of a duration spell of a summon (at 4).
	for p := nox_xxx_spellCastedFirst_4FE930(); p != nil; p = nox_xxx_spellCastedNext_4FE940((*server.DurSpell)(p)) {
		sp := asDurSpell(p)
		if sub_540D20(int32(sp.Spell)) != 0 && uint32(uintptr(unsafe.Pointer(sp.Caster16))) == uint32(a1) {
			return 1
		}
	}
	return 0
}
