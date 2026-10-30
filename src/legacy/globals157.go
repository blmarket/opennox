package legacy

/*
#include "defs.h"
extern uint32_t nox_xxx_respawnAllow_587000_205200;
extern void* nox_alloc_respawn_1568020;
extern uint32_t dword_5d4594_1568024;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of the adds of the respawns, and the monsters of the save games of the host, ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_respawnAdd_4EC5E0
func nox_xxx_respawnAdd_4EC5E0(a1p *nox_object_t) *C.uint32_t {
	// Adds a respawn of the object a1p (if allowed) to the head of the list of them (at 1568024):
	// of its type, position, direction, modifiers (of the classes 0x13001000), and charges (of the
	// weapons of the flags 0x82). Its result is the old head of the list, or none.
	if C.nox_xxx_respawnAllow_587000_205200 == 0 {
		return nil
	}
	v2 := (*C.nox_respawn_t)(alloc.AsClass(C.nox_alloc_respawn_1568020).NewObject())
	if v2 == nil {
		return nil
	}
	a1 := unsafe.Pointer(a1p)
	v2.obj = C.uint32_t(uintptr(a1))
	v2.type_id = C.uint32_t(ldU16(a1, 4))
	stU32(unsafe.Pointer(&v2.pos), 0, ldU32(a1, 56))
	stU32(unsafe.Pointer(&v2.pos), 4, ldU32(a1, 60))
	v2.dir = C.uint16_t(ldU16(a1, 124))
	if ldU32(a1, 8)&0x13001000 != 0 {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(&v2.modifiers)), 20), unsafe.Slice((*byte)(ldPtr(a1, 692)), 20))
	}
	if ldU32(a1, 8)&0x1000000 != 0 && nox_xxx_weaponInventoryEquipFlags_415820(a1p)&0x82 != 0 {
		v4 := ldPtr(a1, 736)
		v2.field_48 = C.uint8_t(ldU8(v4, 1))
		v2.field_49 = C.uint8_t(ldU8(v4, 0))
	}
	v2.prev = nil
	old := (*C.nox_respawn_t)(intPtr(C.int(C.dword_5d4594_1568024)))
	v2.next = old
	if old != nil {
		old.prev = v2
	}
	C.dword_5d4594_1568024 = C.uint32_t(uintptr(unsafe.Pointer(v2)))
	return (*C.uint32_t)(unsafe.Pointer(old))
}

//export nox_xxx_monstersAllBelongToHost_4DB6A0
func nox_xxx_monstersAllBelongToHost_4DB6A0() {
	// Gives the slaves of the first save game location to the unit of the player of the index 31
	// (of the reports of the acquires of the monsters of the flag 0x80 at 1440 of their data, and
	// their marks), and deletes the location (of its script id at 44 cleared).
	pl := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31))
	if pl == nil || ldPtr(pl, 2056) == nil {
		return
	}
	loc := memmap.PtrUint32(0x5D4594, 1563124)
	if *loc == 0 {
		*loc = uint32(nox_xxx_getNameId_4E3AA0(internCStr("SaveGameLocation")))
	}
	v2 := nox_server_getFirstObject_4DA790()
	for ; v2 != nil; v2 = nox_server_getNextObject_4DA7A0(v2) {
		if uint32(ldU16(unsafe.Pointer(v2), 4)) == *loc {
			break
		}
	}
	if v2 == nil {
		return
	}
	p := unsafe.Pointer(v2)
	ind := int(ldU8(pl, 2064))
	for v3 := ldPtr(p, 516); v3 != nil; {
		v4 := ldPtr(v3, 512)
		nox_xxx_unitSetOwner_4EC290((*nox_object_t)(ldPtr(pl, 2056)), (*nox_object_t)(v3))
		if ldU8(v3, 8)&2 != 0 && ldU8(ldPtr(v3, 748), 1440)&0x80 != 0 {
			stU8(v3, 12, ldU8(v3, 12)|0x80)
			nox_xxx_netReportAcquireCreature_4D91A0(C.int(ind), (*nox_object_t)(v3))
			nox_xxx_netMarkMinimapObject_417190(ind, (*nox_object_t)(v3), 1)
		}
		v3 = v4
	}
	stU32(p, 44, 0)
	nox_xxx_delayedDeleteObject_4E5CC0(v2)
}
