package legacy

import "C"
import "unsafe"

// Functions of the marks of the minimaps of all the players, and the pets of players (of their
// monitors, marks and owners), ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export nox_xxx_netMarkMinimapForAll_4174B0
func nox_xxx_netMarkMinimapForAll_4174B0(a1, a2 C.int) *C.char {
	// Marks the object a1 (of the flags a2) on the minimaps of all the players. Its result is of the
	// end of the list.
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		nox_xxx_netMarkMinimapObject_417190(int(AsPlayerP(unsafe.Pointer(it)).PlayerInd), (*nox_object_t)(intPtr(a1)), uint32(a2))
	}
	return nil
}

//export nox_xxx_netUnmarkMinimapSpec_417470
func nox_xxx_netUnmarkMinimapSpec_417470(a1, a2 C.int) *C.char {
	// Unmarks the object a1 (of the flags a2) on the minimaps of all the players. Its result is of
	// the end of the list.
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		nox_xxx_netUnmarkMinimapObj_417300(int(AsPlayerP(unsafe.Pointer(it)).PlayerInd), (*nox_object_t)(intPtr(a1)), uint32(a2))
	}
	return nil
}

//export nox_xxx_unitBecomePet_4E7B00
func nox_xxx_unitBecomePet_4E7B00(a1, a2 C.int) {
	// Makes the object a2 the pet of the unit a1 (of its player, at 276 of its data): of the flag
	// 0x80 at 12, its monitor, its mark on the minimap of the player, and its owner.
	if a1 == 0 || a2 == 0 {
		return
	}
	p2 := intPtr(a2)
	(*[13]uint8)(p2)[12] = uint8(AsObjectP(p2).ObjSubClass) | 0x80
	ind := AsPlayerP(unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Player)).PlayerInd
	nox_xxx_netMonitorCreature_4D9250(C.int(ind), a2)
	nox_xxx_netMarkMinimapObject_417190(int(ind), (*nox_object_t)(p2), 1)
	nox_xxx_unitSetOwner_4EC290((*nox_object_t)(intPtr(a1)), (*nox_object_t)(p2))
}
