package legacy

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include "defs.h"
#include "client__gui__guibrief.h"
#include "client__gui__guispell.h"
#include "GAME2.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_587000_122956;
extern uint32_t nox_xxx_aSpellphoneme_3_587000_123008;
extern uint32_t dword_5d4594_832480;
extern uint32_t dword_5d4594_832520;
extern uint32_t dword_5d4594_832500;
extern uint32_t dword_5d4594_832528;
extern uint32_t dword_5d4594_832524;
extern uint32_t dword_5d4594_832512;
extern uint32_t dword_5d4594_832496;
extern uint32_t dword_5d4594_832516;
extern uint32_t dword_5d4594_832508;
extern uint32_t dword_5d4594_832504;
extern uint32_t dword_5d4594_832492;
extern uint32_t dword_5d4594_832532;
extern uint32_t dword_5d4594_832536;
extern uint32_t nox_wnd_briefing_831232;
extern uint32_t dword_5d4594_832476;
extern uint32_t dword_5d4594_832484;

extern uint32_t dword_5d4594_1049516;
extern uint32_t dword_5d4594_1049524;
extern uint32_t dword_5d4594_1049536;
extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1047552;
extern uint32_t dword_5d4594_1049512;
extern uint32_t dword_5d4594_1047548;
extern uint32_t dword_5d4594_1049520;
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1049504;
extern void* nox_xxx_aClosewoodengat_587000_133480;

static int ctest286_draw_calls = 0;
static void ctest286_dummy_draw(char* vp, uint32_t dr) {
	ctest286_draw_calls += 1 + (vp != 0) + (dr != 0);
}
static void ctest286_init_dummy_dr(void* p) {
	*(void**)((char*)p + 300) = (void*)ctest286_dummy_draw;
}
static void ctest286_reset_draw_calls(void) { ctest286_draw_calls = 0; }
static int ctest286_get_draw_calls(void) { return ctest286_draw_calls; }

static void* ctest_malloc_286(int n) { return calloc(1, (size_t)n); }
static void ctest_free_286(void* p) { free(p); }
*/
import "C"
import "unsafe"

// client__gui__guibrief.c
func ctest_sub_44E410() unsafe.Pointer {
	return unsafe.Pointer(C.sub_44E410())
}
func ctest_sub_44E8E0(a1, a2 int32) int32 {
	return int32(C.sub_44E8E0(C.int(a1), C.int(a2)))
}
func ctest_sub_44F0F0(a1, a2 int32) int32 {
	return int32(C.sub_44F0F0(C.int(a1), C.int(a2)))
}
func ctest_sub_44F300(a1, a2 int32) int32 {
	return int32(C.sub_44F300(C.int(a1), C.int(a2)))
}
func ctest_nox_xxx_clientQuestWinScreen_450770(a1 int32) int32 {
	return int32(C.nox_xxx_clientQuestWinScreen_450770(C.int(a1)))
}
func ctest_nox_client_showQuestBriefing2_450980(a1, a2 int32) int32 {
	return int32(C.nox_client_showQuestBriefing2_450980(C.int(a1), C.int(a2)))
}
func ctest_nox_client_showQuestBriefing_450A30(a1, a2 int32) int32 {
	return int32(C.nox_client_showQuestBriefing_450A30(C.int(a1), C.int(a2)))
}

