//go:build !server

package opennox

import (
	"image"
	"net"
	"testing"
	"time"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/audio/dialog"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type fakeWallChecker struct{}

func (fakeWallChecker) GetWallAtGrid(p image.Point) *server.Wall {
	if p.X == 5 && p.Y == 5 {
		return &server.Wall{Dir0: 1, X5: 5, Y6: 5}
	}
	return nil
}

func (fakeWallChecker) DefByInd(i int) *server.WallDef {
	return &server.WallDef{}
}

func TestDifferentialClientOnly(t *testing.T) {
	s, c := setupDiffServerClient(t)
	s.Walls.Init()
	legacy.Nox_xxx_tileAlloc_410F60_init()
	origShop := isShopDialogOpen
	origDialogs := legacy.Dialogs
	legacy.Dialogs = &dialog.Dialog{}
	origTicks815724 := ticks815724
	origLastCli := lastCliHandlePackets
	origFlag815704 := dword_5d4594_815704
	origFlag815708 := dword_5d4594_815708
	origTicks815732 := ticks815732
	orig2650652 := legacy.Get_dword_5d4594_2650652()
	saveMemmapBytes(t, 0x587000, 91876, 8)
	saveMemmapBytes(t, 0x5D4594, 815740, 8)
	t.Cleanup(func() {
		isShopDialogOpen = origShop
		legacy.Dialogs = origDialogs
		ticks815724 = origTicks815724
		lastCliHandlePackets = origLastCli
		dword_5d4594_815704 = origFlag815704
		dword_5d4594_815708 = origFlag815708
		ticks815732 = origTicks815732
		legacy.Set_dword_5d4594_2650652(orig2650652)
		legacy.Set_dword_5d4594_1123520(0)
	})

	// 1. sub_4349C0
	sub_4349C0([3]uint32{10, 20, 30})

	// 2. nox_xxx_gameClearAll_467DF0:
	// Non-host with both NPC dialog and shop dialog open.
	noxflags.UnsetGame(noxflags.GameHost)
	legacy.Set_dword_5d4594_1123520(1)
	isShopDialogOpen = func() int { return 1 }
	c.nox_xxx_gameClearAll_467DF0(false)

	// Host with dialogs closed.
	noxflags.SetGame(noxflags.GameHost)
	legacy.Set_dword_5d4594_1123520(0)
	isShopDialogOpen = func() int { return 0 }
	c.nox_xxx_gameClearAll_467DF0(true)

	// 3. sub_43CCA0:
	// Bind a real loopback UDP netstr listener so RecvLoop reads a packet and advances s.Frame().
	s.NetStr.Xor = false
	s.NetStr.OnDiscover = func(src, dst []byte) int {
		s.SetFrame(s.Frame() + 1)
		return 0
	}
	opt := &netstr.Options{
		Port: 28590,
		Max:  4,
	}
	nsrv, err := s.NetStr.Listen(opt)
	if err != nil {
		t.Fatalf("NetStr.Listen: %v", err)
	}
	t.Cleanup(func() { _ = nsrv.Close() })
	c.Conn = &netstr.Client{Conn: nsrv.Conn}

	// Send one loopback UDP MSG_SERVER_DISCOVER packet so RecvLoop invokes OnDiscover and increments s.Frame().
	sender, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: opt.Port})
	if err != nil {
		t.Fatalf("DialUDP: %v", err)
	}
	t.Cleanup(func() { _ = sender.Close() })
	if _, err := sender.Write([]byte{0x00, 0x00, byte(netmsg.MSG_SERVER_DISCOVER), 0x00}); err != nil {
		t.Fatalf("UDP write: %v", err)
	}
	time.Sleep(5 * time.Millisecond)

	noxflags.UnsetGame(noxflags.GameHost)
	legacy.Set_dword_5d4594_2650652(1)
	sub_43C7A0(10) // sub_43C790() == 10 > legacy.Sub_40A710(1) == 1
	*memmap.PtrUint64(0x5D4594, 815740) = 0
	*memmap.PtrUint32(0x587000, 91880) = 0

	// Branch A: lastCliHandlePackets == 0 -> early return after frame-advance MsgFullTimestamp, SendCode6 & NetImportant.
	ticks815724 = platformTicks() - 3000
	lastCliHandlePackets = 0
	sub_43CCA0()

	// Branch B: dt > 2000 && !dword_5d4594_815704, but dt <= 20000 -> sets flag815704 and returns.
	now := platformTicks()
	lastCliHandlePackets = now - 5000
	dword_5d4594_815704 = false
	dword_5d4594_815708 = false
	ticks815724 = now
	sub_43CCA0()
	if !dword_5d4594_815704 {
		t.Fatal("expected dword_5d4594_815704 to be set")
	}

	// Branch C: dt > 20000 && !dword_5d4594_815708 && (now - ticks815732) > 20000 -> calls sub_43CF70().
	now = platformTicks()
	lastCliHandlePackets = now - 30000
	ticks815732 = now - 25000
	dword_5d4594_815708 = false
	sub_43CCA0()
	if !dword_5d4594_815708 {
		t.Fatal("expected sub_43CF70 to set dword_5d4594_815708")
	}
}

func TestDifferentialSight(t *testing.T) {
	_, c := setupDiffServerClient(t)
	c.r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 640, 480)))
	c.Sight.Init(640, 480)
	t.Cleanup(c.Sight.Free)

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 640, 480)
	vp.Size = image.Pt(640, 480)
	vp.World = image.Rect(0, 0, 640, 480)

	// 1. Nox_xxx_client_4984B0_drawable:
	// - DrawFuncPtr == nil -> false
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	if c.Nox_xxx_client_4984B0_drawable(dr) {
		t.Fatal("expected false when DrawFuncPtr == nil")
	}

	// - dr == c.ClientPlayerUnit() -> true
	drawFn := client.NewDrawFunc("diff_sight_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return 1
	})
	dr.DrawFuncPtr = drawFn
	origPlrDr := c.ClientPlayerUnit()
	c.setClientPlayerUnit(dr)
	t.Cleanup(func() { c.setClientPlayerUnit(origPlrDr) })
	if !c.Nox_xxx_client_4984B0_drawable(dr) {
		t.Fatal("expected true for ClientPlayerUnit")
	}

	// - Normal drawable -> delegates to c.Sight.Nox_xxx_client_4984B0_drawable_A
	dr2, freeDr2 := alloc.New(client.Drawable{})
	defer freeDr2()
	dr2.DrawFuncPtr = drawFn
	dr2.PosVec = image.Pt(100, 100)
	_ = c.Nox_xxx_client_4984B0_drawable(dr2)

	// 2. nox_xxx_drawBlack_496150_B:
	// - len(arr) == 0 -> early return
	c.nox_xxx_drawBlack_496150_B()

	// - Populate sight points using Nox_xxx_drawBlack_496150 so len(arr) > 0 -> calls c.sub_4C52E0(arr).
	c.Server.Walls.Init()
	c.Nox_xxx_drawBlack_496150(vp)
	if len(c.Sight.GetSightPoints()) == 0 {
		t.Fatal("expected sight points to be generated")
	}
	c.nox_xxx_drawBlack_496150_B()
}
