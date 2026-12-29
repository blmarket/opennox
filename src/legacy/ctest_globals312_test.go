package legacy

import "unsafe"

func ctest_4A4970() int32 {
	return int32(sub_4A4970())
}

func ctest_4A6B50(s *uint16) int32 {
	return int32(sub_4A6B50(s))
}

func ctest_4A7270(a1, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(sub_4A7270(int32(a1), int32(a2), uint32(a3), int32(a4)))
}

func ctest_4A7330(a1, a2 int32, a3 *int32, a4 uint32) int32 {
	return int32(sub_4A7330(int32(a1), int32(a2), a3, uint32(a4)))
}

func ctest_4A84E0(a1 *uint32, a2, a3, a4 int32) int32 {
	return int32(nox_xxx_wndRadioButtonProc_4A84E0(a1, int32(a2), int32(a3), int32(a4)))
}

func ctest_4A93C0(a1, a2 int32, a3 *uint16, a4 int32) int32 {
	return int32(nox_xxx_wndRadioButtonProcPre_4A93C0(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_4AABE0(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(sub_4AABE0(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_4AB390(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(sub_4AB390(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest312_getAnim1307732() unsafe.Pointer {
	return unsafe.Pointer(nox_wnd_xxx_1307732)
}

func ctest312_setAnim1307732(p unsafe.Pointer) {
	nox_wnd_xxx_1307732 = (*nox_gui_animation)(p)
}

func ctest312_getWndBits() uint32 {
	return uint32(nox_xxx_normalWndBits_587000_172880)
}

func ctest312_setWndBits(v uint32) {
	nox_xxx_normalWndBits_587000_172880 = uint32(v)
}

func ctest312_getFullScreen() int32 {
	return int32(nox_video_getFullScreen())
}

func ctest312_setFullScreen(v int32) {
	nox_video_setFullScreen(int(v))
}

func ctest312_getCutSize() int32 {
	return int32(nox_video_getCutSize_4766D0())
}

func ctest312_setCutSize(v int32) {
	nox_video_setCutSize_4766A0(int(v))
}
