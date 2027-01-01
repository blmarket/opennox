package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	replaycodec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/server"
)

func TestSoloReplaySnapshot(t *testing.T) {
	orig := datapath.Data()
	t.Cleanup(func() { datapath.SetData(orig) })
	for _, start := range []soloSession{{Slot: "SAVE0006"}, {Character: "N00.plr"}, {Slot: common.SaveTmp, Fresh: true}} {
		t.Run(start.Slot+start.Character, func(t *testing.T) {
			data := t.TempDir()
			datapath.SetData(data)
			player := start.path()
			diffWriteFile(t, player, []byte("initial player"))
			diffWriteFile(t, datapath.Save("unrelated.plr"), []byte("private"))
			diffWriteFile(t, filepath.Join(data, "nox.cfg"), []byte("original config"))
			if start.Slot != "" {
				diffWriteFile(t, datapath.Save(start.Slot, "war03b", "war03b.map"), []byte("initial map"))
			}
			var buf bytes.Buffer
			if err := writeSoloSnapshot(&buf, start); err != nil {
				t.Fatal(err)
			}
			buf.WriteString("replay events")
			diffWriteFile(t, player, []byte("later player"))
			fname := filepath.Join(t.TempDir(), "recording.rep")
			diffWriteFile(t, fname, buf.Bytes())
			f, err := os.Open(fname)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			snap, err := readSoloSnapshot(f)
			if err != nil || snap == nil || snap.Session != start {
				t.Fatalf("session: %v, %v", snap, err)
			}
			if tail, err := io.ReadAll(f); err != nil || string(tail) != "replay events" {
				t.Fatalf("stream: %q, %v", tail, err)
			}
			tmp := t.TempDir()
			if err := snap.restore(data, tmp); err != nil {
				t.Fatal(err)
			}
			datapath.SetData(tmp)
			check := func(path, want string) {
				t.Helper()
				if got, err := os.ReadFile(path); err != nil || string(got) != want {
					t.Fatalf("%q: %q, %v", path, got, err)
				}
			}
			check(start.path(), "initial player")
			if start.Slot != "" {
				check(datapath.Save(start.Slot, "war03b", "war03b.map"), "initial map")
			}
			if _, err := os.Stat(datapath.Save("unrelated.plr")); !os.IsNotExist(err) {
				t.Fatal("playback exposed another save")
			}
			diffWriteFile(t, start.path(), []byte("playback changes"))
			diffWriteFile(t, filepath.Join(tmp, "nox.cfg"), []byte("playback config"))
			check(player, "later player")
			check(filepath.Join(data, "nox.cfg"), "original config")
		})
	}
}

func TestSoloReplayHeader(t *testing.T) {
	for _, s := range []soloSession{{}, {Slot: ".."}, {Slot: common.SaveTmp}, {Character: "../other.plr"}, {Slot: "SAVE0001", Character: "X.plr"}} {
		if err := s.validateName(); err == nil {
			t.Errorf("accepted %+v", s)
		}
	}
	for _, tc := range []struct {
		name    string
		data    []byte
		invalid bool
	}{
		{"legacy", []byte("ordinary replay"), false},
		{"truncated", []byte(soloMagic), true},
		{"oversize", binary.LittleEndian.AppendUint32([]byte(soloMagic), maxSoloSnapshot+1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "recording.rep")
			diffWriteFile(t, path, tc.data)
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if snap, err := readSoloSnapshot(f); snap != nil || (err != nil) != tc.invalid {
				t.Fatalf("snapshot %v err %v", snap, err)
			}
			if !tc.invalid {
				if got, err := io.ReadAll(f); err != nil || !bytes.Equal(got, tc.data) {
					t.Fatal("legacy replay consumed")
				}
			}
		})
	}
}

func TestSoloReplayPausedInput(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	old := replay
	s.Players.ResetAll()
	t.Cleanup(func() {
		replay = old
		s.Players.ResetAll()
	})
	pl := s.Players.NewRaw(255)
	pl.Active = 1
	pl.PlayerUnit = &server.Object{}
	defer func() { pl.PlayerUnit = nil }()
	s.SetFrame(1)
	var buf bytes.Buffer
	w := replaycodec.NewWriter(&buf)
	for _, ev := range []replaycodec.Event{
		{Frame: 1, Op: replaycodec.OpInputEnd},
		{Frame: 1, Op: replaycodec.OpMsg, PlayerInd: byte(pl.Index()), Data: []byte{byte(netmsg.MSG_MOUSE), 123, 0, 200, 1}},
		{Frame: 1, Op: replaycodec.OpInputEnd},
		{Frame: 2, Op: replaycodec.OpFrame},
	} {
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
	}
	replay.err = nil
	replay.soloPlayback = true
	replay.reader = replaycodec.NewReader(&buf)
	// Pausing lets several input batches share a simulation frame.
	for i, want := range []image.Point{{}, {X: 123, Y: 456}} {
		if err := s.nox_xxx_replayTickMB(false); err != nil {
			t.Fatal(err)
		}
		if pl.CursorVec != want {
			t.Fatalf("batch %d: cursor = %v, want %v", i, pl.CursorVec, want)
		}
	}
}

