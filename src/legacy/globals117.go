package legacy

/*
static char* nox_go_str_gameball_4DE380() { return "GameBall"; }
static char* nox_go_str_crown_4DE380() { return "Crown"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the reveals of the balls and crowns on the minimaps of players, and the checks of
// the harms of units (of their teams, the players of their owners, and their abilities), ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_servMinimapRevealFlag_4DE380
func nox_xxx_servMinimapRevealFlag_4DE380(a1 C.int) C.int {
	// Marks the objects of the server of the types GameBall and Crown (found once), of the flag 4
	// at 16, on the minimap of the player a1. Its result is of the end of the list.
	if memmap.Uint32(0x5D4594, 1563284) == 0 {
		*memmap.PtrUint32(0x5D4594, 1563284) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_gameball_4DE380()))
	}
	if memmap.Uint32(0x5D4594, 1563272) == 0 {
		*memmap.PtrUint32(0x5D4594, 1563272) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_crown_4DE380()))
	}
	for obj := nox_server_getFirstObject_4DA790(); obj != nil; obj = nox_server_getNextObject_4DA7A0(obj) {
		sobj := AsObjectP(unsafe.Pointer(obj))
		if uint8(sobj.ObjFlags)&4 == 0 {
			continue
		}
		if typ := uint32(sobj.TypeInd); typ == memmap.Uint32(0x5D4594, 1563284) || typ == memmap.Uint32(0x5D4594, 1563272) {
			nox_xxx_netMarkMinimapObject_417190(int(a1), obj, 1)
		}
	}
	return 0
}

//export sub_4E9A30
func sub_4E9A30(a1p, a2p *nox_object_t) C.int {
	// Whether the unit a1 can harm a2: not for the flag 2048 of the game of the first unit of the
	// players of the flag 2 at 16, of the same teams (or owners), of the players of their owners for
	// the flag 512, or of the ability 4 of a2.
	if nox_common_gameFlags_check_40A5C0(2048) && uint8(AsObjectP(unsafe.Pointer(nox_xxx_getFirstPlayerUnit_4DA7C0())).ObjFlags)&2 == 2 {
		return 0
	}
	res := C.int(1)
	if a2p != nil {
		if nox_xxx_unitsHaveSameTeam_4EC520(a1p, a2p) != 0 {
			res = 0
		} else if nox_common_gameFlags_check_40A5C0(512) {
			o1, o2 := nox_xxx_findParentChainPlayer_4EC580(a1p), nox_xxx_findParentChainPlayer_4EC580(a2p)
			if uint8(AsObjectP(unsafe.Pointer(o1)).ObjClass)&4 != 0 && uint8(AsObjectP(unsafe.Pointer(o2)).ObjClass)&4 != 0 {
				res = 0
			}
		}
	}
	if nox_common_playerIsAbilityActive_4FC250(a2p, 4) != 0 {
		res = 0
	}
	return res
}
