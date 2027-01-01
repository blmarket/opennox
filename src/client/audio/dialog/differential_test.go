//go:build !server

package dialog

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

// makeTestWAV constructs a valid minimal 16-bit mono PCM WAV file.
func makeTestWAV(numSamples int) []byte {
	const (
		channels      = 1
		sampleRate    = 22050
		bitsPerSample = 16
		blockAlign    = channels * bitsPerSample / 8
		byteRate      = sampleRate * blockAlign
	)
	dataSize := numSamples * blockAlign
	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(buf[22:24], channels)
	binary.LittleEndian.PutUint32(buf[24:28], sampleRate)
	binary.LittleEndian.PutUint32(buf[28:32], byteRate)
	binary.LittleEndian.PutUint16(buf[32:34], blockAlign)
	binary.LittleEndian.PutUint16(buf[34:36], bitsPerSample)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))
	return buf
}

func writeTestWAV(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", path, err)
	}
	if err := os.WriteFile(path, makeTestWAV(64), 0o644); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}

type dialogHarness struct {
	d              *Dialog
	now            uint64
	isEnabled      uint32
	state          uint32
	someFlag       uint32
	isFallbackMode uint32
	isInitialized  uint32
	audioDriver    ail.Driver
	dword830860    uint32
	timers1        *interp.TimerGroup
	timers2        *interp.TimerGroup
	timers3        *interp.TimerGroup
	timers4        *interp.TimerGroup
	sm             *strman.StringManager

	pauseMusicCalls   int
	unpauseMusicCalls int
	musicBusy         bool
	musicFallbackFlag uint32
	last831080        uint32
	set831080Calls    int
	fallbackDir       func() string
	driverFactory     func() ail.Driver
}

func newDialogHarness(t *testing.T, dir string, openDriver bool) *dialogHarness {
	t.Helper()
	t.Setenv("ALSOFT_DRIVERS", "null")

	oldTicks := interp.PlatformTicks
	h := &dialogHarness{
		now:     1000,
		timers1: new(interp.TimerGroup),
		timers2: new(interp.TimerGroup),
		timers3: new(interp.TimerGroup),
		timers4: new(interp.TimerGroup),
		sm:      strman.New(),
	}
	interp.PlatformTicks = func() uint64 { return h.now }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })

	h.timers1.Init()
	h.timers2.Init()
	h.timers3.Init()
	h.timers4.Init()

	var dr ail.Driver
	if openDriver {
		handles.Init()
		t.Cleanup(func() { handles.Release() })
		ail.Startup()
		dr = ail.WaveOutOpen()
		if dr == 0 {
			t.Fatalf("ail.WaveOutOpen() returned 0 with ALSOFT_DRIVERS=null")
		}
		t.Cleanup(func() {
			_ = dr.Close()
			ail.Shutdown()
		})
	}

	h.driverFactory = func() ail.Driver { return dr }
	h.d = NewDialog(
		dir,
		&h.isEnabled,
		&h.state,
		&h.someFlag,
		&h.isFallbackMode,
		&h.isInitialized,
		&h.audioDriver,
		&h.dword830860,
		func() *strman.StringManager { return h.sm },
		h.timers1,
		h.timers2,
		h.timers3,
		h.timers4,
		func() string {
			if h.fallbackDir == nil {
				return ""
			}
			return h.fallbackDir()
		},
		func() ail.Driver { return h.driverFactory() },
		func() { h.pauseMusicCalls++ },
		func() { h.unpauseMusicCalls++ },
		func() bool { return h.musicBusy },
		func(v uint32) {
			h.last831080 = v
			h.set831080Calls++
		},
		func() uint32 { return h.musicFallbackFlag },
	)
	return h
}

func chdirTemp(t *testing.T) {
	t.Helper()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%q): %v", dir, err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWD)
	})
}

