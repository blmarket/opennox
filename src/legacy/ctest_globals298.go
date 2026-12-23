package legacy

/*
#include "defs.h"

extern uint32_t dword_5d4594_1316408;
extern uint32_t dword_5d4594_1313880;
extern uint32_t dword_5d4594_1316972;
extern uint32_t dword_5d4594_1316708;
extern uint32_t dword_587000_180476;
extern uint32_t dword_587000_180480;
extern uint32_t dword_8531A0_2576;

static int ctest298_stub94_calls = 0;
static int ctest298_stub94_last_msg = 0;
static int ctest298_stub94_last_a3 = 0;
static uint16_t ctest298_stub94_ret_str[8] = {'4', '2', 0};
static int ctest298_stub94_ret_mode = 0;

static int ctest298_stub94(void* w, int msg, int a3, int a4) {
	(void)w; (void)a4;
	ctest298_stub94_calls++;
	ctest298_stub94_last_msg = msg;
	ctest298_stub94_last_a3 = a3;
	if (ctest298_stub94_ret_mode == 1 && msg == 16413) {
		return (int)(uintptr_t)ctest298_stub94_ret_str;
	}
	if (ctest298_stub94_ret_mode == 2 && msg == 16406) {
		return (int)(uintptr_t)ctest298_stub94_ret_str;
	}
	return 0;
}
static void* ctest298_stub94_ptr() { return (void*)ctest298_stub94; }
static void ctest298_stub94_reset(int mode) { ctest298_stub94_calls = 0; ctest298_stub94_last_msg = 0; ctest298_stub94_last_a3 = 0; ctest298_stub94_ret_mode = mode; }
static int ctest298_stub94_get_calls() { return ctest298_stub94_calls; }
static uint16_t* ctest298_stub94_str() { return ctest298_stub94_ret_str; }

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
static int ctest298_cb_addr() { return (int)(uintptr_t)ctest298_curve_cb; }
static void ctest298_reset_cnt() { ctest298_cnt = 0; }
static int ctest298_get_cnt() { return ctest298_cnt; }
static int ctest298_get_pt(int i) { return ctest298_pts[i]; }
*/
import "C"
import "unsafe"

func ctest_sub_4BA670(a1, a2, a3, a4, a5 int32) {
	sub_4BA670(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5))
}
func ctest_sub_4BEAD0(a1, a2, a3, a4 unsafe.Pointer, a5, a6 int32) {
	sub_4BEAD0((*C.int2)(a1), (*C.int2)(a2), (*C.int2)(a3), (*C.int2)(a4), C.int(a5), C.int(a6))
}
func ctest_sub_4BEDE0_pts(a1, a2, a3, a4 unsafe.Pointer, a5 int32, a6 float32, a8 int32) []int32 {
	C.ctest298_reset_cnt()
	sub_4BEDE0((*C.int2)(a1), (*C.int2)(a2), (*C.int2)(a3), (*C.int2)(a4), C.int(a5), C.float(a6), C.ctest298_cb_addr(), C.int(a8))
	n := int(C.ctest298_get_cnt())
	out := make([]int32, n)
	for i := 0; i < n; i++ {
		out[i] = int32(C.ctest298_get_pt(C.int(i)))
	}
	return out
}
func ctest_nox_xxx_windowAdvancedServProc_4BDDB0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(nox_xxx_windowAdvancedServProc_4BDDB0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_4BE330(a1 int32, a2 uint32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4BE330(C.int(a1), C.uint(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_4BFB70(a1 int32) {
	sub_4BFB70(C.int(a1))
}
func ctest_sub_4BFCD0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4BFCD0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_4BFDD0(a1 unsafe.Pointer, a2 int32, a3 uint32) int32 {
	return int32(sub_4BFDD0((*C.uint32_t)(a1), C.int(a2), C.uint(a3)))
}
func ctest_sub_4BFE40() int32 {
	return int32(sub_4BFE40())
}
func ctest_sub_4C01C0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4C01C0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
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
func ctestvar_dword_5d4594_1316972_298() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1316972), 4
}
func ctestvar_dword_8531A0_2576_298() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_8531A0_2576), 4
}
func ctest_sub_4BE120(a1 unsafe.Pointer) int32 {
	return int32(sub_4BE120(C.int(uintptr(a1))))
}
func ctest_sub_4BF7E0(a1 unsafe.Pointer) int16 {
	return int16(sub_4BF7E0((*C.uint32_t)(a1)))
}
func ctest_stub94_ptr() unsafe.Pointer    { return C.ctest298_stub94_ptr() }
func ctest_stub94_reset(mode int32)       { C.ctest298_stub94_reset(C.int(mode)) }
func ctest_stub94_calls() int32           { return int32(C.ctest298_stub94_get_calls()) }
func ctest_stub94_str() unsafe.Pointer    { return unsafe.Pointer(C.ctest298_stub94_str()) }
