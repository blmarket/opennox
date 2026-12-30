package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server/xfer"
	"unsafe"
)

func ctest308_get_1523024() uint32  { return uint32(dword_5d4594_1523024) }
func ctest308_set_1523024(v uint32) { dword_5d4594_1523024 = uint32(v) }

func ctest308_maplist_ptr() unsafe.Pointer {
	return unsafe.Pointer(&nox_common_maplist)
}

func ctest308_maplist_clear() {
	nox_common_list_clear_425760(&nox_common_maplist)
}

func ctest308_maplist_first() unsafe.Pointer {
	return unsafe.Pointer(nox_common_list_getFirstSafe_425890(&nox_common_maplist))
}

func ctest308_maplist_next(it *nox_list_item_t) unsafe.Pointer {
	return unsafe.Pointer(nox_common_list_getNextSafe_4258A0(it))
}

func ctest_nox_xxx_updDrawColorlight_4CE390(a1 *noxrender.Viewport, a2 uintptr) int32 {
	return int32(nox_xxx_updDrawColorlight_4CE390(a1, int32(a2)))
}

func ctest_nox_xxx_colorLightAlterB0ArrayColor_4CE440(a1 *client.Drawable) {
	nox_xxx_colorLightAlterB0ArrayColor_4CE440(a1)
}

func ctest_nox_xxx_colorLightAlterIntensity_4CE610(a1 *client.Drawable) {
	nox_xxx_colorLightAlterIntensity_4CE610(a1)
}

func ctest_nox_xxx_colorLightAlterRadius_4CE760(a1 *client.Drawable) int32 {
	return int32(nox_xxx_colorLightAlterRadius_4CE760(a1))
}

func ctest_sub_4CE8C0(a1 *client.Drawable) {
	sub_4CE8C0(a1)
}

func ctest_sub_4CE960(a1 *client.Drawable) {
	sub_4CE960(a1)
}

func ctest_sub_4CF060(a1 int32, a2 uint32, a3 *int32, a4 int32) int32 {
	return int32(sub_4CF060(int32(a1), uint32(a2), (*int32)(unsafe.Pointer(a3)), int32(a4)))
}

func ctest_nox_xxx_interesting_xfer_4D0010(a1 *xfer.Int2, a2 int32) int32 {
	return int32(nox_xxx_interesting_xfer_4D0010(a1, int32(a2)))
}

func ctest_sub_4D0550(a1 *byte) int32 {
	return int32(sub_4D0550((*int8)(unsafe.Pointer(a1))))
}

func ctest_sub_4D0670(a1 *byte) int32 {
	return int32(sub_4D0670((*int8)(unsafe.Pointer(a1))))
}

func ctest_nox_common_maplist_add_4D0760(m *nox_map_list_item) {
	nox_common_maplist_add_4D0760(m)
}

func ctest_nox_xxx_mapSelectFirst_4D0E00() int32 {
	return int32(nox_xxx_mapSelectFirst_4D0E00())
}

func ctest_sub_4D1210(a1 int32) {
	sub_4D1210(int32(a1))
}