// client__gui__guispell.c
func ctest_nox_xxx_spellPutInBox_45DEB0(a1 unsafe.Pointer, a2, a3, a4 int32) int32 {
	return int32(C.nox_xxx_spellPutInBox_45DEB0((*C.int)(a1), C.int(a2), C.int(a3), C.int(a4)))
}
func ctest_nox_client_buildTrap_45E040() {
	C.nox_client_buildTrap_45E040()
}
func ctest_nox_xxx_quickBarCreate_45E190() int32 {
	return int32(C.nox_xxx_quickBarCreate_45E190())
}
func ctest_nox_xxx_quickbarButtonBook_45F3F0() int32 {
	return int32(C.nox_xxx_quickbarButtonBook_45F3F0())
}
func ctest_sub_45F480(a1 int32) int32 {
	return int32(C.sub_45F480(C.int(a1)))
}
func ctest_sub_45F9B0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_45F9B0((*C.uint32_t)(a1)))
}
func ctest_nox_xxx_quickbarDraw_45FAC0(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_quickbarDraw_45FAC0((*C.uint32_t)(a1)))
}
func ctest_nox_xxx_quickBarDrawFn_45FBD0(yTop int32) int32 {
	return int32(C.nox_xxx_quickBarDrawFn_45FBD0(C.int(yTop)))
}
func ctest_nox_xxx_quickBarWarriorDraw_45FDE0(yTop int32) int32 {
	return int32(C.nox_xxx_quickBarWarriorDraw_45FDE0(C.int(yTop)))
}
func ctest_sub_460070() int32 {
	return int32(C.sub_460070())
}
func ctest_nox_xxx_quickbarAddTrap_460EC0(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_quickbarAddTrap_460EC0(C.int(a1)))
}

// Helpers
func ctest286Malloc(n int) unsafe.Pointer  { return C.ctest_malloc_286(C.int(n)) }
func ctest286Free(p unsafe.Pointer)        { C.ctest_free_286(p) }
func ctest286InitDummyDr(p unsafe.Pointer) { C.ctest286_init_dummy_dr(p) }
func ctest286ResetDrawCalls()              { C.ctest286_reset_draw_calls() }
func ctest286GetDrawCalls() int32          { return int32(C.ctest286_get_draw_calls()) }
func ctest286SetBriefDrawables(dr uint32) {
	C.dword_5d4594_832492 = C.uint32_t(dr)
	C.dword_5d4594_832496 = C.uint32_t(dr)
	C.dword_5d4594_832500 = C.uint32_t(dr)
	C.dword_5d4594_832504 = C.uint32_t(dr)
	C.dword_5d4594_832508 = C.uint32_t(dr)
	C.dword_5d4594_832512 = C.uint32_t(dr)
	C.dword_5d4594_832516 = C.uint32_t(dr)
	C.dword_5d4594_832520 = C.uint32_t(dr)
	C.dword_5d4594_832524 = C.uint32_t(dr)
	C.dword_5d4594_832528 = C.uint32_t(dr)
	C.dword_5d4594_832532 = C.uint32_t(dr)
	C.dword_5d4594_832536 = C.uint32_t(dr)
}
func ctest286SetBriefState(d2576, d2956, d3008, d2476, d2484 uint32) {
	C.dword_8531A0_2576 = C.uint32_t(d2576)
	C.dword_587000_122956 = C.uint32_t(d2956)
	C.nox_xxx_aSpellphoneme_3_587000_123008 = C.uint32_t(d3008)
	C.dword_5d4594_832476 = C.uint32_t(d2476)
	C.dword_5d4594_832484 = C.uint32_t(d2484)
}
func ctest286GetBriefFlags() (uint32, uint32, uint32) {
	return uint32(C.dword_5d4594_832480), uint32(C.dword_587000_122956), uint32(C.nox_xxx_aSpellphoneme_3_587000_123008)
}
func ctest286GetQuickbarState() (uint32, uint32, uint32, uint32, uint32) {
	return uint32(C.dword_5d4594_1047548), uint32(C.dword_5d4594_1047552),
		uint32(C.dword_5d4594_1049536), uint32(C.dword_5d4594_1049504), uint32(C.dword_5d4594_1049500)
}
func ctest286SetQuickbarPtr(p unsafe.Pointer) {
	C.nox_xxx_aClosewoodengat_587000_133480 = p
}
func ctest286GetQuickbarPtr() unsafe.Pointer {
	return C.nox_xxx_aClosewoodengat_587000_133480
}
func ctest286SetQuestStage(v int32) {
	C.nox_gui_setQuestStage_450B00(C.int(v))
}
func ctest286ResetQuickbar() {
	C.dword_5d4594_1049500 = 0
	C.dword_5d4594_1049504 = 0
}
