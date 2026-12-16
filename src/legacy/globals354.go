package legacy

/*
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "GAME4_2.h"
*/
import "C"
import (
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// These nodes outlive the parser and are freed by the legacy map generator.
func mapGenAlloc[T any]() *T {
	var node T
	return (*T)(C.calloc(1, C.size_t(unsafe.Sizeof(node))))
}

// Direct reads into names leave the shared directive buffer untouched.
type themeReader struct {
	file *C.FILE
	word *C.char
}

func newThemeReader(f *C.FILE) themeReader {
	return themeReader{f, (*C.char)(memmap.PtrOff(0x5D4594, 2487264))}
}

func (r themeReader) read() bool {
	return nox_xxx_mapGenReadLine_51E540(r.file, (*C.uint8_t)(unsafe.Pointer(r.word))) != 0
}

func (r themeReader) token() string { return strings.ToUpper(GoString(r.word)) }

func (r themeReader) bounds(lo, hi *C.int) C.int {
	if !r.read() {
		return 0
	}
	*lo = C.atoi(r.word)
	if !r.read() {
		return 0
	}
	if GoString(r.word) == "*" {
		*hi = 999999
	} else {
		*hi = C.atoi(r.word)
	}
	return 1
}

func themeIndex(base uintptr, word string) int {
	for i := 0; ; i++ {
		p := *memmap.PtrPtr(0x587000, base+4*uintptr(i))
		if p == nil {
			return -1
		}
		if strings.EqualFold(GoString((*C.char)(p)), word) {
			return i
		}
	}
}

//export nox_xxx_gen_520380
func nox_xxx_gen_520380(f *C.FILE) *C.nox_mapgen_contains_t {
	r := newThemeReader(f)
	var head *C.nox_mapgen_contains_t
	tail := &head
	remaining, stars := C.int(100), C.int(0)
alternatives:
	for r.read() {
		alt := mapGenAlloc[C.nox_mapgen_contains_t]()
		if alt == nil {
			break
		}
		*tail = alt
		tail = &alt.next
		if GoString(r.word) == "*" {
			alt.chance = -1
			stars++
		} else {
			alt.chance = C.atoi(r.word)
			remaining -= alt.chance
		}
		for r.read() {
			switch r.token() {
			case "OR":
				continue alternatives
			case "END":
				if stars != 0 {
					// Legacy rounding deliberately adds one even for an exact division.
					for p := head; p != nil; p = p.next {
						if p.chance < 0 {
							p.chance = remaining/stars + 1
						}
					}
				}
				return head
			}
			kind := themeIndex(253216, GoString(r.word))
			if kind < 0 {
				break alternatives
			}
			entry := &alt.entries[alt.cnt]
			entry.kind = C.uint32_t(kind)
			if nox_xxx_mapGenReadLine_51E540(f, (*C.uint8_t)(unsafe.Pointer(&entry.name[0]))) == 0 {
				break alternatives
			}
			// Overflow entries overwrite the final slot without increasing the count.
			if alt.cnt < 31 {
				alt.cnt++
			}
		}
		break
	}
	freeThemeContents(head)
	return nil
}

func freeThemeContents(p *C.nox_mapgen_contains_t) {
	for p != nil {
		next := p.next
		C.free(unsafe.Pointer(p))
		p = next
	}
}

//export nox_xxx_gen_5205B0
func nox_xxx_gen_5205B0(f *C.FILE) *C.nox_mapgen_foreach_t {
	r := newThemeReader(f)
	if !r.read() {
		return nil
	}
	id := nox_xxx_getNameId_4E3AA0(r.word)
	if !r.read() || r.token() != "CONTAINS" {
		return nil
	}
	each := mapGenAlloc[C.nox_mapgen_foreach_t]()
	if each == nil {
		return nil
	}
	each.type_id = C.uint32_t(id)
	each.contains = nox_xxx_gen_520380(f)
	if each.contains == nil {
		C.free(unsafe.Pointer(each))
		return nil
	}
	return each
}

//export nox_xxx_genDecorReadDecorSet_51FFA0
func nox_xxx_genDecorReadDecorSet_51FFA0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	r := newThemeReader(f)
	if !r.read() {
		return 0
	}
	lo := C.atoi(r.word)
	if !r.read() {
		return 0
	}
	set := mapGenAlloc[C.nox_mapgen_decorSet_t]()
	if set == nil {
		return 0
	}
	set.min, set.max = lo, C.atoi(r.word)
	if r.decorItems(set) {
		link := &d.decor_sets
		for *link != nil {
			link = &(*link).next
		}
		*link = set
		d.decor_sets_cnt++
		return 1
	}
	// A failed set was never published and owns all its nested nodes.
	for item := set.items; item != nil; {
		next := item.next
		freeThemeContents(item.contains)
		for each := item.foreach; each != nil; {
			following := each.next
			freeThemeContents(each.contains)
			C.free(unsafe.Pointer(each))
			each = following
		}
		C.free(unsafe.Pointer(item))
		item = next
	}
	C.free(unsafe.Pointer(set))
	return 0
}

