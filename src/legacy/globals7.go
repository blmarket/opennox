package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME3_1.c to GAME5_2.c that use globals (lists and lookups), ported to Go. They
// keep their C names and signatures, for the C code that calls them.

func sub_4C1BC0(a1 int32) int32 {
	if dword_5d4594_1320964 == 0 {
		return int32(dword_5d4594_1320964)
	}
	type pkt4C1BC0 struct {
		_     [2]byte
		Flags uint8
	}
	b := (*pkt4C1BC0)(intPtr(a1)).Flags
	dword_5d4594_1320944 = uint32(b & 1)
	dword_5d4594_1320948 = uint32(b >> 1 & 1)
	return a1
}

func sub_4C1CA0(a1 int32) int32 {
	// Sets the icons of the window dword_5d4594_1321040 for the mode a1.
	*memmap.PtrUint32(0x587000, 184448) = uint32(a1)
	w := int32(dword_5d4594_1321040)
	var icon, hl int32
	switch a1 {
	case 3:
		icon, hl = int32(memmap.Uint32(0x5D4594, 1321020)), int32(memmap.Uint32(0x5D4594, 1321016))
	case 4:
		icon, hl = int32(memmap.Uint32(0x5D4594, 1321028)), int32(dword_5d4594_1321024)
	case 5:
		icon, hl = int32(memmap.Uint32(0x5D4594, 1321012)), int32(memmap.Uint32(0x5D4594, 1321008))
	default:
		return a1 - 5
	}
	nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(w)), icon)
	sub_46AEC0((*gui.Window)(intPtr(w)), hl)
	return nox_xxx_wndSetIconLit_46AEA0((*gui.Window)(intPtr(w)), hl)
}

func sub_4D0F30() {
	n := dword_5d4594_1548476
	dword_5d4594_1548480 = 1000
	if n > 0 {
		entries := unsafe.Slice((*struct {
			A, B uint32
			_    [24]byte
		})(memmap.PtrOff(0x5D4594, 1525156)), int(n))
		for i := range entries {
			entries[i].A = 0
			entries[i].B = 0
		}
	}
}

// The shadows (of the flag 0x10000) list objects by 468 (next) and 472 (prev).

func nox_xxx_unitNewAddShadow_4DA9A0(a1 *nox_object_t) *uint32 {
	p := unsafe.Pointer(a1)
	if f := uint32(AsObjectP(p).ObjFlags); f&0x410000 == 0 {
		AsObjectP(p).Field118 = 0
		AsObjectP(p).ObjFlags = object.Flags(f | 0x10000)
		AsObjectP(p).Field117 = uint32(dword_5d4594_1556856)
		if dword_5d4594_1556856 != 0 {
			AsObjectP(intPtr(int32(dword_5d4594_1556856))).Field118 = uint32(uintptr(p))
		}
		dword_5d4594_1556856 = uint32(uintptr(p))
	}
	return (*uint32)(p)
}

func nox_xxx_action_4DA9F0(a1 *nox_object_t) *uint32 {
	p := unsafe.Pointer(a1)
	if f := uint32(AsObjectP(p).ObjFlags); f&0x10000 != 0 {
		AsObjectP(p).ObjFlags = object.Flags(f & 0xFFFEFFFF)
		if prev := unsafe.Pointer(uintptr(AsObjectP(p).Field118)); prev != nil {
			AsObjectP(prev).Field117 = AsObjectP(p).Field117
		} else {
			dword_5d4594_1556856 = uint32(AsObjectP(p).Field117)
		}
		if next := unsafe.Pointer(uintptr(AsObjectP(p).Field117)); next != nil {
			AsObjectP(next).Field118 = AsObjectP(p).Field118
		}
	}
	return (*uint32)(p)
}

func sub_506810(a1 *nox_vote_t) int32 {
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	if a1.prev == nil {
		dword_5d4594_1599656 = uint32(uintptr(unsafe.Pointer(a1.next)))
		return int32(uintptr(unsafe.Pointer(a1)))
	}
	a1.prev.next = a1.next
	return int32(uintptr(unsafe.Pointer(a1.next)))
}

