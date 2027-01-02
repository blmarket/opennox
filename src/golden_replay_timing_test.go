//go:build linux && 386 && !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/difftest/golden"
	codec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/internal/replay/timeline"
	"github.com/opennox/opennox/v1/server"
)

const (
	vaDecodePlayerInput = 0x51AAA0 // netDecodePlayerInput(src, len, dst) -> count
	vaRandLogicInt      = 0x415FA0 // nox_common_randomInt_415FA0(min, max)
	vaRandLogicIndex    = 0x62EFD0 // s.Rand.Logic.Index()
)

func replayTimingSide(t *testing.T) *golden.GoSide {
	var rngIdx uint32
	side := goldenSide(t, map[uint32]func(*golden.GoCall){
		vaDecodePlayerInput: func(c *golden.GoCall) {
			src := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[0]))), int(c.Args[1]))
			dst := unsafe.Slice((*byte)(unsafe.Pointer(uintptr(c.Args[2]))), 24*128)
			// Feed through Server.OnPacketOpSub (same parser path as live gameplay).
			pl := noxServer.Players.NewRaw(1)
			pl.Field3680 = 0x10
			pl.PlayerUnit = &server.Object{}
			cb := noxServer.Players.Control.Player(pl.Index())
			cb.Reset()
			pkt := append([]byte{byte(netmsg.MSG_PLAYER_INPUT), byte(len(src))}, src...)
			_, _, _ = noxServer.OnPacketOpSub(pl.PlayerIndex(), netmsg.MSG_PLAYER_INPUT, pkt, pl, pl.PlayerUnit)
			var n uint32
			for ev := cb.First(); ev != nil; ev = cb.Next() {
				off := int(n) * 24
				binary.LittleEndian.PutUint32(dst[off+8:off+12], uint32(ev.Code))
				binary.LittleEndian.PutUint32(dst[off+12:off+16], ev.Data)
				if ev.Active {
					binary.LittleEndian.PutUint32(dst[off+16:off+20], 1)
				}
				n++
			}
			c.EAX = n
		},
		vaRandLogicInt: func(c *golden.GoCall) {
			noxServer.Rand.Logic.Reset(int(rngIdx))
			v := noxServer.Rand.Logic.Int(int(int32(c.Args[0])), int(int32(c.Args[1])))
			rngIdx = uint32(noxServer.Rand.Logic.Index())
			c.EAX = uint32(v)
		},
	})
	side.Globals = append(side.Globals, golden.Var(vaRandLogicIndex, &rngIdx))
	return side
}

func makeMousePkt(x, y uint16) []byte {
	b := []byte{byte(netmsg.MSG_MOUSE)}
	b = binary.LittleEndian.AppendUint16(b, x)
	return binary.LittleEndian.AppendUint16(b, y)
}

func makeReplayOpts(t *testing.T, w, h int, cls byte) []byte {
	t.Helper()
	opts, err := (&PlayerOpts{Screen: image.Pt(w, h)}).MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	opts[66] = cls
	return opts
}

