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
	p := nativeAlloc[C.nox_waypoint_t]()
	if p != nil {
		p.flags |= 0x1000000
	}
	return p
}

type itemTableEntry181 struct {
	ID    uint32 // 0, 0
	Value uint32 // 1, 4
	_     uint32 // 2, 8
}

var _ = [1]struct{}{}[12-unsafe.Sizeof(itemTableEntry181{})]

// itemTableHas is whether the table (of ids and values, of 12 bytes, up to an id of 0) at off of
// 0x587000 has the id a2 of a value not 0.
func itemTableHas(off uintptr, a2 func() uint32) C.int {
	tbl := unsafe.Slice((*itemTableEntry181)(memmap.PtrOff(0x587000, off)), 1<<16)
	for i := 0; tbl[i].ID != 0; i++ {
		if tbl[i].ID == a2() && tbl[i].Value != 0 {
			return 1
		}
	}
	return 0
}

//export sub_4F2700
func sub_4F2700(a1 C.int) C.int {
	// Whether the item a1 (of its flags at 12, and its data at 736) is of the tables: of the spell
	// of the byte of its data (at 207108, of the flag 1), of the guide of the name of its data (at
	// 207796, of the flag 2), or of an ability of the byte of its data from 1 to 5 (of the flag 4).
	p := intPtr(a1)
	v1 := uint32(AsObjectP(p).ObjSubClass)
	if v1&1 != 0 {
		return itemTableHas(207108, func() uint32 { return uint32(*(*uint8)(AsObjectP(p).UseData.Ptr)) })
	}
	if v1&2 != 0 {
		v5 := uint32(nox_xxx_guide_427010((*C.char)(AsObjectP(p).UseData.Ptr)))
		return itemTableHas(207796, func() uint32 { return v5 })
	}
	if v1&4 == 0 {
		return 0
	}
	if v8 := *(*uint8)(AsObjectP(p).UseData.Ptr); v8 == 0 || v8 >= 6 {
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
	if uint32(v0) >= uint32(len(mapPolygons())) {
		return nil
	}
	poly := &mapPolygons()[v0]
	poly.Scripts = nil
	if nox_common_gameFlags_check_40A5C0(0x200000) {
		scripts := nativeAlloc[C.nox_polygon_scripts_t]()
		if scripts == nil {
			return nil
		}
		scripts.field_0[0], scripts.field_128[0] = 0, 0
		poly.Scripts = unsafe.Pointer(scripts)
	}
	poly.ID = uint32(v0)
	nox_itoa(v0, (*C.char)(unsafe.Pointer(&poly.Name[0])), 10)
	sub_421160(C.int(uintptr(unsafe.Pointer(poly))))
	poly.Active = 1
	return (*C.uchar)(unsafe.Pointer(poly))
}
