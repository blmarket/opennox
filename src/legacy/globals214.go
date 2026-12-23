package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the draws of the tails of the arrows, of the waypoints of the players, and of the
// black powder, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

// drawArrowTail draws the tail of the arrow dr in the viewport vp (from its point at 12, of its
// heights at 104 and 106, to its point of the tail at 432) until the end of the tail (at 356), of
// the colors of the table at off (of 64, of a third of a second each).
func drawArrowTail(vp *C.uint32_t, dr *nox_drawable, off uintptr) {
	v, p := unsafe.Pointer(vp), unsafe.Pointer(dr)
	y0 := uint32(AsDrawableP(p).PosVec.Y)
	x1 := uint32(AsDrawableP(p).PosVec.X) + uint32(asViewportP(v).Screen.Min.X) - uint32(asViewportP(v).World.Min.X)
	y1 := y0 + uint32(asViewportP(v).Screen.Min.Y) - uint32(int16(AsDrawableP(p).ZVal2)) - uint32(int16(AsDrawableP(p).ZVal)) - uint32(asViewportP(v).World.Min.Y)
	dy := AsDrawableP(p).UnionEffect().Field_109 - y0
	x2 := AsDrawableP(p).UnionEffect().Field_108 + uint32(asViewportP(v).Screen.Min.X) - uint32(asViewportP(v).World.Min.X)
	if left := AsDrawableP(p).Deadline - gameFrame(); left != 0 {
		k := int32((left << 6) / (gameFPS() / 3))
		if k >= 64 {
			k = 63
		}
		nox_client_drawSetColor_434460(int(memmap.Int32(0x5D4594, off+4*uintptr(k))))
		nox_client_drawEnableAlpha_434560(1)
		nox_client_drawSetAlpha_434580(0x80)
		nox_client_drawAddPoint_49F500(int(int32(x1)), int(int32(y1-4)))
		nox_client_drawAddPoint_49F500(int(int32(x2)), int(int32(dy+y1-4)))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawEnableAlpha_434560(0)
	}
}

//export nox_thing_arrow_tail_link_draw
func nox_thing_arrow_tail_link_draw(a1 *C.uint32_t, dr *nox_drawable) C.int {
	drawArrowTail(a1, dr, 1313012)
	return 1
}

//export nox_thing_weak_arrow_tail_link_draw
func nox_thing_weak_arrow_tail_link_draw(a1 *C.uint32_t, dr *nox_drawable) C.int {
	drawArrowTail(a1, dr, 1313268)
	return 1
}

//export nox_thing_player_waypoint_draw
func nox_thing_player_waypoint_draw(a1 C.int, dr *nox_drawable) C.int {
	// A circle (of a radius of 10) and a star (of 5 lines between the points of the table of the
	// circles at 192088 of 0x587000, of 10 sixteenths, each of 102 of 256 after the previous one,
	// from twice the frame of the game) of the color at 940 of 0x85B3FC, at the point of dr in the
	// viewport a1.
	v, p := intPtr(a1), unsafe.Pointer(dr)
	cl := memmap.Int32(0x85B3FC, 940)
	x, y := int32(uint32(AsDrawableP(p).PosVec.X)-uint32(asViewportP(v).World.Min.X)), int32(uint32(AsDrawableP(p).PosVec.Y)-uint32(asViewportP(v).World.Min.Y))
	nox_xxx_spriteDrawCircleMB_4C32A0(C.int(x), C.int(y), 10, C.int(cl))
	k := uint32(uint8(2 * uint8(gameFrame())))
	nox_client_drawEnableAlpha_434560(1)
	nox_client_drawSetColor_434460(int(cl))
	pt := func(k uint32) (int, int) {
		return int(x + 10*memmap.Int32(0x587000, uintptr(192088+8*k))/16), int(y + 10*memmap.Int32(0x587000, uintptr(192092+8*k))/16)
	}
	for i := 0; i < 5; i++ {
		next := (k + 102) % 256
		x1, y1 := pt(k)
		x2, y2 := pt(next)
		nox_client_drawAddPoint_49F500(x1, y1)
		nox_client_drawAddPoint_49F500(x2, y2)
		nox_client_drawLineFromPoints_49E4B0()
		k = next
	}
	nox_client_drawEnableAlpha_434560(0)
	return 1
}

//export nox_thing_black_powder_draw
func nox_thing_black_powder_draw(a1 *C.uint32_t, dr *nox_drawable) C.int {
	// The grains of the powder (of 4 squares of the color at 956 of 0x85B3FC) at the point of dr in
	// the viewport a1.
	v, p := unsafe.Pointer(a1), unsafe.Pointer(dr)
	x := int32(uint32(asViewportP(v).Screen.Min.X) + uint32(AsDrawableP(p).PosVec.X) - uint32(asViewportP(v).World.Min.X))
	y := int32(uint32(AsDrawableP(p).PosVec.Y) + uint32(asViewportP(v).Screen.Min.Y) - uint32(asViewportP(v).World.Min.Y))
	nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 956)))
	nox_client_drawRectFilledOpaque_49CE30(int(x-1), int(y-1), 3, 3)
	nox_client_drawRectFilledOpaque_49CE30(int(x-5), int(y), 1, 1)
	nox_client_drawRectFilledOpaque_49CE30(int(x), int(y+7), 1, 1)
	nox_client_drawRectFilledOpaque_49CE30(int(x+8), int(y-2), 1, 1)
	return 1
}
