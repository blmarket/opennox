package mapsend

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

func TestPacketEncoders(t *testing.T) {
	abort := EncodeAbort(7)
	if abort[0] != byte(netmsg.MSG_MAP_SEND_ABORT) || abort[1] != 7 {
		t.Fatalf("EncodeAbort: got %x", abort)
	}

	start := EncodeStart("estate.map", 12345)
	if len(start) != StartPacketSize {
		t.Fatalf("EncodeStart len: got %d, want %d", len(start), StartPacketSize)
	}
	if start[0] != byte(netmsg.MSG_MAP_SEND_START) {
		t.Fatalf("EncodeStart op: got %d", start[0])
	}
	if got := binary.LittleEndian.Uint32(start[4:8]); got != 12345 {
		t.Fatalf("EncodeStart size: got %d, want 12345", got)
	}
	if !bytes.Equal(start[8:18], []byte("estate.map")) || start[18] != 0 {
		t.Fatalf("EncodeStart name: got %q", start[8:20])
	}

	pkt := EncodePacket(42, []byte{0xAA, 0xBB, 0xCC})
	if len(pkt) != 9 {
		t.Fatalf("EncodePacket len: got %d, want 9", len(pkt))
	}
	if pkt[0] != byte(netmsg.MSG_MAP_SEND_PACKET) || pkt[1] != 0 {
		t.Fatalf("EncodePacket header: got %x", pkt[:2])
	}
	if seq := binary.LittleEndian.Uint16(pkt[2:4]); seq != 42 {
		t.Fatalf("EncodePacket seq: got %d, want 42", seq)
	}
	if sz := binary.LittleEndian.Uint16(pkt[4:6]); sz != 3 {
		t.Fatalf("EncodePacket size: got %d, want 3", sz)
	}
	if !bytes.Equal(pkt[6:], []byte{0xAA, 0xBB, 0xCC}) {
		t.Fatalf("EncodePacket payload: got %x", pkt[6:])
	}
}

func TestChunkSequencingAndCopyIsolation(t *testing.T) {
	// 2 full chunks + 1 partial chunk = 1024 + 100 = 1124 bytes.
	shared := make([]byte, PacketSize*2+100)
	for i := range shared {
		shared[i] = byte(i % 251)
	}
	origCopy := append([]byte{}, shared...)

	var tr Transfer
	tr.Reset()
	if already := tr.StartShared(len(shared), 10*time.Second); already {
		t.Fatalf("expected fresh transfer not to be alreadyActive")
	}
	if already := tr.StartShared(len(shared), 11*time.Second); !already {
		t.Fatalf("expected second StartShared to report alreadyActive")
	}

	var reassembled bytes.Buffer
	// Step 1: emits start packet + chunk 1 (512 bytes).
	startPkt, chunk1, done := tr.NextStep("bunker.map", shared)
	if startPkt == nil || done {
		t.Fatalf("step 1: startPkt=%v done=%v", startPkt != nil, done)
	}
	if seq := binary.LittleEndian.Uint16(chunk1[2:4]); seq != 1 {
		t.Fatalf("step 1 seq: got %d, want 1", seq)
	}
	if sz := binary.LittleEndian.Uint16(chunk1[4:6]); sz != PacketSize {
		t.Fatalf("step 1 size: got %d, want %d", sz, PacketSize)
	}
	reassembled.Write(chunk1[6:])

	// Copy into own buffer mid-transfer, then overwrite shared buffer to simulate map change.
	tr.CopyFrom(shared)
	for i := range shared {
		shared[i] = 0xFF
	}

	// Step 2: no start packet, chunk 2 (512 bytes) comes from own buffer.
	startPkt, chunk2, done := tr.NextStep("bunker.map", shared)
	if startPkt != nil || done {
		t.Fatalf("step 2: startPkt=%v done=%v", startPkt != nil, done)
	}
	if seq := binary.LittleEndian.Uint16(chunk2[2:4]); seq != 2 {
		t.Fatalf("step 2 seq: got %d, want 2", seq)
	}
	reassembled.Write(chunk2[6:])

	// Step 3: final partial chunk (100 bytes), done=true.
	startPkt, chunk3, done := tr.NextStep("bunker.map", shared)
	if startPkt != nil || !done {
		t.Fatalf("step 3: startPkt=%v done=%v", startPkt != nil, done)
	}
	if seq := binary.LittleEndian.Uint16(chunk3[2:4]); seq != 3 {
		t.Fatalf("step 3 seq: got %d, want 3", seq)
	}
	if sz := binary.LittleEndian.Uint16(chunk3[4:6]); sz != 100 {
		t.Fatalf("step 3 size: got %d, want 100", sz)
	}
	reassembled.Write(chunk3[6:])

	if !bytes.Equal(reassembled.Bytes(), origCopy) {
		t.Fatalf("reassembled payload does not match original data")
	}

	sent, pkts, speed, elapsed := tr.Stats(12 * time.Second)
	if sent != len(origCopy) || pkts != 3 || elapsed != 2 || speed != len(origCopy)/2 {
		t.Fatalf("unexpected stats: sent=%d pkts=%d speed=%d elapsed=%d", sent, pkts, speed, elapsed)
	}

	// Zero elapsed duration falls back to DataSize.
	_, _, speedZero, elapsedZero := tr.Stats(10 * time.Second)
	if speedZero != len(origCopy) || elapsedZero != 0 {
		t.Fatalf("unexpected zero-duration stats: speed=%d elapsed=%d", speedZero, elapsedZero)
	}
}

func TestExactMultipleChunkBoundary(t *testing.T) {
	data := make([]byte, PacketSize)
	for i := range data {
		data[i] = byte(i)
	}
	var tr Transfer
	tr.Reset()
	tr.StartShared(len(data), 0)

	startPkt, chunk, done := tr.NextStep("exact.map", data)
	if startPkt == nil || !done {
		t.Fatalf("expected single-chunk exact transfer to complete immediately: start=%v done=%v", startPkt != nil, done)
	}
	if !bytes.Equal(chunk[6:], data) {
		t.Fatalf("payload mismatch on exact boundary")
	}
}
