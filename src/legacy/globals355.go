package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487560;
*/
import "C"
import (
	"math"
	"unsafe"
)

const mapGenCellSize = 32.526913

// Scan in row order so overlapping rooms are resolved in the original order.
func mapGenCells(r *C.nox_mapgen_room_t) func(func(*C.nox_mapgen_gridCell_t) bool) {
	return func(yield func(*C.nox_mapgen_gridCell_t) bool) {
		var start C.int2
		nox_xxx_mapGenRoundFloatToPtr_520DF0(&r.pos, (*C.uint32_t)(unsafe.Pointer(&start)))
		// The first width check was unsigned, subsequent checks signed.
		width := r.width
		if width < 0 {
			width = 1
		}
		for y := C.int(0); y < r.height; y++ {
			for x := C.int(0); x < width; x++ {
				pt := C.int2{field_0: start.field_0 + x, field_4: start.field_4 + y}
				if cell := sub_520E60(&pt); cell != nil && !yield(cell) {
					return
				}
			}
		}
	}
}

//export sub_521100
func sub_521100(r *C.nox_mapgen_room_t) C.int {
	for cell := range mapGenCells(r) {
		cell.room = r
	}
	return r.height
}

//export sub_521180
func sub_521180(r *C.nox_mapgen_room_t) C.int {
	for cell := range mapGenCells(r) {
		cell.room = nil
	}
	return r.height
}

//export sub_521200
func sub_521200(r *C.nox_mapgen_room_t) *C.nox_mapgen_room_t {
	for cell := range mapGenCells(r) {
		if cell.room != nil {
			return cell.room
		}
	}
	return nil
}

//export sub_5212B0
func sub_5212B0(r, block *C.nox_mapgen_room_t) C.int {
	for range 25 {
		dx := block.grid_pos.field_0 - r.grid_pos.field_0
		dy := block.grid_pos.field_4 - r.grid_pos.field_4
		// Ties favor positive Y, negative Y, positive X, then negative X.
		distances := [4]C.int{block.height + dy, r.height - dy, block.width + dx, r.width - dx}
		side := 0
		for i, d := range distances {
			if d < distances[side] {
				side = i
			}
		}
		pos := r.pos
		delta := float64(distances[side]) * mapGenCellSize
		if side%2 != 0 {
			delta = -delta
		}
		if side < 2 {
			pos.field_4 = C.float(float64(pos.field_4) + delta)
		} else {
			pos.field_0 = C.float(float64(pos.field_0) + delta)
		}
		nox_xxx_mapGenSetRoomPos_521880(r, &pos)
		block = sub_521200(r)
		if block == nil {
			return 1
		}
	}
	return 0
}

//export nox_xxx_mapGenAddNewRoom_521730
func nox_xxx_mapGenAddNewRoom_521730(r *C.nox_mapgen_room_t) C.int {
	r.prev = nil
	r.next = nox_xxx_mapGenGetTopRoom_521710()
	if r.next != nil {
		r.next.prev = r
	}
	C.dword_5d4594_2487560 = C.uint32_t(uintptr(unsafe.Pointer(r)))
	return sub_521100(r)
}

//export sub_521760
func sub_521760(r *C.nox_mapgen_room_t) C.int {
	if r.prev != nil {
		r.prev.next = r.next
	} else {
		C.dword_5d4594_2487560 = C.uint32_t(uintptr(unsafe.Pointer(r.next)))
	}
	if r.next != nil {
		r.next.prev = r.prev
	}
	return sub_521180(r)
}

//export sub_5217A0
func sub_5217A0(theme C.int, r *C.nox_mapgen_room_t) C.int {
	y := float64(r.pos.field_4)
	for j := C.int(0); j < r.height; j++ {
		x := float64(r.pos.field_0)
		for i := C.int(0); i < r.width; i++ {
			limit := float64(AsObjectP(intPtr(theme)).NewPos.X)
			if !(limit >= math.Abs(x) && limit >= math.Abs(y)) {
				return 0
			}
			x += mapGenCellSize
		}
		y += mapGenCellSize
	}
	return 1
}

//export sub_521820
func sub_521820(theme C.int, r *C.nox_mapgen_room_t) C.int {
	return C.int(bool2int(sub_5217A0(theme, r) != 0 && sub_521200(r) == nil))
}

//export nox_xxx_mapGenMakeRoomStruct_521940
func nox_xxx_mapGenMakeRoomStruct_521940(w, h C.int) *C.nox_mapgen_room_t {
	r := nativeAlloc[C.nox_mapgen_room_t]()
	if r != nil {
		r.kind = 1
		r.width, r.height = w, h
		r.size.field_0 = C.float(float64(w) * mapGenCellSize)
		r.size.field_4 = C.float(float64(h) * mapGenCellSize)
	}
	return r
}