func TestDifferentialDialogInitAndAccessors(t *testing.T) {
	chdirTemp(t)
	dir := "audio"
	h := newDialogHarness(t, dir, false)

	// Uninitialized dialog: Sub_44D3A0 and Sub_44D8C0 are no-ops.
	if h.d.IsInitialized() {
		t.Fatalf("expected uninitialized dialog")
	}
	h.d.Sub_44D3A0()
	h.d.Sub_44D8C0()
	if h.d.State() != 0 || h.d.IsInitialized() {
		t.Fatalf("unexpected state after no-op calls: state=%d init=%v", h.d.State(), h.d.IsInitialized())
	}

	// Init with nil driver (0) disables dialog and sets initialized=1.
	h.last831080 = 99
	if got := h.d.Nox_xxx_WorkerHurt_44D810(); got != 1 {
		t.Fatalf("Nox_xxx_WorkerHurt_44D810() = %d, want 1", got)
	}
	if !h.d.IsInitialized() || h.isEnabled != 0 || h.last831080 != 0 || h.set831080Calls != 1 {
		t.Fatalf("unexpected post-init state: init=%v enabled=%d last831080=%d calls=%d",
			h.d.IsInitialized(), h.isEnabled, h.last831080, h.set831080Calls)
	}
	// Second init call returns immediately without re-invoking callbacks.
	if got := h.d.Nox_xxx_WorkerHurt_44D810(); got != 1 {
		t.Fatalf("second Nox_xxx_WorkerHurt_44D810() = %d, want 1", got)
	}
	if h.set831080Calls != 1 {
		t.Fatalf("second init should be no-op; set831080Calls = %d", h.set831080Calls)
	}

	// Sub_44D930 returns false when disabled, even if fileToRead is non-empty.
	h.d.fileToRead = "foo"
	if h.d.Sub_44D930() {
		t.Fatalf("Sub_44D930() = true while disabled")
	}

	// PlayFile ignores calls when disabled or when file is empty.
	h.d.fileToRead = ""
	if got := h.d.PlayFile("voice", 50); got != 1 || h.d.FileToRead() != "" {
		t.Fatalf("PlayFile while disabled mutated fileToRead: %q", h.d.FileToRead())
	}
	h.isEnabled = 1
	if got := h.d.PlayFile("", 50); got != 1 || h.d.FileToRead() != "" {
		t.Fatalf("PlayFile with empty name mutated fileToRead: %q", h.d.FileToRead())
	}
	// Enabled with no file and no stream -> Sub_44D930 is false.
	if h.d.Sub_44D930() {
		t.Fatalf("Sub_44D930() = true when idle")
	}
	// PlayFile clamps volume > 100 to 100.
	if got := h.d.PlayFile("intro", 150); got != 1 {
		t.Fatalf("PlayFile() = %d, want 1", got)
	}
	if h.d.FileToRead() != "intro" || h.d.volume != 100 {
		t.Fatalf("PlayFile clamp failed: file=%q vol=%d", h.d.FileToRead(), h.d.volume)
	}
	if !h.d.Sub_44D930() {
		t.Fatalf("Sub_44D930() = false with queued file")
	}

	// Sub_44D5C0 with zero stream is a safe no-op.
	h.d.Sub_44D5C0(0, 80)

	// GoString includes key fields.
	gs := h.d.GoString()
	for _, want := range []string{"Dialog{", "fileToRead: intro", "volume: 100", "isInitialized: 1"} {
		if !strings.Contains(gs, want) {
			t.Fatalf("GoString() = %q, missing %q", gs, want)
		}
	}

	// Sub_44D8C0 shuts down an initialized dialog and clears filenames.
	h.d.currentPlayingFile = "intro"
	h.d.Sub_44D8C0()
	if h.d.IsInitialized() || h.d.FileToRead() != "" || h.d.CurrentPlayingFile() != "" {
		t.Fatalf("Sub_44D8C0 did not reset dialog: init=%v file=%q cur=%q",
			h.d.IsInitialized(), h.d.FileToRead(), h.d.CurrentPlayingFile())
	}
}

