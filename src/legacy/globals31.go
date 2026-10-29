package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions that report trades to players, as important messages, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

// tradeSend queues the trade message of the op (and the values) to the player of the unit a1.
func tradeSend(a1 C.int, op byte, b []byte, seq bool) C.int {
	return netSend(unitPlayer(intPtr(a1)), append([]byte{0xC9, op}, b...), 1, seq)
}

// tradeMods are the bytes (at 4) of the 4 modifiers (at 692) of the item, of 0xFF for none (or
// for all, of no item of modifiers).
func tradeMods(item unsafe.Pointer) []byte {
	b := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	if ldU32(item, 8)&0x13001000 != 0 {
		mods := ldPtr(item, 692)
		for i := range b {
			if m := ldPtr(mods, 4*i); m != nil {
				b[i] = ldU8(m, 4)
			}
		}
	}
	return b
}

//export sub_50E820
func sub_50E820(a1, a2 C.int) C.int {
	return tradeSend(a1, 9, pkt(nil, ldU16(intPtr(a2), 36)), true)
}

//export sub_50F2B0
func sub_50F2B0(a1 C.int, a2 *C.nox_trade_item_t) C.int {
	item := unsafe.Pointer(a2.item)
	var health uint32
	if h := ldPtr(item, 556); h != nil {
		health = uint32(ldU16(h, 0))
	}
	b := pkt(nil, ldU16(item, 4), ldU16(item, 36), uint32(a2.cost), health)
	return tradeSend(a1, 8, append(b, tradeMods(item)...), true)
}

//export sub_50F450
func sub_50F450(a1 C.int) C.int {
	return tradeSend(a1, 1, nil, false)
}

//export nox_xxx_sendEndTradeMsg_50F560
func nox_xxx_sendEndTradeMsg_50F560(a1 C.int) C.int {
	return tradeSend(a1, 2, nil, true)
}

//export sub_50F6E0
func sub_50F6E0(a1 C.int) C.int {
	return tradeSend(a1, 7, nil, true)
}

//export sub_50F720
func sub_50F720(a1 C.int, a2 *C.nox_trade_session_t) C.int {
	// The accepts of the trade, of the bit 1 for the player a1, and 2 for the other.
	var acc byte
	if a2.accept1 != 0 {
		acc = 1
		if uint32(a2.player1) != uint32(a1) {
			acc = 2
		}
	}
	if a2.accept2 != 0 {
		if uint32(a2.player2) == uint32(a1) {
			acc |= 1
		} else {
			acc |= 2
		}
	}
	return tradeSend(a1, 3, []byte{acc}, true)
}

//export nox_xxx_tradeP2PUpdStuff_50FA00
func nox_xxx_tradeP2PUpdStuff_50FA00(a1 C.int, a2 *C.nox_trade_session_t) C.int {
	gold := func(obj C.uint32_t) uint32 {
		return ldU32(ldPtr(intPtr(C.int(obj)), 692), 0)
	}
	// (Of zeros for no player of the trade: the C code leaves them uninitialized.)
	var own, delta, other uint32
	switch uint32(a1) {
	case uint32(a2.player1):
		own = gold(a2.gold_obj1)
		if ldU8(intPtr(C.int(a2.player2)), 8)&4 == 0 {
			delta = uint32(a2.gold2 - a2.gold1)
		}
		other = gold(a2.gold_obj2)
	case uint32(a2.player2):
		own = gold(a2.gold_obj2)
		if ldU8(intPtr(C.int(a2.player1)), 8)&4 == 0 {
			delta = uint32(a2.gold1 - a2.gold2)
		}
		other = gold(a2.gold_obj1)
	}
	return tradeSend(a1, 6, pkt(nil, own, delta, other), true)
}

//export sub_50FF90
func sub_50FF90(a1, a2, a3 C.int) C.int {
	return tradeSend(a1, 5, pkt(nil, ldU16(intPtr(a3), 36)), true)
}

//export sub_50FAE0
func sub_50FAE0(a1, a2, a3, a4, a5 C.int) C.int {
	item := intPtr(a4)
	b := pkt([]byte{byte(bool2int(a1 == a2))}, ldU16(item, 4), ldU16(item, 36), uint32(a5))
	return tradeSend(a1, 4, append(b, tradeMods(item)...), true)
}

//export sub_5104F0
func sub_5104F0(a1 C.int, a2 C.short) C.int {
	return tradeSend(a1, 27, pkt(nil, uint16(a2)), false)
}
