package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2.h"
#include "client__audio__audevent.h"
#include "client__draw__fx.h"
#include "client__gui__gadgets__listbox.h"
#include "client__gui__guijourn.h"
#include "client__gui__guivote.h"
#include "common__system__team.h"
#include "server__magic__plyrspel.h"
#include "server__mapgen__generate__populate.h"

float* nox_xxx_mapgen_522AD0(float* a1, int a2);
int nox_xxx_mapGenMakeExit_522A40(int a1);
double sub_5259D0();

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_8531A0_2572;
extern uint32_t dword_5d4594_1197308;
extern uint32_t dword_5d4594_1197332;
extern uint32_t dword_5d4594_1197316;
extern uint32_t dword_5d4594_1197320;
extern uint32_t dword_5d4594_1197324;
extern uint32_t dword_5d4594_1197312;
extern uint32_t dword_5d4594_527660;
extern unsigned int nox_player_netCode_85319C;
extern uint32_t dword_5d4594_2487580;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_black_2650656;
extern uint32_t nox_color_orange_2614256;
*/
import "C"
import "unsafe"

func ctest_sub_499950(a1 int32, a2, a3 unsafe.Pointer, a4 uint16, a5 int8) int32 {
	return int32(C.sub_499950(C.int(a1), (*C.int2)(a2), (*C.int2)(a3), C.ushort(a4), C.char(a5)))
}

func ctest_nox_xxx_makeLightningParticles_4999D0(a1 int32, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_makeLightningParticles_4999D0(C.int(a1), (*C.int2)(a2), (*C.int2)(a3)))
}

func ctest_sub_49A150(a1 unsafe.Pointer, a2 int32, a3 uint8) int32 {
	return int32(C.sub_49A150((*C.int2)(a1), C.int(a2), C.uchar(a3)))
}

func ctest_nox_xxx_abilGetError_4FB0B0_magic_plyrspel(a1 int32) {
	C.nox_xxx_abilGetError_4FB0B0_magic_plyrspel(C.int(a1))
}

func ctest_nox_xxx_spellGrantToPlayer_4FB550(a1 unsafe.Pointer, a2, a3, a4, a5 int32) int32 {
	return int32(C.nox_xxx_spellGrantToPlayer_4FB550((*C.nox_object_t)(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5)))
}

func ctest_nox_xxx_cliBuildJournalString_469BC0() {
	C.nox_xxx_cliBuildJournalString_469BC0()
}

func ctest_nox_xxx_guiDrawJournal_469D40(x, y, a3 int32) {
	C.nox_xxx_guiDrawJournal_469D40(C.int(x), C.int(y), C.int(a3))
}

func ctest_sub_451CF0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_451CF0((*C.uint32_t)(a1)))
}

func ctest_sub_451DC0(a1 uintptr) int32 {
	return int32(C.sub_451DC0(C.int(a1)))
}

func ctest_sub_452580(a1 unsafe.Pointer) int32 {
	return int32(C.sub_452580((*C.uint32_t)(a1)))
}

func ctest_sub_452770(a1 unsafe.Pointer) int32 {
	return int32(C.sub_452770((*C.uint32_t)(a1)))
}

func ctest_sub_48CB10(a1 int32) uintptr {
	return uintptr(unsafe.Pointer(C.sub_48CB10(C.int(a1))))
}

func ctest_nox_xxx_createAtImpl_4191D0(a1 uint8, a2 unsafe.Pointer, a3, a4, a5 int32) {
	C.nox_xxx_createAtImpl_4191D0(C.uchar(a1), a2, C.int(a3), C.int(a4), C.int(a5))
}

func ctest_nox_gui_newScrollListBox_4A4310(a1 unsafe.Pointer, a2, a3, a4, a5, a6 int32, a7 uintptr, opts unsafe.Pointer) uintptr {
	return uintptr(unsafe.Pointer(C.nox_gui_newScrollListBox_4A4310((*C.nox_window)(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5), C.int(a6), C.int(a7), (*C.nox_scrollListBox_data)(opts))))
}

func ctest_nox_xxx_mapgen_522AD0(a1 unsafe.Pointer, a2 uintptr) uintptr {
	return uintptr(unsafe.Pointer(C.nox_xxx_mapgen_522AD0((*C.float)(a1), C.int(a2))))
}

func ctest_nox_xxx_mapGenMakeExit_522A40(a1 uintptr) int32 {
	return int32(C.nox_xxx_mapGenMakeExit_522A40(C.int(a1)))
}

func ctest_sub_5259D0() float64 {
	return float64(C.sub_5259D0())
}

func ctest_nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(a1 uintptr) {
	C.nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(C.int(a1))
}

func ctestvar_dword_8531A0_2576_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_8531A0_2576))
}

func ctestvar_dword_8531A0_2572_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_8531A0_2572))
}

func ctestvar_dword_5d4594_1197308_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1197308))
}

func ctestvar_dword_5d4594_1197332_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1197332))
}

func ctestvar_dword_5d4594_1197316_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1197316))
}

func ctestvar_dword_5d4594_1197320_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1197320))
}

func ctestvar_dword_5d4594_1197324_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1197324))
}

func ctestvar_dword_5d4594_1197312_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1197312))
}

func ctestvar_dword_5d4594_527660_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_527660))
}

func ctestvar_nox_player_netCode_85319C_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_player_netCode_85319C))
}

func ctestvar_dword_5d4594_2487580_279() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_2487580))
}
