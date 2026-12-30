package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

// Permanent typed descriptors for gui.Window proc (field93/field94), draw, and tooltip callbacks.
var (
	winProc_nox_client_wndQuestBriefProc_44E630           *gui.WindowProcFunc
	winProc_nox_xxx_Proc_46F070                           *gui.WindowProcFunc
	winProc_nox_xxx_XorEaxEaxSub_464BA0                   *gui.WindowProcFunc
	winProc_nox_xxx_bookChildWndProcMB_45B360             *gui.WindowProcFunc
	winDraw_nox_xxx_bookDrawFn_45C7D0                     *gui.WindowDrawCallback
	winDraw_nox_xxx_bookDrawIconFn_45CB30                 *gui.WindowDrawCallback
	winDraw_nox_xxx_bookDrawList_45BD40                   *gui.WindowDrawCallback
	winProc_nox_xxx_bookListWndProc_45B5F0                *gui.WindowProcFunc
	winProc_nox_xxx_bookWndFn_45CC10                      *gui.WindowProcFunc
	winProc_nox_xxx_bookWndProc_45B070                    *gui.WindowProcFunc
	winProc_nox_xxx_book_45B210                           *gui.WindowProcFunc
	winDraw_nox_xxx_book_45BD30                           *gui.WindowDrawCallback
	winTooltip_nox_xxx_book_45CF00                        *gui.WindowTooltipFunc
	winProc_nox_xxx_clientOrderCreature_4C2A60            *gui.WindowProcFunc
	winDraw_nox_xxx_drawHealthManaBar_471C00              *gui.WindowDrawCallback
	winDraw_nox_xxx_guiBottleSlotDrawFn_471A80            *gui.WindowDrawCallback
	winProc_nox_xxx_guiBottleSlotProc_471B90              *gui.WindowProcFunc
	winDraw_nox_xxx_guiChatMode_4456E0                    *gui.WindowDrawCallback
	winProc_nox_xxx_guiDialog_479B00                      *gui.WindowProcFunc
	winDraw_nox_xxx_guiDrawSummonBox_4C1FE0               *gui.WindowDrawCallback
	winDraw_nox_xxx_guiHealthManaTubeDraw_471D10          *gui.WindowDrawCallback
	winProc_nox_xxx_guiHealthManaTubeProc_472100          *gui.WindowProcFunc
	winProc_nox_xxx_guiKick_48D0A0                        *gui.WindowProcFunc
	winProc_nox_xxx_guiServerOptionsProcPre_4585D0        *gui.WindowProcFunc
	winProc_nox_xxx_guiServerOptionsProc_458590           *gui.WindowProcFunc
	winDraw_nox_xxx_inventoryDrawAllMB_463430             *gui.WindowDrawCallback
	winDraw_nox_xxx_inventoryDrawProc_466580              *gui.WindowDrawCallback
	winProc_nox_xxx_inventoryWndProc_464BB0               *gui.WindowProcFunc
	winTooltip_nox_xxx_inventroryOnHovewerSub_4667E0      *gui.WindowTooltipFunc
	winProc_nox_xxx_menuGameOnButton_445840               *gui.WindowProcFunc
	winDraw_nox_xxx_movEax1Sub_4661C0                     *gui.WindowDrawCallback
	winTooltip_nox_xxx_options_457AA0                     *gui.WindowTooltipFunc
	winTooltip_nox_xxx_options_457B00                     *gui.WindowTooltipFunc
	winDraw_nox_xxx_quickBarDrawFn_45FBD0                 *gui.WindowDrawCallback
	winDraw_nox_xxx_quickBarWarriorDraw_45FDE0            *gui.WindowDrawCallback
	winProc_nox_xxx_quickBarWnd_45EF50                    *gui.WindowProcFunc
	winDraw_nox_xxx_quickbarButtonBookDraw_45EF30         *gui.WindowDrawCallback
	winProc_nox_xxx_quickbarButtonBookWnd_45F450          *gui.WindowProcFunc
	winTooltip_nox_xxx_quickbarButtonBook_45F3F0          *gui.WindowTooltipFunc
	winDraw_nox_xxx_quickbarDrawFn_460000                 *gui.WindowDrawCallback
	winDraw_nox_xxx_quickbarDraw_45FAC0                   *gui.WindowDrawCallback
	winProc_nox_xxx_quickbarTrapButtonProc_45F7A0         *gui.WindowProcFunc
	winProc_nox_xxx_quickbarTrapProc_45FB90               *gui.WindowProcFunc
	winDraw_nox_xxx_quickbarTrapUpDownDraw_45F6F0         *gui.WindowDrawCallback
	winProc_nox_xxx_quickbarTrapUpDownProc_45F630         *gui.WindowProcFunc
	winProc_nox_xxx_quickbar_45F8D0                       *gui.WindowProcFunc
	winProc_nox_xxx_windowAccessProc_454BA0               *gui.WindowProcFunc
	winProc_nox_xxx_windowAdvancedServProc_4BDDB0         *gui.WindowProcFunc
	winProc_nox_xxx_windowMplayFilterProc_489E70          *gui.WindowProcFunc
	winProc_nox_xxx_windowMultiplayerSub_439E70           *gui.WindowProcFunc
	winProc_nox_xxx_windowOptionsProc_4ADF30              *gui.WindowProcFunc
	winDraw_nox_xxx_windowServerOptionsDrawProc_458500    *gui.WindowDrawCallback
	winProc_nox_xxx_windowServerOptionsGeneralProc_4AD5D0 *gui.WindowProcFunc
	winDraw_nox_xxx_wndEditDrawNoImage_488160             *gui.WindowDrawCallback
	winDraw_nox_xxx_wndEditDrawWithImage_488870           *gui.WindowDrawCallback
	winProc_nox_xxx_wndEditProcPre_488710                 *gui.WindowProcFunc
	winProc_nox_xxx_wndEditProc_487D70                    *gui.WindowProcFunc
	winDraw_nox_xxx_wndListboxDrawNoImage_4A3C50          *gui.WindowDrawCallback
	winDraw_nox_xxx_wndListboxDrawWithImage_4A3FC0        *gui.WindowDrawCallback
	winProc_nox_xxx_wndListboxProcPre_4A30D0              *gui.WindowProcFunc
	winProc_nox_xxx_wndListboxProcWithData10_4A2DE0       *gui.WindowProcFunc
	winProc_nox_xxx_wndListboxProcWithoutData10_4A28E0    *gui.WindowProcFunc
	winProc_nox_xxx_wndProc_44E6E0                        *gui.WindowProcFunc
	winDraw_nox_xxx_wndRadioButtonDrawNoImg_4A8820        *gui.WindowDrawCallback
	winDraw_nox_xxx_wndRadioButtonDraw_4A8A20             *gui.WindowDrawCallback
	winProc_nox_xxx_wndRadioButtonProcPre_4A93C0          *gui.WindowProcFunc
	winProc_nox_xxx_wndRadioButtonProc_4A84E0             *gui.WindowProcFunc
	winProc_nox_xxx_wndScrollBoxDraw_4B4BA0               *gui.WindowProcFunc
	winDraw_nox_xxx_wndScrollBoxDraw_4B5540               *gui.WindowDrawCallback
	winDraw_nox_xxx_wndScrollBoxDraw_4B5620               *gui.WindowDrawCallback
	winProc_nox_xxx_wndScrollBoxProc_4B5320               *gui.WindowProcFunc
	winProc_nox_xxx_wndSummonBigButtonProc_4C24B0         *gui.WindowProcFunc
	winProc_nox_xxx_wndSummonProc_4C2B10                  *gui.WindowProcFunc
	winProc_nox_xxx_wnd_49C760                            *gui.WindowProcFunc
	winDraw_sub_438C80                                    *gui.WindowDrawCallback
	winDraw_sub_438E30                                    *gui.WindowDrawCallback
	winProc_sub_438EF0                                    *gui.WindowProcFunc
	winProc_sub_439050                                    *gui.WindowProcFunc
	winProc_sub_439D00                                    *gui.WindowProcFunc
	winProc_sub_4466C0                                    *gui.WindowProcFunc
	winDraw_sub_44E6F0                                    *gui.WindowDrawCallback
	winDraw_sub_44E8D0                                    *gui.WindowDrawCallback
	winDraw_sub_453350                                    *gui.WindowDrawCallback
	winProc_sub_4533D0                                    *gui.WindowProcFunc
	winDraw_sub_453B80                                    *gui.WindowDrawCallback
	winProc_sub_453C00                                    *gui.WindowProcFunc
	winDraw_sub_454A90                                    *gui.WindowDrawCallback
	winDraw_sub_455CD0                                    *gui.WindowDrawCallback
	winDraw_sub_4560D0                                    *gui.WindowDrawCallback
	winDraw_sub_456640                                    *gui.WindowDrawCallback
	winProc_sub_4567C0                                    *gui.WindowProcFunc
	winProc_sub_45EF40                                    *gui.WindowProcFunc
	winTooltip_sub_45F480                                 *gui.WindowTooltipFunc
	winProc_sub_45F520                                    *gui.WindowProcFunc
	winDraw_sub_45F5D0                                    *gui.WindowDrawCallback
	winDraw_sub_45F8F0                                    *gui.WindowDrawCallback
	winDraw_sub_45F9B0                                    *gui.WindowDrawCallback
	winDraw_sub_4625D0                                    *gui.WindowDrawCallback
	winProc_sub_464770                                    *gui.WindowProcFunc
	winProc_sub_464BD0                                    *gui.WindowProcFunc
	winTooltip_sub_466160                                 *gui.WindowTooltipFunc
	winTooltip_sub_4661D0                                 *gui.WindowTooltipFunc
	winProc_sub_466220                                    *gui.WindowProcFunc
	winProc_sub_466550                                    *gui.WindowProcFunc
	winTooltip_sub_466620                                 *gui.WindowTooltipFunc
	winProc_sub_466BA0                                    *gui.WindowProcFunc
	winProc_sub_466BF0                                    *gui.WindowProcFunc
	winTooltip_sub_466E20                                 *gui.WindowTooltipFunc
	winDraw_sub_466F50                                    *gui.WindowDrawCallback
	winDraw_sub_46A5D0                                    *gui.WindowDrawCallback
	winProc_sub_46A7E0                                    *gui.WindowProcFunc
	winProc_sub_46A820                                    *gui.WindowProcFunc
	winProc_sub_46F060                                    *gui.WindowProcFunc
	winDraw_sub_46F080                                    *gui.WindowDrawCallback
	winProc_sub_470E90                                    *gui.WindowProcFunc
	winDraw_sub_470F40_draw                               *gui.WindowDrawCallback
	winTooltip_sub_4710B0                                 *gui.WindowTooltipFunc
	winDraw_sub_471250                                    *gui.WindowDrawCallback
	winDraw_sub_471450                                    *gui.WindowDrawCallback
	winDraw_sub_476E90                                    *gui.WindowDrawCallback
	winProc_sub_478480                                    *gui.WindowProcFunc
	winProc_sub_478650                                    *gui.WindowProcFunc
	winDraw_sub_478970                                    *gui.WindowDrawCallback
	winTooltip_sub_478E50                                 *gui.WindowTooltipFunc
	winProc_sub_479BE0                                    *gui.WindowProcFunc
	winDraw_sub_479C40                                    *gui.WindowDrawCallback
	winDraw_sub_479CB0                                    *gui.WindowDrawCallback
	winTooltip_sub_479D00                                 *gui.WindowTooltipFunc
	winDraw_sub_48C9F0                                    *gui.WindowDrawCallback
	winProc_sub_49B420                                    *gui.WindowProcFunc
	winProc_sub_49CA60                                    *gui.WindowProcFunc
	winProc_sub_4A18E0                                    *gui.WindowProcFunc
	winDraw_sub_4A22A0                                    *gui.WindowDrawCallback
	winDraw_sub_4A49D0                                    *gui.WindowDrawCallback
	winProc_sub_4A4A20                                    *gui.WindowProcFunc
	winDraw_sub_4A6D20                                    *gui.WindowDrawCallback
	winDraw_sub_4A6DC0                                    *gui.WindowDrawCallback
	winProc_sub_4A7270                                    *gui.WindowProcFunc
	winProc_sub_4A7330                                    *gui.WindowProcFunc
	winProc_sub_4AABE0                                    *gui.WindowProcFunc
	winProc_sub_4AB340                                    *gui.WindowProcFunc
	winProc_sub_4AB390                                    *gui.WindowProcFunc
	winDraw_sub_4AB420                                    *gui.WindowDrawCallback
	winDraw_sub_4AD570                                    *gui.WindowDrawCallback
	winDraw_sub_4ADEF0                                    *gui.WindowDrawCallback
	winProc_sub_4B4860                                    *gui.WindowProcFunc
	winProc_sub_4B5010                                    *gui.WindowProcFunc
	winDraw_sub_4B51E0                                    *gui.WindowDrawCallback
	winDraw_sub_4B52C0                                    *gui.WindowDrawCallback
	winProc_sub_4BDDA0                                    *gui.WindowProcFunc
	winProc_sub_4BE320                                    *gui.WindowProcFunc
	winProc_sub_4BE330                                    *gui.WindowProcFunc
	winProc_sub_4BFCD0                                    *gui.WindowProcFunc
	winProc_sub_4BFDD0                                    *gui.WindowProcFunc
	winDraw_sub_4C0030                                    *gui.WindowDrawCallback
	winProc_sub_4C01C0                                    *gui.WindowProcFunc
	winProc_sub_4C0630                                    *gui.WindowProcFunc
	winProc_sub_4C0C90                                    *gui.WindowProcFunc
	winDraw_sub_4C0D00                                    *gui.WindowDrawCallback
	winTooltip_sub_4C1120                                 *gui.WindowTooltipFunc
	winDraw_sub_4C24A0                                    *gui.WindowDrawCallback
	winDraw_sub_4C26F0                                    *gui.WindowDrawCallback
	winDraw_sub_4C27F0                                    *gui.WindowDrawCallback
	winProc_sub_4C2BD0                                    *gui.WindowProcFunc
	winProc_sub_4C2BE0                                    *gui.WindowProcFunc
	winTooltip_sub_4C2C20                                 *gui.WindowTooltipFunc
	winTooltip_sub_4C2CE0                                 *gui.WindowTooltipFunc
	winDraw_sub_4C3410                                    *gui.WindowDrawCallback
	winProc_sub_4C3A60                                    *gui.WindowProcFunc
	winProc_sub_4C3A90                                    *gui.WindowProcFunc
	winProc_sub_4C3CD0                                    *gui.WindowProcFunc
	winProc_sub_4C3EB0                                    *gui.WindowProcFunc
	winProc_sub_4CAF80                                    *gui.WindowProcFunc
	winDraw_sub_4CAFF0                                    *gui.WindowDrawCallback
	winDraw_sub_4CB1A0                                    *gui.WindowDrawCallback
	winProc_sub_4CBE70                                    *gui.WindowProcFunc
	winProc_sub_4CBF60                                    *gui.WindowProcFunc
	winProc_sub_4CC140                                    *gui.WindowProcFunc
	winProc_sub_4CC170                                    *gui.WindowProcFunc
	winDraw_sub_4CEED0                                    *gui.WindowDrawCallback
	winProc_sub_4CF060                                    *gui.WindowProcFunc
)

