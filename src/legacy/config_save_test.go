package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/audio/dialog"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/alloc"
)

type configSaveTestCtrl struct {
	events *[]string
}

func (c *configSaveTestCtrl) Reset() {
	*c.events = append(*c.events, "ctrl_reset")
}

func (c *configSaveTestCtrl) Sub_42E8E0_go(keybind.Event, int) string { return "" }

type configSaveTestRender struct {
	Render2
	tabWidth int
}

func (r *configSaveTestRender) TabWidth() int      { return r.tabWidth }
func (r *configSaveTestRender) SetTabWidth(v int)  { r.tabWidth = v }

type configSaveTestClient struct {
	Client
	c      *client.Client
	r      *configSaveTestRender
	ctrl   *configSaveTestCtrl
	sm     *strman.StringManager
	events *[]string
}

func (c *configSaveTestClient) Cli() *client.Client            { return c.c }
func (c *configSaveTestClient) R2() Render2                    { return c.r }
func (c *configSaveTestClient) GetCtrlEvent() CtrlEventHandler { return c.ctrl }
func (c *configSaveTestClient) Strings() *strman.StringManager { return c.sm }
func (c *configSaveTestClient) GUIAdvVideoOptsLoad() {
	*c.events = append(*c.events, "adv_opts_load")
}

func newConfigSaveTestClient(t *testing.T, events *[]string) (*gui.GUI, *client.Client) {
	t.Helper()
	newTestServer(t)
	g := gui.New(nil)
	cl := &client.Client{GUI: g}
	cl.SetSaveConfig(func(name string) {
		*events = append(*events, "save:"+name)
	})
	tc := &configSaveTestClient{
		c:      cl,
		r:      &configSaveTestRender{},
		ctrl:   &configSaveTestCtrl{events: events},
		sm:     strman.New(),
		events: events,
	}
	oldClient := GetClient
	oldParse := Nox_client_parseConfigHotkeysLine_42CF50
	oldBind := Nox_xxx_bindevent_bindNameByTitle_42EA40
	oldKeyName := Nox_xxx_keybind_nameByTitle_42E960
	GetClient = func() Client { return tc }
	Nox_client_parseConfigHotkeysLine_42CF50 = func(s string) int {
		*events = append(*events, "parse:"+s)
		return 1
	}
	Nox_xxx_bindevent_bindNameByTitle_42EA40 = func(title string) *keybind.BindEvent {
		return &keybind.BindEvent{Name: "ToggleQuitMenu"}
	}
	Nox_xxx_keybind_nameByTitle_42E960 = func(title string) keybind.Key {
		return keybind.KeyEsc
	}
	t.Cleanup(func() {
		GetClient = oldClient
		Nox_client_parseConfigHotkeysLine_42CF50 = oldParse
		Nox_xxx_bindevent_bindNameByTitle_42EA40 = oldBind
		Nox_xxx_keybind_nameByTitle_42E960 = oldKeyName
	})
	return g, cl
}

func TestConfigSaveInGameInputCfg_Sub4C35B0(t *testing.T) {
	var events []string
	g, _ := newConfigSaveTestClient(t, &events)

	oldPause := Sub_413A00
	oldCut := Nox_video_getCutSize_4766D0
	oldW228 := dword_5d4594_1321228
	oldW240 := dword_5d4594_1321240
	oldW244 := dword_5d4594_1321244
	oldW248 := dword_5d4594_1321248
	oldW820 := dword_5d4594_1309820
	oldW824 := dword_5d4594_1309824
	old2576 := dword_8531A0_2576
	t.Cleanup(func() {
		Sub_413A00 = oldPause
		Nox_video_getCutSize_4766D0 = oldCut
		dword_5d4594_1321228 = oldW228
		dword_5d4594_1321240 = oldW240
		dword_5d4594_1321244 = oldW244
		dword_5d4594_1321248 = oldW248
		dword_5d4594_1309820 = oldW820
		dword_5d4594_1309824 = oldW824
		dword_8531A0_2576 = old2576
	})

	Sub_413A00 = func(v int) {
		if v == 0 {
			events = append(events, "unpause")
		} else {
			events = append(events, "pause")
		}
	}
	Nox_video_getCutSize_4766D0 = func() int { return 100 }
	dword_8531A0_2576 = 0

	win := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	opt1 := g.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 10, 10, nil)
	opt2 := g.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 10, 10, nil)
	lbWin := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	lbState, freeLB := alloc.New(listBoxState{})
	defer freeLB()
	(*nox_window)(lbWin.C()).widget_data = unsafe.Pointer(lbState)

	dword_5d4594_1321228 = uint32(uintptr(win.C()))
	dword_5d4594_1321240 = (*nox_window)(lbWin.C())
	dword_5d4594_1321244 = (*nox_window)(lbWin.C())
	dword_5d4594_1321248 = (*nox_window)(lbWin.C())
	dword_5d4594_1309820 = uint32(uintptr(opt1.C()))
	dword_5d4594_1309824 = uint32(uintptr(opt2.C()))

	// Apply path (a1 == 0): settings reset and Esc bind run before exactly one save of "nox.cfg", then re-opens options.
	require.Equal(t, int32(1), sub_4C35B0(0))
	require.True(t, win.GetFlags().IsHidden())
	require.Equal(t, []string{"unpause", "ctrl_reset", "parse:ESC = ToggleQuitMenu", "save:nox.cfg", "pause", "adv_opts_load"}, events)

	// Already hidden: returns 0 without saving.
	events = nil
	require.Equal(t, int32(0), sub_4C35B0(0))
	require.Empty(t, events)

	// Cancel path (a1 == 1): hides window without applying settings or writing config.
	win.Show()
	events = nil
	require.Equal(t, int32(1), sub_4C35B0(1))
	require.True(t, win.GetFlags().IsHidden())
	require.Equal(t, []string{"unpause"}, events)
}

