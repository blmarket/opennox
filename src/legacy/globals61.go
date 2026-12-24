package legacy

/*
#include <string.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that copy names of the server, set the stage of quests, rotate the names of maps (of
// the kinds of maps), and reset the units of players, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_500510
func sub_500510(a1 *C.char) {
	if a1 != nil {
		C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 1570008)), a1)
	}
}

//export sub_51A920
func sub_51A920(a1 C.int) C.int {
	*memmap.PtrUint32(0x5D4594, 2388660) = uint32(a1)
	return a1
}

type playerCurTrapsByte61 struct {
	_            [244]byte
	CurTrapsByte uint8
}

type objField520_61 struct {
	_        [520]byte
	Field520 uint32
}

//export sub_4EF660
func sub_4EF660(a1p *nox_object_t) C.int {
	// Resets the unit of the player (of its data and info), and counts its glyphs (of no 2048).
	p := unsafe.Pointer(a1p)
	ud := AsObjectP(p).UpdateData
	clear(asPlayerUpdate(ud).Field29[:])
	asPlayerUpdate(ud).Field77 = nil
	pi := unsafe.Pointer(asPlayerUpdate(ud).Player)
	clear(AsPlayerP(pi).Ankhs[:])
	if !nox_common_gameFlags_check_40A5C0(2048) {
		(*playerCurTrapsByte61)(ud).CurTrapsByte = uint8(sub_4EF6F0(C.int(uintptr(p))))
	}
	asPlayerUpdate(ud).Field66 = 0
	(*objField520_61)(p).Field520 = 0
	return sub_422140(C.int(uintptr(pi)))
}
