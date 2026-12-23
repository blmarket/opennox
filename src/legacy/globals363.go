package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487620,dword_5d4594_2487624,dword_5d4594_2487628,dword_5d4594_2487632;
extern uint32_t dword_5d4594_2487652,dword_5d4594_2487656;
*/
import "C"
import (
	"cmp"
	"math"
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type mapGenTheme363 struct {
	_       [12]byte
	Field12 uint32
	Field16 uint32
	_       [60]byte
	Prefabs uint32
}

var (
	_ = [1]struct{}{}[12-unsafe.Offsetof(mapGenTheme363{}.Field12)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(mapGenTheme363{}.Field16)]
	_ = [1]struct{}{}[80-unsafe.Offsetof(mapGenTheme363{}.Prefabs)]
)

func mapGenPrefabs(theme C.int) *C.nox_mapgen_prefab_t {
	return (*C.nox_mapgen_prefab_t)(u32Ptr((*mapGenTheme363)(intPtr(theme)).Prefabs))
}

//export nox_xxx_mapGen_InPrefab1_525D20
func nox_xxx_mapGen_InPrefab1_525D20(theme C.int) C.int {
	if C.dword_5d4594_2487656 == 0 {
		types := &GetServer().S().Types
		C.dword_5d4594_2487656 = C.uint32_t(types.IndByID("ExitNorthMarker"))
		for i, name := range []string{"ExitSouthMarker", "ExitEastMarker", "ExitWestMarker"} {
			*memmap.PtrUint32(0x5D4594, 2487660+4*uintptr(i)) = uint32(types.IndByID(name))
		}
	}
	sub_525DF0(C.float(math.Float32frombits(uint32(theme))))
	placed := 0
	for _, required := range []bool{true, false} {
		for f := mapGenPrefabs(theme); f != nil; f = f.next {
			if (f.must_occur != 0) != required {
				continue
			}
			if placed == 5 {
				return C.int(bool2int(!required))
			}
			if nox_xxx_mapGenPrefabMkRoom_526100(theme, f) == 0 {
				return 0
			}
			f.placed = 1
			placed++
		}
	}
	return 1
}

//export sub_525DF0
func sub_525DF0(raw C.float) {
	// The legacy entry point passes the theme address as the bits of a float.
	theme := u32Ptr(math.Float32bits(float32(raw)))
	radius := AsObjectP(theme).NewPos.X * 0.5
	n := min(int(math.Float32bits(AsObjectP(theme).VelVec.Y)), 5)
	C.dword_5d4594_2487652 = C.uint32_t(n)
	*memmap.PtrUint32(0x5D4594, 2487608) = 0
	order := unsafe.Slice(memmap.PtrUint32(0x5D4594, 2487588), 5)
	for i := 0; i < n; i++ {
		order[i] = uint32(i)
	}
	if n == 2 {
		if nox_xxx_mapGenRandFunc_526AC0(0, 100) >= 50 {
			order[0], order[1] = 1, 0
		}
	} else if n > 2 {
		for range n {
			i := nox_xxx_mapGenRandFunc_526AC0(0, C.int(n-2))
			order[i], order[i+1] = order[i+1], order[i]
		}
	}
	sample := func() float32 { return float32(sub_526BC0(-C.float(radius), C.float(radius))) }
	var points []float32
	switch n {
	case 1:
		points = []float32{sample(), sample()}
	case 2:
		if nox_xxx_mapGenRandFunc_526AC0(0, 100) >= 50 {
			points = []float32{-radius, sample(), radius, sample()}
		} else {
			points = []float32{sample(), -radius, sample(), radius}
		}
	case 3:
		switch roll := nox_xxx_mapGenRandFunc_526AC0(0, 100); {
		case roll < 25:
			points = []float32{-radius, -radius, radius, -radius, 0, radius}
		case roll < 50:
			points = []float32{-radius, radius, radius, radius, 0, -radius}
		case roll < 75:
			points = []float32{radius, -radius, radius, radius, -radius, 0}
		default:
			points = []float32{-radius, -radius, -radius, radius, radius, 0}
		}
	case 4, 5:
		points = []float32{-radius, -radius, radius, -radius, -radius, radius, radius, radius, 0, 0}
	}
	// sub_526260 reads the contiguous table. Keep the extracted globals
	// for the second and third position in sync with their original slots.
	copy(unsafe.Slice(memmap.PtrFloat32(0x5D4594, 2487612), 10), points)
	for i, dst := range []*C.uint32_t{&C.dword_5d4594_2487620, &C.dword_5d4594_2487624, &C.dword_5d4594_2487628, &C.dword_5d4594_2487632} {
		if 2+i < len(points) {
			*dst = C.uint32_t(math.Float32bits(points[2+i]))
		}
	}
}

func mapGenMarker(obj C.int) int {
	id := uint32(AsObjectP(intPtr(obj)).TypeInd)
	switch id {
	case uint32(C.dword_5d4594_2487656):
		return 0
	case memmap.Uint32(0x5D4594, 2487660):
		return 1
	case memmap.Uint32(0x5D4594, 2487668):
		return 3
	case memmap.Uint32(0x5D4594, 2487664):
		return 2
	}
	return -1
}

//export sub_5262F0
func sub_5262F0(theme C.int, f *C.nox_mapgen_prefab_t) C.int {
	f.id = sub_5029A0(&f.name[0])
	if f.id == -1 {
		return 0
	}
	sub_502D70(f.id)
	f.width, f.height = C.float(sub_502E70(f.id)), C.float(sub_502EA0(f.id))
	for obj := sub_504980(); obj != 0; obj = sub_5049C0(obj) {
		var pos C.float2
		sub_503EC0(obj, &pos.field_0)
		pos.field_0--
		pos.field_4--
		var pt C.int2
		nox_xxx_mapGenRoundFloatToPtr_520DF0(&pos, (*C.uint32_t)(unsafe.Pointer(&pt)))
		side := mapGenMarker(obj)
		if side < 0 {
			continue
		}
		exit := &f.exits[side]
		if exit.present == 0 {
			exit.present = 1
			exit.cnt = 1
		} else {
			exit.cnt++
			if side < 2 {
				pt.field_0 = min(pt.field_0, exit.x)
			} else {
				pt.field_4 = min(pt.field_4, exit.y)
			}
		}
		exit.x, exit.y = pt.field_0, pt.field_4
	}
	count := 0
	for _, e := range f.exits {
		if e.present != 0 {
			f.margin = C.int(max(uint32(f.margin), uint32(e.cnt)))
			count++
		}
	}
	th := (*mapGenTheme363)(intPtr(theme))
	limit := th.Field12 + th.Field16
	vertical := f.exits[0].present != 0 || f.exits[1].present != 0
	horizontal := f.exits[2].present != 0 || f.exits[3].present != 0
	return C.int(bool2int(uint32(f.margin) <= limit && count <= 2 && !(vertical && horizontal)))
}

func mapGenPrefabRoom(f *C.nox_mapgen_prefab_t, extra C.int) *C.nox_mapgen_room_t {
	return nox_xxx_mapGenMakeRoomStruct_521940(C.int(float64(f.width)*0.030743772+0.5)+extra, C.int(float64(f.height)*0.030743772+0.5)+extra)
}

//export nox_xxx_mapGenPrefabMkRoom_526100
func nox_xxx_mapGenPrefabMkRoom_526100(theme C.int, f *C.nox_mapgen_prefab_t) C.int {
	if sub_5262F0(theme, f) == 0 {
		return 0
	}
	f.room = mapGenPrefabRoom(f, 4*f.margin)
	var pos C.float2
	sub_526260(f.room, &pos.field_0)
	nox_xxx_mapGenSetRoomPos_521880(f.room, &pos)
	block := sub_521200(f.room)
	clear := block == nil || sub_5212B0(f.room, block) != 0
	if sub_5217A0(theme, f.room) == 0 || !clear {
		sub_521A10(f.room)
		f.room = nil
		return 0
	}
	nox_xxx_mapGenAddNewRoom_521730(f.room)
	f.room.flags |= 2
	for i := range f.exits {
		exit := &f.exits[i]
		if exit.present != 0 {
			exit.x += 2*f.margin + f.room.grid_pos.field_0
			exit.y += 2*f.margin + f.room.grid_pos.field_4
		}
	}
	return 1
}

//export sub_526550
func sub_526550(f *C.nox_mapgen_prefab_t, side C.int) C.int {
	type candidate struct {
		room *C.nox_mapgen_room_t
		dist C.int
	}
	list := make([]candidate, 0, 6)
	exit := f.exits[side]
	for r := nox_xxx_mapGenGetTopRoom_521710(); r != nil; r = r.next {
		if nox_xxx_mapGenCheckRoomType_5238F0(r) != 0 {
			continue
		}
		dx := r.grid_pos.field_0 + r.width/2 - exit.x
		dy := r.grid_pos.field_4 + r.height/2 - exit.y
		if !([4]bool{dy < 0, dy > 0, dx > 0, dx < 0}[side]) {
			continue
		}
		c := candidate{r, dx*dx + dy*dy}
		if len(list) < cap(list) {
			list = append(list, c)
			continue
		}
		far := 0
		for i := range list {
			if list[i].dist > list[far].dist {
				far = i
			}
		}
		if c.dist < list[far].dist {
			list[far] = c
		}
	}
	slices.SortStableFunc(list, func(a, b candidate) int { return cmp.Compare(a.dist, b.dist) })
	var head *C.nox_mapgen_room_t
	for i := len(list) - 1; i >= 0; i-- {
		r := list[i].room
		r.field_72 = head
		head = r
	}
	return C.int(uintptr(unsafe.Pointer(head)))
}

//export nox_xxx_mapGen_InPrefab2_5266F0
func nox_xxx_mapGen_InPrefab2_5266F0(theme C.int) C.int {
	for f := mapGenPrefabs(theme); f != nil; f = f.next {
		if f.placed == 0 {
			continue
		}
		pos := f.room.pos
		offset := 65.053825 * float64(f.margin)
		pos.field_0 = C.float(float64(pos.field_0) + offset)
		pos.field_4 = C.float(float64(pos.field_4) + offset)
		sub_521760(f.room)
		sub_521A10(f.room)
		f.room = mapGenPrefabRoom(f, 0)
		nox_xxx_mapGenSetRoomPos_521880(f.room, &pos)
		nox_xxx_mapGenAddNewRoom_521730(f.room)
		f.room.flags |= 2
		for i, e := range f.exits {
			if e.present == 0 {
				continue
			}
			r := (*C.nox_mapgen_room_t)(intPtr(sub_526550(f, C.int(i))))
			for r != nil && sub_54B2D0((*C.int)(unsafe.Pointer(f)), C.int(i), (*C.uint32_t)(unsafe.Pointer(r))) == 0 {
				r = r.field_72
			}
			if r == nil {
				return 0
			}
		}
	}
	return 1
}

func mapGenRemoveExitMarkers() {
	for obj := sub_504980(); obj != 0; {
		next := sub_5049C0(obj)
		if mapGenMarker(obj) >= 0 {
			sub_504A10(obj)
		}
		obj = next
	}
}

//export nox_xxx_mapGenPlacePrefabs_526830
func nox_xxx_mapGenPlacePrefabs_526830(theme C.int) C.int {
	for f := mapGenPrefabs(theme); f != nil; f = f.next {
		if f.placed != 0 {
			sub_502D70(f.id)
			mapGenRemoveExitMarkers()
			nox_xxx_mapgen_521C60(theme, f.foreach)
			sub_503B30(&f.room.pos)
		}
	}
	return 1
}
