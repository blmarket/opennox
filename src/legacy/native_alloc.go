package legacy

// #include <stdlib.h>
import "C"

import "unsafe"

// nativeAlloc is for records released directly with C.free. Like calloc,
// it returns nil on failure and does not register storage with alloc.Free.
func nativeAlloc[T any]() *T {
	var p *T
	return (*T)(C.calloc(1, C.size_t(unsafe.Sizeof(*p))))
}
