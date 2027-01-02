//go:build linux && 386 && !server

package opennox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/audio/music"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	codec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Fixed-width fields in wire order, shared with golden/testdata/replay.S.
// Player slots are stable across processes. Addresses and padding are excluded.
type replayCheckpoint struct {
	Frame, RNG, Width, Height, Exited uint32
	Map                               [80]byte
	Players                           [2]struct{ X, Y, LastPacket uint32 }
}

const replayLastFrame = 6

func TestGoldenReplay(t *testing.T) {
	golden.RequireData(t)
	if dir := os.Getenv("NOX_REPLAY_WORKER"); dir != "" {
		runGoReplay(t, dir)
		return
	}
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	if err := w.WriteRandCounter(37); err != nil {
		t.Fatal(err)
	}
	opts, err := (&PlayerOpts{Screen: image.Pt(800, 600)}).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WritePlayerOpts(opts); err != nil {
		t.Fatal(err)
	}
	mouse := func(frame uint32, slot byte, x, y uint16) codec.Event {
		data := []byte{byte(netmsg.MSG_MOUSE)}
		data = binary.LittleEndian.AppendUint16(data, x)
		data = binary.LittleEndian.AppendUint16(data, y)
		return codec.Event{Frame: frame, Op: codec.OpMsg, PlayerInd: slot, Data: data}
	}
	for _, ev := range []codec.Event{
		{Op: codec.OpInit, MapName: "Estate.map\x00", Version: uint32(noxProtoVersionLegacy)},
		mouse(1, 0, 123, 456), mouse(1, 1, 700, 250),
		// Frame 2 has no events. Frame 3 has two updates for the same player.
		mouse(3, 1, 701, 249), mouse(3, 1, 702, 248),
		{Frame: 4, Op: codec.OpMsg, PlayerInd: 0, Data: []byte{byte(netmsg.MSG_CODE37)}},
		mouse(5, 0, 400, 300),
		{Frame: replayLastFrame, Op: codec.OpFrame},
	} {
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
	}
	compareGoldenStream(t, buf.Bytes(), replayLastFrame)
}

func compareGoldenStream(t *testing.T, data []byte, last int) {
	t.Helper()
	want := golden.Replay(t, data, uint32(last))
	// Isolate global replay, menu and map state in a fresh test process.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.rep"), data, 0600); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "-test.run=^TestGoldenReplay$")
	cmd.Env = append(os.Environ(), "NOX_REPLAY_WORKER="+dir, "NOX_REPLAY_LAST="+strconv.Itoa(last))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Go playback: %v: %s", err, out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "states.bin"))
	if err != nil {
		t.Fatal(err)
	}
	size := binary.Size(replayCheckpoint{})
	if len(want)%size != 0 || len(got)%size != 0 {
		t.Fatalf("incomplete replay: Go %d bytes, reference %d, expected %d", len(got), len(want), size*(last+1))
	}
	for frame := 0; frame <= last; frame++ {
		if (frame+1)*size > min(len(got), len(want)) {
			t.Fatalf("missing checkpoint at frame %d: Go %d frames, reference %d", frame, len(got)/size, len(want)/size)
		}
		a, b := got[frame*size:(frame+1)*size], want[frame*size:(frame+1)*size]
		if sha256.Sum256(a) != sha256.Sum256(b) {
			t.Fatalf("first divergence at frame %d: Go %s, Game.exe %s", frame, describeReplayState(t, a), describeReplayState(t, b))
		}
	}
	if len(want) != size*(last+1) || len(got) != len(want) {
		t.Fatalf("unexpected extra checkpoints: Go %d, reference %d", len(got)/size, len(want)/size)
	}
	t.Logf("%d matching checkpoints, trace SHA-256 %x", last+1, sha256.Sum256(got))
}

func describeReplayState(t *testing.T, data []byte) string {
	t.Helper()
	var s replayCheckpoint
	if err := binary.Read(bytes.NewReader(data), binary.LittleEndian, &s); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("frame=%d map=%q rng=%d screen=%dx%d exit=%d players=%+v", s.Frame, bytes.TrimRight(s.Map[:], "\x00"), s.RNG, s.Width, s.Height, s.Exited, s.Players)
}

