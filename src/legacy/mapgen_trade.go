package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of audio sample caches, trades and map generation (of GAME3_1.c, GAME4_1.c, GAME4_2.c
// and server__system__trade.c), ported to Go. They keep their C names and signatures, for the C
// code that calls them.

func sub_4BD600(a1 *nox_audio_sample_cache_t) int32 {
	// Frees the last sample entry of the cache with no references, if any.
	v := sub_425960(int32(uintptr(unsafe.Pointer(&a1.list))))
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

func sub_4BD690(a1 int32) int32 {
	// Frees the sample entry and its data chunks to the free lists of its cache.
	type sampleEntry struct {
		Prev   uint32
		Next   uint32
		_      [24]byte
		Chunks nox_list_item_t
		_      [8]byte
		Cache  *nox_audio_sample_cache_t
	}
	se := (*sampleEntry)(intPtr(a1))
	if se.Next != uint32(a1) {
		nox_common_list_remove_425920(unsafe.Pointer(se))
	}
	chunks := &se.Chunks
	for i := nox_common_list_getNext_425940(chunks); i != nil; i = nox_common_list_getNext_425940(chunks) {
		nox_common_list_remove_425920(unsafe.Pointer(i))
		sub_487D60(int32(uintptr(unsafe.Pointer(i))))
		sub_4BD300((*uint32)(se.Cache.field_4), int32(uintptr(unsafe.Pointer(i))))
	}
	return sub_4BD300((*uint32)(se.Cache.field_8), a1)
}

type sampleBufHdr struct {
	Data   uint32
	Size   uint32
	Chunks nox_list_item_t
}

func sub_4BDB90(a1 *nox_audio_voice_t, a2 *uint32) {
	type voiceBufNode struct {
		_    [12]byte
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
	v2 := sub_487C80(int32(uintptr(unsafe.Pointer(a2))))
	a1.field_292 = uint32(v2)
	if v2 != 0 {
		n := (*voiceBufNode)(intPtr(v2))
		a1.field_296 = uint32(n.Data)
		v3 := uint32(n.Size)
		a1.field_300 = v3
		a1.field_304 = v3
		*a2 = 0
	} else {
		v4 := (*sampleBufHdr)(unsafe.Pointer(a1.field_288))
		a1.field_296 = uint32(v4.Data)
		v5 := uint32(v4.Size)
		a1.field_300 = v5
		a1.field_304 = v5
	}
}

func nox_xxx_tradeSetPlayer_50F370(a1 *nox_trade_session_t, a2 int32) *nox_trade_session_t {
	a1.field_0 = 1
	if uint8(AsObjectP(intPtr(a2)).ObjClass)&4 != 0 {
		asPlayerUpdate(AsObjectP(intPtr(a2)).UpdateData).Trade70 = (*server.TradeSession)(unsafe.Pointer(a1))
	}
	return a1
}

func sub_50F490(a1 *nox_trade_session_t, a2 int32) int32 {
	a1.field_0 = 0
	if uint8(AsObjectP(intPtr(a2)).ObjClass)&4 == 0 {
		return a2
	}
	ud := asPlayerUpdate(AsObjectP(intPtr(a2)).UpdateData)
	if ud.Trade70 == (*server.TradeSession)(unsafe.Pointer(a1)) {
		ud.Trade70 = nil
	}
	return int32(uintptr(unsafe.Pointer(ud)))
}

func sub_50FD20(a1 *nox_trade_session_t, a2 int32) int32 {
	// The gold of the player a2 with the costs of the items of its offer.
	gold, it := a1.gold_obj2, a1.offer2
	if a1.player1 == uint32(a2) {
		gold, it = a1.gold_obj1, a1.offer1
	}
	res := *(*uint32)(AsObjectP(intPtr(int32(gold))).InitData)
	for ; it != nil; it = it.next {
		res += uint32(it.cost)
	}
	return int32(res)
}

func sub_50FFE0(a1 *nox_trade_item_t, a2 int32) *nox_trade_item_t {
	// The trade item of the object with the net code a2.
	for it := a1; it != nil; it = it.next {
		if AsObjectP(unsafe.Pointer(it.item)).NetCode == uint32(a2) {
			return it
		}
	}
	return nil
}

func sub_510DE0(a1, a2 int32) int32 {
	s := (*nox_trade_session_t)(unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Trade70))
	if s == nil {
		return 0
	}
	if it := sub_50FFE0(s.shop_items, a2); it != nil {
		return int32(uintptr(unsafe.Pointer(it.item)))
	}
	return 0
}

