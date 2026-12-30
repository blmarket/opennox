package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestSmallLegacyFiles279(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(98765)
	s.Rand.Logic.Reset(98765)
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
	oldClient, oldImg, oldCon := GetClient, Nox_xxx_gLoadImg, GetConsole
	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "loadImg", name)
		return nil
	}
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg, GetConsole = oldClient, oldImg, oldCon
		cl.Objs.List1 = nil
	})

	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveU32(ctestvar_dword_8531A0_2576_279())
	saveU32(ctestvar_dword_8531A0_2572_279())
	saveU32(ctestvar_dword_5d4594_1197308_279())
	saveU32(ctestvar_dword_5d4594_1197332_279())
	saveU32(ctestvar_dword_5d4594_1197316_279())
	saveU32(ctestvar_dword_5d4594_1197320_279())
	saveU32(ctestvar_dword_5d4594_1197324_279())
	saveU32(ctestvar_dword_5d4594_1197312_279())
	saveU32(ctestvar_dword_5d4594_527660_279())
	saveU32(ctestvar_nox_player_netCode_85319C_279())
	saveU32(ctestvar_dword_5d4594_2487580_279())

	var res []any

	// 1. client__draw__fx.c: sub_499950, nox_xxx_makeLightningParticles_4999D0, sub_49A150
	{
		pA := newCmem(t, 8)
		pA.set32(0, 100)
		pA.set32(4, 200)
		pB := newCmem(t, 8)
		pB.set32(0, 100)
		pB.set32(4, 200)
		// With invalid sprite type 0, LoadAdd returns nil; tests zero-distance lightning & return value of sub_49A150
		r950 := ctest_sub_499950(0, (*int2)(pA.ptr(0)), (*int2)(pB.ptr(0)), 12, 3)
		r9D0_zero := ctest_nox_xxx_makeLightningParticles_4999D0(0, (*int2)(pA.ptr(0)), (*int2)(pB.ptr(0)))
		pB.set32(0, 140)
		pB.set32(4, 230)
		r9D0_pos := ctest_nox_xxx_makeLightningParticles_4999D0(0, (*int2)(pA.ptr(0)), (*int2)(pB.ptr(0)))
		rA150 := ctest_sub_49A150((*int2)(pA.ptr(0)), 0, 10)
		res = append(res, "fx", r950, r9D0_zero, r9D0_pos, rA150)
	}

	// 2. server__magic__plyrspel.c: nox_xxx_abilGetError_4FB0B0_magic_plyrspel, nox_xxx_spellGrantToPlayer_4FB550
	{
		errKey, freeErr := alloc.CString("AbilErrKey")
		defer freeErr()
		oldErr := *memmap.PtrUint32(0x587000, 216380)
		*memmap.PtrUint32(0x587000, 216380) = uint32(uintptr(unsafe.Pointer(errKey)))
		t.Cleanup(func() { *memmap.PtrUint32(0x587000, 216380) = oldErr })
		ctest_nox_xxx_abilGetError_4FB0B0_magic_plyrspel(0)

		u := newCmem(t, 1024)
		ud := newCmem(t, 512)
		pInfo := newCmem(t, 5120)
		ud.set32(276, uint32(pInfo.addr(0)))
		u.set32(748, uint32(ud.addr(0)))
		// Non-player -> 0
		u.set8(8, 0)
		rNonPlr := ctest_nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(u.ptr(0)), 5, 1, 0, 0)
		// Player, out of range -> 0
		u.set8(8, 4)
		rBad1 := ctest_nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(u.ptr(0)), 0, 1, 0, 0)
		rBad2 := ctest_nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(u.ptr(0)), 137, 1, 0, 0)
		// Already max level (5) -> 0
		pInfo.set32(3696+4*5, 5)
		rMax := ctest_nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(u.ptr(0)), 5, 1, 0, 0)
		// Quest mode single-level spell (19) already owned -> 0
		noxflags.SetGame(noxflags.GameFlag(4096))
		pInfo.set32(3696+4*19, 1)
		rQMax := ctest_nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(u.ptr(0)), 19, 1, 0, 0)
		// Grant spell 7 with explicit level a5=2
		noxflags.UnsetGame(noxflags.GameFlag(4096) | noxflags.GameFlag(2048))
		pInfo.set32(3696+4*7, 0)
		rOk := ctest_nox_xxx_spellGrantToPlayer_4FB550((*nox_object_t)(u.ptr(0)), 7, 1, 0, 2)
		res = append(res, "plyrspel", rNonPlr, rBad1, rBad2, rMax, rQMax, rOk, pInfo.u32(3696+4*7))
	}

	// 3. client__gui__guijourn.c: nox_xxx_cliBuildJournalString_469BC0, nox_xxx_guiDrawJournal_469D40
	{
		// Build a 4-node doubly-linked journal list covering types 1, 2, 4, 8
		nodes := make([]cmem, 4)
		types := []uint16{1, 2, 4, 8}
		for idx := range nodes {
			nodes[idx] = newCmem(t, 80)
			for ci, ch := range []byte("EntryKey\x00") {
				nodes[idx].set8(ci, ch)
			}
			nodes[idx].set16(72, types[idx])
		}
		for idx := 0; idx < 3; idx++ {
			nodes[idx].set32(64, uint32(nodes[idx+1].addr(0))) // next
			nodes[idx+1].set32(68, uint32(nodes[idx].addr(0))) // prev
		}
		pInfo := newCmem(t, 4096)
		pInfo.set32(3644, uint32(nodes[0].addr(0)))
		*ctestvar_dword_8531A0_2576_279() = uint32(pInfo.addr(0))
		*ctestvar_dword_8531A0_2572_279() = 0x112233
		*memmap.PtrUint32(0x5D4594, 1064848) = 0
		t.Cleanup(func() { *memmap.PtrUint32(0x5D4594, 1064848) = 0 })

		ctest_nox_xxx_cliBuildJournalString_469BC0()
		h := *memmap.PtrUint32(0x5D4594, 1064848)
		calls = nil
		ctest_nox_xxx_guiDrawJournal_469D40(10, 20, 0)
		res = append(res, "journal", h, len(calls))
	}

	// 4. client__audio__audevent.c: sub_451CF0, sub_451DC0, sub_452580, sub_452770
	{
		evDef := newCmem(t, 256)
		evDef.set32(4, 1)  // flag 1 (loop)
		evDef.set32(60, 2) // max loops = 2
		evDef.set32(68, 5) // < 0x21
		evDef.set32(192, 0)
		ev := newCmem(t, 600)
		ev.set32(36, uint32(evDef.addr(0))) // a1[9]
		ev.set32(432, 0)                    // a1[108] = 0
		ev.set32(436, 1)                    // a1[109] = 1 -> +1 >= 2 -> returns 0
		rCF0 := ctest_sub_451CF0(ev.ptr(0))
		require.Equal(t, int32(0), rCF0)

		// sub_451DC0: a1+168 != 0 and v1[17] < 0x21 -> returns a1+168
		ev.set32(168, 77)
		rDC0 := ctest_sub_451DC0((*soundInstance)(ev.ptr(0)))
		require.Equal(t, int32(77), rDC0)

		// sub_452580: v1+192 == 0 -> returns 0
		r580 := ctest_sub_452580((*soundInstance)(ev.ptr(0)))
		require.Equal(t, int32(0), r580)
		res = append(res, "audevent", rCF0, rDC0, r580, ev.u32(436))
	}

	// 5. client__gui__guivote.c: sub_48CB10
	{
		root := tg.g.NewWindowRaw(nil, 0, 0, 0, 300, 200, nil)
		c4301 := tg.g.NewWindowRaw(root, 0, 0, 0, 100, 20, nil)
		c4301.SetID(4301)
		w316 := tg.g.NewWindowRaw(root, 0, 0, 0, 100, 100, nil)
		w320 := tg.g.NewWindowRaw(root, 0, 0, 0, 100, 100, nil)
		*ctestvar_dword_5d4594_1197312_279() = uint32(uintptr(root.C()))
		*ctestvar_dword_5d4594_1197316_279() = uint32(uintptr(w316.C()))
		*ctestvar_dword_5d4594_1197320_279() = uint32(uintptr(w320.C()))
		*ctestvar_dword_5d4594_1197324_279() = 0
		*ctestvar_dword_5d4594_1197332_279() = 1
		pInfo := newCmem(t, 4800)
		pInfo.set32(4792, 1) // allowed to vote
		*ctestvar_dword_8531A0_2576_279() = uint32(pInfo.addr(0))

		r4 := ctest_sub_48CB10(4)
		r2 := ctest_sub_48CB10(2)
		*ctestvar_dword_5d4594_1197332_279() = 0
		r2b := ctest_sub_48CB10(2)
		r1 := ctest_sub_48CB10(1)
		rDef := ctest_sub_48CB10(99)
		res = append(res, "guivote", r4 != 0, r2 != 0, r2b != 0, r1 != 0, rDef)
	}

	// 6. common__system__team.c: nox_xxx_createAtImpl_4191D0
	{
		*ctestvar_dword_5d4594_527660_279() = 123
		// a2 == nil -> early return
		ctest_nox_xxx_createAtImpl_4191D0(1, nil, 0, 0, 0)
		res = append(res, "team_nil_ok", *ctestvar_dword_5d4594_527660_279())
	}

	// 7. client__gui__gadgets__listbox.c: nox_gui_newScrollListBox_4A4310
	{
		parent := tg.g.NewWindowRaw(nil, 0, 0, 0, 400, 300, nil)
		drawData := newCmem(t, 332)
		opts := newCmem(t, 64)
		opts.set16(0, 5) // count = 5
		opts.set16(2, 4) // line_height < fontHeight(10) -> bumped to 10
		// Flag 0x20 off -> returns nil
		drawData.set8(8, 0)
		rNull := ctest_nox_gui_newScrollListBox_4A4310((*nox_window)(parent.C()), 0, 0, 0, 100, 80, (*nox_window_data)(drawData.ptr(0)), (*nox_scrollListBox_data)(opts.ptr(0)))
		require.Equal(t, uintptr(0), rNull)
		// Flag 0x20 on, no scrollbar, multi-select enabled
		drawData.set8(8, 0x20)
		opts.set32(12, 0) // no scrollbar
		opts.set32(16, 1) // multi-select
		rOk := ctest_nox_gui_newScrollListBox_4A4310((*nox_window)(parent.C()), 0, 0, 0, 100, 80, (*nox_window_data)(drawData.ptr(0)), (*nox_scrollListBox_data)(opts.ptr(0)))
		require.NotEqual(t, uintptr(0), rOk)
		res = append(res, "listbox", rNull, rOk != 0, opts.u16(2), opts.u16(52))
		require.Equal(t, rOk, uintptr(drawData.u32(16)))
		require.NotZero(t, opts.u32(24))
		require.NotZero(t, opts.u32(48))
		require.EqualValues(t, 80, opts.u16(52))
	}

	// 8. server__mapgen__generate__populate.c: nox_xxx_mapgen_522AD0, nox_xxx_mapGenMakeExit_522A40, sub_5259D0
	{
		*ctestvar_dword_5d4594_2487580_279() = math.Float32bits(3.25)
		v59D0 := ctest_sub_5259D0()
		require.InDelta(t, 3.25, v59D0, 1e-6)

		// mapgen_522AD0: blocked direction byte != 0 -> returns 0
		room := newCmem(t, 256)
		room.set8(216+2, 1)
		exitDef := newCmem(t, 64)
		exitDef.set32(60, 2)
		rAD0 := ctest_nox_xxx_mapgen_522AD0(room.ptr(0), (*mapgen.ThemeExit)(exitDef.ptr(0)))
		require.Equal(t, uintptr(0), rAD0)

		// mapGenMakeExit: count at +472 == 0 -> returns 1
		gen := newCmem(t, 512)
		gen.set32(472, 0)
		rExit := ctest_nox_xxx_mapGenMakeExit_522A40((*mapgen.Theme)(gen.ptr(0)))
		require.Equal(t, int32(1), rExit)
		res = append(res, "mapgen_pop", math.Float64bits(v59D0), rAD0, rExit)
	}

	var sndIDs []int
	for _, ev := range sounds.evs {
		sndIDs = append(sndIDs, int(ev.id))
	}
	res = append(res, "sounds", sndIDs)

	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "55e7cb8b39e4e3eb3b317e9a6249602d643cbc99", got)
}
