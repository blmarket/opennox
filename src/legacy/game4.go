package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of GAME4.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func nox_xxx_equipedItemByCode_4F7920(a1, a2 int32) int32 {
	for it := unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		if AsObjectP(it).NetCode == uint32(a2) {
			return int32(uintptr(it))
		}
	}
	return 0
}

func nox_xxx_weaponGetStaminaByType_4F7E80(a1 int32) int32 {
	switch {
	case a1&0x200 != 0:
		return 70
	case a1&0x4000 != 0:
		return 100
	case a1&0x800 != 0:
		return 50
	case a1&0x100 != 0:
		return 45
	case a1&0x1000 != 0:
		return 75
	case a1&0x2000 != 0:
		return 100
	case a1&0x7FF8000 != 0:
		return 45
	case a1&0x400 != 0:
		return 75
	}
	return 10
}

func sub_4F9A80(a1 *nox_object_t) int32 {
	ud := AsObjectP(unsafe.Pointer(a1)).UpdateData
	player := asPlayerUpdate(ud)
	return bool2Cint(unsafe.Slice(&player.Waypoints[0], int(player.WaypointIndex)+1)[player.WaypointIndex] != nil)
}

func nox_xxx_unitGetStrength_4F9FD0(a1 int32) int32 {
	p := intPtr(a1)
	if p == nil {
		return 0
	}
	flags := uint32(AsObjectP(p).ObjClass)
	if flags&4 != 0 {
		return int32(unitPlayerInfo(p).Info().Field2239())
	}
	if flags&2 == 0 {
		return 0
	}
	if uint8(AsObjectP(p).ObjSubClass)&0x10 != 0 {
		return int32(uint8(asMonsterUpdate(AsObjectP(p).UpdateData).Field331))
	}
	return 30
}

func nox_xxx_playerGetGold_4FA6B0(a1 int32) int32 {
	return int32(unitPlayerInfo(intPtr(a1)).GoldVal)
}

func nox_object_getGold_4FA6D0(a1 *nox_object_t) int32 {
	p := unsafe.Pointer(a1)
	if p == nil || AsObjectP(p).ObjClass&4 == 0 {
		return 0
	}
	return int32(unitPlayerInfo(p).GoldVal)
}

// nox_xxx_mobMorphFromPlayer_4FAAC0 morphs a player unit into a monster unit (class flag 4 -> 2),
// switching its UpdateData to PlayerUpdateData.Bot and setting subclass 16.
func nox_xxx_mobMorphFromPlayer_4FAAC0(a1 *uint32) int8 {
	obj := (*server.Object)(unsafe.Pointer(a1))
	if obj.ObjClass&4 != 0 {
		obj.UpdateData = unsafe.Pointer((*server.PlayerUpdateData)(obj.UpdateData).Bot)
		obj.ObjClass = obj.ObjClass&^4 | 2
		obj.ObjSubClass = 16
	}
	return int8(int8(obj.ObjClass))
}

func nox_xxx_mobMorphToPlayer_4FAAF0(a1 *uint32) int8 {
	obj := (*server.Object)(unsafe.Pointer(a1))
	if obj.ObjClass&2 != 0 {
		obj.UpdateData = unsafe.Pointer((*server.MonsterUpdateData)(obj.UpdateData).BotPlayer)
		obj.ObjClass = obj.ObjClass&^2 | 4
		obj.ObjSubClass = 0
	}
	return int8(int8(obj.ObjClass))
}

func nox_xxx_monsterActionToPlrState_4FABC0(a1 int32) int8 {
	obj := (*server.Object)(intPtr(a1))
	bot := (*server.PlayerUpdateData)(obj.UpdateData).Bot
	var action uint32
	switch i := bot.AIStackInd; {
	case i == -2:
		// Legacy index -2 aliases the word at byte 504.
		action = bot.Field126
	case i < 0 || int(i) >= len(bot.AIStack):
		return 13
	default:
		action = bot.AIStack[i].Action
	}
	switch action {
	case 7, 8, 0xA, 0xD, 0x1D:
		if bot.StatusFlags&0x4000 != 0 {
			return 5
		}
		return 0
	case 9:
		return 0
	case 0x10, 0x11:
		return 1
	case 0x12, 0x13, 0x14:
		return 2
	case 0x15, 0x17:
		return 16
	case 0x16:
		return 17
	case 0x18:
		return 5
	case 0x1E:
		return 3
	case 0x1F:
		return 4
	}
	return 13
}

func nox_xxx_testUnitBuffs_4FF350(unit *nox_object_t, buff int8) int32 {
	if unit == nil || buff < 0 || buff >= 32 {
		return 0
	}
	return bool2Cint((uint32(1)<<buff)&uint32(unit.buffs) != 0)
}

func nox_xxx_unitGetBuffTimer_4FF550(unit *nox_object_t, buff int32) int32 {
	if unit == nil || buff < 0 || buff >= 32 {
		return 0
	}
	return int32(unit.buffs_dur[buff])
}

func nox_xxx_buffGetPower_4FF570(unit *nox_object_t, buff int32) int8 {
	if unit == nil || buff < 0 || buff >= 32 {
		return 0
	}
	return int8(int8(unit.buffs_power[buff]))
}

func sub_5049E0(a1 int32) int32 {
	if a1 == 0 {
		return 0
	}
	type nextLink4Game4 struct {
		_    [4]byte
		Next uint32
	}
	return int32((*nextLink4Game4)(intPtr(a1)).Next)
}
