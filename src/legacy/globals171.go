package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_815748;
extern uint32_t dword_5d4594_816368;
extern uint32_t dword_5d4594_816372;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the ticks of the frames, the pushes of the musics, and the sorts of the palette,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_43C650
func sub_43C650() C.int {
	// Stores the ticks since the last ticks (of 8 bytes at 815740, of all the ticks for none) at the
	// index (of 8 bytes at 815756) of the table of the 60 ticks of the frames (of 8 bytes) at
	// 815220, moves the index to its next (modulo 60), and counts the frame (at 815748). Its result
	// is the count.
	v0 := uint64(nox_platform_get_ticks())
	v1 := memmap.Uint32(0x5D4594, 815756)
	// (Of the last ticks of none, the difference is the ticks too.)
	d := v0 - memmap.Uint64(0x5D4594, 815740)
	*memmap.PtrUint32(0x5D4594, uintptr(815220+8*v1)) = uint32(d)
	*memmap.PtrUint32(0x5D4594, uintptr(815224+8*v1)) = uint32(d >> 32)
	// (The high word of the index is read after the stores, which can be over it.)
	hi := uint64(memmap.Uint32(0x5D4594, 815760))
	*memmap.PtrUint64(0x5D4594, 815756) = ((hi<<32 | uint64(v1)) + 1) % 60
	*memmap.PtrUint64(0x5D4594, 815740) = v0
	C.dword_5d4594_815748++
	return C.int(C.dword_5d4594_815748)
}

//export sub_43DA80
func sub_43DA80() C.int {
	// Pushes the current music (of 16 bytes) on the stack (of 6, at 815772, of the stacks of the
	// levels at 816372) at its depth at 816368, of 6 at most (as a signed int). Whether pushed.
	if int32(C.dword_5d4594_816368) < 6 {
		off := 815772 + 16*(uint32(C.dword_5d4594_816368)+6*uint32(C.dword_5d4594_816372))
		sub_43DD10(memmap.PtrOff(0x5D4594, uintptr(off)))
		C.dword_5d4594_816368++
		return 1
	}
	C.dword_5d4594_816368 = 6
	return 0
}

//export sub_435040
func sub_435040() {
	// Sorts the 256 colours (of 4 bytes) of the palette at 3880 of 0x973F18, by their bytes 2, 1
	// and 0 and their indexes, into the palette at 809604 (of the bytes 3 of 0), and their indexes
	// at 808304.
	var buf [256]C.pixel8888
	data := unsafe.Slice((*byte)(memmap.PtrOff(0x973F18, 3880)), 4*len(buf))
	for i := range buf {
		buf[i].field_0 = C.char(i)
		buf[i].field_1 = C.char(data[4*i+0])
		buf[i].field_2 = C.char(data[4*i+1])
		buf[i].field_3 = C.char(data[4*i+2])
	}
	sub_48C580(&buf[0], C.int(len(buf)))
	data = unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 809604)), 4*len(buf))
	for i := range buf {
		data[4*i+0] = byte(buf[i].field_1)
		data[4*i+1] = byte(buf[i].field_2)
		data[4*i+2] = byte(buf[i].field_3)
		data[4*i+3] = 0
		*memmap.PtrUint8(0x5D4594, uintptr(808304+i)) = byte(buf[i].field_0)
	}
}
