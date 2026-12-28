package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that free polygons, protections, buffers of fonts and lists of dialogs, allocate
// subtiles and the mapgen grid, and delete journal quests by patterns, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func sub_49FF20() *uint32 {
	if dword_5d4594_1305788 == 0 {
		return nil
	}
	res := sub_421B10()
	dword_5d4594_1305788 = 0
	return res
}

func sub_56F3B0() *uint32 {
	p := (*nox_protection_t)(intPtr(int32(dword_5d4594_2516344)))
	for p != nil {
		next := p.next
		alloc.FreePinned(unsafe.Pointer(p))
		p = next
	}
	dword_5d4594_2516328 = 0
	*memmap.PtrUint16(0x587000, 311204) = 0
	dword_5d4594_2516348 = 0
	dword_5d4594_2516352 = 0
	dword_5d4594_2516344 = 0
	return (*uint32)(unsafe.Pointer(p))
}

func sub_56F510(a1 int32) int32 {
	// Removes the protection of the key a1 (and its key and value from the checksum).
	p := sub_56F590(a1)
	if p == nil {
		return 0
	}
	if p.prev != nil {
		p.prev.next = p.next
	} else {
		dword_5d4594_2516344 = uint32(uintptr(unsafe.Pointer(p.next)))
	}
	if p.next != nil {
		p.next.prev = p.prev
	} else {
		dword_5d4594_2516352 = uint32(uintptr(unsafe.Pointer(p.prev)))
	}
	dword_5d4594_2516328 ^= p.key
	*memmap.PtrUint16(0x587000, 311204)--
	dword_5d4594_2516328 ^= p.value
	alloc.FreePinned(unsafe.Pointer(p))
	return 1
}

func sub_4289D0(a1 *unsafe.Pointer) {
	// Frees the score report columns (at 134 to 144).
	type scoreReportBufs14 struct {
		_    [134 * 4]byte
		Arr  uint32
		Bufs [10]uint32
	}
	f := (*scoreReportBufs14)(unsafe.Pointer(a1))
	if arr := intPtr(int32(f.Arr)); arr != nil {
		for i := uint32(0); i < uint32(dword_5d4594_741332); i++ {
			alloc.FreePinned(unsafe.Slice((*unsafe.Pointer)(arr), uint32(dword_5d4594_741332))[i])
			unsafe.Slice((*uint32)(arr), uint32(dword_5d4594_741332))[i] = 0
		}
		alloc.FreePinned(arr)
		f.Arr = 0
	}
	for _, i := range []int{0, 9, 1, 2, 3, 4, 5, 6, 7, 8} {
		if p := intPtr(int32(f.Bufs[i])); p != nil {
			alloc.FreePinned(p)
			f.Bufs[i] = 0
		}
	}
}

func sub_5009B0(a1 *int8) uint32 {
	// Copies the name of the quest a1 to the buffer at 1570140, with the name of the map (and
	// ':') before it unless it has a ':'.
	buf := memmap.PtrOff(0x5D4594, 1570140)
	if cStrchr(a1, 58) != nil {
		n := cStrlen(a1) + 1
		cMemcpy(buf, unsafe.Pointer(a1), n)
		return uint32(n)
	}
	name := memmap.PtrOff(0x5D4594, 1570008)
	cMemcpy(buf, name, cStrlen((*int8)(name))+1)
	binary.LittleEndian.PutUint16(unsafe.Slice((*byte)(buf), 132)[cStrlen((*int8)(buf)):], memmap.Uint16(0x587000, 217960))
	cStrcat((*int8)(buf), a1)
	return 0
}

