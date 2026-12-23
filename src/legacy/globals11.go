package legacy

/*
#include <string.h>
#include "defs.h"
extern uint32_t array_5D4594_1049872[9];
extern uint32_t dword_5d4594_3798812;
extern uint32_t dword_5d4594_3798816;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern uint32_t dword_5d4594_251572;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions with globals (inventory stacks, journal values, lists of drawables, redraws of tiles,
// and the EDGE section of thing.bin), ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_thing_read_EDGE_411850
func nox_thing_read_EDGE_411850(f *nox_memfile, a2 *C.uint8_t) C.int {
	// Reads an edge (of 60 bytes, at 0x85B3FC+28644) of the up to 64.
	if C.dword_5d4594_251572 >= 64 {
		return 0
	}
	nox_memfile_skip(f, 4)
	n := nox_memfile_read_u8(f)
	var name [256]C.char
	nox_memfile_read(unsafe.Pointer(&name[0]), 1, C.int(n), f)
	name[n] = 0
	e := &tileEdges()[C.dword_5d4594_251572]
	if int(n) >= len(e.Name) {
		return 0
	}
	copy(e.Name[:], unsafe.Slice((*byte)(unsafe.Pointer(&name)), int(n)+1))
	e.Field36 = uint32(nox_memfile_read_i32(f))
	e.Field40 = uint32(nox_memfile_read_i32(f))
	e.Field57 = uint8(nox_memfile_read_u8(f))
	v28 := uint8(nox_memfile_read_u8(f))
	e.Frames = v28
	e.First = 0
	v := uint8(nox_memfile_read_u8(f))
	e.Field55 = v
	e.Field56 = v
	if nox_memfile_read_u8(f) == 1 {
		return 0
	}
	v17 := uint8(nox_memfile_read_u8(f))
	e.Height = v17
	v19 := uint8(nox_memfile_read_u8(f))
	e.Width = v19
	e.Variants = 2 * (uint16(v17) + uint16(v19))
	e.Images = nil
	for k := 2 * int32(v28) * (int32(v17) + int32(v19)); k > 0; k-- {
		v23 := nox_memfile_read_i32(f)
		*a2 = C.uint8_t(memmap.Uint8(0x5D4594, 251580))
		if v23 == -1 {
			nox_memfile_skip(f, 1)
			m := nox_memfile_read_u8(f)
			nox_memfile_read(unsafe.Pointer(a2), 1, C.int(m), f)
			unsafe.Slice(a2, int(m)+1)[m] = 0
		}
	}
	if nox_memfile_read_i32(f) != 0x454E4420 { // END
		return 0
	}
	C.dword_5d4594_251572++
	return 1
}

//export sub_4623E0
func sub_4623E0(a1 *C.uint32_t, a2 C.int) *C.uint32_t {
	// Adds the drawable a1 to the list a2 (by 368 and 372) of array_5D4594_1049872: after the
	// last one of a stack (of the flags 0x2000000 at 112, and 0x10 or 0x140 at 116), else first.
	p := unsafe.Pointer(a1)
	var res unsafe.Pointer
	if uint32(AsDrawableP(p).ObjClass)&0x2000000 != 0 {
		v2 := uint32(AsDrawableP(p).ObjSubClass)
		if v2&0x140 != 0 || v2&0x10 != 0 {
			res = intPtr(C.int(C.array_5D4594_1049872[a2]))
			if res != nil {
				for unsafe.Pointer(AsDrawableP(res).NextPtr) != nil {
					res = unsafe.Pointer(AsDrawableP(res).NextPtr)
				}
				if v2&0x140 != 0 && v2&0x40 != 0 && uint32(AsDrawableP(res).ObjClass)&0x2000000 != 0 && uint32(AsDrawableP(res).ObjSubClass)&0x100 != 0 {
					res = unsafe.Pointer(AsDrawableP(res).Field_93)
				}
			}
		}
	}
	type drawableLinks11 struct {
		_    [368]byte
		Next uint32
		Prev uint32
	}
	if res != nil {
		if v5 := unsafe.Pointer(AsDrawableP(res).NextPtr); v5 != nil {
			(*drawableLinks11)(v5).Prev = uint32(uintptr(p))
		}
		(*drawableLinks11)(p).Next = (*drawableLinks11)(res).Next
		(*drawableLinks11)(res).Next = uint32(uintptr(p))
		(*drawableLinks11)(p).Prev = uint32(uintptr(res))
		return (*C.uint32_t)(res)
	}
	(*drawableLinks11)(p).Prev = 0
	(*drawableLinks11)(p).Next = uint32(C.array_5D4594_1049872[a2])
	res = intPtr(C.int(C.array_5D4594_1049872[a2]))
	if res != nil {
		(*drawableLinks11)(res).Prev = uint32(uintptr(p))
	}
	C.array_5D4594_1049872[a2] = C.uint32_t(uintptr(p))
	return (*C.uint32_t)(res)
}

//export sub_467850
func sub_467850(a1 C.int) C.int {
	if v := nox_xxx_cliInventoryFirstItemByTT_467520(a1); v != nil {
		return C.int((*C.nox_inventory_cell_t)(unsafe.Pointer(v)).field_140)
	}
	return 0
}

//export nox_xxx_tileCheckRedrawMB_482570
func nox_xxx_tileCheckRedrawMB_482570(vp *nox_draw_viewport_t) C.int {
	// Whether a tile in the viewport (of the grid at dword_5d4594_3798812, 3798816) is to redraw.
	a := (*noxrender.Viewport)(unsafe.Pointer(vp))
	gx, gy := int32(C.dword_5d4594_3798812), int32(C.dword_5d4594_3798816)
	// (The C code divides the first one as unsigned, and the second one as signed.)
	v2 := int32((uint32(a.World.Min.X) - uint32(a.Screen.Min.X) - 11) / 46)
	if v2 < 0 {
		v2 = 0
	}
	v12 := gx + v2 - 1
	if v12 >= 128 {
		v12 = 127
		v2 = 127 - gx
	}
	v3 := (int32(a.World.Min.Y)-int32(a.Screen.Min.Y)-11)/46 - 1
	if v3 < 0 {
		v3 = 0
	}
	v4 := gy + v3
	if gy+v3 >= 128 {
		v3 = 127 - gy
		v4 = 127
	}

	for v11 := v3; v11 < v4; v11++ {
		for v6 := v2; v6 < v12; v6++ {
			c := &floorColumn(v6)[v11]
			if c.Flags&1 != 0 && C.nox_tile_defs_arr[c.First.Tile].field_58&1 == 1 {
				return 1
			}
			if c.Flags&2 != 0 && C.nox_tile_defs_arr[c.Second.Tile].field_58&1 == 1 {
				return 1
			}
		}
	}
	return 0
}

//export sub_500750
func sub_500750(a1 *C.char) C.int {
	if q := nox_xxx_scriptGetJournal_5005E0(a1); q != nil {
		return C.int((*C.nox_journalQuest_t)(unsafe.Pointer(q)).value)
	}
	return 0
}
