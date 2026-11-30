package legacy

/*
#include "defs.h"
#include "GAME2_1.h"
#include "memmap.h"

extern uint32_t dword_5d4594_1049864;
extern unsigned int nox_player_netCode_85319C;
extern nox_window_yyy nox_windows_arr_1093036[7];
*/
import "C"
import "unsafe"

func ctest_nox_client_invAlterWeapon_4672C0() {
	C.nox_client_invAlterWeapon_4672C0()
}
func ctest_sub_467470(a1 int32, a2 float32) int32 {
	return int32(C.sub_467470(C.int(a1), C.float(a2)))
}
func ctest_sub_467C10() int32 {
	return int32(C.sub_467C10())
}
func ctest_nox_xxx_cmdSayDo_46A4B0(a1 unsafe.Pointer, a2 int32) uint32 {
	return uint32(C.nox_xxx_cmdSayDo_46A4B0((*C.wchar2_t)(a1), C.int(a2)))
}
func ctest_sub_46A7E0(a1 unsafe.Pointer, a2, a3, a4 int32) int32 {
	return int32(C.sub_46A7E0((*C.uint32_t)(a1), C.int(a2), C.int(a3), C.int(a4)))
}
func ctest_sub_46A820(a1, a2, a3, a4 int32) int32 {
	return int32(C.sub_46A820(C.int(a1), C.int(a2), C.int(a3), C.int(a4)))
}
func ctest_sub_46E170(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_46E170((*C.wchar2_t)(a1)))
}
func ctest_sub_470DE0() int32 {
	return int32(C.sub_470DE0())
}
func ctest_sub_470E90(a1, a2 int32) int32 {
	return int32(C.sub_470E90(C.int(a1), C.int(a2)))
}

func ctestvar_nox_player_netCode_302() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.nox_player_netCode_85319C), 4
}
func ctestvar_nox_windows_arr_302() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.nox_windows_arr_1093036[0]), int(C.sizeof_nox_window_yyy * 7)
}
