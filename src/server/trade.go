package server

import (
	"slices"
	"unsafe"

	"github.com/opennox/libs/object"
)

// TradeSession represents an active player-to-player or shop trade session ("TradeSessions" alloc class).
type TradeSession struct {
	Field0     uint32        // 0, 0
	StartFrame uint32        // 1, 4
	Player1    *Object       // 2, 8
	Player2    *Object       // 3, 12
	IsShop     uint32        // 4, 16
	ShopItems  *TradeItem    // 5, 20
	Accept1    uint32        // 6, 24
	Accept2    uint32        // 7, 28
	Offer1     *TradeItem    // 8, 32
	Offer2     *TradeItem    // 9, 36
	Gold1      uint32        // 10, 40
	Gold2      uint32        // 11, 44
	GoldObj1   *Object       // 12, 48
	GoldObj2   *Object       // 13, 52
	Next       *TradeSession // 14, 56
	Prev       *TradeSession // 15, 60
}

// TradeItem is a linked-list entry for an item offered or listed in a TradeSession ("TradeItems" alloc class).
type TradeItem struct {
	Item *Object    // 0, 0
	Cost uint32     // 1, 4
	Next *TradeItem // 2, 8
	Prev *TradeItem // 3, 12
}

// AttachPlayer marks the session active and binds a player object's trade session pointer to s.
func (s *TradeSession) AttachPlayer(obj *Object) *TradeSession {
	s.Field0 = 1
	if obj.Class().Has(object.ClassPlayer) {
		obj.UpdateDataPlayer().Trade70 = s
	}
	return s
}

// DetachPlayer marks the session inactive and clears a player object's trade session pointer
// if it currently points to s. Returns the player's UpdateData pointer for player objects,
// or obj itself for non-players.
func (s *TradeSession) DetachPlayer(obj *Object) unsafe.Pointer {
	s.Field0 = 0
	if !obj.Class().Has(object.ClassPlayer) {
		return unsafe.Pointer(obj)
	}
	ud := obj.UpdateDataPlayer()
	if ud.Trade70 == s {
		ud.Trade70 = nil
	}
	return unsafe.Pointer(ud)
}

// OfferTotal returns the player's offered gold value plus the costs of all items in their offer.
func (s *TradeSession) OfferTotal(player *Object) uint32 {
	gold, it := s.GoldObj2, s.Offer2
	if s.Player1 == player {
		gold, it = s.GoldObj1, s.Offer1
	}
	res := *(*uint32)(gold.InitData)
	for ; it != nil; it = it.Next {
		res += it.Cost
	}
	return res
}

// CanAddOffer reports whether the offer has room for obj or can stack it
// with an existing item of the same type.
func (it *TradeItem) CanAddOffer(obj *Object) bool {
	var types [4]uint16
	n := 0
	for ; it != nil; it = it.Next {
		id := it.Item.TypeInd
		if id == 0 || slices.Contains(types[:n], id) {
			continue
		}
		types[n] = id
		n++
		if n == len(types) {
			const nonStackable = object.ClassWand | object.ClassWeapon | object.ClassArmor | object.ClassFlag
			return slices.Contains(types[:], obj.TypeInd) && !obj.Class().HasAny(nonStackable)
		}
	}
	return true
}

// FindByNetCode returns the first trade item in the linked list whose underlying object has netCode.
func (it *TradeItem) FindByNetCode(netCode uint32) *TradeItem {
	for cur := it; cur != nil; cur = cur.Next {
		if cur.Item.NetCode == netCode {
			return cur
		}
	}
	return nil
}

// FindShopTradeItem looks up a shop item by net code in the player object's active trade session.
func (obj *Object) FindShopTradeItem(netCode uint32) *Object {
	ud := updateDataAs[PlayerUpdateData](obj)
	if ud == nil || ud.Trade70 == nil {
		return nil
	}
	if it := ud.Trade70.ShopItems.FindByNetCode(netCode); it != nil {
		return it.Item
	}
	return nil
}
