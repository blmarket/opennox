package client

import (
	"image"
	"image/color"
	"log/slog"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

type fakeDiffSurface struct {
	sz image.Point
}

func (s *fakeDiffSurface) Size() image.Point             { return s.sz }
func (s *fakeDiffSurface) Update(data *noximage.Image16) {}
func (s *fakeDiffSurface) Draw(vp image.Rectangle)       {}
func (s *fakeDiffSurface) Destroy()                      {}

type fakeDiffSeat struct {
	sz             image.Point
	maxSz          image.Point
	gamma          float32
	mode           seat.ScreenMode
	textInput      bool
	inputHandlers  []func(seat.InputEvent)
	resizeHandlers []func(image.Point)
	closed         bool
}

func (s *fakeDiffSeat) ScreenSize() image.Point              { return s.sz }
func (s *fakeDiffSeat) ScreenMaxSize() image.Point           { return s.maxSz }
func (s *fakeDiffSeat) ResizeScreen(sz image.Point)          { s.sz = sz }
func (s *fakeDiffSeat) SetScreenMode(mode seat.ScreenMode)   { s.mode = mode }
func (s *fakeDiffSeat) SetGamma(v float32)                   { s.gamma = v }
func (s *fakeDiffSeat) OnScreenResize(fn func(image.Point))  { s.resizeHandlers = append(s.resizeHandlers, fn) }
func (s *fakeDiffSeat) NewSurface(sz image.Point, filter bool) seat.Surface {
	return &fakeDiffSurface{sz: sz}
}
func (s *fakeDiffSeat) Clear()                                   {}
func (s *fakeDiffSeat) Present()                                 {}
func (s *fakeDiffSeat) InputTick()                               {}
func (s *fakeDiffSeat) ReplaceInputs(c seat.InputConfig) seat.InputConfig { return c }
func (s *fakeDiffSeat) OnInput(fn func(seat.InputEvent))         { s.inputHandlers = append(s.inputHandlers, fn) }
func (s *fakeDiffSeat) SetTextInput(enable bool)                 { s.textInput = enable }
func (s *fakeDiffSeat) Close() error                             { s.closed = true; return nil }

func newTestClient(t *testing.T, log *slog.Logger) *Client {
	t.Helper()
	sm := strman.New()
	s := server.New(log, nil, sm)
	c := NewClient(log, nil, s)
	t.Cleanup(func() {
		c.Close()
		s.Close()
		if c.vp != nil {
			alloc.Free(c.vp)
		}
	})
	return c
}

func attachTestFramebuffer(c *Client, w, h int) (*noximage.Image16, *noxrender.Viewport) {
	pix := noximage.NewImage16(image.Rect(0, 0, w, h))
	r := c.Render()
	d := new(noxrender.RenderData)
	d.Reset()
	d.SetClipRect(image.Rect(0, 0, w, h))
	d.SetClip(true)
	r.SetData(d)
	r.SetPixBuffer(pix)
	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, w, h)
	vp.Size = image.Pt(w, h)
	vp.World = image.Rect(0, 0, w, h)
	vp.Jiggle12 = 0
	return pix, vp
}

