package legacy

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"unsafe"
)

func ctest_nox_thing_base_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_base_draw(a1, dr))
}

func ctest_nox_thing_armor_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_armor_draw(a1, dr))
}

func ctest_nox_thing_armor_animate_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_armor_animate_draw(a1, dr))
}

func ctest_nox_thing_slave_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_slave_draw(a1, dr))
}

func ctest_nox_things_slave_draw_parse(obj *nox_thing, f *nox_memfile, attr unsafe.Pointer) bool {
	return bool(nox_things_slave_draw_parse(obj, f, (*int8)(attr)))
}

func ctest_nox_thing_static_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_static_draw(a1, dr))
}

func ctest_nox_thing_static_random_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(nox_thing_static_random_draw(a1, dr))
}

func ctest_nox_things_static_random_draw_parse(obj *nox_thing, f *nox_memfile, attr unsafe.Pointer) bool {
	return bool(nox_things_static_random_draw_parse(obj, f, (*int8)(attr)))
}

func ctest_nox_thing_falling_sparks_draw_4B7740(a1 int32, a2 *noxrender.Viewport, dr *nox_drawable) uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_thing_falling_sparks_draw_4B7740(int32(a1), a2, dr))))
}

func ctest_nox_thing_levelup_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return int32(nox_thing_levelup_draw(a1, dr))
}

func ctest_nox_thing_oblivion_up_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return int32(nox_thing_oblivion_up_draw(a1, dr))
}

func ctest_nox_thing_flag_draw(a1 unsafe.Pointer, dr *nox_drawable) int32 {
	return int32(nox_thing_flag_draw((*int32)(a1), dr))
}

func ctest_nox_thing_trigger_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return int32(nox_thing_trigger_draw(a1, dr))
}

func ctest_sub_409FB0_settings(a1 int16, a2 uint16) {
	sub_409FB0_settings(int16(a1), uint16(a2))
}

func ctest_nox_xxx_pickupGold_4F3A60_obj_pickup(a1, a2, a3 int32) int32 {
	return int32(nox_xxx_pickupGold_4F3A60_obj_pickup(int32(a1), int32(a2), int32(a3)))
}

func ctest_nox_xxx_clientPickup_46C140(dr *nox_drawable) {
	nox_xxx_clientPickup_46C140(dr)
}

func ctest_sub_4BE2C0(a1 int32) int32 {
	return int32(sub_4BE2C0(int32(a1)))
}

func ctest_sub_48C980() int32 {
	return int32(sub_48C980())
}

func ctest_nox_xxx_guiChatIconLoad_445650() int32 {
	return int32(nox_xxx_guiChatIconLoad_445650())
}

func ctest_nox_xxx_printCentered_445490(a1 unsafe.Pointer) {
	nox_xxx_printCentered_445490((*uint16)(a1))
}
