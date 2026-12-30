package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

// Functions that call functions ported before them (of GAME4_3.c, GAME5.c, GAME5_2.c and
// client__gui__window.c), ported to Go. They keep their C names and signatures, for the C code
// that calls them.

func sub_531E90(a1 int32) int32 {
	ud := AsObjectP(intPtr(a1)).UpdateData
	asMonsterUpdate(ud).StatusFlags = object.MonsterStatus(uint32(asMonsterUpdate(ud).StatusFlags) &^ 0x100)
	return sub_534780((*server.Object)(intPtr(a1)))
}

func sub_544740(a1 *server.Object) int32 { return sub_534750(a1) }

func sub_544750(a1 *server.Object) int32 { return sub_534780(a1) }

func nox_xxx_mobActionReturnToHome_544920(a1 *server.Object) int32 {
	return sub_534750(a1)
}

func sub_544930(a1 *server.Object) int32 { return sub_534780(a1) }

func sub_544940(a1 *server.Object) int32 { return sub_534780(a1) }

func nox_xxx_monsterCanCast2_5455B0(a1 int32) int32 {
	return bool2Cint(uint8(asMonsterUpdate(AsObjectP(intPtr(a1)).UpdateData).StatusFlags)&0x20 != 0 &&
		nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(intPtr(a1)), 29) != 0)
}

func sub_5456B0(a1 *server.Object) int32 { return sub_534750(a1) }

func sub_5456C0(a1 *server.Object) int32 { return sub_534780(a1) }

func sub_545B60(a1 int32, a2 uint8) int32 {
	// The last of the 16 waypoints of the ring at 300 (before the one at 364) with the flag
	// a2, or 0.
	p := intPtr(a1)
	ud := asMonsterUpdate(p)
	for i := int32(1); i < 16; i++ {
		k := int32(ud.Field91) - i
		if k < 0 {
			k += 16
		}
		if wp := int32(monsterWaypoints((*server.MonsterUpdateData)(p))[k]); wp != 0 && sub_547EE0((*nox_waypoint_t)(intPtr(wp)), a2) != 0 {
			return int32(monsterWaypoints((*server.MonsterUpdateData)(p))[k])
		}
	}
	return 0
}

func sub_546410(a1 *server.Object) int32 { return sub_534780(a1) }

func sub_546420(a1 *server.Object) int32 { return sub_534780(a1) }

func sub_547EE0(a1 *nox_waypoint_t, a2 uint8) int32 {
	wp := a1
	return bool2Cint(wp != nil && wp.flags&1 != 0 && sub_579EE0(wp, a2) != 0)
}

func nox_xxx_createFnObelisk_54CA10(a1 int32) int32 {
	*(*uint32)(AsObjectP(intPtr(a1)).UpdateData) = 50
	nullsub_35(uint32(a1), 1117782016)
	nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(intPtr(a1)))
	return 0
}

func nox_xxx_protectionStringCRCLen_56FAE0(a1 *int32, a2 uint32) int32 {
	if a1 == nil {
		return 0
	}
	return nox_xxx_protectionStringCRC_56FAC0(a1, a2)
}

func nox_xxx_wnd_46ABB0(win *nox_window, a2 int32) int32 {
	// Sets or clears the flag 8 of the window and of its children.
	if win == nil {
		return -2
	}
	if a2 != 0 {
		win.flags |= 8
	} else {
		win.flags &^= 8
	}
	for c := win.field_100; c != nil; c = c.prev {
		nox_xxx_wnd_46ABB0(c, a2)
	}
	return 0
}
