package legacy

/*
#include "defs.h"
#include "common__system__team.h"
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
	team := (*C.nox_team_t)(unsafe.Pointer(a1))
	team.name[20] = 0
	team.field_68 = C.uint32_t(a3)
}

//export set_one_bitmask_flag_by_name_4239C0
func set_one_bitmask_flag_by_name_4239C0(name *C.char, bitmask *C.uint32_t, allowed_names **C.char) C.int {
	// The index is a char, as in C, and the C code shifts by it, which x86 takes modulo 32.
	for i := int8(0); ; i++ {
		n := (*C.char)(unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(allowed_names)), int(i)+1)[i])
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
	si := (*soundInstance)(intPtr(a1))
	res := int32(si.Count)
	if res > 0 {
		for i := int32(0); i < res; i++ {
			samples := unsafe.Slice((*uint32)(unsafe.Pointer(&si.Samples[0])), res)
			sub_4BD660(C.int(samples[i]))
			samples[i] = 0
			res = int32(si.Count)
		}
	}
	si.Count = 0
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
	bar := (*quickBar)(intPtr(a2))
	ent := &bar.Current[a1]
	win := C.int(bar.Icons[a1])
	if ent.Direction&1 != 0 && ent.Spell != 0 {
		return sub_46AE10(win, 1)
	}
	return sub_46AE10(win, 0)
}

//export sub_486AA0
func sub_486AA0(a1 *C.uint32_t, a2 C.int, a3 *C.uint32_t) C.int {
	e := (*audioBagEntry)(intPtr(sub_4866D0(a1, a2)))
	out := (*AudioFormat)(unsafe.Pointer(a3))
	out.Format = 4
	out.SampleRate = e.Rate
	out.Channels = uint32(bool2int(e.Format&1 != 0) + 1)
	out.Field24 = e.Field32
	if e.Format&8 != 0 {
		out.Compression = 2
		out.BytesPerSample = 2
		return 2
	}
	out.Compression = 0
	res := bool2int(e.Format&4 != 0) + 1
	out.BytesPerSample = uint32(res)
	return C.int(res)
}

//export sub_487090
func sub_487090(a1 **C.uint32_t) {
	nox_common_list_remove_425920(unsafe.Pointer(a1))
}

//export sub_487C30
func sub_487C30(a1 *C.uint32_t) {
	type audioQueueInit struct {
		Field0 uint32
		Size   uint32
		List   C.nox_list_item_t
		Field5 uint32
		Field6 uint32
	}
	q := (*audioQueueInit)(unsafe.Pointer(a1))
	q.Field0 = 0
	q.Size = 0
	q.Field5 = 0
	q.Field6 = 0
	nox_common_list_clear_425760(&q.List)
}

//export sub_487D30
func sub_487D30(a1 *C.uint32_t, a2, a3 C.int) *C.uint32_t {
	type audioQueueNodeInit struct {
		_     [12]byte
		Data  uint32
		Size  uint32
		Queue uint32
	}
	p := unsafe.Pointer(a1)
	n := (*audioQueueNodeInit)(p)
	n.Size = uint32(a3)
	n.Data = uint32(a2)
	res := sub_425770(p)
	n.Queue = 0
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
	if cur := C.int(uint32(uintptr(unsafe.Pointer(AsPlayerP(p).CameraFollowObj)))); cur != 0 {
		res = nox_xxx_playerObserverFindGoodSlave_4EC420(cur)
	} else {
		res = nox_xxx_playerObserverFindGoodSlave2_4EC3E0(C.int(uint32(uintptr(unsafe.Pointer(AsPlayerP(p).PlayerUnit)))))
	}
	for res != 0 {
		if uint32(AsObjectP(intPtr(res)).ObjFlags)&0x8020 == 0 {
			return (*C.nox_object_t)(intPtr(res))
		}
		res = nox_xxx_playerObserverFindGoodSlave_4EC420(res)
	}
	for res = nox_xxx_playerObserverFindGoodSlave2_4EC3E0(C.int(uint32(uintptr(unsafe.Pointer(AsPlayerP(p).PlayerUnit))))); res != 0; res = nox_xxx_playerObserverFindGoodSlave_4EC420(res) {
		if uint32(AsObjectP(intPtr(res)).ObjFlags)&0x8020 == 0 {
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
	for it := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem)))); it != 0; it = C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(it)).InvNextItem)))) {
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
	for v2 := C.int(uintptr(unsafe.Pointer(a1))); v2 != 0; v2 = C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(v2)).ObjOwner)))) {
		for v3 := C.int(uintptr(unsafe.Pointer(a2))); v3 != 0; v3 = C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(v3)).ObjOwner)))) {
			if nox_xxx_servCompareTeams_419150(v2+48, v3+48) != 0 || v2 == v3 {
				return 1
			}
		}
	}
	return 0
}

//export nox_xxx_playerCanAttack_4F9C40
func nox_xxx_playerCanAttack_4F9C40(a1 *C.nox_object_t) C.int {
	ud := AsObjectP(unsafe.Pointer(a1)).UpdateData
	if nox_xxx_testUnitBuffs_4FF350(a1, 25) != 0 {
		return 0
	}
	return C.int(bool2int(asPlayerUpdate(ud).State != 23))
}

//export sub_50A040
func sub_50A040(a1 C.int) C.int {
	// The first action from the top of the stack (below the current one) that is not a
	// condition, or 38.
	ud := AsObjectP(intPtr(a1)).UpdateData
	for i := int(int8(uint8(asMonsterUpdate(ud).AIStackInd))) - 1; i >= 0; i-- {
		if nox_xxx_monsterActionIsCondition_50A010(C.int(asMonsterUpdate(ud).AIStack[i].Action)) == 0 {
			return C.int(asMonsterUpdate(ud).AIStack[i].Action)
		}
	}
	return 38
}

//export sub_52E7C0
func sub_52E7C0(a1 C.int) C.int {
	p := intPtr(a1)
	v1 := uint32(AsObjectP(p).ObjClass)
	switch {
	case v1&0x400000 != 0 && uint8(AsObjectP(p).ObjSubClass)&0x18 != 0:
		if asMonsterUpdate(AsObjectP(p).UpdateData).Field0 > 0 {
			return 1
		}
	case v1&2 != 0:
		if uint8(asMonsterUpdate(AsObjectP(p).UpdateData).StatusFlags)&0x20 != 0 {
			return 1
		}
	case v1&4 != 0 && nox_xxx_unitGetOldMana_4EEC80(a1) != 0:
		return 1
	}
	return 0
}
