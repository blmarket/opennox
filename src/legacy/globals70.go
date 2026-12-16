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
	if prev := ldPtr(e, 68); prev != nil {
		stU32(prev, 64, ldU32(e, 64))
	}
	if next := ldPtr(e, 64); next != nil {
		stU32(next, 68, ldU32(e, 68))
	}
	if e == ldPtr(pi, 3644) {
		stU32(pi, 3644, ldU32(e, 64))
	}
	C.free(e)
}

//export nox_xxx_journalEntryRemove_427590
func nox_xxx_journalEntryRemove_427590(a1p *nox_playerInfo, a2 *C.char) C.int {
	// Removes the entry of the name a2 of the journal of the player.
	pi := unsafe.Pointer(a1p)
	e := ldPtr(pi, 3644)
	for e != nil && C.strcmp((*C.char)(e), a2) != 0 {
		e = ldPtr(e, 64)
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
	pi := ldPtr(ldPtr(unsafe.Pointer(a1p), 748), 276)
	for e := ldPtr(pi, 3644); e != nil; {
		next := ldPtr(e, 64)
		if uint16(a2)&ldU16(e, 72) != 0 {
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
	return !bool(nox_common_gameFlags_check_40A5C0(1)) || !noxflags.HasEngine(noxflags.EngineNoRendering) || ldU8(pi, 2064) != 31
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
		pi := ldPtr(ldPtr(unsafe.Pointer(u), 748), 276)
		if playerCounted(pi) && ldU32(pi, 4792) != 0 {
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
		ud := ldPtr(unsafe.Pointer(u), 748)
		pi := ldPtr(ud, 276)
		if playerCounted(pi) && ldU32(pi, 4792) != 0 {
			n++
			if ldU32(ud, 312) == 0 {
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
	flags, off, n := 0, 2972, 26
	if a1 == 84 {
		flags, off, n = 4, 2324, 27
	}
	stU32(pi, flags, ^uint32(a3)&ldU32(pi, flags))
	for i := 0; i < n; i++ {
		if ldU32(pi, off+24*i) == uint32(a3) {
			stU32(pi, off+24*i, 0)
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
	res := ldU32(p, 16)
	if res == 0 {
		return 0
	}
	owner := intPtr(C.int(res))
	if ldU8(owner, 8)&4 == 0 {
		return C.int(res)
	}
	ud := ldPtr(owner, 748)
	tg := ldPtr(p, 48)
	if tg == nil {
		return 0
	}
	ind := C.int(ldU8(ldPtr(ud, 276), 2064))
	if ldU8(tg, 8)&4 == 0 {
		nox_xxx_netUnmarkMinimapObj_417300(int(ind), (*nox_object_t)(tg), 1)
	}
	b := pkt([]byte{0xD2}, unitCode(ldPtr(p, 48)), ldU16(ldPtr(p, 48), 4), uint8(2), uint8(1))
	return nox_xxx_netSendPacket0_4E5420(ind, unsafe.Pointer(&b[0]), 7, 0, 1)
}
