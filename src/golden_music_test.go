//go:build linux && 386 && !server

package opennox

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opennox/opennox/v1/client/audio/ail"
	"github.com/opennox/opennox/v1/client/audio/music"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
)

func TestGoldenMusic(t *testing.T) {
	golden.RequireData(t)
	t.Setenv("ALSOFT_DRIVERS", "null")

	// Stage a temporary music dir containing symlinks to real Nox music tracks
	// (omitting chap3.wav so index 5 exercises the open-failure path).
	noxData, err := filepath.Abs(os.Getenv("NOX_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	tmpRoot := t.TempDir()
	musicDir := filepath.Join(tmpRoot, "music")
	if err := os.MkdirAll(musicDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{
		{"SUB3.WAV", "sub3.wav"},
		{"CHAP1.WAV", "chap1.wav"},
		{"CHAP2WIZ.WAV", "chap2wiz.wav"},
	} {
		src := filepath.Join(noxData, "MUSIC", pair[0])
		if _, err := os.Stat(src); err != nil {
			src = filepath.Join(noxData, "music", pair[1])
		}
		if err := os.Symlink(src, filepath.Join(musicDir, pair[1])); err != nil {
			t.Fatal(err)
		}
	}
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmpRoot); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWD) })

	// 5190 * 1016 = 5273040: exact ADPCM block boundary inside SUB3.WAV's 5192-block data chunk (~92ms before EOF).
	const nearEOFPos = 5190 * 1016

	steps := []golden.MusicStep{
		{Op: golden.MusicOpInit},
		// 1. Saved non-zero position near EOF -> play -> natural EOF -> loop must restart at pos=0.
		{Op: golden.MusicOpSetNext, Arg0: 20, Arg1: 100, Arg2: nearEOFPos, Arg3: 0},
		{Op: golden.MusicOpUpdate},
		{Op: golden.MusicOpStreamEOF},
		{Op: golden.MusicOpUpdate}, // 1 -> 2
		{Op: golden.MusicOpUpdate}, // 2 -> 0 (close)
		{Op: golden.MusicOpUpdate}, // 0 -> 1 (reopen at pos=0!)

		// 2. Fade in, then pause: must stay in state 4 while fading, pause at timer==0,
		//    and resume on unpause without closing/reopening the stream.
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpPause},
		{Op: golden.MusicOpAdvanceTicks, Arg0: 200},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // still fading in state 4
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // 4 -> 3 (pauses stream -> status 8)
		{Op: golden.MusicOpUnpause}, // 3 -> 1 (unpauses stream -> status 4, no close/reopen)

		// 3. Switch tracks with fade-out (1 -> 2 -> 0 -> 1).
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpSetNext, Arg0: 1, Arg1: 80, Arg2: 0, Arg3: 0},
		{Op: golden.MusicOpUpdate}, // 1 -> 2
		{Op: golden.MusicOpAdvanceTicks, Arg0: 200},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // still fading in state 2
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // 2 -> 0 (close)
		{Op: golden.MusicOpUpdate}, // 0 -> 1 (open chap1.wav)

		// 4. Signed volume clamp (negative -> 0, >100 -> 100) and override push/pop.
		{Op: golden.MusicOpSetNext, Arg0: 1, Arg1: 0xFFFFFFFB, Arg2: 0, Arg3: 0}, // -5 -> 0
		{Op: golden.MusicOpSetNext, Arg0: 1, Arg1: 150, Arg2: 0, Arg3: 0},        // 150 -> 100
		{Op: golden.MusicOpOverrideStart, Arg0: 2, Arg1: 60},
		{Op: golden.MusicOpUpdate}, // 1 -> 2
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // 2 -> 0
		{Op: golden.MusicOpUpdate}, // 0 -> 1 (open chap2wiz.wav)
		{Op: golden.MusicOpOverrideEnd},
		{Op: golden.MusicOpUpdate}, // 1 -> 2
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // 2 -> 0
		{Op: golden.MusicOpUpdate}, // 0 -> 1 (restore chap1.wav)

		// 5. Open failure (chap3.wav missing): must clear block MusicIdx so next Update does not retry.
		{Op: golden.MusicOpOpenFail, Arg0: 1},
		{Op: golden.MusicOpSetNext, Arg0: 5, Arg1: 75, Arg2: 0, Arg3: 0},
		{Op: golden.MusicOpUpdate}, // 1 -> 2
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // 2 -> 0
		{Op: golden.MusicOpUpdate}, // open fails -> clears MusicIdx to 0
		{Op: golden.MusicOpUpdate}, // must NOT retry OpenStream
		{Op: golden.MusicOpOpenFail, Arg0: 0},

		// 6. Disable/enable music.
		{Op: golden.MusicOpSetNext, Arg0: 1, Arg1: 90, Arg2: 0, Arg3: 0},
		{Op: golden.MusicOpUpdate}, // 0 -> 1
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpSetEnabled, Arg0: 0},
		{Op: golden.MusicOpUpdate}, // 1 -> 2
		{Op: golden.MusicOpAdvanceTicks, Arg0: 1000},
		{Op: golden.MusicOpTick},
		{Op: golden.MusicOpUpdate}, // 2 -> 0
		{Op: golden.MusicOpSetEnabled, Arg0: 1},
		{Op: golden.MusicOpUpdate}, // 0 -> 1
		{Op: golden.MusicOpStop},
	}

	want := golden.Music(t, steps)
	got := runGoMusicSteps(t, steps)

	if len(got) != len(want) {
		t.Fatalf("snapshot count mismatch: Go %d, Game.exe %d", len(got), len(want))
	}
	for i := range steps {
		a, b := got[i], want[i]
		// GetPos after real ADPCM EOF decoding advances to actual EOF sample count;
		// before decoding and after reopen it matches exactly.
		if steps[i].Op == golden.MusicOpStreamEOF || (i > 0 && steps[i-1].Op == golden.MusicOpStreamEOF) {
			a.GetPos, b.GetPos = 0, 0
		}
		if a != b {
			t.Fatalf("divergence at step %d (%+v):\n  Go:       %s\n  Game.exe: %s",
				i, steps[i], describeMusicSnap(a), describeMusicSnap(b))
		}
	}
	t.Logf("%d matching music checkpoints against Game.exe (opens=%d closes=%d pauses=%d unpauses=%d)",
		len(steps), got[len(got)-1].OpenCount, got[len(got)-1].CloseCount, got[len(got)-1].PauseCountSt, got[len(got)-1].UnpauseCntSt)
}

