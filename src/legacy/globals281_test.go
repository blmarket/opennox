package legacy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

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
)

func TestSmallLegacyFiles281(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(24680)
	s.Rand.Logic.Reset(24680)
	newServerObjs(t, s, 16)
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
	oldClient, oldImg, oldCon, oldDlg := GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_xxx_dialogMsgBoxCreate_449A10
	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "loadImg", name)
		return nil
	}
	Nox_xxx_dialogMsgBoxCreate_449A10 = func(win *gui.Window, title, text string, flags gui.DialogFlags, ok, cancel func()) {
		calls = append(calls, "msgBox", title, text, int(flags))
	}
	oldGetRGUI, oldSetRGUI := Nox_client_getRenderGUI, Nox_client_setRenderGUI
	renderGUIVal := 1
	Nox_client_getRenderGUI = func() int { return renderGUIVal }
	Nox_client_setRenderGUI = func(v int) { renderGUIVal = v; calls = append(calls, "setRGUI", v) }
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_xxx_dialogMsgBoxCreate_449A10 = oldClient, oldImg, oldCon, oldDlg
		Nox_client_getRenderGUI, Nox_client_setRenderGUI = oldGetRGUI, oldSetRGUI
		cl.Objs.List1 = nil
	})

	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveU32(ctestvar_dword_5d4594_1098576_281())
	saveU32(ctestvar_dword_5d4594_1098580_281())
	saveU32(ctestvar_dword_5d4594_1098592_281())
	saveU32(ctestvar_dword_5d4594_1098596_281())
	saveU32(ctestvar_dword_5d4594_1098604_281())
	saveU32(ctestvar_dword_5d4594_1098620_281())
	saveU32(ctestvar_dword_5d4594_1098624_281())
	saveU32(ctestvar_dword_5d4594_1098628_281())
	saveU32(ctestvar_dword_5d4594_1107036_281())
	saveU32(ctestvar_dword_5d4594_1098456_281())
	saveU32(ctestvar_dword_5d4594_1321032_281())
	saveU32(ctestvar_dword_5d4594_1321036_281())
	saveU32(ctestvar_dword_5d4594_1321040_281())
	saveU32(ctestvar_dword_5d4594_1321044_281())
	saveU32(ctestvar_dword_5d4594_1321204_281())
	saveU32(ctestvar_dword_5d4594_1321208_281())
	saveU32(ctestvar_nox_xxx_screenWidth_587000_184452_281())
	saveU32(ctestvar_dword_5d4594_1316408_281())

	var res []any

	// 1. client__drawable__drawdb.c
	{
		th := newCmem(t, 256)
		sBad, freeBad := alloc.CString("xyz")
		defer freeBad()
		sOob, freeOob := alloc.CString("400")
		defer freeOob()
		s90, free90 := alloc.CString("90")
		defer free90()
		s45, free45 := alloc.CString("45")
		defer free45()

		rDirBad := ctest_nox_parse_thing_light_dir((*nox_thing)(th.ptr(0)), nil, unsafe.Pointer(sBad))
		rDirOob := ctest_nox_parse_thing_light_dir((*nox_thing)(th.ptr(0)), nil, unsafe.Pointer(sOob))
		rDirOk := ctest_nox_parse_thing_light_dir((*nox_thing)(th.ptr(0)), nil, unsafe.Pointer(s90))
		rPenOob := ctest_nox_parse_thing_light_penumbra((*nox_thing)(th.ptr(0)), nil, unsafe.Pointer(sOob))
		rPenOk := ctest_nox_parse_thing_light_penumbra((*nox_thing)(th.ptr(0)), nil, unsafe.Pointer(s45))

		// client_update: non-matching string -> false
		sUpd := newCmem(t, 32)
		for i, ch := range []byte("NoSuchUpdate\x00") {
			sUpd.set8(i, ch)
		}
		rUpdMiss := ctest_nox_parse_thing_client_update((*nox_thing)(th.ptr(0)), nil, sUpd.ptr(0))

		// sub_4F0640: resolves tables in 0x587000
		r4F := ctest_sub_4F0640()

		// nox_xxx_draw_44C650_free_kind: test kinds 0, 2, 4, 5, 6, 7, 8
		for _, kind := range []int32{0, 2, 4, 5, 6, 7, 8} {
			p := ctest_malloc_281(16384)
			ctest_nox_xxx_draw_44C650_free_kind(p, kind)
		}

		res = append(res, "drawdb", rDirBad, rDirOob, rDirOk, rPenOob, rPenOk, rUpdMiss, r4F, th.u32(44), th.u32(48))
	}

	// 2. client__gui__guishop.c
	{
		// sub_478730 with empty slot -> returns early
		pt := newCmem(t, 8)
		pt.set32(0, 10)
		pt.set32(4, 10)
		*memmap.PtrUint32(0x5D4594, 1098380) = 0
		*memmap.PtrUint32(0x5D4594, 1098384) = 0
		*ctestvar_dword_5d4594_1107036_281() = 0
		*memmap.PtrUint32(0x5D4594, 1098640) = 0
		ctest_sub_478730(pt.ptr(0))

		// nox_client_tradeXxxBuyAccept_478880 & sub_4788F0
		ctest_nox_client_tradeXxxBuyAccept_478880(1, 2)
		ctest_sub_4788F0(1, 2)

		// sub_478B10
		shopWin := tg.g.NewWindowRaw(nil, 0, 0, 0, 200, 200, nil)
		ch3805 := tg.g.NewWindowRaw(shopWin, 0, 0, 0, 10, 10, nil)
		ch3805.SetID(3805)
		ch3806 := tg.g.NewWindowRaw(shopWin, 0, 10, 10, 100, 50, nil)
		ch3806.SetID(3806)
		ch3810 := tg.g.NewWindowRaw(shopWin, 0, 10, 10, 100, 20, nil)
		ch3810.SetID(3810)
		*ctestvar_dword_5d4594_1098576_281() = uint32(uintptr(shopWin.C()))
		*ctestvar_dword_5d4594_1098580_281() = uint32(uintptr(shopWin.C()))
		*ctestvar_dword_5d4594_1098592_281() = 0
		*ctestvar_dword_5d4594_1098596_281() = 0
		*ctestvar_dword_5d4594_1098456_281() = 0
		_ = ctest_sub_478B10((*int2)(pt.ptr(0)))

		// sub_479520
		ctest_sub_479520(50)

		// sub_479740 when already open (== 1 -> early return) and when 0 with missing item
		*ctestvar_dword_5d4594_1098620_281() = 1
		ctest_sub_479740(99, 10)
		*ctestvar_dword_5d4594_1098620_281() = 0
		ctest_sub_479740(99, 10)

		// nox_xxx_cliStartShopDlg_478FD0
		wTitle := newCmem(t, 32)
		putUTF16Z(wTitle, 0, "Shopkeeper")
		emptyStr, freeEmpty := alloc.CString("")
		defer freeEmpty()
		rDlg := ctest_nox_xxx_cliStartShopDlg_478FD0(wTitle.ptr(0), unsafe.Pointer(emptyStr), 0)

		res = append(res, "guishop", rDlg, *ctestvar_dword_5d4594_1098624_281(), *ctestvar_dword_5d4594_1098628_281())
	}

	// 3. client__gui__guisumn.c
	{
		calls = nil
		rLoad := ctest_nox_xxx_guiSummonCreatureLoad_4C1D80()
		pt := newCmem(t, 8)
		pt.set32(0, 100)
		pt.set32(4, 100)
		ctest_nox_xxx_wndSummonCreateList_4C2560((*int2)(pt.ptr(0)))

		// sub_4C27F0: test a1[8] == 1 with dword_5d4594_1321204 == 0 (early return 1)
		*ctestvar_dword_5d4594_1321204_281() = 0
		wBtn := tg.g.NewWindowRaw(nil, 0, 0, 0, 50, 20, nil)
		wBtnMem := cvar(wBtn.C(), 400)
		wBtnMem.set32(32, 1)
		r27F0_skip := ctest_sub_4C27F0(wBtn.C())
		wBtnMem.set32(32, 0)
		r27F0_draw := ctest_sub_4C27F0(wBtn.C())

		// sub_4C2CE0: test modes 3, 4, 5, 0
		oldMode := *memmap.PtrUint32(0x587000, 184448)
		t.Cleanup(func() { *memmap.PtrUint32(0x587000, 184448) = oldMode })
		var rCE []int32
		for _, m := range []uint32{3, 4, 5, 0} {
			*memmap.PtrUint32(0x587000, 184448) = m
			rCE = append(rCE, ctest_sub_4C2CE0())
		}
		res = append(res, "guisumn", rLoad, r27F0_skip, r27F0_draw, rCE, *ctestvar_nox_xxx_screenWidth_587000_184452_281(), len(calls))
	}

	// 4. client__draw__plasma.c
	{
		*memmap.PtrUint32(0x5D4594, 1316404) = 0
		vp := newCmem(t, 32)
		vp.set32(0, 0)
		vp.set32(4, 0)
		vp.set32(8, 640)
		vp.set32(12, 480)
		vp.set32(16, 0)
		vp.set32(20, 0)
		dr := newCmem(t, 512)
		dr.set8(432, 0) // coordinate mode
		dr.set8(433, 64)
		dr.set16(437, 100)
		dr.set16(439, 120)
		dr.set16(441, 180)
		dr.set16(443, 160)
		rPl1 := ctest_nox_thing_plasma_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		dr.set8(432, 1) // netcode mode (missing sprites fallback)
		dr.set32(437, 0)
		dr.set32(441, 0)
		rPl2 := ctest_nox_thing_plasma_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		res = append(res, "plasma", rPl1, rPl2, *memmap.PtrUint32(0x5D4594, 1316404), *ctestvar_dword_5d4594_1316408_281())
	}

	var sndIDs []any
	for _, ev := range sounds.evs {
		sndIDs = append(sndIDs, ev.id)
	}
	res = append(res, "sounds", len(sndIDs), sndIDs)

	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "215d2b70258bed680102482c0f7a89b356816f16", got)
}

