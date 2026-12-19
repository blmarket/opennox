package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the crowns of the kings of the realms, and the toggles of the flags of the teams,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_mapInfoSetKotr_4180D0
func nox_xxx_mapInfoSetKotr_4180D0() C.int {
	// Deletes the objects of the class 0x10000000, clears the crowns (at 76) of the active teams,
	// and sets up the crowns (of the type of "Crown", cached at 527652): it resets their data (at 4
	// of their data at 748), and of the gameplay flag 4 (of the teams), deletes the crowns of no
	// team (and their respawns), and sets the others to their teams (of their ids at 52, if any),
	// marked on the minimaps of all the players; of no flag 4, it deletes the crowns of teams, and
	// marks the others. Whether any crown.
	if memmap.Uint32(0x5D4594, 527652) == 0 {
		*memmap.PtrUint32(0x5D4594, 527652) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Crown")))
	}
	for o := nox_server_getFirstObject_4DA790(); o != nil; {
		next := nox_server_getNextObject_4DA7A0(o)
		if (*[3]uint32)(unsafe.Pointer(o))[2]&0x10000000 != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
		}
		o = next
	}
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		(*[20]uint32)(unsafe.Pointer(t))[19] = 0
	}
	found := false
	for o := nox_server_getFirstObject_4DA790(); o != nil; {
		next := nox_server_getNextObject_4DA7A0(o)
		p := unsafe.Pointer(o)
		if uint32(AsObjectP(p).TypeInd) == memmap.Uint32(0x5D4594, 527652) {
			found = true
			(*[2]uint32)(AsObjectP(p).UpdateData)[1] = 0
			team := uint8(AsObjectP(p).TeamVal.ID)
			if (team != 0) != bool(nox_xxx_CheckGameplayFlags_417DA0(4)) {
				nox_xxx_delayedDeleteObject_4E5CC0(o)
				sub_4EC6A0(C.int(uintptr(p)))
			} else if team == 0 {
				nox_xxx_netMarkMinimapForAll_4174B0(C.int(uintptr(p)), 1)
			} else if t := nox_xxx_getTeamByID_418AB0(int(team)); t != nil {
				(*[20]uint32)(unsafe.Pointer(t))[19] = uint32(uintptr(p))
				nox_xxx_netMarkMinimapForAll_4174B0(C.int(uintptr(p)), 1)
			}
		}
		o = next
	}
	return C.int(bool2int(found))
}

//export nox_xxx_toggleAllTeamFlags_418690
func nox_xxx_toggleAllTeamFlags_418690(a1 C.int) *C.char {
	// Sets on (of a1) or off the flags (the objects at 72) of the active teams. Its result is none.
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		if f := (*nox_object_t)((*[19]unsafe.Pointer)(unsafe.Pointer(t))[18]); f != nil {
			if a1 != 0 {
				nox_xxx_objectSetOn_4E75B0(f)
			} else {
				nox_xxx_objectSetOff_4E7600(f)
			}
		}
	}
	return nil
}