func runGoMusicSteps(t *testing.T, steps []golden.MusicStep) []golden.MusicSnapshot {
	t.Helper()
	oldTicks := interp.PlatformTicks
	now := uint64(1000)
	interp.PlatformTicks = func() uint64 { return now }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })

	handles.Init()
	t.Cleanup(func() { handles.Release() })
	ail.Startup()
	drv := ail.WaveOutOpen()
	if drv == 0 {
		t.Fatal("ail.WaveOutOpen failed")
	}
	t.Cleanup(func() {
		_ = drv.Close()
		ail.Shutdown()
	})

	var (
		d816368   uint32
		d816372   uint32
		driver    ail.Driver
		enabled   uint32 = 1
		fallback  uint32 = 1
		inited    uint32
		state     uint32
		c816244   interp.TimerGroup
		c81128    interp.TimerGroup
		ptrC81128 = &c81128
	)
	c81128.Init()
	c816244.Init()

	mod := music.NewModule(
		"music",
		&d816368, &d816372, &driver, &enabled, &fallback, &inited,
		&c816244, &ptrC81128, &state,
		func() ail.Driver { return drv },
		func() bool { return false },
		func() string { return "" },
		func() uint64 { return now },
	)

	var (
		openCount, closeCount, startCount, pauseCountSt, unpauseCountSt uint32
		lastSetPos, lastVolume                                          uint32
		lastPath                                                        [32]byte
	)
	music.SetTraceHook(func(ev music.TraceEvent) {
		switch ev.Op {
		case "open":
			openCount++
			lastPath = [32]byte{}
			copy(lastPath[:31], ev.Path)
			if ev.B != 0 {
				startCount++
				lastSetPos = ev.A
			}
		case "close":
			closeCount++
		case "stream_pause":
			pauseCountSt++
		case "stream_unpause":
			unpauseCountSt++
		case "volume":
			lastVolume = ev.A
		}
	})
	t.Cleanup(func() { music.SetTraceHook(nil) })

	snaps := make([]golden.MusicSnapshot, 0, len(steps))
	for _, st := range steps {
		switch st.Op {
		case golden.MusicOpInit:
			mod.Init()
		case golden.MusicOpSetNext:
			mod.SetNextMusic(music.MusicState{MusicIdx: st.Arg0, Volume: st.Arg1, Position: st.Arg2, D: st.Arg3})
		case golden.MusicOpUpdate:
			mod.Update()
		case golden.MusicOpTick:
			mod.Sub_43D2D0()
		case golden.MusicOpPause:
			mod.Sub_43DBD0()
		case golden.MusicOpUnpause:
			mod.Sub_43DBE0()
		case golden.MusicOpOverrideStart:
			mod.Sub_43DD70(st.Arg0, st.Arg1)
		case golden.MusicOpOverrideEnd:
			mod.Sub_43DDA0()
		case golden.MusicOpSetEnabled:
			enabled = st.Arg0
		case golden.MusicOpAdvanceTicks:
			now += uint64(st.Arg0)
		case golden.MusicOpStreamEOF:
			ds := mod.DebugState()
			if ds.PlayingStream != 0 {
				deadline := time.Now().Add(3 * time.Second)
				for ds.PlayingStream.Status() != 2 {
					if time.Now().After(deadline) {
						t.Fatalf("stream did not reach real EOF (pos=%d status=%d)", ds.PlayingStream.Position(), ds.PlayingStream.Status())
					}
					ail.Serve()
					time.Sleep(5 * time.Millisecond)
				}
			}
		case golden.MusicOpStreamPos:
			// Handled on real stream via SetPosition/decoding.
		case golden.MusicOpOpenFail:
			// Handled by omitting chap3.wav from staged music dir.
		case golden.MusicOpStop:
			mod.Sub_43D650()
		default:
			t.Fatalf("unknown op %d", st.Op)
		}

		ds := mod.DebugState()
		blk := mod.GetCurrentBlock()
		var streamActive, streamStatus uint32
		if ds.PlayingStream != 0 {
			streamActive = 1
			streamStatus = uint32(ds.PlayingStream.Status())
		}
		snaps = append(snaps, golden.MusicSnapshot{
			State:        ds.State,
			BlockIdx:     ds.BlockIdx,
			PauseCount:   ds.PauseCount,
			Override:     ds.Override,
			Enabled:      ds.Enabled,
			CurIdx:       ds.CurrentPlaying.MusicIdx,
			CurVol:       ds.CurrentPlaying.Volume,
			CurPos:       ds.CurrentPlaying.Position,
			GetIdx:       blk.MusicIdx,
			GetVol:       blk.Volume,
			GetPos:       blk.Position,
			Block0Idx:    ds.Blocks[0].Inner.MusicIdx,
			Block0Vol:    ds.Blocks[0].Inner.Volume,
			Block0Pos:    ds.Blocks[0].Inner.Position,
			Block0Loaded: ds.Blocks[0].Loaded,
			Block1Idx:    ds.Blocks[1].Inner.MusicIdx,
			Block1Vol:    ds.Blocks[1].Inner.Volume,
			Block1Pos:    ds.Blocks[1].Inner.Position,
			Block1Loaded: ds.Blocks[1].Loaded,
			StreamActive: streamActive,
			StreamStatus: streamStatus,
			OpenCount:    openCount,
			CloseCount:   closeCount,
			StartCount:   startCount,
			PauseCountSt: pauseCountSt,
			UnpauseCntSt: unpauseCountSt,
			LastSetPos:   lastSetPos,
			LastVolume:   lastVolume,
			LastPath:     lastPath,
		})
	}
	return snaps
}

func describeMusicSnap(s golden.MusicSnapshot) string {
	path := strings.TrimRight(string(bytes.TrimRight(s.LastPath[:], "\x00")), "\x00")
	return fmt.Sprintf("state=%d blkIdx=%d pause=%d ovr=%d en=%d cur=(%d,%d,%d) get=(%d,%d,%d) b0=(%d,%d,%d,L=%d) b1=(%d,%d,%d,L=%d) st=(act=%d,st=%d,open=%d,close=%d,start=%d,p=%d,u=%d,pos=%d,vol=%d,path=%q)",
		s.State, s.BlockIdx, s.PauseCount, s.Override, s.Enabled,
		s.CurIdx, s.CurVol, s.CurPos, s.GetIdx, s.GetVol, s.GetPos,
		s.Block0Idx, s.Block0Vol, s.Block0Pos, s.Block0Loaded,
		s.Block1Idx, s.Block1Vol, s.Block1Pos, s.Block1Loaded,
		s.StreamActive, s.StreamStatus, s.OpenCount, s.CloseCount, s.StartCount,
		s.PauseCountSt, s.UnpauseCntSt, s.LastSetPos, s.LastVolume, path)
}
