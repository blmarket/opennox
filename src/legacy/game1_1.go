package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME1_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func stU8(p unsafe.Pointer, off int, v uint8) {
	*(*uint8)(unsafe.Add(p, off)) = v
}

//export sub_418830
func sub_418830(a1, a2 C.int) C.int {
	if a1 != 0 {
		stU32(intPtr(a1), 60, uint32(a2))
	}
	return a1
}

//export nox_xxx_teamCheckSmth_418C60
func nox_xxx_teamCheckSmth_418C60(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(ldU32(intPtr(a1), 44))
}

//export sub_418C70
func sub_418C70(a1 *C.uint32_t) *C.uint32_t {
	if a1 == nil {
		return nil
	}
	return (*C.uint32_t)(ldPtr(unsafe.Pointer(a1), 0))
}

//export nox_xxx_servObjectHasTeam_419130
func nox_xxx_servObjectHasTeam_419130(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(bool2int(ldU8(intPtr(a1), 4) != 0))
}

//export nox_xxx_servCompareTeams_419150
func nox_xxx_servCompareTeams_419150(a1, a2 C.int) C.int {
	if a1 == 0 || a2 == 0 {
		return 0
	}
	v2 := ldU8(intPtr(a1), 4)
	return C.int(bool2int(v2 != 0 && v2 == ldU8(intPtr(a2), 4)))
}

//export sub_422140
func sub_422140(a1 C.int) C.int {
	if a1 != 0 {
		stU32(intPtr(a1), 3660, 0xDEADFACE)
		stU32(intPtr(a1), 3664, 0xDEADFACE)
	}
	return a1
}

//export nox_xxx_monsterGetSoundSet_424300
func nox_xxx_monsterGetSoundSet_424300(a1 *C.nox_object_t) unsafe.Pointer {
	p := unsafe.Pointer(a1)
	if p == nil || ldU8(p, 8)&2 == 0 {
		return nil
	}
	return ldPtr(ldPtr(p, 748), 488)
}

//export nox_xxx_setNPCVoiceSet_424320
func nox_xxx_setNPCVoiceSet_424320(a1, a2 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	p := intPtr(a1)
	if ldU8(p, 8)&2 == 0 {
		return 0
	}
	stU32(ldPtr(p, 748), 488, uint32(a2))
	return 1
}

// Bit streams: a pointer to the current byte, and the index of the current bit in it.

//export sub_4254A0
func sub_4254A0(a1 C.int, a2 *C.uint8_t) C.int {
	p := intPtr(a1)
	stU32(p, 0, uint32(uintptr(unsafe.Pointer(a2))))
	stU8(p, 4, 0)
	return C.int(*a2 & 1)
}

// bitStreamNext moves the stream at p to its next bit, and returns the index of the bit.
func bitStreamNext(p unsafe.Pointer, clearByte bool) uint8 {
	k := ldU8(p, 4) + 1
	stU8(p, 4, k)
	if k == 8 {
		stU8(p, 4, 0)
		b := unsafe.Add(ldPtr(p, 0), 1)
		stU32(p, 0, uint32(uintptr(b)))
		if clearByte {
			*(*uint8)(b) = 0
		}
	}
	// The C code shifts by it, which x86 takes modulo 32.
	return ldU8(p, 4) & 31
}

//export sub_4254C0
func sub_4254C0(a1 **C.uchar) C.bool {
	p := unsafe.Pointer(a1)
	k := bitStreamNext(p, false)
	return C.bool((1<<k)&int32(ldU8(ldPtr(p, 0), 0)) > 0)
}

//export sub_425500
func sub_425500(a1 C.int, a2 *C.uint8_t, a3 C.char) *C.uint8_t {
	p := intPtr(a1)
	stU32(p, 0, uint32(uintptr(unsafe.Pointer(a2))))
	stU8(p, 4, 0)
	*a2 = C.uint8_t(a3)
	return a2
}

//export sub_425520
func sub_425520(a1 C.int, a2 C.char) C.char {
	p := intPtr(a1)
	k := bitStreamNext(p, true)
	res := int8(int32(a2) << k)
	b := ldPtr(p, 0)
	*(*int8)(b) |= res
	return C.char(res)
}

//export nox_common_list_clear_425760
func nox_common_list_clear_425760(list *C.nox_list_item_t) {
	list.field_0 = list
	list.field_1 = list
	list.field_2 = list
}

//export sub_425770
func sub_425770(a1 unsafe.Pointer) unsafe.Pointer {
	stU32(a1, 0, uint32(uintptr(a1)))
	stU32(a1, 4, uint32(uintptr(a1)))
	stU32(a1, 8, 0)
	return a1
}

//export sub_4258C0
func sub_4258C0(a1 **C.uint32_t, a2 C.int) *C.uint32_t {
	// The item a2 of the list, from 0, or nil.
	head := unsafe.Pointer(a1)
	res := ldPtr(head, 0)
	if res == head {
		return nil
	}
	for n := a2; n != 0; n-- {
		res = ldPtr(res, 0)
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
	stU32(it, 4, uint32(uintptr(head)))
	stU32(it, 0, ldU32(head, 0))
	stU32(head, 0, uint32(uintptr(it)))
	stU32(ldPtr(it, 0), 4, uint32(uintptr(it)))
	return a2
}

//export nox_common_list_remove_425920
func nox_common_list_remove_425920(a1 unsafe.Pointer) {
	stU32(ldPtr(a1, 4), 0, ldU32(a1, 0))
	stU32(ldPtr(a1, 0), 4, ldU32(a1, 4))
	stU32(a1, 0, uint32(uintptr(a1)))
	stU32(a1, 4, uint32(uintptr(a1)))
}

//export sub_425960
func sub_425960(a1 C.int) C.int {
	last := ldU32(intPtr(a1), 4)
	if ldU32(intPtr(C.int(last)), 8) != last {
		return C.int(last)
	}
	return 0
}

//export nox_xxx_journalUpdateEntry_4276B0
func nox_xxx_journalUpdateEntry_4276B0(a1 *C.nox_playerInfo, a2 *C.char, a3 C.short) C.int {
	for e := ldPtr(unsafe.Pointer(a1), 3644); e != nil; e = ldPtr(e, 64) {
		if cstrEq(e, unsafe.Pointer(a2)) {
			stU16(e, 72, uint16(a3))
			return C.int(uintptr(e))
		}
	}
	return 0
}
