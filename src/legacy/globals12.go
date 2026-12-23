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
)

// Functions that allocate and free (with the C heap) buffers, lists of polygon points, wall
// secrets, journal quests, walls and units, and images of edges, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_42EDC0
func sub_42EDC0() {
	if C.ptr_5D4594_754088 != nil {
		C.free(unsafe.Pointer(C.ptr_5D4594_754088))
		C.ptr_5D4594_754088 = nil
	}
	if C.ptr_5D4594_754092 != nil {
		C.free(unsafe.Pointer(C.ptr_5D4594_754092))
		C.ptr_5D4594_754092 = nil
	}
}

//export sub_488BA0
func sub_488BA0() C.int {
	if C.dword_5d4594_1193348 != 0 {
		C.free(intPtr(C.int(C.dword_5d4594_1193348)))
	}
	C.dword_5d4594_1193348 = 0
	return 1
}

//export sub_488B60
func sub_488B60() C.int {
	C.dword_5d4594_1193348 = C.uint32_t(uintptr(unsafe.Pointer(nativeAlloc[uint32]())))
	return 1
}

//export sub_505060
func sub_505060() unsafe.Pointer {
	res := intPtr(C.int(C.dword_5d4594_1599616))
	if res != nil {
		C.free(res)
		C.dword_5d4594_1599616 = 0
	}
	return res
}

//export sub_446490
func sub_446490(a1 C.int) unsafe.Pointer {
	res := C.dword_5d4594_826036
	if res != nil {
		C.free(res)
		res = intPtr(a1)
	}
	C.dword_5d4594_826036 = nil
	*memmap.PtrUint32(0x5D4594, 826040+4*uintptr(uint32(a1))) = 0
	return res
}

//export sub_420C40
func sub_420C40(a1, a2 C.int) *C.nox_polygon_point_remap_t {
	p := nativeAlloc[C.nox_polygon_point_remap_t]()
	if p != nil {
		p.ind = C.uint32_t(a1)
		p.file_ind = C.uint32_t(a2)
		p.next = (*C.nox_polygon_point_remap_t)(intPtr(C.int(C.dword_5d4594_588068)))
		C.dword_5d4594_588068 = C.uint32_t(uintptr(unsafe.Pointer(p)))
	}
	return p
}

//export sub_420C70
func sub_420C70() *C.nox_polygon_point_remap_t {
	p := (*C.nox_polygon_point_remap_t)(intPtr(C.int(C.dword_5d4594_588068)))
	for p != nil {
		next := p.next
		C.free(unsafe.Pointer(p))
		p = next
	}
	C.dword_5d4594_588068 = 0
	return p
}

//export nox_xxx_polygonSetAngle_420D40
func nox_xxx_polygonSetAngle_420D40(a1, a2 C.int, a3 C.uint, a4 C.int) *C.uint {
	if a4 != 0 {
		sub_420C40(C.int(a3), a4)
	}
	p := memmap.PtrUint32(0x5D4594, 535844+16*uintptr(a3))
	*p = uint32(a3)
	if uint32(a3) >= uint32(C.nox_xxx_polygonNextAngle_587000_60356) {
		C.nox_xxx_polygonNextAngle_587000_60356 = C.uint32_t(a3 + 1)
	}
	*memmap.PtrUint32(0x5D4594, 535848+16*uintptr(a3)) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 535852+16*uintptr(a3)) = uint32(a2)
	*memmap.PtrUint32(0x5D4594, 535856+16*uintptr(a3)) = 1
	return (*C.uint)(unsafe.Pointer(p))
}

//export sub_421430
func sub_421430() unsafe.Pointer {
	// Resets the 255 polygons (of 140 bytes), and frees their two buffers if they are owned.
	type mapPolygonRaw12 struct {
		Scripts   uint32
		_         [76]byte
		ID        uint32
		Active    uint32
		_         [20]byte
		Indices   uint32
		_         [4]byte
		EnterFunc uint32
		_         [4]byte
		ExitFunc  uint32
		Count     uint16
		_         [10]byte
	}
	var res unsafe.Pointer
	owned := memmap.Uint32(0x5D4594, 588076) != 0
	polys := memmap.PtrT[[255]mapPolygonRaw12](0x5D4594, 552368)
	for i := range polys {
		p := &polys[i]
		if p.Scripts != 0 {
			if owned {
				C.free(intPtr(C.int(p.Scripts)))
			}
			p.Scripts = 0
		}
		res = intPtr(C.int(p.Indices))
		if res != nil {
			if owned {
				C.free(res)
			}
			p.Indices = 0
		}
		p.Count = 0
		p.ID = 0
		p.EnterFunc = 0xFFFFFFFF
		p.ExitFunc = 0xFFFFFFFF
		p.Active = 0
	}
	C.nox_xxx_polygonNextIdx_587000_60352 = 1
	return res
}

