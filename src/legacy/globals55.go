package legacy

/*
#include <stdint.h>
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that get guides of creatures, polygons and names of quests, and set values of the
// client (of numbers of texts, and of colors), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_4D70B0
func sub_4D70B0() *C.char {
	// The name of the quest (at 1556152), or of the settings of the server.
	if p := *memmap.PtrPtr(0x5D4594, 1556152); p != nil {
		return (*C.char)(p)
	}
	return sub_4169F0()
}

//export sub_4F0490
func sub_4F0490(a1 C.int) C.int {
	// Sets the angles (at 124 and 126) of the object of the direction of its data (at 692).
	p := intPtr(a1)
	res := nox_xxx_xferDirectionToAngle_509E00((*C.uint32_t)(AsObjectP(p).InitData))
	AsObjectP(p).Direction2 = server.Dir16(uint16(res))
	AsObjectP(p).Direction1 = server.Dir16(uint16(res))
	return res
}

// atoiTo sets the number of the text a1 at off, if any.
func atoiTo(off uintptr, a1 *C.char) C.int {
	if a1 == nil {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, off) = uint32(C.atoi(a1))
	return 1
}

//export sub_4A7BA0
func sub_4A7BA0(a1 *C.char) C.int {
	return atoiTo(1308740, a1)
}

//export sub_4A7C40
func sub_4A7C40(a1 *C.char) C.int {
	return atoiTo(1308188, a1)
}

//export sub_4A7CE0
func sub_4A7CE0(a1 *C.char) C.int {
	return atoiTo(1308728, a1)
}

//export sub_4A7D50
func sub_4A7D50(a1 *C.char) C.int {
	return atoiTo(1308348, a1)
}

//export sub_4BE810
func sub_4BE810(a1, a2, a3 C.int, a4 C.char) C.char {
	*memmap.PtrUint32(0x5D4594, 1316988) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 1316984) = uint32(a2)
	*memmap.PtrUint32(0x5D4594, 1316992) = uint32(a3)
	*memmap.PtrUint8(0x5D4594, 1316996) = uint8(a4)
	return a4
}

//export nox_xxx_polygonGetByIdx_4214A0
func nox_xxx_polygonGetByIdx_4214A0(a1 C.int) *C.char {
	// The polygon (of 140 bytes, at 552228) a1, or nil for 0xDEADBEEE.
	if a1 == -559023410 {
		return nil
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(552228+140*a1)))
}

//export nox_xxx_guiCreatureGetName_427240
func nox_xxx_guiCreatureGetName_427240(a1 C.int) C.int {
	// The name of the guide (of 28 bytes, at 740076) of the creature a1, of 1 to 40 (if it has one
	// at 4).
	if a1 > 0 && a1 < 41 && memmap.Uint32(0x5D4594, uintptr(740080+28*a1)) != 0 {
		return C.int(memmap.Uint32(0x5D4594, uintptr(740076+28*a1)))
	}
	return 0
}

//export nox_xxx_bookGetCreatureImg_427400
func nox_xxx_bookGetCreatureImg_427400(a1 C.int) C.int {
	if a1 <= 0 || a1 >= 41 {
		return 0
	}
	return C.int(memmap.Uint32(0x5D4594, uintptr(740092+28*a1)))
}

//export sub_427430
func sub_427430(a1 C.int) C.int {
	if a1 <= 0 || a1 >= 41 {
		return 0
	}
	return C.int(memmap.Uint32(0x5D4594, uintptr(740088+28*a1)))
}

type pair55 struct {
	A uint32
	B uint32
}

//export sub_435690
func sub_435690(a1 *C.uint32_t) *C.uint32_t {
	p := (*pair55)(unsafe.Pointer(a1))
	p.A = memmap.Uint32(0x5D4594, 811364)
	p.B = memmap.Uint32(0x5D4594, 811368)
	return a1
}
