// Package timeline decodes a recording into an ordered, lossless list of
// replay operations for differential tests. It never executes anything and
// needs no game assets. The original frame, player slot, packet order and
// input batch order are preserved. Several batches can share one frame.
package timeline

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	codec "github.com/opennox/opennox/v1/internal/replay"
)

// SoloMagic prefixes recordings that embed the starting save.
const SoloMagic = "NOXSOLO1"

// Session mirrors the starting session stored in a solo snapshot.
type Session struct {
	Slot      string
	Character string
	Fresh     bool `json:",omitempty"`
}

// Packet is one client message inside an OpMsg payload.
type Packet struct {
	Op     netmsg.Op
	Offset int // within the event payload
	Len    int
}

// Entry is one replay operation in stream order.
type Entry struct {
	Index int // position in the stream, starting at 0
	Frame uint32
	Op    codec.Op
	Slot  byte // OpMsg only
	// Batch counts completed input batches before this entry. Batches end
	// with OpInputEnd, OpPausedInputEnd or OpRunningInputEnd.
	Batch int
	// Checkpoint counts OpCheckpoint entries before this entry.
	Checkpoint int
	// MapGen counts map initializations and save loads before this entry.
	MapGen  int
	Paused  bool     // the batch ended by this entry paused the simulation
	MapName string   // OpInit
	Version uint32   // OpInit
	Command string   // OpConsole
	Digest  [32]byte // OpCheckpoint
	Size    int      // payload bytes for OpMsg, OpLoadSave and OpConsole
	Packets []Packet // OpMsg, in payload order
	// Unparsed holds bytes after the first packet the decoder rejected.
	Unparsed int
	// Data is kept for OpMsg payloads only.
	Data []byte
}

// Timeline is a decoded recording.
type Timeline struct {
	Solo         bool
	Session      Session
	SnapshotSize int
	RandCounter  int
	PlayerOpts   []byte
	Entries      []Entry
	// Ended reports the OpFrame end marker as the final entry.
	Ended bool
	// Err describes an undecodable tail. Entries before it remain valid.
	Err error
}

// Class returns the player class from the recorded options:
// 0 warrior, 1 wizard, 2 conjurer.
func (t *Timeline) Class() int {
	if len(t.PlayerOpts) <= 66 {
		return -1
	}
	return int(t.PlayerOpts[66])
}

var ErrNoEnd = errors.New("recording has no end marker")

