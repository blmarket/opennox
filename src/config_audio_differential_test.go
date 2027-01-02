package opennox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialConfig(t *testing.T) {
	setupDiffServerClient(t)

	// 1. initConfigPaths covering getwd error, AppUserDir non-empty/empty, XDG_CONFIG_HOME, SNAP_REAL_HOME.
	snapDir := t.TempDir()
	xdgDir := t.TempDir()
	realHome := t.TempDir()
	t.Setenv("SNAP_NAME", "opennox")
	t.Setenv("SNAP_USER_COMMON", snapDir)
	t.Setenv("XDG_CONFIG_HOME", xdgDir)
	t.Setenv("SNAP_REAL_HOME", realHome)
	initConfigPaths(func() (string, error) { return "", errors.New("wd fail") })
	if configPath != filepath.Join(snapDir, "opennox.yml") {
		t.Fatalf("snap configPath = %q", configPath)
	}

	t.Setenv("SNAP_NAME", "")
	t.Setenv("SNAP_USER_COMMON", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("SNAP_REAL_HOME", "")
	wd := t.TempDir()
	initConfigPaths(func() (string, error) { return wd, nil })
	if configPath != filepath.Join(wd, "opennox.yml") {
		t.Fatalf("wd configPath = %q", configPath)
	}

	// 2. configStrPtr, configBoolPtr, configHiddenBoolPtr (with and without env).
	var sVal1, sVal2 string
	var bVal1, bVal2, hbVal1, hbVal2 bool
	t.Setenv("DIFF_TEST_STR", "from-env")
	t.Setenv("DIFF_TEST_BOOL", "true")
	t.Setenv("DIFF_TEST_HBOOL", "true")
	configStrPtr("diff.test.str1", "DIFF_TEST_STR", "def1", &sVal1)
	configStrPtr("diff.test.str2", "", "def2", &sVal2)
	configBoolPtr("diff.test.bool1", "DIFF_TEST_BOOL", false, &bVal1)
	configBoolPtr("diff.test.bool2", "", true, &bVal2)
	configHiddenBoolPtr("diff.test.hbool1", "DIFF_TEST_HBOOL", &hbVal1)
	configHiddenBoolPtr("diff.test.hbool2", "", &hbVal2)
	if sVal1 != "from-env" || sVal2 != "def2" || !bVal1 || !bVal2 || !hbVal1 || hbVal2 {
		t.Fatalf("config ptr mismatch: %q %q %v %v %v %v", sVal1, sVal2, bVal1, bVal2, hbVal1, hbVal2)
	}

	// 3. writeConfig + maybeWriteConfig:
	// - not dirty -> no-op
	configDirty = false
	maybeWriteConfig()

	// - readOnly -> returns nil without writing
	configReadOnly = true
	if err := writeConfig(); err != nil {
		t.Fatalf("writeConfig readOnly: %v", err)
	}

	// - writable success via maybeWriteConfig
	cfgOut := filepath.Join(t.TempDir(), "written.yml")
	configReadOnly = false
	configPath = cfgOut
	writeConfigLater()
	maybeWriteConfig()
	if _, err := os.Stat(cfgOut); err != nil {
		t.Fatalf("expected written config at %q: %v", cfgOut, err)
	}

	// - write error (parent directory does not exist)
	configPath = filepath.Join(t.TempDir(), "missing-dir", "opennox.yml")
	if err := writeConfig(); err == nil {
		t.Fatal("expected writeConfig error on missing directory")
	}

	// 4. readConfig:
	// Keep only our lightweight onConfigRead callbacks during readConfig calls.
	cbCalled := 0
	onConfigRead = append(onConfigRead[len(onConfigRead)-6:], func() { cbCalled++ })

	// - valid YAML file
	validCfg := filepath.Join(t.TempDir(), "valid.yml")
	diffWriteFile(t, validCfg, []byte("diff:\n  test:\n    str2: updated\n"))
	if err := readConfig(validCfg); err != nil {
		t.Fatalf("readConfig valid: %v", err)
	}
	if sVal2 != "updated" || cbCalled != 1 || configDirty {
		t.Fatalf("readConfig valid state: sVal2=%q cb=%d dirty=%v", sVal2, cbCalled, configDirty)
	}

	// - missing file -> uses defaults, marks dirty
	missingCfg := filepath.Join(t.TempDir(), "does-not-exist.yml")
	if err := readConfig(missingCfg); err != nil {
		t.Fatalf("readConfig missing: %v", err)
	}
	if !configDirty {
		t.Fatal("expected configDirty=true on missing config")
	}

	// - binary/extensionless file named "opennox" -> hits filepath.Base == configName branch
	binCfg := filepath.Join(t.TempDir(), "opennox")
	diffWriteFile(t, binCfg, []byte{0x7f, 'E', 'L', 'F', 0, 1, 2, 3})
	configDirty = false
	if err := readConfig(binCfg); err != nil {
		t.Fatalf("readConfig extensionless opennox: %v", err)
	}
	if !configDirty {
		t.Fatal("expected configDirty=true for extensionless opennox file")
	}

	// - invalid YAML syntax -> returns parse error
	badCfg := filepath.Join(t.TempDir(), "bad.yml")
	diffWriteFile(t, badCfg, []byte(":\n\t[invalid\n"))
	if err := readConfig(badCfg); err == nil {
		t.Fatal("expected parse error for invalid YAML")
	}
}

func TestLegacyConfigMissingBindings(t *testing.T) {
	s, c := setupDiffServerClient(t)
	oldKeys, oldPickup, oldE2E := keyBinding, legacy.Nox_client_mousePriKey_430AF0(), isE2EFunc
	t.Cleanup(func() {
		keyBinding, isE2EFunc = oldKeys, oldE2E
		legacy.Sub_430AA0(oldPickup)
	})
	keyBinding = keybind.New(s.Strings())
	isE2EFunc = func() bool { return false }
	t.Chdir(t.TempDir())
	diffWriteFile(t, "default.cfg", []byte("Gamma = invalid\n---\nMousePickup = Left\nMOUSE_BUTTON_RIGHT = MoveForward\nSPACE = Jump\n---\n"))
	for _, tc := range []struct {
		name, bindings string
		wantDefault    bool
	}{
		{"empty", "", true},
		{"custom", "W = MoveForward\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diffWriteFile(t, "nox.cfg", []byte("Version = 65540\n---\nMousePickup = Right\n"+tc.bindings+"---\n"))
			if err := nox_common_readcfgfile("nox.cfg", false); err != nil {
				t.Fatal(err)
			}
			if legacy.Nox_client_mousePriKey_430AF0() != 1 {
				t.Error("lost mouse pickup preference")
			}
			if c.ctrl.hasDefBinding(keybind.EventMoveForward, keybind.KeyRightMouse) != tc.wantDefault ||
				c.ctrl.hasDefBinding(keybind.EventJump, keybind.KeySpace) != tc.wantDefault ||
				c.ctrl.hasDefBinding(keybind.EventMoveForward, keybind.KeyW) == tc.wantDefault {
				t.Errorf("unexpected bindings: %v", c.ctrl.listBindings())
			}
		})
	}
}

