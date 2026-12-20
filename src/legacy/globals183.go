package legacy

/*
#include "defs.h"
int sub_4BD8C0(int a1);
int sub_4BD940(int a1);
int sub_4BD9B0(nox_audio_voice_t* a2);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the voices of the audio: their resets, their callbacks of the next buffers, of the
// ends and of the stops of their samples, and their stops, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export sub_4BD7C0
func sub_4BD7C0(a1 *C.nox_audio_voice_t) *C.uint32_t {
	// Resets the voice: its callbacks of the next buffers, the ends and the stops of its samples
	// (at 276, 280 and 284), none of its own (at 136 to 144) and of no owner (at 152), its
	// priority, flags and loops (at 120 to 128), its timers (at 16, of the timers of the voices at
	// 1193340, and of none at 112), and its sample (at 288). Of the result of the init of its timers.
	a1.field_276 = unsafe.Pointer(C.sub_4BD8C0)
	a1.field_280 = unsafe.Pointer(C.sub_4BD940)
	a1.field_284 = unsafe.Pointer(C.sub_4BD9B0)
	a1.field_136 = nil
	a1.field_140 = nil
	a1.field_144 = nil
	a1.field_152 = 0
	a1.field_12 = 1
	sub_4BDC00(C.int(uintptr(unsafe.Pointer(&a1.field_120))))
	a1.field_120 = 0
	a1.field_116 = u32Ptr(memmap.Uint32(0x5D4594, 1193340))
	a1.field_112 = nil
	result := sub_4864A0(unsafe.Pointer(&a1.field_16[0]))
	a1.field_288 = nil
	return (*C.uint32_t)(result)
}

//export sub_4BD8C0
func sub_4BD8C0(a1 C.int) C.int {
	// The callback of the next buffer of the voice: of its function (at 136, of its result, and of
	// no buffer for one not 0), or of the next buffer of its list (at 292) to its data (at 296) and
	// sizes (at 300 and 304), or of none (of the size 0).
	type voiceBufferNode struct {
		_    [12]byte
		Data uint32
		Size uint32
	}
	v := (*C.nox_audio_voice_t)(intPtr(a1))
	if v1 := v.field_136; v1 != nil {
		if result := C.int(ccall.CallIntInt(v1, int(a1))); result != 0 {
			v.field_300 = 0
			v.field_304 = 0
			v.field_296 = 0
			return result
		}
	} else {
		if v.field_292 != 0 {
			v3 := (*voiceBufferNode)(unsafe.Pointer(nox_common_list_getNext_425940((*C.nox_list_item_t)(u32Ptr(uint32(v.field_292))))))
			v.field_292 = C.uint32_t(uintptr(unsafe.Pointer(v3)))
			if v3 != nil {
				v.field_296 = C.uint32_t(v3.Data)
				v4 := C.uint32_t(v3.Size)
				v.field_300 = v4
				v.field_304 = v4
				return 0
			}
		}
		v.field_300 = 0
	}
	return 0
}

//export sub_4BD940
func sub_4BD940(a1 C.int) C.int {
	// The callback of the end of the sample of the voice: of its loops left (at 128, counted down
	// but -1), restarts its sample (at 288), or ends it; then calls its function (at 140), and the
	// function of the driver (at 36 of the table at 172) of a sample.
	v := (*C.nox_audio_voice_t)(intPtr(a1))
	if loop := v.field_128; loop != 0 {
		if int32(loop) != -1 {
			v.field_128 = loop - 1
		}
		sub_4BDB90(v, v.field_288)
	} else {
		sub_4BDB90(v, nil)
	}
	if v1 := v.field_140; v1 != nil {
		ccall.CallVoidInt(v1, int(a1))
	}
	if v.field_288 != nil {
		ccall.CallVoidInt((*audioVoiceVtable)(v.field_172).OnEnd, int(a1))
	}
	return 0
}

//export sub_4BD9B0
func sub_4BD9B0(a2 *C.nox_audio_voice_t) C.int {
	// The callback of the stop of the sample of the voice: clears its sample (at 288), its flags 1
	// and 4 (at 124), its loops (at 128) and its timers (at 16), and calls its function (at 144),
	// of its result (or 0).
	a2.field_288 = nil
	a2.field_124 &^= 5
	a2.field_128 = 0
	sub_4864A0(unsafe.Pointer(&a2.field_16[0]))
	if v2 := a2.field_144; v2 != nil {
		return C.int(ccall.CallIntPtr(v2, unsafe.Pointer(a2)))
	}
	return 0
}

//export sub_4BDA80
func sub_4BDA80(a1 C.int) C.int {
	// Stops the voice: of a sample played (of the flags 1 or 4 at 124), by the function of the
	// driver (at 16 of the table at 172); calls its function (at 148), of its result (or 0), and
	// clears its sample (at 288).
	v := (*C.nox_audio_voice_t)(intPtr(a1))
	var result C.int
	if byte(v.field_124)&5 != 0 {
		ccall.CallVoidInt((*audioVoiceVtable)(v.field_172).Stop, int(a1))
	}
	if fn := v.field_148; fn != nil {
		result = C.int(ccall.CallIntInt(fn, int(a1)))
	}
	v.field_288 = nil
	return result
}
