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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles287(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(30)
	platform.RandSeed(287287)
	s.Rand.Logic.Reset(287287)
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
	oldWhite := ctest287GetWhiteColor()
	oldSecretHead := ctest287GetSecretWallHead()

	t.Cleanup(func() {
		GetClient = oldGetClient
		GetConsole = oldGetConsole
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		ctest287SetWhiteColor(oldWhite)
		ctest287SetServRoot(0, 0, 0, 0, 0, 0, 0, 0)
		ctest287SetRespawnList(0, 0)
		ctest287SetVoteHead(0)
		ctest287SetSecretWallHead(oldSecretHead)
		ctest287SetRewardMarkerID(0)
		ctest287Set1563096(0)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }

	h := sha1.New()
	rec := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	// =========================================================================
	// Part A: client__gui__servopts__guiserv.c
	// =========================================================================

	// 1. nox_xxx_guiServerOptionsGetGametypeName_4573C0
	for _, mode := range []int16{0x20, 0x100, 0x400, 0x10, 0x40, 0x1000, 0x80, 0x0, 0x4020} {
		p := ctest287GetGametypeName(mode)
		rec("gametype(%#x)=%q", mode, alloc.GoString16(p))
	}

	// Build a minimal GUI tree under root for servopts tests.
	var wndCalls []string
	var field94Return int
	mkWin := func(parent *gui.Window, id uint) *gui.Window {
		w := tg.g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 100, 20, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			if raw, ok := ev.(*gui.RawEvent); ok {
				wndCalls = append(wndCalls, fmt.Sprintf("id=%d ev=%d a1=%d a2=%d", win.ID(), raw.Event, raw.Arg1, raw.Arg2))
				if raw.Event == 16413 {
					return gui.RawEventResp(field94Return)
				}
			}
			return gui.RawEventResp(1)
		})
		w.SetID(id)
		return w
	}

	root := mkWin(nil, 10100)
	w10101 := mkWin(root, 10101)
	w10110 := mkWin(root, 10110)
	w10114 := mkWin(root, 10114)
	w10117 := mkWin(root, 10117)
	w10118 := mkWin(root, 10118)
	w10119 := mkWin(root, 10119)
	w10120 := mkWin(root, 10120)
	w10121 := mkWin(root, 10121)
	w10122 := mkWin(root, 10122)
	w10134 := mkWin(root, 10134)
	w10135 := mkWin(root, 10135)
	w10210 := mkWin(root, 10210)
	w10150 := mkWin(root, 10150)
	w10183 := mkWin(root, 10183)
	w10197 := mkWin(root, 10197)
	w10199 := mkWin(root, 10199)
	_ = w10110
	_ = w10117
	_ = w10118
	_ = w10120
	_ = w10121
	_ = w10122
	_ = w10210

	ctest287SetServRoot(
		uint32(uintptr(root.C())),
		uint32(uintptr(w10114.C())),
		uint32(uintptr(w10183.C())),
		uint32(uintptr(w10197.C())),
		uint32(uintptr(w10199.C())),
		uint32(uintptr(w10134.C())),
		uint32(uintptr(w10135.C())),
		uint32(uintptr(w10150.C())),
	)

	// 2. sub_459C10 (reads wchar2_t at child 10119 + 108 bytes)
	ctfTitle := ctest287GetGametypeName(0x20)
	dst10119 := (*uint16)(unsafe.Add(w10119.C(), 108))
	alloc.StrCopy16(unsafe.Slice(dst10119, 32), alloc.GoString16(ctfTitle))
	rec("459C10_ctf=%#x", ctest287Sub459C10())
	alloc.StrCopy16(unsafe.Slice(dst10119, 32), "NoSuchMode")
	rec("459C10_none=%#x", ctest287Sub459C10())

	// 3. nox_xxx_options_457AA0 & nox_xxx_options_457B00
	var flagByte uint8
	flagByte = 0
	rec("457AA0_0=%d", ctest287Options457AA0(0, &flagByte))
	rec("457B00_0=%d", ctest287Options457B00(0, &flagByte))
	flagByte = 4
	rec("457AA0_4=%d", ctest287Options457AA0(0, &flagByte))
	rec("457B00_4=%d", ctest287Options457B00(0, &flagByte))

	// 4. sub_457FE0 (all 3 gameFlag branches)
	for _, gf := range []noxflags.GameFlag{0, 0x4000, 0x8000} {
		noxflags.ResetGame()
		noxflags.SetGame(gf)
		r := ctest287Sub457FE0()
		rec("457FE0(%#x)=%d text=%q", uint32(gf), r, alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1045700))))
	}

	// 5. sub_4580E0
	mapNameBuf, freeMapName := alloc.CString("estate")
	defer freeMapName()
	for _, gf := range []noxflags.GameFlag{128 | 1, 0x20} {
		noxflags.ResetGame()
		noxflags.SetGame(gf)
		r := ctest287Sub4580E0(int(uintptr(unsafe.Pointer(mapNameBuf))))
		rec("4580E0(%#x)=%d s1=%q s2=%q s3=%q", uint32(gf), r,
			alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1045968))),
			alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1046096))),
			alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1046224))))
	}

	// 6. sub_459CD0
	noxflags.ResetGame()
	rec("459CD0_norm=%d text=%q", ctest287Sub459CD0(), alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1046364))))
	noxflags.SetGame(0x8000)
	rec("459CD0_8000=%d text=%q", ctest287Sub459CD0(), alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, 1046364))))
	ctest287SetServRoot(0, 0, 0, 0, 0, 0, 0, 0)
	rec("459CD0_nil=%d", ctest287Sub459CD0())
	ctest287SetServRoot(
		uint32(uintptr(root.C())),
		uint32(uintptr(w10114.C())),
		uint32(uintptr(w10183.C())),
		uint32(uintptr(w10197.C())),
		uint32(uintptr(w10199.C())),
		uint32(uintptr(w10134.C())),
		uint32(uintptr(w10135.C())),
		uint32(uintptr(w10150.C())),
	)

	// 7. nox_client_guiserv_updateMapList_458230 (empty maplist, a3=false)
	wndCalls = nil
	ctest287UpdateMapList(0x20, (*byte)(unsafe.Pointer(mapNameBuf)), false)
	rec("updateMapList mode=%#x calls=%d", memmap.Uint32(0x5D4594, 1046552), len(wndCalls))

	// 8. nox_xxx_guiServerOptionsProcPre_4585D0
	noxflags.ResetGame()
	ctest287SetWhiteColor(0x00FFFFFF)
	rec("procPre_23=%d", ctest287ProcPre(0, 23, 0, 0))
	rec("procPre_other=%d", ctest287ProcPre(0, 1234, 0, 0))
	rec("procPre_16387_missing=%d", ctest287ProcPre(0, 16387, 0, 99999))
	rec("procPre_16387_10101_a3_1=%d col=%#x",
		ctest287ProcPre(0, 16387, 1, 10101),
		*(*uint32)(unsafe.Add(w10101.C(), 26*4)))

	// 16387 with text "300" on 10135 -> clamped to 255 in cliGamedata[56]
	txt300, freeTxt300 := alloc.CString16("300")
	defer freeTxt300()
	field94Return = int(uintptr(unsafe.Pointer(txt300)))
	rec("procPre_16387_10135=%d byte56=%d",
		ctest287ProcPre(0, 16387, 0, 10135),
		*(*uint8)(unsafe.Add(ctest287GetCliGamedata(), 56)))

	// 16387 with text "42" on 10134 -> uint16 at +54
	txt42, freeTxt42 := alloc.CString16("42")
	defer freeTxt42()
	field94Return = int(uintptr(unsafe.Pointer(txt42)))
	rec("procPre_16387_10134=%d u16_54=%d",
		ctest287ProcPre(0, 16387, 0, 10134),
		*(*uint16)(unsafe.Add(ctest287GetCliGamedata(), 54)))

	// 16391 with 10119 (fill gametype list) & default
	wndCalls = nil
	rec("procPre_16391_10119=%d calls=%d", ctest287ProcPre(0, 16391, int(uintptr(w10119.C())), 0), len(wndCalls))
	rec("procPre_16391_def=%d", ctest287ProcPre(0, 16391, int(uintptr(w10101.C())), 0))

	// =========================================================================
	// Part B: server__system__server.c
	// =========================================================================

	// 9. sub_4E4170 & sub_50D890
	s.SetFrame(1)
	ctest287Sub4E4170()
	rec("50D890_f1=%d", ctest287Sub50D890())
	s.SetFrame(15)
	rec("50D890_f15=%d", ctest287Sub50D890())
	s.SetFrame(150) // 5 * 30
	ctest287Sub4E4170()
	rec("50D890_f150=%d", ctest287Sub50D890())

	// 10. nox_xxx_voteUptate_506F30
	ctest287SetVoteHead(0)
	ctest287VoteUpdate()
	rec("vote_ok=1")

	// 11. sub_426060 (gameFlags=0 -> clears 608316, sets 600116 to time(0))
	noxflags.ResetGame()
	ctest287Set426060State(777, 0)
	ctest287Sub426060()
	v608316, v600116 := ctest287Get426060State()
	if v600116 == 0 {
		t.Fatalf("expected sub_426060 to set time(0) into dword_5d4594_600116")
	}
	rec("426060_608316=%d time_nonzero=%v", v608316, v600116 != 0)

	// 12. sub_4D2160 & sub_4D22B0 & sub_4EDD70 (empty lists)
	ctest287Sub4D2160()
	ctest287Sub4D22B0()
	rec("4EDD70_empty=%d", ctest287Sub4EDD70())

	// 13. sub_4DBA30 (no player 31)
	ctest287Set1563096(1)
	ctest287Sub4DBA30(0)
	rec("4DBA30_no_p31_flag=%d", ctest287Get1563096())

	// 14. sub_4EC720 (respawn list)
	noxflags.ResetGame()
	s.SetFrame(100)
	// nox_respawn_t layout (check defs.h): obj at +0? Let's test gameFlags=4608 early return first,
	// and empty list with gameFlags=0.
	noxflags.SetGame(4608)
	ctest287SetRespawnList(0, 123)
	ctest287Sub4EC720()
	noxflags.ResetGame()
	ctest287SetRespawnList(0, 123)
	ctest287Sub4EC720()
	rec("4EC720_ok=1")

	// 15. sub_4F1F20 & sub_51A1F0 (empty object list)
	ctest287SetRewardMarkerID(0)
	ctest287Sub4F1F20()
	rec("4F1F20_id=%d", ctest287GetRewardMarkerID())
	ctest287Sub51A1F0(0)
	rec("51A1F0_ok=1")

	// 16. nox_xxx_updateUnits_51B100_D (secret walls state machine: cases 2 and 4)
	swMem := newCmem(t, 128)
	// Node 0: state 2 (closing), v32[22]=1 -> decrements to 0, state becomes 1, timer = fps * v32[4]
	*(*uint32)(swMem.ptr(4)) = 10   // x
	*(*uint32)(swMem.ptr(8)) = 20   // y
	*(*uint32)(swMem.ptr(16)) = 3   // delay seconds (v32+4 dwords)
	*(*uint8)(swMem.ptr(21)) = 2    // state
	*(*uint8)(swMem.ptr(22)) = 1    // progress
	*(*uint32)(swMem.ptr(32)) = uint32(uintptr(swMem.ptr(64))) // next ptr at +32? Let's verify offset!
	// Wait: test single node first without next ptr to avoid guessing next offset.
	*(*uint32)(swMem.ptr(32)) = 0
	*(*uint32)(swMem.ptr(28)) = 0
	ctest287SetSecretWallHead(swMem.ptr(0))
	ctest287UpdateUnitsD()
	rec("secret_case2 state=%d prog=%d timer=%d",
		*(*uint8)(swMem.ptr(21)), *(*uint8)(swMem.ptr(22)), *(*uint32)(swMem.ptr(24)))

	// Node 0: state 4 (opening), v32[22]=22 -> increments to 23, state becomes 3, timer = fps * 3 = 90
	*(*uint8)(swMem.ptr(21)) = 4
	*(*uint8)(swMem.ptr(22)) = 22
	*(*uint32)(swMem.ptr(24)) = 0
	ctest287UpdateUnitsD()
	rec("secret_case4 state=%d prog=%d timer=%d",
		*(*uint8)(swMem.ptr(21)), *(*uint8)(swMem.ptr(22)), *(*uint32)(swMem.ptr(24)))

	// Case 1 with flags not matching (4|8) -> stays 1
	*(*uint8)(swMem.ptr(20)) = 0
	*(*uint8)(swMem.ptr(21)) = 1
	*(*uint32)(swMem.ptr(24)) = 5
	ctest287UpdateUnitsD()
	rec("secret_case1_noop state=%d timer=%d",
		*(*uint8)(swMem.ptr(21)), *(*uint32)(swMem.ptr(24)))

	// Case 1 with flags (4|8) and timer=2 -> decrements to 1
	*(*uint8)(swMem.ptr(20)) = 4 | 8
	*(*uint8)(swMem.ptr(21)) = 1
	*(*uint32)(swMem.ptr(24)) = 2
	ctest287UpdateUnitsD()
	rec("secret_case1_dec state=%d timer=%d",
		*(*uint8)(swMem.ptr(21)), *(*uint32)(swMem.ptr(24)))

	// Case 3 with flags=4 (not 8) and timer=2 -> decrements to 1
	*(*uint8)(swMem.ptr(20)) = 4
	*(*uint8)(swMem.ptr(21)) = 3
	*(*uint32)(swMem.ptr(24)) = 2
	ctest287UpdateUnitsD()
	rec("secret_case3_dec state=%d timer=%d",
		*(*uint8)(swMem.ptr(21)), *(*uint32)(swMem.ptr(24)))

	rec("sounds=%d", len(sounds.evs))

	got := hex.EncodeToString(h.Sum(nil))
	const want = "6ddc59c78df49ee4eb6abee0177ae0c9f296313f"
	if got != want {
		t.Fatalf("golden hash mismatch: got %s, want %s", got, want)
	}
}
