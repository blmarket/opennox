package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that unpause the game (out of fades), copy the names of the client, get and reset
// values, set the types of fists, and delete the undead killers, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

func sub_413900(a1 int32) {
	if nox_video_inFadeTransition_44E0D0() == 0 && memmap.Uint32(0x5D4594, 251740) == 0 {
		sub_413A00(0)
	}
}

func sub_435700(a1 *uint16, a2 int32) *uint16 {
	res := nox_wcscpy((*uint16)(memmap.PtrOff(0x5D4594, 811376)), a1)
	*memmap.PtrUint32(0x5D4594, 811060) = uint32(a2)
	return res
}

func sub_547F10() int32 {
	res := memmap.Uint32(0x5D4594, 2490500)
	*memmap.PtrUint32(0x5D4594, 2490500) = 0
	return int32(res)
}

func sub_551BF0() {
	// Sets the types of the fists and meteors (at 2491792).
	for i, name := range []*int8{
		internCStr("SmallFist"), internCStr("MediumFist"),
		internCStr("LargeFist"), internCStr("Meteor"),
	} {
		*memmap.PtrUint32(0x5D4594, uintptr(2491792+4*i)) = objectTypeIndByIDC(name)
	}
	*memmap.PtrUint32(0x5D4594, 2491808) = 1
}

func nox_xxx_updateUndeadKiller_53E190(a1 int32) {
	// Deletes the undead killer a1 when its spell (at 700) is done (of the flag 1 at 88), or after
	// 70 frames (of its time at 136).
	p := intPtr(a1)
	if sp := *(*unsafe.Pointer)(AsObjectP(p).CollideData); sp != nil && asDurSpell(sp).Flags88&1 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	} else if gameFrame()-AsObjectP(p).Field34 > 70 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	}
}
