package legacy

/*
#include <stdlib.h>
#include "defs.h"
extern nox_list_item_t nox_gui_wol_servers_list;
extern uint32_t dword_5d4594_1045684;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the frees of the audio sample caches, of the item sets of the map generation and of
// the tables of the images of the draws of things, and of the frees of the lists of the servers of
// WOL and of the options and the players of the options of the server, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export nox_xxx_mapGenFreeStr_51F1F0
func nox_xxx_mapGenFreeStr_51F1F0(lpMem *C.nox_mapgen_itemSet_t) {
	// Frees the item set: its lists of non-zero counts, and itself.
	for i := 0; i < 4; i++ {
		if lpMem.list_cnt[i] != 0 {
			C.free(unsafe.Pointer(lpMem.lists[i]))
		}
	}
	C.free(unsafe.Pointer(lpMem))
}

//export nox_xxx_draw_44C780
func nox_xxx_draw_44C780(a1 C.int) unsafe.Pointer {
	// Frees the images (if any) of the table at a1: its pointers at 0 to 12 and at 20 to 32 (not
	// at 16). Its result is the last one (at 32, freed).
	type drawImageTable struct {
		Head [4]unsafe.Pointer
		_    unsafe.Pointer
		Tail [4]unsafe.Pointer
	}
	t := (*drawImageTable)(intPtr(a1))
	var result unsafe.Pointer
	for _, p := range t.Head {
		result = p
		if result != nil {
			C.free(result)
		}
	}
	for _, p := range t.Tail {
		result = p
		if result != nil {
			C.free(result)
		}
	}
	return result
}

//export sub_4BD3C0
func sub_4BD3C0(lpMem *C.nox_audio_sample_cache_t) {
	// Frees the cache: its sample entries (of its list, to the free lists of their caches), its
	// free lists (at 4 and 8, if any), and itself.
	list := (*C.nox_list_item_t)(unsafe.Pointer(&lpMem.list))
	for i := nox_common_list_getNext_425940(list); i != nil; i = nox_common_list_getNext_425940(list) {
		sub_4BD690(C.int(uintptr(unsafe.Pointer(i))))
	}
	if lpMem.field_4 != nil {
		sub_4BD2D0(lpMem.field_4)
	}
	if lpMem.field_8 != nil {
		sub_4BD2D0(lpMem.field_8)
	}
	C.free(unsafe.Pointer(lpMem))
}

//export sub_49FFA0
func sub_49FFA0(a1 C.int) *C.int {
	// Frees the servers of WOL (of their list, cleared first if the flag at 1305808 is not set; the
	// flag is set after), after the destroys of their windows (at 28) for a1. Its result is the
	// first one (freed), if any.
	list := &C.nox_gui_wol_servers_list
	if memmap.Uint32(0x5D4594, 1305808) == 0 {
		nox_common_list_clear_425760(list)
	}
	result := unsafe.Pointer(nox_common_list_getFirstSafe_425890(list))
	for v2 := result; v2 != nil; {
		v3 := listNext(v2)
		nox_common_list_remove_425920(v2)
		if a1 != 0 {
			type wolServerEntry struct {
				_   [28]byte
				Win uint32
			}
			nox_xxx_windowDestroyMB_46C4E0(winAt(C.uint32_t((*wolServerEntry)(v2).Win)))
		}
		C.free(v2)
		v2 = v3
	}
	*memmap.PtrUint32(0x5D4594, 1305808) = 1
	return (*C.int)(result)
}

//export sub_456D60
func sub_456D60(a1 C.int) *C.int {
	// Frees the options and the players of the options of the server (of the lists at 1045652 and
	// 1045668), after the destroy of their window (at 1045684, reset after) for a1. Its result is
	// the first player (freed), if any.
	if a1 != 0 && C.dword_5d4594_1045684 != 0 {
		nox_xxx_windowDestroyMB_46C4E0(winAt(C.dword_5d4594_1045684))
	}
	freeListItems((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045652)))
	result := freeListItems((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668)))
	C.dword_5d4594_1045684 = 0
	return (*C.int)(unsafe.Pointer(result))
}
