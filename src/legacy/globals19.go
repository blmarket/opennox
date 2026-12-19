package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_3835348;
extern uint32_t dword_5d4594_3835352;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that set tiles and edges of the map (with variations at random) for the map
// generator, ported to Go. They keep their C names and signatures, for the C code that calls them.

// edgeSize is the size (in tiles, at 52 and 53) of the edge a1 (of 60 bytes, at 0x85B3FC+28644).
func edgeSize(a1 C.int) (C.int, C.int) {
	if a1 < 0 {
		// Legacy maps can contain signed edge IDs. The two dimension bytes
		// then alias a word in the sine table immediately before the edges.
		sine := memmap.PtrT[[4096]uint32](0x85B3FC, 12260)
		word := int64(len(sine)) + 15*int64(a1) + 13
		if word < 0 {
			return 0, 0
		}
		dims := sine[word]
		return C.int(byte(dims)), C.int(byte(dims >> 8))
	}
	if int(a1) >= len(tileEdges()) {
		return 0, 0
	}
	e := &tileEdges()[a1]
	return C.int(e.Width), C.int(e.Height)
}

//export sub_411490
func sub_411490(a1, a2 C.int) C.int {
	// The kind of the variation a2 of the edge a1.
	v2, v3 := edgeSize(a1)
	if v2 == 3 && v3 == 3 {
		return a2
	}
	if a2 == 0 {
		return 0
	}
	if a2 <= v2-2 {
		return 1
	}
	if a2 == v2-1 {
		return 2
	}
	v5 := v2 + 2*v3 - 4
	if a2 < v5 {
		return C.int(bool2int((uint8(v2)^uint8(a2))&1 != 0)) + 3
	}
	if a2 == v5 {
		return 5
	}
	if a2 > 2*(v3+v2)-6 {
		if a2 == 2*(v3+v2)-5 {
			return 7
		}
		return a2 + 2*(6-v3-v2)
	}
	return 6
}

//export nox_xxx_mapGenEdge_543EB0
func nox_xxx_mapGenEdge_543EB0(a1, a2 C.int) C.int {
	// A variation (at random) of the kind a2 of the edge a1.
	v2, v3 := edgeSize(a1)
	if v2 == 3 && v3 == v2 {
		return a2
	}
	switch a2 {
	case 0:
		return 0
	case 1:
		return C.int(nox_common_randomInt_415FA0(1, int(v2-2)))
	case 2:
		return v2 - 1
	case 3:
		return v2 + 2*C.int(nox_common_randomInt_415FA0(0, int(v3-3)))
	case 4:
		return v2 + 2*C.int(nox_common_randomInt_415FA0(0, int(v3-3))) + 1
	case 5:
		return v2 + 2*v3 - 4
	case 6:
		return C.int(nox_common_randomInt_415FA0(1, int(v2-2))) + v2 + 2*v3 - 4
	case 7:
		return 2*(v2+v3) - 5
	}
	return a2 + 2*(v2+v3) - 12
}

//export sub_543E60
func sub_543E60(a1, a2 C.int) C.int {
	// Sets the variation of the subtile a1 to one of the edge in the direction a2 (of the table at
	// 0x587000+282736), unless there is none.
	p := intPtr(a1)
	i := a2 + 12*sub_411490(C.int((*[4]uint32)(p)[2]), C.int((*[4]uint32)(p)[3]))
	e := memmap.Uint32(0x587000, uintptr(282736+4*int(i)))
	if e == 255 {
		return 0
	}
	if v := nox_xxx_mapGenEdge_543EB0(C.int((*[4]uint32)(p)[2]), C.int(e)); uint32(v) != (*[4]uint32)(p)[3] {
		(*[4]uint32)(p)[3] = uint32(v)
	}
	return 1
}

//export nox_xxx_tile_543C50
func nox_xxx_tile_543C50(a1 *C.uint32_t, a2, a3, a4, a5, a6 C.int) C.int {
	// Updates the subtiles (by 16) of the tile a1 with the subtile (a2, a3, a4, a5): removes the
	// last one for none (255), else adds it, or with a6 sets the variations of the ones of the same
	// edge and merges them.
	a := unsafe.Pointer(a1)
	newSubtile := func(v C.int) uint32 {
		return uint32(uintptr(unsafe.Pointer(nox_xxx_tileListAddNewSubtile_422160(a2, a3, a4, v))))
	}
	if a2 == 255 || a4 == 255 {
		prev, last := a, (*[5]unsafe.Pointer)(a)[4]
		if last != nil {
			for i := (*[5]unsafe.Pointer)(last)[4]; i != nil; i = (*[5]unsafe.Pointer)(i)[4] {
				prev, last = last, i
			}
			nox_xxx_tileFreeTileOne_4221E0(last)
			(*[5]uint32)(prev)[4] = 0
		}
		return 1
	}
	if *(*uint32)(a) == 255 {
		return 1
	}
	same := func(p unsafe.Pointer) bool {
		return C.int(*(*uint32)(p)) == a2 && C.int((*[5]uint32)(p)[1]) == a3 && C.int((*[5]uint32)(p)[2]) == a4
	}
	if a6 == 0 {
		p := a
		for (*[5]uint32)(p)[4] != 0 {
			p = (*[5]unsafe.Pointer)(p)[4]
			if same(p) && C.int((*[5]uint32)(p)[3]) == a5 {
				return 0
			}
		}
		(*[5]uint32)(p)[4] = newSubtile(a5)
		return 1
	}
	if (*[5]uint32)(a)[4] == 0 {
		(*[5]uint32)(a)[4] = newSubtile(nox_xxx_mapGenEdge_543EB0(a4, a5))
		return 1
	}
	found := false
	p := a
	for {
		p = (*[5]unsafe.Pointer)(p)[4]
		if same(p) && sub_543E60(C.int(uintptr(p)), a5) != 0 {
			found = true
		}
		if (*[5]uint32)(p)[4] == 0 {
			break
		}
	}
	if !found {
		(*[5]uint32)(p)[4] = newSubtile(nox_xxx_mapGenEdge_543EB0(a4, a5))
		return 1
	}
	// Removes the subtiles after a matching one that take its variation, while there are some.
	type subtileNode struct {
		_    [16]byte
		Next *subtileNode
	}
	for (*[5]uint32)(a)[4] != 0 {
		removed := false
		for t := a; ; {
			t = (*[5]unsafe.Pointer)(t)[4]
			if same(t) {
				for j := (*subtileNode)(t); j.Next != nil; {
					s := j.Next
					if same(unsafe.Pointer(s)) && sub_543E60(C.int(uintptr(t)), sub_411490(C.int((*[4]uint32)(unsafe.Pointer(s))[2]), C.int((*[4]uint32)(unsafe.Pointer(s))[3]))) != 0 {
						removed = true
						j.Next = s.Next
						nox_xxx_tileFreeTileOne_4221E0(unsafe.Pointer(s))
					} else {
						j = s
					}
				}
			}
			if (*[5]uint32)(t)[4] == 0 {
				break
			}
		}
		if !removed {
			return 1
		}
	}
	return 1
}