func TestAutoRecordingLifecycle(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	old, orig := replay, datapath.Data()
	t.Cleanup(func() {
		if replay.pending != "" {
			s.nox_xxx_replayStopSave_4D33B0()
		}
		replay = old
		datapath.SetData(orig)
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	for i := 0; i < 3; i++ {
		if err := startAutoRecording(); err != nil {
			t.Fatal(err)
		}
		path := replay.pending
		if !strings.HasSuffix(path, ".rep.partial") {
			t.Fatal(path)
		}
		if err := nox_xxx_replay_4D3860(&PlayerOpts{Serial: "PRIVATE"}); err != nil {
			t.Fatal(err)
		}
		if err := s.nox_xxx_replayStartReadingOrSaving_4D38D0(); err != nil {
			t.Fatal(err)
		}
		if i != 1 {
			nox_xxx_replayWriteFrame_4D39B0()
		}
		s.nox_xxx_replayStopSave_4D33B0()
		if i == 1 {
			if _, err := os.Stat(path); err != nil {
				t.Fatal(err)
			}
			continue
		}
		data, err := os.ReadFile(strings.TrimSuffix(path, ".partial"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("PRIVATE")) {
			t.Fatal("recorded serial")
		}
	}
	files, err := filepath.Glob(filepath.Join(dir, recordingDir, "*.rep"))
	if err != nil || len(files) != 2 {
		t.Fatalf("completed recordings %v: %v", files, err)
	}
}

func TestSoloReplayDivergence(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	old := replay
	t.Cleanup(func() { replay = old })
	var buf bytes.Buffer
	ev := replaycodec.Event{Op: replaycodec.OpCheckpoint, Frame: s.Frame(), Digest: s.replayDigest()}
	w := replaycodec.NewWriter(&buf)
	if err := w.Write(ev); err != nil {
		t.Fatal(err)
	}
	ev.Digest[0] ^= 1
	if err := w.Write(ev); err != nil {
		t.Fatal(err)
	}
	replay.soloPlayback = true
	replay.checked = 0
	replay.reader = replaycodec.NewReader(&buf)
	s.checkReplayState()
	if replay.checked != 1 {
		t.Fatal("missing first checkpoint")
	}
	defer func() {
		if r := recover(); r != ErrExit(1) || replay.err == nil || !strings.Contains(replay.err.Error(), "divergence at checkpoint 1") {
			t.Fatalf("exit %v: %v", r, replay.err)
		}
	}()
	s.checkReplayState()
}

func TestSoloReplayQuestShutdown(t *testing.T) {
	old := replay
	t.Cleanup(func() { replay = old })
	const frame = 42
	var buf bytes.Buffer
	replay.writer = replaycodec.NewWriter(&buf)
	replay.err = nil
	recordQuestShutdown(frame)
	recordEvent(replaycodec.Event{Frame: frame, Op: replaycodec.OpInputEnd})
	if replay.err != nil {
		t.Fatal(replay.err)
	}
	replay.reader = replaycodec.NewReader(&buf)
	if consumeQuestShutdown(frame-1) || !consumeQuestShutdown(frame) || consumeQuestShutdown(frame) {
		t.Fatal("shutdown must run exactly once on the recorded frame")
	}
	if ev, err := replay.reader.Next(); err != nil || ev.Op != replaycodec.OpInputEnd {
		t.Fatalf("expected input after shutdown, got %+v, %v", ev, err)
	}
}

func TestSoloReplayPauseState(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	old := replay
	t.Cleanup(func() { replay = old })
	s.SetFrame(42)
	var buf bytes.Buffer
	replay.writer = replaycodec.NewWriter(&buf)
	replay.err = nil
	replay.soloPlayback = true
	for _, paused := range []bool{true, true, false} {
		if paused {
			noxflags.SetGame(noxflags.GamePause)
		} else {
			noxflags.UnsetGame(noxflags.GamePause)
		}
		s.finishReplayInput()
		recordEvent(replaycodec.Event{Op: replaycodec.OpCheckpoint, Frame: 42, Digest: s.replayDigest()})
	}
	recordEvent(replaycodec.Event{Op: replaycodec.OpMsg, Frame: 43})
	noxflags.UnsetGame(noxflags.GamePause)
	replay.reader = replaycodec.NewReader(&buf)
	for i, want := range []bool{true, true, false} {
		if err := s.nox_xxx_replayTickMB(false); err != nil {
			t.Fatal(err)
		}
		if got := noxflags.HasGame(noxflags.GamePause); got != want {
			t.Fatalf("batch %d paused = %v, want %v", i, got, want)
		}
		h, err := replay.reader.PeekHeader()
		if err != nil || h.Op != replaycodec.OpCheckpoint {
			t.Fatalf("lost checkpoint: %v, %v", h, err)
		}
		s.checkReplayState()
	}
}

func TestSoloReplayReloadSnapshot(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	old := replay
	t.Cleanup(func() { replay = old })
	datapath.SetData(t.TempDir())
	s.SetFrame(42)
	var buf bytes.Buffer
	replay.writer = replaycodec.NewWriter(&buf)
	replay.err = nil
	slot := "SAVE0002"
	player := datapath.Save(slot, common.PlayerFile)
	m := datapath.Save(slot, "town", "town.map")
	diffWriteFile(t, player, []byte("loaded player"))
	diffWriteFile(t, m, []byte("loaded map"))
	recordReplayLoad(slot)
	if replay.err != nil {
		t.Fatal(replay.err)
	}
	diffWriteFile(t, player, []byte("overwritten"))
	diffWriteFile(t, m, []byte("overwritten"))
	ev, err := replaycodec.NewReader(&buf).Next()
	if err != nil || ev.Op != replaycodec.OpLoadSave || ev.Frame != 42 {
		t.Fatalf("reload event: %v, %v", ev.Op, err)
	}
	snap, err := decodeSoloSnapshot(ev.Data)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Session.Slot != slot || string(snap.Player) != "loaded player" || string(snap.Maps["town/town.map"]) != "loaded map" {
		t.Fatal("reload lost the selected save")
	}
}
