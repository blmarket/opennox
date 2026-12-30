package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles286(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(30)
	platform.RandSeed(99999)
	s.Rand.Logic.Reset(99999)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := client.NewClient(nil, nil, s)
	cl.GUI = tg.g
	cl.Objs.Init(16)
	t.Cleanup(cl.Objs.Free)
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

	oldGetClient := GetClient
	oldGetConsole := GetConsole
	oldResetPart := Nox_client_resetScreenParticles_431510
	oldSub416170 := Sub_416170
	oldLoadImg := Nox_xxx_gLoadImg
	oldSpellTitle := Nox_xxx_spellTitle_424930
	oldSpellIcon := Nox_xxx_spellIcon_424A90
	oldSpellIconHL := Nox_xxx_spellIconHighlight_424AB0
	oldAbilityIcon := Nox_xxx_spellGetAbilityIcon_425310
	oldAbilityName := Nox_xxx_abilityGetName_0_425260
	oldAbilityCD := Nox_xxx_abilityCooldown_4252D0
	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	oldQB := ctest286GetQuickbarPtr()

	t.Cleanup(func() {
		GetClient = oldGetClient
		GetConsole = oldGetConsole
		Nox_client_resetScreenParticles_431510 = oldResetPart
		Sub_416170 = oldSub416170
		Nox_xxx_gLoadImg = oldLoadImg
		Nox_xxx_spellTitle_424930 = oldSpellTitle
		Nox_xxx_spellIcon_424A90 = oldSpellIcon
		Nox_xxx_spellIconHighlight_424AB0 = oldSpellIconHL
		Nox_xxx_spellGetAbilityIcon_425310 = oldAbilityIcon
		Nox_xxx_abilityGetName_0_425260 = oldAbilityName
		Nox_xxx_abilityCooldown_4252D0 = oldAbilityCD
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		ctest286SetQuickbarPtr(oldQB)
		ctest286SetBriefState(0, 0, 0, 0, 0)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Nox_client_resetScreenParticles_431510 = func() { calls = append(calls, "resetParticles") }
	Sub_416170 = func(key int) int { calls = append(calls, "sub416170", key); return 0 }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "img", name)
		return nil
	}
	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) { return fmt.Sprintf("Sp%d", ind), true }
	Nox_xxx_spellIcon_424A90 = func(ind int) unsafe.Pointer { return nil }
	Nox_xxx_spellIconHighlight_424AB0 = func(ind int) unsafe.Pointer { return nil }
	Nox_xxx_spellGetAbilityIcon_425310 = func(abil, icon int) noxrender.ImageHandle { return nil }
	Nox_xxx_abilityGetName_0_425260 = func(ca int) string { return fmt.Sprintf("Ab%d", ca) }
	Nox_xxx_abilityCooldown_4252D0 = func(ca int) int { return 60 }
	noxflags.ResetGame()
	noxflags.ResetEngine()
	ctest284SetWinSize(640, 480)
	ctest284SetColors(0xFFFFFF, 0x000000)

	defs := setTestSpells(t, s, 5, 6, 7)
	defs[5].Def.ManaCost = 25
	defs[6].Def.ManaCost = 10

	h := sha1.New()
	add := func(tag string, vals ...any) {
		fmt.Fprintf(h, "%s:%v\n", tag, vals)
	}

	// ---- 1. client__gui__guibrief.c ----
	{
		ctest286SetQuestStage(0)
		// sub_44E410
		r410 := ctest_sub_44E410()
		add("brief_44E410", r410 != nil,
			*memmap.PtrUint32(0x5D4594, 831312),
			*memmap.PtrUint32(0x5D4594, 831312+32),
			*memmap.PtrUint32(0x5D4594, 831312+64),
			*memmap.PtrUint32(0x5D4594, 831268) != 0,
		)

		// sub_44E8E0
		pl1 := ctest286Malloc(4800)
		pl2 := ctest286Malloc(4800)
		defer ctest286Free(pl1)
		defer ctest286Free(pl2)
		alloc.StrCopy16(unsafe.Slice((*uint16)(unsafe.Add(pl1, 4704)), 32), "HeroOne")
		alloc.StrCopy16(unsafe.Slice((*uint16)(unsafe.Add(pl2, 4704)), 32), "FriendTwo")
		for i := uintptr(0); i < 0x60; i += 4 {
			*memmap.PtrUint32(0x5D4594, 832364+i) = 0
		}
		*memmap.PtrUint32(0x5D4594, 832364) = uint32(uintptr(pl1))
		*memmap.PtrUint16(0x5D4594, 832364+4) = 12 // kills
		*memmap.PtrUint16(0x5D4594, 832364+6) = 3  // gens
		*memmap.PtrUint16(0x5D4594, 832364+8) = 2  // secrets
		*memmap.PtrUint16(0x5D4594, 832364+10) = 2 // secrets found
		*memmap.PtrUint32(0x5D4594, 832364+12) = 500
		*memmap.PtrUint32(0x5D4594, 832364+16) = uint32(uintptr(pl2))
		*memmap.PtrUint16(0x5D4594, 832364+26) = 1
		*memmap.PtrUint32(0x5D4594, 832364+28) = 250
		*memmap.PtrUint32(0x5D4594, 832356) = 5
		*memmap.PtrUint32(0x5D4594, 831228) = 4

		drawData := ctest286Malloc(256)
		defer ctest286Free(drawData)
		ctest286SetBriefState(uint32(uintptr(pl1)), 0, 0, 80, 0)
		s.SetFrame(30)
		rE8_1 := ctest_sub_44E8E0(0, (*nox_window_data)(drawData))
		s.SetFrame(31)
		rE8_2 := ctest_sub_44E8E0(0, (*nox_window_data)(drawData))
		_, f2956, _ := ctest286GetBriefFlags()
		add("brief_44E8E0", rE8_1, rE8_2, f2956)

		// sub_44F0F0
		subTitle, freeSub := alloc.CString16("QuestSubtitle")
		defer freeSub()
		*memmap.PtrUint32(0x5D4594, 832464) = uint32(uintptr(unsafe.Pointer(subTitle)))
		s.SetFrame(30)
		rF0_1 := ctest_sub_44F0F0(0, (*nox_window_data)(drawData))
		s.SetFrame(31)
		rF0_2 := ctest_sub_44F0F0(0, (*nox_window_data)(drawData))
		_, _, f3008 := ctest286GetBriefFlags()
		add("brief_44F0F0", rF0_1, rF0_2, f3008)
		*memmap.PtrUint32(0x5D4594, 832464) = 0

		// sub_44F300
		dummyDr := ctest286Malloc(512)
		defer ctest286Free(dummyDr)
		ctest286InitDummyDr(dummyDr)
		ctest286SetBriefDrawables(uint32(uintptr(dummyDr)))
		ctest286ResetDrawCalls()
		*memmap.PtrUint32(0x587000, 123012) = 0
		s.SetFrame(30)
		rF3 := ctest_sub_44F300(0, (*nox_window_data)(drawData))
		add("brief_44F300", rF3, ctest286GetDrawCalls(), *memmap.PtrUint32(0x587000, 123012))

		// nox_client_showQuestBriefing2_450980 & nox_client_showQuestBriefing_450A30 (a2=0)
		pkt := ctest286Malloc(128)
		defer ctest286Free(pkt)
		*(*uint16)(unsafe.Add(pkt, 2)) = 7
		*(*uint8)(unsafe.Add(pkt, 4)) = 2
		copy(unsafe.Slice((*byte)(unsafe.Add(pkt, 5)), 16), "TestImg\x00")
		copy(unsafe.Slice((*byte)(unsafe.Add(pkt, 37)), 16), "TestKey\x00")
		rB2 := ctest_nox_client_showQuestBriefing2_450980((*questBriefingMsg)(pkt), 0)
		f2480_a, _, _ := ctest286GetBriefFlags()
		*(*uint8)(unsafe.Add(pkt, 37)) = 0
		rB1 := ctest_nox_client_showQuestBriefing_450A30((*questBriefingMsg)(pkt), 0)
		f2480_b, _, _ := ctest286GetBriefFlags()
		add("brief_show", rB2, f2480_a, rB1, f2480_b)
	}

	// ---- 2. client__gui__guispell.c ----
	{
		ctest286ResetQuickbar()
		// nox_xxx_quickbarButtonBook_45F3F0
		add("quickbarBook", ctest_nox_xxx_quickbarButtonBook_45F3F0())

		// sub_45F9B0 & nox_xxx_quickbarDraw_45FAC0
		_ = cmemmap(0x5D4594, 1047940, 1049684-1047940).restored(t)
		wTmp := tg.g.NewWindowRaw(nil, 0, 10, 20, 40, 20, nil)
		qbBuf := ctest286Malloc(512)
		defer ctest286Free(qbBuf)
		ctest286SetQuickbarPtr(qbBuf)
		*memmap.PtrUint32(0x5D4594, 1049476) = 0
		add("sub_45F9B0", ctest_sub_45F9B0((*nox_window)(wTmp.C())))
		add("quickbarDraw", ctest_nox_xxx_quickbarDraw_45FAC0((*nox_window)(wTmp.C())))
		ctest286SetQuickbarPtr(memmap.PtrOff(0x5D4594, 1049220))

		// nox_xxx_quickBarCreate_45E190: nil player -> 0, warrior(0), wizard(1), conjurer(2)
		ctest286SetBriefState(0, 0, 0, 0, 0)
		add("quickBarCreate_nil", ctest_nox_xxx_quickBarCreate_45E190())

		plInfo := ctest286Malloc(4800)
		defer ctest286Free(plInfo)
		*(*uint32)(unsafe.Add(plInfo, 3832)) = 1
		for _, cls := range []uint8{0, 1, 2} {
			*(*uint8)(unsafe.Add(plInfo, 2251)) = cls
			ctest286SetBriefState(uint32(uintptr(plInfo)), 0, 0, 0, 0)
			r := ctest_nox_xxx_quickBarCreate_45E190()
			x48, y52, y36, w504, w500 := ctest286GetQuickbarState()
			add(fmt.Sprintf("quickBarCreate_c%d", cls), r, x48, y52, y36, w504 != 0, w500 != 0)
		}

		// sub_45F480 (after quickBarCreate initialized 1048196)
		*(*uint32)(unsafe.Add(wTmp.C(), 368)) = 0
		add("sub_45F480", ctest_sub_45F480((*nox_window)(wTmp.C())))

		// sub_460070 & nox_xxx_quickbarAddTrap_460EC0
		*(*uint8)(unsafe.Add(plInfo, 2251)) = 1
		r600_1 := ctest_sub_460070()
		*(*uint8)(unsafe.Add(plInfo, 2251)) = 2
		r600_2 := ctest_sub_460070()
		rAdd0 := ctest_nox_xxx_quickbarAddTrap_460EC0(0)
		_, _, _, _, w500Addr := ctest286GetQuickbarState()
		*(*uint8)(unsafe.Pointer(uintptr(w500Addr) + 4)) &^= 8
		rAdd1 := ctest_nox_xxx_quickbarAddTrap_460EC0(1)
		add("quickbarTrap", r600_1, r600_2, rAdd0 != nil, rAdd1 != nil)

		// nox_client_buildTrap_45E040 (empty trap -> TrapError + sound 925)
		trapArr := ctest286Malloc(64)
		defer ctest286Free(trapArr)
		*memmap.PtrUint32(0x5D4594, 1048144) = uint32(uintptr(trapArr))
		ctest_nox_client_buildTrap_45E040()
		add("buildTrap_empty", true)

		// nox_xxx_quickBarDrawFn_45FBD0 & nox_xxx_quickBarWarriorDraw_45FDE0
		slotWin := tg.g.NewWindowRaw(nil, 0, 50, 50, 32, 32, nil)
		pack := ctest286Malloc(512)
		defer ctest286Free(pack)
		spellsArr := ctest286Malloc(64)
		defer ctest286Free(spellsArr)
		*(*uint32)(unsafe.Add(pack, 204)) = uint32(uintptr(spellsArr))
		*(*uint32)(unsafe.Add(pack, 212)) = uint32(uintptr(slotWin.C()))
		*(*uint32)(unsafe.Add(slotWin.C(), 368)) = uint32(uintptr(pack))
		ctest286SetQuickbarPtr(pack)

		// Empty slot
		add("qbDraw_empty", ctest_nox_xxx_quickBarDrawFn_45FBD0(int32(uintptr(slotWin.C()))))
		add("qbWarDraw_empty", ctest_nox_xxx_quickBarWarriorDraw_45FDE0(int32(uintptr(slotWin.C()))))

		// Active slot (ability/spell 5)
		*(*uint32)(spellsArr) = 5
		*memmap.PtrUint32(0x5D4594, 1047764+12+24*5) = 1
		*memmap.PtrUint32(0x5D4594, 1047764+20+24*5) = 10
		add("qbDraw_5", ctest_nox_xxx_quickBarDrawFn_45FBD0(int32(uintptr(slotWin.C()))))
		add("qbWarDraw_5", ctest_nox_xxx_quickBarWarriorDraw_45FDE0(int32(uintptr(slotWin.C()))))
	}

	add("sounds", len(sounds.evs))
	add("calls", len(calls))

	got := hex.EncodeToString(h.Sum(nil))
	t.Logf("hash=%s", got)
	const want = "58cb75b5ce01a91b96eab6744e446cd6e050e3ce"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