func runGoReplay(t *testing.T, dir string) {
	s, _ := setupDiffServerClient(t)
	mainloopContinue = true
	for i := 0; i < 2; i++ {
		p := s.Players.NewRaw(i + 1)
		p.PlayerUnit = &server.Object{}
	}
	f, err := os.Open(filepath.Join(dir, "input.rep"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	replay.reader = codec.NewReader(f)
	noxflags.SetEngine(noxflags.EngineReplayRead)
	var opts PlayerOpts
	if err := nox_xxx_replay_4D3860(&opts); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	last, err := strconv.Atoi(os.Getenv("NOX_REPLAY_LAST"))
	if err != nil {
		t.Fatal(err)
	}
	for frame := uint32(0); frame <= uint32(last); frame++ {
		s.SetFrame(frame)
		if err := s.nox_xxx_replayTickMB(false); err != nil {
			t.Fatal(err)
		}
		state := replayCheckpoint{Frame: s.Frame(), RNG: uint32(s.Rand.Logic.Index()), Width: uint32(opts.Screen.X), Height: uint32(opts.Screen.Y)}
		if !mainloopContinue {
			state.Exited = 1
		}
		copy(state.Map[:], s.nox_server_currentMapGetFilename_409B30())
		for i := range state.Players {
			p := s.Players.ByInd(ntype.PlayerInd(i))
			state.Players[i].X = uint32(p.CursorVec.X)
			state.Players[i].Y = uint32(p.CursorVec.Y)
			state.Players[i].LastPacket = p.Frame3596
		}
		if err := binary.Write(&out, binary.LittleEndian, state); err != nil {
			t.Fatal(err)
		}
		if !mainloopContinue {
			break
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "states.bin"), out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func runPlaybackWorker(t *testing.T, path string) {
	t.Helper()
	// Keep the client and renderer running without a display or live input.
	newSeatSDL = func(_ *slog.Logger, _ string, sz image.Point) (seat.Seat, error) {
		return newDiffMockSeat(sz), nil
	}
	var rec *playbackMusicRecorder
	if musicPath := os.Getenv("NOX_PLAYBACK_MUSIC"); musicPath != "" {
		rec = newPlaybackMusicRecorder()
		defer func() {
			music.SetTraceHook(nil)
			if !replay.reachedEnd {
				return
			}
			data, err := json.Marshal(rec.finish())
			if err != nil {
				t.Errorf("marshal music trace: %v", err)
				return
			}
			if err := os.WriteFile(musicPath, data, 0600); err != nil {
				t.Errorf("write music trace: %v", err)
			}
		}()
	}
	var tr *replayTraceRecorder
	if tracePath := os.Getenv("NOX_PLAYBACK_TRACE"); tracePath != "" {
		tr = newReplayTraceRecorder()
		replayTrace = tr
		defer func() {
			replayTrace = nil
			if err := writeReplayE2ETrace(tracePath, tr.finish(replay.reachedEnd, replay.checked)); err != nil {
				t.Errorf("write replay trace: %v", err)
			}
		}()
	}
	dir := t.TempDir()
	if err := RunArgs([]string{"opennox", "-window", "-nolimit", "-config", filepath.Join(dir, "test.yml"), "-logs", dir, "-replay", path}); err != nil {
		t.Fatal(err)
	}
	if !replay.reachedEnd {
		t.Fatal("playback stopped before the recorded end marker")
	}
	if wantCount := os.Getenv("NOX_PLAYBACK_COUNT"); wantCount != "" && fmt.Sprint(replay.checked) != wantCount {
		t.Fatalf("verified %d checkpoints, expected %s", replay.checked, wantCount)
	}
}

// TestGoldenRecordings discovers only completed sessions. Never execute a
// recording from an untrusted source: playback can run console commands.
func TestGoldenRecordings(t *testing.T) {
	golden.RequireData(t)
	if path := os.Getenv("NOX_PLAYBACK_WORKER"); path != "" {
		runPlaybackWorker(t, path)
		return
	}
	root, err := filepath.Abs(os.Getenv("NOX_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, recordingDir)
	files, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		t.Skip("no auto-recordings")
	}
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, file := range files {
		if !file.Type().IsRegular() || !strings.HasSuffix(file.Name(), ".rep") {
			continue
		}
		found = true
		t.Run(file.Name(), func(t *testing.T) {
			path := filepath.Join(dir, file.Name())
			stream, last, count, solo := recordedGoldenStream(t, path)
			t.Run("Game.exe", func(t *testing.T) { compareGoldenStream(t, stream, last) })
			if !solo {
				return
			}
			t.Run("playback", func(t *testing.T) {
				self, err := os.Executable()
				if err != nil {
					t.Fatal(err)
				}
				tracePath := filepath.Join(t.TempDir(), "music.json")
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second+time.Duration(count)*time.Second/10)
				defer cancel()
				cmd := exec.CommandContext(ctx, self, "-test.run=^TestGoldenRecordings$")
				cmd.Env = append(os.Environ(), "NOX_DATA="+root, "NOX_PLAYBACK_WORKER="+path, "NOX_PLAYBACK_COUNT="+strconv.Itoa(count), "NOX_PLAYBACK_MUSIC="+tracePath, "ALSOFT_DRIVERS=null", "SDL_AUDIODRIVER=dummy", "NOX_NET_NAT=false", "NOX_XWIS=false")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("playback: %v\n%s", err, out[max(0, len(out)-3000):])
				}
				comparePlaybackMusic(t, tracePath)
				t.Logf("matched %d recorded simulation checkpoints", count)
			})
		})
	}
	if !found {
		t.Skip("no completed auto-recordings")
	}
}

type recordedMusicAction struct {
	Op   string
	Path string
	Pos  uint32
	OK   uint32
}

type playbackMusicTrace struct {
	Steps   []golden.MusicStep
	Actions []recordedMusicAction
	Final   golden.MusicSnapshot
}

type playbackMusicRecorder struct {
	steps         []golden.MusicStep
	actions       []recordedMusicAction
	final         golden.MusicSnapshot
	inited        bool
	stopped       bool
	lastTick      uint64
	lastOpenTick  uint64
	lastEnabled   uint32
	pendingAction bool
	pendingFail   bool
}

func newPlaybackMusicRecorder() *playbackMusicRecorder {
	r := &playbackMusicRecorder{lastEnabled: 1}
	music.SetTraceHook(r.onEvent)
	return r
}

func (r *playbackMusicRecorder) syncTimeAndEnabled() {
	now := platformTicks()
	if r.lastTick != 0 && now > r.lastTick {
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpAdvanceTicks, Arg0: uint32(now - r.lastTick)})
	}
	r.lastTick = now
	if r.inited && legacy.MusicModule != nil {
		ds := legacy.MusicModule.DebugState()
		if ds.Enabled != r.lastEnabled {
			r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpSetEnabled, Arg0: ds.Enabled})
			r.lastEnabled = ds.Enabled
		}
	}
}

