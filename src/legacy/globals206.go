package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern uint32_t dword_5d4594_1045428;
extern void* dword_587000_127004;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the voices of the audio: the releases of the voices of the sounds, the takes of the
// voices of the channel of the sounds, the frees and the allocations of the voices, and the starts
// of their samples, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_452410
func sub_452410(a1 C.int) C.int {
	// Releases the voice of the sound a1 (at 176), of the sound as its owner (at 152): stops it of
	// the flag 2 of the sound (at 24), clears its flag 0x10, its owner, its functions at 140 to 148
	// and its timers at 112, and the voice of the sound. The voice (read again after the stop), or
	// the one at 176 of another owner.
	type soundWithVoice struct {
		_     [24]byte
		Flags uint8
		_     [151]byte
		Voice *C.nox_audio_voice_t
	}
	snd := (*soundWithVoice)(intPtr(a1))
	v := snd.Voice
	if v != nil && uint32(a1) == uint32(v.field_152) {
		if snd.Flags&2 != 0 {
			sub_4BDA80(C.int(uintptr(unsafe.Pointer(snd.Voice))))
		}
		sub_4BDB30(C.int(uintptr(unsafe.Pointer(snd.Voice))))
		snd.Voice.field_152 = 0
		snd.Voice.field_148 = nil
		v = snd.Voice
		v.field_140 = nil
		snd.Voice.field_144 = nil
		snd.Voice.field_112 = nil
		snd.Voice = nil
	}
	return C.int(uintptr(unsafe.Pointer(v)))
}

//export sub_452810
func sub_452810(a1 C.int, a2 C.char) *C.int {
	// A voice of the channel of the sounds (at 1045428, of none for none) for the priority a1: of
	// none for a voice busy (of the flags 0x15 at 124) of a higher priority (at 120, signed). Else
	// it stops it, and sets its timers at 116 (to the timers of the sounds, at 127004 of
	// 0x587000), its priority, its loops (at 128: -1 of the flag 1 of a2, or 0) and the volume of
	// its timers (at 16, raw, of 0x4000).
	var v2 *C.int
	if dword_5d4594_1045428 != 0 {
		v3 := sub_487810(C.int(dword_5d4594_1045428), 1)
		v2 = v3
		if v3 != nil {
			v := (*C.nox_audio_voice_t)(unsafe.Pointer(v3))
			if v.field_124&0x15 != 0 && int32(v.field_120) > int32(a1) {
				return nil
			}
			sub_4BDA80(C.int(uintptr(unsafe.Pointer(v))))
			v.field_116 = dword_587000_127004
			v.field_120 = C.uint32_t(a1)
			if a2&1 != 0 {
				v.field_128 = 0xFFFFFFFF
			} else {
				v.field_128 = 0
			}
			sub_486320(unsafe.Pointer(&v.field_16), 0x4000)
		}
	}
	return v2
}

//export sub_4BDA60
func sub_4BDA60(lpMem unsafe.Pointer) {
	// Frees the voice: stops it, removes it from the list of its channel, and frees it.
	sub_4BDA80(C.int(uintptr(lpMem)))
	sub_486E90((*C.nox_audio_voice_t)(lpMem))
	sub_4BD7A0((*C.nox_audio_voice_t)(lpMem))
}

type audioVoiceVtable struct {
	_      unsafe.Pointer
	Init   unsafe.Pointer
	Free   unsafe.Pointer
	Start  unsafe.Pointer
	Stop   unsafe.Pointer
	_      [3]unsafe.Pointer
	Update unsafe.Pointer
	OnEnd  unsafe.Pointer
}

var _ = [1]struct{}{}[8-unsafe.Offsetof(audioVoiceVtable{}.Free)]
var _ = [1]struct{}{}[32-unsafe.Offsetof(audioVoiceVtable{}.Update)]

//export sub_4BD720
func sub_4BD720(a1 *C.nox_audio_channel_t) *C.nox_audio_voice_t {
	// Allocates a voice of the channel a1 (zeroed: the memset of the C code after its calloc is
	// of no change; of none, it crashes, as in C): of its links empty, its flags and loops
	// cleared, its timers at 176 of their inits, reset (sub_4BD7C0), and of the channel (at 132)
	// and its table of the functions of the voices (at 172, of 256 of the channel). Of the
	// function of the table of the channel (read again, at 4) of the voice: of 0, the voice; else
	// it frees it, for none.
	v := nativeAlloc[C.nox_audio_voice_t]()
	sub_425770(unsafe.Pointer(v))
	sub_4BDC00(C.int(uintptr(unsafe.Pointer(&v.field_120))))
	sub_4864A0(unsafe.Pointer(&v.field_176))
	sub_4BD7C0(v)
	v.field_132 = a1
	v.field_172 = a1.field_256
	if ccall.CallIntPtr((*audioVoiceVtable)(a1.field_256).Init, unsafe.Pointer(v)) == 0 {
		return v
	}
	sub_4BD7A0(v)
	return nil
}

//export sub_4BDB40
func sub_4BDB40(a2 C.int) C.int {
	// Starts the sample of the voice: of 0x800F0000 for a voice playing (of the flags 1 or 4 at
	// 124), or of 0x80070000 of no sample (at 288). Else it updates its timers (at 16), mixes them
	// (sub_4BD840), and calls the function of the driver (at 12 of the table at 172) of the voice:
	// of 0, it sets its flag 1 (read again). The result of the function.
	v := (*C.nox_audio_voice_t)(intPtr(a2))
	if byte(v.field_124)&5 != 0 {
		return -2146500608
	}
	if v.field_288 == nil {
		return -2147024896
	}
	sub_486520(unsafe.Pointer(&v.field_16))
	sub_4BD840(v)
	result := C.int(ccall.CallIntInt((*audioVoiceVtable)(v.field_172).Start, int(a2)))
	if result == 0 {
		v.field_124 |= 1
	}
	return result
}
