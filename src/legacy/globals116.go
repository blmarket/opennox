package legacy

import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions of the cancels and finds of the duration spells (of the rays of their casters, and of
// their targets), the text messages to players, and the builtins of the scripts of the pets of the
// host and the journals of players, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export nox_xxx_cancelAllSpells_4FEE90
func nox_xxx_cancelAllSpells_4FEE90(a1p *nox_object_t) {
	// Cancels the duration spells of the rays (24, 43, 35, 8, 22, 59 and 67) of the caster a1 (at
	// 16).
	for p := nox_xxx_spellCastedFirst_4FE930(); p != nil; {
		next := nox_xxx_spellCastedNext_4FE940(p)
		sp := asDurSpell(p)
		if sp.Caster16 == AsObjectP(unsafe.Pointer(a1p)) {
			switch sp.Spell {
			case 24, 43, 35, 8, 22, 59, 67:
				nox_xxx_spellCancelSpellDo_4FE9D0(p)
			}
		}
		p = next
	}
}

//export sub_4FF2D0
func sub_4FF2D0(a1, a2 C.int) C.int {
	// The duration spell of the spell a1 (at 4) of the target a2 (at 48), not cancelled (of the
	// bit 1 at 88), or 0.
	for p := nox_xxx_spellCastedFirst_4FE930(); p != nil; p = nox_xxx_spellCastedNext_4FE940(p) {
		sp := asDurSpell(p)
		if sp.Flags88&1 == 0 && sp.Spell == uint32(a1) {
			if t := uint32(uintptr(unsafe.Pointer(sp.Target48))); t != 0 && t == uint32(a2) {
				return C.int(uintptr(p))
			}
		}
	}
	return 0
}

//export nox_xxx_netInformTextMsg_4DA0F0
func nox_xxx_netInformTextMsg_4DA0F0(a1, a2 C.int, a3 *C.int) C.int {
	// Sends the text message a2 (of the value a3, but for 17) to the list of the player a1. Its
	// result is of the send, or a2 for the other messages.
	switch a2 {
	case 0, 1, 2, 12, 13, 16, 20, 21:
		var buf [6]byte
		buf[0] = 0xA9
		buf[1] = byte(a2)
		binary.LittleEndian.PutUint32(buf[2:], uint32(*a3))
		return C.int(nox_netlist_addToMsgListCli_40EBC0(int(a1), 1, (*C.uchar)(unsafe.Pointer(&buf[0])), 6))
	case 17:
		buf := [2]byte{0xA9, 0x11}
		return C.int(nox_netlist_addToMsgListCli_40EBC0(int(a1), 1, (*C.uchar)(unsafe.Pointer(&buf[0])), 2))
	}
	return a2
}

//export nox_script_BecomePet_5167D0
func nox_script_BecomePet_5167D0() C.int {
	// Makes the object (of the top of the stack) the pet of the unit (at 2056) of the host (31).
	pi := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31))
	obj := nox_server_scriptValToObjectPtr_511B60(nox_script_pop())
	if obj != nil {
		if u := uint32(uintptr(unsafe.Pointer(AsPlayerP(pi).PlayerUnit))); u != 0 {
			nox_xxx_unitBecomePet_4E7B00(C.int(u), C.int(uintptr(unsafe.Pointer(obj))))
		}
	}
	return 0
}

//export nox_script_JournalEdit_5155A0
func nox_script_JournalEdit_5155A0() C.int {
	// Updates the entry of the string (below the flags, of the top of the stack) of the journal of
	// the object below it, or of all the units of players for 0.
	flags := C.short(nox_script_pop())
	name := nox_script_pop()
	v := nox_script_pop()
	if v == 0 {
		nox_xxx_comUpdateEntryAll_427770(nox_script_getString_512E40(name), flags)
		return 0
	}
	if obj := nox_server_scriptValToObjectPtr_511B60(v); obj != nil {
		nox_xxx_comJournalEntryUpdate_427720(C.int(uintptr(unsafe.Pointer(obj))), nox_script_getString_512E40(name), flags)
	}
	return 0
}