func TestConfigSaveMainMenuInputCfg_Sub4CBB70(t *testing.T) {
	var events []string
	g, _ := newConfigSaveTestClient(t, &events)

	oldAnim := nox_wnd_xxx_1522608
	oldW620 := dword_5d4594_1522620
	oldW624 := dword_5d4594_1522624
	oldW628 := dword_5d4594_1522628
	old43BE40 := Sub_43BE40
	t.Cleanup(func() {
		nox_wnd_xxx_1522608 = oldAnim
		dword_5d4594_1522620 = oldW620
		dword_5d4594_1522624 = oldW624
		dword_5d4594_1522628 = oldW628
		Sub_43BE40 = old43BE40
	})

	Sub_43BE40 = func(a1 int) {
		if a1 == 2 {
			events = append(events, "anim_out")
		}
	}

	lbWin := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	lbState, freeLB := alloc.New(listBoxState{})
	defer freeLB()
	(*nox_window)(lbWin.C()).widget_data = unsafe.Pointer(lbState)

	anim, freeAnim := alloc.New(nox_gui_animation{})
	defer freeAnim()
	nox_wnd_xxx_1522608 = anim
	dword_5d4594_1522620 = (*nox_window)(lbWin.C())
	dword_5d4594_1522624 = (*nox_window)(lbWin.C())
	dword_5d4594_1522628 = (*nox_window)(lbWin.C())

	require.Equal(t, int32(1), sub_4CBB70())
	require.EqualValues(t, NOX_GUI_ANIM_OUT, anim.state)
	require.Equal(t, []string{"ctrl_reset", "parse:ESC = ToggleQuitMenu", "save:nox.cfg", "anim_out"}, events)
}

func TestConfigSaveInGameOptions_Sub4AD9B0(t *testing.T) {
	var events []string
	g, _ := newConfigSaveTestClient(t, &events)

	oldPause := Sub_413A00
	oldDialogs := Dialogs
	oldW820 := dword_5d4594_1309820
	oldW824 := dword_5d4594_1309824
	oldQuit := nox_wnd_quitMenu_825760
	t.Cleanup(func() {
		Sub_413A00 = oldPause
		Dialogs = oldDialogs
		dword_5d4594_1309820 = oldW820
		dword_5d4594_1309824 = oldW824
		nox_wnd_quitMenu_825760 = oldQuit
	})
	Dialogs = &dialog.Dialog{}

	Sub_413A00 = func(v int) {
		events = append(events, "unpause")
	}

	w1 := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	w2 := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	// Quit menu without StatusHidden makes sub_445C40() take its non-modal hide path safely.
	qm := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	dword_5d4594_1309820 = uint32(uintptr(w1.C()))
	dword_5d4594_1309824 = uint32(uintptr(w2.C()))
	nox_wnd_quitMenu_825760 = (*nox_window)(qm.C())

	// Apply path (a1 == 0): saves "nox.cfg" exactly once and hides both option windows (and quit menu via sub_445C40).
	require.Equal(t, int32(1), sub_4AD9B0(0))
	require.True(t, w1.GetFlags().IsHidden())
	require.True(t, w2.GetFlags().IsHidden())
	require.True(t, qm.GetFlags().IsHidden())
	require.Equal(t, []string{"unpause", "save:nox.cfg", "unpause"}, events)

	// Already hidden: returns 0 without saving.
	events = nil
	require.Equal(t, int32(0), sub_4AD9B0(0))
	require.Empty(t, events)

	// Cancel path (a1 == 1): hides both windows without saving.
	w1.Show()
	w2.Show()
	events = nil
	require.Equal(t, int32(1), sub_4AD9B0(1))
	require.True(t, w1.GetFlags().IsHidden())
	require.True(t, w2.GetFlags().IsHidden())
	require.Equal(t, []string{"unpause"}, events)
}
