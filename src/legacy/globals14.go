package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
extern uint32_t dword_5d4594_1305788;
extern uint32_t dword_5d4594_2516328;
extern uint32_t dword_5d4594_2516344;
extern uint32_t dword_5d4594_2516348;
extern uint32_t dword_5d4594_2516352;
extern uint32_t dword_5d4594_588084;
extern uint32_t dword_5d4594_2487532;
extern uint32_t dword_5d4594_2487536;
extern uint32_t dword_5d4594_2487540;
extern uint32_t dword_5d4594_741332;
extern uint32_t dword_5d4594_1570272;
extern uint32_t dword_5d4594_531648;
extern uint32_t dword_5d4594_531652;
extern uint32_t dword_5d4594_531656;
extern uint32_t dword_5d4594_529316;
extern uint32_t dword_5d4594_529332;
extern uint32_t dword_5d4594_529336;
extern uint32_t dword_5d4594_529340;
int sub_41DA70(int a1, short a2);
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that free polygons, protections, buffers of fonts and lists of dialogs, allocate
// subtiles and the mapgen grid, and delete journal quests by patterns, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export sub_421B10
func sub_421B10() *C.uint32_t {
	sub_421430()
	sub_421010()
	res := sub_420C70()
	*memmap.PtrUint32(0x5D4594, 588076) = 1
	*memmap.PtrUint16(0x5D4594, 588072) = 0
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export sub_49FF20
func sub_49FF20() *C.uint32_t {
	if C.dword_5d4594_1305788 == 0 {
		return nil
	}
	res := sub_421B10()
	C.dword_5d4594_1305788 = 0
	return res
}

//export sub_56F3B0
func sub_56F3B0() *C.uint32_t {
	p := (*C.nox_protection_t)(intPtr(C.int(C.dword_5d4594_2516344)))
	for p != nil {
		next := p.next
		C.free(unsafe.Pointer(p))
		p = next
	}
	C.dword_5d4594_2516328 = 0
	*memmap.PtrUint16(0x587000, 311204) = 0
	C.dword_5d4594_2516348 = 0
	C.dword_5d4594_2516352 = 0
	C.dword_5d4594_2516344 = 0
	return (*C.uint32_t)(unsafe.Pointer(p))
}

//export sub_56F510
func sub_56F510(a1 C.int) C.int {
	// Removes the protection of the key a1 (and its key and value from the checksum).
	p := sub_56F590(a1)
	if p == nil {
		return 0
	}
	if p.prev != nil {
		p.prev.next = p.next
	} else {
		C.dword_5d4594_2516344 = C.uint32_t(uintptr(unsafe.Pointer(p.next)))
	}
	if p.next != nil {
		p.next.prev = p.prev
	} else {
		C.dword_5d4594_2516352 = C.uint32_t(uintptr(unsafe.Pointer(p.prev)))
	}
	C.dword_5d4594_2516328 ^= p.key
	*memmap.PtrUint16(0x587000, 311204)--
	C.dword_5d4594_2516328 ^= p.value
	C.free(unsafe.Pointer(p))
	return 1
}

//export nox_xxx_tileListAddNewSubtile_422160
func nox_xxx_tileListAddNewSubtile_422160(a1, a2, a3, a4 C.int) *C.nox_tile_t {
	// Takes a subtile of the free list, which gets a pool of 10 when it is empty.
	res := (*C.nox_tile_t)(intPtr(C.int(C.dword_5d4594_588084)))
	if res == nil {
		tiles := nativeAlloc[[10]C.nox_tile_t]()
		pool := &tiles[0]
		C.dword_5d4594_588084 = C.uint32_t(uintptr(unsafe.Pointer(pool)))
		for i := 0; i < len(tiles)-1; i++ {
			tiles[i].next = &tiles[i+1]
		}
		res = pool
	}
	C.dword_5d4594_588084 = C.uint32_t(uintptr(unsafe.Pointer(res.next)))
	res.image = C.uint32_t(a1)
	res.variation = C.uint32_t(a2)
	res.field_8 = C.uint32_t(a3)
	res.field_12 = C.uint32_t(a4)
	res.next = nil
	return res
}

//export sub_520EA0
func sub_520EA0(a1 C.int) C.int {
	// Allocates the mapgen grid of 2n+1 cells (n at a1+68) on a side, with their positions from
	// the center.
	type mapgenCfg14 struct {
		_    [68]byte
		Size uint32
	}
	n := (*mapgenCfg14)(intPtr(a1)).Size
	C.dword_5d4594_2487540 = C.uint32_t(2*n + 1)
	C.dword_5d4594_2487536 = C.uint32_t(n)
	C.dword_5d4594_2487532 = C.uint32_t(uintptr(C.calloc(C.size_t(C.dword_5d4594_2487540), 4)))
	if C.dword_5d4594_2487532 == 0 {
		return 0
	}
	grid := intPtr(C.int(C.dword_5d4594_2487532))
	size := int32(C.dword_5d4594_2487540)
	for i := int32(0); i < size; i++ {
		row := C.calloc(C.size_t(uint32(size)), C.sizeof_nox_mapgen_gridCell_t)
		unsafe.Slice((*uint32)(grid), size)[i] = uint32(uintptr(row))
		if row == nil {
			return 0
		}
	}
	rows := unsafe.Slice((**C.nox_mapgen_gridCell_t)(grid), int(size))
	for y := int32(0); y < size; y++ {
		for x := int32(0); x < size; x++ {
			c := &unsafe.Slice(rows[x], int(size))[y]
			c.x = C.int(uint32(x) - uint32(C.dword_5d4594_2487536))
			c.y = C.int(uint32(y) - uint32(C.dword_5d4594_2487536))
			c.room = nil
		}
	}
	return 1
}

//export sub_4289D0
func sub_4289D0(a1 *unsafe.Pointer) unsafe.Pointer {
	// Frees the buffers (at 134 to 144) of a font.
	type fontBufs14 struct {
		_    [134 * 4]byte
		Arr  uint32
		Bufs [10]uint32
	}
	f := (*fontBufs14)(unsafe.Pointer(a1))
	if arr := intPtr(C.int(f.Arr)); arr != nil {
		for i := uint32(0); i < uint32(C.dword_5d4594_741332); i++ {
			C.free(unsafe.Slice((*unsafe.Pointer)(arr), uint32(C.dword_5d4594_741332))[i])
			unsafe.Slice((*uint32)(arr), uint32(C.dword_5d4594_741332))[i] = 0
		}
		C.free(arr)
		f.Arr = 0
	}
	for _, i := range []int{0, 9, 1, 2, 3, 4, 5, 6, 7} {
		if p := intPtr(C.int(f.Bufs[i])); p != nil {
			C.free(p)
			f.Bufs[i] = 0
		}
	}
	res := intPtr(C.int(f.Bufs[8]))
	if res != nil {
		C.free(res)
		f.Bufs[8] = 0
	}
	return res
}

//export sub_5009B0
func sub_5009B0(a1 *C.char) C.uint {
	// Copies the name of the quest a1 to the buffer at 1570140, with the name of the map (and
	// ':') before it unless it has a ':'.
	buf := memmap.PtrOff(0x5D4594, 1570140)
	if C.strchr(a1, 58) != nil {
		n := C.strlen(a1) + 1
		C.memcpy(buf, unsafe.Pointer(a1), n)
		return C.uint(n)
	}
	name := memmap.PtrOff(0x5D4594, 1570008)
	C.memcpy(buf, name, C.strlen((*C.char)(name))+1)
	binary.LittleEndian.PutUint16(unsafe.Slice((*byte)(buf), 132)[C.strlen((*C.char)(buf)):], memmap.Uint16(0x587000, 217960))
	C.strcat((*C.char)(buf), a1)
	return 0
}

//export sub_5007E0
func sub_5007E0(a1 *C.char) *C.char {
	// Deletes the journal quests of the name a1, which may have a '*': "*:*" for all of them, and
	// one at the end, at the start, or after the ':' to match the rest of the name.
	sub_5009B0(a1)
	buf := (*C.char)(memmap.PtrOff(0x5D4594, 1570140))
	star := C.strchr(buf, 42)
	if star == nil {
		res := nox_xxx_scriptGetJournal_5005E0(a1)
		if res != nil {
			sub_500790(unsafe.Pointer(res))
		}
		return res
	}
	head := func() *C.nox_journalQuest_t {
		return (*C.nox_journalQuest_t)(intPtr(C.int(C.dword_5d4594_1570272)))
	}
	v3 := uint32(C.strlen(buf)) + 1
	bufS := unsafe.Slice(buf, int(v3))
	var res unsafe.Pointer
	switch {
	case C.GoString(buf) == "*:*":
		for q := head(); q != nil; {
			next := q.next
			sub_500790(unsafe.Pointer(q))
			q = next
		}
	case star == &bufS[int(v3)-2]:
		for q := head(); q != nil; {
			next := q.next
			r := C.nox_strnicmp(&q.name[0], buf, C.int(v3-2))
			res = intPtr(r)
			if r == 0 {
				sub_500790(unsafe.Pointer(q))
			}
			q = next
		}
	case star == buf:
		for q := head(); q != nil; {
			next := q.next
			res = nil
			if s := C.strstr(&q.name[0], &bufS[1]); s != nil {
				if v3-2 == uint32(C.strlen(s)) {
					sub_500790(unsafe.Pointer(q))
				}
			}
			q = next
		}
	default:
		colon := C.strchr(buf, 58)
		rest := &unsafe.Slice(colon, 3)[2]
		v13 := uint32(C.strlen(rest)) + 1
		v14 := int(uintptr(unsafe.Pointer(colon)) - uintptr(unsafe.Pointer(buf)))
		for q := head(); q != nil; {
			next := q.next
			r := C.nox_strnicmp(&q.name[0], buf, C.int(v14+1))
			res = intPtr(r)
			if r == 0 {
				s := C.strstr(&q.name[v14+2], rest)
				res = unsafe.Pointer(s)
				if s != nil {
					v16 := uint32(C.strlen(s)) + 1
					res = intPtr(C.int(v13 - 1))
					if v13-1 == v16-1 {
						sub_500790(unsafe.Pointer(q))
					}
				}
			}
			q = next
		}
	}
	return (*C.char)(res)
}

//export sub_41F4B0
func sub_41F4B0() C.int {
	// Frees the list (by 20) at dword_5d4594_531648, with their buffers.
	type dialogListNode14 struct {
		Buf  uint32
		_    [16]byte
		Next uint32
	}
	for p := intPtr(C.int(C.dword_5d4594_531648)); p != nil; {
		node := (*dialogListNode14)(p)
		next := intPtr(C.int(node.Next))
		if b := intPtr(C.int(node.Buf)); b != nil {
			C.free(b)
		}
		C.free(p)
		p = next
	}
	C.dword_5d4594_531648 = 0
	C.dword_5d4594_531652 = 0
	C.dword_5d4594_531656 = 0
	res := sub_41E2F0()
	if res == 7 {
		res = sub_41DA70(sub_41E2F0(), 11)
	}
	return res
}

//export sub_41EC30
func sub_41EC30() C.int {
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
	C.dword_5d4594_529332 = 0
	C.dword_5d4594_529336 = 0
	for p := (*dialogGroup14)(intPtr(C.int(C.dword_5d4594_529316))); p != nil; p = (*dialogGroup14)(intPtr(C.int(p.Next))) {
		for it := intPtr(C.int(p.Head)); it != nil; {
			item := (*dialogItem14)(it)
			next := intPtr(C.int(item.Next))
			if b := intPtr(C.int(item.Buf)); b != nil {
				C.free(b)
			}
			C.free(it)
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
	C.dword_5d4594_529340 = 0
	return res
}
