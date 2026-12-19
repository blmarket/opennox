package legacy

/*
static char* nox_go_str_gameball_4FDC10() { return "GameBall"; }
static char* nox_go_str_crown_4FDC10() { return "Crown"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the classes of spells of players, and the captures of magic (of the spells of the
// flag 0x80000, by the flags of games), ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_xxx_playerCheckSpellClass_57AEA0
func nox_xxx_playerCheckSpellClass_57AEA0(a1, a2 C.int) C.int {
	// Checks the spell a2 for the class a1 (1 or 2, of the flags 0x2000000 and 0x4000000; or of
	// all of them, of 0x1000000): 0 when allowed, 9 when not (and for the other classes).
	flags := uint32(nox_xxx_spellFlags_424A70(int(a2)))
	var cl uint32
	switch a1 {
	case 1:
		cl = 0x2000000
	case 2:
		cl = 0x4000000
	default:
		return 9
	}
	if flags&0x1000000 != 0 || flags&cl != 0 {
		return 0
	}
	return 9
}

//export nox_xxx_gameCaptureMagic_4FDC10
func nox_xxx_gameCaptureMagic_4FDC10(a1 C.int, a2p *nox_object_t) C.int {
	// Checks the spell a1 of the unit a2, of the flag 0x80000 (for the players, of the class 4) by
	// the flags of games: 0 for the flag (at 4 of its player) of 32, and for its slaves of the
	// type GameBall of 64 and Crown (of its team) of 16, and 1 for the others. The types are found
	// once; of no unit, 0.
	if memmap.Uint32(0x5D4594, 1569712) == 0 {
		*memmap.PtrUint32(0x5D4594, 1569712) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_gameball_4FDC10()))
		*memmap.PtrUint32(0x5D4594, 1569716) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_crown_4FDC10()))
	}
	p := unsafe.Pointer(a2p)
	if p == nil {
		return 0
	}
	if !bool(nox_xxx_spellHasFlags_424A50(int(a1), 0x80000)) || uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return 1
	}
	if nox_common_gameFlags_check_40A5C0(32) {
		if uint8(asPlayerUpdate(AsObjectP(p).UpdateData).Player.WeaponEquip)&1 != 0 {
			return 0
		}
	} else if nox_common_gameFlags_check_40A5C0(64) {
		for v := unsafe.Pointer(AsObjectP(p).Field129); v != nil; v = (*[129]unsafe.Pointer)(v)[128] {
			if uint32((*[3]uint16)(v)[2]) == memmap.Uint32(0x5D4594, 1569712) {
				return 0
			}
		}
	} else if nox_common_gameFlags_check_40A5C0(16) {
		for v := unsafe.Pointer(AsObjectP(p).Field129); v != nil; v = (*[129]unsafe.Pointer)(v)[128] {
			if uint32((*[3]uint16)(v)[2]) == memmap.Uint32(0x5D4594, 1569716) && nox_xxx_servObjectHasTeam_419130(C.int(uintptr(p)+48)) != 0 {
				return 0
			}
		}
	}
	return 1
}
