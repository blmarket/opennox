package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that save and load the names of the client, find the teams (of colors, and of ids of
// players), find the guides and charmable creatures (in tables), and set the values of players
// (for 0x2000), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

func sub_418A80(a1 int32) *int8 {
	// The team of the color a1 (at 56), or nil.
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		if int32(asTeamP(unsafe.Pointer(t)).ColorInd) == a1 {
			return (*int8)(unsafe.Pointer(t))
		}
	}
	return nil
}

func sub_425A70(a1 int32) *nox_player_team_t {
	// The team of players of the id a1, or nil.
	for t := sub_425A50(); t != nil; t = sub_425A60(t) {
		if t.id == a1 {
			return t
		}
	}
	return nil
}

func sub_425AA0(a1 int32) int32 {
	return bool2Cint(sub_425A70(a1) != nil)
}

func nox_xxx_guide_427010(a1 *int8) int32 {
	// The index of the guide of the name a1 (of the 41 at 70500), or 0.
	for i := 0; i < 41; i++ {
		if cStrcmp((*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(70500+4*i)))), a1) == 0 {
			return int32(i)
		}
	}
	return 0
}

func nox_xxx_creatureIsCharmableByTT_4272B0(a1 int32) int32 {
	// The index (from 1) of the creature of the type a1 (of the 40, of 28 bytes, at 740108), or 0.
	for i := 0; i < 40; i++ {
		if v := memmap.Uint32(0x5D4594, uintptr(740108+28*i)); v != 0 && v == uint32(a1) {
			return int32(i + 1)
		}
	}
	return 0
}

func nox_xxx_bookGetFirstCreMB_427300() int32 {
	// The index (from 1) of the first creature of a type, or 0.
	for i := 0; i < 40; i++ {
		if memmap.Uint32(0x5D4594, uintptr(740108+28*i)) != 0 {
			return int32(i + 1)
		}
	}
	return 0
}

func nox_xxx_bookGetNextCre_427320(a1 int32) int32 {
	// The index of the creature of a type next to a1, or 0.
	res := a1 + 1
	if res >= 41 {
		return 0
	}
	for off := uintptr(740080 + 28*res); ; off += 28 {
		if memmap.Uint32(0x5D4594, off) != 0 {
			return res
		}
		res++
		if off+28 >= 741228 {
			return 0
		}
	}
}

// playerValue sets the value a2 at off (of 32 bytes of the players) of the player of the index
// at 4648 of a1 (of none, -1), in a game of 0x2000 but not 4096.
func playerValue(a1 *server.Player, a2 int8, off int) int32 {
	if !nox_common_gameFlags_check_40A5C0(0x2000) {
		return 0
	}
	if nox_common_gameFlags_check_40A5C0(4096) {
		return 1
	}
	res := a1.Field4648
	if res == -1 {
		return -1
	}
	res *= 32
	*memmap.PtrUint8(0x5D4594, uintptr(int32(off)+res)) = uint8(a2)
	return int32(res)
}

func sub_425E90(a1 *server.Player, a2 int8) int32 {
	return playerValue(a1, a2, 600145)
}

func sub_425ED0(a1 *server.Player, a2 int8) int32 {
	return playerValue(a1, a2, 600152)
}
