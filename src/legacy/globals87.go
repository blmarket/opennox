package legacy

/*
#include <stddef.h>
#include <string.h>
*/
import "C"
import "unsafe"

// Functions that remove the entries of lists of listboxes, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export sub_4A3090
func sub_4A3090(a1 *C.short, a2 C.int) *C.short {
	// Removes the entry a2 of the list (of the count at 0, and entries of 4 bytes at 48), moving the
	// ones after it, and ends it (at the last of the count) by -1.
	n := C.int(*a1)
	arr := ldPtr(unsafe.Pointer(a1), 48)
	C.memmove(unsafe.Add(arr, 4*a2), unsafe.Add(arr, 4*a2+4), C.size_t(4*(n-a2)))
	stU32(arr, int(4*n-4), 0xFFFFFFFF)
	return a1
}
