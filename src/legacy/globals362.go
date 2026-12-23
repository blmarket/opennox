package legacy

/*
#include "GAME4_2.h"
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_527380
func sub_527380(p *C.float) C.int {
	pos := (*C.float2)(unsafe.Pointer(p))
	x, y := int(float64(pos.field_0)*0.043478262), int(float64(pos.field_4)*0.043478262)
	for _, pt := range []image.Point{{X: x, Y: y}, {X: x - 1, Y: y}, {X: x, Y: y - 1}} {
		if pt.X > 0 && pt.X < 255 && pt.Y > 0 && pt.Y < 255 {
			mapGenRebuildWalls(pt.X, pt.Y)
		}
	}
	return 1
}

//export sub_527450
func sub_527450(point *C.uint32_t) C.int {
	xy := (*C.int2)(unsafe.Pointer(point))
	return mapGenRebuildWalls(int(xy.field_0), int(xy.field_4))
}

func mapGenRebuildWalls(x, y int) C.int {
	left, top := max(0, x-1)&0xfffe, max(0, y-1)&0xfffe
	walls := &GetServer().S().Walls
	for j := top; j <= top+4; j++ {
		for i := left; i <= left+4; i++ {
			pt := image.Pt(i, j)
			if wall := walls.GetWallAtGrid(pt); wall != nil && wall.Flags4&0x8c == 0 {
				if wall.Data != nil {
					sub_4107A0(wall.Data)
					wall.Data = nil
				}
				walls.DeleteAtGrid(pt)
			}
		}
	}
	// Each tile cell contributes to two wall vertices on the rotated grid.
	// The two masks use opposite orderings for their shared tile halves.
	filled := func(i, j int, second bool) int {
		if i < 0 || j < 0 {
			return 0
		}
		row := unsafe.Slice(C.ptr_5D4594_2650668, i+1)[i]
		cell := &unsafe.Slice(row, j+1)[j]
		if second {
			return bool2int(cell.field_6 != 255)
		}
		return bool2int(cell.field_1 != 255)
	}
	for j := top; j <= top+4 && j < 256; j += 2 {
		for i := left; i <= left+4 && i < 256; i += 2 {
			col, row := i/2, j/2
			above := filled(col, row-1, true)
			west := filled(col-1, row, false)
			even := west | filled(col, row, false)<<1 | above<<2 | filled(col, row, true)<<3
			odd := filled(col-1, row-1, true) | above<<1 | filled(col-1, row-1, false)<<2 | west<<3
			mapGenWallVertex(image.Pt(i, j), even)
			mapGenWallVertex(image.Pt(i-1, j-1), odd)
		}
	}
	return C.int(left + 6)
}

func mapGenWallVertex(pt image.Point, mask int) {
	dir := memmap.Uint32(0x587000, 255052+4*uintptr(mask))
	if dir == 255 {
		return
	}
	walls := &GetServer().S().Walls
	wall := walls.GetWallAtGrid(pt)
	tile := memmap.Uint32(0x973F18, 35948)
	if wall == nil {
		wall = walls.CreateAtGrid(pt)
		if wall != nil {
			wall.Tile1 = byte(tile)
		}
	} else if wall.Flags4&0x8c != 0 || uint32(wall.Dir0) == dir || uint32(wall.Tile1) == tile {
		return
	}
	if wall != nil {
		wall.Dir0 = byte(dir)
		wall.Field2 = 0
		if wall.Dir0 <= 1 {
			wall.Field2 = wall.X5 % nox_xxx_map_410E00(int(wall.Tile1))
		}
	}
}
