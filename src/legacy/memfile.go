package legacy

/*
#include <stdint.h>
#include "memfile.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

var _ = [1]struct{}{}[16-unsafe.Sizeof(binfile.MemFile{})]

type nox_memfile = C.nox_memfile

func asMemfile(p *nox_memfile) *binfile.MemFile {
	return asMemfileP(unsafe.Pointer(p))
}

func asMemfileP(p unsafe.Pointer) *binfile.MemFile {
	return (*binfile.MemFile)(p)
}

// The readers of memfile.c, ported to Go for the C code. Like it, they do not check bounds, but
// nox_memfile_read, which stops at the end.

func memfileAdvance(f *nox_memfile, n uintptr) unsafe.Pointer {
	p := unsafe.Pointer(f.cur)
	f.cur = (*C.char)(unsafe.Add(p, n)) //pointeraudit:ignore The native reader advances even past the logical end of the file.
	return p
}

//export nox_memfile_read_i8
func nox_memfile_read_i8(f *nox_memfile) C.int8_t {
	if f.data == nil {
		return 0
	}
	return *(*C.int8_t)(memfileAdvance(f, 1))
}

//export nox_memfile_read_u8
func nox_memfile_read_u8(f *nox_memfile) C.uint8_t {
	if f.data == nil {
		return 0
	}
	return *(*C.uint8_t)(memfileAdvance(f, 1))
}

//export nox_memfile_read_i16
func nox_memfile_read_i16(f *nox_memfile) C.int16_t {
	if f.data == nil {
		return 0
	}
	return *(*C.int16_t)(memfileAdvance(f, 2))
}

//export nox_memfile_read_u16
func nox_memfile_read_u16(f *nox_memfile) C.uint16_t {
	if f.data == nil {
		return 0
	}
	return *(*C.uint16_t)(memfileAdvance(f, 2))
}

//export nox_memfile_read_i32
func nox_memfile_read_i32(f *nox_memfile) C.int32_t {
	if f.data == nil {
		return 0
	}
	return *(*C.int32_t)(memfileAdvance(f, 4))
}

//export nox_memfile_read_u32
func nox_memfile_read_u32(f *nox_memfile) C.uint32_t {
	if f.data == nil {
		return 0
	}
	return *(*C.uint32_t)(memfileAdvance(f, 4))
}

//export nox_memfile_skip
func nox_memfile_skip(f *nox_memfile, n C.int) {
	if f.data == nil {
		return
	}
	memfileAdvance(f, uintptr(n))
}

// nox_memfile_read reads cnt items of sz bytes into dst, as many as there are, and returns the
// number of whole items it read (0040ACC0).
//
//export nox_memfile_read
func nox_memfile_read(dst unsafe.Pointer, sz C.uint, cnt C.int, f *nox_memfile) C.uint {
	n := uintptr(uint32(cnt) * uint32(sz))
	cur, end := uintptr(unsafe.Pointer(f.cur)), uintptr(unsafe.Pointer(f.end))
	if cur+n > end {
		n = end - cur
	}
	src := memfileAdvance(f, n)
	copy(unsafe.Slice((*byte)(dst), n), unsafe.Slice((*byte)(src), n))
	return C.uint(uint32(n) / uint32(sz))
}

// nox_memfile_read64align_40AD60 goes to the next multiple of 8 bytes, reads 8 bytes and copies
// cnt items of sz bytes of them into dest (0040AD60).
//
//export nox_memfile_read64align_40AD60
func nox_memfile_read64align_40AD60(dest *C.char, sz, cnt C.int, f *nox_memfile) C.uint {
	over := uint8((uintptr(unsafe.Pointer(f.cur)) - uintptr(unsafe.Pointer(f.data))) % 8)
	var buf [8]byte
	if over != 0 {
		nox_memfile_read(unsafe.Pointer(&buf[0]), C.uint(8-over), 1, f)
	}
	if res := nox_memfile_read(unsafe.Pointer(&buf[0]), 8, 1, f); res != 1 {
		return res
	}
	// As the C code, it copies past buf for more than 8 bytes; nothing asks for more.
	n := uintptr(uint32(cnt * sz))
	copy(unsafe.Slice((*byte)(unsafe.Pointer(dest)), n), unsafe.Slice(&buf[0], n))
	return 1
}