func (r themeReader) decorItems(set *C.nox_mapgen_decorSet_t) bool {
	for r.read() {
		item := set.items
		switch r.token() {
		case "END":
			return true
		case "FOREACH":
			if item == nil || item.kind != 1 {
				return false
			}
			each := nox_xxx_gen_5205B0(r.file)
			if each == nil {
				return false
			}
			each.next = item.foreach
			item.foreach = each
		case "CONTAINS":
			if item == nil || item.kind != 0 {
				return false
			}
			freeThemeContents(item.contains)
			item.contains = nox_xxx_gen_520380(r.file)
			if item.contains == nil {
				return false
			}
		default:
			kind := themeIndex(253216, GoString(r.word))
			if kind < 0 {
				return false
			}
			item = mapGenAlloc[C.nox_mapgen_decorItem_t]()
			if item == nil {
				return false
			}
			item.kind = C.uint32_t(kind)
			item.next = set.items
			set.items = item
			set.items_cnt++
			if kind == 2 || kind > 5 {
				continue
			}
			if !r.read() {
				return false
			}
			copyCStrPtr(unsafe.Pointer(&item.name[0]), unsafe.Pointer(r.word))
			if kind > 1 {
				continue
			}
			if !r.read() {
				return false
			}
			if r.token() == "DENSITY" {
				item.use_density = 1
				if !r.read() {
					return false
				}
				item.density = C.float(C.atof(r.word))
				if r.bounds(&item.min, &item.max) == 0 {
					return false
				}
			} else {
				item.min = C.atoi(r.word)
				if !r.read() {
					return false
				}
				item.max = C.atoi(r.word)
			}
		}
	}
	return false
}

//export nox_xxx_genDecorReadCopy_520660
func nox_xxx_genDecorReadCopy_520660(theme *C.uint32_t, d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	r := newThemeReader(f)
	if !r.read() {
		return 0
	}
	name := GoString(r.word)
	find := func(p *C.nox_mapgen_decor_t) *C.nox_mapgen_decor_t {
		for ; p != nil; p = p.next {
			if GoString(&p.name[0]) == name {
				return p
			}
		}
		return nil
	}
	src := d
	if d.kind <= 2 {
		src = (*C.nox_mapgen_decor_t)(ldPtr(unsafe.Pointer(theme), 88+32*int(d.kind)))
	}
	src = find(src)
	if src == nil {
		src = find((*C.nox_mapgen_decor_t)(ldPtr(unsafe.Pointer(theme), 152)))
	}
	if src == nil {
		return 0
	}
	for w := src.wall_floor; w != nil; w = w.next {
		node := mapGenAlloc[C.nox_mapgen_wallFloor_t]()
		if node == nil {
			return 0
		}
		*node = *w
		node.next = d.wall_floor
		d.wall_floor = node
		d.wall_floor_cnt++
	}
	// COPY appends shallow copies. The source retains ownership of the items.
	link := &d.decor_sets
	for *link != nil {
		link = &(*link).next
	}
	for s := src.decor_sets; s != nil; s = s.next {
		node := mapGenAlloc[C.nox_mapgen_decorSet_t]()
		if node == nil {
			return 0
		}
		*node = *s
		node.field_16 = 1
		node.next = nil
		if d.decor_sets == nil {
			d.decor_sets_cnt = 1
		} else {
			d.decor_sets_cnt++
		}
		*link = node
		link = &node.next
	}
	return 1
}

