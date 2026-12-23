package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the powers of the spells, the weapons allowed, and the secondary weapons of the
// players, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_spellGetPower_4FE7B0
func nox_xxx_spellGetPower_4FE7B0(a1 C.int, a2p *nox_object_t) C.int {
	// The power of the spell a1 of the caster a2p: 1 of the imaginary one (of its type at 1569720),
	// 3 of the flags 1392, of the player (at 3696) of a player, of the monster (at 2040) of a
	// monster, else 3.
	v2 := memmap.Uint32(0x5D4594, 1569720)
	if v2 == 0 {
		v2 = uint32(nox_xxx_getNameId_4E3AA0(internCStr("ImaginaryCaster")))
		*memmap.PtrUint32(0x5D4594, 1569720) = v2
	}
	p := unsafe.Pointer(a2p)
	// (The C code reads the type before the check of the caster.)
	if uint32(AsObjectP(p).TypeInd) == v2 {
		return 1
	}
	if nox_common_gameFlags_check_40A5C0(1392) {
		return 3
	}
	if p == nil {
		return 2
	}
	v4 := uint32(AsObjectP(p).ObjClass)
	if v4&4 != 0 {
		return C.int(AsPlayerP(playerOf(p)).SpellLvl[int(a1)])
	}
	if v4&2 == 0 {
		return 3
	}
	return C.int(asMonsterUpdate(AsObjectP(p).UpdateData).Field510)
}

//export sub_4536B0
func sub_4536B0(a1 *C.uint32_t) C.int {
	// Clears the bits (of 27, from all) of a1 of the weapons (of their bits) of types not allowed.
	// It is the last value of the C code.
	v1 := uint8(1)
	*a1 = 0xFFFFFFFF
	b := unsafe.Slice((*byte)(unsafe.Pointer(a1)), 4)
	bi := 0
	var result int
	for v2, v4 := 1, 27; v4 > 0; v2, v4 = v2*2, v4-1 {
		result = sub_415840(v2)
		if result != 0 {
			result = nox_xxx_getUnitDefDd10_4E3BA0(result)
			if result == 0 {
				result = int(^v1)
				b[bi] &^= v1
			}
		}
		if v1 == 128 {
			v1 = 1
			bi++
		} else {
			v1 *= 2
		}
	}
	return C.int(result)
}

//export sub_53AB90
func sub_53AB90(a1, a2 C.int) {
	// Sets the secondary weapon a2 (at 108 of the data) of the player a1, of none sent (to the
	// player) of a weapon its class cannot use or it is not strong enough for.
	p := intPtr(a1)
	if p == nil {
		return
	}
	v2 := AsObjectP(p).UpdateData
	if a2 != 0 {
		item := (*nox_object_t)(intPtr(a2))
		if nox_xxx_playerClassCanUseItem_57B3D0(item, int8(uint8(asPlayerUpdate(v2).Player.PlayerClass()))) == 0 ||
			!bool(nox_xxx_playerCheckStrength_4F3180((*nox_object_t)(p), item)) {
			nox_xxx_netSendSecondaryWeapon_4D9670(C.int(asPlayerUpdate(v2).Player.PlayerInd), nil, 1)
		}
	}
	asPlayerUpdate(v2).Field27 = uint32(a2)
}
