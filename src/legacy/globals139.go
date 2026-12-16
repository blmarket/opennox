package legacy

/*
#include "defs.h"
extern uint32_t array_5D4594_1049872[9];
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the quick potions of the client, the adds and removes of the items of the
// inventory, the bows of the equipment, the ends of the sounds, and the timeouts of the pings,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// quickPotion uses the first item of the type of the quick potion at off, if any, unless of the
// cursor.
func quickPotion(off uintptr) {
	if nox_xxx_guiCursor_477600() != 0 {
		return
	}
	if v := memmap.Uint32(0x5D4594, off); v != 0 {
		nox_xxx_cliUseCurePoison_4674E0(C.int(v))
	}
}

//export nox_client_quickHealthPotion_472220
func nox_client_quickHealthPotion_472220() { quickPotion(1090308) }

//export nox_client_quickManaPotion_472240
func nox_client_quickManaPotion_472240() { quickPotion(1090844) }

//export nox_client_quickCurePoisonPotion_472260
func nox_client_quickCurePoisonPotion_472260() { quickPotion(1091380) }

//export sub_461970
func sub_461970(a1, a2 C.int) *C.int {
	// Adds the value a1 to the first cell of the items of the type a2 of the inventory (but the last
	// row, of less than 32 values), unless of the class 0x4000000 (at 32) of the type. Its result is
	// of the cell.
	if ldU32(unsafe.Pointer(nox_get_thing(int(a2))), 32)&0x4000000 != 0 {
		return nil
	}
	for row := 0; row < C.NOX_INVENTORY_ROW_COUNT-1; row++ {
		for col := 0; col < 4; col++ {
			p := invCell(row + C.NOX_INVENTORY_ROW_COUNT*col)
			cnt := ldU8(p, 140)
			if cnt != 0 && C.int(ldU32(ldPtr(p, 0), 108)) == a2 && cnt < 0x20 {
				stU32(p, 4*(int(cnt)+1), uint32(a1))
				stU8(p, 140, cnt+1)
				return (*C.int)(p)
			}
		}
	}
	return nil
}

//export sub_461E60
func sub_461E60(a1 ***C.uint64_t) **C.uint64_t {
	// Removes the value (of the index at 4) of the cell (at 0) a1 of the inventory, and its item
	// (deleted) of no values, and the secondary weapon of it (of the flag at 136). Its result is of
	// the cell for the flag.
	selection := (*inventorySelection)(unsafe.Pointer(a1))
	cell := selection.Cell
	for v2 := int(selection.Index); v2 < int(ldU8(cell, 140))-1; {
		v2++
		stU32(cell, 4*v2, ldU32(cell, 4*v2+4))
	}
	cnt := ldU8(cell, 140) - 1
	stU8(cell, 140, cnt)
	if cnt == 0 {
		nox_xxx_spriteDelete_45A4B0((*nox_drawable)(ldPtr(cell, 0)))
		stU32(cell, 0, 0)
	}
	if ldU32(cell, 136) == 0 {
		return nil
	}
	nox_xxx_clientSetAltWeapon_461550(0)
	stU32(cell, 136, 0)
	return (**C.uint64_t)(cell)
}

//export sub_4526F0
func sub_4526F0(a1 C.int) C.int {
	// Ends the sound of a1 (of its data at 152): of the time at 284 (of the state 1, of the fields at
	// 296 or 568, or 4), or of the state.
	v1 := ldPtr(intPtr(a1), 152)
	stU32(v1, 24, ldU32(v1, 24)&0xFFFFFFFD)
	if ldU32(v1, 28) == 4 {
		return 0
	}
	v2 := uint32(4)
	if ldU32(v1, 296) != 0 || ldU32(v1, 568) != 0 {
		v2 = 1
	} else {
		stU32(v1, 284, 0)
	}
	if v := ldU32(v1, 284); v != 0 {
		sub_452690(C.int(uintptr(v1)), C.longlong(v), C.int(v2))
		stU32(v1, 284, 0)
		return 0
	}
	stU32(v1, 28, v2)
	return 0
}

//export sub_57B140
func sub_57B140() C.bool {
	// Whether the ping (at 2523796) is of 5 seconds ago (of the time at 2523788) or more.
	if memmap.Uint64(0x5D4594, 2523796) == 0 {
		return false
	}
	return C.bool(uint64(nox_xxx___Getcvt_57B180())+5000 < uint64(nox_platform_get_ticks()))
}

//export sub_4615C0
func sub_4615C0() C.int {
	// The drawable at 8 of the equipment, of a bow (of the type at 1063640) in its chain (of the
	// nexts at 368), or the one at 7.
	v0 := memmap.Uint32(0x5D4594, 1063640)
	if v0 == 0 {
		v0 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Bow")))
		*memmap.PtrUint32(0x5D4594, 1063640) = v0
	}
	arr := &C.array_5D4594_1049872
	if arr[8] == 0 {
		return C.int(arr[7])
	}
	for v1 := intPtr(C.int(arr[8])); ldU32(v1, 108) != v0; {
		if v1 = ldPtr(v1, 368); v1 == nil {
			return C.int(arr[7])
		}
	}
	return C.int(arr[8])
}
