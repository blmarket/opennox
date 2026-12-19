package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the sides of the walls and the drawables to the player, and the entries of the
// grids of the types, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// playerDrawable is the drawable of the player (at 8 of 0x852978), or none.
func playerDrawable() unsafe.Pointer {
	return intPtr(C.int(memmap.Uint32(0x852978, 8)))
}

//export sub_476080
func sub_476080(a1 *C.uchar) C.int {
	// The side (of the y of the cells of 23) of the wall a1 (of its kind at 0, and its place at 5
	// and 6) to the player: of the bottom (of 22 more) for the player behind the diagonal.
	p := unsafe.Pointer(a1)
	y := 23 * int32((*[7]uint8)(p)[6])
	pd := playerDrawable()
	if pd == nil {
		return C.int(y + 11)
	}
	var v1, v2 int32
	switch *(*uint8)(p) {
	case 0, 3, 0xB:
		v1, v2 = -23, 23*int32((*[7]uint8)(p)[5])+22
	case 1, 4, 0xC:
		v1, v2 = 23, 23*int32((*[7]uint8)(p)[5])
	default:
		return C.int(y + 11)
	}
	v4 := int32((*[5]uint32)(pd)[3]) - v2
	v5 := v1*(int32((*[5]uint32)(pd)[4])-y) - 23*v4
	if v1 < 0 {
		v5 = 23*v4 - v1*(int32((*[5]uint32)(pd)[4])-y)
	}
	if v5 < 0 {
		y += 22
	}
	return C.int(y)
}

//export sub_4761B0
func sub_4761B0(a1p *nox_drawable) C.int {
	// The side (of the y) of the drawable a1p (of its direction at 299, of its offsets at 196184)
	// to the player: of the offset for the player on its side.
	p := unsafe.Pointer(a1p)
	k := uintptr((*[300]uint8)(p)[299])
	dx := int32(memmap.Uint32(0x587000, 196184+8*k))
	dy := int32(memmap.Uint32(0x587000, 196188+8*k))
	res := int32((*[5]uint32)(p)[4])
	pd := playerDrawable()
	if pd == nil {
		return C.int(res + dy/2)
	}
	px, py := int32((*[5]uint32)(pd)[3]), int32((*[5]uint32)(pd)[4])
	v3 := (py-res)*dx - (px-int32((*[5]uint32)(p)[3]))*dy
	if dx < 0 {
		v3 = (px-int32((*[5]uint32)(p)[3]))*dy - (py-res)*dx
	}
	v4 := res + dy
	if v3 >= 0 {
		if v4 <= res {
			res += dy
		}
	} else if v4 > res {
		res += dy
	}
	return C.int(res)
}

// gridOfType is the first entry (of 140 bytes) of the grid of 2 by 2 at off of a sprite (at 0) of
// the type a1 (at 108, of no flags 0x13001000 at 112), else the first free one, or none.
func gridOfType(off uintptr, a1 C.int) *C.char {
	for v1 := uintptr(0); v1 < 2; v1++ {
		for v3 := uintptr(0); v3 < 2; v3++ {
			d := intPtr(C.int(memmap.Uint32(0x5D4594, off+140*v1+280*v3)))
			if d != nil && AsDrawableP(d).TypeIDVal == uint32(a1) && uint32(AsDrawableP(d).ObjClass)&0x13001000 == 0 {
				return (*C.char)(memmap.PtrOff(0x5D4594, off+140*(v1+2*v3)))
			}
		}
	}
	for v6 := uintptr(0); v6 < 2; v6++ {
		for v8 := uintptr(0); v8 < 2; v8++ {
			if memmap.Uint32(0x5D4594, off+140*v6+280*v8) == 0 {
				return (*C.char)(memmap.PtrOff(0x5D4594, off+140*(v6+2*v8)))
			}
		}
	}
	return nil
}

//export sub_4C1910
func sub_4C1910(a1 C.int) *C.char { return gridOfType(1319284, a1) }

//export sub_4C19C0
func sub_4C19C0(a1 C.int) *C.char { return gridOfType(1320308, a1) }