//export sub_410730
func sub_410730() *C.nox_wall_secret_t {
	p := (*C.nox_wall_secret_t)(C.dword_5d4594_251560)
	for p != nil {
		next := p.next
		C.free(unsafe.Pointer(p))
		p = next
	}
	C.dword_5d4594_251560 = nil
	return p
}

//export sub_4107A0
func sub_4107A0(lpMem unsafe.Pointer) *C.int {
	res := (*C.int)(C.dword_5d4594_251560)
	if res == nil {
		return nil
	}
	var prev *C.int
	for unsafe.Pointer(res) != lpMem {
		prev = res
		res = (*C.int)(intPtr(nox_xxx_wallSecretNext_410790(res)))
		if res == nil {
			return nil
		}
	}
	if unsafe.Pointer(res) == C.dword_5d4594_251560 {
		C.dword_5d4594_251560 = intPtr(nox_xxx_wallSecretNext_410790(res))
	} else {
		*prev = nox_xxx_wallSecretNext_410790(res)
	}
	C.free(lpMem)
	return res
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
	if lpMem == intPtr(C.int(C.dword_5d4594_1570272)) {
		C.dword_5d4594_1570272 = C.uint32_t(uintptr(unsafe.Pointer(q.next)))
	}
	C.free(lpMem)
}

//export sub_504290
func sub_504290(a1, a2 C.char) *C.uint32_t {
	p := nativeAlloc[C.nox_dblLinkedList]()
	if p == nil {
		return nil
	}
	p.prev = nil
	p.next = C.dword_5d4594_1599532
	if C.dword_5d4594_1599532 != nil {
		(*C.nox_dblLinkedList)(C.dword_5d4594_1599532).prev = unsafe.Pointer(p)
	}
	C.dword_5d4594_1599532 = unsafe.Pointer(p)
	w := nativeAlloc[C.nox_wall_t]()
	p.value = unsafe.Pointer(w)
	w.x = C.uint8_t(a1)
	w.y = C.uint8_t(a2)
	return (*C.uint32_t)(unsafe.Pointer(p))
}

//export nox_xxx_unitAddToList_5048A0
func nox_xxx_unitAddToList_5048A0(a1 C.int) *C.uint32_t {
	p := nativeAlloc[C.nox_dblLinkedList]()
	if p == nil {
		return nil
	}
	p.prev = nil
	p.value = intPtr(a1)
	p.next = C.dword_5d4594_1599540
	if C.dword_5d4594_1599540 != nil {
		(*C.nox_dblLinkedList)(C.dword_5d4594_1599540).prev = unsafe.Pointer(p)
	}
	C.dword_5d4594_1599540 = unsafe.Pointer(p)
	obj := (*C.nox_object_t)(p.value)
	obj.object_prev = nil
	if next := (*C.nox_dblLinkedList)(p.next); next != nil {
		obj.object_next = (*C.nox_object_t)(next.value)
		(*C.nox_object_t)(next.value).object_prev = obj
	} else {
		obj.object_next = nil
	}
	return (*C.uint32_t)(unsafe.Pointer(p))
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
	head := (*C.nox_journalQuest_t)(intPtr(C.int(C.dword_5d4594_1570272)))
	q.next = head
	if head != nil {
		head.prev = q
	}
	C.dword_5d4594_1570272 = C.uint32_t(uintptr(unsafe.Pointer(q)))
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
	for i := 0; i < int(int32(C.dword_5d4594_251572)); i++ {
		e := &tileEdges()[i]
		if e.Images != nil {
			C.free(unsafe.Pointer(e.Images))
			e.Images = nil
		}
	}
	return 1
}
