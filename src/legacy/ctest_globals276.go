package legacy

/*
#include "defs.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "client__draw__arrowdraw.h"
#include "client__draw__boulderdraw.h"
#include "client__draw__canidraw.h"
#include "client__draw__glyphdraw.h"
#include "client__draw__maidendraw.h"
#include "client__draw__partscrn.h"
#include "client__draw__weapondraw.h"
#include "client__gui__guigen.h"
#include "client__io__win95__focus.h"
#include "client__network__deathmsg.h"
#include "server__ability__ability.h"
#include "server__gamemech__explevel.h"

extern obj_5D4594_754088_t* ptr_5D4594_754088;
extern int ptr_5D4594_754088_cnt;
extern obj_5D4594_754088_t* ptr_5D4594_754092;
extern int ptr_5D4594_754092_cnt;

uint32_t* sub_56F980(int a1, unsigned char a2);
int nox_xxx_netSendChat_528AC0(nox_object_t* a1, wchar2_t* a2, wchar2_t a3);
wchar2_t* nox_xxx_itemGetName_4E77E0_obj_util(int a1);
*/
import "C"
import "unsafe"

func ctest_focus_state() (p1 unsafe.Pointer, n1 int32, p2 unsafe.Pointer, n2 int32) {
	return unsafe.Pointer(C.ptr_5D4594_754088), int32(C.ptr_5D4594_754088_cnt),
		unsafe.Pointer(C.ptr_5D4594_754092), int32(C.ptr_5D4594_754092_cnt)
}

func ctest_focus_restore(p1 unsafe.Pointer, n1 int32, p2 unsafe.Pointer, n2 int32) {
	C.ptr_5D4594_754088 = (*C.obj_5D4594_754088_t)(p1)
	C.ptr_5D4594_754088_cnt = C.int(n1)
	C.ptr_5D4594_754092 = (*C.obj_5D4594_754088_t)(p2)
	C.ptr_5D4594_754092_cnt = C.int(n2)
}

func ctest_nox_thing_weapon_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_weapon_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_weapon_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_weapon_animate_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_spherical_shield_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_spherical_shield_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_glyph_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_glyph_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_cond_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_cond_animate_draw((*C.uint)(a1), (*C.nox_drawable)(dr)))
}

func ctest_sub_42EBB0(a1 uint32, field4 int32, name unsafe.Pointer) {
	C.sub_42EBB0(C.uint(a1), nil, C.int(field4), (*C.char)(name))
}

func ctest_nox_xxx_netSendChat_528AC0(a1, a2 unsafe.Pointer, a3 uint16) int32 {
	return int32(C.nox_xxx_netSendChat_528AC0((*C.nox_object_t)(a1), (*C.wchar2_t)(a2), C.wchar2_t(a3)))
}

func ctest_sub_4952E0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4952E0((*C.uint16_t)(a1)))
}

func ctest_nox_thing_maiden_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_maiden_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_boulder_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_boulder_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_arrow_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_arrow_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_weak_arrow_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_weak_arrow_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_client_screenParticleDraw_489700(a1, p unsafe.Pointer) int32 {
	return int32(C.nox_client_screenParticleDraw_489700(a1, (*C.nox_screenParticle)(p)))
}

func ctest_nox_xxx_mapGenClientText_4A9D00(a1 unsafe.Pointer) int16 {
	return int16(C.nox_xxx_mapGenClientText_4A9D00((*C.uchar)(a1)))
}

func ctest_sub_56F980(a1 int32, a2 uint8) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.sub_56F980(C.int(a1), C.uchar(a2)))))
}

func ctest_sub_4EF2E0_exp_level(a1 int32) {
	C.sub_4EF2E0_exp_level(C.int(a1))
}

func ctest_nox_xxx_plyrGiveExp_4EF3A0_exp_level(a1 int32, a2 float32) {
	C.nox_xxx_plyrGiveExp_4EF3A0_exp_level(C.int(a1), C.float(a2))
}

func ctest_nox_xxx_itemGetName_4E77E0_obj_util(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_itemGetName_4E77E0_obj_util(C.int(a1)))
}

func ctest_nox_xxx_abilGetSuccess_4FB960_ability(a1 int32) {
	C.nox_xxx_abilGetSuccess_4FB960_ability(C.int(a1))
}

func ctest_nox_xxx_abilityRewardServ_4FB9C0_ability(a1, a2, a3 int32) int32 {
	return int32(C.nox_xxx_abilityRewardServ_4FB9C0_ability(C.int(a1), C.int(a2), C.int(a3)))
}
