package legacy

/*
#include "defs.h"
*/
import "C"
import "github.com/opennox/opennox/v1/common/memmap"

// Functions that get values of the client and of the map (walls, guides, polygons, teams and
// hosts), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export sub_41D1B0
func sub_41D1B0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 527720))
}

//export sub_41FA40
func sub_41FA40() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 534756))
}

//export sub_4200E0
func sub_4200E0() C.int {
	return C.int(memmap.Uint32(0x587000, 60072))
}

//export sub_420100
func sub_420100() C.int {
	return C.int(memmap.Uint32(0x587000, 60072) >> 8)
}

//export sub_4207E0
func sub_4207E0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 534812))
}

//export nox_xxx_polygonGetAngle_421030
func nox_xxx_polygonGetAngle_421030(a1 C.int) *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(535844+16*a1)))
}

//export sub_425A50
func sub_425A50() *C.nox_player_team_t {
	// The first of the teams (of the list at 599460).
	return (*C.nox_player_team_t)(listNext(memmap.PtrOff(0x5D4594, 599460)))
}

//export nox_xxx_wallGet_426A30
func nox_xxx_wallGet_426A30() C.int {
	return C.int(memmap.Uint32(0x5D4594, 739992))
}

//export nox_xxx_mapGetWallSize_426A70
func nox_xxx_mapGetWallSize_426A70() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 739980))
}

//export nox_xxx_guideNameByN_427230
func nox_xxx_guideNameByN_427230(a1 C.int) *C.char {
	return (*C.char)(*memmap.PtrPtr(0x587000, uintptr(70500+4*a1)))
}

//export nox_xxx_guideGetDescById_4272E0
func nox_xxx_guideGetDescById_4272E0(a1 C.int) C.int {
	return C.int(memmap.Uint32(0x5D4594, uintptr(740084+28*a1)))
}

//export nox_xxx_guideGetUnitSize_427460
func nox_xxx_guideGetUnitSize_427460(a1 C.int) C.uchar {
	return C.uchar(memmap.Uint8(0x5D4594, uintptr(740100+28*a1)))
}

//export nox_xxx_wallBreakableCounterClear_429520
func nox_xxx_wallBreakableCounterClear_429520() {
	*memmap.PtrUint32(0x5D4594, 741344) = 0
}

//export nox_xxx_wallSecretCounterClear_4297B0
func nox_xxx_wallSecretCounterClear_4297B0() {
	*memmap.PtrUint32(0x5D4594, 741352) = 0
}

//export nox_xxx_wall_42A6C0
func nox_xxx_wall_42A6C0(a1, a2 C.uchar) C.uchar {
	return C.uchar(memmap.Uint8(0x587000, 71276+13*uintptr(a1)+uintptr(a2)))
}

//export sub_42EBA0
func sub_42EBA0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 754052))
}

//export nox_xxx_getHostInfoPtr_431770
func nox_xxx_getHostInfoPtr_431770() *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, 807172))
}