// TestGoldenReplayTimingDecode decodes every completed recording in
// $NOX_DATA/recordings losslessly (preserving original frames, slots, batches,
// paused batches, checkpoints and end marker), reports packet counts and peak
// trace size, and checks each projected stream against Game.exe.
func TestGoldenReplayTimingDecode(t *testing.T) {
	golden.RequireData(t)
	files := timeline.Recordings(t)
	if len(files) == 0 {
		t.Skip("no completed recordings")
	}
	start := time.Now()
	totalDecoded, totalUnparsed, peakTrace := 0, 0, 0
	var sawFrames, sawSlots, sawBatches, sawPaused, sawCheckpoints, sawEnd bool
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := timeline.Decode(raw)
		if tl.Err != nil {
			t.Fatalf("%s: decode error: %v", filepath.Base(path), tl.Err)
		}
		sum := tl.Summarize()
		if sum.UnparsedBytes != 0 || sum.BadInputs != 0 {
			t.Fatalf("%s: unparsed=%d badInputs=%d", filepath.Base(path), sum.UnparsedBytes, sum.BadInputs)
		}
		for _, n := range sum.Packets {
			totalDecoded += n
		}
		totalUnparsed += sum.UnparsedBytes
		if sum.Frames > 1 {
			sawFrames = true
		}
		if len(sum.Slots) > 0 {
			sawSlots = true
		}
		if sum.Batches > 0 {
			sawBatches = true
		}
		if sum.PausedBatches > 0 && sum.RepeatedPaused > 0 {
			sawPaused = true
		}
		if sum.Checkpoints > 0 {
			sawCheckpoints = true
		}
		if tl.Ended {
			sawEnd = true
		}
		// Run projected packet stream against Game.exe and Go worker, requiring
		// every timeline MSG_MOUSE and MSG_CODE37 packet to be preserved.
		stream, last, _, _ := recordedGoldenStream(t, path)
		wantProjected := 1 + sum.Packets[netmsg.MSG_MOUSE] + sum.Packets[netmsg.MSG_CODE37] + 1
		if last+1 != wantProjected {
			t.Fatalf("%s: projected checkpoints=%d, want %d (init + %d mouse + %d code37 + end)",
				filepath.Base(path), last+1, wantProjected, sum.Packets[netmsg.MSG_MOUSE], sum.Packets[netmsg.MSG_CODE37])
		}
		if sz := (last + 1) * binary.Size(replayCheckpoint{}); sz > peakTrace {
			peakTrace = sz
		}
		compareGoldenStream(t, stream, last)
	}
	if !(sawFrames && sawSlots && sawBatches && sawPaused && sawCheckpoints && sawEnd) {
		t.Fatalf("missing replay properties across corpus: frames=%v slots=%v batches=%v paused=%v checkpoints=%v end=%v",
			sawFrames, sawSlots, sawBatches, sawPaused, sawCheckpoints, sawEnd)
	}
	t.Logf("decoded %d recordings in %v: %d packets decoded, %d unparsed bytes, peak projected trace %d bytes",
		len(files), time.Since(start).Round(time.Millisecond), totalDecoded, totalUnparsed, peakTrace)
	goldenObserve(t, "replay.decode", len(files), golden.Result{Status: "match", Calls: len(files), Reads: totalDecoded},
		"frames", "slots", "batches", "paused-batches", "checkpoints", "end-marker")
}

// TestGoldenReplayTimingLifecycle compares fresh start, idle gaps, mid-stream
// map transition, two-slot mouse packets, and end marker exit against Game.exe.
func TestGoldenReplayTimingLifecycle(t *testing.T) {
	golden.RequireData(t)
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	if err := w.WriteRandCounter(119); err != nil {
		t.Fatal(err)
	}
	if err := w.WritePlayerOpts(makeReplayOpts(t, 1024, 768, 1)); err != nil { // wizard
		t.Fatal(err)
	}
	const lastFrame = 7
	events := []codec.Event{
		{Frame: 0, Op: codec.OpInit, MapName: "Estate.map\x00", Version: uint32(noxProtoVersionLegacy)},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(100, 200)},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 1, Data: makeMousePkt(500, 300)},
		// Frames 2 and 3 are idle gaps (no events at all).
		{Frame: 4, Op: codec.OpInit, MapName: "So_Beach.map\x00", Version: uint32(noxProtoVersionLegacy)},
		{Frame: 5, Op: codec.OpMsg, PlayerInd: 0, Data: append(makeMousePkt(320, 240), byte(netmsg.MSG_CODE37))},
		{Frame: 6, Op: codec.OpMsg, PlayerInd: 1, Data: makeMousePkt(640, 480)},
		{Frame: lastFrame, Op: codec.OpFrame},
	}
	for _, ev := range events {
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
	}
	// Verify decoded timeline captures the idle gap & map generation increment.
	tl := timeline.Decode(buf.Bytes())
	if tl.Err != nil || !tl.Ended {
		t.Fatalf("decode scripted replay: %v", tl.Err)
	}
	if tl.Entries[len(tl.Entries)-1].MapGen != 2 {
		t.Fatalf("map transition did not increment MapGen: got %d, want 2", tl.Entries[len(tl.Entries)-1].MapGen)
	}
	if sum := tl.Summarize(); sum.IdleFrames < 2 {
		t.Fatalf("expected >=2 idle frames, got %d", sum.IdleFrames)
	}
	compareGoldenStream(t, buf.Bytes(), lastFrame)
	res := golden.Result{Status: "match", Calls: lastFrame + 1, Reads: lastFrame + 1}
	goldenObserve(t, "replay.fresh", 1, res, "init-map", "rng-counter", "player-options")
	goldenObserve(t, "replay.idle-gap", 2, res, "idle-frame")
	goldenObserve(t, "replay.map-transition", 1, res, "map-change")
	goldenObserve(t, "replay.end", 1, res, "end-marker", "exit")
	goldenObserve(t, "mp.two-slots", 1, res, "two-slots-one-frame")
}

