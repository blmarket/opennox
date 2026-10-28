package legacy

/*
#include "defs.h"
#include "client__draw__staticdraw.h"
*/
import "C"
import "unsafe"

// Functions of GAME2_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_4622E0
func sub_4622E0(a1 C.int) C.int {
	p := intPtr(a1)
	v1 := ldU32(p, 112)
	b := ldU8(p, 116)
	if v1&0x1000000 != 0 && b&2 != 0 {
		return 0
	}
	if v1&0x2000000 != 0 {
		if b&1 != 0 {
			return 1
		}
		switch {
		case ldU32(p, 116)&0x144 != 0:
			return 2
		case b&0x90 != 0:
			return 3
		case b&0x20 != 0:
			return 4
		case b&2 != 0:
			return 8
		case b&8 != 0:
			return 5
		}
	}
	if v1&0x1000000 != 0 {
		if b&4 != 0 {
			return 8
		}
		return 7
	}
	if v1&0x1000 != 0 {
		return 7
	}
	return 9
}

//export sub_464B40
func sub_464B40(a1, a2 C.int) C.int {
	return C.int(bool2int(a1 >= 0 && a1 < 4 && a2 >= 0 && a2 < 21))
}

//export nox_xxx_XorEaxEaxSub_464BA0
func nox_xxx_XorEaxEaxSub_464BA0() C.int { return 0 }

//export nox_xxx_inventoryWndProc_464BB0
func nox_xxx_inventoryWndProc_464BB0(a1, a2 C.int) C.int {
	return C.int(bool2int(a2 != 8 && a2 != 12 && a2 != 16))
}

//export nox_xxx_movEax1Sub_4661C0
func nox_xxx_movEax1Sub_4661C0() C.int { return 1 }

//export nox_xxx_wndRetNULL_46A8A0
func nox_xxx_wndRetNULL_46A8A0() C.int { return 0 }

//export nox_xxx_wndRetNULL_0_46A8B0
func nox_xxx_wndRetNULL_0_46A8B0() C.int { return 0 }

//export sub_46AE10
func sub_46AE10(a1, a2 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	p := intPtr(a1)
	if a2 != 0 {
		stU32(p, 36, ldU32(p, 36)|2)
	} else {
		stU32(p, 36, ldU32(p, 36)&0xFFFFFFFD)
	}
	return a1
}

//export nox_xxx_wndSetOffsetMB_46AE40
func nox_xxx_wndSetOffsetMB_46AE40(a1, a2, a3 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	stU32(intPtr(a1), 96, uint32(a2))
	stU32(intPtr(a1), 100, uint32(a3))
	return a1
}

// wndSetField sets the field at off of the window, or returns -2 for no window.
func wndSetField(a1 C.int, off int, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	stU32(intPtr(a1), off, uint32(a2))
	return 0
}

//export nox_xxx_wndSetIcon_46AE60
func nox_xxx_wndSetIcon_46AE60(a1, a2 C.int) C.int {
	return wndSetField(a1, 60, a2)
}

//export nox_xxx_wndSetIconLit_46AEA0
func nox_xxx_wndSetIconLit_46AEA0(a1, a2 C.int) C.int {
	return wndSetField(a1, 76, a2)
}

//export sub_46AEC0
func sub_46AEC0(a1, a2 C.int) C.int {
	return wndSetField(a1, 92, a2)
}

//export sub_46AF40
func sub_46AF40(a1 unsafe.Pointer) unsafe.Pointer {
	if a1 == nil {
		return nil
	}
	return ldPtr(a1, 236)
}

//export sub_46B630
func sub_46B630(a1 *C.nox_window, a2, a3 C.int) *C.nox_window {
	// The deepest visible window under the point.
	res := unsafe.Pointer(a1)
	for res != nil {
		var found unsafe.Pointer
		for i := ldPtr(res, 400); i != nil; i = ldPtr(i, 388) {
			x, y := ldU32(i, 16), ldU32(i, 20)
			for v := ldPtr(i, 396); v != nil; v = ldPtr(v, 396) {
				x += ldU32(v, 16)
				y += ldU32(v, 20)
			}
			// The ends are compared unsigned, as in C (int + uint32_t).
			if a2 >= C.int(x) && uint32(a2) <= x+ldU32(i, 8) && a3 >= C.int(y) && uint32(a3) <= y+ldU32(i, 12) &&
				ldU8(i, 4)&0x10 == 0 {
				found = i
				break
			}
		}
		if found == nil {
			break
		}
		res = found
	}
	return (*C.nox_window)(res)
}

