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

	"github.com/opennox/libs/object"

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
	p := unsafe.Pointer(a1)
	AsDrawableP(p).AnimInd = uint32(uintptr(unsafe.Pointer(C.sub_4BD8C0)))
	AsDrawableP(p).Flags70Val = uint32(uintptr(unsafe.Pointer(C.sub_4BD940)))
	(*[72]uint32)(p)[71] = uint32(uintptr(unsafe.Pointer(C.sub_4BD9B0)))
	AsDrawableP(p).LightFlags = 0
	AsDrawableP(p).LightIntensity = 0
	AsDrawableP(p).LightIntensityRad = 0
	(*[39]uint32)(p)[38] = 0
	AsDrawableP(p).PosVec.X = int(1)
	sub_4BDC00(C.int(uintptr(unsafe.Pointer(&a1.field_120))))
	AsDrawableP(p).ObjFlags = object.Flags(0)
	AsDrawableP(p).ObjSubClass = object.SubClass(memmap.Uint32(0x5D4594, 1193340))
	AsDrawableP(p).ObjClass = object.Class(0)
	result := sub_4864A0(unsafe.Pointer(&a1.field_16[0]))
	AsDrawableP(p).Field_72 = 0
	return (*C.uint32_t)(result)
}

//export sub_4BD8C0
func sub_4BD8C0(a1 C.int) C.int {
	// The callback of the next buffer of the voice: of its function (at 136, of its result, and of
	// no buffer for one not 0), or of the next buffer of its list (at 292) to its data (at 296) and
	// sizes (at 300 and 304), or of none (of the size 0).
	p := intPtr(a1)
	if v1 := (*[35]unsafe.Pointer)(p)[34]; v1 != nil {
		if result := C.int(ccall.CallIntInt(v1, int(a1))); result != 0 {
			(*[77]uint32)(p)[75] = 0
			(*[77]uint32)(p)[76] = 0
			(*[77]uint32)(p)[74] = 0
			return result
		}
	} else {
		if (*[77]uint32)(p)[73] != 0 {
			v3 := unsafe.Pointer(nox_common_list_getNext_425940((*C.nox_list_item_t)((*[74]unsafe.Pointer)(p)[73])))
			(*[77]uint32)(p)[73] = uint32(uintptr(v3))
			if v3 != nil {
				(*[77]uint32)(p)[74] = (*[5]uint32)(v3)[3]
				v4 := (*[5]uint32)(v3)[4]
				(*[77]uint32)(p)[75] = v4
				(*[77]uint32)(p)[76] = v4
				return 0
			}
		}
		(*[77]uint32)(p)[75] = 0
	}
	return 0
}

//export sub_4BD940
func sub_4BD940(a1 C.int) C.int {
	// The callback of the end of the sample of the voice: of its loops left (at 128, counted down
	// but -1), restarts its sample (at 288), or ends it; then calls its function (at 140), and the
	// function of the driver (at 36 of the table at 172) of a sample.
	p := intPtr(a1)
	if v := (*[33]uint32)(p)[32]; v != 0 {
		if int32(v) != -1 {
			(*[33]uint32)(p)[32] = v - 1
		}
		sub_4BDB90((*C.nox_audio_voice_t)(p), (*C.uint32_t)((*[73]unsafe.Pointer)(p)[72]))
	} else {
		sub_4BDB90((*C.nox_audio_voice_t)(p), nil)
	}
	if v1 := (*[36]unsafe.Pointer)(p)[35]; v1 != nil {
		ccall.CallVoidInt(v1, int(a1))
	}
	if (*[73]uint32)(p)[72] != 0 {
		ccall.CallVoidInt((*[10]unsafe.Pointer)((*[44]unsafe.Pointer)(p)[43])[9], int(a1))
	}
	return 0
}

//export sub_4BD9B0
func sub_4BD9B0(a2 *C.nox_audio_voice_t) C.int {
	// The callback of the stop of the sample of the voice: clears its sample (at 288), its flags 1
	// and 4 (at 124), its loops (at 128) and its timers (at 16), and calls its function (at 144),
	// of its result (or 0).
	p := unsafe.Pointer(a2)
	(*[73]uint32)(p)[72] = 0
	(*[32]uint32)(p)[31] = (*[32]uint32)(p)[31] & 0xFFFFFFFA
	(*[33]uint32)(p)[32] = 0
	sub_4864A0(unsafe.Pointer(&a2.field_16[0]))
	if v2 := (*[37]unsafe.Pointer)(p)[36]; v2 != nil {
		return C.int(ccall.CallIntPtr(v2, p))
	}
	return 0
}

//export sub_4BDA80
func sub_4BDA80(a1 C.int) C.int {
	// Stops the voice: of a sample played (of the flags 1 or 4 at 124), by the function of the
	// driver (at 16 of the table at 172); calls its function (at 148), of its result (or 0), and
	// clears its sample (at 288).
	p := intPtr(a1)
	var result C.int
	if (*[125]uint8)(p)[124]&5 != 0 {
		ccall.CallVoidInt((*[5]unsafe.Pointer)((*[44]unsafe.Pointer)(p)[43])[4], int(a1))
	}
	if v := (*[44]unsafe.Pointer)(p)[37]; v != nil {
		result = C.int(ccall.CallIntInt(v, int(a1)))
	}
	(*[73]uint32)(p)[72] = 0
	return result
}
