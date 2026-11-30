package legacy

/*
#include "defs.h"
#include "GAME1_2.h"
#include "memmap.h"

extern uint32_t dword_5d4594_741332;
extern uint32_t dword_5d4594_741648;
extern uint32_t dword_5d4594_741652;
*/
import "C"
import "unsafe"

func ctest_nox_xxx_wallMath_427F30(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_wallMath_427F30((*C.int2)(a1), (*C.int)(a2)))
}
func ctest_sub_428220(a1, a2 unsafe.Pointer) int32 {
	return int32(C.sub_428220((*C.float2)(a1), (*C.float4)(a2)))
}
func ctest_nox_shape_box_calc(s unsafe.Pointer) {
	C.nox_shape_box_calc((*C.nox_shape)(s))
}
func ctest_sub_4282F0(a1, a2 int32, a3 uint32) unsafe.Pointer {
	return C.sub_4282F0(C.int(a1), C.int(a2), C.size_t(a3))
}
func ctest_nox_server_mapRWPolygons_428CD0(a1 int32) int32 {
	return int32(C.nox_server_mapRWPolygons_428CD0(C.int(a1)))
}
func ctest_sub_429450(a1, a2 unsafe.Pointer) {
	C.sub_429450((*C.uint8_t)(a1), (*C.uint32_t)(a2))
}
func ctest_nox_xxx_wall_4296E0(a1, a2 unsafe.Pointer) {
	C.nox_xxx_wall_4296E0((*C.uint8_t)(a1), (*C.uint32_t)(a2))
}
func ctest_sub_429A00(a1, a2 unsafe.Pointer) {
	C.sub_429A00((*C.uint8_t)(a1), (*C.uint32_t)(a2))
}
func ctest_sub_42AAA0(a1 unsafe.Pointer) float64 {
	return float64(C.sub_42AAA0((*C.int)(a1)))
}
func ctest_sub_42ABF0(a1, a2, a3 int32) {
	C.sub_42ABF0(C.int(a1), C.int(a2), C.int(a3))
}

func ctestvar_dword_5d4594_741648() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_741648), 4
}
func ctestvar_dword_5d4594_741652() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_741652), 4
}
