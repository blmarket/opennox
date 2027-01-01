//go:build linux && 386 && !server

package opennox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"io"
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

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	codec "github.com/opennox/opennox/v1/internal/replay"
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

// TestGoldenRecordings discovers only completed sessions. Never execute a
// recording from an untrusted source: playback can run console commands.
func TestGoldenRecordings(t *testing.T) {
	golden.RequireData(t)
	if path := os.Getenv("NOX_PLAYBACK_WORKER"); path != "" {
		// Keep the client and renderer running without a display or live input.
		newSeatSDL = func(_ *slog.Logger, _ string, sz image.Point) (seat.Seat, error) {
			return newDiffMockSeat(sz), nil
		}
		dir := t.TempDir()
		if err := RunArgs([]string{"opennox", "-window", "-noaudio", "-nolimit", "-config", filepath.Join(dir, "test.yml"), "-logs", dir, "-replay", path}); err != nil {
			t.Fatal(err)
		}
		if !replay.reachedEnd {
			t.Fatal("playback stopped before the recorded end marker")
		}
		if fmt.Sprint(replay.checked) != os.Getenv("NOX_PLAYBACK_COUNT") {
			t.Fatalf("verified %d checkpoints, expected %s", replay.checked, os.Getenv("NOX_PLAYBACK_COUNT"))
		}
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
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second+time.Duration(count)*time.Second/10)
				defer cancel()
				cmd := exec.CommandContext(ctx, self, "-test.run=^TestGoldenRecordings$")
				cmd.Env = append(os.Environ(), "NOX_DATA="+root, "NOX_PLAYBACK_WORKER="+path, "NOX_PLAYBACK_COUNT="+strconv.Itoa(count), "SDL_AUDIODRIVER=dummy", "NOX_NET_NAT=false", "NOX_XWIS=false")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("playback: %v\n%s", err, out[max(0, len(out)-3000):])
				}
				t.Logf("matched %d recorded simulation checkpoints", count)
			})
		})
	}
	if !found {
		t.Skip("no completed auto-recordings")
	}
}

// The original driver has two player slots and a limited set of packet
// handlers. Project supported messages onto slot zero in encounter order,
// including multiple updates while paused. Never pass other opcodes to it.
func recordedGoldenStream(t *testing.T, path string) ([]byte, int, int, bool) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	snap, err := readSoloSnapshot(f)
	if err != nil {
		t.Fatal(err)
	}
	r := codec.NewReader(f)
	rng, err := r.ReadRandCounter()
	if err != nil {
		t.Fatal(err)
	}
	opts, err := r.ReadPlayerOpts()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	if err := w.WriteRandCounter(rng); err != nil {
		t.Fatal(err)
	}
	if err := w.WritePlayerOpts(opts); err != nil {
		t.Fatal(err)
	}
	last, count := 0, 0
	write := func(ev codec.Event) {
		ev.Frame = uint32(last)
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
		last++
	}
	var decoder netmsg.State
	for {
		ev, err := r.Next()
		if err != nil {
			t.Fatalf("incomplete recording: %v", err)
		}
		switch ev.Op {
		case codec.OpInit:
			if last != 0 || len(ev.MapName) > 80 {
				t.Fatal("invalid map initialization")
			}
			ev.Version = uint32(noxProtoVersionLegacy)
			write(ev)
		case codec.OpMsg:
			for data := ev.Data; len(data) > 0; {
				op := netmsg.Op(data[0])
				if op == netmsg.MSG_MOUSE && len(data) >= 5 {
					write(codec.Event{Op: codec.OpMsg, Data: data[:5]})
					data = data[5:]
				} else if op == netmsg.MSG_CODE37 {
					write(codec.Event{Op: codec.OpMsg, Data: data[:1]})
					data = data[1:]
				} else {
					_, n, err := decoder.DecodeNext(data)
					if err != nil || n <= 0 || n > len(data) {
						break
					}
					data = data[n:]
				}
			}
		case codec.OpCheckpoint:
			count++
		case codec.OpFrame:
			if last == 0 || (snap != nil && count == 0) {
				t.Fatal("missing replay initialization or simulation checkpoints")
			}
			if _, err := r.PeekHeader(); err != io.EOF {
				t.Fatal("trailing replay data")
			}
			write(ev)
			return buf.Bytes(), last - 1, count, snap != nil
		}
	}
}
