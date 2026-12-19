package legacy

/*
#include "defs.h"
extern uint32_t nox_xxx_respawnAllow_587000_205200;
extern void* nox_alloc_respawn_1568020;
extern uint32_t dword_5d4594_1568024;
*/
import "C"
import (
	"math"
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
	v2.type_id = C.uint32_t(AsObjectP(a1).TypeInd)
	*(*uint32)(unsafe.Pointer(&v2.pos)) = math.Float32bits(AsObjectP(a1).PosVec.X)
	(*[2]uint32)(unsafe.Pointer(&v2.pos))[1] = math.Float32bits(AsObjectP(a1).PosVec.Y)
	v2.dir = C.uint16_t(uint16(AsObjectP(a1).Direction1))
	if uint32(AsObjectP(a1).ObjClass)&0x13001000 != 0 {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(&v2.modifiers)), 20), unsafe.Slice((*byte)(AsObjectP(a1).InitData), 20))
	}
	if uint32(AsObjectP(a1).ObjClass)&0x1000000 != 0 && nox_xxx_weaponInventoryEquipFlags_415820(a1p)&0x82 != 0 {
		v4 := AsObjectP(a1).UseData.Ptr
		v2.field_48 = C.uint8_t((*[2]uint8)(v4)[1])
		v2.field_49 = C.uint8_t(*(*uint8)(v4))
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
	if pl == nil || unsafe.Pointer(AsPlayerP(pl).PlayerUnit) == nil {
		return
	}
	loc := memmap.PtrUint32(0x5D4594, 1563124)
	if *loc == 0 {
		*loc = uint32(nox_xxx_getNameId_4E3AA0(internCStr("SaveGameLocation")))
	}
	v2 := nox_server_getFirstObject_4DA790()
	for ; v2 != nil; v2 = nox_server_getNextObject_4DA7A0(v2) {
		if uint32((*[3]uint16)(unsafe.Pointer(v2))[2]) == *loc {
			break
		}
	}
	if v2 == nil {
		return
	}
	p := unsafe.Pointer(v2)
	ind := int(AsPlayerP(pl).PlayerInd)
	for v3 := unsafe.Pointer(AsObjectP(p).Field129); v3 != nil; {
		v4 := unsafe.Pointer(AsObjectP(v3).Field128)
		nox_xxx_unitSetOwner_4EC290((*nox_object_t)(unsafe.Pointer(AsPlayerP(pl).PlayerUnit)), (*nox_object_t)(v3))
		if uint8(AsObjectP(v3).ObjClass)&2 != 0 && uint8(asMonsterUpdate(AsObjectP(v3).UpdateData).StatusFlags)&0x80 != 0 {
			(*[13]uint8)(v3)[12] = uint8(AsObjectP(v3).ObjSubClass) | 0x80
			nox_xxx_netReportAcquireCreature_4D91A0(C.int(ind), (*nox_object_t)(v3))
			nox_xxx_netMarkMinimapObject_417190(ind, (*nox_object_t)(v3), 1)
		}
		v3 = v4
	}
	AsObjectP(p).ScriptIDVal = int(0)
	nox_xxx_delayedDeleteObject_4E5CC0(v2)
}
