package legacy

import "unsafe"

func ctest309_get_1550912() uint32  { return uint32(dword_5d4594_1550912) }
func ctest309_set_1550912(v uint32) { dword_5d4594_1550912 = uint32(v) }
func ctest309_get_1556144() uint32  { return uint32(dword_5d4594_1556144) }
func ctest309_set_1556144(v uint32) { dword_5d4594_1556144 = uint32(v) }

func ctest_nox_xxx_mapgen_Doors_4D4790() unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_mapgen_Doors_4D4790())
}

func ctest_sub_4D52F0() {
	sub_4D52F0()
}

func ctest_sub_4D5350(a1 unsafe.Pointer, a2, a3, a4, a5 int32) int32 {
	return int32(sub_4D5350((*nox_mapgen_room_t)(a1), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func ctest_sub_4D6540(a1 int32) uint32 {
	return uint32(sub_4D6540(int32(a1)))
}

func ctest_sub_4D66E0(a1, a2, a3, a4 uint32) int32 {
	return int32(sub_4D66E0(uint32(a1), uint32(a2), uint32(a3), uint32(a4)))
}

func ctest_sub_4D7150() int32 {
	return int32(sub_4D7150())
}

func ctest_sub_4D7480(a1 unsafe.Pointer) {
	sub_4D7480((*nox_object_t)(a1))
}

func ctest_sub_4D7520(a1 int32) int8 {
	return int8(sub_4D7520(int32(a1)))
}

func ctest_nox_server_checkWarpGate_4D7600() {
	nox_server_checkWarpGate_4D7600()
}
