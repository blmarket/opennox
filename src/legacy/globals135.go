package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the times (of the ticks of the platform) of the timeouts, the starts and the sounds,
// the repeats of the keys, the positions of the mouse, and the spells of the phonemes, ported to Go.
// They keep their C names and signatures, for the C code that calls them.

func sub_40A230() int32 {
	// The time left of the timeout (at 3468), of its low word.
	return int32(memmap.Uint32(0x5D4594, 3468) - uint32(nox_platform_get_ticks()))
}

func sub_40A310(a1 int32) int64 {
	// Sets the timeout (at 3468) to a1 from now.
	*memmap.PtrUint64(0x5D4594, 3468) = uint64(int64(a1)) + uint64(nox_platform_get_ticks())
	return int64(a1)
}

func nox_xxx_initTime_435570() int64 {
	// Sets the start (at 811908) to now.
	res := uint64(nox_platform_get_ticks())
	*memmap.PtrUint64(0x5D4594, 811908) = res
	return int64(res)
}

func sub_452690(a3 int32, a4 int64, a5 int32) int64 {
	// Sets the sound a3 to the value a5 (at 32), of the time (at 288) a4 from now, and the state 2
	// (at 28).
	s := (*soundInstance)(intPtr(a3))
	s.Field32 = uint32(a5)
	res := uint64(a4) + uint64(nox_platform_get_ticks())
	s.Ticks = res
	s.State = 2
	return int64(res)
}

func nox_xxx___Getcvt_57B180() int64 {
	return int64(memmap.Uint64(0x5D4594, 2523788))
}

func sub_472080() int32 {
	// Moves the field 1 of the window 4 of the array to its field 2 by 100 per second, of the
	// repeats of the key 17.
	w := &nox_windows_arr_1093036[4]
	res := int32(w.field_1)
	if w.field_1 != w.field_2 {
		res = bool2Cint(bool(sub_416120(0x11)))
		if res != 0 {
			d := uint32(0x64) / gameFPS()
			res = int32(d)
			w.field_1 += uint32(d)
		}
	}
	return res
}

func nox_client_setMousePos_430B10(x, y int32) {
	nox_client_changeMousePos_430A00(int(x), int(y), true)
}

func sub_49BB80(a1 int8) unsafe.Pointer {
	// Starts the spell of the phonemes (at 1303504) of a1, of the frame, from the tree of them (at
	// 1303508).
	*memmap.PtrUint8(0x5D4594, 1303504) = uint8(a1)
	*memmap.PtrUint8(0x5D4594, 1303512) = 0
	*memmap.PtrUint32(0x5D4594, 1303516) = gameFrame()
	res := nox_xxx_spellGetDefArrayPtr_424820()
	dword_5d4594_1303508 = uint32(uintptr(res))
	return res
}