func TestDifferentialDialogPlaybackStateMachine(t *testing.T) {
	dialogsJSON, err := filepath.Abs("testdata/dialogs.json")
	if err != nil {
		t.Fatalf("Abs: %v", err)
	}
	chdirTemp(t)
	dir := "audio"
	writeTestWAV(t, filepath.Join(dir, "clip1.wav"))
	writeTestWAV(t, filepath.Join(dir, "clip2.wav"))

	h := newDialogHarness(t, dir, true)
	if err := h.sm.ReadJSON(dialogsJSON); err != nil {
		t.Fatalf("ReadJSON: %v", err)
	}
	// Put empty.wav into dir so WorkerHurt's queued "empty" is also valid if needed.
	writeTestWAV(t, filepath.Join(dir, "empty.wav"))

	// Init with live driver + WorkerHurt string present -> enables dialog & queues "empty".
	if got := h.d.Nox_xxx_WorkerHurt_44D810(); got != 1 {
		t.Fatalf("init failed: %d", got)
	}
	if h.isEnabled != 1 || h.d.FileToRead() != "empty" || h.d.volume != 0 {
		t.Fatalf("unexpected post-init state: enabled=%d file=%q vol=%d",
			h.isEnabled, h.d.FileToRead(), h.d.volume)
	}

	// Replace with clip1 at volume 80 and drive state 0 -> 2 -> 3.
	h.d.PlayFile("clip1", 80)
	h.d.Sub_44D3A0() // 0 -> 2 (opens clip1.wav, isFallbackMode=0)
	if h.d.State() != 2 || h.d.GetStream() == 0 || h.d.IsFallbackMode() != 0 {
		t.Fatalf("after state 0->2: state=%d stream=%v fb=%d", h.d.State(), h.d.GetStream(), h.d.IsFallbackMode())
	}
	// Stream active with fileToRead cleared still reports Sub_44D930() == true.
	savedFile := h.d.fileToRead
	h.d.fileToRead = ""
	if !h.d.Sub_44D930() {
		t.Fatalf("Sub_44D930() = false while stream active")
	}
	h.d.fileToRead = savedFile

	// State 2 -> 3 starts stream and records currentPlayingFile & dword830860.
	h.d.Sub_44D3A0()
	if h.d.State() != 3 || h.d.CurrentPlayingFile() != "clip1" || h.dword830860 != 80 {
		t.Fatalf("after state 2->3: state=%d cur=%q vol=%d",
			h.d.State(), h.d.CurrentPlayingFile(), h.dword830860)
	}
	if h.d.GetStream().Status() != 4 {
		t.Fatalf("stream status = %d, want 4 (playing)", h.d.GetStream().Status())
	}

	// While in state 3, setting a timer update flag triggers Sub_44D5C0 at the end of Sub_44D3A0.
	h.timers3.Timers[0].Flags |= 2
	h.timers1.Timers[0].Flags |= 2
	h.timers4.Timers[0].Flags |= 2
	h.d.Sub_44D3A0()
	if h.d.State() != 3 {
		t.Fatalf("state changed unexpectedly during volume update: %d", h.d.State())
	}
	if h.timers1.Timers[0].Flags&2 != 0 || h.timers4.Timers[0].Flags&2 != 0 {
		t.Fatalf("Sub_44D5C0 did not clear update flags: t1=0x%X t4=0x%X",
			h.timers1.Timers[0].Flags, h.timers4.Timers[0].Flags)
	}

	// Switching fileToRead to "clip2.wav" (with explicit extension) transitions 3 -> 4 -> 0 -> 2 -> 3.
	h.d.PlayFile("clip2.wav", 60)
	h.d.Sub_44D3A0() // 3 -> 4, begins fade-out interp to 0
	if h.d.State() != 4 {
		t.Fatalf("state = %d, want 4 after changing fileToRead", h.d.State())
	}
	// Advance time past max fade delta (0x1F4 = 500ms) so timers1 reaches 0.
	h.now += 1000
	h.d.Sub_44D3A0() // timers1 updates to 0 at end of tick (stays in 4 until next check)
	h.d.Sub_44D3A0() // 4 -> 0: closes stream, preserves new fileToRead ("clip2.wav" != "clip1")
	if h.d.State() != 0 || h.d.GetStream() != 0 || h.d.FileToRead() != "clip2.wav" {
		t.Fatalf("after state 4->0 (new file): state=%d stream=%v file=%q",
			h.d.State(), h.d.GetStream(), h.d.FileToRead())
	}

	// Now play clip2.wav, then let stream stop naturally (Status == 2) and verify fileToRead clears.
	h.d.Sub_44D3A0() // 0 -> 2
	h.d.Sub_44D3A0() // 2 -> 3
	if h.d.State() != 3 || h.d.CurrentPlayingFile() != "clip2.wav" {
		t.Fatalf("expected clip2.wav playing: state=%d cur=%q", h.d.State(), h.d.CurrentPlayingFile())
	}
	_ = h.d.GetStream().Close() // Status becomes 2 (SMP_DONE)
	h.d.Sub_44D3A0()            // 3 -> 4
	if h.d.State() != 4 {
		t.Fatalf("expected state 4 after stream stopped, got %d", h.d.State())
	}
	h.d.Sub_44D3A0() // 4 -> 0 (status == 2), currentPlayingFile == fileToRead -> clears fileToRead
	if h.d.State() != 0 || h.d.FileToRead() != "" || h.d.GetStream() != 0 {
		t.Fatalf("after stream finish: state=%d file=%q stream=%v",
			h.d.State(), h.d.FileToRead(), h.d.GetStream())
	}

	h.d.Sub_44D8C0()
}

