package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

// Functions that get guides of creatures, polygons and names of quests, and set values of the
// client (of numbers of texts, and of colors), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func sub_4D70B0() *int8 {
	// The name of the quest (at 1556152), or of the settings of the server.
	if p := *memmap.PtrPtr(0x5D4594, 1556152); p != nil {
		return (*int8)(p)
	}
	return sub_4169F0()
}

func sub_4F0490(a1 *server.Object) int32 {
	// Sets the angles (at 124 and 126) of the object of the direction of its data (at 692).
	res := nox_xxx_xferDirectionToAngle_509E00((*xfer.Int2)(a1.InitData))
	a1.Direction2 = server.Dir16(uint16(res))
	a1.Direction1 = server.Dir16(uint16(res))
	return res
}

// atoiTo sets the number of the text a1 at off, if any.
func atoiTo(off uintptr, a1 *int8) int32 {
	if a1 == nil {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, off) = uint32(cAtoi(a1))
	return 1
}

func sub_4A7BA0(a1 *int8) int32 {
	return atoiTo(1308740, a1)
}

func sub_4A7C40(a1 *int8) int32 {
	return atoiTo(1308188, a1)
}

func sub_4A7CE0(a1 *int8) int32 {
	return atoiTo(1308728, a1)
}

func sub_4A7D50(a1 *int8) int32 {
	return atoiTo(1308348, a1)
}

func sub_4BE810(a1, a2, a3 int32, a4 int8) int8 {
	*memmap.PtrUint32(0x5D4594, 1316988) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 1316984) = uint32(a2)
	*memmap.PtrUint32(0x5D4594, 1316992) = uint32(a3)
	*memmap.PtrUint8(0x5D4594, 1316996) = uint8(a4)
	return a4
}

func guiCreatureNameAddr(a1 int) uint32 {
	if a1 > 0 && a1 < 41 && memmap.Uint32(0x5D4594, uintptr(740080+28*a1)) != 0 {
		return memmap.Uint32(0x5D4594, uintptr(740076+28*a1))
	}
	return 0
}

func guiCreatureGetName(a1 int) *wchar2_t {
	return (*wchar2_t)(u32Ptr(guiCreatureNameAddr(a1)))
}

func nox_xxx_guiCreatureGetName_427240(a1 int32) int32 {
	// The name of the guide (of 28 bytes, at 740076) of the creature a1, of 1 to 40 (if it has one
	// at 4).
	return int32(guiCreatureNameAddr(int(a1)))
}

func nox_xxx_bookGetCreatureImg_427400(a1 int32) int32 {
	if a1 <= 0 || a1 >= 41 {
		return 0
	}
	return int32(memmap.Uint32(0x5D4594, uintptr(740092+28*a1)))
}

func sub_427430(a1 int32) int32 {
	if a1 <= 0 || a1 >= 41 {
		return 0
	}
	return int32(memmap.Uint32(0x5D4594, uintptr(740088+28*a1)))
}

type pair55 struct {
	A uint32
	B uint32
}

func sub_435690(a1 *uint32) *uint32 {
	p := (*pair55)(unsafe.Pointer(a1))
	p.A = memmap.Uint32(0x5D4594, 811364)
	p.B = memmap.Uint32(0x5D4594, 811368)
	return a1
}
