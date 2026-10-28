package server

// TradeSession mirrors nox_trade_session_t ("TradeSessions" alloc class).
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

// TradeItem mirrors nox_trade_item_t ("TradeItems" alloc class).
type TradeItem struct {
	Item *Object    // 0, 0
	Cost uint32     // 1, 4
	Next *TradeItem // 2, 8
	Prev *TradeItem // 3, 12
}
