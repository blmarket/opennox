package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that clear lists, check the names of facades, and find the volumes of distances, ported
// to Go. They keep their C names and signatures, for the C code that calls them.

func sub_452010() int32 {
	// Clears the 60 lists (of 12 bytes) at 839892, and counts it (at 1045444).
	for i := 0; i < 60; i++ {
		nox_common_list_clear_425760(&soundRanks()[i/10][i%10])
	}
	*memmap.PtrUint32(0x5D4594, 1045444)++
	return int32(memmap.Uint32(0x5D4594, 1045444))
}

func nox_xxx_checkFacade_4117E0(tile *nox_tileDef_t) int32 {
	// Whether the name of the tile is of the names of facades (ending in none, at 26488).
	for off := uintptr(26488); ; off += 4 {
		name := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)))
		if name == nil {
			return 0
		}
		if cStrcmp(name, &tile.name[0]) == 0 {
			return 1
		}
	}
}

func sub_4C4EC0(a1 *nox_draw_viewport_t, a2 *client.Drawable) int8 {
	// The volume (of 128 at most, or -1 for the buff 21 of the drawable of the player) of the
	// distance of the point a2 (at 12) to the center of the rectangle a1 (at 16, of sizes at 32).
	if dr := (*nox_drawable)(*(*unsafe.Pointer)(memmap.PtrOff(0x852978, 8))); dr != nil && bool(nox_client_drawable_testBuff_4356C0(dr, 21)) {
		return -1
	}
	vp := a1
	dr := a2
	v3 := int32(uint32(dr.PosVec.X) - uint32(vp.width)/2 - uint32(vp.field_4))
	v4 := int32(uint32(dr.PosVec.Y) - uint32(vp.height)/2 - uint32(vp.field_5))
	v5 := int32(128 - uint32((v3*v3+v4*v4)<<7)/memmap.Uint32(0x587000, 185464))
	if v5 < 0 {
		return 0
	}
	if v5 > 128 {
		return -128
	}
	return int8(v5)
}