func TestDifferentialClientLifecycleAndConfig(t *testing.T) {
	// NewClient with nil logger.
	c1 := newTestClient(t, nil)
	require.NotNil(t, c1.Log)
	require.Same(t, c1, getClient(c1.handle))
	require.NotNil(t, c1.Render())
	require.Same(t, c1.Server.Strings(), c1.Strings())
	require.NotNil(t, c1.Viewport())

	// Server ClientConn hook returns c.Conn.
	require.Nil(t, c1.Server.ClientConn())
	conn := &netstr.Client{}
	c1.Conn = conn
	require.Same(t, conn, c1.Server.ClientConn())

	// NewClient with explicit logger.
	c2 := newTestClient(t, slog.Default())
	require.NotNil(t, c2.Log)
	require.NotEqual(t, c1.handle, c2.handle)
	require.Same(t, c2, getClient(c2.handle))

	// SaveConfig nil client, unset callback, and set callback.
	var nilCli *Client
	nilCli.SaveConfig("ignored.cfg")
	c1.SaveConfig("ignored.cfg")
	var saved []string
	c1.SetSaveConfig(func(name string) { saved = append(saved, name) })
	c1.SaveConfig("nox.cfg")
	require.Equal(t, []string{"nox.cfg"}, saved)

	// DrawFunc and cursor type.
	calledDraw := false
	c1.SetDrawFunc(func() bool { calledDraw = true; return true })
	require.True(t, c1.DrawFunc())
	require.True(t, calledDraw)
	require.Equal(t, gui.CursorSelect, c1.Nox_client_getCursorType())
	c1.Nox_client_setCursorType(gui.CursorGrab)
	require.Equal(t, gui.CursorGrab, c1.Nox_client_getCursorType())

	// State stack operations: Push (new & duplicate), Current, Pop, PopUntil, Switch.
	require.Equal(t, gui.StateNone, c1.GameGetStateCode())
	c1.GameAddStateCode(StateMainMenu)
	require.Equal(t, StateMainMenu, c1.GameGetStateCode())
	// Duplicate push is ignored (returns early).
	c1.GameAddStateCode(StateMainMenu)
	require.Equal(t, StateMainMenu, c1.GameGetStateCode())
	c1.GameAddStateCode(StateOptions)
	c1.GameAddStateCode(StateCharSelect)
	require.Equal(t, StateCharSelect, c1.GameGetStateCode())
	require.True(t, c1.GameStateSwitch())
	c1.GamePopState()
	require.Equal(t, StateOptions, c1.GameGetStateCode())
	c1.GamePopStateUntil(StateMainMenu)
	require.Equal(t, StateMainMenu, c1.GameGetStateCode())

	// Close removes client from handle registry.
	h := c2.handle
	c2.Close()
	require.Nil(t, getClient(h))
}

func TestDifferentialClientSeatWinAndInput(t *testing.T) {
	c := newTestClient(t, nil)

	// Nil Seat / Win / Inp guards return safe defaults without panicking.
	c.SetScreenSize(image.Pt(800, 600))
	c.SetScreenGamma(1.2)
	c.UpdateFullScreen(1)
	c.SetStretch(true)
	require.False(t, c.GetStretch())
	c.ToggleStretch()
	require.False(t, c.GetFiltering())
	require.False(t, c.ToggleFiltering())
	require.Equal(t, 0, c.GetWindowMode())
	c.ResetInput()
	require.Equal(t, uint(1), c.GetInputSeq())
	require.Equal(t, "", c.GetTextEditBuf())
	c.SetTextInput(true)
	require.Equal(t, float32(1), c.GetSensitivity())
	c.SetSensitivity(2.5)
	require.Equal(t, image.Point{}, c.GetMousePos())
	c.ChangeMousePos(image.Pt(10, 20), true)
	c.SetMouseBounds(image.Rect(0, 0, 100, 100))

	// Attach fake seat, real render.Renderer, and real input.Handler.
	fs := &fakeDiffSeat{sz: image.Pt(640, 480), maxSz: image.Pt(1280, 720)}
	win, err := render.New(fs)
	require.NoError(t, err)
	inp := input.New(c.Log, fs, false, 0)
	c.Seat = fs
	c.Win = win
	c.Inp = inp

	c.SetScreenSize(image.Pt(1024, 768))
	require.Equal(t, image.Pt(1024, 768), fs.sz)
	c.SetScreenGamma(1.75)
	require.Equal(t, float32(1.75), fs.gamma)

	c.UpdateFullScreen(-2)
	require.Equal(t, -2, c.GetWindowMode())
	require.False(t, c.GetStretch())
	c.SetStretch(true)
	require.True(t, c.GetStretch())
	c.ToggleStretch()
	require.False(t, c.GetStretch())

	origFilter := c.GetFiltering()
	toggled := c.ToggleFiltering()
	require.Equal(t, !origFilter, toggled)
	require.Equal(t, toggled, c.GetFiltering())

	c.SetTextInput(true)
	require.True(t, fs.textInput)
	require.Equal(t, "", c.GetTextEditBuf())
	c.SetSensitivity(1.5)
	require.Equal(t, float32(1.5), c.GetSensitivity())
	c.SetMouseBounds(image.Rect(0, 0, 640, 480))
	c.ChangeMousePos(image.Pt(123, 234), true)
	require.Equal(t, image.Pt(123, 234), c.GetMousePos())
	seq0 := c.GetInputSeq()
	c.ResetInput()
	require.GreaterOrEqual(t, c.GetInputSeq(), seq0)
}

