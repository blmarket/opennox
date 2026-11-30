package legacy

/*
#include <stdlib.h>
#include "defs.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "memmap.h"

extern void* dword_5d4594_805984;
extern void* nox_alloc_screenParticles_806044;
*/
import "C"
import "unsafe"

func ctest_sub_42AC50(a1 unsafe.Pointer, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_42AC50((*C.uint8_t)(a1), (*C.size_t)(a2)))
}
func ctest_sub_42ADA0(a1, a2 int32, a3 int16, a4 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_42ADA0(C.int(a1), C.int(a2), C.short(a3), (*C.uint)(a4)))
}
func ctest_sub_42B810(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_42B810((*C.short)(a1), (*C.uint)(a2)))
}
func ctest_sub_431270() {
	C.sub_431270()
}
func ctest_nox_client_newScreenParticle_431540(a1, a2, a3, a4, a5, a6 int32, a7, a8, a9, a10 int8) unsafe.Pointer {
	return unsafe.Pointer(C.nox_client_newScreenParticle_431540(
		C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5), C.int(a6),
		C.char(a7), C.char(a8), C.char(a9), C.char(a10),
	))
}
func ctest_nox_client_screenParticlesDraw_431720(rdr unsafe.Pointer) {
	C.nox_client_screenParticlesDraw_431720((*C.nox_draw_viewport_t)(rdr))
}
func ctest_sub_439050(a1 int32, a2 uint32, a3 unsafe.Pointer, a4 uint32) int32 {
	return int32(C.sub_439050(C.int(a1), C.uint(a2), (*C.int)(a3), C.uint(a4)))
}
func ctest_sub_439D00(a1 unsafe.Pointer, a2 int32, a3 uint32, a4 int32) int32 {
	return int32(C.sub_439D00((*C.int)(a1), C.int(a2), C.uint(a3), C.int(a4)))
}
func ctest_free297(p unsafe.Pointer) {
	C.free(p)
}
