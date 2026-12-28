package legacy

import "unsafe"

func g351PlayerDamage(a1, a2, a3 unsafe.Pointer, a4, a5 int32) int32 {
	return int32(nox_server_handler_PlayerDamage_4E17B0(
		int32(uintptr(a1)),
		int32(uintptr(a2)),
		int32(uintptr(a3)),
		int32(a4),
		int32(a5),
	))
}

func g351GetDword1563320() uint32  { return uint32(dword_5d4594_1563320) }
func g351SetDword1563320(v uint32) { dword_5d4594_1563320 = uint32(v) }
