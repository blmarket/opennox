package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

//export nox_xxx_mapGenMakeRooms_524310
func nox_xxx_mapGenMakeRooms_524310(theme C.int) C.int {
	type themeDecor361 struct {
		_     [88]byte
		Rooms C.int
		_     [28]byte
		Halls C.int
	}
	th := (*themeDecor361)(intPtr(theme))
	rooms := &th.Rooms
	halls := &th.Halls
	// Reserve mandatory decorations before making any weighted choices.
	for _, list := range []*C.int{rooms, halls} {
		for d := (*C.nox_mapgen_decor_t)(intPtr(*list)); d != nil; {
			next := d.next // Reaching the occurrence limit moves d to the end.
			if d.must_occur != 0 && d.field_68 == 0 {
				r := nox_xxx_mapGenGetTopRoom_521710()
				for ; r != nil; r = r.next {
					if r.decor == nil && (nox_xxx_mapGenCheckRoomType_5238F0(r) != 0) == (list == halls) &&
						nox_xxx_mapGenDecorChkConstaint_5241C0(d, r) != 0 && nox_xxx_mapGenChkDecorFillsRoom_5241F0(d, r) != 0 && d.field_66 == 0 {
						break
					}
				}
				if r == nil {
					return 0
				}
				nox_xxx_mapGenDecorChkLimit_524220(list, d)
				r.decor = d
				d.field_68 = 1
			}
			d = next
		}
	}
	for r := nox_xxx_mapGenGetTopRoom_521710(); r != nil; r = r.next {
		if r.decor != nil {
			continue
		}
		list := rooms
		if nox_xxx_mapGenCheckRoomType_5238F0(r) != 0 {
			list = halls
		}
		r.decor = sub_524090(r, list)
		if r.decor == nil {
			return 0
		}
	}
	return 1
}

func mapGenOffset(x C.float, n C.int) C.float { return C.float(float64(x) + float64(n)*mapGenCellSize) }

// The first end of a hall loses a cell unless it joins another hall.
// The opposite end gains a cell for a hall or loses one for a room.
func mapGenHallInset(r *C.nox_mapgen_room_t, first int) (offset, shrink C.int) {
	var near, far C.int
	if link := r.links[first][0]; link == nil || link.kind == 1 {
		near = 1
	}
	if link := r.links[first^1][0]; link != nil {
		if link.kind == 1 {
			far = 1
		} else {
			far = -1
		}
	}
	if first == 0 || first == 3 {
		return near, near + far
	}
	return far, near + far
}

//export nox_xxx_gen_524680
func nox_xxx_gen_524680(theme C.int, r *C.nox_mapgen_room_t, style *C.nox_mapgen_wallFloor_t) C.int {
	nox_xxx_tileGetDefByName_51D4D0(&style.floor[0])
	sub_5245A0(theme, &r.pos.field_0, r.width, r.height)
	dx, dy := C.int(1), C.int(1)
	w, h := r.width-2, r.height-2
	switch r.kind {
	case 1:
	case 2, 3:
		offset, shrink := mapGenHallInset(r, int(r.kind)-2)
		dy, h = offset, r.height-shrink
	case 4, 5:
		offset, shrink := mapGenHallInset(r, int(r.kind)-2)
		dx, w = offset, r.width-shrink
	default:
		return 0
	}
	pt := C.float2{field_0: mapGenOffset(r.pos.field_0, dx), field_4: mapGenOffset(r.pos.field_4, dy)}
	size := [2]C.int{w, h}
	for item := style.items; item != nil && size[0] > 0 && size[1] > 0; item = item.next {
		switch item.kind {
		case 1:
			sub_5249C0(theme, item, &pt.field_0, &size[0])
		case 2:
			sub_524B50(theme, item, &pt.field_0, &size[0])
		default:
			sub_524950(theme, item, &pt.field_0, &size[0])
		}
		size[0] -= 2
		size[1] -= 2
		pt.field_0 = mapGenOffset(pt.field_0, 1)
		pt.field_4 = mapGenOffset(pt.field_4, 1)
	}
	return size[0]
}

func mapGenFloorCenter(item *C.nox_mapgen_wallFloorItem_t, origin C.float2, w, h C.int) C.int {
	sub_544020(&item.wall[0])
	center := C.float2{
		field_0: C.float(float64(origin.field_0) + float64(w)*16.263456),
		field_4: C.float(float64(origin.field_4) + float64(h)*16.263456),
	}
	return sub_543680(&center.field_0)
}

//export sub_524950
func sub_524950(theme C.int, item *C.nox_mapgen_wallFloorItem_t, p *C.float, size *C.int) C.int {
	nox_xxx_tileGetDefByName_51D4D0(&item.floor[0])
	dims := (*C.int2)(unsafe.Pointer(size))
	sub_5245A0(theme, p, dims.field_0, dims.field_4)
	return mapGenFloorCenter(item, *(*C.float2)(unsafe.Pointer(p)), dims.field_0, dims.field_4)
}

