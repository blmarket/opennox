package legacy

/*
#include <stddef.h>
#include "nox_wchar.h"
*/
import "C"
import "unsafe"

func ctest377Itow(v int32, dst unsafe.Pointer, radix int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_itow(C.int(v), (*C.wchar2_t)(dst), C.int(radix)))
}

func ctest377Wcscat(dst, src unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_wcscat((*C.wchar2_t)(dst), (*C.wchar2_t)(src)))
}

func ctest377Wcschr(s unsafe.Pointer, c uint16) unsafe.Pointer {
	return unsafe.Pointer(C.nox_wcschr((*C.wchar2_t)(s), C.wchar2_t(c)))
}

func ctest377Wcscmp(a, b unsafe.Pointer) int32 {
	return int32(C.nox_wcscmp((*C.wchar2_t)(a), (*C.wchar2_t)(b)))
}

func ctest377Wcscpy(dst, src unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_wcscpy((*C.wchar2_t)(dst), (*C.wchar2_t)(src)))
}

func ctest377Wcslen(s unsafe.Pointer) uint32 {
	return uint32(C.nox_wcslen((*C.wchar2_t)(s)))
}

func ctest377Wcsncpy(dst, src unsafe.Pointer, n uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_wcsncpy((*C.wchar2_t)(dst), (*C.wchar2_t)(src), C.size_t(n)))
}

func ctest377Wcsspn(s, accept unsafe.Pointer) uint32 {
	return uint32(C.nox_wcsspn((*C.wchar2_t)(s), (*C.wchar2_t)(accept)))
}

func ctest377Wcstok(s, delim unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_wcstok((*C.wchar2_t)(s), (*C.wchar2_t)(delim)))
}

func ctest377Wcsicmp(a, b unsafe.Pointer) int32 {
	return int32(C._nox_wcsicmp((*C.wchar2_t)(a), (*C.wchar2_t)(b)))
}

func ctest377Strcmpi(a, b unsafe.Pointer) int32 {
	return int32(C.nox_strcmpi((*C.char)(a), (*C.char)(b)))
}

func ctest377Strnicmp(a, b unsafe.Pointer, n int32) int32 {
	return int32(C.nox_strnicmp((*C.char)(a), (*C.char)(b), C.int(n)))
}

func ctest377Wcstol(s unsafe.Pointer, base int32) (int32, int) {
	var end *C.wchar2_t
	v := int32(C.nox_wcstol((*C.wchar2_t)(s), &end, C.int(base)))
	return v, int(uintptr(unsafe.Pointer(end))-uintptr(s)) / 2
}

func ctest377WcstolNoEnd(s unsafe.Pointer, base int32) int32 {
	return int32(C.nox_wcstol((*C.wchar2_t)(s), nil, C.int(base)))
}
