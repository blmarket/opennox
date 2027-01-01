package replay

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type Op byte

const (
	OpMsg     Op = 1
	OpInit    Op = 2
	OpConsole Op = 3
	OpFrame   Op = 4
	// OpInputEnd separates successive local input batches while a solo
	// simulation is paused and the frame counter stays unchanged.
	OpInputEnd        Op = 5
	OpCheckpoint      Op = 6  // SHA-256 of solo simulation state before advancing the frame
	OpQuestShutdown   Op = 7  // restore host stats before processing input
	OpPausedInputEnd  Op = 8  // skip simulation after this input batch
	OpRunningInputEnd Op = 9  // run simulation after this input batch
	OpLoadSave        Op = 10 // campaign save selected during play
	OpSaveGame        Op = 11 // manual campaign save requested during play
)

const MaxSnapshotSize = 64 << 20

const PlayerOptsSize = 153

type Header struct {
	Frame uint32
	Op    Op
}

type Event struct {
	Frame     uint32
	Op        Op
	PlayerInd byte     // OpMsg
	Data      []byte   // OpMsg or OpLoadSave
	MapName   string   // OpInit
	Version   uint32   // OpInit
	Command   string   // OpConsole
	Digest    [32]byte // OpCheckpoint
}

type Writer struct {
	w io.Writer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

func (w *Writer) WriteRandCounter(idx int) error {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(idx))
	_, err := w.w.Write(buf[:])
	return err
}

func (w *Writer) WritePlayerOpts(data []byte) error {
	if len(data) != PlayerOptsSize {
		return fmt.Errorf("invalid player opts size: %d != %d", len(data), PlayerOptsSize)
	}
	_, err := w.w.Write(data)
	return err
}

func (w *Writer) Write(e Event) error {
	switch e.Op {
	case OpMsg:
		var buf [10]byte
		binary.LittleEndian.PutUint32(buf[0:4], e.Frame)
		buf[4] = byte(OpMsg)
		buf[5] = e.PlayerInd
		binary.LittleEndian.PutUint32(buf[6:10], uint32(len(e.Data)))
		if _, err := w.w.Write(buf[:]); err != nil {
			return err
		}
		if len(e.Data) > 0 {
			if _, err := w.w.Write(e.Data); err != nil {
				return err
			}
		}
		return nil
	case OpInit:
		if len(e.MapName) > 255 {
			return fmt.Errorf("map name too long: %d", len(e.MapName))
		}
		var buf [6]byte
		binary.LittleEndian.PutUint32(buf[0:4], e.Frame)
		buf[4] = byte(OpInit)
		buf[5] = byte(len(e.MapName))
		if _, err := w.w.Write(buf[:]); err != nil {
			return err
		}
		if len(e.MapName) > 0 {
			if _, err := w.w.Write([]byte(e.MapName)); err != nil {
				return err
			}
		}
		binary.LittleEndian.PutUint32(buf[0:4], e.Version)
		_, err := w.w.Write(buf[:4])
		return err
	case OpLoadSave, OpConsole:
		data := e.Data
		if e.Op == OpConsole {
			data = []byte(e.Command)
		} else if len(data) == 0 || len(data) > MaxSnapshotSize {
			return fmt.Errorf("invalid reload snapshot size: %d", len(data))
		}
		var buf [9]byte
		binary.LittleEndian.PutUint32(buf[0:4], e.Frame)
		buf[4] = byte(e.Op)
		binary.LittleEndian.PutUint32(buf[5:9], uint32(len(data)))
		if _, err := w.w.Write(buf[:]); err != nil {
			return err
		}
		if len(data) > 0 {
			if _, err := w.w.Write(data); err != nil {
				return err
			}
		}
		return nil
	case OpCheckpoint:
		var buf [37]byte
		binary.LittleEndian.PutUint32(buf[:], e.Frame)
		buf[4] = byte(e.Op)
		copy(buf[5:], e.Digest[:])
		_, err := w.w.Write(buf[:])
		return err
	case OpFrame, OpInputEnd, OpQuestShutdown, OpPausedInputEnd, OpRunningInputEnd, OpSaveGame:
		var buf [5]byte
		binary.LittleEndian.PutUint32(buf[0:4], e.Frame)
		buf[4] = byte(e.Op)
		_, err := w.w.Write(buf[:])
		return err
	default:
		return fmt.Errorf("unknown replay op: %d", e.Op)
	}
}

type Reader struct {
	r         io.Reader
	hdr       Header
	hasHeader bool
}

