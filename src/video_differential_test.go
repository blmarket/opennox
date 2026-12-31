//go:build !server

package opennox

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/vqa-decode/movies"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/audio/music"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type diffMockSurface struct {
	sz       image.Point
	updates  atomic.Int32
	draws    atomic.Int32
	destroys atomic.Int32
}

func (s *diffMockSurface) Size() image.Point             { return s.sz }
func (s *diffMockSurface) Update(data *noximage.Image16) { s.updates.Add(1) }
func (s *diffMockSurface) Draw(vp image.Rectangle)       { s.draws.Add(1) }
func (s *diffMockSurface) Destroy()                      { s.destroys.Add(1) }

type diffMockSeat struct {
	mu           sync.Mutex
	sz           image.Point
	maxSz        image.Point
	gamma        float32
	mode         seat.ScreenMode
	inputs       seat.InputConfig
	onResize     []func(image.Point)
	presents     atomic.Int32
	closed       atomic.Bool
	textInput    bool
	onInputTick  func()
}

func newDiffMockSeat(sz image.Point) *diffMockSeat {
	return &diffMockSeat{sz: sz, maxSz: sz}
}

func (m *diffMockSeat) ScreenSize() image.Point       { return m.sz }
func (m *diffMockSeat) ScreenMaxSize() image.Point    { return m.maxSz }
func (m *diffMockSeat) ResizeScreen(sz image.Point)   { m.sz = sz }
func (m *diffMockSeat) SetScreenMode(md seat.ScreenMode) { m.mode = md }
func (m *diffMockSeat) SetGamma(v float32)            { m.gamma = v }
func (m *diffMockSeat) OnScreenResize(fn func(image.Point)) {
	m.mu.Lock()
	m.onResize = append(m.onResize, fn)
	m.mu.Unlock()
}
func (m *diffMockSeat) NewSurface(sz image.Point, filter bool) seat.Surface {
	return &diffMockSurface{sz: sz}
}
func (m *diffMockSeat) Clear()   {}
func (m *diffMockSeat) Present() { m.presents.Add(1) }
func (m *diffMockSeat) InputTick() {
	m.mu.Lock()
	fn := m.onInputTick
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}
func (m *diffMockSeat) ReplaceInputs(cfg seat.InputConfig) seat.InputConfig {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.inputs
	m.inputs = cfg
	return old
}
func (m *diffMockSeat) OnInput(fnc func(ev seat.InputEvent)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.inputs = append(m.inputs, fnc)
}
func (m *diffMockSeat) SetTextInput(v bool) { m.textInput = v }
func (m *diffMockSeat) Close() error {
	m.closed.Store(true)
	return nil
}
func (m *diffMockSeat) emit(ev seat.InputEvent) {
	m.mu.Lock()
	cbs := append([]func(seat.InputEvent){}, m.inputs...)
	m.mu.Unlock()
	for _, cb := range cbs {
		cb(ev)
	}
}

func attachDiffMockSeatWin(t testing.TB, c *Client, sz image.Point) *diffMockSeat {
	t.Helper()
	ms := newDiffMockSeat(sz)
	win, err := render.New(ms)
	if err != nil {
		t.Fatalf("render.New(mockSeat): %v", err)
	}
	origSeat := c.Seat
	origWin := c.Win
	origInp := c.Inp
	c.Seat = ms
	c.Win = win
	c.Inp = input.New(c.Log, ms, false, c.Strings().Lang())
	c.Inp.SetWinSize(image.Rect(0, 0, sz.X, sz.Y))
	c.Inp.SetDrawWinSize(sz)
	c.Inp.SetMouseBounds(image.Rect(0, 0, sz.X, sz.Y))
	c.Inp.Reset()
	c.Inp.NextEventSeq()
	c.Inp.Tick()
	t.Cleanup(func() {
		c.Seat = origSeat
		c.Win = origWin
		c.Inp = origInp
	})
	return ms
}

