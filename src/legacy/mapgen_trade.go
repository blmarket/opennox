package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of audio sample caches, trades and map generation (of GAME3_1.c, GAME4_1.c, GAME4_2.c
// and server__system__trade.c), ported to Go. They keep their C names and signatures, for the C
// code that calls them.

//export sub_4BD600
func sub_4BD600(a1 *C.nox_audio_sample_cache_t) C.int {
	// Frees the last sample entry of the cache with no references, if any.
	v := sub_425960(C.int(uintptr(unsafe.Pointer(&a1.list))))
	if v == 0 {
		return 0
	}
	for sub_4BD680(v) != 0 {
		v = sub_425960(v)
		if v == 0 {
			return 0
		}
	}
	sub_4BD690(v)
	return 1
}

//export sub_4BD690
func sub_4BD690(a1 C.int) C.int {
	// Frees the sample entry and its data chunks to the free lists of its cache.
	p := intPtr(a1)
	if ldU32(p, 4) != uint32(a1) {
		nox_common_list_remove_425920(p)
	}
	chunks := (*C.nox_list_item_t)(unsafe.Add(p, 32))
	for i := nox_common_list_getNext_425940(chunks); i != nil; i = nox_common_list_getNext_425940(chunks) {
		nox_common_list_remove_425920(unsafe.Pointer(i))
		sub_487D60(C.int(uintptr(unsafe.Pointer(i))))
		sub_4BD300((*C.uint32_t)(ldPtr(ldPtr(p, 52), 4)), C.int(uintptr(unsafe.Pointer(i))))
	}
	nullsub_9(C.uint32_t(a1 + 24))
	return sub_4BD300((*C.uint32_t)(ldPtr(ldPtr(p, 52), 8)), a1)
}

//export sub_4BDB90
func sub_4BDB90(a1 *C.nox_audio_voice_t, a2 *C.uint32_t) {
	// (As a word: the stores of Go pointers see the old values, which can be of no pointers.)
	stU32(unsafe.Pointer(a1), 288, uint32(uintptr(unsafe.Pointer(a2))))
	if a2 == nil {
		return
	}
	v2 := sub_487C80(C.int(uintptr(unsafe.Pointer(a2))))
	a1.field_292 = C.uint32_t(v2)
	if v2 != 0 {
		a1.field_296 = C.uint32_t(ldU32(intPtr(v2), 12))
		v3 := C.uint32_t(ldU32(intPtr(v2), 16))
		a1.field_300 = v3
		a1.field_304 = v3
		*a2 = 0
	} else {
		v4 := unsafe.Pointer(a1.field_288)
		a1.field_296 = C.uint32_t(ldU32(v4, 0))
		v5 := C.uint32_t(ldU32(v4, 4))
		a1.field_300 = v5
		a1.field_304 = v5
	}
}

//export nox_xxx_tradeSetPlayer_50F370
func nox_xxx_tradeSetPlayer_50F370(a1 *C.nox_trade_session_t, a2 C.int) *C.nox_trade_session_t {
	a1.field_0 = 1
	if ldU8(intPtr(a2), 8)&4 != 0 {
		stU32(ldPtr(intPtr(a2), 748), 280, uint32(uintptr(unsafe.Pointer(a1))))
	}
	return a1
}

//export sub_50F490
func sub_50F490(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	a1.field_0 = 0
	if ldU8(intPtr(a2), 8)&4 == 0 {
		return a2
	}
	ud := ldPtr(intPtr(a2), 748)
	if ldPtr(ud, 280) == unsafe.Pointer(a1) {
		stU32(ud, 280, 0)
	}
	return C.int(uintptr(ud))
}

//export sub_50FD20
func sub_50FD20(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	// The gold of the player a2 with the costs of the items of its offer.
	gold, it := a1.gold_obj2, a1.offer2
	if a1.player1 == C.uint32_t(a2) {
		gold, it = a1.gold_obj1, a1.offer1
	}
	res := ldU32(ldPtr(intPtr(C.int(gold)), 692), 0)
	for ; it != nil; it = it.next {
		res += uint32(it.cost)
	}
	return C.int(res)
}

//export sub_50FFE0
func sub_50FFE0(a1 *C.nox_trade_item_t, a2 C.int) *C.nox_trade_item_t {
	// The trade item of the object with the net code a2.
	for it := a1; it != nil; it = it.next {
		if ldU32(unsafe.Pointer(it.item), 36) == uint32(a2) {
			return it
		}
	}
	return nil
}

//export sub_510DE0
func sub_510DE0(a1, a2 C.int) C.int {
	s := (*C.nox_trade_session_t)(ldPtr(ldPtr(intPtr(a1), 748), 280))
	if s == nil {
		return 0
	}
	if it := sub_50FFE0(s.shop_items, a2); it != nil {
		return C.int(uintptr(unsafe.Pointer(it.item)))
	}
	return 0
}

//export nox_xxx_mapgenCheckSettings_520AD0
func nox_xxx_mapgenCheckSettings_520AD0(a1 *C.int) C.int {
	// The frequencies of the decors (at a1[0]) for each of the 6 constraints (to a1[2:8]); a decor
	// with no constraints counts for all. Whether all of them are not 0.
	s := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 8)
	d := (*C.nox_mapgen_decor_t)(intPtr(C.int(s[0])))
	for i := 2; i < 8; i++ {
		s[i] = 0
	}
	for ; d != nil; d = d.next {
		c, f := uint8(d.occur_constraint), uint32(d.frequency)
		for k := 0; k < 6; k++ {
			if c == 0 || c&(1<<k) != 0 {
				s[2+k] += f
			}
		}
	}
	for i := 2; i < 8; i++ {
		if s[i] == 0 {
			return 0
		}
	}
	return 1
}

