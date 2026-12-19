package legacy

import "unsafe"

// Independent byte-offset probes for native layout and compatibility tests.
func stU8(p unsafe.Pointer, off int, v uint8) {
	*(*uint8)(unsafe.Add(p, off)) = v
}

func ldU8(p unsafe.Pointer, off int) uint8 {
	return *(*uint8)(unsafe.Add(p, off))
}

func ldU16(p unsafe.Pointer, off int) uint16 {
	return *(*uint16)(unsafe.Add(p, off))
}

func ldU32(p unsafe.Pointer, off int) uint32 {
	return *(*uint32)(unsafe.Add(p, off))
}

func ldPtr(p unsafe.Pointer, off int) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Add(p, off))
}

func stU16(p unsafe.Pointer, off int, v uint16) {
	*(*uint16)(unsafe.Add(p, off)) = v
}

func stU32(p unsafe.Pointer, off int, v uint32) {
	*(*uint32)(unsafe.Add(p, off)) = v
}

func ldF32(p unsafe.Pointer, off int) float32 {
	return *(*float32)(unsafe.Add(p, off))
}

func ldI8(p unsafe.Pointer, off int) int8 {
	return *(*int8)(unsafe.Add(p, off))
}

func ldI16(p unsafe.Pointer, off int) int16 {
	return *(*int16)(unsafe.Add(p, off))
}

func ldI32(p unsafe.Pointer, off int) int32 {
	return *(*int32)(unsafe.Add(p, off))
}

func stF32(p unsafe.Pointer, off int, v float32) {
	*(*float32)(unsafe.Add(p, off)) = v
}
