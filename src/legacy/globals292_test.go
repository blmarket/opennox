package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/gamenet"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles292(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(292292)
	s.Rand.Logic.Reset(292292)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := client.NewClient(nil, nil, s)
	cl.GUI = tg.g
	lightMem := newCmem(t, 32)
	rc := &testClient283{
		testClient278: &testClient278{
			testClient277: &testClient277{
				testClient275: &testClient275{
					testClient: &testClient{c: cl},
					r:          &testRender275{testRender201: r201},
					sm:         strman.New(),
					light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
				},
			},
		},
	}
	oldGetClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldGetClient })

	oldGetConsole := GetConsole
	con := console.New(nil)
	GetConsole = func() *console.Console { return con }
	t.Cleanup(func() { GetConsole = oldGetConsole })

	oldRenderGUI := Nox_client_getRenderGUI
	Nox_client_getRenderGUI = func() int { return 1 }
	t.Cleanup(func() { Nox_client_getRenderGUI = oldRenderGUI })

	var camX, camY int
	oldCam := Nox_xxx_cliUpdateCameraPos_435600
	Nox_xxx_cliUpdateCameraPos_435600 = func(x, y int) { camX, camY = x, y }
	t.Cleanup(func() { Nox_xxx_cliUpdateCameraPos_435600 = oldCam })

	oldTicks := PlatformTicks
	var curTicks uint64 = 50000
	PlatformTicks = func() uint64 { return curTicks }
	t.Cleanup(func() { PlatformTicks = oldTicks })

	h := sha1.New()
	logf := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	// 1. nox_xxx_guiKick_48D0A0
	{
		v1197308 := cvar(ctestvar292_1197308()).restored(t)
		win, freeWin := alloc.Malloc(512)
		defer freeWin()
		stU32(win, 0, 4311)
		*(*uint32)(v1197308.ptr(0)) = 99
		r0 := ctest_nox_xxx_guiKick_48D0A0(0, 1234, (*nox_window)(win), 0)
		r1 := ctest_nox_xxx_guiKick_48D0A0(0, 16391, (*nox_window)(win), 0)
		logf("guiKick r0=%d r1=%d sounds=%d", r0, r1, len(sounds.evs))
	}

	// 2. sub_48E000 (chat bubble clamping against HUD rects)
	{
		wPtr, hPtr := ctestvar292_winSize()
		oldW, oldH := *wPtr, *hPtr
		*wPtr, *hPtr = 640, 480
		defer func() { *wPtr, *hPtr = oldW, oldH }()

		rectBuf, freeRect := alloc.Make([]int32{}, 4)
		defer freeRect()
		flagBuf, freeFlag := alloc.Make([]uint32{}, 1)
		defer freeFlag()

		cases := [][4]int32{
			{200, 200, 280, 230}, // middle (no clamp)
			{-10, 200, 80, 230},  // off left
			{10, 10, 90, 40},     // top console bar (y < 55)
			{10, 400, 90, 450},   // bottom-left HUD
			{250, 420, 350, 460}, // bottom-center HUD
			{560, 350, 620, 400}, // bottom-right HUD
		}
		for i, c := range cases {
			rectBuf[0], rectBuf[1], rectBuf[2], rectBuf[3] = c[0], c[1], c[2], c[3]
			flagBuf[0] = 1
			res := ctest_sub_48E000((*int4)(unsafe.Pointer(&rectBuf[0])), &flagBuf[0])
			logf("48E000_%d res=%v rect=(%d,%d,%d,%d) flag=%d", i, res, rectBuf[0], rectBuf[1], rectBuf[2], rectBuf[3], flagBuf[0])
		}
	}

	// 3. sub_48E5C0 and sub_48E240 (chat bubble overlap & placement)
	{
		wPtr, hPtr := ctestvar292_winSize()
		oldW, oldH := *wPtr, *hPtr
		*wPtr, *hPtr = 640, 480
		defer func() { *wPtr, *hPtr = oldW, oldH }()

		oldHead := memmap.Uint32(0x5D4594, 1197368)
		defer func() { *memmap.PtrUint32(0x5D4594, 1197368) = oldHead }()

		b0, freeB0 := alloc.Malloc(704)
		defer freeB0()
		b1, freeB1 := alloc.Malloc(704)
		defer freeB1()

		// nox_chat_bubble_t fields:
		// Let's check offsets via C struct or write via fields:
		// Actually, let's set head=b0, b0.next=b1, b1.prev=b0, and test sub_48E5C0 on b1
		*memmap.PtrUint32(0x5D4594, 1197368) = uint32(uintptr(b0))
		// Using C struct layout: test empty list first (head = 0)
		*memmap.PtrUint32(0x5D4594, 1197368) = 0
		okEmpty := ctest_sub_48E5C0((*nox_chat_bubble_t)(b1), 200, 200)
		okOut := ctest_sub_48E5C0((*nox_chat_bubble_t)(b1), -50, 200)
		r240Head := ctest_sub_48E240(0, (*nox_chat_bubble_t)(b0))
		logf("48E5C0 empty=%d out=%d 48E240_empty=%d", okEmpty, okOut, r240Head)
	}

	// 4. nox_xxx_netCliProcUpdateStream_494A60 & nox_xxx_netCliUpdateStream2_494C30
	{
		// Clear alias slot 1 so v3==0 && v4==0 (skips spriteCreate)
		oldAlias0 := memmap.Uint32(0x5D4594, 1198020+8)
		oldAlias1 := memmap.Uint32(0x5D4594, 1198024+8)
		defer func() {
			*memmap.PtrUint32(0x5D4594, 1198020+8) = oldAlias0
			*memmap.PtrUint32(0x5D4594, 1198024+8) = oldAlias1
		}()
		*memmap.PtrUint32(0x5D4594, 1198020+8) = 0
		*memmap.PtrUint32(0x5D4594, 1198024+8) = 0

		pkt, freePkt := alloc.Make([]byte{}, 16)
		defer freePkt()
		outPos, freeOutPos := alloc.Make([]uint32{}, 2)
		defer freeOutPos()

		// Alias 1, x=300, y=400, flags=0x20 (no 0x80), anim=5
		pkt[0] = 1
		pkt[1] = byte(300 & 0xFF)
		pkt[2] = byte(300 >> 8)
		pkt[3] = byte(400 & 0xFF)
		pkt[4] = byte(400 >> 8)
		pkt[5] = 0x20
		pkt[6] = 5
		n1 := ctest_nox_xxx_netCliProcUpdateStream_494A60(&pkt[0], 31, (*image.Point)(unsafe.Pointer(&outPos[0])))
		if outPos[0] != 300 || outPos[1] != 400 {
			t.Fatalf("absolute stream position %v", outPos)
		}
		logf("494A60_a n=%d pos=(%d,%d) cam=(%d,%d)", n1, outPos[0], outPos[1], camX, camY)

		// With 0x80 flag (extra frame byte)
		pkt[5] = 0xA0
		pkt[6] = 7
		pkt[7] = 3
		n2 := ctest_nox_xxx_netCliProcUpdateStream_494A60(&pkt[0], 31, (*image.Point)(unsafe.Pointer(&outPos[0])))
		logf("494A60_b n=%d pos=(%d,%d)", n2, outPos[0], outPos[1])

		// UpdateStream2: [0,0,0] -> -3
		pos2, freePos2 := alloc.Make([]int32{}, 2)
		defer freePos2()
		pkt[0], pkt[1], pkt[2] = 0, 0, 0
		rEnd := ctest_nox_xxx_netCliUpdateStream2_494C30(&pkt[0], 31, (*image.Point)(unsafe.Pointer(&pos2[0])))
		logf("494C30_end=%d", rEnd)

		// UpdateStream2: out-of-bounds x < 0
		pos2[0], pos2[1] = 2, 100
		pkt[0] = 1
		pkt[1] = 0xF6 // -10 as int8
		pkt[2] = 0
		rOob := ctest_nox_xxx_netCliUpdateStream2_494C30(&pkt[0], 31, (*image.Point)(unsafe.Pointer(&pos2[0])))
		if pos2[0] != -8 || pos2[1] != 100 {
			t.Fatalf("relative stream position %v", pos2)
		}
		logf("494C30_oob=%d pos=(%d,%d)", rOob, pos2[0], pos2[1])
	}

	// 5. sub_495210 and sub_495430 (death message ring buffer)
	{
		v32 := cvar(ctestvar292_1203832()).restored(t)
		v36 := cvar(ctestvar292_1203836()).restored(t)
		v40 := cvar(ctestvar292_1203840()).restored(t)
		*(*uint32)(v32.ptr(0)) = 0
		*(*uint32)(v36.ptr(0)) = 0
		*(*uint32)(v40.ptr(0)) = 0

		msg, freeMsg := alloc.Malloc(16)
		defer freeMsg()
		stU16(msg, 2, 11)
		stU16(msg, 4, 22)
		stU16(msg, 6, 33)
		stU16(msg, 8, 44)
		stU8(msg, 10, 2)
		r5210 := ctest_sub_495210(int32(uintptr(msg)))
		logf("495210 r=%d head=%d tail=%d entry=(%d,%d,%d,%d,%d,%d)",
			r5210, *(*uint32)(v36.ptr(0)), *(*uint32)(v40.ptr(0)),
			memmap.Uint32(0x5D4594, 1201428),
			memmap.Uint32(0x5D4594, 1201432),
			memmap.Uint32(0x5D4594, 1201436),
			memmap.Uint32(0x5D4594, 1201440),
			memmap.Uint32(0x5D4594, 1201444),
			memmap.Uint32(0x5D4594, 1201448))

		// Advance frame past 0x5A so sub_495430 expires the entry
		s.SetFrame(500)
		r5430 := ctest_sub_495430()
		logf("495430 r=%d head=%d tail=%d drawn=%d",
			r5430, *(*uint32)(v36.ptr(0)), *(*uint32)(v40.ptr(0)), *(*uint32)(v32.ptr(0)))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "cba29c52cb60580a7659747fa66cad5cf0af528e"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestReadUpdateAlias(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	entries := memmap.PtrT[[255]server.PlayerNetData](0x5D4594, 1198020)
	saved := *entries
	t.Cleanup(func() { *entries = saved })
	clear(entries[:])

	encodeIDs := func(unit, typ uint16) [4]byte {
		var b [4]byte
		binary.LittleEndian.PutUint16(b[0:2], unit)
		binary.LittleEndian.PutUint16(b[2:4], typ)
		return b
	}

	// 1. Hit: alias != 0xff returns cached entry without reading stream or enqueueing.
	entries[5] = server.PlayerNetData{Field0: 0x1111, Field2: 0x2222, Frame4: 999}
	raw := [4]byte{0xaa, 0xbb, 0xcc, 0xdd}
	r := clientUpdate{data: &raw[0]}
	unit, typ := readUpdateAlias(&r, 5, 31, 260)
	require.Equal(t, uint16(0x1111), unit)
	require.Equal(t, uint16(0x2222), typ)
	require.Equal(t, 0, r.used)
	require.Empty(t, nl.take())

	// 2. Miss: alias == 0xff allocates slot starting at low byte of unit, mutates cache, enqueues 10-byte packet.
	s.SetFrame(200)
	raw = encodeIDs(0x1207, 0x5678)
	r = clientUpdate{data: &raw[0]}
	unit, typ = readUpdateAlias(&r, 0xff, 31, 260)
	require.Equal(t, uint16(0x1207), unit)
	require.Equal(t, uint16(0x5678), typ)
	require.Equal(t, 4, r.used)
	require.Equal(t, server.PlayerNetData{Field0: 0x1207, Field2: 0x5678, Frame4: 260}, entries[7])
	wantPkt := gamenet.EncodeAlias(7, 0x1207, 0x5678, 260)
	require.Equal(t, []any{31, 0, append([]byte(nil), wantPkt[:]...)}, nl.take())

	// 3. Expiry boundary: Frame4 == gameFrame() is NOT expired (skipped); Frame4 == gameFrame()-1 IS expired (reused).
	s.SetFrame(260)
	entries[10] = server.PlayerNetData{Field0: 0x0001, Field2: 0x0002, Frame4: 260}
	entries[11] = server.PlayerNetData{Field0: 0x0003, Field2: 0x0004, Frame4: 259}
	raw = encodeIDs(0x030a, 0x040b)
	r = clientUpdate{data: &raw[0]}
	unit, typ = readUpdateAlias(&r, 0xff, 31, 320)
	require.Equal(t, uint16(0x030a), unit)
	require.Equal(t, uint16(0x040b), typ)
	// Slot 10 preserved (Frame4 == frame), slot 11 replaced (Frame4 < frame).
	require.Equal(t, server.PlayerNetData{Field0: 0x0001, Field2: 0x0002, Frame4: 260}, entries[10])
	require.Equal(t, server.PlayerNetData{Field0: 0x030a, Field2: 0x040b, Frame4: 320}, entries[11])
	wantPkt = gamenet.EncodeAlias(11, 0x030a, 0x040b, 320)
	require.Equal(t, []any{31, 0, append([]byte(nil), wantPkt[:]...)}, nl.take())

	// 4. Exhausted table (slot 0xff): all slots 1..254 active with Frame4 >= gameFrame() and distinct IDs.
	s.SetFrame(500)
	for i := 1; i < 255; i++ {
		entries[i] = server.PlayerNetData{Field0: uint16(0x4000 + i), Field2: 0x0001, Frame4: 500}
	}
	snapshot := *entries
	raw = encodeIDs(0x9901, 0x8802)
	r = clientUpdate{data: &raw[0]}
	unit, typ = readUpdateAlias(&r, 0xff, 31, 560)
	require.Equal(t, uint16(0x9901), unit)
	require.Equal(t, uint16(0x8802), typ)
	require.Equal(t, snapshot, *entries)
	require.Empty(t, nl.take())
}
