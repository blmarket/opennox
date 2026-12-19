package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of builtins of scripts (of the enemies of the player of the index 31, and the startup
// screens), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_script_BecomeEnemy_516810
func nox_script_BecomeEnemy_516810() C.int {
	// Removes the monitor of the monster of the script value (popped) by the unit of the player of
	// the index 31. (The C code reads the player of none, for a monster.)
	pl := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31))
	obj := nox_server_scriptValToObjectPtr_511B60(int(nox_script_pop()))
	if obj == nil {
		return 0
	}
	if unit := unsafe.Pointer(AsPlayerP(pl).PlayerUnit); unit != nil {
		nox_xxx_monsterRemoveMonitors_4E7B60((*nox_object_t)(unit), obj)
	}
	return 0
}

//export nox_script_StartupScreen_516600_A
func nox_script_StartupScreen_516600_A() {
	// Removes the entries of the flags 0xE of the journal of the player of the index 31 (of its
	// unit), deletes its items of the class 0x40, and sets the flag of the startup (at 2386832).
	u := nox_xxx_getFirstPlayerUnit_4DA7C0()
	for ; u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		if AsPlayerP(unsafe.Pointer(asPlayerUpdate(AsObjectP(unsafe.Pointer(u)).UpdateData).Player)).PlayerInd == 31 {
			break
		}
	}
	sub_4277B0(u, 0xE)
	a1 := C.int(uintptr(unsafe.Pointer(u)))
	for it := nox_xxx_inventoryGetFirst_4E7980(a1); it != 0; {
		next := nox_xxx_inventoryGetNext_4E7990(it)
		if uint8(AsObjectP(intPtr(it)).ObjClass)&0x40 != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(it)))
		}
		it = next
	}
	*memmap.PtrUint32(0x5D4594, 2386832) = 1
}
