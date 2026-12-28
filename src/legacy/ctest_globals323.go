package legacy

import "unsafe"

func g323GuiSpellSortFn(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_guiSpellSortFn_45ABC0(a1, a2))
}

func g323ToggleSpellbook() {
	nox_client_toggleSpellbook_45AC70()
}

func g323BookHide(a1 int32) int32 {
	return int32(nox_xxx_bookHideMB_45ACA0(int32(a1)))
}

func g323Book45B010(a1 int32) {
	nox_xxx_book_45B010(int32(a1))
}

func g323BookWndProc(a1, a2 int32) int32 {
	return int32(nox_xxx_bookWndProc_45B070(int32(a1), int32(a2)))
}

func g323Book45B210(a1, a2 int32) int32 {
	return int32(nox_xxx_book_45B210(int32(a1), int32(a2)))
}

func g323BookChildWndProc(a1 unsafe.Pointer, a2 uint32) int32 {
	return int32(nox_xxx_bookChildWndProcMB_45B360((*uint32)(a1), uint32(a2)))
}

func g323BookListWndProc(a1 int32, a2, a3 uint32) int32 {
	return int32(nox_xxx_bookListWndProc_45B5F0(int32(a1), uint32(a2), uint32(a3)))
}

func g323BookMoveToPage(a1 int32) int32 {
	return int32(nox_xxx_bookMoveToPage_45B930(int32(a1)))
}

func g323BookWndFn(a1 unsafe.Pointer, a2 int32, a3 uint32) int32 {
	return int32(nox_xxx_bookWndFn_45CC10((*uint32)(a1), int32(a2), uint32(a3)))
}

func g323SetBookWins(unk1 unsafe.Pointer, w944, w948, w952, animFwd, animBack, plr uint32) {
	nox_win_unk1 = (*nox_window)(unk1)
	dword_5d4594_1046944 = uint32(w944)
	dword_5d4594_1046948 = uint32(w948)
	dword_5d4594_1046952 = uint32(w952)
	dword_5d4594_1046924 = uint32(animFwd)
	dword_5d4594_1046928 = uint32(animBack)
	dword_5d4594_1047516 = uint32(plr)
	dword_5d4594_1045432 = 0
}

func g323SetBookState(toc, page, tocPage, mode, tab, locked, dnd uint32) {
	nox_xxx_aNox_cfg_0_587000_132132 = uint32(toc)
	dword_5d4594_1046932 = uint32(page)
	dword_5d4594_1046936 = uint32(tocPage)
	dword_5d4594_1046868 = uint32(mode)
	dword_5d4594_1046872 = uint32(tab)
	dword_5d4594_1047520 = uint32(locked)
	dword_5d4594_1047540 = uint32(dnd)
}

func g323GetBookState() [7]uint32 {
	return [7]uint32{
		uint32(nox_xxx_aNox_cfg_0_587000_132132),
		uint32(dword_5d4594_1046932),
		uint32(dword_5d4594_1046936),
		uint32(dword_5d4594_1046868),
		uint32(dword_5d4594_1046872),
		uint32(nox_xxx_aNox_cfg_0_587000_132136),
		uint32(dword_5d4594_1047540),
	}
}
