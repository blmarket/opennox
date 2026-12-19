package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
static char* nox_go_str_teleportpentagram_518770() { return "TeleportPentagram"; }
static char* nox_go_str_pressureplate_518770() { return "PressurePlate"; }
static char* nox_go_str_spike_518770() { return "Spike"; }
static char* nox_go_str_periodicspike_518770() { return "PeriodicSpike"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that find the names of actions and the kinds of spells (in tables), link the effects
// of drawables, average the pings of players, find the types of traps and of pairs of types,
// remove the members of teams, and copy names (of the client), ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_5345B0
func sub_5345B0(a1 C.int) *C.char {
	// The name (of the 39 actions at 261768) of the action a1, if of the 4 at 262056, or of the
	// action 38.
	for off := uintptr(262056); off < 262072; off += 4 {
		if memmap.Uint32(0x587000, off) == uint32(a1) && a1 >= 0 && a1 < 39 {
			return (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(261768+4*a1))))
		}
	}
	return (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 261920)))
}

//export nox_xxx_spell_4F2E70
func nox_xxx_spell_4F2E70(a1 C.int) C.int {
	// Whether the spell a1 is of the spells (of ids and flags, of 12 bytes, ending in none) at
	// 207108 of a flag, or of the spells 46 to 49, 75 to 114, and 122 to 125.
	found := false
	for off := uintptr(207108); memmap.Uint32(0x587000, off) != 0; off += 12 {
		if memmap.Uint32(0x587000, off) == uint32(a1) && memmap.Uint32(0x587000, off+4) != 0 {
			found = true
			break
		}
	}
	switch a1 {
	case 46, 47, 48, 49, 122, 123, 124, 125:
		found = true
	}
	return C.int(bool2int(a1 >= 75 && a1 <= 114 || found))
}

//export sub_495FC0
func sub_495FC0(a1 unsafe.Pointer, a2p *nox_drawable) {
	// Links the effect a1 to the drawable a2 (at 60, and to its effects at 456, of the nexts at 64
	// and the previous at 68), and to the effects at 1203872 (of the nexts at 72 and the previous
	// at 76).
	a2 := unsafe.Pointer(a2p)
	if a1 == nil || a2 == nil {
		return
	}
	(*[20]uint32)(a1)[15] = uint32(uintptr(a2))
	(*[20]uint32)(a1)[18] = memmap.Uint32(0x5D4594, 1203872)
	(*[20]uint32)(a1)[19] = 0
	if h := memmap.Uint32(0x5D4594, 1203872); h != 0 {
		(*[20]uint32)(intPtr(C.int(h)))[19] = uint32(uintptr(a1))
	}
	*memmap.PtrUint32(0x5D4594, 1203872) = uint32(uintptr(a1))
	(*[20]uint32)(a1)[16] = (*[115]uint32)(a2)[114]
	(*[20]uint32)(a1)[17] = 0
	if v := (*[115]uint32)(a2)[114]; v != 0 {
		(*[18]uint32)(intPtr(C.int(v)))[17] = uint32(uintptr(a1))
	}
	(*[115]uint32)(a2)[114] = uint32(uintptr(a1))
}

