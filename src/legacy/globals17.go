package legacy

/*
#include "defs.h"
extern unsigned int nox_player_netCode_85319C;
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];
extern uint32_t dword_5d4594_1203864;
extern uint32_t dword_5d4594_1568024;
extern uint32_t dword_5d4594_3484;
extern void* nox_alloc_chat_1197364;
extern void* nox_alloc_friendList_1203860;
extern void* nox_alloc_respawn_1568020;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that remove chat bubbles, friends and respawns of their lists, count inventory slots,
// rank the player, and check flags, ported to Go. They keep their C names and signatures, for the
// C code that calls them.

//export nox_xxx_netCode2ChatBubble_48D850
func nox_xxx_netCode2ChatBubble_48D850(a1 C.int) C.int {
	p := (*C.nox_chat_bubble_t)(intPtr(C.int(memmap.Uint32(0x5D4594, 1197368))))
	for ; p != nil; p = p.next {
		if p.net_code == C.uint32_t(a1) {
			return C.int(uintptr(unsafe.Pointer(p)))
		}
	}
	return 0
}

//export sub_48E8E0
func sub_48E8E0(a1 C.int) {
	p := (*C.nox_chat_bubble_t)(intPtr(nox_xxx_netCode2ChatBubble_48D850(a1)))
	if p == nil {
		return
	}
	if p.prev != nil {
		p.prev.next = p.next
	} else {
		*memmap.PtrUint32(0x5D4594, 1197368) = uint32(uintptr(unsafe.Pointer(p.next)))
	}
	if p.next != nil {
		p.next.prev = p.prev
	}
	alloc.AsClass(C.nox_alloc_chat_1197364).FreeObjectFirst(unsafe.Pointer(p))
}

//export sub_495A20
func sub_495A20(a1 C.int) {
	p := (*C.nox_friend_list_t)(intPtr(C.int(C.dword_5d4594_1203864)))
	if p == nil {
		return
	}
	var prev *C.nox_friend_list_t
	for p.net_code != C.uint32_t(a1) {
		prev = p
		p = p.next
		if p == nil {
			return
		}
	}
	if prev != nil {
		prev.next = p.next
	} else {
		C.dword_5d4594_1203864 = C.uint32_t(uintptr(unsafe.Pointer(p.next)))
	}
	alloc.AsClass(C.nox_alloc_friendList_1203860).FreeObjectFirst(unsafe.Pointer(p))
}

//export sub_4EC6A0
func sub_4EC6A0(a1 C.int) {
	// Removes the respawn of the object a1. (Like the C code, it reads the first respawn before
	// its check for none.)
	p := (*C.nox_respawn_t)(intPtr(C.int(C.dword_5d4594_1568024)))
	if p.obj == C.uint32_t(a1) {
		C.dword_5d4594_1568024 = C.uint32_t(uintptr(unsafe.Pointer(p.next)))
		if p.next != nil {
			p.next.prev = nil
		}
		alloc.AsClass(C.nox_alloc_respawn_1568020).FreeObjectFirst(unsafe.Pointer(p))
		return
	}
	if C.dword_5d4594_1568024 == 0 {
		return
	}
	for p.obj != C.uint32_t(a1) {
		p = p.next
		if p == nil {
			return
		}
	}
	if p.prev != nil {
		p.prev.next = p.next
	}
	if p.next != nil {
		p.next.prev = p.prev
	}
	alloc.AsClass(C.nox_alloc_respawn_1568020).FreeObjectFirst(unsafe.Pointer(p))
}

//export sub_467B00
func sub_467B00(a1, a2 C.int) C.int {
	// Counts the free inventory slots of the first 20 columns, and the stacks of the type a1 with
	// room for a2 more.
	var cnt C.int
	grid := unsafe.Pointer(&C.nox_client_inventory_grid_1050020[0])
	end := unsafe.Pointer(&C.nox_client_inventory_grid_1050020[C.NOX_INVENTORY_ROW_COUNT-1])
	for col, x := grid, C.int(0); ; x++ {
		cell := col
		for i := C.int(0); i < 4; i++ {
			n := sub_467810(i, x)
			if n == 0 {
				cnt++
			} else if d := ldPtr(cell, 0); C.int(ldU32(d, 108)) == a1 {
				max := C.int(31)
				if ldU8(d, 112)&0x10 != 0 {
					max = 3
					if nox_common_gameFlags_check_40A5C0(6144) {
						max = 9
					}
				}
				if ldU32(d, 112)&0x4000000 == 0 && a2+n <= max {
					cnt++
				}
			}
			cell = unsafe.Add(cell, C.NOX_INVENTORY_ROW_COUNT*C.sizeof_nox_inventory_cell_t)
		}
		col = unsafe.Add(col, C.sizeof_nox_inventory_cell_t)
		if int32(uintptr(col)) >= int32(uintptr(end)) {
			return cnt
		}
	}
}

//export sub_409F40
func sub_409F40(a1 C.int) C.int {
	if a1 == 0x2000 && nox_common_gameFlags_check_40A5C0(1056) {
		return 1
	}
	return C.int(bool2int(uint32(a1)&uint32(C.dword_5d4594_3484) != 0))
}

//export sub_46FEE0
func sub_46FEE0() C.char {
	// The rank of the player among the players (of 80 bytes, at 1084192) by their scores: by the
	// lower ones with the flag 1024, else by the higher ones.
	n := int(memmap.Uint8(0x5D4594, 1090117))
	if n == 0 {
		return 0
	}
	i := 0
	for memmap.Uint32(0x5D4594, 1084192+80*uintptr(i)) != uint32(C.nox_player_netCode_85319C) {
		i++
		if i >= n {
			return 0
		}
	}
	score := memmap.Uint32(0x5D4594, 1084196+80*uintptr(i))
	low := bool(nox_common_gameFlags_check_40A5C0(1024))
	rank := C.char(1)
	for k := 0; k < n; k++ {
		v := memmap.Uint32(0x5D4594, 1084196+80*uintptr(k))
		if low && v < score || !low && v > score {
			rank++
		}
	}
	return rank
}
