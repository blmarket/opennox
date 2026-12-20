package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of GAME1_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_418830
func sub_418830(a1, a2 C.int) C.int {
	type teamSlotRec struct {
		_       [60]byte
		Field60 uint32
	}
	if a1 != 0 {
		(*teamSlotRec)(intPtr(a1)).Field60 = uint32(a2)
	}
	return a1
}

//export nox_xxx_teamCheckSmth_418C60
func nox_xxx_teamCheckSmth_418C60(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int((*server.Team)(intPtr(a1)).Field44)
}

//export sub_418C70
func sub_418C70(a1 *C.uint32_t) *C.uint32_t {
	if a1 == nil {
		return nil
	}
	return (*C.uint32_t)(*(*unsafe.Pointer)(unsafe.Pointer(a1)))
}

//export nox_xxx_servObjectHasTeam_419130
func nox_xxx_servObjectHasTeam_419130(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(bool2int(uint8((*server.ObjectTeam)(intPtr(a1)).ID) != 0))
}

//export nox_xxx_servCompareTeams_419150
func nox_xxx_servCompareTeams_419150(a1, a2 C.int) C.int {
	if a1 == 0 || a2 == 0 {
		return 0
	}
	v2 := uint8((*server.ObjectTeam)(intPtr(a1)).ID)
	return C.int(bool2int(v2 != 0 && v2 == uint8((*server.ObjectTeam)(intPtr(a2)).ID)))
}

//export sub_422140
func sub_422140(a1 C.int) C.int {
	type sentinelRec struct {
		_      [3660]byte
		Marker [2]uint32
	}
	if a1 != 0 {
		r := (*sentinelRec)(intPtr(a1))
		r.Marker[0] = 0xDEADFACE
		r.Marker[1] = 0xDEADFACE
	}
	return a1
}

//export nox_xxx_monsterGetSoundSet_424300
func nox_xxx_monsterGetSoundSet_424300(a1 *C.nox_object_t) unsafe.Pointer {
	p := unsafe.Pointer(a1)
	if p == nil || uint8(AsObjectP(p).ObjClass)&2 == 0 {
		return nil
	}
	return asMonsterUpdate(AsObjectP(p).UpdateData).SoundSet122
}

//export nox_xxx_setNPCVoiceSet_424320
func nox_xxx_setNPCVoiceSet_424320(a1, a2 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&2 == 0 {
		return 0
	}
	asMonsterUpdate(AsObjectP(p).UpdateData).SoundSet122 = intPtr(a2)
	return 1
}

// Bit streams: a pointer to the current byte, and the index of the current bit in it.
type bitStream struct {
	Ptr uintptr
	Bit uint8
}

// bitReaderInit starts the stream st to read buf, and returns its first bit.
func bitReaderInit(st, buf unsafe.Pointer) uint8 {
	s := (*bitStream)(st)
	s.Ptr = uintptr(buf)
	s.Bit = 0
	return *(*uint8)(buf) & 1
}

// bitWriterInit starts the stream st to write buf, with v as its first byte.
func bitWriterInit(st, buf unsafe.Pointer, v uint8) {
	s := (*bitStream)(st)
	s.Ptr = uintptr(buf)
	s.Bit = 0
	*(*uint8)(buf) = v
}

// bitStreamNext moves the stream at p to its next bit, and returns the index of the bit.
func bitStreamNext(p unsafe.Pointer, clearByte bool) uint8 {
	s := (*bitStream)(p)
	k := s.Bit + 1
	s.Bit = k
	if k == 8 {
		s.Bit = 0
		b := &unsafe.Slice((*uint8)(unsafe.Pointer(s.Ptr)), 2)[1]
		s.Ptr = uintptr(unsafe.Pointer(b))
		if clearByte {
			*b = 0
		}
	}
	// The C code shifts by it, which x86 takes modulo 32.
	return s.Bit & 31
}

// bitRead reads the next bit of the stream st.
func bitRead(st unsafe.Pointer) bool {
	k := bitStreamNext(st, false)
	return (1<<k)&int32(*(*uint8)(*(*unsafe.Pointer)(st))) > 0
}

