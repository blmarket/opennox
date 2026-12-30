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
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer345 struct {
	testServer
	h hash.Hash
}

func (s *testServer345) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles345(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer345{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.SetTickRate(30)
	s.SetFrame(400)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()
	s.Rand.Logic.Reset(101)
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	xpArr := balance.Array{0, 100, 300, 600, 1000, 1500, 2100, 2800, 3600, 4500, 5500}
	gd.Global["XPTable"] = xpArr
	gd.Global[strings.ToLower("XPTable")] = xpArr

	// Seed player base and warrior stats so no division by zero occurs
	bs := s.Players.BaseStats()
	oldBS := *bs
	*bs = server.ClassStats{Health: 75, Mana: 50, Strength: 50, Speed: 80}
	defer func() { *bs = oldBS }()
	cs0 := s.Players.ClassStats(player.Warrior)
	oldCS0 := *cs0
	*cs0 = server.ClassStats{Health: 150, Mana: 60, Strength: 120, Speed: 100}
	defer func() { *cs0 = oldCS0 }()

	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestObj345"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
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

	// --- 1. nox_xxx_chest_4EDF00 ---
	{
		chest := s.Objs.NewObject(s.Types.ByID("TestObj345"))
		chestBuf := unsafe.Slice((*byte)(chest.CObj()), 768)
		putF32(chestBuf, 56, 500.0)
		putF32(chestBuf, 60, 500.0)
		putU32(chestBuf, 12, 0x100) // NW facing

		it1 := s.Objs.NewObject(s.Types.ByID("TestObj345"))
		it1Buf := unsafe.Slice((*byte)(it1.CObj()), 768)
		putU32(chestBuf, 504, uint32(uintptr(it1.CObj())))
		putU32(it1Buf, 492, uint32(uintptr(chest.CObj())))

		plr := s.Objs.NewObject(s.Types.ByID("TestObj345"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		putF32(plrBuf, 56, 480.0)
		putF32(plrBuf, 60, 480.0)

		g345Chest(chest.CObj(), plr)
		dropped := uint32(0)
		if getU32(it1Buf, 492) == 0 {
			dropped = 1
		}
		rec32("chest", dropped, getU32(it1Buf, 16))
	}

	// --- 2. nox_xxx_unitDamageClear_4EE5E0 ---
	{
		u := s.Objs.NewObject(s.Types.ByID("TestObj345"))
		uBuf := unsafe.Slice((*byte)(u.CObj()), 768)
		hpBuf, freeHP := alloc.Make([]byte{}, 24)
		defer freeHP()
		putU16(hpBuf, 0, 50)
		putU16(hpBuf, 4, 100)
		putU32(uBuf, 556, uint32(uintptr(unsafe.Pointer(&hpBuf[0]))))

		g345UnitDamageClear((*nox_object_t)(u.CObj()), 20)
		hp1 := getU16(hpBuf, 0)
		// Lethal damage -> sets flag 0x8000 and calls DelayedDelete
		g345UnitDamageClear((*nox_object_t)(u.CObj()), 40)
		rec32("dmgClr", uint32(hp1), uint32(getU16(hpBuf, 0)), getU32(uBuf, 16))
	}

	// --- 3. nox_xxx_activatePoison_4EE7E0 ---
	{
		u := s.Objs.NewObject(s.Types.ByID("TestObj345"))
		uBuf := unsafe.Slice((*byte)(u.CObj()), 768)
		hpBuf, freeHP := alloc.Make([]byte{}, 24)
		defer freeHP()
		putU32(uBuf, 556, uint32(uintptr(unsafe.Pointer(&hpBuf[0]))))
		rP1 := g345ActivatePoison(u.CObj(), 5, 20)
		rP2 := g345ActivatePoison(u.CObj(), 30, 20) // clamped to max 20
		rec32("poison", uint32(rP1), uint32(rP2), uint32(uBuf[540]), getU32(hpBuf, 16))
	}

	// --- 4. Mana Add/Sub/Refresh, AbilGiveAll, PlrReadVals, Sub4EF140, Sub4EF410 ---
	{
		cmemmap(0x581450, 10216, 8).restored(t)
		*memmap.PtrFloat64(0x581450, 10216) = 1.0

		plr := s.Objs.NewObject(s.Types.ByID("TestObj345"))
		plrBuf := unsafe.Slice((*byte)(plr.CObj()), 768)
		plrUD, freePlrUD := alloc.Make([]byte{}, 512)
		defer freePlrUD()
		plBuf, freePl := alloc.Make([]byte{}, 4700)
		defer freePl()
		hpBuf, freeHP := alloc.Make([]byte{}, 24)
		defer freeHP()

		putU32(plrBuf, 8, uint32(object.ClassPlayer))
		putU32(plrBuf, 556, uint32(uintptr(unsafe.Pointer(&hpBuf[0]))))
		putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&plrUD[0]))))
		putU32(plrUD, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
		putU16(plrUD, 4, 20)  // curMana
		putU16(plrUD, 8, 100) // maxMana

		rAdd := g345PlayerManaAdd((*nox_object_t)(plr.CObj()), 30)
		m1 := getU16(plrUD, 4)
		g345PlayerManaSub(plr.CObj(), 15)
		m2 := getU16(plrUD, 4)
		g345PlayerManaRefresh(plr.CObj())
		m3 := getU16(plrUD, 4)
		rec32("mana", uint32(rAdd), uint32(m1), uint32(m2), uint32(m3))

		// PlrReadVals (level 5) & Sub4EF140 & Sub4EF410
		plBuf[2251] = 0 // warrior
		plBuf[3684] = 5
		putF32(plrBuf, 28, 700.0) // XP -> level 3
		g345PlrReadVals((*nox_object_t)(plr.CObj()), 0)
		rec32("readVals", uint32(getU16(hpBuf, 4)), uint32(getU16(plrUD, 8)), getU32(plBuf, 2239), getU32(plrBuf, 120))

		g345Sub4EF140(plr.CObj())
		rec32("4EF140", uint32(plBuf[3684]), uint32(getU16(hpBuf, 4)))

		g345Sub4EF410(plr.CObj(), 7)
		rec32("4EF410", uint32(plBuf[3684]), getU32(plrBuf, 28), uint32(getU16(hpBuf, 4)))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "3f179734cb0e1a0b4ceae41bdc1cb02775a725af"
	if got != want {
		t.Fatalf("345 hash mismatch: got %s, want %s", got, want)
	}
}
