package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles293(t *testing.T) {
	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(293293)
	s.Rand.Logic.Reset(293293)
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

	h := sha1.New()
	logf := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	// 1. sub_495BB0 and sub_495D00 (trail FX)
	{
		dr, freeDr := alloc.Malloc(512)
		defer freeDr()
		vp, freeVp := alloc.Malloc(64)
		defer freeVp()
		fx, freeFx := alloc.Malloc(128)
		defer freeFx()

		// Empty FX list
		stU32(dr, 114*4, 0)
		rNil := ctest_sub_495BB0((*nox_drawable)(dr), (*nox_draw_viewport_t)(vp))
		logf("495BB0_nil=%v", rNil == nil)

		// Stationary type-2 trail (pos == prevPos, count == 0)
		stU32(dr, 12, 100)
		stU32(dr, 16, 200)
		stU32(dr, 32, 100)
		stU32(dr, 36, 200)
		stU32(fx, 0, 2)
		stU8(fx, 56, 0)
		rStat := ctest_sub_495D00((*client.Drawable)(dr), (*spriteTrail)(fx), (*noxrender.Viewport)(vp))
		logf("495D00_stat=%d cnt=%d", rStat, ldU8(fx, 56))

		// Moving type-2 trail via sub_495BB0
		stU32(dr, 12, 120)
		stU32(dr, 16, 210)
		stU32(dr, 114*4, uint32(uintptr(fx)))
		stU32(fx, 8, 110)
		stU32(fx, 12, 205)
		stU8(fx, 56, 1)
		ctest_sub_495BB0((*nox_drawable)(dr), (*nox_draw_viewport_t)(vp))
		logf("495D00_mov cnt=%d h0=(%d,%d) h1=(%d,%d) calls=%d",
			ldU8(fx, 56), ldU32(fx, 8), ldU32(fx, 12), ldU32(fx, 16), ldU32(fx, 20), len(calls))
	}

	// 2. sub_49A6A0 (floating health change numbers)
	{
		v1301776 := cvar(ctestvar293_1301776()).restored(t)
		*(*uint32)(v1301776.ptr(0)) = 0
		vp, freeVp := alloc.Malloc(64)
		defer freeVp()
		dr, freeDr := alloc.Malloc(512)
		defer freeDr()
		ctest_sub_49A6A0((*nox_draw_viewport_t)(vp), (*nox_drawable)(dr))
		logf("49A6A0_empty=ok")
	}

	// 3. sub_49B420 & nox_xxx_wnd_49C760
	{
		win, freeWin := alloc.Malloc(512)
		defer freeWin()
		stU32(win, 0, 9999)
		r1 := ctest_sub_49B420(0, 1234, (*nox_window)(win), 0)
		r2 := ctest_sub_49B420(0, 16391, (*nox_window)(win), 0)
		r3 := ctest_nox_xxx_wnd_49C760(0, 1234, (*nox_window)(win), 0)
		r4 := ctest_nox_xxx_wnd_49C760(0, 16391, (*nox_window)(win), 0)
		logf("49B420=%d,%d 49C760=%d,%d sounds=%d", r1, r2, r3, r4, len(sounds.evs))
	}

	// 4. sub_49CD30 (alpha border rect)
	{
		vDD := cvar(ctestvar293_curDrawData()).restored(t)
		dd, freeDD := alloc.Malloc(128)
		defer freeDD()
		*(*uint32)(vDD.ptr(0)) = uint32(uintptr(dd))
		before := len(calls)
		ctest_sub_49CD30(10, 20, 0, 30, 0xFF0000, 0x00FF00)
		ctest_sub_49CD30(10, 20, 40, 0, 0xFF0000, 0x00FF00)
		afterZero := len(calls)
		ctest_sub_49CD30(10, 20, 40, 30, 0xFF0000, 0x00FF00)
		logf("49CD30 zeroDelta=%d drawDelta=%d", afterZero-before, len(calls)-afterZero)
	}

	// 5. sub_49FDB0 (early return when already initialized)
	{
		v788 := cvar(ctestvar293_1305788()).restored(t)
		*(*uint32)(v788.ptr(0)) = 1
		ctest_sub_49FDB0(0)
		logf("49FDB0_init=%d", *(*uint32)(v788.ptr(0)))
	}

	// 6. nox_wol_servers_addResult_4A0030 across sort modes (0, 1, 2, 3, 6, 7, 8, 9)
	{
		vSort := cvar(ctestvar293_wolSort()).restored(t)
		listPtr := ctestvar293_wolList()
		defer func() {
			ctest293_listFreeAll((*nox_list_item_t)(listPtr))
			ctest293_listClear((*nox_list_item_t)(listPtr))
		}()

		type srvSpec struct {
			name    string
			players byte
			ping    uint32
			status  uint32
		}
		specs := []srvSpec{
			{"Charlie", 8, 120, 0x20},
			{"Alpha", 2, 40, 0x10},
			{"Bravo", 12, 80, 0x30},
		}
		for _, mode := range []uint32{0, 1, 2, 3, 6, 7, 8, 9} {
			ctest293_listFreeAll((*nox_list_item_t)(listPtr))
			ctest293_listClear((*nox_list_item_t)(listPtr))
			*(*uint32)(vSort.ptr(0)) = mode
			var idxs []int32
			for _, sp := range specs {
				ent, freeEnt := alloc.Malloc(256)
				// server_name at offset 120, players at offset 107, ping/status via struct offsets
				copy(unsafe.Slice((*byte)(unsafe.Add(ent, 120)), 32), sp.name)
				stU8(ent, 107, sp.players)
				stU32(ent, 12, sp.ping)
				stU32(ent, 16, sp.status)
				idxs = append(idxs, ctest_nox_wol_servers_addResult_4A0030((*nox_gui_server_ent_t)(ent)))
				freeEnt()
			}
			var order []string
			for it := ctest293_listFirst((*nox_list_item_t)(listPtr)); it != nil; it = ctest293_listNext((*nox_list_item_t)(it)) {
				order = append(order, alloc.GoString((*byte)(unsafe.Add(it, 120))))
			}
			logf("wolSort_%d idxs=%v order=%v", mode, idxs, order)
		}
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "8e6539f821895a1ec531da3ec43c84e642b7531e"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