// bitWrite writes v (shifted to the next bit, as a char) to the stream st.
func bitWrite(st unsafe.Pointer, v int8) int8 {
	k := bitStreamNext(st, true)
	res := int8(int32(v) << k)
	*(*int8)(*(*unsafe.Pointer)(st)) |= res
	return res
}

//export sub_4254A0
func sub_4254A0(a1 C.int, a2 *C.uint8_t) C.int {
	return C.int(bitReaderInit(intPtr(a1), unsafe.Pointer(a2)))
}

//export sub_4254C0
func sub_4254C0(a1 **C.uchar) C.bool {
	return C.bool(bitRead(unsafe.Pointer(a1)))
}

//export sub_425500
func sub_425500(a1 C.int, a2 *C.uint8_t, a3 C.char) *C.uint8_t {
	bitWriterInit(intPtr(a1), unsafe.Pointer(a2), uint8(a3))
	return a2
}

//export sub_425520
func sub_425520(a1 C.int, a2 C.char) C.char {
	return C.char(bitWrite(intPtr(a1), int8(a2)))
}

type listNode struct {
	Next uintptr
	Prev uintptr
	List uintptr
}

//export nox_common_list_clear_425760
func nox_common_list_clear_425760(list *C.nox_list_item_t) {
	// (As words: the stores of Go pointers see the old values, which can be of no pointers, as of
	// new memory.)
	n := (*listNode)(unsafe.Pointer(list))
	self := uintptr(unsafe.Pointer(list))
	n.Next = self
	n.Prev = self
	n.List = self
}

//export sub_425770
func sub_425770(a1 unsafe.Pointer) unsafe.Pointer {
	n := (*listNode)(a1)
	self := uintptr(a1)
	n.Next = self
	n.Prev = self
	n.List = 0
	return a1
}

//export sub_4258C0
func sub_4258C0(a1 **C.uint32_t, a2 C.int) *C.uint32_t {
	// The item a2 of the list, from 0, or nil.
	head := uintptr(unsafe.Pointer(a1))
	res := (*listNode)(unsafe.Pointer(a1)).Next
	if res == head {
		return nil
	}
	for n := a2; n != 0; n-- {
		res = (*listNode)(unsafe.Pointer(res)).Next
		if res == head {
			return nil
		}
	}
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export sub_425900
func sub_425900(a1, a2 *C.uint32_t) *C.uint32_t {
	// Inserts a2 first in the list.
	head := (*listNode)(unsafe.Pointer(a1))
	it := (*listNode)(unsafe.Pointer(a2))
	it.Prev = uintptr(unsafe.Pointer(a1))
	it.Next = head.Next
	head.Next = uintptr(unsafe.Pointer(a2))
	(*listNode)(unsafe.Pointer(it.Next)).Prev = uintptr(unsafe.Pointer(a2))
	return a2
}

//export nox_common_list_remove_425920
func nox_common_list_remove_425920(a1 unsafe.Pointer) {
	n := (*listNode)(a1)
	(*listNode)(unsafe.Pointer(n.Prev)).Next = n.Next
	(*listNode)(unsafe.Pointer(n.Next)).Prev = n.Prev
	n.Next = uintptr(a1)
	n.Prev = uintptr(a1)
}

//export sub_425960
func sub_425960(a1 C.int) C.int {
	last := (*listNode)(intPtr(a1)).Prev
	if (*listNode)(unsafe.Pointer(last)).List != last {
		return C.int(last)
	}
	return 0
}

//export nox_xxx_journalUpdateEntry_4276B0
func nox_xxx_journalUpdateEntry_4276B0(a1 *C.nox_playerInfo, a2 *C.char, a3 C.short) C.int {
	pl := (*server.Player)(unsafe.Pointer(a1))
	for e := pl.Journal; e != nil; e = e.Next {
		if cstrEq(unsafe.Pointer(&e.EntryBuf[0]), unsafe.Pointer(a2)) {
			e.Field3 = uint16(a3)
			return C.int(uintptr(unsafe.Pointer(e)))
		}
	}
	return 0
}

type monsterSoundSet = C.nox_monster_soundset_t

func MonsterInjuredSound(set unsafe.Pointer) uint32 {
	return uint32((*monsterSoundSet)(set).injured_sound)
}
