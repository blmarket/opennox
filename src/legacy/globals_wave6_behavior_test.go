package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

type testServerW6 struct {
	testServerBehavior
}

func (*testServerW6) ObjectDeleteLast(*server.Object) {}
func (*testServerW6) SwitchMap(string)                {}

type testClientW6 struct {
	*testClient275
	lightBuf []uint32
}

func (c *testClientW6) Sub469920(p types.Point) []uint32 { return c.lightBuf }

func TestIgnoredTradeAndDropAllPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(100)
	s.Walls.Init()
	t.Cleanup(s.Walls.Reset)
	ts := &testServerW6{testServerBehavior: testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}, h: sha1.New()}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	newTestNet(t)
	newTestNetList(t, s)

	// 1. globals285.go:903 — sub_510640_trade successful purchase returns uintptr(1).
	{
		setGameFlags(t, 1|4096)
		g552 := cvar(ctestvar_dword_5d4594_2386552_w6()).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 2386520), 32).restored(t)
		stU32(g552.ptr(0), 0, 999)
		*memmap.PtrUint32(0x5D4594, 2386520) = 999
		*memmap.PtrUint32(0x5D4594, 2386532) = 77  // matches sub_510540 (ankh) so sub_50E7A0 is skipped
		*memmap.PtrUint32(0x5D4594, 2386536) = 999 // non-zero so sub_5105D0 skips lookup and returns 0

		pl := s.Players.NewRaw(1)
		pl.NetCodeVal = 500
		pl.GoldVal = 200
		buyer, freeBuyer := alloc.New(server.Object{})
		defer freeBuyer()
		buyer.ObjClass = object.ClassPlayer
		buyer.NetCode = 500
		ud, freeUD := alloc.New(server.PlayerUpdateData{})
		defer freeUD()
		ud.Player = pl
		buyer.UpdateData = unsafe.Pointer(ud)
		pl.PlayerUnit = buyer

		shopkeeper, freeSK := alloc.New(server.Object{})
		defer freeSK()
		skInit, freeSKInit := alloc.New(server.ShopkeeperInitData{})
		defer freeSKInit()
		stF32(unsafe.Pointer(skInit), 429*4, 1.0) // buy mult
		stF32(unsafe.Pointer(skInit), 430*4, 0.5) // sell mult
		shopkeeper.InitData = unsafe.Pointer(skInit)

		item, freeItem := alloc.New(server.Object{})
		defer freeItem()
		item.TypeInd = 77
		item.ObjClass = object.ClassFood
		item.Worth = 20

		shopNode, freeNode := alloc.New(server.TradeItem{
			Item: item,
		})
		defer freeNode()

		sess, freeSess := alloc.New(server.TradeSession{
			Player1:   buyer,
			Player2:   shopkeeper,
			IsShop:    1,
			ShopItems: shopNode,
		})
		defer freeSess()

		res := unsafe.Pointer(sub_510640_trade(buyer, sess, 77, (*float32)(unsafe.Pointer(uintptr(1)))))
		require.Equal(t, unsafe.Pointer(uintptr(1)), res)
		require.Less(t, pl.GoldVal, uint32(200))
	}

	// 2. globals344.go:488 — nox_xxx_dropAllItems_4EDA40 fallback loop when spiral trace rays fail (out-of-bounds origin).
	{
		holder, freeHolder := alloc.New(server.Object{})
		defer freeHolder()
		holder.PosVec = types.Pointf{X: -100, Y: -100} // wx1 < 0 -> every MapTraceRay returns false -> hits fallback loop L479-488!
		holder.ObjClass = object.ClassMonster

		it, freeIt := alloc.New(server.Object{})
		defer freeIt()
		it.ObjClass = object.ClassFood
		it.Shape.Circle.R = 10
		it.InvHolder = holder
		holder.InvFirstItem = it

		_ = ctest_w6_nox_xxx_dropAllItems_4EDA40(unsafe.Pointer(holder))
	}
}

func TestGlobals302ScoreboardAndInventoryPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(200)
	ts := &testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()

	tg := newTestGUI(t)
	var drawCalls []any
	r201 := &testRender201{calls: &drawCalls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := &client.Client{GUI: tg.g, Server: s}
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         strman.New(),
		calls:      &drawCalls,
	}
	oldGetClient := GetClient
	GetClient = func() Client { return rc }
	defer func() { GetClient = oldGetClient }()

	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	newTestNet(t)
	newTestNetList(t, s)
	stub94 := ctest_stub94_ptr()

	// 1. sub_46DCC0 (6 sites), sub_46E4E0 (4 sites), sub_46FFD0 (10 sites).
	{
		_ = cvar(ctestvar_dword_5d4594_1090120_w6()).restored(t)
		_ = cvar(ctestvar_nox_player_netCode_302()).restored(t)
		_ = cvar(ctestvar_dword_587000_145672_w6()).restored(t)
		_ = cvar(ctestvar_dword_587000_145664_w6()).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1084132), 6000).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1090056), 64).restored(t)

		setGameFlags(t, 1|0x2000|noxflags.GameModeCoopTeam)
		tm1 := s.Teams.Create(1)
		tm2 := s.Teams.Create(2)
		tm1.Lessons = 5
		tm2.Lessons = 10
		stU8(unsafe.Pointer(tm1), 56, 1)
		stU8(unsafe.Pointer(tm2), 56, 2)

		pl1 := s.Players.NewRaw(1)
		pl1.NetCodeVal = 701
		pl1.Lessons = 12
		pl1.Field2108 = 4
		pl1.Field2140 = 3
		pl1.Field4792 = 1
		pl1.Field2282 = 30
		stU16(unsafe.Pointer(pl1), 1074*2, 2)
		stU8(unsafe.Pointer(pl1), 4816, 7)
		stU8(unsafe.Pointer(pl1), 4824, 1) // silver key
		stU8(unsafe.Pointer(pl1), 4825, 1) // gold key

		pl2 := s.Players.NewRaw(2)
		pl2.NetCodeVal = 702
		pl2.Lessons = 3
		pl2.Field2108 = 0
		pl2.Field2140 = 8
		pl2.Field3680 = 1 // observer
		pl2.Field4792 = 1
		pl2.Field2282 = 60

		// Mode 5 (Quest/rank sort)
		g120 := cvar(ctestvar_dword_5d4594_1090120_w6())
		stU32(g120.ptr(0), 0, 5)
		ctest_w6_sub_46DCC0()
		require.Equal(t, uint8(2), memmap.Uint8(0x5D4594, 1090117))

		// Mode 1024 (Elimination / low-score sort)
		stU32(g120.ptr(0), 0, 0)
		setGameFlags(t, 1|1024)
		ctest_w6_sub_46DCC0()
		require.Equal(t, uint8(2), memmap.Uint8(0x5D4594, 1090117))
		require.Equal(t, uint8(2), memmap.Uint8(0x5D4594, 1090116))

		// Default mode -> delegates to sub_46E4E0 (high-score sort)
		setGameFlags(t, 1|0x2000)
		ctest_w6_sub_46DCC0()
		require.Equal(t, uint8(2), memmap.Uint8(0x5D4594, 1090117))
		require.Equal(t, uint32(701), memmap.Uint32(0x5D4594, 1084192))

		// sub_46FFD0: renders rows + silver & gold key icons + tracks local player netCode.
		gNC := cvar(ctestvar_nox_player_netCode_302())
		stU32(gNC.ptr(0), 0, 701)

		mkRankWin := func() *gui.Window {
			w := newFakeGUIWin(t, 500, stub94)
			wd, freeWD := alloc.Calloc(32, 4)
			t.Cleanup(freeWD)
			stU16(wd, 1*2, 12) // lineH
			stU16(wd, 23*2, 3) // row idx
			stU32(unsafe.Pointer(w), 8*4, uint32(uintptr(wd)))
			return w
		}
		for _, off := range []uintptr{1090060, 1090068, 1090076, 1090084, 1090092} {
			*memmap.PtrUint32(0x5D4594, off) = uint32(uintptr(unsafe.Pointer(mkRankWin())))
		}
		ctest_stub94_reset(0)
		gotRows := ctest_w6_sub_46FFD0()
		require.Equal(t, uint8(2), gotRows)
		g664 := cvar(ctestvar_dword_587000_145664_w6())
		require.Equal(t, uint32(1), ldU32(g664.ptr(0), 0))
	}

	// 2. sub_470F40_draw (9 sites): exercises meter ratio <256, ==0, and >=256 durability coloring.
	{
		arr := cvar(ctestvar_nox_windows_arr_302()).restored(t)
		_ = cvar(ctestvar_qword_581450_9544_w6()).restored(t)
		_ = cvar(memmap.PtrOff(0x581450, 9608), 8).restored(t)
		_ = cvar(memmap.PtrOff(0x85B3FC, 940), 4).restored(t)

		// Entry 4 in nox_windows_arr_1093036 (sizeof nox_window_yyy = 20 bytes: win, f1, f2, f3, f4)
		win := newFakeGUIWin(t, 4, stub94)
		stU32(unsafe.Pointer(win), 2*4, 50) // width
		stU32(unsafe.Pointer(win), 3*4, 50) // height
		stU32(unsafe.Pointer(win), 8*4, 4)  // widget_data = index 4

		base4 := arr.ptr(4 * 20)
		stU32(base4, 0, uint32(uintptr(unsafe.Pointer(win))))
		stU32(base4, 12, 0x112233) // field_3 base color

		// Case A: field_2 == 0 -> skips overlay, sets field_4 = field_3.
		stU32(base4, 4, 10)
		stU32(base4, 8, 0)
		require.Equal(t, int32(1), ctest_w6_sub_470F40_draw((*nox_window)(unsafe.Pointer(win))))
		require.Equal(t, uint32(0x112233), ldU32(base4, 16))

		// Case B: 0 < ratio < 256 -> draws alpha pie overlay.
		stU32(base4, 4, 1)
		stU32(base4, 8, 4)
		require.Equal(t, int32(1), ctest_w6_sub_470F40_draw((*nox_window)(unsafe.Pointer(win))))

		// Case C: ratio >= 256 with sub_4678D0 returning nil -> v18 = 0.
		stU32(base4, 4, 10)
		stU32(base4, 8, 10)
		require.Equal(t, int32(1), ctest_w6_sub_470F40_draw((*nox_window)(unsafe.Pointer(win))))
	}

	// 3. sub_467980 (5 sites), nox_client_invAlterWeapon_4672C0 (3 sites), nox_xxx_cmdSayDo_46A4B0 (2 sites), sub_46A820 (1 site).
	{
		invGrid := cvar(ctestvar_invGrid_301()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1049864_301()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062480_301()).restored(t)
		g508 := cvar(ctestvar_dword_5d4594_1062508_301()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062512_301()).restored(t)
		g528 := cvar(ctestvar_dword_5d4594_1062528_w6()).restored(t)
		g524 := cvar(ctestvar_dword_5d4594_1062524_w6()).restored(t)
		g468 := cvar(ctestvar_dword_5d4594_1062468_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062516_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062520_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062488_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062492_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062496_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062552_w6()).restored(t)
		g184 := cvar(ctestvar_dword_587000_136184_w6()).restored(t)
		_ = cvar(ctestvar_array_5D4594_1049872_w6()).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1049868), 8).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1062536), 16).restored(t)

		w508 := newFakeGUIWin(t, 9101, stub94)
		wd508, freeWD508 := alloc.Calloc(8, 4)
		defer freeWD508()
		stU32(wd508, 4, 850)
		stU32(unsafe.Pointer(w508), 8*4, uint32(uintptr(wd508)))
		w528 := newFakeGUIWin(t, 9106, stub94)
		w524 := newFakeGUIWin(t, 9108, stub94)
		w468 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		stU32(unsafe.Pointer(w468), 0, 9100)
		stU32(unsafe.Pointer(w468), 94*4, uint32(uintptr(stub94)))
		stU32(g508.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w508))))
		stU32(g528.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w528))))
		stU32(g524.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w524))))
		stU32(g468.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w468))))

		// Seed cell 0 non-zero fields (without drawable ptr so delete is skipped) and verify sub_467980 clears them.
		stU8(invGrid.ptr(0), 140, 2)
		stU32(invGrid.ptr(0), 33*4, 1)
		stU32(invGrid.ptr(0), 34*4, 1)
		ctest_w6_sub_467980()
		require.Equal(t, uint8(0), ldU8(invGrid.ptr(0), 140))
		require.Equal(t, uint32(0), ldU32(invGrid.ptr(0), 33*4))
		require.Equal(t, uint32(0), ldU32(invGrid.ptr(0), 34*4))
		require.Equal(t, int32(-225), int32(ldU32(g184.ptr(0), 0)))
		require.Equal(t, uint32(9105), ldU32(unsafe.Pointer(w528), 0))
		require.Equal(t, uint32(9107), ldU32(unsafe.Pointer(w524), 0))

		// nox_client_invAlterWeapon_4672C0: swaps to alt weapon cell and updates drawable NetCode32.
		oldDrag := Nox_xxx_cursorSetDraggedItem_477690
		Nox_xxx_cursorSetDraggedItem_477690 = func(*client.Drawable) {}
		defer func() { Nox_xxx_cursorSetDraggedItem_477690 = oldDrag }()
		_ = cvar(memmap.PtrOff(0x852978, 8), 4).restored(t)
		g2576 := cvar(ctestvar_dword_8531A0_2576_298()).restored(t)
		g480 := cvar(ctestvar_dword_5d4594_1062480_301()).restored(t)
		pDr, freePDr := alloc.New(client.Drawable{})
		defer freePDr()
		*memmap.PtrUint32(0x852978, 8) = uint32(uintptr(unsafe.Pointer(pDr)))
		plInfo, freePlInfo := alloc.Calloc(1, 64)
		defer freePlInfo()
		stU32(g2576.ptr(0), 0, uint32(uintptr(plInfo)))

		altDr, freeAltDr := alloc.New(client.Drawable{})
		defer freeAltDr()
		altCell, freeAltCell := alloc.Calloc(4, 4)
		defer freeAltCell()
		stU32(altCell, 0, uint32(uintptr(unsafe.Pointer(altDr))))
		stU32(altCell, 4, 0x4455)
		stU32(g480.ptr(0), 0, uint32(uintptr(altCell)))
		ctest_nox_client_invAlterWeapon_4672C0()
		require.Equal(t, uint32(0x4455), altDr.NetCode32)

		// sub_46A820 (msg 16415) -> calls nox_xxx_cmdSayDo_46A4B0 when text[526] != 0.
		g864 := cvar(ctestvar_dword_5d4594_1064864_w6()).restored(t)
		chatBuf, freeChat := alloc.Calloc(528, 2)
		defer freeChat()
		stU16(chatBuf, 0, 'H')
		stU16(chatBuf, 2, 'i')
		stU16(chatBuf, 526*2, 1)
		stU32(g864.ptr(0), 0, uint32(uintptr(chatBuf)))
		require.Equal(t, int32(0), ctest_sub_46A820(0, 16415, 0, 0))
	}
}

