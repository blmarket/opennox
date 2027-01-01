package opennox

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	codec "github.com/opennox/opennox/v1/internal/replay"
)

// Solo recordings prepend the original save to the ordinary replay stream.
// The existing multiplayer preamble starts with a small RNG counter.
const soloMagic = "NOXSOLO1"
const maxSoloSnapshot = codec.MaxSnapshotSize

type soloSnapshot struct {
	Session soloSession
	Player  []byte
	Maps    map[string][]byte
}

func writeSoloSnapshot(w io.Writer, session soloSession) error {
	data, err := encodeSoloSnapshot(session)
	if err != nil {
		return err
	}
	if _, err = io.WriteString(w, soloMagic); err != nil {
		return err
	}
	if err = binary.Write(w, binary.LittleEndian, uint32(len(data))); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func encodeSoloSnapshot(session soloSession) ([]byte, error) {
	if err := session.validate(); err != nil {
		return nil, err
	}
	playerPath := ifs.Normalize(session.path())
	player, err := os.ReadFile(playerPath)
	if err != nil {
		return nil, err
	}
	snap := soloSnapshot{Session: session, Player: player, Maps: make(map[string][]byte)}
	if session.Slot != "" {
		root := filepath.Dir(playerPath)
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".map") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			snap.Maps[filepath.ToSlash(rel)] = data
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	data, err := json.Marshal(snap)
	if err != nil {
		return nil, err
	}
	if len(data) > maxSoloSnapshot {
		return nil, fmt.Errorf("solo snapshot too large: %d", len(data))
	}
	return data, nil
}

func readSoloSnapshot(f *os.File) (*soloSnapshot, error) {
	var magic [len(soloMagic)]byte
	if _, err := f.ReadAt(magic[:], 0); err != nil && err != io.EOF {
		return nil, err
	}
	if string(magic[:]) != soloMagic {
		return nil, nil
	}
	if _, err := f.Seek(int64(len(magic)), io.SeekStart); err != nil {
		return nil, err
	}
	var size uint32
	if err := binary.Read(f, binary.LittleEndian, &size); err != nil {
		return nil, err
	}
	if size == 0 || size > maxSoloSnapshot {
		return nil, fmt.Errorf("invalid solo snapshot size %d", size)
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(f, data); err != nil {
		return nil, err
	}
	return decodeSoloSnapshot(data)
}

func decodeSoloSnapshot(data []byte) (*soloSnapshot, error) {
	var snap soloSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, err
	}
	if err := snap.Session.validateName(); err != nil {
		return nil, err
	}
	if len(snap.Player) == 0 || (snap.Session.Character != "" && len(snap.Maps) != 0) {
		return nil, fmt.Errorf("invalid solo save contents")
	}
	return &snap, nil
}

// A private data directory also isolates WORKING, autosaves and character
// updates made by the game during playback. Never link the real save directory.
func (snap *soloSnapshot) restore(dataDir, dir string) error {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.EqualFold(name, recordingDir) || strings.EqualFold(name, common.SaveDir) || strings.EqualFold(filepath.Ext(name), ".rep") {
			continue
		}
		src, dst := filepath.Join(dataDir, name), filepath.Join(dir, name)
		if entry.IsDir() || strings.EqualFold(filepath.Ext(name), ".bag") {
			if err := os.Symlink(src, dst); err == nil {
				continue
			}
		}
		if entry.IsDir() {
			if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
				return err
			}
		} else if err := copyReplayAsset(src, dst); err != nil {
			return err
		}
	}
	return snap.restoreSave(dir)
}

func (snap *soloSnapshot) restoreSave(dir string) error {
	root := filepath.Join(dir, common.SaveDir)
	name := snap.Session.Character
	if snap.Session.Slot != "" {
		root = filepath.Join(root, snap.Session.Slot)
		name = common.PlayerFile
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, name), snap.Player, 0600); err != nil {
		return err
	}
	for rel, data := range snap.Maps {
		path, err := filepath.Localize(rel)
		if err != nil || !filepath.IsLocal(path) || !strings.EqualFold(filepath.Ext(path), ".map") {
			return fmt.Errorf("invalid saved map %q", rel)
		}
		path = filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			return err
		}
	}
	return nil
}

func copyReplayAsset(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}

func captureSoloStart() error {
	if replay.writer == nil {
		return nil
	}
	path := clientCurSave().Path()
	if path == "" {
		return nil
	}
	var start soloSession
	if noxflags.HasGame(noxflags.GameModeCoop) {
		start.Slot = filepath.Base(filepath.Dir(ifs.Normalize(path)))
		start.Fresh = strings.EqualFold(start.Slot, common.SaveTmp)
	} else if sub4D6F30() {
		start.Character = filepath.Base(ifs.Normalize(path))
		start.Fresh = clientCurSave().Field1276 != 0
	} else {
		return nil
	}

	f, ok := replay.wcloser.(*os.File)
	if !ok {
		return fmt.Errorf("solo recording needs an open replay file")
	}
	replayLog.Printf("saving initial state from %q", path)
	if err := writeSoloSnapshot(f, start); err != nil {
		return err
	}
	replay.soloRecording = true
	return nil
}

// Restore each reload in a fresh slot, so leftover maps from an earlier
// load cannot leak into WORKING. Playback uses a private data directory.
func restoreReplayLoad(data []byte) error {
	snap, err := decodeSoloSnapshot(data)
	if err != nil {
		return err
	}
	if snap.Session.Slot == "" || snap.Session.Fresh {
		return fmt.Errorf("expected a campaign save for reload")
	}
	dir, err := os.MkdirTemp(datapath.Save(), "reload-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	snap.Session.Slot = filepath.Base(dir)
	if err := snap.restoreSave(datapath.Data()); err != nil {
		return err
	}
	if !clientLoadCoopGame(snap.Session.Slot) {
		return fmt.Errorf("failed to reload campaign save")
	}
	return nil
}

func recordReplaySave() {
	if replay.soloRecording {
		recordEvent(codec.Event{Op: codec.OpSaveGame, Frame: noxServer.Frame()})
	}
}

func recordReplayLoad(name string) {
	data, err := encodeSoloSnapshot(soloSession{Slot: name})
	if err != nil {
		replay.err = fmt.Errorf("capture campaign reload: %w", err)
		replayLog.Println(replay.err)
		return
	}
	recordEvent(codec.Event{Op: codec.OpLoadSave, Frame: noxServer.Frame(), Data: data})
}
