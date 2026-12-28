package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that set the fields of packets (of bytes, words, dwords, strings and data), and free
// their lists, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

type packetFieldRaw82 struct {
	_    [8]byte
	Data uint32
	Next uint32
}

// setField resets the field, and sets its id a2 (of 4 bytes), its type, and its data (of n bytes,
// of a copy of p).
func setField(this *nox_packet_field_t, a2 *int8, typ uint16, p unsafe.Pointer, n uint16) unsafe.Pointer {
	sub_42C770(this)
	cStrncpy(&this.id[0], a2, 4)
	this.data_type = typ
	this.size = n
	data := alloc.AllocPinned(1, uintptr(n))
	// (The pointers as words: the stores of Go pointers see the old values, which can be of none.)
	raw := (*packetFieldRaw82)(unsafe.Pointer(this))
	raw.Data = uint32(uintptr(data))
	cMemcpy(data, p, uint32(this.size))
	raw.Next = 0
	return data
}

func sub_42C9A0(this *nox_packet_field_t, a2 *int8, a3 int8) *int8 {
	return (*int8)(setField(this, a2, 2, unsafe.Pointer(&a3), 1))
}

func sub_42CA00(this *nox_packet_field_t, a2 *int8, a3 int8) *int8 {
	v := int32(a3)
	return (*int8)(setField(this, a2, 3, unsafe.Pointer(&v), 2))
}

func sub_42CB20(this *nox_packet_field_t, a2 *int8, a3 int8) *int8 {
	v := int32(a3)
	return (*int8)(setField(this, a2, 6, unsafe.Pointer(&v), 4))
}

func sub_42CB80(this *nox_packet_field_t, a2 *int8, a3 *int8) *int8 {
	return (*int8)(setField(this, a2, 7, unsafe.Pointer(a3), uint16(cStrlen(a3)+1)))
}

func sub_42CBF0(this *nox_packet_field_t, a2 *int8, a3 unsafe.Pointer, a4 uint16) unsafe.Pointer {
	return setField(this, a2, 20, a3, uint16(a4))
}

func sub_42CC50(this *nox_packet_field_t) int32 {
	return sub_42C770(this)
}

func sub_42C7F0(this *nox_packet_field_t, a2 *int8, a3 int8) *nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42C9A0(this, a2, a3)
	return this
}

func sub_42C820(this *nox_packet_field_t, a2 *int8, a3 int8) *nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CA00(this, a2, a3)
	return this
}

func sub_42C8B0(this *nox_packet_field_t, a2 *int8, a3 int8) *nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CB20(this, a2, a3)
	return this
}

func sub_42C8E0(this *nox_packet_field_t, a2 *int8, a3 *int8) *nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CB80(this, a2, a3)
	return this
}

func sub_42C910(this *nox_packet_field_t, a2 *int8, a3 unsafe.Pointer, a4 uint16) *nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CBF0(this, a2, a3, a4)
	return this
}

func sub_42C330(this *nox_packet_t) {
	// Resets and frees the fields of the packet.
	for it := this.head; it != nil; {
		next := it.next
		sub_42CC50(it)
		alloc.FreePinned(unsafe.Pointer(it))
		it = next
	}
}
