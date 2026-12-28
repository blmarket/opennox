package opennox

import (
	"context"
	"errors"
	"io"
	"os"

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
		writer  *replaycodec.Writer
		wcloser io.Closer
		reader  *replaycodec.Reader
		rcloser io.Closer
		err     error
	}
)

func (s *Server) nox_xxx_replayStartSave_4D3370(name string) error {
	replayLog.Printf("writing replay to: %q", name)
	f, err := os.Create(name)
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
	replay.err = nil
	replay.reader = replaycodec.NewReader(f)
	replay.rcloser = f
	*memmap.PtrUint32(0x5D4594, 1548728) = 0
	*memmap.PtrUint8(0x5D4594, 1548724) = 0
	noxflags.SetEngine(noxflags.EngineReplayRead)
	pl := s.Players.ByID(255)
	s.PlayerGoObserver(pl, false, true)
	return nil
}

func (s *Server) nox_xxx_replayStopSave_4D33B0() {
	if replay.wcloser != nil {
		replayLog.Println("recording stopped")
		replay.wcloser.Close()
		replay.wcloser = nil
	}
	replay.writer = nil
	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
}

func nox_xxx_replaySaveConsole(cmd string) {
	if replay.writer == nil || len(cmd) == 0 {
		return
	}
	// TODO: vanilla was writing UTF-16 here
	//       since we are not aware of any replays, we will write UTF-8
	//       we could revisit this by writing a different opcode
	_ = replay.writer.Write(replaycodec.Event{
		Frame:   noxServer.Frame(),
		Op:      replaycodec.OpConsole,
		Command: cmd,
	})
}

func (s *Server) nox_xxx_replayWriteMSgMB(pl *server.Player, data []byte) {
	if replay.writer == nil {
		return
	}
	_ = replay.writer.Write(replaycodec.Event{
		Frame:     s.Frame(),
		Op:        replaycodec.OpMsg,
		PlayerInd: byte(pl.Index()),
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
		data, err := pi.MarshalBinary()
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
			Frame:   s.Frame(),
			Op:      replaycodec.OpInit,
			MapName: s.nox_server_currentMapGetFilename_409B30(),
			Version: uint32(NOX_CLIENT_VERS_CODE),
		})
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) && replay.reader != nil {
		return s.nox_xxx_replayTickMB_4D3580_net_playback(false)
	}
	return nil
}

func nox_xxx_replayWriteFrame_4D39B0() {
	if noxflags.HasEngine(noxflags.EngineReplayWrite) && replay.writer != nil {
		_ = replay.writer.Write(replaycodec.Event{
			Frame: noxServer.Frame(),
			Op:    replaycodec.OpFrame,
		})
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
			s.nox_xxx_replayStopReadMB_4D3530()
			nox_game_exit_xxx2()
			return nil
		} else if err != nil {
			return err
		}
		if s.Frame() == hdr.Frame {
			return nil
		}
		switch hdr.Op {
		case replaycodec.OpMsg, replaycodec.OpInit, replaycodec.OpFrame:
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
		switch ev.Op {
		case replaycodec.OpMsg:
			s.onPacket(ntype.PlayerInd(ev.PlayerInd), ev.Data)
		case replaycodec.OpInit:
			s.nox_xxx_gameSetMapPath_409D70(ev.MapName)
			if (ev.Version & 0xFF0000) != 0x10000 {
				nox_game_exit_xxx2()
				return errors.New("replay playback error")
			}
		case replaycodec.OpConsole:
			// TODO: reading as UTF-8 instead of UTF-16
			execConsoleCmd(ctx, ev.Command)
		case replaycodec.OpFrame:
			nox_game_exit_xxx2()
		}
	}
}

func (s *Server) nox_xxx_replayTickMB_4D3580_net_playback(a1 bool) error {
	if err := s.nox_xxx_replayTickMB(a1); err != nil {
		replayLog.Println(err)
		s.nox_xxx_replayStopReadMB_4D3530()
		nox_game_exit_xxx2()
		return err
	}
	return nil
}
