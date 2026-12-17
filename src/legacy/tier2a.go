package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions that call functions ported before them (of GAME1_1.c, GAME2.c, GAME2_2.c, GAME2_3.c,
// GAME3_3.c, GAME4.c, GAME4_1.c and GAME4_2.c), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_418800
func sub_418800(a1, a2 *C.wchar2_t, a3 C.int) {
	if a1 == nil {
		return
	}
	C.nox_wcsncpy(a1, a2, 20)
	stU16(unsafe.Pointer(a1), 40, 0)
	stU32(unsafe.Pointer(a1), 68, uint32(a3))
}

//export set_one_bitmask_flag_by_name_4239C0
func set_one_bitmask_flag_by_name_4239C0(name *C.char, bitmask *C.uint32_t, allowed_names **C.char) C.int {
	// The index is a char, as in C, and the C code shifts by it, which x86 takes modulo 32.
	for i := int8(0); ; i++ {
		n := (*C.char)(ldPtr(unsafe.Pointer(allowed_names), 4*int(i)))
		if n == nil {
			return 0
		}
		if C.nox_strcmpi(n, name) == 0 {
			*bitmask |= C.uint32_t(1) << (uint32(i) & 31)
			return 1
		}
	}
}

//export sub_425550
func sub_425550(a1, a2 *C.uint8_t, a3 C.int) C.int {
	// Copies a3 bits of a1 to a2, with a 1 put after each 7, and returns 1 plus the count of
	// the 1s put.
	var rd, wr [8]byte
	r, w := unsafe.Pointer(&rd), unsafe.Pointer(&wr)
	bitWriterInit(w, unsafe.Pointer(a2), bitReaderInit(r, unsafe.Pointer(a1)))
	if a3 == 1 {
		return 1
	}
	res := C.int(1)
	n := uint32(0)
	for k := a3 - 1; k != 0; k-- {
		if n++; n%7 == 0 {
			bitWrite(w, 1)
			res++
		}
		bitWrite(w, int8(bool2int(bitRead(r))))
	}
	return res
}

//export sub_451F90
func sub_451F90(a1 C.int) C.int {
	p := intPtr(a1)
	res := int32(ldU32(p, 168))
	if res > 0 {
		for i := int32(0); i < res; i++ {
			sub_4BD660(C.int(ldU32(p, 40+4*int(i))))
			stU32(p, 40+4*int(i), 0)
			res = int32(ldU32(p, 168))
		}
	}
	stU32(p, 168, 0)
	return C.int(res)
}

//export sub_452190
func sub_452190(a1 C.int) {
	nox_common_list_remove_425920(intPtr(a1 + 112))
}

//export nox_xxx_updateSpellIcons_45DDF0
func nox_xxx_updateSpellIcons_45DDF0(a1 C.int) C.int {
	var res C.int
	for i := C.int(0); i < 5; i++ {
		res = nox_xxx_updateSpellIconDir_45DE10(i, a1)
	}
	return res
}

//export nox_xxx_updateSpellIconDir_45DE10
func nox_xxx_updateSpellIconDir_45DE10(a1, a2 C.int) C.int {
	p := intPtr(a2)
	ent := unsafe.Pointer(&(*[1 << 16][2]uint32)(ldPtr(p, 204))[a1])
	win := C.int(ldU32(p, 4*int(a1)+232))
	if ldU8(ent, 4)&1 != 0 && ldU32(ent, 0) != 0 {
		return sub_46AE10(win, 1)
	}
	return sub_46AE10(win, 0)
}

//export sub_486AA0
func sub_486AA0(a1 *C.uint32_t, a2 C.int, a3 *C.uint32_t) C.int {
	v := intPtr(sub_4866D0(a1, a2))
	out := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), 7)
	out[0] = 4
	out[2] = ldU32(v, 24)
	out[3] = uint32(bool2int(ldU32(v, 28)&1 != 0) + 1)
	out[6] = ldU32(v, 32)
	if ldU32(v, 28)&8 != 0 {
		out[1] = 2
		out[4] = 2
		return 2
	}
	out[1] = 0
	res := bool2int(ldU32(v, 28)&4 != 0) + 1
	out[4] = uint32(res)
	return C.int(res)
}

//export sub_487090
func sub_487090(a1 **C.uint32_t) {
	nox_common_list_remove_425920(unsafe.Pointer(a1))
}

//export sub_487C30
func sub_487C30(a1 *C.uint32_t) {
	p := unsafe.Pointer(a1)
	stU32(p, 0, 0)
	stU32(p, 4, 0)
	stU32(p, 20, 0)
	stU32(p, 24, 0)
	nox_common_list_clear_425760(&(*struct {
		_    [8]byte
		List C.nox_list_item_t
	})(p).List)
}

