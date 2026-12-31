package gui

import (
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestDifferentialButtonWidget(t *testing.T) {
	env := newTestRenderEnv(t, 160, 120)
	g := env.g

	var parentEvents []int
	par := g.NewWindowRaw(nil, StatusEnabled, 10, 10, 140, 100, func(win *Window, ev WindowEvent) WindowEventResp {
		parentEvents = append(parentEvents, ev.EventCode())
		return nil
	})

	draw, freeDraw := NewWindowData()
	defer freeDraw()
	draw.Style = StylePushButton | StyleMouseTrack
	draw.SetFont(env.font)
	draw.SetText("Click")
	draw.SetEnabledColor(noxcolor.RGB5551Color(200, 200, 200))
	draw.SetDisabledColor(noxcolor.RGB5551Color(80, 80, 80))
	draw.SetBackgroundColor(noxcolor.RGB5551Color(40, 60, 80))
	draw.SetHighlightColor(noxcolor.RGB5551Color(240, 240, 40))
	draw.SetSelectedColor(noxcolor.RGB5551Color(40, 240, 40))
	draw.SetTextColor(noxcolor.RGB5551Color(255, 255, 255))

	// NewButtonOrCheckboxRaw: nil when neither push button nor checkbox.
	otherDraw, freeOther := NewWindowData()
	defer freeOther()
	otherDraw.Style = StyleStaticText
	require.Nil(t, NewButtonOrCheckboxRaw(g, par, StatusEnabled, 0, 0, 20, 20, otherDraw))

	// Create button via NewButtonOrCheckboxRaw (draw.Window == nil -> defaults to btn).
	btn := NewButtonOrCheckboxRaw(g, par, StatusEnabled|StatusSmoothText, 5, 5, 60, 24, draw)
	require.NotNil(t, btn)
	require.Equal(t, btn, btn.DrawData().Window)
	btn.DrawData().Window = par // forward notifications to par

	// buttonProc1: WindowFocus(true/false), StaticTextSetText, default.
	btn.DrawData().Field0 |= 0x2
	require.Equal(t, RawEventResp(1), btn.Func94(WindowFocus(false)))
	require.Zero(t, btn.DrawData().Field0&0x2)
	require.Equal(t, RawEventResp(1), btn.Func94(WindowFocus(true)))
	require.Equal(t, RawEventResp(0), btn.Func94(&StaticTextSetText{Str: "Go"}))
	require.Equal(t, "Go", btn.DrawData().Text())
	require.Equal(t, RawEventResp(0), btn.Func94(&RawEvent{Event: 0x9999}))

	// ButtonProc2: keyboard navigation, enter/space press & release, unknown key.
	require.Equal(t, RawEventResp(1), btn.Func93(WindowKeyPress{Key: keybind.KeyTab, Pressed: true}))
	require.Equal(t, RawEventResp(0), btn.Func93(WindowKeyPress{Key: keybind.KeyA, Pressed: true}))
	// Release without prior press does not emit 0x4007.
	parentEvents = nil
	require.Equal(t, RawEventResp(1), btn.Func93(WindowKeyPress{Key: keybind.KeyEnter, Pressed: false}))
	require.Empty(t, parentEvents)
	// Press then release emits 0x4007.
	require.Equal(t, RawEventResp(1), btn.Func93(WindowKeyPress{Key: keybind.KeySpace, Pressed: true}))
	require.NotZero(t, btn.DrawData().Field0&0x4)
	require.Equal(t, RawEventResp(1), btn.Func93(WindowKeyPress{Key: keybind.KeySpace, Pressed: false}))
	require.Zero(t, btn.DrawData().Field0&0x4)
	require.Equal(t, []int{0x4007}, parentEvents)

	// ButtonProc2: mouse states.
	parentEvents = nil
	require.Equal(t, RawEventResp(0), btn.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP}))
	require.Equal(t, RawEventResp(1), btn.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN}))
	require.Equal(t, RawEventResp(1), btn.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: image.Pt(10, 10)}))
	require.Equal(t, RawEventResp(1), btn.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: image.Pt(10, 10)}))
	require.Equal(t, RawEventResp(0), btn.Func93(&WindowMouseState{State: input.NOX_MOUSE_RIGHT_DOWN}))
	require.Equal(t, []int{0x4007, 0x4000}, parentEvents)

	// ButtonProc2: events 17, 18, default.
	parentEvents = nil
	btn.DrawData().Field0 |= 0x4
	require.Equal(t, RawEventResp(1), btn.Func93(&WindowMouseUnk{Event: 17, Pos: image.Pt(1, 2)}))
	require.NotZero(t, btn.DrawData().Field0&0x2)
	require.Equal(t, RawEventResp(1), btn.Func93(&WindowMouseUnk{Event: 18, Pos: image.Pt(1, 2)}))
	require.Zero(t, btn.DrawData().Field0&0x2)
	require.Zero(t, btn.DrawData().Field0&0x4)
	require.Equal(t, []int{0x4005, 0x4003, 0x4006}, parentEvents)
	require.Equal(t, RawEventResp(0), btn.Func93(&RawEvent{Event: 0x8888}))

	// ButtonDrawNoImg: normal, highlight, selected, disabled, empty text.
	clearPix(env.pix)
	btn.Draw()
	require.Greater(t, countNonZeroPixels(env.pix), 0)
	btn.DrawData().Field0 = 0x2 // highlight
	btn.Draw()
	btn.DrawData().Field0 = 0x4 // selected
	btn.Draw()
	btn.Flags &^= StatusEnabled // disabled
	btn.Draw()
	btn.DrawData().SetText("") // empty text early return
	btn.Draw()

	// ButtonSetImage: nil guard + switching to image draw mode.
	ButtonSetImage(nil, nil, nil, nil, nil, nil)
	ButtonSetImage(par, env.images[0].C(), env.images[1].C(), env.images[2].C(), env.images[3].C(), env.images[4].C())
	require.True(t, btn.Flags.Has(StatusImage))

	// buttonDrawImg: disabled, enabled normal, highlight, selected, empty text.
	btn.DrawData().SetText("ImgBtn")
	btn.Draw() // disabled
	btn.Flags |= StatusEnabled
	btn.DrawData().Field0 = 0
	btn.Draw() // enabled normal
	btn.DrawData().Field0 = 0x2
	btn.Draw() // highlight
	btn.DrawData().Field0 = 0x4
	btn.Draw() // selected
	btn.DrawData().SetText("")
	btn.Draw() // empty text early return
}

