package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the settings of games (rules, flags of games, and their tables), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

func nox_xxx_ruleSetNoRespawn_40A5E0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 3584) = uint32(a1)
	return a1
}

func sub_40A6A0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 3588) = uint32(a1)
	return a1
}

func sub_40AA30(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 3536) = uint32(a1)
	return a1
}

func sub_40AA60(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 3508) = uint32(a1)
	return a1
}

func sub_4165F0(a1, a2 int32) int32 {
	// Copies the settings (of 58 bytes, at 371380) a1 to a2.
	copy(memmap.Slice(0x5D4594, uintptr(371380+58*a2))[:58], memmap.Slice(0x5D4594, uintptr(371380+58*a1))[:58])
	return a2
}

func nox_xxx_cliSetSettingsAcquired_4169D0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 371704) = uint32(a1)
	return a1
}

func getServerSettings() *server.Settings {
	return memmap.PtrT[server.Settings](0x5D4594, 371516)
}

func sub_416640() unsafe.Pointer {
	return unsafe.Pointer(getServerSettings())
}

func sub_4169F0() *int8 {
	s := getServerSettings()
	s.Flags100 &= 0xEF
	return (*int8)(unsafe.Pointer(s))
}

func sub_409B50(a1 *int8) uint32 {
	// Copies the string a1 (with its end) to 3452.
	n := cStrlen(a1) + 1
	copy(memmap.Slice(0x5D4594, 3452)[:n], unsafe.Slice((*byte)(unsafe.Pointer(a1)), n))
	return uint32(n)
}

func sub_40A3C0(a1 uint32) uint32 {
	if a1 > 0x800 && a1 < 0x8000 {
		*memmap.PtrUint32(0x587000, 4652) = uint32(a1)
	}
	return a1
}

func sub_409A70(a1 int16) int32 {
	// The index of the flags a1 (of 0x17F0) in the table (of 6) at 4704, or 0.
	for i := 0; i < 6; i++ {
		if memmap.Uint32(0x587000, uintptr(4704+4*i)) == uint32(int32(a1)&0x17F0) {
			return int32(i)
		}
	}
	return 0
}

func sub_40A710(a1 int32) int32 {
	// The value of the id a1 in the table (of 5) at 4664, or 1.
	for i := 0; i < 5; i++ {
		if memmap.Uint32(0x587000, uintptr(4664+8*i)) == uint32(a1) {
			return int32(memmap.Uint32(0x587000, uintptr(4668+8*i)))
		}
	}
	return 1
}
