package legacy

import "unsafe"

func ctest_nox_client_invAlterWeapon_4672C0() {
	nox_client_invAlterWeapon_4672C0()
}
func ctest_sub_467470(a1 int32, a2 float32) int32 {
	return int32(sub_467470(int32(a1), float32(a2)))
}
func ctest_sub_467C10() int32 {
	return int32(sub_467C10())
}
func ctest_nox_xxx_cmdSayDo_46A4B0(a1 unsafe.Pointer, a2 int32) uint32 {
	return uint32(nox_xxx_cmdSayDo_46A4B0((*uint16)(a1), int32(a2)))
}
func ctest_sub_46A7E0(a1 unsafe.Pointer, a2, a3, a4 int32) int32 {
	return int32(sub_46A7E0((*uint32)(a1), int32(a2), int32(a3), int32(a4)))
}
func ctest_sub_46A820(a1, a2, a3, a4 int32) int32 {
	return int32(sub_46A820(int32(a1), int32(a2), int32(a3), int32(a4)))
}
func ctest_sub_46E170(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_46E170((*uint16)(a1)))
}
func ctest_sub_470DE0() int32 {
	return int32(sub_470DE0())
}
func ctest_sub_470E90(a1, a2 int32) int32 {
	return int32(sub_470E90(int32(a1), int32(a2)))
}

func ctestvar_nox_player_netCode_302() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_player_netCode_85319C), 4
}
func ctestvar_nox_windows_arr_302() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_windows_arr_1093036[0]), int(sizeof_nox_window_yyy * 7)
}