func (r *playbackMusicRecorder) onEvent(ev music.TraceEvent) {
	if r.stopped || replay.reachedEnd {
		if !r.stopped && replay.reachedEnd {
			r.stopped = true
			r.final = r.snapshot()
		}
		return
	}
	switch ev.Op {
	case "init":
		r.inited = true
		r.lastTick = platformTicks()
		r.lastEnabled = legacy.MusicModule.DebugState().Enabled
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpInit})
	case "set_next":
		r.syncTimeAndEnabled()
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpSetNext, Arg0: ev.A, Arg1: ev.B, Arg2: ev.C, Arg3: ev.D})
	case "pause":
		r.syncTimeAndEnabled()
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpPause})
	case "unpause":
		r.syncTimeAndEnabled()
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpUnpause})
	case "override_start":
		r.syncTimeAndEnabled()
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpOverrideStart, Arg0: ev.A, Arg1: ev.B})
	case "override_end":
		r.syncTimeAndEnabled()
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpOverrideEnd})
	case "eof":
		r.syncTimeAndEnabled()
		r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpStreamEOF})
	case "tick":
		if !r.inited || legacy.MusicModule == nil {
			return
		}
		ds := legacy.MusicModule.DebugState()
		now := platformTicks()
		if ds.State == 2 || ds.State == 4 || (r.lastOpenTick != 0 && now-r.lastOpenTick < 1500) {
			r.syncTimeAndEnabled()
			r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpTick})
		}
	case "update":
		if ev.A != ev.B || ev.A == 2 || ev.A == 4 || r.pendingAction {
			if r.pendingFail {
				r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpOpenFail, Arg0: 1})
			}
			r.syncTimeAndEnabled()
			r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpUpdate})
			if r.pendingFail {
				r.steps = append(r.steps, golden.MusicStep{Op: golden.MusicOpOpenFail, Arg0: 0})
			}
		}
		r.pendingAction = false
		r.pendingFail = false
	case "open":
		r.lastOpenTick = platformTicks()
		r.pendingAction = true
		if ev.B == 0 {
			r.pendingFail = true
		}
		r.actions = append(r.actions, recordedMusicAction{Op: "open", Path: ev.Path, Pos: ev.A, OK: ev.B})
	case "close":
		r.pendingAction = true
		r.actions = append(r.actions, recordedMusicAction{Op: "close"})
	case "stream_pause":
		r.pendingAction = true
		r.actions = append(r.actions, recordedMusicAction{Op: "stream_pause"})
	case "stream_unpause":
		r.pendingAction = true
		r.actions = append(r.actions, recordedMusicAction{Op: "stream_unpause"})
	}
}

