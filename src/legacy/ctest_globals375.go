package legacy

import "unsafe"

// ctest375Sprintf calls nox_sprintf with the format and arguments into dst, and returns its result.
func ctest375Sprintf(dst unsafe.Pointer, format unsafe.Pointer, args ...any) int {
	return noxSprintf(dst, format, args...)
}

// ctest375Swprintf calls nox_swprintf with the format and arguments into dst, and returns its result.
func ctest375Swprintf(dst unsafe.Pointer, format unsafe.Pointer, args ...any) int {
	return noxSwprintf(dst, format, args...)
}
