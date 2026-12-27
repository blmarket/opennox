package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ctestFillers are repeating byte patterns used to prefill 32-bit fields.
var ctestFillers = []uintptr{0xEEEEEEEE, 0xAAAAAAAA}

// cmem is a block of C memory for the unit tests of C functions.
type cmem []byte

// newCmem allocates n zeroed bytes of C memory, freed at the end of the test.
func newCmem(t testing.TB, n int) cmem {
	b, free := alloc.Make([]byte{}, n)
	t.Cleanup(free)
	return b
}

// newObject allocates a zeroed nox_object_t, with room for fields past its end.
func newObject(t testing.TB) cmem {
	return newCmem(t, ctestObjectSize+64)
}

func (m cmem) ptr(off int) unsafe.Pointer {
	return unsafe.Pointer(&m[off])
}

// addr is the address of m[off] as a C int, for the functions that take pointers as ints.
func (m cmem) addr(off int) int32 {
	return int32(uintptr(m.ptr(off)))
}

func (m cmem) set8(off int, v uint8) {
	m[off] = v
}

func (m cmem) set16(off int, v uint16) {
	*(*uint16)(m.ptr(off)) = v
}

func (m cmem) set32(off int, v uint32) {
	*(*uint32)(m.ptr(off)) = v
}

// setPtr stores the address of p at off (nil for 0).
func (m cmem) setPtr(off int, p cmem) {
	if p == nil {
		m.set32(off, 0)
		return
	}
	m.set32(off, uint32(p.addr(0)))
}

// clone is a copy of the bytes, for results that must not change with m.
func (m cmem) clone() []byte {
	return append([]byte(nil), m...)
}

func (m cmem) u16(off int) uint16 {
	return *(*uint16)(m.ptr(off))
}

func (m cmem) u32(off int) uint32 {
	return *(*uint32)(m.ptr(off))
}

// addrOf is the address of p as a C int, 0 for nil.
func addrOf(p cmem) int32 {
	if p == nil {
		return 0
	}
	return p.addr(0)
}

// ptrOf is p as a pointer, nil for nil.
func ptrOf(p cmem) unsafe.Pointer {
	if p == nil {
		return nil
	}
	return p.ptr(0)
}

// testMems are blocks of C memory, for results of their contents with the pointers into them as
// (block, offset) values, which do not change with the addresses.
type testMems []cmem

func (s testMems) ref(v uint32) uint32 {
	for i, m := range s {
		if base := uint32(m.addr(0)); v >= base && v < base+uint32(len(m)) {
			return 0xA0000000 | uint32(i)<<16 | (v - base)
		}
	}
	return v
}

// words are the 32-bit words of the blocks, with the pointers into them as refs.
func (s testMems) words() []uint32 {
	var res []uint32
	for _, m := range s {
		for off := 0; off+4 <= len(m); off += 4 {
			res = append(res, s.ref(m.u32(off)))
		}
	}
	return res
}

// cvar is the C global of a ctestvar_<name> (with its size) as C memory.
func cvar(p unsafe.Pointer, n int) cmem {
	return unsafe.Slice((*byte)(p), n)
}

// cmemmap is the n bytes at the offset off of the memory map blob, as C memory.
func cmemmap(blob, off uintptr, n int) cmem {
	return unsafe.Slice((*byte)(memmap.PtrOff(blob, off)), n)
}

// restored makes the bytes of m restored at the end of the test, for globals.
func (m cmem) restored(t testing.TB) cmem {
	old := m.clone()
	t.Cleanup(func() { copy(m, old) })
	return m
}

// newOwned allocates n zeroed bytes of C memory for the C code to free.
func newOwned(n int) cmem {
	return unsafe.Slice((*byte)(ctestCalloc(n)), n)
}

// cmemAt is the n bytes of C memory at p.
func cmemAt(p unsafe.Pointer, n int) cmem {
	return unsafe.Slice((*byte)(p), n)
}