func (r *playbackMusicRecorder) snapshot() golden.MusicSnapshot {
	if legacy.MusicModule == nil {
		return golden.MusicSnapshot{}
	}
	ds := legacy.MusicModule.DebugState()
	var active, status uint32
	if ds.PlayingStream != 0 {
		active = 1
		status = uint32(ds.PlayingStream.Status())
	}
	return golden.MusicSnapshot{
		State:        ds.State,
		BlockIdx:     ds.BlockIdx,
		PauseCount:   ds.PauseCount,
		Override:     ds.Override,
		Enabled:      ds.Enabled,
		CurIdx:       ds.CurrentPlaying.MusicIdx,
		CurVol:       ds.CurrentPlaying.Volume,
		CurPos:       ds.CurrentPlaying.Position,
		Block0Idx:    ds.Blocks[0].Inner.MusicIdx,
		Block0Vol:    ds.Blocks[0].Inner.Volume,
		Block0Pos:    ds.Blocks[0].Inner.Position,
		Block0Loaded: ds.Blocks[0].Loaded,
		Block1Idx:    ds.Blocks[1].Inner.MusicIdx,
		Block1Vol:    ds.Blocks[1].Inner.Volume,
		Block1Pos:    ds.Blocks[1].Inner.Position,
		Block1Loaded: ds.Blocks[1].Loaded,
		StreamActive: active,
		StreamStatus: status,
	}
}

func (r *playbackMusicRecorder) finish() playbackMusicTrace {
	final := r.final
	if !r.stopped {
		final = r.snapshot()
	}
	return playbackMusicTrace{
		Steps:   r.steps,
		Actions: r.actions,
		Final:   final,
	}
}

