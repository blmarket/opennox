package cryptfile

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	crypt "github.com/opennox/noxcrypt"
)

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s did not panic as expected", name)
		}
	}()
	fn()
}

func TestDifferentialGlobalLifecycle(t *testing.T) {
	oldGlobal := Global()
	t.Cleanup(func() {
		_ = Close()
		SetGlobal(oldGlobal)
	})
	SetGlobal(nil)

	// Close when global is nil returns nil.
	if err := Close(); err != nil {
		t.Fatalf("Close() on nil global = %v", err)
	}
	if Global() != nil {
		t.Fatalf("Global() != nil")
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "does_not_exist.dat")
	if err := OpenGlobal(missing, ReadOnly, -1); err == nil {
		t.Fatalf("OpenGlobal on missing file succeeded")
	}
	if Global() != nil {
		t.Fatalf("Global() should remain nil after failed OpenGlobal")
	}

	path := filepath.Join(dir, "global.dat")
	if err := OpenGlobal(path, WriteOnly, -1); err != nil {
		t.Fatalf("OpenGlobal(WriteOnly) = %v", err)
	}
	if Global() == nil || Global().ReadOnly() {
		t.Fatalf("unexpected Global() after WriteOnly open")
	}
	if err := Global().WriteU32(0x12345678); err != nil {
		t.Fatalf("WriteU32 = %v", err)
	}
	// Re-opening via OpenGlobal closes previous global automatically.
	if err := OpenGlobal(path, ReadOnly, -1); err != nil {
		t.Fatalf("OpenGlobal(ReadOnly) = %v", err)
	}
	if !Global().ReadOnly() {
		t.Fatalf("expected Global().ReadOnly() == true")
	}
	v, err := Global().ReadU32()
	if err != nil || v != 0x12345678 {
		t.Fatalf("ReadU32() = (0x%X, %v), want (0x12345678, nil)", v, err)
	}
	if err := Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
	if Global() != nil {
		t.Fatalf("Global() not cleared after Close()")
	}
}

func TestDifferentialOpenFileErrorsAndNilReceivers(t *testing.T) {
	dir := t.TempDir()

	// Nil receiver guards.
	var nilCF *CryptFile
	if nilCF.ReadOnly() {
		t.Fatalf("nil.ReadOnly() = true, want false")
	}
	if got := nilCF.Flush(); got != 0 {
		t.Fatalf("nil.Flush() = %d, want 0", got)
	}
	if err := nilCF.Close(); err != nil {
		t.Fatalf("nil.Close() = %v, want nil", err)
	}
	nilCF.crcAdd([]byte("abc")) // safe no-op
	cryptXor(126, nil)          // len == 0 no-op

	// BinfileOpen failure (non-existent ReadOnly).
	if _, err := OpenFile(filepath.Join(dir, "nope.bin"), ReadOnly, -1); err == nil {
		t.Fatalf("OpenFile on missing file succeeded")
	}

	// SetKey failure (invalid key).
	badKeyPath := filepath.Join(dir, "badkey.bin")
	if _, err := OpenFile(badKeyPath, WriteOnly, 99999); err == nil {
		t.Fatalf("OpenFile with invalid key succeeded")
	}

	// Append mode seek error using a FIFO (O_RDWR succeeds on Linux, lseek returns ESPIPE).
	fifoPath := filepath.Join(dir, "pipe.fifo")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatalf("Mkfifo: %v", err)
	}
	if _, err := OpenFile(fifoPath, Append, -1); err == nil {
		t.Fatalf("OpenFile(Append) on FIFO unexpectedly succeeded")
	}

	// Append mode success on a regular file appends to existing bytes.
	appPath := filepath.Join(dir, "append.bin")
	if err := os.WriteFile(appPath, []byte("ABCD"), 0o644); err != nil {
		t.Fatal(err)
	}
	cf, err := OpenFile(appPath, Append, -1)
	if err != nil {
		t.Fatalf("OpenFile(Append) = %v", err)
	}
	if _, err := cf.Write([]byte("EFGH")); err != nil {
		t.Fatalf("Write in Append mode = %v", err)
	}
	if err := cf.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	// Closing twice is a safe no-op.
	if err := cf.Close(); err != nil {
		t.Fatalf("second Close = %v", err)
	}
	got, err := os.ReadFile(appPath)
	if err != nil || string(got) != "ABCDEFGH" {
		t.Fatalf("append file = (%q, %v), want %q", got, err, "ABCDEFGH")
	}
}

