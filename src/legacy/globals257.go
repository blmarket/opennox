package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern uint32_t dword_5d4594_2490508;
extern void* nox_alloc_spawn_2386216;
int nox_xxx_collidePentagram_4EAB20(int a1);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the orients of the objects of the generation of the maps, the picks of the decors
// of the rooms and the frees of the lists of the decors, the item sets and the prefabs, the spawns
// of the generators of the monsters (of their glyphs), and the checks of the collides of the
// units, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_mapGenOrientObj_527C60
func nox_xxx_mapGenOrientObj_527C60(a1, a2 C.int) C.int {
	// Orients the object a1 (if any) to the direction a2 of the map generation: of the class 2
	// (of the low byte of the class), sets the angle of its direction (sub_4D3FF0) at 376 of its
	// data (at 748) and at 124 (of 16 bits); of the class 0x80, sets the direction at 12 of its
	// data (0, 24, 8 or 16 for a2 of 1, 3, 5 or 7, none for the others), and copies it to 4 and
	// 8. Of 1 for an orient, else 0.
	if a1 == 0 {
		return 0
	}
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&2 == 2 {
		v2 := asMonsterUpdate(AsObjectP(p).UpdateData)
		v4 := nox_xxx_mathDirection4ToAngle_509E90(sub_4D3FF0(a2))
		v2.Direction94 = uint32(v4)
		AsObjectP(p).Direction1 = server.Dir16(uint16(v4))
		return 1
	}
	if uint32(AsObjectP(p).ObjClass)&0x80 == 0 {
		return 0
	}
	v6 := (*server.DoorUpdateData)(AsObjectP(p).UpdateData)
	var dir uint32
	switch a2 {
	case 1:
		dir = 0
	case 3:
		dir = 24
	case 5:
		dir = 8
	case 7:
		dir = 16
	default:
		return 0
	}
	v6.Angle = dir
	v := v6.Angle
	v6.TargetAngle = v
	v6.InitialAngle = v
	return 1
}

//export sub_524090
func sub_524090(a1 *C.nox_mapgen_room_t, a2 *C.int) *C.nox_mapgen_decor_t {
	// Picks a decor for the room a1 of the decors of the list at a2[0]: of a random number of 0
	// to the count of the kind of the room (a2[2] to a2[7] for the kinds 1 to 0x20, re-read at
	// each pick; of the other kinds, the address of the room, as the C code), less the
	// frequencies of the decors that pass its constraints, the first one at 0 or below (or none:
	// it picks again). The decor picked that fills the room and is of no flag at 66 is the
	// result, of its occurrence counted (nox_xxx_mapGenDecorChkLimit_524220). None for a count of
	// 0 or below, or after a decor that does not fit picked at the pick 100 or later.
	s := unsafe.Slice((*int32)(unsafe.Pointer(a2)), 8)
	v2 := int32(uintptr(unsafe.Pointer(a1)))
	for i := 0; ; i++ {
		switch a1.field_364 {
		case 1:
			v2 = s[2]
		case 2:
			v2 = s[3]
		case 4:
			v2 = s[4]
		case 8:
			v2 = s[5]
		case 0x10:
			v2 = s[6]
		case 0x20:
			v2 = s[7]
		}
		if v2 <= 0 {
			nullsub_28(C.uint32_t(uintptr(unsafe.Pointer(a1))))
			return nil
		}
		v5 := int32(nox_xxx_mapGenRandFunc_526AC0(0, C.int(v2)))
		// (Of no decor, or of none at 0 or below, it picks again.)
		v4 := (*C.nox_mapgen_decor_t)(intPtr(C.int(s[0])))
		for ; v4 != nil; v4 = v4.next {
			if nox_xxx_mapGenDecorChkConstaint_5241C0(v4, a1) != 0 {
				v5 = int32(uint32(v5) - uint32(v4.frequency))
				if v5 <= 0 {
					break
				}
			}
		}
		if v4 == nil {
			continue
		}
		if nox_xxx_mapGenChkDecorFillsRoom_5241F0(v4, a1) != 0 && v4.field_66 == 0 {
			nox_xxx_mapGenDecorChkLimit_524220(a2, v4)
			return v4
		}
		if i >= 100 {
			break
		}
	}
	nullsub_28(C.uint32_t(uintptr(unsafe.Pointer(a1))))
	return nil
}

