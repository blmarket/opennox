package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func ctest_sub_509C30(pl unsafe.Pointer) {
	sub_509C30((*nox_playerInfo)(pl))
}

func ctest_nox_xxx_math_509ED0(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_math_509ED0((*float2)(a1)))
}

func ctest_nox_xxx_creatureActuallyMove_50D3B0(a1 *float32) int32 {
	return int32(nox_xxx_creatureActuallyMove_50D3B0((*float32)(a1)))
}

func ctest_sub_50D2A0(a1, a2 int32) int32 {
	return int32(sub_50D2A0(int32(a1), int32(a2)))
}

func ctest_sub_50D2E0(a1 int32) int32 {
	return int32(sub_50D2E0(int32(a1)))
}

func ctest_nox_xxx_tradeAccept_50F5A0(a1 unsafe.Pointer, a2 int32) {
	nox_xxx_tradeAccept_50F5A0((*server.TradeSession)(a1), AsObjectP(intPtr(a2)))
}

func ctest_sub_50FB90(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_50FB90((*server.TradeSession)(a1)))
}

func ctest_nox_xxx_creatureSetMovePath_50D5A0(a1 int32) int32 {
	return int32(nox_xxx_creatureSetMovePath_50D5A0(int32(a1)))
}

func ctest_sub_50DE80(a1 int32, a2 *float32) int32 {
	return int32(sub_50DE80(int32(a1), (*float32)(a2)))
}

func ctest_nox_xxx_shopGetItemCost_50E3D0(a1 int32, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_shopGetItemCost_50E3D0(int32(a1), (*server.TradeSession)(a2), AsObjectP(a3)))
}

func ctest_sub_50F7F0(a1, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(sub_50F7F0(AsObjectP(intPtr(a1)), AsObjectP(intPtr(a2))))
}

func ctest_nox_xxx_tradeP2PAddOfferMB_50FE20(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(nox_xxx_tradeP2PAddOfferMB_50FE20((*server.TradeSession)(a1), int32(a2)))
}

func ctest_sub_5108D0(a1, a2, a3 int32) unsafe.Pointer {
	return unsafe.Pointer(sub_5108D0(AsObjectP(intPtr(a1)), (*server.TradeSession)(intPtr(a2)), int32(a3)))
}

func ctest_sub_510AE0(a1 *int32, a2 int32, a3 *uint32) unsafe.Pointer {
	return unsafe.Pointer(sub_510AE0(AsObjectP(unsafe.Pointer(a1)), (*server.TradeSession)(intPtr(a2)), (*uint32)(a3)))
}

func ctest_sub_510D10(a1 *int32, a2, a3 int32, a4 uint32) {
	sub_510D10(AsObjectP(unsafe.Pointer(a1)), (*server.TradeSession)(intPtr(a2)), int32(a3), uint32(a4))
}

func ctestvar294_1599688() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1599688), 4
}
