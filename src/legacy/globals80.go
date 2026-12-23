package legacy

/*
#include <stdint.h>
extern uint32_t nox_color_white_2523948;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that init the colors of players, of books and of the client, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export nox_xxx_playerInitColors_461460
func nox_xxx_playerInitColors_461460(pl *nox_playerInfo) {
	// Sets the colors of the player (at 2292, of the 5 of 3 bytes at 2253, and white).
	p := AsPlayerP(unsafe.Pointer(pl))
	c := &p.Info().Colors
	rgb := func(col types.RGB) uint32 {
		return uint32(nox_color_rgb_4344A0(int(col.R), int(col.G), int(col.B)))
	}
	p.Colors.Hair = rgb(c.Hair)
	p.Colors.Skin = rgb(c.Skin)
	p.Colors.Mustache = rgb(c.Mustache)
	p.Colors.Goatee = rgb(c.Goatee)
	p.Colors.Beard = rgb(c.Beard)
	p.Colors.UnkColor = uint32(C.nox_color_white_2523948)
}

//export sub_461520
func sub_461520() *C.char {
	// Sets the colors of all the players.
	for pl := nox_common_playerInfoGetFirst_416EA0(); pl != nil; pl = nox_common_playerInfoGetNext_416EE0(pl) {
		nox_xxx_playerInitColors_461460(pl)
	}
	return nil
}

//export nox_xxx_bookSetColor_45AC40
func nox_xxx_bookSetColor_45AC40() C.int {
	*memmap.PtrUint32(0x5D4594, 1046880) = uint32(nox_color_rgb_4344A0(15, 15, 15))
	res := nox_color_rgb_4344A0(115, 100, 100)
	*memmap.PtrUint32(0x5D4594, 1046884) = uint32(res)
	return C.int(res)
}

//export nox_xxx_colorInit_4C4FD0
func nox_xxx_colorInit_4C4FD0() C.int {
	*memmap.PtrUint32(0x5D4594, 1321536) = uint32(nox_color_rgb_4344A0(255, 200, 255))
	*memmap.PtrUint32(0x5D4594, 1321796) = uint32(nox_color_rgb_4344A0(255, 0, 255))
	res := nox_color_rgb_4344A0(100, 40, 100)
	*memmap.PtrUint32(0x5D4594, 1321532) = uint32(res)
	return C.int(res)
}
