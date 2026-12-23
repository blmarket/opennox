package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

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
	type sampleEntry struct {
		Prev   uint32
		Next   uint32
		_      [24]byte
		Chunks C.nox_list_item_t
		_      [8]byte
		Cache  *C.nox_audio_sample_cache_t
	}
	se := (*sampleEntry)(intPtr(a1))
	if se.Next != uint32(a1) {
		nox_common_list_remove_425920(unsafe.Pointer(se))
	}
	chunks := &se.Chunks
	for i := nox_common_list_getNext_425940(chunks); i != nil; i = nox_common_list_getNext_425940(chunks) {
		nox_common_list_remove_425920(unsafe.Pointer(i))
		sub_487D60(C.int(uintptr(unsafe.Pointer(i))))
		sub_4BD300((*C.uint32_t)(se.Cache.field_4), C.int(uintptr(unsafe.Pointer(i))))
	}
	nullsub_9(C.uint32_t(a1 + 24))
	return sub_4BD300((*C.uint32_t)(se.Cache.field_8), a1)
}

//export sub_4BDB90
func sub_4BDB90(a1 *C.nox_audio_voice_t, a2 *C.uint32_t) {
	type voiceBufNode struct {
		_    [12]byte
		Data uint32
		Size uint32
	}
	type sampleBufHdr struct {
		Data uint32
		Size uint32
	}
	type voiceSampleField struct {
		_      [288]byte
		Sample uint32
	}
	// (As a word: the stores of Go pointers see the old values, which can be of no pointers.)
	(*voiceSampleField)(unsafe.Pointer(a1)).Sample = uint32(uintptr(unsafe.Pointer(a2)))
	if a2 == nil {
		return
	}
	v2 := sub_487C80(C.int(uintptr(unsafe.Pointer(a2))))
	a1.field_292 = C.uint32_t(v2)
	if v2 != 0 {
		n := (*voiceBufNode)(intPtr(v2))
		a1.field_296 = C.uint32_t(n.Data)
		v3 := C.uint32_t(n.Size)
		a1.field_300 = v3
		a1.field_304 = v3
		*a2 = 0
	} else {
		v4 := (*sampleBufHdr)(unsafe.Pointer(a1.field_288))
		a1.field_296 = C.uint32_t(v4.Data)
		v5 := C.uint32_t(v4.Size)
		a1.field_300 = v5
		a1.field_304 = v5
	}
}

//export nox_xxx_tradeSetPlayer_50F370
func nox_xxx_tradeSetPlayer_50F370(a1 *C.nox_trade_session_t, a2 C.int) *C.nox_trade_session_t {
	a1.field_0 = 1
	if uint8(AsObjectP(intPtr(a2)).ObjClass)&4 != 0 {
		asPlayerUpdate(AsObjectP(intPtr(a2)).UpdateData).Trade70 = (*server.TradeSession)(unsafe.Pointer(a1))
	}
	return a1
}

//export sub_50F490
func sub_50F490(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	a1.field_0 = 0
	if uint8(AsObjectP(intPtr(a2)).ObjClass)&4 == 0 {
		return a2
	}
	ud := asPlayerUpdate(AsObjectP(intPtr(a2)).UpdateData)
	if ud.Trade70 == (*server.TradeSession)(unsafe.Pointer(a1)) {
		ud.Trade70 = nil
	}
	return C.int(uintptr(unsafe.Pointer(ud)))
}

//export sub_50FD20
func sub_50FD20(a1 *C.nox_trade_session_t, a2 C.int) C.int {
	// The gold of the player a2 with the costs of the items of its offer.
	gold, it := a1.gold_obj2, a1.offer2
	if a1.player1 == C.uint32_t(a2) {
		gold, it = a1.gold_obj1, a1.offer1
	}
	res := *(*uint32)(AsObjectP(intPtr(C.int(gold))).InitData)
	for ; it != nil; it = it.next {
		res += uint32(it.cost)
	}
	return C.int(res)
}

//export sub_50FFE0
func sub_50FFE0(a1 *C.nox_trade_item_t, a2 C.int) *C.nox_trade_item_t {
	// The trade item of the object with the net code a2.
	for it := a1; it != nil; it = it.next {
		if AsObjectP(unsafe.Pointer(it.item)).NetCode == uint32(a2) {
			return it
		}
	}
	return nil
}

//export sub_510DE0
func sub_510DE0(a1, a2 C.int) C.int {
	s := (*C.nox_trade_session_t)(unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Trade70))
	if s == nil {
		return 0
	}
	if it := sub_50FFE0(s.shop_items, a2); it != nil {
		return C.int(uintptr(unsafe.Pointer(it.item)))
	}
	return 0
}

