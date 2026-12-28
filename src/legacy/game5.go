package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of GAME5.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_545790(a1 int32) int64 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	monsterWaypoints(ud)[0] = 0
	asMonsterUpdate(ud).Field91 = 0
	return int64(uint32(uintptr(ud)))
}

func sub_5457C0(a1 int32) int32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	currentMonsterAction(ud).Args[0] = uintptr(0)
	return int32(uintptr(ud))
}

func sub_545B00(a1, a2 int32) {
	// Puts a2 in the next of the 16 entries at 300, and clears the others with it.
	p := intPtr(a1)
	ud := asMonsterUpdate(p)
	v := int32(ud.Field91) + 1
	ud.Field91 = uint32(v)
	if v >= 16 {
		ud.Field91 = 0
	}
	wp := monsterWaypoints(p)
	wp[ud.Field91] = uint32(a2)
	for i := 0; i < 16; i++ {
		if wp[i] == uint32(a2) && uint32(i) != ud.Field91 {
			wp[i] = 0
		}
	}
}

func sub_5485B0(a1, a2 int32) int32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	code := AsObjectP(intPtr(a2)).NetCode
	n := int(asMonsterUpdate(ud).Field543_0)
	// Native callers can supply an extended list beyond the eight inline slots.
	codes := unsafe.Slice(&asMonsterUpdate(ud).Field535[0], n)
	for i := 0; i < n; i++ {
		if codes[i] == code {
			return 1
		}
	}
	return 0
}

func nox_xxx_strikeBomber_549BB0() int32 { return 1 }

func nox_xxx_createTrigger_54CA60(a1 int32) *uint8 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	(*server.TriggerUpdateData)(ud).Colors = [6]byte{90, 90, 90, 10, 10, 10}
	return (*uint8)(ud)
}

func nox_xxx_createMonsterGen_54CA90(a1 int32) *uint32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	mg := (*monsterGeneratorUpdateData)(ud)
	mg.Flags = 2
	mg.Monsters[3][1] = -1
	mg.Monsters[3][3] = -1
	mg.Monsters[4][3] = -1
	mg.Monsters[4][1] = -1
	return (*uint32)(ud)
}

func nox_xxx_createRewardMarker_54CAC0(a1 int32) *uint32 {
	init := AsObjectP(intPtr(a1)).InitData
	rm := (*rewardMarkerInit)(init)
	rm.Field0 = 255
	rm.Field212 = 0
	return (*uint32)(init)
}
