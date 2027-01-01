package replay

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

type failAfterWriter struct {
	limit int
	wrote int
	err   error
}

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if w.wrote+len(p) > w.limit {
		return 0, w.err
	}
	w.wrote += len(p)
	return len(p), nil
}

func TestDifferentialReplayRoundTripAndWireFormat(t *testing.T) {
	opts := make([]byte, PlayerOptsSize)
	for i := range opts {
		opts[i] = byte((i*7 + 13) & 0xff)
	}

	events := []Event{
		{Frame: 0, Op: OpInit, MapName: "estate.map", Version: 0x0001039A},
		{Frame: 1, Op: OpInit, MapName: "", Version: 0x00020001},
		{Frame: 2, Op: OpConsole, Command: "set foo bar"},
		{Frame: 3, Op: OpConsole, Command: ""},
		{Frame: 4, Op: OpMsg, PlayerInd: 7, Data: []byte{0xDE, 0xAD, 0xBE, 0xEF}},
		{Frame: 5, Op: OpMsg, PlayerInd: 2, Data: []byte{}},
		{Frame: 5, Op: OpQuestShutdown},
		{Frame: 5, Op: OpInputEnd},
		{Frame: 5, Op: OpCheckpoint, Digest: [32]byte{1, 2, 3}},
		{Frame: 5, Op: OpPausedInputEnd},
		{Frame: 5, Op: OpSaveGame},
		{Frame: 5, Op: OpLoadSave, Data: []byte("save")},
		{Frame: 5, Op: OpRunningInputEnd},
		{Frame: 6, Op: OpFrame},
	}

	var buf bytes.Buffer
	w := NewWriter(&buf)
	if err := w.WriteRandCounter(424242); err != nil {
		t.Fatalf("WriteRandCounter: %v", err)
	}
	if err := w.WritePlayerOpts(opts); err != nil {
		t.Fatalf("WritePlayerOpts: %v", err)
	}
	for _, ev := range events {
		if err := w.Write(ev); err != nil {
			t.Fatalf("Write(%+v): %v", ev, err)
		}
	}

	r := NewReader(bytes.NewReader(buf.Bytes()))
	gotCounter, err := r.ReadRandCounter()
	if err != nil || gotCounter != 424242 {
		t.Fatalf("ReadRandCounter = (%d, %v), want (424242, nil)", gotCounter, err)
	}
	gotOpts, err := r.ReadPlayerOpts()
	if err != nil || !bytes.Equal(gotOpts, opts) {
		t.Fatalf("ReadPlayerOpts mismatch: err=%v", err)
	}

	// Verify PeekHeader caches the header across consecutive calls.
	h1, err := r.PeekHeader()
	if err != nil {
		t.Fatalf("first PeekHeader: %v", err)
	}
	h2, err := r.PeekHeader()
	if err != nil || h1 != h2 {
		t.Fatalf("cached PeekHeader mismatch: h1=%+v h2=%+v err=%v", h1, h2, err)
	}
	if h1 != (Header{Frame: 0, Op: OpInit}) {
		t.Fatalf("PeekHeader = %+v, want {Frame:0 Op:OpInit}", h1)
	}

	var got []Event
	for {
		ev, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		got = append(got, ev)
	}
	if !reflect.DeepEqual(got, events) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, events)
	}

	// Subsequent PeekHeader at EOF returns io.EOF.
	if _, err := r.PeekHeader(); err != io.EOF {
		t.Fatalf("PeekHeader at EOF = %v, want io.EOF", err)
	}
}

