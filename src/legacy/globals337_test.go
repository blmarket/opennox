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
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer337 struct {
	testServer
	h hash.Hash
}

func (s *testServer337) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer337) Nox_xxx_spellAccept4FD400(spellID spell.ID, a2, obj3, obj4 *server.Object, sa *server.SpellAcceptArg, lvl int) bool {
	s.h.Write([]byte("spellAccept"))
	s.h.Write([]byte{byte(spellID), byte(lvl)})
	return true
}

func TestSmallLegacyFiles337(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer337{testServer: testServer{s: s}, h: h}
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
	s.Rand.Logic.Reset(337)

	oldUnitTT := Nox_xxx_unitIsUnitTT_4E7C80
	Nox_xxx_unitIsUnitTT_4E7C80 = func(a1 *server.Object, a2 int) int { return 0 }
	defer func() { Nox_xxx_unitIsUnitTT_4E7C80 = oldUnitTT }()

	oldCastByUser := Nox_xxx_castSpellByUser_4FDD20
	Nox_xxx_castSpellByUser_4FDD20 = func(a1 int, a2 *server.Object, a3 unsafe.Pointer) int {
		h.Write([]byte("castByUser"))
		h.Write([]byte{byte(a1)})
		return 1
	}
	defer func() { Nox_xxx_castSpellByUser_4FDD20 = oldCastByUser }()

	s.Types.Free()
	spd := 12
	for _, name := range []string{"SmallFireball", "ForceWand", "Pixie", "CorpsePart337"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name, Speed: &spd}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	pixUD, freePixUD := alloc.Make([]byte{}, 64)
	defer freePixUD()
	pixType := s.Types.ByID("Pixie")
	pixType.UpdateDataSize = 32
	pixType.UpdateData = unsafe.Pointer(&pixUD[0])

	for _, off := range []uintptr{2488732, 2488736, 2489140} {
		old := memmap.Uint32(0x5D4594, off)
		*memmap.PtrUint32(0x5D4594, off) = 0
		offCopy := off
		defer func() { *memmap.PtrUint32(0x5D4594, offCopy) = old }()
	}

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	gd.Global["InversionRange"] = balance.Float(200.0)
	gd.Global[strings.ToLower("InversionRange")] = balance.Float(200.0)
	pixArr := balance.Array{1, 2, 3, 4, 5}
	gd.Global["PixieCount"] = pixArr
	gd.Global[strings.ToLower("PixieCount")] = pixArr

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

	plrObj := s.Objs.NewObject(s.Types.ByID("SmallFireball"))
	plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
	monObj := s.Objs.NewObject(s.Types.ByID("SmallFireball"))
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	wandObj := s.Objs.NewObject(s.Types.ByID("ForceWand"))
	wandBuf := unsafe.Slice((*byte)(wandObj.CObj()), 768)

	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plBuf, freePl := alloc.Make([]byte{}, 2560)
	defer freePl()
	monUD, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()
	binBuf, freeBin := alloc.Make([]byte{}, 512)
	defer freeBin()
	useData, freeUseData := alloc.Make([]byte{}, 256)
	defer freeUseData()
	modifArr, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()

	plrPtr := plrObj.CObj()
	monPtr := monObj.CObj()
	wandPtr := wandObj.CObj()

	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putF32(plrBuf, 56, 500.0)
	putF32(plrBuf, 60, 500.0)
	putU16(plrBuf, 124, 4) // near 0 so dir-8 wraps!
	putF32(plrBuf, 176, 12.0)
	putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
	putU32(udBuf, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
	plBuf[2064] = 1
	putU32(plBuf, 2284, 550)
	putU32(plBuf, 2288, 520)

	putU32(wandBuf, 692, uint32(uintptr(unsafe.Pointer(&modifArr[0]))))
	putU32(wandBuf, 736, uint32(uintptr(unsafe.Pointer(&useData[0]))))

	// --- 1. nox_xxx_useLesserFireballStaff_53F290 & nox_xxx_wandShot_53F480 ---
	{
		s.SetFrame(100)
		clear(useData)
		copy(useData[4:], "SmallFireball\x00")
		useData[96] = 1 // triple shot!
		putU32(useData, 100, 10)
		putU32(useData, 104, 80)
		useData[108] = 2 // cur charges
		useData[109] = 4 // max charges

		// Fires triple shot, decrements charges 2 -> 1
		r1 := g337UseLesserFireballStaff(plrPtr, wandPtr)
		rec32("lfs_fire", uint32(r1), uint32(useData[108]), getU32(useData, 112), getU32(useData, 104))
		// Cooldown -> 0
		r2 := g337UseLesserFireballStaff(plrPtr, wandPtr)
		rec32("lfs_cd", uint32(r2))
		// 0 charges -> 0 + sound 222
		useData[108] = 0
		r3 := g337UseLesserFireballStaff(plrPtr, wandPtr)
		rec32("lfs_empty", uint32(r3))
	}

	// --- 2. nox_xxx_useWandCastSpell_53F4F0 ---
	{
		s.SetFrame(200)
		clear(useData)
		useData[108] = 0
		useData[109] = 5
		rec32("wcs_empty", uint32(g337UseWandCastSpell(plrPtr, wandPtr)))
		useData[108] = 3
		putU32(useData, 100, 20)
		putU32(useData, 104, 195)
		rec32("wcs_cd", uint32(g337UseWandCastSpell(plrPtr, wandPtr)))
		putU32(useData, 104, 150)
		putU32(useData, 92, 0) // invalid spell -> accept returns 0
		rec32("wcs_cast", uint32(g337UseWandCastSpell(plrPtr, wandPtr)), getU32(useData, 96))
	}

	// --- 3. nox_xxx_useFireWand_53F670 ---
	{
		s.SetFrame(300)
		putU32(wandBuf, 136, 200)
		r := g337UseFireWand(plrPtr, (*server.Object)(wandPtr))
		rec32("fw", uint32(r), getU32(wandBuf, 136))
	}

	// --- 4. nox_xxx_respawnPlayerImpl_53FBC0 ---
	{
		*memmap.PtrUint32(0x5D4594, 2488736) = 1
		cid := uint32(s.Types.IndByID("CorpsePart337"))
		for i := 0; i < 88; i++ {
			*memmap.PtrUint32(0x5D4594, uintptr(2488740+4*i)) = cid
		}
		posBuf, freePos := alloc.Make([]byte{}, 8)
		defer freePos()
		putF32(posBuf, 0, 500.0)
		putF32(posBuf, 4, 500.0)
		r := g337RespawnPlayerImpl(unsafe.Pointer(&posBuf[0]), 0)
		rec32("respawn", boolU32(r != nil))
	}

	// --- 5. nox_xxx_castPixies_540440 ---
	{
		s.SetFrame(400)
		r := g337CastPixies(54, plrPtr, plrPtr, plrPtr, nil, 2) // PixieCount[1] = 2
		rec32("pixies", uint32(r))
	}

	// --- 6. nox_xxx_mobCastInversion_5408D0, nox_xxx_mobCast_541300, nox_xxx_mobActionCast_5413B0 ---
	{
		putU32(monBuf, 8, uint32(object.ClassMonster))
		putF32(monBuf, 56, 500.0)
		putF32(monBuf, 60, 500.0)
		putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
		putU32(monUD, 484, uint32(uintptr(unsafe.Pointer(&binBuf[0]))))
		putU32(binBuf, 216, 3)

		// mobCastInversion: missing flag 0x1000000 -> 0
		rec32("inv_noflag", uint32(g337MobCastInversion(monPtr)))
		// has flag, cannot cast -> 0
		putU32(monBuf, 16, 0x1000000)
		rec32("inv_nocast", uint32(g337MobCastInversion(monPtr)))

		// mobCast
		castArgs, freeCastArgs := alloc.Make([]byte{}, 16)
		defer freeCastArgs()
		putF32(castArgs, 4, 550.0)
		putF32(castArgs, 8, 500.0)
		g337MobCast(0, monPtr, unsafe.Pointer(&castArgs[0]))
		rec32("mobcast", uint32(getU16(monBuf, 126)))

		// mobActionCast: a2==1 at frame 3
		monUD[481] = 3
		monUD[482] = 0
		monUD[544] = 0
		putU32(monUD, 552+4, 0)
		putF32(monUD, 552+12, 560.0)
		putF32(monUD, 552+16, 510.0)
		r1 := g337MobActionCast((*nox_object_t)(monPtr), 1)
		// a2==2 -> early return
		r2 := g337MobActionCast((*nox_object_t)(monPtr), 2)
		// frame == 1 -> sound
		monUD[481] = 1
		r3 := g337MobActionCast((*nox_object_t)(monPtr), 0)
		rec32("mobactcast", uint32(uint8(r1)), uint32(uint8(r2)), uint32(uint8(r3)))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "19d50b713a655c3626bf0544308597a6a342c8ef"
	if got != want {
		t.Fatalf("337 hash mismatch: got %s, want %s", got, want)
	}
}

func TestMobCastInversionUnsignedFrameCmp(t *testing.T) {
	s := newTestServer(t)
	ts := &testServer{s: s}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestMon337"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }

	monObj := s.Objs.NewObject(s.Types.ByID("TestMon337"))
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	monUD, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()

	putU32(monBuf, 8, uint32(object.ClassMonster))
	putU32(monBuf, 16, 0x1000000) // required flag
	putF32(monBuf, 56, 500.0)
	putF32(monBuf, 60, 500.0)
	putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
	putU32(monUD, 1440, 0x20) // monsterCanCast = 1

	oldSentinel := memmap.Uint32(0x5D4594, 2489156)
	defer func() { *memmap.PtrUint32(0x5D4594, 2489156) = oldSentinel }()

	// Bit 31 set: unsigned 0xFFFFFFFF > 100, whereas signed int32(-1) < 100.
	// Must return 0 before zeroing memmap(0x5D4594, 2489156).
	s.SetFrame(100)
	putU32(monUD, 1452, 0xFFFFFFFF)
	*memmap.PtrUint32(0x5D4594, 2489156) = 0x12345678

	if got := g337MobCastInversion(monObj.CObj()); got != 0 {
		t.Fatalf("expected 0 during cooldown, got %d", got)
	}
	if got := memmap.Uint32(0x5D4594, 2489156); got != 0x12345678 {
		t.Fatalf("expected early return before missile search (sentinel 0x12345678), got %#x", got)
	}
}