func TestGlobals276And278And301And303Wave6PointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(150)
	s.Types.Free()
	t.Cleanup(s.Types.Free)
	ts := &testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()

	tg := newTestGUI(t)
	var drawCalls []any
	r201 := &testRender201{calls: &drawCalls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := &client.Client{GUI: tg.g, Server: s}
	lightBuf, freeLight := alloc.Make([]uint32{}, 3)
	defer freeLight()
	lightBuf[0], lightBuf[1], lightBuf[2] = 0xFF, 0xFF, 0xFF
	rc := &testClientW6{
		testClient275: &testClient275{
			testClient: &testClient{c: cl},
			r:          &testRender275{testRender201: r201},
			sm:         strman.New(),
			calls:      &drawCalls,
		},
		lightBuf: lightBuf,
	}
	oldGetClient := GetClient
	GetClient = func() Client { return rc }
	defer func() { GetClient = oldGetClient }()
	stub94 := ctest_stub94_ptr()

	// 1. globals276: nox_xxx_itemGetName_4E77E0_obj_util (8 sites) — weapon + cloth + all 4 modifiers m0..m3.
	{
		oldW := s.Modif.Dword_5d4594_251600
		oldA := s.Modif.Dword_5d4594_251608
		defer func() {
			s.Modif.Dword_5d4594_251600 = oldW
			s.Modif.Dword_5d4594_251608 = oldA
		}()

		wSword, freeSword := alloc.CString16("Sword")
		defer freeSword()
		wHelm, freeHelm := alloc.CString16("Helm")
		defer freeHelm()
		wM0, freeM0 := alloc.CString16("Fire")
		defer freeM0()
		wM1, freeM1 := alloc.CString16("Steel")
		defer freeM1()
		wM2, freeM2 := alloc.CString16("OfPower")
		defer freeM2()
		wM3, freeM3 := alloc.CString16("Vamp")
		defer freeM3()

		wDef, freeWDef := alloc.New(server.Modifier{})
		defer freeWDef()
		wDef.TypeInd = 101
		stU32(unsafe.Pointer(wDef), 2*4, uint32(uintptr(unsafe.Pointer(wSword))))
		s.Modif.Dword_5d4594_251600 = wDef

		aDef, freeADef := alloc.New(server.Modifier{})
		defer freeADef()
		aDef.TypeInd = 102
		stU32(unsafe.Pointer(aDef), 2*4, uint32(uintptr(unsafe.Pointer(wHelm))))
		s.Modif.Dword_5d4594_251608 = aDef

		mkMod := func(offIdx int, sPtr unsafe.Pointer) *server.ModifierEff {
			m, freeM := alloc.New(server.ModifierEff{})
			t.Cleanup(freeM)
			stU32(unsafe.Pointer(m), offIdx*4, uint32(uintptr(sPtr)))
			return m
		}
		initData, freeInit := alloc.New(server.ModifierInitData{})
		defer freeInit()
		initData.Modifiers[0] = mkMod(2, unsafe.Pointer(wM0))
		initData.Modifiers[1] = mkMod(2, unsafe.Pointer(wM1))
		initData.Modifiers[2] = mkMod(2, unsafe.Pointer(wM2))
		initData.Modifiers[3] = mkMod(3, unsafe.Pointer(wM3))

		// Weapon (0x1000000) with all 4 modifiers.
		wpn, freeWpn := alloc.New(server.Object{})
		defer freeWpn()
		wpn.ObjClass = object.ClassWeapon
		wpn.TypeInd = 101
		wpn.InitData = unsafe.Pointer(initData)
		resW := ctest_nox_xxx_itemGetName_4E77E0_obj_util(int32(uintptr(unsafe.Pointer(wpn))))
		require.Equal(t, "Fire Steel Sword OfPower Vamp", alloc.GoString16((*uint16)(resW)))

		// Armor (0x2000000) with all 4 modifiers.
		arm, freeArm := alloc.New(server.Object{})
		defer freeArm()
		arm.ObjClass = object.ClassArmor
		arm.TypeInd = 102
		arm.InitData = unsafe.Pointer(initData)
		resA := ctest_nox_xxx_itemGetName_4E77E0_obj_util(int32(uintptr(unsafe.Pointer(arm))))
		require.Equal(t, "Fire Steel Helm OfPower Vamp", alloc.GoString16((*uint16)(resA)))

		// Missing def fallback (v4 == nil): register a dummy ObjectType so nox_xxx_getUnitName_4E39D0 resolves ID().
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "DummyArmorW6"}))
		arm.TypeInd = uint16(s.Types.IndByID("DummyArmorW6"))
		require.NotNil(t, ctest_nox_xxx_itemGetName_4E77E0_obj_util(int32(uintptr(unsafe.Pointer(arm)))))

		// Non-equip fallback.
		arm.ObjClass = object.ClassFood
		require.NotNil(t, ctest_nox_xxx_itemGetName_4E77E0_obj_util(int32(uintptr(unsafe.Pointer(arm)))))
	}

	// 2. globals278: sub_454740 (12 sites), sub_4AD840 (all 5 flags), nox_thing_door_draw (2 sites).
	{
		_ = cvar(ctest_w6_sub_416640(), 192).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045516_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045584_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045588_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045556_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045520_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045552_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045532_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045528_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1045596_278()), 4).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1045524), 4).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1045568), 8).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1045592), 4).restored(t)

		parent := newFakeGUIWin(t, 10100, stub94)
		c136 := newFakeGUIWin(t, 10136, stub94)
		c124 := newFakeGUIWin(t, 10124, stub94)
		c206 := newFakeGUIWin(t, 10206, stub94)
		c207 := newFakeGUIWin(t, 10207, stub94)
		attachFakeChildren(parent, c136, c124, c206, c207)

		w584 := newFakeGUIWin(t, 10140, stub94)
		w588 := newFakeGUIWin(t, 10141, stub94)
		w568 := newFakeGUIWin(t, 10142, stub94)
		w572 := newFakeGUIWin(t, 10143, stub94)
		w556 := newFakeGUIWin(t, 10144, stub94)
		w524 := newFakeGUIWin(t, 10145, stub94)
		w520 := newFakeGUIWin(t, 10146, stub94)
		w532 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		w528 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		w592 := newFakeGUIWin(t, 10149, stub94)
		w552 := newFakeGUIWin(t, 10150, stub94)
		wd552, freeWD552 := alloc.Calloc(16, 4)
		defer freeWD552()
		arr552, freeArr552 := alloc.Calloc(8, 4)
		defer freeArr552()
		stU32(wd552, 12*4, uint32(uintptr(arr552)))
		stU32(unsafe.Pointer(w552), 8*4, uint32(uintptr(wd552)))

		*ctestvar_dword_5d4594_1045516_278() = uint32(uintptr(unsafe.Pointer(parent)))
		*ctestvar_dword_5d4594_1045584_278() = uint32(uintptr(unsafe.Pointer(w584)))
		*ctestvar_dword_5d4594_1045588_278() = uint32(uintptr(unsafe.Pointer(w588)))
		*memmap.PtrUint32(0x5D4594, 1045568) = uint32(uintptr(unsafe.Pointer(w568)))
		*memmap.PtrUint32(0x5D4594, 1045572) = uint32(uintptr(unsafe.Pointer(w572)))
		*ctestvar_dword_5d4594_1045556_278() = uint32(uintptr(unsafe.Pointer(w556)))
		*memmap.PtrUint32(0x5D4594, 1045524) = uint32(uintptr(unsafe.Pointer(w524)))
		*ctestvar_dword_5d4594_1045520_278() = uint32(uintptr(unsafe.Pointer(w520)))
		*ctestvar_dword_5d4594_1045552_278() = uint32(uintptr(unsafe.Pointer(w552)))
		*ctestvar_dword_5d4594_1045532_278() = uint32(uintptr(unsafe.Pointer(w532)))
		*ctestvar_dword_5d4594_1045528_278() = uint32(uintptr(unsafe.Pointer(w528)))
		*memmap.PtrUint32(0x5D4594, 1045592) = uint32(uintptr(unsafe.Pointer(w592)))

		cfg := (*server.Settings)(ctest_w6_sub_416640())
		binary.LittleEndian.PutUint16(cfg.RestrictedPingMind105[:], 25)
		binary.LittleEndian.PutUint16(cfg.RestrictedPingMax107[:], 250)
		cfg.Flags102 = 0x80
		cfg.Flags100 = 0x37 // bits 0,1,2 (all 3 classes) | 0x10 | 0x20
		cfg.MaxPlayers104 = 8

		old4D6F30 := Sub_4D6F30
		Sub_4D6F30 = func() int { return 0 }
		defer func() { Sub_4D6F30 = old4D6F30 }()

		_ = ctest_sub_454740()
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(w568), 9*4)&4)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(w572), 9*4)&4)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c124), 9*4)&4)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(w524), 9*4)&4)
		require.Equal(t, uint32(4), ldU32(unsafe.Pointer(w520), 9*4))
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c207), 9*4)&4)
		require.Equal(t, uint32(0), ldU32(arr552, 0))
		require.Equal(t, uint32(1), ldU32(arr552, 4))
		require.Equal(t, uint32(2), ldU32(arr552, 8))
		require.Equal(t, uint32(0xFFFFFFFF), ldU32(arr552, 12))

		// sub_4AD840 with all 5 checkboxes active.
		_ = cvar(unsafe.Pointer(ctestvar_dword_5d4594_1309812_278()), 4).restored(t)
		_ = cvar(unsafe.Pointer(ctestvar_nox_server_sendMotd_108752_278()), 4).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 3584), 4).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1548484), 4).restored(t)
		g3484 := cvar(ctestvar_dword_5d4594_3484_w6()).restored(t)
		setGameFlags(t, 1|1024)
		*memmap.PtrUint32(0x5D4594, 3584) = 1
		*ctestvar_nox_server_sendMotd_108752_278() = 1
		*memmap.PtrUint32(0x5D4594, 1548484) = 1
		stU32(g3484.ptr(0), 0, 2|0x2000)

		pOpt := newFakeGUIWin(t, 10300, stub94)
		o1 := newFakeGUIWin(t, 10301, stub94)
		o2 := newFakeGUIWin(t, 10302, stub94)
		o4 := newFakeGUIWin(t, 10304, stub94)
		o5 := newFakeGUIWin(t, 10305, stub94)
		o6 := newFakeGUIWin(t, 10306, stub94)
		attachFakeChildren(pOpt, o1, o2, o4, o5, o6)
		*ctestvar_dword_5d4594_1309812_278() = uint32(uintptr(unsafe.Pointer(pOpt)))
		_ = ctest_sub_4AD840()
		for _, ch := range []*gui.Window{o1, o2, o4, o5, o6} {
			require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(ch), 9*4)&4)
		}

		// nox_thing_door_draw (2 sites): Quest locked door in all 4 orientations (0, 8, 16, 24).
		_ = cvar(memmap.PtrOff(0x587000, 185464), 4).restored(t)
		*memmap.PtrUint32(0x587000, 185464) = 10000
		setGameFlags(t, 1|4096)
		vp, freeVP := alloc.Calloc(1, 128)
		defer freeVP()
		imgs, freeImgs := alloc.Calloc(32, 4)
		defer freeImgs()
		sr, freeSR := alloc.Calloc(1, 16)
		defer freeSR()
		stU32(sr, 4, uint32(uintptr(imgs)))
		stU8(sr, 8, 32)
		dr, freeDr := alloc.New(client.Drawable{})
		defer freeDr()
		stU32(unsafe.Pointer(dr), 76*4, uint32(uintptr(sr)))
		stU8(unsafe.Pointer(dr), 108*4+1, 1) // locked
		stU32(unsafe.Pointer(dr), 109*4, 1)  // pre-loaded lock images (non-zero so skip gLoadImg)
		stU32(unsafe.Pointer(dr), 110*4, 1)
		stU32(unsafe.Pointer(dr), 111*4, 1)
		stU32(unsafe.Pointer(dr), 112*4, 1)
		for _, dir := range []uint8{0, 8, 16, 24} {
			dr.Field_74_4 = dir
			stU8(unsafe.Pointer(dr), 108*4+2, 1)
			require.Equal(t, int32(1), ctest_nox_thing_door_draw(vp, (*nox_drawable)(unsafe.Pointer(dr))))
			stU8(unsafe.Pointer(dr), 108*4+2, 2)
			require.Equal(t, int32(1), ctest_nox_thing_door_draw(vp, (*nox_drawable)(unsafe.Pointer(dr))))
		}
	}

	// 3. globals301: sub_466220 (4 sites) — cases 9102, 9103, 9105, 9106, 9107, 9108, and msg 16393.
	{
		g508 := cvar(ctestvar_dword_5d4594_1062508_301()).restored(t)
		g512 := cvar(ctestvar_dword_5d4594_1062512_301()).restored(t)
		g528 := cvar(ctestvar_dword_5d4594_1062528_w6()).restored(t)
		g524 := cvar(ctestvar_dword_5d4594_1062524_w6()).restored(t)
		g468 := cvar(ctestvar_dword_5d4594_1062468_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062516_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1062520_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1049864_301()).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1049868), 4).restored(t)

		w508 := newFakeGUIWin(t, 9101, stub94)
		wd508, freeWD508 := alloc.Calloc(8, 4)
		defer freeWD508()
		stU32(wd508, 4, 850)
		stU32(unsafe.Pointer(w508), 8*4, uint32(uintptr(wd508)))
		w528 := newFakeGUIWin(t, 9105, stub94)
		w524 := newFakeGUIWin(t, 9107, stub94)
		w468 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		stU32(g508.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w508))))
		stU32(g528.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w528))))
		stU32(g524.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w524))))
		stU32(g468.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w468))))
		stU32(g512.ptr(0), 0, 100)

		b9102 := newFakeGUIWin(t, 9102, stub94)
		b9103 := newFakeGUIWin(t, 9103, stub94)
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(b9102)), 0)
		require.Equal(t, uint32(50), ldU32(g512.ptr(0), 0))
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(b9103)), 0)
		require.Equal(t, uint32(100), ldU32(g512.ptr(0), 0))
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(w528)), 0)
		require.Equal(t, uint32(9106), ldU32(unsafe.Pointer(w528), 0))
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(w528)), 0)
		require.Equal(t, uint32(9105), ldU32(unsafe.Pointer(w528), 0))
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(w524)), 0)
		require.Equal(t, uint32(9108), ldU32(unsafe.Pointer(w524), 0))
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(w524)), 0)
		require.Equal(t, uint32(9107), ldU32(unsafe.Pointer(w524), 0))
		ctest_sub_466220(0, 16393, nil, 200)
		require.Equal(t, uint32(650), ldU32(g512.ptr(0), 0))
	}

	// 4. globals303: nox_xxx_guiBottleSlotDrawFn_471A80 (3 sites) with non-nil drawable + draw callback.
	{
		_ = cvar(memmap.PtrOff(0x5D4594, 1090296), 32).restored(t)
		w := newFakeGUIWin(t, 471, stub94)
		stU32(unsafe.Pointer(w), 4*4, 40) // x
		stU32(unsafe.Pointer(w), 5*4, 60) // y
		stU32(unsafe.Pointer(w), 8*4, 0)  // slot 0

		dr, freeDr := alloc.New(client.Drawable{})
		defer freeDr()
		stU32(unsafe.Pointer(dr), 75*4, uint32(uintptr(ctest_w6_bottle_draw_cb_ptr())))
		*memmap.PtrUint32(0x5D4594, 1090296) = uint32(uintptr(unsafe.Pointer(dr)))
		*memmap.PtrUint16(0x5D4594, 1090312) = 5

		ctest_w6_reset_draw_calls()
		require.Equal(t, int32(1), ctest_nox_xxx_guiBottleSlotDrawFn_471A80((*nox_window)(unsafe.Pointer(w))))
		require.Equal(t, int32(1), ctest_w6_get_draw_calls())
		require.Equal(t, 54, dr.PosVec.X)
		require.Equal(t, 75, dr.PosVec.Y)
	}
}

