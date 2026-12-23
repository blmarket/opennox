package legacy

/*
#include <stddef.h>
#include "nox_wchar.h"
*/
import "C"

import (
	"strconv"
	"unsafe"
)

// String functions of noxstring.c, ported to Go. They keep their C names and signatures, for the
// code that calls them.

func wcsAt(s *C.wchar2_t, i uintptr) *C.wchar2_t {
	return (*C.wchar2_t)(unsafe.Add(unsafe.Pointer(s), i*unsafe.Sizeof(C.wchar2_t(0)))) //pointeraudit:ignore NUL-terminated C wide string has no known length.
}

//export nox_itow
func nox_itow(val C.int, s *C.wchar2_t, radix C.int) *C.wchar2_t {
	str := strconv.FormatInt(int64(val), int(radix))
	i := uintptr(0)
	for ; i < uintptr(len(str)); i++ {
		*wcsAt(s, i) = C.wchar2_t(str[i])
	}
	*wcsAt(s, i) = 0
	return s
}

//export nox_wcscat
func nox_wcscat(dest, src *C.wchar2_t) *C.wchar2_t {
	if src == nil {
		return dest
	}
	d := uintptr(nox_wcslen(dest))
	i := uintptr(0)
	for ; *wcsAt(src, i) != 0; i++ {
		*wcsAt(dest, d+i) = *wcsAt(src, i)
	}
	*wcsAt(dest, d+i) = 0
	return dest
}

//export nox_wcschr
func nox_wcschr(s *C.wchar2_t, wc C.wchar2_t) *C.wchar2_t {
	for i := uintptr(0); *wcsAt(s, i) != 0; i++ {
		if *wcsAt(s, i) == wc {
			return wcsAt(s, i)
		}
	}
	return nil
}

//export nox_wcscmp
func nox_wcscmp(s1, s2 *C.wchar2_t) C.int {
	if s1 == s2 {
		return 0
	}
	if s1 == nil {
		return -1
	}
	if s2 == nil {
		return +1
	}
	i := uintptr(0)
	for *wcsAt(s1, i) != 0 && *wcsAt(s1, i) == *wcsAt(s2, i) {
		i++
	}
	return C.int(*wcsAt(s1, i)) - C.int(*wcsAt(s2, i))
}

//export nox_wcscpy
func nox_wcscpy(dest, src *C.wchar2_t) *C.wchar2_t {
	i := uintptr(0)
	for ; *wcsAt(src, i) != 0; i++ {
		*wcsAt(dest, i) = *wcsAt(src, i)
	}
	*wcsAt(dest, i) = 0
	return dest
}

//export nox_wcslen
func nox_wcslen(s *C.wchar2_t) C.size_t {
	i := uintptr(0)
	for *wcsAt(s, i) != 0 {
		i++
	}
	return C.size_t(i)
}

//export nox_wcsncpy
func nox_wcsncpy(dest, src *C.wchar2_t, n C.size_t) *C.wchar2_t {
	i := uintptr(0)
	for ; i < uintptr(n) && *wcsAt(src, i) != 0; i++ {
		*wcsAt(dest, i) = *wcsAt(src, i)
	}
	for ; i < uintptr(n); i++ {
		*wcsAt(dest, i) = 0
	}
	return dest
}

//export nox_wcsspn
func nox_wcsspn(s, accept *C.wchar2_t) C.size_t {
	i := uintptr(0)
	for ; *wcsAt(s, i) != 0; i++ {
		if nox_wcschr(accept, *wcsAt(s, i)) == nil {
			break
		}
	}
	return C.size_t(i)
}

// nox_wcstok_next is the rest of the string of nox_wcstok.
var nox_wcstok_next *C.wchar2_t

//export nox_wcstok
func nox_wcstok(str, delim *C.wchar2_t) *C.wchar2_t {
	if str == nil {
		str = nox_wcstok_next
	}
	if str == nil {
		return nil
	}
	// Skips the delimiters.
	for *str != 0 && nox_wcschr(delim, *str) != nil {
		str = wcsAt(str, 1)
	}
	if *str == 0 {
		nox_wcstok_next = nil
		return nil
	}
	// Looks for the next delimiter.
	i := uintptr(0)
	for ; *wcsAt(str, i) != 0; i++ {
		if nox_wcschr(delim, *wcsAt(str, i)) != nil {
			*wcsAt(str, i) = 0
			nox_wcstok_next = wcsAt(str, i+1)
			return str
		}
	}
	nox_wcstok_next = wcsAt(str, i)
	return str
}

