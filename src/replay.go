package opennox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/log"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	replaycodec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var (
	replayLog = log.New("replay")
	replay    struct {
		writer        *replaycodec.Writer
		wcloser       io.Closer
		reader        *replaycodec.Reader
		rcloser       io.Closer
		err           error
		soloPlayback  bool
		soloRecording bool
		auto          bool
		pending       string
		completed     bool
		checked       int
		reachedEnd    bool
		hasCheckpoint bool
	}
)

func (s *Server) nox_xxx_replayStartSave_4D3370(name string) error {
	replayLog.Printf("writing replay to: %q", name)
	f, err := os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		replay.err = err
		return err
	}
	replay.err = nil
	replay.writer = replaycodec.NewWriter(f)
	replay.wcloser = f
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	return nil
}

func (s *Server) nox_xxx_replayFileOpen_4D34C0(name string) error {
	replayLog.Printf("replaying file: %q", name)
	f, err := os.Open(name)
	if err != nil {
		replay.err = err
		return err
	}
	s.startReplayReader(f)
	return nil
}

func (s *Server) startReplayReader(f *os.File) {
	replay.err = nil
	replay.checked = 0
	replay.reachedEnd = false
	replay.reader = replaycodec.NewReader(f)
	replay.rcloser = f
	*memmap.PtrUint32(0x5D4594, 1548728) = 0
	*memmap.PtrUint8(0x5D4594, 1548724) = 0
	noxflags.SetEngine(noxflags.EngineReplayRead)
	pl := s.Players.ByID(255)
	s.PlayerGoObserver(pl, false, true)
}

func (s *Server) nox_xxx_replayStopSave_4D33B0() {
	if replay.wcloser != nil {
		replayLog.Println("recording stopped")
		err := replay.wcloser.Close()
		if replay.pending != "" {
			if replay.completed && err == nil && replay.err == nil {
				final := strings.TrimSuffix(replay.pending, ".partial")
				if err = os.Rename(replay.pending, final); err == nil {
					replayLog.Printf("saved recording %q", final)
				}
			}
			if err != nil || !replay.completed || replay.err != nil {
				replayLog.Printf("incomplete recording %q: %v", replay.pending, errors.Join(err, replay.err))
			}
			replay.pending = ""
			replay.completed = false
		}
		replay.wcloser = nil
	}
	replay.writer = nil
	replay.soloRecording = false
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
}

func nox_xxx_replaySaveConsole(cmd string) {
	if replay.writer == nil || len(cmd) == 0 {
		return
	}
	// TODO: vanilla was writing UTF-16 here
	//       since we are not aware of any replays, we will write UTF-8
	//       we could revisit this by writing a different opcode
	recordEvent(replaycodec.Event{
		Frame:   noxServer.Frame(),
		Op:      replaycodec.OpConsole,
		Command: cmd,
	})
}

func (s *Server) nox_xxx_replayWriteMSgMB(pl *server.Player, data []byte) {
	s.recordPacket(pl.PlayerIndex(), data)
}

func (s *Server) recordPacket(ind ntype.PlayerInd, data []byte) {
	if replay.writer == nil {
		return
	}
	recordEvent(replaycodec.Event{
		Frame:     s.Frame(),
		Op:        replaycodec.OpMsg,
		PlayerInd: byte(ind),
		Data:      data,
	})
}

func (s *Server) nox_xxx_replayStopReadMB_4D3530() {
	if replay.rcloser != nil {
		replayLog.Println("replay stopped")
		replay.rcloser.Close()
		replay.rcloser = nil
	}
	replay.reader = nil
	noxflags.UnsetEngine(noxflags.EngineReplayRead)
	pl := s.Players.ByID(255)
	legacy.Nox_xxx_playerLeaveObserver_0_4E6AA0(pl)
}

func nox_xxx_replay_4D3860(pi *PlayerOpts) error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.writer != nil {
		opts := *pi
		if replay.pending != "" {
			// Auto-recordings are intended to become regression fixtures.
			opts.Serial = ""
		}
		data, err := opts.MarshalBinary()
		if err != nil {
			return err
		}
		if err := replay.writer.WriteRandCounter(noxServer.Rand.Logic.Index()); err != nil {
			return err
		}
		return replay.writer.WritePlayerOpts(data)
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.reader != nil {
		idx, err := replay.reader.ReadRandCounter()
		if err != nil {
			return err
		}
		noxServer.Rand.Logic.Reset(idx)
		data, err := replay.reader.ReadPlayerOpts()
		if err != nil {
			return err
		}
		return pi.UnmarshalBinary(data)
	}
	return nil
}

