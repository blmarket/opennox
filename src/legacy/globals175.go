package legacy

import "unsafe"

// Functions that add the fields of bytes, words and dwords to the packets, their fields of strings,
// and their fields of data, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

// newPacketField allocates a field of zeroes, or none.
func newPacketField() *nox_packet_field_t {
	return nativeAlloc[nox_packet_field_t]()
}

func sub_42BCE0(this *nox_packet_t, a2 *int8, a3 int8) *nox_packet_field_t {
	// Adds a field of the byte a3 (of the id a2) to the head of the packet, of none if it cannot
	// be allocated.
	var f *nox_packet_field_t
	if p := newPacketField(); p != nil {
		f = sub_42C7F0(p, a2, a3)
	}
	return sub_42C360(this, f)
}

func sub_42BD50(this *nox_packet_t, a2 *int8, a3 int8) *nox_packet_field_t {
	// Adds a field of the word a3 (sign extended).
	var f *nox_packet_field_t
	if p := newPacketField(); p != nil {
		f = sub_42C820(p, a2, a3)
	}
	return sub_42C360(this, f)
}

func sub_42BDC0(this *nox_packet_t, a2 *int8, a3 int8) *nox_packet_field_t {
	// Adds a field of the dword a3 (sign extended).
	var f *nox_packet_field_t
	if p := newPacketField(); p != nil {
		f = sub_42C8B0(p, a2, a3)
	}
	return sub_42C360(this, f)
}

func sub_42BE30(this *nox_packet_t, a2 *int8, a3 *int8) *nox_packet_field_t {
	// Adds a field of the string a3.
	var f *nox_packet_field_t
	if p := newPacketField(); p != nil {
		f = sub_42C8E0(p, a2, a3)
	}
	return sub_42C360(this, f)
}

func sub_42BEA0(this *nox_packet_t, a2 *int8, a3 unsafe.Pointer, a4 uint16) *nox_packet_field_t {
	// Adds a field of the a4 bytes of data at a3.
	var f *nox_packet_field_t
	if p := newPacketField(); p != nil {
		f = sub_42C910(p, a2, a3, a4)
	}
	return sub_42C360(this, f)
}
