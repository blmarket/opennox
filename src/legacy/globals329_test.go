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
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer329 struct {
	testServer
	h hash.Hash
}

func (s *testServer329) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer329) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func (s *testServer329) Nox_xxx_mapDamageUnitsAround(pos types.Pointf, r1, r2 float32, dmg int, dtyp object.DamageType, who *server.Object, skip server.Obj, damageWalls bool) {
	var tmp [24]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pos.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pos.Y))
	binary.LittleEndian.PutUint32(tmp[8:12], math.Float32bits(r1))
	binary.LittleEndian.PutUint32(tmp[12:16], math.Float32bits(r2))
	binary.LittleEndian.PutUint32(tmp[16:20], uint32(dmg))
	binary.LittleEndian.PutUint32(tmp[20:24], uint32(dtyp))
	s.h.Write([]byte("dmgAround"))
	s.h.Write(tmp[:])
}

func TestSmallLegacyFiles329(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer329{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.Init(128)
	defer s.Objs.FreeObjects()

	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		h.Write([]byte("setState"))
		h.Write([]byte{byte(st)})
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	oldWallsDmg := Nox_xxx_gameSetWallsDamage_4E25A0
	Nox_xxx_gameSetWallsDamage_4E25A0 = func(v int) {
		h.Write([]byte("wallsDmg"))
		h.Write([]byte{byte(v)})
	}
	defer func() { Nox_xxx_gameSetWallsDamage_4E25A0 = oldWallsDmg }()
	oldGetDoWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return true }
	defer func() { GetDoDamageWalls = oldGetDoWalls }()

	s.Types.Free()
	for _, name := range []string{"ManaBombCharge", "UndeadKiller", "Hecubah", "HecubahWithOrb", "Moonglow"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	ukColBuf, freeUKCol := alloc.Make([]byte{}, 16)
	defer freeUKCol()
	ukType := s.Types.ByID("UndeadKiller")
	ukType.CollideDataSize = 8
	ukType.CollideData = unsafe.Pointer(&ukColBuf[0])

	// Reset cached type IDs in memmap
	for _, off := range []uintptr{2487920, 2487924, 2487936, 2487940} {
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
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"ManaBombGlyphDuration", 30.0},
		{"ManaBombInRadius", 100.0},
		{"ManaBombOutRadius", 250.0},
		{"ManaBombShakeMag", 15.0},
		{"PlasmaDamageHecubah", 12.0},
		{"PlasmaDamage", 5.0},
		{"PlasmaSearchTime", 6.0},
		{"MoonglowEnchantmentDuration", 120.0},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}
	for _, kv := range []struct {
		k string
		v balance.Array
	}{
		{"ManaBombInitPower", balance.Array{10, 20, 30, 40, 50}},
		{"ManaBombDeltaPower", balance.Array{1, 2, 3, 4, 5}},
		{"TurnUndeadKillPoints", balance.Array{50, 100, 150, 200, 250}},
	} {
		gd.Global[kv.k] = kv.v
		gd.Global[strings.ToLower(kv.k)] = kv.v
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

	spBuf, freeSp := alloc.Make([]byte{}, 256)
	defer freeSp()
	plrObj := s.Objs.NewObject(s.Types.ByID("Moonglow"))
	monObj := s.Objs.NewObject(s.Types.ByID("Hecubah"))
	plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	monUDBuf, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()
	plBuf, freePl := alloc.Make([]byte{}, 4096)
	defer freePl()
	weapBuf, freeWeap := alloc.Make([]byte{}, 1024)
	defer freeWeap()
	weapDataBuf, freeWeapData := alloc.Make([]byte{}, 256)
	defer freeWeapData()

	spPtr := unsafe.Pointer(&spBuf[0])
	plrPtr := plrObj.CObj()
	monPtr := monObj.CObj()
	udPtr := uint32(uintptr(unsafe.Pointer(&udBuf[0])))
	monUDPtr := uint32(uintptr(unsafe.Pointer(&monUDBuf[0])))
	plPtr := uint32(uintptr(unsafe.Pointer(&plBuf[0])))
	weapPtr := uint32(uintptr(unsafe.Pointer(&weapBuf[0])))
	weapDataPtr := uint32(uintptr(unsafe.Pointer(&weapDataBuf[0])))

	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putF32(plrBuf, 56, 500.0)
	putF32(plrBuf, 60, 500.0)
	putU32(plrBuf, 120, 777)
	putU32(plrBuf, 748, udPtr)
	putU32(udBuf, 276, plPtr)
	plBuf[2064] = 1
	putU16(udBuf, 136, 30)
	putU16(udBuf, 138, 30)
	putU16(udBuf, 140, 50)

	putU32(monBuf, 8, uint32(object.ClassMonster))
	putU16(monBuf, 4, 0) // non-Hecubah first, then Hecubah later
	putF32(monBuf, 56, 540.0)
	putF32(monBuf, 60, 500.0)
	putU32(monBuf, 716, g329DamageCbPtr())
	putU32(monBuf, 748, monUDPtr)
	s.Map.AddObjectToIndex((*server.Object)(monPtr))

	putU32(weapBuf, 736, weapDataPtr)

	// --- 1. nox_xxx_manaBomb_530F90 + nox_xxx_manaBombBoom_5310C0 + sub_531290 ---
	{
		s.SetFrame(100)
		// Player cast (not trap)
		clear(spBuf)
		putU32(spBuf, 8, 2) // level 2
		putU32(spBuf, 16, uint32(uintptr(plrPtr)))
		putF32(spBuf, 28, 500.0)
		putF32(spBuf, 32, 500.0)
		r := g329ManaBomb((*server.DurSpell)(spPtr))
		rec32("mb_plr", uint32(r), getU32(spBuf, 72), getU32(spBuf, 80), getU32(plrBuf, 120), boolU32(getU32(spBuf, 76) != 0))

		// Boom tick (not ready yet, mana >= 15)
		putU32(spBuf, 68, 130)
		r = g329ManaBombBoom((*server.DurSpell)(spPtr))
		rec32("mb_tick1", uint32(r), getU32(spBuf, 72), boolU32(getU32(spBuf, 76) != 0))

		// Boom tick with mana < 15 -> deletes charge obj
		putU16(udBuf, 138, 10)
		r = g329ManaBombBoom((*server.DurSpell)(spPtr))
		rec32("mb_tick2", uint32(r), getU32(spBuf, 76))

		// Boom trigger (mana == 0)
		putU16(udBuf, 138, 0)
		r = g329ManaBombBoom((*server.DurSpell)(spPtr))
		rec32("mb_boom_plr", uint32(r), getU32(spBuf, 84))

		// sub_531290 cleanup
		putU32(spBuf, 84, 0) // also test fx 163
		g329Sub531290(spPtr)
		rec32("mb_end", getU32(plrBuf, 120))

		// Trap cast & boom
		clear(spBuf)
		putU32(spBuf, 8, 3)
		putU32(spBuf, 20, 1) // trap
		putF32(spBuf, 28, 500.0)
		putF32(spBuf, 32, 500.0)
		r = g329ManaBomb((*server.DurSpell)(spPtr))
		rec32("mb_trap_init", uint32(r), getU32(spBuf, 68), getU32(spBuf, 72))
		s.SetFrame(125) // 130 - 125 < 10 -> deletes charge
		r = g329ManaBombBoom((*server.DurSpell)(spPtr))
		rec32("mb_trap_tick", uint32(r), getU32(spBuf, 76))
		s.SetFrame(129) // a1[17]-1 == 129 -> boom!
		r = g329ManaBombBoom((*server.DurSpell)(spPtr))
		rec32("mb_trap_boom", uint32(r), getU32(spBuf, 84))

		// Boom nil check
		clear(spBuf)
		rec32("mb_nil", uint32(g329ManaBombBoom((*server.DurSpell)(spPtr))))
	}

	// --- 2. nox_xxx_spellTurnUndeadCreate_531310 ---
	{
		clear(spBuf)
		putU32(spBuf, 8, 2)
		putU32(spBuf, 16, uint32(uintptr(plrPtr)))
		r := g329TurnUndeadCreate(spPtr)
		rec32("tu_plr", uint32(r), getU32(spBuf, 72))

		// trap path
		putU32(spBuf, 20, 1)
		putU32(spBuf, 24, uint32(uintptr(monPtr)))
		r = g329TurnUndeadCreate(spPtr)
		rec32("tu_trap", uint32(r))
	}

	// --- 3. sub_531490, sub_5314F0, sub_531560 ---
	{
		clear(spBuf)
		s.SetFrame(200)
		putU32(spBuf, 8, 2)
		rec32("531490_nil", uint32(g329Sub531490((*server.DurSpell)(spPtr))))
		putU32(spBuf, 48, uint32(uintptr(monPtr)))
		rec32("531490_mon", uint32(g329Sub531490((*server.DurSpell)(spPtr))))
		putU32(spBuf, 48, uint32(uintptr(plrPtr)))
		r := g329Sub531490((*server.DurSpell)(spPtr))
		rec32("531490_ok", uint32(r), getU32(spBuf, 68), getU32(plrBuf, 340))

		// sub_5314F0
		rec32("5314F0_ok", uint32(g329Sub5314F0(spPtr)))
		putU32(plrBuf, 340, 1<<8)
		rec32("5314F0_buff8", uint32(g329Sub5314F0(spPtr)))
		putU32(plrBuf, 340, 0)
		putU32(plrBuf, 16, 0x20)
		rec32("5314F0_dead", uint32(g329Sub5314F0(spPtr)))
		putU32(plrBuf, 16, 0)
		putU32(spBuf, 48, 0)
		rec32("5314F0_nil", uint32(g329Sub5314F0(spPtr)))

		// sub_531560
		putU32(spBuf, 48, uint32(uintptr(plrPtr)))
		g329Sub531560((*server.DurSpell)(spPtr))
		rec32("531560_ok", getU32(plrBuf, 340))
	}

	// --- 4. nox_xxx_plasmaSmth_531580, nox_xxx_plasmaShot_531600, sub_531920 ---
	{
		clear(spBuf)
		// non-player -> 0
		putU32(spBuf, 16, uint32(uintptr(monPtr)))
		rec32("ps_mon", uint32(g329PlasmaSmth(spPtr)))
		// player without wand -> 1
		putU32(spBuf, 16, uint32(uintptr(plrPtr)))
		putU32(udBuf, 104, 0)
		rec32("ps_noweap", uint32(g329PlasmaSmth(spPtr)))
		// player with plasma wand (sub & 0x4000000, useData[96] & 4)
		putU32(udBuf, 104, weapPtr)
		putU32(weapBuf, 12, 0x4000000)
		weapDataBuf[96] = 4
		r := g329PlasmaSmth(spPtr)
		rec32("ps_ok", uint32(r), boolU32(getU32(spBuf, 72) == weapPtr), uint32(spBuf[88]))

		// sub_531920 direct test
		*memmap.PtrFloat32(0x587000, 260404) = 200000.0
		g329SetPlasmaTgt(0)
		g329Sub531920(monPtr, plrPtr)
		rec32("531920_hit", boolU32(g329GetPlasmaTgt() == uint32(uintptr(monPtr))))

		// nox_xxx_plasmaShot_531600
		s.SetFrame(300) // 300 % 10 == 0 -> audio!
		weapDataBuf[108] = 3
		weapDataBuf[109] = 5
		g329ResetDmg()
		r = g329PlasmaShot(spPtr)
		c, sum, dt := g329DmgStats()
		rec32("pshot_1", uint32(r), uint32(c), uint32(sum), uint32(dt), uint32(weapDataBuf[108]), getU32(spBuf, 68))

		// Second shot against Hecubah type!
		putU16(monBuf, 4, uint16(s.Types.IndByID("Hecubah")))
		g329ResetDmg()
		r = g329PlasmaShot(spPtr)
		c, sum, dt = g329DmgStats()
		rec32("pshot_hec", uint32(r), uint32(c), uint32(sum), uint32(dt), uint32(weapDataBuf[108]))

		// Last charge -> returns 1
		r = g329PlasmaShot(spPtr)
		rec32("pshot_last", uint32(r), uint32(weapDataBuf[108]))

		// 0 charges -> returns 1
		r = g329PlasmaShot(spPtr)
		rec32("pshot_zero", uint32(r))

		// flag88 & 0x20 -> returns 1
		spBuf[88] = 0x20
		rec32("pshot_f88", uint32(g329PlasmaShot(spPtr)))
		spBuf[88] = 0

		// Target dead -> clears target, stops old ray if no new target
		putU32(monBuf, 16, 0x20)
		putU32(spBuf, 72, 0)
		r = g329PlasmaShot(spPtr)
		rec32("pshot_dead", uint32(r), getU32(spBuf, 36), getU32(spBuf, 48))
		putU32(monBuf, 16, 0)
	}

	// --- 5. nox_xxx_spellCreateMoonglow_531A00 + sub_531AF0 ---
	{
		clear(spBuf)
		putU32(spBuf, 8, 2)
		// nil -> 1
		rec32("mg_nil", uint32(g329CreateMoonglow((*server.DurSpell)(spPtr))))
		// monster -> applies buff 15, returns 1
		putU32(spBuf, 48, uint32(uintptr(monPtr)))
		rec32("mg_mon", uint32(g329CreateMoonglow((*server.DurSpell)(spPtr))), getU32(monBuf, 340))
		g329Sub531AF0((*server.DurSpell)(spPtr))
		rec32("mg_mon_off", getU32(monBuf, 340))

		// player without flag 0x10 at pl+3680 -> 2944, 2944
		putU32(spBuf, 48, uint32(uintptr(plrPtr)))
		plBuf[3680] = 0
		r := g329CreateMoonglow((*server.DurSpell)(spPtr))
		rec32("mg_plr_def", uint32(r), boolU32(getU32(spBuf, 72) != 0), getU32(plrBuf, 340))
		g329Sub531AF0((*server.DurSpell)(spPtr))
		rec32("mg_plr_off", getU32(spBuf, 72), getU32(plrBuf, 340))

		// player with flag 0x10 at pl+3680 -> cursor coords
		plBuf[3680] = 0x10
		putU32(plBuf, 2284, 800)
		putU32(plBuf, 2288, 900)
		r = g329CreateMoonglow((*server.DurSpell)(spPtr))
		rec32("mg_plr_cur", uint32(r), boolU32(getU32(spBuf, 72) != 0))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "b75f6a0a3865aa4148d72ca74952917009d02854"
	if got != want {
		t.Fatalf("329 hash mismatch: got %s, want %s", got, want)
	}
}
