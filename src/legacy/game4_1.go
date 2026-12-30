package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions of GAME4_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_509FF0(a1 int32) int32 {
	type objSlotGame41 struct {
		Obj uint32
	}
	slot := (*objSlotGame41)(intPtr(a1))
	if AsObjectP(u32Ptr(slot.Obj)).ObjFlags&0x20 != 0 {
		slot.Obj = 0
	}
	return a1
}

func nox_xxx_monsterActionIsCondition_50A010(a1 int32) int32 {
	return bool2Cint(a1 > 39)
}

func nox_xxx_mobActionGet_50A020(a1 *server.Object) int32 {
	return int32(monsterAction(a1))
}

func nox_xxx_monsterIsActionScheduled_50A090(a1 *server.Object, a2 int32) int32 {
	// Whether an action below the current one in the stack is a2.
	ud := a1.UpdateData
	for i := int(int8(uint8(asMonsterUpdate(ud).AIStackInd))) - 1; i >= 0; i-- {
		if asMonsterUpdate(ud).AIStack[i].Action == uint32(a2) {
			return 1
		}
	}
	return 0
}

func sub_511CB0(a1 *legacyChain, a2 int32) int32 {
	// The same as sub_4ECDE0.
	return sub_4ECDE0(a1, a2)
}

func sub_511CE0(a1 *legacyChain, a2 int32) int32 {
	// The same as sub_4ECE10.
	return sub_4ECE10(a1, a2)
}

func sub_515C80(a1 int32, a2 *uint8) int32 {
	p := intPtr(a1)
	if p == nil || uint8(AsObjectP(p).ObjClass)&2 == 0 {
		return a1
	}
	ud := AsObjectP(p).UpdateData
	*(*uint8)(unsafe.Pointer(&asMonsterUpdate(ud).Field333)) = uint8(*a2)
	return int32(uintptr(ud))
}

func sub_51D300(a1, a2 int32, a3 int8) int32 {
	// Adds (a2, a3) to the list of up to 31 at 92, unless it is there. The byte of an entry is
	// compared with a3 as in C: unsigned with signed.
	wp := asWaypoint(intPtr(a1))
	n := int(wp.PointsCnt)
	if n >= 31 || a1 == a2 {
		return 0
	}
	for i := 0; i < n; i++ {
		if uint32(uintptr(unsafe.Pointer(wp.Points[i].Waypoint))) == uint32(a2) && int32(wp.Points[i].Ind) == int32(a3) {
			return 0
		}
	}
	wp.Points[n].Waypoint = asWaypoint(intPtr(a2))
	c := wp.PointsCnt
	wp.PointsCnt = c + 1
	wp.Points[int(c)].Ind = uint8(a3)
	return 1
}
