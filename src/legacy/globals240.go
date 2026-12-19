package legacy

/*
#include <stdlib.h>
#include "defs.h"
int sub_4873C0(int a3);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the allocations of the channels of the audio (of their drivers), of the removals of
// the channels of their list with their frees, and of the frees of all the drivers of the audio,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_487680
func sub_487680(lpMem unsafe.Pointer) {
	// Removes the channel from its list (of the lock count of the audio, sub_4876A0), then frees it
	// (sub_4872C0).
	sub_4876A0((**C.uint32_t)(lpMem))
	sub_4872C0((*C.nox_audio_channel_t)(lpMem))
}

//export sub_4870A0
func sub_4870A0() {
	// Frees all the drivers of the audio (sub_487070), taking the next driver before each free.
	var cur *C.int
	v1 := sub_4870E0((*C.int)(unsafe.Pointer(&cur)))
	for v1 != nil {
		v2 := sub_487100(&cur)
		sub_487070(unsafe.Pointer(v1))
		v1 = v2
	}
}

//export sub_4871C0
func sub_4871C0(a1 *C.nox_audio_driver_t, a2 C.int, a3 unsafe.Pointer) *C.nox_audio_channel_t {
	// Allocates the channel a2 of the driver a1, of the definition of the driver (at 12, read
	// before the slot of the channel is set): of its links empty, its driver (at 20) and its index
	// (at 24), counted by the driver (at 16) and set to its slot (at 24, of the index signed), the
	// table of the functions of its voices (at 256, of the one at 36 of the definition), its list of
	// the voices empty (at 200), its timers (at 88) of their inits, its update function sub_4873C0
	// (at 216) of the interval 33 (at 224), and its format (at 60) of a3, if any. The memset of the
	// C code after its calloc, its stores of zeros and its calls of nullsub_10 make no change (of
	// no memory, it crashes, as in C). Then of the init function of the definition (at 28) of the
	// channel: of 0, the channel; else it frees it (sub_4872C0), for nil.
	d := unsafe.Pointer(a1)
	def := (*[4]unsafe.Pointer)(d)[3]
	v4 := nativeAlloc[C.nox_audio_channel_t]()
	p := unsafe.Pointer(v4)
	sub_425770(p)
	(*[7]uint32)(p)[6] = uint32(a2)
	(*[6]uint32)(p)[5] = uint32(uintptr(d))
	(*[5]uint32)(d)[4] = (*[5]uint32)(d)[4] + 1

	*audioChannelSlot(a1, int(a2)) = v4
	(*[65]uint32)(p)[64] = (*[10]uint32)(def)[9]
	ch := (*AudioChannel)(p)
	nox_common_list_clear_425760((*C.nox_list_item_t)(unsafe.Pointer(&ch.field_200)))
	sub_4864A0(unsafe.Pointer(&ch.field_88))
	(*[57]uint32)(p)[56] = 33
	(*[55]uint32)(p)[54] = uint32(uintptr(unsafe.Pointer(C.sub_4873C0)))
	if a3 != nil {
		sub_487590(v4, a3)
	}
	if ccall.CallIntPtr((*[8]unsafe.Pointer)(def)[7], p) == 0 {
		return v4
	}
	sub_4872C0(v4)
	return nil
}
