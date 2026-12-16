package legacy

/*
#include <stdint.h>
extern uint32_t nox_xxx_minimap_587000_149232;
*/
import "C"
import "unsafe"

// Functions of the draws of the points of the minimap, of the lines and the circles, and of the
// image of the window of the chat mode, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export sub_4720C0
func sub_4720C0(a1, a2 C.int) C.int {
	// A cross of pixels of 3 by 3, from the point.
	nox_client_drawPixel_49EFA0(int(a1+1), int(a2))
	nox_client_drawRectFilledOpaque_49CE30(int(a1), int(a2+1), 3, 1)
	nox_client_drawPixel_49EFA0(int(a1+1), int(a2+2))
	return 0
}

//export sub_473380
func sub_473380(a1, a2, a3, a4, a5 C.int) C.int {
	// A line of the color a5, from the point (a1, a2) to the point (a3, a4).
	nox_client_drawSetColor_434460(int(a5))
	nox_client_drawAddPoint_49F500(int(a1), int(a2))
	nox_client_drawAddPoint_49F500(int(a3), int(a4))
	return C.int(nox_client_drawLineFromPoints_49E4B0())
}

//export nox_video_drawCircleRad3_4734F0
func nox_video_drawCircleRad3_4734F0(a1 *C.int) {
	// A circle of a radius of 3, at the point a1.
	p := unsafe.Slice(a1, 2)
	nox_video_drawCircle_4B0B90(int(p[0]), int(p[1]), 3)
}

//export nox_client_drawRectLines_473510
func nox_client_drawRectLines_473510(a1, a2, a3, a4 C.int) C.int {
	// The lines of the top, the right and the bottom of the rectangle at (a1, a2) of the size (a3,
	// a4), of the line of the bottom drawn or not.
	x, y := a1+a3-1, a4-1+a2
	nox_client_drawAddPoint_49F500(int(a1), int(a2))
	nox_client_drawAddPoint_49F500(int(x), int(a2))
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawAddPoint_49F500(int(x), int(a2))
	nox_client_drawAddPoint_49F500(int(x), int(y))
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawAddPoint_49F500(int(x), int(y))
	nox_client_drawAddPoint_49F500(int(a1), int(y))
	return C.int(nox_client_drawLineFromPoints_49E4B0())
}

// minimapPointRad is the radius of the points of the minimap (from the radius base) of its zoom at
// 149232: of a zoom past 1200, of 1 more below 1750; else of 2 more.
func minimapPointRad(base int) int {
	if z := uint32(C.nox_xxx_minimap_587000_149232); z > 1200 {
		if z < 1750 {
			return base + 1
		}
		return base
	}
	return base + 2
}

//export nox_xxx_minimapDrawPoint_473570
func nox_xxx_minimapDrawPoint_473570(a1, a2 C.int) {
	nox_xxx_drawPointMB_499B70(int(a1), int(a2), minimapPointRad(2))
}

//export sub_4735C0
func sub_4735C0(a1, a2 C.int) {
	nox_xxx_drawPointMB_499B70(int(a1), int(a2), minimapPointRad(4))
}

//export nox_xxx_guiChatMode_4456E0
func nox_xxx_guiChatMode_4456E0(a1 *C.int) C.int {
	drawWinImage(unsafe.Pointer(a1))
	return 1
}
