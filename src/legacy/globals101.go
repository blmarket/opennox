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
	ud := ldPtr(p, 748)
	nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p))
	if ldU32(unsafe.Pointer(item), 8)&0x1001000 != 0 {
		v := uint32(nox_xxx_weaponInventoryEquipFlags_415820(item))
		if a3 == 1 {
			stU32(ud, 2056, ldU32(ud, 2056)|v)
		} else {
			stU32(ud, 2056, ldU32(ud, 2056)&^v)
		}
	} else {
		v := uint32(nox_xxx_unitArmorInventoryEquipFlags_415C70(item))
		if a3 == 1 {
			stU32(ud, 2060, v|ldU32(ud, 2060))
		} else {
			stU32(ud, 2060, ^v&ldU32(ud, 2060))
		}
	}
	if ldU32(p, 8)&0x20400004 == 0 {
		return sub_4E4500((*C.nox_object_t)(p), 0x4000000, 1024, 1)
	}
	for i := 0; i < 32; i++ {
		stU32(p, 560+4*i, ldU32(p, 560+4*i)&0xFFFFF000|0x4000000)
	}
	return (*C.int)(unsafe.Pointer(&AsObjectP(p).Init))
}
