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
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer326 struct {
	testServer
	h           hash.Hash
	lastWallPos types.Pointf
}

func (s *testServer326) Nox_xxx_mapDamageToWalls_534FC0(rect image.Rectangle, pos types.Pointf, rad float32, dmg int, dtyp object.DamageType, who *server.Object) bool {
	s.lastWallPos = pos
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

func (s *testServer326) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer326) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func (s *testServer326) NetUpdateRemotePlrAudioEvents(obj *server.Object, v2 unsafe.Pointer, v18 int8) {
	s.h.Write([]byte("audEvt"))
	s.h.Write([]byte{byte(v18)})
}

func TestSmallLegacyFiles326(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer326{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.NetList.Init()
	defer s.NetList.Free()
	s.Walls.Init()
	defer s.Walls.Free()
	s.Objs.Init(16)
	defer s.Objs.FreeObjects()
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		h.Write([]byte("setState"))
		h.Write([]byte{byte(st)})
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	// Register player animation frame ranges for all attack animations (FramesPerDir=8, Field8=1).
	anims := make(map[player.AnimType]*things.PlayerAnim)
	for _, at := range []player.AnimType{
		player.AnimConcentrate,
		player.AnimPunchLeft,
		player.AnimPunchRight,
		player.AnimPunchRightHook,
		player.AnimMaceStrike,
		player.AnimSwordStrike,
		player.AnimLongSwordStrike,
		player.AnimStaffStrike,
		player.AnimStaffBlock,
		player.AnimStaffSpellBlast,
		player.AnimStaffThrust,
		player.AnimShootBow,
		player.AnimShootCrossbow,
		player.AnimAxeStrike,
		player.AnimGreatSwordStrike,
		player.AnimHammerStrike,
		player.AnimChakramStrike,
		player.AnimBerserkerCharge,
		player.AnimWarcry,
	} {
		anims[at] = &things.PlayerAnim{FramesPerDir: 8, Field8: 1}
	}
	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{
		Name: "TestPlayerAnim326",
		Draw: things.PlayerDraw{Anims: anims},
	}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}

	// Register a valid projectile/weapon modifier entry for TypeInd=1.
	modif, freeModif := alloc.New(server.Modifier{})
	defer freeModif()
	modif.TypeInd = 1
	modifBytes := unsafe.Slice((*byte)(unsafe.Pointer(modif)), unsafe.Sizeof(*modif))
	if len(modifBytes) >= 72 {
		binary.LittleEndian.PutUint32(modifBytes[68:72], math.Float32bits(24.0))
	}
	oldModif := s.Modif.Dword_5d4594_251600
	s.Modif.Dword_5d4594_251600 = modif
	defer func() { s.Modif.Dword_5d4594_251600 = oldModif }()

	unitBuf, freeUnit := alloc.Make([]byte{}, 1024)
	defer freeUnit()
	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plInfoBuf, freePlInfo := alloc.Make([]byte{}, 2560)
	defer freePlInfo()
	weapBuf, freeWeap := alloc.Make([]byte{}, 1024)
	defer freeWeap()
	weapDataBuf, freeWeapData := alloc.Make([]byte{}, 256)
	defer freeWeapData()
	modifArrBuf, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()

	unitPtr := unsafe.Pointer(&unitBuf[0])
	udPtr := uintptr(unsafe.Pointer(&udBuf[0]))
	plInfoPtr := uintptr(unsafe.Pointer(&plInfoBuf[0]))
	weapPtr := uintptr(unsafe.Pointer(&weapBuf[0]))
	weapDataPtr := uintptr(unsafe.Pointer(&weapDataBuf[0]))
	modifArrPtr := uintptr(unsafe.Pointer(&modifArrBuf[0]))

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putU16 := func(b []byte, off int, v uint16) { binary.LittleEndian.PutUint16(b[off:off+2], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }

	rec := func(tag string, ret int32) {
		var tmp [4]byte
		h.Write([]byte(tag))
		binary.LittleEndian.PutUint32(tmp[:], uint32(ret))
		h.Write(tmp[:])
		binary.LittleEndian.PutUint32(tmp[:], getU32(udBuf, 0))
		h.Write(tmp[:])
		h.Write([]byte{udBuf[236], udBuf[481], plInfoBuf[8], udBuf[2068]})
		h.Write(unitBuf[88:96])
		h.Write(weapBuf[56:64])
		h.Write(weapBuf[72:80])
		h.Write(weapDataBuf[96:100])
	}

	resetObjs := func(flags uint32, sub uint8, withWeapon bool, weapFlags uint32, unarmedAnim uint8, prevFrame uint8, startFrame uint32, curFrame uint32) {
		clear(unitBuf)
		clear(udBuf)
		clear(plInfoBuf)
		clear(weapBuf)
		clear(weapDataBuf)
		putU32(unitBuf, 8, flags)
		unitBuf[12] = sub
		putF32(unitBuf, 56, 200.0)
		putF32(unitBuf, 60, 220.0)
		putU16(unitBuf, 124, 0)
		putU32(unitBuf, 136, startFrame)
		putF32(unitBuf, 176, 12.0)
		putF32(unitBuf, 544, 1.0)
		putF32(unitBuf, 548, 2.0)
		putU32(unitBuf, 748, uint32(udPtr))

		putU32(udBuf, 276, uint32(plInfoPtr))
		udBuf[236] = prevFrame
		udBuf[481] = prevFrame
		if withWeapon {
			putU32(udBuf, 104, uint32(weapPtr))
			putU32(udBuf, 2064, uint32(weapPtr))
		}
		putU32(plInfoBuf, 4, weapFlags)
		plInfoBuf[8] = unarmedAnim
		putU32(udBuf, 2056, weapFlags)
		udBuf[2068] = unarmedAnim

		putU16(weapBuf, 4, 1)
		putU32(weapBuf, 692, uint32(modifArrPtr))
		putU32(weapBuf, 736, uint32(weapDataPtr))
		s.SetFrame(curFrame)
		s.Abils.Reset()
	}

	// 1. Non-player / non-NPC early returns.
	resetObjs(0, 0, false, 0, 0, 0, 100, 100)
	rec("non_unit", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(2, 0, false, 0, 0, 0, 100, 100)
	rec("npc_nosub", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// 2. Weapon with unknown class -> returns 0.
	resetObjs(4, 0, true, 0x200, 0, 0, 100, 100)
	putU16(weapBuf, 4, 999)
	rec("bad_weap_class", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// 3. Unarmed player: v6=0 (random), v6=22, 23, 25, 26, pre-hit and >= v77.
	resetTestServer(s)
	for i := 0; i < 6; i++ {
		resetObjs(4, 0, false, 0, 0, 0, 100, 104)
		plInfoBuf[2251] = byte(i % 2)
		rec(fmt.Sprintf("unarmed_rand_%d", i), g326PlayerAttack((*nox_object_t)(unitPtr)))
	}
	for _, anim := range []uint8{22, 23, 25, 26} {
		resetObjs(4, 0, false, 0, anim, 0, 100, 104) // HIBYTE = 2 < 8
		rec(fmt.Sprintf("unarmed_pre_%d", anim), g326PlayerAttack((*nox_object_t)(unitPtr)))
		resetObjs(4, 0, false, 0, anim, 7, 100, 116) // HIBYTE = 8 >= 8
		rec(fmt.Sprintf("unarmed_hit_%d", anim), g326PlayerAttack((*nox_object_t)(unitPtr)))
	}

	// 4. Unarmed NPC: v6=0 and v6=24.
	resetObjs(2, 0x10, false, 0, 0, 0, 100, 104)
	rec("npc_unarmed_rand", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(2, 0x10, false, 0, 24, 7, 100, 116)
	rec("npc_unarmed_hit", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// 5. Abilities: Berserker (ability 1) & Warcry (ability 2).
	unitObj := (*server.Object)(unitPtr)
	resetObjs(4, 0, false, 0, 23, 0, 100, 104) // HIBYTE=2 < 7
	s.Abils.Sub4FC070(unitObj, server.AbilityBerserk, 100)
	rec("berserk_mid", g326PlayerAttack((*nox_object_t)(unitPtr)))

	resetObjs(4, 0, false, 0, 23, 0, 100, 114) // HIBYTE=7 >= 7 -> wraps to 0
	s.Abils.Sub4FC070(unitObj, server.AbilityBerserk, 100)
	rec("berserk_wrap", g326PlayerAttack((*nox_object_t)(unitPtr)))

	resetObjs(4, 0, false, 0, 23, 0, 100, 104)
	s.Abils.Sub4FC070(unitObj, server.AbilityBerserk, 100)
	putU32(unitBuf, 560, 1<<5) // buff 5 -> returns 0
	rec("berserk_buff5", g326PlayerAttack((*nox_object_t)(unitPtr)))

	resetObjs(4, 0, false, 0, 23, 2, 100, 106) // LOBYTE=2, HIBYTE=3 -> v76 == 770 (0x0302)
	s.Abils.Sub4FC070(unitObj, server.AbilityWarcry, 100)
	rec("warcry_770", g326PlayerAttack((*nox_object_t)(unitPtr)))

	resetObjs(4, 0, false, 0, 23, 7, 100, 116) // HIBYTE=8 >= 8 -> Sub4FC440
	s.Abils.Sub4FC070(unitObj, server.AbilityWarcry, 100)
	rec("warcry_end", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// 6. Weapon bitmasks: melee weapons (pre-hit, mid-swing HIBYTE=4 > prev=3, end HIBYTE=8).
	meleeMasks := []uint32{
		0x8000,    // staff strike (anim 29)
		0x47F0000, // staff spell blast (anim 31)
		0x3800000, // staff thrust (anim 32)
		0x4000000, // staff spell blast (anim 31)
		0x200,     // longsword (anim 28)
		0x100,     // sword (anim 27)
		0x400,     // greatsword (anim 37)
		0x4000,    // warhammer (anim 39)
		0x800,     // mace (anim 26)
		0x3000,    // axe (anim 35)
	}
	for _, mask := range meleeMasks {
		resetObjs(4, 0, true, mask, 0, 0, 100, 102) // HIBYTE = 1
		rec(fmt.Sprintf("weap_%x_pre", mask), g326PlayerAttack((*nox_object_t)(unitPtr)))
		resetObjs(4, 0, true, mask, 0, 3, 100, 108) // HIBYTE = 4 == 8/2 > 3
		rec(fmt.Sprintf("weap_%x_mid", mask), g326PlayerAttack((*nox_object_t)(unitPtr)))
		resetObjs(4, 0, true, mask, 0, 7, 100, 116) // HIBYTE = 8 >= 8
		rec(fmt.Sprintf("weap_%x_end", mask), g326PlayerAttack((*nox_object_t)(unitPtr)))
	}

	// Staff 0x47F0000 with weapData[96] & 2 (forces anim 29, then clears bit 2 on end).
	resetObjs(4, 0, true, 0x47F0000, 0, 3, 100, 108)
	weapDataBuf[96] = 2
	rec("staff_flag2_mid", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(4, 0, true, 0x47F0000, 0, 7, 100, 116)
	weapDataBuf[96] = 3
	rec("staff_flag2_end", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// NPC staff cast (v80 != 29, v76 == 256: LOBYTE=0, HIBYTE=1).
	resetObjs(2, 0x10, true, 0x47F0000, 0, 0, 100, 102)
	weapDataBuf[108] = 0
	weapDataBuf[109] = 1
	rec("npc_staff_cast", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// 7. Bow (0x4) & Crossbow (0x8).
	resetObjs(4, 0, true, 0x4, 0, 0, 100, 102) // HIBYTE=1
	rec("bow_pre", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(4, 0, true, 0x4, 0, 6, 100, 114) // HIBYTE=7 >= 7 > 6
	rec("bow_fire", g326PlayerAttack((*nox_object_t)(unitPtr)))

	resetObjs(4, 0, true, 0x8, 0, 0, 100, 100) // HIBYTE=0 < 1
	rec("xbow_0", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(4, 0, true, 0x8, 0, 0, 100, 102) // HIBYTE=1, prev=0
	rec("xbow_1", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(4, 0, true, 0x8, 0, 1, 100, 104) // HIBYTE=2
	rec("xbow_2", g326PlayerAttack((*nox_object_t)(unitPtr)))

	// 8. Round chakram (0x40) & Fan chakram (0x80): first without registered types (returns 0),
	// then with registered projectile types (exercises full spawn, velocity, charges, and depletion).
	resetObjs(4, 0, true, 0x40, 0, 0, 100, 102)
	rec("rchak_pre", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(4, 0, true, 0x40, 0, 3, 100, 108)
	rec("rchak_mid_null", g326PlayerAttack((*nox_object_t)(unitPtr)))

	resetObjs(4, 0, true, 0x80, 0, 0, 100, 102)
	rec("fchak_pre", g326PlayerAttack((*nox_object_t)(unitPtr)))
	resetObjs(4, 0, true, 0x80, 0, 3, 100, 108)
	rec("fchak_mid_null", g326PlayerAttack((*nox_object_t)(unitPtr)))

	if err := s.Types.ReadObjectType(&things.Thing{
		Name: "FanChakramInMotion",
	}); err != nil {
		t.Fatalf("ReadObjectType FanChakramInMotion: %v", err)
	}
	if err := s.Types.ReadObjectType(&things.Thing{
		Name: "RoundChakramInMotion",
	}); err != nil {
		t.Fatalf("ReadObjectType RoundChakramInMotion: %v", err)
	}
	for _, name := range []string{"FanChakramInMotion", "RoundChakramInMotion"} {
		tp := s.Types.ByID(name)
		tp.InitDataSize = 64
		tp.InitData, _ = alloc.Malloc(64)
		tp.CollideDataSize = 64
		tp.CollideData, _ = alloc.Malloc(64)
		tp.UpdateDataSize = 64
		tp.UpdateData, _ = alloc.Malloc(64)
	}
	defer s.Types.Free()
	// Fan chakram with 2 charges -> decrements to 1 and reports charges.
	resetObjs(4, 0, true, 0x80, 0, 3, 100, 108)
	weapDataBuf[0] = 5 // max charges
	weapDataBuf[1] = 2 // cur charges
	weapDataBuf[2] = 0 // not infinite
	rec("fchak_mid_charge", g326PlayerAttack((*nox_object_t)(unitPtr)))
	// Fan chakram with 1 charge -> decrements to 0, removes & deletes weapon.
	resetObjs(4, 0, true, 0x80, 0, 3, 100, 108)
	weapDataBuf[0] = 5
	weapDataBuf[1] = 1
	weapDataBuf[2] = 0
	rec("fchak_mid_deplete", g326PlayerAttack((*nox_object_t)(unitPtr)))
	// Round chakram full spawn.
	resetObjs(4, 0, true, 0x40, 0, 3, 100, 108)
	rec("rchak_mid_spawn", g326PlayerAttack((*nox_object_t)(unitPtr)))

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "69cdccd795f7a37290087ad8e825c76f553121eb"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestGlobals326WarhammerFloat64Precision(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer326{testServer: testServer{s: s}, h: h}
	oldGet := GetServer
	GetServer = func() Server { return ts }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)

	s.Types.Free()
	if err := s.Types.ReadObjectType(&things.Thing{
		Name: "TestPlayerAnim326WH",
		Draw: things.PlayerDraw{Anims: map[player.AnimType]*things.PlayerAnim{
			player.AnimHammerStrike: {FramesPerDir: 8, Field8: 1},
		}},
	}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}
	defer s.Types.Free()

	modif, freeModif := alloc.New(server.Modifier{})
	defer freeModif()
	modif.TypeInd = 1
	oldModif := s.Modif.Dword_5d4594_251600
	s.Modif.Dword_5d4594_251600 = modif
	defer func() { s.Modif.Dword_5d4594_251600 = oldModif }()

	// Seed dir=6 cosine in 0x587000+194136+6*8 where float64 vs float32 rounding differs by 1 ULP.
	dirXPtr := memmap.PtrFloat32(0x587000, 194136+6*8)
	oldDirX := *dirXPtr
	*dirXPtr = float32(math.Cos(6 * 2 * math.Pi / 256))
	defer func() { *dirXPtr = oldDirX }()

	unitBuf, freeUnit := alloc.Make([]byte{}, 1024)
	defer freeUnit()
	udBuf, freeUD := alloc.Make([]byte{}, 2560)
	defer freeUD()
	plInfoBuf, freePlInfo := alloc.Make([]byte{}, 2560)
	defer freePlInfo()
	weapBuf, freeWeap := alloc.Make([]byte{}, 1024)
	defer freeWeap()
	modifArrBuf, freeModifArr := alloc.Make([]byte{}, 64)
	defer freeModifArr()

	binary.LittleEndian.PutUint32(unitBuf[8:12], 4)
	binary.LittleEndian.PutUint32(unitBuf[56:60], math.Float32bits(100.3))
	binary.LittleEndian.PutUint32(unitBuf[60:64], math.Float32bits(200.7))
	binary.LittleEndian.PutUint16(unitBuf[124:126], 6)
	binary.LittleEndian.PutUint32(unitBuf[136:140], 100)
	binary.LittleEndian.PutUint32(unitBuf[748:752], uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
	binary.LittleEndian.PutUint32(udBuf[104:108], uint32(uintptr(unsafe.Pointer(&weapBuf[0]))))
	binary.LittleEndian.PutUint32(udBuf[276:280], uint32(uintptr(unsafe.Pointer(&plInfoBuf[0]))))
	udBuf[236] = 3
	binary.LittleEndian.PutUint32(plInfoBuf[4:8], 0x4000)
	binary.LittleEndian.PutUint16(weapBuf[4:6], 1)
	binary.LittleEndian.PutUint32(weapBuf[692:696], uint32(uintptr(unsafe.Pointer(&modifArrBuf[0]))))
	s.SetFrame(108) // curFrame = 4 == 8/2 > prevFrame(3)

	g326PlayerAttack((*nox_object_t)(unsafe.Pointer(&unitBuf[0])))
	wantBits := uint32(0x4306ebd3) // C double-intermediate result: 134.921188 (float32-intermediate gives 0x4306ebd2)
	if gotBits := math.Float32bits(ts.lastWallPos.X); gotBits != wantBits {
		t.Fatalf("warhammer pos.X = %.9g (0x%08x), want 0x%08x", ts.lastWallPos.X, gotBits, wantBits)
	}
}
