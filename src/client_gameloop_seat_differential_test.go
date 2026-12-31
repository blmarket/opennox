//go:build !server

package opennox

import (
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	crypt "github.com/opennox/noxcrypt"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
)

func TestDifferentialClientCoreAndUpdate(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 128, 128)
	_ = attachDiffMockSeatWin(t, c, image.Pt(128, 128))

	origDebug := debugMainloop
	origContinue := continueMenuOrHost
	origStopErr := mainloopStopError
	origGuiFlag := nox_client_gui_flag_815132
	origEngine := noxflags.GetEngine()
	t.Cleanup(func() {
		debugMainloop = origDebug
		continueMenuOrHost = origContinue
		mainloopStopError = origStopErr
		nox_client_gui_flag_815132 = origGuiFlag
		c.DrawFunc = nil
		s.SetUpdateFunc2(nil)
		noxflags.ResetEngine()
		noxflags.SetEngine(origEngine)
		viper.Reset()
	})

	// 1. legacy.GetClient, Cli, R2, GetCtrlEvent, ClientPlayerUnit/setClientPlayerUnit.
	if legacy.GetClient() != c {
		t.Fatalf("legacy.GetClient() != c")
	}
	if c.Cli() != c.Client || c.R2() != c.r || c.GetCtrlEvent() != c.ctrl {
		t.Fatalf("Client accessors mismatch")
	}
	c.setClientPlayerUnit(nil)
	if c.ClientPlayerUnit() != nil {
		t.Fatalf("expected nil ClientPlayerUnit")
	}

	// 2. Nil receiver guards on SetStretch, ToggleFiltering, processInput.
	var nilClient *Client
	nilClient.SetStretch(true)
	nilClient.ToggleFiltering()
	nilClient.processInput()

	// 3. SetStretch, setStretchIfNotSet, ToggleStretch, ToggleFiltering.
	viper.Reset()
	c.setStretchIfNotSet(true)
	if !c.GetStretch() || !viper.GetBool(configVideoStretch) {
		t.Fatalf("setStretchIfNotSet(true) did not set stretch")
	}
	// Already set in viper -> should not overwrite!
	c.setStretchIfNotSet(false)
	if !c.GetStretch() {
		t.Fatalf("setStretchIfNotSet(false) overwrote already-set stretch")
	}
	c.ToggleStretch()
	if c.GetStretch() {
		t.Fatalf("ToggleStretch should flip to false")
	}
	beforeFilt := c.GetFiltering()
	c.ToggleFiltering()
	if c.GetFiltering() == beforeFilt {
		t.Fatalf("ToggleFiltering did not toggle")
	}

	// 4. processInput with non-nil Inp.
	c.processInput()

	// 5. sub4312C0: re-entrancy guard (inSub4312C0 == true) and normal tick update (> 33ms).
	c.inSub4312C0 = true
	c.sub4312C0()
	c.inSub4312C0 = false
	if platformTicks() <= 33 {
		time.Sleep(40 * time.Millisecond)
	}
	c.ticks805996 = 0
	c.sub4312C0()
	if c.ticks805996 == 0 {
		t.Fatalf("expected ticks805996 updated by sub4312C0")
	}

	// 6. Update():
	debugMainloop = true
	// (a) DrawFunc returns false -> Update returns false.
	c.DrawFunc = func() bool { return false }
	if c.Update() {
		t.Fatalf("expected Update() == false when DrawFunc returns false")
	}
	// (b) DrawFunc returns true, srv.Update2 returns false -> Update returns false.
	c.DrawFunc = func() bool { return true }
	s.SetUpdateFunc2(func() bool { return false })
	if c.Update() {
		t.Fatalf("expected Update() == false when srv.Update2 returns false")
	}
	// (c) Full Update() success path with GameHost + continueMenuOrHost + !mainloopStopError + drawAndPresent!
	s.SetUpdateFunc2(nil)
	noxflags.SetGame(noxflags.GameHost)
	continueMenuOrHost = true
	mainloopStopError = false
	nox_client_gui_flag_815132 = 0
	noxflags.SetEngine(noxflags.EngineNoRendering)
	if !c.Update() {
		t.Fatalf("expected Update() == true on success path")
	}

	// 7. Close() calls freeSeat().
	if err := c.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	if c.Seat != nil {
		t.Fatalf("expected Seat == nil after Close")
	}
}

