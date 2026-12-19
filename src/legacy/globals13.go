package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern uint32_t dword_5d4594_2487556;
extern uint32_t dword_5d4594_2487672;
extern uint32_t dword_5d4594_1193360;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern int ptr_5D4594_2650668_cap;
extern uint32_t dword_5d4594_2487532;
extern uint32_t dword_5d4594_2487540;
extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern void* nox_monsterBin_head_2386924;
extern nox_list_item_t nox_common_maplist;
extern uint32_t dword_5d4594_2487560;
extern uint32_t dword_5d4594_1599688;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that allocate and free (with the C heap) mapgen buffers and rooms, the tile grid, tile
// images, monster definitions, and lists of maps and walls, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export nox_xxx_mapgenAllocBuffer_5213E0
func nox_xxx_mapgenAllocBuffer_5213E0() C.int {
	C.dword_5d4594_2487556 = C.uint32_t(uintptr(unsafe.Pointer(nativeAlloc[[8192]byte]())))
	return C.int(bool2int(C.dword_5d4594_2487556 != 0))
}

//export nox_xxx_mapgenFreeBuffer_521400
func nox_xxx_mapgenFreeBuffer_521400() {
	C.free(intPtr(C.int(C.dword_5d4594_2487556)))
}

//export sub_526A90
func sub_526A90() {
	C.free(intPtr(C.int(C.dword_5d4594_2487672)))
}

//export sub_4896E0
func sub_4896E0() C.int {
	if C.dword_5d4594_1193360 != 0 {
		C.free(intPtr(C.int(C.dword_5d4594_1193360)))
	}
	return 1
}

//export sub_520F80
func sub_520F80() {
	// Frees the rows (of dword_5d4594_2487540) of the mapgen grid, and the grid.
	grid := intPtr(C.int(C.dword_5d4594_2487532))
	for i := 0; i < int(int32(C.dword_5d4594_2487540)); i++ {
		C.free(unsafe.Slice((*unsafe.Pointer)(grid), int32(C.dword_5d4594_2487540))[i])
	}
	C.free(grid)
}

//export nox_xxx_tileAlloc_410F60_init
func nox_xxx_tileAlloc_410F60_init() C.int {
	n := C.size_t(C.ptr_5D4594_2650668_cap)
	C.ptr_5D4594_2650668 = (**C.obj_5D4594_2650668_t)(C.calloc(n, C.size_t(unsafe.Sizeof(uintptr(0)))))
	if C.ptr_5D4594_2650668 == nil {
		return 0
	}
	rows := unsafe.Slice(C.ptr_5D4594_2650668, int(C.ptr_5D4594_2650668_cap))
	for i := range rows {
		rows[i] = (*C.obj_5D4594_2650668_t)(C.calloc(n, C.sizeof_obj_5D4594_2650668_t))
		if rows[i] == nil {
			return 0
		}
	}
	return 1
}

//export nox_xxx_tileFree_410FC0_free
func nox_xxx_tileFree_410FC0_free() {
	rows := unsafe.Slice(C.ptr_5D4594_2650668, int(C.ptr_5D4594_2650668_cap))
	for _, row := range rows {
		if row != nil {
			C.free(unsafe.Pointer(row))
		}
	}
}

//export nox_free_tile_defs
func nox_free_tile_defs() C.int {
	for i := uint32(0); i < uint32(C.nox_tile_def_cnt); i++ {
		it := &C.nox_tile_defs_arr[i]
		if it.data_32 != nil {
			C.free(unsafe.Pointer(it.data_32))
			it.data_32 = nil
		}
	}
	return 1
}

//export nox_xxx_monsterListFree_5174F0
func nox_xxx_monsterListFree_5174F0() *C.uint32_t {
	p := (*C.nox_monsterDef_t)(C.nox_monsterBin_head_2386924)
	if p != nil {
		for p != nil {
			next := p.next
			C.free(unsafe.Pointer(p))
			p = next
		}
		C.nox_monsterBin_head_2386924 = nil
	}
	return (*C.uint32_t)(unsafe.Pointer(p))
}

//export sub_521A10
func sub_521A10(lpMem *C.nox_mapgen_room_t) {
	for o := lpMem.objs; o != nil; {
		next := o.next
		C.free(unsafe.Pointer(o))
		o = next
	}
	C.free(unsafe.Pointer(lpMem))
}

//export nox_xxx_mapGenFreeTopRoom_521A40
func nox_xxx_mapGenFreeTopRoom_521A40() *C.uint32_t {
	p := (*C.nox_mapgen_room_t)(intPtr(C.int(C.dword_5d4594_2487560)))
	for p != nil {
		next := p.next
		sub_521A10(p)
		p = next
	}
	C.dword_5d4594_2487560 = 0
	return (*C.uint32_t)(unsafe.Pointer(p))
}

// freeListItems removes and frees the items of the list.
func freeListItems(list *C.nox_list_item_t) *C.nox_list_item_t {
	first := nox_common_list_getFirstSafe_425890(list)
	for it := first; it != nil; {
		next := nox_common_list_getNextSafe_4258A0(it)
		nox_common_list_remove_425920(unsafe.Pointer(it))
		C.free(unsafe.Pointer(it))
		it = next
	}
	return first
}

//export nox_common_maplist_free_4D0970
func nox_common_maplist_free_4D0970() {
	freeListItems(&C.nox_common_maplist)
}

//export sub_509CB0
func sub_509CB0() *C.int {
	if C.dword_5d4594_1599688 == 0 {
		return nil
	}
	return (*C.int)(unsafe.Pointer(freeListItems((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1599676)))))
}
