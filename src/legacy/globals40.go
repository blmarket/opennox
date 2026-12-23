package legacy

/*
#include <string.h>
static char* nox_go_str_pixie_4E81D0() { return "Pixie"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type playerField3608_40 struct {
	_         [3608]byte
	Field3608 uint32
}

type updateData40 struct {
	Field0  uint32
	Field4  uint32
	_       [8]byte
	Field16 uint32
}

type tableEntry40 struct {
	ID  uint32
	Val uint32
	_   uint32
}

type initData40 struct {
	_    uint32
	Name **C.char
}

// Functions of objects (their players, owners, pixies, and flags of players), and of tables of
// names and values, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_4E80C0
func sub_4E80C0(a1 C.char) C.int {
	// Clears the bit of the player a1 (at 140 and 144) of the objects of the server.
	p := nox_server_getFirstObject_4DA790()
	// (x86 shifts by the count modulo 32.)
	mask := ^(uint32(1) << (uint32(a1) & 31))
	for ; p != nil; p = nox_server_getNextObject_4DA7A0(p) {
		obj := AsObjectP(unsafe.Pointer(p))
		obj.Field36 &= mask
		obj.Field35 &= mask
	}
	return 0
}

//export sub_4E81D0
func sub_4E81D0(a1p *nox_object_t) C.int {
	// Resets the pixie (at 4 of its data).
	res := C.int(memmap.Uint32(0x5D4594, 1567728))
	if res == 0 {
		res = C.int(nox_xxx_getNameId_4E3AA0(C.nox_go_str_pixie_4E81D0()))
		*memmap.PtrUint32(0x5D4594, 1567728) = uint32(res)
	}
	p := unsafe.Pointer(a1p)
	if p == nil || C.int(AsObjectP(p).TypeInd) != res {
		return res
	}
	ud := AsObjectP(p).UpdateData
	(*server.SpellProjectileUpdateData)(ud).Field4 = 0
	return C.int(uintptr(ud))
}

//export sub_4E7540
func sub_4E7540(a1, a2 *nox_object_t) {
	// Sets the player of the unit a1 (at 3604 of the player of the unit a2), with the frame.
	p1, p2 := unsafe.Pointer(a1), unsafe.Pointer(a2)
	if p1 == nil || p2 == nil || AsObjectP(p1).ObjClass&4 == 0 || AsObjectP(p2).ObjClass&4 == 0 || p1 == p2 {
		return
	}
	pi := unitPlayerInfo(p2)
	AsPlayerP(pi).Field3604 = uint32(AsPlayerP(unitPlayerInfo(p1)).PlayerInd)
	(*playerField3608_40)(pi).Field3608 = gameFrame()
	AsPlayerP(pi).Field3600 = 1
}

//export sub_4EB9B0
func sub_4EB9B0(a1, a2 C.int) C.int {
	// Sets the player of the owners of a2 (and its team) in the data of a1, or none.
	ud := (*updateData40)(AsObjectP(intPtr(a1)).UpdateData)
	res := a2
	if a2 != 0 {
		res = C.int(uintptr(unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(a2))))))
		if res != 0 && AsObjectP(intPtr(res)).ObjClass&4 != 0 {
			ud.Field0 = uint32(res)
			ud.Field4 = uint32(AsObjectP(intPtr(res)).TeamVal.ID)
			ud.Field16 = gameFrame()
			return res
		}
	}
	ud.Field0 = 0
	ud.Field4 = 0
	return res
}

// tableHas is whether the table (of 12 bytes, of ids at 0, ending in 0) at off (of 0x587000) has
// the id a1 of a value at 4.
func tableHas(off uintptr, a1 C.int) bool {
	tbl := unsafe.Slice((*tableEntry40)(memmap.PtrOff(0x587000, off)), 1<<16)
	for i := 0; tbl[i].ID != 0; i++ {
		if tbl[i].ID == uint32(a1) && tbl[i].Val != 0 {
			return true
		}
	}
	return false
}

//export sub_4F2530
func sub_4F2530(a1 C.int) C.int {
	return C.int(bool2int(tableHas(207796, a1) && a1 != 0))
}

//export sub_4F24E0
func sub_4F24E0(a1 C.int) C.int {
	if !tableHas(207108, a1) {
		return 0
	}
	return C.int(bool2int(a1 != 0 && a1 != 34 && a1 != 27 && a1 != 9 && a1 != 41))
}

//export sub_4ECC00
func sub_4ECC00(a1 **C.char) C.int {
	// The value of the name *a1 in the table (of names and values) at 205224, or 0.
	if a1 == nil {
		return 0
	}
	type nameVal4ECC00 struct {
		Name *C.char
		Val  C.int
	}
	tbl := unsafe.Slice((*nameVal4ECC00)(memmap.PtrOff(0x587000, 205224)), 1<<16)
	for i := 0; tbl[i].Name != nil; i++ {
		if C.strcmp(*a1, tbl[i].Name) == 0 {
			return tbl[i].Val
		}
	}
	return 0
}

//export sub_4ECBD0
func sub_4ECBD0(a1 C.int) C.int {
	p := intPtr(a1)
	if uint32(AsObjectP(p).ObjClass)&0x10000000 == 0 {
		return 0
	}
	return sub_4ECC00((*initData40)(AsObjectP(p).InitData).Name)
}
