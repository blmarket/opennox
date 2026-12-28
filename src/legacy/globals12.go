package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that allocate and free (with the C heap) buffers, lists of polygon points, wall
// secrets, journal quests, walls and units, and images of edges, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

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

func sub_488BA0() int32 {
	if dword_5d4594_1193348 != 0 {
		alloc.FreePinned(intPtr(int32(dword_5d4594_1193348)))
	}
	dword_5d4594_1193348 = 0
	return 1
}

func sub_488B60() int32 {
	dword_5d4594_1193348 = uint32(uintptr(unsafe.Pointer(nativeAlloc[uint32]())))
	return 1
}

func sub_446490(a1 int32) {
	res := dword_5d4594_826036
	if res != nil {
		alloc.FreePinned(res)
	}
	dword_5d4594_826036 = nil
	*memmap.PtrUint32(0x5D4594, 826040+4*uintptr(uint32(a1))) = 0
}

func sub_410730() *nox_wall_secret_t {
	p := (*nox_wall_secret_t)(dword_5d4594_251560)
	for p != nil {
		next := p.next
		alloc.FreePinned(unsafe.Pointer(p))
		p = next
	}
	dword_5d4594_251560 = nil
	return p
}

func sub_4107A0(lpMem unsafe.Pointer) int32 {
	res := (*int32)(dword_5d4594_251560)
	if res == nil {
		return 0
	}
	var prev *int32
	for unsafe.Pointer(res) != lpMem {
		prev = res
		res = (*int32)(intPtr(nox_xxx_wallSecretNext_410790(res)))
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

func sub_500790(lpMem unsafe.Pointer) {
	q := (*nox_journalQuest_t)(lpMem)
	if q.prev != nil {
		q.prev.next = q.next
	}
	if q.next != nil {
		q.next.prev = q.prev
	}
	if lpMem == intPtr(int32(dword_5d4594_1570272)) {
		dword_5d4594_1570272 = uint32(uintptr(unsafe.Pointer(q.next)))
	}
	alloc.FreePinned(lpMem)
}

// journalQuestSet sets the value of the quest a1 (of the type typ when it adds it).
func journalQuestSet(a1 *int8, a2 int32, typ uint32) *int8 {
	if res := nox_xxx_scriptGetJournal_5005E0(a1); res != nil {
		(*nox_journalQuest_t)(unsafe.Pointer(res)).value = uint32(a2)
		return res
	}
	q := nativeAlloc[nox_journalQuest_t]()
	if q == nil {
		return nil
	}
	cStrcpy(&q.name[0], (*int8)(memmap.PtrOff(0x5D4594, 1570140)))
	q._type = typ
	q.value = uint32(a2)
	q.prev = nil
	head := (*nox_journalQuest_t)(intPtr(int32(dword_5d4594_1570272)))
	q.next = head
	if head != nil {
		head.prev = q
	}
	dword_5d4594_1570272 = uint32(uintptr(unsafe.Pointer(q)))
	return (*int8)(unsafe.Pointer(head))
}

func nox_xxx_journalQuestSet_500540(a1 *int8, a2 int32) *int8 {
	return journalQuestSet(a1, a2, 0)
}

func nox_xxx_journalQuestSetBool_5006B0(a1 *int8, a2 int32) *int8 {
	return journalQuestSet(a1, a2, 1)
}

func sub_485F30() int32 {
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
