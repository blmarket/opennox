package alloc

import (
	"testing"
	"unsafe"
)

func TestNewTArray(t *testing.T) {
	p, free := NewT[[256 * 1024]byte]()
	ptr := unsafe.Pointer(p)
	size := func() uintptr { allocMu.Lock(); defer allocMu.Unlock(); return allocs[ptr] }
	if size() != unsafe.Sizeof(*p) || p[0] != 0 || p[len(p)-1] != 0 {
		t.Error("array size or initialization")
	}
	free()
	if size() != 0 {
		t.Fatal("array still tracked after release")
	}
}
