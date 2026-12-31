package opennox

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/types"
)

func saveE2EState(t *testing.T) {
	t.Helper()
	origE2E := e2e
	origPlay := e2ePlay
	origRecord := e2eRecord
	origSlow := e2eSlow
	origOverride := e2eOverride
	origFailFast := e2eFailFast
	origJobs := e2eJobs
	origPngEncode := e2ePngEncode
	origTestInit := e2eTestInit
	origCreateFile := e2eCreateFile
	origData := datapath.Data()
	origPlatform := platform.Get()

	e2e = struct {
		recording  bool
		path       string
		p          *platformE2E
		onInput    []func(ev seat.InputEvent)
		slow       time.Duration
		real       seat.Seat
		realMouse  image.Point
		realEnable bool
		done       chan<- struct{}
		steps      []e2eStep
		input      []seat.InputEvent
		recorded   []e2eRecordedEvent
		err        error
		checkSave  *e2eCheckSave
	}{}
	e2eJobs = make(chan *e2eScenario)

	t.Cleanup(func() {
		e2e = origE2E
		e2ePlay = origPlay
		e2eRecord = origRecord
		e2eSlow = origSlow
		e2eOverride = origOverride
		e2eFailFast = origFailFast
		e2eJobs = origJobs
		e2ePngEncode = origPngEncode
		e2eTestInit = origTestInit
		e2eCreateFile = origCreateFile
		datapath.SetData(origData)
		platform.Set(origPlatform)
	})
}

func assertPanics(t *testing.T, label string, fn func()) (recovered any) {
	t.Helper()
	defer func() {
		recovered = recover()
		if recovered == nil {
			t.Fatalf("%s: expected panic, got none", label)
		}
	}()
	fn()
	return nil
}

type mockE2ESeat struct {
	screenSize   image.Point
	resized      image.Point
	mode         seat.ScreenMode
	gamma        float32
	cleared      int
	presented    int
	inputTicks   int
	textInput    bool
	textInputSet int
	closed       bool
	onInput      func(ev seat.InputEvent)
	onResize     func(sz image.Point)
	lastCfg      seat.InputConfig
}

func (m *mockE2ESeat) ReplaceInputs(cfg seat.InputConfig) seat.InputConfig {
	prev := m.lastCfg
	m.lastCfg = cfg
	return prev
}

func (m *mockE2ESeat) ScreenSize() image.Point             { return m.screenSize }
func (m *mockE2ESeat) ScreenMaxSize() image.Point          { return image.Pt(1920, 1080) }
func (m *mockE2ESeat) ResizeScreen(sz image.Point)         { m.resized = sz }
func (m *mockE2ESeat) SetScreenMode(mode seat.ScreenMode)  { m.mode = mode }
func (m *mockE2ESeat) SetGamma(v float32)                  { m.gamma = v }
func (m *mockE2ESeat) OnScreenResize(fnc func(image.Point)) { m.onResize = fnc }
func (m *mockE2ESeat) NewSurface(sz image.Point, filter bool) seat.Surface {
	return nil
}
func (m *mockE2ESeat) Clear()                     { m.cleared++ }
func (m *mockE2ESeat) Present()                   { m.presented++ }
func (m *mockE2ESeat) InputTick()                 { m.inputTicks++ }
func (m *mockE2ESeat) OnInput(fnc func(seat.InputEvent)) { m.onInput = fnc }
func (m *mockE2ESeat) SetTextInput(enable bool) {
	m.textInput = enable
	m.textInputSet++
}
func (m *mockE2ESeat) Close() error {
	m.closed = true
	return nil
}

type failingWriteCloser struct {
	writeErr error
	closeErr error
	buf      bytes.Buffer
}

func (f *failingWriteCloser) Write(p []byte) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return f.buf.Write(p)
}

func (f *failingWriteCloser) Close() error {
	return f.closeErr
}

type unknownE2EEvent struct {
	seat.InputEvent
}