func TestDifferentialClientSeat(t *testing.T) {
	_, c := setupDiffServerClient(t)

	origNewSeat := newSeatSDL
	origNewRender := newRenderWin
	origIsE2E := seatIsE2E
	origDialogErr := showDialogError
	origE2EReal := e2e.real
	origOnResize := append([]func(image.Point){}, noxPixBuffer.onResize...)
	t.Cleanup(func() {
		c.freeSeat()
		newSeatSDL = origNewSeat
		newRenderWin = origNewRender
		seatIsE2E = origIsE2E
		showDialogError = origDialogErr
		e2e.real = origE2EReal
		noxPixBuffer.onResize = origOnResize
	})

	// 1. Direct call to sdlNewSeat with invalid SDL_VIDEODRIVER so it fails cleanly without display.
	t.Setenv("SDL_VIDEODRIVER", "nonexistent_driver_for_test")
	if sst, err := sdlNewSeat(c.Log, "test", image.Pt(64, 64)); err == nil && sst != nil {
		_ = sst.Close()
	}

	// 2. initSeat error when newSeatSDL fails.
	newSeatSDL = func(_ *slog.Logger, _ string, _ image.Point) (seat.Seat, error) {
		return nil, errors.New("sdl failed")
	}
	if err := c.initSeat(image.Pt(640, 480)); err == nil {
		t.Fatalf("expected initSeat error when newSeatSDL fails")
	}

	// 3. initSeat error when newRenderWin fails (must close seat!).
	msFail := newDiffMockSeat(image.Pt(640, 480))
	newSeatSDL = func(_ *slog.Logger, _ string, _ image.Point) (seat.Seat, error) {
		return msFail, nil
	}
	seatIsE2E = func() bool { return false }
	newRenderWin = func(_ seat.Screen) (*render.Renderer, error) {
		return nil, errors.New("render failed")
	}
	if err := c.initSeat(image.Pt(640, 480)); err == nil || !msFail.closed.Load() {
		t.Fatalf("expected initSeat error and seat closed, err=%v closed=%v", err, msFail.closed.Load())
	}
	c.Seat = nil

	// 4. initSeat success WITH seatIsE2E() == true + invoke registered mouse-wheel and text-input callbacks!
	msOK := newDiffMockSeat(image.Pt(640, 480))
	newSeatSDL = func(_ *slog.Logger, _ string, _ image.Point) (seat.Seat, error) {
		return msOK, nil
	}
	seatIsE2E = func() bool { return true }
	newRenderWin = render.New
	if err := c.initSeat(image.Pt(640, 480)); err != nil {
		t.Fatalf("initSeat success path failed: %v", err)
	}
	if c.Seat == nil || c.Win == nil || c.Inp == nil {
		t.Fatalf("expected Seat, Win, Inp initialized")
	}
	// Emit mouse wheel and text input events so OnMouseWheel & OnInputString callbacks execute!
	c.Inp.SetTextInput(true)
	c.Inp.InputEvent(&seat.TextInputEvent{Text: "hi"})
	c.Inp.InputEvent(&seat.MouseWheelEvent{Wheel: 1})
	c.Inp.Tick()

	// 5. freeSeat closes seat and nils c.Seat.
	c.freeSeat()
	if c.Seat != nil || !msOK.closed.Load() {
		t.Fatalf("freeSeat did not close/nil seat")
	}

	// 6. errorMessage delegates to showDialogError.
	var gotMsg string
	showDialogError = func(format string, args ...any) error {
		gotMsg = fmt.Sprintf(format, args...)
		return nil
	}
	errorMessage("err %d", 42)
	if gotMsg != "err 42" {
		t.Fatalf("errorMessage got %q, want %q", gotMsg, "err 42")
	}
}

