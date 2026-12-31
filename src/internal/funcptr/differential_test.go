package funcptr

import "testing"

func TestDifferentialCallback(t *testing.T) {
	add := func(a, b int) int { return a + b }
	mul := func(a, b int) int { return a * b }
	inc := func(p *int) { *p += 5 }

	cbAdd1 := New("add", add)
	cbAdd2 := New("add", add)
	cbMul := New("mul", mul)
	cbInc := New("inc", inc)
	cbEmpty := New[func()]("", nil)

	// Pointer identity distinguishes allocations even for identical name and function.
	if cbAdd1 == cbAdd2 {
		t.Fatalf("expected distinct descriptors for separate New calls: %p == %p", cbAdd1, cbAdd2)
	}
	if cbAdd1 == cbMul {
		t.Fatalf("expected distinct descriptors for different callbacks")
	}

	if got := cbAdd1.Name(); got != "add" {
		t.Fatalf("cbAdd1.Name() = %q, want %q", got, "add")
	}
	if got := cbMul.Name(); got != "mul" {
		t.Fatalf("cbMul.Name() = %q, want %q", got, "mul")
	}
	if got := cbInc.Name(); got != "inc" {
		t.Fatalf("cbInc.Name() = %q, want %q", got, "inc")
	}
	if got := cbEmpty.Name(); got != "" {
		t.Fatalf("cbEmpty.Name() = %q, want empty", got)
	}
	if cbEmpty.Func() != nil {
		t.Fatalf("cbEmpty.Func() != nil, want nil")
	}

	if got := cbAdd1.Func()(17, 25); got != 42 {
		t.Fatalf("cbAdd1.Func()(17, 25) = %d, want 42", got)
	}
	if got := cbMul.Func()(6, 7); got != 42 {
		t.Fatalf("cbMul.Func()(6, 7) = %d, want 42", got)
	}
	v := 37
	cbInc.Func()(&v)
	if v != 42 {
		t.Fatalf("after cbInc: v = %d, want 42", v)
	}
}