func TestDifferentialE2EPlatform(t *testing.T) {
	p := newPlayformE2E()
	if got := p.steps(); got != 0 {
		t.Fatalf("initial steps = %v, want 0", got)
	}
	if got := p.Ticks(); got != 0 {
		t.Fatalf("initial Ticks = %v, want 0", got)
	}
	if got := p.TimeSeed(); got != 0 {
		t.Fatalf("initial TimeSeed = %d, want 0", got)
	}

	p.tick(10 * time.Millisecond)
	if got := p.steps(); got != 1 {
		t.Fatalf("steps after tick = %v, want 1", got)
	}
	if got := p.Ticks(); got != 10*time.Millisecond {
		t.Fatalf("Ticks after tick = %v, want 10ms", got)
	}
	if got := p.TimeSeed(); got != 1 {
		t.Fatalf("TimeSeed after tick = %d, want 1", got)
	}

	p.Sleep(1 * time.Millisecond)
	if got := p.Ticks(); got != 11*time.Millisecond {
		t.Fatalf("Ticks after Sleep(1ms) = %v, want 11ms", got)
	}
	if got := p.steps(); got != 1 {
		t.Fatalf("steps must not advance on Sleep, got %v", got)
	}

	// Verify glibcRand determinism and seed=0 + negative w wrap branch (seed=127773).
	p.RandSeed(0)
	v0 := p.RandInt()
	p.RandSeed(1)
	v1 := p.RandInt()
	if v0 != v1 {
		t.Fatalf("seed 0 should equal seed 1: %d != %d", v0, v1)
	}
	if v1 < 0 {
		t.Fatalf("RandInt negative: %d", v1)
	}
	// seed = 127773 -> hi=1, lo=0 -> w = -2836 < 0 -> triggers wrap-around branch.
	p.RandSeed(127773)
	vWrap := p.RandInt()
	if vWrap < 0 {
		t.Fatalf("RandInt after wrap seed negative: %d", vWrap)
	}
	p.RandSeedTime()
	if vTime := p.RandInt(); vTime != v1 {
		t.Fatalf("RandSeedTime at loops=1 should match seed 1: %d != %d", vTime, v1)
	}
}

func TestDifferentialE2ESeat(t *testing.T) {
	saveE2EState(t)
	mock := &mockE2ESeat{screenSize: image.Pt(800, 600)}
	wrapped := e2eWrapSeat(mock)
	if e2e.real != mock {
		t.Fatal("e2e.real not set")
	}
	if mock.onInput == nil {
		t.Fatal("real seat OnInput not registered")
	}

	cfg := seat.InputConfig{}
	_ = wrapped.ReplaceInputs(cfg)
	if got := wrapped.ScreenSize(); got != image.Pt(800, 600) {
		t.Fatalf("ScreenSize = %v", got)
	}
	if got := wrapped.ScreenMaxSize(); got != image.Pt(1024, 768) {
		t.Fatalf("ScreenMaxSize = %v", got)
	}
	wrapped.ResizeScreen(image.Pt(640, 480))
	if mock.resized != image.Pt(640, 480) {
		t.Fatalf("ResizeScreen not forwarded: %v", mock.resized)
	}
	wrapped.SetScreenMode(seat.Fullscreen)
	if mock.mode != seat.Fullscreen {
		t.Fatalf("SetScreenMode not forwarded: %v", mock.mode)
	}
	wrapped.SetGamma(1.5)
	if mock.gamma != 1.5 {
		t.Fatalf("SetGamma not forwarded: %v", mock.gamma)
	}
	var resizedGot image.Point
	wrapped.OnScreenResize(func(sz image.Point) { resizedGot = sz })
	mock.onResize(image.Pt(1024, 768))
	if resizedGot != image.Pt(1024, 768) {
		t.Fatalf("OnScreenResize callback not forwarded: %v", resizedGot)
	}
	if surf := wrapped.NewSurface(image.Pt(16, 16), true); surf != nil {
		t.Fatalf("unexpected surface: %v", surf)
	}
	wrapped.Clear()
	wrapped.Present()
	if mock.cleared != 1 || mock.presented != 1 {
		t.Fatalf("Clear/Present counts = %d/%d", mock.cleared, mock.presented)
	}

	var gotEvents []seat.InputEvent
	wrapped.OnInput(func(ev seat.InputEvent) {
		gotEvents = append(gotEvents, ev)
	})
	e2eQueueInput(&seat.KeyboardEvent{Key: keybind.KeyEsc, Pressed: true})
	wrapped.InputTick()
	if mock.inputTicks != 1 || len(gotEvents) != 1 {
		t.Fatalf("InputTick: ticks=%d events=%d", mock.inputTicks, len(gotEvents))
	}

	// SetTextInput ignored when realEnable is false, forwarded when true.
	e2e.realEnable = false
	wrapped.SetTextInput(true)
	if mock.textInputSet != 0 {
		t.Fatalf("SetTextInput forwarded while realEnable=false")
	}
	e2e.realEnable = true
	wrapped.SetTextInput(true)
	if mock.textInputSet != 1 || !mock.textInput {
		t.Fatalf("SetTextInput not forwarded while realEnable=true")
	}

	if err := wrapped.Close(); err != nil || !mock.closed {
		t.Fatalf("Close: err=%v closed=%v", err, mock.closed)
	}
}