func buildDiffSyntheticVQA(numFrames int) []byte {
	var body bytes.Buffer
	writeChunk := func(dst *bytes.Buffer, id string, payload []byte) {
		if dst.Len()%2 == 1 {
			dst.WriteByte(0)
		}
		dst.WriteString(id)
		_ = binary.Write(dst, binary.BigEndian, uint32(len(payload)))
		dst.Write(payload)
	}
	hdr := movies.VqaHeader{
		Id:            [8]byte{'W', 'V', 'Q', 'A', 'V', 'Q', 'H', 'D'},
		StartPos:      42,
		Version:       2,
		FramesCount:   uint16(numFrames),
		SizeX:         4,
		SizeY:         4,
		BlockSizeX:    4,
		BlockSizeY:    4,
		Fps:           60,
		ColorsCount:   256,
		MaxChunkSize:  4096,
		SampleRate:    22050,
		ChannelsCount: 2,
		BitsPerSample: 16,
	}
	_ = binary.Write(&body, binary.LittleEndian, &hdr)

	var vqfr bytes.Buffer
	cbf := make([]byte, 4*4*2)
	for i := 0; i < len(cbf); i += 2 {
		binary.LittleEndian.PutUint16(cbf[i:], 0x7C00)
	}
	writeChunk(&vqfr, "CBF0", cbf)
	writeChunk(&vqfr, "VPTR", []byte{0x00, 0x60})

	snd := make([]byte, 32)
	for i := 0; i < numFrames; i++ {
		writeChunk(&body, "SND2", snd)
		writeChunk(&body, "VQFR", vqfr.Bytes())
	}

	var out bytes.Buffer
	out.WriteString("FORM")
	_ = binary.Write(&out, binary.BigEndian, uint32(body.Len()))
	out.Write(body.Bytes())
	return out.Bytes()
}

