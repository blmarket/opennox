package legacy

import "unsafe"

// Functions that remove the entries of lists of listboxes, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

func sub_4A3090(a1 *int16, a2 int32) *int16 {
	state := (*listBoxState)(unsafe.Pointer(a1))
	removeListSelection(state.selections(), int(a2))
	return a1
}
