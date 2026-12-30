package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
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

type testClient278 struct {
	*testClient277
	vp *noxrender.Viewport
}

func (c *testClient278) Viewport() *noxrender.Viewport { return c.vp }

func TestSmallLegacyFiles278(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(54321)
	s.Rand.Logic.Reset(54321)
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
	lightMem.set8(0, 200)
	lightMem.set8(4, 150)
	lightMem.set8(8, 100)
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
	oldClient, oldImg := GetClient, Nox_xxx_gLoadImg
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "loadImg", name)
		return nil
	}
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg = oldClient, oldImg
		cl.Objs.List1 = nil
	})

	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveI32 := func(p *int32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveU32(ctestvar_dword_5d4594_1304328_278())
	saveU32(ctestvar_dword_5d4594_1522620_278())
	saveU32(ctestvar_dword_5d4594_1522624_278())
	saveU32(ctestvar_dword_5d4594_1522628_278())
	saveU32(ctestvar_dword_5d4594_1522632_278())
	saveU32(ctestvar_dword_5d4594_1522612_278())
	saveU32(ctestvar_dword_5d4594_1522604_278())
	saveU32(ctestvar_dword_5d4594_1045596_278())
	saveU32(ctestvar_dword_5d4594_1045556_278())
	saveU32(ctestvar_dword_5d4594_1045520_278())
	saveU32(ctestvar_dword_5d4594_1045552_278())
	saveU32(ctestvar_dword_5d4594_1045584_278())
	saveU32(ctestvar_dword_5d4594_1045588_278())
	saveU32(ctestvar_dword_5d4594_1045532_278())
	saveU32(ctestvar_dword_5d4594_1045528_278())
	saveU32(ctestvar_dword_5d4594_1045516_278())
	saveU32(ctestvar_nox_server_sendMotd_108752_278())
	saveU32(ctestvar_dword_5d4594_1309812_278())
	saveU32(ctestvar_dword_5d4594_1307724_278())
	saveU32(ctestvar_nox_wnd_xxx_1307732_278())
	saveU32(ctestvar_dword_5d4594_1307736_278())
	saveU32(ctestvar_dword_8531A0_2576_278())
	saveU32(ctestvar_nox_color_white_2523948_278())
	saveI32(ctestvar_nox_win_width_277())
	saveI32(ctestvar_nox_win_height_277())
	*ctestvar_nox_win_width_277() = 800
	*ctestvar_nox_win_height_277() = 600
	*ctestvar_nox_color_white_2523948_278() = 0xFFFFFF

	cmemAt(memmap.PtrOff(0x587000, 185464), 4).restored(t).set32(0, 10000)

	var res []any

	// 1. nox_thing_door_draw (client__draw__doordraw.c)
	{
		vp := newCmem(t, 64)
		vp.set32(0, 0)
		vp.set32(4, 0)
		vp.set32(8, 800)
		vp.set32(12, 600)
		imgs := newCmem(t, 256)
		drawData := newCmem(t, 32)
		drawData.set32(4, uint32(imgs.addr(0))) // images ptr
		drawData.set32(8, uint32(imgs.addr(0)))
		dr := newCmem(t, 512)
		dr.set32(12, 300)
		dr.set32(16, 400)
		dr.set32(304, uint32(drawData.addr(0))) // field_76
		// Case A: flag 4096 off -> returns 1 without lock overlay
		noxflags.UnsetGame(noxflags.GameFlag(4096))
		calls = nil
		r0 := ctest_nox_thing_door_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r0)
		// Case B: flag 4096 on, field_108_1 == 1, test all 4 orientations (0, 8, 16, 24) and lock types (1, 2)
		noxflags.SetGame(noxflags.GameFlag(4096))
		dr.set8(433, 1) // field_108_1
		for _, dir := range []uint8{0, 8, 16, 24} {
			for _, lock := range []uint8{1, 2} {
				dr.set8(300, dir) // field_74_4
				dr.set8(434, lock)
				r := ctest_nox_thing_door_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
				require.Equal(t, int32(1), r)
			}
		}
		res = append(res, "door", r0, len(calls))
	}

	// 2. nox_thing_monster_gen_draw (client__draw__mgendraw.c)
	{
		vp := newCmem(t, 64)
		imgs := newCmem(t, 64)
		mgenData := newCmem(t, 128)
		for st := 0; st < 4; st++ {
			mgenData.set32(4+4*st, uint32(imgs.addr(0)))
			mgenData.set8(24+st, 4) // count
			mgenData.set8(29+st, 1) // delay
			mgenData.set32(36+4*st, 2)
		}
		mgenData.set32(20, uint32(imgs.addr(0))) // overlay images
		mgenData.set8(28, 3)                     // overlay count
		mgenData.set8(33, 1)                     // overlay delay
		dr := newCmem(t, 512)
		dr.set32(12, 100)
		dr.set32(16, 200)
		dr.set32(128, 5)
		dr.set32(304, uint32(mgenData.addr(0)))
		// Normal state 0 (kind 2)
		r1 := ctest_nox_thing_monster_gen_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// State 1 (flags70 & 0x100), kind 4 (random)
		dr.set32(280, 0x100)
		mgenData.set32(36+4*1, 4)
		r2 := ctest_nox_thing_monster_gen_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// State 3 (flags70 & 0x800), with countdown at +432 == 1 -> transitions flags70
		dr.set32(280, 0x800)
		dr.set32(112, 0xFFFFFFFF)
		dr.set32(120, 0xFFFFFFFF)
		dr.set32(432, 1)
		mgenData.set32(36+4*3, 5)
		r3 := ctest_nox_thing_monster_gen_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Default kind (invalid) -> returns 0
		mgenData.set32(36+4*3, 99)
		r4 := ctest_nox_thing_monster_gen_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		res = append(res, "mgen", r1, r2, r3, r4, dr.u32(112), dr.u32(120), dr.u32(280), dr.u32(432))
	}

	// 3. nox_thing_bubble_draw (client__draw__bubbledraw.c)
	{
		vp := newCmem(t, 64)
		vp.set32(0, 10)
		vp.set32(4, 20)
		dr := newCmem(t, 512)
		dr.set32(12, 100)
		dr.set32(16, 200)
		dr.set16(104, 15) // z >= 0
		dr.set32(432, 0x112233)
		dr.set32(436, 0x445566)
		dr.set8(440, 4) // radius -> grows to 5, switches mode 1->2
		dr.set8(441, 1) // mode 1 (grow)
		dr.set8(442, 1) // timer -> hits 0
		dr.set8(443, 3) // reload timer
		dr.set8(444, 2) // dir reload
		dr.set8(445, 1) // dir timer -> flips 446
		dr.set8(446, 2) // z delta
		calls = nil
		s.SetFrame(201) // 201 & 3 != 0 -> updates z
		r1 := ctest_nox_thing_bubble_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r1)
		// Mode 2 (shrink)
		dr.set8(442, 1)
		r2 := ctest_nox_thing_bubble_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r2)
		// Decay trigger: field_356 <= gameFrame
		dr.set32(356, 200)
		r3 := ctest_nox_thing_bubble_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r3)
		res = append(res, "bubble", r1, r2, r3, dr.u16(104), dr.u8(440), dr.u8(441), dr.u8(442), dr.u8(445), dr.u8(446), len(calls))
		s.SetFrame(200)
	}

	// 4. nox_thing_animate_draw (client__draw__animdraw.c)
	{
		vp := newCmem(t, 64)
		imgs := newCmem(t, 32)
		anim := newCmem(t, 32)
		anim.set32(0, uint32(imgs.addr(0)))
		anim.set32(4, uint32(imgs.addr(0)))
		anim.set8(8, 4) // count
		anim.set8(9, 1) // frame_dur
		dr := newCmem(t, 512)
		dr.set32(128, 3)
		dr.set32(304, uint32(anim.addr(0)))
		dr.set32(308, 2)
		dr.set32(316, 198)
		// Kind 0 (clamp)
		anim.set32(12, 0)
		r0 := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Kind 1 (non-expired)
		anim.set32(12, 1)
		r1 := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Kind 2 (flags30 & 0x1000000)
		anim.set32(12, 2)
		dr.set32(120, 0x1000000)
		r2 := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Kind 2 (flags28 & 0x10000000, gameFlag 32 off -> early return 1)
		dr.set32(120, 0)
		dr.set32(112, 0x10000000)
		noxflags.UnsetGame(noxflags.GameFlag(32))
		r2b := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Kind 3 (alpha fade)
		anim.set32(12, 3)
		r3 := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Kind 4 (random)
		anim.set32(12, 4)
		r4 := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Kind 5 (explicit frame)
		anim.set32(12, 5)
		r5 := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		// Default kind
		anim.set32(12, 99)
		rDef := ctest_nox_thing_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		res = append(res, "animdraw", r0, r1, r2, r2b, r3, r4, r5, rDef)
	}

	// 5. nox_xxx_clientDrawAll_436100_draw_A, draw_B, sub_436F50 (client__system__client.c)
	{
		oldConFlag := Nox_gui_console_flagXxx_451410
		Nox_gui_console_flagXxx_451410 = func() int { return 0 }
		t.Cleanup(func() { Nox_gui_console_flagXxx_451410 = oldConFlag })
		calls = nil
		*memmap.PtrUint32(0x5D4594, 814540) = 0
		t.Cleanup(func() { *memmap.PtrUint32(0x5D4594, 814540) = 0 })
		ctest_nox_xxx_clientDrawAll_436100_draw_A()

		putUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 811376), 256), 0, "Line1\nLine2")
		*memmap.PtrUint32(0x5D4594, 811060) = 0
		*memmap.PtrUint32(0x5D4594, 811888) = 0
		bgName, freeBg := alloc.CString("LoadBG")
		defer freeBg()
		oldBg := *memmap.PtrUint32(0x587000, 85712)
		*memmap.PtrUint32(0x587000, 85712) = uint32(uintptr(unsafe.Pointer(bgName)))
		t.Cleanup(func() {
			*memmap.PtrUint32(0x587000, 85712) = oldBg
			*memmap.PtrUint32(0x5D4594, 811888) = 0
		})
		ctest_nox_xxx_clientDrawAll_436100_draw_B()

		// sub_436F50 with drawable at 0x852978+8 and playerInfo at dword_8531A0_2576
		dr := newCmem(t, 64)
		dr.set32(12, 123)
		dr.set32(16, 456)
		pInfo := newCmem(t, 4096)
		pInfo.set8(2251, 0)
		pInfo.set8(3684, 5)
		clsName, freeCls := alloc.CString("Warrior")
		defer freeCls()
		oldCls := *memmap.PtrUint32(0x587000, 29456)
		*memmap.PtrUint32(0x587000, 29456) = uint32(uintptr(unsafe.Pointer(clsName)))
		oldDr := *memmap.PtrUint32(0x852978, 8)
		*memmap.PtrUint32(0x852978, 8) = uint32(dr.addr(0))
		*ctestvar_dword_8531A0_2576_278() = uint32(pInfo.addr(0))
		t.Cleanup(func() {
			*memmap.PtrUint32(0x587000, 29456) = oldCls
			*memmap.PtrUint32(0x852978, 8) = oldDr
		})
		rF50 := ctest_sub_436F50()
		res = append(res, "client_sys", rF50, len(calls), getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 811120), 256), 0))
	}

	// 6. sub_4A22A0 (client__shell__mainmenu.c)
	{
		w := tg.g.NewWindowRaw(nil, 0, 10, 20, 100, 50, nil)
		drawData := newCmem(t, 64)
		drawData.set32(20, 0x112233) // a2[5]
		drawData.set32(24, 0)        // a2[6]
		drawData.set32(40, 0)        // a2[10]
		old836 := *memmap.PtrUint32(0x587000, 168836)
		old832 := *memmap.PtrUint32(0x587000, 168832)
		*memmap.PtrUint32(0x587000, 168836) = 0
		*memmap.PtrUint32(0x587000, 168832) = 0
		t.Cleanup(func() {
			*memmap.PtrUint32(0x587000, 168836) = old836
			*memmap.PtrUint32(0x587000, 168832) = old832
		})
		calls = nil
		// Branch A: flags bit 7 clear -> draws filled rect
		r1 := ctest_sub_4A22A0((*nox_window)(w.C()), (*nox_window_data)(drawData.ptr(0)))
		// Branch B: flags bit 7 set -> draws image (flag 2 off and on)
		wm := cmemAt(w.C(), 128)
		wm.set8(4, 0x80)
		wm.set8(36, 0)
		r2 := ctest_sub_4A22A0((*nox_window)(w.C()), (*nox_window_data)(drawData.ptr(0)))
		wm.set8(36, 2)
		r3 := ctest_sub_4A22A0((*nox_window)(w.C()), (*nox_window_data)(drawData.ptr(0)))
		res = append(res, "mainmenu", r1, r2, r3, len(calls))
	}

	// 7. nox_xxx_netDrawRays_49BDD0 (client__draw__drawrays.c)
	{
		oldCnt := *memmap.PtrUint32(0x5D4594, 1304308)
		old316 := *memmap.PtrUint32(0x5D4594, 1304316)
		*memmap.PtrUint32(0x5D4594, 1304308) = 96 // >= 96 -> early return 96
		t.Cleanup(func() {
			*memmap.PtrUint32(0x5D4594, 1304308) = oldCnt
			*memmap.PtrUint32(0x5D4594, 1304316) = old316
		})
		pkt := newCmem(t, 16)
		pkt.set8(0, 0x7D)
		pkt.set16(1, 100)
		pkt.set16(3, 200)
		pkt.set16(5, 140)
		pkt.set16(7, 240)
		rFull := ctest_nox_xxx_netDrawRays_49BDD0(pkt.ptr(0))
		require.Equal(t, int32(96), rFull)
		// Unknown opcode -> default returns *a1 - 125
		*memmap.PtrUint32(0x5D4594, 1304308) = 0
		*memmap.PtrUint32(0x5D4594, 1304316) = 1
		pkt.set8(0, 0x50)
		rUnk := ctest_nox_xxx_netDrawRays_49BDD0(pkt.ptr(0))
		require.Equal(t, int32(0x50-125), rUnk)
		res = append(res, "drawrays", rFull, rUnk)
	}

	// 8. sub_4CBD30 & sub_4CBF60 (client__shell__inputcfg__inputcfg.c)
	{
		oldParse := Nox_client_parseConfigHotkeysLine_42CF50
		oldBind := Nox_xxx_bindevent_bindNameByTitle_42EA40
		oldKeyName := Nox_xxx_keybind_nameByTitle_42E960
		var parsedLines []string
		Nox_client_parseConfigHotkeysLine_42CF50 = func(s string) int {
			parsedLines = append(parsedLines, s)
			return 1
		}
		Nox_xxx_bindevent_bindNameByTitle_42EA40 = func(title string) *keybind.BindEvent {
			return &keybind.BindEvent{Name: "ToggleQuitMenu"}
		}
		Nox_xxx_keybind_nameByTitle_42E960 = func(title string) keybind.Key {
			return keybind.KeyEsc
		}
		t.Cleanup(func() {
			Nox_client_parseConfigHotkeysLine_42CF50 = oldParse
			Nox_xxx_bindevent_bindNameByTitle_42EA40 = oldBind
			Nox_xxx_keybind_nameByTitle_42E960 = oldKeyName
		})

		w20 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		w24 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		w28 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		w04 := tg.g.NewWindowRaw(nil, 0, 0, 0, 100, 100, nil)
		c921 := tg.g.NewWindowRaw(w04, 0, 0, 0, 20, 20, nil)
		c921.SetID(921)
		lbData := newCmem(t, 64)
		lbData.set16(44, 0) // 0 items in listbox -> exercises reset + Esc binding path
		cmemAt(w20.C(), 64).set32(32, uint32(lbData.addr(0)))
		*ctestvar_dword_5d4594_1522620_278() = uint32(uintptr(w20.C()))
		*ctestvar_dword_5d4594_1522624_278() = uint32(uintptr(w24.C()))
		*ctestvar_dword_5d4594_1522628_278() = uint32(uintptr(w28.C()))
		*ctestvar_dword_5d4594_1522604_278() = uint32(uintptr(w04.C()))
		rD30 := ctest_sub_4CBD30()
		// sub_4CBF60: msg 23 -> returns 1
		r23 := ctest_sub_4CBF60((*nox_window)(w20.C()), 23, 0, 0)
		require.Equal(t, int32(1), r23)
		res = append(res, "inputcfg", rD30, r23, parsedLines)
	}

	// 9. nox_xxx_gui_4AD320 & sub_4AD840 (client__gui__servopts__general.c)
	{
		oldNewWnd := Nox_new_window_from_file
		t.Cleanup(func() { Nox_new_window_from_file = oldNewWnd })
		fname, freeFname := alloc.CString("general.wnd")
		defer freeFname()
		var oldFnames [4]uint32
		for idx := 0; idx < 4; idx++ {
			oldFnames[idx] = *memmap.PtrUint32(0x587000, 173556+uintptr(4*idx))
			*memmap.PtrUint32(0x587000, 173556+uintptr(4*idx)) = uint32(uintptr(unsafe.Pointer(fname)))
		}
		t.Cleanup(func() {
			for idx := 0; idx < 4; idx++ {
				*memmap.PtrUint32(0x587000, 173556+uintptr(4*idx)) = oldFnames[idx]
			}
		})
		parent := tg.g.NewWindowRaw(nil, 0, 0, 0, 400, 300, nil)
		root := tg.g.NewWindowRaw(nil, 0, 0, 0, 200, 200, nil)
		for _, id := range []uint{10301, 10302, 10304, 10305, 10306, 10319} {
			ch := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
			ch.SetID(id)
		}
		Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
			return root
		}
		*ctestvar_dword_5d4594_1309812_278() = 0
		*ctestvar_nox_server_sendMotd_108752_278() = 1
		noxflags.SetGame(noxflags.GameFlag(1056))
		noxflags.SetEngine(noxflags.EngineNoRendering)
		r1 := ctest_nox_xxx_gui_4AD320((*nox_window)(parent.C()))
		require.Equal(t, int32(uintptr(root.C())), r1)
		// Second call while already loaded -> returns 0
		r2 := ctest_nox_xxx_gui_4AD320((*nox_window)(parent.C()))
		require.Equal(t, int32(0), r2)
		r840 := ctest_sub_4AD840()
		res = append(res, "servopts_gen", r1 == int32(uintptr(root.C())), r2, r840 == int32(uintptr(root.C())))
	}

	// 10. sub_454740 (client__gui__servopts__access.c)
	{
		old4D6F30 := Sub_4D6F30
		Sub_4D6F30 = func() int { return 0 }
		t.Cleanup(func() { Sub_4D6F30 = old4D6F30 })
		root := tg.g.NewWindowRaw(nil, 0, 0, 0, 300, 200, nil)
		for _, id := range []uint{10124, 10136, 10206, 10207} {
			ch := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
			ch.SetID(id)
		}
		w584 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w588 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w556 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w520 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w552 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w532 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w528 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w568 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w572 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w524 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		w592 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)

		lbSel := newCmem(t, 32)
		lbData := newCmem(t, 64)
		lbData.set32(48, uint32(lbSel.addr(0)))
		cmemAt(w552.C(), 64).set32(32, uint32(lbData.addr(0)))

		*ctestvar_dword_5d4594_1045516_278() = uint32(uintptr(root.C()))
		*ctestvar_dword_5d4594_1045584_278() = uint32(uintptr(w584.C()))
		*ctestvar_dword_5d4594_1045588_278() = uint32(uintptr(w588.C()))
		*ctestvar_dword_5d4594_1045556_278() = uint32(uintptr(w556.C()))
		*ctestvar_dword_5d4594_1045520_278() = uint32(uintptr(w520.C()))
		*ctestvar_dword_5d4594_1045552_278() = uint32(uintptr(w552.C()))
		*ctestvar_dword_5d4594_1045532_278() = uint32(uintptr(w532.C()))
		*ctestvar_dword_5d4594_1045528_278() = uint32(uintptr(w528.C()))
		*memmap.PtrUint32(0x5D4594, 1045568) = uint32(uintptr(w568.C()))
		*memmap.PtrUint32(0x5D4594, 1045572) = uint32(uintptr(w572.C()))
		*memmap.PtrUint32(0x5D4594, 1045524) = uint32(uintptr(w524.C()))
		*memmap.PtrUint32(0x5D4594, 1045592) = uint32(uintptr(w592.C()))
		t.Cleanup(func() {
			*memmap.PtrUint32(0x5D4594, 1045568) = 0
			*memmap.PtrUint32(0x5D4594, 1045572) = 0
			*memmap.PtrUint32(0x5D4594, 1045524) = 0
			*memmap.PtrUint32(0x5D4594, 1045592) = 0
		})
		_ = ctest_sub_454740()
		res = append(res, "servopts_access", *ctestvar_dword_5d4594_1045596_278() == uint32(uintptr(w528.C())))
	}

	// 11. sub_4A4A20 & sub_4A4B70 (client__shell__selclass.c)
	{
		root := tg.g.NewWindowRaw(nil, 0, 0, 0, 300, 200, nil)
		c605 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		c605.SetID(605)
		c602 := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		c602.SetID(602)
		btnOk := tg.g.NewWindowRaw(root, 0, 0, 0, 40, 20, nil)
		pData := newCmem(t, 128)
		*ctestvar_dword_5d4594_1307724_278() = uint32(pData.addr(0))
		*ctestvar_dword_5d4594_1307736_278() = uint32(uintptr(root.C()))
		*memmap.PtrUint32(0x5D4594, 1307728) = uint32(uintptr(btnOk.C()))
		t.Cleanup(func() { *memmap.PtrUint32(0x5D4594, 1307728) = 0 })

		descKey, freeDesc := alloc.CString("ClassDesc")
		defer freeDesc()
		// 602 - 89 = 513 -> uint8(513) = 1
		oldKey := *memmap.PtrUint32(0x587000, 170208+4*1)
		*memmap.PtrUint32(0x587000, 170208+4*1) = uint32(uintptr(unsafe.Pointer(descKey)))
		t.Cleanup(func() { *memmap.PtrUint32(0x587000, 170208+4*1) = oldKey })

		// Unknown msg -> 0
		r0 := ctest_sub_4A4A20(uintptr(root.C()), 999, (*nox_window)(c602.C()), 0)
		// Msg 16389 on ID 602 -> sets byte +66 to uint8(602-89)=1, sets 1307740=602, returns 1
		r1 := ctest_sub_4A4A20(uintptr(root.C()), 16389, (*nox_window)(c602.C()), 0)
		// Msg 16391 on ID 602 -> returns 1
		r2 := ctest_sub_4A4A20(uintptr(root.C()), 16391, (*nox_window)(c602.C()), 0)
		// sub_4A4B70 with empty preset table (*v3 == 0) -> returns class index
		emptyTbl := newCmem(t, 16)
		oldTbl := *memmap.PtrUint32(0x587000, 170156+4*1)
		*memmap.PtrUint32(0x587000, 170156+4*1) = uint32(emptyTbl.addr(0))
		t.Cleanup(func() { *memmap.PtrUint32(0x587000, 170156+4*1) = oldTbl })
		rB70 := ctest_sub_4A4B70(0)
		res = append(res, "selclass", r0, r1, r2, pData.u8(66), *memmap.PtrUint32(0x5D4594, 1307740), rB70)
	}

	// 12. nox_xxx_dieArmor_54E170_obj_die & nox_xxx_dieWeapon_54E370_obj_die (server__object__die__die.c)
	var genericArmorPos uintptr
	{
		s.Nox_xxx_equipArmor_415AB0()
		for _, mat := range []uint16{0x10, 0x08, 0x04, 0x02, 0x00} {
			item := newCmem(t, 1024)
			item.set16(24, mat)
			item.setf32(56, 100.0)
			item.setf32(60, 200.0)
			if mat == 0 {
				genericArmorPos = uintptr(item.ptr(56))
			}
			ctest_nox_xxx_dieArmor_54E170_obj_die(uintptr(item.ptr(0)))
		}
		for _, mat := range []uint16{0x10, 0x08, 0x00} {
			item := newCmem(t, 1024)
			item.set16(24, mat)
			item.setf32(56, 150.0)
			item.setf32(60, 250.0)
			ctest_nox_xxx_dieWeapon_54E370_obj_die(uintptr(item.ptr(0)))
		}
		res = append(res, "obj_die_ok", true)
	}

	var sndIDs []int
	for _, ev := range sounds.evs {
		id := int(ev.id)
		if uintptr(uint32(id)) == genericArmorPos {
			id = -1
		}
		sndIDs = append(sndIDs, id)
	}
	res = append(res, "sounds", sndIDs)

	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "5ca3bbc46f1776486077bb0802e7790caace9f21", got)
}
