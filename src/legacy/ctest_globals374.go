package legacy

/*
#include <stddef.h>
#include "nox_wchar.h"
*/
import "C"
import "unsafe"

type wide374 = C.wchar2_t

func cat374(d, s *wide374) *wide374            { return C.nox_wcscat(d, s) }
func chr374(s *wide374, c uint16) *wide374     { return C.nox_wcschr(s, C.wchar2_t(c)) }
func cmp374(a, b *wide374) int                 { return int(C.nox_wcscmp(a, b)) }
func copy374(d, s *wide374) *wide374           { return C.nox_wcscpy(d, s) }
func len374(s *wide374) int                    { return int(C.nox_wcslen(s)) }
func bounded374(d, s *wide374, n int) *wide374 { return C.nox_wcsncpy(d, s, C.size_t(n)) }
func span374(s, a *wide374) int                { return int(C.nox_wcsspn(s, a)) }
func tok374(s, d *wide374) *wide374            { return C.nox_wcstok(s, d) }
func fold374(a, b *wide374) int                { return int(C._nox_wcsicmp(a, b)) }
func narrow374(a, b *byte, n int) int {
	x, y := (*C.char)(unsafe.Pointer(a)), (*C.char)(unsafe.Pointer(b))
	if n < 0 {
		return int(C.nox_strcmpi(x, y))
	}
	return int(C.nox_strnicmp(x, y, C.int(n)))
}
func parse374(s *wide374, base int, end bool) (int, int) {
	if !end {
		return int(C.nox_wcstol(s, nil, C.int(base))), 0
	}
	var p *wide374
	v := C.nox_wcstol(s, &p, C.int(base))
	return int(v), int(uintptr(unsafe.Pointer(p))-uintptr(unsafe.Pointer(s))) / 2
}
func itow374(n int, d *wide374, b int) *wide374 { return C.nox_itow(C.int(n), d, C.int(b)) }
