package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern uint32_t dword_5d4594_2516328;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the protections of the items, the checks of the items of the tables of the spells,
// the guides and the abilities, and the new polygons and waypoints, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

// protectItem sets the value of the protection a1 (of an id of the minimum, signed, or none) to
// the checksum of the item (xored with its old value), and the sum (at 2516328) of its new value.
// It is the new sum, or a1 of none.
func protectItem(a1 C.int, item *nox_object_t) C.int {
	if a1 < 657757279 {
		return a1
	}
	p := sub_56F590(a1)
	if p == nil {
		nullsub_31(1)
		return a1
	}
	C.dword_5d4594_2516328 ^= p.value
	v5 := C.uint32_t(sub_56FB60(item)) ^ p.value
	p.value = v5
	res := v5 ^ C.dword_5d4594_2516328
	C.dword_5d4594_2516328 ^= v5
	return C.int(res)
}

//export nox_xxx_protect_56FBF0
func nox_xxx_protect_56FBF0(a1 C.int, item *nox_object_t) C.int {
	// The protection of the item picked up (see protectItem).
	return protectItem(a1, item)
}

//export nox_xxx_protect_56FC50
func nox_xxx_protect_56FC50(a1 C.int, object *nox_object_t) C.int {
	// The protection of the item dropped (see protectItem).
	return protectItem(a1, object)
}

//export sub_579E70
func sub_579E70() *C.nox_waypoint_t {
	// A new waypoint (of the flag 0x1000000), or nil.
	p := (*C.nox_waypoint_t)(C.calloc(1, C.sizeof_nox_waypoint_t))
	if p != nil {
		p.flags |= 0x1000000
	}
	return p
}

// itemTableHas is whether the table (of ids and values, of 12 bytes, up to an id of 0) at off of
// 0x587000 has the id a2 of a value not 0.
func itemTableHas(off uintptr, a2 func() uint32) C.int {
	v := memmap.Uint32(0x587000, off)
	if v == 0 {
		return 0
	}
	for i := memmap.PtrOff(0x587000, off); v != a2() || ldU32(i, 4) == 0; i = unsafe.Add(i, 12) {
		v = ldU32(i, 12)
		if v == 0 {
			return 0
		}
	}
	return 1
}

//export sub_4F2700
func sub_4F2700(a1 C.int) C.int {
	// Whether the item a1 (of its flags at 12, and its data at 736) is of the tables: of the spell
	// of the byte of its data (at 207108, of the flag 1), of the guide of the name of its data (at
	// 207796, of the flag 2), or of an ability of the byte of its data from 1 to 5 (of the flag 4).
	p := intPtr(a1)
	v1 := ldU32(p, 12)
	if v1&1 != 0 {
		return itemTableHas(207108, func() uint32 { return uint32(ldU8(ldPtr(p, 736), 0)) })
	}
	if v1&2 != 0 {
		v5 := uint32(nox_xxx_guide_427010((*C.char)(ldPtr(p, 736))))
		return itemTableHas(207796, func() uint32 { return v5 })
	}
	if v1&4 == 0 {
		return 0
	}
	if v8 := ldU8(ldPtr(p, 736), 0); v8 == 0 || v8 >= 6 {
		return 0
	}
	return 1
}

//export sub_421230
func sub_421230() *C.uchar {
	// A new polygon (of the first free slot of 140 bytes at 552228, or a new one), of its index
	// (at 80), the name (at 4, of the index before it), its use (at 84), and the names of its
	// scripts (at 0, of the flag 0x200000 of the game). (The C code frees the slot of a failed
	// calloc.)
	v0 := sub_421130()
	v1 := memmap.PtrOff(0x5D4594, uintptr(552228+140*v0))
	stU32(v1, 0, 0)
	if nox_common_gameFlags_check_40A5C0(0x200000) {
		v2 := (*C.nox_polygon_scripts_t)(C.calloc(1, C.sizeof_nox_polygon_scripts_t))
		stU32(v1, 0, uint32(uintptr(unsafe.Pointer(v2))))
		if v2 == nil {
			C.free(v1)
			return nil
		}
		v2.field_0[0] = 0
		(*C.nox_polygon_scripts_t)(ldPtr(v1, 0)).field_128[0] = 0
	}
	stU32(v1, 80, uint32(v0))
	nox_itoa(v0, (*C.char)(unsafe.Add(v1, 4)), 10)
	sub_421160(C.int(uintptr(v1)))
	stU32(v1, 84, 1)
	return (*C.uchar)(memmap.PtrOff(0x5D4594, uintptr(552228+140*v0)))
}
