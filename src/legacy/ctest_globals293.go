package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func ctest_sub_495BB0(dr, vp unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_495BB0((*nox_drawable)(dr), (*nox_draw_viewport_t)(vp)))
}
func ctest_sub_495500(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_495500((*int32)(a1)))
}
func ctest_nox_xxx_fxDrawTurnUndead_499880(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_fxDrawTurnUndead_499880((*int16)(a1)))
}

func ctest_sub_495D00(a1 *uint32, a2 int32, a3 *uint32) int32 {
	return int32(sub_495D00((*uint32)(a1), int32(a2), (*uint32)(a3)))
}

func ctest_sub_49A6A0(vp, dr unsafe.Pointer) {
	sub_49A6A0((*nox_draw_viewport_t)(vp), (*nox_drawable)(dr))
}

func ctest_sub_49B420(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(sub_49B420(int32(a1), int32(a2), (*int32)(a3), int32(a4)))
}

func ctest_nox_xxx_wnd_49C760(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(nox_xxx_wnd_49C760(int32(a1), int32(a2), (*int32)(a3), int32(a4)))
}

func ctest_sub_49CD30(x, y, w, h, c1, c2 int32) {
	sub_49CD30(int32(x), int32(y), int32(w), int32(h), int32(c1), int32(c2))
}

func ctest_sub_49FDB0(a1 int32) {
	sub_49FDB0(int32(a1))
}

func ctest_nox_wol_servers_addResult_4A0030(srv unsafe.Pointer) int32 {
	return int32(nox_wol_servers_addResult_4A0030((*nox_gui_server_ent_t)(srv)))
}

func ctestvar293_curDrawData() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_draw_curDrawData_3799572), 4
}

func ctestvar293_wolList() unsafe.Pointer {
	return unsafe.Pointer(&nox_gui_wol_servers_list)
}

func ctestvar293_wolSort() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_wol_servers_sorting_166704), 4
}

func ctestvar293_1301776() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1301776), 4
}

func ctestvar293_1305788() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1305788), 4
}

func ctest293_listClear(l unsafe.Pointer) {
	nox_common_list_clear_425760((*nox_list_item_t)(l))
}

func ctest293_listFirst(l unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_common_list_getFirstSafe_425890((*nox_list_item_t)(l)))
}

func ctest293_listNext(it unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_common_list_getNextSafe_4258A0((*nox_list_item_t)(it)))
}

func ctest293_listFreeAll(l unsafe.Pointer) {
	it := nox_common_list_getFirstSafe_425890((*nox_list_item_t)(l))
	for it != nil {
		nx := nox_common_list_getNextSafe_4258A0(it)
		nox_common_list_remove_425920(unsafe.Pointer(it))
		alloc.FreePinned(unsafe.Pointer(it))
		it = nx
	}
}
