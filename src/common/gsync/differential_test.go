package gsync

import "testing"

func TestDifferentialMap(t *testing.T) {
	var m Map[string, int]

	// Missing key returns zero value and false.
	if v, ok := m.Load("missing"); ok || v != 0 {
		t.Fatalf("Load(missing) = (%d, %v), want (0, false)", v, ok)
	}

	// Store and Load round-trip, including overwrite.
	m.Store("alpha", 42)
	if v, ok := m.Load("alpha"); !ok || v != 42 {
		t.Fatalf("Load(alpha) = (%d, %v), want (42, true)", v, ok)
	}
	m.Store("alpha", 99)
	if v, ok := m.Load("alpha"); !ok || v != 99 {
		t.Fatalf("Load(alpha) after overwrite = (%d, %v), want (99, true)", v, ok)
	}

	// Delete removes existing key and is a no-op for missing keys.
	m.Delete("alpha")
	if v, ok := m.Load("alpha"); ok || v != 0 {
		t.Fatalf("Load(alpha) after Delete = (%d, %v), want (0, false)", v, ok)
	}
	m.Delete("never-existed")
}

func TestDifferentialPool(t *testing.T) {
	// Default Pool (New == nil) allocates zero value on miss.
	var p Pool[int]
	v := p.Get()
	if v == nil || *v != 0 {
		t.Fatalf("default Pool.Get() = %v, want non-nil pointer to 0", v)
	}

	// Put(nil) is ignored and does not poison Get.
	p.Put(nil)
	if v2 := p.Get(); v2 == nil {
		t.Fatalf("Pool.Get() after Put(nil) returned nil")
	}

	// Put non-nil value and retrieve it from the pool (exercises pooled hit branch).
	sentinel := new(int)
	*sentinel = 12345
	hit := false
	for i := 0; i < 10; i++ {
		p.Put(sentinel)
		got := p.Get()
		if got == sentinel && *got == 12345 {
			hit = true
			break
		}
	}
	if !hit {
		t.Fatalf("expected Pool.Get() to return pooled pointer")
	}

	// Custom New function is invoked on miss.
	calls := 0
	pCustom := Pool[int]{
		New: func() *int {
			calls++
			x := 777
			return &x
		},
	}
	got := pCustom.Get()
	if got == nil || *got != 777 || calls != 1 {
		t.Fatalf("custom Pool.Get() = (%v, calls=%d), want (777, calls=1)", got, calls)
	}
}
