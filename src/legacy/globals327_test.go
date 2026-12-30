package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles327(t *testing.T) {
	s := newTestServer(t)
	ts := &testServer{s: s}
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
	s.Spells.Dur.Init()
	defer s.Spells.Dur.Free()
	s.Objs.Init(32)
	defer s.Objs.FreeObjects()

	h := sha1.New()
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		h.Write([]byte("setState"))
		h.Write([]byte{byte(st)})
		return true
	}
	defer func() { Nox_xxx_playerSetState_4FA020 = oldSetState }()

	// Setup balance floats & tables.
	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	oldBalance := *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr()))
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	defer func() { *(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = oldBalance }()
	for _, kv := range []struct {
		k string
		v float64
	}{
		{"LightningRange", 300.0},
		{"LightningDamage", 3.5},
		{"LightningSearchTime", 5.0},
		{"LightningGlyphDamage", 25.0},
		{"TagDurationPerLevel", 10.0},
	} {
		gd.Global[kv.k] = balance.Float(kv.v)
		gd.Global[strings.ToLower(kv.k)] = balance.Float(kv.v)
	}
	tdArr := balance.Array{10, 20, 30, 40, 50}
	gd.Global["TeleportDelay"] = tdArr
	gd.Global["teleportdelay"] = tdArr

	// Save & restore game flags and memmap slots.
	oldFlags := noxflags.GetGame()
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()
	var savedLevels [6]uint32
	for i := 0; i < 6; i++ {
		savedLevels[i] = memmap.Uint32(0x587000, uintptr(260380+4*i))
		*memmap.PtrUint32(0x587000, uintptr(260380+4*i)) = uint32(i)
	}
	defer func() {
		for i := 0; i < 6; i++ {
			*memmap.PtrUint32(0x587000, uintptr(260380+4*i)) = savedLevels[i]
		}
	}()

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

	// --- 1. nox_xxx_spellBlink2_530310 ---
	{
		spBuf, freeSp := alloc.Make([]byte{}, 128)
		defer freeSp()
		spPtr := unsafe.Pointer(&spBuf[0])
		s.SetFrame(100)

		// Flag 4096 set, a1[5] == 1 -> returns 1
		noxflags.UnsetGame(noxflags.GameFlag(4096 | 2048))
		noxflags.SetGame(noxflags.GameFlag(4096))
		putU32(spBuf, 20, 1)
		putU32(spBuf, 8, 2)
		r1 := g327SpellBlink2((*server.DurSpell)(spPtr))
		rec32("blink1", uint32(r1), getU32(spBuf, 68))

		// Flag 4096 set, a1[5] == 0, Flag 2048 set -> TeleportDelay[a1[2]-1]
		noxflags.SetGame(noxflags.GameFlag(2048))
		putU32(spBuf, 20, 0)
		putU32(spBuf, 8, 3) // index 2 -> 30
		r2 := g327SpellBlink2((*server.DurSpell)(spPtr))
		rec32("blink2", uint32(r2), getU32(spBuf, 68))

		// Flag 4096 unset, Flag 2048 unset -> frame + 1
		noxflags.UnsetGame(noxflags.GameFlag(4096 | 2048))
		r3 := g327SpellBlink2((*server.DurSpell)(spPtr))
		rec32("blink3", uint32(r3), getU32(spBuf, 68))
	}

	// --- 2. nox_xxx_spellTagCreature_530160 ---
	{
		spBuf, freeSp := alloc.Make([]byte{}, 128)
		defer freeSp()
		casterBuf, freeCaster := alloc.Make([]byte{}, 1024)
		defer freeCaster()
		udBuf, freeUD := alloc.Make([]byte{}, 512)
		defer freeUD()
		plBuf, freePl := alloc.Make([]byte{}, 2560)
		defer freePl()
		tgtBuf, freeTgt := alloc.Make([]byte{}, 1024)
		defer freeTgt()

		putU32(casterBuf, 748, uint32(uintptr(unsafe.Pointer(&udBuf[0]))))
		putU32(udBuf, 276, uint32(uintptr(unsafe.Pointer(&plBuf[0]))))
		plBuf[2064] = 1
		putU16(tgtBuf, 4, 42)
		putU32(tgtBuf, 36, 7)

		putU32(spBuf, 8, 3) // level 3
		putU32(spBuf, 16, uint32(uintptr(unsafe.Pointer(&casterBuf[0]))))
		putU32(spBuf, 48, uint32(uintptr(unsafe.Pointer(&tgtBuf[0]))))
		s.SetFrame(200)

		// Caster dead (0x8020) -> 1
		putU32(casterBuf, 8, 4)
		putU32(casterBuf, 16, 0x20)
		rec32("tag_dead", uint32(g327SpellTagCreature((*server.DurSpell)(unsafe.Pointer(&spBuf[0])))))

		// Caster not player -> 1
		putU32(casterBuf, 16, 0)
		putU32(casterBuf, 8, 2)
		rec32("tag_notplr", uint32(g327SpellTagCreature((*server.DurSpell)(unsafe.Pointer(&spBuf[0])))))

		// Target nil -> 1
		putU32(casterBuf, 8, 4)
		putU32(spBuf, 48, 0)
		rec32("tag_notgt", uint32(g327SpellTagCreature((*server.DurSpell)(unsafe.Pointer(&spBuf[0])))))

		// Target dead -> 1
		putU32(spBuf, 48, uint32(uintptr(unsafe.Pointer(&tgtBuf[0]))))
		putU32(tgtBuf, 16, 0x8000)
		rec32("tag_tgtdead", uint32(g327SpellTagCreature((*server.DurSpell)(unsafe.Pointer(&spBuf[0])))))

		// Success -> 0, sets a1[17] = 200 + 3*10 = 230
		putU32(tgtBuf, 16, 0)
		r := g327SpellTagCreature((*server.DurSpell)(unsafe.Pointer(&spBuf[0])))
		rec32("tag_ok", uint32(r), getU32(spBuf, 68))
	}

	// Shared UpdateData buffers for test players & monsters so IsEnemyTo never hits nil.
	sharedMonUD, freeSharedMonUD := alloc.Make([]byte{}, 2560)
	defer freeSharedMonUD()
	sharedPlrUD, freeSharedPlrUD := alloc.Make([]byte{}, 2560)
	defer freeSharedPlrUD()
	sharedPlrInfo, freeSharedPlrInfo := alloc.Make([]byte{}, 2560)
	defer freeSharedPlrInfo()
	putU32(sharedPlrUD, 276, uint32(uintptr(unsafe.Pointer(&sharedPlrInfo[0]))))
	sharedMonUDPtr := uint32(uintptr(unsafe.Pointer(&sharedMonUD[0])))
	sharedPlrUDPtr := uint32(uintptr(unsafe.Pointer(&sharedPlrUD[0])))

	// --- 3. nox_xxx_lightningSpellTrapEffect_530020 ---
	{
		ownerBuf, freeOwner := alloc.Make([]byte{}, 1024)
		defer freeOwner()
		tgtBuf, freeTgt := alloc.Make([]byte{}, 1024)
		defer freeTgt()
		ownerPtr := unsafe.Pointer(&ownerBuf[0])
		tgtPtr := unsafe.Pointer(&tgtBuf[0])

		putU32(ownerBuf, 8, 4)
		putU32(ownerBuf, 748, sharedPlrUDPtr)
		putF32(ownerBuf, 56, 500.0)
		putF32(ownerBuf, 60, 500.0)
		putU32(tgtBuf, 8, 2) // monster
		putU32(tgtBuf, 748, sharedMonUDPtr)
		putU32(tgtBuf, 12, 0)
		putU32(tgtBuf, 16, 0)
		putF32(tgtBuf, 56, 520.0)
		putF32(tgtBuf, 60, 510.0)
		putU32(tgtBuf, 716, g327DamageCbPtr())
		*memmap.PtrFloat32(0x5D4594, 2487820) = 500.0
		*memmap.PtrFloat32(0x5D4594, 2487824) = 500.0

		// a1 == a2 -> skip
		g327ResetDmg()
		g327LightningSpellTrapEffect(tgtPtr, tgtPtr)
		c, sum, dt := g327DmgStats()
		rec32("trap_same", uint32(c), uint32(sum), uint32(dt))

		// !(flags & 6) -> skip
		putU32(tgtBuf, 8, 1)
		g327LightningSpellTrapEffect(tgtPtr, nil)
		c, sum, dt = g327DmgStats()
		rec32("trap_noflag", uint32(c), uint32(sum), uint32(dt))

		// flags2 & 0x8020 -> skip
		putU32(tgtBuf, 8, 2)
		putU32(tgtBuf, 16, 0x20)
		g327LightningSpellTrapEffect(tgtPtr, nil)
		c, sum, dt = g327DmgStats()
		rec32("trap_dead", uint32(c), uint32(sum), uint32(dt))

		// monster with sub & 0x8000 -> skip
		putU32(tgtBuf, 16, 0)
		putU32(tgtBuf, 12, 0x8000)
		g327LightningSpellTrapEffect(tgtPtr, nil)
		c, sum, dt = g327DmgStats()
		rec32("trap_sub", uint32(c), uint32(sum), uint32(dt))

		// valid with a2 == nil -> hits!
		putU32(tgtBuf, 12, 0)
		g327LightningSpellTrapEffect(tgtPtr, nil)
		c, sum, dt = g327DmgStats()
		rec32("trap_hit_nil", uint32(c), uint32(sum), uint32(dt))

		// valid with a2 == owner (player vs monster = enemy) -> hits!
		g327ResetDmg()
		g327LightningSpellTrapEffect(tgtPtr, ownerPtr)
		c, sum, dt = g327DmgStats()
		rec32("trap_hit_enemy", uint32(c), uint32(sum), uint32(dt))
	}

	// --- 4. nox_xxx_lightningCanAttackCheck_52FF10 ---
	{
		ownerBuf, freeOwner := alloc.Make([]byte{}, 1024)
		defer freeOwner()
		srcBuf, freeSrc := alloc.Make([]byte{}, 1024)
		defer freeSrc()
		t1Buf, freeT1 := alloc.Make([]byte{}, 1024)
		defer freeT1()
		t2Buf, freeT2 := alloc.Make([]byte{}, 1024)
		defer freeT2()

		ownerPtr := unsafe.Pointer(&ownerBuf[0])
		srcPtr := unsafe.Pointer(&srcBuf[0])
		t1Ptr := unsafe.Pointer(&t1Buf[0])
		t2Ptr := unsafe.Pointer(&t2Buf[0])

		putU32(ownerBuf, 8, 4)
		putU32(ownerBuf, 748, sharedPlrUDPtr)
		putF32(srcBuf, 56, 500.0)
		putF32(srcBuf, 60, 500.0)
		putU32(t1Buf, 8, 2)
		putU32(t1Buf, 748, sharedMonUDPtr)
		putF32(t1Buf, 56, 530.0)
		putF32(t1Buf, 60, 500.0)
		putU32(t2Buf, 8, 2)
		putU32(t2Buf, 748, sharedMonUDPtr)
		putF32(t2Buf, 56, 510.0)
		putF32(t2Buf, 60, 500.0)

		// Target already in array -> skip
		*memmap.PtrUint32(0x5D4594, 2487844) = uint32(uintptr(t1Ptr))
		g327SetLightningGlobals(uint32(uintptr(ownerPtr)), 1, 0, 90000.0)
		g327LightningCanAttackCheck(t1Ptr, srcPtr)
		tgt, dist := g327GetLightningTarget()
		rec32("can_inarr", tgt, math.Float32bits(dist))

		// Not in array, t1 selected, then closer t2 replaces it
		g327SetLightningGlobals(uint32(uintptr(ownerPtr)), 0, 0, 90000.0)
		g327LightningCanAttackCheck(t1Ptr, srcPtr)
		tgt1, dist1 := g327GetLightningTarget()
		g327LightningCanAttackCheck(t2Ptr, srcPtr)
		tgt2, dist2 := g327GetLightningTarget()
		rec32("can_closer", boolU32(tgt1 == uint32(uintptr(t1Ptr))), math.Float32bits(dist1), boolU32(tgt2 == uint32(uintptr(t2Ptr))), math.Float32bits(dist2))

		// Target == owner / target == source / non-enemy / sub&0x8000 / flags2&0x8020
		g327SetLightningGlobals(uint32(uintptr(ownerPtr)), 0, 0, 90000.0)
		g327LightningCanAttackCheck(ownerPtr, srcPtr)
		g327LightningCanAttackCheck(srcPtr, srcPtr)
		putU32(t1Buf, 12, 0x8000)
		g327LightningCanAttackCheck(t1Ptr, srcPtr)
		putU32(t1Buf, 12, 0)
		putU32(t1Buf, 16, 0x20)
		g327LightningCanAttackCheck(t1Ptr, srcPtr)
		tgt3, _ := g327GetLightningTarget()
		rec32("can_skips", tgt3)
	}

	// --- 5. nox_xxx_onFrameLightning_52F8A0 ---
	{
		spBuf, freeSp := alloc.Make([]byte{}, 256)
		defer freeSp()
		casterBuf, freeCaster := alloc.Make([]byte{}, 1024)
		defer freeCaster()
		udBuf, freeUD := alloc.Make([]byte{}, 2560)
		defer freeUD()
		plBuf, freePl := alloc.Make([]byte{}, 2560)
		defer freePl()
		wandBuf, freeWand := alloc.Make([]byte{}, 1024)
		defer freeWand()
		wandDataBuf, freeWandData := alloc.Make([]byte{}, 256)
		defer freeWandData()

		spPtr := unsafe.Pointer(&spBuf[0])
		casterPtr := unsafe.Pointer(&casterBuf[0])
		udPtr := uintptr(unsafe.Pointer(&udBuf[0]))
		plPtr := uintptr(unsafe.Pointer(&plBuf[0]))
		wandPtr := uintptr(unsafe.Pointer(&wandBuf[0]))
		wandDataPtr := uintptr(unsafe.Pointer(&wandDataBuf[0]))

		// Create 5 enemy monsters and register them in s.Map so unitsGetInCircle finds them.
		var enemies [5][]byte
		var freeEnemies [5]func()
		var enemyPtrs [5]unsafe.Pointer
		coords := [5][2]float32{
			{540, 500},
			{580, 500},
			{540, 540},
			{620, 500},
			{540, 580},
		}
		for i := 0; i < 5; i++ {
			enemies[i], freeEnemies[i] = alloc.Make([]byte{}, 1024)
			defer freeEnemies[i]()
			enemyPtrs[i] = unsafe.Pointer(&enemies[i][0])
			putU32(enemies[i], 8, uint32(object.ClassMonster))
			putU32(enemies[i], 748, sharedMonUDPtr)
			putF32(enemies[i], 56, coords[i][0])
			putF32(enemies[i], 60, coords[i][1])
			putU32(enemies[i], 716, g327DamageCbPtr())
			s.Map.AddObjectToIndex((*server.Object)(enemyPtrs[i]))
		}

		// Setup caster (player)
		putU32(casterBuf, 8, uint32(object.ClassPlayer))
		putF32(casterBuf, 56, 500.0)
		putF32(casterBuf, 60, 500.0)
		putU32(casterBuf, 748, uint32(udPtr))
		putU32(udBuf, 276, uint32(plPtr))
		plBuf[2064] = 1
		putU16(udBuf, 136, 10) // curMana
		putU16(udBuf, 138, 10) // oldMana (offset 138)
		putU16(udBuf, 140, 20) // maxMana
		putU32(wandBuf, 736, uint32(wandDataPtr))

		// Case A: source+16 == 0 and source+20 == 0 -> returns 1
		clear(spBuf)
		rec32("lt_null", uint32(g327OnFrameLightning(spPtr)))

		// Case B: source+16 has buff 8 -> returns 1
		putU32(spBuf, 16, uint32(uintptr(casterPtr)))
		putU32(casterBuf, 360, 1<<8) // buffs bit 8
		rec32("lt_buff8", uint32(g327OnFrameLightning(spPtr)))
		putU32(casterBuf, 360, 0)

		// Case C: trap (source+20 != 0) -> calls trap effect on enemies in circle, returns 1
		putU32(spBuf, 20, 1)
		putF32(spBuf, 28, 500.0)
		putF32(spBuf, 32, 500.0)
		g327ResetDmg()
		rTrap := g327OnFrameLightning(spPtr)
		c, sum, dt := g327DmgStats()
		rec32("lt_trap", uint32(rTrap), uint32(c), uint32(sum), uint32(dt))
		putU32(spBuf, 20, 0)

		// Case D: player with 0 old mana -> returns 1
		putU16(udBuf, 138, 0)
		rec32("lt_nomana", uint32(g327OnFrameLightning(spPtr)))
		putU16(udBuf, 138, 10)

		// Case E: no target in range (far away) -> cleans up old rays, returns 0
		s.SetFrame(10)
		putU32(spBuf, 60, 10)
		putU32(spBuf, 8, 1)
		putF32(spBuf, 28, 100.0)
		putF32(spBuf, 32, 100.0)
		putF32(casterBuf, 56, 100.0)
		putF32(casterBuf, 60, 100.0)
		rec32("lt_notgt", uint32(g327OnFrameLightning(spPtr)))

		// Case F: spellLevel 5 with 5 enemies in circle, player mana path!
		putF32(spBuf, 28, 500.0)
		putF32(spBuf, 32, 500.0)
		putF32(casterBuf, 56, 500.0)
		putF32(casterBuf, 60, 500.0)
		putU32(spBuf, 8, 5) // spellLevel 5
		putU32(spBuf, 60, 10)
		putU32(spBuf, 72, 0) // no wand
		putU32(spBuf, 76, 0) // frac damage
		putU16(udBuf, 136, 5)
		putU16(udBuf, 138, 5)
		s.SetFrame(10) // 10 % (30/3) == 0 -> triggers audio!
		g327ResetDmg()
		rL5a := g327OnFrameLightning(spPtr)
		c1, sum1, dt1 := g327DmgStats()
		rec32("lt_l5a", uint32(rL5a), uint32(c1), uint32(sum1), uint32(dt1), getU32(spBuf, 68), getU32(spBuf, 76))

		// Second tick: exercises source+104 vs source+108 matching/freeing AND preferred target (ud+288)!
		putU32(udBuf, 288, uint32(uintptr(enemyPtrs[0])))
		s.SetFrame(11)
		g327ResetDmg()
		rL5b := g327OnFrameLightning(spPtr)
		c2, sum2, dt2 := g327DmgStats()
		rec32("lt_l5b", uint32(rL5b), uint32(c2), uint32(sum2), uint32(dt2), getU32(spBuf, 68), getU32(spBuf, 76))

		// Third tick with level 1 -> fewer rays than previous tick, exercises trailing j stop loop!
		putU32(spBuf, 8, 1)
		putU32(udBuf, 288, 0)
		s.SetFrame(12)
		rL1 := g327OnFrameLightning(spPtr)
		rec32("lt_l1_shrink", uint32(rL1))

		// Fourth tick far away -> exercises cleanup loop with existing rays in source+104!
		putF32(spBuf, 28, 100.0)
		putF32(spBuf, 32, 100.0)
		putF32(casterBuf, 56, 100.0)
		putF32(casterBuf, 60, 100.0)
		s.SetFrame(13)
		rec32("lt_cleanup", uint32(g327OnFrameLightning(spPtr)))

		// Case G: wand charges (source+72 != 0): 2 -> 1 (returns 0), 1 -> 0 (returns 1), 0 -> returns 1
		putF32(spBuf, 28, 500.0)
		putF32(spBuf, 32, 500.0)
		putF32(casterBuf, 56, 500.0)
		putF32(casterBuf, 60, 500.0)
		putU32(spBuf, 72, uint32(wandPtr))
		wandDataBuf[108] = 2
		wandDataBuf[109] = 4
		s.SetFrame(14)
		putU32(spBuf, 60, 14)
		rW1 := g327OnFrameLightning(spPtr)
		rec32("lt_wand1", uint32(rW1), uint32(wandDataBuf[108]), getU32(wandDataBuf, 112))

		rW2 := g327OnFrameLightning(spPtr)
		rec32("lt_wand2", uint32(rW2), uint32(wandDataBuf[108]), getU32(wandDataBuf, 112))

		rW3 := g327OnFrameLightning(spPtr)
		rec32("lt_wand3", uint32(rW3), uint32(wandDataBuf[108]))

		// Case H: player mana reaches 0 -> returns 1
		putU32(spBuf, 72, 0)
		putU16(udBuf, 136, 1)
		putU16(udBuf, 138, 1)
		rMana0 := g327OnFrameLightning(spPtr)
		rec32("lt_mana0", uint32(rMana0))
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	const want = "52474cfa9567ee752fafb02057bc26347dee5a15"
	if got != want {
		t.Fatalf("327 hash mismatch: got %s, want %s", got, want)
	}
}

func boolU32(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}
