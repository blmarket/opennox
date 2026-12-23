package legacy

/*
#include "server__system__trade.h"
extern uint32_t dword_5d4594_1599688;
*/
import "C"
import "unsafe"

func ctest_sub_509C30(pl unsafe.Pointer) {
	sub_509C30((*C.nox_playerInfo)(pl))
}

func ctest_nox_xxx_math_509ED0(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_math_509ED0((*C.float2)(a1)))
}

func ctest_nox_xxx_creatureActuallyMove_50D3B0(a1 *float32) int32 {
	return int32(nox_xxx_creatureActuallyMove_50D3B0((*C.float)(a1)))
}

func ctest_sub_50D2A0(a1, a2 int32) int32 {
	return int32(sub_50D2A0(C.int(a1), C.int(a2)))
}

func ctest_sub_50D2E0(a1 int32) int32 {
	return int32(sub_50D2E0(C.int(a1)))
}

func ctest_nox_xxx_tradeAccept_50F5A0(a1 unsafe.Pointer, a2 int32) {
	nox_xxx_tradeAccept_50F5A0((*C.nox_trade_session_t)(a1), C.int(a2))
}

func ctest_sub_50FB90(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_50FB90((*C.nox_trade_session_t)(a1)))
}

func ctest_nox_xxx_creatureSetMovePath_50D5A0(a1 int32) int32 {
	return int32(nox_xxx_creatureSetMovePath_50D5A0(C.int(a1)))
}

func ctest_sub_50DE80(a1 int32, a2 *float32) int32 {
	return int32(sub_50DE80(C.int(a1), (*C.float)(a2)))
}

func ctest_nox_xxx_shopGetItemCost_50E3D0(a1 int32, a2 unsafe.Pointer, a3 float32) int32 {
	return int32(nox_xxx_shopGetItemCost_50E3D0(C.int(a1), (*C.nox_trade_session_t)(a2), C.float(a3)))
}

func ctest_sub_50F7F0(a1, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(sub_50F7F0(C.int(a1), C.int(a2)))
}

func ctest_nox_xxx_tradeP2PAddOfferMB_50FE20(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(nox_xxx_tradeP2PAddOfferMB_50FE20((*C.nox_trade_session_t)(a1), C.int(a2)))
}

func ctest_sub_5108D0(a1, a2, a3 int32) unsafe.Pointer {
	return unsafe.Pointer(sub_5108D0(C.int(a1), C.int(a2), C.int(a3)))
}

func ctest_sub_510AE0(a1 *int32, a2 int32, a3 *uint32) unsafe.Pointer {
	return unsafe.Pointer(sub_510AE0((*C.int)(a1), C.int(a2), (*C.uint32_t)(a3)))
}

func ctest_sub_510D10(a1 *int32, a2, a3 int32, a4 uint32) {
	sub_510D10((*C.int)(a1), C.int(a2), C.int(a3), C.uint(a4))
}

func ctestvar294_1599688() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1599688), 4
}
