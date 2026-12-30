package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func TestGlobals294PathAndShopPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	t.Cleanup(s.Walls.Reset)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	setGameFlags(t, 1)

	// 1. sub_50D2A0: writes target (x,y) to MonsterUpdateData words 92, 93, clears word 91, stores result at word 74.
	{
		mon, freeMon := alloc.New(server.Object{})
		defer freeMon()
		mon.ObjClass = object.ClassMonster
		ud, freeUD := alloc.New(server.MonsterUpdateData{})
		defer freeUD()
		mon.UpdateData = unsafe.Pointer(ud)
		ud.Field91 = 99
		pt, freePt := alloc.New([2]float32{})
		defer freePt()
		*pt = [2]float32{123.5, 456.25}

		res := ctest_sub_50D2A0(int32(uintptr(unsafe.Pointer(mon))), int32(uintptr(unsafe.Pointer(pt))))
		require.Equal(t, math.Float32bits(123.5), ldU32(unsafe.Pointer(ud), 92*4))
		require.Equal(t, math.Float32bits(456.25), ldU32(unsafe.Pointer(ud), 93*4))
		require.Equal(t, uint32(0), ud.Field91)
		require.Equal(t, uint32(res), ud.Field74)
	}

	// 2. sub_50D2E0: arrival at last waypoint clears Field74 and returns 1; arrival at intermediate advances Field91.
	{
		mon, freeMon := alloc.New(server.Object{})
		defer freeMon()
		mon.ObjClass = object.ClassMonster
		ud, freeUD := alloc.New(server.MonsterUpdateData{})
		defer freeUD()
		mon.UpdateData = unsafe.Pointer(ud)
		mon.PosVec = types.Pointf{X: 100, Y: 200}

		wp0, freeWp0 := alloc.Calloc(1, 64)
		defer freeWp0()
		stF32(wp0, 8, 102.0) // close to (100, 200): dx^2+dy^2 = 4 < 64
		stF32(wp0, 12, 200.0)
		wp1, freeWp1 := alloc.Calloc(1, 64)
		defer freeWp1()
		stF32(wp1, 8, 500.0)
		stF32(wp1, 12, 600.0)

		monsterWaypoints((*server.MonsterUpdateData)(unsafe.Pointer(ud)))[0] = uint32(uintptr(wp0))
		monsterWaypoints((*server.MonsterUpdateData)(unsafe.Pointer(ud)))[1] = uint32(uintptr(wp1))

		// Case A: single waypoint already within radius -> clears Field74, returns 1.
		ud.Field74 = 1
		ud.Field91 = 0
		ud.Field2 = 0
		require.Equal(t, int32(1), ctest_sub_50D2E0(int32(uintptr(unsafe.Pointer(mon)))))
		require.Equal(t, uint32(0), ud.Field74)

		// Case B: two waypoints, at wp0 -> advances Field91 to 1, calls detailed path (setting Field2=2),
		// copies wp1 pos into last path slot Path[Field2-1] when Field284==0, and runs creatureActuallyMove.
		ud.Field74 = 2
		ud.Field91 = 0
		ud.Field2 = 0
		ud.Field67 = 0
		stU8(unsafe.Pointer(ud), 284, 0)
		mdef, freeMdef := alloc.New(server.MonsterDef{})
		defer freeMdef()
		stF32(unsafe.Pointer(mdef), 24*4, 2.0) // run speed multiplier
		ud.MonsterDef = mdef
		ud.StatusFlags = 0x4000
		mon.SpeedCur = 3.0
		oldDP := testDetailedPath
		testDetailedPath = func(obj *server.Object, p *types.Pointf) {
			u := obj.UpdateDataMonster()
			u.Field2 = 2
			u.Path[0] = types.Pointf{X: 200, Y: 200}
			u.Path[1] = types.Pointf{X: 250, Y: 250}
		}
		defer func() { testDetailedPath = oldDP }()
		_ = ctest_sub_50D2E0(int32(uintptr(unsafe.Pointer(mon))))
		require.Equal(t, uint32(1), ud.Field91)
		require.Equal(t, types.Pointf{X: 500, Y: 600}, ud.Path[1])
		require.Greater(t, mon.ForceVec.X, float32(0))
		testDetailedPath = oldDP

		// Case C: Field74==0, Field2==1 with target already within radius 8, Field284==2 -> actuallyMove returns 1, sub_50D2E0 returns 1.
		ud.Field74 = 0
		ud.Field2 = 1
		ud.Field67 = 0
		ud.Path[0] = types.Pointf{X: 101.0, Y: 200.0}
		stU8(unsafe.Pointer(ud), 284, 2)
		require.Equal(t, int32(1), ctest_sub_50D2E0(int32(uintptr(unsafe.Pointer(mon)))))
		require.Equal(t, uint32(0), ud.Field2)
	}

	// 3. nox_xxx_shopGetItemCost_50E3D0: verifies modifier prices, ammo/charge/health scaling, shop buy/sell multipliers, quest respawn floor.
	{
		shopkeeper, freeSK := alloc.New(server.Object{})
		defer freeSK()
		skInit, freeSKInit := alloc.New(server.ShopkeeperInitData{})
		defer freeSKInit()
		shopkeeper.InitData = unsafe.Pointer(skInit)
		// ShopkeeperInitData float32[429] = buy multiplier (offset 1716), float32[430] = sell multiplier (offset 1720).
		stF32(unsafe.Pointer(skInit), 429*4, 1.5)
		stF32(unsafe.Pointer(skInit), 430*4, 0.5)

		buyer, freeBuyer := alloc.New(server.Object{})
		defer freeBuyer()
		buyer.ObjClass = object.Class(4)

		sess, freeSess := alloc.Calloc(1, 64)
		defer freeSess()
		stU32(sess, 8, uint32(uintptr(unsafe.Pointer(buyer))))       // Player1
		stU32(sess, 12, uint32(uintptr(unsafe.Pointer(shopkeeper)))) // Player2
		stU32(sess, 16, 1)                                           // IsShop = 1

		item, freeItem := alloc.New(server.Object{})
		defer freeItem()
		item.Worth = 100
		item.ObjClass = object.Class(0x1000000)  // weapon
		item.ObjSubClass = object.SubClass(0x02) // ammo weapon
		item.TypeInd = 1

		mods, freeMods := alloc.New(server.ModifierInitData{})
		defer freeMods()
		m0, freeM0 := alloc.New(server.ModifierEff{})
		defer freeM0()
		m0.Price20 = 40
		mods.Modifiers[0] = m0
		item.InitData = unsafe.Pointer(mods)

		ammo, freeAmmo := alloc.New(mapAmmoUse{})
		defer freeAmmo()
		// First exercise the ammo scaling path (Field2 == 0).
		*ammo = mapAmmoUse{Field0: 20, Field1: 10, Field2: 0}
		item.UseData.Ptr = unsafe.Pointer(ammo)

		hp, freeHP := alloc.New(server.HealthData{})
		defer freeHP()
		*hp = server.HealthData{Cur: 50, Max: 100}
		item.HealthData = hp

		itemUpd, freeItemUpd := alloc.New(mapItemUpdate{})
		defer freeItemUpd()
		item.UpdateData = unsafe.Pointer(itemUpd)

		itemArg := unsafe.Pointer(item)
		_ = ctest_nox_xxx_shopGetItemCost_50E3D0(1, (*server.TradeSession)(sess), (*server.Object)(itemArg))
		// Non-ammo (Field2 == 1): base=100 + mod=40 -> 140, scaled by hp (0.5) & 1.5 buy multiplier -> 105.
		ammo.Field2 = 1
		costBuy := ctest_nox_xxx_shopGetItemCost_50E3D0(1, (*server.TradeSession)(sess), (*server.Object)(itemArg))
		require.Equal(t, int32(105), costBuy)

		// Sell mode (a1=0): applies sell multiplier 0.5 at offset 430*4 -> 35.
		costSell := ctest_nox_xxx_shopGetItemCost_50E3D0(0, (*server.TradeSession)(sess), (*server.Object)(itemArg))
		require.Equal(t, int32(35), costSell)

		// Staff charge scaling (ObjClass 0x1000, ObjSubClass 0x47F0000).
		item.ObjClass = object.Class(0x1000)
		item.ObjSubClass = object.SubClass(0x10000)
		wu, freeWU := alloc.New(mapWeaponUse{})
		defer freeWU()
		*wu = mapWeaponUse{Current: 5, Limit: 10}
		item.UseData.Ptr = unsafe.Pointer(wu)
		costStaff := ctest_nox_xxx_shopGetItemCost_50E3D0(1, (*server.TradeSession)(sess), (*server.Object)(itemArg))
		require.Greater(t, costStaff, int32(0))

		// Quest respawned item sell floor: Flag 4096 + a1==0 + UpdateData[4]&1 -> returns 1.
		setGameFlags(t, 4096)
		itemUpd.Field4 = 1
		costQuestRespawn := ctest_nox_xxx_shopGetItemCost_50E3D0(0, (*server.TradeSession)(sess), (*server.Object)(itemArg))
		require.Equal(t, int32(1), costQuestRespawn)
		setGameFlags(t, 1)
	}

	// 4. sub_50FB90: P2P early-return when both players have class & 4; shop gold balancing when one is non-player.
	{
		p1, freeP1 := alloc.New(server.Object{})
		defer freeP1()
		p2, freeP2 := alloc.New(server.Object{})
		defer freeP2()
		p1.ObjClass = object.Class(4)
		p2.ObjClass = object.Class(4)

		g1, freeG1 := alloc.New(server.Object{})
		defer freeG1()
		g1Init, freeG1Init := alloc.New(server.GoldInitData{})
		defer freeG1Init()
		g1.InitData = unsafe.Pointer(g1Init)

		g2, freeG2 := alloc.New(server.Object{})
		defer freeG2()
		g2Init, freeG2Init := alloc.New(server.GoldInitData{})
		defer freeG2Init()
		g2.InitData = unsafe.Pointer(g2Init)

		sess, freeSess := alloc.Calloc(1, 64)
		defer freeSess()
		stU32(sess, 8, uint32(uintptr(unsafe.Pointer(p1))))
		stU32(sess, 12, uint32(uintptr(unsafe.Pointer(p2))))
		stU32(sess, 48, uint32(uintptr(unsafe.Pointer(g1))))
		stU32(sess, 52, uint32(uintptr(unsafe.Pointer(g2))))

		// Both players -> returns 4 immediately without modifying gold objects.
		g1Init.Amount = 77
		res := ctest_sub_50FB90((*server.TradeSession)(sess))
		require.Equal(t, uintptr(4), uintptr(res))
		require.Equal(t, uint32(77), g1Init.Amount)

		// Make p2 a shopkeeper (class 0) and p1 have PlayerUpdateData so tradeSend succeeds on accept.
		p1.ObjClass = 0
		p2.ObjClass = 0
		p1ud, freeP1UD := alloc.New(server.PlayerUpdateData{})
		defer freeP1UD()
		p1ud.Player = s.Players.NewRaw(99)
		p1.UpdateData = unsafe.Pointer(p1ud)
		p2ud, freeP2UD := alloc.New(server.PlayerUpdateData{})
		defer freeP2UD()
		p2ud.Player = s.Players.NewRaw(98)
		p2.UpdateData = unsafe.Pointer(p2ud)
		g1Init.Amount = 50
		g2Init.Amount = 60
		_ = ctest_sub_50FB90((*server.TradeSession)(sess))
		require.Equal(t, uint32(0), g1Init.Amount)
		require.Equal(t, uint32(0), g2Init.Amount)

		// Test nox_xxx_tradeAccept_50F5A0 with non-player participants (avoids netSend while exercising accept1/accept2/reset).
		stU32(sess, 16, 1) // is_shop = 1
		stU32(sess, 24, 0) // accept1
		stU32(sess, 28, 0) // accept2
		ctest_nox_xxx_tradeAccept_50F5A0((*server.TradeSession)(sess), (*server.Object)(unsafe.Pointer(p1)))
		require.Equal(t, uint32(1), ldU32(sess, 24))
		require.Equal(t, uint32(0), ldU32(sess, 28))
		g1Init.Amount = 25
		g2Init.Amount = 35
		ctest_nox_xxx_tradeAccept_50F5A0((*server.TradeSession)(sess), (*server.Object)(unsafe.Pointer(p2)))
		require.Equal(t, uint32(0), g1Init.Amount)
		require.Equal(t, uint32(0), g2Init.Amount)
		require.Equal(t, uint32(0), ldU32(sess, 40))
		require.Equal(t, uint32(0), ldU32(sess, 44))
	}

	// 5. sub_5108D0: repair cost check for damaged item (HealthData Cur < Max) vs full-health item.
	{
		pl := s.Players.NewRaw(1)
		holder, freeHolder := alloc.New(server.Object{})
		defer freeHolder()
		hud, freeHUD := alloc.New(server.PlayerUpdateData{})
		defer freeHUD()
		hud.Player = pl
		holder.UpdateData = unsafe.Pointer(hud)

		item, freeItem := alloc.New(server.Object{})
		defer freeItem()
		item.NetCode = 88
		item.Worth = 200
		hp, freeHP := alloc.New(server.HealthData{})
		defer freeHP()
		*hp = server.HealthData{Cur: 40, Max: 100}
		item.HealthData = hp
		holder.InvFirstItem = item

		// Damaged item triggers repair cost send path.
		_ = ctest_sub_5108D0((*server.Object)(unsafe.Pointer(holder)), nil, 88)
		// Full health item hits the non-damaged sound path and returns item.
		hp.Cur = 100
		got := ctest_sub_5108D0((*server.Object)(unsafe.Pointer(holder)), nil, 88)
		require.Equal(t, unsafe.Pointer(item), got)
	}
}
