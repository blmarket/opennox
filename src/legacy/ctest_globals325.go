package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2.h"
#include "client__gui__window.h"
#include "client__gui__guispell.h"

extern uint32_t dword_8531A0_2576;
extern int nox_win_height;
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1049496;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1049504;
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1049512;
extern uint32_t dword_5d4594_1049520;
extern uint32_t dword_5d4594_1049532;
extern uint32_t dword_5d4594_1049536;
extern void* nox_xxx_aClosewoodengat_587000_133480;
*/
import "C"
import "unsafe"

func g325QuickBarWnd(a1, a2 int32, a3 uint32) int32 {
	return int32(nox_xxx_quickBarWnd_45EF50(C.int(a1), C.int(a2), C.uint(a3)))
}

func g325QuickbarButtonBookWnd(a1 int32, a2 uint32) int32 {
	return int32(nox_xxx_quickbarButtonBookWnd_45F450(C.int(a1), C.uint(a2)))
}

func g325Sub45F520(a1 int32, a2 uint32) int32 {
	return int32(sub_45F520(C.int(a1), C.uint(a2)))
}

func g325TrapUpDownProc(a1 int32, a2 uint32) int32 {
	return int32(nox_xxx_quickbarTrapUpDownProc_45F630(C.int(a1), C.uint(a2)))
}

func g325TrapButtonProc(a1 unsafe.Pointer, a2, a3 uint32) int32 {
	return int32(nox_xxx_quickbarTrapButtonProc_45F7A0((*C.uint32_t)(a1), C.uint(a2), C.uint(a3)))
}

func g325Sub45F8F0() int32 {
	return int32(sub_45F8F0())
}

func g325TrapProc(a1 int32, a2 uint32, a3, a4 int32) int32 {
	return int32(nox_xxx_quickbarTrapProc_45FB90(C.int(a1), C.uint(a2), C.int(a3), C.int(a4)))
}

func g325QuickbarDrawFn() int32 {
	return int32(nox_xxx_quickbarDrawFn_460000())
}

func g325Sub460380() unsafe.Pointer {
	return sub_460380()
}

func g325TrapSetNext() {
	nox_client_trapSetNext_4603A0()
}

func g325TrapSetPrev() {
	nox_client_trapSetPrev_4603F0()
}

func g325SpellSetNext() int32 {
	return int32(nox_client_spellSetNext_4604F0())
}

func g325SpellSetPrev() int32 {
	return int32(nox_client_spellSetPrev_460540())
}

func g325QuickBarClose() int32 {
	return int32(nox_xxx_quickBarClose_4606B0())
}

func g325Sub460920() {
	sub_460920()
}

func g325Sub460B90(a1 int32) int32 {
	return int32(sub_460B90(C.int(a1)))
}

func g325SetGlobals(plr2576, winH, v484, v496, w500, w504, w508, w512, w520, v536 uint32, pack unsafe.Pointer) {
	C.dword_8531A0_2576 = C.uint32_t(plr2576)
	C.nox_win_height = C.int(winH)
	C.dword_5d4594_1049484 = C.uint32_t(v484)
	C.dword_5d4594_1049496 = C.uint32_t(v496)
	C.dword_5d4594_1049500 = C.uint32_t(w500)
	C.dword_5d4594_1049504 = C.uint32_t(w504)
	C.dword_5d4594_1049508 = C.uint32_t(w508)
	C.dword_5d4594_1049512 = C.uint32_t(w512)
	C.dword_5d4594_1049520 = C.uint32_t(w520)
	C.dword_5d4594_1049536 = C.uint32_t(v536)
	C.nox_xxx_aClosewoodengat_587000_133480 = pack
	C.dword_5d4594_1045432 = 0
	C.dword_5d4594_1047932 = 0
}

func g325Get536() uint32 {
	return uint32(C.dword_5d4594_1049536)
}
