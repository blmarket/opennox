package legacy

/*
#include "GAME1_1.h"
#include "common__system__team.h"
extern void nox_common_list_clear_425760(nox_list_item_t* a1);
extern nox_list_item_t* nox_common_list_getNext_425940(nox_list_item_t* a1);
*/
import "C"
import "unsafe"

func ctest_nox_xxx_tile_422C10(a1, a2 int32) int32 {
	return int32(C.nox_xxx_tile_422C10(C.int(a1), C.int(a2)))
}

func ctest_set_bitmask_flags_from_plus_separated_names_423930(input *byte, bitmask *uint32, allowed **byte) {
	C.set_bitmask_flags_from_plus_separated_names_423930(
		(*C.char)(unsafe.Pointer(input)),
		(*C.uint32_t)(unsafe.Pointer(bitmask)),
		(**C.char)(unsafe.Pointer(allowed)),
	)
}

func ctest_sub_425790(a1, a2 unsafe.Pointer) int32 {
	return int32(C.sub_425790((*C.int)(a1), (*C.uint32_t)(a2)))
}

func ctest_sub_4257F0(a1, a2 unsafe.Pointer) {
	C.sub_4257F0((*C.int)(a1), (*C.uint32_t)(a2))
}

func ctest_nox_common_list_append_4258E0(list, cur unsafe.Pointer) {
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(list), (*C.nox_list_item_t)(cur))
}

func ctest_list_clear_307(list unsafe.Pointer) {
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(list))
}

func ctest_list_next_307(it unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_common_list_getNext_425940((*C.nox_list_item_t)(it)))
}

func ctest_sub_425CA0(a1, a2 int32) uintptr {
	return uintptr(unsafe.Pointer(C.sub_425CA0(C.int(a1), C.int(a2))))
}

func ctest_sub_425F10(pl unsafe.Pointer) {
	C.sub_425F10((*C.nox_playerInfo)(pl))
}

func ctest_nox_xxx_net_4263C0() uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_net_4263C0()))
}

func ctest_nox_xxx_comRemoveEntryAll_427680(s *byte) int32 {
	return int32(C.nox_xxx_comRemoveEntryAll_427680((*C.char)(unsafe.Pointer(s))))
}

func ctest_sub_427DF0(pt unsafe.Pointer, seg *int32, dist float32) int32 {
	return int32(C.sub_427DF0(C.int(uintptr(pt)), (*C.int)(unsafe.Pointer(seg)), C.float(dist)))
}
