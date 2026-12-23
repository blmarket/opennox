package legacy

/*
#include "GAME3_3.h"
extern uint32_t dword_5d4594_3835368, dword_5d4594_3835372;
extern uint32_t dword_5d4594_3835388, dword_5d4594_3835392;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Map coordinates are rotated relative to the wall grid. Only the even
// checkerboard squares can contain a wall.
func mapGenWallGrid(pos *C.float2) (int, int, bool) {
	var pt C.float2
	if nox_xxx_mapGenFixCoords_4D3D90(pos, &pt) == 0 {
		return 0, 0, false
	}
	x, y := int(float64(pt.field_0)*0.043478262), int(float64(pt.field_4)*0.043478262)
	return x, y, (x+y)&1 == 0 && uint(x) < 256 && uint(y) < 256
}

//export sub_526DD0
func sub_526DD0(pos *C.float2, out *C.int) C.int {
	x, y, ok := mapGenWallGrid(pos)
	if !ok || out == nil {
		return 0
	}
	wall := nox_server_getWallAtGrid_410580(x, y)
	if wall == nil {
		return 0
	}
	*out = C.int(uintptr(wall))
	return 1
}

//export sub_526E60
func sub_526E60(pos *C.float) C.int {
	if memmap.Uint32(0x973F18, 35948) == 255 {
		return 1
	}
	x, y, ok := mapGenWallGrid((*C.float2)(unsafe.Pointer(pos)))
	if !ok {
		return 0
	}
	dir := memmap.Uint8(0x973F18, 35952)
	wall := (*server.Wall)(nox_server_getWallAtGrid_410580(x, y))
	if wall == nil {
		wall = (*server.Wall)(nox_xxx_wallCreateAt_410250(x, y))
	} else if C.dword_5d4594_3835368 == 1 {
		dir = byte(nox_xxx_wall_42A6C0(C.uchar(dir), C.uchar(wall.Dir0)))
	}
	if wall != nil {
		wall.Tile1 = memmap.Uint8(0x973F18, 35948)
		wall.Dir0 = dir
		wall.Field2 = memmap.Uint8(0x973F18, 35956)
		if C.dword_5d4594_3835372 != 0 {
			wall.Field2 = wall.X5 % nox_xxx_map_410E00(int(wall.Tile1))
		}
		if wall.Field2 >= nox_xxx_mapWallMaxVariation_410DD0(int(wall.Tile1), int(dir), 0) {
			wall.Field2 = 0
		}
		wall.Flags4 = 128
	}
	return C.int(bool2int(wall != nil))
}

//export sub_527030
func sub_527030(pos *C.float2) C.int {
	x, y, ok := mapGenWallGrid(pos)
	if !ok {
		return 0
	}
	wall := (*server.Wall)(nox_server_getWallAtGrid_410580(x, y))
	if wall == nil {
		return 0
	}
	if wall.Data != nil {
		sub_4107A0(wall.Data)
		wall.Data = nil
	}
	nox_xxx_mapDelWallAtPt_410430(x, y)
	return 1
}

//export sub_524500
func sub_524500(origin *C.float2, n C.int) C.int {
	pt := *origin
	sub_526D50(0)
	result := n
	for ; n > 0; n-- {
		result = sub_526E60(&pt.field_0)
		pt.field_0 = C.float(float64(pt.field_0) + mapGenCellSize)
	}
	return result
}

//export sub_524550
func sub_524550(origin *C.int, n C.int) C.int {
	pt := *(*C.float2)(unsafe.Pointer(origin))
	result := sub_526D50(1)
	for ; n > 0; n-- {
		result = sub_526E60(&pt.field_0)
		pt.field_4 = C.float(float64(pt.field_4) + mapGenCellSize)
	}
	return result
}

//export nox_xxx_mapgen_525690
func nox_xxx_mapgen_525690(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return mapGenDoor(&r.decor.door[0], p, n, false, false)
}

//export nox_xxx_mapgen_525740
func nox_xxx_mapgen_525740(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return mapGenDoor(&r.decor.double_door[0], p, n, false, true)
}

//export nox_xxx_mapgen_525830
func nox_xxx_mapgen_525830(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return mapGenDoor(&r.decor.door[0], p, n, true, false)
}

//export nox_xxx_mapgen_5258E0
func nox_xxx_mapgen_5258E0(r *C.nox_mapgen_room_t, p *C.float2, n C.int) C.int {
	return mapGenDoor(&r.decor.double_door[0], p, n, true, true)
}

func mapGenDoor(name *C.char, p *C.float2, n C.int, vertical, double bool) C.int {
	if *name == 0 {
		return 0
	}
	pt := *p
	axis := &pt.field_0
	first, second := C.int(5), C.int(3)
	if vertical {
		sub_524550((*C.int)(unsafe.Pointer(p)), n+1)
		axis = &pt.field_4
		first, second = 7, 1
	} else {
		sub_524500(p, n+1)
	}
	*axis = C.float(float64(*axis) + float64(n/2)*mapGenCellSize)
	sub_527030(&pt)
	if double {
		*axis = C.float(float64(*axis) + mapGenCellSize)
		sub_527030(&pt)
		*axis = C.float(float64(*axis) - 48.790367)
	} else {
		*axis = C.float(float64(*axis) - 16.263456)
	}
	nox_xxx_mapGenGetObjID_527940(name)
	place := func(dir C.int) {
		if obj := nox_xxx_mapGenPlaceObj_5279B0(&pt); obj != nil {
			nox_xxx_mapGenOrientObj_527C60(C.int(uintptr(unsafe.Pointer(obj))), dir)
		}
	}
	place(first)
	if double {
		*axis = C.float(float64(*axis) + 65.053825)
		place(second)
	}
	return 1
}

//export nox_xxx_mapGenPlaceObj_5279B0
func nox_xxx_mapGenPlaceObj_5279B0(pos *C.float2) *C.float {
	var pt C.float2
	if C.dword_5d4594_3835388 == 0 || nox_xxx_mapGenFixCoords_4D3D90(pos, &pt) == 0 {
		return nil
	}
	obj := nox_xxx_newObjectWithTypeInd_4E3450(int(C.dword_5d4594_3835388))
	return nox_xxx_mapGenMoveObject_527A10((*C.float)(unsafe.Pointer(obj)), pos)
}

//export nox_xxx_mapGenMoveObject_527A10
func nox_xxx_mapGenMoveObject_527A10(raw *C.float, pos *C.float2) *C.float {
	var pt C.float2
	if nox_xxx_mapGenFixCoords_4D3D90(pos, &pt) == 0 || raw == nil {
		return raw
	}
	p := unsafe.Pointer(raw)
	obj := (*nox_object_t)(p)
	AsObjectP(p).Extent = uint32(C.dword_5d4594_3835392)
	C.dword_5d4594_3835392++
	AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) | 0x1000000)
	if nox_objectTypeGetXfer(nox_xxx_getUnitName_4E39D0(obj)) == unsafe.Pointer(C.nox_xxx_XFerDoor_4F4CB0) {
		pt.field_0 = C.float(23 * int(float64(pt.field_0)*0.043478262+0.5))
		pt.field_4 = C.float(23 * int(float64(pt.field_4)*0.043478262+0.5))
	}
	*(*C.float2)(unsafe.Pointer(&AsObjectP(p).PosVec)) = pt
	nox_xxx_createAt_4DAA50(obj, nil, pt.field_0, pt.field_4)
	nox_xxx_unitClearPendingMB_4DB030()
	return raw
}

//export nox_xxx_mapGenMakeMonsterInRoom_522810
func nox_xxx_mapGenMakeMonsterInRoom_522810(r *C.nox_mapgen_room_t, name *C.char) C.int {
	cx, cy := (r.rect.field_0+r.rect.field_8)*0.5, (r.rect.field_4+r.rect.field_C)*0.5
	var pt C.float2
	if mapGenSampleRoom(r, 0.94999999, &pt) == 0 {
		return 0
	}
	nox_xxx_mapGenGetObjID_527940(name)
	obj := nox_xxx_mapGenPlaceObj_5279B0(&pt)
	id := C.int(uintptr(unsafe.Pointer(obj)))
	// The legacy test converts the third float to a byte before masking.
	if obj != nil && byte(math.Float32frombits(uint32(AsObjectP(unsafe.Pointer(obj)).ObjClass)))&2 != 0 {
		dir := C.float2{field_0: cx - pt.field_0, field_4: cy - pt.field_4}
		nox_xxx_mapGenOrientObj_527C60(id, nox_xxx_math_509EA0(nox_xxx_math_509ED0(&dir)))
	}
	return id
}

//export nox_xxx_mapgen_5224B0
func nox_xxx_mapgen_5224B0(theme C.int, r *C.nox_mapgen_room_t, item *C.nox_mapgen_decorItem_t) *C.float {
	var count C.int
	if item.use_density != 0 {
		count = C.int(int64(float64(r.width*r.height) * float64(item.density)))
		if count < item.min {
			count = item.min
		} else if count > item.max {
			count = item.max
		}
	} else {
		count = nox_xxx_mapGenRandFunc_526AC0(item.min, item.max)
	}
	name := &item.name[0]
	switch item.kind {
	case 0:
		for ; count > 0; count-- {
			if obj := nox_xxx_mapGenMakeMonsterInRoom_522810(r, name); obj != 0 {
				nox_xxx_mapgen_521FE0(theme, obj, item.contains)
			}
		}
	case 1:
		index := sub_5268F0(name)
		if index < 0 || count <= 0 {
			return (*C.float)(intPtr(index))
		}
		for ; count > 0; count-- {
			for range 3 {
				if sub_521CB0(theme, r, item, index) != 0 {
					break
				}
			}
		}
	case 2:
		return (*C.float)(unsafe.Pointer(sub_521C10(r)))
	case 3, 4, 5:
		var pt C.float2
		if mapGenSampleRoom(r, 0.89999998, &pt) == 0 {
			return nil
		}
		var obj *C.uint32_t
		if item.kind == 5 {
			obj = nox_xxx_mapGenMakeSpellbook_5220E0(theme, name)
		} else {
			obj = mapGenThemeItem(theme, item.kind, name)
		}
		if obj != nil {
			return nox_xxx_mapGenMoveObject_527A10((*C.float)(unsafe.Pointer(obj)), &pt)
		}
	default:
		return (*C.float)(u32Ptr(uint32(item.kind)))
	}
	return nil
}
