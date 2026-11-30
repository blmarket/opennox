package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2.h"
#include "client__draw__animdraw.h"
#include "client__draw__bubbledraw.h"
#include "client__draw__doordraw.h"
#include "client__draw__drawrays.h"
#include "client__draw__mgendraw.h"
#include "client__gui__servopts__access.h"
#include "client__gui__servopts__general.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__mainmenu.h"
#include "client__shell__selclass.h"
#include "server__object__die__die.h"

void nox_xxx_clientDrawAll_436100_draw_A();
void nox_xxx_clientDrawAll_436100_draw_B();
int sub_436F50();

extern uint32_t dword_5d4594_1304328;
extern nox_window* dword_5d4594_1522620;
extern nox_window* dword_5d4594_1522624;
extern nox_window* dword_5d4594_1522628;
extern uint32_t dword_5d4594_1522632;
extern uint32_t dword_5d4594_1522612;
extern uint32_t dword_5d4594_1522604;
extern uint32_t dword_5d4594_1045596;
extern uint32_t dword_5d4594_1045556;
extern uint32_t dword_5d4594_1045520;
extern uint32_t dword_5d4594_1045552;
extern uint32_t dword_5d4594_1045584;
extern uint32_t dword_5d4594_1045588;
extern uint32_t dword_5d4594_1045532;
extern uint32_t dword_5d4594_1045528;
extern uint32_t dword_5d4594_1045516;
extern uint32_t nox_server_sendMotd_108752;
extern uint32_t dword_5d4594_1309812;
extern uint32_t dword_5d4594_1307724;
extern nox_gui_animation* nox_wnd_xxx_1307732;
extern uint32_t dword_5d4594_1307736;
extern uint32_t dword_8531A0_2576;
extern uint32_t nox_color_white_2523948;
extern int nox_win_width;
extern int nox_win_height;
*/
import "C"
import "unsafe"

func ctest_nox_thing_door_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_door_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_monster_gen_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_monster_gen_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_bubble_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_bubble_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_xxx_clientDrawAll_436100_draw_A() {
	C.nox_xxx_clientDrawAll_436100_draw_A()
}

func ctest_nox_xxx_clientDrawAll_436100_draw_B() {
	C.nox_xxx_clientDrawAll_436100_draw_B()
}

func ctest_sub_436F50() int32 {
	return int32(C.sub_436F50())
}

func ctest_sub_4CBD30() uintptr {
	return uintptr(unsafe.Pointer(C.sub_4CBD30()))
}

func ctest_sub_4CBF60(a1 uintptr, a2 uint32, a3, a4 int32) int32 {
	return int32(C.sub_4CBF60(C.int(a1), C.uint(a2), C.int(a3), C.int(a4)))
}

func ctest_sub_4A22A0(a1 uintptr, a2 unsafe.Pointer) int32 {
	return int32(C.sub_4A22A0(C.int(a1), (*C.int)(a2)))
}

func ctest_nox_xxx_netDrawRays_49BDD0(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_netDrawRays_49BDD0((*C.uchar)(a1)))
}

func ctest_sub_454740() uintptr {
	return uintptr(unsafe.Pointer(C.sub_454740()))
}

func ctest_nox_xxx_gui_4AD320(a1 int32) int32 {
	return int32(C.nox_xxx_gui_4AD320(C.int(a1)))
}

func ctest_sub_4AD840() int32 {
	return int32(C.sub_4AD840())
}

func ctest_sub_4A4A20(a1 uintptr, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.sub_4A4A20(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}

func ctest_sub_4A4B70(a1 int32) uintptr {
	return uintptr(C.sub_4A4B70(C.int(a1)))
}

func ctest_nox_xxx_dieArmor_54E170_obj_die(a1 uintptr) {
	C.nox_xxx_dieArmor_54E170_obj_die(C.int(a1))
}

func ctest_nox_xxx_dieWeapon_54E370_obj_die(a1 uintptr) {
	C.nox_xxx_dieWeapon_54E370_obj_die(C.int(a1))
}

func ctest_nox_thing_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_animate_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctestvar_dword_5d4594_1304328_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1304328))
}

func ctestvar_dword_5d4594_1522620_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1522620))
}

func ctestvar_dword_5d4594_1522624_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1522624))
}

func ctestvar_dword_5d4594_1522628_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1522628))
}

func ctestvar_dword_5d4594_1522632_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1522632))
}

func ctestvar_dword_5d4594_1522612_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1522612))
}

func ctestvar_dword_5d4594_1522604_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1522604))
}

func ctestvar_dword_5d4594_1045596_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045596))
}

func ctestvar_dword_5d4594_1045556_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045556))
}

func ctestvar_dword_5d4594_1045520_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045520))
}

func ctestvar_dword_5d4594_1045552_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045552))
}

func ctestvar_dword_5d4594_1045584_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045584))
}

func ctestvar_dword_5d4594_1045588_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045588))
}

func ctestvar_dword_5d4594_1045532_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045532))
}

func ctestvar_dword_5d4594_1045528_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045528))
}

func ctestvar_dword_5d4594_1045516_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045516))
}

func ctestvar_nox_server_sendMotd_108752_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_server_sendMotd_108752))
}

func ctestvar_dword_5d4594_1309812_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1309812))
}

func ctestvar_dword_5d4594_1307724_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1307724))
}

func ctestvar_nox_wnd_xxx_1307732_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_wnd_xxx_1307732))
}

func ctestvar_dword_5d4594_1307736_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1307736))
}

func ctestvar_dword_8531A0_2576_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_8531A0_2576))
}

func ctestvar_nox_color_white_2523948_278() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_color_white_2523948))
}
