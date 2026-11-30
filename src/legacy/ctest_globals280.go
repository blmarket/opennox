package legacy

/*
#include "defs.h"
#include "server__script__internal.h"

extern uint32_t dword_5d4594_1313804;
extern int dword_5d4594_2386848;
extern unsigned int dword_5d4594_2386852;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1320940;
extern nox_window* dword_5d4594_1321236;
extern nox_window* dword_5d4594_1321240;
extern nox_window* dword_5d4594_1321244;
extern nox_window* dword_5d4594_1321248;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1321232;
extern uint32_t dword_5d4594_1321252;
extern uint32_t dword_5d4594_1045484;
extern uint32_t dword_5d4594_1045480;
extern uint32_t dword_5d4594_1045508;
extern unsigned int dword_5d4594_2650652;
*/
import "C"
import "unsafe"

func ctest_nox_CharToOemW(src, dst unsafe.Pointer) int32 {
	return int32(nox_CharToOemW((*C.wchar2_t)(src), (*C.char)(dst)))
}

func ctest_playerInfoStructParser_0(a1 unsafe.Pointer) int8 {
	return int8(playerInfoStructParser_0(a1))
}

func ctest_playerInfoStructParser_1(a1, a3 unsafe.Pointer) int8 {
	return int8(playerInfoStructParser_1(a1, (*C.int)(a3)))
}

func ctest_mix_MouseKeyboardWeaponRoll(p unsafe.Pointer, a2 int8) int8 {
	return int8(mix_MouseKeyboardWeaponRoll((*C.nox_object_t)(p), C.char(a2)))
}

func ctest_playerDropATrap(p int32) int8 {
	return int8(playerDropATrap(C.int(p)))
}

func ctest_nox_thing_magic_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_magic_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_magic_missle_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_magic_missle_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_magic_missle_tail_link_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_magic_missle_tail_link_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}

func ctest_nox_thing_magic_tail_link_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_magic_tail_link_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}

func ctest_nox_xxx_playerCanCarryItem_513B00(a1, a2 unsafe.Pointer) {
	nox_xxx_playerCanCarryItem_513B00((*C.nox_object_t)(a1), (*C.nox_object_t)(a2))
}

func ctest_nox_server_gotoHome(a1 unsafe.Pointer) {
	nox_server_gotoHome((*C.nox_object_t)(a1))
}

func ctest_nox_script_JournalDelete_515550() int32 {
	return int32(nox_script_JournalDelete_515550())
}

func ctest_nox_script_GiveExp_516190() int32 {
	return int32(nox_script_GiveExp_516190())
}

func ctest_nox_script_OblivionGive_516890() int32 {
	return int32(nox_script_OblivionGive_516890())
}

func ctest_sub_4C09D0() int32 {
	return int32(sub_4C09D0())
}

func ctest_sub_4C15D0(a1 int32) int32 {
	return int32(sub_4C15D0(C.int(a1)))
}

func ctest_sub_4C3620() uintptr {
	return uintptr(unsafe.Pointer(sub_4C3620()))
}

func ctest_sub_4C3760() int32 {
	return int32(sub_4C3760())
}

func ctest_sub_4C3CD0(a1 int32, a2 uint32, a3, a4 int32) int32 {
	return int32(sub_4C3CD0(C.int(a1), C.uint(a2), C.int(a3), C.int(a4)))
}

func ctest_sub_453C00(a1 int32, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_453C00(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}

func ctest_script_push_280(v int32) {
	C.nox_script_push(C.int(v))
}

func ctestvar_dword_5d4594_1313804_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1313804))
}
func ctestvar_dword_5d4594_2386848_280() *int32 {
	return (*int32)(unsafe.Pointer(&C.dword_5d4594_2386848))
}
func ctestvar_dword_5d4594_2386852_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_2386852))
}
func ctestvar_dword_5d4594_1320964_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1320964))
}
func ctestvar_dword_5d4594_1320940_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1320940))
}
func ctestvar_dword_5d4594_1321236_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321236))
}
func ctestvar_dword_5d4594_1321240_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321240))
}
func ctestvar_dword_5d4594_1321244_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321244))
}
func ctestvar_dword_5d4594_1321248_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321248))
}
func ctestvar_dword_5d4594_1321228_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321228))
}
func ctestvar_dword_5d4594_1321232_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321232))
}
func ctestvar_dword_5d4594_1321252_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321252))
}
func ctestvar_dword_5d4594_1045484_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045484))
}
func ctestvar_dword_5d4594_1045480_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045480))
}
func ctestvar_dword_5d4594_1045508_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045508))
}
func ctestvar_dword_5d4594_2650652_280() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.dword_5d4594_2650652))
}
