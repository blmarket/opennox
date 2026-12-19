package legacy

/*
#include <stdint.h>
#include <string.h>
extern uint32_t dword_5d4594_599496;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that copy the settings of games (and their counts of teams) to the settings of the
// server options, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export sub_426150
func sub_426150() {
	// Copies the settings (at 371516, and of the game at 371380) to the ones of the server options
	// (at 599480), in a game of 0x2000 but not 4096.
	if !bool(nox_common_gameFlags_check_40A5C0(0x2000)) || bool(nox_common_gameFlags_check_40A5C0(4096)) {
		return
	}
	v1 := sub_416640()
	v2 := unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0))
	u8 := func(off uintptr, v uint8) { *memmap.PtrUint8(0x5D4594, off) = v }
	u32 := func(off uintptr, v uint32) { *memmap.PtrUint32(0x5D4594, off) = v }
	*memmap.PtrUint16(0x5D4594, 599482) = uint16((*[105]uint8)(v1)[103])
	u32(599484, uint32((*[105]uint8)(v1)[104]))
	u32(599488, (*[11]uint32)(v1)[10])
	u32(599492, uint32(sub_4200E0()))
	u8(599502, uint8(bool2int((*[57]uint8)(v2)[53]&0xC0 != 0)))
	switch v3 := (*[28]uint16)(v2)[26]; {
	case v3&0x100 != 0:
		C.dword_5d4594_599496 = 0
	case v3&0x20 != 0:
		C.dword_5d4594_599496 = 1
	case v3&0x40 != 0:
		C.dword_5d4594_599496 = 2
	case v3&0x10 != 0:
		C.dword_5d4594_599496 = 3
	case v3&0x400 != 0:
		C.dword_5d4594_599496 = 4
	}
	u8(599500, uint8(bool2int((*[57]uint8)(v2)[53]&0x40 == 0)))
	u32(599508, uint32((*[28]uint16)(v2)[27]))
	u32(599512, uint32((*[57]uint8)(v2)[56]))
	u8(599516, (*[105]uint8)(v1)[100])
	u32(599520, uint32((*[105]uint8)(v1)[101]&0xF))
	u32(599524, uint32((*[105]uint8)(v1)[101]>>4))
	u32(599528, uint32(binary.LittleEndian.Uint16((*[107]byte)(v1)[105:])))
	u32(599532, uint32(binary.LittleEndian.Uint16((*[109]byte)(v1)[107:])))
	u8(599536, (*[105]uint8)(v1)[102])
	u8(599537, (*[105]uint8)(v1)[100]&0x30)
	u8(599501, uint8(sub_417DE0()))
	v2b := (*[124]byte)(v2)
	C.strncpy((*C.char)(memmap.PtrOff(0x5D4594, 599828)), (*C.char)(unsafe.Pointer(&v2b[9])), 15)
	u8(599843, 0)
	C.memcpy(memmap.PtrOff(0x5D4594, 599540), unsafe.Pointer(&v2b[24]), 100)
	u32(599564, (*[13]uint32)(v2)[12])
	u32(599560, (*[13]uint32)(v2)[11])
	C.strncpy((*C.char)(memmap.PtrOff(0x5D4594, 599572)), (*C.char)(v2), 8)
	u8(599580, 0)
	for _, off := range []uintptr{600112, 600084, 600088, 600092, 600096} {
		u32(off, 0)
	}
}
