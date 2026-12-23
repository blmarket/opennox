package legacy

/*
#include "nox_wchar.h"
static char* nox_go_str_smallfist_551BF0() { return "SmallFist"; }
static char* nox_go_str_mediumfist_551BF0() { return "MediumFist"; }
static char* nox_go_str_largefist_551BF0() { return "LargeFist"; }
static char* nox_go_str_meteor_551BF0() { return "Meteor"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that unpause the game (out of fades), copy the names of the client, get and reset
// values, set the types of fists, and delete the undead killers, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_413900
func sub_413900(a1 C.int) {
	if nox_video_inFadeTransition_44E0D0() == 0 && memmap.Uint32(0x5D4594, 251740) == 0 {
		sub_413A00(0)
	}
}

//export sub_435700
func sub_435700(a1 *C.wchar2_t, a2 C.int) *C.wchar2_t {
	res := C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 811376)), a1)
	*memmap.PtrUint32(0x5D4594, 811060) = uint32(a2)
	return res
}

//export sub_547F10
func sub_547F10() C.int {
	res := memmap.Uint32(0x5D4594, 2490500)
	*memmap.PtrUint32(0x5D4594, 2490500) = 0
	return C.int(res)
}

//export sub_551BF0
func sub_551BF0() {
	// Sets the types of the fists and meteors (at 2491792).
	for i, name := range []*C.char{
		C.nox_go_str_smallfist_551BF0(), C.nox_go_str_mediumfist_551BF0(),
		C.nox_go_str_largefist_551BF0(), C.nox_go_str_meteor_551BF0(),
	} {
		*memmap.PtrUint32(0x5D4594, uintptr(2491792+4*i)) = uint32(nox_xxx_getNameId_4E3AA0(name))
	}
	*memmap.PtrUint32(0x5D4594, 2491808) = 1
}

//export nox_xxx_updateUndeadKiller_53E190
func nox_xxx_updateUndeadKiller_53E190(a1 C.int) {
	// Deletes the undead killer a1 when its spell (at 700) is done (of the flag 1 at 88), or after
	// 70 frames (of its time at 136).
	p := intPtr(a1)
	if sp := *(*unsafe.Pointer)(AsObjectP(p).CollideData); sp != nil && asDurSpell(sp).Flags88&1 != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	} else if gameFrame()-AsObjectP(p).Field34 > 70 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	}
}