// Decode reads a complete recording. A decoding error is returned in
// Timeline.Err together with every entry decoded before it, so tests can
// count undecodable tails instead of losing the prefix.
func Decode(data []byte) *Timeline {
	t := &Timeline{}
	r := bytes.NewReader(data)
	if bytes.HasPrefix(data, []byte(SoloMagic)) {
		t.Solo = true
		var size uint32
		if len(data) < len(SoloMagic)+4 {
			t.Err = fmt.Errorf("truncated solo header")
			return t
		}
		size = binary.LittleEndian.Uint32(data[len(SoloMagic):])
		start := len(SoloMagic) + 4
		if size == 0 || size > codec.MaxSnapshotSize || start+int(size) > len(data) {
			t.Err = fmt.Errorf("invalid solo snapshot size %d", size)
			return t
		}
		var snap struct{ Session Session }
		if err := json.Unmarshal(data[start:start+int(size)], &snap); err != nil {
			t.Err = fmt.Errorf("invalid solo snapshot: %w", err)
			return t
		}
		t.Session = snap.Session
		t.SnapshotSize = int(size)
		r.Seek(int64(start)+int64(size), io.SeekStart)
	}
	cr := codec.NewReader(r)
	var err error
	if t.RandCounter, err = cr.ReadRandCounter(); err != nil {
		t.Err = err
		return t
	}
	if t.PlayerOpts, err = cr.ReadPlayerOpts(); err != nil {
		t.Err = err
		return t
	}
	batch, checkpoint, mapGen := 0, 0, 0
	var last uint32
	for i := 0; ; i++ {
		ev, err := cr.Next()
		if err == io.EOF {
			break
		} else if err != nil {
			t.Err = fmt.Errorf("entry %d: %w", i, err)
			return t
		}
		if t.Ended {
			t.Err = fmt.Errorf("entry %d: data after end marker", i)
			return t
		}
		if ev.Frame < last && ev.Op != codec.OpFrame {
			t.Err = fmt.Errorf("entry %d: frame %d before %d", i, ev.Frame, last)
			return t
		}
		last = max(last, ev.Frame)
		e := Entry{Index: i, Frame: ev.Frame, Op: ev.Op, Batch: batch, Checkpoint: checkpoint, MapGen: mapGen}
		switch ev.Op {
		case codec.OpMsg:
			e.Slot = ev.PlayerInd
			e.Size = len(ev.Data)
			e.Data = ev.Data
			e.Packets, e.Unparsed = SplitPackets(ev.Data)
		case codec.OpInit:
			e.MapName, e.Version = ev.MapName, ev.Version
			mapGen++
		case codec.OpLoadSave:
			e.Size = len(ev.Data)
			mapGen++
		case codec.OpConsole:
			e.Command = ev.Command
			e.Size = len(ev.Command)
		case codec.OpCheckpoint:
			e.Digest = ev.Digest
			checkpoint++
		case codec.OpInputEnd, codec.OpRunningInputEnd:
			batch++
		case codec.OpPausedInputEnd:
			e.Paused = true
			batch++
		case codec.OpFrame:
			t.Ended = true
		}
		t.Entries = append(t.Entries, e)
	}
	if !t.Ended && t.Err == nil {
		t.Err = ErrNoEnd
	}
	return t
}

// clientOpLen lists client-to-server message sizes including the opcode,
// taken from the server parsers (network_server.go, server/network.go and
// the legacy switch at 0x51BAD0). Zero means the size is in the payload.
var clientOpLen = map[netmsg.Op]int{
	netmsg.MSG_CODE37:                  1,
	netmsg.MSG_CODE38:                  2,
	netmsg.MSG_NEED_TIMESTAMP:          1,
	netmsg.MSG_PLAYER_INPUT:            0,
	netmsg.MSG_PLAYER_SET_WAYPOINT:     7,
	netmsg.MSG_TRY_DROP:                7,
	netmsg.MSG_TRY_GET:                 3,
	netmsg.MSG_TRY_USE:                 3,
	netmsg.MSG_TRY_EQUIP:               3,
	netmsg.MSG_TRY_DEQUIP:              3,
	netmsg.MSG_TRY_CREATURE_COMMAND:    4,
	netmsg.MSG_TRY_SPELL:               22,
	netmsg.MSG_TRY_ABILITY:             2,
	netmsg.MSG_TRY_COLLIDE:             3,
	netmsg.MSG_NEW_ALIAS:               10,
	netmsg.MSG_IMPORTANT:               5,
	netmsg.MSG_IMPORTANT_ACK:           5,
	netmsg.MSG_MOUSE:                   5,
	netmsg.MSG_KEEP_ALIVE:              1,
	netmsg.MSG_CLIENT_READY:            1,
	netmsg.MSG_REQUEST_MAP:             1,
	netmsg.MSG_RECEIVED_MAP:            1,
	netmsg.MSG_CANCEL_MAP:              1,
	netmsg.MSG_REQUEST_SAVE_PLAYER:     3,
	netmsg.MSG_REQUEST_TIMER_STATUS:    1,
	netmsg.MSG_INCOMING_CLIENT:         1,
	netmsg.MSG_OUTGOING_CLIENT:         1,
	netmsg.MSG_SERVER_QUIT_ACK:         1,
	netmsg.MSG_SOCIAL:                  2,
	netmsg.MSG_REPORT_SECONDARY_WEAPON: 3,
	netmsg.MSG_INFO_BOOK_DATA:          4,
	netmsg.MSG_GAUNTLET:                2,
	netmsg.MSG_INVENTORY_FAIL:          3,
	netmsg.MSG_TEAM_MSG:                10,
	netmsg.MSG_SYSOP_PW:                21,
}

