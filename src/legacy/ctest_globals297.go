package legacy

/*
#include <stdlib.h>
#include "defs.h"

extern uint32_t nox_wol_wnd_gameList_815012;
extern uint32_t dword_5d4594_815016;
extern uint32_t dword_5d4594_815020;
extern uint32_t dword_5d4594_815024;
extern uint32_t dword_5d4594_815028;
extern uint32_t dword_5d4594_815032;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func ctest_sub_42AC50(a1 unsafe.Pointer, a2 unsafe.Pointer) []byte {
	sz := (*C.size_t)(a2)
	var in []byte
	if int32(*sz) > 0 && a1 != nil {
		in = unsafe.Slice((*byte)(a1), *sz)
	}
	return sub_42AC50(in, sz)
}
func ctest_sub_42A8B0(a1 unsafe.Pointer, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_42A8B0((*C.uint8_t)(a1), (*C.int)(a2)))
}
func ctest_sub_42ADA0(a1, a2 int32, a3 int16, a4 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_42ADA0(C.int(a1), C.int(a2), C.short(a3), (*C.uint)(a4)))
}
func ctest_sub_42B810(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_42B810((*C.short)(a1), (*C.uint)(a2)))
}
func ctest_sub_431270() {
	sub_431270()
}
func ctest_nox_client_newScreenParticle_431540(a1, a2, a3, a4, a5, a6 int32, a7, a8, a9, a10 int8) unsafe.Pointer {
	return unsafe.Pointer(nox_client_newScreenParticle_431540(
		C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5), C.int(a6),
		C.char(a7), C.char(a8), C.char(a9), C.char(a10),
	))
}
func ctest_nox_client_screenParticlesDraw_431720(rdr unsafe.Pointer) {
	nox_client_screenParticlesDraw_431720((*C.nox_draw_viewport_t)(rdr))
}
func ctest_sub_439050(a1 int32, a2 uint32, a3 unsafe.Pointer, a4 uint32) int32 {
	return int32(sub_439050(C.int(a1), C.uint(a2), (*C.int)(a3), C.uint(a4)))
}
func ctest_sub_439D00(a1 unsafe.Pointer, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(sub_439D00((*C.int)(a1), C.int(a2), C.uint(a3), C.int(a4)))
}
func ctest_free297(p unsafe.Pointer) {
	alloc.FreePinned(p)
}
func ctest_sub_43AA70() unsafe.Pointer {
	return unsafe.Pointer(sub_43AA70())
}
func ctest_sub_438EF0(a1 unsafe.Pointer, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(sub_438EF0((*C.uint32_t)(a1), C.int(a2), C.uint(a3), C.int(a4)))
}
func ctestvar_gamelist_wins_297() [6]unsafe.Pointer {
	return [6]unsafe.Pointer{
		unsafe.Pointer(&nox_wol_wnd_gameList_815012),
		unsafe.Pointer(&dword_5d4594_815016),
		unsafe.Pointer(&dword_5d4594_815020),
		unsafe.Pointer(&dword_5d4594_815024),
		unsafe.Pointer(&dword_5d4594_815028),
		unsafe.Pointer(&dword_5d4594_815032),
	}
}
