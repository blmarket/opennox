package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/timer"
)

// Functions of GAME2_2.c, and the empty effects of common__object__modifier.c, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export nullsub_22
func nullsub_22() {}

//export nullsub_36
func nullsub_36() {}

//export nullsub_38
func nullsub_38() {}

//export nullsub_39
func nullsub_39() {}

//export nullsub_40
func nullsub_40() {}

//export nullsub_41
func nullsub_41() {}

//export nullsub_42
func nullsub_42() {}

//export nullsub_43
func nullsub_43() {}

//export nullsub_44
func nullsub_44() {}

//export sub_4794D0
func sub_4794D0(a1, a2 C.int) C.int {
	// The same as sub_4C1710.
	return sub_4C1710(a1, a2)
}

//export sub_479D00
func sub_479D00() C.int { return 1 }

//export sub_480220
func sub_480220(a1, a2 *C.uint8_t) *C.uint8_t {
	// RGB565 to RGB.
	rgb := unsafe.Slice((*uint8)(unsafe.Pointer(a1)), 3)
	v := *(*uint16)(unsafe.Pointer(a2))
	rgb[0] = 8 * uint8(v)
	rgb[1] = uint8((v >> 3) & 0xFC)
	rgb[2] = uint8(v>>8) & 0xF8
	return a2
}

//export sub_480250
func sub_480250(a1 *C.uint8_t, a2 *C.uint16_t) *C.uint16_t {
	// RGB to RGB565.
	rgb := unsafe.Slice((*uint8)(unsafe.Pointer(a1)), 3)
	*a2 = C.uint16_t(uint32(rgb[0]>>3) | 8*(uint32(rgb[1]&0xFC)|32*uint32(rgb[2]&0xF8)))
	return a2
}

//export nox_xxx_spriteChangeLightColor_484BE0
func nox_xxx_spriteChangeLightColor_484BE0(a1 *C.uint32_t, a2, a3, a4 C.int) *C.uint32_t {
	type spriteLightColorGame22 struct {
		Flags   uint32
		_       [12]byte
		R, G, B uint32
	}
	l := (*spriteLightColorGame22)(unsafe.Pointer(a1))
	l.R = uint32(a2)
	l.Flags = 2
	l.G = uint32(a3)
	l.B = uint32(a4)
	return a1
}

//export sub_486640
func sub_486640(a1 unsafe.Pointer, a2 C.int) C.int {
	// Unsigned, as in C (int * unsigned).
	return C.int(uint32(a2) * ((*timer.TimerGroup)(a1).Timers[1].Current >> 16) / 100)
}

//export sub_4866D0
func sub_4866D0(a1 *C.uint32_t, a2 C.int) C.int {
	return C.int(uint32(*a1) + 36*uint32(a2))
}

//export sub_487590
func sub_487590(a1 *C.nox_audio_channel_t, a2 unsafe.Pointer) C.int {
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&a1.field_60)), 0x1C), unsafe.Slice((*byte)(a2), 0x1C))
	return C.int(uintptr(unsafe.Pointer(a1)))
}

//export sub_487D00
func sub_487D00(a1 *C.uint32_t) C.int {
	// The size of a sample: unsigned, then shifted as an int.
	f := (*AudioFormat)(unsafe.Pointer(a1))
	res := int32(f.SampleRate * f.Channels * f.BytesPerSample)
	if f.Compression == 1 {
		res >>= 2
	}
	f.BytesPerSecond = uint32(res)
	return C.int(res)
}

//export sub_487D60
func sub_487D60(a1 C.int) C.int {
	(*AudioFormat)(intPtr(a1)).BytesPerSecond = 0
	return a1
}
