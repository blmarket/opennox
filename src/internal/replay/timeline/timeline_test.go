package timeline

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	codec "github.com/opennox/opennox/v1/internal/replay"
)

func build(t *testing.T, solo bool, events ...codec.Event) []byte {
	t.Helper()
	var buf bytes.Buffer
	if solo {
		snap := []byte(`{"Session":{"Slot":"SAVE0001"},"Player":"AA=="}`)
		buf.WriteString(SoloMagic)
		binary.Write(&buf, binary.LittleEndian, uint32(len(snap)))
		buf.Write(snap)
	}
	w := codec.NewWriter(&buf)
	if err := w.WriteRandCounter(7); err != nil {
		t.Fatal(err)
	}
	opts := make([]byte, codec.PlayerOptsSize)
	opts[66] = 2
	if err := w.WritePlayerOpts(opts); err != nil {
		t.Fatal(err)
	}
	for _, ev := range events {
		if err := w.Write(ev); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func mouse(x, y uint16) []byte {
	b := []byte{byte(netmsg.MSG_MOUSE)}
	b = binary.LittleEndian.AppendUint16(b, x)
	return binary.LittleEndian.AppendUint16(b, y)
}

// Several batches share a frame, a paused batch repeats, slot and order are
// kept, and OpenNox-only operations are reported as non-original.
func TestDecodeSemantics(t *testing.T) {
	data := build(t, true,
		codec.Event{Op: codec.OpInit, MapName: "war01a.map\x00", Version: 0x10000},
		codec.Event{Frame: 1, Op: codec.OpCheckpoint},
		codec.Event{Frame: 1, Op: codec.OpMsg, PlayerInd: 31, Data: append(mouse(1, 2), byte(netmsg.MSG_CODE37))},
		codec.Event{Frame: 1, Op: codec.OpPausedInputEnd},
		codec.Event{Frame: 1, Op: codec.OpMsg, PlayerInd: 31, Data: mouse(3, 4)},
		codec.Event{Frame: 1, Op: codec.OpPausedInputEnd},
		codec.Event{Frame: 1, Op: codec.OpRunningInputEnd},
		codec.Event{Frame: 2, Op: codec.OpSaveGame},
		codec.Event{Frame: 2, Op: codec.OpLoadSave, Data: []byte("{}")},
		codec.Event{Frame: 4, Op: codec.OpConsole, Command: "cheat"},
		codec.Event{Frame: 4, Op: codec.OpFrame},
	)
	tl := Decode(data)
	if tl.Err != nil || !tl.Ended || !tl.Solo || tl.Session.Slot != "SAVE0001" || tl.RandCounter != 7 || tl.Class() != 2 {
		t.Fatalf("header: %+v", tl)
	}
	if len(tl.Entries) != 11 {
		t.Fatalf("entries: %d", len(tl.Entries))
	}
	msg := tl.Entries[2]
	if msg.Slot != 31 || len(msg.Packets) != 2 || msg.Packets[0].Op != netmsg.MSG_MOUSE || msg.Packets[1].Op != netmsg.MSG_CODE37 || msg.Batch != 0 || msg.Checkpoint != 1 || msg.MapGen != 1 {
		t.Fatalf("message: %+v", msg)
	}
	if tl.Entries[4].Batch != 1 || tl.Entries[6].Batch != 2 || tl.Entries[7].Batch != 3 || tl.Entries[9].MapGen != 2 {
		t.Fatalf("batches: %+v", tl.Entries)
	}
	s := tl.Summarize()
	if s.Batches != 3 || s.PausedBatches != 2 || s.RepeatedPaused != 1 || s.MaxBatchesPerFrame != 3 || s.Loads != 1 || s.Saves != 1 || s.Consoles != 1 || s.IdleFrames != 4 {
		t.Fatalf("summary: %+v", s)
	}
	if s.Packets[netmsg.MSG_MOUSE] != 2 || s.PacketsBySlot[31] != 3 || s.UnparsedBytes != 0 {
		t.Fatalf("packets: %+v", s)
	}
	for _, e := range tl.Entries {
		if want := e.Op <= codec.OpFrame; OriginalOp(e.Op) != want {
			t.Fatalf("original op %d", e.Op)
		}
	}
}

func TestDecodeErrors(t *testing.T) {
	// Empty input, truncated options and a missing end marker.
	if tl := Decode(nil); tl.Err == nil || len(tl.Entries) != 0 {
		t.Fatal("empty input accepted")
	}
	full := build(t, false, codec.Event{Op: codec.OpInit, MapName: "a"}, codec.Event{Frame: 1, Op: codec.OpFrame})
	if tl := Decode(full[:20]); tl.Err == nil {
		t.Fatal("truncated options accepted")
	}
	noEnd := build(t, false, codec.Event{Op: codec.OpInit, MapName: "a"})
	if tl := Decode(noEnd); !errors.Is(tl.Err, ErrNoEnd) || len(tl.Entries) != 1 {
		t.Fatalf("missing end: %v", tl.Err)
	}
	// An unknown operation keeps the decoded prefix.
	bad := append(bytes.Clone(noEnd), 1, 0, 0, 0, 99)
	if tl := Decode(bad); tl.Err == nil || len(tl.Entries) != 1 {
		t.Fatalf("unknown op: %v", tl.Err)
	}
	// A truncated tail.
	if tl := Decode(full[:len(full)-2]); tl.Err == nil || tl.Ended {
		t.Fatalf("truncated tail: %v", tl.Err)
	}
	// Data after the end marker.
	trailing := append(bytes.Clone(full), build(t, false, codec.Event{Frame: 2, Op: codec.OpFrame})[4+codec.PlayerOptsSize:]...)
	if tl := Decode(trailing); tl.Err == nil {
		t.Fatal("trailing data accepted")
	}
	// Frames never go backwards.
	back := build(t, false, codec.Event{Frame: 3, Op: codec.OpInit, MapName: "a"}, codec.Event{Frame: 2, Op: codec.OpInputEnd})
	if tl := Decode(back); tl.Err == nil {
		t.Fatal("backward frame accepted")
	}
	// Invalid solo header.
	if tl := Decode([]byte(SoloMagic + "\xff\xff\xff\xff")); tl.Err == nil {
		t.Fatal("invalid snapshot accepted")
	}
}

func TestSplitPacketsUnparsed(t *testing.T) {
	// A message of unknown size after a mouse update is reported, not guessed.
	data := append(mouse(1, 1), 0xfe, 1, 2, 3)
	p, rest := SplitPackets(data)
	if len(p) != 1 || rest != 4 {
		t.Fatalf("packets %+v, unparsed %d", p, rest)
	}
	// A truncated mouse message.
	if p, rest := SplitPackets(mouse(1, 1)[:3]); len(p) != 0 || rest != 3 {
		t.Fatalf("truncated: %+v %d", p, rest)
	}
	// Regression: MSG_TRY_ABILITY followed by MSG_MOUSE in one message.
	abilMouse := append([]byte{byte(netmsg.MSG_TRY_ABILITY), 3}, mouse(123, 456)...)
	if p, rest := SplitPackets(abilMouse); rest != 0 || len(p) != 2 || p[0].Op != netmsg.MSG_TRY_ABILITY || p[1].Op != netmsg.MSG_MOUSE || p[1].Offset != 2 || p[1].Len != 5 {
		t.Fatalf("ability+mouse: %+v rest=%d", p, rest)
	}
	// Regression: MSG_TRY_DEQUIP followed by MSG_MOUSE in one message.
	dequipMouse := append([]byte{byte(netmsg.MSG_TRY_DEQUIP), 0x10, 0x00}, mouse(789, 101)...)
	if p, rest := SplitPackets(dequipMouse); rest != 0 || len(p) != 2 || p[0].Op != netmsg.MSG_TRY_DEQUIP || p[1].Op != netmsg.MSG_MOUSE || p[1].Offset != 3 || p[1].Len != 5 {
		t.Fatalf("dequip+mouse: %+v rest=%d", p, rest)
	}
}
