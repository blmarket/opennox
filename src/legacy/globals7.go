package legacy

/*
#include "defs.h"
extern nox_tileDef_t nox_tile_defs_arr[176];
extern uint32_t dword_5d4594_3835348;
extern uint32_t dword_5d4594_2487532;
extern uint32_t dword_5d4594_2487536;
extern uint32_t dword_5d4594_2487540;
extern uint32_t dword_5d4594_2488608;
extern void* dword_5d4594_1599532;
extern uint32_t dword_5d4594_2386224;
extern void* nox_monsterBin_head_2386924;
extern uint32_t dword_5d4594_2487248;
extern uint32_t dword_5d4594_2487676;
extern uint32_t dword_5d4594_1548476;
extern uint32_t dword_5d4594_1548480;
extern uint32_t dword_587000_237036;
extern uint32_t dword_5d4594_1556856;
extern uint32_t dword_5d4594_2516344;
extern uint32_t dword_5d4594_2516348;
extern uint32_t dword_5d4594_1320944;
extern uint32_t dword_5d4594_1320948;
extern uint32_t dword_5d4594_1321024;
extern uint32_t dword_5d4594_1321040;
extern uint32_t dword_5d4594_2488604;
extern uint32_t dword_5d4594_251572;
extern uint32_t dword_5d4594_1599656;
extern uint32_t dword_5d4594_2386212;
extern uint32_t dword_5d4594_2386564;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_2487672;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME3_1.c to GAME5_2.c that use globals (lists and lookups), ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export sub_4C1BC0
func sub_4C1BC0(a1 C.int) C.int {
	if C.dword_5d4594_1320964 == 0 {
		return C.int(C.dword_5d4594_1320964)
	}
	type pkt4C1BC0 struct {
		_     [2]byte
		Flags uint8
	}
	b := (*pkt4C1BC0)(intPtr(a1)).Flags
	C.dword_5d4594_1320944 = C.uint32_t(b & 1)
	C.dword_5d4594_1320948 = C.uint32_t(b >> 1 & 1)
	return a1
}

//export sub_4C1CA0
func sub_4C1CA0(a1 C.int) C.int {
	// Sets the icons of the window dword_5d4594_1321040 for the mode a1.
	*memmap.PtrUint32(0x587000, 184448) = uint32(a1)
	w := C.int(C.dword_5d4594_1321040)
	var icon, hl C.int
	switch a1 {
	case 3:
		icon, hl = C.int(memmap.Uint32(0x5D4594, 1321020)), C.int(memmap.Uint32(0x5D4594, 1321016))
	case 4:
		icon, hl = C.int(memmap.Uint32(0x5D4594, 1321028)), C.int(C.dword_5d4594_1321024)
	case 5:
		icon, hl = C.int(memmap.Uint32(0x5D4594, 1321012)), C.int(memmap.Uint32(0x5D4594, 1321008))
	default:
		return a1 - 5
	}
	nox_xxx_wndSetIcon_46AE60(w, icon)
	sub_46AEC0(w, hl)
	return nox_xxx_wndSetIconLit_46AEA0(w, hl)
}

//export sub_4D0F30
func sub_4D0F30() {
	n := C.dword_5d4594_1548476
	C.dword_5d4594_1548480 = 1000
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

//export nox_xxx_unitNewAddShadow_4DA9A0
func nox_xxx_unitNewAddShadow_4DA9A0(a1 *C.nox_object_t) *C.uint32_t {
	p := unsafe.Pointer(a1)
	if f := uint32(AsObjectP(p).ObjFlags); f&0x410000 == 0 {
		AsObjectP(p).Field118 = 0
		AsObjectP(p).ObjFlags = object.Flags(f | 0x10000)
		AsObjectP(p).Field117 = uint32(C.dword_5d4594_1556856)
		if C.dword_5d4594_1556856 != 0 {
			AsObjectP(intPtr(C.int(C.dword_5d4594_1556856))).Field118 = uint32(uintptr(p))
		}
		C.dword_5d4594_1556856 = C.uint32_t(uintptr(p))
	}
	return (*C.uint32_t)(p)
}

//export nox_xxx_action_4DA9F0
func nox_xxx_action_4DA9F0(a1 *C.nox_object_t) *C.uint32_t {
	p := unsafe.Pointer(a1)
	if f := uint32(AsObjectP(p).ObjFlags); f&0x10000 != 0 {
		AsObjectP(p).ObjFlags = object.Flags(f & 0xFFFEFFFF)
		if prev := unsafe.Pointer(uintptr(AsObjectP(p).Field118)); prev != nil {
			AsObjectP(prev).Field117 = AsObjectP(p).Field117
		} else {
			C.dword_5d4594_1556856 = C.uint32_t(AsObjectP(p).Field117)
		}
		if next := unsafe.Pointer(uintptr(AsObjectP(p).Field117)); next != nil {
			AsObjectP(next).Field118 = AsObjectP(p).Field118
		}
	}
	return (*C.uint32_t)(p)
}

//export nox_xxx_cliWallGet_5042F0
func nox_xxx_cliWallGet_5042F0(a1, a2 C.int) *C.uint32_t {
	for n := (*C.nox_dblLinkedList)(C.dword_5d4594_1599532); n != nil; n = (*C.nox_dblLinkedList)(n.next) {
		w := (*C.nox_wall_t)(n.value)
		if C.int(w.x) == a1 && C.int(w.y) == a2 {
			return (*C.uint32_t)(unsafe.Pointer(n))
		}
	}
	return nil
}

//export sub_506810
func sub_506810(a1 *C.nox_vote_t) C.int {
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	if a1.prev == nil {
		C.dword_5d4594_1599656 = C.uint32_t(uintptr(unsafe.Pointer(a1.next)))
		return C.int(uintptr(unsafe.Pointer(a1)))
	}
	a1.prev.next = a1.next
	return C.int(uintptr(unsafe.Pointer(a1.next)))
}

//export sub_50DE60
func sub_50DE60(a1 *C.nox_object_t) *C.nox_monster_list_t {
	for m := (*C.nox_monster_list_t)(intPtr(C.int(C.dword_5d4594_2386224))); m != nil; m = m.next {
		if m.obj == a1 {
			return m
		}
	}
	return nil
}

//export sub_50E1B0
func sub_50E1B0(a1 *C.nox_spawn_t) C.int {
	if a1.next != nil {
		a1.next.prev = a1.prev
	}
	if a1.prev == nil {
		C.dword_5d4594_2386212 = C.uint32_t(uintptr(unsafe.Pointer(a1.next)))
		return C.int(uintptr(unsafe.Pointer(a1)))
	}
	a1.prev.next = a1.next
	return C.int(uintptr(unsafe.Pointer(a1.next)))
}

//export nox_xxx_sentryUpdateList_510FD0
func nox_xxx_sentryUpdateList_510FD0(a1 *C.uint32_t) *C.uint32_t {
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

func scriptObjList(off uintptr) *C.uint32_t {
	return (*C.uint32_t)(memmap.PtrOff(0x5D4594, off))
}

//export nox_xxx_script_511C50
func nox_xxx_script_511C50(a1 C.int) *C.nox_object_t {
	// The used object (not of the flag 0x20) with the script id a1, moved first.
	if C.dword_587000_237036 != 0 {
		sub_511D20()
	}
	v := *(*unsafe.Pointer)(unsafe.Pointer(scriptObjList(2386820)))
	if v == nil {
		return nil
	}
	for uint8(AsObjectP(*(*unsafe.Pointer)(v)).ObjFlags)&0x20 != 0 || C.int(uint32(AsObjectP(*(*unsafe.Pointer)(v)).ScriptIDVal)) != a1 {
		v = intPtr(C.int((*scriptObjNode7)(v).Next))
		if v == nil {
			return nil
		}
	}
	sub_511CE0(scriptObjList(2386820), C.int(uintptr(v)))
	sub_511CB0(scriptObjList(2386820), C.int(uintptr(v)))
	return (*C.nox_object_t)(*(*unsafe.Pointer)(v))
}

//export sub_511D20
func sub_511D20() C.int {
	// Puts all the entries in the free list.
	*memmap.PtrUint32(0x5D4594, 2386820) = 0
	*memmap.PtrUint32(0x5D4594, 2386824) = 0
	*memmap.PtrUint32(0x5D4594, 2386620) = 0
	*memmap.PtrUint32(0x5D4594, 2386624) = 0
	var res C.int
	entries := memmap.PtrT[[16]scriptObjNode7](0x5D4594, 2386628)
	for i := range entries {
		res = sub_511CB0(scriptObjList(2386620), C.int(uintptr(unsafe.Pointer(&entries[i]))))
	}
	C.dword_587000_237036 = 0
	return res
}

//export sub_511DE0
func sub_511DE0(a1 *C.nox_object_t) C.int {
	// Frees the entry of the object a1.
	if C.dword_587000_237036 != 0 {
		return C.int(C.dword_587000_237036)
	}
	v := *(*unsafe.Pointer)(unsafe.Pointer(scriptObjList(2386820)))
	if v == nil {
		return C.int(C.dword_587000_237036)
	}
	for *(*unsafe.Pointer)(v) != unsafe.Pointer(a1) {
		v = intPtr(C.int((*scriptObjNode7)(v).Next))
		if v == nil {
			return C.int(uintptr(unsafe.Pointer(a1)))
		}
	}
	sub_511CE0(scriptObjList(2386820), C.int(uintptr(v)))
	return sub_511CB0(scriptObjList(2386620), C.int(uintptr(v)))
}

//export sub_511E20
func sub_511E20() C.int {
	// Frees all the used entries.
	res := C.int(C.dword_587000_237036)
	if res != 0 {
		return res
	}
	for v := *(*unsafe.Pointer)(unsafe.Pointer(scriptObjList(2386820))); v != nil; {
		next := intPtr(C.int((*scriptObjNode7)(v).Next))
		sub_511CE0(scriptObjList(2386820), C.int(uintptr(v)))
		res = sub_511CB0(scriptObjList(2386620), C.int(uintptr(v)))
		v = next
	}
	return res
}

//export nox_xxx_monsterDefByTT_517560
func nox_xxx_monsterDefByTT_517560(a1 C.int) *C.nox_monsterDef_t {
	for d := (*C.nox_monsterDef_t)(C.nox_monsterBin_head_2386924); d != nil; d = d.next {
		if C.int(d.typeInd) == a1 {
			return d
		}
	}
	return nil
}

//export nox_xxx_tileCheckImageVari_51D570
func nox_xxx_tileCheckImageVari_51D570(a1 C.int) C.int {
	d := &C.nox_tile_defs_arr[memmap.Uint32(0x973F18, 35912)]
	if a1 <= C.int(d.field_52)*C.int(d.field_53)-1 {
		C.dword_5d4594_3835348 = C.uint32_t(a1)
		return 1
	}
	C.dword_5d4594_3835348 = 0
	return 0
}

//export sub_51DE30
func sub_51DE30(a1, a2, a3 *C.uint32_t) C.int {
	// Pops the last of the triples at 0x973F18+16200.
	if int32(C.dword_5d4594_2487248) <= 0 {
		return 0
	}
	C.dword_5d4594_2487248--
	off := uintptr(12 * C.dword_5d4594_2487248)
	*a1 = C.uint32_t(memmap.Uint32(0x973F18, 16200+off))
	*a2 = C.uint32_t(memmap.Uint32(0x973F18, 16204+off))
	*a3 = C.uint32_t(memmap.Uint32(0x973F18, 16208+off))
	return 1
}

//export sub_520E60
func sub_520E60(a1 *C.int2) *C.nox_mapgen_gridCell_t {
	off := int32(C.dword_5d4594_2487536)
	x, y := off+int32(a1.field_0), off+int32(a1.field_4)
	n := int32(C.dword_5d4594_2487540)
	if x < 0 || x >= n || y < 0 || y >= n {
		return nil
	}
	rows := unsafe.Slice((**C.nox_mapgen_gridCell_t)(intPtr(C.int(C.dword_5d4594_2487532))), int(n))
	row := unsafe.Slice(rows[x], int(n))
	return &row[y]
}

//export sub_5268F0
func sub_5268F0(a1 *C.char) C.int {
	// The index of the prefab with the name a1.
	n := int32(C.dword_5d4594_2487676)
	if n <= 0 {
		return -1
	}
	prefabs := unsafe.Slice((*C.nox_mapgen_prefabName_t)(intPtr(C.int(C.dword_5d4594_2487672))), int(n))
	for i := range prefabs {
		if cstrEq(unsafe.Pointer(&prefabs[i]), unsafe.Pointer(a1)) {
			return C.int(i)
		}
	}
	return -1
}

//export sub_537700
func sub_537700() *C.nox_object_t {
	// Takes the first object of the list (by 460).
	res := intPtr(C.int(C.dword_5d4594_2488604))
	C.dword_5d4594_2488604 = C.uint32_t(AsObjectP(res).Field115)
	if C.dword_5d4594_2488604 == 0 {
		C.dword_5d4594_2488608 = 0
	}
	AsObjectP(res).Field115 = 0xFFFFFFFF
	AsObjectP(res).Field116 &^= 1
	return (*C.nox_object_t)(res)
}

//export sub_543FB0
func sub_543FB0(a1 *C.char) C.int {
	// The index of the tile (of 60 bytes, at 0x85B3FC+28644) with the name a1.
	if a1 == nil {
		return -1
	}
	n := int32(C.dword_5d4594_251572)
	if n <= 0 {
		return -1
	}
	p := tileEdges()
	for i := int32(0); ; i++ {
		if cstrEq(unsafe.Pointer(&p[i].Name[0]), unsafe.Pointer(a1)) {
			return C.int(i)
		}
		if i+1 >= n {
			return -1
		}
	}
}

// Protections: a list (at dword_5d4594_2516344) of keys and values, xored with dword_5d4594_2516348.

//export sub_56F590
func sub_56F590(a1 C.int) *C.nox_protection_t {
	for p := (*C.nox_protection_t)(intPtr(C.int(C.dword_5d4594_2516344))); p != nil; p = p.next {
		if p.key == C.uint32_t(a1)^C.dword_5d4594_2516348 {
			return p
		}
	}
	nullsub_31(1)
	return nil
}

//export sub_56F6F0
func sub_56F6F0(a1 C.int) *C.nox_protection_t {
	p := (*C.nox_protection_t)(intPtr(C.int(C.dword_5d4594_2516344)))
	for i := C.int(0); p != nil && i != a1; i++ {
		p = p.next
	}
	if p == nil {
		nullsub_31(1)
	}
	return p
}

//export sub_56F720
func sub_56F720(a1, a2 *C.nox_protection_t) {
	if a1 == nil || a2 == nil {
		nullsub_31(1)
		return
	}
	a1.key, a2.key = a2.key, a1.key
	a1.value, a2.value = a2.value, a1.value
	*memmap.PtrUint32(0x5D4594, 2516360)++
	if C.dword_5d4594_2516348 == 0 {
		nullsub_31(1)
	}
}

//export sub_56FB00
func sub_56FB00(a1 *C.int, a2 C.uint, a3 C.int) C.int {
	// Whether the CRC of the string is the value of the protection a3.
	if a3 < 657757279 {
		return 0
	}
	if p := sub_56F590(a3); p != nil && C.uint32_t(C.dword_5d4594_2516348)^C.uint32_t(nox_xxx_protectionStringCRCLen_56FAE0(a1, a2)) == p.value {
		return 1
	}
	nullsub_31(1)
	return 0
}
