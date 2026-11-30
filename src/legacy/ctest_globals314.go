package legacy

/*
#include "GAME2_2.h"
#include "GAME1.h"
#include "GAME2.h"
#include "GAME3.h"

extern uint32_t dword_5d4594_1098592;
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_1098580;
*/
import "C"
import "unsafe"

func ctest_4776B0(s *C.wchar2_t) {
	C.nox_xxx_cursorSetTooltip_4776B0(s)
}

func ctest_478480(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(C.sub_478480(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_478650(a1, a2 int32, a3 uint32) int32 {
	return int32(C.sub_478650(C.int(a1), C.int(a2), C.uint(a3)))
}

func ctest_478850(a1 int32, a2 int16, a3, a4 int32) {
	C.sub_478850(C.int(a1), C.short(a2), C.int(a3), C.int(a4))
}

func ctest_478E50(a1, a2 int32, a3 uint32) int32 {
	return int32(C.sub_478E50(C.int(a1), C.int(a2), C.uint(a3)))
}

func ctest_479280() {
	C.sub_479280()
}

func ctest_479B00(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(C.nox_xxx_guiDialog_479B00(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_480EF0(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_edgeDraw_480EF0(C.int(a1), 0, 0, nil, nil, 0, 0, 0, 0, 0)))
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
