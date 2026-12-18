package client

import (
	"testing"
	"unsafe"
)

func TestDrawableLinkTypeField0Bytes(t *testing.T) {
	var dr Drawable
	typ := &ObjectType{
		HWidth:  0x34,
		HHeight: 0x12,
		ShapeR:  5.0,
	}
	dr.LinkType(7, typ)

	if dr.TypeIDVal != 7 {
		t.Fatalf("TypeIDVal = %d, want 7", dr.TypeIDVal)
	}
	raw := (*[4]byte)(unsafe.Pointer(&dr.Field_0))
	if raw[0] != 0x34 || raw[1] != 0x12 || raw[2] != 0 || raw[3] != 0 {
		t.Fatalf("Field_0 bytes = %#x, want [0x34 0x12 0x00 0x00]", *raw)
	}

	// Verify uint16 bit-shift decoding matches byte offsets 2, 4, 6 used in sight.go.
	dr.Field_0 = 0x56781234
	dr.Field_1 = 0xabcd0123
	if got := uint16(dr.Field_0 >> 16); got != 0x5678 {
		t.Fatalf("offset 2 uint16 = %#x, want 0x5678", got)
	}
	if got := uint16(dr.Field_1); got != 0x0123 {
		t.Fatalf("offset 4 uint16 = %#x, want 0x0123", got)
	}
	if got := uint16(dr.Field_1 >> 16); got != 0xabcd {
		t.Fatalf("offset 6 uint16 = %#x, want 0xabcd", got)
	}
}
