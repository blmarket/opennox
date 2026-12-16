package legacy

/*
#include <string.h>
*/
import "C"
import "github.com/opennox/opennox/v1/common/memmap"

// Functions that set values of the client (of the GUI, of walls, of phonemes, and of
// inventories), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export sub_41D1A0
func sub_41D1A0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 527720) = uint32(a1)
	return a1
}

//export sub_41E4B0
func sub_41E4B0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 528268) = uint32(a1)
	return a1
}

//export sub_4282D0
func sub_4282D0(a1 *C.char, a2 C.int) *C.char {
	// Copies the name a1 (of up to 16 bytes, padded with zeros) to 741316, and sets a2.
	res := C.strncpy((*C.char)(memmap.PtrOff(0x5D4594, 741316)), a1, 16)
	*memmap.PtrUint32(0x5D4594, 741304) = uint32(a2)
	return res
}

//export sub_42EB90
func sub_42EB90(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 754052) = uint32(a1)
	return a1
}

//export sub_43E8C0
func sub_43E8C0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 816408) = uint32(a1)
	return a1
}

//export sub_450760
func sub_450760(a1 C.char) C.char {
	*memmap.PtrUint8(0x5D4594, 831252) = uint8(a1)
	return a1
}

//export sub_450AF0
func sub_450AF0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 832464) = uint32(a1)
	return a1
}

//export sub_4535E0
func sub_4535E0(a1 *C.int) *C.int {
	*memmap.PtrUint32(0x5D4594, 1045452) = uint32(*a1)
	return a1
}

//export sub_4535F0
func sub_4535F0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1045456) = uint32(a1)
	return a1
}

//export sub_459D50
func sub_459D50(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1046544) = uint32(a1)
	return a1
}

//export sub_460EB0
func sub_460EB0(a1 C.int, a2 C.char) {
	if a1 < 0 || a1 >= 140 {
		return
	}
	*memmap.PtrUint8(0x5D4594, uintptr(1049544+a1)) = uint8(a2)
}

//export sub_461440
func sub_461440(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1049688) = uint32(a1)
	return a1
}

//export sub_463420
func sub_463420(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1050012) = uint32(a1)
	return a1
}

//export sub_467410
func sub_467410(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1062540) = uint32(a1)
	return a1
}

//export sub_467420
func sub_467420(a1 C.char) C.char {
	*memmap.PtrUint8(0x5D4594, 1062536) = uint8(a1)
	return a1
}

//export sub_467440
func sub_467440(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1062544) = uint32(a1)
	return a1
}

//export sub_467450
func sub_467450(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1062548) = uint32(a1)
	return a1
}

//export nox_client_setPhonemeFrame_476E00
func nox_client_setPhonemeFrame_476E00(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, uintptr(1096596+4*a1)) = gameFrame()
	return a1
}

//export nox_xxx_setSomeFunc_48A210
func nox_xxx_setSomeFunc_48A210(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1193504) = uint32(a1)
	return a1
}

//export sub_4A7A70
func sub_4A7A70(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1308168) = uint32(a1)
	return a1
}

//export sub_4BE800
func sub_4BE800(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1316980) = uint32(a1)
	return a1
}
