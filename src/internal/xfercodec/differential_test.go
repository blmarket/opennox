package xfercodec

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

type diffAlpha struct {
	ID   int    `cbor:"1,keyasint"`
	Name string `cbor:"2,keyasint,omitempty"`
}

func (m *diffAlpha) CBORType() string { return "Diff.Alpha" }

type diffBeta struct {
	Count uint32 `cbor:"1,keyasint"`
	Flag  bool   `cbor:"2,keyasint"`
}

func (m *diffBeta) CBORType() string { return "Diff.Beta" }

type diffValueMsg struct {
	V int
}

func (diffValueMsg) CBORType() string { return "Diff.Value" }

type diffUnmarshalableMsg struct {
	Bad chan int `cbor:"1,keyasint"`
}

func (m *diffUnmarshalableMsg) CBORType() string { return "Diff.Bad" }

func TestDifferentialRegistryLifecycleAndRoundTrip(t *testing.T) {
	// Constructed via NewRegistry.
	r := NewRegistry()
	r.Register(&diffAlpha{})
	r.Register(&diffBeta{})

	// Empty batch round-trip.
	emptyWire, err := r.Encode(nil)
	if err != nil {
		t.Fatalf("Encode(nil) failed: %v", err)
	}
	emptyDecoded, err := r.Decode(emptyWire)
	if err != nil {
		t.Fatalf("Decode(empty) failed: %v", err)
	}
	if len(emptyDecoded) != 0 {
		t.Fatalf("Decode(empty) = %#v, want empty", emptyDecoded)
	}

	// Multi-message round-trip preserves order and distinct values.
	input := []Message{
		&diffAlpha{ID: 10, Name: "Hero"},
		&diffBeta{Count: 77, Flag: true},
		&diffAlpha{ID: -5},
	}
	wire, err := r.Encode(input)
	if err != nil {
		t.Fatalf("Encode(input) failed: %v", err)
	}
	got, err := r.Decode(wire)
	if err != nil {
		t.Fatalf("Decode(wire) failed: %v", err)
	}
	if !reflect.DeepEqual(got, input) {
		t.Fatalf("round-trip mismatch:\ngot:  %#v\nwant: %#v", got, input)
	}

	// Zero-value Registry lazily initializes its internal map on Register.
	var zeroReg Registry
	zeroReg.Register(&diffBeta{})
	zwire, err := zeroReg.Encode([]Message{&diffBeta{Count: 9, Flag: false}})
	if err != nil {
		t.Fatalf("zero Registry Encode failed: %v", err)
	}
	zgot, err := zeroReg.Decode(zwire)
	if err != nil {
		t.Fatalf("zero Registry Decode failed: %v", err)
	}
	wantZero := []Message{&diffBeta{Count: 9, Flag: false}}
	if !reflect.DeepEqual(zgot, wantZero) {
		t.Fatalf("zero Registry round-trip = %#v, want %#v", zgot, wantZero)
	}
}

func TestDifferentialRegisterPanics(t *testing.T) {
	r := NewRegistry()
	r.Register(&diffAlpha{})

	cases := []struct {
		name      string
		wantPanic string
		fn        func()
	}{
		{
			name:      "nil message",
			wantPanic: "nil message",
			fn:        func() { r.Register(nil) },
		},
		{
			name:      "duplicate type",
			wantPanic: "already registered",
			fn:        func() { r.Register(&diffAlpha{}) },
		},
		{
			name:      "non-pointer message",
			wantPanic: "must be a pointer",
			fn:        func() { r.Register(diffValueMsg{V: 1}) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				rec := recover()
				if rec == nil {
					t.Fatalf("expected panic %q, got none", tc.wantPanic)
				}
				if got, ok := rec.(string); !ok || got != tc.wantPanic {
					t.Fatalf("panic = %#v, want %q", rec, tc.wantPanic)
				}
			}()
			tc.fn()
		})
	}
}

func TestDifferentialEncodeAndDecodeErrorPaths(t *testing.T) {
	r := NewRegistry()
	r.Register(&diffAlpha{})
	r.Register(&diffBeta{})

	// Encode fails when an entry cannot be marshaled by CBOR.
	if out, err := r.Encode([]Message{&diffUnmarshalableMsg{Bad: make(chan int)}}); err == nil {
		t.Fatalf("expected Encode error for unsupported chan field, got %x", out)
	}

	// Malformed outer CBOR fails as a whole with nil message slice.
	if msgs, err := r.Decode([]byte{0xff, 0x00}); err == nil || msgs != nil {
		t.Fatalf("malformed outer decode = (%#v, %v), want (nil, non-nil)", msgs, err)
	} else if !strings.Contains(err.Error(), "cannot decode CBOR xfer") {
		t.Fatalf("unexpected outer error message: %v", err)
	}

	// Partial decode: valid entries survive while unknown and malformed entries produce typed errors.
	okAlpha, err := cbor.Marshal(&diffAlpha{ID: 3, Name: "ok"})
	if err != nil {
		t.Fatal(err)
	}
	okBeta, err := cbor.Marshal(&diffBeta{Count: 12, Flag: true})
	if err != nil {
		t.Fatal(err)
	}
	badBeta, err := cbor.Marshal("wrong-type-for-struct")
	if err != nil {
		t.Fatal(err)
	}
	unknownData, err := cbor.Marshal(map[int]string{1: "x"})
	if err != nil {
		t.Fatal(err)
	}

	batch, err := cbor.Marshal([]entry{
		{Type: "Diff.Alpha", Data: okAlpha},
		{Type: "Diff.Unknown", Data: unknownData},
		{Type: "Diff.Beta", Data: badBeta},
		{Type: "Diff.Beta", Data: okBeta},
	})
	if err != nil {
		t.Fatal(err)
	}

	msgs, err := r.Decode(batch)
	if err == nil {
		t.Fatalf("expected joined error from partial decode")
	}

	wantMsgs := []Message{
		&diffAlpha{ID: 3, Name: "ok"},
		&diffBeta{Count: 12, Flag: true},
	}
	if !reflect.DeepEqual(msgs, wantMsgs) {
		t.Fatalf("partial decode msgs = %#v, want %#v", msgs, wantMsgs)
	}

	var unkErr *UnknownTypeError
	if !errors.As(err, &unkErr) {
		t.Fatalf("expected UnknownTypeError in %v", err)
	}
	if unkErr.Type != "Diff.Unknown" {
		t.Fatalf("UnknownTypeError.Type = %q, want %q", unkErr.Type, "Diff.Unknown")
	}
	if got := unkErr.Error(); got != `unsupported CBOR xfer type "Diff.Unknown"` {
		t.Fatalf("UnknownTypeError.Error() = %q", got)
	}

	var decErr *EntryDecodeError
	if !errors.As(err, &decErr) {
		t.Fatalf("expected EntryDecodeError in %v", err)
	}
	if decErr.Type != "Diff.Beta" {
		t.Fatalf("EntryDecodeError.Type = %q, want %q", decErr.Type, "Diff.Beta")
	}
	if decErr.Unwrap() == nil || decErr.Unwrap() != decErr.Err {
		t.Fatalf("EntryDecodeError.Unwrap() = %v, want %v", decErr.Unwrap(), decErr.Err)
	}
	if got := decErr.Error(); !strings.HasPrefix(got, `cannot decode CBOR xfer "Diff.Beta": `) {
		t.Fatalf("EntryDecodeError.Error() = %q", got)
	}
}
