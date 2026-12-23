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

//export nox_xxx_getSomeMapName_4D0CF0
func nox_xxx_getSomeMapName_4D0CF0() *C.char {
	// The next of the names of maps (of 128 bytes, of 25 of each kind, at 1529228) of the kind of
	// the game, of their count (at 1548428) and index (at 1548452), or nil.
	kind := sub_4D0D50(C.int(nox_common_gameFlags_getVal_40A5B0()))
	n := int32(memmap.Uint32(0x5D4594, uintptr(1548428+4*kind)))
	if n == 0 {
		return nil
	}
	ind := memmap.PtrUint32(0x5D4594, uintptr(1548452+4*kind))
	cur := int32(*ind)
	if cur > n {
		*ind = 0
		cur = 0
	}
	*ind = (*ind + 1) % uint32(n)
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(1529228+128*(cur+25*int32(kind)))))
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