func init() {
	winProc_nox_client_wndQuestBriefProc_44E630 = gui.NewWindowProcFunc("nox_client_wndQuestBriefProc_44E630", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_client_wndQuestBriefProc_44E630(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winProc_nox_xxx_Proc_46F070 = gui.NewWindowProcFunc("nox_xxx_Proc_46F070", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_Proc_46F070()))
	})
	winProc_nox_xxx_XorEaxEaxSub_464BA0 = gui.NewWindowProcFunc("nox_xxx_XorEaxEaxSub_464BA0", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_XorEaxEaxSub_464BA0()))
	})
	winProc_nox_xxx_bookChildWndProcMB_45B360 = gui.NewWindowProcFunc("nox_xxx_bookChildWndProcMB_45B360", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_bookChildWndProcMB_45B360((*uint32)(win.C()), ev)))
	})
	winDraw_nox_xxx_bookDrawFn_45C7D0 = gui.NewWindowDrawFunc("nox_xxx_bookDrawFn_45C7D0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_bookDrawFn_45C7D0((*nox_window)(win.C())))
	})
	winDraw_nox_xxx_bookDrawIconFn_45CB30 = gui.NewWindowDrawFunc("nox_xxx_bookDrawIconFn_45CB30", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_bookDrawIconFn_45CB30((*nox_window)(win.C())))
	})
	winDraw_nox_xxx_bookDrawList_45BD40 = gui.NewWindowDrawFunc("nox_xxx_bookDrawList_45BD40", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_bookDrawList_45BD40((*nox_window)(win.C())))
	})
	winProc_nox_xxx_bookListWndProc_45B5F0 = gui.NewWindowProcFunc("nox_xxx_bookListWndProc_45B5F0", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_bookListWndProc_45B5F0((*nox_window)(win.C()), ev, uint32(a1))))
	})
	winProc_nox_xxx_bookWndFn_45CC10 = gui.NewWindowProcFunc("nox_xxx_bookWndFn_45CC10", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_bookWndFn_45CC10((*uint32)(win.C()), int32(ev), uint32(a1))))
	})
	winProc_nox_xxx_bookWndProc_45B070 = gui.NewWindowProcFunc("nox_xxx_bookWndProc_45B070", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_bookWndProc_45B070(int32(uintptr(win.C())), int32(ev))))
	})
	winProc_nox_xxx_book_45B210 = gui.NewWindowProcFunc("nox_xxx_book_45B210", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_book_45B210(int32(uintptr(win.C())), int32(ev))))
	})
	winDraw_nox_xxx_book_45BD30 = gui.NewWindowDrawFunc("nox_xxx_book_45BD30", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_book_45BD30(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winTooltip_nox_xxx_book_45CF00 = gui.NewWindowTooltipFunc("nox_xxx_book_45CF00", func(win *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = nox_xxx_book_45CF00((*uint32)(win.C()))
	})
	winProc_nox_xxx_clientOrderCreature_4C2A60 = gui.NewWindowProcFunc("nox_xxx_clientOrderCreature_4C2A60", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(win.C()), ev)))
	})
	winDraw_nox_xxx_drawHealthManaBar_471C00 = gui.NewWindowDrawFunc("nox_xxx_drawHealthManaBar_471C00", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_drawHealthManaBar_471C00(int32(uintptr(win.C()))))
	})
	winDraw_nox_xxx_guiBottleSlotDrawFn_471A80 = gui.NewWindowDrawFunc("nox_xxx_guiBottleSlotDrawFn_471A80", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_guiBottleSlotDrawFn_471A80((*nox_window)(win.C())))
	})
	winProc_nox_xxx_guiBottleSlotProc_471B90 = gui.NewWindowProcFunc("nox_xxx_guiBottleSlotProc_471B90", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_guiBottleSlotProc_471B90((*bottleSlotWin158)(win.C()), int32(ev))))
	})
	winDraw_nox_xxx_guiChatMode_4456E0 = gui.NewWindowDrawFunc("nox_xxx_guiChatMode_4456E0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_guiChatMode_4456E0((*int32)(win.C())))
	})
	winProc_nox_xxx_guiDialog_479B00 = gui.NewWindowProcFunc("nox_xxx_guiDialog_479B00", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_guiDialog_479B00(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_nox_xxx_guiDrawSummonBox_4C1FE0 = gui.NewWindowDrawFunc("nox_xxx_guiDrawSummonBox_4C1FE0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_guiDrawSummonBox_4C1FE0((*uint32)(win.C())))
	})
	winDraw_nox_xxx_guiHealthManaTubeDraw_471D10 = gui.NewWindowDrawFunc("nox_xxx_guiHealthManaTubeDraw_471D10", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_guiHealthManaTubeDraw_471D10((*nox_window)(win.C())))
	})
	winProc_nox_xxx_guiHealthManaTubeProc_472100 = gui.NewWindowProcFunc("nox_xxx_guiHealthManaTubeProc_472100", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_guiHealthManaTubeProc_472100(int32(uintptr(win.C())), int32(ev))))
	})
	winProc_nox_xxx_guiKick_48D0A0 = gui.NewWindowProcFunc("nox_xxx_guiKick_48D0A0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_guiKick_48D0A0(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_guiServerOptionsProcPre_4585D0 = gui.NewWindowProcFunc("nox_xxx_guiServerOptionsProcPre_4585D0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_guiServerOptionsProcPre_4585D0(int32(uintptr(win.C())), ev, int32(a1), int32(a2))))
	})
	winProc_nox_xxx_guiServerOptionsProc_458590 = gui.NewWindowProcFunc("nox_xxx_guiServerOptionsProc_458590", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_guiServerOptionsProc_458590(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winDraw_nox_xxx_inventoryDrawAllMB_463430 = gui.NewWindowDrawFunc("nox_xxx_inventoryDrawAllMB_463430", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_inventoryDrawAllMB_463430((*nox_window)(win.C())))
	})
	winDraw_nox_xxx_inventoryDrawProc_466580 = gui.NewWindowDrawFunc("nox_xxx_inventoryDrawProc_466580", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_inventoryDrawProc_466580((*nox_window)(win.C())))
	})
	winProc_nox_xxx_inventoryWndProc_464BB0 = gui.NewWindowProcFunc("nox_xxx_inventoryWndProc_464BB0", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_inventoryWndProc_464BB0(int32(uintptr(win.C())), int32(ev))))
	})
	winTooltip_nox_xxx_inventroryOnHovewerSub_4667E0 = gui.NewWindowTooltipFunc("nox_xxx_inventroryOnHovewerSub_4667E0", func(win *gui.Window, draw *gui.WindowData, a1 uintptr) {
		_ = nox_xxx_inventroryOnHovewerSub_4667E0(int32(uintptr(win.C())), int32(uintptr(draw.C())), uint32(a1))
	})
	winProc_nox_xxx_menuGameOnButton_445840 = gui.NewWindowProcFunc("nox_xxx_menuGameOnButton_445840", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_menuGameOnButton_445840((*nox_window)(win.C()), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_nox_xxx_movEax1Sub_4661C0 = gui.NewWindowDrawFunc("nox_xxx_movEax1Sub_4661C0", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_movEax1Sub_4661C0())
	})
	winTooltip_nox_xxx_options_457AA0 = gui.NewWindowTooltipFunc("nox_xxx_options_457AA0", func(win *gui.Window, draw *gui.WindowData, _ uintptr) {
		_ = nox_xxx_options_457AA0(int32(uintptr(win.C())), (*uint8)(draw.C()))
	})
	winTooltip_nox_xxx_options_457B00 = gui.NewWindowTooltipFunc("nox_xxx_options_457B00", func(win *gui.Window, draw *gui.WindowData, _ uintptr) {
		_ = nox_xxx_options_457B00(int32(uintptr(win.C())), (*uint8)(draw.C()))
	})
	winDraw_nox_xxx_quickBarDrawFn_45FBD0 = gui.NewWindowDrawFunc("nox_xxx_quickBarDrawFn_45FBD0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_quickBarDrawFn_45FBD0(int32(uintptr(win.C()))))
	})
	winDraw_nox_xxx_quickBarWarriorDraw_45FDE0 = gui.NewWindowDrawFunc("nox_xxx_quickBarWarriorDraw_45FDE0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_quickBarWarriorDraw_45FDE0(int32(uintptr(win.C()))))
	})
	winProc_nox_xxx_quickBarWnd_45EF50 = gui.NewWindowProcFunc("nox_xxx_quickBarWnd_45EF50", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_quickBarWnd_45EF50(int32(uintptr(win.C())), int32(ev), uint32(a1))))
	})
	winDraw_nox_xxx_quickbarButtonBookDraw_45EF30 = gui.NewWindowDrawFunc("nox_xxx_quickbarButtonBookDraw_45EF30", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_quickbarButtonBookDraw_45EF30())
	})
	winProc_nox_xxx_quickbarButtonBookWnd_45F450 = gui.NewWindowProcFunc("nox_xxx_quickbarButtonBookWnd_45F450", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_quickbarButtonBookWnd_45F450(int32(uintptr(win.C())), ev)))
	})
	winTooltip_nox_xxx_quickbarButtonBook_45F3F0 = gui.NewWindowTooltipFunc("nox_xxx_quickbarButtonBook_45F3F0", func(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = nox_xxx_quickbarButtonBook_45F3F0()
	})
	winDraw_nox_xxx_quickbarDrawFn_460000 = gui.NewWindowDrawFunc("nox_xxx_quickbarDrawFn_460000", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_quickbarDrawFn_460000())
	})
	winDraw_nox_xxx_quickbarDraw_45FAC0 = gui.NewWindowDrawFunc("nox_xxx_quickbarDraw_45FAC0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_quickbarDraw_45FAC0((*nox_window)(win.C())))
	})
	winProc_nox_xxx_quickbarTrapButtonProc_45F7A0 = gui.NewWindowProcFunc("nox_xxx_quickbarTrapButtonProc_45F7A0", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_quickbarTrapButtonProc_45F7A0((*uint32)(win.C()), ev, uint32(a1))))
	})
	winProc_nox_xxx_quickbarTrapProc_45FB90 = gui.NewWindowProcFunc("nox_xxx_quickbarTrapProc_45FB90", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_quickbarTrapProc_45FB90((*nox_window)(win.C()), ev, int32(a1), int32(a2))))
	})
	winDraw_nox_xxx_quickbarTrapUpDownDraw_45F6F0 = gui.NewWindowDrawFunc("nox_xxx_quickbarTrapUpDownDraw_45F6F0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(nox_xxx_quickbarTrapUpDownDraw_45F6F0((*uint32)(win.C())))
	})
	winProc_nox_xxx_quickbarTrapUpDownProc_45F630 = gui.NewWindowProcFunc("nox_xxx_quickbarTrapUpDownProc_45F630", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_quickbarTrapUpDownProc_45F630((*nox_window)(win.C()), ev)))
	})
	winProc_nox_xxx_quickbar_45F8D0 = gui.NewWindowProcFunc("nox_xxx_quickbar_45F8D0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_quickbar_45F8D0(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winProc_nox_xxx_windowAccessProc_454BA0 = gui.NewWindowProcFunc("nox_xxx_windowAccessProc_454BA0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_windowAccessProc_454BA0(int32(uintptr(win.C())), int32(ev), (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_windowAdvancedServProc_4BDDB0 = gui.NewWindowProcFunc("nox_xxx_windowAdvancedServProc_4BDDB0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_windowAdvancedServProc_4BDDB0(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_windowMplayFilterProc_489E70 = gui.NewWindowProcFunc("nox_xxx_windowMplayFilterProc_489E70", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_windowMplayFilterProc_489E70(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_windowMultiplayerSub_439E70 = gui.NewWindowProcFunc("nox_xxx_windowMultiplayerSub_439E70", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_windowMultiplayerSub_439E70(int32(uintptr(win.C())), ev, (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_windowOptionsProc_4ADF30 = gui.NewWindowProcFunc("nox_xxx_windowOptionsProc_4ADF30", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_windowOptionsProc_4ADF30(int32(uintptr(win.C())), int32(ev), (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_nox_xxx_windowServerOptionsDrawProc_458500 = gui.NewWindowDrawFunc("nox_xxx_windowServerOptionsDrawProc_458500", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_windowServerOptionsDrawProc_458500((*nox_window)(win.C()), int32(uintptr(draw.C()))))
	})
	winProc_nox_xxx_windowServerOptionsGeneralProc_4AD5D0 = gui.NewWindowProcFunc("nox_xxx_windowServerOptionsGeneralProc_4AD5D0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_windowServerOptionsGeneralProc_4AD5D0(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_nox_xxx_wndEditDrawNoImage_488160 = gui.NewWindowDrawFunc("nox_xxx_wndEditDrawNoImage_488160", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndEditDrawNoImage_488160((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winDraw_nox_xxx_wndEditDrawWithImage_488870 = gui.NewWindowDrawFunc("nox_xxx_wndEditDrawWithImage_488870", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndEditDrawWithImage_488870((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winProc_nox_xxx_wndEditProcPre_488710 = gui.NewWindowProcFunc("nox_xxx_wndEditProcPre_488710", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndEditProcPre_488710(int32(uintptr(win.C())), ev, (*uint16)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_wndEditProc_487D70 = gui.NewWindowProcFunc("nox_xxx_wndEditProc_487D70", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndEditProc_487D70((*nox_window)(win.C()), int32(ev), int32(a1), int32(a2))))
	})
	winDraw_nox_xxx_wndListboxDrawNoImage_4A3C50 = gui.NewWindowDrawFunc("nox_xxx_wndListboxDrawNoImage_4A3C50", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndListboxDrawNoImage_4A3C50((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winDraw_nox_xxx_wndListboxDrawWithImage_4A3FC0 = gui.NewWindowDrawFunc("nox_xxx_wndListboxDrawWithImage_4A3FC0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndListboxDrawWithImage_4A3FC0((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winProc_nox_xxx_wndListboxProcPre_4A30D0 = gui.NewWindowProcFunc("nox_xxx_wndListboxProcPre_4A30D0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(win.C()), ev, uint32(a1), int32(a2))))
	})
	winProc_nox_xxx_wndListboxProcWithData10_4A2DE0 = gui.NewWindowProcFunc("nox_xxx_wndListboxProcWithData10_4A2DE0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndListboxProcWithData10_4A2DE0(int32(uintptr(win.C())), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_nox_xxx_wndListboxProcWithoutData10_4A28E0 = gui.NewWindowProcFunc("nox_xxx_wndListboxProcWithoutData10_4A28E0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndListboxProcWithoutData10_4A28E0((*uint32)(win.C()), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_nox_xxx_wndProc_44E6E0 = gui.NewWindowProcFunc("nox_xxx_wndProc_44E6E0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndProc_44E6E0(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winDraw_nox_xxx_wndRadioButtonDrawNoImg_4A8820 = gui.NewWindowDrawFunc("nox_xxx_wndRadioButtonDrawNoImg_4A8820", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndRadioButtonDrawNoImg_4A8820(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winDraw_nox_xxx_wndRadioButtonDraw_4A8A20 = gui.NewWindowDrawFunc("nox_xxx_wndRadioButtonDraw_4A8A20", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndRadioButtonDraw_4A8A20(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winProc_nox_xxx_wndRadioButtonProcPre_4A93C0 = gui.NewWindowProcFunc("nox_xxx_wndRadioButtonProcPre_4A93C0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndRadioButtonProcPre_4A93C0(int32(uintptr(win.C())), int32(ev), (*uint16)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_nox_xxx_wndRadioButtonProc_4A84E0 = gui.NewWindowProcFunc("nox_xxx_wndRadioButtonProc_4A84E0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndRadioButtonProc_4A84E0((*uint32)(win.C()), int32(ev), int32(a1), int32(a2))))
	})
	winProc_nox_xxx_wndScrollBoxDraw_4B4BA0 = gui.NewWindowProcFunc("nox_xxx_wndScrollBoxDraw_4B4BA0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndScrollBoxDraw_4B4BA0(int32(uintptr(win.C())), int32(ev), uint32(a1), int32(a2))))
	})
	winDraw_nox_xxx_wndScrollBoxDraw_4B5540 = gui.NewWindowDrawFunc("nox_xxx_wndScrollBoxDraw_4B5540", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndScrollBoxDraw_4B5540(int32(uintptr(win.C())), draw))
	})
	winDraw_nox_xxx_wndScrollBoxDraw_4B5620 = gui.NewWindowDrawFunc("nox_xxx_wndScrollBoxDraw_4B5620", func(win *gui.Window, draw *gui.WindowData) int {
		return int(nox_xxx_wndScrollBoxDraw_4B5620((*nox_window)(win.C()), int32(uintptr(draw.C()))))
	})
	winProc_nox_xxx_wndScrollBoxProc_4B5320 = gui.NewWindowProcFunc("nox_xxx_wndScrollBoxProc_4B5320", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndScrollBoxProc_4B5320(int32(uintptr(win.C())), ev, int32(a1), uint32(a2))))
	})
	winProc_nox_xxx_wndSummonBigButtonProc_4C24B0 = gui.NewWindowProcFunc("nox_xxx_wndSummonBigButtonProc_4C24B0", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndSummonBigButtonProc_4C24B0(int32(uintptr(win.C())), int32(ev), uint32(a1))))
	})
	winProc_nox_xxx_wndSummonProc_4C2B10 = gui.NewWindowProcFunc("nox_xxx_wndSummonProc_4C2B10", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wndSummonProc_4C2B10((*nox_window)(win.C()), ev, uint32(a1))))
	})
	winProc_nox_xxx_wnd_49C760 = gui.NewWindowProcFunc("nox_xxx_wnd_49C760", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(nox_xxx_wnd_49C760(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_sub_438C80 = gui.NewWindowDrawFunc("sub_438C80", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_438C80(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winDraw_sub_438E30 = gui.NewWindowDrawFunc("sub_438E30", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_438E30((*nox_window)(win.C()), int32(uintptr(draw.C()))))
	})
	winProc_sub_438EF0 = gui.NewWindowProcFunc("sub_438EF0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_438EF0((*uint32)(win.C()), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_sub_439050 = gui.NewWindowProcFunc("sub_439050", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_439050((*nox_window)(win.C()), ev, (*int32)(unsafe.Pointer(a1)), uint32(a2))))
	})
	winProc_sub_439D00 = gui.NewWindowProcFunc("sub_439D00", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_439D00((*nox_window)(win.C()), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_sub_4466C0 = gui.NewWindowProcFunc("sub_4466C0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4466C0(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winDraw_sub_44E6F0 = gui.NewWindowDrawFunc("sub_44E6F0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_44E6F0((*uint32)(win.C()), (*nox_window_data)(draw.C())))
	})
	winDraw_sub_44E8D0 = gui.NewWindowDrawFunc("sub_44E8D0", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_44E8D0())
	})
	winDraw_sub_453350 = gui.NewWindowDrawFunc("sub_453350", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_453350(int32(uintptr(win.C())), draw))
	})
	winProc_sub_4533D0 = gui.NewWindowProcFunc("sub_4533D0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4533D0(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winDraw_sub_453B80 = gui.NewWindowDrawFunc("sub_453B80", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_453B80(int32(uintptr(win.C())), draw))
	})
	winProc_sub_453C00 = gui.NewWindowProcFunc("sub_453C00", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_453C00(int32(uintptr(win.C())), int32(ev), (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_sub_454A90 = gui.NewWindowDrawFunc("sub_454A90", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_454A90(int32(uintptr(win.C())), draw))
	})
	winDraw_sub_455CD0 = gui.NewWindowDrawFunc("sub_455CD0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_455CD0((*uint8)(win.C()), draw))
	})
	winDraw_sub_4560D0 = gui.NewWindowDrawFunc("sub_4560D0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4560D0(int32(uintptr(win.C())), draw))
	})
	winDraw_sub_456640 = gui.NewWindowDrawFunc("sub_456640", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_456640(int32(uintptr(win.C())), draw))
	})
	winProc_sub_4567C0 = gui.NewWindowProcFunc("sub_4567C0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4567C0(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_45EF40 = gui.NewWindowProcFunc("sub_45EF40", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_45EF40()))
	})
	winTooltip_sub_45F480 = gui.NewWindowTooltipFunc("sub_45F480", func(win *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_45F480((*nox_window)(win.C()))
	})
	winProc_sub_45F520 = gui.NewWindowProcFunc("sub_45F520", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_45F520((*nox_window)(win.C()), ev)))
	})
	winDraw_sub_45F5D0 = gui.NewWindowDrawFunc("sub_45F5D0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_45F5D0((*nox_window)(win.C())))
	})
	winDraw_sub_45F8F0 = gui.NewWindowDrawFunc("sub_45F8F0", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_45F8F0())
	})
	winDraw_sub_45F9B0 = gui.NewWindowDrawFunc("sub_45F9B0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_45F9B0((*nox_window)(win.C())))
	})
	winDraw_sub_4625D0 = gui.NewWindowDrawFunc("sub_4625D0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_4625D0((*nox_window)(win.C())))
	})
	winProc_sub_464770 = gui.NewWindowProcFunc("sub_464770", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(sub_464770(int32(uintptr(win.C())), int32(ev), uint32(a1))))
	})
	winProc_sub_464BD0 = gui.NewWindowProcFunc("sub_464BD0", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(sub_464BD0(int32(uintptr(win.C())), int32(ev), uint32(a1))))
	})
	winTooltip_sub_466160 = gui.NewWindowTooltipFunc("sub_466160", func(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_466160()
	})
	winTooltip_sub_4661D0 = gui.NewWindowTooltipFunc("sub_4661D0", func(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_4661D0()
	})
	winProc_sub_466220 = gui.NewWindowProcFunc("sub_466220", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_466220(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_466550 = gui.NewWindowProcFunc("sub_466550", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_466550(int32(uintptr(win.C())), ev)))
	})
	winTooltip_sub_466620 = gui.NewWindowTooltipFunc("sub_466620", func(win *gui.Window, draw *gui.WindowData, a1 uintptr) {
		_ = sub_466620(int32(uintptr(win.C())), int32(uintptr(draw.C())), uint32(a1))
	})
	winProc_sub_466BA0 = gui.NewWindowProcFunc("sub_466BA0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_466BA0((*uint32)(win.C()), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_sub_466BF0 = gui.NewWindowProcFunc("sub_466BF0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_466BF0(int32(uintptr(win.C())), int32(ev), uint32(a1), int32(a2))))
	})
	winTooltip_sub_466E20 = gui.NewWindowTooltipFunc("sub_466E20", func(win *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_466E20((*uint32)(win.C()))
	})
	winDraw_sub_466F50 = gui.NewWindowDrawFunc("sub_466F50", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_466F50((*nox_window)(win.C()), (*int32)(draw.C())))
	})
	winDraw_sub_46A5D0 = gui.NewWindowDrawFunc("sub_46A5D0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_46A5D0((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winProc_sub_46A7E0 = gui.NewWindowProcFunc("sub_46A7E0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_46A7E0((*nox_window)(win.C()), int32(ev), int32(a1), int32(a2))))
	})
	winProc_sub_46A820 = gui.NewWindowProcFunc("sub_46A820", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_46A820(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winProc_sub_46F060 = gui.NewWindowProcFunc("sub_46F060", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_46F060()))
	})
	winDraw_sub_46F080 = gui.NewWindowDrawFunc("sub_46F080", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_46F080(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winProc_sub_470E90 = gui.NewWindowProcFunc("sub_470E90", func(win *gui.Window, ev uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_470E90(int32(uintptr(win.C())), int32(ev))))
	})
	winDraw_sub_470F40_draw = gui.NewWindowDrawFunc("sub_470F40_draw", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_470F40_draw((*nox_window)(win.C())))
	})
	winTooltip_sub_4710B0 = gui.NewWindowTooltipFunc("sub_4710B0", func(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_4710B0()
	})
	winDraw_sub_471250 = gui.NewWindowDrawFunc("sub_471250", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_471250((*nox_window)(win.C())))
	})
	winDraw_sub_471450 = gui.NewWindowDrawFunc("sub_471450", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_471450((*nox_window)(win.C())))
	})
	winDraw_sub_476E90 = gui.NewWindowDrawFunc("sub_476E90", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_476E90())
	})
	winProc_sub_478480 = gui.NewWindowProcFunc("sub_478480", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_478480(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_478650 = gui.NewWindowProcFunc("sub_478650", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(sub_478650(int32(uintptr(win.C())), int32(ev), uint32(a1))))
	})
	winDraw_sub_478970 = gui.NewWindowDrawFunc("sub_478970", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_478970())
	})
	winTooltip_sub_478E50 = gui.NewWindowTooltipFunc("sub_478E50", func(win *gui.Window, draw *gui.WindowData, a1 uintptr) {
		_ = sub_478E50(int32(uintptr(win.C())), int32(uintptr(draw.C())), uint32(a1))
	})
	winProc_sub_479BE0 = gui.NewWindowProcFunc("sub_479BE0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_479BE0((*uint32)(win.C()), int32(ev), uint32(a1), int32(a2))))
	})
	winDraw_sub_479C40 = gui.NewWindowDrawFunc("sub_479C40", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_479C40((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winDraw_sub_479CB0 = gui.NewWindowDrawFunc("sub_479CB0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_479CB0(int32(uintptr(win.C())), draw))
	})
	winTooltip_sub_479D00 = gui.NewWindowTooltipFunc("sub_479D00", func(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_479D00()
	})
	winDraw_sub_48C9F0 = gui.NewWindowDrawFunc("sub_48C9F0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_48C9F0((*nox_window)(win.C())))
	})
	winProc_sub_49B420 = gui.NewWindowProcFunc("sub_49B420", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_49B420(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_49CA60 = gui.NewWindowProcFunc("sub_49CA60", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_49CA60(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_4A18E0 = gui.NewWindowProcFunc("sub_4A18E0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4A18E0(win, int(int32(ev)), int(int32(a1)), int(int32(a2)))))
	})
	winDraw_sub_4A22A0 = gui.NewWindowDrawFunc("sub_4A22A0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4A22A0((*nox_window)(win.C()), (*nox_window_data)(draw.C())))
	})
	winDraw_sub_4A49D0 = gui.NewWindowDrawFunc("sub_4A49D0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4A49D0(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winProc_sub_4A4A20 = gui.NewWindowProcFunc("sub_4A4A20", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4A4A20(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_sub_4A6D20 = gui.NewWindowDrawFunc("sub_4A6D20", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4A6D20(int32(uintptr(win.C())), int32(uintptr(draw.C()))))
	})
	winDraw_sub_4A6DC0 = gui.NewWindowDrawFunc("sub_4A6DC0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4A6DC0((*nox_window)(win.C()), int32(uintptr(draw.C()))))
	})
	winProc_sub_4A7270 = gui.NewWindowProcFunc("sub_4A7270", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4A7270((*nox_window)(win.C()), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_sub_4A7330 = gui.NewWindowProcFunc("sub_4A7330", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4A7330(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), uint32(a2))))
	})
	winProc_sub_4AABE0 = gui.NewWindowProcFunc("sub_4AABE0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4AABE0(int32(uintptr(win.C())), int32(ev), (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_4AB340 = gui.NewWindowProcFunc("sub_4AB340", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4AB340((*nox_window)(win.C()), int32(ev), int32(a1), int32(a2))))
	})
	winProc_sub_4AB390 = gui.NewWindowProcFunc("sub_4AB390", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4AB390(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_sub_4AB420 = gui.NewWindowDrawFunc("sub_4AB420", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_4AB420((*int32)(win.C())))
	})
	winDraw_sub_4AD570 = gui.NewWindowDrawFunc("sub_4AD570", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_4AD570())
	})
	winDraw_sub_4ADEF0 = gui.NewWindowDrawFunc("sub_4ADEF0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4ADEF0((*uint32)(win.C()), int32(uintptr(draw.C()))))
	})
	winProc_sub_4B4860 = gui.NewWindowProcFunc("sub_4B4860", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4B4860(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winProc_sub_4B5010 = gui.NewWindowProcFunc("sub_4B5010", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4B5010(int32(uintptr(win.C())), ev, int32(a1), int32(a2))))
	})
	winDraw_sub_4B51E0 = gui.NewWindowDrawFunc("sub_4B51E0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4B51E0(int32(uintptr(win.C())), draw))
	})
	winDraw_sub_4B52C0 = gui.NewWindowDrawFunc("sub_4B52C0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4B52C0(int32(uintptr(win.C())), draw))
	})
	winProc_sub_4BDDA0 = gui.NewWindowProcFunc("sub_4BDDA0", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_4BDDA0()))
	})
	winProc_sub_4BE320 = gui.NewWindowProcFunc("sub_4BE320", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_4BE320()))
	})
	winProc_sub_4BE330 = gui.NewWindowProcFunc("sub_4BE330", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4BE330(int32(uintptr(win.C())), ev, (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_4BFCD0 = gui.NewWindowProcFunc("sub_4BFCD0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4BFCD0(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_4BFDD0 = gui.NewWindowProcFunc("sub_4BFDD0", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(sub_4BFDD0((*uint32)(win.C()), int32(ev), uint32(a1))))
	})
	winDraw_sub_4C0030 = gui.NewWindowDrawFunc("sub_4C0030", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_4C0030((*nox_window)(win.C())))
	})
	winProc_sub_4C01C0 = gui.NewWindowProcFunc("sub_4C01C0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4C01C0(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winProc_sub_4C0630 = gui.NewWindowProcFunc("sub_4C0630", func(win *gui.Window, ev uint32, a1, _ uintptr) uintptr {
		return uintptr(uint32(sub_4C0630(int32(uintptr(win.C())), ev, uint32(a1))))
	})
	winProc_sub_4C0C90 = gui.NewWindowProcFunc("sub_4C0C90", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4C0C90(int32(uintptr(win.C())), int32(ev), (*nox_window)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_sub_4C0D00 = gui.NewWindowDrawFunc("sub_4C0D00", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_4C0D00())
	})
	winTooltip_sub_4C1120 = gui.NewWindowTooltipFunc("sub_4C1120", func(win *gui.Window, draw *gui.WindowData, a1 uintptr) {
		_ = sub_4C1120(int32(uintptr(win.C())), int32(uintptr(draw.C())), (**uint16)(unsafe.Pointer(a1)))
	})
	winDraw_sub_4C24A0 = gui.NewWindowDrawFunc("sub_4C24A0", func(_ *gui.Window, _ *gui.WindowData) int {
		return int(sub_4C24A0())
	})
	winDraw_sub_4C26F0 = gui.NewWindowDrawFunc("sub_4C26F0", func(win *gui.Window, _ *gui.WindowData) int {
		return sub_4C26F0(win)
	})
	winDraw_sub_4C27F0 = gui.NewWindowDrawFunc("sub_4C27F0", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_4C27F0((*uint32)(win.C())))
	})
	winProc_sub_4C2BD0 = gui.NewWindowProcFunc("sub_4C2BD0", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_4C2BD0()))
	})
	winProc_sub_4C2BE0 = gui.NewWindowProcFunc("sub_4C2BE0", func(_ *gui.Window, _ uint32, _, _ uintptr) uintptr {
		return uintptr(uint32(sub_4C2BE0()))
	})
	winTooltip_sub_4C2C20 = gui.NewWindowTooltipFunc("sub_4C2C20", func(win *gui.Window, draw *gui.WindowData, a1 uintptr) {
		_ = sub_4C2C20((*nox_window)(win.C()), int32(uintptr(draw.C())), uint32(a1))
	})
	winTooltip_sub_4C2CE0 = gui.NewWindowTooltipFunc("sub_4C2CE0", func(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
		_ = sub_4C2CE0()
	})
	winDraw_sub_4C3410 = gui.NewWindowDrawFunc("sub_4C3410", func(win *gui.Window, _ *gui.WindowData) int {
		return int(sub_4C3410((*int32)(win.C())))
	})
	winProc_sub_4C3A60 = gui.NewWindowProcFunc("sub_4C3A60", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4C3A60((*uint32)(win.C()), ev, uint32(a1), int32(a2))))
	})
	winProc_sub_4C3A90 = gui.NewWindowProcFunc("sub_4C3A90", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4C3A90(int(uintptr(win.C())), int(int32(ev)), (*int32)(unsafe.Pointer(a1)), int(int32(a2)))))
	})
	winProc_sub_4C3CD0 = gui.NewWindowProcFunc("sub_4C3CD0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4C3CD0((*nox_window)(win.C()), ev, int32(a1), int32(a2))))
	})
	winProc_sub_4C3EB0 = gui.NewWindowProcFunc("sub_4C3EB0", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4C3EB0(int32(uintptr(win.C())), int32(ev), uint32(a1), int32(a2))))
	})
	winProc_sub_4CAF80 = gui.NewWindowProcFunc("sub_4CAF80", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4CAF80(int32(uintptr(win.C())), int32(ev), int32(a1), int32(a2))))
	})
	winDraw_sub_4CAFF0 = gui.NewWindowDrawFunc("sub_4CAFF0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4CAFF0((*uint32)(win.C()), (*nox_window_data)(draw.C())))
	})
	winDraw_sub_4CB1A0 = gui.NewWindowDrawFunc("sub_4CB1A0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4CB1A0((*uint32)(win.C()), draw))
	})
	winProc_sub_4CBE70 = gui.NewWindowProcFunc("sub_4CBE70", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4CBE70(int(uintptr(win.C())), int(int32(ev)), (*int32)(unsafe.Pointer(a1)), int(int32(a2)))))
	})
	winProc_sub_4CBF60 = gui.NewWindowProcFunc("sub_4CBF60", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4CBF60((*nox_window)(win.C()), ev, int32(a1), int32(a2))))
	})
	winProc_sub_4CC140 = gui.NewWindowProcFunc("sub_4CC140", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4CC140((*uint32)(win.C()), ev, uint32(a1), int32(a2))))
	})
	winProc_sub_4CC170 = gui.NewWindowProcFunc("sub_4CC170", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4CC170(int32(uintptr(win.C())), int32(ev), (*int8)(unsafe.Pointer(a1)), int32(a2))))
	})
	winDraw_sub_4CEED0 = gui.NewWindowDrawFunc("sub_4CEED0", func(win *gui.Window, draw *gui.WindowData) int {
		return int(sub_4CEED0(int32(uintptr(win.C())), draw))
	})
	winProc_sub_4CF060 = gui.NewWindowProcFunc("sub_4CF060", func(win *gui.Window, ev uint32, a1, a2 uintptr) uintptr {
		return uintptr(uint32(sub_4CF060(int32(uintptr(win.C())), ev, (*int32)(unsafe.Pointer(a1)), int32(a2))))
	})
}
