package scriptstack

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestDifferentialStackPushPopAndBounds(t *testing.T) {
	var s Stack
	if s.Len() != 0 {
		t.Fatalf("fresh Len() = %d, want 0", s.Len())
	}
	if s.Pop() != 0 || s.PopI32() != 0 || s.PopF32() != 0 || s.PopBool() {
		t.Fatalf("empty stack pops must return zero values")
	}
	if p := s.PopPoint(); p != (image.Point{}) {
		t.Fatalf("empty PopPoint() = %v, want (0,0)", p)
	}
	if pf := s.PopPointf(); pf != (types.Pointf{}) {
		t.Fatalf("empty PopPointf() = %v, want (0,0)", pf)
	}
	if s.At(-1) != 0 || s.At(0) != 0 || s.At(5) != 0 {
		t.Fatalf("out-of-bounds At() must return 0")
	}

	// Push mixed typed values and verify LIFO semantics & raw bit preservation.
	s.Push(0xcafebabe)
	s.PushI32(math.MinInt32)
	s.PushBool(true)
	s.PushBool(false)
	s.Push(42) // non-1 truthy value for PopBool
	negZero := float32(math.Copysign(0, -1))
	s.PushF32(negZero)
	s.PushI32(-15)
	s.PushI32(30)
	s.PushF32(3.25)
	s.PushF32(-4.5)

	if s.Len() != 10 {
		t.Fatalf("Len() = %d, want 10", s.Len())
	}
	if s.At(0) != 0xcafebabe || s.At(1) != uint32(math.MaxUint32/2+1) {
		t.Fatalf("At(0)=0x%x At(1)=0x%x unexpected", s.At(0), s.At(1))
	}
	if s.At(-2) != 0 || s.At(10) != 0 {
		t.Fatalf("out-of-bounds At() on non-empty stack must return 0")
	}

	if pf := s.PopPointf(); pf != (types.Pointf{X: 3.25, Y: -4.5}) {
		t.Fatalf("PopPointf() = %v, want (3.25,-4.5)", pf)
	}
	if p := s.PopPoint(); p != image.Pt(-15, 30) {
		t.Fatalf("PopPoint() = %v, want (-15,30)", p)
	}
	if bits := math.Float32bits(s.PopF32()); bits != math.Float32bits(negZero) {
		t.Fatalf("PopF32(-0.0) bits = 0x%x, want 0x%x", bits, math.Float32bits(negZero))
	}
	if !s.PopBool() {
		t.Fatalf("PopBool(42) = false, want true")
	}
	if s.PopBool() {
		t.Fatalf("PopBool(false) = true, want false")
	}
	if !s.PopBool() {
		t.Fatalf("PopBool(true) = false, want true")
	}
	if got := s.PopI32(); got != math.MinInt32 {
		t.Fatalf("PopI32() = %d, want %d", got, math.MinInt32)
	}
	if got := s.Pop(); got != 0xcafebabe {
		t.Fatalf("Pop() = 0x%x, want 0xcafebabe", got)
	}
	if s.Len() != 0 {
		t.Fatalf("final Len() = %d, want 0", s.Len())
	}

	// Reset clears stack while keeping backing capacity reusable.
	s.Push(1)
	s.Push(2)
	s.Reset()
	if s.Len() != 0 || s.At(0) != 0 {
		t.Fatalf("Reset did not clear stack: len=%d at0=%d", s.Len(), s.At(0))
	}
}

func TestDifferentialStackAdjust(t *testing.T) {
	var s Stack

	// Case 1: Exact match (n == prev+size) is a no-op.
	s.Push(10)
	s.Push(20)
	s.Adjust(1, 1)
	if s.Len() != 2 || s.At(0) != 10 || s.At(1) != 20 {
		t.Fatalf("exact match Adjust modified stack: %v", s.vals)
	}

	// Case 2: size != 0 and n != 0 preserves top value on top of prev frame.
	s.Push(30)
	s.Push(40)
	s.Adjust(1, 1)
	if s.Len() != 2 || s.At(0) != 10 || s.At(1) != 40 {
		t.Fatalf("Adjust(1, 1) = %v, want [10 40]", s.vals)
	}

	// Case 3: size == 0 truncates stack down to prev.
	s.Push(50)
	s.Push(60)
	s.Adjust(1, 0)
	if s.Len() != 1 || s.At(0) != 10 {
		t.Fatalf("Adjust(1, 0) = %v, want [10]", s.vals)
	}

	// Case 4: size != 0 and n == 0 pushes 0 on top of empty stack.
	s.Reset()
	s.Adjust(0, 1)
	if s.Len() != 1 || s.At(0) != 0 {
		t.Fatalf("Adjust(0, 1) on empty = %v, want [0]", s.vals)
	}
}

func TestDifferentialStringsTable(t *testing.T) {
	var st Strings
	if st.Len() != 0 {
		t.Fatalf("fresh Strings.Len() = %d, want 0", st.Len())
	}
	if v, ok := st.Lookup(0); ok || v != "" {
		t.Fatalf("empty Lookup(0) = (%q, %v), want (\"\", false)", v, ok)
	}
	if v := st.Get(0); v != "" {
		t.Fatalf("empty Get(0) = %q, want \"\"", v)
	}

	st.Set([]string{"alpha", "beta"})
	if st.Len() != 2 {
		t.Fatalf("Len after Set = %d, want 2", st.Len())
	}
	if v, ok := st.Lookup(1); !ok || v != "beta" {
		t.Fatalf("Lookup(1) = (%q, %v), want (beta, true)", v, ok)
	}
	if v := st.Get(0); v != "alpha" {
		t.Fatalf("Get(0) = %q, want alpha", v)
	}

	// Add never deduplicates and always returns the new monotonically increasing index.
	idx1 := st.Add("alpha")
	idx2 := st.Add("alpha")
	if idx1 != 2 || idx2 != 3 {
		t.Fatalf("Add returned (%d, %d), want (2, 3)", idx1, idx2)
	}
	if st.Len() != 4 || st.Get(idx1) != "alpha" || st.Get(idx2) != "alpha" {
		t.Fatalf("Strings state unexpected after Add: %v", st.vals)
	}
	if _, ok := st.Lookup(4); ok {
		t.Fatalf("Lookup(4) should be out of bounds")
	}

	// Reset clears both length and references in backing slice.
	backing := st.vals
	st.Reset()
	if st.Len() != 0 {
		t.Fatalf("Len after Reset = %d, want 0", st.Len())
	}
	for i, s := range backing {
		if s != "" {
			t.Fatalf("backing[%d] = %q after Reset, want empty string", i, s)
		}
	}
}
