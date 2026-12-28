package legacy

import (
	"strconv"
	"unsafe"
)

// String functions of noxstring.c, ported to Go. They keep their C names and signatures, for the
// code that calls them.

func wcsAt(s *uint16, i uintptr) *uint16 {
	return (*uint16)(unsafe.Add(unsafe.Pointer(s), i*unsafe.Sizeof(uint16(0)))) //pointeraudit:ignore NUL-terminated C wide string has no known length.
}

func nox_itow(val int32, s *uint16, radix int32) *uint16 {
	str := strconv.FormatInt(int64(val), int(radix))
	i := uintptr(0)
	for ; i < uintptr(len(str)); i++ {
		*wcsAt(s, i) = uint16(str[i])
	}
	*wcsAt(s, i) = 0
	return s
}

func nox_wcscat(dest, src *uint16) *uint16 {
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

func nox_wcschr(s *uint16, wc uint16) *uint16 {
	for i := uintptr(0); *wcsAt(s, i) != 0; i++ {
		if *wcsAt(s, i) == wc {
			return wcsAt(s, i)
		}
	}
	return nil
}

func nox_wcscmp(s1, s2 *uint16) int32 {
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
	return int32(*wcsAt(s1, i)) - int32(*wcsAt(s2, i))
}

func nox_wcscpy(dest, src *uint16) *uint16 {
	i := uintptr(0)
	for ; *wcsAt(src, i) != 0; i++ {
		*wcsAt(dest, i) = *wcsAt(src, i)
	}
	*wcsAt(dest, i) = 0
	return dest
}

func nox_wcslen(s *uint16) uint32 {
	i := uintptr(0)
	for *wcsAt(s, i) != 0 {
		i++
	}
	return uint32(i)
}

func nox_wcsncpy(dest, src *uint16, n uint32) *uint16 {
	i := uintptr(0)
	for ; i < uintptr(n) && *wcsAt(src, i) != 0; i++ {
		*wcsAt(dest, i) = *wcsAt(src, i)
	}
	for ; i < uintptr(n); i++ {
		*wcsAt(dest, i) = 0
	}
	return dest
}

func nox_wcsspn(s, accept *uint16) uint32 {
	i := uintptr(0)
	for ; *wcsAt(s, i) != 0; i++ {
		if nox_wcschr(accept, *wcsAt(s, i)) == nil {
			break
		}
	}
	return uint32(i)
}

// nox_wcstok_next is the rest of the string of nox_wcstok.
var nox_wcstok_next *uint16

func nox_wcstok(str, delim *uint16) *uint16 {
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
func noxTowlower(c uint16) int32 {
	if c >= 'A' && c <= 'Z' {
		return int32(c) + ('a' - 'A')
	}
	return int32(c)
}

func _nox_wcsicmp(string1, string2 *uint16) int32 {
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
func noxCmpSign(v int) int32 {
	return int32(max(-1, min(1, v)))
}

func nox_strcmpi(l, r *int8) int32 {
	lp, rp := unsafe.Pointer(l), unsafe.Pointer(r)
	for i := 0; ; i++ {
		a, b := cByteAt(lp, i), cByteAt(rp, i)
		if a == 0 || b == 0 || (a != b && noxTolower(a) != noxTolower(b)) {
			return noxCmpSign(noxTolower(a) - noxTolower(b))
		}
	}
}

func nox_strnicmp(l, r *int8, sz int32) int32 {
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

func nox_wcstol(nptr *uint16, endptr **uint16, base int32) int32 {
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
	return int32(v)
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
