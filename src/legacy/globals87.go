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
	state := (*listBoxState)(unsafe.Pointer(a1))
	removeListSelection(state.selections(), int(a2))
	return a1
}