func TestDifferentialE2EScenarioLoadAndExec(t *testing.T) {
	saveE2EState(t)
	e2e.p = newPlayformE2E()
	platform.Set(e2e.p)

	// e2eError failfast true vs false.
	e2eFailFast = true
	assertPanics(t, "e2eError failfast", func() {
		e2eError(errors.New("boom"))
	})
	e2eFailFast = false
	e2eError(errors.New("soft"))
	if e2e.err == nil || e2e.err.Error() != "soft" {
		t.Fatalf("e2e.err = %v", e2e.err)
	}
	e2e.err = nil

	// imageDiff covers positive/negative dp, clamping > 255, and alpha inversion.
	pix1 := []byte{10, 50, 200, 255, 100, 100, 100, 255}
	pix2 := []byte{15, 10, 200, 255, 95, 200, 100, 250}
	diff := imageDiff(pix1, pix2)
	if diff[0] != 50 || diff[1] != 255 || diff[2] != 0 || diff[3] != 255 || diff[4] != 50 || diff[5] != 255 || diff[7] != 205 {
		t.Fatalf("unexpected imageDiff: %v", diff)
	}

	// Load error cases: missing file, invalid YAML, unsupported action, unsupported raw event.
	var badSc e2eScenario
	assertPanics(t, "missing yaml", func() {
		badSc.Load(filepath.Join(t.TempDir(), "missing.yaml"))
	})
	badYAML := filepath.Join(t.TempDir(), "bad.yaml")
	diffWriteFile(t, badYAML, []byte("steps: [invalid:\n"))
	assertPanics(t, "bad yaml", func() {
		badSc.Load(badYAML)
	})
	badActYAML := filepath.Join(t.TempDir(), "badact.yaml")
	diffWriteFile(t, badActYAML, []byte("steps:\n  - action: nope\n"))
	assertPanics(t, "unsupported action", func() {
		badSc.Load(badActYAML)
	})
	badRawYAML := filepath.Join(t.TempDir(), "badraw.yaml")
	diffWriteFile(t, badRawYAML, []byte("steps:\n  - action: raw\n    ev:\n      type: bogus\n"))
	assertPanics(t, "unsupported raw type", func() {
		badSc.Load(badRawYAML)
	})

	// Full YAML covering every action, cast slot, and raw event type.
	fullYAML := filepath.Join(t.TempDir(), "full.yaml")
	diffWriteFile(t, fullYAML, []byte(`steps:
  - action: wait
    dt: 0
  - action: wait
    dt: 1
    name: wait1
  - action: slow
    dur: 1ns
  - action: move
    dt: 1
    x: 100
    y: 200
    name: move1
  - action: click
    dt: 1
    x: 110
    y: 210
    name: click1
  - action: interact
    dt: 1
    x: 120
    y: 220
    name: interact1
  - action: walk
    dt: 1
    ang: 0.25
    name: walk1
  - action: walk-start
    dt: 1
    ang: 0.5
    name: walkstart1
  - action: walk-dir
    dt: 1
    ang: 0.75
    name: walkdir1
  - action: walk-stop
  - action: run
    dt: 1
    ang: 1.0
    name: run1
  - action: run-start
    dt: 1
    ang: 1.25
    name: runstart1
  - action: run-dir
    dt: 1
    ang: 1.5
    name: rundir1
  - action: run-stop
  - action: esc
    dt: 1
    name: esc1
  - action: inventory
    dt: 1
    name: inv1
  - action: jump
    dt: 1
    name: jump1
  - action: melee
    dt: 1
    ang: 0.0
    name: melee1
  - action: cast
    dt: 1
    slot: 0
    name: cast0
  - action: cast
    slot: 1
    name: cast1
  - action: cast
    slot: 2
    name: cast2
  - action: cast
    slot: 3
    name: cast3
  - action: cast
    slot: 4
    name: cast4
  - action: cast
    slot: 5
    name: cast5
  - action: raw
    ev:
      type: save
      savename: slot1
      hashes:
        a.txt: deadbeef
  - action: raw
    ev:
      type: move
      rel: true
      pos: {x: 1, y: 2}
      pos_rel: {x: 3, y: 4}
  - action: raw
    ev:
      type: button
      pressed: true
      button: 1
  - action: raw
    ev:
      type: wheel
      wheel: 2
  - action: raw
    ev:
      type: key
      pressed: true
      key: 1
  - action: raw
    ev:
      type: text_edit
      text: ed
  - action: raw
    ev:
      type: text_input
      text: inp
  - action: raw
    ev:
      type: closed
  - action: quit
    dt: 1
`))

	var sc e2eScenario
	sc.Load(fullYAML)
	if len(sc.steps) == 0 {
		t.Fatal("expected steps after Load")
	}
	// Run via e2eQueue (also test appending to non-empty e2e.steps).
	e2eQueue(&sc)
	var extra e2eScenario
	extra.Wait(1, "extra")
	e2eQueue(&extra)

	// Drive e2eRun until all steps execute.
	for i := 0; i < 60 && len(e2e.steps) > 0; i++ {
		e2eRun()
	}
	if len(e2e.steps) != 0 {
		t.Fatalf("steps remaining: %d", len(e2e.steps))
	}
	if len(e2e.input) == 0 {
		t.Fatal("expected queued input events")
	}
	if e2e.checkSave == nil || e2e.checkSave.Name != "slot1" {
		t.Fatalf("checkSave not set: %+v", e2e.checkSave)
	}

	// Quit step panics when e2e.err != nil.
	e2e.err = errors.New("quit-err")
	var qsc e2eScenario
	qsc.Quit(0)
	e2eQueue(&qsc)
	assertPanics(t, "quit with err", func() {
		for len(e2e.steps) > 0 {
			e2eRun()
		}
	})
	e2e.err = nil
	e2e.steps = nil
}

