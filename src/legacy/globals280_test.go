package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles280(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(54321)
	s.Rand.Logic.Reset(54321)
	newServerObjs(t, s, 16)
	oldSrv := GetServer
	vm280 := &testScript270{testScript: &testScript{objs: make(map[int]*server.Object)}}
	ts280 := &testScriptServer270{testServer: &testServer{s: s}, vm: vm280}
	GetServer = func() Server { return ts280 }
	t.Cleanup(func() { GetServer = oldSrv })
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := client.NewClient(nil, nil, s)
	cl.GUI = tg.g
	lightMem := newCmem(t, 32)
	vpObj, freeVpObj := alloc.New(noxrender.Viewport{})
	defer freeVpObj()
	rc := &testClient278{
		testClient277: &testClient277{
			testClient275: &testClient275{
				testClient: &testClient{c: cl},
				r:          &testRender275{testRender201: r201},
				sm:         strman.New(),
				light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
				calls:      &calls,
			},
			ctrl: &testCtrl234{calls: &calls},
		},
		vp: vpObj,
	}
	oldClient, oldImg, oldCon, oldWnd := GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_new_window_from_file
	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "loadImg", name)
		return nil
	}
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "loadWnd", name)
		return nil
	}
	oldBind, oldKey := Nox_xxx_bindevent_bindNameByTitle_42EA40, Nox_xxx_keybind_nameByTitle_42E960
	Nox_xxx_bindevent_bindNameByTitle_42EA40 = func(title string) *keybind.BindEvent {
		calls = append(calls, "bindByTitle", title)
		return nil
	}
	Nox_xxx_keybind_nameByTitle_42E960 = func(title string) keybind.Key {
		calls = append(calls, "keyByTitle", title)
		return 0
	}
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_new_window_from_file = oldClient, oldImg, oldCon, oldWnd
		Nox_xxx_bindevent_bindNameByTitle_42EA40, Nox_xxx_keybind_nameByTitle_42E960 = oldBind, oldKey
		cl.Objs.List1 = nil
	})

	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveU32(ctestvar_dword_5d4594_1313804_280())
	old2386848 := *ctestvar_dword_5d4594_2386848_280()
	t.Cleanup(func() { *ctestvar_dword_5d4594_2386848_280() = old2386848 })
	saveU32(ctestvar_dword_5d4594_2386852_280())
	saveU32(ctestvar_dword_5d4594_1320964_280())
	saveU32(ctestvar_dword_5d4594_1320940_280())
	saveU32(ctestvar_dword_5d4594_1321236_280())
	saveU32(ctestvar_dword_5d4594_1321240_280())
	saveU32(ctestvar_dword_5d4594_1321244_280())
	saveU32(ctestvar_dword_5d4594_1321248_280())
	saveU32(ctestvar_dword_5d4594_1321228_280())
	saveU32(ctestvar_dword_5d4594_1321232_280())
	saveU32(ctestvar_dword_5d4594_1321252_280())
	saveU32(ctestvar_dword_5d4594_1045484_280())
	saveU32(ctestvar_dword_5d4594_1045480_280())
	saveU32(ctestvar_dword_5d4594_1045508_280())
	saveU32(ctestvar_dword_5d4594_2650652_280())

	var res []any

	// 1. GameEx.c
	{
		wsrc := newCmem(t, 32)
		putUTF16Z(wsrc, 0, "Hero")
		cdst := newCmem(t, 32)
		rOem := ctest_nox_CharToOemW(wsrc.ptr(0), cdst.ptr(0))
		oemOut := GoString((*int8)(cdst.ptr(0)))

		// Sentinel -2 returns 0
		sentinel := unsafe.Pointer(^uintptr(1))
		rP0Sent := ctest_playerInfoStructParser_0(sentinel)
		rP1Sent := ctest_playerInfoStructParser_1(sentinel, nil)

		// Non-matching name when no players exist
		arg := newCmem(t, 32)
		for i, ch := range []byte("Nobody\x00") {
			arg.set8(2+i, ch)
		}
		outTeam := newCmem(t, 4)
		rP0Miss := ctest_playerInfoStructParser_0(arg.ptr(0))
		rP1Miss := ctest_playerInfoStructParser_1(arg.ptr(0), outTeam.ptr(0))

		// mix_MouseKeyboardWeaponRoll: observer bit set -> 0; empty inv -> 0
		plObj := newCmem(t, 1024)
		ud := newCmem(t, 512)
		pInfo := newCmem(t, 4096)
		ud.set32(276, uint32(pInfo.addr(0)))
		plObj.set32(748, uint32(ud.addr(0)))
		pInfo.set8(3680, 1) // observer
		rRollObs := ctest_mix_MouseKeyboardWeaponRoll((*nox_object_t)(plObj.ptr(0)), 1)
		pInfo.set8(3680, 0)
		rRollEmpty := ctest_mix_MouseKeyboardWeaponRoll((*nox_object_t)(plObj.ptr(0)), 0)

		// playerDropATrap: nil -> 0, observer -> 0, empty inv -> 0
		rTrapNil := ctest_playerDropATrap(0)
		pInfo.set8(0xE60, 1)
		rTrapObs := ctest_playerDropATrap(plObj.addr(0))
		pInfo.set8(0xE60, 0)
		rTrapEmpty := ctest_playerDropATrap(plObj.addr(0))

		res = append(res, "gameex", rOem, oemOut, rP0Sent, rP1Sent, rP0Miss, rP1Miss, rRollObs, rRollEmpty, rTrapNil, rTrapObs, rTrapEmpty)
	}

	// 2. client__draw__magicdrw.c
	{
		*ctestvar_dword_5d4594_1313804_280() = 0
		vp := newCmem(t, 32)
		vp.set32(0, 0)    // x0
		vp.set32(4, 0)    // y0
		vp.set32(8, 640)  // x1
		vp.set32(12, 480) // y1
		vp.set32(16, 100) // camX
		vp.set32(20, 100) // camY

		dr := newCmem(t, 512)
		dr.set32(12, 200) // x -> screen 100
		dr.set32(16, 220) // y -> screen 120
		dr.set16(104, 5)
		dr.set16(106, 3)
		dr.set32(356, 210) // frame end > 200
		dr.set32(432, 180)
		dr.set32(436, 190)

		calls = nil
		rMD1 := ctest_nox_thing_magic_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		rMM1 := ctest_nox_thing_magic_missle_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		rMT1 := ctest_nox_thing_magic_missle_tail_link_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		rTL1 := ctest_nox_thing_magic_tail_link_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))

		// Outside bounds & expired frame
		dr.set32(12, 2000)
		dr.set32(356, 200)
		rMD2 := ctest_nox_thing_magic_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		rMM2 := ctest_nox_thing_magic_missle_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		rMT2 := ctest_nox_thing_magic_missle_tail_link_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		rTL2 := ctest_nox_thing_magic_tail_link_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))

		res = append(res, "magicdrw", rMD1, rMM1, rMT1, rTL1, rMD2, rMM2, rMT2, rTL2,
			*ctestvar_dword_5d4594_1313804_280(),
			*memmap.PtrUint32(0x5D4594, 1313808),
			*memmap.PtrUint32(0x5D4594, 1313812),
			len(calls))
	}

	// 3. server__script__builtin.c
	{
		// nox_xxx_playerCanCarryItem_513B00
		*ctestvar_dword_5d4594_2386848_280() = 100
		*ctestvar_dword_5d4594_2386852_280() = 0
		pObj := newCmem(t, 1024)
		iObj := newCmem(t, 128)
		ctest_nox_xxx_playerCanCarryItem_513B00((*nox_object_t)(pObj.ptr(0)), (*nox_object_t)(iObj.ptr(0)))

		// nox_server_gotoHome: non-monster, dead monster, live monster
		mSrvObj := s.Objs.NewObject(&server.ObjectType{})
		mObj := cvar(mSrvObj.CObj(), 1024)
		mUD := newCmem(t, 2048)
		mUD.set32(94*4, 0)
		mUD.set32(95*4, 0x42C80000) // 100.0
		mUD.set32(96*4, 0x43480000) // 200.0
		mObj.set32(748, uint32(mUD.addr(0)))
		mObj.setf32(56, 50.0)
		mObj.setf32(60, 60.0)
		mObj.set8(8, 0) // not monster
		ctest_nox_server_gotoHome((*nox_object_t)(mObj.ptr(0)))
		mObj.set8(8, 2) // monster
		mObj.set32(16, 0x8000)
		ctest_nox_server_gotoHome((*nox_object_t)(mObj.ptr(0)))
		mObj.set32(16, 0)
		ctest_nox_server_gotoHome((*nox_object_t)(mObj.ptr(0)))

		// nox_script_JournalDelete_515550 & nox_script_GiveExp_516190
		ctest_script_push_280(0)
		ctest_script_push_280(0)
		rJD := ctest_nox_script_JournalDelete_515550()
		ctest_script_push_280(0)
		ctest_script_push_280(0)
		rGE := ctest_nox_script_GiveExp_516190()

		res = append(res, "builtin", rJD, rGE, mUD.u32(0), mUD.u32(4))
	}

	// 4. client__gui__guitrade.c
	{
		rTradeInit := ctest_sub_4C09D0()
		*ctestvar_dword_5d4594_1320964_280() = 0
		arg := newCmem(t, 16)
		arg.set16(2, 42)
		rTradeOff := ctest_sub_4C15D0((*tradeRequest)(intPtr(arg.addr(0))))

		// Active trade with 1 matching slot in first table (0x5D4594 + 1319284)
		slotOff := uintptr(1319284)
		oldSlot0 := *memmap.PtrUint32(0x5D4594, slotOff)
		oldSlot1 := *memmap.PtrUint32(0x5D4594, slotOff+4)
		oldSlot2 := *memmap.PtrUint32(0x5D4594, slotOff+8)
		oldSlot34 := *memmap.PtrUint32(0x5D4594, slotOff+34*4)
		t.Cleanup(func() {
			*memmap.PtrUint32(0x5D4594, slotOff) = oldSlot0
			*memmap.PtrUint32(0x5D4594, slotOff+4) = oldSlot1
			*memmap.PtrUint32(0x5D4594, slotOff+8) = oldSlot2
			*memmap.PtrUint32(0x5D4594, slotOff+34*4) = oldSlot34
		})
		*memmap.PtrUint32(0x5D4594, slotOff) = 0
		*memmap.PtrUint32(0x5D4594, slotOff+4) = 2  // count = 2
		*memmap.PtrUint32(0x5D4594, slotOff+8) = 42 // item ID = 42
		*memmap.PtrUint32(0x5D4594, slotOff+34*4) = 100
		*ctestvar_dword_5d4594_1320964_280() = 1
		rTradeHit := ctest_sub_4C15D0((*tradeRequest)(intPtr(arg.addr(0))))
		remCount := *memmap.PtrUint32(0x5D4594, slotOff+4)
		remCost := *memmap.PtrUint32(0x5D4594, slotOff+34*4)
		res = append(res, "guitrade", rTradeInit, rTradeOff, rTradeHit, remCount, remCost)
	}

	// 5. client__gui__guiinput.c
	{
		lbData := newCmem(t, 64)
		lbData.set16(44, 0) // 0 entries
		w1 := newCmem(t, 400)
		w1.set32(32, uint32(lbData.addr(0)))
		*ctestvar_dword_5d4594_1321240_280() = uint32(w1.addr(0))
		*ctestvar_dword_5d4594_1321244_280() = uint32(w1.addr(0))
		*ctestvar_dword_5d4594_1321248_280() = uint32(w1.addr(0))
		_ = ctest_sub_4C3620()
		rInInit := ctest_sub_4C3760()

		rCD23 := ctest_sub_4C3CD0((*nox_window)(intPtr(w1.addr(0))), 23, 0, 0)
		// a2 == 16400 with negative selected index
		selData := newCmem(t, 64)
		selData.set32(48, 0xFFFFFFFF)
		wSel := newCmem(t, 400)
		wSel.set32(32, uint32(selData.addr(0)))
		rCD400 := ctest_sub_4C3CD0((*nox_window)(intPtr(w1.addr(0))), 16400, wSel.addr(0), 0)
		res = append(res, "guiinput", rInInit, rCD23, rCD400)
	}

	// 6. client__gui__servopts__spelllst.c
	{
		wRootWin := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		for id := uint(1120); id <= 1133; id++ {
			ch := tg.g.NewWindowRaw(wRootWin, 0, 0, 0, 10, 10, nil)
			ch.SetID(id)
		}
		wRootAddr := int32(uintptr(wRootWin.C()))
		wList := newCmem(t, 400)
		listData := newCmem(t, 64)
		listItems := newCmem(t, 14*524)
		listData.set16(0, 0) // 0 items
		listData.set32(24, uint32(listItems.addr(0)))
		wList.set32(32, uint32(listData.addr(0)))
		*ctestvar_dword_5d4594_1045484_280() = uint32(wRootAddr)
		*ctestvar_dword_5d4594_1045480_280() = uint32(wList.addr(0))
		*ctestvar_dword_5d4594_1045508_280() = uint32(wList.addr(0))
		*ctestvar_dword_5d4594_2650652_280() = 0

		wBtn := newCmem(t, 400)
		wBtn.set32(0, 9999) // default case
		rSpOther := ctest_sub_453C00(wRootAddr, 123, wBtn.ptr(0), 0)
		rSp4000 := ctest_sub_453C00(wRootAddr, 0x4000, wBtn.ptr(0), 0)
		rSpDef := ctest_sub_453C00(wRootAddr, 16391, wBtn.ptr(0), 0)
		wBtn.set32(0, 1115) // enable all (empty list)
		rSp1115 := ctest_sub_453C00(wRootAddr, 16391, wBtn.ptr(0), 0)
		res = append(res, "spelllst", rSpOther, rSp4000, rSpDef, rSp1115)
	}

	var sndIDs []any
	for _, ev := range sounds.evs {
		sndIDs = append(sndIDs, ev.id)
	}
	res = append(res, "sounds", len(sndIDs), sndIDs)

	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "a4d711e4c8c304eaca14cb295521e56c91aa02cb", got)
}
