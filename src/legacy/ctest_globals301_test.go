package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"unsafe"
)

func ctest_sub_461010() {
	sub_461010()
}
func ctest_nox_xxx_netAbilityRewardCli_4611E0(a1, a2 int32, a3 unsafe.Pointer) {
	nox_xxx_netAbilityRewardCli_4611E0(a1, a2, (*int8)(a3))
}
func ctest_nox_xxx_buttonFindFirstEmptySlot_461250() int32 {
	return nox_xxx_buttonFindFirstEmptySlot_461250()
}
func ctest_sub_461B50() unsafe.Pointer {
	return unsafe.Pointer(sub_461B50())
}
func ctest_sub_4626C0(a1 *client.Drawable) float64 {
	return sub_4626C0(a1)
}
func ctest_sub_462700(a1 *client.Drawable) float64 {
	return sub_462700(a1)
}
func ctest_sub_4633B0(a1 int32, a2, a3 unsafe.Pointer) int32 {
	return sub_4633B0(a1, (*float32)(a2), (*float32)(a3))
}
func ctest_sub_464770(a1, a2 int32, a3 uint32) int32 {
	return sub_464770(a1, a2, a3)
}
func ctest_nox_xxx_clientTradeMB_4657E0(a1 *int2) int8 {
	return nox_xxx_clientTradeMB_4657E0(a1)
}
func ctest_sub_4658A0(a1 int32, a2 *int2) {
	sub_4658A0(a1, a2)
}
func ctest_sub_465CD0(a1 *int2, a2, a3, a4 int32) {
	sub_465CD0(a1, a2, a3, a4)
}
func ctest_sub_466220(a1, a2 int32, a3 *nox_window, a4 int32) int32 {
	return sub_466220(a1, a2, a3, a4)
}
func ctest_sub_466550(a1 int32, a2 uint32) int32 {
	return sub_466550(a1, a2)
}

func ctest301_fn_lightng() uint32 { return uint32(uintptr(unsafe.Pointer(modifDamageFuncLightning))) }
func ctest301_fn_fire() uint32    { return uint32(uintptr(unsafe.Pointer(modifDamageFuncFire))) }
func ctest301_fn_4E0380() uint32 {
	return uint32(uintptr(unsafe.Pointer(modifDefendFuncDurabilityMultiplier)))
}

func ctestvar_dword_5d4594_1049484_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1049484), 4
}
func ctestvar_dword_5d4594_1049864_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1049864), 4
}
func ctestvar_dword_5d4594_1062480_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062480), 4
}
func ctestvar_dword_5d4594_1062508_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062508), 4
}
func ctestvar_dword_5d4594_1062512_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062512), 4
}
func ctestvar_nox_xxx_aClosewoodengat_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_xxx_aClosewoodengat_587000_133480), 4
}
func ctestvar_invGrid_301() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_client_inventory_grid_1050020[0]), int(sizeof_nox_inventory_cell_t * NOX_INVENTORY_CELLS_MAX)
}
