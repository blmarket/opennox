package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer342 struct {
	testServer
	h hash.Hash
}

func (s *testServer342) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles342(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer342{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(200)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(99)

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return 5000 }
	defer func() { PlatformTicks = oldTicks }()

	oldMoveSpec := Nox_xxx_moveUpdateSpecial_517970
	Nox_xxx_moveUpdateSpecial_517970 = func(u *server.Object) {
		h.Write([]byte("moveSpec"))
	}
	defer func() { Nox_xxx_moveUpdateSpecial_517970 = oldMoveSpec }()

	s.Types.Free()
	for _, name := range []string{"TestObj342", "GameBall", "GameBallStart"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }
	getU16 := func(b []byte, off int) uint16 { return binary.LittleEndian.Uint16(b[off : off+2]) }
	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}

	// --- 1. nox_xxx_collidePixie_4EA080 ---
	{
		px := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		pxBuf := unsafe.Slice((*byte)(px.CObj()), 768)
		cdBuf, freeCD := alloc.Make([]byte{}, 16)
		defer freeCD()
		putU32(cdBuf, 0, 12)
		putU32(pxBuf, 700, uint32(uintptr(unsafe.Pointer(&cdBuf[0]))))
		putF32(pxBuf, 64, 500.0)
		putF32(pxBuf, 68, 500.0)
		putF32(pxBuf, 80, 10.0)
		putF32(pxBuf, 84, 0.0)

		// a2 == nil, a3 == nil -> DelayedDelete
		g342CollidePixie(px.CObj(), nil, nil)
		// a2 == nil, a3 != nil -> reflect + move + damageToMap
		norm, freeNorm := alloc.Make([]byte{}, 8)
		defer freeNorm()
		putF32(norm, 0, -1.0)
		putF32(norm, 4, 0.0)
		g342CollidePixie(px.CObj(), nil, unsafe.Pointer(&norm[0]))
		rec32("pixie_wall", getU32(pxBuf, 64), getU32(pxBuf, 68), uint32(getU16(pxBuf, 126)))

		// a2 != nil (enemy monster) -> damage callback
		mon := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		monBuf := unsafe.Slice((*byte)(mon.CObj()), 768)
		monUD, freeMonUD := alloc.Make([]byte{}, 2560)
		defer freeMonUD()
		putU32(monBuf, 8, uint32(object.ClassMonster))
		putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
		putU32(monBuf, 716, g342DmgCbPtr())
		g342ResetDmg()
		g342CollidePixie(px.CObj(), mon.CObj(), nil)
		rec32("pixie_hit", uint32(g342DmgCalls()), uint32(g342DmgLast()), uint32(g342DmgType()))
	}

	// --- 2. nox_xxx_collideWebbing_4EA380 ---
	{
		web := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		mon := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		monBuf := unsafe.Slice((*byte)(mon.CObj()), 768)
		putU32(monBuf, 8, uint32(object.ClassMonster))
		putU32(monBuf, 716, g342DmgCbPtr())
		g342ResetDmg()
		g342CollideWebbing(web.CObj(), mon.CObj())
		rec32("web", uint32(g342DmgCalls()), getU32(monBuf, 340))
	}

	// --- 3. sub_4EA400, sub_4EA7A0, sub_4EA800, nox_xxx_collideSpellPedestal_4EAD20 ---
	{
		o1 := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		o2 := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		o2Buf := unsafe.Slice((*byte)(o2.CObj()), 768)
		putU32(o2Buf, 8, uint32(object.ClassPlayer))

		// sub_4EA400 with dead target -> no-op
		putU32(o2Buf, 16, 0x8000)
		g342Sub4EA400(o1.CObj(), o2.CObj())
		putU32(o2Buf, 16, 0)

		// sub_4EA7A0 on unit with no buffs
		r7A0 := g342Sub4EA7A0((*nox_object_t)(o2.CObj()))

		// sub_4EA800 on player without gameball -> early return
		cmemmap(0x5D4594, 1567992, 4).restored(t)
		*memmap.PtrUint32(0x5D4594, 1567992) = 0
		r800 := g342Sub4EA800(o1.CObj(), o2.CObj())

		// collideSpellPedestal(o1, nil) -> 0
		rPed := g342CollideSpellPedestal(o1, nil)
		rec32("misc342", uint32(r7A0), uint32(uint16(r800)), uint32(rPed), memmap.Uint32(0x5D4594, 1567992))
	}

	// --- 4. nox_xxx_collideChakram_4EAF00 & sub_4EB3E0 ---
	{
		cmemmap(0x587000, 194136, 256*8).restored(t)
		for i := 0; i < 256; i++ {
			ang := float64(i) * 2.0 * math.Pi / 256.0
			*memmap.PtrFloat32(0x587000, uintptr(194136+8*i)) = float32(math.Cos(ang))
			*memmap.PtrFloat32(0x587000, uintptr(194140+8*i)) = float32(math.Sin(ang))
		}

		chk := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		chkBuf := unsafe.Slice((*byte)(chk.CObj()), 768)
		chkUD, freeChkUD := alloc.Make([]byte{}, 64)
		defer freeChkUD()
		putU32(chkBuf, 748, uint32(uintptr(unsafe.Pointer(&chkUD[0]))))
		putF32(chkBuf, 72, 500.0)
		putF32(chkBuf, 76, 500.0)
		putF32(chkBuf, 80, 10.0)
		putF32(chkBuf, 84, 0.0)

		// Empty inventory -> DelayedDelete
		g342CollideChakram(chk.CObj(), nil, nil)

		// sub_4EB3E0 direct test
		g342Sub4EB3E0(chk.CObj())
		rec32("4EB3E0", getU32(chkBuf, 56), getU32(chkBuf, 60), getU32(chkBuf, 80), getU32(chkBuf, 84))

		// Chakram with item in inventory colliding with wall (a2 == nil, a3 != nil, bounces=1)
		item := s.Objs.NewObject(s.Types.ByID("TestObj342"))
		putU32(chkBuf, 504, uint32(uintptr(item.CObj())))
		chkUD[4] = 1
		chkUD[24] = 0
		norm, freeNorm := alloc.Make([]byte{}, 8)
		defer freeNorm()
		putF32(norm, 0, -1.0)
		putF32(norm, 4, 0.0)
		g342CollideChakram(chk.CObj(), nil, unsafe.Pointer(&norm[0]))
		rec32("chk_wall", uint32(chkUD[4]), uint32(chkUD[24]))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "6f91b11ca512845bb749c95a06f19849518043fb"
	if got != want {
		t.Fatalf("342 hash mismatch: got %s, want %s", got, want)
	}
}