func NewReader(r io.Reader) *Reader {
	return &Reader{r: r}
}

func (r *Reader) ReadRandCounter() (int, error) {
	if r.hasHeader {
		return 0, errors.New("cannot read random counter while event header is pending")
	}
	var buf [4]byte
	if _, err := io.ReadFull(r.r, buf[:]); err != nil {
		return 0, fmt.Errorf("cannot read random counter: %w", err)
	}
	return int(binary.LittleEndian.Uint32(buf[:])), nil
}

func (r *Reader) ReadPlayerOpts() ([]byte, error) {
	if r.hasHeader {
		return nil, errors.New("cannot read player opts while event header is pending")
	}
	data := make([]byte, PlayerOptsSize)
	if _, err := io.ReadFull(r.r, data); err != nil {
		return nil, fmt.Errorf("cannot read player opts: %w", err)
	}
	return data, nil
}

func (r *Reader) PeekHeader() (Header, error) {
	if r.hasHeader {
		return r.hdr, nil
	}
	var buf [5]byte
	if _, err := io.ReadFull(r.r, buf[:]); err == io.EOF {
		return Header{}, io.EOF
	} else if err != nil {
		return Header{}, fmt.Errorf("cannot read header: %w", err)
	}
	r.hdr = Header{
		Frame: binary.LittleEndian.Uint32(buf[0:4]),
		Op:    Op(buf[4]),
	}
	r.hasHeader = true
	return r.hdr, nil
}

func (r *Reader) Next() (Event, error) {
	hdr, err := r.PeekHeader()
	if err != nil {
		return Event{}, err
	}
	r.hasHeader = false
	ev := Event{
		Frame: hdr.Frame,
		Op:    hdr.Op,
	}
	var buf [5]byte
	switch hdr.Op {
	case OpMsg:
		if _, err := io.ReadFull(r.r, buf[:5]); err != nil {
			return Event{}, fmt.Errorf("cannot read packet header: %w", err)
		}
		ev.PlayerInd = buf[0]
		sz := int(binary.LittleEndian.Uint32(buf[1:5]))
		if sz > 0 {
			ev.Data = make([]byte, sz)
			if _, err := io.ReadFull(r.r, ev.Data); err != nil {
				return Event{}, fmt.Errorf("cannot read packet: %w", err)
			}
		} else {
			ev.Data = []byte{}
		}
		return ev, nil
	case OpInit:
		if _, err := io.ReadFull(r.r, buf[:1]); err != nil {
			return Event{}, fmt.Errorf("cannot read init header: %w", err)
		}
		sz := int(buf[0])
		if sz > 0 {
			name := make([]byte, sz)
			if _, err := io.ReadFull(r.r, name); err != nil {
				return Event{}, fmt.Errorf("cannot read map name: %w", err)
			}
			ev.MapName = string(name)
		}
		if _, err := io.ReadFull(r.r, buf[:4]); err != nil {
			return Event{}, fmt.Errorf("cannot read version: %w", err)
		}
		ev.Version = binary.LittleEndian.Uint32(buf[0:4])
		return ev, nil
	case OpLoadSave:
		if _, err := io.ReadFull(r.r, buf[:4]); err != nil {
			return Event{}, err
		}
		size := binary.LittleEndian.Uint32(buf[:4])
		if size == 0 || size > MaxSnapshotSize {
			return Event{}, fmt.Errorf("invalid reload snapshot size: %d", size)
		}
		ev.Data = make([]byte, size)
		_, err := io.ReadFull(r.r, ev.Data)
		return ev, err
	case OpConsole:
		if _, err := io.ReadFull(r.r, buf[:4]); err != nil {
			return Event{}, fmt.Errorf("cannot read cmd header: %w", err)
		}
		sz := int(binary.LittleEndian.Uint32(buf[:4]))
		if sz > 0 {
			cmd := make([]byte, sz)
			if _, err := io.ReadFull(r.r, cmd); err != nil {
				return Event{}, fmt.Errorf("cannot read cmd: %w", err)
			}
			ev.Command = string(cmd)
		}
		return ev, nil
	case OpCheckpoint:
		_, err := io.ReadFull(r.r, ev.Digest[:])
		return ev, err
	case OpFrame, OpInputEnd, OpQuestShutdown, OpPausedInputEnd, OpRunningInputEnd, OpSaveGame:
		return ev, nil
	default:
		return Event{}, fmt.Errorf("unknown replay op: %d", hdr.Op)
	}
}
