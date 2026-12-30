package funcptr

import "testing"

func sampleVoid(v *int) { *v += 7 }

func sampleWithReturn(a, b int) int { return a*10 + b }

func TestCallbackIdentityAndInvocation(t *testing.T) {
	a := New("sampleVoid", sampleVoid)
	alias := a
	b := New("sampleVoid", sampleVoid)

	if a != alias {
		t.Fatalf("expected alias to share descriptor identity: %p != %p", a, alias)
	}
	if a == b {
		t.Fatalf("expected separate New calls to produce distinct identities even for same Go function")
	}
	if got := a.Name(); got != "sampleVoid" {
		t.Fatalf("Name() = %q, want %q", got, "sampleVoid")
	}

	x := 3
	a.Func()(&x)
	if x != 10 {
		t.Fatalf("x = %d, want 10", x)
	}

	// Second signature with a return value.
	r := New("sampleWithReturn", sampleWithReturn)
	if r.Name() != "sampleWithReturn" {
		t.Fatalf("Name() = %q, want %q", r.Name(), "sampleWithReturn")
	}
	if got := r.Func()(4, 2); got != 42 {
		t.Fatalf("sampleWithReturn(4, 2) = %d, want 42", got)
	}
}
