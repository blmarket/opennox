package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that get and set values of the client (of the GUI: quests, spells, cursors, colors
// and rectangles), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export sub_450750
func sub_450750() C.uchar {
	return C.uchar(memmap.Uint8(0x5D4594, 831252))
}

//export nox_gui_setQuestStage_450B00
func nox_gui_setQuestStage_450B00(a1 C.int) {
	*memmap.PtrUint32(0x5D4594, 832468) = uint32(a1)
}

//export nox_gui_getQuestStage_450B10
func nox_gui_getQuestStage_450B10() C.int {
	return C.int(memmap.Uint32(0x5D4594, 832468))
}

//export sub_453600
func sub_453600() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 1045452))
}

//export sub_453610
func sub_453610() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1045456))
}

//export sub_453F70
func sub_453F70(a1 unsafe.Pointer) {
	copy(memmap.Slice(0x5D4594, 1045488)[:20], unsafe.Slice((*byte)(a1), 20))
}

//export sub_453F90
func sub_453F90() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 1045488))
}

//export sub_457120
func sub_457120(a1 C.int) C.uchar {
	// The byte of the table (of 10, at 128968) of the byte at 56 of a1.
	return C.uchar(memmap.Uint8(0x587000, 128968+8*uintptr(uint8(asTeamP(intPtr(a1)).ColorInd)%10)))
}

//export sub_4573B0
func sub_4573B0() {
	*memmap.PtrUint32(0x5D4594, 1045696) = 0
}

//export sub_459870
func sub_459870() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 1045956))
}

//export sub_459D60
func sub_459D60() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1046544))
}

//export sub_4604E0
func sub_4604E0() C.int {
	return C.int(memmap.Uint8(0x5D4594, 1048140))
}

//export nox_xxx_guiSpell_460650
func nox_xxx_guiSpell_460650() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1047928))
}

//export sub_461450
func sub_461450() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1049688))
}

//export sub_467430
func sub_467430() C.uchar {
	return C.uchar(memmap.Uint8(0x5D4594, 1062536))
}

//export sub_467C80
func sub_467C80() C.int {
	v := memmap.Uint8(0x5D4594, 1049868)
	return C.int(bool2int(v == 1 || v == 2))
}

func ambientColorPtr() *[3]uint32 {
	return memmap.PtrT[[3]uint32](0x587000, 142296)
}

//export nox_xxx_getAmbientColor_469BB0
func nox_xxx_getAmbientColor_469BB0() *C.char {
	return (*C.char)(unsafe.Pointer(ambientColorPtr()))
}

//export sub_469FA0
func sub_469FA0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1064848))
}

//export nox_xxx____setargv_11_473920
func nox_xxx____setargv_11_473920() {
	*memmap.PtrUint32(0x5D4594, 1096520) = 1
}

//export sub_46FEB0
func sub_46FEB0(a1 C.uchar) C.uchar {
	// The byte of the table (of 10, at 145584) of the byte (at 1087256, of 56) a1.
	return C.uchar(memmap.Uint8(0x587000, 145584+8*uintptr(memmap.Uint8(0x5D4594, 1087256+56*uintptr(a1))%10)))
}

//export nox_xxx_guiCursor_477600
func nox_xxx_guiCursor_477600() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1096672))
}

//export sub_479880
func sub_479880(a1 *C.uint32_t) C.bool {
	return nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), (*C.int4)(memmap.PtrOff(0x5D4594, 1098380))) != 0
}

//export sub_47DBC0
func sub_47DBC0() C.uchar {
	return C.uchar(memmap.Uint8(0x5D4594, 1193128))
}

//export sub_49BBB0
func sub_49BBB0() {
	*memmap.PtrUint8(0x5D4594, 1303504) = 0
}

//export sub_4A7EF0
func sub_4A7EF0() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 1308732))
}
