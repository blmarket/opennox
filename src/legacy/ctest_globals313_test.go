package legacy

func ctest_4AD5D0(a1, a2 int32, a3 *nox_window, a4 int32) int32 {
	return int32(nox_xxx_windowServerOptionsGeneralProc_4AD5D0(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_4ADF30(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(nox_xxx_windowOptionsProc_4ADF30(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_4AEE30() int64 {
	return int64(sub_4AEE30())
}

func ctest_4B4860(a1, a2, a3, a4 int32) int32 {
	return int32(sub_4B4860(int32(a1), int32(a2), int32(a3), int32(a4)))
}

func ctest_4B4BA0(a1, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(nox_xxx_wndScrollBoxDraw_4B4BA0(int32(a1), int32(a2), uint32(a3), int32(a4)))
}

func ctest_4B5010(a1 int32, a2 uint32, a3, a4 int32) int32 {
	return int32(sub_4B5010(int32(a1), uint32(a2), int32(a3), int32(a4)))
}

func ctest_4B5320(a1 int32, a2 uint32, a3 int32, a4 uint32) int32 {
	return int32(nox_xxx_wndScrollBoxProc_4B5320(int32(a1), uint32(a2), int32(a3), uint32(a4)))
}

func ctest313_getMotd() uint32 {
	return uint32(nox_server_sendMotd_108752)
}

func ctest313_setMotd(v uint32) {
	nox_server_sendMotd_108752 = uint32(v)
}
