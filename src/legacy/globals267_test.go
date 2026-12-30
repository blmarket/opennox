package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of tradable ankh drops, unit health adjustment/max, spell buff
// clearing and ticking, monster melee/mimic/zombie checks, monster spell and missile config
// parsing, ray tracing, push object update, elevator and elevator shaft updates, phantom player
// update, anti-spell missile search, magic missile homing update, teleport/invisible pentagram
// updates, and blow object update. The expected values are those of the original C code.

func TestHealthBuffsMonsterElevatorsPentagrams(t *testing.T) {
	s := newTestServer(t)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)

	var moveCalls []any
	oldMove := Nox_xxx_unitMove_4E7010
	t.Cleanup(func() {
		Nox_xxx_unitMove_4E7010 = oldMove
		s.Walls.Free()
		s.Map.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		testDeleted, testDamages = nil, nil
	})

	trig := cmemmap(0x587000, 194136, 2048).restored(t)
	_ = cmemmap(0x587000, 194136+8*512, 8).restored(t)
	for i := 0; i < 256; i++ {
		ang := float64(i) * 2 * math.Pi / 256.0
		trig.set32(8*i, math.Float32bits(float32(math.Cos(ang))))
		trig.set32(8*i+4, math.Float32bits(float32(math.Sin(ang))))
	}
	dirTbl := cmemmap(0x587000, 192088, 32).restored(t)
	neg10 := ^uint32(9)
	dirTbl.set32(0, 10)
	dirTbl.set32(4, neg10)
	dirTbl.set32(8, 10)
	dirTbl.set32(12, 10)
	dirTbl.set32(16, neg10)
	dirTbl.set32(20, neg10)
	dirTbl.set32(24, neg10)
	dirTbl.set32(28, 10)
	_ = cmemmap(0x581450, 10176, 8).restored(t)
	*(*float64)(memmap.PtrOff(0x581450, 10176)) = 0.001
	_ = cmemmap(0x587000, 55744, 4).restored(t)
	_ = cmemmap(0x5D4594, 527672, 4).restored(t)
	*memmap.PtrPtr(0x587000, 55744) = memmap.PtrOff(0x5D4594, 527672)
	_ = cmemmap(0x5D4594, 2488532, 8).restored(t)
	*memmap.PtrUint32(0x5D4594, 2488532) = 55
	*memmap.PtrUint32(0x5D4594, 2488536) = 56
	_ = cmemmap(0x5D4594, 2488668, 8).restored(t)

	obj := newObject(t)
	ud := newCmem(t, 2400)
	def := newCmem(t, 300)
	hp := newCmem(t, 32)
	pl := newCmem(t, 4800)
	other := newObject(t)
	otherUD := newCmem(t, 2400)
	otherHP := newCmem(t, 32)
	buf := newObject(t)
	out := newCmem(t, 256)
	mems := testMems{obj, ud, def, hp, pl, other, otherUD, otherHP, buf, out}
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, pos types.Pointf) {
		moveCalls = append(moveCalls, mems.ref(uint32(uintptr(unsafe.Pointer(a1)))), math.Float32bits(pos.X), math.Float32bits(pos.Y))
	}

	setF32 := func(m cmem, off int, v float32) {
		m.set32(off, math.Float32bits(v))
	}

	var res []any
	for seed := uint64(0); seed < 25; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetTickRate(30)
		setGameFlags(t, noxflags.GameFlag(0))
		noxflags.UnsetEngine(noxflags.EngineGodMode)
		net.reset(t, r)
		nl.take()
		snd.evs = snd.evs[:0]
		moveCalls = moveCalls[:0]
		testDeleted, testDamages = nil, nil

		clear(obj)
		clear(ud)
		clear(def)
		clear(hp)
		clear(pl)
		clear(other)
		clear(otherUD)
		clear(otherHP)
		clear(buf)
		clear(out)
		setObjServer(t, obj, s)
		setObjServer(t, other, s)
		setObjServer(t, buf, s)

		obj.setPtr(748, ud)
		ud.setPtr(484, def)
		ud.setPtr(276, pl)
		other.setPtr(748, otherUD)
		other.setPtr(556, otherHP)

		// 1. nox_xxx_dropAnkhTradable_4EE370
		rDrop := ctest_nox_xxx_dropAnkhTradable_4EE370((*nox_object_t)(intPtr(obj.addr(0))), (*nox_object_t)(intPtr(other.addr(0))), (*float2)(buf.ptr(0)))
		res = append(res, rDrop)

		// 2. nox_xxx_unitAdjustHP_4EE460
		noxflags.SetGame(0x4000000)
		ctest_nox_xxx_unitAdjustHP_4EE460((*nox_object_t)(obj.ptr(0)), 10)
		noxflags.UnsetGame(0x4000000)
		obj.set32(556, 0)
		ctest_nox_xxx_unitAdjustHP_4EE460((*nox_object_t)(obj.ptr(0)), 10)
		obj.setPtr(556, hp)
		hp.set16(0, 100)
		hp.set16(4, 100)
		ctest_nox_xxx_unitAdjustHP_4EE460((*nox_object_t)(obj.ptr(0)), 10)
		res = append(res, hp.u16(0))

		hp.set16(0, 50)
		hp.set16(4, 100)
		obj.set32(8, 4)
		ctest_nox_xxx_unitAdjustHP_4EE460((*nox_object_t)(obj.ptr(0)), 20+int32(seed%10))
		res = append(res, hp.u16(0))

		obj.set32(8, 2)
		obj.set32(508, 0)
		ctest_nox_xxx_unitAdjustHP_4EE460((*nox_object_t)(obj.ptr(0)), 50)
		res = append(res, hp.u16(0))

		// 3. nox_xxx_updateBlow_53C160
		dirTbl.set32(0, 10)
		dirTbl.set32(4, neg10)
		obj.set32(16, 0)
		ctest_nox_xxx_updateBlow_53C160(obj.addr(0))
		obj.set32(16, 0x1000000)
		setF32(obj, 56, 500.0)
		setF32(obj, 60, 500.0)
		for dir := uint16(0); dir < 4; dir++ {
			obj.set16(124, dir)
			ctest_nox_xxx_updateBlow_53C160(obj.addr(0))
		}

		// 4. nox_xxx_unitHPsetOnMax_4EE6F0
		ctest_nox_xxx_unitHPsetOnMax_4EE6F0(0)
		obj.set32(556, 0)
		ctest_nox_xxx_unitHPsetOnMax_4EE6F0(obj.addr(0))
		obj.setPtr(556, hp)
		hp.set16(0, 10)
		hp.set16(2, 10)
		hp.set16(4, 95)
		obj.set32(8, 4)
		ctest_nox_xxx_unitHPsetOnMax_4EE6F0(obj.addr(0))
		res = append(res, hp.u16(0), hp.u16(2))
		hp.set16(0, 10)
		obj.set32(8, 2)
		ctest_nox_xxx_unitHPsetOnMax_4EE6F0(obj.addr(0))
		res = append(res, hp.u16(0), hp.u16(2))

		// 5. nox_xxx_spellBuffOff_4FF5B0 & 7. sub_5341D0
		obj.set32(340, 0)
		rBuff0 := ctest_nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(obj.ptr(0)), 0)
		obj.set32(340, (1<<0)|(1<<16)|(1<<30)|(1<<23))
		obj.set16(344+2*0, 50)
		obj.set8(408+0, 3)
		obj.set16(344+2*16, 50)
		obj.set16(344+2*30, 50)
		rBuff16 := ctest_nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(obj.ptr(0)), 16)
		rBuff30 := ctest_nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(obj.ptr(0)), 30)
		r5341D0 := ctest_sub_5341D0((*nox_object_t)(intPtr(obj.addr(0))))
		res = append(res, rBuff0, rBuff16, rBuff30, r5341D0, obj.u32(340), obj.u16(344), obj[408])

		// 6. nox_xxx_updateUnitBuffs_4FF620
		obj.set32(340, 0)
		ctest_nox_xxx_updateUnitBuffs_4FF620((*nox_object_t)(obj.ptr(0)))

		// Set buffs:
		// bit 0: dur=0 (v2 > 0 false)
		// bit 1: dur=2 (v2 > 0 true, !v3 false)
		// bit 2: dur=1 (v2 > 0 true, !v3 true, v1 != 7 && v1 != 16)
		// bit 7: dur=1 (v1 == 7)
		// bit 9: dur=5 (nox_xxx_testUnitBuffs_4FF350(a1, 9) true)
		// bit 16: dur=29 (gameFPS()-1 == 29 -> sound 26, !v3 false)
		obj.set32(16, 0x40)
		setF32(obj, 544, 4.0)
		obj.set32(340, (1<<0)|(1<<1)|(1<<2)|(1<<7)|(1<<9)|(1<<16))
		obj.set16(344+2*0, 0)
		obj.set16(344+2*1, 2)
		obj.set16(344+2*2, 1)
		obj.set16(344+2*7, 1)
		obj.set16(344+2*9, 5)
		obj.set16(344+2*16, 29)
		snd.evs = snd.evs[:0]
		ctest_nox_xxx_updateUnitBuffs_4FF620((*nox_object_t)(obj.ptr(0)))
		res = append(res, obj.u32(340), obj.u32(16), obj.u32(544), obj.u16(344+2*1), obj.u16(344+2*16), snd.take(mems))

		// Now test bit 16 expiring (dur=1) with player (8==4) and non-player (8==2), and bit 9 false
		obj.set32(8, 4)
		obj.set32(16, 0x8000)
		hp.set16(4, 100)
		hp.set16(0, 10)
		obj.set32(340, 1<<16)
		obj.set16(344+2*16, 1)
		snd.evs = snd.evs[:0]
		ctest_nox_xxx_updateUnitBuffs_4FF620((*nox_object_t)(obj.ptr(0)))
		res = append(res, obj.u32(340), obj.u32(524), snd.take(mems))

		obj.set32(8, 2)
		obj.set32(340, 1<<16)
		obj.set16(344+2*16, 1)
		ctest_nox_xxx_updateUnitBuffs_4FF620((*nox_object_t)(obj.ptr(0)))
		res = append(res, obj.u32(340))

		// 8. nox_xxx_monsterCanMelee_534220
		// Branch 1: monsterCanCast true (flag 0x20 at ud+1440)
		ud.set32(1440, 0x20)
		rMeleeCast := ctest_nox_xxx_monsterCanMelee_534220(obj.addr(0))
		// Branch 2: monsterCanCast false, *(a1+12) & 0x10 true, monsterCanShoot true vs false
		ud.set32(1440, 0)
		obj.set32(12, 0x10)
		obj.set32(340, 1<<26) // buff 26 makes monsterCanShoot return 0
		rMeleeNPCNoShoot := ctest_nox_xxx_monsterCanMelee_534220(obj.addr(0))
		obj.set32(340, 0)
		ud.set32(2056, 4) // equip flag for bow
		ud.setPtr(2064, other)
		rMeleeNPCShoot := ctest_nox_xxx_monsterCanMelee_534220(obj.addr(0))
		// Branch 3: *(a1+12) & 0x10 false, def+112 <= 0 vs > 0
		obj.set32(12, 0)
		setF32(def, 112, 0.0)
		rMeleeZero := ctest_nox_xxx_monsterCanMelee_534220(obj.addr(0))
		setF32(def, 112, 25.0)
		rMeleePos := ctest_nox_xxx_monsterCanMelee_534220(obj.addr(0))
		res = append(res, rMeleeCast, rMeleeNPCNoShoot, rMeleeNPCShoot, rMeleeZero, rMeleePos)

		// 9. nox_xxx_monsterMimicCheckMorph_534950
		obj.set32(8, 2)
		setF32(obj, 56, 100.0)
		setF32(obj, 60, 100.0)
		s.SetFrame(200)
		// Case A: v2 == 34 (in first if, v2 != 34 is false)
		ud.set8(544, 0)
		ud.set32(552, 34)
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		// Case B: v2 == 1, ud+1440 & 0x40000 == 0
		ud.set32(552, 1)
		ud.set32(1440, 0)
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		// Case C: v2 == 1, ud+1440 & 0x40000 != 0 -> pushes 61 and 34
		ud.set32(1440, 0x40000)
		snd.evs = snd.evs[:0]
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		res = append(res, ud[544], ud.u32(552+24*1), ud.u32(552+24*2), snd.take(mems))
		// Case D: v2 == 4, distSq > 64.0, ud+1440 & 0x40000 == 0
		ud.set8(544, 0)
		ud.set32(552, 4)
		setF32(ud, 556, 200.0)
		setF32(ud, 560, 100.0)
		ud.set32(1440, 0)
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		// Case E: v2 == 4, distSq <= 64.0 -> goes to else if: test ud+1440 & 0x40000 != 0
		setF32(ud, 556, 102.0)
		setF32(ud, 560, 100.0)
		ud.set32(1440, 0x40000)
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		// Case F: v2 == 0 -> goes to else if: ud+1440 == 0, frame - ud[548] <= fps
		ud.set32(552, 0)
		ud.set32(1440, 0)
		ud.set32(548, 190)
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		// Case G: v2 == 0, ud+1440 == 0, frame - ud[548] > fps -> pushes 61 and 33
		ud.set32(548, 100)
		snd.evs = snd.evs[:0]
		ctest_nox_xxx_monsterMimicCheckMorph_534950((*nox_object_t)(obj.ptr(0)))
		res = append(res, ud[544], ud.u32(552+24*1), ud.u32(552+24*2), snd.take(mems))

		// 10. nox_xxx_mobRaiseZombie_534AB0
		obj.set16(4, 10) // not zombie
		rZomb0 := ctest_nox_xxx_mobRaiseZombie_534AB0(obj.addr(0))
		obj.set16(4, 55) // zombie
		ud.set8(544, 0)
		ud.set32(552, 1) // action != 31
		rZomb1 := ctest_nox_xxx_mobRaiseZombie_534AB0(obj.addr(0))
		ud.set32(552, 31) // action == 31
		obj.set32(16, 0xFFFF)
		hp.set16(0, 10)
		hp.set16(4, 90)
		snd.evs = snd.evs[:0]
		rZomb2 := ctest_nox_xxx_mobRaiseZombie_534AB0(obj.addr(0))
		res = append(res, rZomb0, rZomb1, rZomb2, obj.u32(16), hp.u16(0), ud[544], ud.u32(552+24*1), snd.take(mems))

		// 11. sub_5361B0
		for _, in := range []string{"", "5", "5 2.0", "5 2.0 SPELL_FIREBALL"} {
			clear(buf)
			clear(out)
			copy(buf, in)
			ret := ctest_sub_5361B0(buf.ptr(0), out.addr(0))
			res = append(res, ret, out[:120].clone())
		}

		// 12. sub_536260
		for _, in := range []string{
			"",
			"5",
			"5 Fireball",
			"5 Fireball 0.0",
			"5 Fireball 2.0",
			"5 Fireball 2.0 SINGLE",
			"5 Fireball 2.0 MULTI_SHOT FireballCast",
		} {
			clear(buf)
			clear(out)
			copy(buf, in)
			ret := ctest_sub_536260(buf.ptr(0), out.addr(0))
			res = append(res, ret, out[:120].clone())
		}
		clear(buf)
		setObjServer(t, buf, s)

		// 13. nox_xxx_traceRay_5374B0
		setF32(buf, 0, 100.0)
		setF32(buf, 4, 100.0)
		setF32(buf, 8, 120.0)
		setF32(buf, 12, 120.0)
		rRay := ctest_nox_xxx_traceRay_5374B0((*float4)(buf.ptr(0)))
		res = append(res, rRay)

		// 14. nox_xxx_updatePush_53B030
		ud.setPtr(0, buf)
		setF32(buf, 0, 50.0)
		setF32(ud, 8, 10.0)
		ctest_nox_xxx_updatePush_53B030((*server.Object)(intPtr(obj.addr(0))))
		res = append(res, obj.u32(56))

		// 15. nox_xxx_updateElevatorShaft_53B380 & 16. nox_xxx_fnElevatorShaft_53B410
		ud.set32(4, 0)
		rShaft0 := ctest_nox_xxx_updateElevatorShaft_53B380(obj.addr(0))
		ud.setPtr(4, other)
		setF32(other, 56, 250.0)
		setF32(other, 60, 260.0)
		// state 1, height <= 32, ud[12] != otherUD[12]
		ud.set8(12, 0)
		otherUD.set8(12, 1)
		otherUD.set32(16, 20)
		rShaft1 := ctest_nox_xxx_updateElevatorShaft_53B380(obj.addr(0))
		// state 1, height > 32, ud[12] == otherUD[12]
		otherUD.set32(16, 40)
		rShaft2 := ctest_nox_xxx_updateElevatorShaft_53B380(obj.addr(0))
		// state 3, ud[12] != otherUD[12]
		otherUD.set8(12, 3)
		rShaft3 := ctest_nox_xxx_updateElevatorShaft_53B380(obj.addr(0))
		// state 3, ud[12] == otherUD[12]
		rShaft4 := ctest_nox_xxx_updateElevatorShaft_53B380(obj.addr(0))
		// state 2 (neither 1 nor 3)
		otherUD.set8(12, 2)
		rShaft5 := ctest_nox_xxx_updateElevatorShaft_53B380(obj.addr(0))
		res = append(res, rShaft0, rShaft1, rShaft2, rShaft3, rShaft4, rShaft5, ud[12])

		// nox_xxx_fnElevatorShaft_53B410
		// Set polygon offsets at obj+172+{20..40} so map_57B850 returns 1 when buf is near obj
		setF32(obj, 172+20, 0.0)
		setF32(obj, 172+24, -20.0)
		setF32(obj, 172+28, -20.0)
		setF32(obj, 172+32, 0.0)
		setF32(obj, 172+36, 20.0)
		setF32(obj, 172+40, 20.0)
		// map_57B850 false (buf far from obj)
		setF32(obj, 56, 100.0)
		setF32(obj, 60, 100.0)
		setF32(buf, 56, 300.0)
		setF32(buf, 60, 300.0)
		ctest_nox_xxx_fnElevatorShaft_53B410(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// map_57B850 true, |z + 64 - height| >= 10
		setF32(buf, 56, 100.0)
		setF32(buf, 60, 100.0)
		setF32(buf, 104, 0.0)
		otherUD.set32(16, 20)
		ctest_nox_xxx_fnElevatorShaft_53B410(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// map_57B850 true, |z + 64 - height| < 10
		otherUD.set32(16, 60)
		ctest_nox_xxx_fnElevatorShaft_53B410(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		res = append(res, buf.u32(104), append([]any(nil), moveCalls...))

		// 17. nox_xxx_updateElevator_53B5D0 & 18. nox_xxx_elevatorFn_53B750
		s.SetFrame(200)
		// case 0: flag off, flag on & <= fps, flag on & > fps
		ud.set8(12, 0)
		obj.set32(16, 0)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		obj.set32(16, 0x1000000)
		obj.set32(136, 190)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		obj.set32(136, 100)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		res = append(res, ud[12])

		// case 1: v2 > 20 (with ud+4 != 0), v2 <= 0 (with ud+4 == 0)
		ud.set8(12, 1)
		ud.set32(16, 30)
		ud.setPtr(4, other)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		res = append(res, ud[12], ud.u32(16), obj.u32(16))
		ud.set32(16, 0)
		ud.set32(4, 0)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		res = append(res, ud[12], ud.u32(16), obj.u32(16), obj.u32(136))

		// case 2: flag off, flag on & <= fps, flag on & > fps
		ud.set8(12, 2)
		obj.set32(16, 0)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		obj.set32(16, 0x1000000)
		obj.set32(136, 190)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		obj.set32(136, 100)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		res = append(res, ud[12])

		// case 3: height < 20 (ud+4 == 0), 20 <= height < 32 (ud+4 != 0), height >= 64
		ud.set8(12, 3)
		ud.set32(16, 10)
		ud.set32(4, 0)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		ud.set32(16, 20)
		ud.setPtr(4, other)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		ud.set32(16, 62)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))
		res = append(res, ud[12], ud.u32(16), obj.u32(136))

		// default case
		ud.set8(12, 5)
		ctest_nox_xxx_updateElevator_53B5D0(obj.ptr(0))

		// nox_xxx_elevatorFn_53B750
		// map_57B850 false
		setF32(buf, 56, 300.0)
		setF32(buf, 60, 300.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// map_57B850 true, v3 == 0
		setF32(buf, 56, 100.0)
		setF32(buf, 60, 100.0)
		ud.set32(4, 0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// v3 != 0, |z - height| >= 10
		ud.setPtr(4, other)
		setF32(other, 56, 100.0)
		setF32(other, 60, 100.0)
		ud.set32(16, 50)
		setF32(buf, 104, 0.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// |z - height| < 10, v4 == 3: v3[184] < a1[184], v3[188] < a1[188], both >=
		setF32(buf, 104, 48.0)
		buf.set32(172, 3)
		setF32(other, 184, 10.0)
		setF32(other, 188, 20.0)
		setF32(buf, 184, 15.0)
		setF32(buf, 188, 15.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		setF32(buf, 104, 48.0)
		setF32(other, 184, 20.0)
		setF32(other, 188, 10.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		setF32(buf, 104, 48.0)
		setF32(other, 184, 20.0)
		setF32(other, 188, 20.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// v4 == 2: 2*r > v3[184], 2*r > v3[188], both <=
		setF32(buf, 104, 48.0)
		buf.set32(172, 2)
		setF32(buf, 176, 12.0) // 2*r = 24
		setF32(other, 184, 20.0)
		setF32(other, 188, 30.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		setF32(buf, 104, 48.0)
		setF32(other, 184, 30.0)
		setF32(other, 188, 20.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		setF32(buf, 104, 48.0)
		setF32(other, 184, 30.0)
		setF32(other, 188, 30.0)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		// v4 == 1 (neither 2 nor 3)
		setF32(buf, 104, 48.0)
		buf.set32(172, 1)
		ctest_nox_xxx_elevatorFn_53B750(buf.addr(0), (*server.Object)(intPtr(obj.addr(0))))
		res = append(res, buf.u32(104), append([]any(nil), moveCalls...))

		// 19. nox_xxx_updatePhantomPlayer_53B860
		ud.setPtr(0, other)
		setF32(ud, 4, 100.0)
		setF32(ud, 8, 100.0)
		setF32(other, 56, 120.0)
		setF32(other, 60, 130.0)
		other.set16(124, 200) // 200 + 128 = 328 >= 256 -> wraps to 72
		ctest_nox_xxx_updatePhantomPlayer_53B860(obj.addr(0))
		res = append(res, obj.u32(64), obj.u32(68), obj.u16(126))
		other.set16(124, 50) // 50 + 128 = 178 < 256
		ctest_nox_xxx_updatePhantomPlayer_53B860(obj.addr(0))
		res = append(res, obj.u16(126))
		setF32(other, 56, 1000.0) // distSq > 160000 -> delete
		ctest_nox_xxx_updatePhantomPlayer_53B860(obj.addr(0))
		res = append(res, obj.u32(20))
		obj.set32(20, 0)

		// 20. sub_53BD10
		// a1+16 & 0x20 != 0
		other.set32(16, 0x20)
		ctest_sub_53BD10(other.addr(0), obj.addr(0))
		// a1+8 & 1 != 0 && a1+12 & 2 == 0
		other.set32(16, 0)
		other.set32(8, 1)
		other.set32(12, 0)
		ctest_sub_53BD10(other.addr(0), obj.addr(0))
		// a1+8 & 1 != 0 && a1+12 & 2 != 0, a2 == a1
		other.set32(12, 2)
		ctest_sub_53BD10(other.addr(0), other.addr(0))
		// a1+8 & 1 == 0, a2+508 != 0 && hasThatParent true
		other.set32(8, 0)
		obj.setPtr(508, buf)
		other.setPtr(508, buf)
		ctest_sub_53BD10(other.addr(0), obj.addr(0))
		// a2+508 != 0 && hasThatParent false, unitCanInteractWith false (ENCHANT_BLINDED = 1<<2 on a2)
		other.set32(508, 0)
		obj.set32(340, 1<<2)
		ctest_sub_53BD10(other.addr(0), obj.addr(0))
		// a2+508 == 0, unitCanInteractWith true, v4 >= minDist vs v4 < minDist
		obj.set32(340, 0)
		obj.set32(508, 0)
		other.set32(16, 0)
		setF32(obj, 56, 100.0)
		setF32(obj, 60, 100.0)
		setF32(other, 56, 110.0)
		setF32(other, 60, 110.0)
		*memmap.PtrFloat32(0x5D4594, 2488672) = 10.0
		*memmap.PtrUint32(0x5D4594, 2488668) = 0
		ctest_sub_53BD10(other.addr(0), obj.addr(0))
		*memmap.PtrFloat32(0x5D4594, 2488672) = 1000.0
		ctest_sub_53BD10(other.addr(0), obj.addr(0))
		res = append(res, math.Float32bits(*memmap.PtrFloat32(0x5D4594, 2488672)), *memmap.PtrUint32(0x5D4594, 2488668) == uint32(other.addr(0)))

		// 21. nox_xxx_updateMagicMissile_53BDA0
		obj.setPtr(748, ud)
		ud.setPtr(0, other)
		obj.set32(696, uint32(uintptr(ctestFuncSub549E70)))
		// *v1 has 0x20 at +16 -> calls *(a1+696)
		other.set32(16, 0x20)
		rMM0 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		// *v1 not 0x20, frame - a1[128] > 3*fps -> calls *(a1+696)
		other.set32(16, 0)
		s.SetFrame(200)
		obj.set32(128, 0)
		rMM1 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		// v3 != 0 with 0x20, with 0x8000, and with 0; frame & 7 != 0 vs == 0
		obj.set32(128, 190)
		s.SetFrame(201) // frame & 7 != 0
		ud.setPtr(4, buf)
		buf.set32(16, 0x20)
		obj.set16(126, 10)
		setF32(obj, 544, 5.0)
		rMM2 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		ud.setPtr(4, buf)
		buf.set32(16, 0x8000)
		rMM3 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		// frame & 7 == 0, spellFlySearchTarget returns curTarg (other has class 4, otherUD+288 = buf, buf has class 0x4000000)
		s.SetFrame(200)
		other.set32(8, 4)
		otherUD.setPtr(288, buf)
		buf.set32(8, 0x4000000)
		buf.set32(16, 0)
		// Case where v5 == *(a1+508)
		obj.setPtr(508, buf)
		ud.set32(4, 0)
		rMM4 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		// Case where v5 != *(a1+508), and v6 != 0: test turn +42 (<256 and >=256) and -42 (>=0 and <0)
		obj.set32(508, 0)
		setF32(obj, 56, 100.0)
		setF32(obj, 60, 100.0)
		setF32(buf, 56, 100.0)
		setF32(buf, 60, 200.0) // dy > 0, dx == 0
		obj.set16(126, 0)      // cos(0)=1 -> dy*cos - dx*sin > 0 -> +42 (<256)
		rMM5 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		obj.set16(126, 512) // +42 -> 554 >= 256 (loops twice: 298 -> 42)
		*memmap.PtrFloat32(0x587000, 194136+8*512) = 1.0
		*memmap.PtrFloat32(0x587000, 194140+8*512) = 0.0
		rMM6 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		setF32(buf, 56, 100.0)
		setF32(buf, 60, 50.0) // dy < 0, dx == 0
		obj.set16(126, 60)    // cos(60)>0 -> dy*cos < 0 -> -42 (18 >= 0)
		rMM7 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		obj.set16(126, ^uint16(255)) // -256 - 42 = -298 < 0 (loops twice: -42 -> 214)
		*memmap.PtrFloat32(0x587000, 194136-8*256) = 1.0
		*memmap.PtrFloat32(0x587000, 194140-8*256) = 0.0
		rMM8 := ctest_nox_xxx_updateMagicMissile_53BDA0(obj.addr(0))
		res = append(res, rMM0, rMM1, rMM2, rMM3, rMM4, rMM5, rMM6, rMM7, rMM8)

		// 22. nox_xxx_updateTeleportPentagram_53BEF0 & 23. nox_xxx_fnPentagramTeleport_53C060
		// *v1 == 0, v1[20] != 0 vs == 0, v1+4 == 0 vs != 0 (with v1+12 == 0, != 0 & flag off, != 0 & flag on)
		clear(ud)
		ud.set8(0, 0)
		ud.set8(20, 1)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set32(4, 1)
		ud.set32(12, 0)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set32(4, 1)
		ud.setPtr(12, other)
		obj.set32(16, 0)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set32(4, 1)
		obj.set32(16, 0x1000000)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		res = append(res, ud[0], otherUD[0])

		// *v1 == 1: v1[9] != v1[8], v1[9] == v1[8] (v1[20] != 9 vs == 9);
		// second block: v1[8] == 0 (v1[20] != 8 vs == 8 with v1+12 == 0 vs != 0), v1[8] == 1, v1[8] == 4
		ud.set8(0, 1)
		ud.set8(8, 2)
		ud.set8(9, 0)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(8, 0)
		ud.set8(9, 0)
		ud.set8(20, 6) // increments to 7 (!= 8)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(9, 0)
		ud.set8(20, 7) // increments to 8 (== 8), with v1+12 == 0
		ud.set32(12, 0)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(9, 0)
		ud.set8(20, 7) // increments to 8 (== 8), with v1+12 != 0
		ud.setPtr(12, other)
		rPentTarg := ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(9, 0)
		ud.set8(20, 8) // increments to 9 -> v1[20]=1, v1[8]=1
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(8, 3)
		ud.set8(9, 3)
		ud.set8(20, 8) // increments to 9 -> v1[8]=4 -> resets *v1 = 0
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		res = append(res, rPentTarg == other.addr(0), ud[0], ud[8], ud[20])

		// *v1 == 2: v1[8] < 4 vs >= 4; and *v1 == 3 (> 2u)
		ud.set8(0, 2)
		ud.set8(8, 1)
		ud.set8(9, 0)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(8, 4)
		ud.set8(9, 0)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		ud.set8(0, 3)
		ctest_nox_xxx_updateTeleportPentagram_53BEF0(obj.addr(0))
		res = append(res, ud[0])

		// nox_xxx_fnPentagramTeleport_53C060
		setF32(other, 8, float32(0x20000))
		ctest_nox_xxx_fnPentagramTeleport_53C060(other.ptr(0), buf.addr(0))
		other.set32(8, 0)
		setF32(buf, 0, 150.0)
		setF32(buf, 4, 160.0)
		ctest_nox_xxx_fnPentagramTeleport_53C060(other.ptr(0), buf.addr(0))
		res = append(res, other.u32(56), other.u32(60))

		// 24. nox_xxx_updateInvisiblePentagram_53C0C0 & 25. sub_53C140
		ud.set32(4, 0)
		rInv0 := ctest_nox_xxx_updateInvisiblePentagram_53C0C0(obj.addr(0))
		ud.set32(4, 1)
		ud.set32(12, 0)
		rInv1 := ctest_nox_xxx_updateInvisiblePentagram_53C0C0(obj.addr(0))
		ud.set32(4, 1)
		ud.setPtr(12, other)
		obj.set32(16, 0)
		rInv2 := ctest_nox_xxx_updateInvisiblePentagram_53C0C0(obj.addr(0))
		ud.set32(4, 1)
		obj.set32(16, 0x1000000)
		rInv3 := ctest_nox_xxx_updateInvisiblePentagram_53C0C0(obj.addr(0))
		res = append(res, rInv0 == obj.addr(0), rInv1 == obj.addr(0), rInv2 == obj.addr(0), rInv3 == obj.addr(0), ud.u32(4))

		// sub_53C140
		setF32(other, 8, float32(0x20000))
		ctest_sub_53C140(other.ptr(0), buf.addr(0))
		other.set32(8, 0)
		setF32(buf, 0, 170.0)
		setF32(buf, 4, 180.0)
		ctest_sub_53C140(other.ptr(0), buf.addr(0))
		res = append(res, other.u32(56), other.u32(60))
	}
	require.Equal(t, "63317e340e0bed1ead55fa799a35c08c3f32823e", hashResults(res...))
}
