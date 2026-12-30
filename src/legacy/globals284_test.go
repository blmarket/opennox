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
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles284(t *testing.T) {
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
	vpObj.World.Min.X = 10
	vpObj.World.Min.Y = 20
	vpObj.Screen.Max.X = 640
	vpObj.Screen.Max.Y = 480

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
	oldSub44A4A0 := Sub_44A4A0
	oldGameGet := Nox_xxx_gameGet_4DB1B0
	oldSpellTitle := Nox_xxx_spellTitle_424930
	oldSpellDesc := Nox_xxx_spellDescription_424A30
	oldSpellIcon := Nox_xxx_spellIcon_424A90
	oldAbilityIcon := Nox_xxx_spellGetAbilityIcon_425310
	oldAbilityName := Nox_xxx_abilityGetName_0_425260
	oldSub425450 := Sub_425450
	oldSub4252F0 := Sub_4252F0
	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	oldWinW, oldWinH := ctest284GetWinSize()
	old816412 := ctest284GetDword816412()
	old825736 := ctest284GetDword825736()
	old826028 := ctest284GetDword826028()
	old826032 := ctest284GetDword826032()
	oldQuitMenu := ctest284GetQuitMenu()
	old8531A0 := ctest284GetDword8531A0_2576()

	t.Cleanup(func() {
		GetClient = oldGetClient
		GetConsole = oldGetConsole
		Sub_44A4A0 = oldSub44A4A0
		Nox_xxx_gameGet_4DB1B0 = oldGameGet
		Nox_xxx_spellTitle_424930 = oldSpellTitle
		Nox_xxx_spellDescription_424A30 = oldSpellDesc
		Nox_xxx_spellIcon_424A90 = oldSpellIcon
		Nox_xxx_spellGetAbilityIcon_425310 = oldAbilityIcon
		Nox_xxx_abilityGetName_0_425260 = oldAbilityName
		Sub_425450 = oldSub425450
		Sub_4252F0 = oldSub4252F0
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		ctest284SetWinSize(oldWinW, oldWinH)
		ctest284SetDword816412(old816412)
		ctest284SetDword825736(old825736)
		ctest284SetDword826028(old826028)
		ctest284SetDword826032(old826032)
		ctest284SetQuitMenu((*nox_window)(oldQuitMenu))
		ctest284SetDword8531A0_2576(old8531A0)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Sub_44A4A0 = func() int { return 0 }
	Nox_xxx_gameGet_4DB1B0 = func() bool { return false }
	ctest284SetWinSize(640, 480)
	ctest284SetColors(0xFFFFFF, 0x000000)
	noxflags.ResetGame()
	noxflags.ResetEngine()

	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) { return fmt.Sprintf("Spell%d", ind), true }
	Nox_xxx_spellDescription_424A30 = func(ind int) (string, bool) { return fmt.Sprintf("Desc for spell %d", ind), true }
	Nox_xxx_spellIcon_424A90 = func(ind int) unsafe.Pointer { return nil }
	Nox_xxx_spellGetAbilityIcon_425310 = func(abil int, icon int) noxrender.ImageHandle { return nil }
	Nox_xxx_abilityGetName_0_425260 = func(a1 int) string { return fmt.Sprintf("Ability%d", a1) }
	Sub_425450 = func(a1 int) int { return 0 }
	Sub_4252F0 = func(ca int) string { return fmt.Sprintf("AbilDesc%d", ca) }

	h := sha1.New()
	add := func(tag string, vals ...any) {
		fmt.Fprintf(h, "%s:%v\n", tag, vals)
	}

	// ---- 1. GAME1_3.c ----
	// nox_sprintAddrPort_43BC80
	{
		addr, freeAddr := alloc.CString("192.168.1.42")
		defer freeAddr()
		dst := ctest284Malloc(64)
		defer ctest284Free(dst)
		n := ctest_nox_sprintAddrPort_43BC80((*int8)(unsafe.Pointer(addr)), 18590, (*int8)(dst))
		add("sprintAddrPort", n, alloc.GoString((*byte)(dst)))
	}
	// sub_43BC10
	{
		ws, freeWS := alloc.CString16("HelloWorldLongString123456")
		defer freeWS()
		res := ctest_sub_43BC10(unsafe.Pointer(ws), 40)
		add("sub_43BC10", res == unsafe.Pointer(ws), alloc.GoString16((*uint16)(unsafe.Pointer(ws))))
	}
	// sub_4417E0
	{
		wbuf := ctest284Malloc(512)
		defer ctest284Free(wbuf)
		ctest_sub_4417E0(wbuf, nil)
		s1, freeS1 := alloc.CString("player1")
		defer freeS1()
		ctest_sub_4417E0(wbuf, (*int8)(unsafe.Pointer(s1)))
		add("sub_4417E0", alloc.GoString16((*uint16)(wbuf)))
	}
	// nox_xxx_gui_43E1A0
	{
		ctest284SetDword816412(0)
		w := ctest_nox_xxx_gui_43E1A0(1)
		d1 := ctest284GetDword816412()
		w14 := cmem(unsafe.Slice((*byte)(w), unsafe.Sizeof(gui.Window{}))).u32(14 * 4)
		ctest_nox_xxx_gui_43E1A0(0)
		d2 := ctest284GetDword816412()
		add("gui_43E1A0", w != nil, d1 != 0, w14, d2)
	}
	// sub_43EE00 (safe early exit when buffer_ready == -1)
	{
		buf := ctest284Malloc(64)
		defer ctest284Free(buf)
		r := ctest_sub_43EE00((*AudioSample)(buf))
		add("sub_43EE00", r)
	}
	// nox_xxx_drawMessageLines_445530
	{
		*memmap.PtrUint32(0x5D4594, 2597996) = 0x808080
		ctest284SetDword825736(1)
		for i := 0; i < 3; i++ {
			off := uintptr(4 * 161 * i)
			dst := (*uint16)(memmap.PtrOff(0x5D4594, 823804+off))
			alloc.StrCopy16(unsafe.Slice(dst, 32), fmt.Sprintf("Msg%d", i))
			*memmap.PtrUint32(0x5D4594, 824440+off) = uint32(10 + i*10)
		}
		s.SetFrame(15)
		r := ctest_nox_xxx_drawMessageLines_445530()
		add("drawMessageLines", r)
	}
	// sub_445C20 (quit menu hidden -> no-op)
	{
		qWin := tg.g.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 100, 100, nil)
		ctest284SetQuitMenu((*nox_window)(qWin.C()))
		ctest_sub_445C20()
		add("sub_445C20_hidden", qWin.GetFlags())
	}
	// sub_4466C0
	{
		r0 := ctest_sub_4466C0(0, 100, 0, 0)
		add("sub_4466C0", r0)
	}
	// nox_xxx_motdAddSomeTextMB_446730 + nox_xxx_motd_4467F0
	{
		w28 := tg.g.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 200, 100, nil)
		w32 := tg.g.NewWindowRaw(w28, 0, 0, 0, 200, 100, nil)
		w4202 := tg.g.NewWindowRaw(w28, 0, 0, 0, 50, 20, nil)
		w4202.SetID(4202)
		ctest284SetWndProc94(w32.C())
		ctest284SetDword826028(uint32(uintptr(w28.C())))
		ctest284SetDword826032(uint32(uintptr(w32.C())))
		ctest284ResetMotd()

		empty := ctest284Malloc(4)
		defer ctest284Free(empty)
		ctest_nox_xxx_motdAddSomeTextMB_446730(empty)

		msg, freeMsg := alloc.CString("Hello MOTD")
		defer freeMsg()
		ctest_nox_xxx_motdAddSomeTextMB_446730(unsafe.Pointer(msg))
		add("motdAdd", ctest284GetMotdCalls(), ctest284GetMotdHash())

		motdTxt, freeMotd := alloc.CString("Line1\n\nLine2")
		defer freeMotd()
		*memmap.PtrUint32(0x5D4594, 826060) = uint32(uintptr(unsafe.Pointer(motdTxt)))
		*memmap.PtrUint32(0x5D4594, 826068) = 1
		ctest_nox_xxx_motd_4467F0()
		add("motd_4467F0", ctest284GetMotdCalls(), ctest284GetMotdHash(), *memmap.PtrUint32(0x5D4594, 826068), w28.GetFlags(), w32.GetFlags())
		*memmap.PtrUint32(0x5D4594, 826060) = 0
	}

	// ---- 2. server__network__sdecode.c ----
	{
		unitObj := s.Objs.NewObject(&server.ObjectType{})
		unitPtr := unitObj.CObj()
		v8Mem := newCmem(t, 4096)
		v8 := v8Mem.ptr(0)

		v10Mem := newCmem(t, 1024)
		v10 := v10Mem.ptr(0)

		unitObj.UpdateData = v10
		// v10[69] = v8 (offset 276)
		v10Mem.set32(276, uint32(uintptr(v8)))
		v8Mem.set8(2064, 1)

		pktMem := newCmem(t, 64)
		pkt := pktMem.ptr(0)

		pBytes := unsafe.Slice((*byte)(pkt), 64)

		// 0xA5 MSG_NEW_ALIAS
		pBytes[0] = 0xA5
		pBytes[1] = 2
		pktMem.set16(2, 0x1234)
		pktMem.set16(4, 0x5678)
		pktMem.set32(6, 0xDEADBEEF)
		rA5 := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 10, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10))
		add("sdecode_A5", rA5,
			v8Mem.u16(8*2+16),
			v8Mem.u16(8*2+18),
			v8Mem.u32(8*2+20),
		)

		// 0x72 MSG_TRY_DROP (blocked by flag 3)
		v8Mem.set8(3680, 3)
		pBytes[0] = 0x72
		pktMem.set16(1, 5)
		r72 := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 7, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10))
		add("sdecode_72", r72)

		// 0x73, 0x74, 0x75, 0x76, 0x78, 0x7B (blocked by flag 3)
		for _, op := range []byte{0x73, 0x74, 0x75, 0x76, 0x78, 0x7B} {
			pBytes[0] = op
			pktMem.set16(1, 0)
			r := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 8, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10))
			add(fmt.Sprintf("sdecode_%02X", op), r)
		}

		// 0x79 MSG_TRY_SPELL (flag 1 & 2 -> blocked, returns 22)
		pBytes[0] = 0x79
		r79 := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 22, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10))
		add("sdecode_79", r79)

		// 0xE2 MSG_INFO_BOOK_DATA (item not found -> returns 4)
		pBytes[0] = 0xE2
		pktMem.set16(1, 123)
		pBytes[3] = 1
		rE2 := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 4, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10))
		add("sdecode_E2", rE2)

		// 0xEE MSG_VOTE invalid subcode -> -1
		pBytes[0] = 0xEE
		pBytes[1] = 99
		add("sdecode_EE_inv", ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 2, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10)))

		// 0xC9 MSG_TRADE with v10[70] == 0
		for _, sub := range []byte{0x0E, 0x0F, 0x10, 0x11, 0x12, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1A, 0x1C, 0x1E, 0xFF} {
			pBytes[0] = 0xC9
			pBytes[1] = sub
			r := ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 8, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10))
			add(fmt.Sprintf("sdecode_C9_%02X", sub), r)
		}

		// 0xF0 MSG_GAUNTLET
		pBytes[0] = 0xF0
		pBytes[1] = 3
		add("sdecode_F0_3", ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 2, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10)))
		pBytes[1] = 99
		add("sdecode_F0_inv", ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 2, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10)))

		// 0xF1 MSG_INVENTORY_FAIL
		pBytes[0] = 0xF1
		pktMem.set16(1, 99)
		add("sdecode_F1", ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 3, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10)))

		// 0xFF default
		pBytes[0] = 0xFF
		add("sdecode_FF", ctest_nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(1, pkt, 1, (*nox_playerInfo)(v8), (*nox_object_t)(unitPtr), (*server.PlayerUpdateData)(v10)))
	}

	defs := setTestSpells(t, s, 5, 6, 7, 8)
	defs[5].Def.ManaCost = 20
	defs[5].Def.Flags = 0x12C
	defs[6].Def.ManaCost = 0
	defs[6].Def.Flags = 0x800000

	// ---- 3. client__gui__guibook.c ----
	{
		bookWin := tg.g.NewWindowRaw(nil, 0, 100, 100, 300, 200, nil)
		w944 := tg.g.NewWindowRaw(bookWin, 0, 0, 0, 20, 20, nil)
		w948 := tg.g.NewWindowRaw(bookWin, 0, 0, 0, 20, 20, nil)
		plInfoMem := newCmem(t, 4500)
		plInfo := plInfoMem.ptr(0)

		plInfoMem.set8(2251, 1) // wizard
		plInfoMem.set32(3696+4*5, 3)

		*memmap.PtrUint32(0x5D4594, 1046880) = 0x111111
		*memmap.PtrUint32(0x5D4594, 1046884) = 0x222222
		*memmap.PtrUint32(0x5D4594, 1047508) = 4
		for i := 0; i < 4; i++ {
			*memmap.PtrUint32(0x5D4594, 1046960+uintptr(4*i)) = uint32(5 + i)
		}

		// nox_xxx_book_45CF00
		idBuf := ctest284Malloc(8)
		defer ctest284Free(idBuf)
		ctest284SetBookGlobals(0, 0, 0, 0, uint32(uintptr(w944.C())), uint32(uintptr(w948.C())), 0, 0, 0, 0, uint32(uintptr(plInfo)), 0, 0, 0, 0, 0, 0, 0, 0, 0)
		for _, id := range []uint32{1310, 1320, 9999} {
			*(*uint32)(idBuf) = id
			add(fmt.Sprintf("book_45CF00_%d_wiz", id), ctest_nox_xxx_book_45CF00(idBuf))
		}
		plInfoMem.set8(2251, 0) // warrior
		*(*uint32)(idBuf) = 1310
		add("book_45CF00_1310_war", ctest_nox_xxx_book_45CF00(idBuf))

		// nox_xxx_bookDrawList_45BD40: list view & page view for warrior and wizard
		for _, tc := range []struct {
			name string
			cfg  uint32
			mode uint32
			cls  uint8
		}{
			{"list_war", 1, 0, 0},
			{"list_wiz", 1, 0, 1},
			{"page_war", 0, 0, 0},
			{"page_wiz", 0, 0, 1},
		} {
			plInfoMem.set8(2251, tc.cls)
			ctest284SetBookGlobals(tc.cfg, tc.mode, 0, 0, uint32(uintptr(w944.C())), uint32(uintptr(w948.C())), 0, 0, 1, 0, uint32(uintptr(plInfo)), 0, 5, 0, 0, 0, 0, 0, 0, 0)
			r := ctest_nox_xxx_bookDrawList_45BD40((*nox_window)(bookWin.C()))
			s656, _, _, _, _, _ := ctest284GetBookState()
			add("bookDrawList_"+tc.name, r, s656, w944.GetFlags(), w948.GetFlags())
		}

		// nox_xxx_bookDrawFn_45C7D0 + sub_45D870
		*memmap.PtrInt32(0x5D4594, 1046668) = 200
		*memmap.PtrInt32(0x5D4594, 1046672) = 200
		*memmap.PtrUint32(0x5D4594, 1046628) = 0
		*memmap.PtrInt32(0x5D4594, 1046680) = 3
		*memmap.PtrFloat32(0x5D4594, 1046684) = 0
		*memmap.PtrFloat32(0x5D4594, 1046688) = 0
		*memmap.PtrFloat32(0x5D4594, 1046692) = 50
		*memmap.PtrFloat32(0x5D4594, 1046696) = 50
		*memmap.PtrFloat32(0x5D4594, 1046700) = 150
		*memmap.PtrFloat32(0x5D4594, 1046704) = 150

		// inactive
		ctest284SetBookGlobals(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, uint32(uintptr(plInfo)), 0, 5, 0, 0, 0, 10, 10, 5, 5)
		add("bookDrawFn_off", ctest_nox_xxx_bookDrawFn_45C7D0((*nox_window)(bookWin.C())))

		// active burst + move + waypoint advance (6648 == 0 -> immediate step)
		ctest284SetBookGlobals(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, uint32(uintptr(plInfo)), 1, 5, 1, 0, 0, 48, 10, 5, 5)
		rFn := ctest_nox_xxx_bookDrawFn_45C7D0((*nox_window)(bookWin.C()))
		_, b648, f636, f640, vx, vy := ctest284GetBookState()
		add("bookDrawFn_step", rFn, b648, fmt.Sprintf("%.2f,%.2f,%.2f,%.2f", f636, f640, vx, vy), *memmap.PtrUint32(0x5D4594, 1046628))

		// sub_45D870 with inactive (no-op)
		ctest284SetBookGlobals(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, uint32(uintptr(plInfo)), 0, 5, 0, 0, 0, 10, 10, 0, 0)
		ctest_sub_45D870()
		add("sub_45D870_off", true)
	}

	// ---- 4. client__draw__lightning.c ----
	{
		*memmap.PtrUint32(0x587000, 178204) = 24
		*memmap.PtrUint32(0x587000, 178208) = 4
		*memmap.PtrUint32(0x587000, 178212) = 11
		*memmap.PtrUint32(0x5D4594, 1316424) = 0x112233
		*memmap.PtrUint32(0x5D4594, 1316428) = 0x223344
		*memmap.PtrUint32(0x5D4594, 1316440) = 0x334455
		*memmap.PtrUint32(0x5D4594, 1316444) = 0x445566
		*memmap.PtrUint32(0x5D4594, 1316460) = 0x556677
		*memmap.PtrUint32(0x5D4594, 1316464) = 0x667788
		*memmap.PtrUint32(0x5D4594, 1316468) = 0x778899
		*memmap.PtrUint32(0x5D4594, 1316480) = 0x8899AA
		*memmap.PtrUint32(0x5D4594, 1316488) = 0x99AABB
		*memmap.PtrUint32(0x5D4594, 1316496) = 0xAABBCC
		*memmap.PtrUint32(0x5D4594, 1316504) = 0xBBCCDD
		*memmap.PtrUint32(0x5D4594, 1316520) = 0
		*memmap.PtrUint32(0x5D4594, 1316524) = 0
		*memmap.PtrUint32(0x5D4594, 1316528) = 0

		// Direct step test with thickness > 2 (thick line loops, both dx<=dy and dx>dy)
		*memmap.PtrUint32(0x5D4594, 1316508) = 1
		*memmap.PtrUint8(0x5D4594, 1316420) = 6
		ctest284SetLightningGlobals(4, 3, 12, 1, 0x11, 0x22, 0x33, 0x44, 0x55)
		p1 := int32(10 | (20 << 16))
		p2 := int32(100 | (40 << 16))
		rStep1 := ctest_nox_xxx_drawLightningStep_4BB070(p1, p2)
		p3 := int32(20 | (10 << 16))
		p4 := int32(30 | (120 << 16))
		rStep2 := ctest_nox_xxx_drawLightningStep_4BB070(p3, p4)
		add("lightningStep", rStep1, rStep2)

		// nox_xxx_lightningProc2_4BAE60 across distance buckets & a3 modes
		ptAMem := newCmem(t, 8)
		ptA := ptAMem.ptr(0)
		ptBMem := newCmem(t, 8)
		ptB := ptBMem.ptr(0)
		a4Mem := newCmem(t, 8)
		a4 := a4Mem.ptr(0)

		*(*int16)(a4) = 11
		a4Mem.set16(4, uint16(22))
		for _, dist := range []int32{30, 90, 180, 350, 600} {
			*(*int32)(ptA) = 10
			ptAMem.set32(4, uint32(20))
			*(*int32)(ptB) = 10 + dist
			ptBMem.set32(4, uint32(20+dist/2))
			ctest284SetLightningGlobals(5, 2, 10, 1, 0x11, 0x22, 0x33, 0x44, 0x55)
			*memmap.PtrUint8(0x5D4594, 1316420) = 1
			r := ctest_nox_xxx_lightningProc2_4BAE60((*int2)(ptA), (*int2)(ptB), 1, (*int2)(a4), 1, 1, 1)
			d448, d476, d492, d472, d436 := ctest284GetLightningState()
			add(fmt.Sprintf("lightningProc2_%d", dist), r, d448, d476, d492, d472, d436, *memmap.PtrUint32(0x5D4594, 1316500))
		}

		// 4 draw functions (pause flag set to avoid particle spawner)
		noxflags.SetGame(noxflags.GamePause)
		vpMem := newCmem(t, 64)
		vp := vpMem.ptr(0)

		*(*int32)(vp) = 0
		vpMem.set32(4, uint32(0))
		vpMem.set32(16, uint32(10))
		vpMem.set32(20, uint32(20))

		dr := cl.Objs.New()
		drPtr := dr.C()
		drPtrMem := cmem(unsafe.Slice((*byte)(drPtr), unsafe.Sizeof(*dr)))
		drPtrMem.set8(432, 0)
		drPtrMem.set8(433, 2)
		drPtrMem.set16(437, 50)
		drPtrMem.set16(439, 60)
		drPtrMem.set16(441, 120)
		drPtrMem.set16(443, 140)

		add("thing_lightning", ctest_nox_thing_lightning_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
		add("thing_chain_lightning", ctest_nox_thing_chain_lightning_bolt_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
		add("thing_energy_bolt", ctest_nox_thing_energy_bolt_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
		drPtrMem.set32(433, 2)
		add("thing_green_bolt", ctest_nox_thing_green_bolt_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)), drPtrMem.u32(433))

		// netCode lookup mode (missing sprites -> return 1)
		drPtrMem.set8(432, 1)
		drPtrMem.set32(437, 0x1234)
		drPtrMem.set32(441, 0x5678)
		add("thing_lightning_net", ctest_nox_thing_lightning_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
		add("thing_chain_net", ctest_nox_thing_chain_lightning_bolt_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
		add("thing_energy_net", ctest_nox_thing_energy_bolt_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
		add("thing_green_net", ctest_nox_thing_green_bolt_draw((*noxrender.Viewport)(vp), (*nox_drawable)(drPtr)))
	}

	add("sounds", len(sounds.evs))
	add("calls", len(calls))

	got := hex.EncodeToString(h.Sum(nil))
	t.Logf("hash=%s", got)
	const want = "5f1b090f2d3be3e6e61f5189d345aa09a47be206"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
