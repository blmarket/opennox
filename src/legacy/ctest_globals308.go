package legacy

/*
#include "GAME3_2.h"
#include "common__system__team.h"
extern nox_list_item_t nox_common_maplist;
extern uint32_t dword_5d4594_1523024;
extern void nox_common_list_clear_425760(nox_list_item_t* a1);
extern nox_list_item_t* nox_common_list_getFirstSafe_425890(nox_list_item_t* a1);
extern nox_list_item_t* nox_common_list_getNextSafe_4258A0(nox_list_item_t* a1);
extern void nox_common_maplist_add_4D0760(nox_map_list_item* map);
*/
import "C"
import "unsafe"

func ctest308_get_1523024() uint32  { return uint32(C.dword_5d4594_1523024) }
func ctest308_set_1523024(v uint32) { C.dword_5d4594_1523024 = C.uint32_t(v) }

func ctest308_maplist_ptr() unsafe.Pointer {
	return unsafe.Pointer(&C.nox_common_maplist)
}

func ctest308_maplist_clear() {
	C.nox_common_list_clear_425760(&C.nox_common_maplist)
}

func ctest308_maplist_first() unsafe.Pointer {
	return unsafe.Pointer(C.nox_common_list_getFirstSafe_425890(&C.nox_common_maplist))
}

func ctest308_maplist_next(it unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_common_list_getNextSafe_4258A0((*C.nox_list_item_t)(it)))
}

func ctest_nox_xxx_updDrawColorlight_4CE390(a1 *uint32, a2 uintptr) int32 {
	return int32(C.nox_xxx_updDrawColorlight_4CE390((*C.uint32_t)(unsafe.Pointer(a1)), C.int(a2)))
}

func ctest_nox_xxx_colorLightAlterB0ArrayColor_4CE440(a1 uintptr) {
	C.nox_xxx_colorLightAlterB0ArrayColor_4CE440(C.int(a1))
}

func ctest_nox_xxx_colorLightAlterIntensity_4CE610(a1 uintptr) {
	C.nox_xxx_colorLightAlterIntensity_4CE610(C.int(a1))
}

func ctest_nox_xxx_colorLightAlterRadius_4CE760(a1 uintptr) int32 {
	return int32(C.nox_xxx_colorLightAlterRadius_4CE760(C.int(a1)))
}

func ctest_sub_4CE8C0(a1 uintptr) {
	C.sub_4CE8C0(C.int(a1))
}

func ctest_sub_4CE960(a1 uintptr) {
	C.sub_4CE960(C.int(a1))
}

func ctest_sub_4CF060(a1 int32, a2 uint32, a3 *int32, a4 int32) int32 {
	return int32(C.sub_4CF060(C.int(a1), C.uint(a2), (*C.int)(unsafe.Pointer(a3)), C.int(a4)))
}

func ctest_nox_xxx_interesting_xfer_4D0010(a1 *uint32, a2 int32) int32 {
	return int32(C.nox_xxx_interesting_xfer_4D0010((*C.uint32_t)(unsafe.Pointer(a1)), C.int(a2)))
}

func ctest_sub_4D0550(a1 *byte) int32 {
	return int32(C.sub_4D0550((*C.char)(unsafe.Pointer(a1))))
}

func ctest_sub_4D0670(a1 *byte) int32 {
	return int32(C.sub_4D0670((*C.char)(unsafe.Pointer(a1))))
}

func ctest_nox_common_maplist_add_4D0760(m unsafe.Pointer) {
	C.nox_common_maplist_add_4D0760((*C.nox_map_list_item)(m))
}

func ctest_nox_xxx_mapSelectFirst_4D0E00() int32 {
	return int32(C.nox_xxx_mapSelectFirst_4D0E00())
}

func ctest_sub_4D1210(a1 int32) {
	C.sub_4D1210(C.int(a1))
}
