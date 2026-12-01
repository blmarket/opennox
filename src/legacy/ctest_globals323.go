package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2.h"
#include "client__gui__window.h"
#include "client__gui__guibook.h"
#include "client__drawable__drawable.h"

extern nox_window* nox_win_unk1;
extern uint32_t dword_5d4594_1046656;
extern uint32_t dword_5d4594_1046864;
extern uint32_t dword_5d4594_1046868;
extern uint32_t dword_5d4594_1046872;
extern uint32_t dword_5d4594_1046924;
extern uint32_t dword_5d4594_1046928;
extern uint32_t dword_5d4594_1046932;
extern uint32_t dword_5d4594_1046936;
extern uint32_t dword_5d4594_1046944;
extern uint32_t dword_5d4594_1046948;
extern uint32_t dword_5d4594_1046952;
extern uint32_t dword_5d4594_1047512;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1047520;
extern uint32_t dword_5d4594_1047528;
extern uint32_t dword_5d4594_1047532;
extern uint32_t dword_5d4594_1047536;
extern uint32_t dword_5d4594_1047540;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132132;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132136;
extern uint32_t dword_5d4594_1045432;
*/
import "C"
import "unsafe"

func g323GuiSpellSortFn(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_guiSpellSortFn_45ABC0(a1, a2))
}

func g323ToggleSpellbook() {
	C.nox_client_toggleSpellbook_45AC70()
}

func g323BookHide(a1 int32) int32 {
	return int32(C.nox_xxx_bookHideMB_45ACA0(C.int(a1)))
}

func g323Book45B010(a1 int32) {
	C.nox_xxx_book_45B010(C.int(a1))
}

func g323BookWndProc(a1, a2 int32) int32 {
	return int32(C.nox_xxx_bookWndProc_45B070(C.int(a1), C.int(a2)))
}

func g323Book45B210(a1, a2 int32) int32 {
	return int32(C.nox_xxx_book_45B210(C.int(a1), C.int(a2)))
}

func g323BookChildWndProc(a1 unsafe.Pointer, a2 uint32) int32 {
	return int32(C.nox_xxx_bookChildWndProcMB_45B360((*C.uint32_t)(a1), C.uint(a2)))
}

func g323BookListWndProc(a1 int32, a2, a3 uint32) int32 {
	return int32(C.nox_xxx_bookListWndProc_45B5F0(C.int(a1), C.uint(a2), C.uint(a3)))
}

func g323BookMoveToPage(a1 int32) int32 {
	return int32(C.nox_xxx_bookMoveToPage_45B930(C.int(a1)))
}

func g323BookWndFn(a1 unsafe.Pointer, a2 int32, a3 uint32) int32 {
	return int32(C.nox_xxx_bookWndFn_45CC10((*C.uint32_t)(a1), C.int(a2), C.uint(a3)))
}

func g323SetBookWins(unk1 unsafe.Pointer, w944, w948, w952, animFwd, animBack, plr uint32) {
	C.nox_win_unk1 = (*C.nox_window)(unk1)
	C.dword_5d4594_1046944 = C.uint32_t(w944)
	C.dword_5d4594_1046948 = C.uint32_t(w948)
	C.dword_5d4594_1046952 = C.uint32_t(w952)
	C.dword_5d4594_1046924 = C.uint32_t(animFwd)
	C.dword_5d4594_1046928 = C.uint32_t(animBack)
	C.dword_5d4594_1047516 = C.uint32_t(plr)
	C.dword_5d4594_1045432 = 0
}

func g323SetBookState(toc, page, tocPage, mode, tab, locked, dnd uint32) {
	C.nox_xxx_aNox_cfg_0_587000_132132 = C.uint32_t(toc)
	C.dword_5d4594_1046932 = C.uint32_t(page)
	C.dword_5d4594_1046936 = C.uint32_t(tocPage)
	C.dword_5d4594_1046868 = C.uint32_t(mode)
	C.dword_5d4594_1046872 = C.uint32_t(tab)
	C.dword_5d4594_1047520 = C.uint32_t(locked)
	C.dword_5d4594_1047540 = C.uint32_t(dnd)
}

func g323GetBookState() [7]uint32 {
	return [7]uint32{
		uint32(C.nox_xxx_aNox_cfg_0_587000_132132),
		uint32(C.dword_5d4594_1046932),
		uint32(C.dword_5d4594_1046936),
		uint32(C.dword_5d4594_1046868),
		uint32(C.dword_5d4594_1046872),
		uint32(C.nox_xxx_aNox_cfg_0_587000_132136),
		uint32(C.dword_5d4594_1047540),
	}
}
