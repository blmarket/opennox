package alloc

import (
	"bytes"
	"runtime"
	"sync"
	"unsafe"
)

type allocKind uint8

const (
	allocTracked allocKind = 1
	allocLegacy  allocKind = 2
)

// maxAllocBytes caps single Go-backed allocations so 32-bit overflow/negative
// sizes fail cleanly like libc calloc instead of exhausting the address space.
const maxAllocBytes = uintptr(1 << 28) // 256 MiB

type ownedBlock struct {
	words  []uint64
	size   uintptr
	kind   allocKind
	pinner runtime.Pinner
}

var (
	allocMu sync.Mutex
	allocs  = make(map[unsafe.Pointer]*ownedBlock)
)

func newOwnedBlock(size uintptr, kind allocKind) (*ownedBlock, unsafe.Pointer) {
	wordCount := (size + 7) / 8
	if wordCount == 0 {
		wordCount = 1
	}
	b := &ownedBlock{
		words: make([]uint64, wordCount),
		size:  size,
		kind:  kind,
	}
	b.pinner.Pin(&b.words[0])
	ptr := unsafe.Pointer(&b.words[0])
	allocMu.Lock()
	allocs[ptr] = b
	allocMu.Unlock()
	return b, ptr
}

func (b *ownedBlock) bytes() []byte {
	if b.size == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&b.words[0])), b.size)
}

func Malloc(size uintptr) (unsafe.Pointer, func()) {
	if size == 0 {
		panic("zero alloc")
	}
	if size > maxAllocBytes {
		panic("cannot allocate")
	}
	_, ptr := newOwnedBlock(size, allocTracked)
	return ptr, func() {
		FreePtr(ptr)
	}
}

type number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~uintptr
}

// New allocates pinned Go memory initialized to v.
func New[T comparable](v T) (*T, func()) {
	ptr, free := NewT[T]()
	*ptr = v
	return ptr, free
}

// NewT is like New without passing a potentially large array by value.
func NewT[T comparable]() (*T, func()) {
	var typ *T
	ptr, free := Malloc(unsafe.Sizeof(*typ))
	return (*T)(ptr), free
}

// Make is an analog of builtin make that allocates pinned Go memory.
// Since passing types as parameters is not supported, the first argument must be a slice value, instead of a type.
// If the slice value is not empty, the content of it will be copied to the beginning of a new slice.
func Make[T comparable, N number](src []T, n N) ([]T, func()) {
	if n < 0 {
		panic("negative size")
	}
	var elem T
	ptr, free := Calloc(int(n), unsafe.Sizeof(elem))
	out := unsafe.Slice((*T)(ptr), n)
	copy(out, src)
	return out, free
}

// CloneSlice copies the slice to pinned Go memory.
func CloneSlice[T comparable](src []T) ([]T, func()) {
	return Make(src, len(src))
}

func Realloc(ptr unsafe.Pointer, size uintptr) unsafe.Pointer {
	if size == 0 {
		panic("zero alloc")
	}
	if size > maxAllocBytes {
		panic("cannot allocate")
	}
	if ptr == nil {
		_, p := newOwnedBlock(size, allocTracked)
		return p
	}
	allocMu.Lock()
	old, ok := allocs[ptr]
	allocMu.Unlock()
	if !ok {
		panic("incorrect realloc")
	}
	nb, newPtr := newOwnedBlock(size, old.kind)
	copy(nb.bytes(), old.bytes())
	allocMu.Lock()
	delete(allocs, ptr)
	allocMu.Unlock()
	old.pinner.Unpin()
	return newPtr
}

func Calloc(num int, size uintptr) (unsafe.Pointer, func()) {
	if num <= 0 || size == 0 {
		panic("zero alloc")
	}
	if uintptr(num) > maxAllocBytes/size {
		panic("cannot allocate")
	}
	_, ptr := newOwnedBlock(uintptr(num)*size, allocTracked)
	return ptr, func() {
		FreePtr(ptr)
	}
}

func FreePtr(ptr unsafe.Pointer) {
	allocMu.Lock()
	b, ok := allocs[ptr]
	if ok {
		delete(allocs, ptr)
	}
	allocMu.Unlock()
	if !ok {
		panic("incorrect free")
	}
	b.pinner.Unpin()
}

func Free[T comparable](ptr *T) {
	FreePtr(unsafe.Pointer(ptr))
}

func FreeSlice[T comparable](b []T) {
	b = b[:1]
	Free(&b[0])
}

// AllocPinned allocates n*size zeroed, 8-byte-aligned bytes on the Go heap, pinned until FreePinned.
// Unlike Calloc/Malloc, it returns nil on overflow or oversized requests and allows zero length.
func AllocPinned(n, size uintptr) unsafe.Pointer {
	if n > 0 && size > maxAllocBytes/n {
		return nil
	}
	total := n * size
	if total > maxAllocBytes {
		return nil
	}
	_, ptr := newOwnedBlock(total, allocLegacy)
	return ptr
}

// AllocPinnedT allocates a zeroed T on the Go heap, pinned until FreePinned.
func AllocPinnedT[T any]() *T {
	var zero *T
	return (*T)(AllocPinned(1, unsafe.Sizeof(*zero)))
}

