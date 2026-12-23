package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the free lists of the audio (their allocations and frees), the frees of the voices,
// and the mixes of the timers of the voices, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export sub_4BD280
func sub_4BD280(a1, a2 C.int) *C.uint32_t {
	// Allocates (zeroed) a free list of a1 entries of a2+4 bytes after its head (of 4 bytes): the
	// head and each entry point to the next entry (at their first 4 bytes), the last to none. Of
	// none if the allocation fails (of the size of 32 bits).
	v2 := int(a2 + 4)
	sz := uint32(int(a1)*v2 + 4)
	result := C.calloc(1, C.size_t(sz))
	if result != nil {
		buf := unsafe.Slice((*byte)(result), sz)
		off := 4
		*(*uint32)(result) = uint32(uintptr(unsafe.Pointer(&buf[off])))
		if a1 != 1 {
			v5 := a1 - 1
			for {
				v5--
				nextOff := off + v2
				*(*uint32)(unsafe.Pointer(&buf[off])) = uint32(uintptr(unsafe.Pointer(&buf[nextOff])))
				off = nextOff
				if v5 == 0 {
					break
				}
			}
		}
		*(*uint32)(unsafe.Pointer(&buf[off])) = 0
	}
	return (*C.uint32_t)(result)
}

//export sub_4BD2D0
func sub_4BD2D0(lpMem unsafe.Pointer) {
	// Frees the free list.
	C.free(lpMem)
}

type audioVoiceVtable188 struct {
	_    [8]byte
	Free unsafe.Pointer // 2, 8
}

var _ = [1]struct{}{}[8-unsafe.Offsetof(audioVoiceVtable188{}.Free)]

//export sub_4BD7A0
func sub_4BD7A0(lpMem *C.nox_audio_voice_t) {
	// Frees the voice, after the function of its driver (at 8 of its table at 172) of it.
	p := unsafe.Pointer(lpMem)
	ccall.CallVoidPtr((*audioVoiceVtable188)(lpMem.field_172).Free, p)
	C.free(p)
}

//export sub_4BD840
func sub_4BD840(a3 *C.nox_audio_voice_t) {
	// Mixes the timers of the voice (at 176, reset): of its timers at 16 (their flags of the
	// updates cleared), at 112 (of none, cleared too) and at 116 (of none), and of the timers of
	// its channel (at 132): at 88, and at 184 (of none).
	v1 := a3.field_132
	v2 := unsafe.Pointer(&a3.field_176[0])
	sub_4864A0(v2)
	sub_486570(v2, unsafe.Pointer(&a3.field_16[0]))
	sub_486620(unsafe.Pointer(&a3.field_16[0]))
	if a3.field_112 != nil {
		sub_486570(v2, a3.field_112)
		sub_486620(a3.field_112)
	}
	if v3 := a3.field_116; v3 != nil {
		sub_486570(v2, v3)
	}
	sub_486570(v2, unsafe.Pointer(&v1.field_88[0]))
	if v1.field_184 != nil {
		sub_486570(v2, v1.field_184)
	}
}