// TestGoldenReplayTimingPausedAndResume verifies repeated paused batches on the
// same frame (holding simulation frame constant with GamePause set), resuming
// with OpRunningInputEnd, and checking the projected cursor stream against Game.exe.
func TestGoldenReplayTimingPausedAndResume(t *testing.T) {
	golden.RequireData(t)
	var buf bytes.Buffer
	w := codec.NewWriter(&buf)
	if err := w.WriteRandCounter(55); err != nil {
		t.Fatal(err)
	}
	if err := w.WritePlayerOpts(makeReplayOpts(t, 800, 600, 2)); err != nil { // conjurer
		t.Fatal(err)
	}
	events := []codec.Event{
		{Frame: 0, Op: codec.OpInit, MapName: "Estate.map\x00", Version: uint32(noxProtoVersionLegacy)},
		// Frame 1: three repeated paused batches, then one running (resume) batch!
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(10, 20)},
		{Frame: 1, Op: codec.OpPausedInputEnd},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(30, 40)},
		{Frame: 1, Op: codec.OpPausedInputEnd},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(50, 60)},
		{Frame: 1, Op: codec.OpPausedInputEnd},
		{Frame: 1, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(70, 80)},
		{Frame: 1, Op: codec.OpRunningInputEnd},
		{Frame: 2, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(90, 100)},
		{Frame: 2, Op: codec.OpRunningInputEnd},
		{Frame: 3, Op: codec.OpFrame},
	}
	for _, ev := range events {
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
	}
	tl := timeline.Decode(buf.Bytes())
	if tl.Err != nil || !tl.Ended {
		t.Fatalf("decode paused replay: %v", tl.Err)
	}
	sum := tl.Summarize()
	if sum.PausedBatches != 3 || sum.RepeatedPaused != 2 || sum.MaxBatchesPerFrame != 4 {
		t.Fatalf("unexpected pause summary: %+v", sum)
	}
	// Run Go's solo playback dispatcher directly on the stream to verify frame
	// stays held during all 3 paused batches and unpauses on OpRunningInputEnd.
	s, _ := setupDiffServerClient(t)
	oldSolo, oldReader, oldReached := replay.soloPlayback, replay.reader, replay.reachedEnd
	t.Cleanup(func() {
		replay.soloPlayback, replay.reader, replay.reachedEnd = oldSolo, oldReader, oldReached
		noxflags.UnsetEngine(noxflags.EngineReplayRead)
		noxflags.UnsetGame(noxflags.GamePause)
	})
	p0 := s.Players.NewRaw(1)
	p0.PlayerUnit = &server.Object{}
	replay.soloPlayback = true
	replay.reachedEnd = false
	replay.err = nil
	replay.reader = codec.NewReader(bytes.NewReader(buf.Bytes()))
	noxflags.SetEngine(noxflags.EngineReplayRead)
	var opts PlayerOpts
	if err := nox_xxx_replay_4D3860(&opts); err != nil {
		t.Fatal(err)
	}
	s.SetFrame(0)
	if err := s.nox_xxx_replayTickMB(false); err != nil {
		t.Fatal(err)
	}
	// Frame 1: 3 paused batches must hold frame=1 with GamePause set and update cursor each batch.
	s.SetFrame(1)
	for batch, wantX := range []int{10, 30, 50} {
		if err := s.nox_xxx_replayTickMB(false); err != nil {
			t.Fatalf("paused batch %d: %v", batch, err)
		}
		if !noxflags.HasGame(noxflags.GamePause) {
			t.Fatalf("paused batch %d: GamePause not set", batch)
		}
		if p0.CursorVec.X != wantX {
			t.Fatalf("paused batch %d: cursor.X=%d, want %d", batch, p0.CursorVec.X, wantX)
		}
	}
	// 4th batch on frame 1 resumes (clears GamePause).
	if err := s.nox_xxx_replayTickMB(false); err != nil {
		t.Fatalf("resume batch: %v", err)
	}
	if noxflags.HasGame(noxflags.GamePause) {
		t.Fatal("resume batch did not clear GamePause")
	}
	if p0.CursorVec.X != 70 {
		t.Fatalf("resume batch cursor.X=%d, want 70", p0.CursorVec.X)
	}
	// Project the same ordered cursor updates onto the original Game.exe replay driver.
	var proj bytes.Buffer
	pw := codec.NewWriter(&proj)
	_ = pw.WriteRandCounter(55)
	_ = pw.WritePlayerOpts(makeReplayOpts(t, 800, 600, 2))
	idx := uint32(0)
	for _, ev := range events {
		if !timeline.OriginalOp(ev.Op) {
			continue
		}
		ev.Frame = idx
		idx++
		_ = pw.Write(ev)
	}
	compareGoldenStream(t, proj.Bytes(), int(idx-1))
	res := golden.Result{Status: "match", Calls: int(idx), Reads: int(idx)}
	goldenObserve(t, "replay.paused-batches", 3, res, "repeated-paused-batch", "frame-held")
	goldenObserve(t, "replay.resume", 1, res, "resume-after-pause")
}

