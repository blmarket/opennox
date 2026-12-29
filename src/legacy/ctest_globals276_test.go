package legacy

import "unsafe"

func ctest_focus_state() (p1 unsafe.Pointer, n1 int32, p2 unsafe.Pointer, n2 int32) {
	return unsafe.Pointer(ptr_5D4594_754088), int32(ptr_5D4594_754088_cnt),
		unsafe.Pointer(ptr_5D4594_754092), int32(ptr_5D4594_754092_cnt)
}

func ctest_focus_restore(p1 unsafe.Pointer, n1 int32, p2 unsafe.Pointer, n2 int32) {
	ptr_5D4594_754088 = (*obj_5D4594_754088_t)(p1)
	ptr_5D4594_754088_cnt = int32(n1)
	ptr_5D4594_754092 = (*obj_5D4594_754088_t)(p2)
	ptr_5D4594_754092_cnt = int32(n2)
}

func ctest_nox_thing_weapon_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_weapon_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_weapon_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_weapon_animate_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_spherical_shield_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_spherical_shield_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_glyph_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_glyph_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_cond_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_cond_animate_draw((*uint32)(a1), (*nox_drawable)(dr)))
}

func ctest_sub_42EBB0(a1 uint32, field4 int32, name unsafe.Pointer) {
	sub_42EBB0(uint32(a1), nil, int32(field4), (*int8)(name))
}

func ctest_nox_xxx_netSendChat_528AC0(a1, a2 unsafe.Pointer, a3 uint16) int32 {
	return int32(nox_xxx_netSendChat_528AC0((*nox_object_t)(a1), (*uint16)(a2), uint16(a3)))
}

func ctest_sub_4952E0(a1 unsafe.Pointer) int32 {
	return int32(sub_4952E0((*uint16)(a1)))
}

func ctest_nox_thing_maiden_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_maiden_draw((*uint32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_boulder_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_boulder_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_arrow_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_arrow_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_thing_weak_arrow_draw(a1, dr unsafe.Pointer) int32 {
	return int32(nox_thing_weak_arrow_draw((*int32)(a1), (*nox_drawable)(dr)))
}

func ctest_nox_client_screenParticleDraw_489700(a1, p unsafe.Pointer) int32 {
	return int32(nox_client_screenParticleDraw_489700(a1, (*nox_screenParticle)(p)))
}

func ctest_nox_xxx_mapGenClientText_4A9D00(a1 unsafe.Pointer) int16 {
	return int16(nox_xxx_mapGenClientText_4A9D00((*uint8)(a1)))
}

func ctest_sub_56F980(a1 int32, a2 uint8) uint32 {
	return uint32(uintptr(unsafe.Pointer(sub_56F980(int32(a1), uint8(a2)))))
}

func ctest_sub_4EF2E0_exp_level(a1 int32) {
	sub_4EF2E0_exp_level(int32(a1))
}

func ctest_nox_xxx_plyrGiveExp_4EF3A0_exp_level(a1 int32, a2 float32) {
	nox_xxx_plyrGiveExp_4EF3A0_exp_level(int32(a1), float32(a2))
}

func ctest_nox_xxx_itemGetName_4E77E0_obj_util(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_itemGetName_4E77E0_obj_util(int32(a1)))
}

func ctest_nox_xxx_abilGetSuccess_4FB960_ability(a1 int32) {
	nox_xxx_abilGetSuccess_4FB960_ability(int32(a1))
}

func ctest_nox_xxx_abilityRewardServ_4FB9C0_ability(a1, a2, a3 int32) int32 {
	return int32(nox_xxx_abilityRewardServ_4FB9C0_ability(int32(a1), int32(a2), int32(a3)))
}
