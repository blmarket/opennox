package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func newFakeGUIWin(t *testing.T, id int32, stub94 unsafe.Pointer) *gui.Window {
	t.Helper()
	w, freeW := alloc.New(gui.Window{})
	t.Cleanup(freeW)
	p := unsafe.Pointer(w)
	stU32(p, 0, uint32(id))
	stU32(p, 94*4, uint32(uintptr(stub94)))
	return w
}

func attachFakeChildren(parent *gui.Window, children ...*gui.Window) {
	if len(children) == 0 {
		return
	}
	// gui.Window.ChildByID starts at Field100Ptr (last child) and walks Prev() (word 97).
	stU32(unsafe.Pointer(parent), 100*4, uint32(uintptr(unsafe.Pointer(children[len(children)-1]))))
	for i := range children {
		stU32(unsafe.Pointer(children[i]), 99*4, uint32(uintptr(unsafe.Pointer(parent))))
		if i > 0 {
			stU32(unsafe.Pointer(children[i]), 97*4, uint32(uintptr(unsafe.Pointer(children[i-1]))))
		}
		if i+1 < len(children) {
			stU32(unsafe.Pointer(children[i]), 98*4, uint32(uintptr(unsafe.Pointer(children[i+1]))))
		}
	}
}

func TestGlobals298And299And300GUIPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	s.SetFrame(100)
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

	// 1. globals298: sub_4BE120 (20 sites) — toggles word[9] bit 4 on child buttons 2102, 2103, 2106..2109 and sends 16414 to 2110.
	{
		g1316972 := cvar(ctestvar_dword_5d4594_1316972_298()).restored(t)
		parent := newFakeGUIWin(t, 2100, stub94)
		c2102 := newFakeGUIWin(t, 2102, stub94)
		c2103 := newFakeGUIWin(t, 2103, stub94)
		c2106 := newFakeGUIWin(t, 2106, stub94)
		c2107 := newFakeGUIWin(t, 2107, stub94)
		c2108 := newFakeGUIWin(t, 2108, stub94)
		c2109 := newFakeGUIWin(t, 2109, stub94)
		c2110 := newFakeGUIWin(t, 2110, stub94)
		attachFakeChildren(parent, c2102, c2103, c2106, c2107, c2108, c2109, c2110)
		stU32(g1316972.ptr(0), 0, uint32(uintptr(unsafe.Pointer(parent))))

		cfg, freeCfg := alloc.Calloc(1, 128)
		defer freeCfg()
		cfgSlice := unsafe.Slice((*byte)(cfg), 128)

		for mode := uint32(0); mode <= 3; mode++ {
			binary.LittleEndian.PutUint32(cfgSlice[58:62], mode&1)
			binary.LittleEndian.PutUint32(cfgSlice[62:66], (mode>>1)&1)
			binary.LittleEndian.PutUint32(cfgSlice[66:70], mode)
			binary.LittleEndian.PutUint32(cfgSlice[70:74], 75+mode)
			ctest_stub94_reset(0)
			require.Equal(t, int32(0), ctest_sub_4BE120((*server.Settings)(cfg)))
			require.Equal(t, uint32((mode&1)<<2), ldU32(unsafe.Pointer(c2102), 9*4)&4)
			require.Equal(t, uint32(((mode>>1)&1)<<2), ldU32(unsafe.Pointer(c2103), 9*4)&4)
			require.GreaterOrEqual(t, ctest_stub94_calls(), int32(1))
		}
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c2106), 9*4)&4)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c2107), 9*4)&4)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c2108), 9*4)&4)
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c2109), 9*4)&4)

		// sub_4BE330 msg 16415 on child 2110 parses "42" from Func94(16413) into sub_416640()[70..74].
		_ = cvar(ctest_w6_sub_416640(), 192).restored(t)
		ctest_stub94_reset(1)
		require.Equal(t, int32(1), ctest_sub_4BE330(0, 16415, unsafe.Pointer(c2110), 0))
		require.Equal(t, uint32(42), binary.LittleEndian.Uint32(unsafe.Slice((*byte)(ctest_w6_sub_416640()), 80)[70:74]))
	}

	// 2. globals298: sub_4BF7E0 (11 sites) — reads material colors [573..578], class byte [2252], armor/weapon bitmasks [0..1].
	{
		mem852978 := cvar(memmap.PtrOff(0x852978, 8), 4).restored(t)
		_ = mem852978
		g2576 := cvar(ctestvar_dword_8531A0_2576_298()).restored(t)
		*memmap.PtrUint32(0x852978, 8) = 1

		plBuf, freePl := alloc.Calloc(1, 2400)
		defer freePl()
		stU32(plBuf, 573*4, 1)
		stU32(plBuf, 574*4, 2)
		stU32(plBuf, 575*4, 3)
		stU32(plBuf, 576*4, 4)
		stU32(plBuf, 577*4, 5)
		stU32(plBuf, 578*4, 6)
		stU8(plBuf, 2252, 0)
		stU32(g2576.ptr(0), 0, uint32(uintptr(plBuf)))

		pt, freePt := alloc.Calloc(2, 4)
		defer freePt()
		stU32(pt, 0, 10)
		stU32(pt, 4, 20)
		// First pass: [573] != [574]
		_ = ctest_sub_4BF7E0((*int2)(pt))
		// Second pass: [573] == [574]
		stU32(plBuf, 573*4, 2)
		_ = ctest_sub_4BF7E0((*int2)(pt))
	}

	// 3. globals299: sub_4C3FC0 (6 sites) & sub_4C4100 (6 sites) — listbox keybind replacement across w244, w248, w252.
	{
		g244 := cvar(ctestvar_dword_5d4594_1321244_299()).restored(t)
		g248 := cvar(ctestvar_dword_5d4594_1321248_299()).restored(t)
		g252 := cvar(ctestvar_dword_5d4594_1321252_299()).restored(t)

		mkListWin := func(count uint16, sel uint32) *gui.Window {
			w := newFakeGUIWin(t, 1, stub94)
			wd, freeWD := alloc.Calloc(16, 4)
			t.Cleanup(freeWD)
			stU16(wd, 22*2, count) // uint16[22] = item count
			stU32(wd, 12*4, sel)   // uint32[12] = selected index
			stU32(unsafe.Pointer(w), 8*4, uint32(uintptr(wd)))
			return w
		}
		w244 := mkListWin(2, 0)
		w248 := mkListWin(2, 0)
		w252 := mkListWin(2, 1)
		stU32(g244.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w244))))
		stU32(g248.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w248))))

		stU32(g252.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w252))))
		ctest_stub94_reset(2)
		require.Equal(t, int32(1), ctest_sub_4C4100(0x10000))
		require.Equal(t, uint32(0), ldU32(g252.ptr(0), 0))
		require.GreaterOrEqual(t, ctest_stub94_calls(), int32(6))

		// sub_4C3FC0 with key 0x1E (A) if keybind title is non-nil.
		stU32(g252.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w252))))
		ctest_stub94_reset(2)
		_ = ctest_sub_4C3FC0(0x1E)
	}

	// 4. globals300: sub_4CC280 (6 sites), sub_4CC3C0 (6 sites), nox_xxx_sprite_4CA540 (3 sites).
	{
		g624 := cvar(unsafe.Pointer(ctestvar_dword_5d4594_1522624_278()), 4).restored(t)
		g628 := cvar(unsafe.Pointer(ctestvar_dword_5d4594_1522628_278()), 4).restored(t)
		g632 := cvar(ctestvar_dword_5d4594_1522632_300()).restored(t)

		mkListWin := func(count uint16, sel uint32) *gui.Window {
			w := newFakeGUIWin(t, 2, stub94)
			wd, freeWD := alloc.Calloc(16, 4)
			t.Cleanup(freeWD)
			stU16(wd, 22*2, count)
			stU32(wd, 12*4, sel)
			stU32(unsafe.Pointer(w), 8*4, uint32(uintptr(wd)))
			return w
		}
		w624 := mkListWin(2, 0)
		w628 := mkListWin(2, 0)
		w632 := mkListWin(2, 1)
		stU32(g624.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w624))))
		stU32(g628.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w628))))

		stU32(g632.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w632))))
		ctest_stub94_reset(2)
		require.Equal(t, int32(1), ctest_sub_4CC3C0(0x10000))
		require.Equal(t, uint32(0), ldU32(g632.ptr(0), 0))
		require.GreaterOrEqual(t, ctest_stub94_calls(), int32(6))

		stU32(g632.ptr(0), 0, uint32(uintptr(unsafe.Pointer(w632))))
		ctest_stub94_reset(2)
		_ = ctest_sub_4CC280(0x1E)

		// nox_xxx_sprite_4CA540: integrates velocity [117..118] with drag [119] over elapsed frames.
		vp, freeVP := alloc.Calloc(1, 128)
		defer freeVP()
		dr, freeDr := alloc.New(client.Drawable{})
		defer freeDr()
		dr.AnimStart = 98
		dr.Field_81 = 6000 // > 5888 exercises velocity/drag float integration & static delete cleanly
		dr.Field_82 = 500
		stF32(unsafe.Pointer(dr), 117*4, 10.0)
		stF32(unsafe.Pointer(dr), 118*4, 5.0)
		stF32(unsafe.Pointer(dr), 119*4, 0.1)
		_ = ctest_nox_xxx_sprite_4CA540((*noxrender.Viewport)(vp), unsafe.Pointer(dr))
	}
}