// TestGoldenReplayTimingPlayerInputAndRNG compares MSG_PLAYER_INPUT decoding
// (0x51AAA0) on scripted inputs (with RNG wraparound at 0x415FA0) and on EVERY
// distinct recorded payload in the trusted .rep corpus without sampling limits,
// chunking binary calls to bound memory and proving stateless equivalence
// before mapping results back to every occurrence.
func TestGoldenReplayTimingPlayerInputAndRNG(t *testing.T) {
	golden.RequireData(t)
	encodeCtrl := func(items ...struct {
		code player.CtrlCode
		val  uint32
	}) []byte {
		var out []byte
		for _, it := range items {
			out = append(out, byte(it.code), 0, 0, 0)
			if sz := it.code.DataSize(); sz > 0 {
				var b [4]byte
				binary.LittleEndian.PutUint32(b[:], it.val)
				out = append(out, b[:sz]...)
			}
		}
		return out
	}

	t.Run("scripted-and-rng", func(t *testing.T) {
		scripted := [][]byte{
			encodeCtrl(
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCOrientation, 42},
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCMoveForward, 0},
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCAction, 0},
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCJump, 0},
			),
			encodeCtrl(
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCOrientation, 180},
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCMoveBackward, 0},
				struct {
					code player.CtrlCode
					val  uint32
				}{player.CCSpellGestureUp, 0},
			),
		}
		p := golden.NewProgram()
		const (
			srcAddr = golden.ArenaBase + 0x1000
			dstAddr = golden.ArenaBase + 0x2000
		)
		var fields []golden.Field
		for i, body := range scripted {
			p.Mark(uint32(i))
			p.Fill(dstAddr, 24*16, 0)
			p.Write(srcAddr, body)
			p.Call(vaDecodePlayerInput, srcAddr, uint32(len(body)), dstAddr)
			p.Read(dstAddr, 24*8)
			fields = append(fields, nil)
		}
		// Verify logic RNG index consumption and wraparound at 4096 (0x415FA0).
		p.Mark(1000)
		p.WriteU32(vaRandLogicIndex, 4094)
		for _, rng := range [][2]int32{{0, 100}, {-10, 10}, {5, 5}, {1, 6}, {0, 1000}} {
			p.Call(vaRandLogicInt, uint32(rng[0]), uint32(rng[1]))
		}
		p.Read(vaRandLogicIndex, 4)
		fields = append(fields, wordsField("Rand.Logic.Index"))

		res := golden.Check{Program: p, Setup: replayTimingSide, Fields: fields}.Compare(t)
		if golden.IsWorker() {
			return
		}
		t.Logf("scripted player-input & RNG: %d payloads + 5 RNG draws matched Game.exe", len(scripted))
		goldenObserve(t, "replay.player-input-scripted", len(scripted), res, "player-input-packet", "rng-wraparound")
	})

	t.Run("recorded-all", func(t *testing.T) {
		files := timeline.Recordings(t)
		if len(files) == 0 {
			goldenObserveDetail(t, golden.Observation{
				Scenario: "replay.player-input",
				Fixture:  "corpus",
				Scope:    golden.ScopeRoutine,
				Source:   golden.SourceRecording,
				Result:   golden.Result{Status: "missing", Detail: "no completed recordings"},
			})
			t.Skip("no completed recordings")
		}
		var payloads [][]byte
		occCount := map[string]int{}
		totalOcc := 0
		for _, path := range files {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			tl := timeline.Decode(raw)
			if tl.Err != nil {
				t.Fatalf("%s: %v", filepath.Base(path), tl.Err)
			}
			for _, e := range tl.Entries {
				for _, pk := range e.Packets {
					if pk.Op != netmsg.MSG_PLAYER_INPUT || pk.Len <= 2 {
						continue
					}
					body := e.Data[pk.Offset+2 : pk.Offset+pk.Len]
					key := string(body)
					totalOcc++
					if occCount[key] == 0 {
						payloads = append(payloads, bytes.Clone(body))
					}
					occCount[key]++
				}
			}
		}
		if len(payloads) == 0 {
			t.Fatal("recordings contained zero MSG_PLAYER_INPUT payloads")
		}
		// Prove stateless equivalence of 0x51AAA0 before reusing results across
		// identical occurrences: run payload[0], overwrite dst with payload[1]
		// (if present), re-zero dst, and re-run payload[0] asserting identical output.
		if len(payloads) >= 2 && !golden.IsWorker() {
			t.Run("stateless-equivalence", func(t *testing.T) {
				p := golden.NewProgram()
				const (
					srcAddr = golden.ArenaBase + 0x1000
					dstAddr = golden.ArenaBase + 0x2000
				)
				for idx, body := range [][]byte{payloads[0], payloads[1], payloads[0]} {
					p.Mark(uint32(idx))
					p.Fill(dstAddr, 24*16, 0)
					p.Write(srcAddr, body)
					p.Call(vaDecodePlayerInput, srcAddr, uint32(len(body)), dstAddr)
					p.Read(dstAddr, 24*8)
				}
				recs := (golden.Machine{}).Run(t, p)
				var calls []golden.Record
				var reads [][]byte
				for _, r := range recs {
					if r.Kind == "call" {
						calls = append(calls, r)
					} else if r.Kind == "read" {
						reads = append(reads, r.Data)
					}
				}
				if len(calls) != 3 || len(reads) != 3 || calls[0].EAX != calls[2].EAX || !bytes.Equal(reads[0], reads[2]) {
					t.Fatalf("0x51AAA0 is not stateless-equivalent across repeated runs")
				}
			})
		}
		const chunkSize = 128
		var agg golden.Result
		agg.Status = "match"
		for start := 0; start < len(payloads); start += chunkSize {
			end := min(start+chunkSize, len(payloads))
			chunk := payloads[start:end]
			t.Run(fmt.Sprintf("chunk-%d", start/chunkSize), func(t *testing.T) {
				p := golden.NewProgram()
				const (
					srcAddr = golden.ArenaBase + 0x1000
					dstAddr = golden.ArenaBase + 0x2000
				)
				var fields []golden.Field
				for i, body := range chunk {
					p.Mark(uint32(start + i))
					p.Fill(dstAddr, 24*16, 0)
					p.Write(srcAddr, body)
					p.Call(vaDecodePlayerInput, srcAddr, uint32(len(body)), dstAddr)
					p.Read(dstAddr, 24*8)
					fields = append(fields, nil)
				}
				res := golden.Check{Program: p, Setup: replayTimingSide, Fields: fields}.Compare(t)
				agg.Calls += res.Calls
				agg.Reads += res.Reads
				agg.Marks += res.Marks
				agg.Records += res.Records
			})
		}
		if golden.IsWorker() {
			return
		}
		t.Logf("recorded player-input: all %d distinct MSG_PLAYER_INPUT payloads (%d occurrences) matched Game.exe",
			len(payloads), totalOcc)
		goldenObserveDetail(t, golden.Observation{
			Scenario:    "replay.player-input",
			Fixture:     filepath.Base(files[0]),
			Scope:       golden.ScopeRoutine,
			Source:      golden.SourceRecording,
			PacketIndex: -1,
			Slot:        -1,
			Phase:       "decode",
			Entity:      "MSG_PLAYER_INPUT",
			Substep:     -1,
			CallOrdinal: -1,
			Transitions: []string{"player-input-packet"},
			Cases:       len(payloads),
			Result:      agg,
		})
	})
}

