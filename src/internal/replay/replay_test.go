package replay

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"reflect"
	"testing"
)

func TestByteCompatibility(t *testing.T) {
	var raw bytes.Buffer
	// Preamble: random counter + 153-byte player opts.
	var u32 [4]byte
	binary.LittleEndian.PutUint32(u32[:], 1337)
	raw.Write(u32[:])
	opts := make([]byte, PlayerOptsSize)
	for i := range opts {
		opts[i] = byte(i * 3)
	}
	raw.Write(opts)

	// OpInit: frame=0, op=2, len("estate.map")=10, "estate.map", version=0x0001039A
	binary.LittleEndian.PutUint32(u32[:], 0)
	raw.Write(u32[:])
	raw.WriteByte(2)
	raw.WriteByte(10)
	raw.WriteString("estate.map")
	binary.LittleEndian.PutUint32(u32[:], 0x0001039A)
	raw.Write(u32[:])

	// OpConsole: frame=5, op=3, len("god")=3, "god"
	binary.LittleEndian.PutUint32(u32[:], 5)
	raw.Write(u32[:])
	raw.WriteByte(3)
	binary.LittleEndian.PutUint32(u32[:], 3)
	raw.Write(u32[:])
	raw.WriteString("god")

	// OpMsg: frame=5, op=1, player=31, len=4, payload={0xDE,0xAD,0xBE,0xEF}
	binary.LittleEndian.PutUint32(u32[:], 5)
	raw.Write(u32[:])
	raw.WriteByte(1)
	raw.WriteByte(31)
	binary.LittleEndian.PutUint32(u32[:], 4)
	raw.Write(u32[:])
	raw.Write([]byte{0xDE, 0xAD, 0xBE, 0xEF})

	// OpFrame: frame=6, op=4
	binary.LittleEndian.PutUint32(u32[:], 6)
	raw.Write(u32[:])
	raw.WriteByte(4)

	// Encode the exact same sequence using Writer and verify byte-for-byte match.
	var encoded bytes.Buffer
	w := NewWriter(&encoded)
	if err := w.WriteRandCounter(1337); err != nil {
		t.Fatal(err)
	}
	if err := w.WritePlayerOpts(opts); err != nil {
		t.Fatal(err)
	}
	wantEvents := []Event{
		{Frame: 0, Op: OpInit, MapName: "estate.map", Version: 0x0001039A},
		{Frame: 5, Op: OpConsole, Command: "god"},
		{Frame: 5, Op: OpMsg, PlayerInd: 31, Data: []byte{0xDE, 0xAD, 0xBE, 0xEF}},
		{Frame: 6, Op: OpFrame},
	}
	for _, ev := range wantEvents {
		if err := w.Write(ev); err != nil {
			t.Fatalf("Write %+v: %v", ev, err)
		}
	}

	if !bytes.Equal(encoded.Bytes(), raw.Bytes()) {
		t.Fatalf("encoded bytes differ from legacy format:\ngot:  %x\nwant: %x", encoded.Bytes(), raw.Bytes())
	}

	// Decode back with Reader and verify preamble + events.
	r := NewReader(bytes.NewReader(raw.Bytes()))
	gotRnd, err := r.ReadRandCounter()
	if err != nil || gotRnd != 1337 {
		t.Fatalf("ReadRandCounter: got=%d err=%v", gotRnd, err)
	}
	gotOpts, err := r.ReadPlayerOpts()
	if err != nil || !bytes.Equal(gotOpts, opts) {
		t.Fatalf("ReadPlayerOpts mismatch: err=%v", err)
	}

	var gotEvents []Event
	for {
		ev, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		gotEvents = append(gotEvents, ev)
	}
	if !reflect.DeepEqual(gotEvents, wantEvents) {
		t.Fatalf("decoded events mismatch:\ngot:  %+v\nwant: %+v", gotEvents, wantEvents)
	}
}

func TestTruncatedRecords(t *testing.T) {
	// Preamble truncation.
	r := NewReader(bytes.NewReader([]byte{1, 2}))
	if _, err := r.ReadRandCounter(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated rand counter: got %v", err)
	}
	r = NewReader(bytes.NewReader(make([]byte, PlayerOptsSize-1)))
	if _, err := r.ReadPlayerOpts(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated player opts: got %v", err)
	}

	// Encode one event of each type and verify every non-empty prefix fails.
	events := []Event{
		{Frame: 1, Op: OpMsg, PlayerInd: 2, Data: []byte{1, 2, 3, 4}},
		{Frame: 2, Op: OpInit, MapName: "test.map", Version: 0x10000},
		{Frame: 3, Op: OpConsole, Command: "set foo bar"},
		{Frame: 4, Op: OpFrame},
	}
	for _, ev := range events {
		var buf bytes.Buffer
		if err := NewWriter(&buf).Write(ev); err != nil {
			t.Fatalf("Write %+v: %v", ev, err)
		}
		full := buf.Bytes()
		for cut := 1; cut < len(full); cut++ {
			rd := NewReader(bytes.NewReader(full[:cut]))
			_, err := rd.Next()
			if err == nil {
				t.Fatalf("op=%d cut=%d/%d: expected error, got nil", ev.Op, cut, len(full))
			}
			if errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
				// Exact EOF mid-record (e.g. right after header) is still a wrapped error,
				// not a bare io.EOF at record boundary.
				if err == io.EOF {
					t.Fatalf("op=%d cut=%d/%d: got bare io.EOF on truncated record", ev.Op, cut, len(full))
				}
			}
		}
	}
}

