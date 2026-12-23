package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of tables of the client (of 32 entries of ids, at 1200916), and that set and clear
// values of the client (of inventories, of colors, of animations, and of windows), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

type allyEntry56 struct {
	ID     uint32
	Field4 uint8
	_      byte
	X      uint16
	Y      uint16
	_      [2]byte
	Active uint32
}

type rgb56 struct {
	R uint32
	G uint32
	B uint32
}

//export sub_495020
func sub_495020(a1 C.int) *C.char {
	// The entry (of 16 bytes) of the id a1, of the ones in use (at 12), or nil.
	for i := 0; i < 32; i++ {
		e := (*allyEntry56)(memmap.PtrOff(0x5D4594, uintptr(1200916+16*i)))
		if e.Active != 0 && e.ID == uint32(a1) {
			return (*C.char)(unsafe.Pointer(e))
		}
	}
	return nil
}

//export sub_4950C0
func sub_4950C0(a1 C.int) C.int {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	(*allyEntry56)(p).Active = 0
	return 1
}

//export sub_4950F0
func sub_4950F0(a1 C.int, a2 C.char) C.int {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	(*allyEntry56)(p).Field4 = uint8(a2)
	return 1
}

//export sub_495150
func sub_495150(a1 C.int, a2 C.short) C.int {
	p := unsafe.Pointer(sub_495020(a1))
	if p == nil {
		return 0
	}
	(*allyEntry56)(p).X = uint16(a2)
	return 1
}

//export sub_45DB90
func sub_45DB90() C.int {
	clear(memmap.Slice(0x5D4594, 1049544)[:136])
	*memmap.PtrUint8(0x5D4594, 1049680) = 0
	return 0
}

//export sub_469B90
func sub_469B90(a1 *C.int) C.int {
	// Sets the color (of 3 values) a1 at 142296.
	c := (*rgb56)(unsafe.Pointer(a1))
	*memmap.PtrUint32(0x587000, 142296) = c.R
	*memmap.PtrUint32(0x587000, 142300) = c.G
	*memmap.PtrUint32(0x587000, 142304) = c.B
	return C.int(c.B)
}

//export sub_470680
func sub_470680() C.int {
	clear(memmap.Slice(0x5D4594, 1090128)[:6])
	return 0
}

//export sub_4673F0
func sub_4673F0(a1, a2 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1062580) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 1062584) = uint32(a2)
	return a1
}

//export sub_473960
func sub_473960() C.int {
	*memmap.PtrUint32(0x5D4594, 1096456) = 0
	*memmap.PtrUint32(0x5D4594, 1096460) = 0
	return 0
}

//export sub_489FF0
func sub_489FF0(a1, a2 C.int, a3 unsafe.Pointer) C.int {
	// Sets the value a2 (at 1193372) and the data a3 (of 44 bytes, at 1193388) a1.
	*memmap.PtrUint32(0x5D4594, uintptr(1193372+4*a1)) = uint32(a2)
	copy(memmap.Slice(0x5D4594, uintptr(1193388+44*a1))[:44], unsafe.Slice((*byte)(a3), 44))
	return 11 * a1
}
