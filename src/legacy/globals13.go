package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that allocate and free (with the C heap) mapgen buffers and rooms, the tile grid, tile
// images, monster definitions, and lists of maps and walls, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

func sub_4896E0() int32 {
	if dword_5d4594_1193360 != 0 {
		alloc.FreePinned(intPtr(int32(dword_5d4594_1193360)))
	}
	return 1
}

func nox_xxx_tileAlloc_410F60_init() int32 {
	n := uintptr(uint32(ptr_5D4594_2650668_cap))
	ptr_5D4594_2650668 = (**obj_5D4594_2650668_t)(alloc.AllocPinned(n, unsafe.Sizeof(uintptr(0))))
	if ptr_5D4594_2650668 == nil {
		return 0
	}
	rows := unsafe.Slice(ptr_5D4594_2650668, int(ptr_5D4594_2650668_cap))
	for i := range rows {
		rows[i] = (*obj_5D4594_2650668_t)(alloc.AllocPinned(n, sizeof_obj_5D4594_2650668_t))
		if rows[i] == nil {
			return 0
		}
	}
	return 1
}

func nox_xxx_tileFree_410FC0_free() {
	rows := unsafe.Slice(ptr_5D4594_2650668, int(ptr_5D4594_2650668_cap))
	for _, row := range rows {
		if row != nil {
			alloc.FreePinned(unsafe.Pointer(row))
		}
	}
}

func nox_free_tile_defs() int32 {
	for i := uint32(0); i < uint32(nox_tile_def_cnt); i++ {
		it := &nox_tile_defs_arr[i]
		if it.data_32 != nil {
			alloc.FreePinned(unsafe.Pointer(it.data_32))
			it.data_32 = nil
		}
	}
	return 1
}

func nox_xxx_monsterListFree_5174F0() *uint32 {
	p := (*nox_monsterDef_t)(nox_monsterBin_head_2386924)
	if p != nil {
		for p != nil {
			next := p.next
			alloc.FreePinned(unsafe.Pointer(p))
			p = next
		}
		nox_monsterBin_head_2386924 = nil
	}
	return (*uint32)(unsafe.Pointer(p))
}

// freeListItems removes and frees the items of the list.
func freeListItems(list *nox_list_item_t) {
	for it := nox_common_list_getFirstSafe_425890(list); it != nil; {
		next := nox_common_list_getNextSafe_4258A0(it)
		nox_common_list_remove_425920(unsafe.Pointer(it))
		alloc.FreePinned(unsafe.Pointer(it))
		it = next
	}
}

func nox_common_maplist_free_4D0970() {
	freeListItems(&nox_common_maplist)
}

func sub_509CB0() {
	if dword_5d4594_1599688 == 0 {
		return
	}
	freeListItems((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676)))
}
