package legacy

import (
	"encoding/binary"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/stretchr/testify/require"
)

func TestGlobals292And293DrawAndBubblePointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.SetTickRate(30)
	s.SetFrame(300)

	tg := newTestGUI(t)
	var drawCalls []any
	r201 := &testRender201{calls: &drawCalls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := &client.Client{GUI: tg.g, Server: s}
	drPool := make([]*client.Drawable, 0, 64)
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         strman.New(),
		calls:      &drawCalls,
	}
	oldGetClient := GetClient
	GetClient = func() Client { return rc }
	defer func() { GetClient = oldGetClient }()
	oldRenderGUI := Nox_client_getRenderGUI
	Nox_client_getRenderGUI = func() int { return 0 }
	defer func() { Nox_client_getRenderGUI = oldRenderGUI }()
	old437260 := Sub_437260
	Sub_437260 = func() {}
	defer func() { Sub_437260 = old437260 }()
	oldSpellIcon := Nox_xxx_spellIcon_424A90
	Nox_xxx_spellIcon_424A90 = func(int) unsafe.Pointer { return nil }
	defer func() { Nox_xxx_spellIcon_424A90 = oldSpellIcon }()
	_ = drPool

	// 1. globals292: nox_xxx_createTextBubble_48D880 (6 sites), sub_48DCF0 (11 sites) & sub_48D990 (1 site).
	{
		memHead := cvar(memmap.PtrOff(0x5D4594, 1197368), 4).restored(t)
		_ = memHead
		gTail := cvar(ctestvar292_chatTail()).restored(t)
		gAllocChat := cvar(ctestvar292_allocChat()).restored(t)

		chatCls := alloc.NewClass("test_chat_292", 704, 4)
		defer chatCls.Free()
		stU32(gAllocChat.ptr(0), 0, uint32(uintptr(chatCls.UPtr())))
		*memmap.PtrUint32(0x5D4594, 1197368) = 0
		stU32(gTail.ptr(0), 0, 0)

		dr, freeDr := alloc.New(client.Drawable{})
		defer freeDr()
		dr.NetCode32 = 42
		dr.PosVec = image.Pt(250, 300)
		cl.Objs.List1 = dr
		t.Cleanup(func() { cl.Objs.List1 = nil })

		// Build packet for nox_xxx_createTextBubble_48D880: [1..2]=netcode(42), [4..7]=pos, [8]=len(5), [9..10]=duration(100).
		pkt, freePkt := alloc.Calloc(1, 16)
		defer freePkt()
		stU16(pkt, 1, 42)
		stU16(pkt, 4, 250)
		stU16(pkt, 6, 300)
		stU8(pkt, 8, 5)
		stU16(pkt, 9, 100) // non-zero explicit duration -> frame = 300 + 100 = 400 > 300
		wtxt, freeWTxt := alloc.Calloc(8, 2)
		defer freeWTxt()
		stU16(wtxt, 0, 'H')
		stU16(wtxt, 2, 'i')
		ctest_nox_xxx_createTextBubble_48D880((*textBubblePacket292)(pkt), wtxt)
		require.NotEqual(t, uint32(0), memmap.Uint32(0x5D4594, 1197368))

		// Second bubble with duration=0 at non-overlapping position to exercise default duration calc & tail append.
		stU16(pkt, 1, 43)
		stU16(pkt, 4, 500)
		stU16(pkt, 6, 400)
		stU16(pkt, 9, 0)
		ctest_nox_xxx_createTextBubble_48D880((*textBubblePacket292)(pkt), wtxt)

		// Viewport int32[6]: Screen.Min(10,10), Screen.Max(630,470), World.Min(100,100)
		vp, freeVP := alloc.Calloc(1, 128)
		defer freeVP()
		stU32(vp, 0, 10)   // Screen.Min.X
		stU32(vp, 4, 10)   // Screen.Min.Y
		stU32(vp, 8, 630)  // Screen.Max.X
		stU32(vp, 12, 470) // Screen.Max.Y
		stU32(vp, 16, 100) // World.Min.X
		stU32(vp, 20, 100) // World.Min.Y

		// Solo mode triggers out-of-bounds visibility clip check too.
		setGameFlags(t, 2048)
		ctest_sub_48DCF0(vp)
		// Multiplayer mode triggers clamping against Screen.Min/Screen.Max.
		setGameFlags(t, 1)
		ctest_sub_48DCF0(vp)
		ctest_sub_48D990((*nox_draw_viewport_t)(vp))
	}

	// 2. globals293: sub_495500 (13 sites) — death message banner layout with killer, assist, victim netcodes & damage kinds.
	{
		pl1 := s.Players.NewRaw(11)
		pl2 := s.Players.NewRaw(22)
		pl3 := s.Players.NewRaw(33)
		pl1.SetName("Killer")
		pl2.SetName("Assist")
		pl3.SetName("Victim")

		wPtr, hPtr := ctestvar292_winSize()
		oldW, oldH := *wPtr, *hPtr
		*wPtr, *hPtr = 640, 480
		defer func() { *wPtr, *hPtr = oldW, oldH }()

		msg, freeMsg := alloc.Calloc(5, 4)
		defer freeMsg()
		stU32(msg, 0, 11) // killer
		stU32(msg, 4, 22) // assist
		stU32(msg, 8, 33) // victim
		stU32(msg, 12, 1) // cause
		stU32(msg, 16, 2) // kind=2 (spell/ability)
		_ = ctest_sub_495500(msg)

		// Also kind=1 (thing lookup) and kind=0 (fallback icon).
		stU32(msg, 16, 1)
		_ = ctest_sub_495500(msg)
		stU32(msg, 16, 0)
		_ = ctest_sub_495500(msg)
	}

	// 3. globals293: nox_xxx_fxDrawTurnUndead_499880 (5 sites) — populates drawable velocity floats [117..118], angle [254], callback [115].
	{
		memTT := cvar(memmap.PtrOff(0x5D4594, 1217508), 4).restored(t)
		_ = memTT
		*memmap.PtrUint32(0x5D4594, 1217508) = 7
		dr, freeDr := alloc.New(client.Drawable{})
		defer freeDr()
		rc.spawn = dr

		pt, freePt := alloc.Calloc(2, 2)
		defer freePt()
		stU16(pt, 0, 200)
		stU16(pt, 2, 300)
		res := ctest_nox_xxx_fxDrawTurnUndead_499880((*point16_293)(pt))
		require.Equal(t, unsafe.Pointer(dr), res)
		require.Equal(t, uint32(200), dr.Field_81)
		require.Equal(t, uint32(300), dr.Field_82)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(dr), 115*4))
		_ = math.Float32frombits(ldU32(unsafe.Pointer(dr), 117*4))
	}
}

