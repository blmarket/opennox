package legacy

/*
#include "GAME3_2.h"
extern uint32_t dword_5d4594_1550912;
extern uint32_t dword_5d4594_1556144;
*/
import "C"
import "unsafe"

func ctest309_get_1550912() uint32  { return uint32(C.dword_5d4594_1550912) }
func ctest309_set_1550912(v uint32) { C.dword_5d4594_1550912 = C.uint32_t(v) }
func ctest309_get_1556144() uint32  { return uint32(C.dword_5d4594_1556144) }
func ctest309_set_1556144(v uint32) { C.dword_5d4594_1556144 = C.uint32_t(v) }

func ctest_nox_xxx_mapgen_Doors_4D4790() unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mapgen_Doors_4D4790())
}

func ctest_sub_4D52F0() {
	C.sub_4D52F0()
}

func ctest_sub_4D5350(a1 unsafe.Pointer, a2, a3, a4, a5 int32) int32 {
	return int32(C.sub_4D5350((*C.nox_mapgen_room_t)(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5)))
}

func ctest_sub_4D6540(a1 int32) uint32 {
	return uint32(C.sub_4D6540(C.int(a1)))
}

func ctest_sub_4D66E0(a1, a2, a3, a4 uint32) int32 {
	return int32(C.sub_4D66E0(C.uint(a1), C.uint(a2), C.uint(a3), C.uint(a4)))
}

func ctest_sub_4D7150() int32 {
	return int32(C.sub_4D7150())
}

func ctest_sub_4D7480(a1 unsafe.Pointer) {
	C.sub_4D7480((*C.nox_object_t)(a1))
}

func ctest_sub_4D7520(a1 int32) int8 {
	return int8(C.sub_4D7520(C.int(a1)))
}

func ctest_nox_server_checkWarpGate_4D7600() {
	C.nox_server_checkWarpGate_4D7600()
}