func TestDifferentialConfigLegacy(t *testing.T) {
	s, c := setupDiffServerClient(t)
	_ = s
	origE2E := isE2EFunc
	origGamma := legacyGamma
	origGamma2 := legacyGamma2
	origGamma2Set := legacyGamma2Set
	origUnlock := legacyUnlockSurface
	origProfiled := legacyProfiled
	origConnTypes := append([]struct {
		Name string
		Val  int
	}{}, configConnTypes...)
	origFS := g_fullscreen_cfg
	origScaled := g_scaled_cfg
	origKeyBinding := keyBinding
	origParseHotkeys := parseConfigHotkeysLine
	keyBinding = keybind.New(s.Strings())
	t.Cleanup(func() {
		isE2EFunc = origE2E
		legacyGamma = origGamma
		legacyGamma2 = origGamma2
		legacyGamma2Set = origGamma2Set
		legacyUnlockSurface = origUnlock
		legacyProfiled = origProfiled
		configConnTypes = origConnTypes
		g_fullscreen_cfg = origFS
		g_scaled_cfg = origScaled
		keyBinding = origKeyBinding
		parseConfigHotkeysLine = origParseHotkeys
	})

	// Volume helpers: all 3 channels + default fallback + clamping + parse error.
	if err := configParseVolume("not-a-num", VolumeFX); err == nil {
		t.Fatal("expected volume parse error")
	}
	if err := configParseVolume("999999", VolumeFX); err != nil {
		t.Fatalf("configParseVolume clamp: %v", err)
	}
	if configGetVolume(VolumeFX) != VolumeMax {
		t.Fatalf("FXVolume = %d, want %d", configGetVolume(VolumeFX), VolumeMax)
	}
	configSetVolume(8192, VolumeDialog)
	configSetVolume(4096, VolumeMusic)
	if configGetVolume(VolumeDialog) != 8192 || configGetVolume(VolumeMusic) != 4096 {
		t.Fatal("dialog/music volume mismatch")
	}
	if configGetVolume(VolumeControl(99)) != VolumeMax {
		t.Fatal("unknown volume channel should return VolumeMax")
	}
	if g := configGetVolumeGain(VolumeDialog); g < 0.49 || g > 0.51 {
		t.Fatalf("volume gain = %v, want 0.5", g)
	}

	// parseLegacyConfig: cfg.Parse error (failing reader).
	if err := parseLegacyConfig(errReader{}, false); err == nil {
		t.Fatal("expected cfg.Parse error")
	}
	// Empty config (0 sections) with skip=false and skip=true.
	if err := parseLegacyConfig(strings.NewReader(""), false); err != nil {
		t.Fatalf("empty cfg: %v", err)
	}
	if err := parseLegacyConfig(strings.NewReader(""), true); err != nil {
		t.Fatalf("empty cfg skip: %v", err)
	}
	// Section 1 hotkey parse error (via parseConfigHotkeysLine seam).
	parseConfigHotkeysLine = func(key, val string) int { return 0 }
	if err := parseLegacyConfig(strings.NewReader("Version = 65540\n---\nINVALID_BINDING_KEY = BadVal\n---\n"), false); err == nil {
		t.Fatal("expected hotkey parse error")
	}
	parseConfigHotkeysLine = nox_client_parseConfigHotkeysLine

	// Exercise EVERY valid key in nox_common_parsecfg_all (both 0 and 1 / low and high / boundary values).
	// Include temporary out-of-range ConnectionType in configConnTypes to hit `if v < 0 || v > 4 { v = 4 }`.
	configConnTypes = append(configConnTypes, struct {
		Name string
		Val  int
	}{Name: "OverRange", Val: 9})
	rnd, err := render.New(&diffDummyScreen{})
	if err != nil {
		t.Fatalf("render.New: %v", err)
	}
	c.Win = rnd
	c.UpdateFullScreen(-4) // so GetWindowMode() <= -4 branch runs on Fullscreen

	fullCfg := `Version = 65536
ServerName = NoxWorld
Version = 65540
ServerName = My_Test_Server
VideoMode = 800 600 16
VideoSize = 85
Gamma = 60
Gamma2 = 1.25
FXVolume = 1000
DialogVolume = 2000
MusicVolume = 3000
LastServer = 127.0.0.1
UnlockSurface = 1
UnlockSurface = 0
SoftShadowEdge = 1
SoftShadowEdge = 0
DrawFrontWalls = 1
DrawFrontWalls = 0
TranslucentFrontWalls = 1
TranslucentFrontWalls = 0
HighResFrontWalls = 1
HighResFrontWalls = 0
HighResFloors = 1
HighResFloors = 0
LockHighResFloors = 1
LockHighResFloors = 0
TexturedFloors = 1
TexturedFloors = 0
TranslucentConsole = 1
TranslucentConsole = 0
RenderGlow = 1
RenderGlow = 0
RenderGUI = 1
RenderGUI = 0
FadeObjects = 1
FadeObjects = 0
TrackData = 1
RenderBubbles = 1
RenderBubbles = 0
SysopPassword = sysop
ServerPassword = srvpass
Profiled = 1
SanctuaryHelp = 1
MaxPacketLossPct = 15
SendMessageOfTheDay = 1
InternetUpdateRate = 0
InternetUpdateRate = 2
InternetUpdateRate = 9
ConnectionType = 99
ConnectionType = 4
ConnectionType = 9
MapCycle = 1
LANFilters = 1,2,3
INETFilters = 4,5,6
LessonLimit = 1,2,3,4,5
TimeLimit = 10,20,30,40,50
PlayerSkeletons = 1
PlayerSkeletons = 0
BroadcastGestures = 1
BroadcastGestures = 0
LatencyCompensation = 10 20
Closed = 1
Closed = 0
Private = 1
Private = 0
AudioThreshold = -5
AudioThreshold = 150
AudioThreshold = 50
MaxPlayers = 0
MaxPlayers = 999
MaxPlayers = 16
RestrictedClasses = 1
RestrictedPing = 10 200
LimitMaxRes = 1
LimitMaxRes = 0
ItemRespawn = 1
ItemRespawn = 0
CamperAlarm = 1
CamperAlarm = 0
MinKickVotes = 3
ResetQuestMinVotes = 2
KickQuestPlayerMinVotes = 2
Fullscreen = 0
Stretched = 1
InputSensitivity = 1.5
DeathmatchMapCycleIndex = 2
UnknownExtraKey = ignored
---
MousePickup = Left
---
`
	if err := parseLegacyConfig(strings.NewReader(fullCfg), false); err != nil {
		t.Fatalf("fullCfg parse failed: %v", err)
	}
	if s.getServerName() != "My Test Server" {
		t.Fatalf("ServerName = %q", s.getServerName())
	}
	if got := s.getServerMaxPlayers(); got != 16 {
		t.Fatalf("MaxPlayers = %d, want 16", got)
	}
	_ = common.MaxPlayers

	// Exercise EVERY error branch in nox_common_parsecfg_all.
	badLines := []string{
		"Version = bad",
		"VideoMode = 800",
		"VideoMode = bad 600",
		"VideoMode = 800 bad",
		"VideoSize = bad",
		"Gamma = bad",
		"Gamma2 = bad",
		"FXVolume = bad",
		"DialogVolume = bad",
		"MusicVolume = bad",
		"UnlockSurface = bad",
		"SoftShadowEdge = bad",
		"DrawFrontWalls = bad",
		"TranslucentFrontWalls = bad",
		"HighResFrontWalls = bad",
		"HighResFloors = bad",
		"LockHighResFloors = bad",
		"TexturedFloors = bad",
		"TranslucentConsole = bad",
		"RenderGlow = bad",
		"RenderGUI = bad",
		"FadeObjects = bad",
		"TrackData = bad",
		"RenderBubbles = bad",
		"Profiled = bad",
		"SanctuaryHelp = bad",
		"MaxPacketLossPct = bad",
		"SendMessageOfTheDay = bad",
		"InternetUpdateRate = bad",
		"ConnectionType = bad",
		"MapCycle = bad",
		"LANFilters = bad",
		"INETFilters = bad",
		"LessonLimit = 1,2",
		"LessonLimit = 1,bad,3,4,5",
		"TimeLimit = 1,2",
		"TimeLimit = 1,bad,3,4,5",
		"PlayerSkeletons = bad",
		"BroadcastGestures = bad",
		"LatencyCompensation = 10",
		"LatencyCompensation = bad 20",
		"LatencyCompensation = 10 bad",
		"Closed = bad",
		"Private = bad",
		"AudioThreshold = bad",
		"MaxPlayers = bad",
		"RestrictedClasses = bad",
		"RestrictedPing = 10",
		"RestrictedPing = bad 200",
		"RestrictedPing = 10 bad",
		"LimitMaxRes = bad",
		"ItemRespawn = bad",
		"CamperAlarm = bad",
		"MinKickVotes = bad",
		"ResetQuestMinVotes = bad",
		"KickQuestPlayerMinVotes = bad",
		"Fullscreen = bad",
		"Stretched = bad",
		"InputSensitivity = bad",
		"DeathmatchMapCycleIndex = bad",
	}
	for _, line := range badLines {
		if err := parseLegacyConfig(strings.NewReader(line+"\n"), false); err == nil {
			t.Fatalf("expected error for %q, got nil", line)
		}
	}

	// File-based read/write paths in temp working directory.
	tmpDir := t.TempDir()
	t.Chdir(tmpDir)

	// isE2E() == true paths for nox_common_readcfgfile and writeConfigLegacy.
	isE2EFunc = func() bool { return true }
	if err := nox_common_readcfgfile("ignored.cfg", false); err != nil {
		t.Fatalf("e2e readcfgfile: %v", err)
	}
	if err := writeConfigLegacy("ignored.cfg"); err != nil {
		t.Fatalf("e2e writeConfigLegacy: %v", err)
	}

	// isE2E() == false paths:
	isE2EFunc = func() bool { return false }

	// 1) nox_common_writecfgfile success + error (missing subdir)
	legacyGamma2Set = true
	nox_common_writecfgfile("out.cfg")
	if _, err := os.Stat(filepath.Join(tmpDir, "out.cfg")); err != nil {
		t.Fatalf("out.cfg not written: %v", err)
	}
	nox_common_writecfgfile(filepath.Join(tmpDir, "no-such-dir", "out.cfg"))

	// Also call writeConfigLegacyMain with Version already set and Gamma2 unset, and volume timers disabled/enabled.
	var preSect cfg.Section
	preSect.Set("Version", "99999")
	legacyGamma2Set = false
	writeConfigLegacyMain(&preSect)
	legacy.Sub_453050()
	legacy.Sub_44D960()
	legacy.Sub_43DC00()
	writeConfigLegacyMain(&preSect)

	// 2) nox_common_readcfgfile: direct file exists & valid.
	if err := nox_common_readcfgfile("out.cfg", false); err != nil {
		t.Fatalf("read out.cfg: %v", err)
	}
	// 3) nox_common_readcfgfile: direct file exists & invalid (non-NotExist error).
	diffWriteFile(t, filepath.Join(tmpDir, "bad.cfg"), []byte("Version = bad\n"))
	if err := nox_common_readcfgfile("bad.cfg", false); err == nil {
		t.Fatal("expected parse error for bad.cfg")
	}
	// 4) nox_common_readcfgfile: missing file AND missing default.cfg -> returns orig NotExist.
	if err := nox_common_readcfgfile("missing.cfg", false); !os.IsNotExist(err) {
		t.Fatalf("expected NotExist, got %v", err)
	}
	// 5) nox_common_readcfgfile: missing file AND invalid default.cfg -> returns parse error.
	diffWriteFile(t, filepath.Join(tmpDir, "default.cfg"), []byte("Version = bad\n"))
	if err := nox_common_readcfgfile("missing.cfg", false); err == nil || os.IsNotExist(err) {
		t.Fatalf("expected parse error from default.cfg, got %v", err)
	}
	// 6) nox_common_readcfgfile: missing file AND valid default.cfg -> reads default and writes nox.cfg.
	diffWriteFile(t, filepath.Join(tmpDir, "default.cfg"), []byte("Version = 65540\nFXVolume = 1000\nDialogVolume = 2000\nMusicVolume = 3000\n---\n"))
	if err := nox_common_readcfgfile("missing.cfg", false); err != nil {
		t.Fatalf("fallback default.cfg failed: %v", err)
	}
	// The fallback writes nox.cfg before the audio device is opened.
	if err := noxConfigRead("nox.cfg", false); err != nil {
		t.Fatal(err)
	}
	for channel, want := range []int{1000, 2000, 3000} {
		if got := configGetVolume(VolumeControl(channel)); got != want {
			t.Errorf("volume %d after fallback = %d, want %d", channel, got, want)
		}
	}
	_ = ifs.Open
}