//export nox_xxx_genDecorReadOccurConstraint_520810
func nox_xxx_genDecorReadOccurConstraint_520810(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	d.occur_constraint = 0
	r := newThemeReader(f)
	if !r.read() {
		return 0
	}
	if r.token() == "NONE" {
		return 1
	}
	// strtok modifies the shared token buffer, including on partial failure.
	sep := [2]C.char{'+'}
	for p := C.strtok(r.word, &sep[0]); p != nil; p = C.strtok(nil, &sep[0]) {
		i := themeIndex(253144, GoString(p))
		if i < 0 {
			return 0
		}
		d.occur_constraint |= 1 << i
	}
	return 1
}

//export nox_xxx_genDecorReadOccurLimit_5208D0
func nox_xxx_genDecorReadOccurLimit_5208D0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	r := newThemeReader(f)
	if !r.read() {
		return 0
	}
	d.occur_limit = C.uint8_t(C.atoi(r.word))
	return 1
}

//export nox_xxx_genDecorReadFrequency_520910
func nox_xxx_genDecorReadFrequency_520910(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	r := newThemeReader(f)
	if !r.read() {
		return 0
	}
	switch r.token() {
	case "COMMON":
		d.frequency = 1000
	case "UNCOMMON":
		d.frequency = 500
	case "RARE":
		d.frequency = 100
	case "VERY_RARE":
		d.frequency = 10
	case "HARDLY_EVER":
		d.frequency = 1
	}
	return 1
}

//export nox_xxx_genDecorReadRoomSizeCon_5209F0
func nox_xxx_genDecorReadRoomSizeCon_5209F0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return newThemeReader(f).bounds(&d.room_size_min, &d.room_size_max)
}

//export nox_xxx_genDecorReadDoor_520A90
func nox_xxx_genDecorReadDoor_520A90(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return nox_xxx_mapGenReadLine_51E540(f, (*C.uint8_t)(unsafe.Pointer(&d.door[0])))
}

//export nox_xxx_genDecorReadDoubleDoor_520AB0
func nox_xxx_genDecorReadDoubleDoor_520AB0(d *C.nox_mapgen_decor_t, f *C.FILE) C.int {
	return nox_xxx_mapGenReadLine_51E540(f, (*C.uint8_t)(unsafe.Pointer(&d.double_door[0])))
}

//export nox_xxx_genReadPrefab_520BF0
func nox_xxx_genReadPrefab_520BF0(theme C.int, f *C.FILE) C.int {
	r := newThemeReader(f)
	var prefab *C.nox_mapgen_prefab_t
	var required C.uint32_t
	for r.read() {
		switch r.token() {
		case "END":
			return 1
		case "MUST_OCCUR":
			required = 1
		case "AREAMAP":
			prefab = sub_520CE0(theme, f)
			if prefab == nil {
				return 0
			}
			if required != 0 {
				prefab.must_occur = 1
				required = 0
			}
		case "FOREACH":
			if prefab == nil {
				return 0
			}
			each := nox_xxx_gen_5205B0(f)
			if each == nil {
				return 0
			}
			each.next = prefab.foreach
			prefab.foreach = each
		}
	}
	return 0
}

//export sub_520CE0
func sub_520CE0(theme C.int, f *C.FILE) *C.nox_mapgen_prefab_t {
	r := newThemeReader(f)
	if !r.read() {
		return nil
	}
	p := mapGenAlloc[C.nox_mapgen_prefab_t]()
	if p == nil {
		return nil
	}
	copyCStrPtr(unsafe.Pointer(&p.name[0]), unsafe.Pointer(r.word))
	dst := intPtr(theme)
	p.next = (*C.nox_mapgen_prefab_t)(ldPtr(dst, 80))
	stU32(dst, 80, uint32(uintptr(unsafe.Pointer(p))))
	stU32(dst, 84, ldU32(dst, 84)+1)
	return p
}
