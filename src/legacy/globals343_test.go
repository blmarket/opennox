package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer343 struct {
	testServer
	h hash.Hash
}

func (s *testServer343) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles343(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer343{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(300)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(55)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return 5000 }
	defer func() { PlatformTicks = oldTicks }()

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"ToxicCloudLifetime", 5.0},
		{"MaxExtraLives", 3.0},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}

	s.Types.Free()
	for _, name := range []string{"TestObj343", "ArcherBolt", "ClosedBearTrap", "ToxicCloud", "GameBall", "GameBallStart", "AnkhTradable"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	// --- 1. nox_xxx_collideArrow_4EB490 (unknown projectile class -> early return) ---
	{
		arr := s.Objs.NewObject(s.Types.ByID("ArcherBolt"))
		g343CollideArrow(arr.CObj(), nil)
		rec32("arrow", 1)
	}

	// --- 2. nox_xxx_collideBearTrap_4EB890 & nox_xxx_collidePoisonGasTrap_4EB910 ---
	{
		trap := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		trapBuf := unsafe.Slice((*byte)(trap.CObj()), 768)
		putF32(trapBuf, 56, 500.0)
		putF32(trapBuf, 60, 500.0)
		g343CollideBearTrap(trap.CObj(), nil)
		g343CollidePoisonGasTrap(trap.CObj(), nil)
		rec32("traps", 1)
	}

	// --- 3. nox_xxx_collideBall_4EBA00 ---
	{
		ball := s.Objs.NewObject(s.Types.ByID("GameBall"))
		ballBuf := unsafe.Slice((*byte)(ball.CObj()), 768)
		ballUD, freeBallUD := alloc.Make([]byte{}, 64)
		defer freeBallUD()
		putU32(ballBuf, 748, uint32(uintptr(unsafe.Pointer(&ballUD[0]))))
		ballBuf[52] = 1 // has team ID -> skips Create(0)
		// a2 == nil -> aud 928
		g343CollideBall(ball.CObj(), nil)
		// a2 == player -> picks up ball (sets flag 0x40)
		plr := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		g343CollideBall(ball.CObj(), plr.CObj())
		rec32("ball", getU32(ballBuf, 16))
	}

	// --- 4. sub_4EBB50 & nox_xxx_collideHomeBase_4EBB80 ---
	{
		o1 := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		o2 := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		o2Buf := unsafe.Slice((*byte)(o2.CObj()), 768)
		putU32(o2Buf, 16, 0x8000) // dead -> no pickup
		rB50 := g343Sub4EBB50(o1.CObj(), o2.CObj())
		rHB := g343CollideHomeBase(o1.CObj(), o2.CObj())
		rec32("hb", boolU32(rB50 == int32(uintptr(o2.CObj()))), uint32(uint16(rHB)))
	}

	// --- 5. sub_4EBE40 ---
	{
		noxflags.SetGame(noxflags.GameFlag(4096))
		gate := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		gateBuf := unsafe.Slice((*byte)(gate.CObj()), 768)
		cdBuf, freeCD := alloc.Make([]byte{}, 16)
		defer freeCD()
		putU32(gateBuf, 700, uint32(uintptr(unsafe.Pointer(&cdBuf[0]))))
		putF32(gateBuf, 56, 500.0)
		putF32(gateBuf, 60, 500.0)

		plr := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		plBuf, freePl := alloc.Make([]byte{}, 4900)
		defer freePl()
		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
		g343Sub4EBE40(gate.CObj(), plr.CObj())
		rec32("soulgate", boolU32(getU32(plrUD, 308) == uint32(uintptr(gate.CObj()))), getU32(cdBuf, 0))
	}

	// --- 6. nox_xxx_collideAnkhQuest_4EBF40 ---
	{
		ankh := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		ankhBuf := unsafe.Slice((*byte)(ankh.CObj()), 768)
		histBuf, freeHist := alloc.Make([]byte{}, 5200)
		defer freeHist()
		putU32(ankhBuf, 692, uint32(uintptr(unsafe.Pointer(&histBuf[0]))))
		putF32(ankhBuf, 56, 500.0)
		putF32(ankhBuf, 60, 500.0)

		plr := s.Objs.NewObject(s.Types.ByID("TestObj343"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		plBuf, freePl := alloc.Make([]byte{}, 4900)
		defer freePl()
		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
		putU32(plrUD, 320, 5) // >= MaxExtraLives (3) -> hits max reached branch

		g343CollideAnkhQuest(ankh.CObj(), plr.CObj())
		rec32("ankh_max", uint32(histBuf[5120]))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "199ea39620e1e0e564b2ccd486e5c6b8c713fe89"
	if got != want {
		t.Fatalf("343 hash mismatch: got %s, want %s", got, want)
	}
}
