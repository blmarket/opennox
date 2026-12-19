package legacy

/*
#include <string.h>
#include "defs.h"
extern uint32_t dword_5d4594_1565512;
extern uint32_t dword_5d4594_1565516;
extern uint32_t dword_5d4594_1565520;
extern uint32_t dword_5d4594_2649712;
static char* nox_go_str_important_4E5030() { return "importantClass"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that queue important messages to players, and check the rates of them (kicking players
// over them), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_rateGet_40A6C0
func nox_xxx_rateGet_40A6C0() C.int {
	return C.int(memmap.Uint32(0x587000, 4728))
}

// nextSeq is the next sequence number of the important messages to the player i (at 1565524).
func nextSeq(i int) C.uint16_t {
	p := memmap.PtrUint16(0x5D4594, uintptr(1565524+2*i))
	v := *p
	*p++
	return C.uint16_t(v)
}

//export nox_xxx_netSendPacket_4E5030
func nox_xxx_netSendPacket_4E5030(a1 C.int, a2 unsafe.Pointer, a3 C.int, a4, a5 C.int, a6 C.char) C.int {
	// Adds an important message of the data a2 (of a3 bytes) to the player a1 (255 for all, or with
	// 0x80 for all but it), first in the list, with sequence numbers to them for a6.
	mask := uint32(C.dword_5d4594_2649712)
	if a1 != 255 && uint32(a1)&0x80 != 0 && mask&^(1<<(uint32(a1)&0x7F&31)) == 0 {
		return 1
	}
	if a3 > 150 {
		return 0
	}
	cls := (*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1565508))
	if *cls == nil {
		if nox_common_gameFlags_check_40A5C0(2048) {
			C.dword_5d4594_1565520 = 512
		} else if nox_common_gameFlags_check_40A5C0(1) {
			C.dword_5d4594_1565520 = 3072
		} else {
			C.dword_5d4594_1565520 = 256
		}
		size, cnt := int(unsafe.Sizeof(C.nox_important_msg_t{})), int(C.dword_5d4594_1565520)
		if nox_common_gameFlags_check_40A5C0(2048) {
			*cls = unsafe.Pointer(nox_new_alloc_class_dynamic(C.nox_go_str_important_4E5030(), size, cnt))
		} else {
			*cls = unsafe.Pointer(nox_new_alloc_class(C.nox_go_str_important_4E5030(), size, cnt))
		}
	}
	m := (*C.nox_important_msg_t)(alloc.AsClass(*cls).NewObject())
	if m == nil {
		if nox_xxx_importantCheckRate_4E52B0() != 1 {
			return 0
		}
		m = (*C.nox_important_msg_t)(alloc.AsClass(*cls).NewObject())
		if m == nil {
			return 0
		}
	}
	C.memcpy(unsafe.Pointer(&m.data[0]), a2, C.size_t(a3))
	m.size = C.uint8_t(a3)
	m.field_404 = C.uint32_t(a4)
	m.target = C.uint8_t(a1)
	m.field_180 = C.uint32_t(a5)
	m.has_seq = C.uint8_t(a6)
	m.sent = 0
	m.acked = 0
	m.retries = 0
	m.players = C.dword_5d4594_2649712
	C.memset(unsafe.Pointer(&m.sent_frame[0]), 0, 0x80)
	m.frame = C.uint32_t(gameFrame())
	C.memset(unsafe.Pointer(&m.seq[0]), 0, 0x40)
	if m.has_seq != 0 {

		switch {
		case a1 == 255:
			for i := 0; i < 32; i++ {
				if uint32(m.players)&(1<<i) != 0 {
					m.seq[i] = nextSeq(i)
				}
			}
		case uint32(a1)&0x80 == 0:
			// Legacy direct targets also index the words following seq.
			// Keep the write bounded by the enclosing message.
			const words = (unsafe.Sizeof(*m) - unsafe.Offsetof(m.seq)) / 2
			unsafe.Slice(&m.seq[0], words)[a1] = nextSeq(int(a1))
		default:
			t := int(m.target & 0x7F)
			for i := 0; i < 32; i++ {
				if i != t && uint32(m.players)&(1<<i) != 0 {
					m.seq[i] = nextSeq(i)
				}
			}
		}
	}
	m.prev = nil
	m.next = (*C.nox_important_msg_t)(intPtr(C.int(C.dword_5d4594_1565512)))
	if m.next != nil {
		m.next.prev = m
		C.dword_5d4594_1565512 = C.uint32_t(uintptr(unsafe.Pointer(m)))
		return 1
	}
	C.dword_5d4594_1565516 = C.uint32_t(uintptr(unsafe.Pointer(m)))
	C.dword_5d4594_1565512 = C.uint32_t(uintptr(unsafe.Pointer(m)))
	return 1
}

//export nox_xxx_netSendPacket1_4E5390
func nox_xxx_netSendPacket1_4E5390(a1, a2, a3, a4, a5 C.int) C.int {
	return nox_xxx_netSendPacket_4E5030(a1, intPtr(a2), a3, a4, a5, 1)
}

//export nox_xxx_netSendPacket0_4E5420
func nox_xxx_netSendPacket0_4E5420(a1 C.int, a2 unsafe.Pointer, a3, a4, a5 C.int) C.int {
	return nox_xxx_netSendPacket_4E5030(a1, a2, a3, a4, a5, 0)
}

//export nox_xxx_importantCheckRate_4E52B0
func nox_xxx_importantCheckRate_4E52B0() C.int {
	// Kicks the player of the most important messages to it (if any), and removes the oldest one.
	var counts [32]uint16
	best, most := -1, uint16(0)
	var oldest *C.nox_important_msg_t
	minFrame := uint32(999999999)
	m := (*C.nox_important_msg_t)(intPtr(C.int(C.dword_5d4594_1565512)))
	if m == nil {
		return 0
	}
	for ; m != nil; m = m.next {
		if t := int8(m.target); t != -1 && t >= 0 && t != 31 {
			counts[t]++
			if counts[t] > most {
				best, most = int(t), counts[t]
			}
		}
		if uint32(m.frame) < minFrame {
			minFrame = uint32(m.frame)
			oldest = m
		}
	}
	if best != -1 {
		nullsub_24(C.uint32_t(uintptr(memmap.PtrOff(0x587000, 202360))))
		nox_xxx_playerKickDueToRate_4E5360(C.int(best))
	}
	if oldest == nil {
		return 0
	}
	sub_4E4FC0(oldest)
	return 1
}

//export nox_xxx_importantCheckRate2_4E5670
func nox_xxx_importantCheckRate2_4E5670(a1 C.uchar) C.uint {
	// Updates the rate of the player a1 (of 12 bytes, at 1565124) by its count of important messages
	// not acked, kicking it when they are over it too long.
	cnt := 0
	nox_common_playerInfoFromNum_417090(int(a1))
	for m := (*C.nox_important_msg_t)(intPtr(C.int(C.dword_5d4594_1565516))); m != nil; m = m.prev {
		if uint32(m.acked)&(1<<(uint32(a1)&31)) != 0 {
			continue
		}
		t := int8(m.target)
		switch {
		case t == -1:
			cnt++
		case t >= 0:
			if int(t) == int(a1) {
				cnt++
			}
		case int(a1) != int(t)&0x7F:
			cnt++
		}
	}
	p := memmap.PtrOff(0x5D4594, 1565124+12*uintptr(a1))
	if r := nox_xxx_rateGet_40A6C0(); r != C.int((*[3]uint8)(p)[2]) {
		(*[3]uint8)(p)[2] = uint8(r)
	}
	if uint32(cnt) <= (*[3]uint32)(p)[1] {
		if v := int32((*[3]uint32)(p)[2]); v > 0 && int32(cnt) < v {
			if *(*uint8)(p) == 2 {
				*(*uint8)(p) = 1
				return C.uint(sub_4E4E50(C.int(a1)))
			}
			v1 := (*[3]uint8)(p)[1] - 1
			(*[3]uint8)(p)[1] = v1
			if v1 < 2 {
				(*[3]uint8)(p)[1] = 2
			}
		}
		return C.uint(sub_4E4E50(C.int(a1)))
	}
	v1 := (*[3]uint8)(p)[1] + 1
	(*[3]uint8)(p)[1] = v1
	if v1 > 5 {
		if *(*uint8)(p) == 2 {
			nox_xxx_playerKickDueToRate_4E5360(C.int(a1))
		}
		(*[3]uint8)(p)[1] = 5
		*(*uint8)(p) = 2
	}
	(*[3]uint8)(p)[2] = uint8(nox_xxx_rateGet_40A6C0())
	return C.uint(sub_4E4E50(C.int(a1)))
}

//export nox_xxx_playerKickDueToRate_4E5360
func nox_xxx_playerKickDueToRate_4E5360(a1 C.int) *C.char {
	// Acks the important messages of the player a1, and sets its status of the kick (128).
	p := nox_common_playerInfoFromNum_417090(int(a1))
	if p == nil {
		return nil
	}
	sub_4E55F0(C.uchar(a1))
	return (*C.char)(intPtr(nox_xxx_netNeedTimestampStatus_4174F0(p, 128)))
}
