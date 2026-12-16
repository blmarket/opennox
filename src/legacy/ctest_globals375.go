package legacy

/*
#include <stdint.h>
#include "noxstring.h"

// The nox printf functions take their arguments as 32-bit stack slots (i386 cdecl): a double takes two.
static int ctest375_sprintf(char* dst, const char* fmt, uint32_t a1, uint32_t a2, uint32_t a3, uint32_t a4,
							uint32_t a5, uint32_t a6) {
	return nox_sprintf(dst, fmt, a1, a2, a3, a4, a5, a6);
}
static int ctest375_swprintf(wchar2_t* dst, const wchar2_t* fmt, uint32_t a1, uint32_t a2, uint32_t a3, uint32_t a4,
							 uint32_t a5, uint32_t a6) {
	return nox_swprintf(dst, fmt, a1, a2, a3, a4, a5, a6);
}
*/
import "C"
import (
	"math"
	"unsafe"
)

// ctest375Slots converts the printf arguments to the 32-bit stack slots they are passed in.
func ctest375Slots(args []any) [6]C.uint32_t {
	var slots [6]C.uint32_t
	n := 0
	for _, a := range args {
		switch v := a.(type) {
		case float64:
			b := math.Float64bits(v)
			slots[n] = C.uint32_t(b)
			slots[n+1] = C.uint32_t(b >> 32)
			n += 2
			continue
		case int:
			slots[n] = C.uint32_t(uint32(int32(v)))
		case int32:
			slots[n] = C.uint32_t(uint32(v))
		case uint32:
			slots[n] = C.uint32_t(v)
		case unsafe.Pointer:
			slots[n] = C.uint32_t(uintptr(v))
		default:
			panic("unsupported argument")
		}
		n++
	}
	return slots
}

// ctest375Sprintf calls nox_sprintf with the format and arguments into dst, and returns its result.
func ctest375Sprintf(dst unsafe.Pointer, format unsafe.Pointer, args ...any) int {
	s := ctest375Slots(args)
	return int(C.ctest375_sprintf((*C.char)(dst), (*C.char)(format), s[0], s[1], s[2], s[3], s[4], s[5]))
}

// ctest375Swprintf calls nox_swprintf with the format and arguments into dst, and returns its result.
func ctest375Swprintf(dst unsafe.Pointer, format unsafe.Pointer, args ...any) int {
	s := ctest375Slots(args)
	return int(C.ctest375_swprintf((*C.wchar2_t)(dst), (*C.wchar2_t)(format), s[0], s[1], s[2], s[3], s[4], s[5]))
}
