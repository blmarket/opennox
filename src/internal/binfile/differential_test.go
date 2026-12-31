package binfile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/internal/alloc"
)

type errSeeker struct {
	failOn int
	calls  int
	pos    int64
	size   int64
	err    error
}

func (s *errSeeker) Seek(off int64, whence int) (int64, error) {
	s.calls++
	if s.calls == s.failOn {
		return 0, s.err
	}
	switch whence {
	case io.SeekStart:
		s.pos = off
	case io.SeekCurrent:
		s.pos += off
	case io.SeekEnd:
		s.pos = s.size + off
	}
	return s.pos, nil
}

func TestDifferentialFileAndFileSize(t *testing.T) {
	seekErr := errors.New("seek failed")
	for failOn := 1; failOn <= 3; failOn++ {
		s := &errSeeker{failOn: failOn, size: 123, err: seekErr}
		if _, err := FileSize(s); !errors.Is(err, seekErr) {
			t.Fatalf("FileSize failOn=%d: got %v, want %v", failOn, err, seekErr)
		}
	}
	okSeeker := &errSeeker{pos: 10, size: 42}
	if sz, err := FileSize(okSeeker); err != nil || sz != 42 || okSeeker.pos != 10 {
		t.Fatalf("FileSize ok: sz=%d err=%v pos=%d, want 42/nil/10", sz, err, okSeeker.pos)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")

	rawF, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	tf := NewTextFile(rawF)
	if !tf.text {
		t.Fatal("NewTextFile did not set text=true")
	}
	if n, err := tf.Write([]byte("line1\r\n")); err != nil || n != 7 {
		t.Fatalf("Write: (%d, %v)", n, err)
	}
	if n, err := tf.WriteString("line2\nlast"); err != nil || n != 10 {
		t.Fatalf("WriteString: (%d, %v)", n, err)
	}
	if err := tf.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Open with NewFile and exercise Size, Read, buffered ReadString (\r\n, \n, EOF),
	// buffered Read, buffered Seek (SeekCurrent & SeekStart), buffered Write/WriteString panics,
	// and error paths on closed underlying file.
	rawF, err = os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	f := NewFile(rawF)
	if sz, err := f.Size(); err != nil || sz != 17 {
		t.Fatalf("Size = (%d, %v), want (17, nil)", sz, err)
	}

	// Unbuffered Read.
	var hdr [2]byte
	if n, err := f.Read(hdr[:]); err != nil || n != 2 || string(hdr[:]) != "li" {
		t.Fatalf("unbuffered Read = (%q, %v)", hdr[:n], err)
	}
	if pos, err := f.Seek(0, io.SeekStart); err != nil || pos != 0 {
		t.Fatalf("SeekStart(0) = (%d, %v)", pos, err)
	}

	// ReadString enables buffering and normalizes \r\n -> \n.
	line, err := f.ReadString()
	if err != nil || string(line) != "line1\n" {
		t.Fatalf("ReadString #1 = (%q, %v), want (\"line1\\n\", nil)", line, err)
	}
	// Second ReadString hits enableBuffer early return (f.buf != nil).
	line, err = f.ReadString()
	if err != nil || string(line) != "line2\n" {
		t.Fatalf("ReadString #2 = (%q, %v), want (\"line2\\n\", nil)", line, err)
	}
	// Buffered Read while f.buf != nil.
	var one [1]byte
	if n, err := f.Read(one[:]); err != nil || n != 1 || one[0] != 'l' {
		t.Fatalf("buffered Read = (%q, %v), want ('l', nil)", one[:n], err)
	}
	// Write and WriteString panic on buffered file.
	expectPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("%s: expected panic, got none", name)
			}
		}()
		fn()
	}
	expectPanic("Write buffered", func() { _, _ = f.Write([]byte("x")) })
	expectPanic("WriteString buffered", func() { _, _ = f.WriteString("x") })

	// Buffered Seek with SeekCurrent adjusts for buffered bytes and clears buffer.
	pos, err := f.Seek(0, io.SeekCurrent)
	if err != nil || pos != 14 {
		t.Fatalf("buffered SeekCurrent = (%d, %v), want (14, nil)", pos, err)
	}
	// Re-enable buffer via ReadString to reach EOF with trailing bytes.
	line, err = f.ReadString()
	if err != io.EOF || string(line) != "ast" {
		t.Fatalf("ReadString EOF = (%q, %v), want (\"ast\", io.EOF)", line, err)
	}
	// Buffered Seek with SeekStart (non-SeekCurrent branch when f.buf != nil).
	pos, err = f.Seek(0, io.SeekStart)
	if err != nil || pos != 0 {
		t.Fatalf("buffered SeekStart = (%d, %v), want (0, nil)", pos, err)
	}
	// Enable buffer and Close with f.buf != nil.
	f.enableBuffer()
	if err := f.Close(); err != nil {
		t.Fatalf("Close buffered: %v", err)
	}

	// Closed file error paths for Size and ReadString.
	if _, err := f.Size(); err == nil || f.Err == nil {
		t.Fatalf("Size on closed file: err=%v f.Err=%v, want non-nil", err, f.Err)
	}
	if _, err := f.ReadString(); err == nil {
		t.Fatal("ReadString on closed file succeeded, want error")
	}
}

