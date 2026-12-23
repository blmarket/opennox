package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"bytes"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of GAME1_2.c, client__gui__window.c and GAME1_3.c, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_428170
func sub_428170(a1 unsafe.Pointer, a2 *C.int4) C.int {
	// The bounds of the two points, in the map. A field (uint32_t) and a local (int) are compared
	// unsigned, as in C.
	a := (*mapCorners)(unsafe.Pointer(a1))
	if v2 := a[0].Y; v2 >= a[3].Y {
		a2.field_C = C.int(v2)
		a2.field_4 = C.int(a[3].Y)
	} else {
		a2.field_4 = C.int(v2)
		a2.field_C = C.int(a[3].Y)
	}
	if v3 := a[1].X; v3 >= a[2].X {
		a2.field_8 = C.int(v3)
		a2.field_0 = C.int(a[2].X)
	} else {
		a2.field_0 = C.int(v3)
		a2.field_8 = C.int(a[2].X)
	}
	if a2.field_0 < 0 {
		a2.field_0 = 0
	}
	if a2.field_4 < 0 {
		a2.field_4 = 0
	}
	if a2.field_8 >= 5888 {
		a2.field_8 = 5887
	}
	if a2.field_C >= 5888 {
		a2.field_C = 5887
	}
	return 0
}

//export nox_xxx_pointInRect_4281F0
func nox_xxx_pointInRect_4281F0(a1 *C.int2, a2 *C.int4) C.int {
	return C.int(bool2int(a1.field_0 >= a2.field_0 && a1.field_0 <= a2.field_8 &&
		a1.field_4 >= a2.field_4 && a1.field_4 <= a2.field_C))
}

//export sub_42A970
func sub_42A970(a1, a2 *C.uint8_t, a3 *C.int) C.int {
	// Compresses *a3 bytes of a1 to a2 with runs: an escape (the first byte not used, or the least
	// used), and then the runs of more than 3 as (escape, length, byte), and the others as their
	// bytes (with the escape twice). The length of a run is in a byte, as in C, and a byte is
	// compared with the byte of the run (a char) as an int: the bytes from 0x80 have no runs.
	in, out := unsafe.Pointer(a1), unsafe.Pointer(a2)
	input := unsafe.Slice((*byte)(in), max(0, int(*a3)))
	var counts [256]int32
	for i := 0; i < int(*a3); i++ {
		counts[input[i]]++
	}
	minCnt, esc := counts[0], uint8(0)
	i := 0
	for ; i < 256 && counts[i] != 0; i++ {
		if counts[i] < minCnt {
			minCnt, esc = counts[i], uint8(i)
		}
	}
	if i < 256 {
		esc = uint8(i)
	}
	*(*uint8)(out) = esc

	res := 1
	if *a3 < 1 {
		*a3 = 1
		return 1
	}
	b := int8(input[0])
	put := func(v uint8) {
		unsafe.Slice((*uint8)(out), res+1)[res] = v
		res++
	}
	run, prev := int8(1), uint8(1)
	for j := 1; ; {
		if j >= int(*a3) || int32(input[j]) != int32(b) {
			if uint8(run) <= 3 {
				for k := int(prev); k > 0; k-- {
					if uint8(b) == esc {
						put(uint8(b))
					}
					put(uint8(b))
				}
			} else {
				put(esc)
				put(uint8(run))
				put(uint8(b))
			}
			run = 1
			if j < len(input) {
				b = int8(input[j])
			}
		} else {
			run++
		}
		j++
		prev = uint8(run)
		if j > int(*a3) {
			break
		}
	}
	*a3 = C.int(res)
	return C.int(res)
}

type paletteRGBGame12 struct{ R, G, B byte }
type paletteRGBXGame12 struct{ R, G, B, X byte }

//export sub_435120
func sub_435120(a1, a2 unsafe.Pointer) {
	// RGB to RGBX (with 4) of 256 colors.
	dst := unsafe.Slice((*paletteRGBXGame12)(a1), 256)
	src := unsafe.Slice((*paletteRGBGame12)(a2), 256)
	for i, c := range src {
		dst[i] = paletteRGBXGame12{c.R, c.G, c.B, 4}
	}
}

//export sub_435150
func sub_435150(a1 *C.uint8_t, a2 *C.char) {
	// RGBX to RGB of 256 colors.
	dst := unsafe.Slice((*paletteRGBGame12)(unsafe.Pointer(a1)), 256)
	src := unsafe.Slice((*paletteRGBXGame12)(unsafe.Pointer(a2)), 256)
	for i, c := range src {
		dst[i] = paletteRGBGame12{c.R, c.G, c.B}
	}
}

