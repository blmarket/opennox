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

func TestNewInitializesValue(t *testing.T) {
	p, free := New(int32(42))
	defer free()
	if *p != 42 {
		t.Fatalf("got %d, want 42", *p)
	}

	type pair struct{ A, B int32 }
	q, freeQ := New(pair{A: 7, B: -3})
	defer freeQ()
	if q.A != 7 || q.B != -3 {
		t.Fatalf("got %+v, want {A:7 B:-3}", *q)
	}
}