func sub_5007E0(a1 *int8) {
	// Deletes the journal quests of the name a1, which may have a '*': "*:*" for all of them, and
	// one at the end, at the start, or after the ':' to match the rest of the name.
	sub_5009B0(a1)
	buf := (*int8)(memmap.PtrOff(0x5D4594, 1570140))
	star := cStrchr(buf, 42)
	if star == nil {
		res := nox_xxx_scriptGetJournal_5005E0(a1)
		if res != nil {
			sub_500790(unsafe.Pointer(res))
		}
		return
	}
	head := func() *nox_journalQuest_t {
		return (*nox_journalQuest_t)(intPtr(int32(dword_5d4594_1570272)))
	}
	v3 := uint32(cStrlen(buf)) + 1
	bufS := unsafe.Slice(buf, int(v3))
	switch {
	case cGoString(buf) == "*:*":
		for q := head(); q != nil; {
			next := q.next
			sub_500790(unsafe.Pointer(q))
			q = next
		}
	case star == &bufS[int(v3)-2]:
		for q := head(); q != nil; {
			next := q.next
			if nox_strnicmp(&q.name[0], buf, int32(v3-2)) == 0 {
				sub_500790(unsafe.Pointer(q))
			}
			q = next
		}
	case star == buf:
		for q := head(); q != nil; {
			next := q.next
			if s := cStrstr(&q.name[0], &bufS[1]); s != nil {
				if v3-2 == uint32(cStrlen(s)) {
					sub_500790(unsafe.Pointer(q))
				}
			}
			q = next
		}
	default:
		colon := cStrchr(buf, 58)
		rest := &unsafe.Slice(colon, 3)[2]
		v13 := uint32(cStrlen(rest)) + 1
		v14 := int(uintptr(unsafe.Pointer(colon)) - uintptr(unsafe.Pointer(buf)))
		for q := head(); q != nil; {
			next := q.next
			if nox_strnicmp(&q.name[0], buf, int32(v14+1)) == 0 {
				if s := cStrstr(&q.name[v14+2], rest); s != nil {
					v16 := uint32(cStrlen(s)) + 1
					if v13-1 == v16-1 {
						sub_500790(unsafe.Pointer(q))
					}
				}
			}
			q = next
		}
	}
}

func sub_41F4B0() int32 {
	// Frees the list (by 20) at dword_5d4594_531648, with their buffers.
	type dialogListNode14 struct {
		Buf  uint32
		_    [16]byte
		Next uint32
	}
	for p := intPtr(int32(dword_5d4594_531648)); p != nil; {
		node := (*dialogListNode14)(p)
		next := intPtr(int32(node.Next))
		if b := intPtr(int32(node.Buf)); b != nil {
			alloc.FreePinned(b)
		}
		alloc.FreePinned(p)
		p = next
	}
	dword_5d4594_531648 = 0
	dword_5d4594_531652 = 0
	dword_5d4594_531656 = 0
	res := sub_41E2F0()
	if res == 7 {
		res = sub_41DA70(sub_41E2F0(), 11)
	}
	return res
}

func sub_41EC30() int32 {
	// Frees the lists (at 28, by 40) of the list (by 36) at dword_5d4594_529316, with their
	// buffers.
	type dialogGroup14 struct {
		_      [24]byte
		Field6 uint32
		Head   uint32
		Tail   uint32
		Next   uint32
	}
	type dialogItem14 struct {
		Buf  uint32
		_    [36]byte
		Next uint32
	}
	dword_5d4594_529332 = 0
	dword_5d4594_529336 = 0
	for p := (*dialogGroup14)(intPtr(int32(dword_5d4594_529316))); p != nil; p = (*dialogGroup14)(intPtr(int32(p.Next))) {
		for it := intPtr(int32(p.Head)); it != nil; {
			item := (*dialogItem14)(it)
			next := intPtr(int32(item.Next))
			if b := intPtr(int32(item.Buf)); b != nil {
				alloc.FreePinned(b)
			}
			alloc.FreePinned(it)
			it = next
		}
		p.Head = 0
		p.Tail = 0
		p.Field6 = 0
	}
	res := sub_41E2F0()
	if res == 7 {
		res = sub_41DA70(sub_41E2F0(), 10)
	}
	dword_5d4594_529340 = 0
	return res
}