func comparePlaybackMusic(t *testing.T, tracePath string) {
	t.Helper()
	raw, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatalf("read music trace: %v", err)
	}
	var trace playbackMusicTrace
	if err := json.Unmarshal(raw, &trace); err != nil {
		t.Fatalf("unmarshal music trace: %v", err)
	}
	if len(trace.Steps) == 0 {
		t.Fatal("no music steps recorded during playback (audio did not initialize)")
	}
	wantSnaps := golden.Music(t, trace.Steps)
	var wantActions []recordedMusicAction
	var prev golden.MusicSnapshot
	for _, s := range wantSnaps {
		if s.CloseCount > prev.CloseCount {
			wantActions = append(wantActions, recordedMusicAction{Op: "close"})
		}
		if s.OpenCount > prev.OpenCount {
			path := string(bytes.TrimRight(s.LastPath[:], "\x00"))
			ok := uint32(0)
			if s.StartCount > prev.StartCount {
				ok = 1
			}
			wantActions = append(wantActions, recordedMusicAction{Op: "open", Path: path, Pos: s.LastSetPos, OK: ok})
		}
		if s.PauseCountSt > prev.PauseCountSt {
			wantActions = append(wantActions, recordedMusicAction{Op: "stream_pause"})
		}
		if s.UnpauseCntSt > prev.UnpauseCntSt {
			wantActions = append(wantActions, recordedMusicAction{Op: "stream_unpause"})
		}
		prev = s
	}
	if len(trace.Actions) != len(wantActions) {
		t.Fatalf("music stream action count mismatch:\n  Go (%d):       %+v\n  Game.exe (%d): %+v",
			len(trace.Actions), trace.Actions, len(wantActions), wantActions)
	}
	for i := range trace.Actions {
		if trace.Actions[i] != wantActions[i] {
			t.Fatalf("music stream action %d mismatch:\n  Go:       %+v\n  Game.exe: %+v",
				i, trace.Actions[i], wantActions[i])
		}
	}
	wantFinal := wantSnaps[len(wantSnaps)-1]
	// Compare persistent module state fields (excluding live playback position & config-scaled volume).
	gotFinal := trace.Final
	wantCmp := golden.MusicSnapshot{
		State:        wantFinal.State,
		BlockIdx:     wantFinal.BlockIdx,
		PauseCount:   wantFinal.PauseCount,
		Override:     wantFinal.Override,
		Enabled:      wantFinal.Enabled,
		CurIdx:       wantFinal.CurIdx,
		CurVol:       wantFinal.CurVol,
		CurPos:       wantFinal.CurPos,
		Block0Idx:    wantFinal.Block0Idx,
		Block0Vol:    wantFinal.Block0Vol,
		Block0Pos:    wantFinal.Block0Pos,
		Block0Loaded: wantFinal.Block0Loaded,
		Block1Idx:    wantFinal.Block1Idx,
		Block1Vol:    wantFinal.Block1Vol,
		Block1Pos:    wantFinal.Block1Pos,
		Block1Loaded: wantFinal.Block1Loaded,
		StreamActive: wantFinal.StreamActive,
		StreamStatus: wantFinal.StreamStatus,
	}
	if gotFinal != wantCmp {
		t.Fatalf("final music state mismatch:\n  Go:       %s\n  Game.exe: %s",
			describeMusicSnap(gotFinal), describeMusicSnap(wantCmp))
	}
	t.Logf("matched %d music steps and %d stream actions against Game.exe: %+v", len(trace.Steps), len(trace.Actions), trace.Actions)
}

type projectionStats struct {
	MousePackets         int
	Code37Packets        int
	ProjectedCheckpoints int
	SkippedByOp          map[netmsg.Op]int
}