func TestDifferentialClientGameloop(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 256, 256)
	_ = attachDiffMockSeatWin(t, c, image.Pt(256, 256))
	diffSetDataDir(t, diffDataPath(t))
	diffLoadVideoBag(t, c)
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}

	saveMemmapBytes(t, 0x5D4594, 814604, 4)
	saveMemmapBytes(t, 0x5D4594, 816408, 24)
	saveMemmapBytes(t, 0x973A20, 496, 4)

	origGuiFlag := nox_client_gui_flag_815132
	origHost := noxServerHost
	origNotMP := gameIsNotMultiplayer
	origGui1556 := legacy.Get_nox_client_gui_flag_1556112()
	origCliConnected := nox_client_isConnected()
	t.Cleanup(func() {
		nox_client_gui_flag_815132 = origGuiFlag
		noxServerHost = origHost
		gameIsNotMultiplayer = origNotMP
		legacy.Set_nox_client_gui_flag_1556112(origGui1556)
		legacy.Set_dword_5d4594_815056(0)
		nox_xxx_gameSetCliConnected(origCliConnected)
		c.mapsend.CloseDialog()
		c.r.Fonts.Free()
		noxCursors.Select = nil
	})

	// 1. drawAndPresent, mainloopDrawAndPresent, DrawSparks, generateMouseSparks.
	// (a) generateMouseSparks early return when memmap 816408 != 0.
	*memmap.PtrUint32(0x5D4594, 816408) = 1
	c.generateMouseSparks()
	*memmap.PtrUint32(0x5D4594, 816408) = 0

	// (b) generateMouseSparks: distance > 64 arms 816428=1, then emits sparks while moving, then r2 < 10 disarms 816428=0, plus left mouse click explosion sparks!
	*memmap.PtrUint32(0x5D4594, 816420) = 10
	*memmap.PtrUint32(0x5D4594, 816424) = 10
	*memmap.PtrUint32(0x5D4594, 816428) = 0
	*memmap.PtrUint32(0x5D4594, 816416) = 0
	c.Inp.ChangeMousePos(image.Pt(50, 50), true) // r2 = 3200 > 64 -> sets 816428 = 1
	c.generateMouseSparks()
	if memmap.Uint32(0x5D4594, 816428) != 1 {
		t.Fatalf("expected 816428 == 1 after large mouse move")
	}
	// Move while armed -> emits trail sparks!
	c.Inp.ChangeMousePos(image.Pt(100, 100), true)
	c.generateMouseSparks()
	// Stay near same pos (r2 < 10) -> disarms 816428 = 0!
	c.Inp.ChangeMousePos(image.Pt(101, 101), true)
	c.generateMouseSparks()
	if memmap.Uint32(0x5D4594, 816428) != 0 {
		t.Fatalf("expected 816428 == 0 after small move")
	}
	// Left mouse button pressed -> emits explosion sparks!
	c.Seat.(*diffMockSeat).emit(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	c.Inp.Tick()
	c.generateMouseSparks()
	if memmap.Uint32(0x5D4594, 816416) != 1 {
		t.Fatalf("expected 816416 == 1 on left click")
	}
	c.Seat.(*diffMockSeat).emit(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	c.Inp.Tick()
	c.generateMouseSparks()
	if memmap.Uint32(0x5D4594, 816416) != 0 {
		t.Fatalf("expected 816416 == 0 after mouse release")
	}

	// (c) drawAndPresent with nox_client_gui_flag_815132 != 0 (calls AnimTick, generateMouseSparks, mainloopDrawAndPresent, DrawSparks branch 1)
	// and with nox_client_gui_flag_815132 == 0 (DrawSparks branch 2).
	nox_client_gui_flag_815132 = 1
	legacy.Set_nox_client_gui_flag_1556112(0)
	c.drawAndPresent()
	nox_client_gui_flag_815132 = 0
	noxflags.UnsetEngine(noxflags.EnginePause | noxflags.EngineNoRendering)
	c.drawAndPresent()

	// 2. map_download_start and mapDownloadLoop (ALL branches!).
	moveRef, freeMoveRef := alloc.New(legacy.ImageRef{})
	defer freeMoveRef()
	moveRef.RefKind = 2
	moveAnim, freeMoveAnim := alloc.New(legacy.ImageRefAnim{})
	defer freeMoveAnim()
	moveFrames, freeMoveFrames := alloc.Make([]noxrender.ImageHandle{}, 64)
	defer freeMoveFrames()
	moveAnim.ImagesPtr = &moveFrames[0]
	moveAnim.ImagesSz = 64
	moveRef.Field_24 = unsafe.Pointer(moveAnim)
	origMoveCur := noxCursors.Move
	origSelectCur := noxCursors.Select
	noxCursors.Move = moveRef
	noxCursors.Select = moveRef
	t.Cleanup(func() {
		noxCursors.Move = origMoveCur
		noxCursors.Select = origSelectCur
	})

	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	cliConn, err := s.NetStr.NewClient(&netstr.Options{BufferSize: 2048})
	if err != nil {
		t.Fatalf("NetStr.NewClient: %v", err)
	}
	origConn := c.Conn
	c.Conn = cliConn
	t.Cleanup(func() {
		_ = cliConn.Close()
		c.Conn = origConn
	})
	tmpData := t.TempDir()
	// Build a minimal valid encrypted .map file (magic 0xFADEBEEF + empty section terminator).
	goodMapPath := filepath.Join(tmpData, "maps", "goodmap", "goodmap.map")
	if err := os.MkdirAll(filepath.Dir(goodMapPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := cryptfile.OpenGlobal(goodMapPath, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		t.Fatalf("cryptfile.OpenGlobal: %v", err)
	}
	cf := cryptfile.Global()
	cf.WriteU32(0xFADEBEEF)
	cf.WriteU32(0)
	cf.WriteU32(0)
	cf.WriteString8("")
	cryptfile.Close()
	mapBytes, err := os.ReadFile(goodMapPath)
	if err != nil {
		t.Fatalf("read synthetic map: %v", err)
	}
	// Copy minimal mapdnld.wnd into tmpData for ShowMapDownload.
	diffWriteFile(t, filepath.Join(tmpData, "window", "mapdnld.wnd"), []byte(
		"VERSION = 1;\nWINDOW\n  ID = 1600;\n  RECT = 0 0 200 100;\n  STYLE = USER;\n  CHILD\n    ID = 1603;\n    RECT = 10 10 180 30;\n    STYLE = USER;\n  END\nEND\n",
	))
	diffSetDataDir(t, tmpData)
	c.mapsend.Init(c)
	// Ensure valid game mode so map_download_finish won't fail video reset.
	c.videoSetGameMode(image.Pt(640, 480))
	noxflags.SetEngine(noxflags.EngineNoRendering)
	gameIsNotMultiplayer = false

	setCurMap := func(name string) {
		s.nox_xxx_gameSetMapPath_409D70(name)
	}

	// (a) mapDownloadLoop when !Downloading(): map_download_finish == 0 (downloadOK=false) AND == 1 (downloadOK=true + valid map).
	c.mapsend.setDownloading(false)
	c.mapsend.setDownloadOK(false)
	if done, err := c.mapDownloadLoop(false); !done || err == nil {
		t.Fatalf("expected done=true, err!=nil when !Downloading & !downloadOK")
	}
	setCurMap("goodmap.map")
	c.mapsend.setDownloadOK(true)
	if done, err := c.mapDownloadLoop(false); !done || err != nil {
		t.Fatalf("expected done=true, err==nil when !Downloading & downloadOK, got %v %v", done, err)
	}

	// Helper to parse host/port of an httptest.Server.
	setServerAddr := func(u string) {
		u = strings.TrimPrefix(u, "http://")
		host, portStr, _ := net.SplitHostPort(u)
		var port int
		fmt.Sscanf(portStr, "%d", &port)
		noxServerHost = host
		legacy.Set_dword_5d4594_815056(1)
		*memmap.PtrUint32(0x5D4594, 814604) = uint32(port)
	}

	// (b) map_download_start() against a closed port -> maps.NewClient fails (!= ErrAPIUnsupported) -> falls back to native=true,
	//     and with s.SetFrame(1) triggers both Nox_xxx_netRequestMap_43CA50 and Nox_xxx_netKeepAliveSocket_43CA20!
	//     Also attach a custom GUI window that sets Downloading(false) during GUI.Draw() to hit the post-Draw check (both err & nil)!
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()
	setServerAddr("http://" + closedAddr)
	s.SetFrame(1) // Frame()%30 != 0 -> keepalive
	c.map_download_start()
	if !c.mapsend.native {
		t.Fatalf("expected native=true when HTTP server unreachable")
	}

	// (c) HTTP server returning 404 on HEAD /api/v0/maps -> ErrAPIUnsupported branch -> native=true!
	srv404 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv404.Close()
	setServerAddr(srv404.URL)
	c.mapsend.setDownloading(true)
	c.mapsend.setDownloadOK(true)
	if done, err := c.mapDownloadLoop(true); done || err != nil {
		t.Fatalf("expected continue on ErrAPIUnsupported native fallback, got %v %v", done, err)
	}
	if !c.mapsend.native {
		t.Fatalf("expected native=true on ErrAPIUnsupported")
	}

	// (d) Post-processInput !Downloading() check (lines 127-132):
	//     Use onInputTick on mockSeat to flip Downloading=false during c.processInput()!
	ms := c.Seat.(*diffMockSeat)
	for _, okVal := range []bool{false, true} {
		setCurMap("goodmap.map")
		c.mapsend.setDownloading(true)
		c.mapsend.setDownloadOK(okVal)
		c.mapsend.native = true
		ms.onInputTick = func() { c.mapsend.setDownloading(false) }
		done, err := c.mapDownloadLoop(false)
		ms.onInputTick = nil
		if !done || (okVal && err != nil) || (!okVal && err == nil) {
			t.Fatalf("post-processInput okVal=%v got done=%v err=%v", okVal, done, err)
		}
	}

	// (e) Post-GUI.Draw !Downloading() check (lines 138-143):
	//     Attach a GUI window whose Draw callback flips Downloading=false!
	for _, okVal := range []bool{false, true} {
		setCurMap("goodmap.map")
		c.mapsend.setDownloading(true)
		c.mapsend.setDownloadOK(okVal)
		c.mapsend.native = true
		w := c.GUI.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
		w.SetDraw(func(win *gui.Window, data *gui.WindowData) int {
			c.mapsend.setDownloading(false)
			return 1
		})
		done, err := c.mapDownloadLoop(false)
		w.Destroy()
		if !done || (okVal && err != nil) || (!okVal && err == nil) {
			t.Fatalf("post-Draw okVal=%v got done=%v err=%v", okVal, done, err)
		}
	}

	// (f) HTTP map API supported — error download (GET returns 404 -> done chan receives err != nil)!
	srvErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" && r.URL.Path == "/api/v0/maps" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srvErr.Close()
	setServerAddr(srvErr.URL)
	setCurMap("missingmap.map")
	c.mapsend.setDownloading(true)
	c.mapsend.setDownloadOK(true)
	c.ShowMapDownload()
	done, err := c.mapDownloadLoop(true)
	// Poll briefly until goroutine finishes and writes to c.mapsend.done.
	for deadline := time.Now().Add(2 * time.Second); !done && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
		done, err = c.mapDownloadLoop(false)
	}
	if !done || err == nil {
		t.Fatalf("expected HTTP download error, got done=%v err=%v", done, err)
	}

	// (g) HTTP map API supported — successful download:
	//     1. First with invalid map bytes -> download succeeds, then map_download_finish() returns 0 -> error!
	//     2. Second with valid map bytes -> download succeeds, then map_download_finish() returns 1 -> nil!
	var servePayload []byte
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" && r.URL.Path == "/api/v0/maps" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(servePayload)
	}))
	defer srvOK.Close()
	setServerAddr(srvOK.URL)

	// Subcase 1: invalid map bytes -> map_download_finish() == 0!
	servePayload = []byte("NOT_A_VALID_MAP")
	setCurMap("badhttp.map")
	c.mapsend.setDownloading(true)
	c.mapsend.setDownloadOK(true)
	c.ShowMapDownload()
	done, err = c.mapDownloadLoop(true)
	for deadline := time.Now().Add(2 * time.Second); !done && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
		done, err = c.mapDownloadLoop(false)
	}
	if !done || err == nil {
		t.Fatalf("expected map_download_finish failure on bad HTTP map, got done=%v err=%v", done, err)
	}

	// Subcase 2: valid map bytes -> map_download_finish() == 1 -> returns (true, nil)!
	servePayload = mapBytes
	setCurMap("goodhttp.map")
	c.mapsend.setDownloading(true)
	c.mapsend.setDownloadOK(true)
	c.ShowMapDownload()
	done, err = c.mapDownloadLoop(true)
	for deadline := time.Now().Add(2 * time.Second); !done && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
		done, err = c.mapDownloadLoop(false)
	}
	if !done || err != nil {
		t.Fatalf("expected HTTP map download success, got done=%v err=%v", done, err)
	}

	// (h) map_download_start() error log path: use a GUI window draw hook to abort during first mapDownloadLoop!
	setServerAddr("http://" + closedAddr)
	wAbort := c.GUI.NewWindowRaw(nil, 0, 0, 0, 10, 10, nil)
	wAbort.SetDraw(func(win *gui.Window, data *gui.WindowData) int {
		c.mapsend.setDownloading(false)
		c.mapsend.setDownloadOK(false)
		return 1
	})
	c.map_download_start()
	wAbort.Destroy()
	_ = keybind.KeyEsc
}
