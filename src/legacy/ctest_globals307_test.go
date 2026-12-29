package legacy

import "unsafe"

func ctest_nox_xxx_tile_422C10(a1, a2 int32) int32 {
	return int32(nox_xxx_tile_422C10(int32(a1), int32(a2)))
}

func ctest_set_bitmask_flags_from_plus_separated_names_423930(input *byte, bitmask *uint32, allowed **byte) {
	set_bitmask_flags_from_plus_separated_names_423930(
		(*int8)(unsafe.Pointer(input)),
		(*uint32)(unsafe.Pointer(bitmask)),
		(**int8)(unsafe.Pointer(allowed)),
	)
}

func ctest_sub_425790(a1, a2 unsafe.Pointer) int32 {
	return int32(sub_425790((*int32)(a1), (*uint32)(a2)))
}

func ctest_sub_4257F0(a1, a2 unsafe.Pointer) {
	sub_4257F0((*int32)(a1), (*uint32)(a2))
}

func ctest_nox_common_list_append_4258E0(list, cur unsafe.Pointer) {
	nox_common_list_append_4258E0((*nox_list_item_t)(list), (*nox_list_item_t)(cur))
}

func ctest_list_clear_307(list unsafe.Pointer) {
	nox_common_list_clear_425760((*nox_list_item_t)(list))
}

func ctest_list_next_307(it unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_common_list_getNext_425940((*nox_list_item_t)(it)))
}

func ctest_sub_425CA0(a1, a2 int32) uintptr {
	return uintptr(unsafe.Pointer(sub_425CA0(int32(a1), int32(a2))))
}

func ctest_sub_425F10(pl unsafe.Pointer) {
	sub_425F10((*nox_playerInfo)(pl))
}

func ctest_nox_xxx_net_4263C0() uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_net_4263C0()))
}

func ctest_nox_xxx_comRemoveEntryAll_427680(s *byte) int32 {
	return int32(nox_xxx_comRemoveEntryAll_427680((*int8)(unsafe.Pointer(s))))
}

func ctest_sub_427DF0(pt unsafe.Pointer, seg *int32, dist float32) int32 {
	return int32(sub_427DF0(int32(uintptr(pt)), (*int32)(unsafe.Pointer(seg)), float32(dist)))
}