//export nox_client_drawable_testBuff_4356C0
func nox_client_drawable_testBuff_4356C0(dr *C.nox_drawable, a2 C.char) C.bool {
	if dr == nil {
		return false
	}
	// The C code shifts by a2, which x86 takes modulo 32.
	return C.bool((uint32(1)<<(uint32(a2)&31))&AsDrawableP(unsafe.Pointer(dr)).Buffs != 0)
}

// cstrstr is strstr of C, for a Go string to find.
func cstrstr(s unsafe.Pointer, sub string) unsafe.Pointer {
	n := alloc.StrLen((*byte)(s))
	b := unsafe.Slice((*byte)(s), n+1)
	if i := strings.Index(unsafe.String(&b[0], n), sub); i >= 0 {
		return unsafe.Pointer(&b[i])
	}
	return nil
}

//export sub_439CC0
func sub_439CC0(a1 C.int, a2 *C.char) *C.char {
	// The name of the player of a game name: up to "'s_game". As in C, with no checks that it is
	// there.
	s := unsafe.Pointer(&(*struct {
		_    [52]byte
		Name [1]byte
	})(intPtr(a1)).Name[0])
	n := uintptr(cstrstr(s, "'s_game")) - uintptr(s)
	dst := unsafe.Pointer(a2)
	output := unsafe.Slice((*byte)(dst), n+1)
	copy(output, unsafe.Slice((*byte)(s), n))
	output[n] = 0
	return a2
}

//export nox_window_get_size
func nox_window_get_size(win *C.nox_window, outW, outH *C.int) C.int {
	if win == nil {
		*outW = 0
		*outH = 0
		return -2
	}
	*outW = win.width
	*outH = win.height
	return 0
}

//export nox_xxx_wnd_46AD60
func nox_xxx_wnd_46AD60(a1, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	res := uint32(AsWindowP(intPtr(a1)).Flags)
	AsWindowP(intPtr(a1)).Flags = gui.StatusFlags(uint32(a2) | res)
	return C.int(res)
}

//export nox_xxx_wndClearFlag_46AD80
func nox_xxx_wndClearFlag_46AD80(a1, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	res := uint32(AsWindowP(intPtr(a1)).Flags)
	AsWindowP(intPtr(a1)).Flags = gui.StatusFlags(res &^ uint32(a2))
	return C.int(res)
}

//export nox_xxx_wndGetFlags_46ADA0
func nox_xxx_wndGetFlags_46ADA0(a1 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	return C.int(uint32(AsWindowP(intPtr(a1)).Flags))
}

//export nox_xxx_wnd_46B280
func nox_xxx_wnd_46B280(a1, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	dst := (*uint32)(unsafe.Pointer(&AsWindowP(intPtr(a1)).DrawData().Window))
	if a2 != 0 {
		*dst = uint32(a2)
	} else {
		*dst = uint32(a1)
	}
	return 0
}

//export sub_43F0E0
func sub_43F0E0(a1 *C.uint32_t) C.int {
	a := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 5)
	switch a[1] {
	case 0:
		if a[3] == 2 {
			return C.int(bool2int(a[4] == 2) + 2)
		}
		return C.int(bool2int(a[4] == 2))
	case 2:
		if a[3] != 2 {
			return 5
		}
		return 7
	}
	return 0
}

//export sub_4466F0
func sub_4466F0(a1 *C.char, a2 *C.uint8_t) *C.char {
	// Copies the line at a1 to a2, and returns the next one, or nil at the end.
	srcPtr := (*byte)(unsafe.Pointer(a1))
	n := alloc.StrLen(srcPtr)
	src := unsafe.Slice(srcPtr, n+1)
	if n == 0 {
		*a2 = 0
		return nil
	}
	i := bytes.IndexAny(src[:n], "\r\n")
	if i < 0 {
		i = n
	}
	c := src[i]
	dst := unsafe.Slice((*byte)(unsafe.Pointer(a2)), i+1)
	copy(dst, src[:i])
	dst[i] = 0
	switch c {
	case '\n':
		return (*C.char)(unsafe.Pointer(&src[i+1]))
	case '\r':
		next := i + 1
		if src[next] == '\n' {
			next++
		}
		return (*C.char)(unsafe.Pointer(&src[next]))
	default:
		return nil
	}
}
