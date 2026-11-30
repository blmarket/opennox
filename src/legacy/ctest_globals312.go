package legacy

/*
#include "GAME3.h"
#include "GAME1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME3_3.h"

extern nox_gui_animation* nox_wnd_xxx_1307732;
extern uint32_t nox_xxx_normalWndBits_587000_172880;
extern int nox_video_getFullScreen();
extern void nox_video_setFullScreen(int v);
extern int nox_video_getCutSize_4766D0();
extern void nox_video_setCutSize_4766A0(int v);
*/
import "C"
import "unsafe"

func ctest_4A4970() int32 {
	return int32(C.sub_4A4970())
}

func ctest_4A6B50(s *C.wchar2_t) int32 {
	return int32(C.sub_4A6B50(s))
}

func ctest_4A7270(a1, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(C.sub_4A7270(C.int(a1), C.int(a2), C.uint(a3), C.int(a4)))
}

func ctest_4A7330(a1, a2 int32, a3 *C.int, a4 uint32) int32 {
	return int32(C.sub_4A7330(C.int(a1), C.int(a2), a3, C.uint(a4)))
}

func ctest_4A84E0(a1 *C.uint32_t, a2, a3, a4 int32) int32 {
	return int32(C.nox_xxx_wndRadioButtonProc_4A84E0(a1, C.int(a2), C.int(a3), C.int(a4)))
}

func ctest_4A93C0(a1, a2 int32, a3 *C.wchar2_t, a4 int32) int32 {
	return int32(C.nox_xxx_wndRadioButtonProcPre_4A93C0(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_4AABE0(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(C.sub_4AABE0(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_4AB390(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(C.sub_4AB390(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest312_getAnim1307732() unsafe.Pointer {
	return unsafe.Pointer(C.nox_wnd_xxx_1307732)
}

func ctest312_setAnim1307732(p unsafe.Pointer) {
	C.nox_wnd_xxx_1307732 = (*C.nox_gui_animation)(p)
}

func ctest312_getWndBits() uint32 {
	return uint32(C.nox_xxx_normalWndBits_587000_172880)
}

func ctest312_setWndBits(v uint32) {
	C.nox_xxx_normalWndBits_587000_172880 = C.uint32_t(v)
}

func ctest312_getFullScreen() int32 {
	return int32(C.nox_video_getFullScreen())
}

func ctest312_setFullScreen(v int32) {
	C.nox_video_setFullScreen(C.int(v))
}

func ctest312_getCutSize() int32 {
	return int32(C.nox_video_getCutSize_4766D0())
}

func ctest312_setCutSize(v int32) {
	C.nox_video_setCutSize_4766A0(C.int(v))
}
