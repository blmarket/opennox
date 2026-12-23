package binfile

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func newTestMemFile(t *testing.T, payload []byte) *MemFile {
	t.Helper()
	buf, _ := alloc.Make([]byte{}, len(payload))
	copy(buf, payload)
	var ptr unsafe.Pointer
	if len(buf) > 0 {
		ptr = unsafe.Pointer(&buf[0])
	}
	mf := NewMemFile(ptr, len(payload))
	t.Cleanup(mf.Free)
	return mf
}

func TestMemFilePointerBoundsAndReads(t *testing.T) {
	if unsafe.Sizeof(MemFile{}) != 16 {
		t.Fatalf("MemFile size=%d want 16", unsafe.Sizeof(MemFile{}))
	}

	var raw bytes.Buffer
	raw.WriteByte(0xAB)
	raw.WriteByte(0xFE) // -2 as int8
	_ = binary.Write(&raw, binary.LittleEndian, uint16(0x1234))
	_ = binary.Write(&raw, binary.LittleEndian, int16(-1234))
	_ = binary.Write(&raw, binary.LittleEndian, uint32(0x89ABCDEF))
	_ = binary.Write(&raw, binary.LittleEndian, int32(-987654))
	_ = binary.Write(&raw, binary.LittleEndian, uint64(0x0102030405060708))
	raw.WriteByte(5)
	raw.WriteString("hello")
	_ = binary.Write(&raw, binary.LittleEndian, uint16(3))
	raw.WriteString("nox")
	// Pad to 8-byte alignment for ReadU64Align test.
	for raw.Len()%8 != 0 {
		raw.WriteByte(0xCC)
	}
	_ = binary.Write(&raw, binary.LittleEndian, uint64(0xDEADBEEFCAFEBABE))

	mf := newTestMemFile(t, raw.Bytes())
	if !bytes.Equal(mf.RawData(), raw.Bytes()) {
		t.Fatal("RawData mismatch")
	}
	if !bytes.Equal(mf.Data(), raw.Bytes()) {
		t.Fatal("initial Data mismatch")
	}
	if got := uintptr(mf.end) - uintptr(mf.data); int(got) != raw.Len() {
		t.Fatalf("end-data=%d want %d", got, raw.Len())
	}

	if got := mf.ReadU8(); got != 0xAB {
		t.Fatalf("ReadU8=0x%x want 0xAB", got)
	}
	if got := mf.ReadI8(); got != -2 {
		t.Fatalf("ReadI8=%d want -2", got)
	}
	if got := mf.ReadU16(); got != 0x1234 {
		t.Fatalf("ReadU16=0x%x want 0x1234", got)
	}
	if got := mf.ReadI16(); got != -1234 {
		t.Fatalf("ReadI16=%d want -1234", got)
	}
	if got := mf.ReadU32(); got != 0x89ABCDEF {
		t.Fatalf("ReadU32=0x%x want 0x89ABCDEF", got)
	}
	if got := mf.ReadI32(); got != -987654 {
		t.Fatalf("ReadI32=%d want -987654", got)
	}
	if got := mf.ReadU64(); got != 0x0102030405060708 {
		t.Fatalf("ReadU64=0x%x", got)
	}
	if s, err := mf.ReadString8(); err != nil || s != "hello" {
		t.Fatalf("ReadString8=(%q, %v) want (hello, nil)", s, err)
	}
	if s, err := mf.ReadString16(); err != nil || s != "nox" {
		t.Fatalf("ReadString16=(%q, %v) want (nox, nil)", s, err)
	}
	if got := mf.ReadU64Align(); got != 0xDEADBEEFCAFEBABE {
		t.Fatalf("ReadU64Align=0x%x want 0xDEADBEEFCAFEBABE", got)
	}
	if len(mf.Data()) != 0 {
		t.Fatalf("expected EOF, remaining=%d", len(mf.Data()))
	}
	if got := mf.ReadU8(); got != 0 {
		t.Fatalf("ReadU8 at EOF=%d want 0", got)
	}
	var one [1]byte
	if n, err := mf.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF=(%d, %v) want (0, EOF)", n, err)
	}
}

func TestMemFileSeekAndSkipBoundaries(t *testing.T) {
	payload := []byte{10, 20, 30, 40, 50, 60, 70, 80}
	mf := newTestMemFile(t, payload)

	pos, err := mf.Seek(-5, io.SeekStart)
	if err != nil || pos != 0 || mf.cur != mf.data {
		t.Fatalf("negative SeekStart: pos=%d err=%v", pos, err)
	}

	pos, err = mf.Seek(3, io.SeekStart)
	if err != nil || pos != 3 || mf.ReadU8() != 40 {
		t.Fatalf("SeekStart(3): pos=%d err=%v", pos, err)
	}

	pos, err = mf.Seek(2, io.SeekCurrent)
	if err != nil || pos != 6 || mf.ReadU8() != 70 {
		t.Fatalf("SeekCurrent(2): pos=%d err=%v", pos, err)
	}

	pos, err = mf.Seek(-2, io.SeekEnd)
	if err != nil || pos != 6 || mf.ReadU8() != 70 {
		t.Fatalf("SeekEnd(-2): pos=%d err=%v", pos, err)
	}

	pos, err = mf.Seek(100, io.SeekStart)
	if err != nil || pos != int64(len(payload)) || mf.cur != mf.end || mf.Data() != nil {
		t.Fatalf("past-end Seek: pos=%d err=%v cur==end:%v", pos, err, mf.cur == mf.end)
	}

	_, _ = mf.Seek(2, io.SeekStart)
	mf.Skip(3)
	if mf.offset() != 5 || mf.ReadU8() != 60 {
		t.Fatalf("Skip(3): offset=%d", mf.offset())
	}

	mf.Skip(999)
	if mf.cur != mf.end || mf.Data() != nil {
		t.Fatalf("overshoot Skip did not clamp to end")
	}

	// Nil-data MemFile safety.
	var zero MemFile
	if zero.RawData() != nil || zero.Data() != nil {
		t.Fatal("zero MemFile returned non-nil data")
	}
	zero.Skip(4)
}
