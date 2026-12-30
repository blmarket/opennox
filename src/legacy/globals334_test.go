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

type testServer334 struct {
	testServer
	h hash.Hash
}

func (s *testServer334) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles334(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer334{testServer: testServer{s: s}, h: h}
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
	s.Rand.Logic.Reset(123)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	oldSub4E71F0 := Sub_4E71F0
	Sub_4E71F0 = func(obj *server.Object) {
		h.Write([]byte("sub4E71F0"))
	}
	defer func() { Sub_4E71F0 = oldSub4E71F0 }()

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()

	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestObj334"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"TargetedSpellLifetime", 100.0},
		{"UnTargetedSpellLifetime", 60.0},
		{"OblivionStaffRechargeRate", 7.0},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}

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

	obj1 := s.Objs.NewObject(s.Types.ByID("TestObj334"))
	b1 := unsafe.Slice((*byte)(obj1.CObj()), 768)
	obj2 := s.Objs.NewObject(s.Types.ByID("TestObj334"))
	b2 := unsafe.Slice((*byte)(obj2.CObj()), 768)
	ud1, freeUD1 := alloc.Make([]byte{}, 256)
	defer freeUD1()
	p1 := obj1.CObj()
	p2 := obj2.CObj()

	// --- 1. nox_xxx_updateProjTrail_53AEC0 ---
	{
		putU16(b1, 124, 0)
		putF32(b1, 56, 520.0)
		putF32(b1, 60, 520.0)
		putF32(b1, 72, 500.0)
		putF32(b1, 76, 500.0)
		putF32(b1, 88, 1.0)
		putF32(b1, 92, 2.0)
		putF32(b1, 544, 16.0)
		g334UpdateProjTrail(p1)
		rec32("trail", getU32(b1, 88), getU32(b1, 92))
	}

	// --- 2. nox_xxx_spellFlyUpdate_53B940 ---
	{
		s.SetFrame(100)
		clear(ud1)
		putU32(b1, 128, 90)
		putU32(b1, 136, 95)
		putF32(b1, 56, 500.0)
		putF32(b1, 60, 500.0)
		putF32(b1, 80, 10.0)
		putF32(b1, 84, 0.0)
		putF32(b1, 544, 12.0)
		putU32(b1, 748, uint32(uintptr(unsafe.Pointer(&ud1[0]))))

		// Untargeted, alive -> follows velocity
		g334SpellFlyUpdate(p1)
		rec32("fly_untgt", getU32(b1, 88), getU32(b1, 92), getU32(b1, 112))

		// Targeted -> steers toward obj2
		putF32(b2, 56, 560.0)
		putF32(b2, 60, 500.0)
		putU32(b2, 16, 0)
		putU32(ud1, 4, uint32(uintptr(p2)))
		g334SpellFlyUpdate(p1)
		rec32("fly_tgt", getU32(b1, 88), getU32(b1, 92))

		// Target dead -> clears target
		putU32(b2, 16, 0x20)
		g334SpellFlyUpdate(p1)
		rec32("fly_tgtdead", getU32(ud1, 4))

		// Expired -> calls sub_4E71F0
		s.SetFrame(300)
		g334SpellFlyUpdate(p1)
		rec32("fly_exp", 1)
	}

	// --- 3. nox_xxx_updateAntiSpellProj_53BB00 ---
	{
		s.SetFrame(100)
		clear(ud1)
		putU32(b1, 128, 95)
		putU32(b1, 136, 80)
		putF32(b1, 56, 500.0)
		putF32(b1, 60, 500.0)
		putF32(b1, 80, 8.0)
		putF32(b1, 84, 6.0)
		putF32(b1, 544, 10.0)
		putU32(b1, 748, uint32(uintptr(unsafe.Pointer(&ud1[0]))))

		// Untargeted, searches missiles
		g334UpdateAntiSpellProj(p1)
		rec32("anti_untgt", getU32(b1, 88), getU32(b1, 92), getU32(b1, 136))

		// Targeted close (< 10.0) -> deletes both!
		putF32(b2, 56, 504.0)
		putF32(b2, 60, 500.0)
		putU32(b2, 16, 0)
		putU32(ud1, 4, uint32(uintptr(p2)))
		g334UpdateAntiSpellProj(p1)
		rec32("anti_hit", getU32(b1, 88), getU32(b1, 92))

		// Expired -> deletes
		s.SetFrame(400)
		g334UpdateAntiSpellProj(p1)
		rec32("anti_exp", 1)
	}

	// --- 4. sub_53C240 ---
	{
		// Push obj1 along all 8 directions from obj2
		putF32(b2, 56, 500.0)
		putF32(b2, 60, 500.0)
		putU32(b1, 8, uint32(object.ClassMonster))
		putU32(b1, 16, 0)
		putF32(b1, 120, 10.0) // mass
		for dir := uint16(0); dir < 256; dir += 32 {
			putU16(b2, 124, dir)
			putF32(b1, 56, 550.0)
			putF32(b1, 60, 500.0)
			putF32(b1, 88, 0.0)
			putF32(b1, 92, 0.0)
			g334Sub53C240(p1, p2)
			rec32(fmt.Sprintf("53C240_%d", dir), getU32(b1, 88), getU32(b1, 92))
		}
	}

	// --- 5. nox_xxx_getRechargeRate_53C940 ---
	{
		rec32("rr_nil", uint32(g334GetRechargeRate(nil)))

		// Oblivion staff (class & 0x1000, sub & 0x4000000)
		putU32(b1, 8, 0x1000)
		putU32(b1, 12, 0x4000000)
		rec32("rr_ob", uint32(g334GetRechargeRate((*server.Object)(p1))))

		// Modifier table with nullsub_36 at slot 2
		modArr, freeModArr := alloc.Make([]byte{}, 32)
		defer freeModArr()
		modEnt, freeModEnt := alloc.Make([]byte{}, 64)
		defer freeModEnt()
		putU32(modEnt, 40, g334Nullsub36Ptr())
		putU32(modEnt, 48, 4)
		putU32(modArr, 8, uint32(uintptr(unsafe.Pointer(&modEnt[0]))))
		putU32(b1, 12, 0)
		putU32(b1, 692, uint32(uintptr(unsafe.Pointer(&modArr[0]))))
		rec32("rr_mod", uint32(g334GetRechargeRate((*server.Object)(p1))))

		// No matching modifier -> 0
		putU32(modArr, 8, 0)
		rec32("rr_none", uint32(g334GetRechargeRate((*server.Object)(p1))))
	}

	// --- 6. nox_xxx_updateObelisk_53C580 ---
	{
		obObj := s.Objs.NewObject(s.Types.ByID("TestObj334"))
		obBuf := unsafe.Slice((*byte)(obObj.CObj()), 768)
		obUD, freeObUD := alloc.Make([]byte{}, 16)
		defer freeObUD()
		putF32(obBuf, 56, 500.0)
		putF32(obBuf, 60, 500.0)
		putU32(obBuf, 748, uint32(uintptr(unsafe.Pointer(&obUD[0]))))

		// No players -> regenerates obelisk mana on frame % 15 == 0
		putU32(obUD, 0, 16)
		s.SetFrame(30)
		r := g334UpdateObelisk(obObj.CObj())
		rec32("ob_regen", uint32(r), getU32(obUD, 0))

		// Add a nearby player needing mana + staff charges
		pl := s.Players.NewRaw(1)
		plrObj := s.Objs.NewObject(s.Types.ByID("TestObj334"))
		plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		pl.PlayerUnit = plrObj
		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putF32(plrBuf, 56, 510.0)
		putF32(plrBuf, 60, 500.0)
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(pl.C())))
		putU16(plrUD, 4, 10)  // curMana
		putU16(plrUD, 8, 100) // maxMana

		noxflags.UnsetGame(noxflags.GameFlag(4096 | 0x2000))
		putU32(obUD, 0, 24)
		s.SetFrame(45)
		r = g334UpdateObelisk(obObj.CObj())
		rec32("ob_plr", uint32(r), getU32(obUD, 0), uint32(getU16(plrUD, 4)))

		// Quest mode (4096)
		noxflags.SetGame(noxflags.GameFlag(4096))
		s.SetFrame(60)
		r = g334UpdateObelisk(obObj.CObj())
		rec32("ob_quest", uint32(r), uint32(getU16(plrUD, 4)))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "b0f1d57e7b91a38677a6ad66153b49b5827e2997"
	if got != want {
		t.Fatalf("334 hash mismatch: got %s, want %s", got, want)
	}
}

