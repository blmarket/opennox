package legacy

/*
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type playerListItem59 struct {
	_      C.nox_list_item_t
	Player *server.Player
}

// Functions of tables of names (of actions, kinds of maps, damages and modes of games), and of
// objects (their owners and slaves, ids of extents, flags of players, and enemies of players),
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// nameIndex is the index of the name a1 in the table (of n names, of the step) at off of 0x587000,
// by the comparison cmp, or -1.
func nameIndex(off uintptr, n, step int, a1 *C.char, cmp func(a, b *C.char) C.int) int {
	for i := 0; i < n; i++ {
		if cmp((*C.char)(*memmap.PtrPtr(0x587000, off+uintptr(step*i))), a1) == 0 {
			return i
		}
	}
	return -1
}

// cStrcmp is strcmp of C, as a function of Go.
func cStrcmp(a, b *C.char) C.int { return C.strcmp(a, b) }

//export nox_xxx_actionNByNameMB_5345F0
func nox_xxx_actionNByNameMB_5345F0(a1 *C.char) C.int {
	// The index of the action a1, of the first 39 of the table at 261768, or 38.
	if i := nameIndex(261768, 39, 4, a1, cStrcmp); i >= 0 {
		return C.int(i)
	}
	return 38
}

//export nox_xxx_actionByName_534670
func nox_xxx_actionByName_534670(a1 *C.char) C.int {
	if i := nameIndex(261768, 72, 4, a1, cStrcmp); i >= 0 {
		return C.int(i)
	}
	return 0
}

//export sub_4D0C80
func sub_4D0C80(a1 *C.char) C.int {
	// The index of the kind of map a1 (of the table of 6, of 8 bytes, at 191832), of any case, or
	// -1.
	return C.int(nameIndex(191832, 6, 8, a1, func(a, b *C.char) C.int { return C.nox_strcmpi(a, b) }))
}

//export nox_xxx_parseDamageTypeByName_4E0A00
func nox_xxx_parseDamageTypeByName_4E0A00(a1 *C.char) C.int {
	// The index of the damage a1 (of the table of 18 at 200728), or 18.
	if i := nameIndex(200728, 18, 4, a1, func(a, b *C.char) C.int { return C.strcmp(b, a) }); i >= 0 {
		return C.int(i)
	}
	return 18
}

//export sub_57A1B0
func sub_57A1B0(a1 C.short) *C.char {
	// The name of the mode (of the table of 7, of names and flags, at 312208) of the flags a1.
	for i := 0; i < 7; i++ {
		if uint32(int32(a1)&0x17F0) == memmap.Uint32(0x587000, uintptr(312212+8*i)) {
			return (*C.char)(*memmap.PtrPtr(0x587000, uintptr(312208+8*i)))
		}
	}
	return nil
}

//export sub_57AE30
func sub_57AE30(a1 *C.char) C.int {
	if i := nameIndex(312208, 7, 8, a1, cStrcmp); i >= 0 {
		return C.int(memmap.Uint32(0x587000, uintptr(312212+8*i)))
	}
	return 0
}

//export sub_532040
func sub_532040(a1, a2 C.int) C.int {
	// Marks (at 2487944) the object of the id (at 36) of the monster a2 (at 1200), of 0x8000.
	p := intPtr(a1)
	if AsObjectP(p).NetCode == asMonsterUpdate(intPtr(a2)).Field300 && uint32(AsObjectP(p).ObjFlags)&0x8000 != 0 {
		*memmap.PtrUint32(0x5D4594, 2487944) = 1
	}
	return a1
}

//export sub_4EA2C0
func sub_4EA2C0(a1, a2 C.int) {
	// Sets the owner of a1 (of none) to the player a2, with the frame.
	if a2 == 0 || uint8(AsObjectP(intPtr(a2)).ObjClass)&4 == 0 {
		return
	}
	p := intPtr(a1)
	if AsObjectP(p).ObjOwner != nil {
		return
	}
	AsObjectP(p).Field34 = gameFrame()
	nox_xxx_unitSetOwner_4EC290((*nox_object_t)(intPtr(a2)), (*nox_object_t)(p))
}

//export nox_xxx_unitTransferSlaves_4EC4B0
func nox_xxx_unitTransferSlaves_4EC4B0(a1p *nox_object_t) {
	// Sets the owner of the slaves (at 516, of the nexts at 512) of a1 to its owner.
	if a1p == nil {
		return
	}
	p := unsafe.Pointer(a1p)
	for v := unsafe.Pointer(AsObjectP(p).Field129); v != nil; {
		next := unsafe.Pointer(AsObjectP(v).Field128)
		nox_xxx_unitSetOwner_4EC290((*nox_object_t)(unsafe.Pointer(AsObjectP(p).ObjOwner)), (*nox_object_t)(v))
		v = next
	}
}

//export nox_xxx_netGetUnitByExtent_4ED020
func nox_xxx_netGetUnitByExtent_4ED020(a1 C.int) C.int {
	// The object of the extent a1 (at 40), of no flag 0x20.
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		p := unsafe.Pointer(o)
		if uint8(AsObjectP(p).ObjFlags)&0x20 == 0 && AsObjectP(p).Extent == uint32(a1) {
			return C.int(uintptr(p))
		}
	}
	return 0
}

//export sub_4DE4D0
func sub_4DE4D0(a1 C.char) C.int {
	// Sets the bit (of the player) a1 at 152 of the objects, and clears it at 148, of the objects
	// of no flag 0x20 (at 16) and no classes 0x20400006.
	bit := uint32(1) << (uint32(a1) & 31)
	for o := nox_server_getFirstObject_4DA790(); o != nil; o = nox_server_getNextObject_4DA7A0(o) {
		p := unsafe.Pointer(o)
		fl := uint8(AsObjectP(p).ObjFlags)
		AsObjectP(p).Field38 = AsObjectP(p).Field38 | bit
		if fl&0x20 == 0 && uint32(AsObjectP(p).ObjClass)&0x20400006 == 0 {
			AsObjectP(p).Field37 = AsObjectP(p).Field37 &^ bit
		}
	}
	return 0
}

//export nox_xxx_playerAimsAtEnemy_4F9DC0
func nox_xxx_playerAimsAtEnemy_4F9DC0(a1 C.int) C.int {
	// Whether the player aims (of the target at 288 of its data) at no one, or an enemy, or all
	// (for 4096).
	if a1 == 0 {
		return 0
	}
	target := asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).CursorObj
	if target == nil || nox_xxx_unitIsEnemyTo_5330C0((*nox_object_t)(intPtr(a1)), asObjectC(target)) != 0 ||
		nox_common_gameFlags_check_40A5C0(4096) {
		return 1
	}
	return 0
}

//export sub_4D12A0
func sub_4D12A0(a1 C.int) C.int {
	// Whether the player a1 is in the list at 1548492.
	l := (*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1548492))
	for it := nox_common_list_getFirstSafe_425890(l); it != nil; it = nox_common_list_getNextSafe_4258A0(it) {
		if C.int((*playerListItem59)(unsafe.Pointer(it)).Player.PlayerInd) == a1 {
			return 1
		}
	}
	return 0
}
