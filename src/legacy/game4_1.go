package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

// Functions of GAME4_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_509FF0
func sub_509FF0(a1 C.int) C.int {
	type objSlotGame41 struct {
		Obj uint32
	}
	slot := (*objSlotGame41)(intPtr(a1))
	if AsObjectP(u32Ptr(slot.Obj)).ObjFlags&0x20 != 0 {
		slot.Obj = 0
	}
	return a1
}

//export nox_xxx_monsterActionIsCondition_50A010
func nox_xxx_monsterActionIsCondition_50A010(a1 C.int) C.int {
	return C.int(bool2int(a1 > 39))
}

//export nox_xxx_mobActionGet_50A020
func nox_xxx_mobActionGet_50A020(a1 C.int) C.int {
	return C.int(monsterAction(a1))
}

//export nox_xxx_monsterIsActionScheduled_50A090
func nox_xxx_monsterIsActionScheduled_50A090(a1, a2 C.int) C.int {
	// Whether an action below the current one in the stack is a2.
	ud := AsObjectP(intPtr(a1)).UpdateData
	for i := int(int8(uint8(asMonsterUpdate(ud).AIStackInd))) - 1; i >= 0; i-- {
		if asMonsterUpdate(ud).AIStack[i].Action == uint32(a2) {
			return 1
		}
	}
	return 0
}

//export sub_511CB0
func sub_511CB0(a1 *C.uint32_t, a2 C.int) C.int {
	// The same as sub_4ECDE0.
	return sub_4ECDE0(a1, a2)
}

//export sub_511CE0
func sub_511CE0(a1 *C.uint32_t, a2 C.int) C.int {
	// The same as sub_4ECE10.
	return sub_4ECE10(a1, a2)
}

//export sub_515C80
func sub_515C80(a1 C.int, a2 *C.uint8_t) C.int {
	p := intPtr(a1)
	if p == nil || uint8(AsObjectP(p).ObjClass)&2 == 0 {
		return a1
	}
	ud := AsObjectP(p).UpdateData
	*(*uint8)(unsafe.Pointer(&asMonsterUpdate(ud).Field333)) = uint8(*a2)
	return C.int(uintptr(ud))
}

//export sub_51D300
func sub_51D300(a1, a2 C.int, a3 C.char) C.int {
	// Adds (a2, a3) to the list of up to 31 at 92, unless it is there. The byte of an entry is
	// compared with a3 as in C: unsigned with signed.
	wp := asWaypoint(intPtr(a1))
	n := int(wp.PointsCnt)
	if n >= 31 || a1 == a2 {
		return 0
	}
	for i := 0; i < n; i++ {
		if uint32(uintptr(unsafe.Pointer(wp.Points[i].Waypoint))) == uint32(a2) && C.int(wp.Points[i].Ind) == C.int(a3) {
			return 0
		}
	}
	wp.Points[n].Waypoint = asWaypoint(intPtr(a2))
	c := wp.PointsCnt
	wp.PointsCnt = c + 1
	wp.Points[int(c)].Ind = uint8(a3)
	return 1
}
