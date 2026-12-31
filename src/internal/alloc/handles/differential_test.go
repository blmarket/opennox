package handles

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"
)

func resetHandles(t *testing.T) {
	t.Helper()
	origData, origBase, origEnd, origCur, origFree := data, base, end, cur, free
	data, base, end, cur, free = nil, 0, 0, 0, nil
	t.Cleanup(func() {
		Release()
		data, base, end, cur, free = origData, origBase, origEnd, origCur, origFree
	})
}

func mustPanicContains(t *testing.T, substr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q, got none", substr)
		}
		msg := fmt.Sprint(r)
		if !strings.Contains(msg, substr) {
			t.Fatalf("panic = %q, want substring %q", msg, substr)
		}
	}()
	fn()
}

func TestDifferentialLifecycle(t *testing.T) {
	resetHandles(t)

	// Calling Release before Init is a safe no-op.
	Release()

	Init()
	if base == 0 || end <= base {
		t.Fatalf("invalid region after Init: base=%#x end=%#x", base, end)
	}

	h1 := New()
	h2 := New()
	p1 := NewPtr()
	p2 := NewPtr()

	if h2 != h1+1 || uintptr(p1) != h2+1 || uintptr(p2) != uintptr(p1)+1 {
		t.Fatalf("handles not strictly monotonic: h1=%#x h2=%#x p1=%p p2=%p", h1, h2, p1, p2)
	}
	for _, h := range []uintptr{h1, h2, uintptr(p1), uintptr(p2)} {
		if !IsValid(h) {
			t.Fatalf("IsValid(%#x) = false, want true", h)
		}
		AssertValid(h)
	}
	AssertValidPtr(p1)
	AssertValidPtr(p2)

	var local int
	for _, bad := range []uintptr{0, base - 1, end, end + 1, uintptr(unsafe.Pointer(&local))} {
		if IsValid(bad) {
			t.Fatalf("IsValid(%#x) = true, want false", bad)
		}
	}

	Release()
	if base != 0 || end != 0 || data != nil || free != nil {
		t.Fatalf("Release did not clear globals")
	}
	if IsValid(h1) || IsValid(uintptr(p1)) {
		t.Fatalf("handles still valid after Release")
	}
	// Idempotent second Release.
	Release()
}

func TestDifferentialPanics(t *testing.T) {
	resetHandles(t)

	mustPanicContains(t, "call Init first", func() { New() })
	mustPanicContains(t, "call Init first", func() { NewPtr() })
	mustPanicContains(t, "zero handle", func() { AssertValid(0) })
	mustPanicContains(t, "zero handle", func() { AssertValidPtr(nil) })

	Init()
	mustPanicContains(t, "invalid handle", func() { AssertValid(base - 1) })
	mustPanicContains(t, "invalid handle", func() { AssertValid(end) })
	var stackVar int
	mustPanicContains(t, "invalid handle", func() { AssertValidPtr(unsafe.Pointer(&stackVar)) })

	// Exhaust handle space to trigger overflow guards in both New and NewPtr.
	limit := uint32(end - base)
	cur = limit - 1
	mustPanicContains(t, "no more handles", func() { New() })

	cur = limit - 1
	mustPanicContains(t, "no more handles", func() { NewPtr() })
}
