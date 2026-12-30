package legacy

import (
	"math"
	"testing"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

// Unit tests of C functions of quest float script builtins, mapgen room positioning and random
// offsets, client linear prediction and summon start FX net packets, room edge midpoint helpers,
// room decor assignment, room grid placement, random float scaling, spell inversion, sentry trap
// area checks, mana drain target search, projectile velocity lead calculation, monster direction
// and aggression thresholds, monster random cast recoil, and monster nearby usable item search.
// The expected values are those of the original C code.

func TestQuestRoomsPredictSummonDecorInversionDrainProjectilesMonsters(t *testing.T) {
	s := newTestServer(t)
	vm := newTestScript(t, s)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	tp := &testPlatform{Platform: platform.Get()}
	platform.Set(tp)
	setGameFlags(t, noxflags.GameHost)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(func() {
		platform.Set(tp.Platform)
		s.Walls.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	head := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	_ = cmemmap(0x5D4594, 1570140, 132).restored(t)
	mapName := cmemmap(0x5D4594, 1570008, 132).restored(t)
	sep := cmemmap(0x587000, 217952, 2).restored(t)
	sep2 := cmemmap(0x587000, 217960, 2).restored(t)
	sep.set8(0, ':')
	sep.set8(1, 0)
	sep2.set8(0, ':')
	sep2.set8(1, 0)
	for i := range mapName {
		mapName[i] = 0
	}
	copy(mapName, "Estate")
	strs := []string{"Estate:Key", "Estate:Missing"}
	setTestScriptStrings(t, s, strs...)

	mgRandMode := cmemmap(0x5D4594, 2487660, 4).restored(t)
	mgGrid := cmemmap(0x5D4594, 2487588, 60).restored(t)
	trap2487716 := cmemmap(0x5D4594, 2487716, 4).restored(t)
	drain2487828 := cmemmap(0x5D4594, 2487828, 56).restored(t)
	item2489440 := cmemmap(0x5D4594, 2489440, 12).restored(t)
	trigTbl := cmemmap(0x587000, 194136, 2048).restored(t)
	for i := 0; i < 256; i++ {
		ang := float64(i) * (2 * math.Pi / 256.0)
		trigTbl.set32(8*i, math.Float32bits(float32(math.Cos(ang))))
		trigTbl.set32(8*i+4, math.Float32bits(float32(math.Sin(ang))))
	}

	var canUseFlag bool
	oldCanUse := Nox_xxx_playerClassCanUseItem_57B3D0
	Nox_xxx_playerClassCanUseItem_57B3D0 = func(item *server.Object, cl player.Class) bool {
		return canUseFlag
	}
	t.Cleanup(func() { Nox_xxx_playerClassCanUseItem_57B3D0 = oldCanUse })

	questObj := newCmem(t, 148)
	copy(questObj[:128], "Estate:Key\x00")
	room1 := newCmem(t, 380)
	room2 := newCmem(t, 380)
	pt := newCmem(t, 8)
	mgCtx := newCmem(t, 256)
	decor := newCmem(t, 224)
	unit1, ud1 := newObject(t), newCmem(t, 2176)
	unit2, ud2 := newObject(t), newCmem(t, 2176)

	var res []any
	for seed := uint64(0); seed < 120; seed++ {
		r := newTestRand(seed)
		tp.rand = func() int { return r.IntN(0x8000) }
		resetTestServer(s)
		net.reset(t, r)
		nl.take()
		snd.evs = snd.evs[:0]
		s.Players.ResetAll()

		// 1. nox_script_GetQuestFloat_514C60
		questObj.set32(136, math.Float32bits(float32(seed)*1.5-10.0))
		questObj.set32(140, 0)
		head.setPtr(0, questObj)
		vm.stack = append(vm.stack[:0], int32(seed%2))
		r1 := ctest_nox_script_GetQuestFloat_514C60()

		// 2. nox_xxx_mapGenSetRoomPos_521880, sub_521B00, sub_521B30, sub_521B60, sub_521B90
		clear(room1)
		// 2. nox_xxx_mapGenSetRoomPos_521880 and sub_521B00/B30/B60/B90
		clear(room1)
		clear(room2)
		room1.set32(12, uint32(4+seed%5))                                   // width
		room1.set32(16, uint32(4+(seed/2)%5))                               // height
		room1.set32(20, math.Float32bits(float32(int(seed%11)-5)*30.0))     // pos.x
		room1.set32(24, math.Float32bits(float32(int((seed/2)%11)-5)*30.0)) // pos.y
		room1.set32(28, math.Float32bits(float32(2+seed%5)*32.526913))      // size.x
		room1.set32(32, math.Float32bits(float32(2+(seed/3)%5)*32.526913))  // size.y
		room2.set32(12, uint32(1+seed%3))                                   // width
		room2.set32(16, uint32(1+(seed/2)%3))                               // height
		room2.set32(20, math.Float32bits(float32(int(seed%7)-3)*25.0))      // pos.x
		room2.set32(24, math.Float32bits(float32(int((seed/3)%7)-3)*25.0))  // pos.y
		pt.set32(0, math.Float32bits(float32(int(seed%9)-4)*40.0))
		pt.set32(4, math.Float32bits(float32(int((seed/3)%9)-4)*40.0))
		_ = ctest_nox_xxx_mapGenSetRoomPos_521880((*nox_mapgen_room_t)(room1.ptr(0)), (*float2)(pt.ptr(0)))
		mgRandMode.set32(0, uint32(seed%2))
		b0 := ctest_sub_521B00((*nox_mapgen_room_t)(room1.ptr(0)), (*nox_mapgen_room_t)(room2.ptr(0)))
		b1 := ctest_sub_521B30((*nox_mapgen_room_t)(room1.ptr(0)), (*nox_mapgen_room_t)(room2.ptr(0)))
		b2 := ctest_sub_521B60((*nox_mapgen_room_t)(room1.ptr(0)), (*nox_mapgen_room_t)(room2.ptr(0)))
		b3 := ctest_sub_521B90((*nox_mapgen_room_t)(room1.ptr(0)), (*nox_mapgen_room_t)(room2.ptr(0)))

		// 3. sub_523C30 and sub_523CB0
		room1.set32(0, uint32(1+seed%5)) // kind 1..5 (cases 2, 3, 4, 5, default)
		pt.set32(0, 0)
		pt.set32(4, 0)
		_ = ctest_sub_523C30((*nox_mapgen_room_t)(room1.ptr(0)), (*types.Pointf)(intPtr(pt.addr(0))))
		c30 := []uint32{pt.u32(0), pt.u32(4)}
		pt.set32(0, 0)
		pt.set32(4, 0)
		_ = ctest_sub_523CB0((*nox_mapgen_room_t)(room1.ptr(0)), (*types.Pointf)(intPtr(pt.addr(0))))
		cb0 := []uint32{pt.u32(0), pt.u32(4)}

		// 4. sub_524070, sub_526260, sub_526BC0
		clear(mgCtx)
		clear(decor)
		room1.set32(364, 1)
		if seed%2 == 0 {
			mgCtx.set32(184+8, 0)
		} else {
			decor.set32(72, 10)  // frequency
			decor.set32(76, 0)   // room_size_min
			decor.set32(80, 100) // room_size_max
			decor.set32(60, 0)   // kind
			decor.set8(66, 0)    // field_66
			mgCtx.setPtr(184, decor)
			mgCtx.set32(184+8, 5)
		}
		dRes := ctest_sub_524070((*mapgen.Theme)(intPtr(mgCtx.addr(0))), (*nox_mapgen_room_t)(room1.ptr(0)))

		mgGrid.set32(20, 0) // index at 2487608
		mgGrid.set32(0, uint32(seed%3))
		for j := 0; j < 3; j++ {
			mgGrid.set32(24+8*j, math.Float32bits(float32(int(seed+uint64(j))%7-3)*50.0+10.0))
			mgGrid.set32(28+8*j, math.Float32bits(float32(int(seed+uint64(j*2))%7-3)*50.0+10.0))
		}
		g260 := ctest_sub_526260((*nox_mapgen_room_t)(room1.ptr(0)), pt.ptr(0))
		pt260 := []uint32{pt.u32(0), pt.u32(4), mgGrid.u32(20)}
		r6bc := math.Float32bits(float32(ctest_sub_526BC0(float32(seed)*2.0, float32(seed)*5.0+10.0)))

		// 5. nox_xxx_netClientPredictLinear_523530 and nox_xxx_sendSummonStartFX_5236F0
		clear(unit1)
		clear(ud1)
		setObjServer(t, unit1, s)
		unit1.setPtr(748, ud1)
		unit1.set16(4, uint16(10+seed%20))
		unit1.set32(32, uint32(100+seed))
		unit1.set32(56, math.Float32bits(float32(100+seed*3)))
		unit1.set32(60, math.Float32bits(float32(200+seed*5)))
		unit1.set32(80, math.Float32bits(float32(int(seed%7)-3)*0.5))
		unit1.set32(84, math.Float32bits(float32(int((seed/2)%7)-3)*0.5))
		unit1.set32(112, math.Float32bits(0.75))
		unit1.set16(124, uint16((seed*17)&0xFF))
		if seed%2 == 0 {
			pInfo1 := cmemAt(s.Players.NewRaw(100).C(), 4800)
			pInfo1.set8(2064, uint8(seed%4))
			pInfo1.setPtr(2056, unit1)
			ud1.setPtr(276, pInfo1)
		}
		_ = ctest_nox_xxx_netClientPredictLinear_523530(unit1.addr(0))
		pt.set32(0, math.Float32bits(float32(50+seed*2)))
		pt.set32(4, math.Float32bits(float32(80+seed*3)))
		fxRes := ctest_nox_xxx_sendSummonStartFX_5236F0(int16(seed+1), pt.ptr(0), int8(seed%8), int16(seed*3), int16(seed*5))

		// 6. sub_52BEB0, sub_52D060, sub_52E610
		ud1.set32(16, uint32(5+seed%10))
		ud1.set32(20, uint32(6+seed%10))
		rBeb := ctest_sub_52BEB0(int32(1+seed%5), 0, (*nox_object_t)(intPtr(unit2.addr(0))), unit1.addr(0))
		ctest_sub_52D060((*server.Object)(intPtr(unit1.addr(0))), unit2.addr(0))
		rE61 := ctest_sub_52E610(pt.ptr(0), unit1.addr(0))

		// 7. nox_xxx_projAddVelocitySmth_533080, sub_534120, 534320, 534390, 5343C0, 534400
		clear(unit2)
		clear(ud2)
		setObjServer(t, unit2, s)
		unit2.setPtr(748, ud2)
		unit2.set32(56, math.Float32bits(float32(130+seed*2)))
		unit2.set32(60, math.Float32bits(float32(240+seed*3)))
		unit2.set32(80, math.Float32bits(4.0))
		unit2.set32(84, math.Float32bits(-3.0))
		_ = ctest_nox_xxx_projAddVelocitySmth_533080((*server.Object)(intPtr(unit1.addr(0))), unit2.addr(0), float32(5+seed%10), (*types.Pointf)(intPtr(pt.addr(0))))
		projPt := []uint32{pt.u32(0), pt.u32(4)}

		unit1.set16(124, uint16(seed%8)*32)
		pt.set32(0, math.Float32bits([]float32{1.0, -1.0, 0.0}[seed%3]))
		pt.set32(4, math.Float32bits([]float32{0.0, 1.0, -1.0}[(seed/3)%3]))
		r412 := ctest_sub_534120((*server.Object)(intPtr(unit1.addr(0))), (*float2)(pt.ptr(0)))

		unit1.set32(548, math.Float32bits([]float32{0.0, 0.005, 0.01, 0.5}[seed%4]))
		ud1.set32(1304, math.Float32bits([]float32{0.05, 0.2, 0.5, 0.8}[seed%4]))
		r320 := ctest_nox_xxx_monsterIsMoveing_534320((*server.Object)(intPtr(unit1.addr(0))))
		r390 := ctest_nox_xxx_monsterCanAttackAtWill_534390((*nox_object_t)(unit1.ptr(0)))
		r3c0 := ctest_sub_5343C0((*server.Object)(intPtr(unit1.addr(0))))
		r400 := ctest_sub_534400((*server.Object)(intPtr(unit1.addr(0))))

		// 8. nox_xxx_mobCastRandomRecoil_541490
		ud1.set32(1320, math.Float32bits(float32(seed%10)*0.1))
		pt.set32(0, 0)
		pt.set32(4, 0)
		ctest_nox_xxx_mobCastRandomRecoil_541490((*server.Object)(intPtr(unit1.addr(0))), unit2.ptr(0), (*float2)(pt.ptr(0)))
		recoilPt := []uint32{pt.u32(0), pt.u32(4)}

		// 9. sub_544AE0 and sub_544B20
		r4ae := ctest_sub_544AE0(unit1.addr(0), 75.0)
		item2489440.set32(0, 0)
		item2489440.set32(8, math.Float32bits([]float32{10.0, 100000.0}[seed%2]))
		if (seed/2)%2 == 0 {
			unit2.set32(8, 0)
		} else {
			unit2.set32(8, 0x1000000)
		}
		canUseFlag = (seed/4)%2 == 0
		if (seed/8)%2 == 0 {
			unit1.set32(340, 1<<2) // ENCHANT_BLINDED -> CanInteract false
		} else {
			unit1.set32(340, 0)
		}
		ctest_sub_544B20(unit2.addr(0), unit1.addr(0))
		b20Got := item2489440.u32(0) == uint32(unit2.addr(0))

		res = append(res,
			r1, append([]int32(nil), vm.stack...),
			room1.u32(4), room1.u32(8), room1.u32(36), room1.u32(40), room1.u32(44), room1.u32(48),
			math.Float32bits(float32(b0)), math.Float32bits(float32(b1)),
			math.Float32bits(float32(b2)), math.Float32bits(float32(b3)),
			c30, cb0, dRes != 0, room1.u32(372) != 0,
			g260, pt260, r6bc,
			fxRes, nl.take(), net.sent(), snd.take(testMems{unit1, unit2}),
			rBeb, trap2487716.u32(0), rE61, drain2487828.clone(),
			projPt, r412, r320, r390, r3c0, r400,
			recoilPt, r4ae, b20Got, item2489440.u32(8),
		)
	}
	vm.stack = vm.stack[:0]
	require.Equal(t, "3004c6537ef79740906f61120c302d38a4e0f235", hashResults(res...))
}