//export sub_487D30
func sub_487D30(a1 *C.uint32_t, a2, a3 C.int) *C.uint32_t {
	p := unsafe.Pointer(a1)
	stU32(p, 16, uint32(a3))
	stU32(p, 12, uint32(a2))
	res := sub_425770(p)
	stU32(p, 20, 0)
	return (*C.uint32_t)(res)
}

//export sub_49D1C0
func sub_49D1C0(a1 unsafe.Pointer, a2, a3 C.int) C.int {
	sub_49E3C0((*C.uint32_t)(a1), a2, C.uint(a3))
	return 0
}

//export nox_xxx_playerObserverFindGoodSlave0_4E6280
func nox_xxx_playerObserverFindGoodSlave0_4E6280(a1 *C.nox_playerInfo) *C.nox_object_t {
	// The unit to observe: the next good one after the current one (at 3628), else from the
	// first one; with no flags 0x8020.
	p := unsafe.Pointer(a1)
	var res C.int
	if cur := C.int(ldU32(p, 3628)); cur != 0 {
		res = nox_xxx_playerObserverFindGoodSlave_4EC420(cur)
	} else {
		res = nox_xxx_playerObserverFindGoodSlave2_4EC3E0(C.int(ldU32(p, 2056)))
	}
	for res != 0 {
		if ldU32(intPtr(res), 16)&0x8020 == 0 {
			return (*C.nox_object_t)(intPtr(res))
		}
		res = nox_xxx_playerObserverFindGoodSlave_4EC420(res)
	}
	for res = nox_xxx_playerObserverFindGoodSlave2_4EC3E0(C.int(ldU32(p, 2056))); res != 0; res = nox_xxx_playerObserverFindGoodSlave_4EC420(res) {
		if ldU32(intPtr(res), 16)&0x8020 == 0 {
			break
		}
	}
	return (*C.nox_object_t)(intPtr(res))
}

//export sub_4E7EC0
func sub_4E7EC0(a1 C.int, item *C.nox_object_t) C.int {
	if a1 == 0 || item == nil {
		return 0
	}
	for it := C.int(ldU32(intPtr(a1), 504)); it != 0; it = C.int(ldU32(intPtr(it), 496)) {
		if sub_4E7DE0(it, item) != 0 {
			return 1
		}
	}
	return 0
}

//export nox_xxx_unitsHaveSameTeam_4EC520
func nox_xxx_unitsHaveSameTeam_4EC520(a1, a2 *C.nox_object_t) C.int {
	// Whether the units, or their owners, are the same or of the same team.
	if a1 == nil || a2 == nil {
		return 0
	}
	for v2 := C.int(uintptr(unsafe.Pointer(a1))); v2 != 0; v2 = C.int(ldU32(intPtr(v2), 508)) {
		for v3 := C.int(uintptr(unsafe.Pointer(a2))); v3 != 0; v3 = C.int(ldU32(intPtr(v3), 508)) {
			if nox_xxx_servCompareTeams_419150(v2+48, v3+48) != 0 || v2 == v3 {
				return 1
			}
		}
	}
	return 0
}

//export nox_xxx_playerCanAttack_4F9C40
func nox_xxx_playerCanAttack_4F9C40(a1 *C.nox_object_t) C.int {
	ud := ldPtr(unsafe.Pointer(a1), 748)
	if nox_xxx_testUnitBuffs_4FF350(a1, 25) != 0 {
		return 0
	}
	return C.int(bool2int(ldU8(ud, 88) != 23))
}

//export sub_50A040
func sub_50A040(a1 C.int) C.int {
	// The first action from the top of the stack (below the current one) that is not a
	// condition, or 38.
	ud := ldPtr(intPtr(a1), 748)
	for i := int(int8(ldU8(ud, 544))) - 1; i >= 0; i-- {
		if nox_xxx_monsterActionIsCondition_50A010(C.int(ldU32(ud, 552+24*i))) == 0 {
			return C.int(ldU32(ud, 552+24*i))
		}
	}
	return 38
}

//export sub_52E7C0
func sub_52E7C0(a1 C.int) C.int {
	p := intPtr(a1)
	v1 := ldU32(p, 8)
	switch {
	case v1&0x400000 != 0 && ldU8(p, 12)&0x18 != 0:
		if ldU32(ldPtr(p, 748), 0) > 0 {
			return 1
		}
	case v1&2 != 0:
		if ldU8(ldPtr(p, 748), 1440)&0x20 != 0 {
			return 1
		}
	case v1&4 != 0 && nox_xxx_unitGetOldMana_4EEC80(a1) != 0:
		return 1
	}
	return 0
}
