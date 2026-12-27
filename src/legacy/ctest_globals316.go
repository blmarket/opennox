package legacy

/*
#include "GAME3.h"

extern uint32_t dword_5d4594_1193348;
extern uint32_t dword_5d4594_1193380;
static void test_voice_update(int voice) {
	nox_audio_voice_t* v = (nox_audio_voice_t*)voice;
	v->field_124 = v->field_16[0] == 0 ? 42 : 43;
}
static void* test_voice_update_ptr(void) { return test_voice_update; }
*/
import "C"
import "unsafe"

func ctest_484C00(a1, a2 int32) int64 {
	return int64(sub_484C00(C.int(a1), C.int(a2)))
}

func ctest_484C30(a1, a2 int32) int64 {
	return int64(nox_xxx_spriteChangeLightSize_484C30(C.int(a1), C.int(a2)))
}

func ctest_484CE0(a1 int32, a2 float32) int32 {
	return int32(sub_484CE0(C.int(a1), C.float(a2)))
}

func ctest_484D70(a1 int32, a2 float32) int32 {
	return int32(nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(a1), C.float(a2)))
}

func ctest_4873C0(a3 int32) int32 {
	return int32(sub_4873C0(C.int(a3)))
}

func ctest_487750(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(sub_487750(C.int(a1))))
}

func ctest_487790(a1, a2 int32) int32 {
	return int32(sub_487790(C.int(a1), C.int(a2)))
}

func ctest_487C50(a1 int32, a2 *C.uint32_t) int32 {
	return int32(sub_487C50(C.int(a1), a2))
}

func ctest_487D70(a1 *C.nox_window, a2, a3, a4 int32) int32 {
	return int32(nox_xxx_wndEditProc_487D70(a1, C.int(a2), C.int(a3), C.int(a4)))
}

func ctest_488710(a1 int32, a2 uint32, a3 *C.wchar2_t, a4 int32) int32 {
	return int32(nox_xxx_wndEditProcPre_488710(C.int(a1), C.uint(a2), a3, C.int(a4)))
}

func ctest_488BD0(a1 uint16) {
	nox_xxx_onChar_488BD0(C.ushort(a1))
}

func ctest_4899C0(srv *C.nox_gui_server_ent_t) int32 {
	return int32(nox_xxx_checkSomeFlagsOnJoin_4899C0(srv))
}

func ctest_489E70(a1, a2 int32, a3 *C.int, a4 int32) int32 {
	return int32(nox_xxx_windowMplayFilterProc_489E70(C.int(a1), C.int(a2), a3, C.int(a4)))
}

func ctest_489FB0() int32 {
	return int32(sub_489FB0())
}

func ctest316_getFilterState() (uint32, uint32) {
	return uint32(dword_5d4594_1193348), uint32(dword_5d4594_1193380)
}

func ctest316_setFilterState(v348, v380 uint32) {
	dword_5d4594_1193348 = C.uint32_t(v348)
	dword_5d4594_1193380 = C.uint32_t(v380)
}

const ctest316_clientVersCode = uint32(C.NOX_CLIENT_VERS_CODE)

func testVoiceUpdatePtr() unsafe.Pointer { return C.test_voice_update_ptr() }
