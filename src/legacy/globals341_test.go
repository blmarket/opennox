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
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer341 struct {
	testServer
	h  hash.Hash
	vm *testScript
}

func (s *testServer341) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func (s *testServer341) NoxScriptC() NoxScript {
	return s.vm
}

func (s *testServer341) Nox_xxx_mapDamageUnitsAround(pos types.Pointf, r1, r2 float32, dmg int, dtyp object.DamageType, attacker *server.Object, skip server.Obj, damageWalls bool) {
	s.h.Write([]byte("dmgAround"))
	var tmp [16]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(r1))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(r2))
	binary.LittleEndian.PutUint32(tmp[8:12], uint32(dmg))
	binary.LittleEndian.PutUint32(tmp[12:16], uint32(dtyp))
	s.h.Write(tmp[:])
}

func TestSmallLegacyFiles341(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer341{testServer: testServer{s: s}, h: h, vm: &testScript{}}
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
	s.Rand.Logic.Reset(77)

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return 5000 }
	defer func() { PlatformTicks = oldTicks }()

	oldWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return true }
	defer func() { GetDoDamageWalls = oldWalls }()

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"MagicMissileDamage", 20.0},
		{"MagicMissileSplashDamage", 10.0},
		{"MagicMissileRange", 60.0},
		{"MagicMissilePushRange", 50.0},
		{"MagicMissileForce", 30.0},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}

	s.Types.Free()
	for _, name := range []string{"TestObj341", "Glyph", "SilverKey"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	cmemmap(0x5D4594, 2488636, 4).restored(t)
	cmemmap(0x587000, 276828, 24).restored(t)
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	scorchID := uint32(s.Types.IndByID("TestObj341"))
	*memmap.PtrUint32(0x587000, 276828) = scorchID
	*memmap.PtrUint32(0x587000, 276836) = scorchID
	*memmap.PtrUint32(0x587000, 276844) = scorchID

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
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

	// --- 1. nox_xxx_collideExit_4E9090 (early return paths) ---
	{
		exitObj := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		monObj := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
		putU32(monBuf, 8, uint32(object.ClassMonster))
		g341CollideExit(exitObj.CObj(), nil, 0)
		g341CollideExit(exitObj.CObj(), monObj.CObj(), 0)
		rec32("exit", 1)
	}

	// --- 2. nox_xxx_collideManadrain_4E9490 ---
	{
		drain := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		drainBuf := unsafe.Slice((*byte)(drain.CObj()), 768)
		cdBuf, freeCD := alloc.Make([]byte{}, 16)
		defer freeCD()
		cdBuf[0] = 15 // drain amount
		putU32(drainBuf, 700, uint32(uintptr(unsafe.Pointer(&cdBuf[0]))))
		putU16(drainBuf, 542, 100) // last sound frame

		plr := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		plBuf, freePl := alloc.Make([]byte{}, 4700)
		defer freePl()
		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
		putU16(plrUD, 4, 50) // curMana

		g341CollideManadrain(drain.CObj(), plr.CObj())
		rec32("manadrain", uint32(getU16(plrUD, 4)), uint32(getU16(drainBuf, 542)))
	}

	// --- 3. nox_xxx_spellFlyCollide_4E9500 ---
	{
		proj := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		projBuf := unsafe.Slice((*byte)(proj.CObj()), 768)
		projUD, freeProjUD := alloc.Make([]byte{}, 64)
		defer freeProjUD()
		putU32(projBuf, 748, uint32(uintptr(unsafe.Pointer(&projUD[0]))))
		putF32(projBuf, 80, 10.0)
		putF32(projBuf, 84, 0.0)

		norm, freeNorm := alloc.Make([]byte{}, 8)
		defer freeNorm()
		putF32(norm, 0, -1.0)
		putF32(norm, 4, 0.0)

		// Wall reflect (a2 == nil, a3 != nil)
		g341SpellFlyCollide(proj.CObj(), nil, unsafe.Pointer(&norm[0]))
		rec32("sfly_wall", getU32(projBuf, 80), getU32(projBuf, 84))

		// Dead target -> ignored
		dead := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		deadBuf := unsafe.Slice((*byte)(dead.CObj()), 768)
		putU32(deadBuf, 16, 0x20)
		g341SpellFlyCollide(proj.CObj(), dead.CObj(), nil)
	}

	// --- 4. nox_xxx_collideBomb_4E96F0 ---
	{
		bomb := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		bombBuf := unsafe.Slice((*byte)(bomb.CObj()), 768)
		bombUD, freeBombUD := alloc.Make([]byte{}, 2300)
		defer freeBombUD()
		bombHP, freeBombHP := alloc.Make([]byte{}, 16)
		defer freeBombHP()
		putU16(bombHP, 0, 100)
		putU32(bombBuf, 556, uint32(uintptr(unsafe.Pointer(&bombHP[0]))))
		putU32(bombBuf, 748, uint32(uintptr(unsafe.Pointer(&bombUD[0]))))

		mon := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		monBuf := unsafe.Slice((*byte)(mon.CObj()), 768)
		putU32(monBuf, 8, uint32(object.ClassMonster))
		g341CollideBomb(bomb.CObj(), mon.CObj())
		rec32("bomb", boolU32(getU32(bombUD, 2176) == uint32(uintptr(mon.CObj()))))
	}

	// --- 5. nox_xxx_collideBoom_4E9770 ---
	{
		cmemmap(0x5D4594, 1567964, 24).restored(t)
		*memmap.PtrUint32(0x5D4594, 1567964) = 0

		proj := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		projBuf := unsafe.Slice((*byte)(proj.CObj()), 768)
		putF32(projBuf, 56, 500.0)
		putF32(projBuf, 60, 500.0)
		putF32(projBuf, 80, 12.0)
		putF32(projBuf, 84, 4.0)

		tgt := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		tgtBuf := unsafe.Slice((*byte)(tgt.CObj()), 768)
		putU32(tgtBuf, 8, uint32(object.ClassMonster))
		putF32(tgtBuf, 56, 510.0)
		putF32(tgtBuf, 60, 500.0)
		putU32(tgtBuf, 716, g341DmgCbPtr())

		g341ResetDmg()
		g341CollideBoom(proj.CObj(), tgt.CObj(), nil)
		rec32("boom", uint32(g341DmgCalls()), uint32(g341DmgLast()), uint32(g341DmgType()),
			memmap.Uint32(0x5D4594, 1567968), memmap.Uint32(0x5D4594, 1567972))
	}

	// --- 6. nox_xxx_fireballCollide_4E9AC0 ---
	{
		fb := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		fbBuf := unsafe.Slice((*byte)(fb.CObj()), 768)
		cdBuf, freeCD := alloc.Make([]byte{}, 16)
		defer freeCD()
		cdBuf[0] = 40
		putU32(fbBuf, 700, uint32(uintptr(unsafe.Pointer(&cdBuf[0]))))
		putF32(fbBuf, 56, 500.0)
		putF32(fbBuf, 60, 500.0)

		tgt := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		tgtBuf := unsafe.Slice((*byte)(tgt.CObj()), 768)
		putU32(tgtBuf, 8, uint32(object.ClassMonster))
		putU32(tgtBuf, 716, g341DmgCbPtr())

		g341ResetDmg()
		g341FireballCollide(fb.CObj(), tgt.CObj())
		rec32("fb", uint32(g341DmgCalls()), uint32(g341DmgLast()), uint32(g341DmgType()))
	}

	// --- 7. nox_xxx_collideChest_4E9C40 ---
	{
		chest := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		chestBuf := unsafe.Slice((*byte)(chest.CObj()), 768)
		putU32(chestBuf, 181*4, g341ChestCbPtr())

		plr := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(plrBuf, 8, uint32(object.ClassPlayer))

		g341ResetChest()
		g341CollideChest(chest.CObj(), plr.CObj())
		rec32("chest", uint32(g341ChestCalls()))
	}

	// --- 8. nox_xxx_collideSulphurShot_4E9E50 ---
	{
		shot := s.Objs.NewObject(s.Types.ByID("TestObj341"))
		shotBuf := unsafe.Slice((*byte)(shot.CObj()), 768)
		putF32(shotBuf, 56, 500.0)
		putF32(shotBuf, 60, 500.0)
		g341CollideSulphurShot(shot.CObj(), nil, nil)
		rec32("sulphur", 1)
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "0947945fad90c891de970ced763f1dc5de06332f"
	if got != want {
		t.Fatalf("341 hash mismatch: got %s, want %s", got, want)
	}
}