func TestSub53C240FlagBitChecks(t *testing.T) {
	s := newTestServer(t)
	ts := &testServer{s: s}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestObj334Flags"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }

	obj1 := s.Objs.NewObject(s.Types.ByID("TestObj334Flags"))
	b1 := unsafe.Slice((*byte)(obj1.CObj()), 768)
	obj2 := s.Objs.NewObject(s.Types.ByID("TestObj334Flags"))
	b2 := unsafe.Slice((*byte)(obj2.CObj()), 768)

	putF32(b2, 56, 500.0)
	putF32(b2, 60, 500.0)
	putU16(b2, 124, 0) // +X
	putF32(b1, 56, 550.0)
	putF32(b1, 60, 500.0)
	putF32(b1, 120, 10.0) // mass

	// Seed dir=0 (+X) in both the int direction table (192088) and float unit vector table (194136).
	cmemmap(0x587000, 192088, 8).restored(t)
	cmemmap(0x587000, 194136, 8).restored(t)
	*memmap.PtrInt32(0x587000, 192088) = 0x7FFF
	*memmap.PtrInt32(0x587000, 192092) = 0
	*memmap.PtrFloat32(0x587000, 194136) = 1.0
	*memmap.PtrFloat32(0x587000, 194140) = 0.0

	// Baseline: alive, mobile monster gets pushed along +X.
	putU32(b1, 8, uint32(object.ClassMonster))
	putU32(b1, 16, 0)
	putF32(b1, 88, 0)
	putF32(b1, 92, 0)
	g334Sub53C240(obj1.CObj(), obj2.CObj())
	if getU32(b1, 88) == 0 {
		t.Fatalf("expected baseline mobile object to receive push force")
	}

	// obj_flags = 0x20 (OBJ_FLAG_DESTROYED): must be skipped via raw bit test.
	putU32(b1, 8, uint32(object.ClassMonster))
	putU32(b1, 16, 0x20)
	putF32(b1, 88, 0)
	putF32(b1, 92, 0)
	g334Sub53C240(obj1.CObj(), obj2.CObj())
	if getU32(b1, 88) != 0 || getU32(b1, 92) != 0 {
		t.Fatalf("destroyed object should be skipped, got force (%#x, %#x)", getU32(b1, 88), getU32(b1, 92))
	}

	// obj_class = 0x400000 (OBJ_CLASS_IMMOBILE): must be skipped via raw bit test.
	putU32(b1, 8, 0x400000)
	putU32(b1, 16, 0)
	putF32(b1, 88, 0)
	putF32(b1, 92, 0)
	g334Sub53C240(obj1.CObj(), obj2.CObj())
	if getU32(b1, 88) != 0 || getU32(b1, 92) != 0 {
		t.Fatalf("immobile object should be skipped, got force (%#x, %#x)", getU32(b1, 88), getU32(b1, 92))
	}
}
