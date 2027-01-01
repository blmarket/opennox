package opennox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client/audio/music"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	replaycodec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type failWriter struct {
	limit int
	wrote int
	err   error
}

func (w *failWriter) Write(p []byte) (int, error) {
	if w.wrote+len(p) > w.limit {
		return 0, w.err
	}
	w.wrote += len(p)
	return len(p), nil
}

func TestDifferentialReplay(t *testing.T) {
	s, _ := setupDiffServerClient(t)
	s.Players.ResetAll()
	t.Cleanup(func() {
		s.nox_xxx_replayStopSave_4D33B0()
		s.nox_xxx_replayStopReadMB_4D3530()
		replay.err = nil
		s.Players.ResetAll()
	})

	// Error opening non-existent dir for save / non-existent file for read.
	if err := s.nox_xxx_replayStartSave_4D3370(filepath.Join(t.TempDir(), "no-dir", "out.rep")); err == nil {
		t.Fatal("expected save open error")
	}
	if err := s.nox_xxx_replayFileOpen_4D34C0(filepath.Join(t.TempDir(), "missing.rep")); err == nil {
		t.Fatal("expected read open error")
	}
	// replay.err != nil short-circuits nox_xxx_replayTickMB.
	if err := s.nox_xxx_replayTickMB_4D3580_net_playback(false); err == nil {
		t.Fatal("expected replay.err to propagate")
	}
	replay.err = nil

	// No-op paths when writer/reader are nil or flags unset.
	nox_xxx_replaySaveConsole("ignored")
	pl := s.Players.NewRaw(255)
	pl.Active = 1
	s.nox_xxx_replayWriteMSgMB(pl, []byte{1, 2})
	if err := nox_xxx_replay_4D3860(&PlayerOpts{}); err != nil {
		t.Fatalf("noop replay_4D3860: %v", err)
	}
	if err := s.nox_xxx_replayStartReadingOrSaving_4D38D0(); err != nil {
		t.Fatalf("noop StartReadingOrSaving: %v", err)
	}
	nox_xxx_replayWriteFrame_4D39B0()

	// Record a full replay file with RandCounter, PlayerOpts, OpInit, OpConsole, OpMsg, OpFrame.
	repPath := filepath.Join(t.TempDir(), "test.rep")
	if err := s.nox_xxx_replayStartSave_4D3370(repPath); err != nil {
		t.Fatalf("replayStartSave: %v", err)
	}
	s.Rand.Logic.Reset(12345)
	origOpts := &PlayerOpts{
		Screen: image.Pt(800, 600),
		Serial: "TESTSERIAL",
	}
	if err := nox_xxx_replay_4D3860(origOpts); err != nil {
		t.Fatalf("write PlayerOpts: %v", err)
	}
	s.SetFrame(1)
	if err := s.nox_xxx_replayStartReadingOrSaving_4D38D0(); err != nil {
		t.Fatalf("write OpInit: %v", err)
	}
	s.SetFrame(2)
	nox_xxx_replaySaveConsole("") // empty command is no-op
	nox_xxx_replaySaveConsole(" ")
	s.SetFrame(3)
	s.nox_xxx_replayWriteMSgMB(pl, []byte{byte(netmsg.MSG_MOUSE), 123, 0, 200, 1})
	s.SetFrame(4)
	nox_xxx_replayWriteFrame_4D39B0()
	s.nox_xxx_replayStopSave_4D33B0()

	// The original map setter expects a terminated string in the recording.
	raw, err := os.ReadFile(repPath)
	if err != nil {
		t.Fatal(err)
	}
	rd := replaycodec.NewReader(bytes.NewReader(raw))
	if _, err := rd.ReadRandCounter(); err != nil {
		t.Fatal(err)
	}
	if _, err := rd.ReadPlayerOpts(); err != nil {
		t.Fatal(err)
	}
	initEvent, err := rd.Next()
	if err != nil || initEvent.Op != replaycodec.OpInit || initEvent.MapName != s.nox_server_currentMapGetFilename_409B30()+"\x00" {
		t.Fatalf("recorded map init: %+v, err %v", initEvent, err)
	}

	// Open and play back the recorded replay file.
	if err := s.nox_xxx_replayFileOpen_4D34C0(repPath); err != nil {
		t.Fatalf("replayFileOpen: %v", err)
	}
	s.Rand.Logic.Reset(0)
	var readOpts PlayerOpts
	if err := nox_xxx_replay_4D3860(&readOpts); err != nil {
		t.Fatalf("read PlayerOpts: %v", err)
	}
	if readOpts.Screen != (image.Point{800, 600}) || readOpts.Serial != "TESTSERIAL" {
		t.Fatalf("PlayerOpts mismatch: %+v", readOpts)
	}

	pl.PlayerUnit = &server.Object{}
	// The next event must remain pending until both frame and phase match.
	s.SetFrame(0)
	if err := s.nox_xxx_replayStartReadingOrSaving_4D38D0(); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		frame   uint32
		console bool
		next    uint32
	}{
		{1, true, 1}, {1, false, 2},
		{2, false, 2}, {2, true, 3},
		{3, false, 4}, {4, false, 0},
	} {
		s.SetFrame(step.frame)
		if err := s.nox_xxx_replayTickMB(step.console); err != nil {
			t.Fatalf("frame %d: %v", step.frame, err)
		}
		if step.frame == 3 {
			if pl.CursorVec != image.Pt(123, 456) || pl.Frame3596 != 3 {
				t.Fatalf("replayed mouse: cursor %v, frame %d", pl.CursorVec, pl.Frame3596)
			}
			pl.PlayerUnit = nil
		}
		if step.next == 0 {
			if replay.reader != nil {
				t.Fatal("playback did not stop at EOF")
			}
			break
		}
		if replay.reader == nil {
			t.Fatalf("playback ended early at frame %d", step.frame)
		}
		hdr, err := replay.reader.PeekHeader()
		if err != nil || hdr.Frame != step.next {
			t.Fatalf("frame %d: pending header %+v, err %v, want frame %d", step.frame, hdr, err, step.next)
		}
	}

	// Error paths in nox_xxx_replay_4D3860:
	// 1) WriteRandCounter failure.
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	replay.writer = replaycodec.NewWriter(&failWriter{limit: 0, err: errors.New("write rand fail")})
	if err := nox_xxx_replay_4D3860(origOpts); err == nil {
		t.Fatal("expected WriteRandCounter error")
	}
	replay.writer = nil
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)

	// 2) ReadRandCounter failure (empty reader).
	noxflags.SetEngine(noxflags.EngineReplayRead)
	replay.reader = replaycodec.NewReader(bytes.NewReader(nil))
	if err := nox_xxx_replay_4D3860(&readOpts); err == nil {
		t.Fatal("expected ReadRandCounter error")
	}

	// 3) ReadPlayerOpts failure (only 4 bytes for rand counter, missing PlayerOpts).
	replay.reader = replaycodec.NewReader(bytes.NewReader([]byte{1, 0, 0, 0}))
	if err := nox_xxx_replay_4D3860(&readOpts); err == nil {
		t.Fatal("expected ReadPlayerOpts error")
	}

	// Error paths in nox_xxx_replayTickMB:
	// 1) PeekHeader non-EOF error (truncated 2-byte header -> io.ErrUnexpectedEOF).
	replay.reader = replaycodec.NewReader(bytes.NewReader([]byte{1, 2}))
	if err := s.nox_xxx_replayTickMB_4D3580_net_playback(false); err == nil {
		t.Fatal("expected PeekHeader error")
	}

	// 2) Next() error after valid PeekHeader (OpInit header with truncated map name body).
	var truncInit bytes.Buffer
	_ = binary.Write(&truncInit, binary.LittleEndian, uint32(1)) // frame
	truncInit.WriteByte(byte(replaycodec.OpInit))                // op
	// Missing body -> PeekHeader succeeds, Next() returns EOF/UnexpectedEOF!
	noxflags.SetEngine(noxflags.EngineReplayRead)
	replay.reader = replaycodec.NewReader(bytes.NewReader(truncInit.Bytes()))
	s.SetFrame(1)
	if err := s.nox_xxx_replayTickMB_4D3580_net_playback(false); err == nil {
		t.Fatal("expected Next() error on truncated OpInit")
	}

	// 3) Bad version in OpInit -> "replay playback error".
	var badVers bytes.Buffer
	bw := replaycodec.NewWriter(&badVers)
	if err := bw.Write(replaycodec.Event{
		Frame:   1,
		Op:      replaycodec.OpInit,
		MapName: "estate.map",
		Version: 0x00FF0000, // (Version & 0xFF0000) != 0x10000
	}); err != nil {
		t.Fatalf("write bad version event: %v", err)
	}
	noxflags.SetEngine(noxflags.EngineReplayRead)
	replay.reader = replaycodec.NewReader(bytes.NewReader(badVers.Bytes()))
	s.SetFrame(1)
	if err := s.nox_xxx_replayTickMB_4D3580_net_playback(false); err == nil {
		t.Fatal("expected replay playback error on bad version")
	}
	_ = io.EOF
	_ = unsafe.Pointer(nil)
}

