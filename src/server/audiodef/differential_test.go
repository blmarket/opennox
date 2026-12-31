package audiodef

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
)

type diffReader struct {
	data []byte
	pos  int
}

func (r *diffReader) Skip(n int) {
	r.pos += n
}

func (r *diffReader) ReadU8() uint8 {
	if r.pos >= len(r.data) {
		return 0
	}
	v := r.data[r.pos]
	r.pos++
	return v
}

func (r *diffReader) ReadU16() uint16 {
	if r.pos+2 > len(r.data) {
		r.pos = len(r.data)
		return 0
	}
	v := binary.LittleEndian.Uint16(r.data[r.pos:])
	r.pos += 2
	return v
}

func (r *diffReader) ReadI16() int16 {
	return int16(r.ReadU16())
}

func (r *diffReader) ReadU32() uint32 {
	if r.pos+4 > len(r.data) {
		r.pos = len(r.data)
		return 0
	}
	v := binary.LittleEndian.Uint32(r.data[r.pos:])
	r.pos += 4
	return v
}

func (r *diffReader) ReadString8() (string, error) {
	if r.pos >= len(r.data) {
		return "", io.EOF
	}
	n := int(r.data[r.pos])
	r.pos++
	if r.pos+n > len(r.data) {
		return "", io.ErrUnexpectedEOF
	}
	s := string(r.data[r.pos : r.pos+n])
	r.pos += n
	return s, nil
}

func diffWriteStr8(b *bytes.Buffer, s string) {
	b.WriteByte(byte(len(s)))
	b.WriteString(s)
}

func TestDifferentialNewResetAndLookup(t *testing.T) {
	defs := New()

	// Out-of-range IDs return zero Definition.
	if got := defs.Lookup(sound.ID(-1)); got != (Definition{}) {
		t.Fatalf("Lookup(-1) = %+v, want zero", got)
	}
	if got := defs.Lookup(sound.ID(MaxSounds)); got != (Definition{}) {
		t.Fatalf("Lookup(MaxSounds) = %+v, want zero", got)
	}

	// Entries 0..MaxSounds-2 default to DefaultMaxDist; last slot stays zero.
	id := sound.SoundHitWoodBreakable
	if got := defs.Lookup(id); got != (Definition{MaxDist: DefaultMaxDist}) {
		t.Fatalf("initial Lookup(%v) = %+v, want MaxDist=%d", id, got, DefaultMaxDist)
	}
	if got := defs.Lookup(sound.ID(MaxSounds - 1)); got != (Definition{}) {
		t.Fatalf("last slot = %+v, want zero", got)
	}

	// Mutate via ReadAVNT, then verify Reset preserves Flags and resets everything else.
	var buf bytes.Buffer
	diffWriteStr8(&buf, id.String())
	buf.Write([]byte{2, 9, 3, 8, 4, 7})
	buf.WriteByte(9)
	binary.Write(&buf, binary.LittleEndian, uint16(100))
	buf.WriteByte(10)
	binary.Write(&buf, binary.LittleEndian, uint16(0xBEEF))
	buf.WriteByte(0)
	if err := defs.ReadAVNT(&diffReader{data: buf.Bytes()}); err != nil {
		t.Fatalf("ReadAVNT failed: %v", err)
	}

	defs.Reset()
	wantAfterReset := Definition{
		MaxDist: DefaultMaxDist,
		Flags:   0xBEEF,
	}
	if got := defs.Lookup(id); got != wantAfterReset {
		t.Fatalf("after Reset Lookup(%v) = %+v, want %+v", id, got, wantAfterReset)
	}
}