//export sub_5249C0
func sub_5249C0(theme C.int, item *C.nox_mapgen_wallFloorItem_t, p *C.float, size *C.int) C.int {
	nox_xxx_tileGetDefByName_51D4D0(&item.floor[0])
	dims := (*C.int2)(unsafe.Pointer(size))
	w, h := dims.field_0, dims.field_4
	origin := *(*C.float2)(unsafe.Pointer(p))
	// Expand from each end toward the center. Even heights paint the
	// middle row twice, which matters for tile variations.
	draw := func(pt C.float2, step, rows C.int) {
		width := w - 2*(w/3)
		for ; rows > 0; rows-- {
			sub_5245A0(theme, &pt.field_0, width, 1)
			width += 2
			pt.field_0 = mapGenOffset(pt.field_0, -1)
			pt.field_4 = mapGenOffset(pt.field_4, step)
			if width >= w {
				width = w
				pt.field_0 = origin.field_0
			}
		}
	}
	draw(C.float2{field_0: mapGenOffset(origin.field_0, w/3), field_4: origin.field_4}, 1, h/2+1)
	draw(C.float2{field_0: origin.field_0 + C.float(float64(w/3)*mapGenCellSize), field_4: mapGenOffset(origin.field_4, h-1)}, -1, h/2)
	return mapGenFloorCenter(item, origin, w, h)
}

//export sub_524B50
func sub_524B50(theme C.int, item *C.nox_mapgen_wallFloorItem_t, p *C.float, size *C.int) {
	dims := (*C.int2)(unsafe.Pointer(size))
	w, h := dims.field_0, dims.field_4
	if w < 3 || h < 3 {
		return
	}
	nox_xxx_tileGetDefByName_51D4D0(&item.floor[0])
	origin := *(*C.float2)(unsafe.Pointer(p))
	pt := C.float2{field_0: mapGenOffset(origin.field_0, 1), field_4: mapGenOffset(origin.field_4, 1)}
	sub_5245A0(theme, &pt.field_0, w-2, h-2)
	segment := func(n C.int) (C.int, C.int) {
		length := nox_xxx_mapGenRandFunc_526AC0(1, n-3)
		return nox_xxx_mapGenRandFunc_526AC0(1, n-length-2), length
	}
	// A three-cell side uses fixed points two cells apart even when
	// the perpendicular dimension is larger.
	if w == 3 {
		pt.field_4 = origin.field_4
		sub_5245A0(theme, &pt.field_0, 1, 1)
		pt.field_4 = C.float(float64(pt.field_4) + 65.053825)
		sub_5245A0(theme, &pt.field_0, 1, 1)
	} else {
		for _, row := range []C.int{0, h - 1} {
			x, n := segment(w)
			pt.field_0, pt.field_4 = mapGenOffset(origin.field_0, x), mapGenOffset(origin.field_4, row)
			sub_5245A0(theme, &pt.field_0, n, 1)
		}
	}
	if h == 3 {
		pt.field_0, pt.field_4 = origin.field_0, mapGenOffset(origin.field_4, 1)
		sub_5245A0(theme, &pt.field_0, 1, 1)
		pt.field_0 = C.float(float64(pt.field_0) + 65.053825)
		sub_5245A0(theme, &pt.field_0, 1, 1)
	} else {
		for _, col := range []C.int{0, w - 1} {
			y, n := segment(h)
			pt.field_0, pt.field_4 = mapGenOffset(origin.field_0, col), mapGenOffset(origin.field_4, y)
			sub_524610(theme, &pt.field_0, n)
		}
	}
	mapGenFloorCenter(item, origin, w, h)
}

//export nox_xxx_gen_524E00
func nox_xxx_gen_524E00(theme C.int, r *C.nox_mapgen_room_t) {
	if r.flags&2 != 0 {
		return
	}
	style := sub_5244D0(r.decor)
	nox_xxx_gen_524680(theme, r, style)
	sub_526CA0(&style.wall[0])
	rect := r.rect
	edge := func(y C.float, left, right C.int) {
		pt := C.float2{field_0: rect.field_0, field_4: y}
		sub_526D50(left)
		sub_526E60(&pt.field_0)
		pt.field_0 = mapGenOffset(pt.field_0, 1)
		sub_524500(&pt, r.width-1)
		pt.field_0 = rect.field_8
		sub_526D50(right)
		sub_526E60(&pt.field_0)
	}
	edge(rect.field_4, 8, 9)
	edge(rect.field_C, 7, 10)
	for _, x := range []C.float{rect.field_0, rect.field_8} {
		pt := C.float2{field_0: x, field_4: mapGenOffset(rect.field_4, 1)}
		sub_524550((*C.int)(unsafe.Pointer(&pt)), r.height-1)
	}
	sub_526C80(0)
	for side, n := range r.links_cnt {
		for _, other := range r.links[side][:n] {
			sub_524FB0(r, other, C.int(side))
		}
	}
	sub_526C80(1)
	nox_xxx_mapgen_525510(theme, r)
}