func sub_50DE60(a1 *nox_object_t) *nox_monster_list_t {
	for m := (*nox_monster_list_t)(intPtr(int32(dword_5d4594_2386224))); m != nil; m = m.next {
		if m.obj == a1 {
			return m
		}
	}
	return nil
}

func sub_50E1B0(a1 *nox_spawn_t) int32 {
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	if a1.prev == nil {
		dword_5d4594_2386212 = uint32(uintptr(unsafe.Pointer(a1.next)))
		return int32(uintptr(unsafe.Pointer(a1)))
	}
	a1.prev.next = a1.next
	return int32(uintptr(unsafe.Pointer(a1.next)))
}

func nox_xxx_sentryUpdateList_510FD0(a1 *uint32) *uint32 {
	// Clears the flag 0x80000000. The C code would remove the sentry from its list (by 496 and
	// 500) for a negative flags, but it compares them as unsigned (a1[4] < 0), so it never does.
	p := unsafe.Pointer(a1)
	AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) & 0x7FFFFFFF)
	return a1
}

// Script objects: 16 entries (of an object, prev and next) at 0x5D4594+2386628, in the free list
// at 2386620 or the used list at 2386820. dword_587000_237036 marks them to reset.

type scriptObjNode7 struct {
	Obj  uint32
	Prev uint32
	Next uint32
}

func scriptObjList(off uintptr) *uint32 {
	return (*uint32)(memmap.PtrOff(0x5D4594, off))
}

func nox_xxx_script_511C50(a1 int32) *nox_object_t {
	// The used object (not of the flag 0x20) with the script id a1, moved first.
	if dword_587000_237036 != 0 {
		sub_511D20()
	}
	v := *(*unsafe.Pointer)(unsafe.Pointer(scriptObjList(2386820)))
	if v == nil {
		return nil
	}
	for uint8(AsObjectP(*(*unsafe.Pointer)(v)).ObjFlags)&0x20 != 0 || int32(uint32(AsObjectP(*(*unsafe.Pointer)(v)).ScriptIDVal)) != a1 {
		v = intPtr(int32((*scriptObjNode7)(v).Next))
		if v == nil {
			return nil
		}
	}
	sub_511CE0((*legacyChain)(unsafe.Pointer(scriptObjList(2386820))), int32(uintptr(v)))
	sub_511CB0((*legacyChain)(unsafe.Pointer(scriptObjList(2386820))), int32(uintptr(v)))
	return (*nox_object_t)(*(*unsafe.Pointer)(v))
}

func sub_511D20() int32 {
	// Puts all the entries in the free list.
	*memmap.PtrUint32(0x5D4594, 2386820) = 0
	*memmap.PtrUint32(0x5D4594, 2386824) = 0
	*memmap.PtrUint32(0x5D4594, 2386620) = 0
	*memmap.PtrUint32(0x5D4594, 2386624) = 0
	var res int32
	entries := memmap.PtrT[[16]scriptObjNode7](0x5D4594, 2386628)
	for i := range entries {
		res = sub_511CB0((*legacyChain)(unsafe.Pointer(scriptObjList(2386620))), int32(uintptr(unsafe.Pointer(&entries[i]))))
	}
	dword_587000_237036 = 0
	return res
}

func sub_511DE0(a1 *nox_object_t) int32 {
	// Frees the entry of the object a1.
	if dword_587000_237036 != 0 {
		return int32(dword_587000_237036)
	}
	v := *(*unsafe.Pointer)(unsafe.Pointer(scriptObjList(2386820)))
	if v == nil {
		return int32(dword_587000_237036)
	}
	for *(*unsafe.Pointer)(v) != unsafe.Pointer(a1) {
		v = intPtr(int32((*scriptObjNode7)(v).Next))
		if v == nil {
			return int32(uintptr(unsafe.Pointer(a1)))
		}
	}
	sub_511CE0((*legacyChain)(unsafe.Pointer(scriptObjList(2386820))), int32(uintptr(v)))
	return sub_511CB0((*legacyChain)(unsafe.Pointer(scriptObjList(2386620))), int32(uintptr(v)))
}