//export sub_520D50
func sub_520D50(a1 *C.uint32_t) *C.uint32_t {
	// Frees the lists of the data a1 of the map generation (not cleared): of the decors at 88
	// and 120, of the item sets at 1100 and 1108 (nox_xxx_mapGenFreeStr_51F1F0), and of the
	// prefabs at 80, each next read before its free. Of none (the end of the last list).
	p := unsafe.Pointer(a1)
	for _, group := range (*themeSettings)(p).Decor[:2] {
		for v := (*C.nox_mapgen_decor_t)(intPtr(group.Head)); v != nil; {
			next := v.next
			C.free(unsafe.Pointer(v))
			v = next
		}
	}
	for _, group := range (*themeSettings)(p).ItemSets {
		for v := (*C.nox_mapgen_itemSet_t)(u32Ptr(group.Head)); v != nil; {
			next := v.next
			nox_xxx_mapGenFreeStr_51F1F0(v)
			v = next
		}
	}
	type themePrefabs257 struct {
		_       [80]byte
		Prefabs *C.nox_mapgen_prefab_t
	}
	for v := (*themePrefabs257)(p).Prefabs; v != nil; {
		next := v.next
		C.free(unsafe.Pointer(v))
		v = next
	}
	return nil
}

//export sub_50E030
func sub_50E030(a1 C.int, a2 *C.uint32_t) C.int {
	// Adds a spawn of the monster a2 to the generator a1, unless it has one (at 2196 of its data
	// at 748): a new spawn (of the class nox_alloc_spawn_2386216; of none, the result is 0) of
	// the monster, at the head of the list of them (sub_50E110), counted at 86 of the data of the
	// generator, of the generator at 2192 of the data of the monster. For the flag 0x2000 at 12
	// of the monster, a new glyph (if any) of the 3 words at 2044 of its data (and of the count
	// of the non-zero ones at 20), of 0 at 24 and of the position of the monster (at 28 and 32
	// of its init data), put into the inventory of the monster (also of none). Of 1 else.
	type genCount257 struct {
		_        [86]byte
		CurCount uint8
	}
	type monsterSpawn257 struct {
		_     [2192]byte
		Gen   uint32
		Spawn uint32
	}
	type glyphInitData struct {
		Spells [3]uint32
		_      [8]byte
		Count  uint8
		_      [3]byte
		Flags  uint32
		X, Y   float32
	}
	v2 := (*genCount257)(AsObjectP(intPtr(a1)).UpdateData)
	p := unsafe.Pointer(a2)
	v3 := AsObjectP(p).UpdateData
	ms := (*monsterSpawn257)(v3)
	if ms.Spawn != 0 {
		return 1
	}
	v5 := (*C.nox_spawn_t)(alloc.AsClass(C.nox_alloc_spawn_2386216).NewObject())
	if v5 == nil {
		return 0
	}
	sub_50E110(v5)
	v5.obj = (*nox_object_t)(p)
	v2.CurCount++
	ms.Spawn = uint32(uintptr(unsafe.Pointer(v5)))
	ms.Gen = uint32(a1)
	if uint32(AsObjectP(p).ObjSubClass)&0x2000 != 0 {
		v7 := nox_xxx_newObjectByTypeID_4E3810(internCStr("Glyph"))
		if v7 != nil {
			v8 := (*glyphInitData)(AsObjectP(unsafe.Pointer(v7)).InitData)
			for k := 0; k < 3; k++ {
				v8.Spells[k] = monsterGlyphs(v3)[k]
			}
			v8.Flags = 0
			v8.X = AsObjectP(p).PosVec.X
			v8.Y = AsObjectP(p).PosVec.Y
			v8.Count = 0
			for k := 0; k < 3; k++ {
				if v8.Spells[k] != 0 {
					v8.Count++
				}
			}
		}
		nox_xxx_inventoryPutImpl_4F3070((*nox_object_t)(p), v7, 1)
	}
	return 1
}

