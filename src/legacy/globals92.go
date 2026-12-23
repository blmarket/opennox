package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions that delete objects of their updates and collides (of their lifetimes, sparks, breaks
// and deaths), by their delete overrides or not, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// deleteDead marks the object as dead (of 0x8000 at 16), and deletes it: by its delete override
// (at 724), if any.
func deleteDead(p unsafe.Pointer) {
	fn := AsObjectP(p).Death
	AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) | 0x8000)
	if fn != nil {
		ccall.CallVoidPtr(fn, p)
	} else {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	}
}

//export nox_xxx_updateLifetime_53B8F0
func nox_xxx_updateLifetime_53B8F0(unit C.int) {
	// Deletes the object past its lifetime (at 0 of its data), from its frame at 128.
	p := intPtr(unit)
	if gameFrame()-AsObjectP(p).Field32 > *(*uint32)(AsObjectP(p).UpdateData) {
		deleteDead(p)
	}
}

//export nox_xxx_collideDie_4E99B0
func nox_xxx_collideDie_4E99B0(unit, a2 C.int) {
	// Deletes the object of a collide with a2 (of the classes 2 or 4), unless of the same team.
	if a2 == 0 || nox_xxx_unitsHaveSameTeam_4EC520((*C.nox_object_t)(intPtr(unit)), (*C.nox_object_t)(intPtr(a2))) != 0 {
		return
	}
	if uint8(AsObjectP(intPtr(a2)).ObjClass)&6 != 0 {
		deleteDead(intPtr(unit))
	}
}

type sparkUpdate92 struct {
	_     uint32
	Count int32
	_     uint32
	Kind  uint32
}

//export nox_xxx_updateSpark_53ADC0
func nox_xxx_updateSpark_53ADC0(a1 C.int) {
	// Counts down the frames of the spark (at 4 of its data), and deletes it at their end. Its
	// value at 112 is 1.0 of the kind 4 (at 12), or else 0.95.
	p := intPtr(a1)
	ud := (*sparkUpdate92)(AsObjectP(p).UpdateData)
	n := ud.Count
	if n <= 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
		return
	}
	ud.Count = n - 1
	if ud.Kind == 4 {
		AsObjectP(p).Float28 = math.Float32frombits(1065353216)
	} else {
		AsObjectP(p).Float28 = math.Float32frombits(1064514355)
	}
}

//export nox_xxx_updateBreakAndRemove_53DC30
func nox_xxx_updateBreakAndRemove_53DC30(a1 *C.uint32_t) {
	// Steps the object through its statuses (at 20) of 2, 4 and 8: of 2 when dead (of 0x8000 at
	// 16), to 4 for 2 seconds (to the frame at 136), and to 8, then deletes it.
	p := unsafe.Pointer(a1)
	obj := (*nox_object_t)(p)
	switch AsObjectP(p).Field5 {
	case 2:
		if uint32(AsObjectP(p).ObjFlags)&0x8000 != 0 {
			nox_xxx_unitUnsetXStatus_4E4780(obj, 2)
			nox_xxx_unitSetXStatus_4E4800(obj, 4)
			AsObjectP(p).Field34 = gameFrame() + 2*gameFPS()
			AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) | 0x40)
		}
	case 4:
		if gameFrame() > AsObjectP(p).Field34 {
			nox_xxx_unitUnsetXStatus_4E4780(obj, 4)
			nox_xxx_unitSetXStatus_4E4800(obj, 8)
		}
	case 8:
		nox_xxx_unitRemoveFromUpdatable_4DA920(obj)
		nox_xxx_delayedDeleteObject_4E5CC0(obj)
	}
}
