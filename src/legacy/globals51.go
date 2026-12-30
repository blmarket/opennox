package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that get and set values of the client (of the GUI: quests, spells, cursors, colors
// and rectangles), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

func sub_450750() uint8 {
	return uint8(memmap.Uint8(0x5D4594, 831252))
}

func nox_gui_setQuestStage_450B00(a1 int32) {
	*memmap.PtrUint32(0x5D4594, 832468) = uint32(a1)
}

func nox_gui_getQuestStage_450B10() int32 {
	return int32(memmap.Uint32(0x5D4594, 832468))
}

func sub_453600() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 1045452))
}

func sub_453610() int32 {
	return int32(memmap.Uint32(0x5D4594, 1045456))
}

func sub_453F70(a1 unsafe.Pointer) {
	copy(memmap.Slice(0x5D4594, 1045488)[:20], unsafe.Slice((*byte)(a1), 20))
}

func sub_453F90() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 1045488))
}

func sub_457120(a1 *server.Team) uint8 {
	// The byte of the table (of 10, at 128968) of the byte at 56 of a1.
	return uint8(memmap.Uint8(0x587000, 128968+8*uintptr(uint8(a1.ColorInd)%10)))
}

func sub_4573B0() {
	*memmap.PtrUint32(0x5D4594, 1045696) = 0
}

func sub_459870() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 1045956))
}

func sub_459D60() int32 {
	return int32(memmap.Uint32(0x5D4594, 1046544))
}

func sub_4604E0() int32 {
	return int32(memmap.Uint8(0x5D4594, 1048140))
}

func nox_xxx_guiSpell_460650() int32 {
	return int32(memmap.Uint32(0x5D4594, 1047928))
}

func sub_461450() int32 {
	return int32(memmap.Uint32(0x5D4594, 1049688))
}

func sub_467430() uint8 {
	return uint8(memmap.Uint8(0x5D4594, 1062536))
}

func sub_467C80() int32 {
	v := memmap.Uint8(0x5D4594, 1049868)
	return bool2Cint(v == 1 || v == 2)
}

func ambientColorPtr() *[3]uint32 {
	return memmap.PtrT[[3]uint32](0x587000, 142296)
}

func nox_xxx_getAmbientColor_469BB0() *int8 {
	return (*int8)(unsafe.Pointer(ambientColorPtr()))
}

func sub_469FA0() int32 {
	return int32(memmap.Uint32(0x5D4594, 1064848))
}

func nox_xxx____setargv_11_473920() {
	*memmap.PtrUint32(0x5D4594, 1096520) = 1
}

func sub_46FEB0(a1 uint8) uint8 {
	// The byte of the table (of 10, at 145584) of the byte (at 1087256, of 56) a1.
	return uint8(memmap.Uint8(0x587000, 145584+8*uintptr(memmap.Uint8(0x5D4594, 1087256+56*uintptr(a1))%10)))
}

func nox_xxx_guiCursor_477600() int32 {
	return int32(memmap.Uint32(0x5D4594, 1096672))
}

func sub_479880(a1 *int2) bool {
	return nox_xxx_pointInRect_4281F0(a1, (*int4)(memmap.PtrOff(0x5D4594, 1098380))) != 0
}

func sub_47DBC0() uint8 {
	return uint8(memmap.Uint8(0x5D4594, 1193128))
}

func sub_49BBB0() {
	*memmap.PtrUint8(0x5D4594, 1303504) = 0
}

func sub_4A7EF0() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 1308732))
}