// ReallocPinned resizes a block allocated by AllocPinned via allocate, copy, publish, and release.
// If allocation fails (e.g. oversized), it returns nil and leaves the original block intact.
func ReallocPinned(ptr unsafe.Pointer, newSize uintptr) unsafe.Pointer {
	if ptr == nil {
		return AllocPinned(1, newSize)
	}
	if newSize == 0 {
		FreePinned(ptr)
		return nil
	}
	if newSize > maxAllocBytes {
		return nil
	}
	allocMu.Lock()
	old, ok := allocs[ptr]
	allocMu.Unlock()
	if !ok {
		panic("incorrect pinned realloc")
	}
	nb, newPtr := newOwnedBlock(newSize, old.kind)
	copy(nb.bytes(), old.bytes())
	allocMu.Lock()
	delete(allocs, ptr)
	allocMu.Unlock()
	old.pinner.Unpin()
	return newPtr
}

// FreePinned releases and unpins any Go-owned pinned block in the owner registry.
// Passing nil is a no-op; unknown, foreign, interior, or already-freed addresses panic.
func FreePinned(ptr unsafe.Pointer) {
	if ptr == nil {
		return
	}
	allocMu.Lock()
	b, ok := allocs[ptr]
	if ok {
		delete(allocs, ptr)
	}
	allocMu.Unlock()
	if !ok {
		panic("incorrect pinned free")
	}
	b.pinner.Unpin()
}

// PinnedSize returns the logical allocation size for a Go-owned pinned block, if tracked.
func PinnedSize(ptr unsafe.Pointer) (uintptr, bool) {
	if ptr == nil {
		return 0, false
	}
	allocMu.Lock()
	b, ok := allocs[ptr]
	allocMu.Unlock()
	if !ok {
		return 0, false
	}
	return b.size, true
}

// LiveStats reports the number of live blocks and logical bytes for tracked and legacy Go owners.
func LiveStats() (trackedCount int, trackedBytes uintptr, legacyCount int, legacyBytes uintptr) {
	allocMu.Lock()
	defer allocMu.Unlock()
	for _, b := range allocs {
		if b.kind == allocTracked {
			trackedCount++
			trackedBytes += b.size
		} else {
			legacyCount++
			legacyBytes += b.size
		}
	}
	return
}

func Memset(ptr unsafe.Pointer, v byte, size uintptr) unsafe.Pointer {
	logMemWrite(ptr, size)
	if size == 0 {
		return ptr
	}
	b := unsafe.Slice((*byte)(ptr), size)
	if v == 0 {
		clear(b)
	} else {
		for i := range b {
			b[i] = v
		}
	}
	return ptr
}

func Memcpy(dst, src unsafe.Pointer, size uintptr) unsafe.Pointer {
	logMemRead(src, size)
	logMemWrite(dst, size)
	if size == 0 {
		return dst
	}
	copy(unsafe.Slice((*byte)(dst), size), unsafe.Slice((*byte)(src), size))
	return dst
}

func Memcmp(ptr1, ptr2 unsafe.Pointer, size uintptr) int {
	logMemRead(ptr1, size)
	logMemRead(ptr2, size)
	if size == 0 {
		return 0
	}
	return bytes.Compare(unsafe.Slice((*byte)(ptr1), size), unsafe.Slice((*byte)(ptr2), size))
}

func strlen[T comparable](s *T) int {
	if s == nil {
		return 0
	}
	var zero T
	for n := 0; ; n++ {
		if unsafe.Slice(s, n+1)[n] == zero {
			return n
		}
	}
}

func strlenN[T comparable](s *T, max int) int {
	if s == nil || max == 0 {
		return 0
	}
	if max < 0 {
		return strlen(s)
	}
	var zero T
	for n := 0; n < max; n++ {
		if unsafe.Slice(s, n+1)[n] == zero {
			return n
		}
	}
	return max
}

func strlenS[T comparable](s []T) int {
	if s == nil {
		return 0
	}
	var zero T
	for i, v := range s {
		if v == zero {
			return i
		}
	}
	return len(s)
}

func ZeroTermLen[T comparable](s *T) int {
	return strlen(s)
}

func StrLen[T number](s *T) int {
	if s == nil {
		return 0
	}
	n := strlen(s)
	logMemReadString(unsafe.Pointer(s), uintptr(n+1))
	return n
}

func StrLenN[T number](s *T, max int) int {
	if s == nil {
		return 0
	}
	n := strlenN(s, max)
	logMemReadString(unsafe.Pointer(s), uintptr(max))
	return n
}

func StrLenS[T number](s []T) int {
	if len(s) == 0 {
		return 0
	}
	n := strlenS(s)
	logMemReadString(unsafe.Pointer(&s[0]), uintptr(len(s)))
	return n
}

func Strlen(ptr unsafe.Pointer) int {
	return StrLen((*byte)(ptr))
}

func Strcpy(dst, src unsafe.Pointer) unsafe.Pointer {
	n := uintptr(strlen((*byte)(src)))
	logMemReadString(src, n+1)
	logMemWriteString(dst, n+1)
	copy(unsafe.Slice((*byte)(dst), n+1), unsafe.Slice((*byte)(src), n+1))
	return dst
}

func Strcat(dst, src unsafe.Pointer) unsafe.Pointer {
	ns := uintptr(strlen((*byte)(src)))
	nd := uintptr(strlen((*byte)(dst)))
	logMemReadString(src, ns+1)
	logMemWriteString(dst, nd+ns+1)
	copy(unsafe.Slice((*byte)(dst), nd+ns+1)[nd:], unsafe.Slice((*byte)(src), ns+1))
	return dst
}

func Strcmp(str1, str2 unsafe.Pointer) int {
	n1 := uintptr(strlen((*byte)(str1)))
	n2 := uintptr(strlen((*byte)(str2)))
	logMemReadString(str1, n1+1)
	logMemReadString(str2, n2+1)
	return bytes.Compare(unsafe.Slice((*byte)(str1), n1), unsafe.Slice((*byte)(str2), n2))
}
