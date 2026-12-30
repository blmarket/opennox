package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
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
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles290(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(30)
	platform.RandSeed(290290)
	s.Rand.Logic.Reset(290290)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	_ = traceSounds(t, s)
	_ = cmemmap(0x5D4594, 371364, 16).restored(t)
	_ = cmemmap(0x5D4594, 371500, 16).restored(t)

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
	oldTicks := PlatformTicks
	oldVideoMode := Sub_43BE50_get_video_mode_id
	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	oldMemHead := memmap.Uint32(0x5D4594, 338304)

	t.Cleanup(func() {
		GetClient = oldGetClient
		GetConsole = oldGetConsole
		PlatformTicks = oldTicks
		Sub_43BE50_get_video_mode_id = oldVideoMode
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
		*memmap.PtrUint32(0x5D4594, 338304) = oldMemHead
		ctest290Set527656(0)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	GetClient = func() Client { return rc }
	PlatformTicks = func() uint64 { return 12345 }
	Sub_43BE50_get_video_mode_id = func() int { return 2 }

	h := sha1.New()
	rec := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	noxflags.ResetGame()
	noxflags.ResetEngine()

	// 1. sub_413920
	ctest290Set251744(99)
	rec("413920=%d flag=%d", ctest290Sub413920(), ctest290Get251744())

	// 2. nox_xxx_gameLoopMemDump_413E30
	nodes := newCmem(t, 256)
	// Node 0 at 0: next=node1, size=100, name="alpha"
	*(*uint32)(nodes.ptr(4)) = uint32(uintptr(nodes.ptr(64)))
	*(*uint32)(nodes.ptr(16)) = 100
	alloc.StrCopy(unsafe.Slice((*byte)(nodes.ptr(20)), 32), "alpha")
	// Node 1 at 64: next=node2, size=300, name="beta"
	*(*uint32)(nodes.ptr(64 + 4)) = uint32(uintptr(nodes.ptr(128)))
	*(*uint32)(nodes.ptr(64 + 16)) = 300
	alloc.StrCopy(unsafe.Slice((*byte)(nodes.ptr(64+20)), 32), "beta")
	// Node 2 at 128: next=0, size=50, name="alpha"
	*(*uint32)(nodes.ptr(128 + 4)) = 0
	*(*uint32)(nodes.ptr(128 + 16)) = 50
	alloc.StrCopy(unsafe.Slice((*byte)(nodes.ptr(128+20)), 32), "alpha")
	*memmap.PtrUint32(0x5D4594, 338304) = uint32(uintptr(nodes.ptr(0)))
	ctest290GameLoopMemDump()
	*memmap.PtrUint32(0x5D4594, 338304) = 0
	for i := 0; i < 2; i++ {
		name := alloc.GoString((*byte)(memmap.PtrOff(0x5D4594, uintptr(252284+84*i))))
		sz := memmap.Uint32(0x5D4594, uintptr(252364+84*i))
		rec("memdump[%d]=%s:%d", i, name, sz)
	}

	// 3. nox_thing_read_audio_415660 (count = 0)
	mf := newCmem(t, 32)
	data := newCmem(t, 16)
	*(*int32)(data.ptr(0)) = 0
	mf.setPtr(0, data)
	mf.set32(4, 16)
	mf.set32(8, 0)
	mf.set32(12, 16)
	rec("readAudio0=%d adv=%d",
		ctest290ThingReadAudio((*nox_memfile)(mf.ptr(0)), nil),
		*(*uint32)(mf.ptr(8)))

	// 4. sub_415960 & sub_415DA0
	wNone, freeNone := alloc.CString16("NoSuchItem")
	defer freeNone()
	rec("415960=%d 415DA0=%d", ctest290Sub415960(wNone), ctest290Sub415DA0(wNone))

	// 5. sub_4161E0 & sub_416690
	clear(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380)), 256))
	ctest290Set371692(0)
	rec("4161E0=%d flag=%d", ctest290Sub4161E0(), ctest290Get371692())
	ctest290Set371692(0)
	rec("4161E0_2=%d flag=%d", ctest290Sub4161E0(), ctest290Get371692())
	ctest290Sub416690()

	// 6. sub_416770, sub_4168A0, sub_416950 (which save the ban list to ban.txt, of the working
	// directory: it is restored, or removed, at the end of the test)
	if old, err := os.ReadFile("ban.txt"); err == nil {
		t.Cleanup(func() { _ = os.WriteFile("ban.txt", old, 0644) })
	} else {
		t.Cleanup(func() { _ = os.Remove("ban.txt") })
	}
	ctest290ListClear((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 371364)))
	ctest290ListClear((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 371500)))
	wBad, freeBad := alloc.CString16("BadGuy")
	defer freeBad()
	cSer, freeSer := alloc.CString("SER123")
	defer freeSer()
	wGood, freeGood := alloc.CString16("GoodGuy")
	defer freeGood()
	ctest290Sub416770(5, wBad, (*byte)(unsafe.Pointer(cSer)))
	ctest290Sub416770(0, wBad, nil)
	ctest290Sub4168A0(wGood)
	ctest290Sub416950()
	rec("banlist_ok=1")

	// 7. nox_xxx_playerByName_4170D0
	rec("plrByName_nil=%v none=%v",
		ctest290PlayerByName(nil) == nil,
		ctest290PlayerByName(wNone) == nil)

	// 8. nox_xxx_cliPlayerRespawn_417680
	ctest290CliPlayerRespawn(nil, 0)
	plrMem := newCmem(t, 4096)
	*(*uint32)(plrMem.ptr(0)) = 0x1234
	*(*uint32)(plrMem.ptr(4)) = 0x5678
	*(*uint32)(plrMem.ptr(2324)) = 0xAAAA
	*(*uint32)(plrMem.ptr(2972)) = 0xBBBB
	ctest290CliPlayerRespawn((*server.Player)(plrMem.ptr(0)), 0)
	rec("respawn0=%d,%d,%d,%d",
		*(*uint32)(plrMem.ptr(0)), *(*uint32)(plrMem.ptr(4)),
		*(*uint32)(plrMem.ptr(2324)), *(*uint32)(plrMem.ptr(2972)))

	// 9. sub_417EC0, capflag, flagball, sub_417F50
	rec("417EC0=%v cnt=%d cap=%d fb=%d 417F50=%d",
		ctest290Sub417EC0(), ctest290Get526276(),
		ctest290MapInfoSetCapflag(), ctest290MapInfoSetFlagball(), ctest290Sub417F50(0))

	// 10. sub_4181F0, sub_418390, sub_4183C0, sub_4184D0
	ctest290Sub4181F0(0)
	rec("418390=%d 4183C0=%d", ctest290Sub418390(), ctest290Sub4183C0())
	ctest290Sub4184D0(nil)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "f470ac7efde8d6b40037add9cd176abe771c33d2"
	if got != want {
		t.Fatalf("golden hash mismatch: got %s, want %s", got, want)
	}
}
