package legacy

/*
#include "defs.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1321040;
extern uint32_t dword_5d4594_1321204;
extern nox_window* dword_5d4594_1321244;
extern nox_window* dword_5d4594_1321248;
extern uint32_t dword_5d4594_1321252;
*/
import "C"
import "unsafe"

func ctest_sub_4C0630(a1 int32, a2, a3 uint32) int32 {
	return int32(sub_4C0630(C.int(a1), C.uint(a2), C.uint(a3)))
}
func ctest_sub_4C0C90(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4C0C90(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_nox_xxx_netP2PStartTrade_4C1320(a1 int32) int32 {
	return int32(nox_xxx_netP2PStartTrade_4C1320(C.int(a1)))
}
func ctest_sub_4C1590() int32 {
	return int32(sub_4C1590())
}
func ctest_nox_xxx_tradeClientAddItem_4C1790(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_tradeClientAddItem_4C1790(C.int(a1)))
}
func ctest_sub_4C1B50(a1 int32) int32 {
	return int32(sub_4C1B50(C.int(a1)))
}
func ctest_nox_xxx_prepareP2PTrade_4C1BF0() int32 {
	return int32(nox_xxx_prepareP2PTrade_4C1BF0())
}
func ctest_nox_xxx_wndSummonGet_4C2410(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_wndSummonGet_4C2410((*C.int2)(a1)))
}
func ctest_nox_xxx_wndSummonBigButtonProc_4C24B0(a1, a2 int32, a3 uint32) int32 {
	return int32(nox_xxx_wndSummonBigButtonProc_4C24B0(C.int(a1), C.int(a2), C.uint(a3)))
}
func ctest_nox_client_orderCreature(c, cmd int32) {
	nox_client_orderCreature(C.int(c), C.int(cmd))
}
func ctest_nox_xxx_clientOrderCreature_4C2A60(a1 int32, a2 uint32) int32 {
	return int32(nox_xxx_clientOrderCreature_4C2A60(C.int(a1), C.uint(a2)))
}
func ctest_nox_xxx_wndSummonProc_4C2B10(a1 unsafe.Pointer, a2, a3 uint32) int32 {
	return int32(nox_xxx_wndSummonProc_4C2B10((*C.uint32_t)(a1), C.uint(a2), C.uint(a3)))
}
func ctest_sub_4C3A60(a1 unsafe.Pointer, a2, a3 uint32, a4 int32) int32 {
	return int32(sub_4C3A60((*C.uint32_t)(a1), C.uint(a2), C.uint(a3), C.int(a4)))
}
func ctest_sub_4C3EB0(a1, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(sub_4C3EB0(C.int(a1), C.int(a2), C.uint(a3), C.int(a4)))
}
func ctest_sub_4C3FC0(a1 uint32) int32 {
	return int32(sub_4C3FC0(C.uint(a1)))
}
func ctest_sub_4C4100(a1 uint32) int32 {
	return int32(sub_4C4100(C.uint(a1)))
}

func ctestvar_dword_5d4594_1321040_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1321040), 4
}
func ctestvar_dword_5d4594_1321204_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1321204), 4
}
func ctestvar_dword_5d4594_1321252_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1321252), 4
}
func ctestvar_dword_5d4594_1320964_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1320964), 4
}
func ctestvar_dword_8531A0_2576_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_8531A0_2576), 4
}
func ctestvar_dword_5d4594_1321244_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1321244), 4
}
func ctestvar_dword_5d4594_1321248_299() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1321248), 4
}
