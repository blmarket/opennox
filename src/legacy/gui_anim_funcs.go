package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/funcptr"
)

type cfgParseFunc4A7 = funcptr.Callback[func(*int8) int32]
type itemAmountFunc = funcptr.Callback[func(p *int2, a2, a3, a4, a5 uint32)]

var (
	// Permanent gui.Anim callback descriptors (initialized in init to avoid package init cycles).
	guiAnimFuncSwitchStates       *gui.AnimFunc
	guiAnimFuncShowOptions        *gui.AnimFunc
	guiAnimFuncShowMainMenu       *gui.AnimFunc
	guiAnimFuncShowSelClass       *gui.AnimFunc
	guiAnimFuncShowSelChar        *gui.AnimFunc
	guiAnimFuncShowSelColor       *gui.AnimFunc
	guiAnimFuncShowGameSel        *gui.AnimFunc
	guiAnimFuncDrawGeneral        *gui.AnimFunc
	guiAnimFuncMainMenuOutStart   *gui.AnimFunc
	guiAnimFuncMainMenuOutDone    *gui.AnimFunc
	guiAnimFuncSub4A50A0          *gui.AnimFunc
	guiAnimFuncSub4A50D0          *gui.AnimFunc
	guiAnimFuncSub4A6890          *gui.AnimFunc
	guiAnimFuncSub4A6C90          *gui.AnimFunc
	guiAnimFuncSub438330          *gui.AnimFunc
	guiAnimFuncSub438370          *gui.AnimFunc
	guiAnimFuncSub43B490          *gui.AnimFunc
	guiAnimFuncSub4CBB70          *gui.AnimFunc
	guiAnimFuncSub4CBBB0          *gui.AnimFunc
	guiAnimFuncSub4A4970          *gui.AnimFunc
	guiAnimFuncSub4A49A0          *gui.AnimFunc
	guiAnimFuncSub4AA9C0          *gui.AnimFunc
	guiAnimFuncSub4AAA10          *gui.AnimFunc
	guiAnimFuncSub4AB0C0          *gui.AnimFunc
	guiAnimFuncSub4CB880          *gui.AnimFunc

	// Permanent itemAmountDialog callback descriptors.
	itemAmountFuncSub479690 *itemAmountFunc
	itemAmountFuncSub479680 *itemAmountFunc
	itemAmountFuncSub478850 *itemAmountFunc
	itemAmountFuncSub479820 *itemAmountFunc
	itemAmountFuncSub479810 *itemAmountFunc
	itemAmountFuncSub465CD0 *itemAmountFunc

	// Permanent 0x587000+171928 config parser callback descriptors.
	cfgParseFuncSub4A7A80 *cfgParseFunc4A7
	cfgParseFuncSub4A7AC0 *cfgParseFunc4A7
	cfgParseFuncSub4A7B00 *cfgParseFunc4A7
	cfgParseFuncSub4A7B40 *cfgParseFunc4A7
	cfgParseFuncSub4A7BA0 *cfgParseFunc4A7
	cfgParseFuncSub4A7BC0 *cfgParseFunc4A7
	cfgParseFuncSub4A7C00 *cfgParseFunc4A7
	cfgParseFuncSub4A7C40 *cfgParseFunc4A7
	cfgParseFuncSub4A7C60 *cfgParseFunc4A7
	cfgParseFuncSub4A7CE0 *cfgParseFunc4A7
	cfgParseFuncSub4A7D00 *cfgParseFunc4A7
	cfgParseFuncSub4A7D50 *cfgParseFunc4A7
)

