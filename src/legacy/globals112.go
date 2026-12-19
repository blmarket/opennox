package legacy

import "C"
import "unsafe"

// Functions of the cancels of the duration spells (of their casters, of the targets of players,
// and of the plasma and chain lightning of items), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_playerCancelSpells_4FEAE0
func nox_xxx_playerCancelSpells_4FEAE0(a1p *nox_object_t) C.int {
	// Cancels the duration spells of the caster a1 (at 16). Its result is of the end of the list.
	for p := nox_xxx_spellCastedFirst_4FE930(); p != nil; {
		next := (*[30]unsafe.Pointer)(p)[29]
		if (*[5]unsafe.Pointer)(p)[4] == unsafe.Pointer(a1p) {
			nox_xxx_spellCancelSpellDo_4FE9D0(p)
		}
		p = next
	}
	return 0
}

//export sub_4FCEB0
func sub_4FCEB0(a1 C.int) C.int {
	// Cancels the duration spells, but for a1 of 1 the ones of the targets (at 48) of players. Its
	// result is of the end of the list.
	for p := nox_xxx_spellCastedFirst_4FE930(); p != nil; {
		next := (*[30]unsafe.Pointer)(p)[29]
		if t := (*[13]unsafe.Pointer)(p)[12]; a1 != 1 || t == nil || (*[9]uint8)(t)[8]&4 != 4 {
			nox_xxx_spellCancelSpellDo_4FE9D0(p)
		}
		p = next
	}
	return 0
}

//export sub_4FEB60
func sub_4FEB60(a1, a2 C.int) {
	// Cancels the chain lightning (43) and plasma (59) of the caster a1, of the item a2 (of the
	// class 0x1000) of the flags 0x40000 and 0x4000000.
	p := intPtr(a2)
	if (*[4]uint32)(p)[2]&0x1000 == 0 {
		return
	}
	if (*[4]uint32)(p)[3]&0x40000 != 0 {
		nox_xxx_spellCancelDurSpell_4FEB10(43, (*nox_object_t)(intPtr(a1)))
	}
	if (*[4]uint32)(p)[3]&0x4000000 != 0 {
		nox_xxx_spellCancelDurSpell_4FEB10(59, (*nox_object_t)(intPtr(a1)))
	}
}
