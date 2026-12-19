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
	if a1 != 0 {
		(*[16]uint32)(intPtr(a1))[15] = uint32(a2)
	}
	return a1
}

//export nox_xxx_teamCheckSmth_418C60
func nox_xxx_teamCheckSmth_418C60(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int((*[12]uint32)(intPtr(a1))[11])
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
	if a1 != 0 {
		(*[917]uint32)(intPtr(a1))[915] = 0xDEADFACE
		(*[917]uint32)(intPtr(a1))[916] = 0xDEADFACE
	}
	return a1
}

//export nox_xxx_monsterGetSoundSet_424300
func nox_xxx_monsterGetSoundSet_424300(a1 *C.nox_object_t) unsafe.Pointer {
	p := unsafe.Pointer(a1)
	if p == nil || uint8(AsObjectP(p).ObjClass)&2 == 0 {
		return nil
	}
	return (*[123]unsafe.Pointer)(AsObjectP(p).UpdateData)[122]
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
	(*[123]uint32)(AsObjectP(p).UpdateData)[122] = uint32(a2)
	return 1
}

// Bit streams: a pointer to the current byte, and the index of the current bit in it.

// bitReaderInit starts the stream st to read buf, and returns its first bit.
func bitReaderInit(st, buf unsafe.Pointer) uint8 {
	*(*uint32)(st) = uint32(uintptr(buf))
	(*[5]uint8)(st)[4] = 0
	return *(*uint8)(buf) & 1
}

// bitWriterInit starts the stream st to write buf, with v as its first byte.
func bitWriterInit(st, buf unsafe.Pointer, v uint8) {
	*(*uint32)(st) = uint32(uintptr(buf))
	(*[5]uint8)(st)[4] = 0
	*(*uint8)(buf) = v
}

// bitStreamNext moves the stream at p to its next bit, and returns the index of the bit.
func bitStreamNext(p unsafe.Pointer, clearByte bool) uint8 {
	k := (*[5]uint8)(p)[4] + 1
	(*[5]uint8)(p)[4] = k
	if k == 8 {
		(*[5]uint8)(p)[4] = 0
		b := &unsafe.Slice((*uint8)(*(*unsafe.Pointer)(p)), 2)[1]
		*(*uint32)(p) = uint32(uintptr(unsafe.Pointer(b)))
		if clearByte {
			*b = 0
		}
	}
	// The C code shifts by it, which x86 takes modulo 32.
	return (*[5]uint8)(p)[4] & 31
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

//export nox_common_list_clear_425760
func nox_common_list_clear_425760(list *C.nox_list_item_t) {
	// (As words: the stores of Go pointers see the old values, which can be of no pointers, as of
	// new memory.)
	p := unsafe.Pointer(list)
	*(*uint32)(p) = uint32(uintptr(p))
	(*[3]uint32)(p)[1] = uint32(uintptr(p))
	(*[3]uint32)(p)[2] = uint32(uintptr(p))
}

//export sub_425770
func sub_425770(a1 unsafe.Pointer) unsafe.Pointer {
	*(*uint32)(a1) = uint32(uintptr(a1))
	(*[3]uint32)(a1)[1] = uint32(uintptr(a1))
	(*[3]uint32)(a1)[2] = 0
	return a1
}

//export sub_4258C0
func sub_4258C0(a1 **C.uint32_t, a2 C.int) *C.uint32_t {
	// The item a2 of the list, from 0, or nil.
	head := unsafe.Pointer(a1)
	res := *(*unsafe.Pointer)(head)
	if res == head {
		return nil
	}
	for n := a2; n != 0; n-- {
		res = *(*unsafe.Pointer)(res)
		if res == head {
			return nil
		}
	}
	return (*C.uint32_t)(res)
}

//export sub_425900
func sub_425900(a1, a2 *C.uint32_t) *C.uint32_t {
	// Inserts a2 first in the list.
	head, it := unsafe.Pointer(a1), unsafe.Pointer(a2)
	(*[2]uint32)(it)[1] = uint32(uintptr(head))
	*(*uint32)(it) = *(*uint32)(head)
	*(*uint32)(head) = uint32(uintptr(it))
	(*[2]uint32)(*(*unsafe.Pointer)(it))[1] = uint32(uintptr(it))
	return a2
}

//export nox_common_list_remove_425920
func nox_common_list_remove_425920(a1 unsafe.Pointer) {
	*(*uint32)((*[2]unsafe.Pointer)(a1)[1]) = *(*uint32)(a1)
	(*[2]uint32)(*(*unsafe.Pointer)(a1))[1] = (*[2]uint32)(a1)[1]
	*(*uint32)(a1) = uint32(uintptr(a1))
	(*[2]uint32)(a1)[1] = uint32(uintptr(a1))
}

//export sub_425960
func sub_425960(a1 C.int) C.int {
	last := (*[2]uint32)(intPtr(a1))[1]
	if (*[3]uint32)(intPtr(C.int(last)))[2] != last {
		return C.int(last)
	}
	return 0
}

//export nox_xxx_journalUpdateEntry_4276B0
func nox_xxx_journalUpdateEntry_4276B0(a1 *C.nox_playerInfo, a2 *C.char, a3 C.short) C.int {
	for e := (*[912]unsafe.Pointer)(unsafe.Pointer(a1))[911]; e != nil; e = (*[17]unsafe.Pointer)(e)[16] {
		if cstrEq(e, unsafe.Pointer(a2)) {
			(*[37]uint16)(e)[36] = uint16(a3)
			return C.int(uintptr(e))
		}
	}
	return 0
}

type monsterSoundSet = C.nox_monster_soundset_t

func MonsterInjuredSound(set unsafe.Pointer) uint32 {
	return uint32((*monsterSoundSet)(set).injured_sound)
}
