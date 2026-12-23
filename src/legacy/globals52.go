package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that get and set values of maps and quests (kinds of maps, treasures, tiles, and books
// of creatures and spells), ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_4CFE00
func sub_4CFE00() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1523072))
}

type mapHeader52 struct {
	_    [1392]byte
	Type int32
}

type mapListItem52 struct {
	_    [28]byte
	Type int32
}

//export nox_xxx_mapGetTypeMB_4CFFA0
func nox_xxx_mapGetTypeMB_4CFFA0(a1 unsafe.Pointer) C.int {
	return C.int(nox_mapToGameFlags_4CFF50(int((*mapHeader52)(a1).Type)))
}

//export sub_4CFFC0
func sub_4CFFC0(a1 C.int) C.int {
	return C.int(nox_mapToGameFlags_4CFF50(int((*mapListItem52)(intPtr(a1)).Type)))
}

//export sub_4D0C70
func sub_4D0C70(a1 C.int) C.int {
	return C.int(memmap.Uint32(0x587000, uintptr(191836+8*a1)))
}

//export sub_4D15C0
func sub_4D15C0() {
	*memmap.PtrUint32(0x5D4594, 1548508) = 0
}

//export nox_xxx_scavengerTreasureMax_4D1600
func nox_xxx_scavengerTreasureMax_4D1600() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1548528))
}

//export sub_4D1610
func sub_4D1610() {
	*memmap.PtrUint32(0x5D4594, 1548528) = 0
}

//export nox_xxx_tileInitdataClear_4D3C50
func nox_xxx_tileInitdataClear_4D3C50(a1 unsafe.Pointer) {
	// Copies the data of tiles (of 72 bytes) a1 to 35912.
	copy(memmap.Slice(0x973F18, 35912)[:72], unsafe.Slice((*byte)(a1), 72))
}

//export sub_4D3C70
func sub_4D3C70() *C.uchar {
	return (*C.uchar)(memmap.PtrOff(0x973F18, 35912))
}

//export nox_xxx_getRandMapName_4D4310
func nox_xxx_getRandMapName_4D4310() *C.char {
	return (*C.char)(memmap.PtrOff(0x587000, 197860))
}

//export sub_4D6940
func sub_4D6940() *C.char {
	return (*C.char)(memmap.PtrOff(0x973F18, 3838))
}

//export sub_4D6950
func sub_4D6950() *C.char {
	return (*C.char)(memmap.PtrOff(0x973F18, 3806))
}

//export nox_xxx_isQuest_4D6F50
func nox_xxx_isQuest_4D6F50() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556160))
}

//export sub_4D6F70
func sub_4D6F70() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556164))
}

//export sub_4D6FA0
func sub_4D6FA0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556104))
}

//export sub_4D7300
func sub_4D7300() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556132))
}

//export sub_4D7430
func sub_4D7430() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556116))
}

//export sub_4D75E0
func sub_4D75E0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556120))
}

//export sub_4D76F0
func sub_4D76F0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 1556124))
}

//export nox_xxx_bookCreatureTest_4D70C0
func nox_xxx_bookCreatureTest_4D70C0(a1 C.int) C.int {
	// Whether the book of the creature a1 is allowed: all of them, for 4096.
	return C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(4096)) || a1 != 37 && a1 != 38 && a1 != 40 && a1 != 39))
}

//export sub_4D7100
func sub_4D7100(a1 C.int) C.int {
	return C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(4096)) || a1 != 111 && a1 != 112 && a1 != 114 && a1 != 113))
}

//export nox_game_getQuestStage_4E3CC0
func nox_game_getQuestStage_4E3CC0() C.int {
	return C.int(memmap.Uint32(0x587000, 202028))
}

//export nox_game_setQuestStage_4E3CD0
func nox_game_setQuestStage_4E3CD0(a1 C.int) {
	*memmap.PtrUint32(0x587000, 202028) = uint32(a1)
}

//export sub_4E8310
func sub_4E8310() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 1567736))
}

//export sub_4E8320
func sub_4E8320(a1 C.uchar) *C.uchar {
	return (*C.uchar)(memmap.PtrOff(0x5D4594, 1567740+6*uintptr(a1)))
}

//export sub_4E8E50
func sub_4E8E50() *C.uchar {
	return (*C.uchar)(memmap.PtrOff(0x5D4594, 1567844))
}

//export sub_4E6BD0
func sub_4E6BD0(a1 C.int) C.int {
	// Whether the object has a value at 556, of a frame (at 536) of now or the last one.
	p := intPtr(a1)
	return C.int(bool2int(AsObjectP(p).HealthData != nil && gameFrame()-AsObjectP(p).Frame134 <= 1))
}
