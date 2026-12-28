package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

var _ = [1]struct{}{}[16-unsafe.Sizeof(binfile.MemFile{})]

func asMemfile(p *nox_memfile) *binfile.MemFile {
	return asMemfileP(unsafe.Pointer(p))
}

func asMemfileP(p unsafe.Pointer) *binfile.MemFile {
	return (*binfile.MemFile)(p)
}

// The readers of memfile.c, ported to Go using bounded cursor offsets (f.cur and f.end are
// byte offsets relative to f.data, so no one-past-end Go pointers are formed or stored).

var memfileZeroBuf [16]byte

func memfileReadPadded(f *nox_memfile, dst []byte) {
	clear(dst)
	off := int64(f.cur)
	end := int64(f.end)
	f.cur = int32(off + int64(len(dst)))
	if f.data == nil || off < 0 || off >= end {
		return
	}
	copy(dst, unsafe.Slice((*byte)(unsafe.Pointer(f.data)), int(end))[off:end])
}

func memfileAdvance(f *nox_memfile, n uintptr) unsafe.Pointer {
	off := int64(f.cur)
	end := int64(f.end)
	f.cur = int32(off + int64(n))
	if f.data == nil || off < 0 || off >= end || off+int64(n) > end {
		return unsafe.Pointer(&memfileZeroBuf[0])
	}
	return unsafe.Pointer(&unsafe.Slice((*byte)(unsafe.Pointer(f.data)), int(end))[off])
}

func nox_memfile_read_i8(f *nox_memfile) int8 {
	if f.data == nil {
		return 0
	}
	var b [1]byte
	memfileReadPadded(f, b[:])
	return int8(b[0])
}

func nox_memfile_read_u8(f *nox_memfile) uint8 {
	if f.data == nil {
		return 0
	}
	var b [1]byte
	memfileReadPadded(f, b[:])
	return uint8(b[0])
}

func nox_memfile_read_i16(f *nox_memfile) int16 {
	if f.data == nil {
		return 0
	}
	var b [2]byte
	memfileReadPadded(f, b[:])
	return int16(uint16(b[0]) | uint16(b[1])<<8)
}

func nox_memfile_read_u16(f *nox_memfile) uint16 {
	if f.data == nil {
		return 0
	}
	var b [2]byte
	memfileReadPadded(f, b[:])
	return uint16(uint16(b[0]) | uint16(b[1])<<8)
}

func nox_memfile_read_i32(f *nox_memfile) int32 {
	if f.data == nil {
		return 0
	}
	var b [4]byte
	memfileReadPadded(f, b[:])
	return int32(uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24)
}

func nox_memfile_read_u32(f *nox_memfile) uint32 {
	if f.data == nil {
		return 0
	}
	var b [4]byte
	memfileReadPadded(f, b[:])
	return uint32(uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24)
}

func nox_memfile_skip(f *nox_memfile, n int32) {
	if f.data == nil {
		return
	}
	f.cur += int32(n)
}

// nox_memfile_read reads cnt items of sz bytes into dst, as many as there are, and returns the
// number of whole items it read (0040ACC0).
//
func nox_memfile_read(dst unsafe.Pointer, sz uint32, cnt int32, f *nox_memfile) uint32 {
	if f.data == nil || sz == 0 {
		return 0
	}
	n := uint64(uint32(cnt)) * uint64(uint32(sz))
	cur, end := int64(f.cur), int64(f.end)
	rem := int64(0)
	if cur >= 0 && end > cur {
		rem = end - cur
	}
	if int64(n) > rem {
		n = uint64(rem)
	}
	if n == 0 {
		return 0
	}
	src := unsafe.Slice((*byte)(unsafe.Pointer(f.data)), int(end))[cur : cur+int64(n)]
	f.cur = int32(cur + int64(n))
	copy(unsafe.Slice((*byte)(dst), n), src)
	return uint32(uint32(n) / uint32(sz))
}

// nox_memfile_read64align_40AD60 goes to the next multiple of 8 bytes, reads 8 bytes and copies
// cnt items of sz bytes of them into dest (0040AD60).
//
func nox_memfile_read64align_40AD60(dest *int8, sz, cnt int32, f *nox_memfile) uint32 {
	over := uint8(uint32(f.cur) % 8)
	var buf [8]byte
	if over != 0 {
		nox_memfile_read(unsafe.Pointer(&buf[0]), uint32(8-over), 1, f)
	}
	if res := nox_memfile_read(unsafe.Pointer(&buf[0]), 8, 1, f); res != 1 {
		return res
	}
	// As the C code, it copies past buf for more than 8 bytes; nothing asks for more.
	n := uintptr(uint32(cnt * sz))
	copy(unsafe.Slice((*byte)(unsafe.Pointer(dest)), n), unsafe.Slice(&buf[0], n))
	return 1
}
