package legacy

/*
#include <stdint.h>
extern uint32_t nox_color_white_2523948;
*/
import "C"
import (
	"math"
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
	h := uint32(int16(AsDrawableP(p).ZVal))
	x1 := int(int32(uint32(AsDrawableP(p).PosVec.X) + uint32(asViewportP(v).Screen.Min.X) - uint32(asViewportP(v).World.Min.X)))
	y1 := int(int32(uint32(asViewportP(v).Screen.Min.Y) + uint32(AsDrawableP(p).PosVec.Y) - uint32(asViewportP(v).World.Min.Y) - h))
	x2 := int(int32(uint32(asViewportP(v).Screen.Min.X) + AsDrawableP(p).Field_8 - uint32(asViewportP(v).World.Min.X)))
	y2 := int(int32(uint32(asViewportP(v).Screen.Min.Y) + AsDrawableP(p).Field_9 - uint32(asViewportP(v).World.Min.Y) - h))
	dx, dy := int32(uint32(AsDrawableP(p).PosVec.X)-AsDrawableP(p).Field_8), int32(uint32(AsDrawableP(p).PosVec.Y)-AsDrawableP(p).Field_9)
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
	type particle215 struct {
		_        [124]byte
		UpdateFn unsafe.Pointer
	}
	p := unsafe.Pointer(dr)
	part := u32Ptr(AsDrawableP(p).UnionEffect().Field_108)
	AsDrawableP(p).PosVec.X = int(math.Float32bits(AsObjectP(part).VelVec.X) >> 16)
	AsDrawableP(p).PosVec.Y = int(math.Float32bits(AsObjectP(part).VelVec.Y) >> 16)
	if fnc := (*particle215)(part).UpdateFn; fnc != nil {
		ccall.CallVoidPtr(fnc, part)
	}
	return 1
}
