package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/opennox/libs/datapath"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	codec "github.com/opennox/opennox/v1/internal/replay"
	"github.com/opennox/opennox/v1/server"
)

var autoRecordBuild bool

const recordingDir = "recordings"

func startAutoRecording() error {
	dir := filepath.Join(datapath.Data(), recordingDir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, time.Now().UTC().Format("20060102-150405-")+"*.rep.partial")
	if err != nil {
		return err
	}
	replayLog.Printf("auto-recording %q", f.Name())
	replay.pending = f.Name()
	replay.completed = false
	replay.hasCheckpoint = false
	replay.err = nil
	replay.writer = codec.NewWriter(f)
	replay.wcloser = f
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	return nil
}

func recordEvent(ev codec.Event) {
	if replay.err == nil {
		if err := replay.writer.Write(ev); err != nil {
			replay.err = err
			replayLog.Printf("recording failed: %v", err)
		}
	}
}

// Keep the state layout independent of native padding, pointers and wall time.
func (s *Server) replayDigest() [32]byte {
	var buf []byte
	add := func(v uint32) { buf = binary.LittleEndian.AppendUint32(buf, v) }
	add(s.Frame())
	add(uint32(s.Rand.Logic.Index()))
	if p := s.Players.ByInd(server.HostPlayerIndex); p != nil {
		add(uint32(p.CursorVec.X))
		add(uint32(p.CursorVec.Y))
		if u := p.PlayerUnit; u != nil {
			pos := u.Pos()
			add(math.Float32bits(pos.X))
			add(math.Float32bits(pos.Y))
			hp, maxHP := u.Health()
			mp, maxMP := u.Mana()
			add(uint32(hp))
			add(uint32(maxHP))
			add(uint32(mp))
			add(uint32(maxMP))
		}
	}
	return sha256.Sum256(append(buf, s.nox_server_currentMapGetFilename_409B30()...))
}

func (s *Server) checkReplayState() {
	if replay.soloRecording {
		recordEvent(codec.Event{Frame: s.Frame(), Op: codec.OpCheckpoint, Digest: s.replayDigest()})
		replay.hasCheckpoint = true
	} else if replay.soloPlayback && replay.reader != nil {
		// Older recordings have no checkpoints.
		h, err := replay.reader.PeekHeader()
		if err != nil || h.Op != codec.OpCheckpoint {
			return
		}
		ev, err := replay.reader.Next()
		if err == nil {
			got := s.replayDigest()
			if ev.Frame != s.Frame() || ev.Digest != got {
				err = fmt.Errorf("replay divergence at checkpoint %d: frame %d hash %x, expected frame %d hash %x", replay.checked, s.Frame(), got, ev.Frame, ev.Digest)
			}
		}
		if err != nil {
			replayLog.Println(err)
			replay.err = err
			nox_exit(1)
		}
		if replayTrace != nil {
			replayTrace.onCheckpoint(s, replay.checked, ev.Digest)
		}
		replay.checked++
	}
}

func recordQuestShutdown(frame uint32) {
	recordEvent(codec.Event{Frame: frame, Op: codec.OpQuestShutdown})
}

func consumeQuestShutdown(frame uint32) bool {
	if replay.reader == nil {
		return false
	}
	h, err := replay.reader.PeekHeader()
	if err != nil || h.Frame != frame || h.Op != codec.OpQuestShutdown {
		return false
	}
	_, err = replay.reader.Next()
	if err == nil && replayTrace != nil {
		replayTrace.onQuestShutdown(noxServer)
	}
	return err == nil
}
