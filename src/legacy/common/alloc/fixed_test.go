package alloc

import (
	"bytes"
	"runtime"
	"testing"
	"unsafe"
)

func TestNewTArray(t *testing.T) {
	p, free := NewT[[256 * 1024]byte]()
	ptr := unsafe.Pointer(p)
	size := func() uintptr {
		sz, _ := PinnedSize(ptr)
		return sz
	}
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

func assertPanics(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("%s: expected panic", name)
		}
	}()
	fn()
}

func TestPinnedOwnerContracts(t *testing.T) {
	// Nil free is a no-op.
	FreePinned(nil)

	// Zero-length allocation returns a unique, non-nil, 8-byte-aligned address.
	z1 := AllocPinned(0, 16)
	z2 := AllocPinned(1, 0)
	if z1 == nil || z2 == nil || z1 == z2 {
		t.Fatalf("zero-length allocs: z1=%v z2=%v", z1, z2)
	}
	if uintptr(z1)%8 != 0 || uintptr(z2)%8 != 0 {
		t.Fatalf("zero-length alignment: z1=%x z2=%x", uintptr(z1), uintptr(z2))
	}
	if sz, ok := PinnedSize(z1); !ok || sz != 0 {
		t.Fatalf("PinnedSize(z1)=(%d,%v) want (0,true)", sz, ok)
	}
	FreePinned(z1)
	FreePinned(z2)

	// Overflow / oversized allocations fail cleanly with nil.
	if p := AllocPinned(0x10000, 0x10000); p != nil {
		FreePinned(p)
		t.Fatal("expected nil on multiplication overflow")
	}
	if p := AllocPinned(1, 0x80000004); p != nil {
		FreePinned(p)
		t.Fatal("expected nil on oversized alloc")
	}

	// Alignment, zeroing, logical size, and GC survival.
	p := AllocPinned(1, 13)
	if p == nil || uintptr(p)%8 != 0 {
		t.Fatalf("bad alloc ptr=%v", p)
	}
	if sz, ok := PinnedSize(p); !ok || sz != 13 {
		t.Fatalf("PinnedSize=%d,%v want 13,true", sz, ok)
	}
	b := unsafe.Slice((*byte)(p), 13)
	copy(b, []byte("hello-opennox"))
	runtime.GC()
	if !bytes.Equal(unsafe.Slice((*byte)(p), 13), []byte("hello-opennox")) {
		t.Fatal("bytes corrupted across GC")
	}

	// Unknown/interior-pointer free and nil tracked free must panic.
	assertPanics(t, "FreePtr on nil", func() { FreePtr(nil) })
	assertPanics(t, "FreePinned on interior pointer", func() { FreePinned(unsafe.Add(p, 1)) })
	assertPanics(t, "FreePtr on interior pointer", func() { FreePtr(unsafe.Add(p, 1)) })
	var stackVar uint64
	assertPanics(t, "FreePinned on unknown/foreign pointer", func() { FreePinned(unsafe.Pointer(&stackVar)) })

	// Growth, shrinkage, and failed resize preserving old block.
	p = ReallocPinned(p, 24)
	if p == nil || uintptr(p)%8 != 0 {
		t.Fatalf("growth failed: %v", p)
	}
	if sz, ok := PinnedSize(p); !ok || sz != 24 {
		t.Fatalf("grown size=%d,%v want 24,true", sz, ok)
	}
	if !bytes.Equal(unsafe.Slice((*byte)(p), 13), []byte("hello-opennox")) {
		t.Fatal("growth did not preserve prefix")
	}
	// Oversized resize fails and keeps old block intact.
	if bad := ReallocPinned(p, 0x80000000); bad != nil {
		t.Fatal("expected nil on oversized ReallocPinned")
	}
	if !bytes.Equal(unsafe.Slice((*byte)(p), 13), []byte("hello-opennox")) {
		t.Fatal("failed resize corrupted old block")
	}
	// Shrinkage preserves common prefix.
	p = ReallocPinned(p, 5)
	if sz, ok := PinnedSize(p); !ok || sz != 5 {
		t.Fatalf("shrunk size=%d,%v want 5,true", sz, ok)
	}
	if !bytes.Equal(unsafe.Slice((*byte)(p), 5), []byte("hello")) {
		t.Fatal("shrink did not preserve prefix")
	}
	FreePinned(p)
	// Double free must panic.
	assertPanics(t, "double FreePinned", func() { FreePinned(p) })

	// Tracked allocator rejects interior free, unknown free, and double free,
	// while Go-owned blocks allocated via Malloc can be released by legacy FreePinned.
	tp, tfree := Malloc(16)
	assertPanics(t, "FreePtr on interior pointer", func() { FreePtr(unsafe.Add(tp, 4)) })
	var stackByte byte
	assertPanics(t, "FreePtr on unknown pointer", func() { FreePtr(unsafe.Pointer(&stackByte)) })
	assertPanics(t, "FreePinned on unknown pointer", func() { FreePinned(unsafe.Pointer(&stackByte)) })
	tfree()
	assertPanics(t, "double FreePtr", tfree)

	tp2, _ := Malloc(16)
	FreePinned(tp2)
	assertPanics(t, "double FreePinned after Malloc", func() { FreePinned(tp2) })
}

func TestTrackedRealloc(t *testing.T) {
	p, _ := Malloc(8)
	copy(unsafe.Slice((*byte)(p), 8), []byte("12345678"))
	p = Realloc(p, 16)
	if !bytes.Equal(unsafe.Slice((*byte)(p), 8), []byte("12345678")) {
		t.Fatal("Realloc growth lost data")
	}
	p = Realloc(p, 4)
	if !bytes.Equal(unsafe.Slice((*byte)(p), 4), []byte("1234")) {
		t.Fatal("Realloc shrink lost data")
	}
	runtime.GC()
	FreePtr(p)
}
