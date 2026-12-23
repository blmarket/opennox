package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487564, dword_5d4594_2487568;
extern uint32_t dword_5d4594_2487576, dword_5d4594_2487580, dword_5d4594_2487584;
*/
import "C"
import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

type mapGenTheme358 struct {
	_       [60]byte
	Field60 uint32
}

var _ = [1]struct{}{}[60-unsafe.Offsetof(mapGenTheme358{}.Field60)]

//export nox_xxx_mapGenSetFlags_5235F0
func nox_xxx_mapGenSetFlags_5235F0(code C.char) {
	if noxflags.HasGame(0x200000) {
		return
	}
	C.dword_5d4594_2487564 = C.uint32_t(nox_platform_get_ticks())
	if C.dword_5d4594_2487568 > C.dword_5d4594_2487564 {
		C.dword_5d4594_2487568 = 0
	}
	nox_input_pollEvents_4453A0()
	if uint32(C.dword_5d4594_2487564-C.dword_5d4594_2487568) > memmap.Uint32(0x587000, 254948) {
		seq := memmap.PtrUint32(0x5D4594, 2487572)
		msg := [3]C.uchar{C.uchar(code), C.uchar(*seq), C.uchar(*seq >> 8)}
		*seq++
		nox_xxx_mapGenClientText_4A9D00(&msg[0])
		C.dword_5d4594_2487568 = C.dword_5d4594_2487564
	}
}

//export sub_523A10
func sub_523A10(hall, room *C.nox_mapgen_room_t) C.int {
	pos := hall.pos
	var length *C.int
	var origin, size *C.float
	var lo, hi C.float
	switch hall.kind {
	case 2, 3:
		if hall.rect.field_0 < room.rect.field_0 || hall.rect.field_8 > room.rect.field_8 {
			return 0
		}
		length, origin, size = &hall.height, &pos.field_4, &hall.size.field_4
		lo, hi = room.rect.field_4, room.rect.field_C
	case 4, 5:
		if hall.rect.field_4 < room.rect.field_4 || hall.rect.field_C > room.rect.field_C {
			return 0
		}
		length, origin, size = &hall.width, &pos.field_0, &hall.size.field_0
		lo, hi = room.rect.field_0, room.rect.field_8
	default:
		return C.int(bool2int(sub_521200(hall) == nil))
	}
	// Size is rounded after each cut. The moving origin keeps double precision.
	start := float64(*origin)
	for *length > 1 {
		*length--
		span := float64(*size) - mapGenCellSize
		*size = C.float(span)
		if hall.kind == 2 || hall.kind == 5 {
			start += mapGenCellSize
			if start+0.1 > float64(hi) {
				break
			}
		} else if span+start-0.1 < float64(lo) {
			break
		}
	}
	*origin = C.float(start)
	nox_xxx_mapGenSetRoomPos_521880(hall, &pos)
	return C.int(bool2int(sub_521200(hall) == nil))
}

//export sub_523D30
func sub_523D30(hall *C.nox_mapgen_room_t, out *C.float) *C.float {
	side := 2
	if hall.kind == 2 || hall.kind == 3 {
		side = 0
	}
	a, b := hall.links[side][0], hall.links[side+1][0]
	rect := hall.rect
	x, y := (rect.field_8+rect.field_0)*0.5, (rect.field_C+rect.field_4)*0.5
	result := (*C.float)(unsafe.Pointer(hall))
	if a == nil || b == nil || a.kind != 1 || b.kind != 1 {
		switch hall.kind {
		case 2:
			y = C.float(float64(rect.field_4) + float64(hall.size.field_0)*0.5)
		case 3:
			y = C.float(float64(rect.field_C) - float64(hall.size.field_0)*0.5)
		case 4:
			x = C.float(float64(rect.field_8) - float64(hall.size.field_4)*0.5)
		case 5:
			x = C.float(float64(rect.field_0) + float64(hall.size.field_4)*0.5)
		default:
			return result
		}
	}
	*(*C.float2)(unsafe.Pointer(out)) = C.float2{field_0: x, field_4: y}
	return result
}

//export sub_522C80
func sub_522C80(pos *C.float) *C.float {
	if wp := sub_51D1A0((*C.float2)(unsafe.Pointer(pos))); wp != nil {
		return wp
	}
	return (*C.float)(unsafe.Pointer(sub_51D120(pos)))
}

//export sub_522D30
func sub_522D30(theme C.int) *C.float {
	sub_51D0F0(-128)
	for r := nox_xxx_mapGenGetTopRoom_521710(); r != nil; r = r.next {
		nox_xxx_mapGenSetFlags_5235F0(-100)
		var from, to C.float2
		if r.kind != 1 {
			sub_523D30(r, &from.field_0)
		}
		for side, n := range r.links_cnt {
			if sub_521AA0(r, C.int(side)) != 0 {
				continue
			}
			for _, other := range r.links[side][:n] {
				if r.kind == 1 {
					if nox_xxx_mapGenCheckRoomType_5238F0(other) == 0 || sub_523920(C.int(other.kind)) != C.int(side) {
						continue
					}
					sub_523CB0(other, C.int(uintptr(unsafe.Pointer(&from))))
					sub_522CA0(r, &from.field_0)
					sub_523D30(other, &to.field_0)
				} else if nox_xxx_mapGenCheckRoomType_5238F0(other) != 0 {
					sub_523D30(other, &to.field_0)
				} else {
					sub_523C30(r, C.int(uintptr(unsafe.Pointer(&to))))
					sub_522CA0(other, &to.field_0)
				}
				sub_522C80(&from.field_0)
				sub_522C80(&to.field_0)
				sub_51D3F0(&from, &to)
				if (*mapGenTheme358)(intPtr(theme)).Field60 == 0 {
					sub_51D3F0(&to, &from)
				}
			}
		}
	}
	return nil
}

