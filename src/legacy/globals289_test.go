package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"image"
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
)

func TestSmallLegacyFiles289(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(30)
	platform.RandSeed(289289)
	s.Rand.Logic.Reset(289289)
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
	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	oldPlrPtr := ctest289GetPlayerPtr()
	oldSpellTitle := Nox_xxx_spellTitle_424930
	oldMousePos := func() image.Point { return image.Pt(10, 10) }
	_ = oldMousePos

	t.Cleanup(func() {
		GetClient = oldGetClient
		GetConsole = oldGetConsole
		Nox_xxx_spellTitle_424930 = oldSpellTitle
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		ctest289SetPlayerPtr(oldPlrPtr)
		ctest289SetInvWins(0, 0)
		ctest289SetInvState(0, 0, 0, 0, 0, 0)
		ctest289ClearGrid()
		*memmap.PtrUint8(0x5D4594, 1049868) = 0
		*memmap.PtrUint8(0x5D4594, 1049870) = 0
		*memmap.PtrUint32(0x5D4594, 1049848) = 0
		*memmap.PtrUint32(0x5D4594, 1062540) = 0
		*memmap.PtrUint8(0x5D4594, 1062536) = 0
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) {
		return fmt.Sprintf("Spell_%d", ind), true
	}

	h := sha1.New()
	rec := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	noxflags.ResetGame()
	ctest289ClearGrid()
	ctest289SetInvState(0, 0, 0, 0, 0, 0)
	*memmap.PtrUint32(0x5D4594, 1049848) = 0

	// 1. sub_466E20
	for _, id := range []uint32{0x2391, 0x2392, 0x2393, 0x2394, 0x2397, 0x9999} {
		v := id
		rec("466E20(%#x)=%d", id, ctest289Sub466E20(&v))
	}

	// 2. sub_466160 & sub_4661D0
	*memmap.PtrUint8(0x5D4594, 1049868) = 2
	rec("466160_2=%d", ctest289Sub466160())
	*memmap.PtrUint8(0x5D4594, 1049868) = 0
	rec("466160_0=%d", ctest289Sub466160())
	rec("4661D0_0=%d", ctest289Sub4661D0())

	// 3. nox_xxx_inventoryNameSignInit_4671E0
	ctest289SetPlayerPtr(0)
	rec("nameSign_nil=%d", ctest289NameSignInit())
	plMem := newCmem(t, 4800)
	*(*uint8)(plMem.ptr(2251)) = 0 // warrior
	*(*uint8)(plMem.ptr(3684)) = 5 // level 5
	*(*uint32)(plMem.ptr(2235)) = 80
	*(*uint32)(plMem.ptr(2239)) = 100
	*(*uint32)(plMem.ptr(2243)) = 50
	*(*uint32)(plMem.ptr(2247)) = 120
	*(*uint16)(plMem.ptr(3652)) = 250
	alloc.StrCopy16(unsafe.Slice((*uint16)(plMem.ptr(4704)), 32), "Hero")
	ctest289SetPlayerPtr(uint32(uintptr(plMem.ptr(0))))
	rec("nameSign_norm=%d text=%q", ctest289NameSignInit(), alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1062588))))
	noxflags.SetGame(4096)
	ctest289SetQuestLevel(25)
	rec("nameSign_quest=%d text=%q", ctest289NameSignInit(), alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1062588))))
	noxflags.ResetGame()

	// 4. nox_xxx_inventroryOnHovewerSub_4667E0
	*memmap.PtrUint32(0x5D4594, 1062540) = 1 << 2
	*memmap.PtrUint8(0x5D4594, 1062536) = 0
	rec("hover_ench=%d", ctest289OnHoverSub(0, 0, 10))
	*memmap.PtrUint32(0x5D4594, 1062540) = 0
	rec("hover_none=%d", ctest289OnHoverSub(0, 0, 10))
	noxflags.SetGame(4096)
	*memmap.PtrInt32(0x5D4594, 1049812) = 0
	*memmap.PtrInt32(0x5D4594, 1049816) = 0
	*memmap.PtrInt32(0x5D4594, 1049820) = 100
	*memmap.PtrInt32(0x5D4594, 1049824) = 100
	rec("hover_ankh=%d", ctest289OnHoverSub(0, 0, (10<<16)|10))
	noxflags.ResetGame()

	// 5. sub_462740 & sub_4627F0
	var invCalls []string
	mkWin := func(parent *gui.Window, id uint) *gui.Window {
		w := tg.g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 500, 300, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			if raw, ok := ev.(*gui.RawEvent); ok {
				invCalls = append(invCalls, fmt.Sprintf("id=%d ev=%d", win.ID(), raw.Event))
			}
			return gui.RawEventResp(1)
		})
		w.SetID(id)
		return w
	}
	wMain := mkWin(nil, 9100)
	wID := mkWin(nil, 9150)
	_ = mkWin(wID, 9156)
	ctest289SetInvWins(uint32(uintptr(wMain.C())), uint32(uintptr(wID.C())))

	// wID is currently visible (not hidden) -> sub_462740 hides it and returns 1
	ctest289SetInvState(0, 0, 777, 5, 111, 222)
	rec("462740_shown=%d", ctest289Sub462740())
	a, b, c := ctest289GetIDState()
	rec("462740_after=%d,%d,%d", a, b, c)
	// Now wID is hidden -> sub_462740 returns 0
	rec("462740_hidden=%d", ctest289Sub462740())

	// sub_4627F0 with 1063116==0, 1063120==0 and then 1063120!=0
	pos := [2]uint32{10, 20}
	ctest289SetInvState(0, 0, 777, 0, 0, 0)
	rec("4627F0_0=%d", ctest289Sub4627F0(&pos[0]))
	ctest289SetInvState(0, 0, 777, 0, 0, 999)
	rec("4627F0_reset=%d", ctest289Sub4627F0(&pos[0]))
	_, b2, _ := ctest289GetIDState()
	rec("4627F0_1063120=%d", b2)

	// 6. nox_xxx_spritePickup_461660 (skip ID), sub_461A80 (not found), sub_462040 (not found)
	rec("pickup_skip=%d", ctest289SpritePickup(1, 777, nil))
	ctest289Sub461A80(9999)
	ctest289Sub462040(9999)

	// 7. sub_4649B0
	drMem := newCmem(t, 512)
	*(*uint32)(drMem.ptr(108)) = 55  // type id
	*(*uint32)(drMem.ptr(112)) = 0   // flags
	*(*uint32)(drMem.ptr(128)) = 888 // netcode
	rec("4649B0_oob=%d", ctest289Sub4649B0((*client.Drawable)(drMem.ptr(0)), -1, 0))
	// Pre-populate cell (0, 0) with matching drawable, count=1
	cell0 := ctest289GridCellPtr(0)
	*(*uint32)(cell0) = uint32(uintptr(drMem.ptr(0)))
	*(*uint32)(unsafe.Add(cell0, 4)) = 777
	*(*uint8)(unsafe.Add(cell0, 140)) = 1
	rec("4649B0_stack=%d cnt=%d item1=%d",
		ctest289Sub4649B0((*client.Drawable)(drMem.ptr(0)), 0, 0),
		*(*uint8)(unsafe.Add(cell0, 140)),
		*(*uint32)(unsafe.Add(cell0, 8)))
	// Mismatching type id -> 0
	*(*uint32)(drMem.ptr(108)) = 56
	rec("4649B0_mismatch=%d", ctest289Sub4649B0((*client.Drawable)(drMem.ptr(0)), 0, 0))
	// Non-stackable flag 0x4000000 -> 0
	*(*uint32)(drMem.ptr(108)) = 55
	*(*uint32)(drMem.ptr(112)) = 0x4000000
	rec("4649B0_nostack=%d", ctest289Sub4649B0((*client.Drawable)(drMem.ptr(0)), 0, 0))

	// 8. sub_464BD0
	*memmap.PtrUint8(0x5D4594, 1049868) = 0
	rec("464BD0_closed=%d", ctest289Sub464BD0(0, 8, 0))
	*memmap.PtrUint8(0x5D4594, 1049868) = 2
	ctest289SetInvState(0, 0, 777, 0, 0, 0)
	rec("464BD0_8=%d 9_0=%d def_0=%d",
		ctest289Sub464BD0(0, 8, 0),
		ctest289Sub464BD0(0, 9, 0),
		ctest289Sub464BD0(0, 99, 0))
	ctest289SetInvState(0, 0, 777, 5, 0, 0)
	rec("464BD0_9_5=%d def_5=%d",
		ctest289Sub464BD0(0, 9, 0),
		ctest289Sub464BD0(0, 99, 0))

	// 9. nox_xxx_cliInventorySpriteUpd_465A30 (empty cell)
	ctest289ClearGrid()
	ctest289CliInventorySpriteUpd()

	// 10. sub_466660
	pt := [2]int32{0, 0}
	rec("466660_out=%v", ctest289Sub466660(0, (*int2)(unsafe.Pointer(&pt[0]))) == nil)

	// 11. sub_467750
	ctest289SetInvState(0, 55, 777, 0, 0, 0)
	rec("467750_0_0=%d 0_2=%d 0_1=%d",
		ctest289Sub467750(0, 0),
		ctest289Sub467750(0, 2),
		ctest289Sub467750(0, 1))

	// 12. nox_client_makePlayerStatsDlg_463880
	dlgPos := [2]int32{10, 20}
	ctest289SetPlayerPtr(0)
	ctest289MakePlayerStatsDlg(&dlgPos[0])
	ctest289SetPlayerPtr(uint32(uintptr(plMem.ptr(0))))
	*(*uint8)(plMem.ptr(2251)) = 1 // wizard (draws mana bar too)
	ctest289MakePlayerStatsDlg(&dlgPos[0])

	rec("invCalls=%d sounds=%d", len(invCalls), len(sounds.evs))

	got := hex.EncodeToString(h.Sum(nil))
	const want = "f130cef4ea248a510fc1024a96fd0aece84008a1"
	if got != want {
		t.Fatalf("golden hash mismatch: got %s, want %s", got, want)
	}
}