//export nox_xxx_mapGenPrepareRoom_521990
func nox_xxx_mapGenPrepareRoom_521990(theme C.int) *C.nox_mapgen_room_t {
	p := intPtr(theme)
	size, spread := C.int((*[15]uint32)(p)[8]), C.int((*[15]uint32)(p)[9])
	w := max(5, nox_xxx_mapGenRandFunc2_526B00(size, spread))
	h := max(5, size-spread, nox_xxx_mapGenRandFunc2_526B00(w, C.int(float64(w)*0.30000001)))
	if (*[15]uint32)(p)[14] != 0 {
		nox_xxx_mapGenRandFunc_526AC0(0, 2)
	}
	return nox_xxx_mapGenMakeRoomStruct_521940(w, h)
}

//export sub_521BC0
func sub_521BC0(r *C.nox_mapgen_room_t, pos *C.float2, w, h C.float) *C.nox_mapgen_roomObj_t {
	obj := nativeAlloc[C.nox_mapgen_roomObj_t]()
	if obj != nil {
		obj.min = *pos
		obj.max.field_0 = w + pos.field_0
		obj.max.field_4 = h + pos.field_4
		obj.next = r.objs
		r.objs = obj
	}
	return obj
}

//export sub_521F10
func sub_521F10(r *C.nox_mapgen_room_t, q *C.nox_mapgen_roomObj_t) C.int {
	for obj := r.objs; obj != nil; obj = obj.next {
		// The original stored both Y bounds as floats but compared X against doubles.
		if obj != q && float64(q.min.field_0+0.5) < float64(obj.max.field_0)-0.5 &&
			float64(q.max.field_0-0.5) > float64(obj.min.field_0)+0.5 &&
			q.min.field_4+0.5 < obj.max.field_4-0.5 && q.max.field_4-0.5 > obj.min.field_4+0.5 {
			return C.int(uintptr(unsafe.Pointer(obj)))
		}
	}
	return 0
}

//export nox_xxx_mapgen_522340
func nox_xxx_mapgen_522340(theme C.int, r *C.nox_mapgen_room_t) {
	for set := r.decor.decor_sets; set != nil; set = set.next {
		nox_xxx_mapgen_522370(theme, r, set)
	}
}

//export nox_xxx_mapgen_522370
func nox_xxx_mapgen_522370(theme C.int, r *C.nox_mapgen_room_t, set *C.nox_mapgen_decorSet_t) {
	head, tail := set.items, set.items
	if head == nil {
		return
	}
	count := min(set.items_cnt, nox_xxx_mapGenRandFunc_526AC0(set.min, set.max))
	head.link_a, head.link_b = nil, nil
	item := head.next
	for i := C.int(1); i < set.items_cnt; i++ {
		// Pick an end and insert immediately before or after it. Preserve both
		// random draws even when the list contains only one element.
		pivot := head
		if nox_xxx_mapGenRandFunc_526AC0(1, 100) >= 50 {
			pivot = tail
		}
		if nox_xxx_mapGenRandFunc_526AC0(1, 100) >= 50 {
			item.link_b, item.link_a = pivot, pivot.link_a
		} else {
			item.link_b, item.link_a = pivot.link_b, pivot
		}
		if item.link_b != nil {
			item.link_b.link_a = item
		} else {
			head = item
		}
		if item.link_a != nil {
			item.link_a.link_b = item
		} else {
			tail = item
		}
		item = item.next
	}
	for ; count > 0; count-- {
		nox_xxx_mapgen_5224B0(theme, r, head)
		head = head.link_a
	}
}

//export sub_5226D0
func sub_5226D0(r *C.nox_mapgen_room_t, scale C.float, out C.int) C.int {
	return mapGenSampleRoom(r, scale, (*C.float2)(intPtr(out)))
}

func mapGenSampleRoom(r *C.nox_mapgen_room_t, scale C.float, out *C.float2) C.int {
	rect := r.rect
	cx, cy := (rect.field_0+rect.field_8)*0.5, (rect.field_4+rect.field_C)*0.5
	dx, dy := (rect.field_8-rect.field_0)*0.5, (rect.field_C-rect.field_4)*0.5
	pt := (*[2]C.float)(unsafe.Pointer(out))
	for range 10 {
		pt[0] = C.float(sub_526BC0(-dx, dx)*C.double(scale) + C.double(cx))
		pt[1] = C.float(sub_526BC0(-dy, dy)*C.double(scale) + C.double(cy))
		if sub_5227B0(r, &pt[0]) == 0 {
			return 1
		}
	}
	return 0
}

//export sub_5227B0
func sub_5227B0(r *C.nox_mapgen_room_t, p *C.float) C.int {
	pt := (*[2]C.float)(unsafe.Pointer(p))
	for obj := r.objs; obj != nil; obj = obj.next {
		if pt[0] < obj.min.field_0 || pt[0] > obj.max.field_0 || pt[1] < obj.min.field_4 || pt[1] > obj.max.field_4 {
			continue
		}
		return 1
	}
	return 0
}
