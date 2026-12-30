package legacy

import "github.com/opennox/opennox/v1/common/memmap"

// Functions that get values of the client and of the map (walls, guides, polygons, teams and
// hosts), ported to Go. They keep their C names and signatures, for the C code that calls them.

func sub_41D1B0() int32 {
	return int32(memmap.Uint32(0x5D4594, 527720))
}

func sub_41FA40() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 534756))
}

func sub_4200E0() int32 {
	return int32(memmap.Uint32(0x587000, 60072))
}

func sub_420100() int32 {
	return int32(memmap.Uint32(0x587000, 60072) >> 8)
}

func sub_4207E0() int32 {
	return int32(memmap.Uint32(0x5D4594, 534812))
}

func sub_425A50() *nox_player_team_t {
	// The first of the teams (of the list at 599460).
	return (*nox_player_team_t)(listNext((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 599460))))
}

func nox_xxx_wallGet_426A30() int32 {
	return int32(memmap.Uint32(0x5D4594, 739992))
}

func nox_xxx_mapGetWallSize_426A70() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 739980))
}

func nox_xxx_guideNameByN_427230(a1 int32) *int8 {
	return (*int8)(*memmap.PtrPtr(0x587000, uintptr(70500+4*a1)))
}

func nox_xxx_guideGetDescById_4272E0(a1 int32) int32 {
	return int32(memmap.Uint32(0x5D4594, uintptr(740084+28*a1)))
}

func nox_xxx_guideGetUnitSize_427460(a1 int32) uint8 {
	return uint8(memmap.Uint8(0x5D4594, uintptr(740100+28*a1)))
}

func nox_xxx_wall_42A6C0(a1, a2 uint8) uint8 {
	return uint8(memmap.Uint8(0x587000, 71276+13*uintptr(a1)+uintptr(a2)))
}

func sub_42EBA0() int32 {
	return int32(memmap.Uint32(0x5D4594, 754052))
}

func nox_xxx_getHostInfoPtr_431770() *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, 807172))
}
