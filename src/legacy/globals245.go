package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
extern uint32_t dword_5d4594_1045424;
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_5d4594_1045436;
*/
import "C"
import "unsafe"

// Functions of the frees of the sounds (of their stops, of their sample cache and of their free
// list), of the news of the audio sample caches, and of the frees of the tables of the images of
// the records of the drawables, ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export sub_451970
func sub_451970() {
	// Frees the sounds: stops the sounds of the list (back to their free list), frees the ones of
	// the flag 1 (sub_452230), then the sample cache of the sounds (at 1045424) and their free list
	// (at 1045436), if any (reset after), and clears the flag of the sounds on (at 1045432).
	sub_4521F0()
	sub_452230()
	if dword_5d4594_1045424 != 0 {
		sub_4BD3C0((*C.nox_audio_sample_cache_t)(intPtr(C.int(dword_5d4594_1045424))))
		dword_5d4594_1045424 = 0
	}
	if dword_5d4594_1045436 != 0 {
		sub_4BD2D0(intPtr(C.int(dword_5d4594_1045436)))
		dword_5d4594_1045436 = 0
	}
	dword_5d4594_1045432 = 0
}

//export sub_4BD340
func sub_4BD340(a1, a2, a3, a4 C.int) *C.nox_audio_sample_cache_t {
	// A new (zeroed) sample cache of a1 (at 0) and of the size a4 (at 24), of its free lists of the
	// data chunks of a4+24 bytes (at 4, of a2 divided by them, signed) and of a3 sample entries of
	// 84 bytes (at 8), and of its list (at 12) cleared. Of none (freed) if either of its free lists
	// fails.
	// (As words: the value a1 at 0 is of no pointer.)
	cache := nativeAlloc[C.nox_audio_sample_cache_t]()
	cache.field_0 = intPtr(a1)
	cache.field_24 = C.uint32_t(a4)
	cache.field_4 = unsafe.Pointer(sub_4BD280(a2/(a4+24), a4+24))
	cache.field_8 = unsafe.Pointer(sub_4BD280(a3, 84))
	nox_common_list_clear_425760((*C.nox_list_item_t)(unsafe.Pointer(&cache.list)))
	if cache.field_4 != nil && cache.field_8 != nil {
		return cache
	}
	sub_4BD3C0(cache)
	return nil
}

//export sub_44C7B0
func sub_44C7B0(a1 C.int) unsafe.Pointer {
	// Frees the images of the 55 rows (of 66 words) at 52 of the record a1: of their words 0 to
	// 53, their tables of the images at 4 (nox_xxx_draw_44C780), and themselves, if any. Its
	// result is the last one (of the word 53 of the last row, freed), or none.
	// (Of the words 0, 1 to 26 and 27 to 53 of the rows, in their order: the C code keeps the last
	// one of the words 27 to 53, the last one of all.)
	type drawItem struct {
		_      uint32
		Images drawImageTable
	}
	type row245 struct {
		Items [54]*drawItem // 0..215
		_     [48]byte      // 216..263
	}
	type table245 struct {
		_    [52]byte
		Rows [55]row245
	}
	var result *drawItem
	tbl := (*table245)(intPtr(a1))
	for v2 := range tbl.Rows {
		for i := range tbl.Rows[v2].Items {
			result = tbl.Rows[v2].Items[i]
			if result != nil {
				freeDrawImages(&result.Images)
				C.free(unsafe.Pointer(result))
			}
		}
	}
	return unsafe.Pointer(result)
}
