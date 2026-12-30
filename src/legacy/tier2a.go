package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

// Functions that call functions ported before them (of GAME1_1.c, GAME2.c, GAME2_2.c, GAME2_3.c,
// GAME3_3.c, GAME4.c, GAME4_1.c and GAME4_2.c), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func sub_418800(a1, a2 *uint16, a3 int32) {
	if a1 == nil {
		return
	}
	nox_wcsncpy(a1, a2, 20)
	team := (*nox_team_t)(unsafe.Pointer(a1))
	team.name[20] = 0
	team.field_68 = uint32(a3)
}

func set_one_bitmask_flag_by_name_4239C0(name *int8, bitmask *uint32, allowed_names **int8) int32 {
	// The index is a char, as in C, and the C code shifts by it, which x86 takes modulo 32.
	for i := int8(0); ; i++ {
		n := (*int8)(unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(allowed_names)), int(i)+1)[i])
		if n == nil {
			return 0
		}
		if nox_strcmpi(n, name) == 0 {
			*bitmask |= uint32(1) << (uint32(i) & 31)
			return 1
		}
	}
}

func sub_425550(a1, a2 *uint8, a3 int32) int32 {
	// Copies a3 bits of a1 to a2, with a 1 put after each 7, and returns 1 plus the count of
	// the 1s put.
	var rd, wr [8]byte
	r, w := unsafe.Pointer(&rd), unsafe.Pointer(&wr)
	bitWriterInit((*bitStream)(w), unsafe.Pointer(a2), bitReaderInit((*bitStream)(r), unsafe.Pointer(a1)))
	if a3 == 1 {
		return 1
	}
	res := int32(1)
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

func sub_451F90(a1 *soundInstance) int32 {
	si := a1
	res := int32(si.Count)
	if res > 0 {
		for i := int32(0); i < res; i++ {
			samples := unsafe.Slice((*uint32)(unsafe.Pointer(&si.Samples[0])), res)
			sub_4BD660((*refCountRec)(intPtr(int32(samples[i]))))
			samples[i] = 0
			res = int32(si.Count)
		}
	}
	si.Count = 0
	return int32(res)
}

func sub_452190(a1 *soundEvent) {
	event := a1
	nox_common_list_remove_425920(unsafe.Pointer(&event.Link))
}

func nox_xxx_updateSpellIcons_45DDF0(a1 *quickBar) int32 {
	var res int32
	for i := int32(0); i < 5; i++ {
		res = nox_xxx_updateSpellIconDir_45DE10(i, a1)
	}
	return res
}

func nox_xxx_updateSpellIconDir_45DE10(a1 int32, a2 *quickBar) int32 {
	bar := a2
	ent := &bar.Current[a1]
	win := int32(bar.Icons[a1])
	if ent.Direction&1 != 0 && ent.Spell != 0 {
		return sub_46AE10(win, 1)
	}
	return sub_46AE10(win, 0)
}

func sub_486AA0(a1 *uint32, a2 int32, a3 *AudioFormat) int32 {
	e := (*audioBagEntry)(intPtr(sub_4866D0(a1, a2)))
	out := a3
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
	return int32(res)
}

func sub_487090(a1 **uint32) {
	nox_common_list_remove_425920(unsafe.Pointer(a1))
}

func sub_487C30(a1 *uint32) {
	type audioQueueInit struct {
		Field0 uint32
		Size   uint32
		List   nox_list_item_t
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

func sub_487D30(a1 *uint32, a2, a3 int32) *uint32 {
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
	return (*uint32)(res)
}

func sub_49D1C0(a1 unsafe.Pointer, a2, a3 int32) int32 {
	sub_49E3C0((*uint32)(a1), a2, uint32(a3))
	return 0
}

func nox_xxx_playerObserverFindGoodSlave0_4E6280(a1 *nox_playerInfo) *nox_object_t {
	// The unit to observe: the next good one after the current one (at 3628), else from the
	// first one; with no flags 0x8020.
	p := unsafe.Pointer(a1)
	var res int32
	if cur := int32(uint32(uintptr(unsafe.Pointer(AsPlayerP(p).CameraFollowObj)))); cur != 0 {
		res = nox_xxx_playerObserverFindGoodSlave_4EC420((*server.Object)(intPtr(cur)))
	} else {
		res = nox_xxx_playerObserverFindGoodSlave2_4EC3E0((*server.Object)(unsafe.Pointer(AsPlayerP(p).PlayerUnit)))
	}
	for res != 0 {
		if uint32(AsObjectP(intPtr(res)).ObjFlags)&0x8020 == 0 {
			return (*nox_object_t)(intPtr(res))
		}
		res = nox_xxx_playerObserverFindGoodSlave_4EC420((*server.Object)(intPtr(res)))
	}
	for res = nox_xxx_playerObserverFindGoodSlave2_4EC3E0((*server.Object)(unsafe.Pointer(AsPlayerP(p).PlayerUnit))); res != 0; res = nox_xxx_playerObserverFindGoodSlave_4EC420((*server.Object)(intPtr(res))) {
		if uint32(AsObjectP(intPtr(res)).ObjFlags)&0x8020 == 0 {
			break
		}
	}
	return (*nox_object_t)(intPtr(res))
}

func sub_4E7EC0(a1 *server.Object, item *nox_object_t) int32 {
	if a1 == nil || item == nil {
		return 0
	}
	for it := int32(uint32(uintptr(unsafe.Pointer(a1.InvFirstItem)))); it != 0; it = int32(uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(it)).InvNextItem)))) {
		if sub_4E7DE0((*server.Object)(intPtr(it)), item) != 0 {
			return 1
		}
	}
	return 0
}

func nox_xxx_unitsHaveSameTeam_4EC520(a1, a2 *nox_object_t) int32 {
	// Whether the units, or their owners, are the same or of the same team.
	if a1 == nil || a2 == nil {
		return 0
	}
	for v2 := AsObjectP(unsafe.Pointer(a1)); v2 != nil; v2 = v2.ObjOwner {
		for v3 := AsObjectP(unsafe.Pointer(a2)); v3 != nil; v3 = v3.ObjOwner {
			if nox_xxx_servCompareTeams_419150(&v2.TeamVal, &v3.TeamVal) != 0 || v2 == v3 {
				return 1
			}
		}
	}
	return 0
}

func nox_xxx_playerCanAttack_4F9C40(a1 *nox_object_t) int32 {
	ud := AsObjectP(unsafe.Pointer(a1)).UpdateData
	if nox_xxx_testUnitBuffs_4FF350(a1, 25) != 0 {
		return 0
	}
	return bool2Cint(asPlayerUpdate(ud).State != 23)
}

func sub_50A040(a1 *server.Object) int32 {
	// The first action from the top of the stack (below the current one) that is not a
	// condition, or 38.
	ud := a1.UpdateData
	for i := int(int8(uint8(asMonsterUpdate(ud).AIStackInd))) - 1; i >= 0; i-- {
		if nox_xxx_monsterActionIsCondition_50A010(int32(asMonsterUpdate(ud).AIStack[i].Action)) == 0 {
			return int32(asMonsterUpdate(ud).AIStack[i].Action)
		}
	}
	return 38
}

func sub_52E7C0(a1 int32) int32 {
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
	case v1&4 != 0 && nox_xxx_unitGetOldMana_4EEC80((*server.Object)(intPtr(a1))) != 0:
		return 1
	}
	return 0
}
