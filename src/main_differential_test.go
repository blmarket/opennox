//go:build !server

package opennox

import (
	"encoding/binary"
	"errors"
	"image"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/platform"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
	"github.com/opennox/opennox/v1/legacy"
)

func diffMakeTempDataDir(t *testing.T, omit map[string]bool) string {
	t.Helper()
	src := diffDataPath(t)
	dst := t.TempDir()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("readdir %s: %v", src, err)
	}
	copyFiles := map[string]bool{
		"nox.cfg": true, "nc.obj": true, "ban.txt": true,
		"mapcycle.txt": true, "motd.txt": true, "user.rul": true,
		"opennox.yml": true, "game_ex.cfg": true,
	}
	for _, e := range entries {
		name := e.Name()
		low := strings.ToLower(name)
		if omit[low] {
			continue
		}
		if low == "save" {
			if err := os.MkdirAll(filepath.Join(dst, name), 0o755); err != nil {
				t.Fatalf("mkdir save: %v", err)
			}
			continue
		}
		if low == "maps" {
			mapsDst := filepath.Join(dst, name)
			if err := os.MkdirAll(mapsDst, 0o755); err != nil {
				t.Fatalf("mkdir maps: %v", err)
			}
			mapEntries, err := os.ReadDir(filepath.Join(src, name))
			if err != nil {
				t.Fatalf("readdir maps: %v", err)
			}
			for _, me := range mapEntries {
				if strings.EqualFold(me.Name(), "user.rul") {
					if data, err := os.ReadFile(filepath.Join(src, name, me.Name())); err == nil {
						diffWriteFile(t, filepath.Join(mapsDst, me.Name()), data)
					}
					continue
				}
				if err := os.Symlink(filepath.Join(src, name, me.Name()), filepath.Join(mapsDst, me.Name())); err != nil {
					t.Fatalf("symlink map %s: %v", me.Name(), err)
				}
			}
			continue
		}
		if copyFiles[low] {
			data, err := os.ReadFile(filepath.Join(src, name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			diffWriteFile(t, filepath.Join(dst, name), data)
			continue
		}
		if err := os.Symlink(filepath.Join(src, name), filepath.Join(dst, name)); err != nil {
			t.Fatalf("symlink %s: %v", name, err)
		}
	}
	return dst
}

func saveMainGlobals(t *testing.T) {
	t.Helper()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	origIsDed := mainIsDedicatedServer
	origGOOS := mainGOOS
	origErrMsg := mainErrorMessage
	origFindData := mainFindData
	origInitSeat := mainInitSeat
	origPprof := mainPprofListen
	origFetch := mainFetchLatest
	origIsE2E := mainIsE2E
	origOnDataPath := append([]func(){}, onDataPathSet...)
	origIsServer := isServer
	origIsServerQuest := isServerQuest
	origServerExec := append([]string{}, serverExec...)
	origUseFrameLimit := useFrameLimit
	origMainloopHook := mainloopHook
	origMainloopNoSkip := mainloopNoSkip
	origEnableAudio := nox_enable_audio
	origEnableThreads := nox_enable_threads
	origUnlockSurf := legacyUnlockSurface
	orig805860 := dword_5d4594_805860
	origConfigPath := configPath
	origConfigDirty := configDirty
	origConfigReadOnly := configReadOnly
	origGuiOptionsRes := guiOptionsRes
	origNoSkip := mainloopNoSkip
	origServer := noxServer
	origClient := noxClient
	origData := datapath.Data()

	saveDiffFlags(t)
	legacy.Sub_451850(nil, unsafe.Pointer(&diffEmptyAudioTbl))
	saveMemmapBytes(t, 0x5D4594, 805840, 4)
	saveMemmapBytes(t, 0x5D4594, 805864, 4)

	t.Cleanup(func() {
		_ = os.Chdir(origWD)
		handles.Init()
		mainIsDedicatedServer = origIsDed
		mainGOOS = origGOOS
		mainErrorMessage = origErrMsg
		mainFindData = origFindData
		mainInitSeat = origInitSeat
		mainPprofListen = origPprof
		mainFetchLatest = origFetch
		mainIsE2E = origIsE2E
		onDataPathSet = origOnDataPath
		isServer = origIsServer
		isServerQuest = origIsServerQuest
		serverExec = origServerExec
		useFrameLimit = origUseFrameLimit
		mainloopHook = origMainloopHook
		mainloopNoSkip = origMainloopNoSkip
		nox_enable_audio = origEnableAudio
		nox_enable_threads = origEnableThreads
		legacyUnlockSurface = origUnlockSurf
		dword_5d4594_805860 = orig805860
		configPath = origConfigPath
		configDirty = origConfigDirty
		configReadOnly = origConfigReadOnly
		guiOptionsRes = origGuiOptionsRes
		mainloopNoSkip = origNoSkip
		noxServer = origServer
		noxClient = origClient
		datapath.SetData(origData)
		viper.Reset()
	})
}

func TestDifferentialMainHelpersAndCleanup(t *testing.T) {
	_, c := setupDiffServerClient(t)
	saveMainGlobals(t)
	setupDiffRenderBuf(t, c, 320, 240)
	_ = attachDiffMockSeatWin(t, c, image.Pt(320, 240))

	// 1. ErrExit.Error and nox_exit panic/recover.
	if got := ErrExit(7).Error(); got != "exit code: 7" {
		t.Fatalf("ErrExit(7).Error() = %q", got)
	}
	func() {
		defer func() {
			r := recover()
			if e, ok := r.(ErrExit); !ok || e != 3 {
				t.Fatalf("expected ErrExit(3), got %#v", r)
			}
		}()
		nox_exit(3)
	}()

	// 2. nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode (with non-nil and nil pointers).
	c.videoSetGameMode(image.Pt(800, 600))
	var w, h, d int
	nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(&w, &h, &d)
	if w != 800 || h != 600 || d != 16 {
		t.Fatalf("got (%d,%d,%d), want (800,600,16)", w, h, d)
	}
	nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(nil, nil, nil)

	// 3. videoUpdateGameMode.
	videoUpdateGameMode(image.Pt(640, 480))
	if got := c.videoGetGameMode(); got != (image.Point{X: 640, Y: 480}) {
		t.Fatalf("videoUpdateGameMode failed: got %v", got)
	}

	// 4. sub_4AA9C0 (writes nox.cfg in temp dir, animates menu out).
	dataDir := diffMakeTempDataDir(t, nil)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	_ = noxServer.Strings().ReadFile("nox.str")
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("Fonts.Load: %v", err)
	}
	t.Cleanup(func() {
		c.r.Fonts.Free()
		c.GUI.DestroyAll()
	})
	if legacy.Get_nox_game_showOptions_4AA6B0().Func()() == 0 {
		t.Fatalf("showOptions_4AA6B0 failed")
	}
	guiOptionsRes = image.Pt(800, 600)
	if got := sub_4AA9C0(); got != 1 {
		t.Fatalf("sub_4AA9C0() = %d, want 1", got)
	}
	if anim := legacy.Get_nox_wnd_xxx_1309740(); anim == nil || anim.State() != gui.AnimOut {
		t.Fatalf("expected anim state AnimOut, got %v", anim)
	}

	// 5. sub_43DCC0 and sub_43D970 and sub_4311B0 branches.
	orig93156 := legacy.Get_dword_587000_93156()
	orig816340 := legacy.Get_dword_5d4594_816340()
	orig816348 := legacy.Get_dword_5d4594_816348()
	orig1193336 := dword_5d4594_1193336
	orig805980 := dword_5d4594_805980
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_816340(0)
		if orig93156 != 0 && legacy.Get_dword_587000_93156() == 0 {
			if optRoot := legacy.Get_dword_5d4594_1309720(); optRoot != nil {
				if cb := optRoot.ChildByID(363); cb != nil {
					optRoot.Func94(&WindowEvent0x4007{Win: cb})
				}
			}
		} else if orig93156 == 0 {
			legacy.Sub_43DC00()
		}
		legacy.Set_dword_5d4594_816340(orig816340)
		legacy.Set_dword_5d4594_816348(orig816348)
		dword_5d4594_1193336 = orig1193336
		dword_5d4594_805980 = orig805980
	})

	// Ensure dword_587000_93156 is 1 first (earlier audio tests may have called Sub_43DC00).
	if legacy.Get_dword_587000_93156() == 0 {
		orig816376 := legacy.Get_dword_5d4594_816376()
		legacy.Set_dword_5d4594_816376(1)
		t.Cleanup(func() { legacy.Set_dword_5d4594_816376(orig816376) })
		optRoot := legacy.Get_dword_5d4594_1309720()
		if optRoot == nil {
			_ = c.r.Fonts.Load(0)
			_ = c.r.Bag.ReadVideoBag()
			c.GameAddStateCode(client.StateOptions)
			_ = c.GameStateSwitch()
			optRoot = legacy.Get_dword_5d4594_1309720()
			t.Cleanup(func() {
				nox_video_bagFree_42F4D0()
				noxCursors.Select = nil
				c.r.Fonts.Free()
			})
		}
		if optRoot != nil {
			if cb := optRoot.ChildByID(363); cb != nil {
				optRoot.Func94(&WindowEvent0x4007{Win: cb})
			}
		}
	}

	// (a) dword_587000_93156 != 0, dword_5d4594_816340 == 0 -> early return
	legacy.Set_dword_5d4594_816340(0)
	sub_43DCC0()

	// (b) both non-zero, dword_5d4594_816348 == 3 -> loops once, calls MusicModule.Sub_43D650 & resets to 0
	legacy.Set_dword_5d4594_816340(1)
	legacy.Set_dword_5d4594_816348(3)
	sub_43D970()
	if legacy.Get_dword_5d4594_816340() != 0 || legacy.Get_dword_5d4594_816348() != 0 {
		t.Fatalf("expected 816340 and 816348 cleared by sub_43D970")
	}

	// (c) dword_587000_93156 == 0 -> early return
	legacy.Sub_43DC00()
	sub_43DCC0()

	// (d) sub_4311B0 with non-nil dword_5d4594_805980 and non-zero dword_5d4594_1193336
	dword_5d4594_805980 = sub_4866F0("audio", "audio")
	if dword_5d4594_805980 == nil {
		t.Fatal("expected non-nil audio bag from sub_4866F0")
	}
	dword_5d4594_1193336 = 1
	sub_4311B0()
	if dword_5d4594_805980 != nil || dword_5d4594_1193336 != 0 {
		t.Fatalf("expected audio pointers cleared by sub_4311B0")
	}
}

