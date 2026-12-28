package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
extern obj_5D4594_754088_t* ptr_5D4594_754088;
extern obj_5D4594_754088_t* ptr_5D4594_754092;
extern uint32_t dword_5d4594_1193348;
extern uint32_t dword_5d4594_1599616;
extern void* dword_5d4594_826036;
extern uint32_t dword_5d4594_588068;
extern uint32_t nox_xxx_polygonNextAngle_587000_60356;
extern uint32_t nox_xxx_polygonNextIdx_587000_60352;
extern void* dword_5d4594_251560;
extern uint32_t dword_5d4594_1570272;
extern void* dword_5d4594_1599532;
extern void* dword_5d4594_1599540;
extern uint32_t dword_5d4594_251572;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that allocate and free (with the C heap) buffers, lists of polygon points, wall
// secrets, journal quests, walls and units, and images of edges, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_42EDC0
func sub_42EDC0() {
	if ptr_5D4594_754088 != nil {
		alloc.FreePinned(unsafe.Pointer(ptr_5D4594_754088))
		ptr_5D4594_754088 = nil
	}
	if ptr_5D4594_754092 != nil {
		alloc.FreePinned(unsafe.Pointer(ptr_5D4594_754092))
		ptr_5D4594_754092 = nil
	}
}

//export sub_488BA0
func sub_488BA0() C.int {
	if dword_5d4594_1193348 != 0 {
		alloc.FreePinned(intPtr(C.int(dword_5d4594_1193348)))
	}
	dword_5d4594_1193348 = 0
	return 1
}

//export sub_488B60
func sub_488B60() C.int {
	dword_5d4594_1193348 = C.uint32_t(uintptr(unsafe.Pointer(nativeAlloc[uint32]())))
	return 1
}

//export sub_446490
func sub_446490(a1 C.int) {
	res := dword_5d4594_826036
	if res != nil {
		alloc.FreePinned(res)
	}
	dword_5d4594_826036 = nil
	*memmap.PtrUint32(0x5D4594, 826040+4*uintptr(uint32(a1))) = 0
}

//export sub_410730
func sub_410730() *C.nox_wall_secret_t {
	p := (*C.nox_wall_secret_t)(dword_5d4594_251560)
	for p != nil {
		next := p.next
		alloc.FreePinned(unsafe.Pointer(p))
		p = next
	}
	dword_5d4594_251560 = nil
	return p
}

//export sub_4107A0
func sub_4107A0(lpMem unsafe.Pointer) C.int {
	res := (*C.int)(dword_5d4594_251560)
	if res == nil {
		return 0
	}
	var prev *C.int
	for unsafe.Pointer(res) != lpMem {
		prev = res
		res = (*C.int)(intPtr(nox_xxx_wallSecretNext_410790(res)))
		if res == nil {
			return 0
		}
	}
	if unsafe.Pointer(res) == dword_5d4594_251560 {
		dword_5d4594_251560 = intPtr(nox_xxx_wallSecretNext_410790(res))
	} else {
		*prev = nox_xxx_wallSecretNext_410790(res)
	}
	alloc.FreePinned(lpMem)
	return 1
}

//export sub_500790
func sub_500790(lpMem unsafe.Pointer) {
	q := (*C.nox_journalQuest_t)(lpMem)
	if q.prev != nil {
		q.prev.next = q.next
	}
	if q.next != nil {
		q.next.prev = q.prev
	}
	if lpMem == intPtr(C.int(dword_5d4594_1570272)) {
		dword_5d4594_1570272 = C.uint32_t(uintptr(unsafe.Pointer(q.next)))
	}
	alloc.FreePinned(lpMem)
}

// journalQuestSet sets the value of the quest a1 (of the type typ when it adds it).
func journalQuestSet(a1 *C.char, a2 C.int, typ C.uint32_t) *C.char {
	if res := nox_xxx_scriptGetJournal_5005E0(a1); res != nil {
		(*C.nox_journalQuest_t)(unsafe.Pointer(res)).value = C.uint32_t(a2)
		return res
	}
	q := nativeAlloc[C.nox_journalQuest_t]()
	if q == nil {
		return nil
	}
	C.strcpy(&q.name[0], (*C.char)(memmap.PtrOff(0x5D4594, 1570140)))
	q._type = typ
	q.value = C.uint32_t(a2)
	q.prev = nil
	head := (*C.nox_journalQuest_t)(intPtr(C.int(dword_5d4594_1570272)))
	q.next = head
	if head != nil {
		head.prev = q
	}
	dword_5d4594_1570272 = C.uint32_t(uintptr(unsafe.Pointer(q)))
	return (*C.char)(unsafe.Pointer(head))
}

//export nox_xxx_journalQuestSet_500540
func nox_xxx_journalQuestSet_500540(a1 *C.char, a2 C.int) *C.char {
	return journalQuestSet(a1, a2, 0)
}

//export nox_xxx_journalQuestSetBool_5006B0
func nox_xxx_journalQuestSetBool_5006B0(a1 *C.char, a2 C.int) *C.char {
	return journalQuestSet(a1, a2, 1)
}

//export sub_485F30
func sub_485F30() C.int {
	// Frees the images (at 32) of the edges (of 60 bytes, at 0x85B3FC+28644).
	for i := 0; i < int(int32(dword_5d4594_251572)); i++ {
		e := &tileEdges()[i]
		if e.Images != nil {
			alloc.FreePinned(unsafe.Pointer(e.Images))
			e.Images = nil
		}
	}
	return 1
}