//export sub_554300
func sub_554300() C.int {
	// The average of the pings (of more than 0) of the players, but the observer.
	var sum, n int32
	for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
		ind := AsPlayerP(unsafe.Pointer(pi)).PlayerInd
		if ind != 31 && sub_554240(int(ind)) > 0 {
			sum += int32(sub_554240(int(ind)))
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return C.int(sum / n)
}

//export sub_554290
func sub_554290() C.uint {
	// The least of the pings (of more than 0) of the players, but the observer.
	low := ^uint32(0)
	n := 0
	for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
		ind := AsPlayerP(unsafe.Pointer(pi)).PlayerInd
		if ind != 31 && sub_554240(int(ind)) > 0 {
			if v := uint32(sub_554240(int(ind))); v < low {
				low = v
			}
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return C.uint(low)
}

//export sub_518770
func sub_518770() C.int {
	// Sets the types of the traps (at 2386972), unless of none.
	for i, name := range []*C.char{
		C.nox_go_str_teleportpentagram_518770(), C.nox_go_str_pressureplate_518770(),
		C.nox_go_str_spike_518770(), C.nox_go_str_periodicspike_518770(),
	} {
		id := nox_xxx_getNameId_4E3AA0(name)
		*memmap.PtrUint32(0x5D4594, uintptr(2386972+4*i)) = uint32(id)
		if id == 0 {
			return 0
		}
	}
	return 1
}

//export sub_425B60
func sub_425B60(lpMem *C.nox_player_team_t, a2 C.int) *C.char {
	// Removes the member of the player a2 of the team, and frees it, and the team, if of no more
	// members.
	for m := sub_425BC0(lpMem); m != nil; m = sub_425BE0(m) {
		if m.player_ind == a2 {
			nox_common_list_remove_425920(unsafe.Pointer(m))
			C.free(unsafe.Pointer(m))
			break
		}
	}
	p := unsafe.Pointer(lpMem)
	head := unsafe.Pointer(&(*struct {
		_    [40]byte
		Head [12]byte
	})(p).Head[0])
	res := (*C.char)(head)
	if (*[12]unsafe.Pointer)(p)[11] == head {
		nox_common_list_remove_425920(p)
		C.free(p)
	}
	return res
}

// copyStr copies the string a1 (of its end) to off.
func copyStr(off uintptr, a1 *C.char) {
	n := int(C.strlen(a1)) + 1
	copy(memmap.Slice(0x5D4594, off), unsafe.Slice((*byte)(unsafe.Pointer(a1)), n))
}

//export sub_4A7BC0
func sub_4A7BC0(a1 *C.char) C.int {
	if a1 == nil {
		return 0
	}
	copyStr(1308324, a1)
	return 1
}

//export sub_4A7C00
func sub_4A7C00(a1 *C.char) C.int {
	if a1 == nil {
		return 0
	}
	copyStr(1308364, a1)
	return 1
}

//export sub_4A7D00
func sub_4A7D00(a1 *C.char) C.int {
	if a1 == nil || C.strlen(a1) > 0x80 {
		return 0
	}
	copyStr(1308192, a1)
	return 1
}

//export sub_4A7B40
func sub_4A7B40(a1 *C.char) C.int {
	// Sets the value (at 1308184) of the name a1, of the names and values (ending in none) at
	// 171856.
	if a1 == nil {
		return 0
	}
	for off := uintptr(171856); ; off += 8 {
		name := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)))
		if name == nil {
			return 1
		}
		if C.nox_strcmpi(name, a1) == 0 {
			*memmap.PtrUint32(0x5D4594, 1308184) = memmap.Uint32(0x587000, off+4)
			return 1
		}
	}
}

//export sub_51A550
func sub_51A550() *C.char {
	// Sets the types of the pairs of names (of 16 bytes, ending in none at 8) at 249896.
	for off := uintptr(249896); ; off += 16 {
		name := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off+8)))
		if name == nil {
			break
		}
		*memmap.PtrUint32(0x587000, off+12) = uint32(nox_xxx_getNameId_4E3AA0(name))
		*memmap.PtrUint32(0x587000, off+4) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)))))
	}
	*memmap.PtrUint32(0x5D4594, 2388664) = 1
	return nil
}

//export sub_51A500
func sub_51A500(a1 C.int) C.int {
	// The second type of the pair of the type of the object a1.
	if memmap.Uint32(0x5D4594, 2388664) == 0 {
		sub_51A550()
	}
	if a1 == 0 || memmap.Uint32(0x587000, 249904) == 0 {
		return 0
	}
	for off := uintptr(249896); ; off += 16 {
		if memmap.Uint32(0x587000, off+4) == uint32((*[3]uint16)(intPtr(a1))[2]) {
			return C.int(memmap.Uint32(0x587000, off+12))
		}
		if memmap.Uint32(0x587000, off+24) == 0 {
			return 0
		}
	}
}
