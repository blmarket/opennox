package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern nox_render_data_t* nox_draw_curDrawData_3799572;
void sub_533EB0(int a1, int a2);
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the scans of the data of the updates of the pushes, the removes of the files of the
// maps, the sets of the rectangles of the clips of the draws, and the tests of the missiles of the
// blocks of the shields of the monsters, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

// isScanSpace is whether c is a space of the C locale (of isspace).
func isScanSpace(c int) bool {
	return c == ' ' || c >= '\t' && c <= '\r'
}

// scanLower is c in lower case, of the C locale (of tolower).
func scanLower(c int) int {
	if c >= 'A' && c <= 'Z' {
		return c - 'A' + 'a'
	}
	return c
}

// isScanDigit is whether c is a decimal digit, or a hex one for hex.
func isScanDigit(c int, hex bool) bool {
	return c >= '0' && c <= '9' || hex && scanLower(c) >= 'a' && scanLower(c) <= 'f'
}

// scanFloat scans a number of the text at s as "%f" of sscanf (of glibc): of its value, of the rest
// of s, or not. It reads the bytes of a number as glibc does (past the spaces before it): of a
// sign, of nan (of nan(...) of the letters, digits and underscores), of inf and infinity (or
// none past a part of it), and of the digits (of hex ones past 0x), a dot, and an exponent (e, or
// p of hex, of a sign) of digits, of none of no digits (of the digits of the exponent past it);
// it converts them by strtof.
func scanFloat(s unsafe.Pointer) (C.float, unsafe.Pointer, bool) {
	src := unsafe.Slice((*byte)(s), cstrlen(s)+1)
	i := 0
	for isScanSpace(int(src[i])) {
		i++
	}
	// (The next byte, or -1 of the end, of glibc's EOF.)
	next := func() int {
		c := int(src[i])
		if c == 0 {
			return -1
		}
		i++
		return c
	}
	var buf []byte
	c := next()
	if c == '-' || c == '+' {
		buf = append(buf, byte(c))
		c = next()
	}
	// (The bytes of c and of the letters of w after it.)
	word := func(w string) bool {
		for j := 0; j < len(w); j++ {
			buf = append(buf, byte(c))
			if c = next(); scanLower(c) != int(w[j]) {
				return false
			}
		}
		buf = append(buf, byte(c))
		return true
	}
	switch scanLower(c) {
	case 'n':
		if !word("an") {
			return 0, nil, false
		}
		if c = next(); c == '(' {
			buf = append(buf, '(')
			for c != ')' {
				c = next()
				if !(isScanDigit(c, false) || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_' || c == ')') {
					return 0, nil, false
				}
				buf = append(buf, byte(c))
			}
		} else if c >= 0 {
			i--
		}
	case 'i':
		if !word("nf") {
			return 0, nil, false
		}
		if c = next(); scanLower(c) == 'i' {
			if !word("nity") {
				return 0, nil, false
			}
		} else if c >= 0 {
			i--
		}
	default:
		exp, hex, digit, dot, e := 'e', false, false, false, false
		if c == '0' {
			buf = append(buf, '0')
			if c = next(); scanLower(c) == 'x' {
				buf = append(buf, byte(c))
				exp, hex = 'p', true
				c = next()
			} else {
				digit = true
			}
		}
		for ; ; c = next() {
			if isScanDigit(c, hex && !e) {
				buf = append(buf, byte(c))
				digit = true
			} else if e && int(buf[len(buf)-1]) == int(exp) && (c == '-' || c == '+') {
				buf = append(buf, byte(c))
			} else if digit && !e && scanLower(c) == int(exp) {
				buf = append(buf, byte(exp))
				e, dot, digit = true, true, false
			} else if !dot && c == '.' {
				buf = append(buf, '.')
				dot = true
			} else {
				if c >= 0 {
					i--
				}
				break
			}
		}
		// (Of no digits: glibc checks for no bytes, or 0x alone, past the sign too, and for the end
		// past the sign, of none either.)
		if !digit {
			return 0, nil, false
		}
	}
	p := CString(string(buf))
	defer StrFree(p)
	var end *C.char
	v := C.strtof(p, &end)
	if end == p {
		return 0, nil, false
	}
	return v, unsafe.Pointer(&src[i]), true
}

//export sub_536550
func sub_536550(a1 *C.char, a2 *C.uint32_t) C.int {
	// Scans the 2 floats of the data a1 of the update of a push (as "%f %f") to 0 and 8 of a2, but
	// the second past a first not scanned, and copies the word at 0 to 4.
	type pushUpdateData232 struct {
		Val0 uint32
		Val1 uint32
		Val2 uint32
	}
	p := (*pushUpdateData232)(unsafe.Pointer(a2))
	if v, rest, ok := scanFloat(unsafe.Pointer(a1)); ok {
		p.Val0 = math.Float32bits(float32(v))
		if v, _, ok := scanFloat(rest); ok {
			p.Val2 = math.Float32bits(float32(v))
		}
	}
	p.Val1 = p.Val0
	return 1
}

//export sub_57A9F0
func sub_57A9F0(a1, a2 *C.char) C.int {
	// Removes the file a2 of the map a1 (of maps\a1\a2), of nox_fs_remove: 1, or 0 for none.
	return C.int(bool2int(ifs.Remove("maps\\"+GoString(a1)+"\\"+GoString(a2)) == nil))
}

//export nox_client_copyRect_49F6F0
func nox_client_copyRect_49F6F0(xLeft, yTop, a3, a4 C.int) *C.int4 {
	// Sets the clip (at 4) of the draw data to the rectangle at xLeft and yTop of the size a3 and
	// a4 in its rect3 (at 36, of their ends of the overflows), and its rect2 (at 20) to it of its
	// ends less 1: 1 (of noxCopyRect), or nil for none.
	d := C.nox_draw_curDrawData_3799572
	rc := C.int4{field_0: xLeft, field_4: yTop, field_8: xLeft + a3, field_C: yTop + a4}
	var src C.int4
	if nox_xxx_utilRect_49F930(&src, &rc, (*C.int4)(unsafe.Pointer(&d.rect3))) == nil {
		return nil
	}
	*(*C.int4)(unsafe.Pointer(&d.clip)) = src
	src.field_8--
	src.field_C--
	*(*C.int4)(unsafe.Pointer(&d.rect2)) = src
	return (*C.int4)(unsafe.Pointer(uintptr(1)))
}

//export nox_xxx_monsterTestBlockShield_533E70
func nox_xxx_monsterTestBlockShield_533E70(a1 *nox_object_t) C.int {
	// The missile (at 2487956) of the circle of 100 of the monster a1 that its shield blocks, of
	// sub_533EB0: of the nearest (of its distance at 2487988, of 1e9 at most), or 0.
	*memmap.PtrUint32(0x5D4594, 2487956) = 0
	*memmap.PtrUint32(0x5D4594, 2487988) = 1315859240 // 1e9
	nox_xxx_getMissilesInCircle_518170((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(a1)).PosVec)), 100.0, unsafe.Pointer(C.sub_533EB0), a1)
	return C.int(memmap.Uint32(0x5D4594, 2487956))
}