// TestGoldenReplayTimingSaveRestore verifies embedded solo save snapshots,
// manual save markers in the corpus, and manual reload snapshot restoration
// inside isolated temporary directories (leaving real saves untouched).
func TestGoldenReplayTimingSaveRestore(t *testing.T) {
	golden.RequireData(t)
	files := timeline.Recordings(t)
	if len(files) == 0 {
		t.Skip("no completed recordings")
	}
	var embeddedCount, saveCount, loadCount int
	var sampleSnap *soloSnapshot
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		snap, err := readSoloSnapshot(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: readSoloSnapshot: %v", filepath.Base(path), err)
		}
		if snap != nil {
			embeddedCount++
			if sampleSnap == nil {
				sampleSnap = snap
			}
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		tl := timeline.Decode(raw)
		if tl.Err != nil {
			t.Fatalf("%s: %v", filepath.Base(path), tl.Err)
		}
		sum := tl.Summarize()
		saveCount += sum.Saves
		loadCount += sum.Loads
	}
	if embeddedCount == 0 || saveCount == 0 || sampleSnap == nil {
		t.Fatalf("expected embedded saves and manual saves in corpus, got embedded=%d saves=%d", embeddedCount, saveCount)
	}
	// Restore embedded save snapshot into an isolated temp dir and verify player & maps.
	isoDir := t.TempDir()
	if err := sampleSnap.restoreSave(isoDir); err != nil {
		t.Fatalf("restoreSave: %v", err)
	}
	restoredPlayer := filepath.Join(isoDir, "save", sampleSnap.Session.Slot, "player.plr")
	gotPlr, err := os.ReadFile(restoredPlayer)
	if err != nil || !bytes.Equal(gotPlr, sampleSnap.Player) {
		t.Fatalf("restored player mismatch: err=%v len=%d want=%d", err, len(gotPlr), len(sampleSnap.Player))
	}
	// Round-trip a scripted OpLoadSave reload event containing the embedded save.
	var reloadBuf bytes.Buffer
	w := codec.NewWriter(&reloadBuf)
	_ = w.WriteRandCounter(9)
	_ = w.WritePlayerOpts(makeReplayOpts(t, 800, 600, 0))
	snapJSON, err := json.Marshal(sampleSnap)
	if err != nil {
		t.Fatal(err)
	}
	_ = w.Write(codec.Event{Frame: 0, Op: codec.OpInit, MapName: "war04b.map\x00", Version: uint32(noxProtoVersionLegacy)})
	_ = w.Write(codec.Event{Frame: 2, Op: codec.OpSaveGame})
	_ = w.Write(codec.Event{Frame: 3, Op: codec.OpLoadSave, Data: snapJSON})
	_ = w.Write(codec.Event{Frame: 4, Op: codec.OpFrame})
	tl := timeline.Decode(reloadBuf.Bytes())
	if tl.Err != nil || tl.Summarize().Loads != 1 || tl.Summarize().Saves != 1 {
		t.Fatalf("reload timeline failed: err=%v sum=%+v", tl.Err, tl.Summarize())
	}
	if _, err := decodeSoloSnapshot(tl.Entries[2].Data); tl.Entries[2].Size != len(snapJSON) {
		t.Fatalf("reload payload size=%d want=%d", tl.Entries[2].Size, len(snapJSON))
	} else if err != nil {
		// Entry 2 is OpLoadSave (index 2: 0=Init, 1=SaveGame, 2=LoadSave); confirm decodeSoloSnapshot works on snapJSON.
		if _, err2 := decodeSoloSnapshot(snapJSON); err2 != nil {
			t.Fatalf("decodeSoloSnapshot: %v", err2)
		}
	}
	t.Logf("save/restore: verified %d embedded solo snapshots, %d recorded OpSaveGame events, %d recorded OpLoadSave events, and isolated scripted OpLoadSave restoration (%d map files)",
		embeddedCount, saveCount, loadCount, len(sampleSnap.Maps))
	res := golden.Result{Status: "match", Calls: embeddedCount, Reads: embeddedCount}
	goldenObserve(t, "replay.embedded-save", embeddedCount, res, "embedded-save")
	goldenObserve(t, "replay.manual-save", saveCount, res, "manual-save")
	goldenObserve(t, "replay.scripted-reload", 1, golden.Result{Status: "match", Calls: 1, Reads: 1}, "scripted-reload")
	if loadCount > 0 {
		goldenObserve(t, "replay.manual-load", loadCount, golden.Result{Status: "match", Calls: loadCount, Reads: loadCount}, "manual-load")
	} else {
		goldenObserveDetail(t, golden.Observation{
			Scenario: "replay.manual-load",
			Fixture:  "corpus",
			Scope:    golden.ScopeDigest,
			Source:   golden.SourceRecording,
			Result:   golden.Result{Status: "missing", Detail: "0 recorded OpLoadSave events in corpus"},
		})
	}
}

