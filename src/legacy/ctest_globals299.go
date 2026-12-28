package legacy

import "unsafe"

func ctest_sub_4C0630(a1 int32, a2, a3 uint32) int32 {
	return int32(sub_4C0630(int32(a1), uint32(a2), uint32(a3)))
}
func ctest_sub_4C0C90(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4C0C90(int32(a1), int32(a2), (*int32)(a3), int32(a4)))
}
func ctest_nox_xxx_netP2PStartTrade_4C1320(a1 int32) int32 {
	return int32(nox_xxx_netP2PStartTrade_4C1320(int32(a1)))
}
func ctest_sub_4C1590() int32 {
	return int32(sub_4C1590())
}
func ctest_nox_xxx_tradeClientAddItem_4C1790(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_tradeClientAddItem_4C1790(int32(a1)))
}
func ctest_sub_4C1B50(a1 int32) int32 {
	return int32(sub_4C1B50(int32(a1)))
}
func ctest_nox_xxx_prepareP2PTrade_4C1BF0() int32 {
	return int32(nox_xxx_prepareP2PTrade_4C1BF0())
}
func ctest_nox_xxx_wndSummonGet_4C2410(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_wndSummonGet_4C2410((*int2)(a1)))
}
func ctest_nox_xxx_wndSummonBigButtonProc_4C24B0(a1, a2 int32, a3 uint32) int32 {
	return int32(nox_xxx_wndSummonBigButtonProc_4C24B0(int32(a1), int32(a2), uint32(a3)))
}
func ctest_nox_client_orderCreature(c, cmd int32) {
	nox_client_orderCreature(int32(c), int32(cmd))
}
func ctest_nox_xxx_clientOrderCreature_4C2A60(a1 int32, a2 uint32) int32 {
	return int32(nox_xxx_clientOrderCreature_4C2A60(int32(a1), uint32(a2)))
}
func ctest_nox_xxx_wndSummonProc_4C2B10(a1 unsafe.Pointer, a2, a3 uint32) int32 {
	return int32(nox_xxx_wndSummonProc_4C2B10((*uint32)(a1), uint32(a2), uint32(a3)))
}
func ctest_sub_4C3A60(a1 unsafe.Pointer, a2, a3 uint32, a4 int32) int32 {
	return int32(sub_4C3A60((*uint32)(a1), uint32(a2), uint32(a3), int32(a4)))
}
func ctest_sub_4C3EB0(a1, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(sub_4C3EB0(int32(a1), int32(a2), uint32(a3), int32(a4)))
}
func ctest_sub_4C3FC0(a1 uint32) int32 {
	return int32(sub_4C3FC0(uint32(a1)))
}
func ctest_sub_4C4100(a1 uint32) int32 {
	return int32(sub_4C4100(uint32(a1)))
}

func ctestvar_dword_5d4594_1321040_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321040), 4
}
func ctestvar_dword_5d4594_1321204_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321204), 4
}
func ctestvar_dword_5d4594_1321252_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321252), 4
}
func ctestvar_dword_5d4594_1320964_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1320964), 4
}
func ctestvar_dword_8531A0_2576_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_8531A0_2576), 4
}
func ctestvar_dword_5d4594_1321244_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321244), 4
}
func ctestvar_dword_5d4594_1321248_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321248), 4
}