//export sub_548360
func sub_548360(a1, a2 C.int) C.int {
	// Whether the units a1 and a2 collide (of the ids of the types of the triggers, the black
	// powders and the telekinesis hands, found once, at dword_5d4594_2490508, 2490512 and
	// 2490516): not of a pentagram (of its collide at 696) and a hand, of the class 0x80 and the
	// flags 9 of the other, of the flags 0x60, of the same unit, nor of no collide. Of the class 2
	// and the flag 0x4000 of one and the classes 0xCC00 of the other, of whether the code of the
	// other is in the list of the codes of the one (sub_5485B0). Of the class 0x2000 and a black
	// powder, they collide; else not of the flags 8 of both, of the class 0x80 and the flags 8,
	// of the flags 0x11 and 0x24000 (of no trigger), of the classes 0x80, 0x4000 or 0x8000 of
	// both, nor of the flag 0x400 of a1 and the same team.
	var v2 uint32
	if C.dword_5d4594_2490508 != 0 {
		v2 = memmap.Uint32(0x5D4594, 2490516)
	} else {
		C.dword_5d4594_2490508 = C.uint32_t(nox_xxx_getNameId_4E3AA0(internCStr("Trigger")))
		*memmap.PtrUint32(0x5D4594, 2490512) = uint32(nox_xxx_getNameId_4E3AA0(internCStr("BlackPowder")))
		v2 = uint32(nox_xxx_getNameId_4E3AA0(internCStr("TelekinesisHand")))
		*memmap.PtrUint32(0x5D4594, 2490516) = v2
	}
	p1, p3 := intPtr(a1), intPtr(a2)
	pent := uint32(uintptr(unsafe.Pointer(C.nox_xxx_collidePentagram_4EAB20)))
	v4 := uint32(uintptr(AsObjectP(p1).Collide))
	if v4 == pent && uint32(AsObjectP(p3).TypeInd) == v2 {
		return 0
	}
	v5 := uint32(uintptr(AsObjectP(p3).Collide))
	if v5 == pent && uint32(AsObjectP(p1).TypeInd) == v2 {
		return 0
	}
	v6 := uint32(AsObjectP(p1).ObjClass)
	v12 := v6 & 0x80
	if v12 != 0 && uint8(AsObjectP(p3).ObjFlags)&9 != 0 {
		return 0
	}
	v14 := uint32(AsObjectP(p3).ObjClass)
	if v14&0x80 != 0 && uint8(AsObjectP(p1).ObjFlags)&9 != 0 {
		return 0
	}
	v7 := uint32(AsObjectP(p1).ObjFlags)
	v13 := v7
	if v7&0x60 != 0 {
		return 0
	}
	v8 := uint32(AsObjectP(p3).ObjFlags)
	if v8&0x60 != 0 || a1 == a2 || v4 == 0 || v5 == 0 {
		return 0
	}
	// (v9 is a short of the C code.)
	v9 := uint16(v14)
	if v6&2 != 0 && v7&0x4000 != 0 && v14&0xCC00 != 0 {
		return sub_5485B0(a1, a2)
	}
	if v9&2 != 0 && v8&0x4000 != 0 && v6&0xCC00 != 0 {
		return sub_5485B0(a2, a1)
	}
	if v6&0x2000 != 0 && uint32(AsObjectP(p3).TypeInd) == memmap.Uint32(0x5D4594, 2490512) {
		return 1
	}
	if v9&0x2000 != 0 && uint32(AsObjectP(p1).TypeInd) == memmap.Uint32(0x5D4594, 2490512) {
		return 1
	}
	v11 := uint32(AsObjectP(p1).ObjFlags)
	if v13&8 != 0 && v8&8 != 0 || v12 != 0 && v8&8 != 0 || v14&0x80 != 0 && v13&8 != 0 ||
		uint32(AsObjectP(p1).TypeInd) != uint32(C.dword_5d4594_2490508) && uint32(AsObjectP(p3).TypeInd) != uint32(C.dword_5d4594_2490508) &&
			(v13&0x11 != 0 && v8&0x24000 != 0 || v8&0x11 != 0 && v11&0x24000 != 0) ||
		v12 != 0 && v14&0x80 != 0 || v6&0x4000 != 0 && v14&0x4000 != 0 || v6&0x8000 != 0 && v14&0x8000 != 0 ||
		v11&0x400 != 0 && nox_xxx_unitsHaveSameTeam_4EC520((*C.nox_object_t)(p1), (*C.nox_object_t)(p3)) != 0 {
		return 0
	}
	return 1
}
