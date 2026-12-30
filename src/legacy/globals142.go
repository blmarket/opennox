package legacy

import (
	"encoding/binary"
	"unsafe"
)

// Functions of the votes of the client, the statuses of the timers of the net, and the searches of
// the names of tables, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_48D340() int32 {
	// Votes (or unvotes) by the window of the vote (at 1197320), of its flag (at 1197332), unless
	// sent (at 1197336).
	if callField94(winAt((*nox_window)(intPtr(int32(dword_5d4594_1197320)))), 16404, 0, 0) != 0 {
		dword_5d4594_1197332 = 0
		if dword_5d4594_1197336 == 1 {
			res := nox_xxx_clientVote_48D3E0()
			dword_5d4594_1197336 = dword_5d4594_1197332
			return res
		}
		dword_5d4594_1197336 = 0
		return 0
	}
	dword_5d4594_1197332 = 1
	if dword_5d4594_1197336 == 0 {
		res := sub_48D3B0()
		dword_5d4594_1197336 = dword_5d4594_1197332
		return res
	}
	dword_5d4594_1197336 = 1
	return 1
}

func nox_xxx_netTimerStatus_4D8F50(a1, a2 int32) int32 {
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

func sub_486A10(a1 *sortedNameTable142, a2 unsafe.Pointer) uint32 {
	// The index of the name a2 (of any case) in the table a1 (of entries of 36 bytes at 0, sorted,
	// and their count at 4), or -1.
	tbl := a1
	base := intPtr(int32(tbl.Base))
	v2 := cBsearch(a2, base, uint32(tbl.Count), 0x24, func(x, y unsafe.Pointer) int32 { return nox_strcmpi((*int8)(x), (*int8)(y)) })
	if v2 == nil {
		return 0xFFFFFFFF
	}
	return uint32((uintptr(v2) - uintptr(base)) / 0x24)
}
