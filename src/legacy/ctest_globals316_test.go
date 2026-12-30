package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/ccall"
)

var testVoiceUpdateCbPtr = ccall.Register("test_voice_update", func(a *ccall.Args) ccall.Ret {
	v := (*nox_audio_voice_t)(a.Ptr(0))
	if v.field_16[0] == 0 {
		v.field_124 = 42
	} else {
		v.field_124 = 43
	}
	return ccall.RetVoid()
})

func ctest_484C00(a1 *spriteLight, a2 int32) int64 {
	return sub_484C00(a1, a2)
}

func ctest_484C30(a1 *spriteLight, a2 int32) int64 {
	return nox_xxx_spriteChangeLightSize_484C30(a1, a2)
}

func ctest_484CE0(a1 *spriteLight, a2 float32) int32 {
	return sub_484CE0(a1, a2)
}

func ctest_484D70(a1 *spriteLight, a2 float32) int32 {
	return nox_xxx_spriteChangeIntensity_484D70_light_intensity(a1, a2)
}

func ctest_4873C0(a3 *nox_audio_channel_t) int32 {
	return sub_4873C0(a3)
}

func ctest_487750(a1 *nox_audio_channel_t) uintptr {
	return uintptr(unsafe.Pointer(sub_487750(a1)))
}

func ctest_487790(a1 *nox_audio_channel_t, a2 int32) int32 {
	return sub_487790(a1, a2)
}

func ctest_487C50(a1 *audioQueue, a2 *uint32) int32 {
	return sub_487C50(a1, a2)
}

func ctest_487D70(a1 *nox_window, a2, a3, a4 int32) int32 {
	return nox_xxx_wndEditProc_487D70(a1, a2, a3, a4)
}

func ctest_488710(a1 int32, a2 uint32, a3 *uint16, a4 int32) int32 {
	return nox_xxx_wndEditProcPre_488710(a1, a2, a3, a4)
}

func ctest_488BD0(a1 uint16) {
	nox_xxx_onChar_488BD0(a1)
}

func ctest_4899C0(srv *nox_gui_server_ent_t) int32 {
	return nox_xxx_checkSomeFlagsOnJoin_4899C0(srv)
}

func ctest_489E70(a1, a2 int32, a3 *nox_window, a4 int32) int32 {
	return nox_xxx_windowMplayFilterProc_489E70(a1, a2, a3, a4)
}

func ctest_489FB0() int32 {
	return sub_489FB0()
}

func ctest316_getFilterState() (uint32, uint32) {
	return dword_5d4594_1193348, dword_5d4594_1193380
}

func ctest316_setFilterState(v348, v380 uint32) {
	dword_5d4594_1193348 = v348
	dword_5d4594_1193380 = v380
}

const ctest316_clientVersCode = uint32(NOX_CLIENT_VERS_CODE)

func testVoiceUpdatePtr() unsafe.Pointer { return testVoiceUpdateCbPtr }
