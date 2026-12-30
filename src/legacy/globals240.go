package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/internal/ccall"
)

// Functions of the allocations of the channels of the audio (of their drivers), of the removals of
// the channels of their list with their frees, and of the frees of all the drivers of the audio,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

func sub_487680(lpMem unsafe.Pointer) {
	// Removes the channel from its list (of the lock count of the audio, sub_4876A0), then frees it
	// (sub_4872C0).
	sub_4876A0((**uint32)(lpMem))
	sub_4872C0((*nox_audio_channel_t)(lpMem))
}

func sub_4870A0() {
	// Frees all the drivers of the audio (sub_487070), taking the next driver before each free.
	var cur *int32
	v1 := sub_4870E0((*int32)(unsafe.Pointer(&cur)))
	for v1 != nil {
		v2 := sub_487100(&cur)
		sub_487070(unsafe.Pointer(v1))
		v1 = v2
	}
}

func sub_4871C0(a1 *nox_audio_driver_t, a2 int32, a3 unsafe.Pointer) *nox_audio_channel_t {
	// Allocates the channel a2 of the driver a1, of the definition of the driver (at 12, read
	// before the slot of the channel is set): of its links empty, its driver (at 20) and its index
	// (at 24), counted by the driver (at 16) and set to its slot (at 24, of the index signed), the
	// table of the functions of its voices (at 256, of the one at 36 of the definition), its list of
	// the voices empty (at 200), its timers (at 88) of their inits, its update function sub_4873C0
	// (at 216) of the interval 33 (at 224), and its format (at 60) of a3, if any. The memset of the
	// C code after its calloc, its stores of zeros and its calls of nullsub_10 make no change (of
	// no memory, it crashes, as in C). Then of the init function of the definition (at 28) of the
	// channel: of 0, the channel; else it frees it (sub_4872C0), for nil.
	type audioDriverDef240 struct {
		_           [28]byte
		ChanInit    unsafe.Pointer // 7, 28
		_           [4]byte
		VoiceVtable uint32 // 9, 36
	}
	type audioChanVtable240 struct {
		_           [256]byte
		VoiceVtable uint32 // 64, 256
	}
	def := (*audioDriverDef240)(a1.field_12)
	v4 := nativeAlloc[nox_audio_channel_t]()
	p := unsafe.Pointer(v4)
	sub_425770(p)
	v4.field_24 = uint32(a2)
	v4.field_20 = a1
	a1.field_16++

	// (As a word: signed index can point outside channels[] into non-pointer fields.)
	*(*uintptr)(unsafe.Pointer(audioChannelSlot(a1, int(a2)))) = uintptr(unsafe.Pointer(v4))
	(*audioChanVtable240)(p).VoiceVtable = def.VoiceVtable
	ch := (*AudioChannel)(p)
	nox_common_list_clear_425760((*nox_list_item_t)(unsafe.Pointer(&ch.field_200)))
	sub_4864A0((*interp.TimerGroup)(unsafe.Pointer(&ch.field_88)))
	v4.field_224 = 33
	v4.field_216 = (*[0]byte)(cptr_sub_4873C0)
	if a3 != nil {
		sub_487590(v4, a3)
	}
	if ccall.CallIntPtr(def.ChanInit, p) == 0 {
		return v4
	}
	sub_4872C0(v4)
	return nil
}
