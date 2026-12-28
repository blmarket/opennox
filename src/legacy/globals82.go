package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
*/
import "C"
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
func setField(this *C.nox_packet_field_t, a2 *C.char, typ C.uint16_t, p unsafe.Pointer, n C.uint16_t) unsafe.Pointer {
	sub_42C770(this)
	C.strncpy(&this.id[0], a2, 4)
	this.data_type = typ
	this.size = n
	data := alloc.AllocPinned(1, uintptr(n))
	// (The pointers as words: the stores of Go pointers see the old values, which can be of none.)
	raw := (*packetFieldRaw82)(unsafe.Pointer(this))
	raw.Data = uint32(uintptr(data))
	C.memcpy(data, p, C.size_t(this.size))
	raw.Next = 0
	return data
}

//export sub_42C9A0
func sub_42C9A0(this *C.nox_packet_field_t, a2 *C.char, a3 C.char) *C.char {
	return (*C.char)(setField(this, a2, 2, unsafe.Pointer(&a3), 1))
}

//export sub_42CA00
func sub_42CA00(this *C.nox_packet_field_t, a2 *C.char, a3 C.char) *C.char {
	v := int32(a3)
	return (*C.char)(setField(this, a2, 3, unsafe.Pointer(&v), 2))
}

//export sub_42CB20
func sub_42CB20(this *C.nox_packet_field_t, a2 *C.char, a3 C.char) *C.char {
	v := int32(a3)
	return (*C.char)(setField(this, a2, 6, unsafe.Pointer(&v), 4))
}

//export sub_42CB80
func sub_42CB80(this *C.nox_packet_field_t, a2 *C.char, a3 *C.char) *C.char {
	return (*C.char)(setField(this, a2, 7, unsafe.Pointer(a3), C.uint16_t(C.strlen(a3)+1)))
}

//export sub_42CBF0
func sub_42CBF0(this *C.nox_packet_field_t, a2 *C.char, a3 unsafe.Pointer, a4 C.ushort) unsafe.Pointer {
	return setField(this, a2, 20, a3, C.uint16_t(a4))
}

//export sub_42CC50
func sub_42CC50(this *C.nox_packet_field_t) C.int {
	return sub_42C770(this)
}

//export sub_42C7F0
func sub_42C7F0(this *C.nox_packet_field_t, a2 *C.char, a3 C.char) *C.nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42C9A0(this, a2, a3)
	return this
}

//export sub_42C820
func sub_42C820(this *C.nox_packet_field_t, a2 *C.char, a3 C.char) *C.nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CA00(this, a2, a3)
	return this
}

//export sub_42C8B0
func sub_42C8B0(this *C.nox_packet_field_t, a2 *C.char, a3 C.char) *C.nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CB20(this, a2, a3)
	return this
}

//export sub_42C8E0
func sub_42C8E0(this *C.nox_packet_field_t, a2 *C.char, a3 *C.char) *C.nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CB80(this, a2, a3)
	return this
}

//export sub_42C910
func sub_42C910(this *C.nox_packet_field_t, a2 *C.char, a3 unsafe.Pointer, a4 C.ushort) *C.nox_packet_field_t {
	(*packetFieldRaw82)(unsafe.Pointer(this)).Data = 0
	sub_42CBF0(this, a2, a3, a4)
	return this
}

//export sub_42C330
func sub_42C330(this *C.nox_packet_t) {
	// Resets and frees the fields of the packet.
	for it := this.head; it != nil; {
		next := it.next
		sub_42CC50(it)
		alloc.FreePinned(unsafe.Pointer(it))
		it = next
	}
}
