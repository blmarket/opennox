package legacy

/*
#include "defs.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "common__object__modifier.h"
#include "memmap.h"

extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1049864;
extern uint32_t dword_5d4594_1062480;
extern uint32_t dword_5d4594_1062508;
extern uint32_t dword_5d4594_1062512;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];

static uint32_t ctest301_lightng_addr() { return (uint32_t)(uintptr_t)nox_xxx_lightngEffect_4E06F0; }
static uint32_t ctest301_fire_addr() { return (uint32_t)(uintptr_t)nox_xxx_fireEffect_4E0550; }
static uint32_t ctest301_4E0380_addr() { return (uint32_t)(uintptr_t)sub_4E0380; }
*/
import "C"
import "unsafe"

func ctest_sub_461010() {
	C.sub_461010()
}
func ctest_nox_xxx_netAbilityRewardCli_4611E0(a1, a2 int32, a3 unsafe.Pointer) {
	C.nox_xxx_netAbilityRewardCli_4611E0(C.int(a1), C.int(a2), (*C.char)(a3))
}
func ctest_nox_xxx_buttonFindFirstEmptySlot_461250() int32 {
	return int32(C.nox_xxx_buttonFindFirstEmptySlot_461250())
}
func ctest_sub_461B50() unsafe.Pointer {
	return unsafe.Pointer(C.sub_461B50())
}
func ctest_sub_4626C0(a1 int32) float64 {
	return float64(C.sub_4626C0(C.int(a1)))
}
func ctest_sub_462700(a1 int32) float64 {
	return float64(C.sub_462700(C.int(a1)))
}
func ctest_sub_4633B0(a1 int32, a2, a3 unsafe.Pointer) int32 {
	return int32(C.sub_4633B0(C.int(a1), (*C.float)(a2), (*C.float)(a3)))
}
func ctest_sub_464770(a1, a2 int32, a3 uint32) int32 {
	return int32(C.sub_464770(C.int(a1), C.int(a2), C.uint(a3)))
}
func ctest_nox_xxx_clientTradeMB_4657E0(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_clientTradeMB_4657E0((*C.uint32_t)(a1)))
}
func ctest_sub_4658A0(a1 int32, a2 unsafe.Pointer) {
	C.sub_4658A0(C.int(a1), (*C.int2)(a2))
}
func ctest_sub_465CD0(a1 unsafe.Pointer, a2, a3, a4 int32) {
	C.sub_465CD0((*C.uint32_t)(a1), C.int(a2), C.int(a3), C.int(a4))
}
func ctest_sub_466220(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.sub_466220(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_466550(a1 int32, a2 uint32) int32 {
	return int32(C.sub_466550(C.int(a1), C.uint(a2)))
}

func ctest301_fn_lightng() uint32 { return uint32(C.ctest301_lightng_addr()) }
func ctest301_fn_fire() uint32    { return uint32(C.ctest301_fire_addr()) }
func ctest301_fn_4E0380() uint32  { return uint32(C.ctest301_4E0380_addr()) }

func ctestvar_dword_5d4594_1049484_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1049484), 4
}
func ctestvar_dword_5d4594_1049864_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1049864), 4
}
func ctestvar_dword_5d4594_1062480_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1062480), 4
}
func ctestvar_dword_5d4594_1062508_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1062508), 4
}
func ctestvar_dword_5d4594_1062512_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1062512), 4
}
func ctestvar_nox_xxx_aClosewoodengat_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.nox_xxx_aClosewoodengat_587000_133480), 4
}
func ctestvar_invGrid_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.nox_client_inventory_grid_1050020[0]), int(C.sizeof_nox_inventory_cell_t * C.NOX_INVENTORY_CELLS_MAX)
}
