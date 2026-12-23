package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "nox_wchar.h"

extern uint32_t dword_5d4594_1098592;
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_1098580;
extern uint32_t dword_5d4594_3798820;
extern uint32_t dword_5d4594_3798800;
extern uint32_t dword_5d4594_3798824;
extern uint32_t dword_5d4594_3798808;
extern uint32_t dword_5d4594_3798804;
extern uint32_t dword_5d4594_3798840;
extern uint32_t dword_5d4594_3798836;
extern uint32_t nox_xxx_waypointCounterMB_587000_154948;
extern void* nox_video_tileBuf_ptr_3798796;
extern void* nox_video_tileBuf_end_3798844;
extern uint32_t dword_5d4594_3807116;
extern uint32_t dword_5d4594_3807152;
extern uint32_t dword_5d4594_3807140;
extern uint32_t dword_5d4594_3807136;
*/
import "C"
import "unsafe"

func ctest_4776B0(s *C.wchar2_t) {
	nox_xxx_cursorSetTooltip_4776B0(s)
}

func ctest_478480(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(sub_478480(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_478650(a1, a2 int32, a3 uint32) int32 {
	return int32(sub_478650(C.int(a1), C.int(a2), C.uint(a3)))
}

func ctest_478850(a1 int32, a2 int16, a3, a4 int32) {
	sub_478850(C.int(a1), C.short(a2), C.int(a3), C.int(a4))
}

func ctest_478E50(a1, a2 int32, a3 uint32) int32 {
	return int32(sub_478E50(C.int(a1), C.int(a2), C.uint(a3)))
}

func ctest_479280() {
	sub_479280()
}

func ctest_479B00(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(nox_xxx_guiDialog_479B00(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_480EF0(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_edgeDraw_480EF0(C.int(a1), 0, 0, nil, nil, 0, 0, 0, 0, 0)))
}
func ctest_480EF0_full(img unsafe.Pointer, a2, a3 int32, a4, a5 unsafe.Pointer, a6, a7, a8 int32) uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_edgeDraw_480EF0(C.int(uintptr(img)), C.int(a2), C.int(a3), (*C.int)(a4), (*C.int)(a5), C.int(a6), C.int(a7), C.int(a8), 0, 0)))
}
func ctest_sub_476AE0(vp, dr unsafe.Pointer) uintptr {
	return uintptr(sub_476AE0((*C.nox_draw_viewport_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_tileStart_314(pt unsafe.Pointer, shift byte, pitch int) int {
	return tileStart((*C.uint32_t)(pt), shift, pitch)
}
func ctest314_setClip(l, t, r, b uint32) (uint32, uint32, uint32, uint32) {
	ol, ot, or, ob := uint32(C.dword_5d4594_3807140), uint32(C.dword_5d4594_3807136), uint32(C.dword_5d4594_3807116), uint32(C.dword_5d4594_3807152)
	C.dword_5d4594_3807140 = C.uint32_t(l)
	C.dword_5d4594_3807136 = C.uint32_t(t)
	C.dword_5d4594_3807116 = C.uint32_t(r)
	C.dword_5d4594_3807152 = C.uint32_t(b)
	return ol, ot, or, ob
}
func ctest314_setTileView(x, y, w, h, ox, oy, pitch, wpCnt uint32, buf, end unsafe.Pointer) func() {
	o820, o824, o800, o808 := C.dword_5d4594_3798820, C.dword_5d4594_3798824, C.dword_5d4594_3798800, C.dword_5d4594_3798808
	o836, o840, o804, oWp := C.dword_5d4594_3798836, C.dword_5d4594_3798840, C.dword_5d4594_3798804, C.nox_xxx_waypointCounterMB_587000_154948
	oPtr, oEnd := C.nox_video_tileBuf_ptr_3798796, C.nox_video_tileBuf_end_3798844
	C.dword_5d4594_3798820 = C.uint32_t(x)
	C.dword_5d4594_3798824 = C.uint32_t(y)
	C.dword_5d4594_3798800 = C.uint32_t(w)
	C.dword_5d4594_3798808 = C.uint32_t(h)
	C.dword_5d4594_3798836 = C.uint32_t(ox)
	C.dword_5d4594_3798840 = C.uint32_t(oy)
	C.dword_5d4594_3798804 = C.uint32_t(pitch)
	C.nox_xxx_waypointCounterMB_587000_154948 = C.uint32_t(wpCnt)
	C.nox_video_tileBuf_ptr_3798796 = buf
	C.nox_video_tileBuf_end_3798844 = end
	return func() {
		C.dword_5d4594_3798820, C.dword_5d4594_3798824, C.dword_5d4594_3798800, C.dword_5d4594_3798808 = o820, o824, o800, o808
		C.dword_5d4594_3798836, C.dword_5d4594_3798840, C.dword_5d4594_3798804, C.nox_xxx_waypointCounterMB_587000_154948 = o836, o840, o804, oWp
		C.nox_video_tileBuf_ptr_3798796, C.nox_video_tileBuf_end_3798844 = oPtr, oEnd
	}
}

func ctest314_getShopState() (uint32, uint32, uint32, uint32, uint32) {
	return uint32(C.dword_5d4594_1098592), uint32(C.dword_5d4594_1107036),
		uint32(C.dword_5d4594_1098624), uint32(C.dword_5d4594_1098628),
		uint32(C.dword_5d4594_1098580)
}

func ctest314_setShopState(v592, v036, v624, v628, v580 uint32) {
	C.dword_5d4594_1098592 = C.uint32_t(v592)
	C.dword_5d4594_1107036 = C.uint32_t(v036)
	C.dword_5d4594_1098624 = C.uint32_t(v624)
	C.dword_5d4594_1098628 = C.uint32_t(v628)
	C.dword_5d4594_1098580 = C.uint32_t(v580)
}
