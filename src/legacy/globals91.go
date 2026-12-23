package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

// Functions that pop and push the actions of the stacks of monsters (their gets up, stops of
// blocks, hunts, idles, and looks at damagers), by the Go code of the server, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

// pushAction pushes the action act of the monster u, as nox_xxx_monsterPushAction_50A260 of the C
// code (of the name of the function, for the debug logs of the actions).
func pushAction(u unsafe.Pointer, act int, from string) unsafe.Pointer {
	return asObjectS((*nox_object_t)(u)).MonsterPushActionImpl(ai.ActionType(act), from, 0).C()
}

// popIfPops pops the action of the monster a1, if it pops them (at 483 of its data). Its result is
// the low byte of the result of the pop, or of a1.
func popIfPops(a1 C.int) C.char {
	if asMonsterUpdate(AsObjectP(intPtr(a1)).UpdateData).Field120_3 != 0 {
		return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(intPtr(a1))))
	}
	return C.char(a1)
}

//export nox_xxx_mobActionGetUp_534A90
func nox_xxx_mobActionGetUp_534A90(a1 C.int) C.char { return popIfPops(a1) }

//export nox_xxx_monsterShieldBlockStop_5320E0
func nox_xxx_monsterShieldBlockStop_5320E0(a1 C.int) C.char { return popIfPops(a1) }

//export sub_532110
func sub_532110(a1 C.int) C.char { return popIfPops(a1) }

//export sub_544D60
func sub_544D60(a1 C.int) C.char { return popIfPops(a1) }

//export sub_5453E0
func sub_5453E0(a1 C.int) C.char {
	// Sets the directions (at 126 and 124) of the monster a1 to the low byte of the first word of
	// its action, and pops it.
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	v := uint16(currentMonsterAction(ud).Args[0]) & 0xFF
	AsObjectP(p).Direction2 = server.Dir16(v)
	AsObjectP(p).Direction1 = server.Dir16(v)
	return C.char(nox_xxx_monsterPopAction_50A160((*nox_object_t)(p)))
}

//export nox_xxx_monsterAction_50A360
func nox_xxx_monsterAction_50A360(a1, a2 C.int) *C.int {
	// Pushes the action a2 of the monster a1, unless it is the one of its top.
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&2 == 0 {
		return nil
	}
	ud := AsObjectP(p).UpdateData
	if C.int(currentMonsterAction(ud).Action) == a2 {
		return nil
	}
	return (*C.int)(pushAction(p, int(a2), "nox_xxx_monsterAction_50A360"))
}

//export nox_xxx_mobActionHunt_5449D0
func nox_xxx_mobActionHunt_5449D0(a1 C.int) *C.int {
	// Pushes the hunt (10) of the monster a1, of its value at 1304 (0.85).
	p := intPtr(a1)
	asMonsterUpdate(AsObjectP(p).UpdateData).Aggression = math.Float32frombits(1062501089)
	res := pushAction(p, 10, "nox_xxx_mobActionHunt_5449D0")
	if res != nil {
		item := (*server.AIStackItem)(res)
		item.Args[0] = 0
		item.Args[2] = (item.Args[2] &^ 0xff) | 0x80
	}
	return (*C.int)(res)
}

// resetAction clears the actions of the monster obj, and pushes the action act, unless of the bit
// 0x8000 of its flags (at 16).
func resetAction(obj *nox_object_t, act int, from string) {
	p := unsafe.Pointer(obj)
	if p == nil || AsObjectP(p).ObjClass&2 == 0 || AsObjectP(p).ObjFlags&0x8000 != 0 {
		return
	}
	nox_xxx_monsterClearActionStack_50A3A0(obj)
	pushAction(p, act, from)
}

//export nox_xxx_unitHunt_5157A0
func nox_xxx_unitHunt_5157A0(obj *nox_object_t) { resetAction(obj, 5, "nox_xxx_unitHunt_5157A0") }

//export nox_xxx_unitIdle_515820
func nox_xxx_unitIdle_515820(obj *nox_object_t) { resetAction(obj, 0, "nox_xxx_unitIdle_515820") }

//export nox_xxx_monsterLookAtDamager_5466B0
func nox_xxx_monsterLookAtDamager_5466B0(a1 C.int) C.int {
	// Pushes the face of the location (25) of the damager (at 528) of the monster a1, if injured.
	p := intPtr(a1)
	if sub_5347A0((*C.nox_object_t)(p)) == 0 {
		return 0
	}
	if v := pushAction(p, 25, "nox_xxx_monsterLookAtDamager_5466B0"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(AsObjectP(p).Pos132.X))
		(*server.AIStackItem)(v).Args[1] = uintptr(math.Float32bits(AsObjectP(p).Pos132.Y))
	}
	return 1
}