// projectGoldenStream projects a recording onto the original two-slot Game.exe
// replay driver using timeline's validated packet boundaries. Only MSG_MOUSE
// and MSG_CODE37 are emitted to the x86 driver; malformed tails are reported
// with their exact entry index and byte offset instead of silently discarding
// trailing packets.
func projectGoldenStream(data []byte) ([]byte, int, int, bool, projectionStats, error) {
	tl := timeline.Decode(data)
	if tl.Err != nil {
		return nil, 0, 0, false, projectionStats{}, fmt.Errorf("incomplete or invalid recording: %w", tl.Err)
	}
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	if err := w.WriteRandCounter(tl.RandCounter); err != nil {
		return nil, 0, 0, false, projectionStats{}, err
	}
	if err := w.WritePlayerOpts(tl.PlayerOpts); err != nil {
		return nil, 0, 0, false, projectionStats{}, err
	}
	stats := projectionStats{SkippedByOp: map[netmsg.Op]int{}}
	last, count := 0, 0
	write := func(ev codec.Event) error {
		ev.Frame = uint32(last)
		if err := w.Write(ev); err != nil {
			return err
		}
		last++
		return nil
	}
	for _, e := range tl.Entries {
		switch e.Op {
		case codec.OpInit:
			if last != 0 || len(e.MapName) > 80 {
				return nil, 0, 0, false, stats, fmt.Errorf("entry %d (frame %d): invalid map initialization %q", e.Index, e.Frame, e.MapName)
			}
			if err := write(codec.Event{Op: codec.OpInit, MapName: e.MapName, Version: uint32(noxProtoVersionLegacy)}); err != nil {
				return nil, 0, 0, false, stats, err
			}
		case codec.OpMsg:
			if e.Unparsed > 0 {
				off := e.Size - e.Unparsed
				var op byte
				if off >= 0 && off < len(e.Data) {
					op = e.Data[off]
				}
				return nil, 0, 0, false, stats, fmt.Errorf("entry %d (frame %d, slot %d): malformed packet tail at byte offset %d (op=%#02x, %d unparsed bytes)", e.Index, e.Frame, e.Slot, off, op, e.Unparsed)
			}
			for _, pk := range e.Packets {
				raw := e.Data[pk.Offset : pk.Offset+pk.Len]
				switch pk.Op {
				case netmsg.MSG_MOUSE:
					if err := write(codec.Event{Op: codec.OpMsg, Data: raw}); err != nil {
						return nil, 0, 0, false, stats, err
					}
					stats.MousePackets++
				case netmsg.MSG_CODE37:
					if err := write(codec.Event{Op: codec.OpMsg, Data: raw}); err != nil {
						return nil, 0, 0, false, stats, err
					}
					stats.Code37Packets++
				default:
					stats.SkippedByOp[pk.Op]++
				}
			}
		case codec.OpCheckpoint:
			count++
		case codec.OpFrame:
			if last == 0 || (tl.Solo && count == 0) {
				return nil, 0, 0, false, stats, fmt.Errorf("entry %d: missing replay initialization or simulation checkpoints", e.Index)
			}
			if err := write(codec.Event{Op: codec.OpFrame}); err != nil {
				return nil, 0, 0, false, stats, err
			}
			stats.ProjectedCheckpoints = last
			return buf.Bytes(), last - 1, count, tl.Solo, stats, nil
		}
	}
	return nil, 0, 0, false, stats, fmt.Errorf("recording missing end marker")
}

// The original driver has two player slots and a limited set of packet
// handlers. Project supported messages onto slot zero in encounter order,
// including multiple updates while paused. Never pass other opcodes to it.
func recordedGoldenStream(t *testing.T, path string) ([]byte, int, int, bool) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	stream, last, count, solo, stats, err := projectGoldenStream(raw)
	if err != nil {
		t.Fatalf("%s: %v", filepath.Base(path), err)
	}
	wantCheckpoints := 1 + stats.MousePackets + stats.Code37Packets + 1
	if stats.ProjectedCheckpoints != wantCheckpoints || last+1 != wantCheckpoints {
		t.Fatalf("%s: projected checkpoints=%d (last+1=%d), want %d (init + %d mouse + %d code37 + end)",
			filepath.Base(path), stats.ProjectedCheckpoints, last+1, wantCheckpoints, stats.MousePackets, stats.Code37Packets)
	}
	return stream, last, count, solo
}

