package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the units of players (to count them, and open the doors of the quest), and of the
// items of shops, ported to Go. They keep their C names and signatures, for the C code that calls
// them.

func nox_xxx_player_4E3CE0() int32 {
	// The count of the units of players (of 1 at 4792), but the observer of a server of no
	// rendering.
	var n int32
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		pi := unitPlayerInfo((*server.Object)(unsafe.Pointer(u)))
		if (!nox_common_gameFlags_check_40A5C0(1) || !noxflags.HasEngine(noxflags.EngineNoRendering) ||
			pi.PlayerInd != 31) && pi.Field4792 == 1 {
			n++
		}
	}
	return n
}

func sub_4D71F0() uint32 {
	// Opens the doors of the quest, 9000 frames since dword_5d4594_1556136, for a unit of a player
	// (of a value at 308) of 2 players or more.
	since := uint32(dword_5d4594_1556136)
	if since == 0 || gameFrame()-since < 0x2328 {
		return uint32(since)
	}
	u := nox_xxx_getFirstPlayerUnit_4DA7C0()
	if u == nil {
		return 0
	}
	found := false
	for ; u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		if asPlayerUpdate(AsObjectP(unsafe.Pointer(u)).UpdateData).Field77 != nil {
			found = true
		}
	}
	if !found {
		return 0
	}
	n := nox_xxx_player_4E3CE0()
	if uint32(n) <= 1 {
		return uint32(n)
	}
	sub_4D71E0(0)
	if res := sub_4D72C0(); res != 0 {
		return uint32(res)
	}
	sub_4D72B0(1)
	return uint32(sub_4D7280(255, int8(sub_4D72C0())))
}

func sub_50E7A0(a1 *server.TradeSession, a2 *server.Object) int32 {
	// Removes the item a2 from the shop, reporting it to its player, and frees it.
	v := a1.ShopItems
	for v != nil && v.Item != a2 {
		v = v.Next
	}
	if v == nil {
		return 0
	}
	if v.Next != nil {
		v.Next.Prev = v.Prev
	}
	if v.Prev != nil {
		v.Prev.Next = v.Next
	}
	if v == a1.ShopItems {
		a1.ShopItems = v.Next
	}
	pl := a1.Player1
	if pl.ObjClass&4 == 0 {
		pl = a1.Player2
	}
	sub_50E820(pl, v.Item)
	alloc.AsClass(nox_alloc_tradeItems_2386496).FreeObjectFirst(unsafe.Pointer(v))
	return 1
}
