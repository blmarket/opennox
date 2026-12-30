package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that use the indexes of object types by their names (droppable items, objects of the
// map generator, monster definitions, carnivorous plants and toxic clouds), and choose quest maps
// at random, ported to Go. They keep their C names and signatures, for the C code that calls them.

// typeIndByName is the index of the object type of the name, as nox_xxx_getNameId_4E3AA0.
func typeIndByName(name string) uint32 {
	return uint32(GetServer().S().Types.IndByID(name))
}

type droppableItemRec struct {
	Name    *int8
	TypeInd uint32
	Flags   uint32
}

func sub_53EC40() *int8 {
	// Sets the indexes of the types of the droppable items (of 12 bytes, at 0x587000+279432).
	tbl := unsafe.Slice((*droppableItemRec)(memmap.PtrOff(0x587000, 279432)), 1<<16)
	for i := 0; tbl[i].Name != nil; i++ {
		tbl[i].TypeInd = objectTypeIndByIDC(tbl[i].Name)
	}
	dword_5d4594_2488728 = 1
	return nil
}

// droppableItem is the index of the droppable item of the type of the object a1, or -1.
func droppableItem(a1 *server.Object) int {
	if dword_5d4594_2488728 == 0 {
		sub_53EC40()
	}
	tbl := unsafe.Slice((*droppableItemRec)(memmap.PtrOff(0x587000, 279432)), 1<<16)
	if tbl[0].Name == nil {
		return -1
	}
	typ := uint32(a1.TypeInd)
	for i := 0; ; i++ {
		if tbl[i].TypeInd == typ {
			return i
		}
		if tbl[i+1].Name == nil {
			return -1
		}
	}
}

func nox_xxx_ItemIsDroppable_53EBF0(a1 *server.Object) int32 {
	if a1 == nil {
		return 0
	}
	return bool2Cint(droppableItem(a1) >= 0)
}

func sub_53EC80(a1 *server.Object, a2 int32) int32 {
	if a1 == nil {
		return 0
	}
	i := droppableItem(a1)
	if i < 0 {
		return 0
	}
	return bool2Cint(uint32(a2)&memmap.Uint32(0x587000, 279440+12*uintptr(i)) != 0)
}

func nox_xxx_monsterList_517520() int32 {
	// Sets the indexes of the types of the monster definitions, or frees them for an unknown one.
	for d := (*nox_monsterDef_t)(nox_monsterBin_head_2386924); d != nil; d = d.next {
		v := nox_xxx_getNameId_4E3AA0(&d.name[0])
		d.typeInd = uint32(v)
		if v == 0 {
			nox_xxx_monsterListFree_5174F0()
			return 0
		}
	}
	return 1
}

func sub_4C2DD0(a1 *summonSlotRec) int32 {
	if dword_5d4594_1321208 == 0 {
		dword_5d4594_1321208 = uint32(typeIndByName("CarnivorousPlant"))
	}
	return bool2Cint(a1.Type != uint32(dword_5d4594_1321208))
}

// summonSlot is the first of the 4 summon slots (of 32 bytes, at 1321052) from i that is used.
func summonSlot(i int32) *int8 {
	slots := summonSlots()
	for ; i < 4; i++ {
		if slots[i].Active != 0 {
			return (*int8)(unsafe.Pointer(&slots[i]))
		}
	}
	return nil
}

func sub_4C2D60() *int8 {
	return summonSlot(0)
}

func sub_4C2D90(a1 *summonSlotRec) *int8 {
	i := int32(a1.Index) + 1
	if i >= 4 {
		return nil
	}
	return summonSlot(i)
}

func sub_4C2E00() int32 {
	// Whether one of the summons is not a carnivorous plant.
	if dword_5d4594_1321208 == 0 {
		dword_5d4594_1321208 = uint32(typeIndByName("CarnivorousPlant"))
	}
	for p := sub_4C2D60(); p != nil; p = sub_4C2D90((*summonSlotRec)(unsafe.Pointer(p))) {
		if sub_4C2DD0((*summonSlotRec)(unsafe.Pointer(p))) != 0 {
			return 1
		}
	}
	return 0
}

func nox_xxx_unitIsDangerous_547120(a1p, a2p *nox_object_t) int16 {
	// Clears dword_5d4594_2489460 when the unit a1 is not dangerous to a2.
	clouds := memmap.PtrUint32(0x5D4594, 2489468)
	if *clouds == 0 {
		*clouds = typeIndByName("ToxicCloud")
		*memmap.PtrUint32(0x5D4594, 2489472) = typeIndByName("SmallToxicCloud")
	}
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	flags := uint32(AsObjectP(a1).ObjClass)
	var res int32
	if flags&0x2000 != 0 {
		res = sub_534020((*server.Object)(a2))
		if res == 0 {
			dword_5d4594_2489460 = 0
		}
	} else {
		typ := uint32(AsObjectP(a1).TypeInd)
		if typ == *clouds || typ == memmap.Uint32(0x5D4594, 2489472) {
			res = int32(AsObjectP(a2).ObjSubClass)
			if res&0x200 == 0 {
				dword_5d4594_2489460 = 0
			}
		} else {
			res = int32(typ)
			if flags&0x10000 != 0 {
				dword_5d4594_2489460 = 0
			}
		}
	}
	return int16(res)
}

func summonSlots() *[4]summonSlotRec { return memmap.PtrT[[4]summonSlotRec](0x5D4594, 1321052) }
