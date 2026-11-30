package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2.h"
#include "client__draw__harpoondraw.h"
#include "client__draw__pressureplatedraw.h"
#include "client__draw__summondraw.h"
#include "client__draw__udeddraw.h"
#include "client__draw__vortexdraw.h"
#include "client__drawable__update__fireball.h"
#include "client__gui__chathelp.h"
#include "client__gui__conntype.h"
#include "client__gui__guiggovr.h"
#include "client__gui__servopts__objlst.h"
#include "common__gamemech__pausefx.h"
#include "server__magic__plyrgide.h"
#include "server__magic__spell__execdur.h"
#include "server__object__health.h"

int nox_xxx_loadGuides_427070();
double nox_xxx_unitGiveXP_4EF270(int a1, float a2);

extern uint32_t dword_5d4594_1305680;
extern uint32_t dword_5d4594_1305684;
extern uint32_t dword_5d4594_1303452;
extern uint32_t dword_5d4594_1045460;
extern uint32_t dword_5d4594_1045464;
extern uint32_t dword_5d4594_1045468;
extern uint32_t dword_5d4594_1313740;
extern uint32_t dword_5d4594_1313816;
extern uint32_t dword_5d4594_2523776;
extern uint32_t dword_5d4594_2523780;
extern uint32_t dword_5d4594_2523804;
extern uint32_t dword_8531A0_2576;
extern int nox_win_width;
extern int nox_win_height;

static int ctest_277_dummy_draw_calls = 0;
static int ctest_277_dummy_draw(int* a1, uint32_t dr) {
	ctest_277_dummy_draw_calls++;
	return 1;
}
static void* ctest_277_dummy_draw_ptr() {
	return (void*)&ctest_277_dummy_draw;
}
static int ctest_277_dummy_draw_get() {
	return ctest_277_dummy_draw_calls;
}
static void ctest_277_dummy_draw_reset() {
	ctest_277_dummy_draw_calls = 0;
}
*/
import "C"
import "unsafe"

func ctest_sub_530A30_spell_execdur(a1 uintptr) int32 {
	return int32(C.sub_530A30_spell_execdur(C.int(a1)))
}

func ctest_nox_thing_undead_killer_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_undead_killer_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_xxx_loadGuides_427070() int32 {
	return int32(C.nox_xxx_loadGuides_427070())
}

func ctest_sub_4CCEA0(a1 unsafe.Pointer, a2 int32) {
	C.sub_4CCEA0((*C.uint32_t)(a1), C.int(a2))
}

func ctest_nox_thing_pressure_plate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_pressure_plate_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_xxx_cliShowHelpGui_49C560() uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_cliShowHelpGui_49C560()))
}

func ctest_nox_thing_harpoon_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_harpoon_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_harpoon_rope_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_harpoon_rope_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_xxx_guiObjlistLoad_4530C0(a1, a2 int32) int32 {
	return int32(C.nox_xxx_guiObjlistLoad_4530C0(C.int(a1), C.int(a2)))
}

func ctest_nox_xxx_unitGiveXP_4EF270(a1 uintptr, a2 float32) float64 {
	return float64(C.nox_xxx_unitGiveXP_4EF270(C.int(a1), C.float(a2)))
}

func ctest_nox_xxx_soloMonsterKillReward_4EE500_obj_health(a1 uintptr) {
	C.nox_xxx_soloMonsterKillReward_4EE500_obj_health(C.int(a1))
}

func ctest_sub_57AF30(a1 uintptr, a2 int32) {
	C.sub_57AF30(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(a1 uintptr, a2, a3 int32) int32 {
	return int32(C.nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(C.int(a1), C.int(a2), C.int(a3)))
}

func ctest_nox_thing_vortex_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_vortex_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_summon_effect_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_summon_effect_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_sub_49C820() int32 {
	return int32(C.sub_49C820())
}

func ctest_sub_49C910() uintptr {
	return uintptr(unsafe.Pointer(C.sub_49C910()))
}

func ctest_sub_49B4B0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_49B4B0((*C.ushort)(a1)))
}

func ctest_sub_49B6E0() int32 {
	return int32(C.sub_49B6E0())
}

func ctest_277_dummy_draw_ptr() uintptr {
	return uintptr(C.ctest_277_dummy_draw_ptr())
}

func ctest_277_dummy_draw_calls_get() int32 {
	return int32(C.ctest_277_dummy_draw_get())
}

func ctest_277_dummy_draw_calls_reset() {
	C.ctest_277_dummy_draw_reset()
}

func ctestvar_dword_5d4594_1305680_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1305680))
}

func ctestvar_dword_5d4594_1305684_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1305684))
}

func ctestvar_dword_5d4594_1303452_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1303452))
}

func ctestvar_dword_5d4594_1045460_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045460))
}

func ctestvar_dword_5d4594_1045464_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045464))
}

func ctestvar_dword_5d4594_1045468_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045468))
}

func ctestvar_dword_5d4594_1313740_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1313740))
}

func ctestvar_dword_5d4594_1313816_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1313816))
}

func ctestvar_dword_5d4594_2523776_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_2523776))
}

func ctestvar_dword_5d4594_2523780_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_2523780))
}

func ctestvar_dword_5d4594_2523804_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_2523804))
}

func ctestvar_dword_8531A0_2576_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_8531A0_2576))
}

func ctestvar_nox_win_width_277() *int32 {
	return (*int32)(unsafe.Pointer(&C.nox_win_width))
}

func ctestvar_nox_win_height_277() *int32 {
	return (*int32)(unsafe.Pointer(&C.nox_win_height))
}
