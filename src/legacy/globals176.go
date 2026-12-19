package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the collides of the pickups, the updates and the removes of the poisons, and the
// pickups of the foods, ported to Go. They keep their C names and signatures, for the C code that
// calls them (and the functions of the collides and the pickups of the object types).

//export nox_xxx_collidePickup_4E8DF0
func nox_xxx_collidePickup_4E8DF0(a1, a2 C.int) C.int {
	// Places the item a1 into the inventory of a2 (not of a monster, and of a player of the flag 1
	// at 240 of its data only), once the half of the rate of the frames (of the signed shift, of
	// the unsigned compare) passed since the frame at 128 of a1. Its result is the one of the place,
	// or a2.
	if a2 == 0 {
		return a2
	}
	v3 := uint32(AsObjectP(intPtr(a2)).ObjClass)
	if v3&2 == 0 && gameFrame()-AsObjectP(intPtr(a1)).Field32 >= uint32(int32(gameFPS())>>1) &&
		(v3&4 == 0 || (*[241]uint8)(AsObjectP(intPtr(a2)).UpdateData)[240]&1 != 0) {
		return C.int(nox_xxx_inventoryServPlace_4F36F0((*nox_object_t)(intPtr(a2)), (*nox_object_t)(intPtr(a1)), 1, 1))
	}
	return a2
}

// poisonEnd ends the poison of the unit p (at 540, and at 16 of its health data at 556): unsets
// the status 1024 of a player (with the private message of the fade, of fade), or reports it of a
// monster, to the unit of the player 31 (of the flag 2048 of the game, of the subclass 0x10 at 12)
// or to its owner at 508 (of the subclass 0x80).
func poisonEnd(p unsafe.Pointer, fade bool) {
	v2 := unsafe.Pointer(AsObjectP(p).HealthData)
	AsObjectP(p).Poison540 = 0
	if v2 != nil {
		(*[5]uint32)(v2)[4] = 0
	}
	v3 := uint32(AsObjectP(p).ObjClass)
	if v3&4 != 0 {
		nox_xxx_playerUnsetStatus_417530((*nox_playerInfo)(unitPlayerInfo(p)), 1024)
		if fade {
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p), internCStr("Health.c:PoisonFade"), 0)
		}
	} else if v3&2 != 0 {
		if nox_common_gameFlags_check_40A5C0(2048) && uint8(AsObjectP(p).ObjSubClass)&0x10 != 0 {
			if v4 := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31)); v4 != nil {
				if v5 := uint32(uintptr(unsafe.Pointer(AsPlayerP(v4).PlayerUnit))); v5 != 0 {
					nox_xxx_netReportObjectPoison_4D7F40(C.int(v5), (*C.uint32_t)(p), 0)
				}
			}
		} else if uint8(AsObjectP(p).ObjSubClass)&0x80 != 0 {
			if v6 := uint32(uintptr(unsafe.Pointer(AsObjectP(p).ObjOwner))); v6 != 0 {
				nox_xxx_netReportObjectPoison_4D7F40(C.int(v6), (*C.uint32_t)(p), 0)
			}
		}
	}
}

//export nox_xxx_updatePoison_4EE8F0
func nox_xxx_updatePoison_4EE8F0(a1p *nox_object_t, a2 C.int) {
	// Decreases the poison (at 540) of the unit a1p by a2, while above it (of the signed compare of
	// the byte), or ends it, with the message of its fade to a player.
	p := unsafe.Pointer(a1p)
	if p == nil {
		return
	}
	if v := AsObjectP(p).Poison540; C.int(v) > a2 {
		AsObjectP(p).Poison540 = v - uint8(a2)
		return
	}
	poisonEnd(p, true)
}

//export nox_xxx_removePoison_4EE9D0
func nox_xxx_removePoison_4EE9D0(a1p *nox_object_t) {
	// Ends the poison (at 540) of the unit a1p, if any.
	p := unsafe.Pointer(a1p)
	if p == nil || AsObjectP(p).Poison540 == 0 {
		return
	}
	poisonEnd(p, false)
}

//export nox_xxx_pickupFood_4F3350
func nox_xxx_pickupFood_4F3350(a1, a2, a3 C.int) C.int {
	// Uses the food a2 by a1 (by its function of uses at 732; not of sub_419E60 of a1, nor of the
	// subclasses 0x84 at 12 of a2), and picks it up by default, unless of the flag 0x20 (at 16) of
	// a2: 1. Of a pickup, plays the sound of the first entry of the table at 215640 (of 8 bytes, up
	// to one of no sound at 6) of the subclasses (at 0) or the materials (at 4) of a2 (at 12 and 24).
	if a1 == 0 || a2 == 0 {
		return 0
	}
	p2 := intPtr(a2)
	if sub_419E60((*nox_object_t)(intPtr(a1))) == 0 && uint8(AsObjectP(p2).ObjSubClass)&0x84 == 0 {
		ccall.CallVoidInt2((*[184]unsafe.Pointer)(p2)[183], int(a1), int(a2))
	}
	if uint8(AsObjectP(p2).ObjFlags)&0x20 != 0 {
		return 1
	}
	v4 := C.int(nox_xxx_pickupDefault_4F31E0((*nox_object_t)(intPtr(a1)), (*nox_object_t)(p2), int(a3)))
	if v4 != 0 && memmap.Uint16(0x587000, 215646) != 0 {
		v5 := uintptr(215640)
		for uint32(AsObjectP(p2).ObjSubClass)&memmap.Uint32(0x587000, v5) == 0 && memmap.Uint16(0x587000, v5+4)&AsObjectP(p2).Material == 0 {
			v5 += 8
			if memmap.Uint16(0x587000, v5+6) == 0 {
				return v4
			}
		}
		nox_xxx_aud_501960(int32(memmap.Uint16(0x587000, v5+6)), (*nox_object_t)(intPtr(a1)), 0, 0)
	}
	return v4
}
