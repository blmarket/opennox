package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type testClient277 struct {
	*testClient275
	ctrl *testCtrl234
}

func (c *testClient277) GetCtrlEvent() CtrlEventHandler { return c.ctrl }

func TestSmallLegacyFiles277(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(12345)
	s.Rand.Logic.Reset(12345)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	sounds := traceSounds(t, s)

	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	tg := newTestGUI(t)
	var calls []any
	r201 := &testRender201{calls: &calls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := &client.Client{GUI: tg.g, Server: s}
	lightMem := newCmem(t, 32)
	rc := &testClient277{
		testClient275: &testClient275{
			testClient: &testClient{c: cl},
			r:          &testRender275{testRender201: r201},
			sm:         strman.New(),
			light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
			calls:      &calls,
		},
		ctrl: &testCtrl234{calls: &calls},
	}
	oldClient, oldImg := GetClient, Nox_xxx_gLoadImg
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image { return nil }
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg = oldClient, oldImg
		cl.Objs.List1 = nil
	})

	// Save & restore globals used by Batch 277.
	saveU32 := func(p *uint32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveI32 := func(p *int32) {
		v := *p
		t.Cleanup(func() { *p = v })
	}
	saveU32(ctestvar_dword_5d4594_1305680_277())
	saveU32(ctestvar_dword_5d4594_1305684_277())
	saveU32(ctestvar_dword_5d4594_1303452_277())
	saveU32(ctestvar_dword_5d4594_1045460_277())
	saveU32(ctestvar_dword_5d4594_1045464_277())
	saveU32(ctestvar_dword_5d4594_1045468_277())
	saveU32(ctestvar_dword_5d4594_1313740_277())
	saveU32(ctestvar_dword_5d4594_1313816_277())
	saveU32(ctestvar_dword_5d4594_2523776_277())
	saveU32(ctestvar_dword_5d4594_2523780_277())
	saveU32(ctestvar_dword_5d4594_2523804_277())
	saveU32(ctestvar_dword_8531A0_2576_277())
	saveI32(ctestvar_nox_win_width_277())
	saveI32(ctestvar_nox_win_height_277())

	cmemAt(memmap.PtrOff(0x587000, 185464), 4).restored(t).set32(0, 10000)

	var res []any

	// 1. nox_thing_pressure_plate_draw (client__draw__pressureplatedraw.c)
	{
		vp := newCmem(t, 64)
		vp.set32(0, 100)
		vp.set32(4, 200)
		vp.set32(16, 10)
		vp.set32(20, 20)
		dr := newCmem(t, 512)
		dr.set32(12, 300)
		dr.set32(16, 400)
		dr.setf32(64, -10.0)
		dr.setf32(68, -20.0)
		dr.setf32(72, 10.0)
		dr.setf32(76, -20.0)
		dr.setf32(80, 10.0)
		dr.setf32(84, 20.0)
		dr.setf32(88, -10.0)
		dr.setf32(92, 20.0)
		// All 6 color bytes 0 -> early return 1, no draw calls
		calls = nil
		r1 := ctest_nox_thing_pressure_plate_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r1)
		require.Empty(t, calls)
		// Non-zero color bytes -> 2 passes * 4 lines = 8 lines
		dr.set8(432, 10)
		dr.set8(433, 20)
		dr.set8(434, 30)
		dr.set8(435, 40)
		dr.set8(436, 50)
		dr.set8(437, 60)
		r2 := ctest_nox_thing_pressure_plate_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r2)
		res = append(res, "plate", r1, r2, len(calls), calls)
	}

	// 2. nox_thing_undead_killer_draw (client__draw__udeddraw.c)
	{
		*memmap.PtrUint32(0x5D4594, 1313728) = 1
		*memmap.PtrUint32(0x5D4594, 1313732) = 0x112233
		*memmap.PtrUint32(0x5D4594, 1313736) = 0
		t.Cleanup(func() {
			*memmap.PtrUint32(0x5D4594, 1313728) = 0
			*memmap.PtrUint32(0x5D4594, 1313732) = 0
			*memmap.PtrUint32(0x5D4594, 1313736) = 0
		})
		vp := newCmem(t, 64)
		vp.set32(0, 100)
		vp.set32(4, 200)
		vp.set32(16, 10)
		vp.set32(20, 20)
		dr := newCmem(t, 512)
		dr.set32(12, 300)
		dr.set32(16, 400)
		dr.set16(104, 5)
		dr.set16(106, 7)
		dr.set32(316, 180) // gameFrame(200) - 180 = 20 <= 70
		dr.set32(324, 310)
		dr.set32(328, 410)
		calls = nil
		r1 := ctest_nox_thing_undead_killer_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r1)
		// Far distance so v10 < 0 -> clamped to 1
		dr.set32(324, 3000)
		dr.set32(328, 4000)
		r2 := ctest_nox_thing_undead_killer_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r2)
		res = append(res, "uded", r1, r2, len(calls))
	}

	// 3. nox_thing_harpoon_draw & nox_thing_harpoon_rope_draw (client__draw__harpoondraw.c)
	{
		vp := newCmem(t, 64)
		vp.set32(0, 100)
		vp.set32(4, 200)
		vp.set32(16, 10)
		vp.set32(20, 20)
		dr := newCmem(t, 512)
		// Case A: byte 432 == 0 (direct coordinates)
		dr.set8(432, 0)
		dr.set16(437, 150)
		dr.set16(439, 250)
		dr.set16(441, 200)
		dr.set16(443, 300)
		calls = nil
		r1 := ctest_nox_thing_harpoon_rope_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r1)
		c1 := *memmap.PtrUint32(0x5D4594, 1312492)
		c2 := *memmap.PtrUint32(0x5D4594, 1312496)
		// Case B: byte 432 != 0, net codes not found -> returns 1 without drawing
		dr.set8(432, 1)
		dr.set32(437, 0x1234)
		dr.set32(441, 0x80005678)
		r2 := ctest_nox_thing_harpoon_rope_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r2)
		res = append(res, "harpoon", r1, r2, c1, c2, len(calls))
	}

	// 4. nox_thing_vortex_draw (client__draw__vortexdraw.c)
	{
		for i := 0; i < 256; i++ {
			*memmap.PtrInt32(0x587000, 192088+uintptr(8*i)) = int32(i%17 - 8)
			*memmap.PtrInt32(0x587000, 192092+uintptr(8*i)) = int32((i+5)%17 - 8)
		}
		t.Cleanup(func() {
			for i := 0; i < 256; i++ {
				*memmap.PtrInt32(0x587000, 192088+uintptr(8*i)) = 0
				*memmap.PtrInt32(0x587000, 192092+uintptr(8*i)) = 0
			}
			*memmap.PtrUint32(0x5D4594, 1313820) = 0
		})
		*memmap.PtrUint32(0x5D4594, 1313820) = 0
		vp := newCmem(t, 64)
		vp.set32(0, 0)
		vp.set32(4, 0)
		vp.set32(8, 800)
		vp.set32(12, 600)
		vp.set32(16, 0)
		vp.set32(20, 0)
		dr := newCmem(t, 512)
		dr.set32(12, 300)
		dr.set32(16, 300)
		dr.set16(104, 10)
		dr.set32(432, 0x112233)
		dr.set32(436, 0x445566)
		dr.set32(440, 300)
		dr.set32(444, 300)
		dr.set8(448, 2)  // angle
		dr.set8(449, 4)  // positive step -> v7 = 2 - 8 = -6 -> +256 = 250
		dr.set8(450, 32) // radius
		dr.set8(451, 5)  // z step
		calls = nil
		r1 := ctest_nox_thing_vortex_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r1)
		ang1 := dr.u8(448)
		z1 := int16(dr.u16(104))
		rad1 := dr.u8(450)
		// Second call with negative step (signed char -4 -> 252) so v7 >= 256 wraps
		dr.set8(448, 254)
		dr.set8(449, 0xFC) // -4
		r2 := ctest_nox_thing_vortex_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r2)
		res = append(res, "vortex", r1, r2, ang1, z1, rad1, dr.u8(448), int16(dr.u16(104)), dr.u8(450), *ctestvar_dword_5d4594_1313816_277(), len(calls))
	}

	// 5. nox_thing_summon_effect_draw (client__draw__summondraw.c)
	{
		*ctestvar_dword_5d4594_1313740_277() = 42 // skip BlueSpark lookup
		vp := newCmem(t, 64)
		vp.set32(0, 0)
		vp.set32(4, 0)
		vp.set32(8, 800)
		vp.set32(12, 600)
		imgs := newCmem(t, 32)
		animInfo := newCmem(t, 64)
		animInfo.set32(0, uint32(imgs.addr(0)))
		animInfo.set32(4, uint32(imgs.addr(0)))
		animInfo.set8(8, 4) // frame count
		animInfo.set8(9, 1) // frame delay
		animInfo.set32(12, 2)
		subDr := newCmem(t, 512)
		subDr.set32(300, uint32(ctest_277_dummy_draw_ptr()))
		dr := newCmem(t, 512)
		dr.set32(12, 300)
		dr.set32(16, 400)
		dr.set32(128, 3) // v2[32]
		dr.set32(304, uint32(animInfo.addr(0)))
		dr.set32(308, 1)   // v2[77]
		dr.set32(316, 195) // v2[79]: gameFrame(200) - 195 = 5 < 10
		dr.set32(432, uint32(subDr.addr(0)))
		dr.set16(436, 10) // *((uint16*)v2 + 218) = 10
		ctest_277_dummy_draw_calls_reset()
		calls = nil
		r1 := ctest_nox_thing_summon_effect_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		require.Equal(t, int32(1), r1)
		require.Equal(t, int32(1), ctest_277_dummy_draw_calls_get())
		require.Equal(t, uint32(300), dr.u32(12))
		require.Equal(t, uint32(400), dr.u32(16))
		require.Equal(t, uint32(1), dr.u32(308))
		require.Equal(t, uint32(2), animInfo.u32(12))
		res = append(res, "summon", r1, ctest_277_dummy_draw_calls_get(), dr.u32(12), dr.u32(16), dr.u32(308), animInfo.u32(12))
	}

	// 6. sub_4CCEA0 (client__drawable__update__fireball.c)
	{
		*memmap.PtrUint32(0x5D4594, 1522964) = 77
		t.Cleanup(func() { *memmap.PtrUint32(0x5D4594, 1522964) = 0 })
		dr := newCmem(t, 64)
		// v6 = abs(v4) + abs(v3) = 2 + 2 = 4 -> 4/7 == 0 -> no-op
		dr.set32(12, 102)
		dr.set32(16, 202)
		dr.set32(32, 100)
		dr.set32(36, 200)
		ctest_sub_4CCEA0((*client.Drawable)(dr.ptr(0)), 5)
		res = append(res, "fireball_noop", *memmap.PtrUint32(0x5D4594, 1522964))
	}

	// 7. nox_xxx_unitGiveXP_4EF270 & nox_xxx_soloMonsterKillReward_4EE500_obj_health (server__object__health.c)
	{
		oldGameGet, old4DB1C0 := Nox_xxx_gameGet_4DB1B0, Sub_4DB1C0
		Nox_xxx_gameGet_4DB1B0 = func() bool { return true }
		Sub_4DB1C0 = func() unsafe.Pointer { return unsafe.Pointer(uintptr(1)) }
		t.Cleanup(func() {
			Nox_xxx_gameGet_4DB1B0 = oldGameGet
			Sub_4DB1C0 = old4DB1C0
		})
		*memmap.PtrFloat32(0x587000, 206148) = 0.5
		t.Cleanup(func() { *memmap.PtrFloat32(0x587000, 206148) = 0 })

		pUnit := newCmem(t, 1024)
		pUnit.set8(8, 4) // player flag
		pUnit.setf32(28, 100.0)
		ud := newCmem(t, 512)
		pInfo := newCmem(t, 5120)
		ud.set32(276, uint32(pInfo.addr(0)))
		pUnit.set32(748, uint32(ud.addr(0)))
		// XP already >= a2 -> returns 0.0
		g0 := ctest_nox_xxx_unitGiveXP_4EF270(uintptr(pUnit.ptr(0)), 80.0)
		require.Equal(t, 0.0, g0)
		// XP < a2 -> adds (200 - 100) * 0.5 + 1.0 = 51.0
		g1 := ctest_nox_xxx_unitGiveXP_4EF270(uintptr(pUnit.ptr(0)), 200.0)
		require.InDelta(t, 51.0, g1, 1e-5)
		require.InDelta(t, 151.0, pUnit.f32(28), 1e-5)

		// soloMonsterKillReward: null, flag off, direct player kill
		ctest_nox_xxx_soloMonsterKillReward_4EE500_obj_health(nil)
		monster := newCmem(t, 1024)
		monster.setf32(28, 300.0)
		monster.set32(520, uint32(pUnit.addr(0)))
		noxflags.UnsetGame(noxflags.GameFlag(2048))
		ctest_nox_xxx_soloMonsterKillReward_4EE500_obj_health((*server.Object)(monster.ptr(0)))
		xpBefore := pUnit.f32(28)
		noxflags.SetGame(noxflags.GameFlag(2048))
		ctest_nox_xxx_soloMonsterKillReward_4EE500_obj_health((*server.Object)(monster.ptr(0)))
		xpAfter := pUnit.f32(28)
		require.Greater(t, xpAfter, xpBefore)
		res = append(res, "health", math.Float64bits(g0), math.Float64bits(g1), math.Float32bits(xpBefore), math.Float32bits(xpAfter))
	}

	// 8. sub_57AF30 (common__gamemech__pausefx.c)
	{
		old413A00, oldTicks := Sub_413A00, PlatformTicks
		var pauseCalls []int
		Sub_413A00 = func(v int) { pauseCalls = append(pauseCalls, v) }
		PlatformTicks = func() uint64 { return 123456 }
		t.Cleanup(func() {
			Sub_413A00 = old413A00
			PlatformTicks = oldTicks
		})
		*ctestvar_dword_5d4594_2523804_277() = 0
		*ctestvar_dword_5d4594_2523776_277() = 0
		*ctestvar_dword_5d4594_2523780_277() = 0
		*memmap.PtrUint32(0x5D4594, 2523796) = 0
		*memmap.PtrUint32(0x5D4594, 2523800) = 99
		*memmap.PtrUint32(0x5D4594, 2523772) = 99
		// Branch: a1 == 0, a2 == 2 -> sets 2523796=0, 2523800=0, 2523772=2, 2523804=1
		ctest_sub_57AF30(0, 2)
		v796_a := *memmap.PtrUint32(0x5D4594, 2523796)
		v772_a := *memmap.PtrUint32(0x5D4594, 2523772)
		v804_a := *ctestvar_dword_5d4594_2523804_277()
		// Guard: dword_5d4594_2523804 == 1 -> no-op
		ctest_sub_57AF30(0, 0)
		require.Equal(t, uint32(2), *memmap.PtrUint32(0x5D4594, 2523772))
		// Reset pause state and test a2 == 0 with a1 == 0 -> sets 2523796=5000
		*ctestvar_dword_5d4594_2523804_277() = 0
		Sub_413A00(0)
		ctest_sub_57AF30(0, 0)
		v796_b := *memmap.PtrUint32(0x5D4594, 2523796)
		v772_b := *memmap.PtrUint32(0x5D4594, 2523772)
		Sub_413A00(0)
		*ctestvar_dword_5d4594_2523804_277() = 0
		res = append(res, "pausefx", v796_a, v772_a, v804_a, v796_b, v772_b, pauseCalls)
	}

	// 9. nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide (server__magic__plyrgide.c)
	{
		u := newCmem(t, 1024)
		ud := newCmem(t, 512)
		pInfo := newCmem(t, 5120)
		ud.set32(276, uint32(pInfo.addr(0)))
		u.set32(748, uint32(ud.addr(0)))
		// Non-player -> 0
		u.set8(8, 0)
		r0 := ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(uintptr(u.ptr(0)), 5, 1)
		// Player, out of range -> 0
		u.set8(8, 4)
		r1 := ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(uintptr(u.ptr(0)), 0, 1)
		r2 := ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(uintptr(u.ptr(0)), 41, 1)
		// Set up guide-group table at 0x587000 + 216292: group {5, 6, 7, 0}, terminator 0
		grp := newCmem(t, 16)
		grp.set32(0, 5)
		grp.set32(4, 6)
		grp.set32(8, 7)
		grp.set32(12, 0)
		*memmap.PtrUint32(0x587000, 216292) = uint32(grp.addr(0))
		*memmap.PtrUint32(0x587000, 216296) = 0
		t.Cleanup(func() {
			*memmap.PtrUint32(0x587000, 216292) = 0
			*memmap.PtrUint32(0x587000, 216296) = 0
		})
		// Award guide 5 with a3=1
		r3 := ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(uintptr(u.ptr(0)), 5, 1)
		// Award guide 5 again -> already awarded -> 0
		r4 := ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(uintptr(u.ptr(0)), 5, 1)
		// Award guide 8 with a3=0
		r5 := ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(uintptr(u.ptr(0)), 8, 0)
		res = append(res, "plyrgide", r0, r1, r2, r3, r4, r5,
			pInfo.u32(4244+4*5), pInfo.u32(4244+4*6), pInfo.u32(4244+4*7), pInfo.u32(4244+4*8))
	}

	// 10. sub_530A30_spell_execdur (server__magic__spell__execdur.c)
	{
		s.Walls.Init()
		t.Cleanup(func() { s.Walls.Free() })
		// Set teleport-blocked tile IDs so (-10,-10) -> tileN == -1 can hit both branches.
		old26516 := *memmap.PtrInt32(0x587000, 26516)
		old26520 := *memmap.PtrInt32(0x587000, 26520)
		old26524 := *memmap.PtrInt32(0x587000, 26524)
		old26528 := *memmap.PtrInt32(0x587000, 26528)
		old26532 := *memmap.PtrInt32(0x587000, 26532)
		t.Cleanup(func() {
			*memmap.PtrInt32(0x587000, 26516) = old26516
			*memmap.PtrInt32(0x587000, 26520) = old26520
			*memmap.PtrInt32(0x587000, 26524) = old26524
			*memmap.PtrInt32(0x587000, 26528) = old26528
			*memmap.PtrInt32(0x587000, 26532) = old26532
		})
		*memmap.PtrInt32(0x587000, 26516) = 99
		*memmap.PtrInt32(0x587000, 26520) = 99
		*memmap.PtrInt32(0x587000, 26524) = 99
		*memmap.PtrInt32(0x587000, 26528) = 99
		*memmap.PtrInt32(0x587000, 26532) = 99

		spell := newCmem(t, 128)
		caster := newCmem(t, 1024)
		caster.set8(8, 4) // player
		ud := newCmem(t, 512)
		pInfo := newCmem(t, 5120)
		pInfo.set8(2064, 3) // player index
		ud.set32(276, uint32(pInfo.addr(0)))
		caster.set32(748, uint32(ud.addr(0)))
		caster.setf32(56, -10.0)
		caster.setf32(60, -10.0)
		spell.set32(8, 1)
		spell.set32(16, uint32(caster.addr(0)))
		spell.set32(48, 0) // should be filled from +16
		spell.setf32(52, -10.0)
		spell.setf32(56, -10.0)
		noxflags.UnsetGame(noxflags.GameFlag(2048))
		// Branch A: mapTileAllowTeleport == 0
		r1 := ctest_sub_530A30_spell_execdur(uintptr(spell.ptr(0)))
		filled48 := spell.u32(48) == uint32(caster.addr(0))
		frame68 := spell.u32(68)
		// Branch B: mapTileAllowTeleport == 1 (tileN == -1 matches 26516 == -1)
		*memmap.PtrInt32(0x587000, 26516) = -1
		r2 := ctest_sub_530A30_spell_execdur(uintptr(spell.ptr(0)))
		require.Equal(t, int32(1), r2)
		res = append(res, "execdur", r1, r2, filled48, frame68)
	}

	// 11. nox_xxx_loadGuides_427070 (common__magic__comguide.c)
	{
		nameBuf, freeName := alloc.CString("NonExistentGuideThing_277")
		defer freeName()
		oldPtr := *memmap.PtrUint32(0x587000, 70504)
		*memmap.PtrUint32(0x587000, 70504) = uint32(uintptr(unsafe.Pointer(nameBuf)))
		t.Cleanup(func() { *memmap.PtrUint32(0x587000, 70504) = oldPtr })
		r0 := ctest_nox_xxx_loadGuides_427070()
		require.Equal(t, int32(0), r0)
		res = append(res, "loadGuides", r0)
	}

	// 12. sub_49B4B0 & sub_49B6E0 (client__gui__guiggovr.c)
	{
		*ctestvar_nox_win_width_277() = 800
		*ctestvar_nox_win_height_277() = 600
		root := tg.g.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 200, 100, nil)
		for _, id := range []uint{10705, 10706, 10707, 10708, 10710, 10711, 10712} {
			ch := tg.g.NewWindowRaw(root, 0, 0, 0, 50, 20, nil)
			ch.SetID(id)
		}
		*ctestvar_dword_5d4594_1303452_277() = uint32(uintptr(root.C()))
		putUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1303460), 64), 0, "GGTitle")
		putUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1303464), 64), 0, "ObserverMsg")
		stats := newCmem(t, 16)
		stats.set16(2, 3)  // generators
		stats.set16(4, 7)  // secrets
		stats.set16(6, 12) // kills
		r1 := ctest_sub_49B4B0(stats.ptr(0))
		require.Equal(t, int32(200), r1)
		require.Equal(t, uint32(200), *memmap.PtrUint32(0x5D4594, 1303456))
		// sub_49B6E0 with normal player (non-31)
		*ctestvar_dword_8531A0_2576_277() = 0
		s.SetFrame(260)
		r2 := ctest_sub_49B6E0()
		tNormal := getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1301852), 256), 0)
		// sub_49B6E0 with observer player (byte +2064 == 31)
		obs := newCmem(t, 2100)
		obs.set8(2064, 31)
		*ctestvar_dword_8531A0_2576_277() = uint32(obs.addr(0))
		r3 := ctest_sub_49B6E0()
		tObs := getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1301852), 256), 0)
		require.Equal(t, "ObserverMsg", tObs)
		// sub_49B6E0 with null window
		*ctestvar_dword_5d4594_1303452_277() = 0
		r4 := ctest_sub_49B6E0()
		require.Equal(t, int32(0), r4)
		res = append(res, "guiggovr", r1, r2, r3, r4,
			getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1302172), 256), 0),
			getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1301916), 256), 0),
			getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1302428), 256), 0),
			getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1303196), 256), 0),
			tNormal, tObs)
		s.SetFrame(200)
	}

	// 13. sub_49C910 & sub_49C820 (client__gui__conntype.c)
	{
		*ctestvar_nox_win_width_277() = 800
		*ctestvar_nox_win_height_277() = 600
		keys := []string{"ConnType1", "ConnTypeLonger2", "Conn3", "Conn4"}
		var oldKeys [4]uint32
		for idx, k := range keys {
			cs, free := alloc.CString(k)
			defer free()
			oldKeys[idx] = *memmap.PtrUint32(0x587000, 164928+uintptr(4*idx))
			*memmap.PtrUint32(0x587000, 164928+uintptr(4*idx)) = uint32(uintptr(unsafe.Pointer(cs)))
		}
		t.Cleanup(func() {
			for idx := 0; idx < 4; idx++ {
				*memmap.PtrUint32(0x587000, 164928+uintptr(4*idx)) = oldKeys[idx]
			}
		})
		root := tg.g.NewWindowRaw(nil, 0, 10, 20, 200, 150, nil)
		c10352 := tg.g.NewWindowRaw(root, 0, 50, 60, 100, 80, nil)
		c10352.SetID(10352)
		c10353 := tg.g.NewWindowRaw(root, 0, 10, 10, 40, 20, nil)
		c10353.SetID(10353)
		*ctestvar_dword_5d4594_1305684_277() = uint32(uintptr(root.C()))
		rPtr := ctest_sub_49C910()
		require.Equal(t, uintptr(c10353.C()), rPtr)
		rm := cmemAt(root.C(), 64)
		c2m := cmemAt(c10352.C(), 64)
		c3m := cmemAt(c10353.C(), 64)
		res = append(res, "conntype_910",
			int32(rm.u32(8)), int32(rm.u32(12)), int32(rm.u32(16)), int32(rm.u32(20)), int32(rm.u32(24)), int32(rm.u32(28)),
			int32(c2m.u32(8)), int32(c2m.u32(12)), int32(c2m.u32(24)), int32(c2m.u32(28)),
			int32(c3m.u32(16)), int32(c3m.u32(20)), int32(c3m.u32(24)), int32(c3m.u32(28)))

		oldNewWnd := Nox_new_window_from_file
		t.Cleanup(func() { Nox_new_window_from_file = oldNewWnd })
		// Make nox_gui_xxx_check_446360() return 1 so nox_xxx_guiServerOptsLoad_457500 returns early cleanly.
		quit := cvar(ctestvar_nox_wnd_quitMenu_825760()).restored(t)
		quitW := newCmem(t, 64)
		quitW.set32(4, 0)
		quit.setPtr(0, quitW)
		var loadedNames []string
		Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
			loadedNames = append(loadedNames, name)
			if name == "conntype.wnd" {
				return root
			}
			return nil
		}
		r820 := ctest_sub_49C820()
		res = append(res, "conntype_820", loadedNames, r820)
	}

	// 14. nox_xxx_cliShowHelpGui_49C560 (client__gui__chathelp.c)
	{
		oldNewWnd := Nox_new_window_from_file
		t.Cleanup(func() { Nox_new_window_from_file = oldNewWnd })
		fname, freeFname := alloc.CString("sanchlp.wnd")
		defer freeFname()
		var oldFnames [4]uint32
		for idx := 0; idx < 4; idx++ {
			oldFnames[idx] = *memmap.PtrUint32(0x587000, 164512+uintptr(4*idx))
			*memmap.PtrUint32(0x587000, 164512+uintptr(4*idx)) = uint32(uintptr(unsafe.Pointer(fname)))
		}
		t.Cleanup(func() {
			for idx := 0; idx < 4; idx++ {
				*memmap.PtrUint32(0x587000, 164512+uintptr(4*idx)) = oldFnames[idx]
			}
		})
		// Case A: null window return
		Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
			return nil
		}
		rNull := ctest_nox_xxx_cliShowHelpGui_49C560()
		require.Equal(t, uintptr(0), rNull)

		// Case B: valid window, client mode (gameFlags without 1, without 4096)
		root := tg.g.NewWindowRaw(nil, 0, 0, 0, 200, 100, nil)
		c4102 := tg.g.NewWindowRaw(root, 0, 0, 0, 100, 40, nil)
		c4102.SetID(4102)
		Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
			return root
		}
		noxflags.UnsetGame(noxflags.GameHost | noxflags.GameFlag(4096))
		rCli := ctest_nox_xxx_cliShowHelpGui_49C560()
		txtCli := getUTF16Z(cmemAt(memmap.PtrOff(0x5D4594, 1304656), 256), 0)
		res = append(res, "chathelp", rNull, rCli == uintptr(root.C()), txtCli)
	}

	// 15. nox_xxx_guiObjlistLoad_4530C0 (client__gui__servopts__objlst.c)
	{
		oldNewWnd := Nox_new_window_from_file
		t.Cleanup(func() { Nox_new_window_from_file = oldNewWnd })
		parent := tg.g.NewWindowRaw(nil, 0, 0, 0, 400, 300, nil)
		root := tg.g.NewWindowRaw(nil, 0, 0, 0, 200, 150, nil)
		lbItem := newCmem(t, 64)
		lbItem.set32(0, 1)
		lbData := newCmem(t, 64)
		lbData.set32(24, uint32(lbItem.addr(0)))
		for id := uint(1510); id <= 1533; id++ {
			ch := tg.g.NewWindowRaw(root, 0, 0, 0, 50, 20, nil)
			ch.SetID(id)
			if id == 1510 {
				cmemAt(ch.C(), 64).set32(32, uint32(lbData.addr(0)))
			}
		}
		Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
			return root
		}
		noxflags.UnsetGame(noxflags.GameHost)
		rWep := ctest_nox_xxx_guiObjlistLoad_4530C0(int32(uintptr(parent.C())), 0x1000000)
		cntWep := *memmap.PtrUint32(0x5D4594, 1045472)
		rArm := ctest_nox_xxx_guiObjlistLoad_4530C0(int32(uintptr(parent.C())), 0x2000000)
		cntArm := *memmap.PtrUint32(0x5D4594, 1045476)
		res = append(res, "objlst", rWep == int32(uintptr(root.C())), cntWep, rArm == int32(uintptr(root.C())), cntArm)
	}

	var sndIDs []int
	for _, ev := range sounds.evs {
		sndIDs = append(sndIDs, int(ev.id))
	}
	res = append(res, "sounds", sndIDs)
	got := hashResults(res...)
	t.Logf("hash=%s", got)
	require.Equal(t, "6faf937316c6be52a204af23facd3fd99e786ffc", got)
}