// TestGoldenProjectionPreservesMouseAfterCommands is an asset-free regression
// test verifying that MSG_TRY_ABILITY and MSG_TRY_DEQUIP followed by MSG_MOUSE
// in one OpMsg payload preserve every MSG_MOUSE packet, exclude unsupported
// opcodes from the x86 replay driver, and report malformed tails with offsets.
func TestGoldenProjectionPreservesMouseAfterCommands(t *testing.T) {
	buildStream := func(msgs ...[]byte) []byte {
		var buf bytes.Buffer
		w := codec.NewWriter(&buf)
		if err := w.WriteRandCounter(13); err != nil {
			t.Fatal(err)
		}
		opts, err := (&PlayerOpts{Screen: image.Pt(800, 600)}).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		if err := w.WritePlayerOpts(opts); err != nil {
			t.Fatal(err)
		}
		if err := w.Write(codec.Event{Frame: 0, Op: codec.OpInit, MapName: "Estate.map\x00", Version: uint32(noxProtoVersionLegacy)}); err != nil {
			t.Fatal(err)
		}
		for i, data := range msgs {
			if err := w.Write(codec.Event{Frame: uint32(i + 1), Op: codec.OpMsg, PlayerInd: 31, Data: data}); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Write(codec.Event{Frame: uint32(len(msgs) + 1), Op: codec.OpFrame}); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	mouse := func(x, y uint16) []byte {
		b := []byte{byte(netmsg.MSG_MOUSE)}
		b = binary.LittleEndian.AppendUint16(b, x)
		return binary.LittleEndian.AppendUint16(b, y)
	}
	abilityPlusMouse := append([]byte{byte(netmsg.MSG_TRY_ABILITY), 1}, mouse(111, 222)...)
	dequipPlusMouse := append([]byte{byte(netmsg.MSG_TRY_DEQUIP), 0x05, 0x00}, mouse(333, 444)...)
	combined := append(append([]byte{byte(netmsg.MSG_TRY_ABILITY), 2}, mouse(555, 666)...),
		append([]byte{byte(netmsg.MSG_TRY_DEQUIP), 0x07, 0x00}, mouse(777, 888)...)...)

	raw := buildStream(abilityPlusMouse, dequipPlusMouse, combined)
	stream, last, _, _, stats, err := projectGoldenStream(raw)
	if err != nil {
		t.Fatalf("projectGoldenStream: %v", err)
	}
	if stats.MousePackets != 4 || stats.ProjectedCheckpoints != 6 || last != 5 {
		t.Fatalf("unexpected projection stats: %+v last=%d (want 4 mouse packets, 6 checkpoints)", stats, last)
	}
	if stats.SkippedByOp[netmsg.MSG_TRY_ABILITY] != 2 || stats.SkippedByOp[netmsg.MSG_TRY_DEQUIP] != 2 {
		t.Fatalf("unexpected skipped ops: %+v", stats.SkippedByOp)
	}
	// Verify projected stream contains ONLY init, MSG_MOUSE, and end (no unsupported opcodes).
	ptl := timeline.Decode(stream)
	if ptl.Err != nil || !ptl.Ended {
		t.Fatalf("projected stream decode failed: %v", ptl.Err)
	}
	for _, e := range ptl.Entries {
		if e.Op == codec.OpMsg {
			for _, pk := range e.Packets {
				if pk.Op != netmsg.MSG_MOUSE && pk.Op != netmsg.MSG_CODE37 {
					t.Fatalf("unsupported opcode %v leaked into projected stream", pk.Op)
				}
			}
		}
	}
	// Malformed tail after a valid mouse packet must fail with the exact byte offset (5).
	badRaw := buildStream(append(mouse(10, 20), 0xfe, 1, 2))
	if _, _, _, _, _, err := projectGoldenStream(badRaw); err == nil || !strings.Contains(err.Error(), "offset 5") {
		t.Fatalf("malformed tail did not report byte offset 5: %v", err)
	}
	// When Game.exe assets are available, verify the projected stream end-to-end.
	if os.Getenv("NOX_DATA") != "" {
		compareGoldenStream(t, stream, last)
		goldenObserve(t, "replay.projection-order", 3, golden.Result{Status: "match", Calls: last + 1, Reads: last + 1},
			"ability-before-mouse", "dequip-before-mouse", "malformed-tail-reported")
	}
}
