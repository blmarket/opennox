//go:build !server

package music

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
)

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

type musicHarness struct {
	m         *Module
	now       uint64
	d816368   uint32
	d816372   uint32
	driver    ail.Driver
	enabled   uint32 // dword_587000_93156
	fallback  uint32 // dword_587000_93160
	inited    uint32 // dword_5d4594_816340
	state     uint32 // dword_5d4594_816348
	c816244   *interp.TimerGroup
	c81128    *interp.TimerGroup
	ptrC81128 *interp.TimerGroup

	dialogsActive bool
	fallbackDir   string
	driverFactory func() ail.Driver
}

func newMusicHarness(t *testing.T, dir string, openDriver bool) *musicHarness {
	t.Helper()
	t.Setenv("ALSOFT_DRIVERS", "null")

	oldTicks := interp.PlatformTicks
	h := &musicHarness{
		now:     1000,
		c816244: new(interp.TimerGroup),
		c81128:  new(interp.TimerGroup),
	}
	h.ptrC81128 = h.c81128
	interp.PlatformTicks = func() uint64 { return h.now }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })

	h.c816244.Init()
	h.c81128.Init()

	var dr ail.Driver
	if openDriver {
		handles.Init()
		t.Cleanup(func() { handles.Release() })
		ail.Startup()
		dr = ail.WaveOutOpen()
		if dr == 0 {
			t.Fatalf("ail.WaveOutOpen() returned 0")
		}
		t.Cleanup(func() {
			_ = dr.Close()
			ail.Shutdown()
		})
	}
	h.driverFactory = func() ail.Driver { return dr }

	h.m = NewModule(
		dir,
		&h.d816368,
		&h.d816372,
		&h.driver,
		&h.enabled,
		&h.fallback,
		&h.inited,
		h.c816244,
		&h.ptrC81128,
		&h.state,
		func() ail.Driver { return h.driverFactory() },
		func() bool { return h.dialogsActive },
		func() string { return h.fallbackDir },
		func() uint64 { return h.now },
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

func TestDifferentialMusicInitAndStartPlayGuards(t *testing.T) {
	chdirTemp(t)
	dir := "music"
	h := newMusicHarness(t, dir, false)

	// Uninitialized guards.
	h.m.Update()
	h.m.Sub_43D2D0()
	if h.m.Sub_43DC40() {
		t.Fatalf("Sub_43DC40() = true before Init")
	}

	// Init with driver == 0 sets enabled = 0 and inited = 1.
	h.d816368 = 7
	h.d816372 = 9
	h.m.Init()
	if h.inited != 1 || h.enabled != 0 || h.d816368 != 0 || h.d816372 != 0 {
		t.Fatalf("unexpected Init(0) state: inited=%d enabled=%d d68=%d d72=%d",
			h.inited, h.enabled, h.d816368, h.d816372)
	}
	// Second Init returns immediately.
	h.state = 99
	h.m.Init()
	if h.state != 99 {
		t.Fatalf("second Init modified state to %d", h.state)
	}
	h.state = 0

	// Sub_43D2D0 with playingStream == 0 returns immediately.
	h.m.Sub_43D2D0()

	// changeVolume with stream == 0 is a safe no-op.
	h.m.changeVolume(0, 50)

	// startPlay with driver == 0 returns false.
	st := MusicState{MusicIdx: 1, Volume: 80}
	if h.m.startPlay(&st) {
		t.Fatalf("startPlay succeeded with driver == 0")
	}

	// Sub_43DC40 checks states 1, 2, 4 -> true; states 0, 3 -> false.
	for _, tc := range []struct {
		state uint32
		want  bool
	}{
		{0, false},
		{1, true},
		{2, true},
		{3, false},
		{4, true},
	} {
		h.state = tc.state
		if got := h.m.Sub_43DC40(); got != tc.want {
			t.Fatalf("Sub_43DC40(state=%d) = %v, want %v", tc.state, got, tc.want)
		}
	}
}

func TestDifferentialMusicPlaybackLifecycleAndVolume(t *testing.T) {
	chdirTemp(t)
	primaryDir := "music"
	fallbackRoot := "fallback"
	writeTestWAV(t, filepath.Join(primaryDir, "chap1.wav"))
	writeTestWAV(t, filepath.Join(primaryDir, "chap2wiz.wav"))
	writeTestWAV(t, filepath.Join(fallbackRoot, primaryDir, "title.wav")) // index 14

	h := newMusicHarness(t, primaryDir, true)
	h.m.Init()
	if h.inited != 1 || h.enabled != 1 || h.driver == 0 {
		t.Fatalf("Init with live driver failed: inited=%d enabled=%d driver=%v",
			h.inited, h.enabled, h.driver)
	}

	// Invalid indices fail startPlay cleanly.
	for _, badIdx := range []uint32{0, uint32(len(audioTable)), 999} {
		st := MusicState{MusicIdx: badIdx, Volume: 50}
		if h.m.startPlay(&st) {
			t.Fatalf("startPlay(idx=%d) = true, want false", badIdx)
		}
	}

	// Fallback failure branches in startPlay:
	// 1) dialogsActive == true -> returns false without checking fallbackDir.
	h.dialogsActive = true
	h.fallbackDir = fallbackRoot
	stMissing := MusicState{MusicIdx: 14, Volume: 70}
	if h.m.startPlay(&stMissing) {
		t.Fatalf("startPlay should fail while dialogsActive=true")
	}
	// 2) dialogsActive == false, fallbackDir == "" -> returns false.
	h.dialogsActive = false
	h.fallbackDir = ""
	if h.m.startPlay(&stMissing) {
		t.Fatalf("startPlay should fail when fallbackDir is empty")
	}
	// 3) fallbackDir set, but track missing in fallback too (index 5 = chap3).
	h.fallbackDir = fallbackRoot
	stNoFile := MusicState{MusicIdx: 5, Volume: 70}
	if h.m.startPlay(&stNoFile) {
		t.Fatalf("startPlay should fail when track missing in both dirs")
	}
	if h.fallback != 1 {
		t.Fatalf("expected fallback flag = 1 after fallback attempt, got %d", h.fallback)
	}

	// 4) Fallback succeeds for index 14 ("title.wav").
	stFallback := MusicState{MusicIdx: 14, Volume: 65, Position: 0}
	if !h.m.startPlay(&stFallback) {
		t.Fatalf("startPlay fallback for title.wav failed")
	}
	if h.fallback != 1 || h.m.playingStream == 0 {
		t.Fatalf("unexpected fallback play state: fb=%d stream=%v", h.fallback, h.m.playingStream)
	}
	h.m.Sub_43D650()

	// State 0 with MusicIdx == 0 stays in state 0.
	h.m.Update()
	if h.state != 0 {
		t.Fatalf("idle Update changed state to %d", h.state)
	}

	// State 0 with missing track fails startPlay, clears block MusicIdx, and stays in state 0.
	var traced []TraceEvent
	SetTraceHook(func(ev TraceEvent) { traced = append(traced, ev) })
	t.Cleanup(func() { SetTraceHook(nil) })

	h.m.SetNextMusic(MusicState{MusicIdx: 5, Volume: 0xFFFFFFFB}) // negative volume clamps to 0
	if got := h.m.GetCurrentBlock(); got.Volume != 0 || got.MusicIdx != 5 {
		t.Fatalf("SetNextMusic negative clamp failed: %+v", got)
	}
	h.m.SetNextMusic(MusicState{MusicIdx: 5, Volume: 150}) // volume clamps to 100
	if got := h.m.GetCurrentBlock(); got.Volume != 100 || got.MusicIdx != 5 {
		t.Fatalf("SetNextMusic clamp/store failed: %+v", got)
	}
	h.m.Update()
	if h.state != 0 || h.m.DebugState().Blocks[h.m.block_idx].Inner.MusicIdx != 0 {
		t.Fatalf("failed startPlay in Update: state=%d block=%+v", h.state, h.m.DebugState().Blocks[h.m.block_idx])
	}

	// State 0 -> 1 with valid track chap1 (index 1); saved Position must be cleared on block.
	h.m.SetNextMusic(MusicState{MusicIdx: 1, Volume: 80, Position: 12})
	h.m.Update()
	if h.state != 1 || h.m.playingStream == 0 || h.fallback != 0 {
		t.Fatalf("state 0->1 failed: state=%d stream=%v fb=%d", h.state, h.m.playingStream, h.fallback)
	}
	if ds := h.m.DebugState(); ds.Blocks[ds.BlockIdx].Inner.Position != 0 || ds.Blocks[ds.BlockIdx].Loaded != 1 {
		t.Fatalf("startPlay did not update block in place: %+v", ds.Blocks[ds.BlockIdx])
	}
	if len(traced) == 0 {
		t.Fatalf("expected trace events to be emitted")
	}
	// GetCurrentBlock reports live stream position when MusicIdx matches currentPlaying.
	blk := h.m.GetCurrentBlock()
	if blk.MusicIdx != 1 || blk.Position != uint32(h.m.playingStream.Position()) {
		t.Fatalf("GetCurrentBlock mismatch: %+v", blk)
	}

	// Exercise Sub_43D2D0:
	// First call: counterValue (-1) != v1 -> updates lastUpdatedTick and counterValue, triggers changeVolume.
	h.c81128.Timers[0].Flags |= 2
	h.c81128.Timers[1].Flags |= 2
	h.c81128.Timers[2].Flags |= 2
	h.m.Sub_43D2D0()
	if h.m.counterValue != int32(h.c81128.Timers[0].Current>>16) || h.m.lastUpdatedTick != h.now {
		t.Fatalf("Sub_43D2D0 first call did not track counterValue/tick: cv=%d tick=%d",
			h.m.counterValue, h.m.lastUpdatedTick)
	}
	// Second call within 0x32 ticks: counterValue unchanged, flags remain set.
	h.now += 0x20
	h.c81128.Timers[0].Flags |= 2
	h.m.Sub_43D2D0()
	if h.c81128.Timers[0].Flags&2 == 0 {
		t.Fatalf("expected c81128 flag bit 2 to stay set before 0x32 timeout")
	}
	// Third call after > 0x32 ticks: clears bit 2 on all 3 timers of c81128.
	h.now += 0x40
	h.m.Sub_43D2D0()
	for i := 0; i < 3; i++ {
		if h.c81128.Timers[i].Flags&2 != 0 {
			t.Fatalf("c81128.Timers[%d].Flags bit 2 was not cleared after timeout", i)
		}
	}

	// Sub_43DD70 saves current block, queues override track, sets override mode (dword_5d4594_816344=1).
	h.m.Sub_43DD70(2, 55)
	if h.m.dword_5d4594_816344 != 1 || h.m.GetCurrentBlock().MusicIdx != 2 {
		t.Fatalf("Sub_43DD70 failed: flag=%d cur=%+v", h.m.dword_5d4594_816344, h.m.GetCurrentBlock())
	}
	// While override active, SetNextMusic updates saved block_5d4594_816060 instead of blocks[].
	h.m.SetNextMusic(MusicState{MusicIdx: 1, Volume: 90})
	if h.m.block_5d4594_816060.MusicIdx != 1 || h.m.block_5d4594_816060.Volume != 90 {
		t.Fatalf("SetNextMusic during override did not update saved block: %+v", h.m.block_5d4594_816060)
	}
	// State 1 sees MusicIdx changed (2 != 1) -> transitions 1 -> 2.
	h.m.Update()
	if h.state != 2 {
		t.Fatalf("expected state 2 on track change, got %d", h.state)
	}
	// Fade out timer to 0 -> state 2 -> 0 closes stream.
	h.m.timer.Timers[0].SetRaw(0)
	h.m.timer.Update()
	h.m.Update()
	if h.state != 0 || h.m.playingStream != 0 {
		t.Fatalf("expected state 0 and closed stream after fadeout, got state=%d stream=%v",
			h.state, h.m.playingStream)
	}

	// Sub_43DDA0 exits override mode and restores saved block (chap1, vol 90).
	h.m.Sub_43DDA0()
	if h.m.dword_5d4594_816344 != 0 || h.m.GetCurrentBlock().MusicIdx != 1 || h.m.GetCurrentBlock().Volume != 90 {
		t.Fatalf("Sub_43DDA0 did not restore saved block: flag=%d cur=%+v",
			h.m.dword_5d4594_816344, h.m.GetCurrentBlock())
	}
}

func TestDifferentialMusicPauseResumeStates(t *testing.T) {
	chdirTemp(t)
	dir := "music"
	writeTestWAV(t, filepath.Join(dir, "chap1.wav"))

	h := newMusicHarness(t, dir, true)
	h.m.Init()

	// Pause from idle state 0: Sub_43DBD0 increments refcount and transitions 0 -> 3.
	h.m.Sub_43DBD0()
	if h.state != 3 || h.m.dword_5d4594_816356 != 1 {
		t.Fatalf("Sub_43DBD0 from state 0: state=%d cnt=%d", h.state, h.m.dword_5d4594_816356)
	}
	// While paused in state 3 with refcount > 0 and enabled != 0, Update stays in state 3.
	h.m.Update()
	if h.state != 3 {
		t.Fatalf("expected to remain in state 3 while paused, got %d", h.state)
	}
	// Sub_43DBE0 decrements refcount to 0 -> state 3 -> 0 (no active stream).
	h.m.Sub_43DBE0()
	if h.state != 0 || h.m.dword_5d4594_816356 != 0 {
		t.Fatalf("Sub_43DBE0 from state 3: state=%d cnt=%d", h.state, h.m.dword_5d4594_816356)
	}
	// Extra Sub_43DBE0 at refcount 0 does not underflow.
	h.m.Sub_43DBE0()
	if h.m.dword_5d4594_816356 != 0 {
		t.Fatalf("refcount underflowed: %d", h.m.dword_5d4594_816356)
	}

	// Start chap1 (0 -> 1), then pause via Sub_43DBD0 (1 -> 4).
	h.m.SetNextMusic(MusicState{MusicIdx: 1, Volume: 75})
	h.m.Update() // 0 -> 1
	if h.state != 1 {
		t.Fatalf("expected state 1, got %d", h.state)
	}
	// While fade timer is non-zero, state 4 must keep fading and not pause yet.
	h.m.timer.Timers[0].SetRaw(0x4000)
	h.m.timer.Update()
	h.m.Sub_43DBD0() // 1 -> 4
	if h.state != 4 {
		t.Fatalf("expected state 4 after Sub_43DBD0, got %d", h.state)
	}
	h.m.Update()
	if h.state != 4 || h.m.playingStream.Status() != 4 {
		t.Fatalf("expected state 4 while fading: state=%d status=%d", h.state, h.m.playingStream.Status())
	}
	// Once fade timer reaches 0, state 4 pauses stream (status 8) and enters state 3.
	h.m.timer.Timers[0].SetRaw(0)
	h.m.timer.Update()
	h.m.Update() // 4 -> 3 (pauses stream)
	if h.state != 3 || h.m.playingStream.Status() != 8 {
		t.Fatalf("expected state 3 with paused stream (status 8): state=%d status=%d",
			h.state, h.m.playingStream.Status())
	}

	// Test state 3 -> 1 resume branch (enabled != 0, matching MusicIdx, paused stream status 8).
	h.m.Sub_43DBE0() // refcount=0; Update enters case 3 -> else -> unpause & state=1
	if h.state != 1 || h.m.playingStream.Status() != 4 {
		t.Fatalf("expected state 3 -> 1 unpause branch: state=%d status=%d",
			h.state, h.m.playingStream.Status())
	}

	// Test state 4 else branch when stream finishes (Status == 2) -> closes stream and resets to state 0.
	h.m.Sub_43DBD0() // 1 -> 4
	if h.state != 4 {
		t.Fatalf("expected state 4, got %d", h.state)
	}
	_ = h.m.playingStream.Close() // Status becomes 2 (SMP_DONE)
	h.m.Update()
	if h.state != 0 || h.m.playingStream != 0 {
		t.Fatalf("state 4 with stopped stream did not reset to 0: state=%d stream=%v",
			h.state, h.m.playingStream)
	}
}