func TestDifferentialReadAUD(t *testing.T) {
	defs := New()

	// Count == 0 is a clean no-op.
	var empty bytes.Buffer
	binary.Write(&empty, binary.LittleEndian, uint32(0))
	if err := defs.ReadAUD(&diffReader{data: empty.Bytes()}); err != nil {
		t.Fatalf("ReadAUD(0) failed: %v", err)
	}

	// Count == 3: known with positive dist, unknown sound, known with negative dist.
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint32(3))

	id := sound.SoundHitStoneBreakable
	diffWriteStr8(&buf, id.String())
	binary.Write(&buf, binary.LittleEndian, uint16(0x0123))
	buf.WriteByte(11)
	binary.Write(&buf, binary.LittleEndian, int16(30)) // MaxDist = 15 * 30 = 450
	buf.WriteByte(6)
	buf.Write([]byte{0xde, 0xad, 0xbe})
	diffWriteStr8(&buf, "s1.wav")
	diffWriteStr8(&buf, "s2.wav")
	buf.WriteByte(0)

	// Unknown sound with samples must be skipped completely.
	diffWriteStr8(&buf, "NonExistentSoundXYZ")
	buf.Write(make([]byte, 9))
	diffWriteStr8(&buf, "skip1.wav")
	diffWriteStr8(&buf, "skip2.wav")
	buf.WriteByte(0)

	// Repeated known sound with negative dist preserves MaxDist=450 and increments Field12.
	diffWriteStr8(&buf, id.String())
	binary.Write(&buf, binary.LittleEndian, uint16(0x0456))
	buf.WriteByte(15)
	binary.Write(&buf, binary.LittleEndian, int16(-5))
	buf.WriteByte(9)
	buf.Write([]byte{1, 2, 3})
	diffWriteStr8(&buf, "s3.wav")
	buf.WriteByte(0)

	r := &diffReader{data: buf.Bytes()}
	if err := defs.ReadAUD(r); err != nil {
		t.Fatalf("ReadAUD failed: %v", err)
	}
	if r.pos != len(r.data) {
		t.Fatalf("ReadAUD consumed %d/%d bytes", r.pos, len(r.data))
	}

	want := Definition{
		MaxDist: 450,
		Flags:   0x0456,
		Field8:  15,
		Field12: 3,
		Field16: 2,
		Field20: 9,
	}
	if got := defs.Lookup(id); got != want {
		t.Fatalf("Lookup(%v) = %+v, want %+v", id, got, want)
	}

	// Truncated AUD record returns ReadString8 error.
	var trunc bytes.Buffer
	binary.Write(&trunc, binary.LittleEndian, uint32(1))
	trunc.WriteByte(10) // claims 10-byte string but EOF
	if err := defs.ReadAUD(&diffReader{data: trunc.Bytes()}); err == nil {
		t.Fatalf("expected error on truncated ReadAUD")
	}
}

func TestDifferentialReadAVNT(t *testing.T) {
	defs := New()
	id := sound.SoundHitMetalBreakable

	buildAllTags := func(name string) []byte {
		var buf bytes.Buffer
		diffWriteStr8(&buf, name)
		buf.Write([]byte{1, 0xaa})                      // skip 1
		buf.Write([]byte{2, 0x22})                      // Field16
		buf.Write([]byte{3, 0x33})                      // Field8
		buf.Write([]byte{4, 0x44})                      // Field20
		buf.Write([]byte{5, 0xbb})                      // skip 1
		buf.Write([]byte{6, 0x01, 0x02})                // skip 2
		buf.WriteByte(7)                                // sample list
		diffWriteStr8(&buf, "one.wav")
		diffWriteStr8(&buf, "two.wav")
		buf.WriteByte(0)
		buf.Write(append([]byte{8}, make([]byte, 8)...)) // skip 8
		buf.WriteByte(9)
		binary.Write(&buf, binary.LittleEndian, uint16(40)) // MaxDist = 15 * 40 = 600
		buf.WriteByte(10)
		binary.Write(&buf, binary.LittleEndian, uint16(0x789A))
		buf.WriteByte(0)
		return buf.Bytes()
	}

	// Known sound: all fields populated.
	r := &diffReader{data: buildAllTags(id.String())}
	if err := defs.ReadAVNT(r); err != nil {
		t.Fatalf("ReadAVNT(known) failed: %v", err)
	}
	if r.pos != len(r.data) {
		t.Fatalf("ReadAVNT(known) consumed %d/%d bytes", r.pos, len(r.data))
	}
	want := Definition{
		MaxDist: 600,
		Flags:   0x789A,
		Field8:  0x33,
		Field12: 2,
		Field16: 0x22,
		Field20: 0x44,
	}
	if got := defs.Lookup(id); got != want {
		t.Fatalf("Lookup(%v) = %+v, want %+v", id, got, want)
	}

	// Unknown sound: all tags parsed and skipped cleanly with p == nil.
	rUnk := &diffReader{data: buildAllTags("UnknownAVNTSound")}
	if err := defs.ReadAVNT(rUnk); err != nil {
		t.Fatalf("ReadAVNT(unknown) failed: %v", err)
	}
	if rUnk.pos != len(rUnk.data) {
		t.Fatalf("ReadAVNT(unknown) consumed %d/%d bytes", rUnk.pos, len(rUnk.data))
	}
	// Known entry remains intact.
	if got := defs.Lookup(id); got != want {
		t.Fatalf("Lookup(%v) mutated by unknown AVNT: %+v", id, got)
	}

	// ReadString8 error path.
	if err := defs.ReadAVNT(&diffReader{data: nil}); err == nil {
		t.Fatalf("expected error on empty AVNT reader")
	}

	// Unknown field tag error path.
	var bad bytes.Buffer
	diffWriteStr8(&bad, id.String())
	bad.WriteByte(42)
	if err := defs.ReadAVNT(&diffReader{data: bad.Bytes()}); err == nil {
		t.Fatalf("expected error on unknown AVNT field tag")
	}
}
