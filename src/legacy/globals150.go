package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

// Functions of the updates of the burns of the black powders and the fragments of the death balls,
// and the removes of the monitors of the monsters, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_updateBlackPowderBurn_53CCB0
func nox_xxx_updateBlackPowderBurn_53CCB0(a1 C.int) {
	// Burns the black powder a1 (of its created frame at 128): its frame (at 136) of 3 frames
	// later, of the damage around then, and its delete after 2 seconds.
	p := intPtr(a1)
	v1, v2 := AsObjectP(p).Field34, AsObjectP(p).Field32
	if v1 == v2 {
		AsObjectP(p).Field34 = gameFrame() + 3
	} else if v1 == gameFrame() {
		nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p).PosVec)), 15, 15, 1, 1, (*nox_object_t)(p), nil)
	} else if gameFrame()-v2 >= 2*gameFPS() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	}
}

//export nox_xxx_updateDeathBallFragment_53D220
func nox_xxx_updateDeathBallFragment_53D220(a1 C.int) {
	// Damages around the fragment a1 after 10 frames (of its created frame at 128), and deletes it
	// after 2 seconds.
	p := intPtr(a1)
	v1 := int32(gameFrame() - AsObjectP(p).Field32)
	if v1 > 10 {
		nox_xxx_mapDamageUnitsAround_4E25B0((*C.float)(unsafe.Pointer(&AsObjectP(p).PosVec)), 25, 0, 20, 2, (*nox_object_t)(p), nil)
	}
	if uint32(v1) > 2*gameFPS() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p))
	}
}

//export nox_xxx_monsterRemoveMonitors_4E7B60
func nox_xxx_monsterRemoveMonitors_4E7B60(a1p, a2p *nox_object_t) {
	// Removes the monitor of the monster a2p (of the flag 0x80 at 12) by the player of the unit a1p:
	// of its report, its mark of the minimap, and its owner. (The C code reads the data of the unit
	// before its check.)
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	ud := AsObjectP(a1).UpdateData
	if a1 == nil || a2 == nil {
		return
	}
	(*[13]uint8)(a2)[12] = (*[13]uint8)(a2)[12] & 0x7F
	ind := asPlayerUpdate(ud).Player.PlayerInd
	nox_xxx_netSendUnMonitorCrea_4D92A0(C.int(ind), (*C.uint32_t)(a2))
	nox_xxx_netUnmarkMinimapObj_417300(int(ind), a2p, 1)
	nox_xxx_unitClearOwner_4EC300(a2p)
}