func sub_511E20() int32 {
	// Frees all the used entries.
	res := int32(dword_587000_237036)
	if res != 0 {
		return res
	}
	for v := *(*unsafe.Pointer)(unsafe.Pointer(scriptObjList(2386820))); v != nil; {
		next := intPtr(int32((*scriptObjNode7)(v).Next))
		sub_511CE0((*legacyChain)(unsafe.Pointer(scriptObjList(2386820))), int32(uintptr(v)))
		res = sub_511CB0((*legacyChain)(unsafe.Pointer(scriptObjList(2386620))), int32(uintptr(v)))
		v = next
	}
	return res
}

func nox_xxx_monsterDefByTT_517560(a1 int32) *nox_monsterDef_t {
	for d := (*nox_monsterDef_t)(nox_monsterBin_head_2386924); d != nil; d = d.next {
		if int32(d.typeInd) == a1 {
			return d
		}
	}
	return nil
}

func nox_xxx_tileCheckImageVari_51D570(a1 int32) int32 {
	d := &nox_tile_defs_arr[memmap.Uint32(0x973F18, 35912)]
	if a1 <= int32(d.field_52)*int32(d.field_53)-1 {
		dword_5d4594_3835348 = uint32(a1)
		return 1
	}
	dword_5d4594_3835348 = 0
	return 0
}

func sub_537700() *nox_object_t {
	// Takes the first object of the list (by 460).
	res := intPtr(int32(dword_5d4594_2488604))
	dword_5d4594_2488604 = uint32(AsObjectP(res).Field115)
	if dword_5d4594_2488604 == 0 {
		dword_5d4594_2488608 = 0
	}
	AsObjectP(res).Field115 = 0xFFFFFFFF
	AsObjectP(res).Field116 &^= 1
	return (*nox_object_t)(res)
}

func sub_543FB0(a1 *int8) int32 {
	// The index of the tile (of 60 bytes, at 0x85B3FC+28644) with the name a1.
	if a1 == nil {
		return -1
	}
	n := int32(dword_5d4594_251572)
	if n <= 0 {
		return -1
	}
	p := tileEdges()
	for i := int32(0); ; i++ {
		if cstrEq(unsafe.Pointer(&p[i].Name[0]), unsafe.Pointer(a1)) {
			return int32(i)
		}
		if i+1 >= n {
			return -1
		}
	}
}

// Protections: a list (at dword_5d4594_2516344) of keys and values, xored with dword_5d4594_2516348.

func sub_56F590(a1 int32) *nox_protection_t {
	for p := (*nox_protection_t)(intPtr(int32(dword_5d4594_2516344))); p != nil; p = p.next {
		if p.key == uint32(a1)^dword_5d4594_2516348 {
			return p
		}
	}
	nullsub_31(1)
	return nil
}

func sub_56F6F0(a1 int32) *nox_protection_t {
	p := (*nox_protection_t)(intPtr(int32(dword_5d4594_2516344)))
	for i := int32(0); p != nil && i != a1; i++ {
		p = p.next
	}
	if p == nil {
		nullsub_31(1)
	}
	return p
}

func sub_56F720(a1, a2 *nox_protection_t) {
	if a1 == nil || a2 == nil {
		nullsub_31(1)
		return
	}
	a1.key, a2.key = a2.key, a1.key
	a1.value, a2.value = a2.value, a1.value
	*memmap.PtrUint32(0x5D4594, 2516360)++
	if dword_5d4594_2516348 == 0 {
		nullsub_31(1)
	}
}

func sub_56FB00(a1 *int32, a2 uint32, a3 int32) int32 {
	// Whether the CRC of the string is the value of the protection a3.
	if a3 < 657757279 {
		return 0
	}
	if p := sub_56F590(a3); p != nil && uint32(dword_5d4594_2516348)^uint32(nox_xxx_protectionStringCRCLen_56FAE0(a1, a2)) == p.value {
		return 1
	}
	nullsub_31(1)
	return 0
}
