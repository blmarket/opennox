package legacy

/*
#include <stdlib.h>
#include <string.h>
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions that remove the entries of journals (by names, or flags), free the teams of players,
// count the players (playing, or not ready), unset the weapons and armors of players, and report
// the targets of traps, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// journalRemove removes the entry e of the journal (at 3644) of the player info pi, and frees it.
func journalRemove(pi *server.Player, e *server.PlayerJournal) {
	if prev := e.Prev; prev != nil {
		prev.Next = e.Next
	}
	if next := e.Next; next != nil {
		next.Prev = e.Prev
	}
	if e == pi.Journal {
		pi.Journal = e.Next
	}
	alloc.FreePinned(unsafe.Pointer(e))
}

//export nox_xxx_journalEntryRemove_427590
func nox_xxx_journalEntryRemove_427590(a1p *nox_playerInfo, a2 *C.char) C.int {
	// Removes the entry of the name a2 of the journal of the player.
	pi := AsPlayerP(unsafe.Pointer(a1p))
	e := pi.Journal
	for e != nil && C.strcmp((*C.char)(unsafe.Pointer(&e.EntryBuf[0])), a2) != 0 {
		e = e.Next
	}
	if e == nil {
		return 0
	}
	journalRemove(pi, e)
	return 1
}

//export sub_4277B0
func sub_4277B0(a1p *nox_object_t, a2 C.ushort) C.int {
	// Removes the entries of the flags a2 (at 72) of the journal of the player of the unit a1.
	pi := asPlayerUpdate(AsObjectP(unsafe.Pointer(a1p)).UpdateData).Player
	for e := pi.Journal; e != nil; {
		next := e.Next
		if uint16(a2)&e.Field3 != 0 {
			journalRemove(pi, e)
		}
		e = next
	}
	return 0
}

//export sub_4259F0
func sub_4259F0() {
	// Frees the teams (of the list at 599460), and their members.
	for t := sub_425A50(); t != nil; {
		next := sub_425A60(t)
		for m := sub_425BC0(t); m != nil; {
			mn := sub_425BE0(m)
			nox_common_list_remove_425920(unsafe.Pointer(m))
			alloc.FreePinned(unsafe.Pointer(m))
			m = mn
		}
		nox_common_list_remove_425920(unsafe.Pointer(t))
		alloc.FreePinned(unsafe.Pointer(t))
		t = next
	}
}

// playerCounted is whether the player info pi counts: not of the observer (in a game of the flag
// 1, when not rendering).
func playerCounted(pi unsafe.Pointer) bool {
	return !nox_common_gameFlags_check_40A5C0(1) || !noxflags.HasEngine(noxflags.EngineNoRendering) || AsPlayerP(pi).PlayerInd != 31
}

//export sub_4E4100
func sub_4E4100() C.int {
	// Whether less than 6 players (of units) are of a value at 4792.
	u := nox_xxx_getFirstPlayerUnit_4DA7C0()
	if u == nil {
		return 1
	}
	n := 0
	for ; u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(unsafe.Pointer(u)).UpdateData).Player)
		if playerCounted(pi) && AsPlayerP(pi).Field4792 != 0 {
			n++
		}
	}
	return bool2Cint(n < 6)
}

//export sub_4E9010
func sub_4E9010() C.int {
	// Whether the players (of units) of a value at 4792, of one at least, are all of a value at
	// 312 (of their data).
	n := 0
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		ud := AsObjectP(unsafe.Pointer(u)).UpdateData
		pi := unsafe.Pointer(asPlayerUpdate(ud).Player)
		if playerCounted(pi) && AsPlayerP(pi).Field4792 != 0 {
			n++
			if asPlayerUpdate(ud).Field78 == 0 {
				return 0
			}
		}
	}
	return bool2Cint(n != 0)
}

//export sub_417B80
func sub_417B80(a1 C.char, a2, a3 C.int) *C.char {
	// Unsets the weapon (for a1 of 'T', of the 27 at 2324) or the armor (of the 26 at 2972) a3 of
	// the player of the id a2, and of its flags (at 4 and 0).
	pi := unsafe.Pointer(nox_common_playerInfoGetByID_417040(int(a2)))
	if pi == nil {
		return nil
	}
	pl := AsPlayerP(pi)
	flags, items := &pl.ArmorEquip, pl.Armor[:]
	if a1 == 84 {
		flags, items = &pl.WeaponEquip, pl.Weapon[:]
	}
	*flags &^= uint32(a3)
	for i := range items {
		if items[i].Field0 == uint32(a3) {
			items[i].Field0 = 0
			break
		}
	}
	return (*C.char)(pi)
}

//export sub_530270
func sub_530270(a1 C.int) C.int {
	// Reports the target (at 48) of the trap a1 to the player of its owner (at 16), and unmarks
	// it of its minimap, unless a player.
	sp := asDurSpell(intPtr(a1))
	owner := sp.Caster16
	if owner == nil {
		return 0
	}
	if uint8(owner.ObjClass)&4 == 0 {
		return C.int(uintptr(unsafe.Pointer(owner)))
	}
	ud := asPlayerUpdate(owner.UpdateData)
	tg := sp.Target48
	if tg == nil {
		return 0
	}
	ind := C.int(ud.Player.PlayerInd)
	if uint8(tg.ObjClass)&4 == 0 {
		nox_xxx_netUnmarkMinimapObj_417300(int(ind), (*nox_object_t)(unsafe.Pointer(tg)), 1)
	}
	b := pkt([]byte{0xD2}, unitCode(unsafe.Pointer(tg)), tg.TypeInd, uint8(2), uint8(1))
	return nox_xxx_netSendPacket0_4E5420(ind, unsafe.Pointer(&b[0]), 7, 0, 1)
}
