package legacy

/*
#include "GAME1_1.h"
extern void sub_41CAC0(char* a1, void* a2);
extern uint32_t dword_5d4594_528252;
extern uint32_t dword_5d4594_528256;
extern uint32_t dword_5d4594_528260;
extern uint32_t dword_5d4594_528264;
extern uint32_t dword_5d4594_534808;
extern uint32_t nox_xxx_polygonNextAngle_587000_60356;
extern uint32_t nox_xxx_polygonNextIdx_587000_60352;
*/
import "C"
import "unsafe"

func ctest306_get_528252() uint32       { return uint32(C.dword_5d4594_528252) }
func ctest306_set_528252(v uint32)      { C.dword_5d4594_528252 = C.uint32_t(v) }
func ctest306_get_528256() uint32       { return uint32(C.dword_5d4594_528256) }
func ctest306_set_528256(v uint32)      { C.dword_5d4594_528256 = C.uint32_t(v) }
func ctest306_get_528260() uint32       { return uint32(C.dword_5d4594_528260) }
func ctest306_set_528260(v uint32)      { C.dword_5d4594_528260 = C.uint32_t(v) }
func ctest306_get_528264() uint32       { return uint32(C.dword_5d4594_528264) }
func ctest306_set_528264(v uint32)      { C.dword_5d4594_528264 = C.uint32_t(v) }
func ctest306_get_534808() uint32       { return uint32(C.dword_5d4594_534808) }
func ctest306_set_534808(v uint32)      { C.dword_5d4594_534808 = C.uint32_t(v) }
func ctest306_get_nextAngle() uint32    { return uint32(C.nox_xxx_polygonNextAngle_587000_60356) }
func ctest306_set_nextAngle(v uint32)   { C.nox_xxx_polygonNextAngle_587000_60356 = C.uint32_t(v) }
func ctest306_get_nextIdx() uint32      { return uint32(C.nox_xxx_polygonNextIdx_587000_60352) }
func ctest306_set_nextIdx(v uint32)     { C.nox_xxx_polygonNextIdx_587000_60352 = C.uint32_t(v) }

func ctest_nox_xxx_reconAttempt_41E390() int32 {
	return int32(C.nox_xxx_reconAttempt_41E390())
}

func ctest_nox_xxx_reconStart_41E400() {
	C.nox_xxx_reconStart_41E400()
}

func ctest_sub_41E470() int32 {
	return int32(C.sub_41E470())
}

func ctest_sub_420230(a1 *byte, a2 *uint16) int32 {
	return int32(C.sub_420230((*C.char)(unsafe.Pointer(a1)), (*C.uint16_t)(unsafe.Pointer(a2))))
}

func ctest_sub_420360(a1 *byte, a2 *uint16) int32 {
	return int32(C.sub_420360((*C.char)(unsafe.Pointer(a1)), (*C.uint16_t)(unsafe.Pointer(a2))))
}

func ctest_sub_41D670(a1 *byte) int32 {
	return int32(C.sub_41D670((*C.char)(unsafe.Pointer(a1))))
}

func ctest_sub_41D6C0() int32 {
	return int32(C.sub_41D6C0())
}

func ctest_sub_41CAC0(a1 *byte, a2 unsafe.Pointer) {
	C.sub_41CAC0((*C.char)(unsafe.Pointer(a1)), a2)
}

func ctest_sub_420E80(a1, a2, a3 float32) uintptr {
	return uintptr(uint32(C.sub_420E80(C.float(a1), C.float(a2), C.float(a3))))
}

func ctest_sub_4214D0() {
	C.sub_4214D0()
}

func ctest_nox_xxx_polygon_421660(a1 *int32, a2 uintptr) int32 {
	return int32(C.nox_xxx_polygon_421660((*C.int)(unsafe.Pointer(a1)), C.int(a2)))
}

func ctest_nox_xxx_polygonGetIdxA_421790(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(C.nox_xxx_polygonGetIdxA_421790((*C.int2)(a1), C.int(a2)))
}

func ctest_nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 unsafe.Pointer, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_polygonIsPlayerInPolygon_4217B0((*C.int2)(a1), C.int(a2)))
}

func ctest_sub_421880(a1 uintptr, a2 uintptr, a3 float32) int32 {
	return int32(C.sub_421880(C.int(a1), C.int(a2), C.float(a3)))
}

func ctest_sub_421990(a1 unsafe.Pointer, a2 float32, a3 int32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_421990((*C.int2)(a1), C.float(a2), C.int(a3)))
}

func ctest_nox_xxx_polygonDrawColor_421B80() {
	C.nox_xxx_polygonDrawColor_421B80()
}

func ctest_nox_xxx_questCheckSecretArea_421C70(a1 unsafe.Pointer) {
	C.nox_xxx_questCheckSecretArea_421C70((*C.nox_object_t)(a1))
}

func ctest_sub_421F10(a1 *int32, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_421F10((*C.int)(unsafe.Pointer(a1)), C.int(a2)))
}

func ctest_nox_xxx_monsterPolygonEnter_421FF0(a1 unsafe.Pointer) {
	C.nox_xxx_monsterPolygonEnter_421FF0((*C.nox_object_t)(a1))
}
