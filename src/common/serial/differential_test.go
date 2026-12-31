package serial

import "testing"

func TestDifferentialSerial(t *testing.T) {
	old := serial
	t.Cleanup(func() { serial = old })

	// Empty state.
	SetSerial("")
	if got, ok := Serial(); ok || got != "" {
		t.Fatalf("Serial() after clear = (%q, %v), want (\"\", false)", got, ok)
	}

	// Generate produces a valid 22-digit numeric serial.
	code := Generate()
	if len(code) != size {
		t.Fatalf("len(Generate()) = %d, want %d", len(code), size)
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			t.Fatalf("Generate()[%d] = %q, want digit", i, code[i])
		}
	}

	// Valid SetSerial round-trip.
	SetSerial(code)
	if got, ok := Serial(); !ok || got != code {
		t.Fatalf("Serial() = (%q, %v), want (%q, true)", got, ok, code)
	}

	// Invalid lengths panic and preserve previous serial.
	for _, bad := range []string{"1", "123456789012345678901", "12345678901234567890123"} {
		func() {
			defer func() {
				r := recover()
				want := "invalid serial: " + bad
				if r != want {
					t.Fatalf("SetSerial(%q) panic = %v, want %q", bad, r, want)
				}
			}()
			SetSerial(bad)
		}()
		if got, ok := Serial(); !ok || got != code {
			t.Fatalf("Serial() mutated after panic: (%q, %v), want (%q, true)", got, ok, code)
		}
	}

	// Clearing again succeeds.
	SetSerial("")
	if got, ok := Serial(); ok || got != "" {
		t.Fatalf("Serial() after second clear = (%q, %v), want (\"\", false)", got, ok)
	}
}
