package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// Functions that mark the animation frames and the on and off of objects (of their syncs and the
// bits of their updates for players), ported to Go. They keep their C names and signatures, for
// the C code that calls them.

// markUpdates marks the bits bit (of 32 updates for players, at 560) of the object p: all of them,
// for the classes of players, the immobile and persisted ones, or else of the changes of the field
// of the kind kind (of its type). Its result is the end of the updates.
func markUpdates(p unsafe.Pointer, bit uint32, kind uint) *int32 {
	if uint32(AsObjectP(p).ObjClass)&0x20400004 == 0 {
		return sub_4E4500((*nox_object_t)(p), int32(bit), int32(kind), int32(sub_4E4C90((*nox_object_t)(p), kind)))
	}
	for i := 0; i < 32; i++ {
		AsObjectP(p).Field140[i] = AsObjectP(p).Field140[i]&0xFFFFF000 | bit
	}
	return (*int32)(unsafe.Pointer(&AsObjectP(p).Init))
}

func nox_xxx_servMarkObjAnimFrame_4E4880(a1, a2 int32) *int32 {
	// Sets the animation frame (at 132) of the object, and marks it.
	p := intPtr(a1)
	nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p))
	AsObjectP(p).Field33 = uint32(a2)
	return markUpdates(p, 0x10000, 1)
}

func nox_xxx_unitSetOnOff_4E4670(a1, a2 int32) *int32 {
	// Sets the object on (of the bit 0x1000000 at 16) or off, and marks it.
	p := intPtr(a1)
	nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(p))
	if a2 != 0 {
		AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) | 0x1000000)
	} else {
		AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) & 0xFEFFFFFF)
	}
	return markUpdates(p, 0x40000, 4)
}
