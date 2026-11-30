package legacy

/*
#include "defs.h"
#include "client__draw__basedraw.h"
#include "client__draw__armordraw.h"
#include "client__draw__slavedraw.h"
#include "client__draw__staticdraw.h"
#include "client__draw__lvupdraw.h"
#include "client__draw__partrain.h"
#include "client__draw__flagdraw.h"
#include "client__draw__triggerdraw.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__servopts__advserv.h"
#include "client__gui__guimsg.h"

extern uint32_t dword_5d4594_1316972;
extern uint32_t dword_5d4594_1193712;
extern uint32_t dword_5d4594_825744;
extern uint32_t dword_5d4594_825736;
extern uint32_t dword_8531A0_2572;
extern uint32_t nox_color_black_2650656;
extern int nox_win_width;
extern int nox_win_height;
extern int nox_server_gameSettingsUpdated;

void sub_409FB0_settings(short a1, unsigned short a2);
int nox_xxx_pickupGold_4F3A60_obj_pickup(int a1, int a2, int a3);
int sub_48C980();
int nox_xxx_guiChatIconLoad_445650();
*/
import "C"
import "unsafe"

func ctest_nox_thing_base_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_base_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_armor_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_armor_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_armor_animate_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_armor_animate_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_slave_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_slave_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_things_slave_draw_parse(obj, f, attr unsafe.Pointer) bool {
	return bool(C.nox_things_slave_draw_parse((*C.nox_thing)(obj), (*C.nox_memfile)(f), (*C.char)(attr)))
}

func ctest_nox_thing_static_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_static_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_static_random_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_static_random_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_things_static_random_draw_parse(obj, f, attr unsafe.Pointer) bool {
	return bool(C.nox_things_static_random_draw_parse((*C.nox_thing)(obj), (*C.nox_memfile)(f), (*C.char)(attr)))
}

func ctest_nox_thing_falling_sparks_draw_4B7740(a1, a2 int32, dr unsafe.Pointer) uint32 {
	return uint32(uintptr(unsafe.Pointer(C.nox_thing_falling_sparks_draw_4B7740(C.int(a1), C.int(a2), (*C.nox_drawable)(dr)))))
}

func ctest_nox_thing_levelup_draw(a1 int32, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_levelup_draw(C.int(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_oblivion_up_draw(a1 int32, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_oblivion_up_draw(C.int(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_flag_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_flag_draw((*C.int)(a1), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_trigger_draw(a1, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_trigger_draw((*C.uint32_t)(a1), (*C.nox_drawable)(dr)))
}

func ctest_sub_409FB0_settings(a1 int16, a2 uint16) {
	C.sub_409FB0_settings(C.short(a1), C.ushort(a2))
}

func ctest_nox_xxx_pickupGold_4F3A60_obj_pickup(a1, a2, a3 int32) int32 {
	return int32(C.nox_xxx_pickupGold_4F3A60_obj_pickup(C.int(a1), C.int(a2), C.int(a3)))
}

func ctest_nox_xxx_clientPickup_46C140(dr unsafe.Pointer) {
	C.nox_xxx_clientPickup_46C140((*C.nox_drawable)(dr))
}

func ctest_sub_4BE2C0(a1 int32) int32 {
	return int32(C.sub_4BE2C0(C.int(a1)))
}

func ctest_sub_48C980() int32 {
	return int32(C.sub_48C980())
}

func ctest_nox_xxx_guiChatIconLoad_445650() int32 {
	return int32(C.nox_xxx_guiChatIconLoad_445650())
}

func ctest_nox_xxx_printCentered_445490(a1 unsafe.Pointer) {
	C.nox_xxx_printCentered_445490((*C.wchar2_t)(a1))
}