func TestGlobals301And303GUIPointerBehavior(t *testing.T) {
	s := newTestServer(t)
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
	stub94 := ctest_stub94_ptr()

	// 1. globals301: sub_466220 (8 sites) — inventory scroll up/down (9102/9103) and view toggles (9105/9106).
	{
		g508 := cvar(ctestvar_dword_5d4594_1062508_301()).restored(t)
		g512 := cvar(ctestvar_dword_5d4594_1062512_301()).restored(t)
		g864 := cvar(ctestvar_dword_5d4594_1049864_301()).restored(t)

		w508 := newFakeGUIWin(t, 9100, stub94)
		wd, freeWD := alloc.Calloc(4, 4)
		defer freeWD()
		stU32(wd, 4, 850) // max scroll value at wd[1]
		stU32(unsafe.Pointer(w508), 8*4, uint32(uintptr(wd)))
		stU32(g508.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w508))))
		stU32(g512.ptr(0), 0, 100)
		stU32(g864.ptr(0), 0, 0)

		btnUp := newFakeGUIWin(t, 9102, stub94)
		btnDown := newFakeGUIWin(t, 9103, stub94)

		ctest_stub94_reset(0)
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(btnUp)), 0)
		require.Equal(t, uint32(50), ldU32(g512.ptr(0), 0))
		require.Equal(t, int32(1), ctest_stub94_calls())

		ctest_stub94_reset(0)
		ctest_sub_466220(0, 16391, (*nox_window)(unsafe.Pointer(btnDown)), 0)
		require.Equal(t, uint32(100), ldU32(g512.ptr(0), 0))
		require.Equal(t, int32(1), ctest_stub94_calls())
	}

	// 2. globals303: sub_471250 (11 sites), sub_471450 (1 site), nox_xxx_guiBottleSlotDrawFn_471A80 (4 sites).
	{
		gWinArr := cvar(ctestvar_nox_windows_arr_302()).restored(t)
		memBottle := cvar(memmap.PtrOff(0x5D4594, 1090296), 544).restored(t)
		_ = memBottle

		// Configure slot 0 in nox_windows_arr_1093036: field_1=3 (filled), field_2=5 (total), field_3/4 colors.
		stU32(gWinArr.ptr(0), 4, 3)
		stU32(gWinArr.ptr(0), 8, 5)
		stU32(gWinArr.ptr(0), 12, 0x1111)
		stU32(gWinArr.ptr(0), 16, 0x2222)

		w := newFakeGUIWin(t, 500, stub94)
		stU32(unsafe.Pointer(w), 8*4, 0) // index 0

		// Branch A: total >= 1 (5 bars -> segmented tube draw).
		require.Equal(t, int32(1), ctest_sub_471250((*nox_window)(unsafe.Pointer(w))))
		// Branch B: total == 0 (solid tube draw).
		stU32(gWinArr.ptr(0), 8, 0)
		require.Equal(t, int32(1), ctest_sub_471250((*nox_window)(unsafe.Pointer(w))))
		// sub_471450: draws count string for slot 0.
		require.Equal(t, int32(1), ctest_sub_471450((*nox_window)(unsafe.Pointer(w))))

		// nox_xxx_guiBottleSlotDrawFn_471A80: sets drawable pos [3..4] and calls draw fn at [75] (nil-safe when count>0 & dr=0).
		*memmap.PtrUint16(0x5D4594, 1090312) = 3 // bottle count
		*memmap.PtrUint32(0x5D4594, 1090296) = 0 // no drawable fn needed for text draw
		_ = ctest_nox_xxx_guiBottleSlotDrawFn_471A80((*nox_window)(unsafe.Pointer(w)))
	}

	// 3. globals276: nox_thing_maiden_draw (4 sites) — exercises material color slots [573..578] when drawable has color data.
	{
		vp, freeVP := alloc.Calloc(1, 128)
		defer freeVP()
		dr, freeDr := alloc.New(client.Drawable{})
		defer freeDr()
		// Exercise maiden draw early/null-safe check.
		_ = ctest_nox_thing_maiden_draw((*nox_draw_viewport_t)(vp), (*nox_drawable)(unsafe.Pointer(dr)))
		_ = binary.LittleEndian
	}
}