// noxTowlower is towlower of the C locale (of glibc), which changes only A-Z.
func noxTowlower(c C.wchar2_t) C.int {
	if c >= 'A' && c <= 'Z' {
		return C.int(c) + ('a' - 'A')
	}
	return C.int(c)
}

//export _nox_wcsicmp
func _nox_wcsicmp(string1, string2 *C.wchar2_t) C.int {
	i := uintptr(0)
	for *wcsAt(string1, i) != 0 && noxTowlower(*wcsAt(string1, i)) == noxTowlower(*wcsAt(string2, i)) {
		i++
	}
	return noxTowlower(*wcsAt(string1, i)) - noxTowlower(*wcsAt(string2, i))
}

// noxTolower is tolower of the C locale.
func noxTolower(c byte) int {
	if c >= 'A' && c <= 'Z' {
		return int(c) + ('a' - 'A')
	}
	return int(c)
}

// noxCmpSign clamps the result of a comparison to -1..1.
func noxCmpSign(v int) C.int {
	return C.int(max(-1, min(1, v)))
}

//export nox_strcmpi
func nox_strcmpi(l, r *C.char) C.int {
	lp, rp := unsafe.Pointer(l), unsafe.Pointer(r)
	for i := 0; ; i++ {
		a, b := cByteAt(lp, i), cByteAt(rp, i)
		if a == 0 || b == 0 || (a != b && noxTolower(a) != noxTolower(b)) {
			return noxCmpSign(noxTolower(a) - noxTolower(b))
		}
	}
}

//export nox_strnicmp
func nox_strnicmp(l, r *C.char, sz C.int) C.int {
	n := int(sz)
	if n == 0 {
		return 0
	}
	n--
	lp, rp := unsafe.Pointer(l), unsafe.Pointer(r)
	for i := 0; ; i++ {
		a, b := cByteAt(lp, i), cByteAt(rp, i)
		if a == 0 || b == 0 || n == 0 || (a != b && noxTolower(a) != noxTolower(b)) {
			return noxCmpSign(noxTolower(a) - noxTolower(b))
		}
		n--
	}
}

//export nox_wcstol
func nox_wcstol(nptr *C.wchar2_t, endptr **C.wchar2_t, base C.int) C.long {
	// The chars (of the chars above 0x7F as 0x7F), for strtol.
	n := int(nox_wcslen(nptr))
	s := make([]byte, n)
	for i := range s {
		if c := *wcsAt(nptr, uintptr(i)); c < 0x80 {
			s[i] = byte(c)
		} else {
			s[i] = 0x7F
		}
	}
	v, end := noxStrtol(s, int(base))
	if endptr != nil {
		*endptr = wcsAt(nptr, uintptr(end))
	}
	return C.long(v)
}

// noxStrtol is strtol (of 32-bit long) of glibc: it returns the value and the offset of its end.
func noxStrtol(s []byte, base int) (int32, int) {
	at := func(i int) byte {
		if i < len(s) {
			return s[i]
		}
		return 0
	}
	digit := func(c byte) int {
		switch {
		case c >= '0' && c <= '9':
			return int(c - '0')
		case c >= 'a' && c <= 'z':
			return int(c-'a') + 10
		case c >= 'A' && c <= 'Z':
			return int(c-'A') + 10
		}
		return 99
	}
	if base < 0 || base == 1 || base > 36 {
		return 0, 0
	}
	i := 0
	for c := at(i); c == ' ' || (c >= '\t' && c <= '\r'); c = at(i) {
		i++
	}
	neg := false
	if c := at(i); c == '+' || c == '-' {
		neg = c == '-'
		i++
	}
	if (base == 0 || base == 16) && at(i) == '0' && (at(i+1)|0x20) == 'x' && digit(at(i+2)) < 16 {
		i += 2
		base = 16
	} else if base == 0 {
		if at(i) == '0' {
			base = 8
		} else {
			base = 10
		}
	}
	start := i
	var v uint64
	for ; digit(at(i)) < base; i++ {
		// (Capped above the range: the value is clamped to it.)
		v = min(v*uint64(base)+uint64(digit(at(i))), 1<<31+1)
	}
	if i == start {
		return 0, 0
	}
	if neg {
		if v >= 1<<31 {
			return -1 << 31, i
		}
		return int32(-int64(v)), i
	}
	if v >= 1<<31 {
		return 1<<31 - 1, i
	}
	return int32(v), i
}
