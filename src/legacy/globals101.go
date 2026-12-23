package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions that set the equip flags of the items of NPCs (of the tables of weapons and armor),
// and mark them, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

//export nox_xxx_npcSetItemEquipFlags_4E4B20
func nox_xxx_npcSetItemEquipFlags_4E4B20(a1 C.int, item *nox_object_t, a3 C.int) *C.int {
	// Sets (for a3 of 1) or clears the equip flags of the item of the NPC a1: of the weapons (of
	// the classes 0x1001000) at 2056 of its data, or the armor at 2060. Then marks its updates of
	// the bit 0x4000000 (of the kind 1024), all of them for the classes of players, the immobile
	// and persisted ones. Its result is the end of the updates.
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p))
	if uint32(AsObjectP(unsafe.Pointer(item)).ObjClass)&0x1001000 != 0 {
		v := uint32(nox_xxx_weaponInventoryEquipFlags_415820(item))
		if a3 == 1 {
			asMonsterUpdate(ud).Field514 = asMonsterUpdate(ud).Field514 | v
		} else {
			asMonsterUpdate(ud).Field514 = asMonsterUpdate(ud).Field514 &^ v
		}
	} else {
		v := uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70(item))
		if a3 == 1 {
			asMonsterUpdate(ud).Field515 = v | asMonsterUpdate(ud).Field515
		} else {
			asMonsterUpdate(ud).Field515 = ^v & asMonsterUpdate(ud).Field515
		}
	}
	if uint32(AsObjectP(p).ObjClass)&0x20400004 == 0 {
		return sub_4E4500((*C.nox_object_t)(p), 0x4000000, 1024, 1)
	}
	for i := 0; i < 32; i++ {
		AsObjectP(p).Field140[i] = AsObjectP(p).Field140[i]&0xFFFFF000 | 0x4000000
	}
	return (*C.int)(unsafe.Pointer(&AsObjectP(p).Init))
}
