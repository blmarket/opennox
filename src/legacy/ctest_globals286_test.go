package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
)

var (
	ctest286_draw_calls int32
	ctest286_dummy_draw = client.NewDrawFunc("ctest286_dummy_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		add := int32(1)
		if vp != nil {
			add++
		}
		if dr != nil {
			add++
		}
		ctest286_draw_calls += add
		return 0
	})
)

// client__gui__guibrief.c
func ctest_sub_44E410() unsafe.Pointer {
	return unsafe.Pointer(sub_44E410())
}
func ctest_sub_44E8E0(a1 int32, a2 *nox_window_data) int32 {
	return sub_44E8E0(a1, a2)
}
func ctest_sub_44F0F0(a1 int32, a2 *nox_window_data) int32 {
	return sub_44F0F0(a1, a2)
}
func ctest_sub_44F300(a1 int32, a2 *nox_window_data) int32 {
	return sub_44F300(a1, a2)
}
func ctest_nox_xxx_clientQuestWinScreen_450770(a1 int32) int32 {
	return nox_xxx_clientQuestWinScreen_450770(a1)
}
func ctest_nox_client_showQuestBriefing2_450980(a1 *questBriefingMsg, a2 int32) int32 {
	return nox_client_showQuestBriefing2_450980(a1, a2)
}
func ctest_nox_client_showQuestBriefing_450A30(a1 *questBriefingMsg, a2 int32) int32 {
	return nox_client_showQuestBriefing_450A30(a1, a2)
}

// client__gui__guispell.c
func ctest_nox_xxx_spellPutInBox_45DEB0(a1 unsafe.Pointer, a2, a3, a4 int32) int32 {
	return nox_xxx_spellPutInBox_45DEB0((*int32)(a1), a2, a3, a4)
}
func ctest_nox_client_buildTrap_45E040() {
	nox_client_buildTrap_45E040()
}
func ctest_nox_xxx_quickBarCreate_45E190() int32 {
	return nox_xxx_quickBarCreate_45E190()
}
func ctest_nox_xxx_quickbarButtonBook_45F3F0() int32 {
	return nox_xxx_quickbarButtonBook_45F3F0()
}
func ctest_sub_45F480(a1 *nox_window) int32 {
	return sub_45F480(a1)
}
func ctest_sub_45F9B0(a1 *nox_window) int32 {
	return sub_45F9B0(a1)
}
func ctest_nox_xxx_quickbarDraw_45FAC0(a1 *nox_window) int32 {
	return nox_xxx_quickbarDraw_45FAC0(a1)
}
func ctest_nox_xxx_quickBarDrawFn_45FBD0(yTop int32) int32 {
	return nox_xxx_quickBarDrawFn_45FBD0(yTop)
}
func ctest_nox_xxx_quickBarWarriorDraw_45FDE0(yTop int32) int32 {
	return nox_xxx_quickBarWarriorDraw_45FDE0(yTop)
}
func ctest_sub_460070() int32 {
	return sub_460070()
}
func ctest_nox_xxx_quickbarAddTrap_460EC0(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_quickbarAddTrap_460EC0(a1))
}

// Helpers
func ctest286Malloc(n int) unsafe.Pointer { return alloc.AllocPinned(1, uintptr(n)) }
func ctest286Free(p unsafe.Pointer)       { alloc.FreePinned(p) }
func ctest286InitDummyDr(p unsafe.Pointer) {
	*(*unsafe.Pointer)(unsafe.Add(p, 300)) = unsafe.Pointer(ctest286_dummy_draw)
}
func ctest286ResetDrawCalls()     { ctest286_draw_calls = 0 }
func ctest286GetDrawCalls() int32 { return ctest286_draw_calls }
func ctest286SetBriefDrawables(dr uint32) {
	dword_5d4594_832492 = dr
	dword_5d4594_832496 = dr
	dword_5d4594_832500 = dr
	dword_5d4594_832504 = dr
	dword_5d4594_832508 = dr
	dword_5d4594_832512 = dr
	dword_5d4594_832516 = dr
	dword_5d4594_832520 = dr
	dword_5d4594_832524 = dr
	dword_5d4594_832528 = dr
	dword_5d4594_832532 = dr
	dword_5d4594_832536 = dr
}
func ctest286SetBriefState(d2576, d2956, d3008, d2476, d2484 uint32) {
	dword_8531A0_2576 = d2576
	dword_587000_122956 = d2956
	nox_xxx_aSpellphoneme_3_587000_123008 = d3008
	dword_5d4594_832476 = d2476
	dword_5d4594_832484 = d2484
}
func ctest286GetBriefFlags() (uint32, uint32, uint32) {
	return dword_5d4594_832480, dword_587000_122956, nox_xxx_aSpellphoneme_3_587000_123008
}
func ctest286GetQuickbarState() (uint32, uint32, uint32, uint32, uint32) {
	return dword_5d4594_1047548, dword_5d4594_1047552,
		dword_5d4594_1049536, dword_5d4594_1049504, dword_5d4594_1049500
}
func ctest286SetQuickbarPtr(p unsafe.Pointer) {
	nox_xxx_aClosewoodengat_587000_133480 = p
}
func ctest286GetQuickbarPtr() unsafe.Pointer {
	return nox_xxx_aClosewoodengat_587000_133480
}
func ctest286SetQuestStage(v int32) {
	nox_gui_setQuestStage_450B00(v)
}
func ctest286ResetQuickbar() {
	dword_5d4594_1049500 = 0
	dword_5d4594_1049504 = 0
}