// The four link lists run along the top, bottom, right and left edges.
func mapGenOpening(r, other *C.nox_mapgen_room_t, side C.int) C.float2 {
	if side < 2 {
		y := r.rect.field_4
		if side == 1 {
			y = r.rect.field_C
		}
		return C.float2{field_0: max(r.rect.field_0, other.rect.field_0), field_4: y}
	}
	x := r.rect.field_8
	if side == 3 {
		x = r.rect.field_0
	}
	return C.float2{field_0: x, field_4: max(r.rect.field_4, other.rect.field_4)}
}

//export sub_524FB0
func sub_524FB0(r, other *C.nox_mapgen_room_t, side C.int) C.int {
	if side < 0 || side > 3 {
		return side
	}
	start := mapGenOpening(r, other, side)
	box, cut, end := start, start, start
	if side < 2 {
		narrow := other
		if r.width < other.width {
			narrow = r
		}
		if side == 1 {
			box.field_4 = mapGenOffset(box.field_4, -1)
		}
		sub_521BC0(r, &box, narrow.size.field_0, mapGenCellSize)
		cut.field_0 = mapGenOffset(cut.field_0, 1)
		sub_525330(&cut, narrow.width-1)
		end.field_0 = min(r.rect.field_8, other.rect.field_8)
	} else {
		narrow := other
		if r.height < other.height {
			narrow = r
		}
		if side == 2 {
			box.field_0 = mapGenOffset(box.field_0, -1)
		}
		sub_521BC0(r, &box, mapGenCellSize, narrow.size.field_4)
		cut.field_4 = mapGenOffset(cut.field_4, 1)
		sub_525370(&cut, narrow.height-1)
		end.field_4 = min(r.rect.field_C, other.rect.field_C)
	}
	sub_5253B0(&start.field_0)
	return sub_5253B0(&end.field_0)
}

//export sub_525330
func sub_525330(origin *C.float2, n C.int) *C.float2 {
	return mapGenClearWall(origin, n, false)
}

//export sub_525370
func sub_525370(origin *C.float2, n C.int) *C.float2 {
	return mapGenClearWall(origin, n, true)
}

func mapGenClearWall(origin *C.float2, n C.int, vertical bool) *C.float2 {
	pt := *origin
	axis := &pt.field_0
	if vertical {
		axis = &pt.field_4
	}
	result := origin
	for ; n > 0; n-- {
		result = (*C.float2)(intPtr(sub_527030(&pt)))
		*axis = mapGenOffset(*axis, 1)
	}
	return result
}

//export sub_5253B0
func sub_5253B0(p *C.float) C.int {
	origin := *(*C.float2)(unsafe.Pointer(p))
	mask := 0
	for i, d := range [4][2]C.int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		pt := C.float2{field_0: mapGenOffset(origin.field_0, d[0]), field_4: mapGenOffset(origin.field_4, d[1])}
		var wall C.int
		if sub_526DD0(&pt, &wall) != 0 {
			mask |= 1 << i
		}
	}
	// Index bits are north, south, west and east, respectively.
	dir := [16]C.int{-1, -1, -1, 1, -1, 10, 9, 6, -1, 7, 8, 4, 0, 3, 5, 2}[mask]
	if dir < 0 {
		return C.int(mask - 3)
	}
	sub_526D50(dir)
	return sub_526E60(p)
}

//export nox_xxx_mapgen_525510
func nox_xxx_mapgen_525510(theme C.int, r *C.nox_mapgen_room_t) {
	for side, n := range r.links_cnt {
		for _, other := range r.links[side][:n] {
			nox_xxx_mapgen_525570(theme, r, other, C.int(side))
		}
	}
}

//export nox_xxx_mapgen_525570
func nox_xxx_mapgen_525570(theme C.int, r, other *C.nox_mapgen_room_t, side C.int) {
	switch side {
	case 0, 1:
		pt := mapGenOpening(r, other, side)
		width := C.int(min(uint32(r.width), uint32(other.width)))
		if width >= 2 && (width == 2 || nox_xxx_mapgen_525740(r, &pt, width) == 0) {
			nox_xxx_mapgen_525690(r, &pt, width)
		}
	case 2, 3:
		pt := mapGenOpening(r, other, side)
		height := min(r.height, other.height)
		if height >= 2 && (height == 2 || nox_xxx_mapgen_5258E0(r, &pt, height) == 0) {
			nox_xxx_mapgen_525830(r, &pt, height)
		}
	}
}
