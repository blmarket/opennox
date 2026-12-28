package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that remove chat bubbles, friends and respawns of their lists, count inventory slots,
// rank the player, and check flags, ported to Go. They keep their C names and signatures, for the
// C code that calls them.

func nox_xxx_netCode2ChatBubble_48D850(a1 int32) int32 {
	p := (*nox_chat_bubble_t)(intPtr(int32(memmap.Uint32(0x5D4594, 1197368))))
	for ; p != nil; p = p.next {
		if p.net_code == uint32(a1) {
			return int32(uintptr(unsafe.Pointer(p)))
		}
	}
	return 0
}

func sub_48E8E0(a1 int32) {
	p := (*nox_chat_bubble_t)(intPtr(nox_xxx_netCode2ChatBubble_48D850(a1)))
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
	alloc.AsClass(nox_alloc_chat_1197364).FreeObjectFirst(unsafe.Pointer(p))
}

func sub_495A20(a1 int32) {
	p := (*nox_friend_list_t)(intPtr(int32(dword_5d4594_1203864)))
	if p == nil {
		return
	}
	var prev *nox_friend_list_t
	for p.net_code != uint32(a1) {
		prev = p
		p = p.next
		if p == nil {
			return
		}
	}
	if prev != nil {
		prev.next = p.next
	} else {
		dword_5d4594_1203864 = uint32(uintptr(unsafe.Pointer(p.next)))
	}
	alloc.AsClass(nox_alloc_friendList_1203860).FreeObjectFirst(unsafe.Pointer(p))
}

func sub_4EC6A0(a1 int32) {
	// Removes the respawn of the object a1. (Like the C code, it reads the first respawn before
	// its check for none.)
	p := (*nox_respawn_t)(intPtr(int32(dword_5d4594_1568024)))
	if p.obj == uint32(a1) {
		dword_5d4594_1568024 = uint32(uintptr(unsafe.Pointer(p.next)))
		if p.next != nil {
			p.next.prev = nil
		}
		alloc.AsClass(nox_alloc_respawn_1568020).FreeObjectFirst(unsafe.Pointer(p))
		return
	}
	if dword_5d4594_1568024 == 0 {
		return
	}
	for p.obj != uint32(a1) {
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
	alloc.AsClass(nox_alloc_respawn_1568020).FreeObjectFirst(unsafe.Pointer(p))
}

func sub_467B00(a1, a2 int32) int32 {
	// Counts the free inventory slots of the first 20 columns, and the stacks of the type a1 with
	// room for a2 more.
	var cnt int32
	for x := int32(0); x < NOX_INVENTORY_ROW_COUNT-1; x++ {
		for i := int32(0); i < 4; i++ {
			cell := unsafe.Pointer(&nox_client_inventory_grid_1050020[int(x)+int(i)*NOX_INVENTORY_ROW_COUNT])
			n := sub_467810(i, x)
			if n == 0 {
				cnt++
			} else if d := *(*unsafe.Pointer)(cell); int32(AsDrawableP(d).TypeIDVal) == a1 {
				max := int32(31)
				if uint8(AsDrawableP(d).ObjClass)&0x10 != 0 {
					max = 3
					if nox_common_gameFlags_check_40A5C0(6144) {
						max = 9
					}
				}
				if uint32(AsDrawableP(d).ObjClass)&0x4000000 == 0 && a2+n <= max {
					cnt++
				}
			}
		}
	}
	return cnt
}

func sub_409F40(a1 int32) int32 {
	if a1 == 0x2000 && nox_common_gameFlags_check_40A5C0(1056) {
		return 1
	}
	return bool2Cint(uint32(a1)&uint32(dword_5d4594_3484) != 0)
}

func sub_46FEE0() int8 {
	// The rank of the player among the players (of 80 bytes, at 1084192) by their scores: by the
	// lower ones with the flag 1024, else by the higher ones.
	n := int(memmap.Uint8(0x5D4594, 1090117))
	if n == 0 {
		return 0
	}
	i := 0
	for memmap.Uint32(0x5D4594, 1084192+80*uintptr(i)) != uint32(nox_player_netCode_85319C) {
		i++
		if i >= n {
			return 0
		}
	}
	score := memmap.Uint32(0x5D4594, 1084196+80*uintptr(i))
	low := nox_common_gameFlags_check_40A5C0(1024)
	rank := int8(1)
	for k := 0; k < n; k++ {
		v := memmap.Uint32(0x5D4594, 1084196+80*uintptr(k))
		if low && v < score || !low && v > score {
			rank++
		}
	}
	return rank
}