func TestDifferentialVideoCoreAndGamma(t *testing.T) {
	s, c := setupDiffServerClient(t)
	ms := attachDiffMockSeatWin(t, c, image.Pt(640, 480))
	noxConsole.Localize(s.Strings())

	origMenu := noxVideoModeMenu
	origMax := noxVideoMax
	origGamma := noxVideoGamma
	origCut := nox_video_cutSize
	origGameW, origGameH := nox_win_width_game, nox_win_height_game
	origWinW, origWinH := nox_win_width, nox_win_height
	origFull := g_fullscreen_cfg
	t.Cleanup(func() {
		noxVideoModeMenu = origMenu
		noxVideoMax = origMax
		noxVideoGamma = origGamma
		nox_video_cutSize = origCut
		nox_win_width_game = origGameW
		nox_win_height_game = origGameH
		videoSetWindowSize(image.Pt(origWinW, origWinH))
		g_fullscreen_cfg = origFull
		viper.Reset()
	})

	// 1. videoModeID: exact match, width-only match, height-only match, nearest area fallback.
	c.videoSetGameMode(image.Pt(800, 600))
	if got := videoModeID(); got != 1 {
		t.Fatalf("videoModeID(800x600) = %d, want 1", got)
	}
	if got := sub_43BE50_get_video_mode_id(); got != 1 {
		t.Fatalf("sub_43BE50_get_video_mode_id = %d, want 1", got)
	}
	c.videoSetGameMode(image.Pt(800, 555))
	if got := videoModeID(); got != 1 {
		t.Fatalf("videoModeID(width match 800x555) = %d, want 1", got)
	}
	c.videoSetGameMode(image.Pt(777, 600))
	if got := videoModeID(); got != 1 {
		t.Fatalf("videoModeID(height match 777x600) = %d, want 1", got)
	}
	c.videoSetGameMode(image.Pt(700, 500))
	if got := videoModeID(); got != 0 {
		t.Fatalf("videoModeID(area fallback 700x500) = %d, want 0", got)
	}

	// 2. videoModeByID and get_video_mode_string.
	if pt, ok := videoModeByID(0); !ok || pt != image.Pt(640, 480) {
		t.Fatalf("videoModeByID(0) = %v, %v", pt, ok)
	}
	if _, ok := videoModeByID(99); ok {
		t.Fatalf("videoModeByID(99) expected false")
	}
	if got := get_video_mode_string(0); got != "640x480" {
		t.Fatalf("get_video_mode_string(0) = %q", got)
	}
	if got := get_video_mode_string(-1); got != "custom" {
		t.Fatalf("get_video_mode_string(-1) = %q", got)
	}
	if got := get_video_mode_string(99); got != "custom" {
		t.Fatalf("get_video_mode_string(99) = %q", got)
	}

	// 3. Menu mode, max size, resize view clamping, fullscreen & cutSize.
	videoSetMenuMode(image.Pt(800, 600))
	if videoGetMenuMode() != image.Pt(800, 600) {
		t.Fatalf("videoGetMenuMode mismatch")
	}
	sub_430C30_set_video_max(1024, 768)
	if videoGetMaxSize() != image.Pt(1024, 768) {
		t.Fatalf("videoGetMaxSize mismatch")
	}
	videoResizeView(image.Pt(2000, 2000))
	if videoGetWindowSize() != image.Pt(1024, 768) {
		t.Fatalf("videoResizeView should clamp to max size, got %v", videoGetWindowSize())
	}

	nox_video_setFullScreen(1)
	changeWindowedOrFullscreen()
	if nox_video_getFullScreen() != 1 || g_fullscreen_cfg != 1 {
		t.Fatalf("fullscreen mismatch: mode=%d cfg=%d", nox_video_getFullScreen(), g_fullscreen_cfg)
	}

	nox_video_setCutSize_4766A0(50)
	if nox_video_getCutSize_4766D0() != 65 {
		t.Fatalf("cutSize min clamp = %d, want 65", nox_video_getCutSize_4766D0())
	}
	nox_video_setCutSize_4766A0(150)
	if nox_video_getCutSize_4766D0() != 100 {
		t.Fatalf("cutSize max clamp = %d, want 100", nox_video_getCutSize_4766D0())
	}

	// 4. Gamma slider, clamping, updateGamma, setGammaSliderOpts, and console "gamma" command.
	setGamma(0.01) // clamped to gammaMin (0.1)
	if getGamma() != gammaMin {
		t.Fatalf("getGamma min = %v, want %v", getGamma(), gammaMin)
	}
	setGamma(0.01) // no-op when unchanged
	setGamma(9.0)  // clamped to gammaMax (3.0)
	if getGamma() != gammaMax || ms.gamma != gammaMax {
		t.Fatalf("getGamma max = %v, seat.gamma = %v", getGamma(), ms.gamma)
	}
	updateGamma(-1)
	updateGamma(+1)
	nox_video_setGammaSlider(50)
	if !viper.IsSet(configVideoGamma) {
		t.Fatalf("expected configVideoGamma set in viper")
	}

	// Console command "gamma": 0 tokens, >1 tokens, empty token, +N, -N, N, invalid.
	ctx := context.Background()
	if !noxConsole.Exec(ctx, "gamma") {
		t.Fatalf("gamma (no args) failed")
	}
	before := getGamma()
	noxConsole.Exec(ctx, "gamma 10 20")
	if getGamma() != before {
		t.Fatalf("gamma (2 args) should not change gamma")
	}
	if !noxConsole.Exec(ctx, "gamma 40") {
		t.Fatalf("gamma 40 failed")
	}
	if !noxConsole.Exec(ctx, "gamma +5") {
		t.Fatalf("gamma +5 failed")
	}
	if !noxConsole.Exec(ctx, "gamma -5") {
		t.Fatalf("gamma -5 failed")
	}
	afterGood := getGamma()
	noxConsole.Exec(ctx, "gamma bad")
	noxConsole.Exec(ctx, `gamma ""`)
	if getGamma() != afterGood {
		t.Fatalf("invalid gamma args should not change gamma")
	}
}