//export sub_521720
func sub_521720(a1 *C.nox_mapgen_room_t) *C.nox_mapgen_room_t {
	if a1 == nil {
		return nil
	}
	return a1.next
}

//export sub_5218B0
func sub_5218B0(a1 *C.nox_mapgen_room_t, a2 C.int) C.int {
	// Whether one of the links a2 of the room is a room (of the kind 1).
	p := unsafe.Pointer(a1)
	n := int(ldU8(p, 216+int(a2)))
	links := unsafe.Add(p, 88+32*int(a2))
	for k := 0; k < n; k++ {
		if r := ldPtr(links, 4*k); r != nil && ldU32(r, 0) == 1 {
			return 1
		}
	}
	return 0
}

//export nox_xxx_mapGenDecorChkLimit_524220
func nox_xxx_mapGenDecorChkLimit_524220(a1 *C.int, a2 *C.nox_mapgen_decor_t) C.char {
	// Counts an occurrence of the decor a2. At its limit, its frequency no longer counts for the
	// constraints 2..0x10 (at a1[3:7]), and it moves to the end of the decors (at a1[0]). The
	// result is the low byte of a register of the C code.
	lim := uint8(a2.occur_limit)
	if lim == 0 {
		return 0
	}
	lim--
	a2.occur_limit = C.uint8_t(lim)
	if lim != 0 {
		return C.char(lim)
	}
	s := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 8)
	c, f := uint8(a2.occur_constraint), uint32(a2.frequency)
	for k := 1; k < 5; k++ {
		if c&(1<<k) != 0 {
			s[2+k] -= f
		}
	}
	d := uint32(uintptr(unsafe.Pointer(a2)))
	i := s[0]
	var prev unsafe.Pointer
	for i != 0 && i != d {
		prev = intPtr(C.int(i))
		i = ldU32(prev, 220)
	}
	if prev != nil {
		i = uint32(uintptr(unsafe.Pointer(a2.next)))
		stU32(prev, 220, i)
	} else {
		s[0] = uint32(uintptr(unsafe.Pointer(a2.next)))
	}
	if s[0] != 0 {
		last := intPtr(C.int(s[0]))
		for i = ldU32(last, 220); i != 0; i = ldU32(last, 220) {
			last = intPtr(C.int(i))
		}
		stU32(last, 220, d)
	} else {
		s[0] = d
	}
	a2.next = nil
	a2.field_66 = 1
	return C.char(int8(uint8(i)))
}