func TestDifferentialE2EScreen(t *testing.T) {
	saveE2EState(t)
	_, c := setupDiffServerClient(t)
	c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 4, 4)))
	// Paint deterministic non-zero pixels so RGBA and NRGBA comparisons are meaningful.
	c.r.ClearScreen(color.RGBA{R: 10, G: 20, B: 30, A: 255})

	e2e.p = newPlayformE2E()
	e2e.path = t.TempDir()
	testdataDir := filepath.Join(e2e.path, "testdata")
	if err := os.MkdirAll(testdataDir, 0o755); err != nil {
		t.Fatal(err)
	}

	runScreen := func(name string) {
		var sc e2eScenario
		sc.Screen(name)
		e2e.steps = nil
		e2eQueue(&sc)
		e2eRun()
	}

	// 1. Load YAML screen action with dt != 0.
	screenYAML := filepath.Join(t.TempDir(), "screen.yaml")
	diffWriteFile(t, screenYAML, []byte("steps:\n  - action: screen\n    dt: 1\n    name: From YAML\n"))
	var ysc e2eScenario
	ysc.Load(screenYAML)
	if len(ysc.steps) != 2 {
		t.Fatalf("expected wait+screen steps, got %d", len(ysc.steps))
	}

	// 2. First encode error -> panic.
	e2ePngEncode = func(io.Writer, image.Image) error {
		return errors.New("encode-fail-1")
	}
	assertPanics(t, "screen encode 1", func() {
		runScreen("enc1")
	})
	e2ePngEncode = png.Encode

	// 3. e2eOverride = true writes baseline PNG directly.
	e2eOverride = true
	runScreen("Over Ride")
	if _, err := os.Stat(filepath.Join(testdataDir, "over_ride.png")); err != nil {
		t.Fatalf("override png missing: %v", err)
	}
	e2eOverride = false

	// 4. Missing baseline file -> creates baseline file (os.IsNotExist branch).
	runScreen("Brand New")
	if _, err := os.Stat(filepath.Join(testdataDir, "brand_new.png")); err != nil {
		t.Fatalf("brand_new.png missing: %v", err)
	}

	// 5. Existing baseline matches (encoded as RGBA -> *image.RGBA case), also removes pre-existing _got and _diff files.
	diffWriteFile(t, filepath.Join(testdataDir, "brand_new_got.png"), []byte("x"))
	diffWriteFile(t, filepath.Join(testdataDir, "brand_new_diff.png"), []byte("x"))
	runScreen("Brand New")
	if _, err := os.Stat(filepath.Join(testdataDir, "brand_new_got.png")); !os.IsNotExist(err) {
		t.Fatal("expected _got.png removed")
	}
	if _, err := os.Stat(filepath.Join(testdataDir, "brand_new_diff.png")); !os.IsNotExist(err) {
		t.Fatal("expected _diff.png removed")
	}

	// 6. Non-empty directories at _got.png and _diff.png trigger os.Remove error logs.
	gotDir := filepath.Join(testdataDir, "brand_new_got.png")
	diffDir := filepath.Join(testdataDir, "brand_new_diff.png")
	diffWriteFile(t, filepath.Join(gotDir, "child"), []byte("1"))
	diffWriteFile(t, filepath.Join(diffDir, "child"), []byte("1"))
	runScreen("Brand New")
	_ = os.RemoveAll(gotDir)
	_ = os.RemoveAll(diffDir)

	// 7. Corrupt PNG -> png.Decode panic.
	diffWriteFile(t, filepath.Join(testdataDir, "corrupt.png"), []byte("not a png"))
	assertPanics(t, "corrupt png", func() {
		runScreen("corrupt")
	})

	// 8. Gray PNG -> default panic(exp).
	gray := image.NewGray(image.Rect(0, 0, 4, 4))
	var gbuf bytes.Buffer
	if err := png.Encode(&gbuf, gray); err != nil {
		t.Fatal(err)
	}
	diffWriteFile(t, filepath.Join(testdataDir, "gray.png"), gbuf.Bytes())
	assertPanics(t, "gray png", func() {
		runScreen("gray")
	})

	// 9. Directory at baseline path -> non-IsNotExist ReadFile error -> panic.
	if err := os.MkdirAll(filepath.Join(testdataDir, "isdir.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	assertPanics(t, "baseline is dir", func() {
		runScreen("isdir")
	})

	// 10. NRGBA baseline with non-opaque alpha (so png.Decode yields *image.NRGBA) and pixel mismatch.
	nrgba := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	nrgba.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 128})
	var nbuf bytes.Buffer
	if err := png.Encode(&nbuf, nrgba); err != nil {
		t.Fatal(err)
	}
	diffWriteFile(t, filepath.Join(testdataDir, "mismatch.png"), nbuf.Bytes())
	e2eFailFast = false
	runScreen("mismatch")
	if _, err := os.Stat(filepath.Join(testdataDir, "mismatch_got.png")); err != nil {
		t.Fatalf("mismatch_got.png missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(testdataDir, "mismatch_diff.png")); err != nil {
		t.Fatalf("mismatch_diff.png missing: %v", err)
	}

	// 11. Second encode failure (diff PNG encode) -> panic.
	calls := 0
	e2ePngEncode = func(w io.Writer, m image.Image) error {
		calls++
		if calls == 2 {
			return errors.New("encode-fail-2")
		}
		return png.Encode(w, m)
	}
	assertPanics(t, "screen encode 2", func() {
		runScreen("mismatch")
	})
	e2ePngEncode = png.Encode
}

