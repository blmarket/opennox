package mapsend

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

func TestDifferentialPacketEncoders(t *testing.T) {
	abort := EncodeAbort(0x05)
	if abort != [2]byte{byte(netmsg.MSG_MAP_SEND_ABORT), 0x05} {
		t.Fatalf("EncodeAbort(5) = %x, want [%x 05]", abort, byte(netmsg.MSG_MAP_SEND_ABORT))
	}

	// EncodeStart truncates names longer than StartPacketSize-8 bytes without panicking.
	longName := strings.Repeat("a", StartPacketSize)
	start := EncodeStart(longName, 0x01020304)
	if start[0] != byte(netmsg.MSG_MAP_SEND_START) {
		t.Fatalf("EncodeStart opcode = %d, want %d", start[0], netmsg.MSG_MAP_SEND_START)
	}
	if gotSize := binary.LittleEndian.Uint32(start[4:8]); gotSize != 0x01020304 {
		t.Fatalf("EncodeStart size = 0x%x, want 0x01020304", gotSize)
	}
	if !bytes.Equal(start[8:], []byte(longName[:StartPacketSize-8])) {
		t.Fatalf("EncodeStart truncated name mismatch")
	}

	// Normal short name leaves trailing zero padding.
	shortStart := EncodeStart("arena.map", 512)
	if !bytes.Equal(shortStart[8:17], []byte("arena.map")) || shortStart[17] != 0 {
		t.Fatalf("EncodeStart short name = %q", shortStart[8:20])
	}

	payload := []byte{0x10, 0x20, 0x30, 0x40}
	pkt := EncodePacket(9, payload)
	if len(pkt) != 6+len(payload) {
		t.Fatalf("EncodePacket len = %d, want %d", len(pkt), 6+len(payload))
	}
	if pkt[0] != byte(netmsg.MSG_MAP_SEND_PACKET) || pkt[1] != 0 {
		t.Fatalf("EncodePacket header = %x", pkt[:2])
	}
	if seq := binary.LittleEndian.Uint16(pkt[2:4]); seq != 9 {
		t.Fatalf("EncodePacket seq = %d, want 9", seq)
	}
	if sz := binary.LittleEndian.Uint16(pkt[4:6]); sz != uint16(len(payload)) {
		t.Fatalf("EncodePacket payload len = %d, want %d", sz, len(payload))
	}
	if !bytes.Equal(pkt[6:], payload) {
		t.Fatalf("EncodePacket payload = %x, want %x", pkt[6:], payload)
	}
}

func TestDifferentialTransferLifecycleAndStats(t *testing.T) {
	shared := make([]byte, PacketSize*2+37)
	for i := range shared {
		shared[i] = byte((i*13 + 7) & 0xff)
	}
	expected := append([]byte(nil), shared...)

	var tr Transfer
	tr.Reset()
	if tr.Active || tr.Sequence != 1 || tr.SentSize != 0 || tr.OwnBuffer {
		t.Fatalf("Reset state unexpected: %+v", tr)
	}

	startAt := 20 * time.Second
	if already := tr.StartShared(len(shared), startAt); already {
		t.Fatalf("first StartShared reported alreadyActive=true")
	}
	if already := tr.StartShared(len(shared), startAt+time.Second); !already {
		t.Fatalf("second StartShared reported alreadyActive=false")
	}

	// Step 1: emits start packet and reads from shared buffer.
	var reassembled bytes.Buffer
	startPkt, chunk1, done := tr.NextStep("castle.map", shared)
	if startPkt == nil || done {
		t.Fatalf("step 1: startPkt=%v done=%v, want true/false", startPkt != nil, done)
	}
	if binary.LittleEndian.Uint32(startPkt[4:8]) != uint32(len(expected)) {
		t.Fatalf("step 1 startPkt size mismatch")
	}
	if binary.LittleEndian.Uint16(chunk1[2:4]) != 1 || binary.LittleEndian.Uint16(chunk1[4:6]) != PacketSize {
		t.Fatalf("step 1 chunk header unexpected")
	}
	reassembled.Write(chunk1[6:])

	// CopyFrom isolates transfer from subsequent shared buffer mutation.
	tr.CopyFrom(shared)
	if !tr.OwnBuffer || tr.DataSize != len(expected) {
		t.Fatalf("CopyFrom state unexpected: OwnBuffer=%v DataSize=%d", tr.OwnBuffer, tr.DataSize)
	}
	for i := range shared {
		shared[i] = 0xEE
	}

	// Step 2: no start packet, reads from OwnBuffer.
	startPkt, chunk2, done := tr.NextStep("castle.map", shared)
	if startPkt != nil || done {
		t.Fatalf("step 2: startPkt=%v done=%v, want false/false", startPkt != nil, done)
	}
	if binary.LittleEndian.Uint16(chunk2[2:4]) != 2 || binary.LittleEndian.Uint16(chunk2[4:6]) != PacketSize {
		t.Fatalf("step 2 chunk header unexpected")
	}
	reassembled.Write(chunk2[6:])

	// Step 3: final partial chunk completes transfer.
	startPkt, chunk3, done := tr.NextStep("castle.map", shared)
	if startPkt != nil || !done {
		t.Fatalf("step 3: startPkt=%v done=%v, want false/true", startPkt != nil, done)
	}
	if binary.LittleEndian.Uint16(chunk3[2:4]) != 3 || binary.LittleEndian.Uint16(chunk3[4:6]) != 37 {
		t.Fatalf("step 3 chunk header unexpected")
	}
	reassembled.Write(chunk3[6:])

	if !bytes.Equal(reassembled.Bytes(), expected) {
		t.Fatalf("reassembled data does not match original")
	}

	// Non-zero elapsed duration stats.
	sent, pkts, speed, elapsed := tr.Stats(startAt + 4*time.Second)
	if sent != len(expected) || pkts != 3 || elapsed != 4 || speed != len(expected)/4 {
		t.Fatalf("Stats(+4s) = (%d, %d, %d, %d), want (%d, 3, %d, 4)",
			sent, pkts, speed, elapsed, len(expected), len(expected)/4)
	}

	// Zero elapsed duration falls back to DataSize as speed.
	sent0, pkts0, speed0, elapsed0 := tr.Stats(startAt)
	if sent0 != len(expected) || pkts0 != 3 || speed0 != len(expected) || elapsed0 != 0 {
		t.Fatalf("Stats(0s) = (%d, %d, %d, %d), want (%d, 3, %d, 0)",
			sent0, pkts0, speed0, elapsed0, len(expected), len(expected))
	}
}