func TestDifferentialTimingMiscAndVectors(t *testing.T) {
	origIsE2E := isE2E
	origFast := e2eFast
	t.Cleanup(func() {
		isE2E = origIsE2E
		e2eFast = origFast
	})

	isE2E = func() bool { return true }
	e2eFast = true
	require.True(t, IsE2EFast())
	require.Equal(t, 10, IntroScreenDuration())
	require.Equal(t, 10, BriefingDurationMS())

	e2eFast = false
	require.False(t, IsE2EFast())
	require.Equal(t, 25, IntroScreenDuration())
	t.Setenv("NOX_DEV", "true")
	require.Equal(t, 3000, BriefingDurationMS())
	t.Setenv("NOX_DEV", "false")
	require.Equal(t, 15000, BriefingDurationMS())

	// firstWord
	require.Equal(t, "CLASS", firstWord("CLASS = IMMOBILE"))
	require.Equal(t, "FLAGS", firstWord("FLAGS\tFOO"))
	require.Equal(t, "PLAIN", firstWord("PLAIN"))
	require.Equal(t, " leading", firstWord(" leading"))

	// ParseAnimKind
	require.Equal(t, AnimOneShot, ParseAnimKind("OneShot"))
	require.Equal(t, AnimOneShotRemove, ParseAnimKind("OneShotRemove"))
	require.Equal(t, AnimLoop, ParseAnimKind("Loop"))
	require.Equal(t, AnimLoopAndFade, ParseAnimKind("LoopAndFade"))
	require.Equal(t, AnimRandom, ParseAnimKind("Random"))
	require.Equal(t, AnimSlave, ParseAnimKind("Slave"))
	require.Equal(t, AnimOneShot, ParseAnimKind("UnknownKind"))

	// AnimationVector.FramesSlice & PlayerAnimation.FramesSlice
	var marker byte
	handles := [3]noxrender.ImageHandle{
		noxrender.ImageHandle(unsafe.Pointer(&marker)),
		nil,
		nil,
	}
	av := AnimationVector{Cnt40: 3}
	av.Frames[2] = &handles[0]
	require.Len(t, av.FramesSlice(2), 3)
	require.Equal(t, handles[0], av.FramesSlice(2)[0])

	pa := PlayerAnimation{Base: av}
	require.Len(t, pa.FramesSlice(&handles[0]), 3)
	require.Equal(t, handles[0], pa.FramesSlice(&handles[0])[0])

	// DrawableFX.C
	fx := &DrawableFX{Field0: 42}
	require.Equal(t, unsafe.Pointer(fx), fx.C())
}

func TestDifferentialParticlesProtectEffect(t *testing.T) {
	// intAngle wrapping below, above, and inside range.
	require.Equal(t, 250, intAngle(-6, 0, 256))
	require.Equal(t, 246, intAngle(-266, 0, 256))
	require.Equal(t, 4, intAngle(260, 0, 256))
	require.Equal(t, 12, intAngle(524, 0, 256))
	require.Equal(t, 64, intAngle(64, 0, 256))

	c := newTestClient(t, nil)
	pix, vp := attachTestFramebuffer(c, 200, 200)
	c.Objs.Init(4)
	t.Cleanup(func() { c.Objs.Free() })

	dr := c.Objs.New()
	dr.NetCode32 = 3
	dr.ZVal = 4

	cl1 := noxcolor.RGB5551Color(255, 64, 0)
	cl2 := color.RGBA{R: 255, G: 255, B: 128, A: 255}

	// Render with eff = 0, 1, 2 and both back=true and back=false.
	// Use pos.Y = 0 so orbit Y splits between < 0 (back) and >= 0 (front) across phases.
	nonZeroCount := func() int {
		n := 0
		for _, p := range pix.Pix {
			if p != 0 {
				n++
			}
		}
		return n
	}

	vp.World = image.Rect(-100, -100, 100, 100)
	for _, eff := range []int{0, 1, 2} {
		for _, back := range []bool{false, true} {
			clear(pix.Pix)
			c.DrawProtectEffectDefault(vp, image.Pt(0, 0), dr, 32, eff, cl1, cl2, back)
			require.Greater(t, nonZeroCount(), 0, "expected pixels drawn for eff=%d back=%v", eff, back)
		}
	}
}
