package legacy

/*
#include "defs.h"
#include "GAME3_1.h"
#include "memmap.h"

extern uint32_t dword_5d4594_1316408;
extern uint32_t dword_5d4594_1316412;
extern uint32_t dword_5d4594_1313880;
extern uint32_t dword_587000_180476;
extern uint32_t dword_587000_180480;
extern uint32_t dword_5d4594_1319056;
extern uint32_t dword_5d4594_1319268;

static int ctest298_pts[128];
static int ctest298_cnt = 0;

static void ctest298_curve_cb(int2* p0, int2* p1, int arg) {
	if (ctest298_cnt + 5 <= 128) {
		ctest298_pts[ctest298_cnt++] = p0->field_0;
		ctest298_pts[ctest298_cnt++] = p0->field_4;
		ctest298_pts[ctest298_cnt++] = p1->field_0;
		ctest298_pts[ctest298_cnt++] = p1->field_4;
		ctest298_pts[ctest298_cnt++] = arg;
	}
}

static void ctest298_run_4BEDE0(int2* a1, int2* a2, int2* a3, int2* a4, int a5, float a6, int a8) {
	ctest298_cnt = 0;
	sub_4BEDE0(a1, a2, a3, a4, a5, a6, (int)(uintptr_t)ctest298_curve_cb, a8);
}
static int ctest298_get_cnt() { return ctest298_cnt; }
static int ctest298_get_pt(int i) { return ctest298_pts[i]; }
*/
import "C"
import "unsafe"

func ctest_sub_4BA670(a1, a2, a3, a4, a5 int32) {
	C.sub_4BA670(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5))
}
func ctest_sub_4BEAD0(a1, a2, a3, a4 unsafe.Pointer, a5, a6 int32) {
	C.sub_4BEAD0((*C.int2)(a1), (*C.int2)(a2), (*C.int2)(a3), (*C.int2)(a4), C.int(a5), C.int(a6))
}
func ctest_sub_4BEDE0_pts(a1, a2, a3, a4 unsafe.Pointer, a5 int32, a6 float32, a8 int32) []int32 {
	C.ctest298_run_4BEDE0((*C.int2)(a1), (*C.int2)(a2), (*C.int2)(a3), (*C.int2)(a4), C.int(a5), C.float(a6), C.int(a8))
	n := int(C.ctest298_get_cnt())
	out := make([]int32, n)
	for i := 0; i < n; i++ {
		out[i] = int32(C.ctest298_get_pt(C.int(i)))
	}
	return out
}
func ctest_nox_xxx_windowAdvancedServProc_4BDDB0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.nox_xxx_windowAdvancedServProc_4BDDB0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_4BE330(a1 int32, a2 uint32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.sub_4BE330(C.int(a1), C.uint(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_4BFB70(a1 int32) {
	C.sub_4BFB70(C.int(a1))
}
func ctest_sub_4BFCD0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.sub_4BFCD0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_4BFDD0(a1 unsafe.Pointer, a2 int32, a3 uint32) int32 {
	return int32(C.sub_4BFDD0((*C.uint32_t)(a1), C.int(a2), C.uint(a3)))
}
func ctest_sub_4BFE40() int32 {
	return int32(C.sub_4BFE40())
}
func ctest_sub_4C01C0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.sub_4C01C0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}

func ctestvar_dword_5d4594_1316408() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1316408), 4
}
func ctestvar_dword_5d4594_1313880() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1313880), 4
}
func ctestvar_dword_587000_180476() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_587000_180476), 4
}
func ctestvar_dword_587000_180480() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_587000_180480), 4
}