//export sub_51DA70
func sub_51DA70(a1, a2, a3, a4, a5 C.int) C.int {
	// Sets the tile (a4 = 1) or the edge (a4 = 2) of the cell (a1, a2) of the grid to the one of a3
	// (none for 0), with its variation by its place (from the one at 12 and 16 of a3).
	t := (*tilePlacement)(intPtr(a3))
	var img, vari C.int
	switch {
	case t == nil:
		img, vari = 255, 0
	case t.Relative != 0 && t.Side == 0:
		img, vari = C.int(t.Image), 0
		t.X = uint32(a1)
		t.Y = uint32(a2)
		t.Side = uint8(a4)
	default:
		dx, dy := a1, a2
		var dir C.int
		if t.Relative == 0 {
			dir = C.int(bool2int(a4 != 1))
		} else {
			dx -= C.int(t.X)
			dy -= C.int(t.Y)
			if d := t.Side; C.int(d) != a4 {
				dir = -1
				if d == 1 {
					dir = 1
				}
			}
		}
		img = C.int(t.Image)
		w := C.int(C.nox_tile_defs_arr[img].field_52)
		x := (dy + dx) % w
		h := C.int(C.nox_tile_defs_arr[img].field_53)
		y := (dir + dy - dx) % h
		if x < 0 {
			x += w
		}
		if y < 0 {
			y += h
		}
		if memmap.Uint32(0x973F18, 35916) == 1 {
			vari = C.int(C.dword_5d4594_3835348)
		} else {
			vari = x + y*w
		}
	}
	var off int
	var flag uint8
	switch a4 {
	case 2:
		off, flag = 24, 2
	case 1:
		off, flag = 4, 1
	default:
		return 0
	}
	rows := unsafe.Slice(C.ptr_5D4594_2650668, int(a1)+1)
	cell := unsafe.Pointer(&unsafe.Slice(rows[a1], int(a2)+1)[a2])
	if C.dword_5d4594_3835352 == 1 {
		v1, v2 := C.int(255), C.int(0)
		if t != nil {
			v1, v2 = C.int(t.Field24), C.int(t.Field28)
		}
		return nox_xxx_tile_543C50((*C.uint32_t)(unsafe.Pointer(&(*[44]byte)(cell)[off])), img, vari, v1, v2, a5)
	}
	if C.int((*[11]uint32)(cell)[(off)/4]) == img && C.int((*[11]uint32)(cell)[(off+4)/4]) == vari {
		return 0
	}
	(*[11]uint32)(cell)[(off)/4] = uint32(img)
	(*[11]uint32)(cell)[(off+4)/4] = uint32(vari)
	if img == 255 {
		nox_xxx_tileFreeTile_422200(C.int(uintptr(cell)) + C.int(off))
	}
	if t != nil {
		*(*uint8)(cell) = *(*uint8)(cell) | flag
	} else {
		*(*uint8)(cell) = *(*uint8)(cell) &^ flag
	}
	return 1
}

//export sub_543BC0
func sub_543BC0(a1, a2, a3, a4, a5, a6 C.int) {
	// Sets the tile or the edge (by the flags a3) of the cell (a1, a2) to a5 (with a6 at 28), unless
	// it is at the border, or it has the tile or the edge a4.
	if a1 <= 0 || a1 >= 127 || a2 <= 0 || a2 >= 127 {
		return
	}
	if a3&1 != 0 && a2 == 1 || a3&2 != 0 && a1 == 1 {
		return
	}
	rows := unsafe.Slice(C.ptr_5D4594_2650668, int(a1)+1)
	cell := unsafe.Pointer(&unsafe.Slice(rows[a1], int(a2)+1)[a2])
	if a3&2 != 0 && a4 == C.int((*[7]uint32)(cell)[6]) {
		return
	}
	if a3&1 == 0 || a4 != C.int((*[7]uint32)(cell)[1]) {
		if a5 != 0 {
			(*[8]uint32)(intPtr(a5))[7] = uint32(a6)
			sub_51DA70(a1, a2, a5, a3, 1)
		}
	}
}