func TestDifferentialDialogFallbackAndErrorPaths(t *testing.T) {
	chdirTemp(t)
	primaryDir := "primary"
	fallbackRoot := "fallback"
	if err := os.MkdirAll(primaryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// playFile builds path2 = filepath.Join(fdir, filepath.Join(d.dir, name+".wav")).
	writeTestWAV(t, filepath.Join(fallbackRoot, primaryDir, "fbvoice.wav"))

	h := newDialogHarness(t, primaryDir, true)
	h.d.Nox_xxx_WorkerHurt_44D810()

	// Case A: fallbackDir == nil and file missing -> playFile returns true with stream == 0,
	// so state 0 -> 2, then state 2 calls sub_44D7E0 which sees stream == 0 -> resets to state 0 & clears fileToRead.
	h.d.fallbackDir = nil
	h.d.PlayFile("missing_nil_fb", 50)
	h.d.Sub_44D3A0() // 0 -> 2 with stream == 0
	if h.d.State() != 2 || h.d.GetStream() != 0 {
		t.Fatalf("nil fallbackDir missing file: state=%d stream=%v", h.d.State(), h.d.GetStream())
	}
	h.d.Sub_44D3A0() // 2 -> 0 because sub_44D7E0 returned 0
	if h.d.State() != 0 || h.d.FileToRead() != "" {
		t.Fatalf("state 2 with stream==0 did not reset: state=%d file=%q", h.d.State(), h.d.FileToRead())
	}

	// Case B: fallbackDir returns "" and file missing -> playFile returns true with stream == 0.
	h.d.fallbackDir = func() string { return "" }
	h.d.PlayFile("missing_empty_fb", 50)
	h.d.Sub_44D3A0() // 0 -> 2 with stream == 0
	if h.d.State() != 2 || h.d.GetStream() != 0 {
		t.Fatalf("empty fallbackDir missing file: state=%d stream=%v", h.d.State(), h.d.GetStream())
	}
	h.d.Sub_44D3A0() // 2 -> 0
	if h.d.State() != 0 || h.d.FileToRead() != "" {
		t.Fatalf("state 2 reset failed: state=%d file=%q", h.d.State(), h.d.FileToRead())
	}

	// Case C: fallbackDir returns valid root, but file missing in both primary and fallback ->
	// playFile returns false, state stays 0 and fileToRead is cleared.
	h.d.fallbackDir = func() string { return fallbackRoot }
	h.d.PlayFile("totally_missing", 50)
	h.d.Sub_44D3A0()
	if h.d.State() != 0 || h.d.FileToRead() != "" || h.d.IsFallbackMode() != 1 {
		t.Fatalf("missing in fallback: state=%d file=%q fb=%d", h.d.State(), h.d.FileToRead(), h.d.IsFallbackMode())
	}

	// Case D: fallbackDir finds fbvoice.wav AND musicFallbackFlag != 0 ->
	// triggers music pause (sub_43DBD0), someFlag=1, state 0 -> 1; waits while sub_43DC40()==true;
	// then transitions 1 -> 2 -> 3 -> 4 -> 0 and calls sub_43DBE0 clearing someFlag.
	h.musicFallbackFlag = 1
	h.musicBusy = true
	h.d.PlayFile("fbvoice", 75)
	h.d.Sub_44D3A0() // 0 -> 1
	if h.d.State() != 1 || h.someFlag != 1 || h.pauseMusicCalls != 1 || h.d.IsFallbackMode() != 1 {
		t.Fatalf("after 0->1: state=%d flag=%d pauseCalls=%d fb=%d",
			h.d.State(), h.someFlag, h.pauseMusicCalls, h.d.IsFallbackMode())
	}
	// While sub_43DC40() returns true, dialog stays in state 1.
	h.d.Sub_44D3A0()
	if h.d.State() != 1 {
		t.Fatalf("expected to stay in state 1 while musicBusy=true, got %d", h.d.State())
	}
	// Once sub_43DC40() returns false, transitions 1 -> 2 -> 3.
	h.musicBusy = false
	h.d.Sub_44D3A0() // 1 -> 2
	if h.d.State() != 2 {
		t.Fatalf("expected state 2, got %d", h.d.State())
	}
	h.d.Sub_44D3A0() // 2 -> 3
	if h.d.State() != 3 {
		t.Fatalf("expected state 3, got %d", h.d.State())
	}
	// Finish playback by closing stream -> Status becomes 2 (SMP_DONE) -> 3 -> 4 -> 0 and unpause music.
	_ = h.d.GetStream().Close()
	h.d.Sub_44D3A0() // 3 -> 4
	h.d.Sub_44D3A0() // 4 -> 0, calls sub_43DBE0 and clears someFlag
	if h.d.State() != 0 || h.someFlag != 0 || h.unpauseMusicCalls != 1 {
		t.Fatalf("after 4->0 with someFlag: state=%d flag=%d unpauseCalls=%d",
			h.d.State(), h.someFlag, h.unpauseMusicCalls)
	}

	// Case E: state 0 with no fileToRead and someFlag != 0 clears someFlag and calls sub_43DBE0.
	h.someFlag = 1
	h.d.Sub_44D3A0()
	if h.someFlag != 0 || h.unpauseMusicCalls != 2 {
		t.Fatalf("state 0 stale someFlag not cleared: flag=%d unpauseCalls=%d",
			h.someFlag, h.unpauseMusicCalls)
	}

	h.d.Sub_44D8C0()
}
