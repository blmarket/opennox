package legacy

/*
#include "defs.h"
extern uint32_t dword_8531A0_2576;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the sprites of the walls (of their variations), the items of the first weapons of
// the players in the cells of the inventory, the marks of the teams of the players, and the
// overlaps of the chat bubbles, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export sub_42A650
func sub_42A650(a1 *C.uchar) C.int {
	// Sets the variation (at 2) of the wall a1: its position x (at 5) modulo 3 for the directions
	// 0 and 1 (at 0), else 0. Returns the sprite of its definition (at 1), direction, variation and
	// flag 8 (at 4, as 2), and sets the variation to 0 of none.
	p := unsafe.Pointer(a1)
	v1 := *(*uint8)(p)
	(*[6]uint8)(p)[2] = 0
	if v1 == 0 {
		(*[6]uint8)(p)[2] = (*[6]uint8)(p)[5] % 3
	}
	if v1 == 1 {
		(*[6]uint8)(p)[2] = (*[6]uint8)(p)[5] % 3
	}
	result := C.int(uintptr(nox_xxx_getWallSprite_46A3B0(int((*[6]uint8)(p)[1]), int(v1), int((*[6]uint8)(p)[2]), int((*[6]uint8)(p)[4]>>2&2))))
	if result == 0 {
		(*[6]uint8)(p)[2] = 0
	}
	return result
}

//export sub_4678D0
func sub_4678D0() C.int {
	// The word (at 0, its item) of the cell of the inventory of the item (at 128) of the first
	// drawable of the lists of the inventory of the type of the first weapon of the player (at
	// dword_8531A0_2576, of the bits 2 to 26 of its weapons at 4) with one. 0 of no player, of none
	// or of no cell.
	v0 := intPtr(C.int(C.dword_8531A0_2576))
	if v0 == nil {
		return 0
	}
	var v3 C.int
	for v1 := 1; ; {
		if 1<<v1 != 2 {
			if uint32(1<<v1)&(*[2]uint32)(v0)[1] != 0 {
				v2 := sub_415840(1 << v1)
				v3 = sub_461600(C.int(v2))
				if v3 != 0 {
					break
				}
			}
		}
		if v1++; v1 >= 27 {
			return 0
		}
	}
	v5 := sub_461EF0(C.int((*[33]uint32)(intPtr(v3))[32]))
	if v5 == nil {
		return 0
	}
	return C.int(*(*uint32)(*(*unsafe.Pointer)(unsafe.Pointer(v5))))
}

//export sub_46E080
func sub_46E080(a1 C.int) C.int {
	// The mark of the team of the player a1 (of its code at 2060): of the flag 32 of the game, 2 and
	// 3 for the codes at 1090128 and 1090130 (of 16 bits); else of the flag 64, 4 for the code at
	// 1090132; else of the flag 16, 1 for the buff 30 of its drawable. 0 of none.
	p := intPtr(a1)
	if nox_common_gameFlags_check_40A5C0(32) {
		v1 := AsPlayerP(p).NetCodeVal
		if v1 == uint32(memmap.Uint16(0x5D4594, 1090128)) {
			return 2
		}
		if v1 == uint32(memmap.Uint16(0x5D4594, 1090130)) {
			return 3
		}
	} else if nox_common_gameFlags_check_40A5C0(64) {
		if AsPlayerP(p).NetCodeVal == uint32(memmap.Uint16(0x5D4594, 1090132)) {
			return 4
		}
	} else if nox_common_gameFlags_check_40A5C0(16) {
		if v3 := nox_xxx_netSpriteByCodeDynamic_45A6F0(int(AsPlayerP(p).NetCodeVal)); v3 != nil {
			if nox_client_drawable_testBuff_4356C0(v3, 30) {
				return 1
			}
		}
	}
	return 0
}

//export sub_48E480
func sub_48E480(a1, a2 *C.nox_chat_bubble_t) C.int {
	// Whether the bubbles a1 and a2 overlap, of their rectangles (at 648 to 676) widened by the
	// height of the font (of none, signed) on each side. The C code compares unsigned the left of
	// a1 with the right of a2, the right of a1 with the left of a2, and the top of a1 with the
	// bottom of a2, and signed the bottom of a1 with the top of a2.
	v2 := uint32(nox_xxx_guiFontHeightMB_43F320(nil))
	v3 := uint32(a1.x)
	v7 := uint32(a1.y) - v2
	v4 := v2 + v3 + uint32(a1.width)
	v5 := int32(v2 + uint32(a1.y) + uint32(a1.height))
	v8 := uint32(a2.y)
	return C.int(bool2int(v3-v2 < v2+uint32(a2.x)+uint32(a2.width) && v4 > uint32(a2.x)-v2 &&
		v7 < v2+v8+uint32(a2.height) && v5 > int32(v8-v2)))
}
