package legacy

import "unsafe"

func g346PlayerMakeDefItems(a1 unsafe.Pointer, a2, a3 int32) int8 {
	return int8(nox_xxx_playerMakeDefItems_4EF7D0(int32(uintptr(a1)), int32(a2), int32(a3)))
}

func g346UnitInitPlayer(a1 unsafe.Pointer) int8 {
	return int8(nox_xxx_unitInitPlayer_4EFE80((*nox_object_t)(a1)))
}

func g346Sub4EFF10(a1 unsafe.Pointer) int32 {
	return int32(sub_4EFF10(int32(uintptr(a1))))
}

func g346ActivateMarker(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_server_rewardgen_activateMarker_4F0720(int32(uintptr(a1)), uint32(a2)))
}

func g346RewardSpellBook(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_rewardSpellBook_4F09F0(int32(uintptr(a1)), uint32(a2)))
}

func g346PickRandomSlots(a1 uint32) int32 {
	return int32(nox_server_rewardGen_pickRandomSlots_4F0B60(uint32(a1)))
}

func g346RewardFieldGuide(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_rewardFieldGuide_4F0D20(int32(uintptr(a1)), uint32(a2)))
}
