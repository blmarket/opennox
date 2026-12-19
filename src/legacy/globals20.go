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
	tbl := (*[1 << 16]droppableItemRec)(memmap.PtrOff(0x587000, 279432))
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
	tbl := (*[1 << 16]droppableItemRec)(memmap.PtrOff(0x587000, 279432))
	if tbl[0].Name == nil {
		return -1
	}
	typ := uint32((*[3]uint16)(intPtr(a1))[2])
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

//export nox_xxx_mapGenGetObjID_527940
func nox_xxx_mapGenGetObjID_527940(a1 *C.char) C.int {
	if C.nox_strcmpi(a1, C.nox_go_str_none_527940()) == 0 {
		C.dword_5d4594_3835388 = 0
		return 1
	}
	if a1 == nil {
		return 0
	}
	C.dword_5d4594_3835388 = C.uint32_t(nox_xxx_getNameId_4E3AA0(a1))
	return 1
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
	flags := (*[3]uint32)(a1)[2]
	var res C.int
	if flags&0x2000 != 0 {
		res = sub_534020(C.int(uintptr(a2)))
		if res == 0 {
			C.dword_5d4594_2489460 = 0
		}
	} else {
		typ := uint32((*[3]uint16)(a1)[2])
		if typ == *clouds || typ == memmap.Uint32(0x5D4594, 2489472) {
			res = C.int((*[4]uint32)(a2)[3])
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

//export nox_xxx_getQuestMapFile_4D0F60
func nox_xxx_getQuestMapFile_4D0F60() *C.char {
	// A quest map (of 32 bytes, at 1525132) at random, among the ones played less (at 24) and not
	// recently (at 28), but the last one (of the index at 0x587000+191880).
	type questMapEntry struct {
		ID    uint32
		Name  [20]C.char
		Count uint32
		Last  uint32
	}
	n := int32(C.dword_5d4594_1548476)
	entries := (*[1 << 16]questMapEntry)(memmap.PtrOff(0x5D4594, 1525132))
	entry := func(i int32) unsafe.Pointer {
		return unsafe.Pointer(&entries[i])
	}
	name := func(i int) *C.char {
		return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(int32(1525136)+32*int32(i))))
	}
	if n == 0 {
		return nil
	}
	if n == 1 {
		return name(0)
	}
	random := func(max int32) int {
		return nox_common_randomInt_415FA0(0, int(max))
	}
	if n <= 0 {
		return name(random(int32(uint32(n) - 1)))
	}
	most := uint32(0)
	for i := int32(0); i < n; i++ {
		if v := (*[7]uint32)(entry(i))[6]; v > most {
			most = v
		}
	}
	if most == 0 {
		return name(random(n - 1))
	}
	same := true
	for k := int32(0); k < n; k++ {
		for m := int32(1); m < n; m++ {
			if (*[7]uint32)(entry(k))[6] != (*[7]uint32)(entry(m))[6] {
				same = false
			}
		}
	}
	if same {
		most++
	}
	last := memmap.Uint32(0x587000, 191880)
	ok := func(i int32) bool {
		e := entry(i)
		lastMap := memmap.Uint32(0x5D4594, uintptr(int32(1525132)+int32(32*last)))
		return (*[8]uint32)(e)[6] < most && uint32(i) != last && *(*uint32)(e) != lastMap &&
			uint32(C.dword_5d4594_1548480)-(*[8]uint32)(e)[7] > 4
	}
	cnt := int32(0)
	for i := int32(0); i < n; i++ {
		if ok(i) {
			cnt++
		}
	}
	k := random(cnt - 1)
	j := 0
	for i := int32(0); ; {
		if ok(i) {
			if j == k {
				return name(int(i))
			}
			j++
		}
		i++
		if i >= n {
			return name(k)
		}
	}
}

func summonSlots() *[4]summonSlotRec { return memmap.PtrT[[4]summonSlotRec](0x5D4594, 1321052) }
