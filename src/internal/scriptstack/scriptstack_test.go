package scriptstack

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestStackEmptyPopsAndBounds(t *testing.T) {
	var s Stack
	if s.Pop() != 0 {
		t.Fatalf("empty Pop() != 0")
	}
	if s.PopI32() != 0 {
		t.Fatalf("empty PopI32() != 0")
	}
	if s.PopF32() != 0 {
		t.Fatalf("empty PopF32() != 0")
	}
	if s.PopBool() {
		t.Fatalf("empty PopBool() != false")
	}
	if s.At(-1) != 0 || s.At(0) != 0 || s.At(10) != 0 {
		t.Fatalf("out-of-bounds At() != 0")
	}
}

func TestStackTypedPushPopAndFloatBits(t *testing.T) {
	var s Stack
	s.Push(0xdeadbeef)
	s.PushI32(-42)
	s.PushBool(true)
	s.PushBool(false)

	negZero := float32(math.Copysign(0, -1))
	nanBits := uint32(0x7fc01234)
	s.PushF32(negZero)
	s.Push(nanBits)

	if got := math.Float32bits(s.PopF32()); got != nanBits {
		t.Fatalf("NaN bit pattern = 0x%x, want 0x%x", got, nanBits)
	}
	if got := math.Float32bits(s.PopF32()); got != math.Float32bits(negZero) {
		t.Fatalf("-0.0 bit pattern = 0x%x, want 0x%x", got, math.Float32bits(negZero))
	}
	if s.PopBool() {
		t.Fatalf("expected false")
	}
	if !s.PopBool() {
		t.Fatalf("expected true")
	}
	if got := s.PopI32(); got != -42 {
		t.Fatalf("PopI32 = %d, want -42", got)
	}
	if got := s.Pop(); got != 0xdeadbeef {
		t.Fatalf("Pop = 0x%x, want 0xdeadbeef", got)
	}

	s.PushI32(10)
	s.PushI32(20)
	if p := s.PopPoint(); p != image.Pt(10, 20) {
		t.Fatalf("PopPoint = %v, want (10,20)", p)
	}

	s.PushF32(1.5)
	s.PushF32(-2.25)
	if pf := s.PopPointf(); pf != (types.Pointf{X: 1.5, Y: -2.25}) {
		t.Fatalf("PopPointf = %v, want (1.5,-2.25)", pf)
	}
}

func TestStackAdjust(t *testing.T) {
	// Return value preserved when extra temporaries are left on the stack.
	var s Stack
	s.Push(100) // caller frame item
	prev := s.Len()
	s.Push(1)
	s.Push(2)
	s.Push(999) // return value
	s.Adjust(prev, 1)
	if s.Len() != 2 || s.At(0) != 100 || s.At(1) != 999 {
		t.Fatalf("Adjust(prev=1, size=1) left %v, want [100 999]", s.vals)
	}

	// Void call drops all callee values back to prev.
	s.Push(55)
	s.Push(66)
	s.Adjust(prev, 0)
	if s.Len() != 1 || s.At(0) != 100 {
		t.Fatalf("Adjust(prev=1, size=0) left %v, want [100]", s.vals)
	}

	// Empty stack expecting a return value pushes 0.
	s.Reset()
	s.Adjust(0, 1)
	if s.Len() != 1 || s.At(0) != 0 {
		t.Fatalf("Adjust on empty stack left %v, want [0]", s.vals)
	}

	// Exact match is a no-op.
	s.Reset()
	s.Push(7)
	s.Push(8)
	s.Adjust(1, 1)
	if s.Len() != 2 || s.At(0) != 7 || s.At(1) != 8 {
		t.Fatalf("no-op Adjust left %v, want [7 8]", s.vals)
	}
}

func TestStringsLifetimeAndDuplicates(t *testing.T) {
	var st Strings
	st.Set([]string{"init0", "init1"})

	if v, ok := st.Lookup(0); !ok || v != "init0" {
		t.Fatalf("Lookup(0) = (%q, %v), want (init0, true)", v, ok)
	}
	if _, ok := st.Lookup(2); ok {
		t.Fatalf("Lookup(2) should be false")
	}
	if st.Get(99) != "" {
		t.Fatalf("Get(99) should be empty")
	}

	// Duplicate strings still allocate distinct stable indices.
	i1 := st.Add("dup")
	i2 := st.Add("dup")
	if i1 != 2 || i2 != 3 {
		t.Fatalf("Add duplicate indices = (%d, %d), want (2, 3)", i1, i2)
	}
	if st.Get(i1) != "dup" || st.Get(i2) != "dup" || st.Get(1) != "init1" {
		t.Fatalf("string entries corrupted: %v", st.vals)
	}

	st.Reset()
	if st.Len() != 0 {
		t.Fatalf("Len after Reset = %d, want 0", st.Len())
	}
	if _, ok := st.Lookup(0); ok {
		t.Fatalf("Lookup(0) after Reset should be false")
	}
}