func variableOpLen(data []byte) (int, bool) {
	if len(data) == 0 {
		return 0, false
	}
	switch netmsg.Op(data[0]) {
	case netmsg.MSG_PLAYER_INPUT:
		if len(data) < 2 {
			return 0, false
		}
		return 2 + int(data[1]), true
	case netmsg.MSG_DIALOG:
		if len(data) < 2 {
			return 0, false
		}
		switch data[1] {
		case 1:
			return 4, true
		case 2:
			return 3, true
		}
	case netmsg.MSG_TRADE:
		if len(data) < 2 {
			return 0, false
		}
		switch data[1] {
		case 0x0e, 0x11, 0x12:
			return 2, true
		case 0x0f, 0x10, 0x15, 0x16, 0x18, 0x1a, 0x1c, 0x1e:
			return 4, true
		case 0x17, 0x19:
			return 5, true
		}
	case netmsg.MSG_SERVER_CMD:
		if len(data) < 5 {
			return 0, false
		}
		return 5 + 2*int(data[4]), true
	case 0xee:
		if len(data) < 2 {
			return 0, false
		}
		switch data[1] {
		case 0, 1, 2, 3:
			return 52, true
		case 4, 5:
			return 2, true
		}
	}
	return 0, false
}

// SplitPackets returns client messages in payload order. Splitting stops at
// the first message of unknown size; the remaining bytes are returned as
// unparsed and must be reported instead of guessed.
func SplitPackets(data []byte) ([]Packet, int) {
	var out []Packet
	off := 0
	for off < len(data) {
		op := netmsg.Op(data[off])
		n, ok := clientOpLen[op]
		if !ok {
			n, ok = variableOpLen(data[off:])
			if !ok {
				return out, len(data) - off
			}
		} else if n == 0 {
			n, ok = variableOpLen(data[off:])
			if !ok {
				return out, len(data) - off
			}
		}
		if off+n > len(data) {
			return out, len(data) - off
		}
		out = append(out, Packet{Op: op, Offset: off, Len: n})
		off += n
	}
	return out, 0
}

// Control is one decoded MSG_PLAYER_INPUT control event.
type Control struct {
	Code player.CtrlCode
	Data uint32
}

// Controls decodes the control events of a MSG_PLAYER_INPUT packet like
// netDecodePlayerInput. It returns false for a malformed packet.
func Controls(pkt []byte) ([]Control, bool) {
	if len(pkt) < 2 || netmsg.Op(pkt[0]) != netmsg.MSG_PLAYER_INPUT || len(pkt) != 2+int(pkt[1]) {
		return nil, false
	}
	data := pkt[2:]
	var out []Control
	for len(data) > 0 {
		if len(data) < 4 {
			return out, false
		}
		c := Control{Code: player.CtrlCode(data[0])}
		data = data[4:]
		if sz := c.Code.DataSize(); sz != 0 {
			if len(data) < sz {
				return out, false
			}
			var b [4]byte
			copy(b[:], data[:sz])
			c.Data = binary.LittleEndian.Uint32(b[:])
			data = data[sz:]
		}
		out = append(out, c)
	}
	return out, true
}

// Summary counts operations and packets for coverage reports.
type Summary struct {
	Entries, Frames, Batches, PausedBatches, Checkpoints int
	MapInits, Loads, Saves, Consoles, QuestShutdowns     int
	// IdleFrames counts frames between the first and last entry without
	// any input message.
	IdleFrames int
	// RepeatedPaused counts paused batches that directly follow a paused batch.
	RepeatedPaused int
	MaxBatchesPerFrame int
	Ops                map[codec.Op]int
	Packets            map[netmsg.Op]int
	PacketsBySlot      map[byte]int
	PacketBytes        int
	UnparsedBytes      int
	UnparsedMessages   int
	Slots              []byte
	Controls           map[player.CtrlCode]int
	BadInputs          int
}

