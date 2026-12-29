package legacy

import "unsafe"

func ctest_4776B0(s *uint16) {
	nox_xxx_cursorSetTooltip_4776B0(s)
}

func ctest_478480(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(sub_478480(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_478650(a1, a2 int32, a3 uint32) int32 {
	return int32(sub_478650(int32(a1), int32(a2), uint32(a3)))
}

func ctest_478850(a1 int32, a2 int16, a3, a4 int32) {
	sub_478850(int32(a1), int16(a2), int32(a3), int32(a4))
}

func ctest_478E50(a1, a2 int32, a3 uint32) int32 {
	return int32(sub_478E50(int32(a1), int32(a2), uint32(a3)))
}

func ctest_479280() {
	sub_479280()
}

func ctest_479B00(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(nox_xxx_guiDialog_479B00(int32(a1), int32(a2), a3, int32(a4)))
}

func ctest_480EF0(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_edgeDraw_480EF0(int32(a1), 0, 0, nil, nil, 0, 0, 0, 0, 0)))
}
func ctest_480EF0_full(img unsafe.Pointer, a2, a3 int32, a4, a5 unsafe.Pointer, a6, a7, a8 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_edgeDraw_480EF0(int32(uintptr(img)), int32(a2), int32(a3), (*int32)(a4), (*int32)(a5), int32(a6), int32(a7), int32(a8), 0, 0)))
}
func ctest_sub_476AE0(vp, dr unsafe.Pointer) uintptr {
	return uintptr(sub_476AE0((*nox_draw_viewport_t)(vp), (*nox_drawable)(dr)))
}
func ctest_tileStart_314(pt unsafe.Pointer, shift byte, pitch int) int {
	return tileStart((*uint32)(pt), shift, pitch)
}
func ctest314_setClip(l, t, r, b uint32) (uint32, uint32, uint32, uint32) {
	ol, ot, or, ob := uint32(dword_5d4594_3807140), uint32(dword_5d4594_3807136), uint32(dword_5d4594_3807116), uint32(dword_5d4594_3807152)
	dword_5d4594_3807140 = uint32(l)
	dword_5d4594_3807136 = uint32(t)
	dword_5d4594_3807116 = uint32(r)
	dword_5d4594_3807152 = uint32(b)
	return ol, ot, or, ob
}
func ctest314_setTileView(x, y, w, h, ox, oy, pitch, wpCnt uint32, buf, end unsafe.Pointer) func() {
	o820, o824, o800, o808 := dword_5d4594_3798820, dword_5d4594_3798824, dword_5d4594_3798800, dword_5d4594_3798808
	o836, o840, o804, oWp := dword_5d4594_3798836, dword_5d4594_3798840, dword_5d4594_3798804, nox_xxx_waypointCounterMB_587000_154948
	oPtr, oEnd := nox_video_tileBuf_ptr_3798796, nox_video_tileBuf_end_3798844
	dword_5d4594_3798820 = uint32(x)
	dword_5d4594_3798824 = uint32(y)
	dword_5d4594_3798800 = uint32(w)
	dword_5d4594_3798808 = uint32(h)
	dword_5d4594_3798836 = uint32(ox)
	dword_5d4594_3798840 = uint32(oy)
	dword_5d4594_3798804 = uint32(pitch)
	nox_xxx_waypointCounterMB_587000_154948 = uint32(wpCnt)
	nox_video_tileBuf_ptr_3798796 = buf
	nox_video_tileBuf_end_3798844 = uintptr(end)
	return func() {
		dword_5d4594_3798820, dword_5d4594_3798824, dword_5d4594_3798800, dword_5d4594_3798808 = o820, o824, o800, o808
		dword_5d4594_3798836, dword_5d4594_3798840, dword_5d4594_3798804, nox_xxx_waypointCounterMB_587000_154948 = o836, o840, o804, oWp
		nox_video_tileBuf_ptr_3798796, nox_video_tileBuf_end_3798844 = oPtr, oEnd
	}
}

func ctest314_getShopState() (uint32, uint32, uint32, uint32, uint32) {
	return uint32(dword_5d4594_1098592), uint32(dword_5d4594_1107036),
		uint32(dword_5d4594_1098624), uint32(dword_5d4594_1098628),
		uint32(dword_5d4594_1098580)
}

func ctest314_setShopState(v592, v036, v624, v628, v580 uint32) {
	dword_5d4594_1098592 = uint32(v592)
	dword_5d4594_1107036 = uint32(v036)
	dword_5d4594_1098624 = uint32(v624)
	dword_5d4594_1098628 = uint32(v628)
	dword_5d4594_1098580 = uint32(v580)
}
