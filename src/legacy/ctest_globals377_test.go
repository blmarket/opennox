package legacy

import "unsafe"

func ctest377Itow(v int32, dst unsafe.Pointer, radix int32) unsafe.Pointer {
	return unsafe.Pointer(nox_itow(int32(v), (*uint16)(dst), int32(radix)))
}

func ctest377Wcscat(dst, src unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_wcscat((*uint16)(dst), (*uint16)(src)))
}

func ctest377Wcschr(s unsafe.Pointer, c uint16) unsafe.Pointer {
	return unsafe.Pointer(nox_wcschr((*uint16)(s), uint16(c)))
}

func ctest377Wcscmp(a, b unsafe.Pointer) int32 {
	return int32(nox_wcscmp((*uint16)(a), (*uint16)(b)))
}

func ctest377Wcscpy(dst, src unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_wcscpy((*uint16)(dst), (*uint16)(src)))
}

func ctest377Wcslen(s unsafe.Pointer) uint32 {
	return uint32(nox_wcslen((*uint16)(s)))
}

func ctest377Wcsncpy(dst, src unsafe.Pointer, n uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_wcsncpy((*uint16)(dst), (*uint16)(src), uint32(n)))
}

func ctest377Wcsspn(s, accept unsafe.Pointer) uint32 {
	return uint32(nox_wcsspn((*uint16)(s), (*uint16)(accept)))
}

func ctest377Wcstok(s, delim unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_wcstok((*uint16)(s), (*uint16)(delim)))
}

func ctest377Wcsicmp(a, b unsafe.Pointer) int32 {
	return int32(_nox_wcsicmp((*uint16)(a), (*uint16)(b)))
}

func ctest377Strcmpi(a, b unsafe.Pointer) int32 {
	return int32(nox_strcmpi((*int8)(a), (*int8)(b)))
}

func ctest377Strnicmp(a, b unsafe.Pointer, n int32) int32 {
	return int32(nox_strnicmp((*int8)(a), (*int8)(b), int32(n)))
}

func ctest377Wcstol(s unsafe.Pointer, base int32) (int32, int) {
	var end *uint16
	v := int32(nox_wcstol((*uint16)(s), &end, int32(base)))
	return v, int(uintptr(unsafe.Pointer(end))-uintptr(s)) / 2
}

func ctest377WcstolNoEnd(s unsafe.Pointer, base int32) int32 {
	return int32(nox_wcstol((*uint16)(s), nil, int32(base)))
}
