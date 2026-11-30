package legacy

import (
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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type testClient283 struct {
	*testClient278
}

func (c *testClient283) GameAddStateCode(code gui.StateID) {
	*c.calls = append(*c.calls, "addState", int(code))
}

func TestSmallLegacyFiles283(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(77777)
	s.Rand.Logic.Reset(77777)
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
	rc := &testClient283{
		testClient278: &testClient278{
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
		},
	}
	oldClient, oldImg, oldCon, oldDlg, oldWnd := GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_xxx_dialogMsgBoxCreate_449A10, Nox_new_window_from_file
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
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "loadWnd", name)
		return nil
	}
	oldSpellTitle, oldPlayState := Nox_xxx_spellTitle_424930, GameGetPlayState
	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) { return "Fireball", true }
	GameGetPlayState = func() int { return 3 }
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_xxx_dialogMsgBoxCreate_449A10, Nox_new_window_from_file = oldClient, oldImg, oldCon, oldDlg, oldWnd
		Nox_xxx_spellTitle_424930, GameGetPlayState = oldSpellTitle, oldPlayState
		cl.Objs.List1 = nil
	})

	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	for _, p := range []*uint32{
		ctestvar_dword_8531A0_2576_283(),
		ctestvar_dword_5d4594_1307784_283(),
		ctestvar_dword_5d4594_1308096_283(),
		ctestvar_dword_5d4594_1308100_283(),
		ctestvar_dword_5d4594_1308104_283(),
		ctestvar_dword_5d4594_1308108_283(),
		ctestvar_dword_5d4594_1308112_283(),
		ctestvar_dword_5d4594_1308116_283(),
		ctestvar_dword_5d4594_1308120_283(),
		ctestvar_dword_5d4594_1308124_283(),
		ctestvar_dword_5d4594_1308128_283(),
		ctestvar_dword_5d4594_1308132_283(),
		ctestvar_dword_5d4594_1308136_283(),
		ctestvar_dword_5d4594_1308140_283(),
		ctestvar_dword_5d4594_1308144_283(),
		ctestvar_dword_5d4594_1308148_283(),
		ctestvar_dword_5d4594_1308152_283(),
		ctestvar_nox_client_renderBubbles_80844_283(),
		ctestvar_dword_5d4594_1096264_283(),
		ctestvar_dword_5d4594_1096260_283(),
		ctestvar_dword_5d4594_1096256_283(),
		ctestvar_dword_5d4594_1096252_283(),
	} {
		saveU32(p)
	}

	var res []any

	// 1. client__shell__selcolor.c
	{
		calls = nil
		rShow := ctest_nox_game_showSelColor_4A5D00()
		res = append(res, "selcolor_show", rShow, len(calls))

		// sub_4A68C0: set up mock windows and color palette
		info := newCmem(t, 256)
		*ctestvar_dword_5d4594_1307784_283() = uint32(info.addr(0))
		nameBuf := newCmem(t, 64)
		putUTF16Z(nameBuf, 0, "Alice")
		wName := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 20, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(uintptr(nameBuf.addr(0)))
		})
		*ctestvar_dword_5d4594_1308152_283() = uint32(uintptr(wName.C()))

		mkColWin := func(val uint32, fl uint8) uint32 {
			w := newCmem(t, 64)
			w.set8(4, fl)
			w.set32(32, val)
			return uint32(w.addr(0))
		}
		*ctestvar_dword_5d4594_1308096_283() = mkColWin(0x00010000, 0)
		*ctestvar_dword_5d4594_1308100_283() = mkColWin(0x00020000, 0)
		*ctestvar_dword_5d4594_1308104_283() = mkColWin(0x00030000, 0)
		*ctestvar_dword_5d4594_1308108_283() = mkColWin(0x00040000, 0)
		*ctestvar_dword_5d4594_1308112_283() = mkColWin(0x00050000, 0)
		*ctestvar_dword_5d4594_1308116_283() = mkColWin(0x00060000, 0)
		*ctestvar_dword_5d4594_1308120_283() = mkColWin(0x00070000, 0)
		*ctestvar_dword_5d4594_1308124_283() = mkColWin(0x00080000, 0)
		*ctestvar_dword_5d4594_1308128_283() = mkColWin(0x00090000, 0)
		*ctestvar_dword_5d4594_1308132_283() = mkColWin(0x000A0000, 0)
		*ctestvar_dword_5d4594_1308136_283() = mkColWin(0, 8) // bit 8 set
		*ctestvar_dword_5d4594_1308140_283() = mkColWin(0, 0) // bit 8 clear
		*ctestvar_dword_5d4594_1308144_283() = mkColWin(0, 8)
		*ctestvar_dword_5d4594_1308148_283() = mkColWin(0, 0)

		*memmap.PtrUint8(0x5D4594, 1307796+3) = 0x11
		*memmap.PtrUint8(0x5D4594, 1307796+4) = 0x22
		*memmap.PtrUint8(0x5D4594, 1307796+5) = 0x33
		*memmap.PtrUint8(0x5D4594, 1307796+6) = 0x44
		*memmap.PtrUint8(0x5D4594, 1307796+7) = 0x55
		*memmap.PtrUint8(0x5D4594, 1307796+8) = 0x66

		r68C0 := ctest_sub_4A68C0()
		res = append(res, "selcolor_68C0", r68C0 == uintptr(info.addr(0)),
			info.u8(68), info.u8(69), info.u8(70),
			info.u8(71), info.u8(72), info.u8(73),
			info.u8(74), info.u8(75), info.u8(76),
			info.u8(83), info.u8(84), info.u8(85), info.u8(86), info.u8(87))
	}

	// 2. client__network__inform.c: nox_client_handlePacketInform_4C9BF0
	{
		pkt := newCmem(t, 64)
		var rets []int32
		// Test cases 0..22 (except 0x0E which invokes sub_495210)
		for _, typ := range []uint8{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 99} {
			for k := 0; k < 16; k++ {
				pkt.set8(k, 0)
			}
			pkt.set8(1, typ)
			if typ == 13 {
				for sub := uint32(0); sub <= 4; sub++ {
					pkt.set32(2, sub)
					rets = append(rets, ctest_nox_client_handlePacketInform_4C9BF0(pkt.addr(0)))
				}
			} else if typ == 15 {
				pkt.set8(2, 1)
				for i, ch := range []byte("SignKey\x00") {
					pkt.set8(3+i, ch)
				}
				rets = append(rets, ctest_nox_client_handlePacketInform_4C9BF0(pkt.addr(0)))
			} else {
				pkt.set32(2, 0)
				pkt.set32(6, 0)
				rets = append(rets, ctest_nox_client_handlePacketInform_4C9BF0(pkt.addr(0)))
			}
		}
		res = append(res, "inform", rets)
	}

	// 3. client__gui__guimeter.c
	{
		r710 := ctest_sub_4710B0()
		parentW := tg.g.NewWindowRaw(nil, 0, 0, 0, 200, 200, nil)
		r711 := ctest_sub_471160(int32(uintptr(parentW.C())), 20, 30, 40, 50)

		// nox_xxx_guiHealthManaInit_4714E0: nil playerInfo -> 0, then valid playerInfo -> 1
		*ctestvar_dword_8531A0_2576_283() = 0
		rHM0 := ctest_nox_xxx_guiHealthManaInit_4714E0()
		pInfo := newCmem(t, 4096)
		pInfo.set8(2251, 1) // wizard/conjurer (has mana)
		*ctestvar_dword_8531A0_2576_283() = uint32(pInfo.addr(0))
		noxflags.UnsetGame(noxflags.GameFlag(4096))
		calls = nil
		rHM1 := ctest_nox_xxx_guiHealthManaInit_4714E0()

		// nox_xxx_guiHealthManaTubeDraw_471D10: bubbles enabled, health 50/100
		*ctestvar_nox_client_renderBubbles_80844_283() = 1
		*ctestvar_dword_5d4594_1096264_283() = 0
		*ctestvar_dword_5d4594_1096260_283() = 3
		*ctestvar_dword_5d4594_1096256_283() = 0
		arr0 := cvar(ctestvar_nox_windows_arr_1093036_283(0), 24)
		arr0.set32(4, 50)  // cur
		arr0.set32(8, 100) // max
		arr0.set32(12, 0xFF0000)
		wTube := tg.g.NewWindowRaw(nil, 0, 10, 10, 25, 125, nil)
		wTubeMem := cvar(wTube.C(), 64)
		wTubeMem.set32(32, 0) // index 0 = health
		rTube1 := ctest_nox_xxx_guiHealthManaTubeDraw_471D10(int32(uintptr(wTube.C())))
		arr0.set32(8, 0) // max == 0 branch
		rTube0 := ctest_nox_xxx_guiHealthManaTubeDraw_471D10(int32(uintptr(wTube.C())))

		res = append(res, "guimeter", r710, r711 != 0, rHM0, rHM1, rTube1, rTube0,
			*ctestvar_dword_5d4594_1096260_283(), *ctestvar_dword_5d4594_1096256_283(), len(calls))
	}

	var sndIDs []any
	for _, ev := range sounds.evs {
		sndIDs = append(sndIDs, ev.id)
	}
	res = append(res, "sounds", len(sndIDs), sndIDs)

	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "d7f52c4c3b73088737015f75b0d43c676e0ac72c", got)
}
