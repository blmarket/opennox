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
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testServer330 struct {
	testServer
	h  hash.Hash
	vm *testScript
}

func (s *testServer330) NoxScriptC() NoxScript { return s.vm }

func (s *testServer330) CreateObjectAt(obj, owner server.Obj, pt types.Pointf) {
	var tmp [8]byte
	binary.LittleEndian.PutUint32(tmp[0:4], math.Float32bits(pt.X))
	binary.LittleEndian.PutUint32(tmp[4:8], math.Float32bits(pt.Y))
	s.h.Write([]byte("createAt"))
	s.h.Write(tmp[:])
}

func (s *testServer330) DelayedDelete(obj *server.Object) {
	s.h.Write([]byte("delDel"))
}

func TestSmallLegacyFiles330(t *testing.T) {
	s := newTestServer(t)
	h := sha1.New()
	ts := &testServer330{testServer: testServer{s: s}, h: h, vm: &testScript{objs: make(map[int]*server.Object)}}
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
	s.Rand.Logic.Reset(77)

	s.Types.Free()
	spd := 10
	if err := s.Types.ReadObjectType(&things.Thing{
		Name:  "TestArrow330",
		Speed: &spd,
	}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}

	oldRad := g330GetRadius()
	g330SetRadius(80.0)
	defer g330SetRadius(oldRad)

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

	monObj := s.Objs.NewObject(s.Types.ByID("TestArrow330"))
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	monUD, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()
	binBuf, freeBin := alloc.Make([]byte{}, 512)
	defer freeBin()
	tgtObj := s.Objs.NewObject(s.Types.ByID("TestArrow330"))
	tgtBuf := unsafe.Slice((*byte)(tgtObj.CObj()), 768)
	tgtUD, freeTgtUD := alloc.Make([]byte{}, 2560)
	defer freeTgtUD()
	friendObj := s.Objs.NewObject(s.Types.ByID("TestArrow330"))
	friendBuf := unsafe.Slice((*byte)(friendObj.CObj()), 768)
	friendUD, freeFriendUD := alloc.Make([]byte{}, 2560)
	defer freeFriendUD()
	weapBuf, freeWeap := alloc.Make([]byte{}, 1024)
	defer freeWeap()

	monPtr := monObj.CObj()
	monUDPtr := uint32(uintptr(unsafe.Pointer(&monUD[0])))
	binPtr := uint32(uintptr(unsafe.Pointer(&binBuf[0])))
	tgtPtr := tgtObj.CObj()
	tgtUDPtr := uint32(uintptr(unsafe.Pointer(&tgtUD[0])))
	friendPtr := friendObj.CObj()
	friendUDPtr := uint32(uintptr(unsafe.Pointer(&friendUD[0])))
	weapPtr := uint32(uintptr(unsafe.Pointer(&weapBuf[0])))

	resetMon := func() {
		clear(monBuf)
		clear(monUD)
		clear(binBuf)
		putU16(monBuf, 4, uint16(s.Types.IndByID("TestArrow330")))
		putU32(monBuf, 8, uint32(object.ClassMonster))
		putU32(monBuf, 36, 101)
		putF32(monBuf, 56, 500.0)
		putF32(monBuf, 60, 500.0)
		putU16(monBuf, 124, 0) // dir 0 (+X)
		putF32(monBuf, 176, 12.0)
		putU32(monBuf, 748, monUDPtr)
		putU32(monUD, 484, binPtr)
		putF32(binBuf, 112, 40.0)  // melee range
		putU32(binBuf, 128, 5)     // melee delay min
		putU32(binBuf, 132, 5)     // melee delay max
		putF32(binBuf, 212, 200.0) // missile range
		putU32(binBuf, 216, 3)     // missile frame
		putU32(binBuf, 220, 6)     // missile delay min
		putU32(binBuf, 224, 6)     // missile delay max
		putU32(binBuf, 108, 2)     // melee frame
		copy(binBuf[148:], "TestArrow330\x00")
		putU32(monUD, 544, 0) // stack top = 0
	}

	putU32(tgtBuf, 8, uint32(object.ClassPlayer))
	putF32(tgtBuf, 56, 550.0)
	putF32(tgtBuf, 60, 500.0)
	putU32(tgtBuf, 748, tgtUDPtr)

	putU32(friendBuf, 8, uint32(object.ClassMonster))
	putF32(friendBuf, 56, 525.0)
	putF32(friendBuf, 60, 500.0)
	putU32(friendBuf, 748, friendUDPtr)

	// --- 1. nox_xxx_monsterAction_531C60 ---
	{
		resetMon()
		putU32(monBuf, 12, 0x10) // sub flag for extra pushes
		putF32(binBuf, 212, 200.0)
		binBuf[148] = 'T' // has missile name -> CanShoot true
		r := g330MonsterAction(monPtr, tgtPtr)
		rec32("mact_ok", boolU32(r != nil), uint32(monUD[544]))
	}

	// --- 2. nox_xxx_TODOsomeCallingMeleeAttack_531B40 ---
	{
		// CanShoot + CanMelee, close (< 200*0.5 = 100) -> melee
		resetMon()
		putU32(binBuf, 236, g330MeleeCbPtr())
		putF32(tgtBuf, 56, 550.0)
		r1 := g330CallingMeleeAttack(monPtr, tgtPtr)
		rec32("call_close", boolU32(r1 != nil), uint32(monUD[544]))

		// CanShoot + CanMelee, far (>= 100) -> missile
		resetMon()
		putU32(binBuf, 236, g330MeleeCbPtr())
		putF32(tgtBuf, 56, 650.0)
		r2 := g330CallingMeleeAttack(monPtr, tgtPtr)
		rec32("call_far", boolU32(r2 != nil), uint32(monUD[544]))

		// Only CanMelee (no missile name)
		resetMon()
		putU32(binBuf, 236, g330MeleeCbPtr())
		binBuf[148] = 0
		r3 := g330CallingMeleeAttack(monPtr, tgtPtr)
		rec32("call_melee", boolU32(r3 != nil), uint32(monUD[544]))

		// Neither shoot nor melee nor cast -> sub_531C10
		resetMon()
		binBuf[148] = 0
		r4 := g330CallingMeleeAttack(monPtr, tgtPtr)
		rec32("call_none", boolU32(r4 != nil), uint32(monUD[544]))
	}

	// --- 3. nox_xxx_mobActionFightStart_531E20 ---
	{
		resetMon()
		s.SetFrame(100)
		r := g330MobActionFightStart(monPtr)
		rec32("fstart", uint32(r), getU32(monUD, 360*4))
	}

	// --- 4. nox_xxx_mobActionFight_531EC0 ---
	{
		resetMon()
		s.SetFrame(100)
		// Timeout (> 10 * 30 = 300) -> pops action
		putU32(monUD, 552+12, 0)
		s.SetFrame(500)
		r := g330MobActionFight(monPtr)
		rec32("fight_timeout", uint32(uint8(r)), uint32(monUD[544]))

		// Has killable enemy + buff 29 (silence) -> calls melee/shoot
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 552+12, 95)
		putU32(monUD, 1196, uint32(uintptr(tgtPtr)))
		putU32(monBuf, 340, 1<<29)
		putU32(binBuf, 236, g330MeleeCbPtr())
		r = g330MobActionFight(monPtr)
		rec32("fight_enemy", uint32(uint8(r)), getU32(monUD, 552+12))

		// Has dead enemy -> pops action
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 552+12, 95)
		putU32(monUD, 1196, uint32(uintptr(tgtPtr)))
		putU32(tgtBuf, 16, 0x20)
		r = g330MobActionFight(monPtr)
		rec32("fight_dead", uint32(uint8(r)))
		putU32(tgtBuf, 16, 0)

		// No enemy, close to target point (< 64 sq dist) -> pops
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 552+12, 95)
		putF32(monUD, 552+4, 502.0)
		putF32(monUD, 552+8, 502.0)
		r = g330MobActionFight(monPtr)
		rec32("fight_near", uint32(uint8(r)))

		// No enemy, far from target point -> pushes actions 56 & 7
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 552+12, 95)
		putF32(monUD, 552+4, 600.0)
		putF32(monUD, 552+8, 600.0)
		r = g330MobActionFight(monPtr)
		rec32("fight_move", uint32(uint8(r)), uint32(monUD[544]))
	}

	// --- 5. sub_532390 + nox_xxx_mobActionMelee1_532130 ---
	{
		resetMon()
		*memmap.PtrFloat32(0x5D4594, 2487952) = 100.0
		g330SetFound532390(0)
		g330Sub532390(friendPtr, (*server.Object)(monPtr))
		rec32("532390_hit", boolU32(g330GetFound532390() == uint32(uintptr(friendPtr))))

		// Cooldown not ready -> pushes 50 & 1
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 512, 120)
		r := g330MobActionMelee1(monPtr)
		rec32("melee1_cd", boolU32(r != nil), uint32(monUD[544]))

		// Ready, normal attack -> updates frame & next attack time
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 512, 90)
		r = g330MobActionMelee1(monPtr)
		rec32("melee1_ok", getU32(monBuf, 136), getU32(monUD, 512))

		// Friend in the way with NPC weapon (sub&0x10, weap sub BYTE1 & 0x40)
		s.Map.AddObjectToIndex((*server.Object)(friendPtr))
		resetMon()
		s.SetFrame(100)
		putU32(monUD, 512, 90)
		putU32(monBuf, 12, 0x10)
		monUD[1128] = 10
		putU32(monUD, 2064, weapPtr)
		putU32(weapBuf, 12, 0x4000)
		r = g330MobActionMelee1(monPtr)
		rec32("melee1_friend", boolU32(r != nil), uint32(monUD[544]))
	}

	// --- 6. nox_xxx_mobActionMeleeAtt_532440 ---
	{
		// No melee callback -> pops
		resetMon()
		r := g330MobActionMeleeAtt(monPtr)
		rec32("matt_nocb", uint32(uint8(r)))

		// With melee callback at frame 2, ret=1 and ret=0
		resetMon()
		putU32(binBuf, 236, g330MeleeCbPtr())
		monUD[481] = 2
		monUD[482] = 0
		monUD[483] = 1
		g330ResetMeleeCalls()
		g330SetMeleeRet(1)
		r = g330MobActionMeleeAtt(monPtr)
		rec32("matt_hit", uint32(uint8(r)), uint32(g330GetMeleeCalls()))

		resetMon()
		putU32(binBuf, 236, g330MeleeCbPtr())
		monUD[481] = 2
		monUD[482] = 0
		g330SetMeleeRet(0)
		r = g330MobActionMeleeAtt(monPtr)
		rec32("matt_miss", uint32(uint8(r)), uint32(g330GetMeleeCalls()))
	}

	// --- 7. sub_532540 ---
	{
		// Cooldown not ready -> pushes 50 & 1
		resetMon()
		s.SetFrame(200)
		putU32(monUD, 512, 220)
		r := g330Sub532540(monPtr)
		rec32("532540_cd", boolU32(r != nil), uint32(monUD[544]))

		// Ready -> sets frame & next time
		resetMon()
		s.SetFrame(200)
		putU32(monUD, 512, 190)
		g330Sub532540(monPtr)
		rec32("532540_ok", getU32(monBuf, 136), getU32(monUD, 512))
	}

	// --- 8. nox_xxx_mobActionMissileAtt_532610 ---
	{
		// Static target point (v4[3] == 0), frame == 3 -> fires TestArrow330
		resetMon()
		monUD[481] = 3
		monUD[482] = 0
		monUD[483] = 1
		putF32(monUD, 552+4, 600.0)
		putF32(monUD, 552+8, 500.0)
		putU32(monUD, 552+12, 0)
		r := g330MobActionMissileAtt(monPtr)
		rec32("miss_pt", uint32(uint8(r)))

		// Dynamic target unit (v4[3] == tgtPtr)
		resetMon()
		monUD[481] = 3
		monUD[482] = 0
		monUD[483] = 0
		putU32(monUD, 552+12, uint32(uintptr(tgtPtr)))
		r = g330MobActionMissileAtt(monPtr)
		rec32("miss_tgt", uint32(uint8(r)))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "e1a96a8faec2bfcce17218a3fa068dc367ac8386"
	if got != want {
		t.Fatalf("330 hash mismatch: got %s, want %s", got, want)
	}
}