func TestDifferentialMainRunArgsErrorsAndPaths(t *testing.T) {
	saveMainGlobals(t)
	mainFetchLatest = func() string { return "" }
	var pprofMu sync.Mutex
	var pprofHosts []string
	mainPprofListen = func(addr string, _ http.Handler) error {
		pprofMu.Lock()
		pprofHosts = append(pprofHosts, addr)
		pprofMu.Unlock()
		return errors.New("stub pprof error")
	}

	// 1. Flag parse error.
	if err := runArgs([]string{"nox", "-unknown-flag-xyz"}, func() error { return nil }); err == nil {
		t.Fatal("expected flag parse error")
	}

	// 2. readConfig error + non-empty logDir error (blocker file) + pprof explicit addr.
	tmp := t.TempDir()
	blocker := filepath.Join(tmp, "notadir")
	diffWriteFile(t, blocker, []byte("x"))
	badCfg := filepath.Join(tmp, "bad.yml")
	diffWriteFile(t, badCfg, []byte(":::invalid:yaml:[\n"))
	err := runArgs([]string{"nox", "-logs=" + blocker, "-pprof=127.0.0.1:0", "-config=" + badCfg}, func() error { return nil })
	if err == nil || !strings.Contains(err.Error(), "cannot read config") {
		t.Fatalf("expected cannot read config error, got %v", err)
	}

	// 3. FindData() == "" for both windows and linux GOOS, with default log dir (logs="").
	viper.Reset()
	t.Setenv("NOX_DATA", "")
	t.Setenv("NOX_DEV", "")
	t.Setenv("NOX_E2E", "")
	goodCfgDir := t.TempDir()
	goodCfg := filepath.Join(goodCfgDir, "opennox.yml")
	diffWriteFile(t, goodCfg, []byte("video:\n  width: 640\n  height: 480\n"))
	mainFindData = func() string { return "" }
	var errMsgs []string
	mainErrorMessage = func(format string, args ...any) {
		errMsgs = append(errMsgs, format)
	}
	mainGOOS = "windows"
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs1"), "-config=" + goodCfg}, func() error { return nil }); err == nil {
		t.Fatal("expected cannot find Nox data dir error (windows)")
	}
	mainGOOS = "linux"
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs2"), "-config=" + goodCfg}, func() error { return nil }); err == nil {
		t.Fatal("expected cannot find Nox data dir error (linux)")
	}
	if len(errMsgs) != 2 || !strings.Contains(errMsgs[0], "windows") || !strings.Contains(errMsgs[1], "linux") {
		t.Fatalf("unexpected error messages: %#v", errMsgs)
	}

	// 4. FindData() returns subdir inside config dir -> relativized & saved, then fails at Chdir (nonexistent).
	nonExistentSub := filepath.Join(goodCfgDir, "missing_data")
	mainFindData = func() string { return nonExistentSub }
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs3"), "-config=" + goodCfg}, func() error { return nil }); err == nil {
		t.Fatal("expected Chdir error for nonexistent FindData path")
	}

	// 5. Path from config file (absolute path inside config dir) -> relativized, fails at ReadFile("nox.str").
	viper.Reset()
	emptyDataDir := filepath.Join(goodCfgDir, "empty_data")
	if err := os.MkdirAll(emptyDataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgWithData := filepath.Join(goodCfgDir, "with_data.yml")
	diffWriteFile(t, cfgWithData, []byte("game:\n  data: "+emptyDataDir+"\n"))
	calledOnDataPath := false
	registerOnDataPathSet(func() { calledOnDataPath = true })
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs4"), "-config=" + cfgWithData}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "failed to load strings file") {
		t.Fatalf("expected failed to load strings file error, got %v", err)
	}
	if !calledOnDataPath {
		t.Fatal("expected registerOnDataPathSet callback invoked")
	}

	// 6. Path from NOX_DATA env var + initSeat error.
	t.Setenv("NOX_DATA", diffDataPath(t))
	mainInitSeat = func(c *Client, sz image.Point) error {
		return errors.New("seat init failed")
	}
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs5"), "-config=" + goodCfg}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "seat init failed") {
		t.Fatalf("expected seat init failed error, got %v", err)
	}
	t.Setenv("NOX_DATA", "")

	// Helper to attach mock seat inside mainInitSeat.
	mainInitSeat = func(c *Client, sz image.Point) error {
		_ = attachDiffMockSeatWin(t, c, sz)
		return nil
	}

	// 7. -record error and -replay error (with -noDraw so initSeat skipped).
	dataDirBase := diffMakeTempDataDir(t, nil)
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs6"), "-config=" + goodCfg, "-data=" + dataDirBase, "-noDraw", "-record=" + filepath.Join(tmp, "nodir", "rec.rep")}, func() error { return nil }); err == nil {
		t.Fatal("expected record file error")
	}
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs7"), "-config=" + goodCfg, "-data=" + dataDirBase, "-noDraw", "-replay=" + filepath.Join(tmp, "missing.rep")}, func() error { return nil }); err == nil {
		t.Fatal("expected replay file error")
	}

	// 8. Missing maps dir -> cannot find maps error.
	dataNoMaps := diffMakeTempDataDir(t, map[string]bool{"maps": true})
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs8"), "-config=" + goodCfg, "-data=" + dataNoMaps, "-noDraw"}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "cannot find maps") {
		t.Fatalf("expected cannot find maps error, got %v", err)
	}

	// 9. Missing nox.cfg & default.cfg -> failed to load config file error.
	dataNoCfg := diffMakeTempDataDir(t, map[string]bool{"nox.cfg": true, "default.cfg": true})
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs9"), "-config=" + goodCfg, "-data=" + dataNoCfg, "-noDraw"}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "failed to load config file") {
		t.Fatalf("expected failed to load config file error, got %v", err)
	}

	// 10. Invalid game_ex.cfg -> failed to load gameex config file error.
	dataBadGameEx := diffMakeTempDataDir(t, nil)
	diffWriteFile(t, filepath.Join(dataBadGameEx, "game_ex.cfg"), []byte("AUTO_SHIELD = notabool\n"))
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs10"), "-config=" + goodCfg, "-data=" + dataBadGameEx, "-noDraw"}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "failed to load gameex config file") {
		t.Fatalf("expected failed to load gameex config file error, got %v", err)
	}

	// 11. Missing fonts -> failed to update video mode error.
	dataNoFont := diffMakeTempDataDir(t, map[string]bool{"default.fnt": true})
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs11"), "-config=" + goodCfg, "-data=" + dataNoFont, "-noaudio"}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "failed to update video mode") {
		t.Fatalf("expected failed to update video mode error, got %v", err)
	}

	// 12. Missing video.bag -> ReadVideoBag error (with mainIsDedicatedServer=true to also hit dedicated branch).
	dataNoBag := diffMakeTempDataDir(t, map[string]bool{"video.bag": true, "video.idx": true, "video8.bag": true, "video8.idx": true})
	mainIsDedicatedServer = true
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs12"), "-config=" + goodCfg, "-data=" + dataNoBag, "-noaudio"}, func() error { return nil }); err == nil {
		t.Fatal("expected ReadVideoBag error")
	}
	mainIsDedicatedServer = false

	// 13. Missing thing.bin -> failed to load bin files error.
	closeThings()
	dataNoThing := diffMakeTempDataDir(t, map[string]bool{"thing.bin": true})
	if err := runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs13"), "-config=" + goodCfg, "-data=" + dataNoThing, "-noaudio"}, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "failed to load bin files") {
		t.Fatalf("expected failed to load bin files error, got %v", err)
	}

	// 14. Full successful runArgs covering all CLI flags, Lang==6, rcon error in non-dev mode, and cleanup()!
	dataLang6 := diffMakeTempDataDir(t, map[string]bool{"nox.csf": true})
	csfBytes, err := os.ReadFile(filepath.Join(diffDataPath(t), "nox.csf"))
	if err != nil {
		t.Fatalf("read nox.csf: %v", err)
	}
	binary.LittleEndian.PutUint32(csfBytes[20:24], 6) // Korean/CJK -> SetBold(false)
	diffWriteFile(t, filepath.Join(dataLang6, "nox.csf"), csfBytes)

	// (a) rcon bind error in non-dev mode returns error.
	recFile := filepath.Join(tmp, "valid.rep")
	err = runArgs([]string{
		"nox",
		"-config=" + goodCfg,
		"-data=" + dataLang6,
		"-window", "-swindow", "-fullscreen", "-minimize",
		"-nolimit", "-drop=5", "-notext", "-lock", "-safe",
		"-noaudio", "-noMMX", "-nothread", "-noFloor", "-nosoft", "-noskip",
		"-port=18591", "-clientport=18592",
		"-record=" + recFile,
		"-rcon=127.0.0.1:-1",
	}, func() error {
		return nil
	})
	if err == nil {
		t.Fatal("expected rcon bind error in non-dev mode")
	}
	if noxServer != nil {
		noxServer.nox_xxx_replayStopSave_4D33B0()
	}

	// (b) Dev mode (NOX_DEV=true): pprof default host, rcon error logged (not fatal), loopFunc exercises noxflags callbacks & ErrExit(0) & cleanup()!
	t.Setenv("NOX_DEV", "true")
	if !env.IsDevMode() {
		t.Fatal("expected env.IsDevMode() == true")
	}
	err = runArgs([]string{
		"nox",
		"-logs=" + filepath.Join(tmp, "logs14"),
		"-config=" + goodCfg,
		"-data=" + dataLang6,
		"-serveronly",
		"-rcon=127.0.0.1:-1",
	}, func() error {
		// Trigger OnGameChange, OnGameSet, OnGameUnset callbacks registered by runArgs.
		noxflags.SetGame(noxflags.GameServerSettings | noxflags.GameSuddenDeath | noxflags.GameHost)
		noxflags.UnsetGame(noxflags.GameSuddenDeath)
		cleanup()
		nox_exit(0)
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil from ErrExit(0), got %v", err)
	}
	t.Setenv("NOX_DEV", "")

	// (c) E2E mode (mainIsE2E=true), valid rcon on ephemeral port (127.0.0.1:0), replay open, ErrExit(2) -> returns ErrExit(2).
	origPlat := platform.Get()
	origE2ERec := e2eRecord
	origE2ERecording := e2e.recording
	e2eRecord = filepath.Join(tmp, "e2e_rec.yaml")
	mainIsE2E = func() bool { return true }
	err = runArgs([]string{
		"nox",
		"-config=" + goodCfg,
		"-data=" + dataDirBase,
		"-noaudio",
		"-replay=" + recFile,
		"-rcon=127.0.0.1:0",
		"-rcon-pass=secret",
	}, func() error {
		time.Sleep(10 * time.Millisecond) // allow rcon.Serve goroutine to start
		cleanup()
		nox_exit(2)
		return nil
	})
	mainIsE2E = env.IsE2E
	e2eRecord = origE2ERec
	e2e.recording = origE2ERecording
	platform.Set(origPlat)
	if !errors.Is(err, ErrExit(2)) {
		t.Fatalf("expected ErrExit(2), got %v", err)
	}

	// (d) Non-ErrExit panic is re-panicked by runArgs defer.
	func() {
		defer func() {
			r := recover()
			if r != "boom-test" {
				t.Fatalf("expected re-panic 'boom-test', got %#v", r)
			}
		}()
		_ = runArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs15"), "-config=" + goodCfg, "-data=" + dataDirBase, "-noaudio", "-noDraw"}, func() error {
			cleanup()
			panic("boom-test")
		})
	}()

	// 15. RunArgs & RunServerArgs wrappers.
	// - RunServerArgs: with dataDirBase missing so_beach.map -> MainLoop() returns map load error immediately!
	dataNoBeach := diffMakeTempDataDir(t, map[string]bool{"maps": true})
	if err := os.MkdirAll(filepath.Join(dataNoBeach, "maps", "estate"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(diffDataPath(t), "maps", "estate", "estate.map"), filepath.Join(dataNoBeach, "maps", "estate", "estate.map")); err != nil {
		t.Fatal(err)
	}
	if err := RunServerArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs16"), "-config=" + goodCfg, "-data=" + dataNoBeach, "-noaudio", "-noDraw"}); err == nil {
		t.Fatal("expected RunServerArgs MainLoop error when so_beach.map is missing")
	}
	handles.Init()
	if noxServer != nil {
		noxServer.nox_xxx_servEndSession_4D3200()
	}
	cleanup()

	// - RunArgs: exit cleanly via mainloopHook on first loop iteration.
	mainloopHook = func() {
		mainloopHook = nil
		cleanup()
		nox_exit(0)
	}
	if err := RunArgs([]string{"nox", "-logs=" + filepath.Join(tmp, "logs17"), "-config=" + goodCfg, "-data=" + dataDirBase, "-noaudio"}); err != nil {
		t.Fatalf("RunArgs unexpected err: %v", err)
	}

	// Allow pprof goroutine a tiny moment to complete.
	time.Sleep(10 * time.Millisecond)
	pprofMu.Lock()
	if len(pprofHosts) == 0 {
		t.Fatal("expected pprof listener called")
	}
	pprofMu.Unlock()
}