func TestDifferentialPlainAndXORRoundTrip(t *testing.T) {
	dir := t.TempDir()

	// 1) Plain no-key round trip of all primitive, string, ReadWrite, and ReadMaybeAlign methods.
	plainPath := filepath.Join(dir, "plain.bin")
	wf, err := OpenFile(plainPath, WriteOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile(WriteOnly) = %v", err)
	}
	// Read on write-only file panics.
	assertPanics(t, "Read on WriteOnly", func() {
		var b [1]byte
		_, _ = wf.Read(b[:])
	})
	// ReadMaybeAlign on write-only returns nil without reading.
	if err := wf.ReadMaybeAlign(make([]byte, 4)); err != nil {
		t.Fatalf("ReadMaybeAlign on WriteOnly = %v", err)
	}

	if err := wf.WriteU8(0xAB); err != nil {
		t.Fatal(err)
	}
	if err := wf.WriteU16(0xCDEF); err != nil {
		t.Fatal(err)
	}
	if err := wf.WriteU32(0x11223344); err != nil {
		t.Fatal(err)
	}
	if _, err := wf.ReadWriteU8(0x55); err != nil {
		t.Fatal(err)
	}
	if _, err := wf.ReadWriteU16(0x6677); err != nil {
		t.Fatal(err)
	}
	if _, err := wf.ReadWriteU32(0x8899AABB); err != nil {
		t.Fatal(err)
	}
	if err := wf.WriteString8(""); err != nil {
		t.Fatal(err)
	}
	if err := wf.WriteString8("hi\x00\x00"); err != nil {
		t.Fatal(err)
	}
	longStr := string(bytes.Repeat([]byte{'X'}, 300))
	if err := wf.WriteString8(longStr); err != nil { // truncated to 255
		t.Fatal(err)
	}
	if err := wf.WriteString32(""); err != nil {
		t.Fatal(err)
	}
	if err := wf.WriteString32("world\x00"); err != nil {
		t.Fatal(err)
	}
	if got := wf.ReadWriteAlign(); got != 1 {
		t.Fatalf("ReadWriteAlign() = %d, want 1", got)
	}
	if err := wf.WriteU32(0xDEADBEEF); err != nil {
		t.Fatal(err)
	}
	if err := wf.Close(); err != nil {
		t.Fatal(err)
	}

	rf, err := OpenFile(plainPath, ReadOnly, -1)
	if err != nil {
		t.Fatalf("OpenFile(ReadOnly) = %v", err)
	}
	// Write on read-only file panics.
	assertPanics(t, "Write on ReadOnly", func() {
		_, _ = rf.Write([]byte{1})
	})
	// SectionStart / SectionEnd on read-only are no-ops.
	rf.SectionStart()
	rf.SectionEnd()

	if v, err := rf.ReadU8(); err != nil || v != 0xAB {
		t.Fatalf("ReadU8 = (0x%X, %v)", v, err)
	}
	if v, err := rf.ReadU16(); err != nil || v != 0xCDEF {
		t.Fatalf("ReadU16 = (0x%X, %v)", v, err)
	}
	if v, err := rf.ReadU32(); err != nil || v != 0x11223344 {
		t.Fatalf("ReadU32 = (0x%X, %v)", v, err)
	}
	if v, err := rf.ReadWriteU8(0); err != nil || v != 0x55 {
		t.Fatalf("ReadWriteU8 = (0x%X, %v)", v, err)
	}
	if v, err := rf.ReadWriteU16(0); err != nil || v != 0x6677 {
		t.Fatalf("ReadWriteU16 = (0x%X, %v)", v, err)
	}
	if v, err := rf.ReadWriteU32(0); err != nil || v != 0x8899AABB {
		t.Fatalf("ReadWriteU32 = (0x%X, %v)", v, err)
	}
	if s, err := rf.ReadString8(); err != nil || s != "" {
		t.Fatalf("ReadString8(empty) = (%q, %v)", s, err)
	}
	if s, err := rf.ReadString8(); err != nil || s != "hi" {
		t.Fatalf("ReadString8(hi) = (%q, %v)", s, err)
	}
	if s, err := rf.ReadString8(); err != nil || len(s) != 255 || s != longStr[:255] {
		t.Fatalf("ReadString8(long) len=%d err=%v", len(s), err)
	}
	if s, err := rf.ReadString32(); err != nil || s != "" {
		t.Fatalf("ReadString32(empty) = (%q, %v)", s, err)
	}
	if s, err := rf.ReadString32(); err != nil || s != "world" {
		t.Fatalf("ReadString32(world) = (%q, %v)", s, err)
	}
	if got := rf.ReadWriteAlign(); got != 1 {
		t.Fatalf("ReadWriteAlign(read) = %d, want 1", got)
	}
	if v, err := rf.ReadAlignedU32(); err != nil || v != 0xDEADBEEF {
		t.Fatalf("ReadAlignedU32 = (0x%X, %v)", v, err)
	}
	// Seek back to 0 and re-verify first byte.
	if err := rf.Seek(0, io.SeekStart); err != nil {
		t.Fatalf("Seek(0) = %v", err)
	}
	if v, err := rf.ReadU8(); err != nil || v != 0xAB {
		t.Fatalf("after Seek(0), ReadU8 = (0x%X, %v)", v, err)
	}
	// Seek to end and exercise EOF paths on all Read* / ReadWrite* helpers.
	if err := rf.Seek(0, io.SeekEnd); err != nil {
		t.Fatalf("Seek(end) = %v", err)
	}
	if _, err := rf.ReadU8(); err == nil {
		t.Fatalf("expected EOF on ReadU8")
	}
	if _, err := rf.ReadU16(); err == nil {
		t.Fatalf("expected EOF on ReadU16")
	}
	if _, err := rf.ReadU32(); err == nil {
		t.Fatalf("expected EOF on ReadU32")
	}
	if _, err := rf.ReadString8(); err == nil {
		t.Fatalf("expected EOF on ReadString8")
	}
	if _, err := rf.ReadString32(); err == nil {
		t.Fatalf("expected EOF on ReadString32")
	}
	if v, err := rf.ReadWriteU8(0x42); err == nil || v != 0x42 {
		t.Fatalf("ReadWriteU8 EOF = (0x%X, %v), want (0x42, err)", v, err)
	}
	if v, err := rf.ReadWriteU16(0x4243); err == nil || v != 0x4243 {
		t.Fatalf("ReadWriteU16 EOF = (0x%X, %v), want (0x4243, err)", v, err)
	}
	if v, err := rf.ReadWriteU32(0x42434445); err == nil || v != 0x42434445 {
		t.Fatalf("ReadWriteU32 EOF = (0x%X, %v), want (0x42434445, err)", v, err)
	}
	if err := rf.Close(); err != nil {
		t.Fatal(err)
	}

	// 2) XOR mode round trip including SectionStart / SectionEnd and ReadMaybeAlign.
	xorPath := filepath.Join(dir, "xor.bin")
	xw, err := OpenFile(xorPath, WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	xw.SetXOR(true)
	xw.SectionStart()
	payload := []byte("hello-xor-section")
	if _, err := xw.Write(payload); err != nil {
		t.Fatal(err)
	}
	xw.SectionEnd()
	if err := xw.WriteU32(0xCAFEBABE); err != nil {
		t.Fatal(err)
	}
	if err := xw.Close(); err != nil {
		t.Fatal(err)
	}

	// Verify raw on-disk bytes are XOR'd with 126.
	rawXOR, err := os.ReadFile(xorPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(rawXOR, payload) {
		t.Fatalf("XOR file contains plaintext payload")
	}

	xr, err := OpenFile(xorPath, ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	xr.SetXOR(true)
	// Note: binfile.FileSeek on a WriteOnly file seeks to SeekEnd when off == 0,
	// so SectionEnd appends the XOR'd section length after the payload while leaving
	// the initial offset placeholder (0) at offset 0.
	placeholder, err := xr.ReadU32()
	if err != nil || placeholder != 0 {
		t.Fatalf("XOR section placeholder = (%d, %v), want 0", placeholder, err)
	}
	gotPayload := make([]byte, len(payload))
	if _, err := xr.Read(gotPayload); err != nil || !bytes.Equal(gotPayload, payload) {
		t.Fatalf("XOR payload = (%q, %v), want %q", gotPayload, err, payload)
	}
	secLen, err := xr.ReadU32()
	if err != nil || int(secLen) != len(payload) {
		t.Fatalf("XOR section len = (%d, %v), want %d", secLen, err, len(payload))
	}
	if v, err := xr.ReadAlignedU32(); err != nil || v != 0xCAFEBABE {
		t.Fatalf("XOR ReadAlignedU32 = (0x%X, %v), want 0xCAFEBABE", v, err)
	}
	if err := xr.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDifferentialEncryptedSectionsChecksumAndEdgeErrors(t *testing.T) {
	dir := t.TempDir()

	// 1) Encrypted file (Blowfish key) exercising Flush, SectionStart/End, WriteChecksumAt, ReadAligned.
	encPath := filepath.Join(dir, "enc.bin")
	wf, err := OpenFile(encPath, WriteOnly, crypt.SoundSetBin)
	if err != nil {
		t.Fatalf("OpenFile(encrypted WriteOnly) = %v", err)
	}
	// Reserve 8-byte aligned checksum slot via Flush.
	chkOff := wf.Flush()
	if chkOff != 0 {
		t.Fatalf("initial Flush offset = %d, want 0", chkOff)
	}
	wf.SectionStart()
	secData := []byte("encrypted-section-payload!!")
	if _, err := wf.Write(secData); err != nil {
		t.Fatal(err)
	}
	wf.SectionEnd()
	if err := wf.WriteChecksumAt(int64(chkOff)); err != nil {
		t.Fatalf("WriteChecksumAt = %v", err)
	}
	wantCRC := wf.crcSum
	// Sanity-check crcUpdate matches standard CRC32 for a single call from MaxUint32.
	if got := crcUpdate(math.MaxUint32, secData); got != crc32.Update(0, crcTable, secData) {
		t.Fatalf("crcUpdate = 0x%X, want 0x%X", got, crc32.Update(0, crcTable, secData))
	}
	if err := wf.Close(); err != nil {
		t.Fatal(err)
	}

	rf, err := OpenFile(encPath, ReadOnly, crypt.SoundSetBin)
	if err != nil {
		t.Fatalf("OpenFile(encrypted ReadOnly) = %v", err)
	}
	gotCRC, err := rf.ReadAlignedU32()
	if err != nil || gotCRC != wantCRC {
		t.Fatalf("encrypted checksum = (0x%X, %v), want 0x%X", gotCRC, err, wantCRC)
	}
	gotSecLen, err := rf.ReadAlignedU32()
	if err != nil || int(gotSecLen) != len(secData) {
		t.Fatalf("encrypted section len = (%d, %v), want %d", gotSecLen, err, len(secData))
	}
	gotSec := make([]byte, len(secData))
	if _, err := rf.Read(gotSec); err != nil || !bytes.Equal(gotSec, secData) {
		t.Fatalf("encrypted section data = (%q, %v), want %q", gotSec, err, secData)
	}
	if err := rf.Close(); err != nil {
		t.Fatal(err)
	}

	// 2) Truncated ReadString8 / ReadString32 (header present, body hits EOF).
	trunc8 := filepath.Join(dir, "trunc8.bin")
	if err := os.WriteFile(trunc8, []byte{10}, 0o644); err != nil {
		t.Fatal(err)
	}
	rf8, err := OpenFile(trunc8, ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rf8.ReadString8(); err == nil {
		t.Fatalf("expected EOF on truncated ReadString8")
	}
	_ = rf8.Close()

	trunc32 := filepath.Join(dir, "trunc32.bin")
	var hdr [4]byte
	binary.LittleEndian.PutUint32(hdr[:], 16)
	if err := os.WriteFile(trunc32, hdr[:], 0o644); err != nil {
		t.Fatal(err)
	}
	rf32, err := OpenFile(trunc32, ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rf32.ReadString32(); err == nil {
		t.Fatalf("expected EOF on truncated ReadString32")
	}
	_ = rf32.Close()

	// 3) ReadWriteAlign returns 0 when header version > 1.
	badAlign := filepath.Join(dir, "badalign.bin")
	var ver [2]byte
	binary.LittleEndian.PutUint16(ver[:], 2)
	if err := os.WriteFile(badAlign, ver[:], 0o644); err != nil {
		t.Fatal(err)
	}
	rfa, err := OpenFile(badAlign, ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	if got := rfa.ReadWriteAlign(); got != 0 {
		t.Fatalf("ReadWriteAlign(ver=2) = %d, want 0", got)
	}
	_ = rfa.Close()

	// 4) WriteString8 and WriteString32 error propagation when underlying file is closed.
	errPath := filepath.Join(dir, "write_err.bin")
	ew, err := OpenFile(errPath, WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	_ = ew.File.File.File.Close()
	if err := ew.WriteString8("abc"); err == nil {
		t.Fatalf("expected error on WriteString8 after closing underlying fd")
	}
	if err := ew.WriteString32("abc"); err == nil {
		t.Fatalf("expected error on WriteString32 after closing underlying fd")
	}
	_ = ew.Close()
}
