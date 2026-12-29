package handles

import (
	"testing"
	"unsafe"
)

func TestHandlesIdentityAndRelease(t *testing.T) {
	Init()
	defer Release()

	h1 := New()
	h2 := New()
	p1 := NewPtr()
	p2 := NewPtr()

	if h1 == 0 || h2 == 0 || h1 == h2 {
		t.Fatalf("expected distinct non-zero handles: h1=%x h2=%x", h1, h2)
	}
	if p1 == nil || p2 == nil || p1 == p2 || uintptr(p1) == h2 {
		t.Fatalf("expected distinct non-nil handle pointers: p1=%p p2=%p", p1, p2)
	}
	if !IsValid(h1) || !IsValid(h2) || !IsValid(uintptr(p1)) || !IsValid(uintptr(p2)) {
		t.Fatal("allocated handles reported invalid")
	}
	AssertValid(h1)
	AssertValidPtr(p1)

	if IsValid(0) || IsValid(uintptr(unsafe.Pointer(&h1))) {
		t.Fatal("non-handle addresses reported valid")
	}

	Release()
	if IsValid(h1) || IsValid(uintptr(p1)) {
		t.Fatal("handles remained valid after Release")
	}
}