//export nox_xxx_mapGenTryNextRoom_522F40
func nox_xxx_mapGenTryNextRoom_522F40(theme *C.uint32_t) *C.uchar {
	if (*mapGenTheme358)(unsafe.Pointer(theme)).Field60 != 0 {
		return (*C.uchar)(unsafe.Pointer(theme))
	}
	for r := nox_xxx_mapGenGetTopRoom_521710(); r != nil; r = r.next {
		if r.kind != 1 {
			continue
		}
		nox_xxx_mapGenSetFlags_5235F0(-100)
		points := r.points[:r.points_cnt]
		for i := range points {
			for j := range points {
				if i != j {
					sub_51D3F0(&points[i], &points[j])
				}
			}
		}
	}
	return nil
}

//export sub_5245A0
func sub_5245A0(theme C.int, origin *C.float, w, h C.int) *C.float {
	result := (*C.float)(intPtr(h))
	pos := (*C.float2)(unsafe.Pointer(origin))
	pt := C.float2{field_4: C.float(float64(pos.field_4) + 16.263456)}
	for row := C.int(0); row < h; row++ {
		pt.field_0 = C.float(float64(pos.field_0) + 16.263456)
		for col := C.int(0); col < w; col++ {
			result = sub_51D5E0(&pt.field_0)
			pt.field_0 = C.float(float64(pt.field_0) + mapGenCellSize)
		}
		pt.field_4 = C.float(float64(pt.field_4) + mapGenCellSize)
	}
	return result
}

//export sub_524610
func sub_524610(theme C.int, origin *C.float, h C.int) *C.float {
	if h <= 0 {
		return origin
	}
	return sub_5245A0(theme, origin, 1, h)
}

//export sub_5259F0
func sub_5259F0(r, prev *C.nox_mapgen_room_t, dist C.float) {
	nox_xxx_mapGenSetFlags_5235F0(-100)
	if prev != nil {
		switch prev.kind {
		case 1:
			x, y := prev.size.field_0, prev.size.field_4
			dist = C.float(float64(dist) + math.Sqrt(float64(x*x+y*y)))
		case 2, 3:
			dist += prev.size.field_4
		case 4, 5:
			dist += prev.size.field_0
		default:
			dist += dist
		}
	}
	if r.field_220 != 1 || dist < r.dist {
		r.field_220 = 1
		r.dist = dist
		for side, n := range r.links_cnt {
			for _, next := range r.links[side][:n] {
				if next != nil {
					sub_5259F0(next, r, dist)
				}
			}
		}
	}
}

//export sub_525AF0
func sub_525AF0(start *C.nox_mapgen_room_t) *C.float {
	C.dword_5d4594_2487580 = 0
	C.dword_5d4594_2487576 = C.uint32_t(uintptr(unsafe.Pointer(start)))
	sub_525BF0(start)
	far := (*C.nox_mapgen_room_t)(intPtr(C.int(C.dword_5d4594_2487576)))
	far.flags |= 1
	longest := C.float(math.Float32frombits(uint32(C.dword_5d4594_2487580)))
	count := 0
	for r := nox_xxx_mapGenGetTopRoom_521710(); r != nil; r = r.next {
		count++
		r.field_360 = r.dist / longest
	}
	sub_525C90()
	// Rank by position in the sorted list, not by normalized distance.
	rank := 0
	for r := start; r != nil; r = r.dist_next {
		pct := 100
		if count > 1 {
			pct = rank * 100 / (count - 1)
		}
		switch {
		case r == start:
			r.field_364 = 1
		case pct < 30:
			r.field_364 = 2
		case pct < 60:
			r.field_364 = 4
		case pct < 90:
			r.field_364 = 8
		default:
			r.field_364 = 16
		}
		rank++
	}
	far.field_364 = 32
	return (*C.float)(unsafe.Pointer(far))
}

//export sub_525BF0
func sub_525BF0(r *C.nox_mapgen_room_t) {
	if r.field_220 == 2 {
		return
	}
	if r.kind == 1 && float32(r.dist) > math.Float32frombits(uint32(C.dword_5d4594_2487580)) {
		C.dword_5d4594_2487576 = C.uint32_t(uintptr(unsafe.Pointer(r)))
		C.dword_5d4594_2487580 = C.uint32_t(math.Float32bits(float32(r.dist)))
	}
	r.field_220 = 2
	for side, n := range r.links_cnt {
		for _, next := range r.links[side][:n] {
			if next != nil {
				sub_525BF0(next)
			}
		}
	}
}

//export sub_525C90
func sub_525C90() *C.float {
	var head *C.nox_mapgen_room_t
	for r := nox_xxx_mapGenGetTopRoom_521710(); r != nil; r = r.next {
		var prev *C.nox_mapgen_room_t
		next := head
		for next != nil && !(r.dist < next.dist) {
			prev, next = next, next.dist_next
		}
		r.dist_prev, r.dist_next = prev, next
		if prev == nil {
			head = r
		} else {
			prev.dist_next = r
		}
		if next != nil {
			next.dist_prev = r
		}
	}
	C.dword_5d4594_2487584 = C.uint32_t(uintptr(unsafe.Pointer(head)))
	return nil
}