func TestDifferentialAudioAIL(t *testing.T) {
	setupDiffServerClient(t)
	origRegTimer := ailRegisterTimer
	origWaveOpen := ailWaveOutOpen
	origEnableAudio := nox_enable_audio
	origAudioDev := audioDev
	origTimer := audioTimer93944
	orig805980 := dword_5d4594_805980
	orig1193336 := dword_5d4594_1193336
	t.Cleanup(func() {
		ailRegisterTimer = origRegTimer
		ailWaveOutOpen = origWaveOpen
		nox_enable_audio = origEnableAudio
		sub_43EC10()
		sub_43E9F0()
		audioDev = origAudioDev
		audioTimer93944 = origTimer
		if dword_5d4594_805980 != nil && dword_5d4594_805980 != orig805980 {
			dword_5d4594_805980.Free()
		}
		dword_5d4594_805980 = orig805980
		dword_5d4594_1193336 = orig1193336
	})

	// 1. audioLevel, sub_486F30, sub_486EF0 (0 and 1).
	if got := audioLevel(0x4000 << 16); got != 127 {
		t.Fatalf("audioLevel(max) = %d, want 127", got)
	}
	dword_5d4594_1193336 = 0
	sub_486EF0()
	sub_486F30()
	sub_486EF0()

	// 2. sub_43E940 failure (RegisterTimer returns MaxUint32) and success (capturing & running timer callback).
	var drvState audioDriverState
	ailRegisterTimer = func(f func(uint32)) ail.Timer { return ^ail.Timer(0) }
	if got := sub_43E940(unsafe.Pointer(&drvState)); got == 0 {
		t.Fatal("expected error when RegisterTimer returns MaxUint32")
	}
	sub_43E9F0() // timer == MaxUint32 branch

	var capturedTimerFn func(uint32)
	ailRegisterTimer = func(f func(uint32)) ail.Timer {
		capturedTimerFn = f
		return ail.RegisterTimer(f)
	}
	if got := sub_43E940(unsafe.Pointer(&drvState)); got != 0 || drvState.MaxChannels != 1 {
		t.Fatalf("sub_43E940 failed: got=%d maxCh=%d", got, drvState.MaxChannels)
	}
	if capturedTimerFn != nil {
		capturedTimerFn(0)
	}
	sub_43E9F0() // timer != MaxUint32 branch
	ailRegisterTimer = ail.RegisterTimer

	// 3. sub_43EA20 / sub_43EA90 / sub_43EAD0 / sub_43F130 / sub_43EC10 / noxAudioServeT / noxAudioServe:
	ail.Startup()
	t.Cleanup(ail.Shutdown)

	// Failure opening WaveOut.
	ch, freeCh := alloc.New(legacy.AudioChannel{})
	defer freeCh()
	fmtData, freeFmt := alloc.New(legacy.AudioFormat{
		Format:         4,
		SampleRate:     22050,
		Channels:       2,
		BytesPerSample: 2,
		BytesPerSecond: 88200,
		Compression:    2,
		Field24:        512,
	})
	defer freeFmt()
	*ch.Format() = *fmtData

	audioDev = 0
	noxAudioServeT(0) // audioDev == 0 branch
	sub_43EC10()      // audioDev == 0 branch

	ailWaveOutOpen = func() ail.Driver { return 0 }
	if got := sub_43EA20(unsafe.Pointer(ch)); got == 0 {
		t.Fatal("expected sub_43EA20 failure when WaveOutOpen returns 0")
	}
	// Allocate sample when audioDev == 0 -> smp == 0 error path in sub_43EC30.
	voiceFail, freeVoiceFail := alloc.New(legacy.AudioVoice{})
	defer freeVoiceFail()
	if got := sub_43EC30(unsafe.Pointer(voiceFail)); got == 0 {
		t.Fatal("expected sub_43EC30 failure with audioDev == 0")
	}
	sub_43ECB0(unsafe.Pointer(voiceFail))

	// Success opening WaveOut with ALSOFT_DRIVERS=null.
	ailWaveOutOpen = ail.WaveOutOpen
	if got := sub_43EA20(unsafe.Pointer(ch)); got != 0 || sub_43F130() == 0 {
		t.Fatalf("sub_43EA20 real open failed: got=%d dev=%v", got, sub_43F130())
	}
	noxAudioServeT(0) // audioDev != 0 branch

	// Allocate sample, init with sub_43ED00 (Compression==2 -> SetADPCMBlockSize), load buffer, end with sub_43EFD0 (triggers EOB+EOS+OnEnd), release with sub_43ECB0.
	voice, freeVoice := alloc.New(legacy.AudioVoice{})
	defer freeVoice()
	// Offset 132 in AudioVoice is the parent *AudioChannel pointer (used by voice.Format()).
	*(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(voice), 132)) = unsafe.Pointer(ch)
	if got := sub_43EC30(unsafe.Pointer(voice)); got != 0 {
		t.Fatalf("sub_43EC30 failed: %d", got)
	}
	sub_43ED00(unsafe.Pointer(voice))
	// Start playback so smp.End() inside sub_43EFD0 fires both EOB and EOS callbacks!
	voice.Sample().Smp.LoadBuffer(0, make([]byte, 512))
	sub_43EFD0(unsafe.Pointer(voice)) // EOS sets Flag7=1
	voice.Sample().Flag7 = 0
	sub_43EFD0(unsafe.Pointer(voice)) // stopped now, so Flag7 == 0 -> OnEnd + sets Flag7=1
	sub_43ECB0(unsafe.Pointer(voice))
	sub_43EC10() // audioDev != 0 close

	// 4. nox_xxx_parseSoundSetBin_424170: error + success with nox-data/soundset.bin.
	if err := nox_xxx_parseSoundSetBin_424170(filepath.Join(t.TempDir(), "missing.bin")); err == nil {
		t.Fatal("expected parseSoundSetBin error")
	}
	dataDir := diffDataPath(t)
	if err := nox_xxx_parseSoundSetBin_424170(filepath.Join(dataDir, "soundset.bin")); err != nil {
		t.Fatalf("parseSoundSetBin real file: %v", err)
	}

	// 5. sub_4866F0 + audioStructXxx.C/Free + audioStructYyy.C.
	var nilAud *audioStructXxx
	nilAud.Free()
	var yyy audioStructYyy
	if yyy.C() != unsafe.Pointer(&yyy) {
		t.Fatal("audioStructYyy.C mismatch")
	}

	tmpAud := t.TempDir()
	t.Chdir(tmpAud)
	// Missing idx.
	if p := sub_4866F0("missing", ""); p != nil {
		t.Fatal("expected nil for missing idx")
	}
	// Present idx (with dot extension stripped), missing bag.
	diffWriteFile(t, filepath.Join(tmpAud, "nobag.idx"), make([]byte, 12))
	if p := sub_4866F0("nobag.foo", ""); p != nil {
		t.Fatal("expected nil for missing bag")
	}
	// Truncated header (0 bytes -> Read returns io.EOF).
	diffWriteFile(t, filepath.Join(tmpAud, "short.idx"), nil)
	diffWriteFile(t, filepath.Join(tmpAud, "short.bag"), []byte{0})
	if p := sub_4866F0("short", ""); p != nil {
		t.Fatal("expected nil for truncated header")
	}
	// vers != 1 truncated entry.
	var hdrV2 [12]byte
	binary.LittleEndian.PutUint32(hdrV2[4:], 2) // vers=2
	binary.LittleEndian.PutUint32(hdrV2[8:], 1) // size=1
	diffWriteFile(t, filepath.Join(tmpAud, "v2short.idx"), hdrV2[:])
	diffWriteFile(t, filepath.Join(tmpAud, "v2short.bag"), []byte{0})
	if p := sub_4866F0("v2short", ""); p != nil {
		t.Fatal("expected nil for v2 truncated entry")
	}
	// vers == 1 truncated entry.
	var hdrV1 [12]byte
	binary.LittleEndian.PutUint32(hdrV1[4:], 1) // vers=1
	binary.LittleEndian.PutUint32(hdrV1[8:], 1) // size=1
	diffWriteFile(t, filepath.Join(tmpAud, "v1short.idx"), hdrV1[:])
	diffWriteFile(t, filepath.Join(tmpAud, "v1short.bag"), []byte{0})
	if p := sub_4866F0("v1short", ""); p != nil {
		t.Fatal("expected nil for v1 truncated entry")
	}

	// Valid vers == 2 with 2 unsorted entries + path2 pointing directly to a directory (FindFirstFileA dir).
	var v2Buf bytes.Buffer
	binary.Write(&v2Buf, binary.LittleEndian, uint32(0))
	binary.Write(&v2Buf, binary.LittleEndian, uint32(2)) // vers=2
	binary.Write(&v2Buf, binary.LittleEndian, uint32(2)) // size=2
	var e1, e2 [36]byte
	copy(e1[:], "zeta")
	binary.LittleEndian.PutUint32(e1[32:], 100)
	copy(e2[:], "alpha")
	binary.LittleEndian.PutUint32(e2[32:], 200)
	v2Buf.Write(e1[:])
	v2Buf.Write(e2[:])
	diffWriteFile(t, filepath.Join(tmpAud, "v2ok.idx"), v2Buf.Bytes())
	diffWriteFile(t, filepath.Join(tmpAud, "v2ok.bag"), []byte{0})

	dirTarget := filepath.Join(tmpAud, "adir")
	if err := os.MkdirAll(dirTarget, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	pV2 := sub_4866F0("v2ok.idx", "adir")
	if pV2 == nil || pV2.C() != unsafe.Pointer(pV2) || pV2.size4 != 2 || pV2.field276 != 1 {
		t.Fatalf("v2ok unexpected: %+v", pV2)
	}
	// Also test Free() closing field272.
	fExtra, err := ifs.Open("v2ok.bag")
	if err != nil {
		t.Fatalf("open bag: %v", err)
	}
	pV2.field272 = legacy.NewFileHandle(binfile.NewFile(fExtra))
	pV2.Free()

	// Valid vers == 1 with 2 entries + path2 wildcard matching file then dir (FindNextFileA dir branch).
	var v1Buf bytes.Buffer
	binary.Write(&v1Buf, binary.LittleEndian, uint32(0))
	binary.Write(&v1Buf, binary.LittleEndian, uint32(1)) // vers=1
	binary.Write(&v1Buf, binary.LittleEndian, uint32(2)) // size=2
	var s1, s2 [32]byte
	copy(s1[:], "b_snd")
	copy(s2[:], "a_snd")
	v1Buf.Write(s1[:])
	v1Buf.Write(s2[:])
	diffWriteFile(t, filepath.Join(tmpAud, "v1ok.idx"), v1Buf.Bytes())
	diffWriteFile(t, filepath.Join(tmpAud, "v1ok.bag"), []byte{0})

	mixDir := filepath.Join(tmpAud, "mix")
	diffWriteFile(t, filepath.Join(mixDir, "00_file.txt"), []byte("hi"))
	if err := os.MkdirAll(filepath.Join(mixDir, "zz_subdir"), 0o755); err != nil {
		t.Fatalf("mkdir subdir: %v", err)
	}
	pV1 := sub_4866F0("v1ok", "mix/*")
	if pV1 == nil || pV1.size4 != 2 {
		t.Fatalf("v1ok unexpected: %+v", pV1)
	}
	pV1.Free()

	// 6. nox_audio_initall: disabled (0), enabled with a3=0 & volumes=0, enabled with a3=1 & volumes>0.
	nox_enable_audio = 0
	if got := nox_audio_initall(1); got != 1 {
		t.Fatalf("nox_audio_initall disabled = %d", got)
	}
	nox_enable_audio = 1
	configSetVolume(0, VolumeMusic)
	configSetVolume(0, VolumeDialog)
	configSetVolume(0, VolumeFX)
	if got := nox_audio_initall(0); got != 1 {
		t.Fatalf("nox_audio_initall(0) = %d", got)
	}
	t.Chdir(dataDir)
	configSetVolume(VolumeMax, VolumeMusic)
	configSetVolume(VolumeMax, VolumeDialog)
	configSetVolume(VolumeMax, VolumeFX)
	if got := nox_audio_initall(1); got != 1 {
		t.Fatalf("nox_audio_initall(1) = %d", got)
	}
}

