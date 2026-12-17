package legacy

/*
#include <string.h>
static char* nox_go_str_pixie_4E81D0() { return "Pixie"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of objects (their players, owners, pixies, and flags of players), and of tables of
// names and values, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_4E80C0
func sub_4E80C0(a1 C.char) C.int {
	// Clears the bit of the player a1 (at 140 and 144) of the objects of the server.
	p := nox_server_getFirstObject_4DA790()
	// (x86 shifts by the count modulo 32.)
	mask := ^(uint32(1) << (uint32(a1) & 31))
	for ; p != nil; p = nox_server_getNextObject_4DA7A0(p) {
		o := unsafe.Pointer(p)
		stU32(o, 144, ldU32(o, 144)&mask)
		stU32(o, 140, ldU32(o, 140)&mask)
	}
	return 0
}

//export sub_4E81D0
func sub_4E81D0(a1p *nox_object_t) C.int {
	// Resets the pixie (at 4 of its data).
	res := C.int(memmap.Uint32(0x5D4594, 1567728))
	if res == 0 {
		res = C.int(nox_xxx_getNameId_4E3AA0(C.nox_go_str_pixie_4E81D0()))
		*memmap.PtrUint32(0x5D4594, 1567728) = uint32(res)
	}
	p := unsafe.Pointer(a1p)
	if p == nil || C.int(ldU16(p, 4)) != res {
		return res
	}
	ud := ldPtr(p, 748)
	stU32(ud, 4, 0)
	return C.int(uintptr(ud))
}

//export sub_4E7540
func sub_4E7540(a1, a2 *nox_object_t) {
	// Sets the player of the unit a1 (at 3604 of the player of the unit a2), with the frame.
	p1, p2 := unsafe.Pointer(a1), unsafe.Pointer(a2)
	if p1 == nil || p2 == nil || ldU8(p1, 8)&4 == 0 || ldU8(p2, 8)&4 == 0 || p1 == p2 {
		return
	}
	pi := unitPlayerInfo(p2)
	stU32(pi, 3604, uint32(ldU8(unitPlayerInfo(p1), 2064)))
	stU32(pi, 3608, gameFrame())
	stU32(pi, 3600, 1)
}

//export sub_4EB9B0
func sub_4EB9B0(a1, a2 C.int) C.int {
	// Sets the player of the owners of a2 (and its team) in the data of a1, or none.
	ud := ldPtr(intPtr(a1), 748)
	res := a2
	if a2 != 0 {
		res = C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(a2))))))
		if res != 0 && ldU8(intPtr(res), 8)&4 != 0 {
			stU32(ud, 0, uint32(res))
			stU32(ud, 4, uint32(ldU8(intPtr(res), 52)))
			stU32(ud, 16, gameFrame())
			return res
		}
	}
	stU32(ud, 0, 0)
	stU32(ud, 4, 0)
	return res
}

// tableHas is whether the table (of 12 bytes, of ids at 0, ending in 0) at off (of 0x587000) has
// the id a1 of a value at 4.
func tableHas(off uintptr, a1 C.int) bool {
	tbl := (*[1 << 16][3]uint32)(memmap.PtrOff(0x587000, off))
	for i := 0; tbl[i][0] != 0; i++ {
		if tbl[i][0] == uint32(a1) && tbl[i][1] != 0 {
			return true
		}
	}
	return false
}

//export sub_4F2530
func sub_4F2530(a1 C.int) C.int {
	return C.int(bool2int(tableHas(207796, a1) && a1 != 0))
}

//export sub_4F24E0
func sub_4F24E0(a1 C.int) C.int {
	if !tableHas(207108, a1) {
		return 0
	}
	return C.int(bool2int(a1 != 0 && a1 != 34 && a1 != 27 && a1 != 9 && a1 != 41))
}

//export sub_4ECC00
func sub_4ECC00(a1 **C.char) C.int {
	// The value of the name *a1 in the table (of names and values) at 205224, or 0.
	if a1 == nil {
		return 0
	}
	type nameVal4ECC00 struct {
		Name *C.char
		Val  C.int
	}
	tbl := (*[1 << 16]nameVal4ECC00)(memmap.PtrOff(0x587000, 205224))
	for i := 0; tbl[i].Name != nil; i++ {
		if C.strcmp(*a1, tbl[i].Name) == 0 {
			return tbl[i].Val
		}
	}
	return 0
}

//export sub_4ECBD0
func sub_4ECBD0(a1 C.int) C.int {
	p := intPtr(a1)
	if ldU32(p, 8)&0x10000000 == 0 {
		return 0
	}
	return sub_4ECC00((**C.char)(ldPtr(ldPtr(p, 692), 4)))
}
