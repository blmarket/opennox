package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1321208;
extern uint32_t dword_5d4594_1548476;
extern uint32_t dword_5d4594_1548480;
extern uint32_t dword_5d4594_2488728;
extern uint32_t dword_5d4594_2489460;
extern uint32_t dword_5d4594_3835388;
extern void* nox_monsterBin_head_2386924;
static char* nox_go_str_none_527940() { return "NONE"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that use the indexes of object types by their names (droppable items, objects of the
// map generator, monster definitions, carnivorous plants and toxic clouds), and choose quest maps
// at random, ported to Go. They keep their C names and signatures, for the C code that calls them.

// typeIndByName is the index of the object type of the name, as nox_xxx_getNameId_4E3AA0.
func typeIndByName(name string) uint32 {
	return uint32(GetServer().S().Types.IndByID(name))
}

type droppableItemRec struct {
	Name    *C.char
	TypeInd uint32
	Flags   uint32
}

//export sub_53EC40
func sub_53EC40() *C.char {
	// Sets the indexes of the types of the droppable items (of 12 bytes, at 0x587000+279432).
	tbl := unsafe.Slice((*droppableItemRec)(memmap.PtrOff(0x587000, 279432)), 1<<16)
	for i := 0; tbl[i].Name != nil; i++ {
		tbl[i].TypeInd = uint32(nox_xxx_getNameId_4E3AA0(tbl[i].Name))
	}
	C.dword_5d4594_2488728 = 1
	return nil
}

// droppableItem is the index of the droppable item of the type of the object a1, or -1.
func droppableItem(a1 C.int) int {
	if C.dword_5d4594_2488728 == 0 {
		sub_53EC40()
	}
	tbl := unsafe.Slice((*droppableItemRec)(memmap.PtrOff(0x587000, 279432)), 1<<16)
	if tbl[0].Name == nil {
		return -1
	}
	typ := uint32(AsObjectP(intPtr(a1)).TypeInd)
	for i := 0; ; i++ {
		if tbl[i].TypeInd == typ {
			return i
		}
		if tbl[i+1].Name == nil {
			return -1
		}
	}
}

//export nox_xxx_ItemIsDroppable_53EBF0
func nox_xxx_ItemIsDroppable_53EBF0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return C.int(bool2int(droppableItem(a1) >= 0))
}

//export sub_53EC80
func sub_53EC80(a1, a2 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	i := droppableItem(a1)
	if i < 0 {
		return 0
	}
	return C.int(bool2int(uint32(a2)&memmap.Uint32(0x587000, 279440+12*uintptr(i)) != 0))
}

//export nox_xxx_monsterList_517520
func nox_xxx_monsterList_517520() C.int {
	// Sets the indexes of the types of the monster definitions, or frees them for an unknown one.
	for d := (*C.nox_monsterDef_t)(C.nox_monsterBin_head_2386924); d != nil; d = d.next {
		v := nox_xxx_getNameId_4E3AA0(&d.name[0])
		d.typeInd = C.uint32_t(v)
		if v == 0 {
			nox_xxx_monsterListFree_5174F0()
			return 0
		}
	}
	return 1
}

//export sub_4C2DD0
func sub_4C2DD0(a1 C.int) C.int {
	if C.dword_5d4594_1321208 == 0 {
		C.dword_5d4594_1321208 = C.uint32_t(typeIndByName("CarnivorousPlant"))
	}
	return C.int(bool2int((*summonSlotRec)(intPtr(a1)).Type != uint32(C.dword_5d4594_1321208)))
}

// summonSlot is the first of the 4 summon slots (of 32 bytes, at 1321052) from i that is used.
func summonSlot(i int32) *C.char {
	slots := summonSlots()
	for ; i < 4; i++ {
		if slots[i].Active != 0 {
			return (*C.char)(unsafe.Pointer(&slots[i]))
		}
	}
	return nil
}

//export sub_4C2D60
func sub_4C2D60() *C.char {
	return summonSlot(0)
}

//export sub_4C2D90
func sub_4C2D90(a1 C.int) *C.char {
	i := int32((*summonSlotRec)(intPtr(a1)).Index) + 1
	if i >= 4 {
		return nil
	}
	return summonSlot(i)
}

//export sub_4C2E00
func sub_4C2E00() C.int {
	// Whether one of the summons is not a carnivorous plant.
	if C.dword_5d4594_1321208 == 0 {
		C.dword_5d4594_1321208 = C.uint32_t(typeIndByName("CarnivorousPlant"))
	}
	for p := sub_4C2D60(); p != nil; p = sub_4C2D90(C.int(uintptr(unsafe.Pointer(p)))) {
		if sub_4C2DD0(C.int(uintptr(unsafe.Pointer(p)))) != 0 {
			return 1
		}
	}
	return 0
}

//export nox_xxx_unitIsDangerous_547120
func nox_xxx_unitIsDangerous_547120(a1p, a2p *C.nox_object_t) C.short {
	// Clears dword_5d4594_2489460 when the unit a1 is not dangerous to a2.
	clouds := memmap.PtrUint32(0x5D4594, 2489468)
	if *clouds == 0 {
		*clouds = typeIndByName("ToxicCloud")
		*memmap.PtrUint32(0x5D4594, 2489472) = typeIndByName("SmallToxicCloud")
	}
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	flags := uint32(AsObjectP(a1).ObjClass)
	var res C.int
	if flags&0x2000 != 0 {
		res = sub_534020(C.int(uintptr(a2)))
		if res == 0 {
			C.dword_5d4594_2489460 = 0
		}
	} else {
		typ := uint32(AsObjectP(a1).TypeInd)
		if typ == *clouds || typ == memmap.Uint32(0x5D4594, 2489472) {
			res = C.int(AsObjectP(a2).ObjSubClass)
			if res&0x200 == 0 {
				C.dword_5d4594_2489460 = 0
			}
		} else {
			res = C.int(typ)
			if flags&0x10000 != 0 {
				C.dword_5d4594_2489460 = 0
			}
		}
	}
	return C.short(res)
}

func summonSlots() *[4]summonSlotRec { return memmap.PtrT[[4]summonSlotRec](0x5D4594, 1321052) }
