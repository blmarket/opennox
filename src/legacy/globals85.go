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
	type serverInfoRec struct {
		_       [40]byte
		Field40 uint32
		_       [56]byte
		F100    uint8
		F101    uint8
		F102    uint8
		F103    uint8
		F104    uint8
		F105    [2]byte
		F107    [2]byte
	}
	type gameInfoRec struct {
		Name    [9]byte
		MapName [15]byte
		Data24  [20]byte
		F44     uint32
		F48     uint32
		Flags52 uint16
		F54     uint16
		F56     uint8
	}
	v1 := (*serverInfoRec)(sub_416640())
	v2 := (*gameInfoRec)(unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0)))
	u8 := func(off uintptr, v uint8) { *memmap.PtrUint8(0x5D4594, off) = v }
	u32 := func(off uintptr, v uint32) { *memmap.PtrUint32(0x5D4594, off) = v }
	*memmap.PtrUint16(0x5D4594, 599482) = uint16(v1.F103)
	u32(599484, uint32(v1.F104))
	u32(599488, v1.Field40)
	u32(599492, uint32(sub_4200E0()))
	u8(599502, uint8(bool2int(byte(v2.Flags52>>8)&0xC0 != 0)))
	switch v3 := v2.Flags52; {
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
	u8(599500, uint8(bool2int(byte(v2.Flags52>>8)&0x40 == 0)))
	u32(599508, uint32(v2.F54))
	u32(599512, uint32(v2.F56))
	u8(599516, v1.F100)
	u32(599520, uint32(v1.F101&0xF))
	u32(599524, uint32(v1.F101>>4))
	u32(599528, uint32(binary.LittleEndian.Uint16(v1.F105[:])))
	u32(599532, uint32(binary.LittleEndian.Uint16(v1.F107[:])))
	u8(599536, v1.F102)
	u8(599537, v1.F100&0x30)
	u8(599501, uint8(sub_417DE0()))
	C.strncpy((*C.char)(memmap.PtrOff(0x5D4594, 599828)), (*C.char)(unsafe.Pointer(&v2.MapName[0])), 15)
	u8(599843, 0)
	C.memcpy(memmap.PtrOff(0x5D4594, 599540), unsafe.Pointer(&v2.Data24[0]), 100)
	u32(599564, v2.F48)
	u32(599560, v2.F44)
	C.strncpy((*C.char)(memmap.PtrOff(0x5D4594, 599572)), (*C.char)(unsafe.Pointer(&v2.Name[0])), 8)
	u8(599580, 0)
	for _, off := range []uintptr{600112, 600084, 600088, 600092, 600096} {
		u32(off, 0)
	}
}
