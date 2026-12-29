package xfercodec

import (
	"bytes"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"

	"github.com/fxamacker/cbor/v2"
)

type testColor struct {
	_          struct{} `cbor:",toarray"`
	R, G, B, A byte
}

type testSetLabel struct {
	Object int        `cbor:"1,keyasint"`
	Label  string     `cbor:"2,keyasint,omitempty"`
	Color  *testColor `cbor:"3,keyasint,omitempty"`
}

func (m *testSetLabel) CBORType() string { return "Obj.SetLabel" }

type testPing struct {
	Seq uint32 `cbor:"1,keyasint"`
}

func (m *testPing) CBORType() string { return "Sys.Ping" }

type nonPtrMsg struct{}

func (nonPtrMsg) CBORType() string { return "Bad.NonPtr" }

func TestWireCompatibility(t *testing.T) {
	r := NewRegistry()
	r.Register(&testSetLabel{})

	// Wire fixture matching the legacy CBOR encoding:
	// [ ["Obj.SetLabel", {1: 42, 2: "Hero", 3: [255, 128, 0, 255]}] ]
	// Encoded using canonical CBOR array-of-2-element-arrays format.
	wantHex := "81826c4f626a2e5365744c6162656ca301182a02644865726f038418ff18800018ff"
	wantWire, err := hex.DecodeString(wantHex)
	if err != nil {
		t.Fatal(err)
	}

	orig := &testSetLabel{
		Object: 42,
		Label:  "Hero",
		Color:  &testColor{R: 255, G: 128, B: 0, A: 255},
	}
	encoded, err := r.Encode([]Message{orig})
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	if !bytes.Equal(encoded, wantWire) {
		t.Fatalf("wire mismatch:\ngot:  %x\nwant: %x", encoded, wantWire)
	}

	decoded, err := r.Decode(wantWire)
	if err != nil {
		t.Fatalf("Decode fixture failed: %v", err)
	}
	if len(decoded) != 1 || !reflect.DeepEqual(decoded[0], orig) {
		t.Fatalf("decoded = %#v, want [%#v]", decoded, orig)
	}
}

func TestMalformedOuterBatchFailsAsUnit(t *testing.T) {
	r := NewRegistry()
	r.Register(&testPing{})

	msgs, err := r.Decode([]byte{0xff, 0x01, 0x02})
	if err == nil {
		t.Fatalf("expected error for malformed outer batch")
	}
	if msgs != nil {
		t.Fatalf("expected nil messages on outer error, got %#v", msgs)
	}
}

func TestPartialDecodeWithUnknownAndMalformedEntries(t *testing.T) {
	r := NewRegistry()
	r.Register(&testSetLabel{})
	r.Register(&testPing{})

	m1Bytes, err := cbor.Marshal(&testPing{Seq: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Malformed payload for Sys.Ping (string instead of struct/map).
	badPayload, err := cbor.Marshal("not-a-struct")
	if err != nil {
		t.Fatal(err)
	}
	m2Bytes, err := cbor.Marshal(&testSetLabel{Object: 7, Label: "Boss"})
	if err != nil {
		t.Fatal(err)
	}
	unknownPayload, err := cbor.Marshal(map[int]int{1: 99})
	if err != nil {
		t.Fatal(err)
	}

	rawBatch, err := cbor.Marshal([]entry{
		{Type: "Sys.Ping", Data: m1Bytes},
		{Type: "Unknown.Type", Data: unknownPayload},
		{Type: "Sys.Ping", Data: badPayload},
		{Type: "Obj.SetLabel", Data: m2Bytes},
	})
	if err != nil {
		t.Fatal(err)
	}

	msgs, err := r.Decode(rawBatch)
	if err == nil {
		t.Fatalf("expected error for unknown and malformed entries")
	}
	var unkErr *UnknownTypeError
	if !errors.As(err, &unkErr) || unkErr.Type != "Unknown.Type" {
		t.Fatalf("expected UnknownTypeError for Unknown.Type, got %v", err)
	}
	var decErr *EntryDecodeError
	if !errors.As(err, &decErr) || decErr.Type != "Sys.Ping" {
		t.Fatalf("expected EntryDecodeError for Sys.Ping, got %v", err)
	}

	want := []Message{
		&testPing{Seq: 1},
		&testSetLabel{Object: 7, Label: "Boss"},
	}
	if !reflect.DeepEqual(msgs, want) {
		t.Fatalf("partial msgs = %#v, want %#v", msgs, want)
	}
}

func TestRegisterValidation(t *testing.T) {
	r := NewRegistry()
	r.Register(&testPing{})

	assertPanics := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("%s: expected panic", name)
			}
		}()
		fn()
	}

	assertPanics("duplicate", func() { r.Register(&testPing{}) })
	assertPanics("non-pointer", func() { r.Register(nonPtrMsg{}) })
	assertPanics("nil", func() { r.Register(nil) })
}
