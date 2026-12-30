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
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles282(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(11223)
	s.Rand.Logic.Reset(11223)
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
	old413A00 := Sub_413A00
	Sub_413A00 = func(v int) { calls = append(calls, "pause", v) }
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg, GetConsole, Nox_xxx_dialogMsgBoxCreate_449A10 = oldClient, oldImg, oldCon, oldDlg
		Sub_413A00 = old413A00
		cl.Objs.List1 = nil
	})

	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveU32(ctestvar_nox_wnd_quitMenu_825760_282())
	saveU32(ctestvar_dword_5d4594_1045684_282())
	saveU32(ctestvar_dword_5d4594_1045688_282())
	saveU32(ctestvar_dword_5d4594_1045692_282())

	var res []any

	// 1. client__gui__guiquit.c
	{
		qWin := tg.g.NewWindowRaw(nil, 0, 0, 0, 220, 330, nil)
		for _, id := range []uint{9001, 9002, 9003, 9004, 9005, 9006, 9007, 9008, 9009} {
			ch := tg.g.NewWindowRaw(qWin, 0, 10, 10, 100, 20, nil)
			ch.SetID(id)
		}
		*ctestvar_nox_wnd_quitMenu_825760_282() = uint32(uintptr(qWin.C()))
		qWin.Hide() // sets hidden flag 0x10
		noxflags.UnsetGame(noxflags.GameFlag(2048))
		oldHost := *memmap.PtrUint32(0x852978, 8)
		*memmap.PtrUint32(0x852978, 8) = 0
		t.Cleanup(func() { *memmap.PtrUint32(0x852978, 8) = oldHost })

		// Toggle open (multiplayer), then toggle close
		ctest_sub_445C40()
		flOpen := qWin.GetFlags()
		ctest_sub_445C40()
		flClosed := qWin.GetFlags()

		// Toggle open in solo mode (flag 2048)
		noxflags.SetGame(noxflags.GameFlag(2048))
		ctest_sub_445C40()
		flSolo := qWin.GetFlags()
		ctest_sub_445C40()

		// nox_xxx_menuGameOnButton_445840: non-16391, default, 9004 (quit confirm), 9006 (resume)
		btn := newCmem(t, 64)
		btn.set32(0, 9999)
		btn.set32(36, 0xFF)
		rBtnOther := ctest_nox_xxx_menuGameOnButton_445840((*nox_window)(qWin.C()), 100, (*nox_window)(btn.ptr(0)), 0)
		rBtnDef := ctest_nox_xxx_menuGameOnButton_445840((*nox_window)(qWin.C()), 16391, (*nox_window)(btn.ptr(0)), 0)
		btn9004 := newCmem(t, 64)
		btn9004.set32(0, 9004)
		btn9004.set32(36, 0xFF)
		calls = nil
		rBtn4 := ctest_nox_xxx_menuGameOnButton_445840((*nox_window)(qWin.C()), 16391, (*nox_window)(btn9004.ptr(0)), 0)
		res = append(res, "guiquit", uint32(flOpen), uint32(flClosed), uint32(flSolo), rBtnOther, rBtnDef, btn.u32(36), rBtn4, btn9004.u32(36), len(calls))
	}

	// 2. client__gui__servopts__playrlst.c
	{
		// When already loaded (non-zero), load returns 0
		pWin := tg.g.NewWindowRaw(nil, 0, 0, 0, 300, 300, nil)
		ch502 := tg.g.NewWindowRaw(pWin, 0, 0, 0, 100, 100, nil)
		ch502.SetID(10502)
		ch507 := tg.g.NewWindowRaw(pWin, 0, 0, 0, 50, 20, nil)
		ch507.SetID(10507)
		ch509 := tg.g.NewWindowRaw(pWin, 0, 0, 0, 50, 20, nil)
		ch509.SetID(10509)
		*ctestvar_dword_5d4594_1045684_282() = uint32(uintptr(pWin.C()))
		*ctestvar_dword_5d4594_1045688_282() = uint32(uintptr(ch507.C()))
		*ctestvar_dword_5d4594_1045692_282() = uint32(uintptr(ch509.C()))

		rAlready := ctest_nox_xxx_guiServerPlayersLoad_456270(nil)
		rOther := ctest_sub_4567C0(0, 123, (*nox_window)(ch509.C()), 0)
		calls = nil
		rRename := ctest_sub_4567C0(0, 16391, (*nox_window)(ch509.C()), 0)
		r10502 := ctest_sub_4567C0(0, 16400, (*nox_window)(ch502.C()), 0)

		// sub_457010 & sub_457230
		teamMem := newCmem(t, 80)
		teamMem.set8(57, 1)
		wTeam := newCmem(t, 64)
		putUTF16Z(wTeam, 0, "RedTeam")
		r7010 := ctest_sub_457010(teamMem.addr(0), wTeam.ptr(0))
		r7230 := ctest_sub_457230(wTeam.ptr(0))
		res = append(res, "playrlst", rAlready, rOther, rRename, r10502, r7010, r7230 == 0, len(calls))
	}

	// 3. client__gui__tooltip.c: nox_xxx_clientAskInfoMb_4BF050
	{
		*memmap.PtrUint16(0x5D4594, 1319048) = 0
		sNil := ctest_nox_xxx_clientAskInfoMb_4BF050(nil)

		// Book (flags 0x100, sub 1, spell 0 -> requests code & sets 137; then 137 -> returns empty)
		drBook := newCmem(t, 512)
		drBook.set32(28*4, 0x100)
		drBook.set32(29*4, 1)
		drBook.set32(108*4, 0)
		sBook0 := ctest_nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(drBook.ptr(0)))
		bookValAfter := drBook.u32(108 * 4)
		sBook137 := ctest_nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(drBook.ptr(0)))

		// Scroll (flags 0x100, sub 2, val 0 -> sets 41)
		drScr := newCmem(t, 512)
		drScr.set32(28*4, 0x100)
		drScr.set32(29*4, 2)
		drScr.set32(108*4, 0)
		_ = ctest_nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(drScr.ptr(0)))
		scrValAfter := drScr.u32(108 * 4)

		// Ability book (flags 0x100, sub 4, val 0 -> sets 6)
		drAb := newCmem(t, 512)
		drAb.set32(28*4, 0x100)
		drAb.set32(29*4, 4)
		drAb.set32(108*4, 0)
		_ = ctest_nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(drAb.ptr(0)))
		abValAfter := drAb.u32(108 * 4)

		// Equipment with missing def -> NoArmsInfo
		drEq := newCmem(t, 512)
		drEq.set32(28*4, 0x1000000)
		drEq.set32(27*4, 0)
		sEq := ctest_nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(drEq.ptr(0)))

		res = append(res, "tooltip", sNil, sBook0, bookValAfter, sBook137, scrValAfter, abValAfter, sEq)
	}

	// 4. client__draw__glowdraw.c
	{
		vp := newCmem(t, 32)
		vp.set32(0, 0)
		vp.set32(4, 0)
		vp.set32(8, 640)
		vp.set32(12, 480)
		vp.set32(16, 0)
		vp.set32(20, 0)

		cl.Objs.Init(16)
		t.Cleanup(cl.Objs.Free)
		drObj := cl.Objs.New()
		dr := cvar(drObj.C(), 512)
		dr.set32(12, 100)
		dr.set32(16, 120)
		dr.set32(32, 60)
		dr.set32(36, 80)
		dr.set16(104, 15)
		dr.set16(106, 0)
		dr.set32(444, 190) // start frame
		dr.set32(448, 220) // end frame > 200
		dr.set8(296, 1)
		dr.set8(442, 6)

		calls = nil
		r1 := ctest_sub_4B6770((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)), 0xFFFFFF, 0x00FF00)
		r2 := ctest_nox_thing_magic_sparkle_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r3 := ctest_nox_thing_pixie_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r4 := ctest_nox_thing_pixie_dust_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r5 := ctest_nox_thing_blue_rain_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r6 := ctest_nox_thing_rain_orb_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r7 := ctest_nox_thing_red_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r8 := ctest_nox_thing_blue_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r9 := ctest_nox_thing_cyan_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r10 := ctest_nox_thing_green_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r11 := ctest_nox_thing_yellow_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r12 := ctest_nox_thing_violet_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r13 := ctest_nox_thing_death_ball_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r14 := ctest_nox_thing_white_spark_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r15 := ctest_nox_thing_glow_orb_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		r16 := ctest_nox_thing_glow_orb_move_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))

		res = append(res, "glowdraw", r1, r2, r3, r4, r5, r6, r7, r8, r9, r10, r11, r12, r13, r14, r15, r16, dr.u16(104), len(calls))
	}

	var sndIDs []any
	for _, ev := range sounds.evs {
		sndIDs = append(sndIDs, ev.id)
	}
	res = append(res, "sounds", len(sndIDs), sndIDs)

	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "4839131f0a16129712bd5bbf933af7f7de3b91f6", got)
}
