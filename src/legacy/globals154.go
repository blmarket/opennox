package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the removes of the armors and the slots of the players, and the timeouts of the
// players, ported to Go. They keep their C names and signatures, for the C code that calls them.

// removableArmor is whether the item p is an equipped armor (of the flag 0x100), but of the bits
// 0x405 (of the shirts, the pants and the sneakers).
func removableArmor(p unsafe.Pointer) bool {
	return uint32(AsObjectP(p).ObjFlags)&0x100 != 0 && uint32(AsObjectP(p).ObjClass)&0x2000000 != 0 && sub_415D10(int(AsObjectP(p).TypeInd))&0x405 == 0
}

//export sub_54CD30
func sub_54CD30(a1 C.int) {
	// Deletes a random removable armor of the unit a1.
	n := 0
	for i := nox_xxx_inventoryGetFirst_4E7980(a1); i != 0; i = nox_xxx_inventoryGetNext_4E7990(i) {
		if removableArmor(intPtr(i)) {
			n++
		}
	}
	if n == 0 {
		return
	}
	v4 := nox_common_randomInt_415FA0(0, n-1)
	k := 0
	for i := nox_xxx_inventoryGetFirst_4E7980(a1); i != 0; i = nox_xxx_inventoryGetNext_4E7990(i) {
		if removableArmor(intPtr(i)) {
			if k == v4 {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(i)))
				return
			}
			k++
		}
	}
}

//export sub_54CFB0
func sub_54CFB0(a1 C.int) C.char {
	// Clears a random slot (1 to 5, at 3696) of the player of the unit a1 (of the class 0 at 2251),
	// of its report (4848) to the player. Its result is the low byte of the last value of the C
	// code (of no use to its callers).
	pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Player)
	if v := uint8(AsPlayerP(pl).PlayerClass()); v != 0 {
		return C.char(v)
	}
	v3 := 0
	for v4 := 0; v4 < 6; v4++ {
		if AsPlayerP(pl).SpellLvl[v4] != 0 && sub_4F2570(C.int(v4)) != 0 {
			v3++
		}
	}
	v2 := nox_common_randomInt_415FA0(1, v3)
	want, v6 := v2, 1
	for v7 := 1; v7 < 6; v7++ {
		if AsPlayerP(pl).SpellLvl[v7] == 0 {
			continue
		}
		v2 = int(sub_4F2570(C.int(v7)))
		if v2 == 0 {
			continue
		}
		if v6 == want {
			AsPlayerP(pl).SpellLvl[v7] = 0
			b := [4]byte{0xF0, 0x12, byte(v7), byte(v7 >> 8)}
			return C.char(nox_xxx_netSendPacket0_4E5420(C.int(AsPlayerP(pl).PlayerInd), unsafe.Pointer(&b[0]), 4, 0, 1))
		}
		v6++
	}
	return C.char(v2)
}

//export sub_4D7A80
func sub_4D7A80() C.int {
	// Resets the times of the players (at 1556172): of none for the players of units and of 1 at
	// 4792, and of the fields of the player (at 324, 452, 484 and 516 of the data of the units of
	// the players) after 30 seconds. Its result is the count of the players.
	for k := 0; k < 32; k++ {
		at := memmap.PtrUint32(0x5D4594, 1556172+4*uintptr(k))
		pl := unsafe.Pointer(nox_common_playerInfoFromNum_417090(k))
		if pl != nil && (*[524]uint32)(pl)[523] != 0 && AsPlayerP(pl).PlayerUnit != nil && AsPlayerP(pl).Field4792 == 1 {
			*at = 0
		} else if *at != 0 && gameFrame()-*at > 30*gameFPS() {
			for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
				ud := AsObjectP(unsafe.Pointer(u)).UpdateData
				asPlayerUpdate(ud).LastReported80[k] = 0
				asPlayerUpdate(ud).LastReport[k] = 0
				asPlayerUpdate(ud).SentSilverKey[k] = 0
				asPlayerUpdate(ud).SentGoldKey[k] = 0
			}
			*at = 0
		}
	}
	return 32
}
