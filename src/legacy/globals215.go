package legacy

/*
#include <stdint.h>
extern uint32_t nox_color_white_2523948;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the draws of the spits of the spiders and of the particles, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export nox_thing_spider_spit_draw
func nox_thing_spider_spit_draw(a1 *C.uint32_t, dr *nox_drawable) C.int {
	// The spit from the point of dr (at 12, of its height at 104, signed) to its point at 32, in
	// the viewport a1: of 2 lines (of their sides of the larger distance) and a square of the color
	// at 956 of 0x85B3FC, then of a line and a square of the white color.
	v, p := unsafe.Pointer(a1), unsafe.Pointer(dr)
	h := uint32(int16(ldU16(p, 104)))
	x1 := int(int32(ldU32(p, 12) + ldU32(v, 0) - ldU32(v, 16)))
	y1 := int(int32(ldU32(v, 4) + ldU32(p, 16) - ldU32(v, 20) - h))
	x2 := int(int32(ldU32(v, 0) + ldU32(p, 32) - ldU32(v, 16)))
	y2 := int(int32(ldU32(v, 4) + ldU32(p, 36) - ldU32(v, 20) - h))
	dx, dy := int32(ldU32(p, 12)-ldU32(p, 32)), int32(ldU32(p, 16)-ldU32(p, 36))
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	nox_client_drawSetColor_434460(int(memmap.Int32(0x85B3FC, 956)))
	if dx <= dy {
		nox_client_drawAddPoint_49F500(x1+1, y1)
		nox_client_drawAddPoint_49F500(x2-1, y2)
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(x1-1, y1)
		nox_client_drawAddPoint_49F500(x2-1, y2)
	} else {
		nox_client_drawAddPoint_49F500(x1, y1+1)
		nox_client_drawAddPoint_49F500(x2, y2+1)
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(x1, y1+1)
		nox_client_drawAddPoint_49F500(x2, y2-1)
	}
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawRectFilledOpaque_49CE30(x1-1, y1-1, 4, 4)
	nox_client_drawSetColor_434460(int(int32(C.nox_color_white_2523948)))
	nox_client_drawAddPoint_49F500(x1, y1)
	nox_client_drawAddPoint_49F500(x2, y2)
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawRectFilledOpaque_49CE30(x1, y1, 2, 2)
	return 1
}

//export nox_thing_particle_draw
func nox_thing_particle_draw(a1 C.int, dr *nox_drawable) C.int {
	// The point of the drawable dr (at 12) of its particle (at 432: of its point at 80, of 16 bits
	// of fractions), and the update of the particle (by its function at 124, of any).
	p := unsafe.Pointer(dr)
	part := ldPtr(p, 432)
	stU32(p, 12, ldU32(part, 80)>>16)
	stU32(p, 16, ldU32(part, 84)>>16)
	if fnc := ldPtr(part, 124); fnc != nil {
		ccall.CallVoidPtr(fnc, part)
	}
	return 1
}
