package legacy

/*
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that save and load the names of the client, find the teams (of colors, and of ids of
// players), find the guides and charmable creatures (in tables), and set the values of players
// (for 0x2000), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

// nameBytes are the offsets of the bytes of the name at 60364 (at 104, 105, 106 and 130 of the
// saved names).
var nameBytes = [...][2]uintptr{{104, 60464}, {105, 60465}, {106, 60466}, {130, 60490}}

//export sub_421160
func sub_421160(a1 C.int) C.int {
	// Saves the name (at 60364, and its values) to a1.
	p := intPtr(a1)
	C.strcpy((*C.char)(unsafe.Add(p, 4)), (*C.char)(memmap.PtrOff(0x587000, 60364)))
	for _, b := range nameBytes {
		stU8(p, int(b[0]), memmap.Uint8(0x587000, b[1]))
	}
	stU32(p, 132, 0)
	stU32(p, 136, 0)
	return 0
}

//export sub_4211D0
func sub_4211D0(a1 C.int) C.int {
	// Loads the name (at 60364, and its values) of a1.
	p := intPtr(a1)
	C.strcpy((*C.char)(memmap.PtrOff(0x587000, 60364)), (*C.char)(unsafe.Add(p, 4)))
	for _, b := range nameBytes {
		*memmap.PtrUint8(0x587000, b[1]) = ldU8(p, int(b[0]))
	}
	stU32(p, 132, 0)
	stU32(p, 136, 0)
	return 0
}

//export sub_418A80
func sub_418A80(a1 C.int) *C.char {
	// The team of the color a1 (at 56), or nil.
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		if C.int(ldU8(unsafe.Pointer(t), 56)) == a1 {
			return (*C.char)(unsafe.Pointer(t))
		}
	}
	return nil
}

//export sub_421B40
func sub_421B40(a1 *C.uint32_t) C.int {
	// Whether *a1 is of the values (of the count at 588072) at 534820.
	n := int(memmap.Uint16(0x5D4594, 588072))
	for i := 0; i < n; i++ {
		if memmap.Uint32(0x5D4594, uintptr(534820+4*i)) == uint32(*a1) {
			return 1
		}
	}
	return 0
}

//export sub_425A70
func sub_425A70(a1 C.int) *C.nox_player_team_t {
	// The team of players of the id a1, or nil.
	for t := sub_425A50(); t != nil; t = sub_425A60(t) {
		if t.id == a1 {
			return t
		}
	}
	return nil
}

//export sub_425AA0
func sub_425AA0(a1 C.int) C.int {
	return C.int(bool2int(sub_425A70(a1) != nil))
}

//export nox_xxx_guide_427010
func nox_xxx_guide_427010(a1 *C.char) C.int {
	// The index of the guide of the name a1 (of the 41 at 70500), or 0.
	for i := 0; i < 41; i++ {
		if C.strcmp((*C.char)(ldPtr(memmap.PtrOff(0x587000, uintptr(70500+4*i)), 0)), a1) == 0 {
			return C.int(i)
		}
	}
	return 0
}

//export nox_xxx_creatureIsCharmableByTT_4272B0
func nox_xxx_creatureIsCharmableByTT_4272B0(a1 C.int) C.int {
	// The index (from 1) of the creature of the type a1 (of the 40, of 28 bytes, at 740108), or 0.
	for i := 0; i < 40; i++ {
		if v := memmap.Uint32(0x5D4594, uintptr(740108+28*i)); v != 0 && v == uint32(a1) {
			return C.int(i + 1)
		}
	}
	return 0
}

//export nox_xxx_bookGetFirstCreMB_427300
func nox_xxx_bookGetFirstCreMB_427300() C.int {
	// The index (from 1) of the first creature of a type, or 0.
	for i := 0; i < 40; i++ {
		if memmap.Uint32(0x5D4594, uintptr(740108+28*i)) != 0 {
			return C.int(i + 1)
		}
	}
	return 0
}

//export nox_xxx_bookGetNextCre_427320
func nox_xxx_bookGetNextCre_427320(a1 C.int) C.int {
	// The index of the creature of a type next to a1, or 0.
	res := a1 + 1
	if res >= 41 {
		return 0
	}
	for off := uintptr(740080 + 28*res); ; off += 28 {
		if memmap.Uint32(0x5D4594, off) != 0 {
			return res
		}
		res++
		if off+28 >= 741228 {
			return 0
		}
	}
}

// playerValue sets the value a2 at off (of 32 bytes of the players) of the player of the index
// at 4648 of a1 (of none, -1), in a game of 0x2000 but not 4096.
func playerValue(a1 unsafe.Pointer, a2 C.char, off int) C.int {
	if !bool(nox_common_gameFlags_check_40A5C0(0x2000)) {
		return 0
	}
	if bool(nox_common_gameFlags_check_40A5C0(4096)) {
		return 1
	}
	res := int32(ldU32(a1, 4648))
	if res == -1 {
		return -1
	}
	res *= 32
	*memmap.PtrUint8(0x5D4594, uintptr(int32(off)+res)) = uint8(a2)
	return C.int(res)
}

//export sub_425E90
func sub_425E90(a1 unsafe.Pointer, a2 C.char) C.int {
	return playerValue(a1, a2, 600145)
}

//export sub_425ED0
func sub_425ED0(a1 C.int, a2 C.char) C.int {
	return playerValue(intPtr(a1), a2, 600152)
}