func TestTwoPhasePlaybackOrderingAndDeferral(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	stream := []Event{
		{Frame: 1, Op: OpInit, MapName: "con01a.map", Version: 0x0001039A},
		{Frame: 2, Op: OpConsole, Command: "cmd1"},
		{Frame: 2, Op: OpMsg, PlayerInd: 1, Data: []byte{0xAA}},
		{Frame: 3, Op: OpMsg, PlayerInd: 1, Data: []byte{0xBB}},
		{Frame: 3, Op: OpFrame},
	}
	for _, ev := range stream {
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
	}

	r := NewReader(&buf)
	var log []string

	// Simulate the engine's two-phase tick loop:
	// phase=true handles OpConsole; phase=false handles OpMsg/OpInit/OpFrame.
	// Records matching curFrame are deferred while keeping the header buffered.
	runPhase := func(curFrame uint32, consolePhase bool) error {
		for {
			hdr, err := r.PeekHeader()
			if errors.Is(err, io.EOF) {
				log = append(log, "eof")
				return nil
			}
			if err != nil {
				return err
			}
			if curFrame == hdr.Frame {
				return nil
			}
			if consolePhase && hdr.Op != OpConsole {
				return nil
			}
			if !consolePhase && hdr.Op == OpConsole {
				return nil
			}
			ev, err := r.Next()
			if err != nil {
				return err
			}
			switch ev.Op {
			case OpInit:
				log = append(log, "init:"+ev.MapName)
			case OpConsole:
				log = append(log, "cmd:"+ev.Command)
			case OpMsg:
				log = append(log, "msg")
			case OpFrame:
				log = append(log, "frame")
			}
		}
	}

	// Frame 1: OpInit has Frame==1 so both phases defer it.
	if err := runPhase(1, true); err != nil {
		t.Fatal(err)
	}
	if err := runPhase(1, false); err != nil {
		t.Fatal(err)
	}
	if len(log) != 0 {
		t.Fatalf("expected all events deferred at frame 1, got %v", log)
	}

	// Frame 2: phase 1 sees OpInit (non-console), defers it; phase 2 consumes OpInit
	// then stops at Frame==2 (OpConsole).
	if err := runPhase(2, true); err != nil {
		t.Fatal(err)
	}
	if len(log) != 0 {
		t.Fatalf("expected OpInit deferred in console phase, got %v", log)
	}
	if err := runPhase(2, false); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(log, []string{"init:con01a.map"}) {
		t.Fatalf("after frame 2 phase 2: got %v", log)
	}

	// Frame 3: phase 1 consumes OpConsole (Frame 2), then defers OpMsg (Frame 2);
	// phase 2 consumes OpMsg (Frame 2), then stops at Frame==3.
	if err := runPhase(3, true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(log, []string{"init:con01a.map", "cmd:cmd1"}) {
		t.Fatalf("after frame 3 phase 1: got %v", log)
	}
	if err := runPhase(3, false); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(log, []string{"init:con01a.map", "cmd:cmd1", "msg"}) {
		t.Fatalf("after frame 3 phase 2: got %v", log)
	}

	// Frame 4: phase 1 defers OpMsg; phase 2 consumes OpMsg, OpFrame, and reaches EOF.
	if err := runPhase(4, true); err != nil {
		t.Fatal(err)
	}
	if err := runPhase(4, false); err != nil {
		t.Fatal(err)
	}
	want := []string{"init:con01a.map", "cmd:cmd1", "msg", "msg", "frame", "eof"}
	if !reflect.DeepEqual(log, want) {
		t.Fatalf("final playback order:\ngot:  %v\nwant: %v", log, want)
	}
}

func TestReloadSnapshotBounds(t *testing.T) {
	if err := NewWriter(io.Discard).Write(Event{Op: OpLoadSave}); err == nil {
		t.Fatal("accepted empty reload")
	}
	for _, size := range []uint32{0, 1, MaxSnapshotSize + 1, ^uint32(0)} {
		raw := binary.LittleEndian.AppendUint32([]byte{1, 0, 0, 0, byte(OpLoadSave)}, size)
		if _, err := NewReader(bytes.NewReader(raw)).Next(); err == nil {
			t.Fatalf("accepted missing reload payload of size %d", size)
		}
	}
}
