package legacy

/*
#include "GAME3.h"
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME3_3.h"

extern uint32_t nox_server_sendMotd_108752;
*/
import "C"

func ctest_4AD5D0(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(C.nox_xxx_windowServerOptionsGeneralProc_4AD5D0(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_4ADF30(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(C.nox_xxx_windowOptionsProc_4ADF30(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_4AEE30() int64 {
	return int64(C.sub_4AEE30())
}

func ctest_4B4860(a1, a2, a3, a4 int32) int32 {
	return int32(C.sub_4B4860(C.int(a1), C.int(a2), C.int(a3), C.int(a4)))
}

func ctest_4B4BA0(a1, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(C.nox_xxx_wndScrollBoxDraw_4B4BA0(C.int(a1), C.int(a2), C.uint(a3), C.int(a4)))
}

func ctest_4B5010(a1 int32, a2 uint32, a3, a4 int32) int32 {
	return int32(C.sub_4B5010(C.int(a1), C.uint(a2), C.int(a3), C.int(a4)))
}

func ctest_4B5320(a1 int32, a2 uint32, a3 int32, a4 uint32) int32 {
	return int32(C.nox_xxx_wndScrollBoxProc_4B5320(C.int(a1), C.uint(a2), C.int(a3), C.uint(a4)))
}

func ctest313_getMotd() uint32 {
	return uint32(C.nox_server_sendMotd_108752)
}

func ctest313_setMotd(v uint32) {
	C.nox_server_sendMotd_108752 = C.uint32_t(v)
}
