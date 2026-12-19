package legacy

/*
#include "defs.h"
extern void* nox_alloc_magicEnt_1569668;
extern uint32_t dword_5d4594_1569672;
extern uint32_t dword_5d4594_2386836;
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the teams of the fewest players, the removes of the members of the teams (of the
// units of the players), the resets of the spells and of the imaginary casters, and the moves of
// the scripts to the waypoints (of the monsters and the movers), ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_4189D0
func sub_4189D0() *C.char {
	// The first of the active teams of the fewest players (of less than 32, of the low bytes of
	// their counts), or none.
	var v0 *nox_team_t
	v1 := uint8(32)
	for i := nox_server_teamFirst_418B10(); i != nil; i = nox_server_teamNext_418B60(i) {
		if v3 := uint8(sub_418BC0(C.int(uintptr(unsafe.Pointer(i))))); v3 < v1 {
			v1 = v3
			v0 = i
		}
	}
	return (*C.char)(unsafe.Pointer(v0))
}

//export sub_418E40
func sub_418E40(a1p, a2p unsafe.Pointer) *C.uint32_t {
	// Removes the member a2p (of its next at 0) from the list of the members of the team a1p (at
	// 44), and clears it (and its id at 4). Of a member of a unit of a player (at 48), it sends 54
	// to the player, updates the bits of the player of the objects, and marks the unit, and the
	// monsters and players (of the classes 2 and 4) of its inventory (at 516, of the nexts at
	// 512). Its result is the unit; a1p of no a1p or a2p; else none (of no member in the list).
	if a1p == nil || a2p == nil {
		return (*C.uint32_t)(a1p)
	}
	a2 := uint32(uintptr(a2p))
	if (*[12]uint32)(a1p)[11] == a2 {
		(*[12]uint32)(a1p)[11] = *(*uint32)(a2p)
	} else {
		result := (*C.uint32_t)(intPtr(nox_xxx_teamCheckSmth_418C60(C.int(uintptr(a1p)))))
		if result == nil {
			return nil
		}
		for uint32(*result) != a2 {
			result = sub_418C70(result)
			if result == nil {
				return nil
			}
		}
		*result = C.uint32_t(*(*uint32)(a2p))
	}
	*(*uint32)(a2p) = 0
	(*[5]uint8)(a2p)[4] = 0
	v3 := nox_xxx_getFirstPlayerUnit_4DA7C0()
	if v3 == nil {
		return nil
	}
	for unsafe.Pointer(&AsObjectP(unsafe.Pointer(v3)).TeamVal) != a2p {
		v3 = nox_xxx_getNextPlayerUnit_4DA7F0(v3)
		if v3 == nil {
			return nil
		}
	}
	p := unsafe.Pointer(v3)
	v4 := AsObjectP(p).UpdateData
	sub_4D97E0(C.int(asPlayerUpdate(v4).Player.PlayerInd))
	sub_4E8110(C.int(asPlayerUpdate(v4).Player.PlayerInd))
	nox_xxx_monsterMarkUpdate_4E8020(v3)
	for i := unsafe.Pointer(AsObjectP(p).Field129); i != nil; i = unsafe.Pointer(AsObjectP(i).Field128) {
		if uint8(AsObjectP(i).ObjClass)&6 != 0 {
			nox_xxx_monsterMarkUpdate_4E8020((*nox_object_t)(i))
		}
	}
	return (*C.uint32_t)(p)
}

//export nox_xxx_Fn_4FCAC0
func nox_xxx_Fn_4FCAC0(a1, a2 C.int) C.int {
	// Frees the duration spells (all of them for no a1, else the ones of no targets of players),
	// and the magic entities (and their list at 1569672), and clears the fields of the data of the
	// units of the players from 188 to 216; then sets the imaginary caster, for a2. Its result is 0
	// of a fail of the set, else 1.
	sub_4FE8A0(int(a1))
	nox_alloc_class_free_all((*C.nox_alloc_class)(C.nox_alloc_magicEnt_1569668))
	C.dword_5d4594_1569672 = 0
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		v3 := AsObjectP(unsafe.Pointer(u)).UpdateData
		(*[189]uint8)(v3)[188] = 0
		(*[55]uint32)(v3)[54] = 0
		(*[55]uint32)(v3)[48] = 0
		(*[55]uint32)(v3)[49] = 0
		(*[55]uint32)(v3)[50] = 0
		(*[55]uint32)(v3)[51] = 0
		(*[55]uint32)(v3)[52] = 0
		(*[213]uint8)(v3)[212] = 0
	}
	if a2 != 0 && nox_setImaginaryCaster() == 0 {
		return 0
	}
	return 1
}

//export nox_server_scriptMoveTo_5123C0
func nox_server_scriptMoveTo_5123C0(a1, a2 C.int) *C.int {
	// Moves the object a1 (not dead: of no bit 0x8000 of its flags at 16) to the waypoint a2: a
	// monster (of the class 2) gets a clear stack and the wait of 8 (32), the roam (10) of the
	// waypoint (of its flag at 476, of the place at 1332 of its data) and the move (8) to its
	// position (at 8); a mover (of the type at 2386836, of the 16 bits at 4) goes to it, else the
	// movers of its extent (at 32 of their data, of the extent of a1 at 40) go to it. Its result
	// is the flags of a dead a1, the move of the monster, the result of the go of the mover a1,
	// or none.
	p, wp := intPtr(a1), intPtr(a2)
	flags := uint32(AsObjectP(p).ObjFlags)
	if int8(uint8(flags>>8)) < 0 {
		return (*C.int)(intPtr(C.int(flags)))
	}
	if uint8(AsObjectP(p).ObjClass)&2 != 0 {
		v3 := AsObjectP(p).UpdateData
		nox_xxx_monsterClearActionStack_50A3A0((*nox_object_t)(p))
		if v := pushAction(p, 32, "nox_server_scriptMoveTo_5123C0"); v != nil {
			(*server.AIStackItem)(v).Args[0] = uintptr(8)
		}
		if asWaypoint(wp).PointsCnt != 0 {
			if v := pushAction(p, 10, "nox_server_scriptMoveTo_5123C0"); v != nil {
				(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
				(*[13]uint8)(v)[12] = uint8(asMonsterUpdate(v3).Field333)
			}
		}
		res := pushAction(p, 8, "nox_server_scriptMoveTo_5123C0")
		if res != nil {
			(*server.AIStackItem)(res).Args[0] = uintptr(math.Float32bits(asWaypoint(wp).PosVec.X))
			(*server.AIStackItem)(res).Args[1] = uintptr(math.Float32bits(asWaypoint(wp).PosVec.Y))
			(*server.AIStackItem)(res).Args[2] = uintptr(0)
		}
		return (*C.int)(res)
	}
	if uint32(AsObjectP(p).TypeInd) == uint32(C.dword_5d4594_2386836) {
		return (*C.int)(intPtr(nox_xxx_moverGoTo_5124C0((*C.uint32_t)(p), (*C.uint32_t)(wp))))
	}
	for i := nox_server_getFirstObject_4DA790(); i != nil; i = nox_server_getNextObject_4DA7A0(i) {
		ip := unsafe.Pointer(i)
		if uint32(AsObjectP(ip).TypeInd) == uint32(C.dword_5d4594_2386836) && (*[9]uint32)(AsObjectP(ip).UpdateData)[8] == AsObjectP(p).Extent {
			nox_xxx_moverGoTo_5124C0((*C.uint32_t)(ip), (*C.uint32_t)(wp))
		}
	}
	return nil
}