func TestMobActionMelee1UnsignedFrameCmp(t *testing.T) {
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
	if err := s.Types.ReadObjectType(&things.Thing{Name: "TestMon330"}); err != nil {
		t.Fatalf("ReadObjectType: %v", err)
	}

	putU32 := func(b []byte, off int, v uint32) { binary.LittleEndian.PutUint32(b[off:off+4], v) }
	putF32 := func(b []byte, off int, v float32) { binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v)) }
	getU32 := func(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off : off+4]) }

	monObj := s.Objs.NewObject(s.Types.ByID("TestMon330"))
	monBuf := unsafe.Slice((*byte)(monObj.CObj()), 768)
	monUD, freeMonUD := alloc.Make([]byte{}, 2560)
	defer freeMonUD()
	binBuf, freeBin := alloc.Make([]byte{}, 512)
	defer freeBin()

	putU32(monBuf, 8, uint32(object.ClassMonster))
	putF32(monBuf, 56, 500.0)
	putF32(monBuf, 60, 500.0)
	putU32(monBuf, 748, uint32(uintptr(unsafe.Pointer(&monUD[0]))))
	putU32(monUD, 484, uint32(uintptr(unsafe.Pointer(&binBuf[0]))))
	putF32(binBuf, 112, 40.0)
	putU32(binBuf, 128, 5)
	putU32(binBuf, 132, 5)

	// Bit 31 set: unsigned 0xFFFFFFFF > 100, whereas signed int32(-1) < 100.
	// Must take the wait branch (push actions 50 & 1, leave lastAttackFrame=0 and nextAttackFrame unchanged).
	s.SetFrame(100)
	putU32(monUD, 512, 0xFFFFFFFF)
	putU32(monBuf, 136, 0)
	putU32(monUD, 544, 0)

	g330MobActionMelee1(monObj.CObj())

	if got := getU32(monBuf, 136); got != 0 {
		t.Fatalf("expected wait branch (lastAttackFrame=0), got %d", got)
	}
	if got := getU32(monUD, 512); got != 0xFFFFFFFF {
		t.Fatalf("expected nextAttackFrame unchanged (0xFFFFFFFF), got %#x", got)
	}
	if got := monUD[544]; got == 0 {
		t.Fatalf("expected wait actions pushed onto stack, got stack top %d", got)
	}
}
