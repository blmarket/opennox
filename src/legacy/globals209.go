package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the deletes of the lists of sprites and of the sprites of rays, and of the draws of
// the shiny spots, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export nox_xxx_spriteDeleteSomeList_49C4B0
func nox_xxx_spriteDeleteSomeList_49C4B0() {
	// Deletes the sprites of the list (at 1303540) of its count (at 1304308, of none as unsigned;
	// signed, of the first one at least), and empties it.
	if memmap.Uint32(0x5D4594, 1304308) != 0 {
		for i := int32(0); ; {
			dr := *memmap.PtrPtr(0x5D4594, uintptr(1303540+4*i))
			nox_xxx_spriteDeleteStatic_45A4E0_drawable((*nox_drawable)(dr))
			if i++; i >= memmap.Int32(0x5D4594, 1304308) {
				break
			}
		}
	}
	*memmap.PtrUint32(0x5D4594, 1304308) = 0
	sub_4C5050()
}

//export nox_xxx_clientRemoveRayEffect_49C450
func nox_xxx_clientRemoveRayEffect_49C450(a1 C.int) {
	// Deletes the first static sprite (of 96, at 1303924) of the ray a1 (of its words at 3 and 5,
	// as the ones at 437 and 441 of the sprite), and empties its slot.
	p := intPtr(a1)
	for i := uintptr(0); i < 96; i++ {
		slot := memmap.PtrPtr(0x5D4594, 1303924+4*i)
		if dr := *slot; dr != nil && uint32(ldU16(p, 3)) == ldU32(dr, 437) && uint32(ldU16(p, 5)) == ldU32(dr, 441) {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable((*nox_drawable)(dr))
			*slot = nil
			return
		}
	}
}

//export nox_xxx_drawShinySpot_4C4F40
func nox_xxx_drawShinySpot_4C4F40(vp *nox_draw_viewport_t, dr *nox_drawable) C.short {
	// Draws the frame of the animation of the shiny spots (at 1321524, loaded of none; of its
	// frames at 96, of their count at 8 and their images at 4) of the frame of the game (of the
	// offset at 128 of the drawable dr) at the point of dr in the viewport vp: each of 2 frames of
	// the game, of a pause after them (of the frames of 8 of each). The count of the cycles, as a
	// short.
	anim := memmap.PtrPtr(0x5D4594, 1321524)
	if *anim == nil {
		*anim = Nox_xxx_gLoadAnim("ShinySpot").C()
	}
	frames := ldPtr(*anim, 96)
	n := uint32(ldU8(frames, 8))
	p, v := unsafe.Pointer(dr), unsafe.Pointer(vp)
	t := gameFrame() + ldU32(p, 128)
	cycles := t / (8 * n)
	if k := int32((t % (8 * n)) >> 1); k < int32(n) {
		img := (*nox_video_bag_image_t)(ldPtr(ldPtr(frames, 4), int(4*k)))
		x := ldU32(p, 12) - ldU32(v, 16) + ldU32(v, 0) - 64
		y := ldU32(v, 4) - uint32(int16(ldU16(p, 106))) - uint32(int16(ldU16(p, 104))) - ldU32(v, 20) + ldU32(p, 16) - 64
		nox_client_drawImageAt_47D2C0(img, int(int32(x)), int(int32(y)))
	}
	return C.short(cycles)
}
