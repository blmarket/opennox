package legacy

/*
#include <stdlib.h>
#include "GAME4_2.h"
*/
import "C"
import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_mapgen_521C60
func nox_xxx_mapgen_521C60(theme C.int, rules *C.nox_mapgen_foreach_t) C.int {
	for obj := sub_504980(); obj != 0; obj = sub_5049C0(obj) {
		for rule := rules; rule != nil; rule = rule.next {
			if C.uint32_t(AsObjectP(intPtr(obj)).TypeInd) == rule.type_id {
				nox_xxx_mapgen_521FE0(theme, obj, rule.contains)
				break
			}
		}
	}
	return 0
}

//export sub_521CB0
func sub_521CB0(theme C.int, r *C.nox_mapgen_room_t, item *C.nox_mapgen_decorItem_t, index C.int) C.int {
	obj := nativeAlloc[C.nox_mapgen_roomObj_t]()
	if obj == nil || !mapGenFitPrefab(r, obj, index) {
		C.free(unsafe.Pointer(obj))
		return 0
	}
	pos := obj.min
	sub_502D70(index)
	nox_xxx_mapgen_521C60(theme, item.foreach)
	sub_503B30(&pos)
	obj.next = r.objs
	r.objs = obj
	return 1
}

func mapGenFitPrefab(r *C.nox_mapgen_room_t, obj *C.nox_mapgen_roomObj_t, index C.int) bool {
	w, h := C.float(sub_502E70(index)), C.float(sub_502EA0(index))
	dx := r.width - C.int(float64(w)*0.030743772)
	dy := r.height - C.int(float64(h)*0.030743772)
	if dx < 0 || dy < 0 {
		return false
	}
	flags := sub_526AA0(index).flags
	// Even fixed positions consume both random draws.
	offset := func(origin C.float, n C.int) C.float { return C.float(float64(origin) + float64(n)*mapGenCellSize) }
	x := offset(r.rect.field_0, nox_xxx_mapGenRandFunc_526AC0(0, dx))
	y := offset(r.rect.field_4, nox_xxx_mapGenRandFunc_526AC0(0, dy))
	if flags&1 != 0 {
		y = r.rect.field_4
	} else if flags&2 != 0 {
		y = r.rect.field_C - h
	}
	if flags&4 != 0 {
		x = r.rect.field_8 - w
	} else if flags&8 != 0 {
		x = r.rect.field_0
	}
	if flags&16 != 0 {
		x, y = offset(r.rect.field_0, dx/2), offset(r.rect.field_4, dy/2)
	}
	obj.kind, obj.prefab_ind = 1, index
	obj.min.field_0, obj.min.field_4 = x, y
	obj.max.field_0, obj.max.field_4 = x+w, y+h
	return sub_521EB0(r, obj) != 0 && sub_521F10(r, obj) == 0
}

//export nox_xxx_mapgen_521FE0
func nox_xxx_mapgen_521FE0(theme, owner C.int, list *C.nox_mapgen_contains_t) {
	if list == nil {
		return
	}
	roll := nox_xxx_mapGenRandFunc_526AC0(1, 100)
	for ; list != nil; list = list.next {
		roll -= list.chance
		if roll > 0 {
			continue
		}
		var obj *C.uint32_t
		for i := C.int(0); i < list.cnt; i++ {
			entry := &list.entries[i]
			name := &entry.name[0]
			switch entry.kind {
			case 0:
				obj = (*C.uint32_t)(unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(name)))
			case 3, 4:
				obj = mapGenThemeItem(theme, entry.kind, name)
			case 5:
				obj = nox_xxx_mapGenMakeSpellbook_5220E0(theme, name)
			}
			if obj != nil {
				sub_522300(owner, obj)
			}
		}
		return
	}
}

//export nox_xxx_mapGenMakeEnchantedItem_5221A0
func nox_xxx_mapGenMakeEnchantedItem_5221A0(name *C.char, set *C.nox_mapgen_itemSet_t, count C.int) *C.uint32_t {
	if GoString(name) == "*" {
		n := nox_xxx_mapGenRandFunc_526AC0(0, count-1)
		for ; set != nil && n > 0; n-- {
			set = set.next
		}
	} else {
		for set != nil && C.nox_strcmpi(&set.name[0], name) != 0 {
			set = set.next
		}
	}
	if set != nil {
		name = &set.obj_type[0]
	}
	obj := nox_xxx_newObjectByTypeID_4E3810(name)
	if obj != nil && set != nil {
		var attrs [5]C.int
		for i, n := range set.list_cnt {
			if n == 0 || uint32(nox_xxx_mapGenRandFunc_526AC0(1, 100)) > memmap.Uint32(0x587000, 254688+4*uintptr(i)) {
				continue
			}
			j := nox_xxx_mapGenRandFunc_526AC0(0, n-1)
			mods := unsafe.Slice((*mapGenModName)(unsafe.Pointer(set.lists[i])), int(n))
			mod := (*C.char)(unsafe.Pointer(&mods[j].name[0]))
			if !strings.EqualFold(GoString(mod), "none") {
				id := nox_xxx_modifGetIdByName_413290(mod)
				attrs[i] = C.int(uintptr(nox_xxx_modifGetDescById_413330(id)))
			}
		}
		// Secondary enchantments require a primary enchantment.
		if attrs[2] == 0 {
			attrs[3] = 0
		}
		nox_xxx_modifSetItemAttrs_4E4990(obj, &attrs[0])
	}
	return (*C.uint32_t)(unsafe.Pointer(obj))
}

func mapGenThemeItem(theme C.int, kind C.uint32_t, name *C.char) *C.uint32_t {
	set := &(*themeSettings)(intPtr(theme)).ItemSets[kind-3]
	sets := (*C.nox_mapgen_itemSet_t)(u32Ptr(set.Head))
	return nox_xxx_mapGenMakeEnchantedItem_5221A0(name, sets, C.int(set.Count))
}
