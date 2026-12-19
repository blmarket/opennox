package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import (
	"encoding/binary"
	"math/bits"
	"unsafe"
)

// Functions of the buffers of the packets, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

//export sub_42C480
func sub_42C480(this *C.nox_packet_t, a2 *C.uint) *C.uint16_t {
	// The buffer (of calloc, of its size at a2) of the packet this: its size and id (of 16 bits, in
	// the order of the net), then its fields (their ids, types and sizes in the order of the net,
	// and their data, padded to 4 bytes), of the fields put back in the order of the host.
	size := uint32(4)
	for f := this.head; f != nil; f = f.next {
		v := size + 8
		size = uint32(f.size) + v + (-((uint32(uint8(f.size)) + uint32(uint8(v))) & 3) & 3)
	}
	*a2 = C.uint(size)
	buf := C.calloc(1, C.size_t(size))
	dst := unsafe.Slice((*byte)(buf), size)
	*(*uint16)(buf) = bits.ReverseBytes16(uint16(size))
	(*[2]uint16)(buf)[1] = bits.ReverseBytes16(uint16(this.id))
	off := 4
	for f := this.head; f != nil; f = f.next {
		sub_42CC70(f)
		binary.LittleEndian.PutUint32(dst[off:], *(*uint32)(unsafe.Pointer(f)))
		binary.LittleEndian.PutUint32(dst[off+4:], (*[2]uint32)(unsafe.Pointer(f))[1])
		n := int(bits.ReverseBytes16(uint16(f.size)))
		copy(dst[off+8:off+8+n], unsafe.Slice((*byte)(f.data), n))
		off += 8 + n + (-(n & 3) & 3)
		sub_42CCE0(f)
	}
	return (*C.uint16_t)(buf)
}
