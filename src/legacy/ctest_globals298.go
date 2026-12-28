package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

var (
	ctest298_stub94_calls    int32
	ctest298_stub94_last_msg int32
	ctest298_stub94_last_a3  int32
	ctest298_stub94_ret_str  = [8]uint16{'4', '2', 0}
	ctest298_stub94_ret_mode int32
	ctest298_stub94          = ccall.Register("ctest298_stub94", func(a *ccall.Args) ccall.Ret {
		msg := a.Int32(1)
		a3 := a.Int32(2)
		ctest298_stub94_calls++
		ctest298_stub94_last_msg = msg
		ctest298_stub94_last_a3 = a3
		if ctest298_stub94_ret_mode == 1 && msg == 16413 {
			return ccall.RetPtr(unsafe.Pointer(&ctest298_stub94_ret_str[0]))
		}
		if ctest298_stub94_ret_mode == 2 && msg == 16406 {
			return ccall.RetPtr(unsafe.Pointer(&ctest298_stub94_ret_str[0]))
		}
		return ccall.RetInt32(0)
	})

	ctest298_pts      [128]int32
	ctest298_cnt      int
	ctest298_curve_cb = ccall.Register("ctest298_curve_cb", func(a *ccall.Args) ccall.Ret {
		p0 := (*int2)(a.Ptr(0))
		p1 := (*int2)(a.Ptr(1))
		arg := a.Int32(2)
		if ctest298_cnt+5 <= 128 {
			ctest298_pts[ctest298_cnt] = p0.field_0
			ctest298_cnt++
			ctest298_pts[ctest298_cnt] = p0.field_4
			ctest298_cnt++
			ctest298_pts[ctest298_cnt] = p1.field_0
			ctest298_cnt++
			ctest298_pts[ctest298_cnt] = p1.field_4
			ctest298_cnt++
			ctest298_pts[ctest298_cnt] = arg
			ctest298_cnt++
		}
		return ccall.RetVoid()
	})
)

func ctest_sub_4BA670(a1, a2, a3, a4, a5 int32) {
	sub_4BA670(a1, a2, a3, a4, a5)
}
func ctest_sub_4BEAD0(a1, a2, a3, a4 unsafe.Pointer, a5, a6 int32) {
	sub_4BEAD0((*int2)(a1), (*int2)(a2), (*int2)(a3), (*int2)(a4), a5, a6)
}
func ctest_sub_4BEDE0_pts(a1, a2, a3, a4 unsafe.Pointer, a5 int32, a6 float32, a8 int32) []int32 {
	ctest298_cnt = 0
	sub_4BEDE0((*int2)(a1), (*int2)(a2), (*int2)(a3), (*int2)(a4), a5, a6, int32(uintptr(ctest298_curve_cb)), a8)
	out := make([]int32, ctest298_cnt)
	copy(out, ctest298_pts[:ctest298_cnt])
	return out
}
func ctest_nox_xxx_windowAdvancedServProc_4BDDB0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return nox_xxx_windowAdvancedServProc_4BDDB0(a1, a2, (*int32)(a3), a4)
}
func ctest_sub_4BE330(a1 int32, a2 uint32, a3 unsafe.Pointer, a4 int32) int32 {
	return sub_4BE330(a1, a2, (*int32)(a3), a4)
}
func ctest_sub_4BFB70(a1 int32) {
	sub_4BFB70(a1)
}
func ctest_sub_4BFCD0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return sub_4BFCD0(a1, a2, (*int32)(a3), a4)
}
func ctest_sub_4BFDD0(a1 unsafe.Pointer, a2 int32, a3 uint32) int32 {
	return sub_4BFDD0((*uint32)(a1), a2, a3)
}
func ctest_sub_4BFE40() int32 {
	return sub_4BFE40()
}
func ctest_sub_4C01C0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return sub_4C01C0(a1, a2, (*int32)(a3), a4)
}

func ctestvar_dword_5d4594_1316408() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1316408), 4
}
func ctestvar_dword_5d4594_1313880() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1313880), 4
}
func ctestvar_dword_587000_180476() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_180476), 4
}
func ctestvar_dword_587000_180480() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_180480), 4
}
func ctestvar_dword_5d4594_1316972_298() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1316972), 4
}
func ctestvar_dword_8531A0_2576_298() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_8531A0_2576), 4
}
func ctest_sub_4BE120(a1 unsafe.Pointer) int32 {
	return sub_4BE120(int32(uintptr(a1)))
}
func ctest_sub_4BF7E0(a1 unsafe.Pointer) int16 {
	return sub_4BF7E0((*uint32)(a1))
}
func ctest_stub94_ptr() unsafe.Pointer { return ctest298_stub94 }
func ctest_stub94_reset(mode int32) {
	ctest298_stub94_calls = 0
	ctest298_stub94_last_msg = 0
	ctest298_stub94_last_a3 = 0
	ctest298_stub94_ret_mode = mode
}
func ctest_stub94_calls() int32        { return ctest298_stub94_calls }
func ctest_stub94_str() unsafe.Pointer { return unsafe.Pointer(&ctest298_stub94_ret_str[0]) }