func TestDifferentialCheckBoxWidget(t *testing.T) {
	env := newTestRenderEnv(t, 160, 120)
	g := env.g

	var parentEvents []int
	par := g.NewWindowRaw(nil, StatusEnabled, 10, 10, 140, 100, func(win *Window, ev WindowEvent) WindowEventResp {
		parentEvents = append(parentEvents, ev.EventCode())
		return nil
	})
	par.DrawData().SetFont(env.font)

	// No-image checkbox via NewButtonOrCheckboxRaw.
	draw, freeDraw := NewWindowData()
	defer freeDraw()
	draw.Style = StyleCheckBox | StyleMouseTrack
	draw.SetFont(env.font)
	draw.SetText("Enable")
	draw.SetEnabledColor(noxcolor.RGB5551Color(200, 200, 200))
	draw.SetDisabledColor(noxcolor.RGB5551Color(80, 80, 80))
	draw.SetBackgroundColor(noxcolor.RGB5551Color(40, 60, 80))
	draw.SetHighlightColor(noxcolor.RGB5551Color(240, 240, 40))
	draw.SetSelectedColor(noxcolor.RGB5551Color(40, 240, 40))
	draw.SetTextColor(noxcolor.RGB5551Color(255, 255, 255))

	cb := NewButtonOrCheckboxRaw(g, par, StatusEnabled|StatusSmoothText, 5, 5, 80, 24, draw)
	require.NotNil(t, cb)
	require.Equal(t, cb, cb.DrawData().Window)
	cb.DrawData().Window = par

	// checkboxProc1: focus, set text, default.
	cb.DrawData().Field0 |= 0x2
	require.Equal(t, RawEventResp(1), cb.Func94(WindowFocus(false)))
	require.Zero(t, cb.DrawData().Field0&0x2)
	require.Equal(t, RawEventResp(1), cb.Func94(WindowFocus(true)))
	require.Equal(t, RawEventResp(0), cb.Func94(&StaticTextSetText{Str: "Opt"}))
	require.Equal(t, "Opt", cb.DrawData().Text())
	require.Equal(t, RawEventResp(0), cb.Func94(&RawEvent{Event: 0x9999}))

	// checkboxProc2: keys, mouse, 17/18/default.
	require.Equal(t, RawEventResp(1), cb.Func93(WindowKeyPress{Key: keybind.KeyDown, Pressed: true}))
	require.Equal(t, RawEventResp(0), cb.Func93(WindowKeyPress{Key: keybind.KeyZ, Pressed: true}))
	require.Equal(t, RawEventResp(1), cb.Func93(WindowKeyPress{Key: keybind.KeyEnter, Pressed: false}))
	require.Zero(t, cb.DrawData().Field0&0x4)
	require.Equal(t, RawEventResp(1), cb.Func93(WindowKeyPress{Key: keybind.KeySpace, Pressed: true}))
	require.NotZero(t, cb.DrawData().Field0&0x4)

	require.Equal(t, RawEventResp(1), cb.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN}))
	require.Equal(t, RawEventResp(0), cb.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP})) // Field0&2 == 0
	cb.DrawData().Field0 |= 0x2
	require.Equal(t, RawEventResp(1), cb.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP})) // toggles Field0&4 off
	require.Zero(t, cb.DrawData().Field0&0x4)
	require.Equal(t, RawEventResp(1), cb.Func93(&WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED}))
	require.Equal(t, RawEventResp(0), cb.Func93(&WindowMouseState{State: input.NOX_MOUSE_RIGHT_DOWN}))

	require.Equal(t, RawEventResp(1), cb.Func93(&WindowMouseUnk{Event: 17}))
	require.NotZero(t, cb.DrawData().Field0&0x2)
	require.Equal(t, RawEventResp(1), cb.Func93(&WindowMouseUnk{Event: 18}))
	require.Zero(t, cb.DrawData().Field0&0x2)
	require.Equal(t, RawEventResp(0), cb.Func93(&RawEvent{Event: 0x8888}))

	// checkboxDrawNoImg: checked + highlighted + enabled, disabled, transparent text early return.
	clearPix(env.pix)
	cb.DrawData().Field0 = 0x2 | 0x4
	cb.Draw()
	require.Greater(t, countNonZeroPixels(env.pix), 0)
	cb.Flags &^= StatusEnabled
	cb.Draw()
	cb.DrawData().SetTextColor(color.Transparent)
	cb.Draw()

	// Image checkbox via NewCheckBoxImg.
	parentEvents = nil
	cbi := NewCheckBoxImg(g, par, 55, 5, 35, 90, 24, "ImgCB", env.images[0], env.images[1], env.images[2])
	require.NotNil(t, cbi)
	require.Equal(t, uint(55), cbi.ID())
	require.Equal(t, []int{WindowNewChild{}.EventCode()}, parentEvents)

	cbi.Flags |= StatusSmoothText
	cbi.DrawData().SetEnabledImage(env.images[3])
	cbi.DrawData().SetHighlightImage(env.images[4])
	cbi.DrawData().Field0 = 0x2 // highlighted unchecked -> draws v11 (HlImageHnd)
	cbi.Draw()
	cbi.DrawData().Field0 = 0x4 // checked -> draws SelImageHnd
	cbi.Draw()
	cbi.Flags &^= StatusEnabled // disabled -> draws DisImageHnd
	cbi.Draw()
	cbi.DrawData().SetTextColor(color.Transparent) // early return
	cbi.Draw()
}

