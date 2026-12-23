package legacy

/*
static char* nox_go_str_mimic_534840() { return "Mimic"; }
static char* nox_go_str_plant_534A10() { return "CarnivorousPlant"; }
static char* nox_go_str_zombie_534A40() { return "Zombie"; }
static char* nox_go_str_vilezombie_534A40() { return "VileZombie"; }
*/
import "C"
import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the kinds of monsters (mimics, plants, zombies, magic missiles), and of the names
// of actions of monsters, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

// typeOf is the type (at 4) of the object a1.
func typeOf(a1 C.int) uint32 {
	return uint32(AsObjectP(intPtr(a1)).TypeInd)
}

//export nox_xxx_unitIsMimic_534840
func nox_xxx_unitIsMimic_534840(a1 C.int) C.int {
	return C.int(bool2int(typeOf(a1) == typeID(2488524, C.nox_go_str_mimic_534840())))
}

//export nox_xxx_unitIsPlant_534A10
func nox_xxx_unitIsPlant_534A10(a1 C.int) C.int {
	return C.int(bool2int(typeOf(a1) == typeID(2488528, C.nox_go_str_plant_534A10())))
}

//export nox_xxx_unitIsZombie_534A40
func nox_xxx_unitIsZombie_534A40(a1 C.int) C.int {
	if memmap.Uint32(0x5D4594, 2488532) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488532) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_zombie_534A40()))
		*memmap.PtrUint32(0x5D4594, 2488536) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_vilezombie_534A40()))
	}
	return typeIn(a1, 2488532, 2488536)
}

//export nox_xxx_unitIsMagicMissile_540B60
func nox_xxx_unitIsMagicMissile_540B60(a1, a2 C.int) C.int {
	// Marks (at 2489156) the magic missile (of the bit 1 at 8, 2 at 12) of the owner a2.
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&1 == 0 || uint8(AsObjectP(p).ObjSubClass)&2 == 0 {
		return a1
	}
	if (*server.SpellProjectileUpdateData)(AsObjectP(p).UpdateData).Field4 == uint32(a2) {
		*memmap.PtrUint32(0x5D4594, 2489156) = 1
	}
	return a2
}

//export sub_534650
func sub_534650(a1 C.int) *C.char {
	// The name of the action a1 (of the table at 261768, of 72), or nil.
	if a1 < 0 || a1 >= 72 {
		return nil
	}
	return (*C.char)(*memmap.PtrPtr(0x587000, uintptr(261768+4*a1)))
}

//export sub_532880
func sub_532880(a1 C.int) C.int {
	ud := AsObjectP(intPtr(a1)).UpdateData
	if asMonsterUpdate(ud).Field130 == 0 {
		asMonsterUpdate(ud).Field130 = gameFrame()
	}
	return C.int(uintptr(ud))
}