func init() {
	guiAnimFuncSwitchStates = gui.NewAnimFunc("nox_game_switchStates_43C0A0", func() int { return nox_game_switchStates_43C0A0() })
	guiAnimFuncShowOptions = gui.NewAnimFunc("nox_game_showOptions_4AA6B0", func() int { return int(nox_game_showOptions_4AA6B0()) })
	guiAnimFuncShowMainMenu = gui.NewAnimFunc("nox_game_showMainMenu_4A1C00", func() int { return nox_game_showMainMenu_4A1C00() })
	guiAnimFuncShowSelClass = gui.NewAnimFunc("nox_game_showSelClass_4A4840", func() int { return int(nox_game_showSelClass_4A4840()) })
	guiAnimFuncShowSelChar = gui.NewAnimFunc("nox_game_showSelChar_4A4DB0", func() int { return nox_game_showSelChar_4A4DB0() })
	guiAnimFuncShowSelColor = gui.NewAnimFunc("nox_game_showSelColor_4A5D00", func() int { return int(nox_game_showSelColor_4A5D00()) })
	guiAnimFuncShowGameSel = gui.NewAnimFunc("nox_game_showGameSel_4379F0", func() int { return int(nox_game_showGameSel_4379F0()) })
	guiAnimFuncDrawGeneral = gui.NewAnimFunc("nox_client_drawGeneralCallback_4A2200", func() int { return nox_client_drawGeneralCallback_4A2200() })
	guiAnimFuncMainMenuOutStart = gui.NewAnimFunc("winMainMenuAnimOutStartFnc", func() int { return winMainMenuAnimOutStartFnc() })
	guiAnimFuncMainMenuOutDone = gui.NewAnimFunc("winMainMenuAnimOutDoneFnc", func() int { return winMainMenuAnimOutDoneFnc() })
	guiAnimFuncSub4A50A0 = gui.NewAnimFunc("sub_4A50A0", func() int { return sub_4A50A0() })
	guiAnimFuncSub4A50D0 = gui.NewAnimFunc("sub_4A50D0", func() int { return sub_4A50D0() })
	guiAnimFuncSub4A6890 = gui.NewAnimFunc("sub_4A6890", func() int { return int(sub_4A6890()) })
	guiAnimFuncSub4A6C90 = gui.NewAnimFunc("sub_4A6C90", func() int { return int(sub_4A6C90()) })
	guiAnimFuncSub438330 = gui.NewAnimFunc("sub_438330", func() int { return int(sub_438330()) })
	guiAnimFuncSub438370 = gui.NewAnimFunc("sub_438370", func() int { return int(sub_438370()) })
	guiAnimFuncSub43B490 = gui.NewAnimFunc("sub_43B490", func() int { return int(sub_43B490()) })
	guiAnimFuncSub4CBB70 = gui.NewAnimFunc("sub_4CBB70", func() int { return int(sub_4CBB70()) })
	guiAnimFuncSub4CBBB0 = gui.NewAnimFunc("sub_4CBBB0", func() int { return int(sub_4CBBB0()) })
	guiAnimFuncSub4A4970 = gui.NewAnimFunc("sub_4A4970", func() int { return int(sub_4A4970()) })
	guiAnimFuncSub4A49A0 = gui.NewAnimFunc("sub_4A49A0", func() int { return int(sub_4A49A0()) })
	guiAnimFuncSub4AA9C0 = gui.NewAnimFunc("sub_4AA9C0", func() int { return sub_4AA9C0() })
	guiAnimFuncSub4AAA10 = gui.NewAnimFunc("sub_4AAA10", func() int { return sub_4AAA10() })
	guiAnimFuncSub4AB0C0 = gui.NewAnimFunc("sub_4AB0C0", func() int { return int(sub_4AB0C0()) })
	guiAnimFuncSub4CB880 = gui.NewAnimFunc("sub_4CB880", func() int { return int(sub_4CB880()) })

	itemAmountFuncSub479690 = funcptr.New("sub_479690", func(p *int2, a2, a3, a4, _ uint32) {
		_ = sub_479690(int32(uintptr(unsafe.Pointer(p))), int16(a2), int16(a3), int32(a4))
	})
	itemAmountFuncSub479680 = funcptr.New("sub_479680", func(_ *int2, _, _, _, _ uint32) {
		sub_479680()
	})
	itemAmountFuncSub478850 = funcptr.New("sub_478850", func(p *int2, a2, a3, a4, _ uint32) {
		sub_478850(int32(uintptr(unsafe.Pointer(p))), int16(a2), int32(a3), int32(a4))
	})
	itemAmountFuncSub479820 = funcptr.New("sub_479820", func(p *int2, a2, _, _, _ uint32) {
		_ = sub_479820(int32(uintptr(unsafe.Pointer(p))), int16(a2))
	})
	itemAmountFuncSub479810 = funcptr.New("sub_479810", func(_ *int2, _, _, _, _ uint32) {
		sub_479810()
	})
	itemAmountFuncSub465CD0 = funcptr.New("sub_465CD0", func(p *int2, a2, a3, a4, _ uint32) {
		sub_465CD0(p, int32(a2), int32(a3), int32(a4))
	})

	cfgParseFuncSub4A7A80 = funcptr.New("sub_4A7A80", sub_4A7A80)
	cfgParseFuncSub4A7AC0 = funcptr.New("sub_4A7AC0", sub_4A7AC0)
	cfgParseFuncSub4A7B00 = funcptr.New("sub_4A7B00", sub_4A7B00)
	cfgParseFuncSub4A7B40 = funcptr.New("sub_4A7B40", sub_4A7B40)
	cfgParseFuncSub4A7BA0 = funcptr.New("sub_4A7BA0", sub_4A7BA0)
	cfgParseFuncSub4A7BC0 = funcptr.New("sub_4A7BC0", sub_4A7BC0)
	cfgParseFuncSub4A7C00 = funcptr.New("sub_4A7C00", sub_4A7C00)
	cfgParseFuncSub4A7C40 = funcptr.New("sub_4A7C40", sub_4A7C40)
	cfgParseFuncSub4A7C60 = funcptr.New("sub_4A7C60", sub_4A7C60)
	cfgParseFuncSub4A7CE0 = funcptr.New("sub_4A7CE0", sub_4A7CE0)
	cfgParseFuncSub4A7D00 = funcptr.New("sub_4A7D00", sub_4A7D00)
	cfgParseFuncSub4A7D50 = funcptr.New("sub_4A7D50", sub_4A7D50)
}
