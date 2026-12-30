package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

var testCollideLog269 = server.NewCollide("test_collide_269", func(a, b *server.Object, c *types.Pointf) int {
	if ctest180_cb5_n < 64 {
		ctest180_cb5_log[ctest180_cb5_n] = [5]int32{
			int32(uintptr(a.CObj())),
			int32(uintptr(b.CObj())),
			int32(uintptr(unsafe.Pointer(c))),
			0,
			0,
		}
	}
	ctest180_cb5_n++
	return 0
})

// Unit tests of Batch 269 functions in GAME5.c: monster confuse/retreat/escort/dodgeable/idle AI
// actions, shape point check, collision hash/dispatch, gate rotation update, monster
// strike/die/dead function table loaders, monster melee strikes (default, scorpion, vile zombie,
// area damage, wasp, ghost, spider, spitting spider), bomber explosion, and monster weapon drops.

func (s *testServer) Sub_50B810(obj *server.Object, pos *types.Pointf) bool {
	x := int(float64(pos.X) / 23)
	y := int(float64(pos.Y) / 23)
	if s.s.AI.Paths.CheckIndexFlags(obj, x, y) {
		return false
	}
	return s.s.AI.Paths.Nox_xxx_pathfind_preCheckWalls2_50B8A0(obj, x, y)
}