func TestShopSellInstructionsLookup(t *testing.T) {
	s := newTestServer(t)
	smPath := filepath.Join(t.TempDir(), "strings.json")
	b, err := json.Marshal(map[string]any{
		"entries": []strman.Entry{
			{
				ID:   "guishop.c:SellInstructions",
				Vals: []strman.Variant{{Str: "Click an item in your inventory to sell it."}},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(smPath, b, 0o644))
	require.NoError(t, s.Strings().ReadJSON(smPath))
	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := client.NewClient(nil, nil, s)
	cl.GUI = tg.g
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         s.Strings(),
		calls:      &calls,
	}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })

	old576, old596, old456 := dword_5d4594_1098576, dword_5d4594_1098596, dword_5d4594_1098456
	t.Cleanup(func() {
		dword_5d4594_1098576 = old576
		dword_5d4594_1098596 = old596
		dword_5d4594_1098456 = old456
	})

	shopWin := tg.g.NewWindowRaw(nil, 0, 0, 0, 200, 200, nil)
	ch3806 := tg.g.NewWindowRaw(shopWin, 0, 10, 10, 100, 50, nil)
	ch3806.SetID(3806)
	dword_5d4594_1098576 = uint32(uintptr(shopWin.C()))
	dword_5d4594_1098596 = 0
	dword_5d4594_1098456 = 0

	pt := newCmem(t, 8)
	_ = sub_478B10((*int2)(pt.ptr(0)))

	require.NotZero(t, dword_5d4594_1098596)
	got := GoWString((*uint16)(unsafe.Pointer(uintptr(dword_5d4594_1098596))))
	require.Equal(t, "Click an item in your inventory to sell it.", got)
}
