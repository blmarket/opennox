package mapsend

import (
	"encoding/binary"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	PacketSize      = 512
	StartPacketSize = 88
)

func EncodeAbort(errCode byte) [2]byte {
	return [2]byte{
		byte(netmsg.MSG_MAP_SEND_ABORT),
		errCode,
	}
}

func EncodeStart(mapName string, dataSize int) [StartPacketSize]byte {
	var buf [StartPacketSize]byte
	buf[0] = byte(netmsg.MSG_MAP_SEND_START)
	binary.LittleEndian.PutUint32(buf[4:], uint32(dataSize))
	copy(buf[8:], mapName)
	return buf
}

func EncodePacket(seq uint16, chunk []byte) []byte {
	packet := make([]byte, 6+len(chunk))
	packet[0] = byte(netmsg.MSG_MAP_SEND_PACKET)
	binary.LittleEndian.PutUint16(packet[2:], seq)
	binary.LittleEndian.PutUint16(packet[4:], uint16(len(chunk)))
	copy(packet[6:], chunk)
	return packet
}

type Transfer struct {
	Active    bool
	OwnBuffer bool
	Data      []byte
	DataSize  int
	Sequence  uint32
	SentSize  int
	Start     time.Duration
}

func (t *Transfer) Reset() {
	*t = Transfer{
		Sequence: 1,
	}
}

func (t *Transfer) StartShared(dataSize int, now time.Duration) (alreadyActive bool) {
	if t.Active {
		return true
	}
	t.Active = true
	t.DataSize = dataSize
	t.Sequence = 1
	t.SentSize = 0
	t.Start = now
	return false
}

func (t *Transfer) CopyFrom(shared []byte) {
	data := make([]byte, len(shared))
	copy(data, shared)
	t.Data = data
	t.OwnBuffer = true
	t.DataSize = len(data)
}

func (t *Transfer) NextStep(mapName string, shared []byte) (startPkt []byte, chunkPkt []byte, done bool) {
	if t.SentSize == 0 {
		sb := EncodeStart(mapName, t.DataSize)
		startPkt = sb[:]
	}
	psz := PacketSize
	if dsz := t.DataSize - t.SentSize; psz >= dsz {
		psz = dsz
	}
	var src []byte
	if t.OwnBuffer {
		src = t.Data[t.SentSize:]
	} else {
		src = shared[t.SentSize:]
	}
	chunkPkt = EncodePacket(uint16(t.Sequence), src[:psz])
	t.Sequence++
	t.SentSize += psz
	if t.SentSize < t.DataSize {
		t.Active = true
		return startPkt, chunkPkt, false
	}
	return startPkt, chunkPkt, true
}

func (t *Transfer) Stats(now time.Duration) (sent int, packets uint32, speed int, elapsedSec int) {
	sec := (now - t.Start).Seconds()
	if sec != 0 {
		speed = int(float64(t.DataSize) / sec)
	} else {
		speed = t.DataSize
	}
	return t.SentSize, t.Sequence - 1, speed, int(sec)
}