//export nox_xxx_wnd_46C2A0
func nox_xxx_wnd_46C2A0(a1 *C.nox_window) C.int {
	// Whether the window or one of its parents is hidden.
	for p := unsafe.Pointer(a1); p != nil; p = ldPtr(p, 396) {
		if ldU8(p, 4)&0x10 != 0 {
			return 1
		}
	}
	return C.int(bool2int(a1 == nil))
}

//export sub_46F060
func sub_46F060() C.int { return 0 }

//export nox_xxx_Proc_46F070
func nox_xxx_Proc_46F070() C.int { return 0 }

//export sub_4739E0
func sub_4739E0(a1 *C.uint32_t, a2 *C.int2, a3 *C.int2) C.int {
	vp := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 6)
	a3.field_0 = C.int(uint32(a2.field_0) + vp[0] - vp[4])
	res := a2.field_4
	a3.field_4 = C.int(uint32(res) + vp[1] - vp[5])
	return res
}

//export sub_473A10
func sub_473A10(a1 *C.uint32_t, a2 *C.int2, a3 *C.uint32_t) C.int {
	vp := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 6)
	out := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), 2)
	out[0] = uint32(a2.field_0) + vp[4] - vp[0]
	res := a2.field_4
	out[1] = uint32(res) + vp[5] - vp[1]
	return res
}

// isStaticDraw is whether the draw function is of a static sprite.
func isStaticDraw(fnc unsafe.Pointer) bool {
	return fnc == C.nox_thing_static_draw || fnc == C.nox_thing_static_random_draw
}

//export nox_xxx_sprite_4756E0_drawable
func nox_xxx_sprite_4756E0_drawable(dr *C.nox_drawable) C.int {
	p := unsafe.Pointer(dr)
	draw := ldPtr(p, 300)
	if draw == nil {
		return 0
	}
	v3, v4 := ldU32(p, 120), ldU32(p, 112)
	return C.int(bool2int(v3&0x1000 == 0 && v3&1 != 0 && isStaticDraw(draw) && v4&0x80800000 == 0 &&
		(v3&0x48 != 0 || v4&0x400000 != 0) && v3&0x800 == 0))
}

//export nox_xxx_sprite_475740_drawable
func nox_xxx_sprite_475740_drawable(dr *C.nox_drawable) C.int {
	p := unsafe.Pointer(dr)
	draw := ldPtr(p, 300)
	if draw == nil {
		return 0
	}
	v3, v4 := ldU32(p, 120), ldU32(p, 112)
	if v3&0x1000 != 0 || v3&1 == 0 {
		return 0
	}
	if isStaticDraw(draw) && v4&0x80800000 == 0 && v3&0x800 == 0 && (v3&0x48 != 0 || v4&0x400000 != 0) {
		return 0
	}
	return 1
}

//export nox_xxx_sprite_4757A0_drawable
func nox_xxx_sprite_4757A0_drawable(dr *C.nox_drawable) C.int {
	p := unsafe.Pointer(dr)
	if ldU32(p, 300) == 0 {
		return 0
	}
	v := ldU32(p, 120)
	return C.int(bool2int(v&0x1000 == 0 && v&0x4000 != 0 && v&0x40 != 0))
}

//export sub_4757D0_drawable
func sub_4757D0_drawable(dr *C.nox_drawable) C.int {
	p := unsafe.Pointer(dr)
	if ldU32(p, 300) == 0 {
		return 0
	}
	v := ldU32(p, 120)
	return C.int(bool2int(v&1 == 0 && (ldU32(p, 112)&0x2000 == 0 || v&0x1000000 != 0) && v&0x1000 == 0))
}
