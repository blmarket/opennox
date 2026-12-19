package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the items of the inventory (in its grid, or dragged), the tables of pointers and
// flags, the modes of the client, and the fields of packets, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

// draggedItem is the dragged item (at 1049848) if it is of the net code a1 (at 128), or nil.
func draggedItem(a1 C.int) unsafe.Pointer {
	p := *(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1049848))
	if p == nil || C.int((*[33]uint32)(p)[32]) != a1 {
		return nil
	}
	return p
}

// foundCell is the cell of the grid of the item a1 (of its drawable at 0), or nil.
func foundCell(a1 C.int) unsafe.Pointer {
	if sub_461EF0(a1) == nil {
		return nil
	}
	return *(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1049788))
}

//export sub_4676D0
func sub_4676D0(a1 C.int) C.int {
	// The drawable of the item a1, or the dragged item of it, or 0.
	if cell := foundCell(a1); cell != nil {
		return C.int(*(*uint32)(cell))
	}
	return C.int(uintptr(draggedItem(a1)))
}

//export sub_467700
func sub_467700(a1 C.int) C.int {
	// The count (at 140) of the cell of the item a1, or 1 for the dragged item of it, or 0.
	if cell := foundCell(a1); cell != nil {
		return C.int((*[141]uint8)(cell)[140])
	}
	if draggedItem(a1) != nil {
		return 1
	}
	return 0
}

//export sub_4675E0
func sub_4675E0(a1 C.int, a2, a3 C.short) C.short {
	// Sets the position (at 292) of the drawable of the item a1, or of the dragged item of it. Its
	// result is the low word of the drawable, or else of the dragged item, or a3.
	if cell := foundCell(a1); cell != nil {
		d := *(*unsafe.Pointer)(cell)
		(*[148]uint16)(d)[146] = uint16(a2)
		(*[148]uint16)(d)[147] = uint16(a3)
		return C.short(uintptr(d))
	}
	if d := draggedItem(a1); d != nil {
		(*[148]uint16)(d)[146] = uint16(a2)
		(*[148]uint16)(d)[147] = uint16(a3)
		return a3
	}
	return C.short(memmap.Uint16(0x5D4594, 1049848))
}

//export sub_467930
func sub_467930(a1, a2, a3 C.int) *C.char {
	// Sets the values (at 448) of the drawable of the item a1, and of the windows of its cell (of
	// 1 at 132): its cell, or the result of the windows, or nil.
	if a1 == 0 {
		return nil
	}
	cell := foundCell(a1)
	if cell == nil {
		return nil
	}
	d := *(*unsafe.Pointer)(cell)
	(*[226]uint16)(d)[224] = uint16(a2)
	(*[226]uint16)(d)[225] = uint16(a3)
	if (*[34]uint32)(cell)[33] == 1 {
		return (*C.char)(intPtr(sub_470D90(a2, a3)))
	}
	return (*C.char)(cell)
}

//export sub_41DA10
func sub_41DA10(a1 C.int) C.int {
	// Clears the data (of 46 bytes, if any) of the entry a1 (of 16 bytes, at 58132), and its flag.
	off := uintptr(58132 + 16*int(a1))
	if p := *(*unsafe.Pointer)(memmap.PtrOff(0x587000, off)); p != nil {
		clear(unsafe.Slice((*byte)(p), 46))
		*memmap.PtrUint32(0x587000, off+4) = 0
	}
	return 0
}

//export sub_470650
func sub_470650(a1 C.char, a2 C.short) C.char {
	// Sets the mode (at 1090132) for a1: 0 for 0 and 1, a2 for 2 and 4.
	switch a1 {
	case 0, 1:
		*memmap.PtrUint16(0x5D4594, 1090132) = 0
	case 2, 4:
		*memmap.PtrUint16(0x5D4594, 1090132) = uint16(a2)
		return C.char(a2)
	}
	return a1
}

//export sub_42C770
func sub_42C770(this *C.nox_packet_field_t) C.int {
	// Frees the data of the field, and resets it (of the id at 741688).
	C.free(this.data)
	C.strcpy((*C.char)(unsafe.Pointer(this)), (*C.char)(memmap.PtrOff(0x5D4594, 741688)))
	this.data_type = 0
	this.size = 0
	// (As words: the stores of Go pointers see the old values, of the string over them.)
	(*[4]uint32)(unsafe.Pointer(this))[2] = 0
	(*[4]uint32)(unsafe.Pointer(this))[3] = 0
	return 0
}
