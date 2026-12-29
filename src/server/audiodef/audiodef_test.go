package audiodef

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
)

type memReader struct {
	data []byte
	pos  int
}

func (m *memReader) Skip(n int) {
	m.pos += n
}

func (m *memReader) ReadU8() uint8 {
	if m.pos >= len(m.data) {
		return 0
	}
	v := m.data[m.pos]
	m.pos++
	return v
}

func (m *memReader) ReadU16() uint16 {
	if m.pos+2 > len(m.data) {
		m.pos = len(m.data)
		return 0
	}
	v := binary.LittleEndian.Uint16(m.data[m.pos:])
	m.pos += 2
	return v
}

func (m *memReader) ReadI16() int16 {
	return int16(m.ReadU16())
}

func (m *memReader) ReadU32() uint32 {
	if m.pos+4 > len(m.data) {
		m.pos = len(m.data)
		return 0
	}
	v := binary.LittleEndian.Uint32(m.data[m.pos:])
	m.pos += 4
	return v
}

func (m *memReader) ReadString8() (string, error) {
	if m.pos >= len(m.data) {
		return "", io.EOF
	}
	n := int(m.data[m.pos])
	m.pos++
	if m.pos+n > len(m.data) {
		return "", io.ErrUnexpectedEOF
	}
	s := string(m.data[m.pos : m.pos+n])
	m.pos += n
	return s, nil
}

func writeStr8(b *bytes.Buffer, s string) {
	b.WriteByte(byte(len(s)))
	b.WriteString(s)
}

func TestReadAUDKnownUnknownRepeatedAndScaling(t *testing.T) {
	var buf bytes.Buffer
	// 3 records: known with dist > 0, unknown sound, repeated known with dist <= 0.
	binary.Write(&buf, binary.LittleEndian, uint32(3))

	// Record 1: known sound, flags=0x1234, field8=7, dist=20 (scaled to 300), field20=4, 2 samples.
	knownName := sound.SoundHitWoodBreakable.String()
	writeStr8(&buf, knownName)
	binary.Write(&buf, binary.LittleEndian, uint16(0x1234))
	buf.WriteByte(7)
	binary.Write(&buf, binary.LittleEndian, int16(20))
	buf.WriteByte(4)
	buf.Write([]byte{0xaa, 0xbb, 0xcc}) // 3 skipped bytes
	writeStr8(&buf, "sample1.wav")
	writeStr8(&buf, "sample2.wav")
	buf.WriteByte(0)

	// Record 2: unknown sound should be skipped cleanly.
	writeStr8(&buf, "DoesNotExistSound")
	buf.Write(make([]byte, 9))
	writeStr8(&buf, "ignored.wav")
	buf.WriteByte(0)

	// Record 3: repeated known sound with dist=0 (keeps previous MaxDist=300), adds 1 sample.
	writeStr8(&buf, knownName)
	binary.Write(&buf, binary.LittleEndian, uint16(0x0005))
	buf.WriteByte(9)
	binary.Write(&buf, binary.LittleEndian, int16(0))
	buf.WriteByte(2)
	buf.Write([]byte{1, 2, 3})
	writeStr8(&buf, "sample3.wav")
	buf.WriteByte(0)

	defs := New()
	r := &memReader{data: buf.Bytes()}
	if err := defs.ReadAUD(r); err != nil {
		t.Fatalf("ReadAUD failed: %v", err)
	}
	if r.pos != len(r.data) {
		t.Fatalf("ReadAUD consumed %d of %d bytes", r.pos, len(r.data))
	}

	got := defs.Lookup(sound.SoundHitWoodBreakable)
	want := Definition{
		MaxDist: 300, // preserved from record 1 because record 3 had dist <= 0
		Flags:   0x0005,
		Field8:  9,
		Field12: 3, // accumulated across repeated records
		Field16: 2,
		Field20: 2,
	}
	if got != want {
		t.Fatalf("Lookup = %+v, want %+v", got, want)
	}
}

func TestReadAUDEmptyAndTruncated(t *testing.T) {
	defs := New()
	var empty bytes.Buffer
	binary.Write(&empty, binary.LittleEndian, uint32(0))
	if err := defs.ReadAUD(&memReader{data: empty.Bytes()}); err != nil {
		t.Fatalf("empty ReadAUD failed: %v", err)
	}

	// Count=1 but no string data -> error.
	var trunc bytes.Buffer
	binary.Write(&trunc, binary.LittleEndian, uint32(1))
	if err := defs.ReadAUD(&memReader{data: trunc.Bytes()}); err == nil {
		t.Fatalf("expected error on truncated AUD")
	}
}

func TestReadAVNTAllFieldsUnknownAndError(t *testing.T) {
	defs := New()
	id := sound.SoundHitMetalBreakable

	var buf bytes.Buffer
	writeStr8(&buf, id.String())
	buf.Write([]byte{1, 0xff})                                // skip 1
	buf.Write([]byte{2, 0x10})                                // Field16 = 0x10
	buf.Write([]byte{3, 12})                                  // Field8 = 12
	buf.Write([]byte{4, 5})                                   // Field20 = 5
	buf.Write([]byte{5, 0xee})                                // skip 1
	buf.Write([]byte{6, 0x01, 0x02})                          // skip 2
	buf.WriteByte(7)                                          // sample list (2 entries)
	writeStr8(&buf, "a.wav")
	writeStr8(&buf, "b.wav")
	buf.WriteByte(0)
	buf.Write(append([]byte{8}, make([]byte, 8)...))          // skip 8
	buf.WriteByte(9)                                          // MaxDist = 15 * 40 = 600 -> test 50 = 750
	binary.Write(&buf, binary.LittleEndian, uint16(50))
	buf.WriteByte(10)                                         // Flags = 0x4321
	binary.Write(&buf, binary.LittleEndian, uint16(0x4321))
	buf.WriteByte(0)                                          // terminator

	r := &memReader{data: buf.Bytes()}
	if err := defs.ReadAVNT(r); err != nil {
		t.Fatalf("ReadAVNT failed: %v", err)
	}
	if r.pos != len(r.data) {
		t.Fatalf("ReadAVNT consumed %d of %d bytes", r.pos, len(r.data))
	}
	got := defs.Lookup(id)
	want := Definition{
		MaxDist: 750,
		Flags:   0x4321,
		Field8:  12,
		Field12: 2,
		Field16: 0x10,
		Field20: 5,
	}
	if got != want {
		t.Fatalf("Lookup = %+v, want %+v", got, want)
	}

	// Unknown sound with tag 7 should skip without panicking.
	var unk bytes.Buffer
	writeStr8(&unk, "UnknownSoundName")
	unk.WriteByte(7)
	writeStr8(&unk, "x.wav")
	unk.WriteByte(0)
	unk.WriteByte(9)
	binary.Write(&unk, binary.LittleEndian, uint16(10))
	unk.WriteByte(0)
	if err := defs.ReadAVNT(&memReader{data: unk.Bytes()}); err != nil {
		t.Fatalf("ReadAVNT unknown failed: %v", err)
	}

	// Unknown field tag returns error.
	var bad bytes.Buffer
	writeStr8(&bad, id.String())
	bad.WriteByte(99)
	if err := defs.ReadAVNT(&memReader{data: bad.Bytes()}); err == nil {
		t.Fatalf("expected error on unknown AVNT field type")
	}
}