func TestDifferentialLegal(t *testing.T) {
	_, c := setupDiffServerClient(t)
	origIsDev := legalIsDev
	origIsLatest := legalIsLatest
	origLatest := legalLatest
	origWin := nox_win_legalBg_1522892
	origTimer := nox_win_legalBg_timer
	origMusic := legacy.MusicModule
	legacy.MusicModule = &music.Module{}
	t.Cleanup(func() {
		legalIsDev = origIsDev
		legalIsLatest = origIsLatest
		legalLatest = origLatest
		nox_win_legalBg_1522892 = origWin
		nox_win_legalBg_timer = origTimer
		legacy.MusicModule = origMusic
		if c.GUI != nil {
			c.GUI.DestroyAll()
		}
	})

	dataDir := diffDataPath(t)
	datapath.SetData(dataDir)
	t.Chdir(dataDir)
	c.r.SetData(&noxrender.RenderData{})
	c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	if err := c.r.Fonts.Load(0); err != nil {
		t.Fatalf("load fonts: %v", err)
	}

	// Test all 3 branches of nox_client_onShowLegal and non-dev/non-latest banner in nox_game_showLegal_4CC4E0.
	legalIsDev = func() bool { return false }
	legalIsLatest = func() bool { return false }
	legalLatest = func() string { return "v9.9.9" }
	noxflags.SetGame(noxflags.GameFlag26)
	nox_game_showLegal_4CC4E0()
	if nox_win_legalBg_1522892 == nil {
		t.Fatal("expected legal window")
	}
	if got := nox_win_legalBg_1522892.ChildByID(9999).DrawData().TextColor(); got != noxcolor.RGB5551Color(0, 242, 0) {
		t.Fatalf("outdated release color = %v, want green", got)
	}

	// Dev build -> red text color.
	legalIsDev = func() bool { return true }
	nox_client_onShowLegal(nox_win_legalBg_1522892)
	if got := nox_win_legalBg_1522892.ChildByID(9999).DrawData().TextColor(); got != noxcolor.RGB5551Color(255, 0, 0) {
		t.Fatalf("dev color = %v, want red", got)
	}

	// Latest release -> yellow text color.
	legalIsDev = func() bool { return false }
	legalIsLatest = func() bool { return true }
	nox_client_onShowLegal(nox_win_legalBg_1522892)
	if got := nox_win_legalBg_1522892.ChildByID(9999).DrawData().TextColor(); got != noxcolor.RGB5551Color(242, 218, 0) {
		t.Fatalf("latest color = %v, want yellow", got)
	}

	// nox_xxx_windowMainBGProc_4CC6A0: timer > 270 early return.
	nox_win_legalBg_timer = 280
	if resp := nox_xxx_windowMainBGProc_4CC6A0(nox_win_legalBg_1522892, gui.WindowKeyPress{}); resp == nil {
		t.Fatal("expected RawEventResp(1) when timer > 270")
	}

	// nox_xxx_windowMainBGProc_4CC6A0: timer <= 270 default event -> nil, WindowEvent0x4007 with non-9901 -> RawEventResp(1).
	nox_win_legalBg_timer = 100
	if resp := nox_xxx_windowMainBGProc_4CC6A0(nox_win_legalBg_1522892, gui.WindowKeyPress{}); resp != nil {
		t.Fatal("expected nil for default event")
	}
	otherChild := nox_win_legalBg_1522892.ChildByID(9999)
	if resp := nox_xxx_windowMainBGProc_4CC6A0(nox_win_legalBg_1522892, &WindowEvent0x4007{Win: otherChild}); resp == nil {
		t.Fatal("expected RawEventResp(1) for non-9901 WindowEvent0x4007")
	}

	// sub_4CC660: timer > 270 returns RawEventResp(1).
	nox_win_legalBg_timer = 280
	if resp := sub_4CC660(nox_win_legalBg_1522892, gui.WindowKeyPress{Pressed: true}); resp == nil {
		t.Fatal("expected RawEventResp(1) when timer > 270")
	}
	// sub_4CC660: timer <= 270, non-key event -> nil.
	nox_win_legalBg_timer = 100
	if resp := sub_4CC660(nox_win_legalBg_1522892, &WindowEvent0x4007{Win: otherChild}); resp != nil {
		t.Fatal("expected nil for non-key event")
	}
	// sub_4CC660: timer <= 270, key released -> RawEventResp(1) without destroying.
	if resp := sub_4CC660(nox_win_legalBg_1522892, gui.WindowKeyPress{Pressed: false}); resp == nil {
		t.Fatal("expected RawEventResp(1) for key release")
	}

	// sub_4CC6F0: timer < 270 shows child 9910; timer == 0 decrements to -1, destroys legal window and shows main menu.
	nox_win_legalBg_timer = 200
	sub_4CC6F0(nox_win_legalBg_1522892, nil)
	nox_win_legalBg_timer = 0
	sub_4CC6F0(nox_win_legalBg_1522892, nil)
	if nox_win_legalBg_1522892 != nil {
		t.Fatal("expected legal window to be cleared when timer < 0")
	}

	// Re-open legal window and test WindowEvent0x4007{ID=9901} destroy + sub_4CC660 key pressed destroy.
	noxflags.UnsetGame(noxflags.GameFlag26)
	nox_game_showLegal_4CC4E0()
	nox_win_legalBg_timer = 100
	child9901 := nox_win_legalBg_1522892.ChildByID(9901)
	nox_xxx_windowMainBGProc_4CC6A0(nox_win_legalBg_1522892, &WindowEvent0x4007{Win: child9901})

	nox_game_showLegal_4CC4E0()
	nox_win_legalBg_timer = 100
	sub_4CC660(nox_win_legalBg_1522892, gui.WindowKeyPress{Pressed: true})
	_ = server.HostPlayerIndex
}