func TestDifferentialAudioEventAndSound(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.NetSendPacketXxx = func(ind int, buf []byte, a4, a5, a6 int) int { return 1 }

	// Populate two audio definitions via ReadAUD:
	// - SoundButtonClick (Field20 = 1 -> goes through AddAudio + netSendAudioEvents)
	// - SoundButtonPress (Field20 = 0 -> goes directly to netSendAudioEvent)
	var audBuf bytes.Buffer
	writeRec := func(name string, field20 byte) {
		audBuf.WriteByte(byte(len(name)))
		audBuf.WriteString(name)
		binary.Write(&audBuf, binary.LittleEndian, uint16(0))  // flags
		audBuf.WriteByte(0)                                    // field8
		binary.Write(&audBuf, binary.LittleEndian, int16(40))  // dist -> MaxDist = 600
		audBuf.WriteByte(field20)                              // field20
		audBuf.Write([]byte{0, 0, 0})                          // skip 3
		audBuf.WriteByte(1)                                    // 1 sample name len=1
		audBuf.WriteByte('a')                                  // sample
		audBuf.WriteByte(0)                                    // terminator
	}
	binary.Write(&audBuf, binary.LittleEndian, uint32(2))
	writeRec("ButtonRelease", 1)
	writeRec("ButtonPress", 0)
	rawAud := audBuf.Bytes()
	mf := binfile.NewMemFile(unsafe.Pointer(&rawAud[0]), len(rawAud))
	if !s.Audio.ReadAUD(mf) {
		t.Fatal("Audio.ReadAUD failed")
	}

	s.Audio.Reset()
	tm1 := s.Teams.GetOrCreate(1)
	tm2 := s.Teams.GetOrCreate(2)

	pl := s.Players.NewRaw(1)
	pl.PlayerInd = 1
	pl.Active = 1
	pl.SetPos3632(types.Pointf{X: 100, Y: 100})
	t.Cleanup(func() { s.Players.ResetAll() })

	plrObj := diffNewServerObj(s)
	plrObj.ObjClass = object.ClassPlayer
	plrObj.NetCode = 55
	plrObj.PosVec = types.Pointf{X: 100, Y: 100}
	plrObj.TeamVal.ID = tm1.ID()
	ud, freeUD := alloc.New(server.PlayerUpdateData{Player: pl, Field47_0: 1})
	defer freeUD()
	plrObj.UpdateData = unsafe.Pointer(ud)
	pl.PlayerUnit = plrObj

	snd1 := sound.SoundButtonRelease // Field20=1
	snd2 := sound.SoundButtonPress   // Field20=0

	// Queue events covering every branch in NetUpdateRemotePlrAudioEvents:
	// - Kind=1 mismatched team (tm2 != tm1) -> skipped
	s.Audio.EventPos(snd1, types.Pointf{X: 100, Y: 100}, 1, uint32(tm2.ID()))
	// - Kind=1 matched team (tm1 == tm1) -> Field20 != 0 -> AddAudio -> netSendAudioEvents
	s.Audio.EventPos(snd1, types.Pointf{X: 100, Y: 100}, 1, uint32(tm1.ID()))
	// - Kind=2 mismatched NetCode -> skipped
	s.Audio.EventPos(snd2, types.Pointf{X: 100, Y: 100}, 2, 999)
	// - Kind=2 matched NetCode -> Field20 == 0 -> direct netSendAudioEvent
	s.Audio.EventPos(snd2, types.Pointf{X: 100, Y: 100}, 2, 55)

	s.NetUpdateRemotePlrAudioEvents(plrObj, unsafe.Pointer(ud), 0)

	// sound.go: clientPlaySoundSpecial + Nox_xxx_soundPlayerDamageSound_5328B0.
	clientPlaySoundSpecial(snd1, 50)

	// obj2 == nil -> early return 1.
	if got := Nox_xxx_soundPlayerDamageSound_5328B0(plrObj, nil); got != 1 {
		t.Fatalf("nil obj2 = %d, want 1", got)
	}

	// Build inventory with:
	// 1) Armor breastplate without Material7 (Material = 8 > 1 -> mat = 8)
	// 2) Armor breastplate with Material7 (legacy.Sub_4133D0 != 0 -> mat = 0x2000)
	saveMemmapBytes(t, 0x5D4594, 251620, 4)
	dummyMod, freeMod := alloc.New(server.ModifierEff{})
	defer freeMod()
	*memmap.PtrUint32(0x5D4594, 251620) = uint32(uintptr(unsafe.Pointer(dummyMod)))

	armor1 := diffNewServerObj(s)
	armor1.ObjClass = object.ClassArmor
	armor1.ObjSubClass = object.SubClass(object.ArmorBreastplate)
	armor1.Material = 8
	init1, freeInit1 := alloc.New(server.ModifierInitData{})
	defer freeInit1()
	armor1.InitData = unsafe.Pointer(init1)

	armor2 := diffNewServerObj(s)
	armor2.ObjClass = object.ClassArmor
	armor2.ObjSubClass = object.SubClass(object.ArmorBreastplate)
	armor2.Material = 4
	init2, freeInit2 := alloc.New(server.ModifierInitData{})
	defer freeInit2()
	init2.Modifiers[1] = dummyMod
	armor2.InitData = unsafe.Pointer(init2)

	armor1.InvNextItem = armor2
	plrObj.InvFirstItem = armor1
	attacker := diffNewServerObj(s)
	attacker.Material = 2

	if got := Nox_xxx_soundPlayerDamageSound_5328B0(plrObj, attacker); got != 1 {
		t.Fatalf("damage sound = %d, want 1", got)
	}
}

type diffDummySurface struct{ seat.Surface }

func (*diffDummySurface) Destroy() {}

type diffDummyScreen struct {
	seat.Screen
}

func (*diffDummyScreen) ScreenSize() image.Point                  { return image.Pt(640, 480) }
func (*diffDummyScreen) SetScreenMode(seat.ScreenMode)            {}
func (*diffDummyScreen) OnScreenResize(func(image.Point))         {}
func (*diffDummyScreen) NewSurface(image.Point, bool) seat.Surface { return &diffDummySurface{} }

