package noxrender

import (
	"image"
	"log/slog"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type testFramer uint32

func (f testFramer) Frame() uint32 { return uint32(f) }

func newTestRenderer(w, h int) (*NoxRender, *RenderData, *noximage.Image16) {
	pix := noximage.NewImage16(image.Rect(0, 0, w, h))
	d := newRenderData(w, h)
	d.SetClipRect2(image.Rect(0, 0, w-1, h-1))
	r := NewRender(slog.Default(), testFramer(42))
	r.SetPixBuffer(pix)
	r.SetData(d)
	return r, d, pix
}

func TestDifferentialColor(t *testing.T) {
	// Round-trip SplitColor / Make / SplitColor16 / Make16 across RGB5551 quantization.
	c555 := noxcolor.RGB5551Color(200, 120, 40)
	sp := SplitColor(c555)
	require.Equal(t, c555, sp.Make())
	require.Equal(t, uint16(c555), sp.Make16())
	require.Equal(t, sp, SplitColor16(uint16(c555)))

	// SplitColor4444 extracts 4-bit RGBA components expanded to 8-bit.
	c4444 := noxcolor.RGBA4444(0xF842)
	sp4, a4 := SplitColor4444(uint16(c4444))
	nrgba4 := c4444.ColorNRGBA()
	require.Equal(t, Color16{R: uint16(nrgba4.R), G: uint16(nrgba4.G), B: uint16(nrgba4.B)}, sp4)
	require.Equal(t, uint16(nrgba4.A), a4)

	// Saturate clamps each channel independently above 0xff while preserving <= 0xff.
	require.Equal(t, Color16{R: 0xff, G: 0xff, B: 0xff}, Color16{R: 300, G: 400, B: 500}.Saturate())
	require.Equal(t, Color16{R: 10, G: 0xff, B: 20}, Color16{R: 10, G: 256, B: 20}.Saturate())

	// Mult and MultI scale channels by >> 8.
	base := Color16{R: 200, G: 100, B: 50}
	mul := Color16{R: 128, G: 255, B: 64}
	require.Equal(t, Color16{
		R: uint16((200 * 128) >> 8),
		G: uint16((100 * 255) >> 8),
		B: uint16((50 * 64) >> 8),
	}, base.Mult(mul))
	require.Equal(t, Color16{
		R: uint16((200 * 128) >> 8),
		G: uint16((100 * 128) >> 8),
		B: uint16((50 * 128) >> 8),
	}, base.MultI(128))

	// Over (50%), Over2 (25%), and OverAlpha blending.
	a := Color16{R: 40, G: 80, B: 120}
	b := Color16{R: 200, G: 160, B: 240}
	require.Equal(t, Color16{R: 120, G: 120, B: 180}, a.Over(b))
	require.Equal(t, Color16{R: 80, G: 100, B: 150}, a.Over2(b))
	require.Equal(t, Color16{
		R: 40 + ((128 * (200 - 40)) >> 8),
		G: 80 + ((128 * (160 - 80)) >> 8),
		B: 120 + ((128 * (240 - 120)) >> 8),
	}, a.OverAlpha(128, b))
}

func TestDifferentialViewport(t *testing.T) {
	vp := &Viewport{
		Screen: image.Rect(10, 20, 110, 120),
		World:  image.Rect(500, 600, 600, 700),
		Size:   image.Pt(100, 100),
	}
	require.NotNil(t, vp.C())

	worldPt := image.Pt(525, 640)
	screenPt := vp.ToScreenPos(worldPt)
	require.Equal(t, image.Pt(35, 60), screenPt)
	require.Equal(t, worldPt, vp.ToWorldPos(screenPt))
}

func TestDifferentialRenderDataAndCore(t *testing.T) {
	d, free := NewRenderData()
	defer free()
	require.NotNil(t, d.C())
	require.Equal(t, RGB{R: 25, G: 25, B: 25}, d.GetLightColor())
	require.Equal(t, byte(0xff), d.Alpha())

	// Nil receiver guard on SetLightColor.
	var nilData *RenderData
	nilData.SetLightColor(RGB{R: 1, G: 2, B: 3})

	d.SetLightColor(RGB{R: 10, G: 20, B: 30})
	require.Equal(t, RGB{R: 10, G: 20, B: 30}, d.GetLightColor())

	// Clipping and rectangles.
	d.SetClip(true)
	require.True(t, d.Clip())
	d.SetClip(false)
	require.False(t, d.Clip())

	r1 := image.Rect(1, 2, 30, 40)
	r2 := image.Rect(0, 0, 29, 39)
	r3 := image.Rect(5, 6, 15, 16)
	d.SetClipRect(r1)
	require.Equal(t, r1, d.ClipRect())
	d.SetClipRect2(r2)
	require.Equal(t, r2, d.ClipRect2())
	d.SetRect3(r3)
	require.Equal(t, r3, d.Rect3())

	// Alpha, multiply, flag16, colorize17, field15, field262.
	d.SetAlphaEnabled(true)
	require.True(t, d.IsAlphaEnabled())
	d.SetAlphaEnabled(false)
	require.False(t, d.IsAlphaEnabled())

	d.SetMultiply14(1)
	require.True(t, d.Multiply14())
	d.SetMultiply14(0)
	require.False(t, d.Multiply14())

	require.Equal(t, 0, d.Field15())
	d.SetFlag16(true)
	require.True(t, d.Flag16())
	d.SetFlag16(false)
	require.False(t, d.Flag16())

	d.SetColorize17(1)
	require.True(t, d.Colorize17())
	d.SetColorize17(0)
	require.False(t, d.Colorize17())

	d.SetColorInt44(RGB{R: 3, G: 4, B: 5})
	d.SetColorInt54(RGB{R: 6, G: 7, B: 8})
	require.Equal(t, RGB{R: 6, G: 7, B: 8}, d.ColorInt54())

	// Colors.
	c1 := noxcolor.RGB5551Color(240, 16, 32)
	c2 := noxcolor.RGB5551Color(16, 240, 48)
	c3 := noxcolor.RGB5551Color(32, 64, 240)
	d.SetSelectColor(c1.Color32())
	require.Equal(t, c1, d.BgColor())
	d.SetTextColor(c2)
	require.Equal(t, c2, d.TextColor())
	d.SetColor(c1)
	require.Equal(t, c1, d.Color())
	d.SetColor2(c3)
	require.Equal(t, c3, d.Color2())

	// Materials: out-of-range guards, SetMaterialRGB, SetMaterial (update + unchanged no-op).
	d.SetMaterialRGB(-1, 10, 20, 30)
	d.SetMaterialRGB(16, 10, 20, 30)
	d.SetMaterialRGB(2, 0x1AB, 0x2CD, 0x3EF)
	require.Equal(t, Color16{R: 0xAB, G: 0xCD, B: 0xEF}, d.ColorMultOp(2))

	d.SetMaterial(-1, c1)
	d.SetMaterial(16, c1)
	d.SetMaterial(3, c1)
	require.Equal(t, SplitColor(c1), d.ColorMultOp(3))
	// Calling SetMaterial with the same color takes the early-return path.
	d.SetMaterial(3, c1)
	require.Equal(t, SplitColor(c1), d.ColorMultOp(3))

	d.SetColorMultA(Color16{R: 11, G: 22, B: 33})
	require.Equal(t, Color16{R: 11, G: 22, B: 33}, d.ColorMultA())

	// Alpha setter: change + no-op when same value.
	d.SetAlpha(0x80)
	require.Equal(t, byte(0x80), d.Alpha())
	require.Equal(t, uint32(0x00800080), d.field_260)
	require.Equal(t, uint32(0x00800080), d.field_261)
	d.SetAlpha(0x80)
	require.Equal(t, byte(0x80), d.Alpha())

	d.SetField262(12)
	require.Equal(t, uint32(12), d.Field262())

	// ShouldDrawText reflects EngineNoTextRendering flag (restore in cleanup).
	hadNoText := noxflags.HasEngine(noxflags.EngineNoTextRendering)
	t.Cleanup(func() {
		if hadNoText {
			noxflags.SetEngine(noxflags.EngineNoTextRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
		}
	})
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)
	require.True(t, d.ShouldDrawText())
	noxflags.SetEngine(noxflags.EngineNoTextRendering)
	require.False(t, d.ShouldDrawText())
	noxflags.UnsetEngine(noxflags.EngineNoTextRendering)

	// NoxRender core helpers.
	rNilFrame := NewRender(slog.Default(), nil)
	require.Equal(t, uint32(0), rNilFrame.Frame())

	r, rd, pix := newTestRenderer(16, 12)
	require.Equal(t, uint32(42), r.Frame())
	require.Equal(t, rd, r.Data())
	require.Equal(t, pix, r.PixBuffer())
	require.Equal(t, image.Rect(0, 0, 16, 12), r.PixBufferRect())

	// ColorIntensity sanity: white > green > black.
	whiteInt := r.ColorIntensity(255, 255, 255)
	greenInt := r.ColorIntensity(0, 255, 0)
	blackInt := r.ColorIntensity(0, 0, 0)
	require.Greater(t, whiteInt, greenInt)
	require.Greater(t, greenInt, blackInt)

	// ClearScreen & CopyPixBuffer round-trip.
	fillCol := noxcolor.RGB5551Color(248, 0, 0)
	r.ClearScreen(fillCol)
	copied := r.CopyPixBuffer()
	require.Equal(t, pix.Rect, copied.Rect)
	require.Equal(t, fillCol.ColorNRGBA(), copied.NRGBAAt(5, 5))

	// Misc state setters.
	r.Set_dword_5d4594_3799484(-5)
	require.Equal(t, uint32(0), r.dword_5d4594_3799484)
	r.Set_dword_5d4594_3799484(7)
	require.Equal(t, uint32(7), r.dword_5d4594_3799484)

	r.SetInterlacing(true, 3)
	require.True(t, r.interlacing)
	require.Equal(t, 1, r.interlacingY)
	r.SetInterlacing(false, 2)
	require.False(t, r.interlacing)
	require.Equal(t, 0, r.interlacingY)

	r.dword_5d4594_3799476 = 99
	require.Equal(t, 99, r.Get_dword_5d4594_3799476())
	r.Reset_dword_5d4594_3799476()
	require.Equal(t, 0, r.Get_dword_5d4594_3799476())
}

func TestDifferentialFade(t *testing.T) {
	// fadeFlags Has / HasAny.
	fl := fadeActive | fadeMenu
	require.True(t, fl.Has(fadeActive))
	require.True(t, fl.Has(fadeActive|fadeMenu))
	require.False(t, fl.Has(fadeKeep))
	require.True(t, fl.HasAny(fadeKeep|fadeMenu))
	require.False(t, fl.HasAny(fadeKeep))

	r, d, pix := newTestRenderer(20, 20)
	white := noxcolor.RGB5551Color(248, 248, 248)
	red := noxcolor.RGB5551Color(248, 0, 0)
	r.ClearScreen(white)

	// FadeInCinema + FadeOutCinema lifecycle.
	require.True(t, r.FadeInCinema(0.25, 2, red))
	require.True(t, r.CheckFade(FadeInCinemaKey))
	require.False(t, r.CheckFade(FadeOutCinemaKey))

	// Draw 3 frames: remaining 2->1, 1->0, then stays active because fadeKeep is set.
	require.Equal(t, 0, r.DrawFade(false))
	require.Equal(t, 0, r.DrawFade(false))
	require.Equal(t, 0, r.DrawFade(false))
	require.True(t, r.CheckFade(FadeInCinemaKey))
	// Top and bottom cinema bars were drawn in red.
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(10, 0)])
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(10, 19)])
	// Middle remains white.
	require.Equal(t, uint16(white), pix.Pix[pix.PixOffset(10, 10)])

	// FadeOutCinema stops FadeInCinema on first draw and finishes after t+1 draws.
	require.True(t, r.FadeOutCinema(0.25, 2, red))
	r.DrawFade(false)
	require.False(t, r.CheckFade(FadeInCinemaKey))
	r.DrawFade(false)
	r.DrawFade(false)
	require.False(t, r.CheckFade(FadeOutCinemaKey))

	// FadeClearScreen (menu and non-menu), FadeInScreen, FadeOutScreen with callbacks.
	r.FadeReset()
	require.True(t, r.FadeClearScreen(true, red))
	require.True(t, r.CheckFade(FadeClearScreenKey))
	// Drawing non-menu ignores menu fade.
	r.ClearScreen(white)
	r.DrawFade(false)
	require.Equal(t, uint16(white), pix.Pix[pix.PixOffset(5, 5)])
	// Drawing menu executes FadeClearScreen.
	r.DrawFade(true)
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(5, 5)])

	// FadeOutScreen stops FadeClearScreen and darkens pixels.
	outDone := 0
	require.Equal(t, 1, r.FadeOutScreen(2, true, func() { outDone++ }))
	require.False(t, r.CheckFade(FadeClearScreenKey))
	// Calling FadeClearScreen while FadeOutScreen is active returns true early without adding.
	require.True(t, r.FadeClearScreen(false, red))
	require.False(t, r.CheckFade(FadeClearScreenKey))

	r.ClearScreen(white)
	r.DrawFade(true) // bc = 255 -> pixels clamped to black
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(5, 5)])
	r.ClearScreen(white)
	r.DrawFade(true)
	r.DrawFade(true)
	require.Equal(t, 1, outDone)
	require.False(t, r.CheckFade(FadeOutScreenKey))

	// FadeInScreen (non-menu and menu) + StopFade invokes doneFunc.
	inDone := 0
	require.True(t, r.FadeInScreen(2, false, func() { inDone++ }))
	r.ClearScreen(white)
	r.DrawFade(false)
	// StopFade invokes doneFunc and returns true; second StopFade returns false.
	require.True(t, r.StopFade(FadeInScreenKey))
	require.Equal(t, 1, inDone)
	require.False(t, r.StopFade(FadeInScreenKey))

	// FadeInScreen menu=true, done=nil, completes naturally.
	require.True(t, r.FadeInScreen(1, true, nil))
	r.DrawFade(true)
	r.DrawFade(true)
	require.False(t, r.CheckFade(FadeInScreenKey))

	// FadeOutScreen non-menu (menu=false) + FadeDisable.
	require.Equal(t, 1, r.FadeOutScreen(3, false, nil))
	r.FadeDisable()
	require.False(t, r.CheckFade(FadeOutScreenKey))

	// Slot exhaustion (4 slots max): verify every Fade* constructor handles newFade() == nil.
	r.FadeReset()
	for i := 0; i < 4; i++ {
		require.True(t, r.FadeInCinema(0.1, 1, red))
	}
	require.False(t, r.FadeInCinema(0.1, 1, red))
	require.False(t, r.FadeOutCinema(0.1, 1, red))
	require.False(t, r.FadeClearScreen(false, red))
	require.False(t, r.FadeInScreen(1, false, nil))
	require.Equal(t, 0, r.FadeOutScreen(1, false, nil))

	// drawFadeScreen clipping: non-empty clip and empty clip.
	r.FadeReset()
	r.ClearScreen(white)
	d.SetClip(true)
	d.SetClipRect(image.Rect(5, 5, 10, 10))
	r.drawFadeScreen(pix.Rect, 0xff)
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(6, 6)])
	require.Equal(t, uint16(white), pix.Pix[pix.PixOffset(0, 0)])

	// Empty clip intersection does not modify pixels.
	r.ClearScreen(white)
	d.SetClipRect(image.Rect(100, 100, 110, 110))
	r.drawFadeScreen(pix.Rect, 0xff)
	require.Equal(t, uint16(white), pix.Pix[pix.PixOffset(5, 5)])
}