func TestDifferentialE2EInitRecordRunInputAndHash(t *testing.T) {
	saveE2EState(t)

	// e2eAbsPath: absolute, existing relative, non-existing relative, and filepath.Abs failure.
	tmp := t.TempDir()
	if got := e2eAbsPath(tmp); got != tmp {
		t.Fatalf("e2eAbsPath abs = %q, want %q", got, tmp)
	}
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	existingFile := filepath.Join(tmp, "here.txt")
	diffWriteFile(t, existingFile, []byte("ok"))
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	if got := e2eAbsPath("here.txt"); got != existingFile {
		t.Fatalf("e2eAbsPath existing rel = %q, want %q", got, existingFile)
	}
	if got := e2eAbsPath("nonexistent_xyz.yaml"); !filepath.IsAbs(got) {
		t.Fatalf("e2eAbsPath missing rel not abs: %q", got)
	}
	vanishingDir := filepath.Join(tmp, "vanish")
	if err := os.MkdirAll(vanishingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(vanishingDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(vanishingDir); err != nil {
		t.Fatal(err)
	}
	assertPanics(t, "e2eAbsPath deleted cwd", func() {
		_ = e2eAbsPath(".")
	})
	if err := os.Chdir(origWD); err != nil {
		t.Fatal(err)
	}

	// e2eInit in recording mode with no ext + invalid e2eSlow panic + valid e2eSlow.
	e2eRecord = filepath.Join(tmp, "recdir")
	e2ePlay = ""
	e2eSlow = "notaduration"
	assertPanics(t, "bad e2eSlow", func() {
		e2eInit()
	})
	e2eSlow = ""
	e2eInit()
	if !e2e.recording || !strings.HasSuffix(e2e.path, "e2e.yaml") || e2e.slow != e2eDefaultDelay {
		t.Fatalf("recording init mismatch: rec=%v path=%q slow=%v", e2e.recording, e2e.path, e2e.slow)
	}
	// e2eRun while recording returns early after ticking.
	e2e.slow = 1 * time.Nanosecond
	e2eRun()

	// e2eStop when not recording is a no-op; when recording saves YAML.
	e2e.recording = false
	e2eStop()

	// Exercise e2eOnSave (recording + checkSave match + checkSave mismatch) and e2eHashDir.
	dataDir := filepath.Join(tmp, "data")
	datapath.SetData(dataDir)
	saveSlot := datapath.Save("slotA")
	diffWriteFile(t, filepath.Join(saveSlot, "sub", "file.bin"), []byte("hello-save"))

	e2e.recording = true
	e2e.path = filepath.Join(tmp, "recorded.yaml")
	e2eOnSave("slotA")
	if len(e2e.recorded) != 1 || e2e.recorded[0].Save == nil {
		t.Fatalf("expected recorded save event: %+v", e2e.recorded)
	}
	gotHash := e2e.recorded[0].Save.Hash

	// Record all input event variants via e2eRealInput and save.
	e2eRealInput(&seat.MouseMoveEvent{Pos: image.Pt(1, 2), Rel: types.Ptf(3, 4)})
	e2eRealInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	e2eRealInput(&seat.MouseWheelEvent{Wheel: 1})
	e2eRealInput(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	e2eRealInput(&seat.TextEditEvent{Text: "ab"})
	e2eRealInput(&seat.TextInputEvent{Text: "cd"})
	e2eRealInput(seat.WindowFocused)   // skipped WindowEvent
	e2eRealInput(unknownE2EEvent{})    // skipped unknown InputEvent
	e2eRealInput(seat.WindowClosed)    // triggers e2eSaveRecording + appends
	e2eStop()
	if data, err := os.ReadFile(e2e.path); err != nil || !strings.Contains(string(data), "slotA") {
		t.Fatalf("recorded yaml invalid: err=%v data=%q", err, string(data))
	}

	// e2eSaveRecording error paths: create fail, encode fail, close fail.
	e2eCreateFile = func(string) (io.WriteCloser, error) {
		return nil, errors.New("create-fail")
	}
	assertPanics(t, "save create fail", e2eSaveRecording)
	e2eCreateFile = func(string) (io.WriteCloser, error) {
		return &failingWriteCloser{writeErr: errors.New("write-fail")}, nil
	}
	assertPanics(t, "save encode fail", e2eSaveRecording)
	e2eCreateFile = func(string) (io.WriteCloser, error) {
		return &failingWriteCloser{closeErr: errors.New("close-fail")}, nil
	}
	assertPanics(t, "save close fail", e2eSaveRecording)
	e2eCreateFile = func(name string) (io.WriteCloser, error) { return os.Create(name) }

	// e2eOnSave in playback mode: matching and mismatching hashes.
	e2e.recording = false
	e2e.checkSave = &e2eCheckSave{Name: "slotA", Hashes: gotHash}
	e2eOnSave("slotA")
	if e2e.checkSave != nil {
		t.Fatal("checkSave should be cleared after check")
	}
	e2eFailFast = false
	e2e.err = nil
	e2e.checkSave = &e2eCheckSave{Name: "slotA", Hashes: map[string]string{"sub/file.bin": "wrong"}}
	e2eOnSave("slotA")
	if e2e.err == nil {
		t.Fatal("expected mismatch error in e2eOnSave")
	}
	e2e.err = nil

	// e2eRealInput in playback mode (recording=false).
	e2e.realEnable = false
	e2e.input = nil
	e2e.steps = []e2eStep{{name: "pending", time: 999}}
	e2eRealInput(&seat.MouseMoveEvent{Pos: image.Pt(11, 22), Relative: false})
	if e2e.realMouse != image.Pt(11, 22) {
		t.Fatalf("realMouse = %v", e2e.realMouse)
	}
	e2eRealInput(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true})
	e2eRealInput(seat.WindowClosed)
	if !e2e.realEnable || e2e.steps != nil || len(e2e.input) != 1 {
		t.Fatalf("WindowClosed in playback failed: realEnable=%v steps=%v input=%d", e2e.realEnable, e2e.steps, len(e2e.input))
	}
	// Now realEnable == true forwards directly.
	e2eRealInput(&seat.KeyboardEvent{Key: keybind.KeySpace, Pressed: true})
	if len(e2e.input) != 2 {
		t.Fatalf("realEnable input not queued: %d", len(e2e.input))
	}

	// e2eHashDir error paths: nonexistent dir, unreadable file, symlink to dir (io.Copy EISDIR).
	assertPanics(t, "hash nonexistent", func() {
		_ = e2eHashDir(filepath.Join(tmp, "no-such-dir"))
	})
	unreadableDir := filepath.Join(tmp, "unreadable")
	unreadableFile := filepath.Join(unreadableDir, "secret.txt")
	diffWriteFile(t, unreadableFile, []byte("x"))
	if err := os.Chmod(unreadableFile, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(unreadableFile, 0o644) })
	assertPanics(t, "hash unreadable", func() {
		_ = e2eHashDir(unreadableDir)
	})
	symDir := filepath.Join(tmp, "symdir")
	targetSub := filepath.Join(tmp, "symtarget")
	if err := os.MkdirAll(symDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(targetSub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(targetSub, filepath.Join(symDir, "dirlink")); err != nil {
		t.Fatal(err)
	}
	assertPanics(t, "hash symlink to dir", func() {
		_ = e2eHashDir(symDir)
	})

	// e2eInit in playback mode with real testInit + Exec + multiple scenarios + completion.
	playYAML := filepath.Join(tmp, "play.yaml")
	diffWriteFile(t, playYAML, []byte("steps:\n  - action: wait\n    dt: 0\n    name: start\n"))
	e2eRecord = ""
	e2ePlay = playYAML
	e2eSlow = "1ns"
	e2e.recording = false
	e2e.steps = nil
	e2e.done = nil
	e2e.realEnable = false
	e2eJobs = make(chan *e2eScenario)
	e2eTestInit = testInit
	e2eInit()
	// Run step, then next e2eRun closes done and sees e2eJobs closed -> SCRIPT COMPLETE.
	e2e.slow = 0
	e2eRun() // executes "start"
	e2eRun() // completes scenario, receives !ok from e2eJobs, sets realEnable & default slow
	if !e2e.realEnable || e2e.slow != e2eDefaultDelay {
		t.Fatalf("expected script complete state: realEnable=%v slow=%v", e2e.realEnable, e2e.slow)
	}
	// Empty steps with done == nil is a clean no-op.
	e2e.slow = 0
	e2eRun()

	// Test e2eRun transitioning from one scenario to a second scenario on e2eJobs.
	e2eJobs = make(chan *e2eScenario, 1)
	done1 := make(chan struct{})
	e2e.done = done1
	e2e.steps = nil
	var nextSc e2eScenario
	nextSc.Wait(0, "second")
	nextSc.done = make(chan struct{})
	e2eJobs <- &nextSc
	e2eRun()
	<-done1
	if len(e2e.steps) != 1 || e2e.steps[0].name != "second" {
		t.Fatalf("expected chained scenario queued: %+v", e2e.steps)
	}

	// Test e2eInit panic when e2eJobs closes without sending a scenario.
	e2eJobs = make(chan *e2eScenario)
	e2eTestInit = func(string) { e2eDone() }
	e2ePlay = "true"
	e2eSlow = ""
	assertPanics(t, "e2eInit closed jobs", func() {
		e2eInit()
	})
}
