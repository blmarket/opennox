package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"hash"
	"image"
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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer332 struct {
	testServer
	h hash.Hash
}

func (s *testServer332) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer332) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func (s *testServer332) Nox_xxx_mapDamageToWalls_534FC0(rect image.Rectangle, pos types.Pointf, rad float32, dmg int, dtyp object.DamageType, who *server.Object) bool {
	var tmp [28]byte
	binary.LittleEndian.PutUint32(tmp[0:4], uint32(rect.Min.X))
	binary.LittleEndian.PutUint32(tmp[4:8], uint32(rect.Min.Y))
	binary.LittleEndian.PutUint32(tmp[8:12], uint32(rect.Max.X))
	binary.LittleEndian.PutUint32(tmp[12:16], uint32(rect.Max.Y))
	binary.LittleEndian.PutUint32(tmp[16:20], math.Float32bits(rad))
	binary.LittleEndian.PutUint32(tmp[20:24], uint32(dmg))
	binary.LittleEndian.PutUint32(tmp[24:28], uint32(dtyp))
	s.h.Write([]byte("wallDmg"))
	s.h.Write(tmp[:])
	return false
}

func TestSmallLegacyFiles332(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer332{testServer: testServer{s: s}, h: h}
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
	s.Objs.Init(64)
	defer s.Objs.FreeObjects()

	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		h.Write([]byte("setState"))
		h.Write([]byte{byte(st)})
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	s.Types.Free()
	spd := 12
	for _, name := range []string{"Bow", "CrossBow", "Quiver", "RoundChakram", "ArcherArrow", "ArcherBolt", "WeakArcherArrow"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name, Speed: &spd}); err != nil {
			t.Fatalf("ReadObjectType %s: %v", name, err)
		}
	}
	colBuf, freeCol := alloc.Make([]byte{}, 16)
	defer freeCol()
	for _, name := range []string{"ArcherArrow", "ArcherBolt", "WeakArcherArrow"} {
		tp := s.Types.ByID(name)
		tp.CollideDataSize = 8
		tp.CollideData = unsafe.Pointer(&colBuf[0])
	}
	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	noxflags.SetGame(noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	gd.Global["ItemDamagePercentage"] = balance.Float(0.25)
	gd.Global[strings.ToLower("ItemDamagePercentage")] = balance.Float(0.25)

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

	plrObj := s.Objs.NewObject(s.Types.ByID("Bow"))
	plrBuf := unsafe.Slice((*byte)(plrObj.CObj()), 768)
	monObj := s.Objs.NewObject(s.Types.ByID("Bow"))
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plBuf, freePl := alloc.Make([]byte{}, 2560)
	defer freePl()
	monUD, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()
	atkBuf, freeAtk := alloc.Make([]byte{}, 64)
	defer freeAtk()
	bowBuf, freeBow := alloc.Make([]byte{}, 1024)
	defer freeBow()
	bowData, freeBowData := alloc.Make([]byte{}, 64)
	defer freeBowData()
	quivBuf, freeQuiv := alloc.Make([]byte{}, 1024)
	defer freeQuiv()
	quivData, freeQuivData := alloc.Make([]byte{}, 64)
	defer freeQuivData()
	modifArr, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()
	hpBuf, freeHP := alloc.Make([]byte{}, 32)
	defer freeHP()

	plrPtr := plrObj.CObj()
	monPtr := monObj.CObj()
	atkPtr := unsafe.Pointer(&atkBuf[0])
	bowPtr := unsafe.Pointer(&bowBuf[0])
	quivPtr := unsafe.Pointer(&quivBuf[0])

	putU32(plrBuf, 8, uint32(object.ClassPlayer))
	putF32(plrBuf, 56, 500.0)
	putF32(plrBuf, 60, 500.0)
	putU16(plrBuf, 124, 0) // facing +X
	putF32(plrBuf, 176, 12.0)
	putU32(plrBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
	putU32(udBuf, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
	plBuf[2064] = 1
	plBuf[8] = 25 // uppercut force test

	putU32(monBuf, 8, uint32(object.ClassMonster))
	putU32(monBuf, 12, 0x20000)
	putF32(monBuf, 56, 530.0)
	putF32(monBuf, 60, 500.0)
	putU32(monBuf, 172, 2) // circle shape
	putF32(monBuf, 176, 10.0)
	putU32(monBuf, 556, uint32(uintptr(unsafe.Pointer(&hpBuf[0]))))
	putU16(hpBuf, 4, 100)
	putU32(monBuf, 716, g332DamageCbPtr())
	putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
	s.Map.AddObjectToIndex(monObj)

	// --- 1. nox_xxx_warcryStunMonsters_539B90 ---
	{
		rec32("wc_nil", uint32(uint16(g332WarcryStun(nil, plrPtr))))
		r := g332WarcryStun(monPtr, plrPtr)
		rec32("wc_ok", boolU32(r != 0), getU32(monBuf, 340))
		putU32(monBuf, 340, 0)
	}

	// --- 2. sub_5386A0, sub_538510, nox_xxx_playerTraceAttack_538330 ---
	{
		// sub_5386A0 direct
		g332SetTraceGlobals(60.0, 0, 0)
		g332Sub5386A0(monPtr, plrPtr)
		d, hit, tgt := g332GetTraceGlobals()
		rec32("5386A0_hit", math.Float32bits(d), hit, boolU32(tgt == uint32(uintptr(monPtr))))

		// playerTraceAttack: nil checks
		rec32("pta_nil", uint32(g332PlayerTraceAttack(nil, atkPtr)))

		// playerTraceAttack: unarmed single-target path (hits monObj + force on plBuf[8]==25)
		clear(atkBuf)
		putF32(atkBuf, 0, 15.0) // dmg
		atkBuf[4] = 2           // dmgType
		putF32(atkBuf, 8, 60.0) // reach
		putU32(atkBuf, 12, uint32(uintptr(plrPtr)))
		putF32(atkBuf, 16, 500.0)
		putF32(atkBuf, 20, 500.0)
		putU32(atkBuf, 24, 1)
		atkBuf[32] = 1
		g332ResetDmg()
		r := g332PlayerTraceAttack(plrPtr, atkPtr)
		dc, ds := g332DmgStats()
		rec32("pta_unarmed", uint32(r), uint32(dc), uint32(ds))

		// playerTraceAttack: sweeping weapon (weap sub BYTE1 & 0x40) + arena fx (flag 2048)
		noxflags.SetGame(noxflags.GameFlag(2048))
		putU32(bowBuf, 12, 0x4000)
		putU32(atkBuf, 28, uint32(uintptr(bowPtr)))
		putU32(monBuf, 8, uint32(object.ClassPlayer)) // non-monster -> triggers fx 139!
		putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
		g332ResetDmg()
		r = g332PlayerTraceAttack(plrPtr, atkPtr)
		dc, ds = g332DmgStats()
		rec32("pta_sweep", uint32(r), uint32(dc), uint32(ds))
		putU32(monBuf, 8, uint32(object.ClassMonster))
		putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
	}

	// --- 3. nox_xxx_shootBowCrossbow1_539BD0 & nox_xxx_shootBowCrossbow2_539D80 ---
	{
		clear(bowBuf)
		clear(bowData)
		clear(quivBuf)
		clear(quivData)
		putU16(bowBuf, 4, uint16(s.Types.IndByID("Bow")))
		putU32(bowBuf, 692, uint32(uintptr(unsafe.Pointer(&modifArr[0]))))
		putU32(bowBuf, 736, uint32(uintptr(unsafe.Pointer(&bowData[0]))))
		putU16(quivBuf, 4, uint16(s.Types.IndByID("Quiver")))
		putU32(quivBuf, 16, 0x100) // equipped
		putU32(quivBuf, 692, uint32(uintptr(unsafe.Pointer(&modifArr[0]))))
		putU32(quivBuf, 736, uint32(uintptr(unsafe.Pointer(&quivData[0]))))
		quivData[0] = 20 // max
		quivData[1] = 2  // cur
		quivData[2] = 0  // not infinite

		// Reloading delay (*v3 != 0)
		bowData[0] = 2
		noxflags.UnsetGame(noxflags.GameFlag(4096))
		r := g332ShootBow1(plrPtr, bowPtr)
		rec32("bow_reload", uint32(r), uint32(bowData[0]))

		// Fire with quiver equipped (2 -> 1, then 1 -> 0 deletes quiver)
		bowData[0] = 0
		putU32(plrBuf, 504, uint32(uintptr(quivPtr)))
		r = g332ShootBow1(plrPtr, bowPtr)
		rec32("bow_fire1", uint32(r), uint32(quivData[1]))
		r = g332ShootBow1(plrPtr, bowPtr)
		rec32("bow_fire2", uint32(r), uint32(quivData[1]))

		// No quiver, quest mode (4096) -> fires WeakArcherArrow
		putU32(plrBuf, 504, 0)
		noxflags.SetGame(noxflags.GameFlag(4096))
		r = g332ShootBow1(plrPtr, bowPtr)
		rec32("bow_weak", uint32(r))

		// CrossBow without quiver, non-quest -> NoQuiver + sound 888
		noxflags.UnsetGame(noxflags.GameFlag(4096))
		putU16(bowBuf, 4, uint16(s.Types.IndByID("CrossBow")))
		r = g332ShootBow1(plrPtr, bowPtr)
		rec32("xbow_noquiv", uint32(r))

		// CrossBow direct shootBow2 with infinite quiver
		quivData[2] = 1
		res := g332ShootBow2(plrPtr, quivPtr, bowPtr, 8)
		rec32("xbow_fire", boolU32(res != nil))
	}

	// --- 4. sub_539FB0 & nox_xxx_playerTryReloadQuiver_539FF0 ---
	{
		putU32(plrBuf, 504, 0)
		rec32("539FB0_empty", uint32(g332Sub539FB0(plrPtr)))
		rec32("539FF0_empty", uint32(g332TryReloadQuiver(plrPtr)))

		// Non-matching item in inventory -> returns 0
		putU32(plrBuf, 504, uint32(uintptr(bowPtr)))
		putU32(bowBuf, 496, 0) // inv_next_item
		rec32("539FB0_nomatch", uint32(g332Sub539FB0(plrPtr)))
		rec32("539FF0_nomatch", uint32(g332TryReloadQuiver(plrPtr)))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "114f063bad21c79b7102590ce884bc6d674ed351"
	if got != want {
		t.Fatalf("332 hash mismatch: got %s, want %s", got, want)
	}
}
