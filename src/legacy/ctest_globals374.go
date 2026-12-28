package legacy

import "unsafe"

type wide374 = uint16

func cat374(d, s *wide374) *wide374            { return nox_wcscat(d, s) }
func chr374(s *wide374, c uint16) *wide374     { return nox_wcschr(s, uint16(c)) }
func cmp374(a, b *wide374) int                 { return int(nox_wcscmp(a, b)) }
func copy374(d, s *wide374) *wide374           { return nox_wcscpy(d, s) }
func len374(s *wide374) int                    { return int(nox_wcslen(s)) }
func bounded374(d, s *wide374, n int) *wide374 { return nox_wcsncpy(d, s, uint32(n)) }
func span374(s, a *wide374) int                { return int(nox_wcsspn(s, a)) }
func tok374(s, d *wide374) *wide374            { return nox_wcstok(s, d) }
func fold374(a, b *wide374) int                { return int(_nox_wcsicmp(a, b)) }
func narrow374(a, b *byte, n int) int {
	x, y := (*int8)(unsafe.Pointer(a)), (*int8)(unsafe.Pointer(b))
	if n < 0 {
		return int(nox_strcmpi(x, y))
	}
	return int(nox_strnicmp(x, y, int32(n)))
}
func parse374(s *wide374, base int, end bool) (int, int) {
	if !end {
		return int(nox_wcstol(s, nil, int32(base))), 0
	}
	var p *wide374
	v := nox_wcstol(s, &p, int32(base))
	return int(v), int(uintptr(unsafe.Pointer(p))-uintptr(unsafe.Pointer(s))) / 2
}
func itow374(n int, d *wide374, b int) *wide374 { return nox_itow(int32(n), d, int32(b)) }
