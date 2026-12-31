package binfile

import (
	"encoding/binary"
	"io"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
)

var memFileReadFull = io.ReadFull

func LoadMemFile(path string, key int) (*MemFile, error) {
	f, err := BinfileOpen(path, ReadOnly)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err = f.SetKey(key); err != nil {
		return nil, err
	}
	f.FileSeek(0, io.SeekEnd)
	sz := f.Written()
	f.FileSeek(0, io.SeekStart)
	data, _ := alloc.Make([]byte{}, sz)
	_, err = memFileReadFull(f, data)
	if err != nil {
		return nil, err
	}
	var ptr unsafe.Pointer
	if len(data) > 0 {
		ptr = unsafe.Pointer(&data[0])
	}
	return NewMemFile(ptr, int(sz)), nil
}

func NewMemFile(data unsafe.Pointer, sz int) *MemFile {
	nf, _ := alloc.New(MemFile{})
	nf.size = int32(sz)
	nf.data = data
	nf.cur = 0
	nf.end = int32(sz)
	return nf
}

type MemFile struct {
	data unsafe.Pointer
	size int32
	cur  int32
	end  int32
}

func (f *MemFile) C() unsafe.Pointer {
	return unsafe.Pointer(f)
}

func (f *MemFile) Free() {
	if f.data != nil {
		alloc.FreePtr(f.data)
	}
	f.data = nil
	f.cur = 0
	f.end = 0
	f.size = 0
	alloc.FreePtr(f.C())
}

func (f *MemFile) RawData() []byte {
	if f.data == nil || f.size <= 0 {
		return nil
	}
	return unsafe.Slice((*byte)(f.data), int(f.size))
}

func (f *MemFile) Data() []byte {
	if f.data == nil || f.cur < 0 || f.end <= f.cur {
		return nil
	}
	return unsafe.Slice((*byte)(f.data), int(f.end))[f.cur:f.end]
}

func (f *MemFile) offset() int {
	return int(f.cur)
}

func (f *MemFile) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
		// nop
	case io.SeekCurrent:
		offset += int64(f.cur)
	case io.SeekEnd:
		offset = int64(f.size) + offset
	default:
		panic(whence)
	}
	if offset < 0 {
		f.cur = 0
		return 0, nil
	} else if offset >= int64(f.size) {
		f.cur = f.end
		return int64(f.size), nil
	}
	f.cur = int32(offset)
	return offset, nil
}

func (f *MemFile) Skip(n int) {
	if f.data == nil {
		return
	}
	next := int64(f.cur) + int64(n)
	if next >= int64(f.end) {
		f.cur = f.end
	} else if next < 0 {
		f.cur = 0
	} else {
		f.cur = int32(next)
	}
}

func (f *MemFile) Read(p []byte) (int, error) {
	data := f.Data()
	n := copy(p, data)
	if n == 0 {
		return 0, io.EOF
	}
	f.Skip(n)
	return n, nil
}

func (f *MemFile) ReadU8() byte {
	data := f.Data()
	if len(data) == 0 {
		return 0
	}
	v := data[0]
	f.Skip(1)
	return v
}

func (f *MemFile) ReadI8() int8 {
	return int8(f.ReadU8())
}

func (f *MemFile) ReadU16() uint16 {
	var buf [2]byte
	_, _ = f.Read(buf[:])
	return binary.LittleEndian.Uint16(buf[:])
}

func (f *MemFile) ReadI16() int16 {
	return int16(f.ReadU16())
}

func (f *MemFile) ReadU32() uint32 {
	var buf [4]byte
	_, _ = f.Read(buf[:])
	return binary.LittleEndian.Uint32(buf[:])
}

func (f *MemFile) ReadI32() int32 {
	return int32(f.ReadU32())
}

func (f *MemFile) ReadU64() uint64 {
	var buf [8]byte
	_, _ = f.Read(buf[:])
	return binary.LittleEndian.Uint64(buf[:])
}

func (f *MemFile) ReadI64() int64 {
	return int64(f.ReadU64())
}

func (f *MemFile) SkipString8() {
	n := f.ReadU8()
	f.Skip(int(n))
}

func (f *MemFile) ReadBytes8() ([]byte, error) {
	n := f.ReadU8()
	buf := make([]byte, n)
	_, err := io.ReadFull(f, buf)
	if err != nil {
		return nil, err
	}
	return buf, nil
}

func (f *MemFile) ReadString8() (string, error) {
	n := f.ReadU8()
	buf := make([]byte, n)
	_, err := io.ReadFull(f, buf)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}

func (f *MemFile) ReadString16() (string, error) {
	n := f.ReadU16()
	buf := make([]byte, n)
	_, err := io.ReadFull(f, buf)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}

func (f *MemFile) ReadU64Align() uint64 {
	off := f.offset()
	if over := off % 8; over != 0 {
		f.Skip(8 - over)
	}
	return f.ReadU64()
}
