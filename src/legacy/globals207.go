package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the draws of the shapes of the minimap (of their lines), and of the circles of the
// sprites, ported to Go. They keep their C names and signatures, for the C code that calls them.

// drawLines draws the lines between the points (each from the previous one), of the result of the
// last one.
func drawLines(pts ...[2]int32) int32 {
	var res int
	for i := 1; i < len(pts); i++ {
		nox_client_drawAddPoint_49F500(int(pts[i-1][0]), int(pts[i-1][1]))
		nox_client_drawAddPoint_49F500(int(pts[i][0]), int(pts[i][1]))
		res = nox_client_drawLineFromPoints_49E4B0()
	}
	return int32(res)
}

func sub_4733B0(a1 *uint32) int32 {
	// The lines of the shape of a hook at the point a1.
	p := (*int2)(unsafe.Pointer(a1))
	x, y := p.field_0, p.field_4
	return drawLines([2]int32{x - 2, y + 4}, [2]int32{x - 2, y - 4}, [2]int32{x + 2, y - 4}, [2]int32{x + 2, y}, [2]int32{x - 2, y})
}

func sub_473420(a1 *uint32) int32 {
	// The lines of the shape of a crown at the point a1.
	p := (*int2)(unsafe.Pointer(a1))
	x, y := p.field_0, p.field_4
	return drawLines([2]int32{x - 4, y + 6}, [2]int32{x - 6, y - 6}, [2]int32{x - 2, y}, [2]int32{x, y - 6},
		[2]int32{x + 2, y}, [2]int32{x + 6, y - 6}, [2]int32{x + 4, y + 6}, [2]int32{x - 4, y + 6})
}

func sub_4730D0(a1 *int2, a2 uint8, a3 int32) int32 {
	// The lines of the shape of the kind a2 (of 0 to 10, of 1 or 2 lines; else none, of the
	// result a2) of the size a3 at the point a1, of the color at 956 of 0x85B3FC, of a zoom of the
	// minimap (at 149232, unsigned) of 2000 at most. Else a pixel of the color, of the result 0.
	cl := int32(memmap.Uint32(0x85B3FC, 956))
	if uint32(nox_xxx_minimap_587000_149232) > 2000 {
		nox_client_drawSetColor_434460(int(cl))
		nox_client_drawPixel_49EFA0(int(a1.field_0), int(a1.field_4))
		return 0
	}
	x, y, s, h := a1.field_0, a1.field_4, a3, a3/2
	line := func(x1, y1, x2, y2 int32) int32 {
		return sub_473380(x1, y1, x2, y2, cl)
	}
	switch a2 {
	case 0:
		return line(x, y+s, x+s, y)
	case 1:
		return line(x, y, x+s, y+s)
	case 2:
		line(x, y+s, x+s, y)
		return line(x, y, x+s, y+s)
	case 3:
		line(x, y, x+h, y+h)
		return line(x, y+s, x+s, y)
	case 4:
		line(x, y, x+s, y+s)
		return line(x+h, y+h, x+s, y)
	case 5:
		line(x, y+s, x+s, y)
		return line(x+h, y+h, x+s, y+s)
	case 6:
		line(x, y, x+s, y+s)
		return line(x, y+s, x+h, y+h)
	case 7:
		line(x, y, x+h, y+h)
		return line(x+h, y+h, x+s, y)
	case 8:
		line(x+h, y+h, x+s, y+s)
		return line(x+h, y+h, x+s, y)
	case 9:
		line(x+h, y+h, x+s, y+s)
		return line(x+h, y+h, x, y+s)
	case 10:
		line(x, y, x+h, y+h)
		return line(x, y+s, x+h, y+h)
	}
	return int32(a2)
}

func nox_xxx_spriteDrawCircleMB_4C32A0(a1, a2, a3, a4 int32) int32 {
	// A circle (of the alpha enabled) of the color a4 at the point (a1, a2), of 16 lines between
	// the points of the table at 192088 of 0x587000 (of pairs of words of 128 bytes, of 16 per unit
	// of the radius a3, unsigned).
	pt := func(off uintptr) (int32, int32) {
		return int32((uint32(a3) * memmap.Uint32(0x587000, off)) >> 4), int32((uint32(a3) * memmap.Uint32(0x587000, off+4)) >> 4)
	}
	x0, y0 := pt(192088)
	nox_client_drawSetColor_434460(int(a4))
	nox_client_drawEnableAlpha_434560(1)
	x, y := x0, y0
	for off := uintptr(192216); off < 194136; off += 128 {
		x1, y1 := pt(off)
		nox_client_drawAddPoint_49F500(int(a1+x), int(a2+y))
		nox_client_drawAddPoint_49F500(int(x1+a1), int(y1+a2))
		nox_client_drawLineFromPoints_49E4B0()
		x, y = x1, y1
	}
	nox_client_drawAddPoint_49F500(int(a1+x0), int(a2+y0))
	nox_client_drawAddPoint_49F500(int(a1+x), int(a2+y))
	nox_client_drawLineFromPoints_49E4B0()
	nox_client_drawEnableAlpha_434560(0)
	return 1
}