func TestDifferentialVideoBag(t *testing.T) {
	_, c := setupDiffServerClient(t)
	diffSetDataDir(t, diffDataPath(t))
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("Bag.ReadVideoBag: %v", err)
	}
	saveMemmapBytes(t, 0x5D4594, 1189588, 4)

	origArr := nox_images_arr1_787156
	t.Cleanup(func() {
		nox_images_arr1_787156 = origArr
	})

	// Empty name returns nil.
	if nox_xxx_gLoadImg("") != nil || nox_xxx_gLoadAnim("") != nil {
		t.Fatalf("expected nil for empty name")
	}

	// Build 4 synthetic ImageRef entries:
	// 1. numeric index >= 0
	refIdx, _ := alloc.New(legacy.ImageRef{})
	copy(refIdx.NameBuf[:], "idxImg\x00")
	refIdx.RefKind = 1
	*(*int32)(unsafe.Pointer(&refIdx.Field_24)) = 1

	// 2. external image ind == -1, Field_25_0 == -1 -> returns nil
	refNegNeg, _ := alloc.New(legacy.ImageRef{})
	copy(refNegNeg.NameBuf[:], "negNegImg\x00")
	refNegNeg.RefKind = 1
	*(*int32)(unsafe.Pointer(&refNegNeg.Field_24)) = -1
	refNegNeg.Field_25_0 = -1

	// 3. external image ind == -1, Field_25_0 == 1 -> calls LoadExternalImage
	refExt, _ := alloc.New(legacy.ImageRef{})
	copy(refExt.NameBuf[:], "extImg\x00")
	refExt.RefKind = 1
	*(*int32)(unsafe.Pointer(&refExt.Field_24)) = -1
	refExt.Field_25_0 = 1
	copy(refExt.Name2Buf[:], "nonexistent.pcx\x00")

	// 4. anim ref (Kind == 2) with allocated ImageRefAnim + ImagesPtr for nox_video_bagFree_42F4D0
	refAnim, _ := alloc.New(legacy.ImageRef{})
	copy(refAnim.NameBuf[:], "animImg\x00")
	refAnim.RefKind = 2
	animData, _ := alloc.New(legacy.ImageRefAnim{})
	imgsArr, _ := alloc.Make([]noxrender.ImageHandle{}, 2)
	animData.ImagesPtr = &imgsArr[0]
	animData.ImagesSz = 2
	refAnim.Field_24 = unsafe.Pointer(animData)

	nox_images_arr1_787156 = []*legacy.ImageRef{refIdx, refNegNeg, refExt, refAnim}

	if img := nox_xxx_gLoadImg("idxImg"); img == nil {
		t.Fatalf("expected non-nil image for idxImg")
	}
	if img := nox_xxx_gLoadImg("negNegImg"); img != nil {
		t.Fatalf("expected nil for negNegImg")
	}
	_ = nox_xxx_gLoadImg("extImg")
	if img := nox_xxx_gLoadImg("missingImg"); img != nil {
		t.Fatalf("expected nil for missingImg")
	}
	if a := nox_xxx_gLoadAnim("animImg"); a != refAnim {
		t.Fatalf("expected refAnim from nox_xxx_gLoadAnim")
	}
	if a := nox_xxx_gLoadAnim("missingAnim"); a != nil {
		t.Fatalf("expected nil for missingAnim")
	}

	// Set memmap (0x5D4594, 1189588) to an allocated pointer so sub_47D150 frees it!
	extraPtr, _ := alloc.Malloc(16)
	*memmap.PtrPtr(0x5D4594, 1189588) = extraPtr

	nox_video_bagFree_42F4D0()
	if nox_images_arr1_787156 != nil {
		t.Fatalf("expected nox_images_arr1_787156 nil after bagFree")
	}
	if *memmap.PtrPtr(0x5D4594, 1189588) != nil {
		t.Fatalf("expected 1189588 cleared by sub_47D150")
	}
}