func TestGlobals299And333And341And342Wave6PointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(250)
	ts := &testServerW6{testServerBehavior: testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}, h: sha1.New()}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()

	tg := newTestGUI(t)
	var drawCalls []any
	r201 := &testRender201{calls: &drawCalls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := &client.Client{GUI: tg.g, Server: s}
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         strman.New(),
		calls:      &drawCalls,
	}
	oldGetClient := GetClient
	GetClient = func() Client { return rc }
	defer func() { GetClient = oldGetClient }()

	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	newTestNet(t)
	newTestNetList(t, s)
	stub94 := ctest_stub94_ptr()

	oldCanUse := Nox_xxx_playerClassCanUseItem_57B3D0
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(*server.Object, player.Class) bool { return true }
	defer func() { Nox_xxx_playerClassCanUseItem_57B3D0 = oldCanUse }()
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool { return true }
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()
	oldMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(u *server.Object, pos types.Pointf) { u.PosVec = pos }
	defer func() { Nox_xxx_unitMove_4E7010 = oldMove }()
	oldGoObs := Nox_xxx_playerGoObserver_4E6860
	Nox_xxx_playerGoObserver_4E6860 = func(*server.Player, int, int) int { return 1 }
	defer func() { Nox_xxx_playerGoObserver_4E6860 = oldGoObs }()
	old4DCC90 := Sub_4DCC90
	Sub_4DCC90 = func() int { return 0 }
	defer func() { Sub_4DCC90 = old4DCC90 }()
	old4DCC10 := Sub_4DCC10
	Sub_4DCC10 = func(*server.Object) int { return 1 }
	defer func() { Sub_4DCC10 = old4DCC10 }()
	old4DCBF0 := Sub_4DCBF0
	Sub_4DCBF0 = func(int) {}
	defer func() { Sub_4DCBF0 = old4DCBF0 }()
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return 1000 }
	defer func() { PlatformTicks = oldTicks }()
	oldPickupDef := Nox_xxx_pickupDefault_4F31E0
	Nox_xxx_pickupDefault_4F31E0 = func(*server.Object, *server.Object, int, int) bool { return true }
	defer func() { Nox_xxx_pickupDefault_4F31E0 = oldPickupDef }()
	old413A00 := Sub_413A00
	Sub_413A00 = func(int) {}
	defer func() { Sub_413A00 = old413A00 }()

	// 1. globals299: sub_4C0D00 (7 sites), nox_xxx_guiDrawSummonBox_4C1FE0 (4 sites), nox_xxx_guiHideSummonWindow_4C2470 (2 sites), nox_xxx_wndSummonBigButtonProc_4C24B0 (2 sites).
	{
		g940 := cvar(ctestvar_dword_5d4594_1320940_w6()).restored(t)
		g944 := cvar(ctestvar_dword_5d4594_1320944_w6()).restored(t)
		g948 := cvar(ctestvar_dword_5d4594_1320948_w6()).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1319284), 600).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1320308), 600).restored(t)

		tw := newFakeGUIWin(t, 3700, stub94)
		c3704 := newFakeGUIWin(t, 3704, stub94)
		c3705 := newFakeGUIWin(t, 3705, stub94)
		c3708 := newFakeGUIWin(t, 3708, stub94)
		c3710 := newFakeGUIWin(t, 3710, stub94)
		c3711 := newFakeGUIWin(t, 3711, stub94)
		c3712 := newFakeGUIWin(t, 3712, stub94)
		c3713 := newFakeGUIWin(t, 3713, stub94)
		stU32(unsafe.Pointer(c3704), 4*4, 10)
		stU32(unsafe.Pointer(c3704), 5*4, 20)
		stU32(unsafe.Pointer(c3708), 9*4, 4)
		stU32(unsafe.Pointer(c3710), 9*4, 4)
		attachFakeChildren(tw, c3704, c3705, c3708, c3710, c3711, c3712, c3713)
		stU32(g940.ptr(0), 0, uint32(uintptr(unsafe.Pointer(tw))))
		stU32(g944.ptr(0), 0, 0)
		stU32(g948.ptr(0), 0, 1)

		slotDr, freeSlotDr := alloc.New(client.Drawable{})
		defer freeSlotDr()
		stU32(unsafe.Pointer(slotDr), 75*4, uint32(uintptr(ctest_w6_bottle_draw_cb_ptr())))
		slot0 := memmap.PtrOff(0x5D4594, 1319284)
		stU32(slot0, 0, uint32(uintptr(unsafe.Pointer(slotDr))))
		stU32(slot0, 4, 2)     // count
		stU32(slot0, 34*4, 99) // cost

		ctest_w6_reset_draw_calls()
		require.Equal(t, int32(1), ctest_w6_sub_4C0D00())
		require.Equal(t, int32(1), ctest_w6_get_draw_calls())
		require.Equal(t, 35, slotDr.PosVec.X)
		require.Equal(t, 45, slotDr.PosVec.Y)

		// Summon box draw + hide + big button proc.
		g032 := cvar(ctestvar_dword_5d4594_1321032_w6()).restored(t)
		g040 := cvar(ctestvar_dword_5d4594_1321040_299()).restored(t)
		g044 := cvar(ctestvar_dword_5d4594_1321044_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1321204_299()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1320988_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_1320992_w6()).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1320996), 240).restored(t)

		w032 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		w040 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		stU32(unsafe.Pointer(w032), 0, 1321)
		stU32(unsafe.Pointer(w040), 0, 1322)
		stU32(unsafe.Pointer(w032), 94*4, uint32(uintptr(stub94)))
		stU32(unsafe.Pointer(w040), 94*4, uint32(uintptr(stub94)))
		stU32(g032.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w032))))
		stU32(g040.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w040))))
		stU32(g044.ptr(0), 0, 0)

		slots := summonSlots()
		oldSlots := *slots
		t.Cleanup(func() { *slots = oldSlots })
		for i := range slots {
			slots[i].Index = uint32(i)
		}
		slots[0].Active = 1
		slots[0].Size = 1
		slots[0].Highlight = 1
		slots[1].Active = 1
		slots[1].Size = 4
		slots[1].Highlight = 0

		*memmap.PtrUint8(0x5D4594, 1321200) = 1
		require.Equal(t, int32(1), ctest_w6_nox_xxx_guiDrawSummonBox_4C1FE0(unsafe.Pointer(w032)))
		*memmap.PtrUint8(0x5D4594, 1321200) = 3
		require.Equal(t, int32(1), ctest_w6_nox_xxx_guiDrawSummonBox_4C1FE0(unsafe.Pointer(w032)))

		// BigButtonProc msg 17 sets word[9]|=2, msg 18 clears it, HideSummonWindow clears it too.
		require.Equal(t, int32(0), ctest_nox_xxx_wndSummonBigButtonProc_4C24B0(0, 17, 0))
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(w040), 9*4)&2)
		_ = ctest_w6_nox_xxx_guiHideSummonWindow_4C2470()
		require.Equal(t, uint32(0), ldU32(unsafe.Pointer(w040), 9*4)&2)
	}

	// 2. globals342: nox_xxx_collideChakram_4EAF00 (5 sites) & nox_xxx_pickupFlagCtf_4EA490 (7 sites).
	{
		oldW := s.Modif.Dword_5d4594_251600
		defer func() { s.Modif.Dword_5d4594_251600 = oldW }()
		_ = cvar(ctestvar_qword_581450_9544_w6()).restored(t)
		*(*uint64)(cvar(ctestvar_qword_581450_9544_w6()).ptr(0)) = math.Float64bits(0.5)

		wDef, freeWDef := alloc.New(server.Modifier{})
		defer freeWDef()
		wDef.TypeInd = 555
		s.Modif.Dword_5d4594_251600 = wDef

		owner, freeOwner := alloc.New(server.Object{})
		defer freeOwner()
		owner.ObjClass = object.ClassPlayer
		owner.NetCode = 900
		pl := s.Players.NewRaw(1)
		pl.NetCodeVal = 900
		ud, freeUD := alloc.New(server.PlayerUpdateData{})
		defer freeUD()
		ud.Player = pl
		owner.UpdateData = unsafe.Pointer(ud)
		pl.PlayerUnit = owner

		enemy, freeEnemy := alloc.New(server.Object{})
		defer freeEnemy()
		enemy.ObjClass = object.ClassMonster
		enemy.NetCode = 901
		enemy.Damage = unsafe.Pointer(uintptr(g329DamageCbPtr()))
		enemyUD, freeEnemyUD := alloc.New(server.MonsterUpdateData{})
		defer freeEnemyUD()
		enemy.UpdateData = unsafe.Pointer(enemyUD)

		chak, freeChak := alloc.New(server.Object{})
		defer freeChak()
		chak.TypeInd = 555
		chak.ObjOwner = owner
		chak.PosVec = types.Pointf{X: 100, Y: 100}
		chak.VelVec = types.Pointf{X: 10, Y: 0}
		cUD, freeCUD := alloc.Calloc(1, 32)
		defer freeCUD()
		chak.UpdateData = cUD
		cInit, freeCInit := alloc.New(server.ModifierInitData{})
		defer freeCInit()
		chak.InitData = unsafe.Pointer(cInit)

		chakItem, freeChakItem := alloc.New(server.Object{})
		defer freeChakItem()
		chakItem.ObjClass = object.ClassWeapon
		chakItem.InvHolder = chak
		chakItem.InitData = unsafe.Pointer(cInit)
		chak.InvFirstItem = chakItem

		// (a) Wall bounce (a2 == 0): Bounces 1 -> 0 sets State (@24) = 0, v4[2] (@8) = owner.
		stU8(cUD, 24, 2) // State (flying)
		stU8(cUD, 4, 1)  // Bounces
		normal, freeNorm := alloc.Calloc(2, 4)
		defer freeNorm()
		stF32(normal, 0, -1.0)
		ctest_w6_nox_xxx_collideChakram_4EAF00(int32(uintptr(unsafe.Pointer(chak))), 0, normal)
		require.Equal(t, uint8(0), ldU8(cUD, 24))
		require.Equal(t, uint32(uintptr(unsafe.Pointer(owner))), ldU32(cUD, 8))

		// (b) Enemy hit: deals damage via g329DamageCb, stores v4[3] = enemy!
		g329ResetDmg()
		stU8(cUD, 24, 0) // State
		stU8(cUD, 4, 2)  // Bounces
		ctest_w6_nox_xxx_collideChakram_4EAF00(int32(uintptr(unsafe.Pointer(chak))), int32(uintptr(unsafe.Pointer(enemy))), nil)
		dmgCalls, _, _ := g329DmgStats()
		require.Equal(t, int32(1), dmgCalls)
		require.Equal(t, uint32(uintptr(unsafe.Pointer(enemy))), ldU32(cUD, 12))

		// (c) Owner catch: returns item to owner inventory and equips weapon.
		ctest_w6_nox_xxx_collideChakram_4EAF00(int32(uintptr(unsafe.Pointer(chak))), int32(uintptr(unsafe.Pointer(owner))), nil)
		require.Equal(t, owner, chakItem.InvHolder)

		// CTF flag pickup (enemy team) & capture (same team home base).
		setGameFlags(t, 1|0x2000|noxflags.GameModeCoopTeam)
		tm1 := s.Teams.Create(1)
		tm2 := s.Teams.Create(2)
		tm1.Lessons = 0
		tm2.Lessons = 0
		pl2 := s.Players.NewRaw(2)
		pl2.NetCodeVal = 902
		t2Unit, freeT2 := alloc.New(server.Object{})
		defer freeT2()
		t2Unit.NetCode = 902
		t2Unit.TeamVal.ID = 2
		t2Unit.ObjClass = object.ClassPlayer
		t2UD, freeT2UD := alloc.New(server.PlayerUpdateData{})
		defer freeT2UD()
		t2UD.Player = pl2
		t2Unit.UpdateData = unsafe.Pointer(t2UD)
		pl2.PlayerUnit = t2Unit
		tm1.Field44 = uint32(uintptr(unsafe.Pointer(&owner.TeamVal)))
		tm2.Field44 = uint32(uintptr(unsafe.Pointer(&t2Unit.TeamVal)))
		oldObjList := s.Objs.List
		s.Objs.List = t2Unit
		defer func() { s.Objs.List = oldObjList }()
		setGameFlags(t, 1|0x2000|32)

		owner.TeamVal.ID = 1
		enemyFlag, freeEF := alloc.New(server.Object{})
		defer freeEF()
		enemyFlag.ObjClass = object.ClassFlag
		enemyFlag.TeamVal.ID = 2
		enemyFlag.NetCode = 950
		efInit, freeEFInit := alloc.New(server.ModifierInitData{})
		defer freeEFInit()
		enemyFlag.InitData = unsafe.Pointer(efInit)
		efUD, freeEFUD := alloc.Calloc(4, 4)
		defer freeEFUD()
		stF32(efUD, 0, 300)
		stF32(efUD, 4, 300)
		stU32(efUD, 8, 99)
		enemyFlag.UpdateData = efUD

		ctest_w6_nox_xxx_pickupFlagCtf_4EA490(int32(uintptr(unsafe.Pointer(enemyFlag))), int32(uintptr(unsafe.Pointer(owner))))
		require.Equal(t, owner, enemyFlag.InvHolder)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(pl), 4)&1)
		require.Equal(t, uint32(0), ldU32(efUD, 8))

		// Bring enemyFlag back to own home flag -> captures & increments team 1 Lessons!
		homeFlag, freeHF := alloc.New(server.Object{})
		defer freeHF()
		homeFlag.ObjClass = object.ClassFlag
		homeFlag.TeamVal.ID = 1
		homeFlag.PosVec = types.Pointf{X: 50, Y: 50}
		hfInit, freeHFInit := alloc.New(server.ModifierInitData{})
		defer freeHFInit()
		homeFlag.InitData = unsafe.Pointer(hfInit)
		hfUD, freeHFUD := alloc.Calloc(4, 4)
		defer freeHFUD()
		stF32(hfUD, 0, 50)
		stF32(hfUD, 4, 50)
		homeFlag.UpdateData = hfUD
		_ = cvar(memmap.PtrOff(0x581450, 10160), 8).restored(t)
		*memmap.PtrFloat64(0x581450, 10160) = 10.0

		ctest_w6_nox_xxx_pickupFlagCtf_4EA490(int32(uintptr(unsafe.Pointer(homeFlag))), int32(uintptr(unsafe.Pointer(owner))))
		require.Equal(t, 1, tm1.Lessons)
	}

	// 3. globals341: nox_xxx_collideExit_4E9090 (4 sites) — wizard with Glyph + Quest exit updates player[1174].
	{
		_ = cvar(ctestvar_dword_5d4594_1567960_w6()).restored(t)
		stU32(cvar(ctestvar_dword_5d4594_1567960_w6()).ptr(0), 0, 888)
		gQMapCnt := cvar(ctestvar_dword_5d4594_1548476_w6()).restored(t)
		stU32(gQMapCnt.ptr(0), 0, 1)
		_ = cvar(memmap.PtrOff(0x5D4594, 1525132), 32).restored(t)
		_ = cvar(memmap.PtrOff(0x5D4594, 1567844), 64).restored(t)
		alloc.StrCopy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1525136)), 20), "quest1")
		setGameFlags(t, 1|4096)

		pl := s.Players.NewRaw(3)
		pl.NetCodeVal = 960
		pl.Info().SetPlayerClass(player.Wizard)
		pUnit, freePU := alloc.New(server.Object{})
		defer freePU()
		pUnit.ObjClass = object.ClassPlayer
		pUnit.NetCode = 960
		pUD, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pUD.Player = pl
		pUD.CurTraps = 2
		pUnit.UpdateData = unsafe.Pointer(pUD)
		pl.PlayerUnit = pUnit

		glyph, freeGlyph := alloc.New(server.Object{})
		defer freeGlyph()
		glyph.TypeInd = 888
		pUnit.Field129 = glyph

		exitObj, freeExit := alloc.New(server.Object{})
		defer freeExit()
		exitObj.ObjSubClass = 1
		exitCD, freeExitCD := alloc.Calloc(1, 32)
		defer freeExitCD()
		stU8(exitCD, 0, 'M')
		exitObj.CollideData = exitCD

		ctest_w6_nox_xxx_collideExit_4E9090(int32(uintptr(unsafe.Pointer(exitObj))), int32(uintptr(unsafe.Pointer(pUnit))), 0)
		require.Equal(t, uint32(1), pUD.CurTraps)
		require.GreaterOrEqual(t, ldU32(unsafe.Pointer(pl), 1174*4), uint32(1))
	}

	// 4. globals333: sub_53A720 (5 sites) & nox_xxx_sendMsgOblivionPickup_53A9C0 (1 site).
	{
		g3484 := cvar(ctestvar_dword_5d4594_3484_w6()).restored(t)
		stU32(g3484.ptr(0), 0, 2) // enable duplicate weapon check (sub_409F40(2) != 0)
		setGameFlags(t, 1|0x2000)

		pl := s.Players.NewRaw(4)
		pl.NetCodeVal = 970
		pUnit, freePU := alloc.New(server.Object{})
		defer freePU()
		pUnit.ObjClass = object.ClassPlayer
		pUnit.NetCode = 970
		pUD, freePUD := alloc.New(server.PlayerUpdateData{})
		defer freePUD()
		pUD.Player = pl
		pUnit.UpdateData = unsafe.Pointer(pUD)
		pl.PlayerUnit = pUnit

		// Duplicate weapon check (ObjSubClass & 0x40) blocks pickup when Field129 already holds one.
		existing, freeEx := alloc.New(server.Object{})
		defer freeEx()
		existing.ObjClass = object.ClassWeapon
		existing.ObjSubClass = 0x40
		pUnit.Field129 = existing

		dupItem, freeDup := alloc.New(server.Object{})
		defer freeDup()
		dupItem.ObjClass = object.ClassWeapon
		dupItem.ObjSubClass = 0x40
		require.Equal(t, int32(0), ctest_w6_sub_53A720(int32(uintptr(unsafe.Pointer(pUnit))), (*nox_object_t)(unsafe.Pointer(dupItem)), 1, 1))

		// Successful pickup with Wand charges (0x1000 & 0x47F0000) and Oblivion Halberd (0x800000).
		pUnit.Field129 = nil
		stU32(unsafe.Pointer(pUD), 26*4, 1) // already has equipped weapon so v9 == 0 -> hits charge report branch!
		wand, freeWand := alloc.New(server.Object{})
		defer freeWand()
		wand.ObjClass = object.ClassWand
		wand.ObjSubClass = 0x800000 // Halberd of Oblivion (also in 0x47F0000!)
		wandInit, freeWandInit := alloc.New(server.ModifierInitData{})
		defer freeWandInit()
		wand.InitData = unsafe.Pointer(wandInit)
		wandUse, freeWandUse := alloc.Calloc(1, 16)
		defer freeWandUse()
		stU8(wandUse, 0, 10)
		stU8(wandUse, 1, 20)
		wand.UseData.Ptr = wandUse
		require.Equal(t, int32(1), ctest_w6_nox_xxx_sendMsgOblivionPickup_53A9C0(int32(uintptr(unsafe.Pointer(pUnit))), (*nox_object_t)(unsafe.Pointer(wand)), 1, 1))

		// Also cover 0x1000000 weapon ammo charge report (ObjSubClass & 0x82).
		ammoWpn, freeAW := alloc.New(server.Object{})
		defer freeAW()
		ammoWpn.ObjClass = object.ClassWeapon
		ammoWpn.ObjSubClass = 0x02
		ammoWpn.InitData = unsafe.Pointer(wandInit)
		ammoWpn.UseData.Ptr = wandUse
		require.Equal(t, int32(1), ctest_w6_sub_53A720(int32(uintptr(unsafe.Pointer(pUnit))), (*nox_object_t)(unsafe.Pointer(ammoWpn)), 1, 1))
	}
}
