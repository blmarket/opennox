package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern uint32_t dword_5d4594_1197320;
extern uint32_t dword_5d4594_1197332;
extern uint32_t dword_5d4594_1197336;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions of the votes of the client, the statuses of the timers of the net, and the searches of
// the names of tables, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_48D340
func sub_48D340() C.int {
	// Votes (or unvotes) by the window of the vote (at 1197320), of its flag (at 1197332), unless
	// sent (at 1197336).
	if callField94(winAt(C.dword_5d4594_1197320), 16404, 0, 0) != 0 {
		C.dword_5d4594_1197332 = 0
		if C.dword_5d4594_1197336 == 1 {
			res := nox_xxx_clientVote_48D3E0()
			C.dword_5d4594_1197336 = C.dword_5d4594_1197332
			return res
		}
		C.dword_5d4594_1197336 = 0
		return 0
	}
	C.dword_5d4594_1197332 = 1
	if C.dword_5d4594_1197336 == 0 {
		res := sub_48D3B0()
		C.dword_5d4594_1197336 = C.dword_5d4594_1197332
		return res
	}
	C.dword_5d4594_1197336 = 1
	return 1
}

//export nox_xxx_netTimerStatus_4D8F50
func nox_xxx_netTimerStatus_4D8F50(a1, a2 C.int) C.int {
	// Sends the status (0xD3) of the timer a2, of the time left of the timeout and the frame, to the
	// player a1.
	var b [13]byte
	b[0] = 0xD3
	binary.LittleEndian.PutUint32(b[1:], uint32(a2))
	binary.LittleEndian.PutUint32(b[5:], uint32(sub_40A230()))
	binary.LittleEndian.PutUint32(b[9:], gameFrame())
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&b[0]), 13, 0, 1, 1)
}

type sortedNameTable142 struct {
	Base  uint32
	Count uint32
}

var _ = [1]struct{}{}[4-unsafe.Offsetof(sortedNameTable142{}.Count)]

//export sub_486A10
func sub_486A10(a1 C.int, a2 unsafe.Pointer) C.uint {
	// The index of the name a2 (of any case) in the table a1 (of entries of 36 bytes at 0, sorted,
	// and their count at 4), or -1.
	tbl := (*sortedNameTable142)(intPtr(a1))
	base := intPtr(C.int(tbl.Base))
	v2 := C.bsearch(a2, base, C.size_t(tbl.Count), 0x24, (*[0]byte)(unsafe.Pointer(C.nox_strcmpi)))
	if v2 == nil {
		return 0xFFFFFFFF
	}
	return C.uint((uintptr(v2) - uintptr(base)) / 0x24)
}
