package legacy

/*
#include <stdlib.h>
#include <string.h>
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Functions that remove the entries of journals (by names, or flags), free the teams of players,
// count the players (playing, or not ready), unset the weapons and armors of players, and report
// the targets of traps, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// journalRemove removes the entry e of the journal (at 3644) of the player info pi, and frees it.
func journalRemove(pi, e unsafe.Pointer) {
	if prev := (*[18]unsafe.Pointer)(e)[17]; prev != nil {
		(*[17]uint32)(prev)[16] = (*[18]uint32)(e)[16]
	}
	if next := (*[18]unsafe.Pointer)(e)[16]; next != nil {
		(*[18]uint32)(next)[17] = (*[18]uint32)(e)[17]
	}
	if e == (*[912]unsafe.Pointer)(pi)[911] {
		(*[912]uint32)(pi)[911] = (*[18]uint32)(e)[16]
	}
	C.free(e)
}

//export nox_xxx_journalEntryRemove_427590
func nox_xxx_journalEntryRemove_427590(a1p *nox_playerInfo, a2 *C.char) C.int {
	// Removes the entry of the name a2 of the journal of the player.
	pi := unsafe.Pointer(a1p)
	e := (*[912]unsafe.Pointer)(pi)[911]
	for e != nil && C.strcmp((*C.char)(e), a2) != 0 {
		e = (*[17]unsafe.Pointer)(e)[16]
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
	pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(unsafe.Pointer(a1p)).UpdateData).Player)
	for e := (*[912]unsafe.Pointer)(pi)[911]; e != nil; {
		next := (*[17]unsafe.Pointer)(e)[16]
		if uint16(a2)&(*[37]uint16)(e)[36] != 0 {
			journalRemove(pi, e)
		}
		e = next
	}
	return 0
}

//export sub_4259F0
func sub_4259F0() *C.int {
	// Frees the teams (of the list at 599460), and their members.
	first := sub_425A50()
	for t := first; t != nil; {
		next := sub_425A60(t)
		for m := sub_425BC0(t); m != nil; {
			mn := sub_425BE0(m)
			nox_common_list_remove_425920(unsafe.Pointer(m))
			C.free(unsafe.Pointer(m))
			m = mn
		}
		nox_common_list_remove_425920(unsafe.Pointer(t))
		C.free(unsafe.Pointer(t))
		t = next
	}
	return (*C.int)(unsafe.Pointer(first))
}

// playerCounted is whether the player info pi counts: not of the observer (in a game of the flag
// 1, when not rendering).
func playerCounted(pi unsafe.Pointer) bool {
	return !bool(nox_common_gameFlags_check_40A5C0(1)) || !noxflags.HasEngine(noxflags.EngineNoRendering) || AsPlayerP(pi).PlayerInd != 31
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
	return C.int(bool2int(n < 6))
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
	return C.int(bool2int(n != 0))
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
	p := intPtr(a1)
	res := (*[5]uint32)(p)[4]
	if res == 0 {
		return 0
	}
	owner := intPtr(C.int(res))
	if uint8(AsObjectP(owner).ObjClass)&4 == 0 {
		return C.int(res)
	}
	ud := AsObjectP(owner).UpdateData
	tg := (*[13]unsafe.Pointer)(p)[12]
	if tg == nil {
		return 0
	}
	ind := C.int(asPlayerUpdate(ud).Player.PlayerInd)
	if uint8(AsObjectP(tg).ObjClass)&4 == 0 {
		nox_xxx_netUnmarkMinimapObj_417300(int(ind), (*nox_object_t)(tg), 1)
	}
	b := pkt([]byte{0xD2}, unitCode((*[13]unsafe.Pointer)(p)[12]), (*[3]uint16)((*[13]unsafe.Pointer)(p)[12])[2], uint8(2), uint8(1))
	return nox_xxx_netSendPacket0_4E5420(ind, unsafe.Pointer(&b[0]), 7, 0, 1)
}
