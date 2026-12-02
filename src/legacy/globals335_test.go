package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"hash"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer335 struct {
	testServer
	h hash.Hash
}

func (s *testServer335) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer335) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func (s *testServer335) Nox_xxx_mapDamageUnitsAround(pos types.Pointf, r1, r2 float32, dmg int, dtyp object.DamageType, who *server.Object, skip server.Obj, damageWalls bool) {
	var tmp [16]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(r1))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(r2))
	binary.LittleEndian.PutUint32(tmp[8:12], uint32(dmg))
	binary.LittleEndian.PutUint32(tmp[12:16], uint32(dtyp))
	s.h.Write([]byte("dmgAround"))
	s.h.Write(tmp[:])
}

func (s *testServer335) Nox_xxx_mapDamageToWalls_534FC0(rect image.Rectangle, pos types.Pointf, rad float32, dmg int, dtyp object.DamageType, who *server.Object) bool {
	s.h.Write([]byte("wallDmg"))
	return false
}

func TestSmallLegacyFiles335(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer335{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(335)

	oldGetDoWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return true }
	defer func() { GetDoDamageWalls = oldGetDoWalls }()

	oldUnitMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, pos types.Pointf) {
		a1.PosVec = pos
		h.Write([]byte("unitMove"))
	}
	defer func() { Nox_xxx_unitMove_4E7010 = oldUnitMove }()

	oldSub4E8290 := Sub_4E8290
	Sub_4E8290 = func(a1 byte, a2 uint16) int {
		h.Write([]byte("4E8290"))
		h.Write([]byte{a1, byte(a2), byte(a2 >> 8)})
		return 0
	}
	defer func() { Sub_4E8290 = oldSub4E8290 }()

	ticks := uint64(50000)
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	defer func() { PlatformTicks = oldTicks }()

	s.Types.Free()
	for _, name := range []string{"SmallFlame", "MediumFlame", "Meteor", "MeteorExplode", "SmallSpider", "ScorchMark", "ScorchMarkSmall", "ScorchMarkLarge"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	metUD, freeMetUD := alloc.Make([]byte{}, 16)
	defer freeMetUD()
	metType := s.Types.ByID("Meteor")
	metType.UpdateDataSize = 8
	metType.UpdateData = unsafe.Pointer(&metUD[0])

	for _, off := range []uintptr{2488684, 2488688, 2488708} {
		old := memmap.Uint32(0x5D4594, off)
		*memmap.PtrUint32(0x5D4594, off) = 0
		offCopy := off
		defer func() { *memmap.PtrUint32(0x5D4594, offCopy) = old }()
	}
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	*memmap.PtrUint32(0x587000, 276844) = uint32(s.Types.IndByID("ScorchMarkLarge"))

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU64 := func(b []byte, off int, v uint64) { binary.LittleEndian.PutUint64(b[off:off+8], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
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

	obj1 := s.Objs.NewObject(s.Types.ByID("SmallFlame"))
	b1 := unsafe.Slice((*byte)(obj1.CObj()), 768)
	obj2 := s.Objs.NewObject(s.Types.ByID("SmallFlame"))
	b2 := unsafe.Slice((*byte)(obj2.CObj()), 768)
	ud1, freeUD1 := alloc.Make([]byte{}, 64)
	defer freeUD1()
	p1 := obj1.CObj()
	p2 := obj2.CObj()

	// --- 1. nox_xxx_updateBlackPowderBarrel_53C9A0 ---
	{
		s.SetFrame(100)
		putF32(b1, 56, 500.0)
		putF32(b1, 60, 500.0)
		putU32(b1, 128, 100)
		putU32(b1, 136, 100)
		// v2 == v3 -> schedules fuse
		g335UpdateBlackPowderBarrel(p1)
		fuse := getU32(b1, 136)
		rec32("bpb_fuse", fuse)
		// v2 == frame -> explodes!
		s.SetFrame(fuse)
		g335UpdateBlackPowderBarrel(p1)
		rec32("bpb_boom", 1)
		// frame - v3 >= fps -> deletes!
		s.SetFrame(140)
		g335UpdateBlackPowderBarrel(p1)
		rec32("bpb_del", 1)
	}

	// --- 2. nox_xxx_updateMeteorShower_53D5A0 & nox_xxx_meteorExplode_53D6E0 ---
	{
		s.SetFrame(100)
		putU32(b1, 128, 90)
		putU32(b1, 136, 95)
		putU32(ud1, 0, 50)
		putU32(b1, 748, uint32(uintptr(unsafe.Pointer(&ud1[0]))))
		g335UpdateMeteorShower(p1)
		rec32("ms_spawn", getU32(b1, 136))
		s.SetFrame(300)
		g335UpdateMeteorShower(p1)
		rec32("ms_end", 1)

		// meteorExplode: Z > 0 -> noop; Z <= 0 -> explodes
		putF32(b1, 104, 10.0)
		g335MeteorExplode(p1)
		putF32(b1, 104, 0.0)
		g335MeteorExplode(p1)
		rec32("met_exp", 1)
	}

	// --- 3. nox_xxx_updateArachnaphobia_53DA60 ---
	{
		s.SetFrame(100)
		putU32(b1, 128, 95)
		putU32(b1, 136, 90)
		g335UpdateArachnaphobia(p1)
		rec32("arach_spawn", getU32(b1, 136))
		s.SetFrame(250)
		g335UpdateArachnaphobia(p1)
		rec32("arach_del", 1)
	}

	// --- 4. nox_xxx_updateChakramInMotion_53DCC0 ---
	{
		clear(ud1)
		s.SetFrame(100)
		putU32(b1, 128, 95)
		putF32(b1, 56, 500.0)
		putF32(b1, 60, 500.0)
		putF32(b1, 544, 15.0)
		putU32(b1, 748, uint32(uintptr(unsafe.Pointer(&ud1[0]))))
		// No inv item -> deletes
		putU32(b1, 504, 0)
		g335UpdateChakramInMotion(p1)
		rec32("chk_noinv", 1)

		// Has inv item + alive owner -> returns toward owner
		putU32(b1, 504, uint32(uintptr(p2)))
		putU32(b1, 508, uint32(uintptr(p2)))
		putU32(b2, 16, 0)
		putF32(b2, 56, 550.0)
		putF32(b2, 60, 500.0)
		g335UpdateChakramInMotion(p1)
		rec32("chk_ret", getU32(b1, 80), getU32(b1, 84), uint32(ud1[24]))

		// Expired (> 5*fps) -> sets returning=1, tgt=0
		s.SetFrame(300)
		g335UpdateChakramInMotion(p1)
		rec32("chk_exp", uint32(ud1[24]), getU32(ud1, 8))
	}

	// --- 5. nox_xxx_updateGameBall_53DF40 ---
	{
		clear(ud1)
		s.SetFrame(100)
		putU32(b1, 748, uint32(uintptr(unsafe.Pointer(&ud1[0]))))
		putU64(ud1, 8, ticks-1000) // recent
		putF32(b1, 56, 500.0)
		putF32(b1, 60, 500.0)
		putF32(b1, 176, 8.0)

		// Held by alive owner -> moves in front of owner
		putU32(b1, 508, uint32(uintptr(p2)))
		putU32(b2, 16, 0)
		putF32(b2, 56, 500.0)
		putF32(b2, 60, 500.0)
		putF32(b2, 176, 12.0)
		putU16(b2, 124, 0)
		g335UpdateGameBall(p1)
		rec32("gb_held", getU32(b1, 16), getU32(b1, 56), getU32(b1, 60))

		// Held too long by same owner -> throws ball!
		putU32(ud1, 0, uint32(uintptr(p2)))
		putU32(ud1, 16, 50)
		putU32(ud1, 20, 10)
		g335UpdateGameBall(p1)
		rec32("gb_throw", getU32(b1, 16), getU32(b1, 508))

		// Free ball moving slowly -> clears ud1[0]
		putU32(ud1, 0, uint32(uintptr(p2)))
		putF32(ud1, 24, 5.0)
		putF32(b1, 80, 1.0)
		putF32(b1, 84, 1.0)
		g335UpdateGameBall(p1)
		rec32("gb_slow", getU32(ud1, 0))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "d07c3f89aa1bf421eef05df5830211d871424919"
	if got != want {
		t.Fatalf("335 hash mismatch: got %s, want %s", got, want)
	}
}