func (s *Server) nox_xxx_replayStartReadingOrSaving_4D38D0() error {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.writer != nil {
		return replay.writer.Write(replaycodec.Event{
			Frame: s.Frame(),
			Op:    replaycodec.OpInit,
			// The original replay writer includes the C string terminator.
			MapName: s.nox_server_currentMapGetFilename_409B30() + "\x00",
			Version: uint32(NOX_CLIENT_VERS_CODE),
		})
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.reader != nil {
		return s.nox_xxx_replayTickMB_4D3580_net_playback(false)
	}
	return nil
}

func (s *Server) finishReplayInput() {
	op := replaycodec.OpRunningInputEnd
	if noxflags.HasGame(noxflags.GamePause) {
		op = replaycodec.OpPausedInputEnd
	}
	if err := replay.writer.Write(replaycodec.Event{Frame: s.Frame(), Op: op}); err != nil {
		replayLog.Printf("cannot record input: %v", err)
		s.nox_xxx_replayStopSave_4D33B0()
	}
}

func nox_xxx_replayWriteFrame_4D39B0() {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.writer != nil {
		recordEvent(replaycodec.Event{
			Frame: noxServer.Frame(),
			Op:    replaycodec.OpFrame,
		})
		replay.completed = !replay.soloRecording || replay.hasCheckpoint
	}
}

func (s *Server) nox_xxx_replayTickMB(a1 bool) error {
	if err := replay.err; err != nil {
		return err
	}
	ctx := context.Background()
	for {
		hdr, err := replay.reader.PeekHeader()
		if errors.Is(err, io.EOF) {
			if replayTrace != nil {
				replayTrace.onEOF(s, a1)
			}
			replayLog.Printf("end of replay at frame %d", s.Frame())
			s.nox_xxx_replayStopReadMB_4D3530()
			nox_game_exit_xxx2()
			return nil
		} else if err != nil {
			return err
		}
		if replay.soloPlayback && hdr.Frame < s.Frame() {
			// The game can finish after the last input batch, before the
			// next frame. Never wait indefinitely on a past end marker.
			if hdr.Op != replaycodec.OpFrame {
				return fmt.Errorf("missed replay event %d at frame %d (now %d)", hdr.Op, hdr.Frame, s.Frame())
			}
		} else if s.Frame() != hdr.Frame {
			return nil
		}
		switch hdr.Op {
		case replaycodec.OpQuestShutdown:
			if !a1 || !replay.soloPlayback || !noxflags.HasGame(noxflags.GameModeQuest) {
				return fmt.Errorf("unexpected quest shutdown at frame %d", hdr.Frame)
			}
			return nil
		case replaycodec.OpCheckpoint:
			return nil
		case replaycodec.OpLoadSave:
			if !a1 || !replay.soloPlayback || !noxflags.HasGame(noxflags.GameModeCoop) {
				return fmt.Errorf("unexpected campaign reload at frame %d", hdr.Frame)
			}
		case replaycodec.OpSaveGame:
			if !a1 || !replay.soloPlayback || !noxflags.HasGame(noxflags.GameModeCoop) {
				return fmt.Errorf("unexpected campaign save at frame %d", hdr.Frame)
			}
		case replaycodec.OpMsg, replaycodec.OpInit, replaycodec.OpFrame, replaycodec.OpInputEnd, replaycodec.OpPausedInputEnd, replaycodec.OpRunningInputEnd:
			if a1 {
				return nil
			}
		case replaycodec.OpConsole:
			if !a1 {
				return nil
			}
		}
		ev, err := replay.reader.Next()
		if err != nil {
			return err
		}
		if replayTrace != nil {
			replayTrace.onOp(s, a1, ev)
		}
		switch ev.Op {
		case replaycodec.OpMsg:
			if replayTrace != nil {
				replayTrace.inMsg = true
			}
			s.onPacket(ntype.PlayerInd(ev.PlayerInd), ev.Data)
			if replayTrace != nil {
				replayTrace.inMsg = false
			}
		case replaycodec.OpInit:
			s.nox_xxx_gameSetMapPath_409D70(strings.TrimSuffix(ev.MapName, "\x00"))
			if (ev.Version&0xFF0000) != 0x10000 && !(replay.soloPlayback && ev.Version == uint32(noxProtoVersionHighRes)) {
				nox_game_exit_xxx2()
				return errors.New("replay playback error")
			}
			if replay.soloPlayback {
				// The map must be loaded before dispatching frame-one packets.
				return nil
			}
		case replaycodec.OpLoadSave:
			noxflags.UnsetGame(noxflags.GamePause)
			return restoreReplayLoad(ev.Data)
		case replaycodec.OpSaveGame:
			SaveCoop(common.SaveAuto)
		case replaycodec.OpPausedInputEnd, replaycodec.OpRunningInputEnd:
			if !replay.soloPlayback {
				return fmt.Errorf("unexpected solo input at frame %d", ev.Frame)
			}
			if ev.Op == replaycodec.OpPausedInputEnd {
				noxflags.SetGame(noxflags.GamePause)
			} else {
				noxflags.UnsetGame(noxflags.GamePause)
			}
			return nil
		case replaycodec.OpInputEnd:
			return nil
		case replaycodec.OpConsole:
			// TODO: reading as UTF-8 instead of UTF-16
			execConsoleCmd(ctx, ev.Command)
		case replaycodec.OpFrame:
			replay.reachedEnd = true
			nox_game_exit_xxx2()
		}
	}
}

func (s *Server) nox_xxx_replayTickMB_4D3580_net_playback(a1 bool) error {
	if err := s.nox_xxx_replayTickMB(a1); err != nil {
		replayLog.Println(err)
		if replay.soloPlayback {
			replay.err = err
		}
		s.nox_xxx_replayStopReadMB_4D3530()
		nox_game_exit_xxx2()
		return err
	}
	return nil
}
