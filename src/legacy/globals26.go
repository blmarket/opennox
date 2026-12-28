package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that queue important messages to players, and check the rates of them (kicking players
// over them), ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_xxx_rateGet_40A6C0() int32 {
	return int32(memmap.Uint32(0x587000, 4728))
}

// nextSeq is the next sequence number of the important messages to the player i (at 1565524).
func nextSeq(i int) uint16 {
	p := memmap.PtrUint16(0x5D4594, uintptr(1565524+2*i))
	v := *p
	*p++
	return uint16(v)
}

func nox_xxx_netSendPacket_4E5030(a1 int32, a2 unsafe.Pointer, a3 int32, a4, a5 int32, a6 int8) int32 {
	// Adds an important message of the data a2 (of a3 bytes) to the player a1 (255 for all, or with
	// 0x80 for all but it), first in the list, with sequence numbers to them for a6.
	mask := uint32(dword_5d4594_2649712)
	if a1 != 255 && uint32(a1)&0x80 != 0 && mask&^(1<<(uint32(a1)&0x7F&31)) == 0 {
		return 1
	}
	if a3 > 150 {
		return 0
	}
	cls := (*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1565508))
	if *cls == nil {
		if nox_common_gameFlags_check_40A5C0(2048) {
			dword_5d4594_1565520 = 512
		} else if nox_common_gameFlags_check_40A5C0(1) {
			dword_5d4594_1565520 = 3072
		} else {
			dword_5d4594_1565520 = 256
		}
		size, cnt := int(unsafe.Sizeof(nox_important_msg_t{})), int(dword_5d4594_1565520)
		if nox_common_gameFlags_check_40A5C0(2048) {
			*cls = unsafe.Pointer(nox_new_alloc_class_dynamic(internCStr("importantClass"), size, cnt))
		} else {
			*cls = unsafe.Pointer(nox_new_alloc_class(internCStr("importantClass"), size, cnt))
		}
	}
	m := (*nox_important_msg_t)(alloc.AsClass(*cls).NewObject())
	if m == nil {
		if nox_xxx_importantCheckRate_4E52B0() != 1 {
			return 0
		}
		m = (*nox_important_msg_t)(alloc.AsClass(*cls).NewObject())
		if m == nil {
			return 0
		}
	}
	cMemcpy(unsafe.Pointer(&m.data[0]), a2, uint32(a3))
	m.size = uint8(a3)
	m.field_404 = uint32(a4)
	m.target = uint8(a1)
	m.field_180 = uint32(a5)
	m.has_seq = uint8(a6)
	m.sent = 0
	m.acked = 0
	m.retries = 0
	m.players = dword_5d4594_2649712
	cMemset(unsafe.Pointer(&m.sent_frame[0]), 0, 0x80)
	m.frame = uint32(gameFrame())
	cMemset(unsafe.Pointer(&m.seq[0]), 0, 0x40)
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
	m.next = (*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565512)))
	if m.next != nil {
		m.next.prev = m
		dword_5d4594_1565512 = uint32(uintptr(unsafe.Pointer(m)))
		return 1
	}
	dword_5d4594_1565516 = uint32(uintptr(unsafe.Pointer(m)))
	dword_5d4594_1565512 = uint32(uintptr(unsafe.Pointer(m)))
	return 1
}

func nox_xxx_netSendPacket1_4E5390(a1, a2, a3, a4, a5 int32) int32 {
	return nox_xxx_netSendPacket_4E5030(a1, intPtr(a2), a3, a4, a5, 1)
}

func nox_xxx_netSendPacket0_4E5420(a1 int32, a2 unsafe.Pointer, a3, a4, a5 int32) int32 {
	return nox_xxx_netSendPacket_4E5030(a1, a2, a3, a4, a5, 0)
}

func nox_xxx_importantCheckRate_4E52B0() int32 {
	// Kicks the player of the most important messages to it (if any), and removes the oldest one.
	var counts [32]uint16
	best, most := -1, uint16(0)
	var oldest *nox_important_msg_t
	minFrame := uint32(999999999)
	m := (*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565512)))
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
		nullsub_24(uint32(uintptr(memmap.PtrOff(0x587000, 202360))))
		nox_xxx_playerKickDueToRate_4E5360(int32(best))
	}
	if oldest == nil {
		return 0
	}
	sub_4E4FC0(oldest)
	return 1
}

func nox_xxx_importantCheckRate2_4E5670(a1 uint8) uint32 {
	// Updates the rate of the player a1 (of 12 bytes, at 1565124) by its count of important messages
	// not acked, kicking it when they are over it too long.
	cnt := 0
	nox_common_playerInfoFromNum_417090(int(a1))
	for m := (*nox_important_msg_t)(intPtr(int32(dword_5d4594_1565516))); m != nil; m = m.prev {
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
	p := (*importantRateRec)(memmap.PtrOff(0x5D4594, 1565124+12*uintptr(a1)))
	if r := nox_xxx_rateGet_40A6C0(); r != int32(p.Rate) {
		p.Rate = uint8(r)
	}
	if uint32(cnt) <= p.High {
		if v := int32(p.Low); v > 0 && int32(cnt) < v {
			if p.Mult == 2 {
				p.Mult = 1
				return uint32(sub_4E4E50(int32(a1)))
			}
			v1 := p.Level - 1
			p.Level = v1
			if v1 < 2 {
				p.Level = 2
			}
		}
		return uint32(sub_4E4E50(int32(a1)))
	}
	v1 := p.Level + 1
	p.Level = v1
	if v1 > 5 {
		if p.Mult == 2 {
			nox_xxx_playerKickDueToRate_4E5360(int32(a1))
		}
		p.Level = 5
		p.Mult = 2
	}
	p.Rate = uint8(nox_xxx_rateGet_40A6C0())
	return uint32(sub_4E4E50(int32(a1)))
}

func nox_xxx_playerKickDueToRate_4E5360(a1 int32) *int8 {
	// Acks the important messages of the player a1, and sets its status of the kick (128).
	p := nox_common_playerInfoFromNum_417090(int(a1))
	if p == nil {
		return nil
	}
	sub_4E55F0(uint8(a1))
	return (*int8)(intPtr(nox_xxx_netNeedTimestampStatus_4174F0(p, 128)))
}
