package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestTradeSessionLayout(t *testing.T) {
	require.EqualValues(t, 64, unsafe.Sizeof(TradeSession{}))
	require.EqualValues(t, 16, unsafe.Sizeof(TradeItem{}))
}

func TestTradeAttachDetachPlayer(t *testing.T) {
	s, freeS := alloc.New(TradeSession{})
	defer freeS()
	other, freeOther := alloc.New(TradeSession{})
	defer freeOther()
	obj, freeObj := alloc.New(Object{})
	defer freeObj()
	ud, freeUD := alloc.New(PlayerUpdateData{})
	defer freeUD()
	obj.UpdateData = unsafe.Pointer(ud)

	// Non-player object: Attach/Detach update Field0, leave Trade70 untouched, Detach returns obj.
	obj.ObjClass = object.ClassMonster
	ud.Trade70 = other
	s.Field0 = 7
	require.Equal(t, unsafe.Pointer(obj), s.DetachPlayer(obj))
	require.EqualValues(t, 0, s.Field0)
	require.Equal(t, other, ud.Trade70)

	s.Field0 = 7
	require.Equal(t, s, s.AttachPlayer(obj))
	require.EqualValues(t, 1, s.Field0)
	require.Equal(t, other, ud.Trade70)

	// Player object pointing to a different session: Detach leaves other session intact.
	obj.ObjClass = object.ClassPlayer
	s.Field0 = 7
	require.Equal(t, unsafe.Pointer(ud), s.DetachPlayer(obj))
	require.EqualValues(t, 0, s.Field0)
	require.Equal(t, other, ud.Trade70)

	// Player object: Attach sets Trade70 = s, Detach clears Trade70 = nil.
	require.Equal(t, s, s.AttachPlayer(obj))
	require.EqualValues(t, 1, s.Field0)
	require.Equal(t, s, ud.Trade70)

	require.Equal(t, unsafe.Pointer(ud), s.DetachPlayer(obj))
	require.EqualValues(t, 0, s.Field0)
	require.Nil(t, ud.Trade70)
}

func TestTradeOfferTotalAndLookup(t *testing.T) {
	s, freeS := alloc.New(TradeSession{})
	defer freeS()
	p1, freeP1 := alloc.New(Object{})
	defer freeP1()
	p2, freeP2 := alloc.New(Object{})
	defer freeP2()
	ud1, freeUD1 := alloc.New(PlayerUpdateData{})
	defer freeUD1()
	p1.ObjClass = object.ClassPlayer
	p1.UpdateData = unsafe.Pointer(ud1)
	s.Player1 = p1
	s.Player2 = p2

	gold1Val, freeG1Val := alloc.New(uint32(100))
	defer freeG1Val()
	gold2Val, freeG2Val := alloc.New(uint32(0xFFFFFFF0))
	defer freeG2Val()
	gold1, freeG1 := alloc.New(Object{})
	defer freeG1()
	gold2, freeG2 := alloc.New(Object{})
	defer freeG2()
	gold1.InitData = unsafe.Pointer(gold1Val)
	gold2.InitData = unsafe.Pointer(gold2Val)
	s.GoldObj1 = gold1
	s.GoldObj2 = gold2

	// Empty offers return gold values directly.
	require.EqualValues(t, 100, s.OfferTotal(p1))
	require.EqualValues(t, uint32(0xFFFFFFF0), s.OfferTotal(p2))

	// Linked offer items with matching net codes, missing items, and uint32 wraparound.
	objA, freeA := alloc.New(Object{})
	defer freeA()
	objB, freeB := alloc.New(Object{})
	defer freeB()
	objC, freeC := alloc.New(Object{})
	defer freeC()
	objA.NetCode = 11
	objB.NetCode = 22
	objC.NetCode = 33

	itA, freeItA := alloc.New(TradeItem{Item: objA, Cost: 50})
	defer freeItA()
	itB, freeItB := alloc.New(TradeItem{Item: objB, Cost: 75})
	defer freeItB()
	itC, freeItC := alloc.New(TradeItem{Item: objC, Cost: 0x20})
	defer freeItC()
	itA.Next = itB
	itB.Prev = itA
	s.Offer1 = itA
	s.Offer2 = itC

	require.EqualValues(t, 225, s.OfferTotal(p1))
	require.EqualValues(t, 0x10, s.OfferTotal(p2)) // 0xFFFFFFF0 + 0x20 wraps modulo 2^32

	// FindByNetCode on nil list, matching head/tail, missing code, and after unlinking.
	var nilItem *TradeItem
	require.Nil(t, nilItem.FindByNetCode(11))
	require.Equal(t, itA, s.Offer1.FindByNetCode(11))
	require.Equal(t, itB, s.Offer1.FindByNetCode(22))
	require.Nil(t, s.Offer1.FindByNetCode(99))

	// Unlink itB from Offer1 and verify lookup and OfferTotal reflect the removal.
	itA.Next = nil
	itB.Prev = nil
	require.Nil(t, s.Offer1.FindByNetCode(22))
	require.EqualValues(t, 150, s.OfferTotal(p1))

	// FindShopTradeItem: nil UpdateData, empty session (nil Trade70), empty shop list, matching item, missing item.
	require.Nil(t, p2.FindShopTradeItem(11))
	require.Nil(t, p1.FindShopTradeItem(11))

	s.AttachPlayer(p1)
	require.Nil(t, p1.FindShopTradeItem(11)) // ShopItems is nil

	s.ShopItems = itA
	itA.Next = itB
	require.Equal(t, objA, p1.FindShopTradeItem(11))
	require.Equal(t, objB, p1.FindShopTradeItem(22))
	require.Nil(t, p1.FindShopTradeItem(33))

	// After detach, session is empty again.
	s.DetachPlayer(p1)
	require.Nil(t, p1.FindShopTradeItem(11))
}

func TestTradeCanAddOffer(t *testing.T) {
	var offer *TradeItem
	candidate := &Object{TypeInd: 5}
	require.True(t, offer.CanAddOffer(candidate))
	for _, id := range []uint16{1, 2, 2, 3} {
		offer = &TradeItem{Item: &Object{TypeInd: id}, Next: offer}
	}
	require.True(t, offer.CanAddOffer(candidate))
	offer = &TradeItem{Item: &Object{TypeInd: 4}, Next: offer}
	require.False(t, offer.CanAddOffer(candidate))
	candidate.TypeInd = 2
	require.True(t, offer.CanAddOffer(candidate))
	for _, class := range []object.Class{object.ClassWand, object.ClassArmor, object.ClassWeapon, object.ClassFlag} {
		candidate.ObjClass = class
		require.False(t, offer.CanAddOffer(candidate), class)
		require.True(t, offer.Next.CanAddOffer(candidate), class)
	}
}
