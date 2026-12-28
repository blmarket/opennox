package legacy

import "unsafe"

func ctest_nox_thing_base_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_base_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_armor_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_armor_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_armor_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_armor_animate_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_slave_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_slave_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_things_slave_draw_parse(obj, f, attr unsafe.Pointer) bool {
	return bool(nox_things_slave_draw_parse((*nox_thing)(obj), (*nox_memfile)(f), (*int8)(attr)))
}

func ctest_nox_thing_static_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_static_draw((*uint32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_static_random_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_static_random_draw((*uint32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_things_static_random_draw_parse(obj, f, attr unsafe.Pointer) bool {
	return bool(nox_things_static_random_draw_parse((*nox_thing)(obj), (*nox_memfile)(f), (*int8)(attr)))
}

func ctest_nox_thing_falling_sparks_draw_4B7740(a1, a2 int32, dr unsafe.Pointer) uint32 {
	return uint32(uintptr(unsafe.Pointer(nox_thing_falling_sparks_draw_4B7740(int32(a1), int32(a2), (*nox_drawable)(dr)))))
}

func ctest_nox_thing_levelup_draw(a1 int32, dr unsafe.Pointer) int32 {
	return int32(nox_thing_levelup_draw(int32(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_oblivion_up_draw(a1 int32, dr unsafe.Pointer) int32 {
	return int32(nox_thing_oblivion_up_draw(int32(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_flag_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_flag_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_trigger_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_trigger_draw((*uint32)(a1), (*nox_drawable)(dr)))
}

func ctest_sub_409FB0_settings(a1 int16, a2 uint16) {
	sub_409FB0_settings(int16(a1), uint16(a2))
}

func ctest_nox_xxx_pickupGold_4F3A60_obj_pickup(a1, a2, a3 int32) int32 {
	return int32(nox_xxx_pickupGold_4F3A60_obj_pickup(int32(a1), int32(a2), int32(a3)))
}

func ctest_nox_xxx_clientPickup_46C140(dr unsafe.Pointer) {
	nox_xxx_clientPickup_46C140((*nox_drawable)(dr))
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
