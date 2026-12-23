package legacy

/*
#include <stdint.h>
#include <string.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that set values of maps and quests (and of their frames), and get angles of
// directions, times of moves of monsters, and values of the server, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

//export nox_xxx_mathDirection4ToAngle_509E90
func nox_xxx_mathDirection4ToAngle_509E90(a1 C.int) C.int {
	return C.int(memmap.Uint32(0x587000, uintptr(230056+4*(a1%9))))
}

type dirPair53 struct {
	X uint32
	Y uint32
}

//export nox_xxx_xferDirectionToAngle_509E00
func nox_xxx_xferDirectionToAngle_509E00(a1 *C.uint32_t) C.int {
	// The angle of the direction (x, y) of -1 to 1 (of the table at 230072, of its center).
	d := (*dirPair53)(unsafe.Pointer(a1))
	return C.int(memmap.Uint32(0x587000, uintptr(230072+4*(d.X+3*d.Y))))
}

//export nox_xxx_getQuestStage_51A930
func nox_xxx_getQuestStage_51A930() C.int {
	return C.int(memmap.Uint32(0x5D4594, 2388660))
}

//export sub_51A950
func sub_51A950() C.int {
	return C.int(memmap.Uint32(0x5D4594, 2388656))
}

//export sub_51D2C0
func sub_51D2C0(a1, a2 C.int) C.int {
	return sub_51D300(a1, a2, C.char(memmap.Uint8(0x973F18, 35972)))
}

//export nox_xxx_mobGetMoveAttemptTime_534810
func nox_xxx_mobGetMoveAttemptTime_534810(a1 *nox_object_t) C.int {
	// Whether the monster moved (of the frame at 508 of its data) for less than 3 seconds.
	ud := AsObjectP(unsafe.Pointer(a1)).UpdateData
	return C.int(bool2int(gameFrame()-asMonsterUpdate(ud).Field127 < 3*gameFPS()))
}

//export nox_xxx_mapLoadRequired_4DCC80
func nox_xxx_mapLoadRequired_4DCC80() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1563072))
}

//export nox_xxx_mapLoadOrSaveMB_4DCC70
func nox_xxx_mapLoadOrSaveMB_4DCC70(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1563072) = uint32(a1)
	return a1
}

//export sub_4CFDF0
func sub_4CFDF0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1523072) = uint32(a1)
	return a1
}

//export sub_4D0D90
func sub_4D0D90(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1548484) = uint32(a1)
	return a1
}

//export sub_4D0D50
func sub_4D0D50(a1 C.int) C.int {
	// The index of the first of the kinds of maps (of 6, of flags, at 191836) of a1, or 0.
	for i := 0; i < 6; i++ {
		if uint32(a1)&memmap.Uint32(0x587000, uintptr(191836+8*i)) != 0 {
			return C.int(i)
		}
	}
	return 0
}

//export sub_4D0DC0
func sub_4D0DC0(a1, a2 C.int) C.int {
	res := sub_4D0D50(a1)
	*memmap.PtrUint32(0x5D4594, uintptr(1548452+4*res)) = uint32(a2)
	return res
}

//export sub_4D0DA0
func sub_4D0DA0() {
	clear(memmap.Slice(0x5D4594, 1548452)[:24])
	clear(memmap.Slice(0x5D4594, 1548428)[:24])
}

//export sub_4D42E0
func sub_4D42E0(a1 *C.char) C.uint {
	// Copies the name a1 (with its end) to 197860.
	n := C.strlen(a1) + 1
	copy(memmap.Slice(0x587000, 197860)[:n], unsafe.Slice((*byte)(unsafe.Pointer(a1)), n))
	return C.uint(n)
}

//export nox_xxx_setQuest_4D6F60
func nox_xxx_setQuest_4D6F60(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1556160) = uint32(a1)
	return a1
}

//export sub_4D6F80
func sub_4D6F80(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1556164) = uint32(a1)
	return a1
}

//export sub_4D7440
func sub_4D7440(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1556116) = uint32(a1)
	return a1
}

//export sub_4D75F0
func sub_4D75F0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1556108) = uint32(a1)
	return a1
}

//export sub_4D76E0
func sub_4D76E0(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 1556124) = uint32(a1)
	return a1
}

//export sub_4D79A0
func sub_4D79A0(a1 C.char) C.int {
	// Clears the bit a1 (of the shift of x86) at 1556300.
	res := ^(uint32(1) << (uint32(a1) & 31))
	*memmap.PtrUint32(0x5D4594, 1556300) &= res
	return C.int(res)
}

//export sub_4D7A60
func sub_4D7A60(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, uintptr(1556172+4*a1)) = gameFrame()
	return a1
}

//export sub_4D7B40
func sub_4D7B40() C.int {
	clear(memmap.Slice(0x5D4594, 1556172)[:128])
	return 0
}
