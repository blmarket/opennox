package legacy

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of Batch 268 functions in GAME4_3.c: water barrels, moonglow, telekinesis, fists,
// flame cleanse, toxic clouds, flags, crowns, armor recalculation, rewards, corpses, monster
// healing, tile subtiles, and monster movement/dodge/edible/pickup/zombie/death actions.

func TestWaterBarrelCloudsRewardsMonsterActions(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Rock")
	newServerObjs(t, s, 5000)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	t.Cleanup(func() {
		s.FreeObjectTypes()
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

	var placeCalls []uint32
	oldPlace := Nox_xxx_inventoryServPlace_4F36F0
	Nox_xxx_inventoryServPlace_4F36F0 = func(obj, it *server.Object, a3, a4 int) bool {
		placeCalls = append(placeCalls, uint32(a3), uint32(a4))
		return true
	}
	t.Cleanup(func() { Nox_xxx_inventoryServPlace_4F36F0 = oldPlace })

	var moveCalls []uint32
	oldMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, pos types.Pointf) {
		moveCalls = append(moveCalls, math.Float32bits(pos.X), math.Float32bits(pos.Y))
	}
	t.Cleanup(func() { Nox_xxx_unitMove_4E7010 = oldMove })

	// Cloth modifier defs linked list (88 bytes per node: typeInd at 4, float32 at 64, next at 80).
	cloth1 := newCmem(t, 88)
	cloth1.set32(4, 10)
	cloth1.set32(64, math.Float32bits(0.75))
	cloth1.set32(80, 0)
	s.Modif.Dword_5d4594_251608 = (*server.Modifier)(cloth1.ptr(0))
	t.Cleanup(func() { s.Modif.Dword_5d4594_251608 = nil })

	_ = cmemmap(0x581450, 10288, 8).restored(t)
	*memmap.PtrFloat64(0x581450, 10288) = 0.0001

	_ = cmemmap(0x5D4594, 2488532, 8).restored(t)
	*memmap.PtrUint32(0x5D4594, 2488532) = 42
	*memmap.PtrUint32(0x5D4594, 2488536) = 43

	rockInd := uint32(s.Types.IndByID("Rock"))
	decayList := cvar(ctestvar_dword_5d4594_2386576()).restored(t)
	_ = cmemmap(0x5D4594, 2488636, 4).restored(t)
	_ = cmemmap(0x587000, 276836, 12).restored(t)
	*memmap.PtrUint32(0x5D4594, 2488636) = 1
	*memmap.PtrUint32(0x587000, 276836) = rockInd
	*memmap.PtrUint32(0x587000, 276840) = rockInd
	*memmap.PtrUint32(0x587000, 276844) = rockInd

	_ = cmemmap(0x5D4594, 2488664, 4).restored(t)
	_ = cmemmap(0x5D4594, 2488736, 400).restored(t)
	healTarget := cvar(ctestvar_dword_5d4594_2489160()).restored(t)
	_ = cmemmap(0x5D4594, 2489444, 12).restored(t)
	_ = cmemmap(0x5D4594, 2490500, 4).restored(t)
	_ = cvar(ctestvar_dword_5d4594_3835348()).restored(t)
	subTileVar := cvar(ctestvar_dword_5d4594_3835352()).restored(t)
	_ = cvar(ctestvar_dword_5d4594_3835356()).restored(t)
	_ = cvar(ctestvar_dword_5d4594_3835360()).restored(t)
	_ = cmemmap(0x973F18, 35912, 4).restored(t)

	// Field guide name table at (0x587000, 70500) (67 entries, 4 bytes each).
	_ = cmemmap(0x587000, 70500, 67*4).restored(t)
	guideStr0 := newCmem(t, 16)
	copy(guideStr0, "OtherMonster\x00")
	for i := 0; i < 67; i++ {
		*memmap.PtrUint32(0x587000, uintptr(70500+4*i)) = uint32(guideStr0.addr(0))
	}

	// Corpse suffix strings at (0x587000, 281216) (8 entries of 4 bytes each).
	corpseSuffix := cmemmap(0x587000, 281216, 32).restored(t)
	for i := 0; i < 8; i++ {
		copy(corpseSuffix[4*i:4*i+4], "A\x00\x00\x00")
	}

	u1, ud1 := newTestMonster(t)
	u2, ud2 := newTestMonster(t)
	u3, ud3 := newTestMonster(t)
	it1 := newObject(t)
	it2 := newObject(t)
	mems := testMems{u1, ud1, u2, ud2, u3, ud3, it1, it2}
	setObjServer(t, u1, s)
	setObjServer(t, u2, s)
	setObjServer(t, u3, s)
	setObjServer(t, it1, s)
	setObjServer(t, it2, s)

	hp1 := newCmem(t, 16)
	hp2 := newCmem(t, 16)
	def1 := newCmem(t, 256)
	mods1 := newCmem(t, 16)
	rewData := newCmem(t, 32)
	pt1 := newCmem(t, 16)
	pi := cmemAt(s.Players.NewRaw(0).C(), 4800)

	var res []any
	for seed := uint64(0); seed < 360; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		nl.take()
		decayList.set32(0, 0)
		s.AI.StackChanged = false
		s.Map.Init()
		placeCalls = placeCalls[:0]
		moveCalls = moveCalls[:0]
		s.SetFrame(200)
		s.SetTickRate(30)
		s.Rand.Logic.Reset(r.IntN(1 << 16))
		setGameFlags(t, 0)

		clear(u1)
		clear(ud1)
		clear(u2)
		clear(ud2)
		clear(u3)
		clear(ud3)
		clear(it1)
		clear(it2)
		clear(hp1)
		clear(hp2)
		clear(def1)
		clear(mods1)
		clear(rewData)
		clear(pt1)
		clear(pi)
		setObjServer(t, u1, s)
		setObjServer(t, u2, s)
		setObjServer(t, u3, s)
		setObjServer(t, it1, s)
		setObjServer(t, it2, s)

		u1.set16(4, 1)
		u2.set16(4, 1)
		u3.set16(4, 1)
		it1.set16(4, 1)
		it2.set16(4, 1)
		u1.setPtr(748, ud1)
		u2.setPtr(748, ud2)
		u3.setPtr(748, ud3)
		ud1.setPtr(484, def1)
		ud2.setPtr(484, def1)
		ud3.setPtr(484, def1)
		ud1.setPtr(276, pi)
		ud2.setPtr(276, pi)
		pi[2064] = 1

		fnCase := int(seed % 30)
		var ret any
		switch fnCase {
		case 0: // nox_xxx_updateWaterBarrel_53CB90
			sub := int(seed/30) % 4
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // v1 == 8, no unit in rect
				u1.set32(128, 200-8)
			case 1: // v1 == 8, unit in rect triggers waterBarrel
				u1.set32(128, 200-8)
				o2 := (*server.Object)(u2.ptr(0))
				o2.Shape.Kind = server.ShapeKindCenter
				o2.ObjClass = 0x2000
				o2.ObjFlags = object.FlagActive | object.FlagEnabled
				o2.PosVec = types.Ptf(105, 105)
				o2.NewPos = o2.PosVec
				u2.set32(176, math.Float32bits(5))
				s.Map.AddObjectToIndex(o2)
			case 2: // v1 >= 30
				u1.set32(128, 200-35)
			case 3: // 8 < v1 < 30
				u1.set32(128, 200-15)
			}
			ctest_nox_xxx_updateWaterBarrel_53CB90(u1.addr(0))
			ret = []any{u1.u32(16), u2.u32(16), memmap.Uint32(0x5D4594, 2488664)}
		case 1: // nox_xxx_waterBarrel_53CC30
			sub := int(seed/30) % 3
			*memmap.PtrUint32(0x5D4594, 2488664) = 0
			pt1.set32(0, math.Float32bits(100))
			pt1.set32(4, math.Float32bits(100))
			u1.set32(56, math.Float32bits(100))
			u1.set32(176, math.Float32bits(5))
			switch sub {
			case 0: // !(v2 & 0x2000)
				u1.set32(8, 0)
			case 1: // v2 & 0x2000, dist - r > 40
				u1.set32(8, 0x2000)
				u1.set32(60, math.Float32bits(200))
			case 2: // v2 & 0x2000, dist - r <= 40
				u1.set32(8, 0x2000)
				u1.set32(60, math.Float32bits(110))
			}
			ctest_nox_xxx_waterBarrel_53CC30((*float32)(u1.ptr(0)), (*types.Pointf)(intPtr(pt1.addr(0))))
			ret = []any{u1.u32(16), memmap.Uint32(0x5D4594, 2488664)}
		case 2: // nox_xxx_updateMoonglow_53D270
			sub := int(seed/30) % 6
			u1.set32(56, math.Float32bits(50))
			u1.set32(60, math.Float32bits(50))
			u1.set32(128, 190)
			u2.set32(8, 4)
			switch sub {
			case 0: // v1 == 0
				u1.set32(508, 0)
			case 1: // !(v1.class & 4)
				u1.setPtr(508, u2)
				u2.set32(8, 2)
			case 2: // v1.flags & 0x20
				u1.setPtr(508, u2)
				u2.set32(16, 0x20)
			case 3: // gameFrame() - a1.frame128 > 300 * gameFPS()
				s.SetFrame(20000)
				u1.setPtr(508, u2)
			case 4: // sub_517590 true
				u1.setPtr(508, u2)
				pi.set32(2284, 100)
				pi.set32(2288, 120)
			case 5: // sub_517590 false
				u1.setPtr(508, u2)
				pi.set32(2284, 0xFFFFFFF0) // -16
				pi.set32(2288, 0xFFFFFFF0)
			}
			ctest_nox_xxx_updateMoonglow_53D270(u1.addr(0))
			ret = []any{u1.u32(16), u1.u32(64), u1.u32(68)}
		case 3: // nox_xxx_updateTelekinesis_53D330
			sub := int(seed/30) % 4
			u1.setPtr(508, u2)
			u1.set32(128, 190)
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // v1.flags & 0x8020
				u2.set32(16, 0x20)
			case 1: // gameFrame() - a1.frame128 > 20 * gameFPS()
				s.SetFrame(1000)
			case 2: // mapTraceRay true
				pi.set32(2284, 110)
				pi.set32(2288, 110)
			case 3: // mapTraceRay false (p1 out of map)
				u2.set32(56, math.Float32bits(-50))
				pi.set32(2284, 110)
				pi.set32(2288, 110)
			}
			ctest_nox_xxx_updateTelekinesis_53D330(u1.addr(0))
			ret = []any{u1.u32(16), u1.u32(64), u1.u32(68)}
		case 4: // nox_xxx_updateFist_53D400
			sub := int(seed/30) % 5
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(176, math.Float32bits(10))
			u1.set32(128, 190)
			switch sub {
			case 0: // z <= 0 && flags >= 0
				u1.set32(104, math.Float32bits(0))
				u1.set32(16, 0)
			case 1: // z <= 0 && flags < 0
				u1.set32(104, math.Float32bits(0))
				u1.set32(16, 0x80000000)
			case 2: // z >= 200 && flags >= 0
				u1.set32(104, math.Float32bits(250))
				u1.set32(16, 0)
			case 3: // z >= 200 && flags < 0
				u1.set32(104, math.Float32bits(250))
				u1.set32(16, 0x80000000)
			case 4: // gameFrame() - a1.frame128 > 3 * gameFPS()
				u1.set32(104, math.Float32bits(50))
				u1.set32(128, 50)
			}
			ctest_nox_xxx_updateFist_53D400(u1.addr(0))
			ret = u1.u32(16)
		case 5: // nox_xxx_updateFlameCleanse_53D510
			sub := int(seed/30) % 6
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(156, math.Float32bits(90))
			u1.set32(160, math.Float32bits(90))
			u1.set32(136, 300)
			u1.set32(128, 190)
			switch sub {
			case 0: // gameFrame() >= *(a1+136)
				u1.set32(136, 150)
			case 1: // !mapTraceRay
				u1.set32(156, math.Float32bits(-50))
			case 2: // frame - a1.frame128 <= 3
				u1.set32(128, 198)
			case 3: // frame - a1.frame128 > 3, pos72 != pos56
				u1.set32(72, math.Float32bits(95))
				u1.set32(76, math.Float32bits(100))
			case 4: // frame - a1.frame128 > 3, pos72 == pos56, pos76 != pos60
				u1.set32(72, math.Float32bits(100))
				u1.set32(76, math.Float32bits(95))
			case 5: // frame - a1.frame128 > 3, pos72 == pos56, pos76 == pos60
				u1.set32(72, math.Float32bits(100))
				u1.set32(76, math.Float32bits(100))
			}
			ctest_nox_xxx_updateFlameCleanse_53D510(u1.addr(0))
			ret = u1.u32(16)
		case 6: // nox_xxx_updateToxicCloud_53D850
			sub := int(seed/30) % 3
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // *(a1+136) < gameFrame(), *v1 == 1 -> 0
				u1.set32(136, 150)
				ud1.set32(0, 1)
			case 1: // *(a1+136) >= gameFrame(), *v1 == 2 -> 1
				u1.set32(136, 250)
				ud1.set32(0, 2)
			case 2: // *(a1+136) >= gameFrame(), *v1 == 0
				u1.set32(136, 250)
				ud1.set32(0, 0)
			}
			ctest_nox_xxx_updateToxicCloud_53D850(u1.addr(0))
			ret = []any{u1.u32(16), u1.u32(136), ud1.u32(0)}
		case 7: // sub_53D8C0
			sub := int(seed/30) % 4
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(16, 2) // dead flag so activatePoison_4EE7E0 returns 0 cleanly
			u1.set32(716, ctest268Fn549E70())
			u2.set32(56, math.Float32bits(105))
			u2.set32(60, math.Float32bits(105))
			switch sub {
			case 0: // !(a1.class & 6)
				u1.set32(8, 0)
			case 1: // !mapTraceRay
				u1.set32(8, 2)
				u2.set32(56, math.Float32bits(-50))
			case 2: // mapTraceRay true, !isEnemyTo
				u1.set32(8, 2)
				u2.set32(8, 2)
			case 3: // mapTraceRay true, isEnemyTo true
				u1.set32(8, 2)
				ud1.set32(1304, math.Float32bits(0.9))
				u2.set32(8, 4)
			}
			ctest_sub_53D8C0(u1.addr(0), u2.addr(0))
			ret = u1.u32(16)
		case 8: // nox_xxx_updateSmallToxicCloud_53D960
			sub := int(seed/30) % 3
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // *(a1+136) < gameFrame(), *v1 == 1 -> 0
				u1.set32(136, 150)
				ud1.set32(0, 1)
			case 1: // *(a1+136) >= gameFrame(), *v1 == 2 -> 1
				u1.set32(136, 250)
				ud1.set32(0, 2)
			case 2: // *(a1+136) >= gameFrame(), *v1 == 0
				u1.set32(136, 250)
				ud1.set32(0, 0)
			}
			ctest_nox_xxx_updateSmallToxicCloud_53D960(u1.addr(0))
			ret = []any{u1.u32(16), u1.u32(136), ud1.u32(0)}
		case 9: // nox_xxx_toxicCloudPoison_53D9D0
			sub := int(seed/30) % 4
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(16, 2)
			u1.set32(716, ctest268Fn549E70())
			u2.set32(56, math.Float32bits(105))
			u2.set32(60, math.Float32bits(105))
			switch sub {
			case 0: // !(a1.class & 6)
				u1.set32(8, 0)
			case 1: // !mapTraceRay
				u1.set32(8, 2)
				u2.set32(56, math.Float32bits(-50))
			case 2: // mapTraceRay true, !isEnemyTo
				u1.set32(8, 2)
				u2.set32(8, 2)
			case 3: // mapTraceRay true, isEnemyTo true
				u1.set32(8, 2)
				ud1.set32(1304, math.Float32bits(0.9))
				u2.set32(8, 4)
			}
			ctest_nox_xxx_toxicCloudPoison_53D9D0(u1.addr(0), u2.addr(0))
			ret = u1.u32(16)
		case 10: // nox_xxx_updateFlag_53DDF0
			sub := int(seed/30) % 3
			ud1.set32(0, math.Float32bits(120))
			ud1.set32(4, math.Float32bits(130))
			switch sub {
			case 0: // result == 0
				ud1.set32(8, 0)
			case 1: // result != 0, gameFrame() - v5 <= 30 * gameFPS()
				ud1.set32(8, 190)
			case 2: // result != 0, gameFrame() - v5 > 30 * gameFPS()
				s.SetFrame(2000)
				ud1.set32(8, 10)
			}
			v := ctest_nox_xxx_updateFlag_53DDF0(u1.addr(0))
			ret = []any{v, ud1.u32(8), u1.u32(64), u1.u32(68)}
		case 11: // nox_xxx_updateCrown_53E1D0
			sub := int(seed/30) % 8
			u1.set32(176, math.Float32bits(5))
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(100))
			u2.set32(176, math.Float32bits(10))
			switch sub {
			case 0: // v2 != 0 && !(v2.flags & 0x8020)
				ud1.setPtr(4, u3)
			case 1: // v2 != 0 && (v2.flags & 0x20), *v1 == 0, v3 == 0
				ud1.setPtr(4, u3)
				u3.set32(16, 0x20)
			case 2: // v2 == 0, *v1 != 0 && !(*v1.flags & 0x20), v3 == 0
				ud1.setPtr(0, u3)
			case 3: // v2 == 0, *v1 != 0 && (*v1.flags & 0x20), v3 == 0
				ud1.setPtr(0, u3)
				u3.set32(16, 0x20)
			case 4: // v2 == 0, v3 != 0 && (v3.flags & 0x20)
				u1.setPtr(508, u2)
				u2.set32(16, 0x20)
			case 5: // v2 == 0, v3 != 0 && (v3.flags & 0x8000)
				u1.setPtr(508, u2)
				u2.set32(16, 0x8000)
			case 6: // v2 == 0, v3 != 0, mapTraceRay true
				u1.setPtr(508, u2)
			case 7: // v2 == 0, v3 != 0, mapTraceRay false
				u1.setPtr(508, u2)
				u2.set32(56, math.Float32bits(-50))
			}
			ctest_nox_xxx_updateCrown_53E1D0(u1.addr(0))
			ret = []any{ud1.u32(0) != 0, u1.u32(64), u1.u32(68)}
		case 12: // nox_xxx_recalculateArmorVal_53E300
			sub := int(seed/30) % 5
			u1.setPtr(504, it1)
			it1.setPtr(496, it2)
			it1.set16(4, 10)
			it1.setPtr(692, mods1)
			it2.set16(4, 10)
			it2.setPtr(692, mods1)
			switch sub {
			case 0: // no armor items equipped, class == 4
				u1.set32(8, 4)
			case 1: // item 1 has class 0x2000000 but not flag 0x100, class == 2
				u1.set32(8, 2)
				it1.set32(8, 0x2000000)
			case 2: // items 1 and 2 equipped (0.75 + 0.75 = 1.5 > 1.0 -> clamped to 1.0), class == 4
				u1.set32(8, 4)
				it1.set32(8, 0x2000000)
				it1.set32(16, 0x100)
				it2.set32(8, 0x2000000)
				it2.set32(16, 0x100)
			case 3: // class == 0
				u1.set32(8, 0)
			case 4: // empty inventory
				u1.set32(504, 0)
				u1.set32(8, 2)
			}
			v := ctest_nox_xxx_recalculateArmorVal_53E300((*server.Object)(u1.ptr(0)))
			ret = []any{mems.ref(uint32(v)), ud1.u32(228), ud1.u32(2072)}
		case 13: // sub_53F930
			sub := int(seed/30) % 5
			it1.setPtr(736, rewData)
			copy(rewData, "UnknownBeast\x00")
			u1.set32(8, 4)
			switch sub {
			case 0: // !(a1.class & 4)
				u1.set32(8, 2)
			case 1: // gameFlags(4096) && playerClass != 2
				setGameFlags(t, noxflags.GameFlag(4096))
				pi[2251] = 1
			case 2: // gameFlags(4096) && playerClass == 2, already have guide
				setGameFlags(t, noxflags.GameFlag(4096))
				pi[2251] = 2
				pi.set32(4244, 1)
			case 3: // !gameFlags(4096), already have guide
				pi.set32(4244, 1)
			case 4: // !gameFlags(4096), award guide
				pi.set32(4244, 0)
			}
			v := ctest_sub_53F930(u1.addr(0), it1.addr(0))
			ret = []any{v, it1.u32(16)}
		case 14: // nox_xxx_useSpellReward_53F9E0
			sub := int(seed/30) % 8
			it1.setPtr(736, rewData)
			rewData[0] = 1
			u1.set32(8, 4)
			pi[2251] = 1
			switch sub {
			case 0: // !(a1.class & 4)
				u1.set32(8, 2)
			case 1: // v6 != 1 && v6 != 2
				pi[2251] = 0
			case 2: // v6 == 2, playerCheckSpellClass fails (spell 1 has flags 0)
				pi[2251] = 2
				s.Spells.DefByInd(1).Def.Flags = 0x200 // conjurer only, not wizard (1)
				pi[2251] = 1
			case 3: // v6 == 2, spell allowed, gameFlags(6144) && lvl == 0, grant succeeds
				pi[2251] = 2
				s.Spells.DefByInd(1).Def.Flags = 0x1000000
				setGameFlags(t, noxflags.GameFlag(4096))
			case 4: // gameFlags(6144) && lvl != 0, grant fails (lvl == 5)
				s.Spells.DefByInd(1).Def.Flags = 0x1000000
				setGameFlags(t, noxflags.GameFlag(4096))
				pi.set32(3696+4*1, 5)
			case 5: // !gameFlags(6144), grant succeeds
				s.Spells.DefByInd(1).Def.Flags = 0x1000000
			case 6: // spell 0 (grant returns 0)
				rewData[0] = 0
			case 7: // v6 == 1, spell allowed
				s.Spells.DefByInd(1).Def.Flags = 0x1000000
			}
			v := ctest_nox_xxx_useSpellReward_53F9E0(u1.addr(0), it1.addr(0))
			ret = []any{v, it1.u32(16), pi.u32(3696 + 4*1)}
		case 15: // nox_xxx_useAbilityReward_53FAE0
			sub := int(seed/30) % 6
			it1.setPtr(736, rewData)
			rewData[0] = 1
			u1.set32(8, 4)
			pi[2251] = 0
			switch sub {
			case 0: // !(a1.class & 4)
				u1.set32(8, 2)
			case 1: // playerClass != 0
				pi[2251] = 1
			case 2: // gameFlags(6144) && *(pi + 4*1 + 3696) == 0, abilityRewardServ succeeds
				setGameFlags(t, noxflags.GameFlag(4096))
			case 3: // gameFlags(6144) && *(pi + 4*1 + 3696) != 0, abilityRewardServ fails (*v2 == 0)
				setGameFlags(t, noxflags.GameFlag(4096))
				rewData[0] = 0
				pi.set32(3696, 1)
			case 4: // !gameFlags(6144), abilityRewardServ fails (*v2 == 0)
				rewData[0] = 0
			case 5: // !gameFlags(6144), abilityRewardServ succeeds
				rewData[0] = 1
			}
			v := ctest_nox_xxx_useAbilityReward_53FAE0(u1.addr(0), it1.addr(0))
			ret = []any{v, it1.u32(16), pi.u32(3672 + 4*1)}
		case 16: // nox_xxx_createCorpse_53FCA0
			*memmap.PtrUint32(0x5D4594, 2488736) = 0
			ctest_nox_xxx_createCorpse_53FCA0()
			ret = memmap.Uint32(0x5D4594, 2488736)
		case 17: // nox_xxx_mobHealSomeone_5411A0
			sub := int(seed/30) % 12
			s.SetFrame(32)
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.setPtr(556, hp1)
			ud1.set32(1440, 0x20)
			switch sub {
			case 0: // !(a3.flags & 0x1000000)
				u1.set32(16, 0)
			case 1: // !monsterCanCast
				ud1.set32(1440, 0)
			case 2: // gameFrame() & 0x1F != 0
				s.SetFrame(33)
			case 3: // sub_5408A0 true (action 18)
				ud1.set32(552, 18)
			case 4: // v2 & 0x800, v4 == 0, !(v2 & 0x1000)
				ud1.set32(1440, 0x820)
				hp1.set16(4, 0)
			case 5: // v2 & 0x800, *v3 >= v4 >> 1, !(v2 & 0x1000)
				ud1.set32(1440, 0x820)
				hp1.set16(0, 60)
				hp1.set16(4, 100)
			case 6: // v2 & 0x800, *v3 < v4 >> 1 (self-heal)
				ud1.set32(1440, 0x820)
				hp1.set16(0, 20)
				hp1.set16(4, 100)
			case 7: // !(v2 & 0x800), !(v2 & 0x1000)
				ud1.set32(1440, 0x20)
			case 8: // v2 & 0x1000, gameFlags(4096) false, no unit in rect
				ud1.set32(1440, 0x1020)
			case 9: // v2 & 0x1000, gameFlags(4096) true, no unit in rect
				setGameFlags(t, noxflags.GameFlag(4096))
				ud1.set32(1440, 0x1020)
			case 10, 11: // v2 & 0x1000, friendly injured unit in rect
				ud1.set32(1440, 0x1020)
				o2 := (*server.Object)(u2.ptr(0))
				o2.Shape.Kind = server.ShapeKindCenter
				o2.ObjClass = 2
				o2.ObjFlags = object.FlagActive | object.FlagEnabled
				o2.PosVec = types.Ptf(110, 110)
				o2.NewPos = o2.PosVec
				u2.setPtr(556, hp2)
				hp2.set16(0, 10)
				hp2.set16(4, 100)
				s.Map.AddObjectToIndex(o2)
			}
			v := ctest_nox_xxx_mobHealSomeone_5411A0((*nox_object_t)(u1.ptr(0)))
			ret = []any{v, ud1[544]}
		case 18: // nox_xxx_mobMayHealThis_5412A0
			sub := int(seed/30) % 7
			healTarget.set32(0, 0)
			u1.set32(8, 2)
			u1.set32(56, math.Float32bits(110))
			u1.set32(60, math.Float32bits(110))
			u2.set32(8, 2)
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // a2 == a1
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u1.addr(0))
			case 1: // isEnemyTo true
				u1.set32(8, 4)
				ud2.set32(1304, math.Float32bits(0.9))
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u2.addr(0))
			case 2: // *(a1+556) == 0
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u2.addr(0))
			case 3: // v2 & 0x8000 != 0
				u1.setPtr(556, hp1)
				u1.set32(16, 0x8000)
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u2.addr(0))
			case 4: // !unitCanInteractWith (blinded on a2)
				u1.setPtr(556, hp1)
				u2.set32(340, 1<<2)
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u2.addr(0))
			case 5: // hp[0] >= hp[2] >> 1
				u1.setPtr(556, hp1)
				hp1.set16(0, 60)
				hp1.set16(4, 100)
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u2.addr(0))
			case 6: // hp[0] < hp[2] >> 1
				u1.setPtr(556, hp1)
				hp1.set16(0, 20)
				hp1.set16(4, 100)
				ctest_nox_xxx_mobMayHealThis_5412A0((*float32)(u1.ptr(0)), u2.addr(0))
			}
			ret = healTarget.u32(0) != 0
		case 19: // nox_xxx_tileSubtile_544310
			sub := int(seed/30) % 2
			pt1.set32(0, math.Float32bits(0))
			pt1.set32(4, math.Float32bits(0))
			if sub == 0 {
				*memmap.PtrUint32(0x973F18, 35912) = 255
			} else {
				*memmap.PtrUint32(0x973F18, 35912) = 1
			}
			v := ctest_nox_xxx_tileSubtile_544310((*float32)(pt1.ptr(0)))
			ret = []any{v, subTileVar.u32(0)}
		case 20: // nox_xxx_mobActionMoveTo_5443F0
			sub := int(seed/30) % 11
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(548, math.Float32bits(1))
			ud1.set32(1440, 1)
			ud1.set32(1316, math.Float32bits(10)) // v14 = 30, v6 = 60
			ud1[544] = 1
			ud1.set32(552, 3) // sub_50A040 == 3
			actOff := 552 + 24*1
			ud1.set32(actOff+4, math.Float32bits(105)) // dist = 5 <= 8.0 -> creatureSetMovePath == 1
			ud1.set32(actOff+8, math.Float32bits(100))
			switch sub {
			case 0: // !monsterIsMoving
				u1.set32(548, 0)
			case 1: // sub_50A040 == 3, v9 > v6*v6 (dist = 100), creatureSetMovePath == 0
				ud1.set32(actOff+4, math.Float32bits(200))
				ud1.set32(8, 1)
				ud1.set32(268, 2)
				ud1.set32(280, 200)
			case 2: // sub_50A040 == 3, v14*v14 <= v9 <= v6*v6 (dist = 40), creatureSetMovePath == 0
				ud1.set32(actOff+4, math.Float32bits(140))
				ud1.set32(8, 1)
				ud1.set32(268, 2)
				ud1.set32(280, 200)
			case 3: // sub_50A040 != 3, v10 == 0, !sub_547F10(), *(v4+12) == 0
				ud1[544] = 0
				ud1.set32(552+4, math.Float32bits(105))
				ud1.set32(552+8, math.Float32bits(100))
			case 4: // v10 == 0, sub_547F10() != 0
				*memmap.PtrUint32(0x5D4594, 2490500) = 1
			case 5: // v10 == 0, !sub_547F10(), *(v4+12) != 0
				ud1.set32(actOff+12, 1)
			case 6: // v10 == 2, pushAction succeeds
				ud1[284] = 2
			case 7: // v10 == 2, pushAction fails (AIStackInd == 23)
				ud1[544] = 23
				ud1.set32(552+24*23+4, math.Float32bits(105))
				ud1.set32(552+24*23+8, math.Float32bits(100))
				ud1[284] = 2
			case 8: // v10 == 1, frame - *(v2+540) < 5*gameFPS()
				ud1[284] = 1
				ud1.set32(540, 190)
			case 9: // v10 == 1, frame - *(v2+540) >= 5*gameFPS(), pushAction succeeds
				ud1[284] = 1
				ud1.set32(540, 10)
			case 10: // v10 == 1, frame - *(v2+540) >= 5*gameFPS(), pushAction fails (AIStackInd == 23)
				ud1[544] = 23
				ud1.set32(552+24*23+4, math.Float32bits(105))
				ud1.set32(552+24*23+8, math.Float32bits(100))
				ud1[284] = 1
				ud1.set32(540, 10)
			}
			v := ctest_nox_xxx_mobActionMoveTo_5443F0(u1.addr(0))
			ret = []any{v, ud1[544], ud1.u32(1440), ud1.u32(540)}
		case 21: // nox_xxx_mobActionMoveToFar_5445C0
			sub := int(seed/30) % 6
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			ud1.set32(516, 200) // ud.Field129 >= obj.Frame134 so Sub_545E60 returns 0 unless configured
			switch sub {
			case 0: // !sub_5343C0 && !canAttackAtWill
				ud1.set32(1304, 0)
			case 1: // sub_5343C0 true, Sub_545E60 == 0, !canAttackAtWill
				ud1.set32(1304, math.Float32bits(0.5))
			case 2: // !sub_5343C0, canAttackAtWill true, Sub_545E60 == 0, *(v1+1196) == 0
				ud1.set32(1304, math.Float32bits(0.8))
			case 3: // canAttackAtWill true, *(v1+1196) != 0, pushAction succeeds
				ud1.set32(1304, math.Float32bits(0.8))
				ud1.setPtr(1196, u2)
				u2.set32(56, math.Float32bits(120))
				u2.set32(60, math.Float32bits(130))
			case 4: // canAttackAtWill true, *(v1+1196) != 0, pushAction fails (AIStackInd == 23)
				ud1.set32(1304, math.Float32bits(0.8))
				ud1[544] = 23
				ud1.setPtr(1196, u2)
			case 5: // sub_5343C0 true, Sub_545E60 == 1
				ud1.set32(1304, math.Float32bits(0.5))
				ud1.set32(516, 10)
				u1.set32(536, 195)
				u1.setPtr(520, u2)
				u2.set32(8, 4)
			}
			v := ctest_nox_xxx_mobActionMoveToFar_5445C0((*int32)(u1.ptr(0)))
			ret = []any{v, ud1[544]}
		case 22: // nox_xxx_mobActionDodge_544640
			sub := int(seed/30) % 6
			u1.set32(8, 2)
			u1.set32(16, 0x1000000)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.set32(544, math.Float32bits(4))
			u1.set32(548, math.Float32bits(1))
			def1.set32(96, math.Float32bits(2))
			ud1.set32(552+4, math.Float32bits(120))
			ud1.set32(552+8, math.Float32bits(100))
			switch sub {
			case 0: // !monsterIsMoving
				u1.set32(548, 0)
			case 1: // buff 3 active
				u1.set32(340, 1<<3)
			case 2: // buff 5 active
				u1.set32(340, 1<<5)
			case 3: // buff 28 active
				u1.set32(340, 1<<28)
			case 4: // v5 >= 8.0
			case 5: // v5 < 8.0
				ud1.set32(552+4, math.Float32bits(102))
			}
			ctest_nox_xxx_mobActionDodge_544640(u1.addr(0))
			ret = []any{u1.u32(88), u1.u32(92), u1.u32(544), ud1[544]}
		case 23: // sub_544950
			u1.set32(8, 2)
			v := ctest_sub_544950(u1.addr(0))
			ret = v
		case 24: // nox_xxx_mobSearchEdible_544A00
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			v := ctest_nox_xxx_mobSearchEdible_544A00((*nox_object_t)(u1.ptr(0)), 50.0)
			ret = []any{v, memmap.Uint32(0x5D4594, 2489444)}
		case 25: // nox_xxx_mobSearchEdible2_544A40
			sub := int(seed/30) % 11
			*memmap.PtrFloat32(0x5D4594, 2489444) = 1000.0
			*memmap.PtrUint32(0x5D4594, 2489452) = 0
			it1.set32(8, 0x10)
			it1.set32(56, math.Float32bits(105))
			it1.set32(60, math.Float32bits(105))
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // !(a1.class & 0x10)
				it1.set32(8, 0)
			case 1: // v2 & 4
				it1.set32(12, 4)
			case 2: // v2 & 0x80 && !isNotPoisoned (a2[540] == 0)
				it1.set32(12, 0x80)
				u1[540] = 0
			case 3: // v2 & 0x80 && isNotPoisoned (a2[540] == 1)
				it1.set32(12, 0x80)
				u1[540] = 1
			case 4: // v3 & 8 && !(v3 & 0x10)
				it1.set32(12, 8)
			case 5: // v3 & 0x18 == 0x18 && !gameFlags(0x2000)
				it1.set32(12, 0x18)
			case 6: // v3 & 0x18 == 0x18 && gameFlags(0x2000) && !(a2[12] & 0x10)
				setGameFlags(t, noxflags.GameFlag(0x2000))
				it1.set32(12, 0x18)
			case 7: // v3 & 0x18 == 0x18 && gameFlags(0x2000) && (a2[12] & 0x10)
				setGameFlags(t, noxflags.GameFlag(0x2000))
				it1.set32(12, 0x18)
				u1[12] = 0x10
			case 8: // !unitCanInteractWith (blinded on u1)
				u1.set32(340, 1<<2)
			case 9: // v6 >= *getMemFloatPtr(0x5D4594, 2489444)
				*memmap.PtrFloat32(0x5D4594, 2489444) = 1.0
			case 10: // v6 < *getMemFloatPtr(0x5D4594, 2489444)
			}
			ctest_nox_xxx_mobSearchEdible2_544A40(it1.addr(0), u1.addr(0))
			ret = []any{memmap.Uint32(0x5D4594, 2489444), memmap.Uint32(0x5D4594, 2489452) != 0}
		case 26: // nox_xxx_mobActionPickupObject_544B90
			sub := int(seed/30) % 5
			u1.set32(8, 2)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			it1.set32(56, math.Float32bits(110))
			it1.set32(60, math.Float32bits(110))
			switch sub {
			case 0: // v3 == 0
				ud1.set32(552+4, 0)
			case 1: // dist^2 >= 5625.0
				ud1.setPtr(552+4, it1)
				it1.set32(56, math.Float32bits(200))
			case 2: // !unitCanInteractWith (blinded on u1)
				ud1.setPtr(552+4, it1)
				u1.set32(340, 1<<2)
			case 3: // pickup, !(v6[12] & 0x10)
				ud1.setPtr(552+4, it1)
			case 4: // pickup, v6[12] & 0x10
				ud1.setPtr(552+4, it1)
				it1[12] = 0x10
			}
			v := ctest_nox_xxx_mobActionPickupObject_544B90(u1.addr(0))
			ret = []any{v, append([]uint32(nil), placeCalls...)}
		case 27: // nox_xxx_zombieBurnDeleteCheck_544CA0
			sub := int(seed/30) % 3
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // !isZombie
				u1.set16(4, 1)
			case 1: // isZombie, !(v1[360] & 0x80000)
				u1.set16(4, 42)
				ud1.set32(1440, 0)
			case 2: // isZombie, v1[360] & 0x80000
				u1.set16(4, 42)
				ud1.set32(1440, 0x80000)
			}
			ctest_nox_xxx_zombieBurnDeleteCheck_544CA0((*uint32)(u1.ptr(0)))
			ret = u1.u32(16)
		case 28: // nox_xxx_zombieBurnDelete_544CE0
			sub := int(seed/30) % 3
			u1.set32(12, 0xFF)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			switch sub {
			case 0: // v1 == 0
				u1.set32(508, 0)
			case 1: // v1 != 0 && !(v1.class & 4)
				u1.setPtr(508, u2)
				u2.set32(8, 2)
			case 2: // v1 != 0 && (v1.class & 4)
				u1.setPtr(508, u2)
				u2.set32(8, 4)
			}
			ctest_nox_xxx_zombieBurnDelete_544CE0((*uint32)(u1.ptr(0)))
			ret = []any{u1.u32(12), u1.u32(16)}
		case 29: // nox_xxx_mobActionDead2_544EC0
			sub := int(seed/30) % 7
			u1.set32(8, 2)
			u1.set32(56, math.Float32bits(100))
			u1.set32(60, math.Float32bits(100))
			u1.setPtr(556, hp1)
			switch sub {
			case 0: // isZombie, v2 & 0x80000
				u1.set16(4, 42)
				ud1.set32(1440, 0x80000)
			case 1: // isZombie, frame - v1[137] <= v1[123]
				u1.set16(4, 42)
				ud1.set32(137*4, 195)
				ud1.set32(123*4, 10)
			case 2: // isZombie, frame - v1[137] > v1[123], v2 & 0x100000
				u1.set16(4, 42)
				ud1.set32(137*4, 100)
				ud1.set32(123*4, 10)
				ud1.set32(1440, 0x100000)
			case 3: // isZombie, frame - v1[137] > v1[123], !(v2 & 0x100000), v1[299] == 0
				u1.set16(4, 42)
				ud1.set32(137*4, 100)
				ud1.set32(123*4, 10)
			case 4: // isZombie, frame - v1[137] > v1[123], !(v2 & 0x100000), v1[299] != 0
				u1.set16(4, 42)
				ud1.set32(137*4, 100)
				ud1.set32(123*4, 10)
				ud1.set32(299*4, 1)
			case 5: // !isZombie, !(def[92] & 1)
				u1.set16(4, 1)
				def1[92] = 0
			case 6: // !isZombie, def[92] & 1
				u1.set16(4, 1)
				def1[92] = 1
			}
			ctest_nox_xxx_mobActionDead2_544EC0(u1.addr(0))
			ret = []any{u1.u32(16), ud1.u32(1440)}
		}
		res = append(res, seed, fnCase, ret, append([]uint32(nil), moveCalls...))
	}
	require.Equal(t, "eaa4d80f5016fb1c2f5c693bb03bd8b86f255f57", hashResults(res...))
}
