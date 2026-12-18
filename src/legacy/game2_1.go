package legacy

/*
#include "client__draw__staticdraw.h"
*/
import "C"
import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Functions of GAME2_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_4622E0
func sub_4622E0(a1 C.int) C.int {
	p := (*client.Drawable)(intPtr(a1))
	v1, b := p.ObjClass, p.ObjSubClass
	if v1&0x1000000 != 0 && b&2 != 0 {
		return 0
	}
	if v1&0x2000000 != 0 {
		if b&1 != 0 {
			return 1
		}
		switch {
		case b&0x144 != 0:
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
	(*gui.Window)(intPtr(a1)).DrawData().Field0Set(2, a2 != 0)
	return a1
}

//export nox_xxx_wndSetOffsetMB_46AE40
func nox_xxx_wndSetOffsetMB_46AE40(a1, a2, a3 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	(*gui.Window)(intPtr(a1)).DrawData().ImgPtVal = image.Pt(int(a2), int(a3))
	return a1
}

//export nox_xxx_wndSetIcon_46AE60
func nox_xxx_wndSetIcon_46AE60(a1, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	(*gui.Window)(intPtr(a1)).DrawData().BgImageHnd = noxrender.ImageHandle(intPtr(a2))
	return 0
}

//export nox_xxx_wndSetIconLit_46AEA0
func nox_xxx_wndSetIconLit_46AEA0(a1, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	(*gui.Window)(intPtr(a1)).DrawData().HlImageHnd = noxrender.ImageHandle(intPtr(a2))
	return 0
}

//export sub_46AEC0
func sub_46AEC0(a1, a2 C.int) C.int {
	if a1 == 0 {
		return -2
	}
	(*gui.Window)(intPtr(a1)).DrawData().SelImageHnd = noxrender.ImageHandle(intPtr(a2))
	return 0
}

//export sub_46AF40
func sub_46AF40(a1 unsafe.Pointer) unsafe.Pointer {
	if a1 == nil {
		return nil
	}
	return (*gui.Window)(a1).DrawData().FontPtr
}

//export sub_46B630
func sub_46B630(a1 *C.nox_window, a2, a3 C.int) *C.nox_window {
	// The deepest visible window under the point.
	res := (*gui.Window)(unsafe.Pointer(a1))
	for res != nil {
		var found *gui.Window
		for i := res.Field100Ptr; i != nil; i = i.Prev() {
			pos := i.Off
			for v := i.Parent(); v != nil; v = v.Parent() {
				pos = pos.Add(v.Off)
			}
			// The ends are compared unsigned, as in C (int + uint32_t).
			end := pos.Add(i.SizeVal)
			if int(a2) >= pos.X && uint32(a2) <= uint32(end.X) && int(a3) >= pos.Y && uint32(a3) <= uint32(end.Y) && i.Flags&gui.StatusHidden == 0 {
				found = i
				break
			}
		}
		if found == nil {
			break
		}
		res = found
	}
	return (*C.nox_window)(unsafe.Pointer(res))
}

//export nox_xxx_wnd_46C2A0
func nox_xxx_wnd_46C2A0(a1 *C.nox_window) C.int {
	// Whether the window or one of its parents is hidden.
	for p := (*gui.Window)(unsafe.Pointer(a1)); p != nil; p = p.Parent() {
		if p.Flags&gui.StatusHidden != 0 {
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
	p := (*client.Drawable)(unsafe.Pointer(dr))
	draw := p.DrawFuncPtr
	if draw == nil {
		return 0
	}
	v3, v4 := p.ObjFlags, p.ObjClass
	return C.int(bool2int(v3&0x1000 == 0 && v3&1 != 0 && isStaticDraw(draw) && v4&0x80800000 == 0 &&
		(v3&0x48 != 0 || v4&0x400000 != 0) && v3&0x800 == 0))
}

//export nox_xxx_sprite_475740_drawable
func nox_xxx_sprite_475740_drawable(dr *C.nox_drawable) C.int {
	p := (*client.Drawable)(unsafe.Pointer(dr))
	draw := p.DrawFuncPtr
	if draw == nil {
		return 0
	}
	v3, v4 := p.ObjFlags, p.ObjClass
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
	p := (*client.Drawable)(unsafe.Pointer(dr))
	if p.DrawFuncPtr == nil {
		return 0
	}
	v := p.ObjFlags
	return C.int(bool2int(v&0x1000 == 0 && v&0x4000 != 0 && v&0x40 != 0))
}

//export sub_4757D0_drawable
func sub_4757D0_drawable(dr *C.nox_drawable) C.int {
	p := (*client.Drawable)(unsafe.Pointer(dr))
	if p.DrawFuncPtr == nil {
		return 0
	}
	v := p.ObjFlags
	return C.int(bool2int(v&1 == 0 && (p.ObjClass&0x2000 == 0 || v&0x1000000 != 0) && v&0x1000 == 0))
}
