package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_816372;
extern uint32_t dword_5d4594_816368;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the pops of the levels of the musics, the loads of the image of the chapters and
// of the animations of the birdies and the shields, and the deletes of the static sprites, ported
// to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_43DBA0
func sub_43DBA0() {
	// Pops the level of the musics (at 816372, of none as unsigned): the depth of the stack of the
	// level below it (at 816076) is the current one, and the music of its top is the next one.
	if C.dword_5d4594_816372 != 0 {
		C.dword_5d4594_816372--
		C.dword_5d4594_816368 = C.uint32_t(memmap.Uint32(0x5D4594, uintptr(816076+4*uint32(C.dword_5d4594_816372))))
		sub_43DAD0()
	}
}

//export sub_450AD0
func sub_450AD0(a1 *C.char) *C.char {
	// The image of the chapters (at 832460): a1, or of none, the image of the beginning of the
	// chapter 8 of the warriors.
	res := unsafe.Pointer(a1)
	if res == nil {
		res = unsafe.Pointer(Nox_xxx_gLoadImg("WarriorChapterBegin8").C())
	}
	// (As a word: the stores of Go pointers see the old values, which can be of no pointers.)
	*memmap.PtrUint32(0x5D4594, 832460) = uint32(uintptr(res))
	return (*C.char)(res)
}

//export sub_473930
func sub_473930() *C.char {
	// The animations of the confused birdies (at 1096456) and of the spherical shields (at
	// 1096460).
	// (As words: the stores of Go pointers see the old values, which can be of no pointers.)
	*memmap.PtrUint32(0x5D4594, 1096456) = uint32(uintptr(Nox_xxx_gLoadAnim("ConfusedBirdies").C()))
	res := Nox_xxx_gLoadAnim("SphericalShieldAnim").C()
	*memmap.PtrUint32(0x5D4594, 1096460) = uint32(uintptr(res))
	return (*C.char)(res)
}

//export nox_xxx_sprite_49C4F0
func nox_xxx_sprite_49C4F0() {
	// Deletes the static sprites (of 96, at 1303924), of any, and empties them.
	for i := uintptr(0); i < 96; i++ {
		p := memmap.PtrPtr(0x5D4594, 1303924+4*i)
		if *p != nil {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable((*nox_drawable)(*p))
			*p = nil
		}
	}
}
