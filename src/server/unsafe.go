package server

import "unsafe"

type eface struct {
	typ  uintptr
	data uintptr
}

// interfaceAddr extracts an address of an object stored in the interface value.
func interfaceAddr(v any) uintptr {
	return (*eface)(unsafe.Pointer(&v)).data
}