func TestDifferentialVideoCgoAndClient(t *testing.T) {
	s, c := setupDiffServerClient(t)
	ms := attachDiffMockSeatWin(t, c, image.Pt(640, 480))
	diffSetDataDir(t, diffDataPath(t))
	diffLoadVideoBag(t, c)

	saveMemmapBytes(t, 0x5D4594, 805864, 4)
	saveMemmapBytes(t, 0x5D4594, 816340, 12)
	saveMemmapBytes(t, 0x5D4594, 823780, 4)
	saveMemmapBytes(t, 0x5D4594, 1047928, 4)
	saveMemmapBytes(t, 0x5D4594, 1096676, 128)
	saveMemmapBytes(t, 0x5D4594, 1097288, 4)
	saveMemmapBytes(t, 0x5D4594, 1193200, 4)
	saveMemmapBytes(t, 0x5D4594, 1193592, 4)
	saveMemmapBytes(t, 0x5D4594, 1311932, 4)
	saveMemmapBytes(t, 0x973A20, 496, 4)
	saveMemmapBytes(t, 0x973F18, 68, 4)

	origRD1, origRD2 := renderData1, renderData2
	origVideoInitDone := videoInitDone
	origRTFlags := nox_video_renderTargetFlags
	orig805860 := dword_5d4594_805860
	origThreads := nox_enable_threads
	origDebug := debugMainloop
	origTooltips := nox_client_showTooltips_80840
	origOnResize := append([]func(image.Point){}, noxPixBuffer.onResize...)
	origAudioDev := audioDev
	origMovie0 := movieFilesStack[0]
	origWinW, origWinH := nox_win_width, nox_win_height
	origGameW, origGameH := nox_win_width_game, nox_win_height_game
	orig1096640 := legacy.Get_dword_5d4594_1096640()
	origCliNetCode := legacy.ClientPlayerNetCode()
	t.Cleanup(func() {
		c.sub_444C50()
		c.nox_video_freeFloorBuffer_430EC0()
		nox_free_pixbuffers_486110()
		renderData1, renderData2 = origRD1, origRD2
		videoInitDone = origVideoInitDone
		nox_video_renderTargetFlags = origRTFlags
		dword_5d4594_805860 = orig805860
		nox_enable_threads = origThreads
		debugMainloop = origDebug
		nox_client_showTooltips_80840 = origTooltips
		noxPixBuffer.onResize = origOnResize
		audioDev = origAudioDev
		movieFilesStack[0] = origMovie0
		videoSetWindowSize(image.Pt(origWinW, origWinH))
		nox_win_width_game, nox_win_height_game = origGameW, origGameH
		legacy.Set_dword_5d4594_1096640(orig1096640)
		legacy.ClientSetPlayerNetCode(origCliNetCode)
		c.setClientPlayerUnit(nil)
		c.dragndropItem = nil
		c.dragndrapSpell = 0
		c.dragndropSpellType = 0
		noxCursors.Select = nil
	})

	// 1. nox_video_setBackBufferCopyFunc_4AD100 / 4AD150 / nox_client_drawXxx_444AC0 flag error & panic paths.
	nox_video_renderTargetFlags = 0x40
	if err := nox_video_setBackBufferCopyFunc_4AD100(); err == nil {
		t.Fatalf("expected error for 0x40 renderTargetFlags")
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic in nox_video_setBackBufferCopyFunc2_4AD150 with flag 0x40")
			}
		}()
		nox_video_setBackBufferCopyFunc2_4AD150()
	}()
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic in nox_client_drawXxx_444AC0 with flag 4")
			}
		}()
		nox_client_drawXxx_444AC0(640, 480, 4)
	}()

	// 2. Pixbuffer init with flag 0x40 (allocates nox_pixbuffer_3798788_arr), onResize callback, and memmap 1193200 != 0.
	var resizedSz image.Point
	OnPixBufferResize(func(sz image.Point) { resizedSz = sz })
	nox_video_renderTargetFlags = 0x40
	nox_video_initPixbuffer_486090(image.Pt(64, 48))
	if resizedSz != image.Pt(64, 48) || len(nox_pixbuffer_3798788_arr) != 64*48 {
		t.Fatalf("pixbuffer init mismatch: sz=%v arrLen=%d", resizedSz, len(nox_pixbuffer_3798788_arr))
	}
	if nox_getBackbufferPitch() != 2*64 {
		t.Fatalf("pitch = %d, want 128", nox_getBackbufferPitch())
	}
	if nox_getBackbufWidth() != 64 || nox_getBackbufHeight() != 48 {
		t.Fatalf("backbuf size = %dx%d, want 64x48", nox_getBackbufWidth(), nox_getBackbufHeight())
	}
	// Early return in initPixbufferData when memmap 1193200 != 0.
	*memmap.PtrUint32(0x5D4594, 1193200) = 1
	nox_video_initPixbufferData_4861D0(image.Pt(32, 32))
	*memmap.PtrUint32(0x5D4594, 1193200) = 0
	nox_free_pixbuffers_486110()

	// 3. videoInit error paths: flag 0x40 fails setBackBufferCopyFunc; missing fonts fails loadGameFonts.
	renderData1, renderData2 = nil, nil
	nox_video_renderTargetFlags = 0
	if err := videoInit(image.Pt(640, 480), 0x40); err == nil {
		t.Fatalf("expected videoInit error with flag 0x40")
	}
	nox_free_pixbuffers_486110()

	emptyDir := t.TempDir()
	datapath.SetData(emptyDir)
	dword_5d4594_805860 = true
	nox_enable_threads = false
	*memmap.PtrUint32(0x5D4594, 805864) = 1
	videoSetWindowSize(image.Pt(640, 480))
	if err := recreateBuffersAndTarget(image.Pt(640, 480)); err == nil {
		t.Fatalf("expected recreateBuffersAndTarget error when fonts missing")
	}
	if err := c.gameResetVideoMode(true, true); err == nil {
		t.Fatalf("expected gameResetVideoMode error when fonts missing")
	}
	nox_free_pixbuffers_486110()

	// 4. Full success path: gameResetVideoMode(inMenu=true, force=true), then early-return !force, then inMenu=false!
	datapath.SetData(diffDataPath(t))
	debugMainloop = true
	videoSetMenuMode(image.Pt(640, 480))
	c.videoSetGameMode(image.Pt(640, 480))
	if err := c.gameResetVideoMode(true, true); err != nil {
		t.Fatalf("gameResetVideoMode(menu, force) failed: %v", err)
	}
	// !force with matching size returns nil immediately!
	if err := gameUpdateVideoMode(true); err != nil {
		t.Fatalf("gameUpdateVideoMode(menu) failed: %v", err)
	}
	// inMenu=false with force=true
	if err := c.gameResetVideoMode(false, true); err != nil {
		t.Fatalf("gameResetVideoMode(game, force) failed: %v", err)
	}

	// videoInitStub, resetRenderer(init=false), copyPixBuffer, nox_xxx_makeFillerColor_48BDE0, nox_client_clearScreen_440900, sub_43C060.
	videoInitStub()
	if err := c.resetRenderer(image.Pt(640, 480), false); err != nil {
		t.Fatalf("resetRenderer(false) failed: %v", err)
	}
	*memmap.PtrUint32(0x973A20, 496) = 0
	nox_video_callCopyBackBuffer_4AD170()
	if memmap.Uint32(0x973A20, 496) != 1 || ms.presents.Load() == 0 {
		t.Fatalf("copyPixBuffer did not present/increment")
	}
	nox_xxx_makeFillerColor_48BDE0()
	nox_client_clearScreen_440900()
	_ = c.sub_43C060()

	// 5. sub_4B02D0, sub4B0640, sub_4B05D0.
	sub_4B02D0()
	var movieDoneCalled bool
	sub4B0640(func() { movieDoneCalled = true })
	dword_5d4594_1311936 = true
	sub_4B05D0()
	if !movieDoneCalled {
		t.Fatalf("expected func_5d4594_1311924 called by sub_4B05D0")
	}

	// 6. noxDrawCursor and nox_draw_setCutSize_476700 (a2==0 min/max/100%, a2>0, a2<0).
	sub_48B3E0(true)
	sampleImg := c.r.Bag.ImageByIndex(1)
	if c.r.noxDrawCursor(sampleImg, image.Pt(10, 10)) != 1 {
		t.Fatalf("noxDrawCursor failed")
	}
	nox_draw_setCutSize_476700(10, 0)  // clamps to 40
	nox_draw_setCutSize_476700(120, 0) // clamps to 100 (hits Max.X >= bsz.X)
	nox_draw_setCutSize_476700(80, 0)
	nox_draw_setCutSize_476700(80, 1)  // a2 > 0
	nox_draw_setCutSize_476700(80, -1) // a2 < 0

	// 7. Drag-n-drop helpers + sub_478000.
	nox_xxx_bookSaveSpellForDragDrop_477640(int(spell.SPELL_FIREBALL), 2)
	if nox_xxx_bookGetSpellDnDType_477670() != 2 {
		t.Fatalf("dragndropSpellType = %d, want 2", nox_xxx_bookGetSpellDnDType_477670())
	}
	diffInitClientDrawables(t, c, 8)
	tItem := diffRegisterClientThing(t, c, "DragItem")
	tItem.DrawFunc = client.NewDrawFunc("diffDragItemDraw", func(vp *noxrender.Viewport, dr *client.Drawable) int { return 1 })
	drItem := c.Nox_new_drawable_for_thing(tItem.Index())
	nox_xxx_cursorSetDraggedItem_477690(drItem)
	if c.dragndropGetItem() != drItem {
		t.Fatalf("dragndropGetItem mismatch")
	}

	// Captured window for sub_478000.
	capWin := c.GUI.NewWindowRaw(nil, 0, 0, 0, 50, 50, nil)
	capWin.Capture(true)
	sub_478000()
	if nox_xxx_bookGetSpellDnDType_477670() != 0 {
		t.Fatalf("expected sub_478000 to clear dragndropSpellType")
	}
	capWin.Destroy()

	// 8. nox_video_cursorDrawImpl_477A30 (ALL cursor types + spell target + MoveArrow branches) & nox_client_drawCursorAndTooltips_477830 & sub_477F80.
	s.SetFrame(3) // odd frame increments 1097288
	// Force noxCursors.Select == nil so drawCursorAndTooltips calls cursorLoadAll.
	noxCursors.Select = nil
	// Set up spell icon (via synthetic spells.yml) and warrior ability icon for dragndrapSpell branches.
	spellDir := t.TempDir()
	diffWriteFile(t, filepath.Join(spellDir, "spells.yml"), []byte("- name: SPELL_FIREBALL\n  icon:\n    ind: 1\n"))
	prevData := datapath.Data()
	datapath.SetData(spellDir)
	_ = s.Spells.Read(diffMemFile([]byte{0, 0, 0, 0}), func(ref *things.ImageRef) unsafe.Pointer {
		return unsafe.Pointer(sampleImg)
	}, false)
	datapath.SetData(prevData)
	if spDef := s.Spells.DefByInd(spell.SPELL_FIREBALL); spDef != nil {
		spDef.Icon = unsafe.Pointer(sampleImg)
	}
	s.abilities.defs[server.AbilityBerserk].icon8 = sampleImg
	nox_xxx_bookSaveSpellForDragDrop_477640(int(spell.SPELL_FIREBALL), 1)
	// Tooltip text in memmap (0x5D4594, 1096676)
	nox_client_showTooltips_80840 = true
	alloc.StrCopy16(unsafe.Slice((*uint16)(memmap.PtrOff(0x5D4594, 1096676)), 64), "TooltipTestVeryLongText")
	c.GUI.ValXXX = 1
	c.Viewport().Screen = image.Rect(100, 100, 200, 200)
	// Use CursorPickup so pos1097204.Y becomes negative (-2*fh), pushing py+sz.Y >= nox_win_height!
	c.Nox_client_setCursorType(gui.CursorPickup)
	c.Inp.ChangeMousePos(image.Pt(nox_win_width-1, nox_win_height-1), true)
	c.nox_client_drawCursorAndTooltips_477830()
	// Temporarily narrow nox_win_width so px+sz.X >= nox_win_width pushes px < 0 -> clamped to 0!
	savedW := nox_win_width
	nox_win_width = 20
	c.Inp.ChangeMousePos(image.Pt(10, 0), true)
	c.Nox_client_setCursorType(gui.CursorSelect)
	c.nox_client_drawCursorAndTooltips_477830()
	nox_win_width = savedW
	// sub_477F80 with pos1097212 outside vp.Screen.
	c.pos1097212 = image.Pt(0, 0)
	c.sub_477F80()

	// Warrior player dragging ability icon:
	plW := s.Players.NewRaw(server.HostPlayerIndex)
	plW.NetCodeVal = 201
	plW.Info().SetPlayerClass(player.Warrior)
	legacy.ClientSetPlayerNetCode(201)
	nox_xxx_bookSaveSpellForDragDrop_477640(int(server.AbilityBerserk), 1)
	c.nox_client_drawCursorAndTooltips_477830()
	nox_xxx_bookSpellDnDclear_477660()
	nox_xxx_cursorResetDraggedItem_4776A0()
	c.Nox_xxx_spriteDelete_45A4B0(drItem)
	alloc.StrCopy16(unsafe.Slice((*uint16)(memmap.PtrOff(0x5D4594, 1096676)), 64), "")

	// Spell targeting cursor early return in cursorDrawImpl:
	*memmap.PtrUint32(0x5D4594, 1047928) = 1
	c.nox_video_cursorDrawImpl_477A30(image.Pt(100, 100))
	*memmap.PtrUint32(0x5D4594, 1047928) = 0

	// All cursor types:
	allCursors := []gui.Cursor{
		gui.CursorSelect,
		gui.CursorGrab,
		gui.CursorPickup,
		gui.CursorShop,
		gui.CursorTalk,
		gui.CursorIdentify,
		gui.CursorCantIdentify,
		gui.CursorRepair,
		gui.CursorCreateGame,
		gui.CursorBusy,
		gui.CursorBuy,
		gui.CursorSell,
		gui.CursorUse,
		gui.CursorPickupFar,
		gui.CursorCaution,
	}
	for _, ct := range allCursors {
		c.Nox_client_setCursorType(ct)
		c.nox_video_cursorDrawImpl_477A30(image.Pt(200, 200))
	}
	// CursorMoveArrow: far mouse (> 100px from center), near mouse, spriteGetMB nil / non-hostile / hostile!
	moveRef, freeMoveRef := alloc.New(legacy.ImageRef{})
	defer freeMoveRef()
	moveRef.RefKind = 2
	moveAnim, freeMoveAnim := alloc.New(legacy.ImageRefAnim{})
	defer freeMoveAnim()
	moveFrames, freeMoveFrames := alloc.Make([]noxrender.ImageHandle{}, 64)
	defer freeMoveFrames()
	for i := range moveFrames {
		moveFrames[i] = sampleImg.C()
	}
	moveAnim.ImagesPtr = &moveFrames[0]
	moveAnim.ImagesSz = 64
	moveRef.Field_24 = unsafe.Pointer(moveAnim)
	origMoveCur := noxCursors.Move
	noxCursors.Move = moveRef
	t.Cleanup(func() { noxCursors.Move = origMoveCur })

	c.Nox_client_setCursorType(gui.CursorMoveArrow)
	c.Inp.ChangeMousePos(image.Pt(0, 0), true) // far from center
	legacy.Set_dword_5d4594_1096640(nil)
	c.nox_video_cursorDrawImpl_477A30(image.Pt(200, 200))

	drHover := c.Nox_new_drawable_for_thing(tItem.Index())
	legacy.Set_dword_5d4594_1096640(drHover)
	drHover.ObjClass = 0 // Class&6 == 0 -> blue
	c.Inp.ChangeMousePos(image.Pt(nox_win_width/2+10, nox_win_height/2+10), true)
	c.nox_video_cursorDrawImpl_477A30(image.Pt(200, 200))
	drHover.ObjClass = 2 // Class&6 != 0 and not friend -> red
	c.nox_video_cursorDrawImpl_477A30(image.Pt(200, 200))
	legacy.Set_dword_5d4594_1096640(nil)
	c.Nox_xxx_spriteDelete_45A4B0(drHover)

	// 9. DrawGeneral & playMovieFile & clientDraw (video_client.go):
	// Open null OpenAL audio device so noxmovie.NewPlayerWithHandle succeeds!
	drv := ail.WaveOutOpen()
	if drv == 0 {
		t.Fatalf("ail.WaveOutOpen failed (ALSOFT_DRIVERS=null)")
	}
	t.Cleanup(func() { _ = drv.Close() })
	audioDev = drv

	// Write a tiny 1-frame synthetic VQA file.
	vqaPath := filepath.Join(t.TempDir(), "tiny.vqa")
	diffWriteFile(t, vqaPath, buildDiffSyntheticVQA(1))
	movieFilesStack[0] = vqaPath
	// Trigger MusicModule.Sub_43DC40() == true for 1 iteration of the wait loop in DrawGeneral!
	if platformTicks() <= 33 {
		time.Sleep(40 * time.Millisecond)
	}
	origMusicMod := legacy.MusicModule
	var (
		m816368, m816372, m93156, m93160 uint32
		m816340                          uint32 = 1
		m816348                          uint32 = 1
		mDrv                             ail.Driver
		mTg                              interp.TimerGroup
		mTgPtr                           *interp.TimerGroup = &mTg
	)
	legacy.MusicModule = music.NewModule(
		"testmusic",
		&m816368, &m816372, &mDrv,
		&m93156, &m93160, &m816340,
		&mTg, &mTgPtr, &m816348,
		func() ail.Driver { return 0 },
		func() bool { return false },
		func() string { return "" },
		func() uint64 { return 0 },
	)
	t.Cleanup(func() { legacy.MusicModule = origMusicMod })
	c.ticks805996 = 0
	if err := c.DrawGeneral(true); err != nil {
		t.Fatalf("DrawGeneral failed: %v", err)
	}
	// playMovieFile on missing path is a safe no-op.
	c.playMovieFile(filepath.Join(t.TempDir(), "does_not_exist.vqa"))

	// clientDraw -> calls nox_xxx_client_435F80_draw()
	s.SetTickRate(30)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	if cliConn, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048}); err == nil {
		origConn := c.Conn
		c.Conn = cliConn
		t.Cleanup(func() {
			_ = cliConn.Close()
			c.Conn = origConn
		})
	}
	_ = c.clientDraw()

	// 10. sub_444C50 frees render resources cleanly.
	c.sub_444C50()
	if legacy.Get_dword_5d4594_823776() != 0 {
		t.Fatalf("expected dword_5d4594_823776 == 0 after sub_444C50")
	}
}
