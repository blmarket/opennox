package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of tables of the client: of the animations of the player, the abilities (of their
// timers), the allies, the rectangles, the found items, and the lists of votes, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export nox_xxx_playerAnimCheck_4372B0
func nox_xxx_playerAnimCheck_4372B0() C.int {
	// Whether the drawable of the player (if any) is of the animations 1, 2 or 51 (at 276).
	if p := *(*unsafe.Pointer)(memmap.PtrOff(0x852978, 8)); p != nil {
		if v := uint32(uintptr(unsafe.Pointer(asPlayerUpdate(p).Player))); v != 1 && v != 2 && v != 51 {
			return 0
		}
	}
	return 1
}

//export sub_461090
func sub_461090(a1, a2 C.int) *C.char {
	// Sets the abilities a1 (of the 5, of 24 bytes, at 1047788) to a2 (at 8), and their timers (at
	// 20, of the frame for a2 of 0).
	frame := gameFrame()
	for off := uintptr(1047788); off < 1047908; off += 24 {
		if memmap.Uint32(0x5D4594, off) == uint32(a1) {
			v := uint32(0)
			if a2 == 0 {
				v = frame
			}
			*memmap.PtrUint32(0x5D4594, off+20) = v
			*memmap.PtrUint32(0x5D4594, off+8) = uint32(a2)
		}
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, 1047928))
}

//export sub_4610D0
func sub_4610D0(a1 C.uchar) *C.char {
	// Sets the ability a1 (or all of them, for 6) to 1.
	if a1 != 6 {
		return sub_461090(C.int(memmap.Uint32(0x5D4594, uintptr(1047764+24*int(a1)))), 1)
	}
	var res *C.char
	for off := uintptr(1047788); off < 1047908; off += 24 {
		res = sub_461090(C.int(memmap.Uint32(0x5D4594, off)), 1)
	}
	return res
}

//export sub_461160
func sub_461160(a1 C.int) C.int {
	// Whether the ability a1 is of the bit a1 of its flags (at 12).
	for off := uintptr(1047788); off < 1047908; off += 24 {
		if memmap.Uint32(0x5D4594, off) == uint32(a1) {
			return C.int(bool2int(uint32(1)<<(uint32(a1)&31)&memmap.Uint32(0x5D4594, off+12) != 0))
		}
	}
	return 0
}

//export sub_4951C0
func sub_4951C0() *C.char {
	// Clears the 32 allies (of 16 bytes, at 1200916).
	for off := uintptr(1200916); off < 1201428; off += 16 {
		*memmap.PtrUint32(0x5D4594, off+12) = 0
		*memmap.PtrUint16(0x5D4594, off+6) = 0
		*memmap.PtrUint16(0x5D4594, off+8) = 0
		*memmap.PtrUint8(0x5D4594, off+4) = 0
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, 1201434))
}

//export sub_494FF0
func sub_494FF0() *C.char {
	// The first of the allies not in use (at 12), or nil.
	for off := uintptr(1200916); off < 1201428; off += 16 {
		if memmap.Uint32(0x5D4594, off+12) == 0 {
			return (*C.char)(memmap.PtrOff(0x5D4594, off))
		}
	}
	return nil
}

//export sub_437860
func sub_437860(a1, a2 C.int) C.int {
	// The index of the rectangle (of the 4, of 8 bytes, at 87528) of the point (a1, a2) strictly
	// in it, or 0.
	for i := 0; i < 4; i++ {
		off := uintptr(87528 + 8*i)
		x1, y1 := C.int(int16(memmap.Uint16(0x587000, off))), C.int(int16(memmap.Uint16(0x587000, off+2)))
		x2, y2 := C.int(int16(memmap.Uint16(0x587000, off+4))), C.int(int16(memmap.Uint16(0x587000, off+6)))
		if a1 > x1 && a1 < x2 && a2 > y1 && a2 < y2 {
			return C.int(i)
		}
	}
	return 0
}

// foundItem is whether a1 is of the items (of their count at cnt, and of size n) at off.
func foundItem(cnt, off, n uintptr, a1 C.int) C.int {
	for i := uintptr(0); i < uintptr(memmap.Uint8(0x5D4594, cnt)); i++ {
		if memmap.Uint32(0x5D4594, off+n*i) == uint32(a1) {
			return 1
		}
	}
	return 0
}

//export sub_46E130
func sub_46E130(a1 C.int) C.int {
	return foundItem(1090116, 1087248, 56, a1)
}

//export sub_46E1E0
func sub_46E1E0(a1 C.int) C.int {
	return foundItem(1090117, 1084192, 80, a1)
}

type voteListItem77 struct {
	_   [8]byte
	Val uint32
}

//export sub_48D560
func sub_48D560(a1 C.ushort) C.int {
	// Whether a1 is of the votes (of values at 8) of the list at 1197340.
	for p := listNext(memmap.PtrOff(0x5D4594, 1197340)); p != nil; p = listNext(p) {
		if (*voteListItem77)(p).Val == uint32(a1) {
			return 1
		}
	}
	return 0
}

//export sub_48D760
func sub_48D760() {
	// Frees the votes of the list at 1197340, and clears it and their count.
	listFree(memmap.PtrOff(0x5D4594, 1197340))
	nox_common_list_clear_425760((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1197340)))
	*memmap.PtrUint16(0x5D4594, 1197360) = 0
}
