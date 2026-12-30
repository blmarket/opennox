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
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer340 struct {
	testServer
	h hash.Hash
}

func (s *testServer340) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles340(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer340{testServer: testServer{s: s}, h: h}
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
	s.Rand.Logic.Reset(42)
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
		{"QuestExitTimerStart", 60.0},
		{"BerserkerDamage", 25.0},
		{"BerserkerStunDuration", 30.0},
		{"BerserkerPainRatio", 0.2},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}

	s.Types.Free()
	for _, name := range []string{"TestObj340", "Glyph", "Barrel", "Crate", "Gold"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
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

	// --- 1. nox_xxx_netImportant_4E5770 (empty list path) ---
	{
		cmemmap(0x5D4594, 1565124, 32*12).restored(t)
		oldList := g340SwapImportantList(0)
		defer g340SwapImportantList(oldList)
		*memmap.PtrUint8(0x5D4594, 1565125+12*1) = 1
		g340NetImportant(1, 0)
		rec32("netImp", 1)
	}

	// --- 2. nox_xxx_playerRemoveSpawnedStuff_4E5AD0, sub_4E5F40, sub_4E5FC0 ---
	{
		cmemmap(0x5D4594, 1565600, 4).restored(t)
		*memmap.PtrUint32(0x5D4594, 1565600) = 0

		plr := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		plBuf, freePl := alloc.Make([]byte{}, 4800)
		defer freePl()
		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))

		child := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		childBuf := unsafe.Slice((*byte)(child.CObj()), 768)
		putU32(childBuf, 8, 1) // bit 1 -> triggers DelayedDelete
		putU32(plrBuf, 516, uint32(uintptr(child.CObj())))
		putU32(childBuf, 512, 0)

		// Wizard class (1) -> calls sub_4E5F40
		plBuf[2251] = 1
		g340PlayerRemoveSpawnedStuff((*nox_object_t)(plr.CObj()))
		// Conjurer class (2) -> calls sub_4E5FC0
		plBuf[2251] = 2
		g340PlayerRemoveSpawnedStuff((*nox_object_t)(plr.CObj()))
		rec32("rmSpawn", memmap.Uint32(0x5D4594, 1565600))
	}

	// --- 3. nox_xxx_playerLeaveObserver_0_4E6AA0 ---
	{
		g340PlayerLeaveObserver(nil)
		pl := s.Players.NewRaw(1)
		u := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		uBuf := unsafe.Slice((*byte)(u.CObj()), 768)
		uUD, freeUUD := alloc.Make([]byte{}, 512)
		defer freeUUD()
		pl.PlayerUnit = u
		putU32(uBuf, 8, uint32(object.ClassPlayer))
		putU32(uBuf, 16, 0x40) // observer flag bit 0x40
		putU32(uBuf, 748, uint32(uintptr(unsafe.Pointer(&uUD[0]))))
		putU32(uUD, 276, uint32(uintptr(pl.C())))
		g340PlayerLeaveObserver((*nox_playerInfo)(pl.C()))
		rec32("leaveObs", getU32(uBuf, 16))
	}

	// --- 4. nox_xxx_spawnSomeBarrel_4E7470 ---
	{
		cmemmap(0x587000, 203080, 24).restored(t)
		goldName, freeGold := alloc.CString("Gold")
		defer freeGold()
		*memmap.PtrUint32(0x587000, 203080) = uint32(uintptr(unsafe.Pointer(goldName)))
		*memmap.PtrUint32(0x587000, 203084) = 1
		*memmap.PtrUint32(0x587000, 203088) = 100
		*memmap.PtrUint32(0x587000, 203092) = 0

		brl := s.Objs.NewObject(s.Types.ByID("Barrel"))
		posBuf, freePos := alloc.Make([]byte{}, 8)
		defer freePos()
		putF32(posBuf, 0, 500.0)
		putF32(posBuf, 4, 500.0)
		g340SpawnSomeBarrel((*nox_object_t)(brl.CObj()), (*float2)(unsafe.Pointer(&posBuf[0])))
		rec32("barrel", 1)
	}

	// --- 5. nox_xxx_collidePlayer_4E8460 ---
	{
		p1 := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		p1Buf := unsafe.Slice((*byte)(p1.CObj()), 768)
		p2 := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		p2Buf := unsafe.Slice((*byte)(p2.CObj()), 768)
		ud1, freeUD1 := alloc.Make([]byte{}, 512)
		defer freeUD1()
		ud2, freeUD2 := alloc.Make([]byte{}, 512)
		defer freeUD2()
		pl1, freePl1 := alloc.Make([]byte{}, 4700)
		defer freePl1()
		pl2, freePl2 := alloc.Make([]byte{}, 4700)
		defer freePl2()
		putU32(p1Buf, 8, uint32(object.ClassPlayer))
		putU32(p2Buf, 8, uint32(object.ClassPlayer))
		putU32(p1Buf, 748, uint32(uintptr(unsafe.Pointer(&ud1[0]))))
		putU32(p2Buf, 748, uint32(uintptr(unsafe.Pointer(&ud2[0]))))
		putU32(ud1, 276, uint32(uintptr(unsafe.Pointer(&pl1[0]))))
		putU32(ud2, 276, uint32(uintptr(unsafe.Pointer(&pl2[0]))))
		// Not berserking, p1 has buff 16 (crown/flag) with timer < 14*30 -> transfers to p2
		putU32(p1Buf, 340, 1<<16)
		putU16(p1Buf, 344+2*16, 100)
		p1Buf[408+16] = 2
		g340CollidePlayer(p1.CObj(), p2.CObj())
		rec32("collPlr", getU32(p1Buf, 340), getU32(p2Buf, 340))
	}

	// --- 6. nox_xxx_collideDoor_4E8AC0 ---
	{
		door := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		doorBuf := unsafe.Slice((*byte)(door.CObj()), 768)
		doorUD, freeDoorUD := alloc.Make([]byte{}, 64)
		defer freeDoorUD()
		putU32(doorBuf, 748, uint32(uintptr(unsafe.Pointer(&doorUD[0]))))
		putU32(doorUD, 4, 8)
		putU32(doorUD, 12, 8)
		putU32(doorUD, 16, 10)
		putU32(doorUD, 20, 10)

		plr := s.Objs.NewObject(s.Types.ByID("TestObj340"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		putU32(plrBuf, 8, uint32(object.ClassPlayer))

		// Unlocked door (doorUD[1] == 0) -> no-op
		doorUD[1] = 0
		g340CollideDoor(door.CObj(), plr.CObj())
		// Locked door with expired magic lock (a2+136 <= frame) -> clears a2+508
		putU32(doorBuf, 508, uint32(uintptr(plr.CObj())))
		putU32(doorBuf, 136, 100)
		g340CollideDoor(door.CObj(), plr.CObj())
		rec32("collDoor", getU32(doorBuf, 508), uint32(doorUD[1]))
	}

	// --- 7. sub_4E8E60 ---
	{
		r := g340Sub4E8E60()
		rec32("4E8E60", uint32(r))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "4bde2f2c09575b3d11bf69f86288b22eb1589325"
	if got != want {
		t.Fatalf("340 hash mismatch: got %s, want %s", got, want)
	}
}