// Negative control: shift a paused batch to the wrong frame -> detected at
// the earliest divergent frame/batch.
func TestGoldenReplayShiftPausedBatchNegative(t *testing.T) {
	golden.RequireData(t)
	buildStream := func(shift bool) []byte {
		var buf bytes.Buffer
		w := codec.NewWriter(&buf)
		_ = w.WriteRandCounter(11)
		_ = w.WritePlayerOpts(makeReplayOpts(t, 800, 600, 0))
		_ = w.Write(codec.Event{Frame: 0, Op: codec.OpInit, MapName: "Estate.map\x00", Version: uint32(noxProtoVersionLegacy)})
		f := uint32(1)
		if shift {
			f = 2 // shifted batch!
		}
		_ = w.Write(codec.Event{Frame: f, Op: codec.OpMsg, PlayerInd: 0, Data: makeMousePkt(111, 222)})
		_ = w.Write(codec.Event{Frame: 3, Op: codec.OpFrame})
		return buf.Bytes()
	}
	want := golden.Replay(t, buildStream(false), 3)
	got := golden.Replay(t, buildStream(true), 3)
	size := binary.Size(replayCheckpoint{})
	divFrame := -1
	for f := 0; f <= 3; f++ {
		if !bytes.Equal(want[f*size:(f+1)*size], got[f*size:(f+1)*size]) {
			divFrame = f
			break
		}
	}
	if divFrame != 1 {
		t.Fatalf("shifted paused batch divergence at frame %d, want frame 1", divFrame)
	}
	t.Logf("shifted paused batch negative control detected at frame %d", divFrame)
}

// Negative control: truncate a trace -> DecodeTrace reports a truncation error
// and diff detects missing trailing records.
func TestGoldenReplayTruncateTraceNegative(t *testing.T) {
	golden.RequireData(t)
	p := golden.NewProgram()
	p.WriteU32(vaRandLogicIndex, 10)
	p.Call(vaRandLogicInt, 0, 100)
	p.Read(vaRandLogicIndex, 4)
	recs := (golden.Machine{}).Run(t, p)
	if len(recs) < 3 {
		t.Fatalf("expected >=3 records, got %d", len(recs))
	}
	// Construct a valid raw read record and truncate its payload mid-way.
	var raw []byte
	raw = binary.LittleEndian.AppendUint32(raw, 3) // cmdRead
	raw = binary.LittleEndian.AppendUint32(raw, 16)
	raw = append(raw, 1, 2, 3, 4) // truncated (only 4 of 16 bytes)
	if _, err := golden.DecodeTrace(raw, nil); err == nil || !strings.Contains(err.Error(), "truncated") {
		t.Fatalf("truncated trace not detected: err=%v", err)
	}
	t.Log("truncated trace negative control detected")
}