func TestDifferentialBinfileLifecycleAndModes(t *testing.T) {
	dir := t.TempDir()
	plainPath := filepath.Join(dir, "plain.bin")
	cryptPath := filepath.Join(dir, "crypt.bin")

	// Open errors: invalid mode, missing read-only, missing read-write, bad write-only dir.
	if _, err := BinfileOpen(plainPath, Mode(99)); err == nil {
		t.Fatal("BinfileOpen invalid mode succeeded")
	}
	if _, err := BinfileOpen(filepath.Join(dir, "missing"), ReadOnly); err == nil {
		t.Fatal("BinfileOpen missing ReadOnly succeeded")
	}
	if _, err := BinfileOpen(filepath.Join(dir, "missing"), ReadWrite); err == nil {
		t.Fatal("BinfileOpen missing ReadWrite succeeded")
	}
	if _, err := BinfileOpen(filepath.Join(dir, "no-such-dir", "x"), WriteOnly); err == nil {
		t.Fatal("BinfileOpen bad WriteOnly dir succeeded")
	}

	// Plain (unencrypted) WriteOnly -> ReadOnly round trip.
	bw, err := BinfileOpen(plainPath, WriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	if bw.Mode() != WriteOnly {
		t.Fatalf("Mode = %v, want WriteOnly", bw.Mode())
	}
	if bw.flags() != "" {
		t.Fatalf("plain flags = %q, want empty", bw.flags())
	}
	if _, err := bw.Write([]byte("\n\nhello world!")); err != nil {
		t.Fatal(err)
	}
	if got := bw.Written(); got != 14 {
		t.Fatalf("plain Written = %d, want 14", got)
	}
	// FileSeek on non-ReadOnly: off != 0 is a no-op, off == 0 seeks to end.
	if err := bw.FileSeek(5, io.SeekStart); err != nil {
		t.Fatalf("FileSeek(5) on writer: %v", err)
	}
	if err := bw.FileSeek(0, io.SeekStart); err != nil {
		t.Fatalf("FileSeek(0) on writer: %v", err)
	}
	// ReadAligned without read/full cipher returns error.
	if _, err := bw.ReadAligned(make([]byte, 8)); err == nil {
		t.Fatal("ReadAligned on writer succeeded, want error")
	}
	if err := bw.Close(); err != nil {
		t.Fatal(err)
	}

	// Plain ReadOnly + SkipLine (including '\n', non-'\n', EOF, and error on closed file).
	br, err := BinfileOpen(plainPath, ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := br.SkipLine(); err != nil {
		t.Fatalf("SkipLine: %v", err)
	}
	// After skipping "\n\n" and reading 'h', remaining starts with "ello".
	var rest [4]byte
	if n, err := br.Read(rest[:]); err != nil || n != 4 || string(rest[:]) != "ello" {
		t.Fatalf("Read after SkipLine = (%q, %v), want (\"ello\", nil)", rest[:n], err)
	}
	// Seek to end and SkipLine hits io.EOF cleanly.
	if err := br.FileSeek(0, io.SeekEnd); err != nil {
		t.Fatal(err)
	}
	if err := br.SkipLine(); err != nil {
		t.Fatalf("SkipLine at EOF = %v, want nil", err)
	}
	if err := br.Close(); err != nil {
		t.Fatal(err)
	}
	// SkipLine on closed file returns non-EOF error.
	if err := br.SkipLine(); err == nil {
		t.Fatal("SkipLine on closed file succeeded, want error")
	}

	// Encrypted WriteOnly: SetKey, flags, Write, Written, Seek error, FileFlush, WriteUint32At.
	t.Cleanup(func() {
		delete(ciphers, crypt.SoundSetBin)
	})
	delete(ciphers, crypt.SoundSetBin)

	cw, err := BinfileOpen(cryptPath, WriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := cw.SetKey(99999); err == nil {
		t.Fatal("SetKey invalid key on WriteOnly succeeded")
	}
	if err := cw.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatalf("SetKey WriteOnly: %v", err)
	}
	if cw.flags() != "W" {
		t.Fatalf("flags = %q, want W", cw.flags())
	}
	if _, err := cw.Seek(0, io.SeekStart); err == nil {
		t.Fatal("Seek on encrypted writer succeeded, want error")
	}
	if _, err := cw.Write([]byte("ABCDEFGH")); err != nil {
		t.Fatal(err)
	}
	if _, err := cw.Write([]byte("1234")); err != nil {
		t.Fatal(err)
	}
	if got := cw.Written(); got != 12 {
		t.Fatalf("encrypted Written = %d, want 12", got)
	}
	// FileFlush flushes padded block (to 16) and writes empty block (to 24).
	offEmpty, err := cw.FileFlush()
	if err != nil || offEmpty != 16 {
		t.Fatalf("FileFlush = (%d, %v), want (16, nil)", offEmpty, err)
	}
	// WriteUint32At with negative offset is a no-op.
	if err := cw.WriteUint32At(0x11223344, -1); err != nil {
		t.Fatalf("WriteUint32At(-1): %v", err)
	}
	// First WriteUint32At populates cipher cache; second hits cached cipher.
	if err := cw.WriteUint32At(0x11223344, offEmpty); err != nil {
		t.Fatalf("WriteUint32At #1: %v", err)
	}
	if err := cw.WriteUint32At(0x55667788, offEmpty); err != nil {
		t.Fatalf("WriteUint32At #2: %v", err)
	}
	// WriteUint32At with invalid key returns cipher error.
	savedKey := cw.key
	cw.key = 99999
	if err := cw.WriteUint32At(1, 0); err == nil {
		t.Fatal("WriteUint32At invalid key succeeded, want error")
	}
	cw.key = savedKey
	if err := cw.Close(); err != nil {
		t.Fatal(err)
	}

	// Encrypted ReadOnly: SetKey, flags, Read, ReadAligned, Seek, FileSeek EOF suppression, SetKey(-1).
	cr, err := BinfileOpen(cryptPath, ReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := cr.SetKey(99999); err == nil {
		t.Fatal("SetKey invalid key on ReadOnly succeeded")
	}
	if err := cr.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatal(err)
	}
	if cr.flags() != "R" {
		t.Fatalf("flags = %q, want R", cr.flags())
	}
	var head [8]byte
	if n, err := cr.Read(head[:]); err != nil || n != 8 || string(head[:]) != "ABCDEFGH" {
		t.Fatalf("encrypted Read = (%q, %v)", head[:n], err)
	}
	if _, err := cr.Seek(16, io.SeekStart); err != nil {
		t.Fatalf("encrypted Seek(16): %v", err)
	}
	var aligned [8]byte
	if n, err := cr.ReadAligned(aligned[:]); err != nil || n != 8 {
		t.Fatalf("ReadAligned = (%d, %v)", n, err)
	}
	if got := binary.LittleEndian.Uint32(aligned[:4]); got != 0x55667788 {
		t.Fatalf("WriteUint32At round-trip = 0x%x, want 0x55667788", got)
	}
	// Unaligned seek past EOF triggers crypt.Reader io.EOF, which FileSeek maps to nil.
	if err := cr.FileSeek(25, io.SeekStart); err != nil {
		t.Fatalf("FileSeek past EOF = %v, want nil", err)
	}
	// SetKey(-1) clears cipher via close().
	if err := cr.SetKey(-1); err != nil {
		t.Fatalf("SetKey(-1): %v", err)
	}
	if cr.flags() != "" {
		t.Fatalf("flags after SetKey(-1) = %q, want empty", cr.flags())
	}
	if err := cr.Close(); err != nil {
		t.Fatal(err)
	}

	// Encrypted ReadWrite: SetKey, flags, Read, ReadAligned, Write, Written, Seek, FileFlush, Close.
	crw, err := BinfileOpen(cryptPath, ReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := crw.SetKey(99999); err == nil {
		t.Fatal("SetKey invalid key on ReadWrite succeeded")
	}
	if err := crw.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatal(err)
	}
	if crw.flags() != "RW" {
		t.Fatalf("flags = %q, want RW", crw.flags())
	}
	var rwBuf [8]byte
	if n, err := crw.Read(rwBuf[:]); err != nil || n != 8 || string(rwBuf[:]) != "ABCDEFGH" {
		t.Fatalf("RW Read = (%q, %v)", rwBuf[:n], err)
	}
	if _, err := crw.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if n, err := crw.ReadAligned(rwBuf[:]); err != nil || n != 8 || string(rwBuf[:]) != "ABCDEFGH" {
		t.Fatalf("RW ReadAligned = (%q, %v)", rwBuf[:n], err)
	}
	if _, err := crw.Seek(0, io.SeekEnd); err != nil {
		t.Fatal(err)
	}
	if _, err := crw.Write([]byte("XYZ!")); err != nil {
		t.Fatal(err)
	}
	if got := crw.Written(); got <= 0 {
		t.Fatalf("RW Written = %d, want > 0", got)
	}
	if _, err := crw.FileFlush(); err != nil {
		t.Fatalf("RW FileFlush: %v", err)
	}
	if err := crw.Close(); err != nil {
		t.Fatal(err)
	}

	// SetKey nil receiver and unsupported mode.
	var nilBin *Binfile
	if err := nilBin.SetKey(crypt.SoundSetBin); err == nil {
		t.Fatal("nil Binfile SetKey succeeded")
	}
	badMode := &Binfile{mode: Mode(99)}
	if err := badMode.SetKey(crypt.SoundSetBin); err == nil {
		t.Fatal("unsupported mode SetKey succeeded")
	}
}

func TestDifferentialBinfileCloseAndFlushErrors(t *testing.T) {
	dir := t.TempDir()

	// 1) WriteOnly close() error & File.Close() propagating f.Bin.close() error.
	p1 := filepath.Join(dir, "w_err.bin")
	bw, err := BinfileOpen(p1, WriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := bw.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatal(err)
	}
	if _, err := bw.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	// Close underlying os.File so buffered flush fails inside Close().
	_ = bw.File.File.Close()
	if err := bw.Close(); err == nil {
		t.Fatal("WriteOnly Close after underlying close succeeded, want error")
	}

	// 2) ReadWrite close() error.
	p2 := filepath.Join(dir, "rw_err.bin")
	if err := os.WriteFile(p2, make([]byte, 16), 0o600); err != nil {
		t.Fatal(err)
	}
	brw, err := BinfileOpen(p2, ReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := brw.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatal(err)
	}
	if _, err := brw.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	_ = brw.File.File.Close()
	if err := brw.Close(); err == nil {
		t.Fatal("ReadWrite Close after underlying close succeeded, want error")
	}

	// 3) FileFlush error during Flush() (partial buffered block, underlying file closed).
	p3 := filepath.Join(dir, "flush_err1.bin")
	bf1, err := BinfileOpen(p3, WriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := bf1.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatal(err)
	}
	if _, err := bf1.Write([]byte("123")); err != nil {
		t.Fatal(err)
	}
	_ = bf1.File.File.Close()
	if _, err := bf1.FileFlush(); err == nil || bf1.File.Err == nil {
		t.Fatalf("FileFlush Flush() error path: err=%v File.Err=%v, want non-nil", err, bf1.File.Err)
	}

	// 4) FileFlush error during WriteEmpty() (Flush is a no-op with 0 buffered bytes,
	//    then WriteEmpty writes to closed underlying file).
	p4 := filepath.Join(dir, "flush_err2.bin")
	bf2, err := BinfileOpen(p4, WriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := bf2.SetKey(crypt.SoundSetBin); err != nil {
		t.Fatal(err)
	}
	_ = bf2.File.File.Close()
	if _, err := bf2.FileFlush(); err == nil || bf2.File.Err == nil {
		t.Fatalf("FileFlush WriteEmpty() error path: err=%v File.Err=%v, want non-nil", err, bf2.File.Err)
	}
}

func TestDifferentialMemFileAndLoadMemFile(t *testing.T) {
	dir := t.TempDir()

	// LoadMemFile errors: missing file, invalid key, ReadFull error seam.
	if _, err := LoadMemFile(filepath.Join(dir, "missing.bin"), -1); err == nil {
		t.Fatal("LoadMemFile missing file succeeded")
	}
	plainPath := filepath.Join(dir, "data.bin")
	if err := os.WriteFile(plainPath, []byte("hello memfile!"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMemFile(plainPath, 99999); err == nil {
		t.Fatal("LoadMemFile invalid key succeeded")
	}

	readErr := errors.New("injected readfull failure")
	origReadFull := memFileReadFull
	t.Cleanup(func() { memFileReadFull = origReadFull })
	memFileReadFull = func(r io.Reader, buf []byte) (int, error) {
		return 0, readErr
	}
	if _, err := LoadMemFile(plainPath, -1); !errors.Is(err, readErr) {
		t.Fatalf("LoadMemFile read error = %v, want %v", err, readErr)
	}
	memFileReadFull = origReadFull

	// LoadMemFile on non-empty plain file.
	mf, err := LoadMemFile(plainPath, -1)
	if err != nil {
		t.Fatalf("LoadMemFile plain: %v", err)
	}
	if string(mf.RawData()) != "hello memfile!" {
		t.Fatalf("RawData = %q, want %q", mf.RawData(), "hello memfile!")
	}
	mf.Free()

	// Empty MemFile (ptr == nil, sz == 0).
	emptyMF := NewMemFile(nil, 0)
	if emptyMF.RawData() != nil || emptyMF.Data() != nil {
		t.Fatal("empty MemFile should return nil slices")
	}
	emptyMF.Free()

	// Exercise every MemFile reader, seeker, skipper, alignment, and error branch.
	var raw bytes.Buffer
	raw.WriteByte(0xAB)
	raw.WriteByte(0xFD) // -3 as int8
	_ = binary.Write(&raw, binary.LittleEndian, uint16(0x1234))
	_ = binary.Write(&raw, binary.LittleEndian, int16(-4321))
	_ = binary.Write(&raw, binary.LittleEndian, uint32(0x89ABCDEF))
	_ = binary.Write(&raw, binary.LittleEndian, int32(-123456))
	_ = binary.Write(&raw, binary.LittleEndian, uint64(0x0102030405060708))
	_ = binary.Write(&raw, binary.LittleEndian, int64(-0x0102030405060708))
	// SkipString8 payload: len=4 + "skip"
	raw.WriteByte(4)
	raw.WriteString("skip")
	// ReadBytes8 payload: len=3 + {7,8,9}
	raw.WriteByte(3)
	raw.Write([]byte{7, 8, 9})
	// ReadString8 payload: len=2 + "ok"
	raw.WriteByte(2)
	raw.WriteString("ok")
	// ReadString16 payload: len=3 + "nox"
	_ = binary.Write(&raw, binary.LittleEndian, uint16(3))
	raw.WriteString("nox")
	// Currently at offset: 1+1+2+2+4+4+8+8 + 5 + 4 + 3 + 5 = 47 (unaligned: 47 % 8 == 7).
	// Pad 1 byte to reach 48, then write two uint64s:
	// first ReadU64Align exercises over != 0, second exercises over == 0.
	raw.WriteByte(0xEE)
	_ = binary.Write(&raw, binary.LittleEndian, uint64(0xCAFEBABE12345678))
	_ = binary.Write(&raw, binary.LittleEndian, uint64(0xDEADBEEF87654321))

	buf, _ := alloc.Make([]byte{}, raw.Len())
	copy(buf, raw.Bytes())
	m := NewMemFile(unsafe.Pointer(&buf[0]), raw.Len())
	t.Cleanup(m.Free)

	if m.C() != unsafe.Pointer(m) {
		t.Fatal("C() pointer mismatch")
	}
	if m.ReadU8() != 0xAB {
		t.Fatal("ReadU8 mismatch")
	}
	if m.ReadI8() != -3 {
		t.Fatal("ReadI8 mismatch")
	}
	if m.ReadU16() != 0x1234 {
		t.Fatal("ReadU16 mismatch")
	}
	if m.ReadI16() != -4321 {
		t.Fatal("ReadI16 mismatch")
	}
	if m.ReadU32() != 0x89ABCDEF {
		t.Fatal("ReadU32 mismatch")
	}
	if m.ReadI32() != -123456 {
		t.Fatal("ReadI32 mismatch")
	}
	if m.ReadU64() != 0x0102030405060708 {
		t.Fatal("ReadU64 mismatch")
	}
	if m.ReadI64() != -0x0102030405060708 {
		t.Fatal("ReadI64 mismatch")
	}
	m.SkipString8()
	if b, err := m.ReadBytes8(); err != nil || !bytes.Equal(b, []byte{7, 8, 9}) {
		t.Fatalf("ReadBytes8 = (%v, %v)", b, err)
	}
	if s, err := m.ReadString8(); err != nil || s != "ok" {
		t.Fatalf("ReadString8 = (%q, %v)", s, err)
	}
	if s, err := m.ReadString16(); err != nil || s != "nox" {
		t.Fatalf("ReadString16 = (%q, %v)", s, err)
	}
	if got := m.ReadU64Align(); got != 0xCAFEBABE12345678 {
		t.Fatalf("ReadU64Align (unaligned) = 0x%x", got)
	}
	if got := m.ReadU64Align(); got != 0xDEADBEEF87654321 {
		t.Fatalf("ReadU64Align (aligned) = 0x%x", got)
	}

	// EOF behavior.
	if m.ReadU8() != 0 {
		t.Fatal("ReadU8 at EOF should be 0")
	}
	var one [1]byte
	if n, err := m.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF = (%d, %v)", n, err)
	}

	// Seek branches: SeekStart, SeekCurrent, SeekEnd, clamping (<0 and >=size), invalid whence panic.
	if pos, err := m.Seek(-10, io.SeekStart); err != nil || pos != 0 {
		t.Fatalf("Seek(-10, Start) = (%d, %v)", pos, err)
	}
	if pos, err := m.Seek(5, io.SeekStart); err != nil || pos != 5 {
		t.Fatalf("Seek(5, Start) = (%d, %v)", pos, err)
	}
	if pos, err := m.Seek(3, io.SeekCurrent); err != nil || pos != 8 {
		t.Fatalf("Seek(3, Current) = (%d, %v)", pos, err)
	}
	if pos, err := m.Seek(-2, io.SeekEnd); err != nil || pos != int64(raw.Len()-2) {
		t.Fatalf("Seek(-2, End) = (%d, %v)", pos, err)
	}
	if pos, err := m.Seek(1000, io.SeekStart); err != nil || pos != int64(raw.Len()) {
		t.Fatalf("Seek(1000, Start) = (%d, %v)", pos, err)
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("Seek with invalid whence did not panic")
			}
		}()
		_, _ = m.Seek(0, 99)
	}()

	// Skip branches: forward clamp, backward clamp (< 0), normal, nil data.
	m.Skip(-9999)
	if m.offset() != 0 {
		t.Fatalf("Skip(-9999) offset = %d, want 0", m.offset())
	}
	m.Skip(4)
	if m.offset() != 4 {
		t.Fatalf("Skip(4) offset = %d, want 4", m.offset())
	}
	m.Skip(9999)
	if m.offset() != raw.Len() {
		t.Fatalf("Skip(9999) offset = %d, want %d", m.offset(), raw.Len())
	}
	var zero MemFile
	zero.Skip(1)

	// Truncated ReadBytes8, ReadString8, ReadString16 errors.
	shortBuf, _ := alloc.Make([]byte{}, 3)
	shortBuf[0] = 10 // claims 10 bytes
	shortBuf[1] = 10 // uint16 LE = 0x0a0a
	shortBuf[2] = 0
	sm := NewMemFile(unsafe.Pointer(&shortBuf[0]), len(shortBuf))
	t.Cleanup(sm.Free)
	if _, err := sm.ReadBytes8(); err == nil {
		t.Fatal("truncated ReadBytes8 succeeded")
	}
	_, _ = sm.Seek(0, io.SeekStart)
	if _, err := sm.ReadString8(); err == nil {
		t.Fatal("truncated ReadString8 succeeded")
	}
	_, _ = sm.Seek(0, io.SeekStart)
	if _, err := sm.ReadString16(); err == nil {
		t.Fatal("truncated ReadString16 succeeded")
	}
}
