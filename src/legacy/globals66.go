package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that check the teams of objects, delete the expired objects, clear lists, copy names
// (of the server), and set the statuses of chests, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func sub_4F7CE0(a1 *server.Object, a2 int32) int32 {
	// Whether the object a1 is of the flag 0x1000000, and of the team a2 (of none, or of a1 of no
	// team).
	obj := a1
	if obj.ObjFlags&0x1000000 == 0 {
		return 0
	}
	team := unsafe.Pointer(&obj.TeamVal)
	return bool2Cint(a2 == 0 || nox_xxx_servObjectHasTeam_419130((*server.ObjectTeam)(team)) == 0 ||
		nox_xxx_teamCompare2_419180(team, uint8(a2)) != 0)
}

func sub_41FA50(a1 *int8) {
	if a1 != nil {
		cStrcpy((*int8)(memmap.PtrOff(0x5D4594, 534756)), a1)
	}
}

func nox_xxx_updateOneSecondDie_53CB60(a1 int32) {
	if gameFrame()-AsObjectP(intPtr(a1)).Field32 >= gameFPS() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
	}
}

func nox_xxx_updateSelfDestruct_53CC90(a1 int32) {
	if gameFrame()-AsObjectP(intPtr(a1)).Field32 > 2 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
	}
}

func nox_xxx_updateExpire_53DB00(a1 int32) {
	if AsObjectP(intPtr(a1)).Field32 > gameFrame() || AsObjectP(intPtr(a1)).Field34 < gameFrame() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(a1)))
	}
}

func sub_40A740() int32 {
	// Whether the game is of the flag 128, and its settings of the flag 0x80 at 53.
	v0 := unsafe.Pointer(sub_4165B0())
	return bool2Cint(nox_common_gameFlags_check_40A5C0(128) && (*server.Settings2)(v0).Field52&0x8000 != 0)
}

func sub_4259C0() {
	if memmap.Uint32(0x5D4594, 599472) == 0 {
		nox_common_list_clear_425760((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 599460)))
		*memmap.PtrUint32(0x5D4594, 599472) = 1
	}
}

func sub_4D11A0() {
	if memmap.Uint32(0x5D4594, 1548504) == 0 {
		nox_common_list_clear_425760((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1548492)))
		*memmap.PtrUint32(0x5D4594, 1548504) = 1
	}
}

func nox_xxx_copyServerIPAndPort_431790(a1 *int8) *int8 {
	if a1 == nil {
		return nil
	}
	return cStrncpy((*int8)(memmap.PtrOff(0x5D4594, 806060)), a1, 23)
}

func nox_xxx_initChest_4F0400(a1 int32) *int32 {
	if uint8(AsObjectP(intPtr(a1)).Field5)&0xE == 0 {
		nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(intPtr(a1)), 2)
	}
	return (*int32)(intPtr(a1))
}

func nox_xxx_breakInit_4F0570(a1 int32) *int32 {
	if uint8(AsObjectP(intPtr(a1)).Field5)&0xE == 0 {
		nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(intPtr(a1)), 2)
	}
	return (*int32)(intPtr(a1))
}

func sub_48D7B0() *int32 {
	// Walks the list at 1197340, to its end.
	p := nox_common_list_getFirstSafe_425890((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1197340)))
	for p != nil {
		p = nox_common_list_getNextSafe_4258A0(p)
	}
	return nil
}