func TestDifferentialReplayWriterErrors(t *testing.T) {
	writeErr := errors.New("boom write")

	// Invalid PlayerOpts sizes.
	var discard bytes.Buffer
	w := NewWriter(&discard)
	for _, sz := range []int{0, PlayerOptsSize - 1, PlayerOptsSize + 1} {
		if err := w.WritePlayerOpts(make([]byte, sz)); err == nil {
			t.Fatalf("WritePlayerOpts(len=%d) succeeded, want error", sz)
		}
	}

	// MapName too long (> 255).
	if err := w.Write(Event{Op: OpInit, MapName: strings.Repeat("a", 256)}); err == nil {
		t.Fatalf("Write(OpInit long map) succeeded, want error")
	}

	// Unknown op.
	for _, op := range []Op{0, OpSaveGame + 1, 255} {
		if err := w.Write(Event{Op: op}); err == nil {
			t.Fatalf("Write(op=%d) succeeded, want error", op)
		}
	}

	// Underlying writer failures at every write boundary.
	if err := NewWriter(&failAfterWriter{limit: 0, err: writeErr}).WriteRandCounter(1); !errors.Is(err, writeErr) {
		t.Fatalf("WriteRandCounter fail = %v, want %v", err, writeErr)
	}
	if err := NewWriter(&failAfterWriter{limit: 0, err: writeErr}).WritePlayerOpts(make([]byte, PlayerOptsSize)); !errors.Is(err, writeErr) {
		t.Fatalf("WritePlayerOpts fail = %v, want %v", err, writeErr)
	}

	failCases := []struct {
		name  string
		limit int
		ev    Event
	}{
		{"OpMsg header", 0, Event{Frame: 1, Op: OpMsg, PlayerInd: 1, Data: []byte{1, 2}}},
		{"OpMsg data", 10, Event{Frame: 1, Op: OpMsg, PlayerInd: 1, Data: []byte{1, 2}}},
		{"OpInit header", 0, Event{Frame: 2, Op: OpInit, MapName: "abc", Version: 9}},
		{"OpInit mapname", 6, Event{Frame: 2, Op: OpInit, MapName: "abc", Version: 9}},
		{"OpInit version", 9, Event{Frame: 2, Op: OpInit, MapName: "abc", Version: 9}},
		{"OpConsole header", 0, Event{Frame: 3, Op: OpConsole, Command: "hi"}},
		{"OpConsole cmd", 9, Event{Frame: 3, Op: OpConsole, Command: "hi"}},
		{"OpFrame header", 0, Event{Frame: 4, Op: OpFrame}},
	}
	for _, tc := range failCases {
		fw := &failAfterWriter{limit: tc.limit, err: writeErr}
		if err := NewWriter(fw).Write(tc.ev); !errors.Is(err, writeErr) {
			t.Errorf("%s: got %v, want %v", tc.name, err, writeErr)
		}
	}
}

func TestDifferentialReplayReaderErrors(t *testing.T) {
	// Pending header guards on ReadRandCounter and ReadPlayerOpts.
	var frameBuf bytes.Buffer
	if err := NewWriter(&frameBuf).Write(Event{Frame: 10, Op: OpFrame}); err != nil {
		t.Fatal(err)
	}
	r := NewReader(bytes.NewReader(frameBuf.Bytes()))
	if _, err := r.PeekHeader(); err != nil {
		t.Fatalf("PeekHeader: %v", err)
	}
	if _, err := r.ReadRandCounter(); err == nil {
		t.Fatalf("ReadRandCounter with pending header succeeded, want error")
	}
	if _, err := r.ReadPlayerOpts(); err == nil {
		t.Fatalf("ReadPlayerOpts with pending header succeeded, want error")
	}

	// Truncated preamble reads.
	if _, err := NewReader(bytes.NewReader([]byte{1, 2, 3})).ReadRandCounter(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated ReadRandCounter = %v, want ErrUnexpectedEOF", err)
	}
	if _, err := NewReader(bytes.NewReader(make([]byte, PlayerOptsSize-1))).ReadPlayerOpts(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated ReadPlayerOpts = %v, want ErrUnexpectedEOF", err)
	}

	// Unknown op in stream.
	var badOp [5]byte
	binary.LittleEndian.PutUint32(badOp[0:4], 1)
	badOp[4] = 99
	if _, err := NewReader(bytes.NewReader(badOp[:])).Next(); err == nil {
		t.Fatalf("Next on unknown op succeeded, want error")
	}

	// Truncated header (1..4 bytes) should wrap ErrUnexpectedEOF.
	for cut := 1; cut < 5; cut++ {
		if _, err := NewReader(bytes.NewReader(badOp[:cut])).PeekHeader(); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("PeekHeader cut=%d: got %v, want ErrUnexpectedEOF", cut, err)
		}
	}

	// Truncate every record type at every byte boundary 1..len-1.
	records := []Event{
		{Frame: 1, Op: OpMsg, PlayerInd: 3, Data: []byte{0xAA, 0xBB, 0xCC}},
		{Frame: 2, Op: OpInit, MapName: "con01a.map", Version: 0x0001039A},
		{Frame: 3, Op: OpConsole, Command: "load test"},
		{Frame: 4, Op: OpFrame},
	}
	for _, ev := range records {
		var buf bytes.Buffer
		if err := NewWriter(&buf).Write(ev); err != nil {
			t.Fatal(err)
		}
		raw := buf.Bytes()
		for cut := 1; cut < len(raw); cut++ {
			rd := NewReader(bytes.NewReader(raw[:cut]))
			_, err := rd.Next()
			if err == nil || err == io.EOF {
				t.Fatalf("op=%d cut=%d/%d: got %v, want non-EOF truncation error", ev.Op, cut, len(raw), err)
			}
		}
	}
}