func TestMonsterActionsCollisionsStrikesDeaths(t *testing.T) {
	s := newTestServer(t)
	newServerObjs(t, s, 5000)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	oldWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return false }
	t.Cleanup(func() {
		GetDoDamageWalls = oldWalls
		s.Spells.Dur.List = nil
		s.AI.StackChanged = false
		s.Walls.Free()
		s.Map.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		testDeleted, testDamages = nil, nil
	})

	setTestSpells(t, s, spell.ID(1), spell.ID(24), spell.ID(41), spell.ID(127))
	s.Spells.DefByInd(1).Def.Flags = 16

	// Direction octant table for nox_server_testTwoPointsAndDirection_4E6E50.
	cvar(ctestvar_dword_5d4594_1565628()).restored(t)
	cvar(ctestvar_dword_5d4594_1565632()).restored(t)
	cmemmap(0x5D4594, 1565636, 24).restored(t)
	cmemmap(0x5D4594, 1567708, 4).restored(t)
	dirTab := cmemmap(0x587000, 202504, 4*9*16).restored(t)

	// Tile grid for nox_xxx_tileNFromPoint_411160: 128 row pointers, rows of 8 cells of 44 bytes.
	tileGridPtr := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	tileRowPtrs := newCmem(t, 128*4)
	tileRowCells := newCmem(t, 8*44)
	for i := 0; i < 128; i++ {
		tileRowPtrs.setPtr(4*i, tileRowCells)
	}
	tileGridPtr.setPtr(0, tileRowPtrs)

	// Direction vector table at (0x587000, 194136) (256 entries of float2).
	dirVecs := cmemmap(0x587000, 194136, 256*8).restored(t)
	for i := 0; i < 256; i++ {
		ang := float64(i) * (2 * math.Pi / 256)
		dirVecs.set32(8*i, math.Float32bits(float32(math.Cos(ang))))
		dirVecs.set32(8*i+4, math.Float32bits(float32(math.Sin(ang))))
	}

	// Collision hash table and allocator globals.
	hitBuckets := cmemmap(0x5D4594, 2490520, 256*4).restored(t)
	hitList := cvar(ctestvar_dword_5d4594_2491544()).restored(t)
	hitAllocVar := cvar(ctestvar_nox_alloc_hit_2491548()).restored(t)
	hitAlloc := alloc.NewClass("TestHits", 28, 2)
	t.Cleanup(hitAlloc.Free)

	// Gate rotation linked list head.
	gateList := cvar(ctestvar_dword_5d4594_2491552()).restored(t)

	// Strike/die/dead function tables in 0x587000.
	strikeTab := cmemmap(0x587000, 287096, 32).restored(t)
	deadTab := cmemmap(0x587000, 287192, 32).restored(t)
	dieTab := cmemmap(0x587000, 287280, 32).restored(t)
	strNull := newCmem(t, 8)
	copy(strNull, "NULL\x00")
	strFn0 := newCmem(t, 16)
	copy(strFn0, "FirstFn\x00")
	strFn1 := newCmem(t, 16)
	copy(strFn1, "SecondFn\x00")
	strFnMissing := newCmem(t, 16)
	copy(strFnMissing, "MissingFn\x00")

	// Strike globals in 0x5D4594 and 0x587000.
	_ = cmemmap(0x587000, 287328, 4).restored(t)
	*memmap.PtrFloat32(0x587000, 287328) = 10.0
	_ = cmemmap(0x5D4594, 2489444, 12).restored(t)
	_ = cmemmap(0x5D4594, 2491556, 32).restored(t)

	cb5 := uint32(uintptr(ctest180Callback5()))

	u1, ud1 := newTestMonster(t)
	u2, ud2 := newTestMonster(t)
	u3, ud3 := newTestMonster(t)
	mems := testMems{u1, ud1, u2, ud2, u3, ud3}
	setObjServer(t, u1, s)
	setObjServer(t, u2, s)
	setObjServer(t, u3, s)

	hp1 := newCmem(t, 32)
	hp2 := newCmem(t, 32)
	def1 := newCmem(t, 256)
	sndSet := newCmem(t, 32)
	pt1 := newCmem(t, 16)
	gate1 := newCmem(t, 48)
	gate2 := newCmem(t, 48)
	pi := newCmem(t, ctestPlayerSize)

	var res []any
	for seed := uint64(0); seed < 360; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		nl.take()
		s.AI.StackChanged = false
		s.AI.Paths.ResetIndex()
		s.Map.Init()
		s.Walls.Reset()
		hitAlloc.FreeAllObjects()
		hitAllocVar.set32(0, uint32(uintptr(hitAlloc.UPtr())))
		hitList.set32(0, 0)
		clear(hitBuckets)
		gateList.set32(0, 0)
		clear(tileRowCells)
		s.SetFrame(200)
		s.SetTickRate(30)
		s.Rand.Logic.Reset(r.IntN(1 << 16))
		setGameFlags(t, 0)
		_ = ctest180Callback5Log()

		clear(u1)
		clear(ud1)
		clear(u2)
		clear(ud2)
		clear(u3)
		clear(ud3)
		clear(hp1)
		clear(hp2)
		clear(def1)
		clear(sndSet)
		clear(pt1)
		clear(gate1)
		clear(gate2)
		clear(pi)
		setObjServer(t, u1, s)
		setObjServer(t, u2, s)
		setObjServer(t, u3, s)

		u1.set16(4, 1)
		u2.set16(4, 1)
		u3.set16(4, 1)
		u1.setPtr(748, ud1)
		u1.setPtr(556, hp1)
		ud1.setPtr(484, def1)
		ud1.setPtr(276, pi)
		u2.setPtr(748, ud2)
		u2.setPtr(556, hp2)
		ud2.setPtr(484, def1)
		ud2.setPtr(276, pi)
		u3.setPtr(748, ud3)
		pi[2064] = 1

		k := int(seed % 30)
		var ret any
		switch k {
		case 0: // nox_xxx_mobActionConfuse_545140
			sub := int(seed/30) % 6
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // randomInt(0, 100) >= 15 (seed logic reset or loop)
				for i := 0; i < 10; i++ {
					s.Rand.Logic.Reset(i)
					_ = ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
				}
			case 1: // canMelee true (def[112] > 0), !canShoot (def[148] == 0)
				def1.set32(112, math.Float32bits(20))
				def1[148] = 0
				for i := 0; i < 20; i++ {
					ud1[544] = 0
					s.Rand.Logic.Reset(i)
					_ = ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
				}
			case 2: // canMelee true, canShoot true (def[148] == 1), both rand < 50 and >= 50, stack room
				def1.set32(112, math.Float32bits(20))
				def1[148] = 1
				for i := 0; i < 40; i++ {
					ud1[544] = 0
					s.Rand.Logic.Reset(i)
					_ = ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
				}
			case 3: // canMelee true, canShoot true, stack full (v1 == 0)
				def1.set32(112, math.Float32bits(20))
				def1[148] = 1
				for i := 0; i < 40; i++ {
					ud1[544] = 23
					s.Rand.Logic.Reset(i)
					_ = ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
				}
			case 4: // !canMelee (def[112] == 0), !canShoot (def[148] == 0)
				def1.set32(112, 0)
				def1[148] = 0
				for i := 0; i < 20; i++ {
					s.Rand.Logic.Reset(i)
					_ = ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
				}
			case 5: // !canMelee, canShoot true
				def1.set32(112, 0)
				def1[148] = 1
				for i := 0; i < 20; i++ {
					ud1[544] = 0
					s.Rand.Logic.Reset(i)
					_ = ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
				}
			}
			v := ctest_nox_xxx_mobActionConfuse_545140(u1.addr(0))
			ret = []any{v != 0, ud1[544], ud1.u32(552 + 24*int(ud1[544]))}
		case 1: // nox_xxx_mobActionRetreat_545440
			sub := int(seed/30) % 7
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u2.set32(56, math.Float32bits(120))
			u2.set32(60, math.Float32bits(130))
			hp1.set16(0, 10)
			hp1.set16(4, 100)
			ud1.set32(1344, math.Float32bits(0.5)) // canResumeAttack == 0 -> sub_545580 == 1
			ud1.set32(552, 2)
			switch sub {
			case 0: // !sub_545580 (hp >= threshold and !canCast2)
				hp1.set16(0, 90)
			case 1: // *(v1+1196) != 0, buff 29 active, stack room
				ud1.setPtr(1196, u2)
				u1.set32(340, 1<<29)
			case 2: // *(v1+1196) != 0, !buff 29, mobCastRelated == 0, stack full
				ud1.setPtr(1196, u2)
				ud1[544] = 23
				ud1.set32(552+24*23, 2)
			case 3: // *(v1+1196) != 0, !buff 29, mobCastRelated == 0, stack has 1 slot left (v3 != 0, v2 == 0)
				ud1.setPtr(1196, u2)
				ud1[544] = 22
				ud1.set32(552+24*22, 2)
			case 4: // *(v1+1196) != 0, !buff 29, mobCastRelated != 0
				ud1.setPtr(1196, u2)
				ud1.set32(1440, 0x20)
				ud1.set32(1484, 0)
				ud1.set32(1492, 0x80000000)
			case 5: // *(v1+1196) == 0, canResumeAttack == 0 -> mobRetreatCheckEdibles
			case 6: // *(v1+1196) == 0, canResumeAttack != 0 (via canCast2 making sub_545580 == 1)
				hp1.set16(0, 90)
				ud1.set32(1440, 0x20)
				u1.set32(340, 1<<29)
			}
			v := ctest_nox_xxx_mobActionRetreat_545440(u1.addr(0))
			ret = []any{v != 0, ud1[544], ud1.u32(552 + 24*int(ud1[544]))}
		case 2: // sub_545580
			sub := int(seed/30) % 3
			hp1.set16(4, 100)
			ud1.set32(1344, math.Float32bits(0.5))
			switch sub {
			case 0: // !canResumeAttack
				hp1.set16(0, 10)
			case 1: // canResumeAttack && canCast2
				hp1.set16(0, 90)
				ud1.set32(1440, 0x20)
				u1.set32(340, 1<<29)
			case 2: // canResumeAttack && !canCast2
				hp1.set16(0, 90)
				ud1.set32(1440, 0)
			}
			ret = ctest_sub_545580(u1.addr(0))
		case 3: // nox_xxx_mobRetreatCheckEdibles_5455E0
			sub := int(seed/30) % 4
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // gameFlags(4096) true, no edible, stack room
				setGameFlags(t, noxflags.GameFlag(4096))
			case 1: // gameFlags(4096) false, no edible, stack full
				ud1[544] = 23
			case 2: // edible found, stack room
				o2 := (*server.Object)(u2.ptr(0))
				o2.Shape.Kind = server.ShapeKindCenter
				o2.ObjClass = 0x10
				o2.ObjFlags = object.FlagActive | object.FlagEnabled
				o2.PosVec = types.Ptf(105, 105)
				o2.NewPos = o2.PosVec
				s.Map.AddObjectToIndex(o2)
			case 3: // edible found, stack full
				ud1[544] = 23
				o2 := (*server.Object)(u2.ptr(0))
				o2.Shape.Kind = server.ShapeKindCenter
				o2.ObjClass = 0x10
				o2.ObjFlags = object.FlagActive | object.FlagEnabled
				o2.PosVec = types.Ptf(105, 105)
				o2.NewPos = o2.PosVec
				s.Map.AddObjectToIndex(o2)
			}
			v := ctest_nox_xxx_mobRetreatCheckEdibles_5455E0((*nox_object_t)(intPtr(u1.addr(0))))
			ret = []any{v != nil, ud1[544]}
		case 4: // sub_5456D0
			sub := int(seed/30) % 5
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u2.set32(56, math.Float32bits(200))
			u2.set32(60, math.Float32bits(200))
			hp1.set16(0, 10)
			hp1.set16(4, 100)
			ud1.set32(1344, math.Float32bits(0.5))
			ud1.set32(1316, math.Float32bits(10))
			switch sub {
			case 0: // *(a1+508) == 0
			case 1: // *(a1+508) != 0 && !sub_545580
				u1.setPtr(508, u2)
				hp1.set16(0, 90)
			case 2: // dist <= (ud[1316]+30)^2
				u1.setPtr(508, u2)
				u2.set32(56, math.Float32bits(105))
				u2.set32(60, math.Float32bits(105))
			case 3: // dist > threshold, stack room
				u1.setPtr(508, u2)
			case 4: // dist > threshold, stack full
				u1.setPtr(508, u2)
				ud1[544] = 23
			}
			ctest_sub_5456D0(u1.addr(0))
			ret = ud1[544]
		case 5: // nox_xxx_mobActionEscort_546430
			sub := int(seed/30) % 12
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u2.set32(56, math.Float32bits(105))
			u2.set32(60, math.Float32bits(105))
			ud1.set32(516, 200) // Sub_545E60 == 0 by default
			ud1.set32(1316, math.Float32bits(10))
			ud1.set32(552, 2)
			ud1.setPtr(552+12, u2)
			switch sub {
			case 0: // v2[3] == 0, monsterGetObjEscortName == 0 -> popAction
				ud1.set32(552+12, 0)
			case 1: // v2[3] == 0, monsterGetObjEscortName != 0 (**OWNER**), canAttackAtWill, *(v1+1196) != 0, stack room
				ud1.set32(552+12, 0)
				copy(ud1[1364:], "**OWNER**\x00")
				u1.setPtr(508, u2)
				ud1.set32(1304, math.Float32bits(0.8))
				ud1.setPtr(1196, u2)
			case 2: // canAttackAtWill, *(v1+1196) != 0, stack full
				ud1.set32(1304, math.Float32bits(0.8))
				ud1.setPtr(1196, u2)
				ud1[544] = 23
				ud1.set32(552+24*23, 2)
				ud1.setPtr(552+24*23+12, u2)
			case 3: // canAttackAtWill, *(v1+1196) == 0, lookAtDamager != 0
				ud1.set32(1304, math.Float32bits(0.8))
				ud1.set32(1440, 0x200)
			case 4: // canAttackAtWill, *(v1+1196) == 0, lookAtDamager == 0, close, sub_5466F0 != 0
				ud1.set32(1304, math.Float32bits(0.8))
				ud1.set32(388, 1)
				ud1.set32(404, 190)
				u1.set32(12, 0x400)
				s.AI.Paths.MapIndex(0, 0).Flags8 = 1
			case 5: // canAttackAtWill, *(v1+1196) == 0, lookAtDamager == 0, close, sub_5466F0 == 0, buff 29 active
				ud1.set32(1304, math.Float32bits(0.8))
				u1.set32(340, 1<<29)
			case 6: // sub_5343C0, Sub_545E60 != 0
				ud1.set32(1304, math.Float32bits(0.5))
				ud1.set32(516, 10)
				u1.set32(536, 195)
				u1.setPtr(520, u2)
				u2.set32(8, 4)
			case 7: // sub_5343C0, Sub_545E60 == 0, lookAtDamager != 0
				ud1.set32(1304, math.Float32bits(0.5))
				ud1.set32(1440, 0x200)
			case 8: // sub_5343C0, Sub_545E60 == 0, lookAtDamager == 0, close, !buff 29 -> mobHealSomeone
				ud1.set32(1304, math.Float32bits(0.5))
			case 9: // sub_5343C0, far, stack room
				ud1.set32(1304, math.Float32bits(0.5))
				u2.set32(56, math.Float32bits(250))
			case 10: // canAttackAtWill, far, stack room
				ud1.set32(1304, math.Float32bits(0.8))
				u2.set32(56, math.Float32bits(250))
			case 11: // neither canAttackAtWill nor sub_5343C0, far, stack full
				ud1.set32(1304, 0)
				u2.set32(56, math.Float32bits(250))
				ud1[544] = 23
				ud1.set32(552+24*23, 2)
				ud1.setPtr(552+24*23+12, u2)
			}
			v := ctest_nox_xxx_mobActionEscort_546430((*int32)(u1.ptr(0)))
			ok := v != 0
			if sub == 1 || sub == 9 || sub == 10 {
				// Return value is the low byte of the pushed action slot pointer,
				// which can be 0 depending on allocator alignment.
				ok = ud1[544] > 0 && uint8(v) == uint8(ud1.addr(552+24*int(ud1[544])))
			}
			ret = []any{ok, ud1[544], ud1.u32(552 + 24*int(ud1[544]))}
		case 6: // sub_5466F0
			sub := int(seed/30) % 7
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			ud1.set32(388, 1)
			ud1.set32(396, math.Float32bits(100))
			ud1.set32(400, math.Float32bits(100))
			ud1.set32(404, 190)
			switch sub {
			case 0: // *(v1+388) == 0
				ud1.set32(388, 0)
			case 1: // gameFrame() - *(v1+404) >= 3 * gameFPS()
				ud1.set32(404, 10)
			case 2: // !sub_534020 && tileNFromPoint == 6
				tileRowCells.set32(44*2+4, 6)
			case 3: // sub_534020 != 0, !sub_50B810 (Flags8 != 0)
				u1.set32(12, 0x400)
				s.AI.Paths.MapIndex(4, 4).Flags8 = 1
			case 4: // !sub_534020 && tileNFromPoint != 6, sub_50B810 != 0, mapTraceRay != 0
			case 5: // mapTraceRay == 0 (u1.X = -100), stack room
				u1.set32(56, math.Float32bits(-100))
			case 6: // mapTraceRay == 0, stack full
				u1.set32(56, math.Float32bits(-100))
				ud1[544] = 23
			}
			v := ctest_sub_5466F0((*nox_object_t)(u1.ptr(0)))
			ret = []any{v, ud1.u32(388), ud1[544]}
		case 7: // nox_xxx_mobAction_5469B0
			sub := int(seed/30) % 8
			u1.set32(8, 2)
			ud1.set32(524, math.Float32bits(100))
			ud1.set32(528, 100)
			sndSet.set32(16, 42)
			switch sub {
			case 0: // !(a1[8] & 2)
				u1.set32(8, 0)
			case 1: // canAttackAtWill
				ud1.set32(1304, math.Float32bits(0.8))
			case 2: // *(v1+1196) != 0
				ud1.setPtr(1196, u2)
			case 3: // *(float*)(v1+524) > 300.0
				ud1.set32(524, math.Float32bits(400))
			case 4: // v2 == 1 (neither 0 nor 4)
				ud1.set32(552, 1)
			case 5: // v2 == 0, gameFrame() < *(int*)(v1+528)
				ud1.set32(528, 300)
			case 6: // v2 == 0, gameFrame() >= *(int*)(v1+528), v3 == 0
			case 7: // v2 == 4, gameFrame() >= *(int*)(v1+528), v3 != 0
				ud1.set32(552, 4)
				ud1.setPtr(488, sndSet)
			}
			ctest_nox_xxx_mobAction_5469B0((*nox_object_t)(u1.ptr(0)))
			ret = ud1.u32(528)
		case 8: // nox_xxx_monsterCheckDodgeables_547C50
			sub := int(seed/30) % 6
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(176, math.Float32bits(10)) // v6 > 15.0
			switch sub {
			case 0: // mapTraceRay == 0 (u1.X = -100), v6 <= 15.0 -> loops 5 times and returns 0
				u1.set32(56, math.Float32bits(-100))
				u1.set32(176, math.Float32bits(1))
			case 1: // mapTraceRay == 1, mapTraceObstacles == 0 (obstacle at (100,100)) -> returns 0
				o2 := (*server.Object)(u2.ptr(0))
				o2.ObjClass = object.ClassObstacle
				o2.ObjFlags = object.FlagActive | object.FlagEnabled
				o2.PosVec = types.Ptf(100, 100)
				o2.NewPos = o2.PosVec
				o2.Shape.Kind = server.ShapeKindCircle
				o2.Shape.Circle.R = 50
				o2.Shape.Circle.R2 = 2500
				s.Map.AddObjectToIndex(o2)
			case 2: // mapTraceRay == 1, mapTraceObstacles == 1, tileNFromPoint == 6 -> returns 0
				for j := 0; j < 8; j++ {
					tileRowCells.set32(44*j+4, 6)
					tileRowCells.set32(44*j+24, 6)
				}
			case 3: // breaks out, stack room (rand < 50 and >= 50)
				s.Rand.Logic.Reset(1)
			case 4: // breaks out, stack room (other rand seed)
				s.Rand.Logic.Reset(7)
			case 5: // breaks out, stack full
				ud1[544] = 23
			}
			v := ctest_nox_xxx_monsterCheckDodgeables_547C50(u1.addr(0))
			ret = []any{v, ud1[544]}
		case 9: // sub_547DB0
			sub := int(seed/30) % 9
			pt1.set32(0, 0)
			pt1.set32(4, 0)
			switch sub {
			case 0: // shape == 1
				u1.set32(172, 1)
			case 1: // shape == 0
				u1.set32(172, 0)
			case 2: // shape == 2, dist > r2
				u1.set32(172, 2)
				u1.set32(64, math.Float32bits(10))
				u1.set32(180, math.Float32bits(50))
			case 3: // shape == 2, dist <= r2
				u1.set32(172, 2)
				u1.set32(64, math.Float32bits(5))
				u1.set32(180, math.Float32bits(50))
			case 4: // shape == 3, cond 1 false
				u1.set32(172, 3)
				u1.set32(192, math.Float32bits(-10))
				u1.set32(196, math.Float32bits(10))
			case 5: // shape == 3, cond 1 true, cond 2 false
				u1.set32(172, 3)
				u1.set32(192, math.Float32bits(10))
				u1.set32(196, math.Float32bits(-10))
				u1.set32(200, math.Float32bits(10))
				u1.set32(204, math.Float32bits(-10))
			case 6: // shape == 3, cond 1-2 true, cond 3 false
				u1.set32(172, 3)
				u1.set32(192, math.Float32bits(10))
				u1.set32(196, math.Float32bits(-10))
				u1.set32(200, math.Float32bits(-10))
				u1.set32(204, math.Float32bits(10))
				u1.set32(208, math.Float32bits(-10))
				u1.set32(212, math.Float32bits(-10))
			case 7: // shape == 3, cond 1-3 true, cond 4 false
				u1.set32(172, 3)
				u1.set32(192, math.Float32bits(15))
				u1.set32(196, math.Float32bits(-5))
				u1.set32(200, math.Float32bits(-10))
				u1.set32(204, math.Float32bits(10))
				u1.set32(208, math.Float32bits(10))
				u1.set32(212, math.Float32bits(10))
			case 8: // shape == 3, cond 1-4 true -> returns 1
				u1.set32(172, 3)
				u1.set32(192, math.Float32bits(5))
				u1.set32(196, math.Float32bits(-15))
				u1.set32(200, math.Float32bits(-10))
				u1.set32(204, math.Float32bits(10))
				u1.set32(208, math.Float32bits(10))
				u1.set32(212, math.Float32bits(10))
			}
			ret = ctest_sub_547DB0((*server.Object)(intPtr(u1.addr(0))), (*float2)(pt1.ptr(0)))
		case 10: // sub_54A850
			for i := 0; i < 20; i++ {
				s.Rand.Logic.Reset(i)
				_ = ctest_sub_54A850((*server.Object)(intPtr(u1.addr(0))))
			}
			ret = ctest_sub_54A850((*server.Object)(intPtr(u1.addr(0))))
		case 11: // nox_xxx_collSysAddCollision_548630
			sub := int(seed/30) % 6
			u1.set32(36, 10)
			u2.set32(36, 20)
			u3.set32(36, 20)
			pt1.set32(0, math.Float32bits(1))
			pt1.set32(4, math.Float32bits(0))
			switch sub {
			case 0: // a2 <= 6, empty bucket
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), 6, (*float2)(pt1.ptr(0)))
			case 1: // a2 > 6, duplicate (obj1 == a1 && obj2 == a2)
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
			case 2: // duplicate reversed (obj1 == a2 && obj2 == a1)
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
				ctest_nox_xxx_collSysAddCollision_548630(u2.addr(0), uint32(u1.addr(0)), (*float2)(pt1.ptr(0)))
			case 3: // same bucket, same obj1, different obj2 (next_bucket == 0 -> adds 2nd, then searches 2-node bucket)
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u3.addr(0)), (*float2)(pt1.ptr(0)))
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
			case 4: // same bucket, v6 == a2 && v5->obj2 != a1
				ctest_nox_xxx_collSysAddCollision_548630(u2.addr(0), uint32(u3.addr(0)), (*float2)(pt1.ptr(0)))
				u1.set32(36, 20)
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
			case 5: // allocator exhausted (v7 == 0)
				hitAlloc.NewObject()
				hitAlloc.NewObject()
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), 6, (*float2)(pt1.ptr(0)))
			}
			ret = hitList.u32(0) != 0
		case 12: // nox_xxx_collide_548740
			sub := int(seed/30) % 6
			u1.set32(36, 1)
			(*server.Object)(u1.ptr(0)).Collide = testCollideLog269
			u1.set32(716, cb5)
			u2.set32(36, 2)
			(*server.Object)(u2.ptr(0)).Collide = testCollideLog269
			u2.set32(716, cb5)
			pt1.set32(0, math.Float32bits(1))
			pt1.set32(4, math.Float32bits(0))
			switch sub {
			case 0: // empty list
			case 1: // obj2 == 6
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), 6, (*float2)(pt1.ptr(0)))
			case 2: // obj2 == 0
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), 0, (*float2)(pt1.ptr(0)))
			case 3: // obj2 > 6, obj1 has flag 8
				u1.set32(16, 8)
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
			case 4: // obj2 > 6, obj2 has flag 8
				u2.set32(16, 8)
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
			case 5: // obj2 > 6, neither has flag 8
				ctest_nox_xxx_collSysAddCollision_548630(u1.addr(0), uint32(u2.addr(0)), (*float2)(pt1.ptr(0)))
			}
			ctest_nox_xxx_collide_548740()
			ret = len(ctest180Callback5Log())
		case 13: // sub_548B60
			sub := int(seed/30) % 10
			gate1.setPtr(36, gate2)
			gate2.set32(36, 0)
			gateList.setPtr(0, gate1)
			switch sub {
			case 0: // empty list
				gateList.set32(0, 0)
			case 1: // v0[32] == 0.0, gate1[40] = -600 (v6 < 0 loop), gate2[40] = 600 (v6 >= 32 loop)
				neg600 := int16(-600)
				gate1.set16(40, uint16(neg600))
				gate2.set16(40, 600)
			case 2: // v0[32] > 0.01, v2 > 4, v0[12] == (v0[4]+12)%32
				gate1.set32(32, math.Float32bits(10))
				gate1.set32(4, 0)
				gate1.set32(12, 12)
				gate1.set16(40, 10)
			case 3: // v0[32] > 0.01, v2 <= 4, v5 < 256
				gate1.set32(32, math.Float32bits(1))
				gate1.set16(40, 10)
			case 4: // v0[32] > 0.01, v5 >= 256
				gate1.set32(32, math.Float32bits(10))
				gate1.set16(40, 255)
			case 5: // v0[32] < -0.01 (v1 < 0), v0[4]-12 < 0 and matches v0[12]
				gate1.set32(32, math.Float32bits(-10))
				gate1.set32(4, 5)
				gate1.set32(12, 25)
			case 6: // v0[32] < -0.01, v0[4]-12 >= 0 and matches v0[12]
				gate1.set32(32, math.Float32bits(-10))
				gate1.set32(4, 15)
				gate1.set32(12, 3)
			case 7: // v0[32] < -0.01, v3 >= 0
				gate1.set32(32, math.Float32bits(-1))
				gate1.set32(4, 5)
				gate1.set16(40, 10)
			case 8: // v0[32] < -0.01, v3 < 0
				gate1.set32(32, math.Float32bits(-10))
				gate1.set32(4, 15)
				gate1.set16(40, 1)
			case 9: // v0[32] = -0.1 (v1 == 0, >= -0.01 false, v3 >= 0)
				gate1.set32(32, math.Float32bits(-0.1))
				gate1.set16(40, 10)
			}
			ctest_sub_548B60()
			ret = []any{gate1.u16(40), gate1.u32(12), gate2.u32(12), gateList.u32(0) != 0}
		case 14, 15, 16: // nox_xxx_monsterLoadStrikeFn_549040, LoadDieFn_5490E0, LoadDeadFn_549180
			sub := int(seed/30) % 5
			tabs := []cmem{strikeTab, dieTab, deadTab}
			tab := tabs[k-14]
			clear(tab)
			var arg *byte
			switch sub {
			case 0: // "NULL"
				arg = &strNull[0]
			case 1: // empty table
				arg = &strFn0[0]
			case 2: // match 1st entry
				tab.setPtr(0, strFn0)
				tab.set32(4, 0x1111)
				arg = &strFn0[0]
			case 3: // match 2nd entry
				tab.setPtr(0, strFn0)
				tab.set32(4, 0x1111)
				tab.setPtr(8, strFn1)
				tab.set32(12, 0x2222)
				arg = &strFn1[0]
			case 4: // not found
				tab.setPtr(0, strFn0)
				tab.set32(4, 0x1111)
				arg = &strFnMissing[0]
			}
			var v int32
			switch k {
			case 14:
				v = ctest_nox_xxx_monsterLoadStrikeFn_549040((*nox_monsterDef_t)(def1.ptr(0)), arg)
				ret = []any{v, def1.u32(236)}
			case 15:
				v = ctest_nox_xxx_monsterLoadDieFn_5490E0((*nox_monsterDef_t)(def1.ptr(0)), arg)
				ret = []any{v, def1.u32(228)}
			case 16:
				v = ctest_nox_xxx_monsterLoadDeadFn_549180((*nox_monsterDef_t)(def1.ptr(0)), arg)
				ret = []any{v, def1.u32(232)}
			}
		case 17: // sub_549270
			sub := int(seed/30) % 5
			*memmap.PtrUint32(0x5D4594, 2491556) = 0
			u1.set32(56, math.Float32bits(110))
			u1.set32(60, math.Float32bits(100))
			u1.set32(176, math.Float32bits(5))
			u1.set32(716, cb5)
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(100))
			u2.set32(176, math.Float32bits(5))
			def1.set32(112, math.Float32bits(50))
			def1.set32(116, 10)
			def1.set32(120, math.Float32bits(5))
			def1.set32(124, 1)
			switch sub {
			case 0: // a2 == a1
				ctest_sub_549270(u2.addr(0), u2.addr(0))
			case 1: // dist > def[112]
				u1.set32(56, math.Float32bits(300))
				ctest_sub_549270(u1.addr(0), u2.addr(0))
			case 2: // dot <= 0.4 (u1 behind u2)
				u1.set32(56, math.Float32bits(90))
				ctest_sub_549270(u1.addr(0), u2.addr(0))
			case 3: // mapTraceRay == 0
				u1.set32(56, math.Float32bits(-90))
				u2.set32(56, math.Float32bits(-100))
				ctest_sub_549270(u1.addr(0), u2.addr(0))
			case 4: // mapTraceRay == 1
				ctest_sub_549270(u1.addr(0), u2.addr(0))
			}
			ret = []any{memmap.Uint32(0x5D4594, 2491556), len(ctest180Callback5Log())}
		case 18, 20, 22, 24, 25, 26, 27:
			// Strike functions: Default (18), Scorpion (20), VileZombie (22), Wasp (24),
			// Ghost (25), Spider (26), SpittingSpider (27).
			sub := int(seed/30) % 4
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(176, math.Float32bits(5))
			ud1.set32(552, 2)
			ud1.set32(1304, math.Float32bits(0.9))
			def1.set32(112, math.Float32bits(100))
			def1.set32(116, 10)
			def1.set32(124, 1)
			def1.set32(140, 0)
			def1.set32(144, 10)
			if sub > 0 {
				o2 := (*server.Object)(u2.ptr(0))
				o2.ObjClass = 4
				o2.ObjFlags = object.FlagActive | object.FlagEnabled
				o2.Shape.Kind = server.ShapeKindCenter
				u2.set32(176, math.Float32bits(5))
				u2.set32(716, cb5)
				hp2.set16(4, 100)
				switch sub {
				case 1: // target found, mapTraceRay == 0 (u1 at (-25, 100) so wx1 == -1 < 0, o2 at (10, 100))
					u1.set32(56, math.Float32bits(-25))
					o2.PosVec = types.Ptf(10, 100)
					o2.NewPos = o2.PosVec
				case 2: // target found, mapTraceRay == 1, force == 0, poison == 0, stack full for Ghost
					o2.PosVec = types.Ptf(110, 100)
					o2.NewPos = o2.PosVec
					def1.set32(120, 0)
					def1.set32(136, 0)
					ud1[544] = 23
					ud1.set32(552+24*23, 2)
				case 3: // target found, mapTraceRay == 1, force > 0, poison == 1, stack room for Ghost
					o2.PosVec = types.Ptf(110, 100)
					o2.NewPos = o2.PosVec
					def1.set32(120, math.Float32bits(10))
					def1.set32(136, 100)
				}
				s.Map.AddObjectToIndex(o2)
			}
			a1p := u1.ptr(0)
			var v int32
			switch k {
			case 18:
				v = ctest_nox_xxx_strikeMonsterDefault_549380(a1p)
			case 20:
				v = ctest_nox_xxx_strikeScorpion_5495B0(a1p)
			case 22:
				v = ctest_nox_xxx_strikeVileZombie_549700(a1p)
			case 24:
				v = ctest_nox_xxx_strikeWasp_549980(a1p)
			case 25:
				v = ctest_nox_xxx_strikeGhost_549A60(a1p)
			case 26:
				v = ctest_nox_xxx_strikeSpider_549BC0(a1p)
			case 27:
				v = ctest_nox_xxx_strikeSpittingSpider_549CA0(a1p)
			}
			ret = []any{v, len(ctest180Callback5Log()), ud1[544]}
		case 19: // sub_54A950
			for i := 0; i < 20; i++ {
				s.Rand.Logic.Reset(i)
				_ = ctest_sub_54A950((*server.Object)(intPtr(u1.addr(0))))
			}
			ret = ctest_sub_54A950((*server.Object)(intPtr(u1.addr(0))))
		case 21: // sub_549690
			sub := int(seed/30) % 4
			u2.set32(8, 2)
			def1.set32(140, 0)
			def1.set32(144, 10)
			switch sub {
			case 0: // def[136] == 0
				def1.set32(136, 0)
			case 1: // def[136] == -1 (randomInt(1, 100) <= -1 is false)
				neg1 := int32(-1)
				def1.set32(136, uint32(neg1))
			case 2: // def[136] == 100, activatePoison == 0 (u2[16] = 2)
				def1.set32(136, 100)
				u2.set32(16, 2)
			case 3: // def[136] == 100, activatePoison == 1
				def1.set32(136, 100)
			}
			ret = ctest_sub_549690((*server.Object)(intPtr(u1.addr(0))), u2.addr(0))
		case 23: // nox_xxx_monsterAttackAreaDamage_549860
			sub := int(seed/30) % 6
			*memmap.PtrUint32(0x5D4594, 2491576) = 0
			for i := 0; i < 9*16; i++ {
				dirTab.set32(4*i, 1)
			}
			u1.set32(56, math.Float32bits(110))
			u1.set32(60, math.Float32bits(100))
			u1.set32(716, cb5)
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(100))
			def1.set32(112, math.Float32bits(50))
			def1.set32(116, 10)
			def1.set32(124, 1)
			a2p := u2.ptr(0)
			switch sub {
			case 0: // a2 == a1
				ctest_nox_xxx_monsterAttackAreaDamage_549860(u2.addr(0), a2p)
			case 1: // testTwoPointsAndDirection & 1 == 0
				clear(dirTab)
				ctest_nox_xxx_monsterAttackAreaDamage_549860(u1.addr(0), a2p)
			case 2: // calcDistance > def[112]
				u1.set32(56, math.Float32bits(300))
				ctest_nox_xxx_monsterAttackAreaDamage_549860(u1.addr(0), a2p)
			case 3: // mapTraceRay == 0
				u1.set32(56, math.Float32bits(-90))
				u2.set32(56, math.Float32bits(-100))
				ctest_nox_xxx_monsterAttackAreaDamage_549860(u1.addr(0), a2p)
			case 4: // mapTraceRay == 1, !(a1[8] & 6), v9 == 0
				def1.set32(120, 0)
				ctest_nox_xxx_monsterAttackAreaDamage_549860(u1.addr(0), a2p)
			case 5: // mapTraceRay == 1, (a1[8] & 6) != 0, v9 > 0
				u1.set32(8, 2)
				def1.set32(120, math.Float32bits(10))
				ctest_nox_xxx_monsterAttackAreaDamage_549860(u1.addr(0), a2p)
			}
			ret = []any{memmap.Uint32(0x5D4594, 2491576), len(ctest180Callback5Log())}
		case 28: // sub_549D80
			sub := int(seed/30) % 2
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			if sub == 0 {
				setGameFlags(t, noxflags.GameFlag(2048))
			}
			ret = ctest_sub_549D80(u1.addr(0))
		case 29: // sub_54A900
			for i := 0; i < 20; i++ {
				s.Rand.Logic.Reset(i)
				_ = ctest_sub_54A900((*server.Object)(intPtr(u1.addr(0))))
			}
			ret = ctest_sub_54A900((*server.Object)(intPtr(u1.addr(0))))
		}
		_ = mems
		res = append(res, k, ret)
	}
	require.Equal(t, "1e0681700f153819a146202ac6f3308343ef02d4", hashResults(res...))
}