func (t *Timeline) Summarize() Summary {
	s := Summary{Ops: map[codec.Op]int{}, Packets: map[netmsg.Op]int{}, PacketsBySlot: map[byte]int{}, Controls: map[player.CtrlCode]int{}}
	slots := map[byte]bool{}
	frames := map[uint32]bool{}
	inputFrames := map[uint32]bool{}
	perFrame := map[uint32]int{}
	var first, last uint32
	prevPaused := false
	for i, e := range t.Entries {
		if i == 0 {
			first = e.Frame
		}
		last = max(last, e.Frame)
		s.Entries++
		s.Ops[e.Op]++
		frames[e.Frame] = true
		switch e.Op {
		case codec.OpMsg:
			inputFrames[e.Frame] = true
			s.PacketBytes += e.Size
			s.UnparsedBytes += e.Unparsed
			if e.Unparsed > 0 {
				s.UnparsedMessages++
			}
			if !slots[e.Slot] {
				slots[e.Slot] = true
				s.Slots = append(s.Slots, e.Slot)
			}
			for _, p := range e.Packets {
				s.Packets[p.Op]++
				s.PacketsBySlot[e.Slot]++
				if p.Op == netmsg.MSG_PLAYER_INPUT {
					ctl, ok := Controls(e.Data[p.Offset : p.Offset+p.Len])
					if !ok {
						s.BadInputs++
					}
					for _, c := range ctl {
						s.Controls[c.Code]++
					}
				}
			}
		case codec.OpInit:
			s.MapInits++
		case codec.OpLoadSave:
			s.Loads++
		case codec.OpSaveGame:
			s.Saves++
		case codec.OpConsole:
			s.Consoles++
		case codec.OpQuestShutdown:
			s.QuestShutdowns++
		case codec.OpCheckpoint:
			s.Checkpoints++
		case codec.OpInputEnd, codec.OpRunningInputEnd, codec.OpPausedInputEnd:
			s.Batches++
			perFrame[e.Frame]++
			if e.Paused {
				s.PausedBatches++
				if prevPaused {
					s.RepeatedPaused++
				}
			}
			prevPaused = e.Paused
		}
	}
	for _, n := range perFrame {
		s.MaxBatchesPerFrame = max(s.MaxBatchesPerFrame, n)
	}
	s.Frames = len(frames)
	if len(t.Entries) > 0 {
		s.IdleFrames = int(last-first+1) - len(inputFrames)
	}
	sort.Slice(s.Slots, func(i, j int) bool { return s.Slots[i] < s.Slots[j] })
	return s
}

// OpName names replay operations in reports.
func OpName(op codec.Op) string {
	switch op {
	case codec.OpMsg:
		return "msg"
	case codec.OpInit:
		return "init"
	case codec.OpConsole:
		return "console"
	case codec.OpFrame:
		return "end"
	case codec.OpInputEnd:
		return "input-end"
	case codec.OpCheckpoint:
		return "checkpoint"
	case codec.OpQuestShutdown:
		return "quest-shutdown"
	case codec.OpPausedInputEnd:
		return "paused-input-end"
	case codec.OpRunningInputEnd:
		return "running-input-end"
	case codec.OpLoadSave:
		return "load-save"
	case codec.OpSaveGame:
		return "save-game"
	}
	return fmt.Sprintf("op%d", op)
}

// OriginalOp reports whether Nox 1.2b's playback dispatcher (0x4D3580)
// understands an operation. The remaining operations are OpenNox
// extensions and must be translated explicitly, never sent to the driver.
func OriginalOp(op codec.Op) bool {
	switch op {
	case codec.OpMsg, codec.OpInit, codec.OpConsole, codec.OpFrame:
		return true
	}
	return false
}

// Recordings lists completed trusted recordings in $NOX_DATA/recordings.
func Recordings(t testing.TB) []string {
	t.Helper()
	dir := os.Getenv("NOX_DATA")
	if dir == "" {
		t.Skip("NOX_DATA is not set")
	}
	files, err := filepath.Glob(filepath.Join(dir, "recordings", "*.rep"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	return files
}