func TestGlobals278And297And305PointerBehavior(t *testing.T) {
	s := newTestServer(t)
	ts := &testServerBehavior{testServer330: testServer330{testServer: testServer{s: s}}}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	oldVidMode := Sub_43BE50_get_video_mode_id
	Sub_43BE50_get_video_mode_id = func() int { return 2 }
	defer func() { Sub_43BE50_get_video_mode_id = oldVidMode }()
	oldHost := ClientSetServerHost
	ClientSetServerHost = func(string) {}
	defer func() { ClientSetServerHost = oldHost }()
	stub94 := ctest_stub94_ptr()

	// 1. globals297: sub_43AA70 (16 sites!) & sub_438EF0 (2 sites!)
	{
		_ = cvar(ctest_w6_sub_416640(), 192).restored(t)
		_ = cvar(ctest_w6_sub_4165B0(), 64).restored(t)
		_ = cvar(ctest_nox_xxx_cliGamedataGet_416590_304(1), 64).restored(t)
		_ = cvar(ctestvar_nox_game_createOrJoin_815048_w6()).restored(t)
		_ = cvar(ctestvar_dword_5d4594_815052_w6()).restored(t)
		setGameFlags(t, 1|0x2000)
		res := ctest_sub_43AA70()
		require.NotNil(t, res)
		// Verify cliGamedataGet(1) uint16[26] got bit 0x0100 set.
		require.NotEqual(t, uint16(0), ldU16(res, 26*2)&0x0100)

		// sub_438EF0 messages 19 & 20 broadcast WidgetData[7] / WidgetData[8] to all 6 gameList windows.
		glPtrs := ctestvar_gamelist_wins_297()
		wList := make([]*gui.Window, 6)
		for i, gp := range glPtrs {
			cv := cvar(gp, 4).restored(t)
			wList[i] = newFakeGUIWin(t, int32(10038+i), stub94)
			stU32(cv.ptr(0), 0, uint32(uintptr(unsafe.Pointer(wList[i]))))
		}
		wd, freeWD := alloc.Calloc(16, 4)
		defer freeWD()
		stU32(wd, 7*4, 111)
		stU32(wd, 8*4, 222)
		stU32(unsafe.Pointer(wList[0]), 8*4, uint32(uintptr(wd)))
		ctest_stub94_reset(0)
		require.Equal(t, int32(0), ctest_sub_438EF0(unsafe.Pointer(wList[0]), 19, 0, 0))
		require.Equal(t, int32(6), ctest_stub94_calls())
		ctest_stub94_reset(0)
		require.Equal(t, int32(0), ctest_sub_438EF0(unsafe.Pointer(wList[0]), 20, 0, 0))
		require.Equal(t, int32(6), ctest_stub94_calls())
	}

	// 2. globals278: sub_4AD840 (4 sites) & sub_4A4B70 (4 sites + //pointeraudit:ignore L805)
	{
		g1309812 := cvar(unsafe.Pointer(ctestvar_dword_5d4594_1309812_278()), 4).restored(t)
		gMotd := cvar(unsafe.Pointer(ctestvar_nox_server_sendMotd_108752_278()), 4).restored(t)
		parent := newFakeGUIWin(t, 10300, stub94)
		c1 := newFakeGUIWin(t, 10301, stub94)
		c2 := newFakeGUIWin(t, 10302, stub94)
		c4 := newFakeGUIWin(t, 10304, stub94)
		c5 := newFakeGUIWin(t, 10305, stub94)
		c6 := newFakeGUIWin(t, 10306, stub94)
		attachFakeChildren(parent, c1, c2, c4, c5, c6)
		stU32(g1309812.ptr(0), 0, uint32(uintptr(unsafe.Pointer(parent))))
		stU32(gMotd.ptr(0), 0, 1)
		_ = ctest_sub_4AD840()
		require.NotEqual(t, uint32(0), ldU32(unsafe.Pointer(c2), 9*4)&4)

		// sub_4A4B70 (warrior cls=0 and wizard cls=1, both a1=0 and a1=1).
		gQB := cvar(ctestvar_nox_xxx_aClosewoodengat_301()).restored(t)
		qb := &quickBars()[0]
		oldQB := *qb
		t.Cleanup(func() { *qb = oldQB })
		stU32(gQB.ptr(0), 0, uint32(uintptr(unsafe.Pointer(qb))))
		g1307724 := cvar(unsafe.Pointer(ctestvar_dword_5d4594_1307724_278()), 4).restored(t)
		charBuf, freeChar := alloc.Calloc(1, 128)
		defer freeChar()
		stU32(g1307724.ptr(0), 0, uint32(uintptr(charBuf)))
		// Provide a tiny 2-row preset table in memmap(0x587000, 170156 + 4*cls).
		tbl, freeTbl := alloc.Calloc(3, 5)
		defer freeTbl()
		stU8(tbl, 0, 1)
		stU8(tbl, 1, 2)
		stU8(tbl, 5, 3)
		stU8(tbl, 10, 0) // terminator row
		memTbl := cvar(memmap.PtrOff(0x587000, 170156), 12).restored(t)
		_ = memTbl
		*memmap.PtrUint32(0x587000, 170156) = uint32(uintptr(tbl))
		*memmap.PtrUint32(0x587000, 170160) = uint32(uintptr(tbl))

		stU8(charBuf, 66, 0) // warrior
		_ = ctest_sub_4A4B70(0)
		_ = ctest_sub_4A4B70(1)
		stU8(charBuf, 66, 1) // wizard
		_ = ctest_sub_4A4B70(0)
		_ = ctest_sub_4A4B70(1)
	}

	// 3. globals305: nox_xxx_unused_418840, nox_xxx_teamRenameMB_418CD0, sub_418D80, nox_xxx_netChangeTeamMb_419570, sub_4196D0.
	{
		setGameFlags(t, 1|0x2000|noxflags.GameModeCoopTeam)
		tm1 := s.Teams.Create(1)
		tm2 := s.Teams.Create(2)
		setGameFlags(t, 1|0x2000|96)

		// Rename team 1: clears team[17] and copies wide name.
		stU32(unsafe.Pointer(tm1), 17*4, 0xCAFE)
		wname, freeWName := alloc.Calloc(16, 2)
		defer freeWName()
		stU16(wname, 0, 'A')
		stU16(wname, 2, 'B')
		ctest_nox_xxx_teamRenameMB_418CD0(unsafe.Pointer(tm1), wname)
		require.Equal(t, uint32(0), ldU32(unsafe.Pointer(tm1), 17*4))

		// sub_4196D0: move objTeam from tm1 to tm2, decrementing tm1[12].
		ot, freeOT := alloc.New(server.ObjectTeam{})
		defer freeOT()
		ot.ID = 1
		tm1.Field44 = uint32(uintptr(unsafe.Pointer(ot)))
		stU32(unsafe.Pointer(tm1), 12*4, 3)
		res := ctest_sub_4196D0(unsafe.Pointer(ot), tm2, 10, 0)
		require.Equal(t, int32(1), res)
		require.Equal(t, uint32(2), ldU32(unsafe.Pointer(tm1), 12*4))
		require.Equal(t, server.TeamID(2), ot.ID)

		// nox_xxx_netChangeTeamMb_419570: removes ot from tm2, decrementing tm2[12].
		stU32(unsafe.Pointer(tm2), 12*4, 1)
		ctest_nox_xxx_netChangeTeamMb_419570(unsafe.Pointer(ot), 10)
		require.Equal(t, uint32(0), ldU32(unsafe.Pointer(tm2), 12*4))

		// nox_xxx_unused_418840: sets bit 0x8000 on Settings2[26].
		oldGP := noxflags.GetGamePlay()
		t.Cleanup(func() {
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(oldGP)
		})
		require.Equal(t, int32(1), ctest_nox_xxx_unused_418840())
	}
}