func TestDifferentialStaticTextWidget(t *testing.T) {
	env := newTestRenderEnv(t, 200, 160)
	g := env.g

	// StaticTextSetText / StaticTextGetText event codecs.
	setEv := &StaticTextSetText{Str: "Hello", Val: 9}
	a1, a2 := setEv.EventArgsC()
	gotSet := AsWindowEvent(setEv.EventCode(), a1, a2)
	gotSetTyped, ok := gotSet.(*StaticTextSetText)
	require.True(t, ok)
	require.Equal(t, "Hello", gotSetTyped.Str)
	require.Equal(t, 9, gotSetTyped.Val)

	getEv := StaticTextGetText{}
	ga1, ga2 := getEv.EventArgsC()
	require.Equal(t, StaticTextGetText{}, AsWindowEvent(getEv.EventCode(), ga1, ga2))
	require.Panics(t, func() { AsWindowEvent(getEv.EventCode(), 1, 0) })
	require.Panics(t, func() { AsWindowEvent(getEv.EventCode(), 0, 1) })

	var stData StaticTextData
	require.Equal(t, unsafe.Pointer(&stData), stData.CWidgetData())

	// NewStaticTextRaw returns nil when StyleStaticText is missing.
	badDraw, freeBad := NewWindowData()
	defer freeBad()
	badDraw.Style = StylePushButton
	require.Nil(t, g.NewStaticTextRaw(nil, StatusEnabled, 0, 0, 10, 10, badDraw, &stData))

	// Create via NewStaticText (center=true, glow=true) and exercise StaticTextDrawNoImage.
	var childEvents []int
	par := g.NewWindowRaw(nil, StatusEnabled, 10, 10, 180, 140, func(win *Window, ev WindowEvent) WindowEventResp {
		childEvents = append(childEvents, ev.EventCode())
		return nil
	})
	par.DrawData().SetFont(env.font)
	par.DrawData().SetEnabledColor(noxcolor.RGB5551Color(200, 200, 200))
	par.DrawData().SetDisabledColor(noxcolor.RGB5551Color(70, 70, 70))
	par.DrawData().SetBackgroundColor(noxcolor.RGB5551Color(30, 30, 50))
	par.DrawData().SetHighlightColor(noxcolor.RGB5551Color(250, 250, 60))
	par.DrawData().SetSelectedColor(noxcolor.RGB5551Color(60, 250, 60))
	par.DrawData().SetTextColor(noxcolor.RGB5551Color(255, 255, 255))

	st := g.NewStaticText(par, 88, 5, 5, 120, 60, true, true, "Line1\n\nLine2")
	require.NotNil(t, st)
	require.Equal(t, uint(88), st.ID())
	require.Equal(t, []int{WindowInit{}.EventCode(), WindowNewChild{}.EventCode()}, childEvents)

	// StaticTextDrawNoImage: centered multi-line (with blank line) + glow + enabled + highlight + selected.
	st.Flags |= StatusEnabled
	st.DrawData().Field0 = 0x2 | 0x4
	clearPix(env.pix)
	st.Draw()
	require.Greater(t, countNonZeroPixels(env.pix), 0)

	// Multi-line centered without glow, disabled.
	wdata := (*StaticTextData)(st.WidgetData)
	wdata.Glow = 0
	st.Flags &^= StatusEnabled
	st.Draw()

	// Single-line centered with glow & without glow.
	st.Func94(&StaticTextSetText{Str: "One"})
	wdata.Glow = 1
	st.Draw()
	wdata.Glow = 0
	st.Draw()

	// Non-centered with glow & without glow.
	wdata.Center = 0
	wdata.Glow = 1
	st.Draw()
	wdata.Glow = 0
	st.Draw()

	// StaticTextGetText / empty StaticTextSetText / default procPre & proc.
	gotPtr := EventRespPtr(st.Func94(StaticTextGetText{}))
	require.Equal(t, "One", alloc.GoString16((*uint16)(gotPtr)))
	require.Nil(t, st.Func94(&StaticTextSetText{Str: ""}))
	require.Nil(t, EventRespPtr(st.Func94(StaticTextGetText{})))
	st.Draw() // empty text early return
	require.Nil(t, st.Func94(&RawEvent{Event: 0x9999}))

	require.Equal(t, RawEventResp(1), st.Func93(WindowKeyPress{Key: keybind.KeyTab}))
	require.Nil(t, st.Func93(WindowKeyPress{Key: keybind.KeyA}))
	require.Nil(t, st.Func93(&RawEvent{Event: 0x9999}))

	// WindowDestroy frees WidgetData.
	st.Func94(WindowDestroy{})
	require.Nil(t, st.WidgetData)

	// StaticDrawWithImage: draw.Window == nil path, enabled/disabled, center/non-center, smooth text.
	imgDraw, freeImgDraw := NewWindowData()
	defer freeImgDraw()
	imgDraw.Style = StyleStaticText
	imgDraw.SetFont(env.font)
	imgDraw.SetBackgroundImage(env.images[0])
	imgDraw.SetEnabledImage(env.images[1])
	imgDraw.SetDisabledImage(env.images[2])
	imgDraw.SetTextColor(noxcolor.RGB5551Color(255, 255, 255))

	stImg := g.NewStaticTextRaw(par, StatusEnabled|StatusImage|StatusSmoothText, 5, 70, 120, 40, imgDraw, &StaticTextData{
		Text:   alloc.InternCString16("ImgText"),
		Center: 1,
	})
	require.NotNil(t, stImg)
	require.Equal(t, stImg, stImg.DrawData().Window)
	clearPix(env.pix)
	stImg.Draw() // enabled + centered
	require.Greater(t, countNonZeroPixels(env.pix), 0)

	(*StaticTextData)(stImg.WidgetData).Center = 0
	stImg.Flags &^= StatusEnabled
	stImg.Draw() // disabled + left-aligned

	// Destroy frees StaticTextData via FreeDestroyed.
	stImg.Destroy()
	g.FreeDestroyed()
}
