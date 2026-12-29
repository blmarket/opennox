package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions that report trades to players, as important messages, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

// tradeSend queues the trade message of the op (and the values) to the player of the unit a1.
func tradeSend(a1 *server.Object, op byte, b []byte, seq bool) int32 {
	return netSend(unitPlayer(unsafe.Pointer(a1)), append([]byte{0xC9, op}, b...), 1, seq)
}

// tradeMods are the bytes (at 4) of the 4 modifiers (at 692) of the item, of 0xFF for none (or
// for all, of no item of modifiers).
func tradeMods(item *server.Object) []byte {
	b := []byte{0xFF, 0xFF, 0xFF, 0xFF}
	if uint32(item.ObjClass)&0x13001000 != 0 {
		mods := (*server.ModifierInitData)(item.InitData)
		for i, m := range mods.Modifiers {
			if m != nil {
				b[i] = uint8(m.Index())
			}
		}
	}
	return b
}

func sub_50E820(a1, a2 *server.Object) int32 {
	return tradeSend(a1, 9, pkt(nil, uint16(a2.NetCode)), true)
}

func sub_50F2B0(a1 *server.Object, a2 *server.TradeItem) int32 {
	item := a2.Item
	var health uint32
	if h := item.HealthData; h != nil {
		health = uint32(h.Cur)
	}
	b := pkt(nil, item.TypeInd, uint16(item.NetCode), a2.Cost, health)
	return tradeSend(a1, 8, append(b, tradeMods(item)...), true)
}

func sub_50F450(a1 *server.Object) int32 {
	return tradeSend(a1, 1, nil, false)
}

func nox_xxx_sendEndTradeMsg_50F560(a1 *server.Object) int32 {
	return tradeSend(a1, 2, nil, true)
}

func sub_50F6E0(a1 *server.Object) int32 {
	return tradeSend(a1, 7, nil, true)
}

func sub_50F720(a1 *server.Object, a2 *server.TradeSession) int32 {
	// The accepts of the trade, of the bit 1 for the player a1, and 2 for the other.
	var acc byte
	if a2.Accept1 != 0 {
		acc = 1
		if a2.Player1 != a1 {
			acc = 2
		}
	}
	if a2.Accept2 != 0 {
		if a2.Player2 == a1 {
			acc |= 1
		} else {
			acc |= 2
		}
	}
	return tradeSend(a1, 3, []byte{acc}, true)
}

func nox_xxx_tradeP2PUpdStuff_50FA00(a1 *server.Object, a2 *server.TradeSession) int32 {
	gold := func(obj *server.Object) uint32 {
		return (*server.GoldInitData)(obj.InitData).Amount
	}
	// (Of zeros for no player of the trade: the C code leaves them uninitialized.)
	var own, delta, other uint32
	switch a1 {
	case a2.Player1:
		own = gold(a2.GoldObj1)
		if uint8(a2.Player2.ObjClass)&4 == 0 {
			delta = uint32(a2.Gold2 - a2.Gold1)
		}
		other = gold(a2.GoldObj2)
	case a2.Player2:
		own = gold(a2.GoldObj2)
		if uint8(a2.Player1.ObjClass)&4 == 0 {
			delta = uint32(a2.Gold1 - a2.Gold2)
		}
		other = gold(a2.GoldObj1)
	}
	return tradeSend(a1, 6, pkt(nil, own, delta, other), true)
}

func sub_50FF90(a1, a3 *server.Object) int32 {
	return tradeSend(a1, 5, pkt(nil, uint16(a3.NetCode)), true)
}

func sub_50FAE0(a1, a2, a4 *server.Object, a5 int32) int32 {
	b := pkt([]byte{byte(bool2int(a1 == a2))}, a4.TypeInd, uint16(a4.NetCode), uint32(a5))
	return tradeSend(a1, 4, append(b, tradeMods(a4)...), true)
}

func sub_5104F0(a1 *server.Object, a2 int16) int32 {
	return tradeSend(a1, 27, pkt(nil, uint16(a2)), false)
}
