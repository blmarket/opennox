package legacy

import (
	"image"
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func (m cmem) f32(off int) float32 {
	return math.Float32frombits(m.u32(off))
}

func TestMonsterGenMoverWallCircleBoxGateTeleport(t *testing.T) {
	s := newTestServer(t)
	newServerObjs(t, s, 2000)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	wf := reflect.ValueOf(&s.Walls).Elem().FieldByName("defsCnt")
	*(*int)(unsafe.Pointer(wf.UnsafeAddr())) = 1
	s.Walls.DefByInd(0).Flags32 = 1
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	vm := &testScript270{testScript: &testScript{objs: make(map[int]*server.Object)}}
	oldSrv := GetServer
	GetServer = func() Server { return &testScriptServer270{testServer: &testServer{s: s}, vm: vm} }
	oldUnitMove := Nox_xxx_unitMove_4E7010
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, pos types.Pointf) {
		a1.PosVec = pos
		a1.NewPos = pos
	}
	t.Cleanup(func() {
		GetServer = oldSrv
		Nox_xxx_unitMove_4E7010 = oldUnitMove
		s.Walls.Free()
		s.Map.Free()
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.WPs.List = nil
		s.Players.ResetAll()
	})

	var res []any
	record := func(tag string, vals ...any) {
		res = append(res, tag)
		res = append(res, vals...)
	}

	// Tile grid for nox_xxx_tileNFromPoint_411160: 128 row pointers, rows of 128 cells of 44 bytes.
	tileGridPtr := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	tileRowPtrs := newCmem(t, 128*4)
	tileRowCells := newCmem(t, 128*44)
	for i := 0; i < 128; i++ {
		tileRowPtrs.setPtr(4*i, tileRowCells)
	}
	tileGridPtr.setPtr(0, tileRowPtrs)
	cmemmap(0x5D4594, 2598128, 32*16).restored(t)
	cmemmap(0x587000, 194136, 256*8).restored(t)
	cmemmap(0x587000, 192088, 256*8).restored(t)
	cmemmap(0x587000, 26516, 20).restored(t)

	// Collision hash table and physics constants so nox_xxx_collSysAddCollision_548630 is safe.
	cmemmap(0x5D4594, 2490520, 256*4).restored(t)
	hitAlloc := cvar(ctestvar_dword_5d4594_2491544()).restored(t)
	cvar(ctestvar_dword_5d4594_2491552()).restored(t)
	hitPool := newCmem(t, 16+20*1024)
	hitPool.set32(8, 1024)
	hitAlloc.setPtr(0, hitPool)
	cvar(ctestvar_dword_587000_292488()).restored(t).set32(0, math.Float32bits(1.0))
	cvar(ctestvar_dword_587000_292492()).restored(t).set32(0, math.Float32bits(1.0))
	cmemmap(0x587000, 292496, 32).restored(t)
	cmemmap(0x587000, 292520, 24*16).restored(t)
	cmemmap(0x587000, 292784, 32).restored(t)
	cmemmap(0x587000, 55744, 4).restored(t)
	cmemmap(0x5D4594, 527668, 16).restored(t)
	*memmap.PtrPtr(0x587000, 55744) = memmap.PtrOff(0x5D4594, 527672)

	// 1. nox_xxx_mgenSetCreaturePos_54ED50
	{
		a1 := newCmem(t, 800)
		ud1 := newCmem(t, 512)
		a1.setPtr(748, ud1)
		a1.setf32(56, 200.0)
		a1.setf32(60, 200.0)

		a2 := newCmem(t, 16)
		a3 := newCmem(t, 800)
		a4 := newCmem(t, 800)
		a4.set32(172, 2)
		a4.setf32(176, 5.0)

		// Subcase A: ud1[92] & 2 == 0, sub_54EF90 fails (tileAllowTeleport true -> !tileAllowTeleport false)
		ud1.set8(92, 0)
		for i := 0; i < 5; i++ {
			*memmap.PtrUint32(0x587000, uintptr(26516+4*i)) = 99
		}
		*memmap.PtrUint32(0x587000, 26520) = 0 // matches tile 0 -> allowTeleport returns 1
		r := ctest_nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)), (*server.Object)(intPtr(a3.addr(0))), a4.addr(0))
		record("mgenPos_fail", r)

		// Now disable allowTeleport for tile 0 (so !allowTeleport is true)
		*memmap.PtrUint32(0x587000, 26520) = 99

		// Subcase B: ud1[92] & 2 != 0, a3 == 0 -> skips first block, sub_54EF90 succeeds, a3 == 0 returns 1
		ud1.set8(92, 2)
		r = ctest_nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)), nil, a4.addr(0))
		record("mgenPos_no_a3", r, a2.u32(0), a2.u32(4))

		// Subcase C: ud1[92] & 2 != 0, a3 != 0, same pos (a1a.x == 0, a1a.y == 0), a4[16] & 0x4000 == 0 -> succeeds in first block
		a3.setf32(56, 200.0)
		a3.setf32(60, 200.0)
		a4.set32(16, 0)
		r = ctest_nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)), (*server.Object)(intPtr(a3.addr(0))), a4.addr(0))
		record("mgenPos_same_xy", r, a2.u32(0), a2.u32(4), a4.u16(124), a4.u16(126))

		// Subcase D: different pos (a1a.x != 0, a1a.y != 0), a4[16] & 0x4000 != 0, tileAllowTeleport returns 1 -> falls through to sub_54EF90 (which also fails), returns 0
		a3.setf32(56, 250.0)
		a3.setf32(60, 260.0)
		a4.set32(16, 0x4000)
		*memmap.PtrUint32(0x587000, 26520) = 0 // allowTeleport returns 1
		r = ctest_nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)), (*server.Object)(intPtr(a3.addr(0))), a4.addr(0))
		record("mgenPos_allowTele_blocked", r)
		*memmap.PtrUint32(0x587000, 26520) = 99

		// Subcase E: mapTraceRay fails in first block because a wall at (9, 9) blocks the ray from (200, 200) to (231.8, 231.8), while sub_54EF90 succeeds in (-1, 0) direction with a3 != 0!
		wl := s.Walls.CreateAtGrid(image.Pt(9, 9))
		wl.Dir0 = 2
		a3.setf32(56, 300.0)
		a3.setf32(60, 300.0)
		for i := 0; i < 256; i++ {
			*memmap.PtrFloat32(0x587000, uintptr(194136+8*i)) = -1.0
			*memmap.PtrFloat32(0x587000, uintptr(194140+8*i)) = 0.0
		}
		r = ctest_nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)), (*server.Object)(intPtr(a3.addr(0))), a4.addr(0))
		record("mgenPos_ray_blocked_fallback", r, a2.u32(0), a2.u32(4), a4.u16(124), a4.u16(126))
		s.Walls.Reset()

		// Subcase F: sub_54EF00 returns 1 (an active unit in s.Map covers the target point (200 - 45 = 155, 200))
		blocker := newCmem(t, 800)
		blocker.set8(8, 2)
		oBlock := asObjectS((*nox_object_t)(blocker.ptr(0)))
		oBlock.ObjFlags = object.FlagActive | object.FlagEnabled
		oBlock.PosVec = types.Ptf(155, 200)
		oBlock.NewPos = types.Ptf(155, 200)
		oBlock.Shape.Kind = server.ShapeKindCircle
		oBlock.Shape.Circle.R = 60
		oBlock.Shape.Circle.R2 = 3600
		s.Map.AddObjectToIndex(oBlock)
		a3.setf32(56, 110.0)
		a3.setf32(60, 200.0)
		r = ctest_nox_xxx_mgenSetCreaturePos_54ED50((*server.Object)(intPtr(a1.addr(0))), (*float2)(a2.ptr(0)), (*server.Object)(intPtr(a3.addr(0))), a4.addr(0))
		record("mgenPos_sub54EF00_blocked", r)
		oBlock.ObjFlags = 0
		s.Walls.Reset()
	}

	// 2. nox_xxx_mobGeneratorPick_54EBA0
	{
		s.Players.ResetAll()
		a1 := newCmem(t, 800)
		ud1 := newCmem(t, 512)
		a1.setPtr(748, ud1)
		a1.setf32(56, 200.0)
		a1.setf32(60, 200.0)
		a2 := newCmem(t, 16)
		a4 := newCmem(t, 800)
		a4.set32(172, 2)
		a4.setf32(176, 5.0)

		// Subcase A: no player units -> returns 0
		r := ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_no_players", r)

		// Create 3 player units to cover all loop conditions
		var pUnits, pUDs, pInfos []cmem
		for i := 0; i < 3; i++ {
			pl := s.Players.NewRaw(i)
			pi := cmemAt(pl.C(), 4800)
			pu := newCmem(t, 800)
			pud := newCmem(t, 512)
			pu.set32(8, 4)
			pu.setPtr(748, pud)
			pud.setPtr(276, pi)
			pi.setPtr(2056, pu)
			pi.setPtr(2060, pu)
			pi.set8(2064, uint8(i))
			pUnits = append(pUnits, pu)
			pUDs = append(pUDs, pud)
			pInfos = append(pInfos, pi)
		}
		// Player 0: v3[4] (float32 at offset 16) has integer cast & 0x8020 != 0
		pUnits[0].setf32(16, 32768.0)
		// Player 1: pi[3680] & 1 != 0
		pUnits[1].setf32(16, 0.0)
		pInfos[1].set8(3680, 1)
		// Player 2: active player
		pUnits[2].setf32(16, 0.0)
		pInfos[2].set8(3680, 0)

		// Subcase B: ud1[92] & 1 != 0, distance > 300.0 -> loop ends with v13 == 0 -> returns 0
		ud1.set32(92, 1)
		pUnits[2].setf32(56, 700.0)
		pUnits[2].setf32(60, 700.0)
		r = ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_flag1_far", r)

		// Subcase C: ud1[92] & 1 != 0, distance <= 300.0 -> calls mgenSetCreaturePos(a1, a2, 0, a4)
		pUnits[2].setf32(56, 250.0)
		pUnits[2].setf32(60, 250.0)
		r = ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_flag1_near", r, a2.u32(0), a2.u32(4))

		// Subcase D: ud1[92] == 0 (neither & 1 nor & 2) -> returns 0
		ud1.set32(92, 0)
		r = ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_flag0", r)

		// Subcase E: ud1[92] & 2 != 0, distance > v14 (where v14 = hypot(pi[10], pi[12]))
		ud1.set32(92, 2)
		pInfos[2].set16(10, 10)
		pInfos[2].set16(12, 10)
		r = ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_flag2_far", r)

		// Subcase F: ud1[92] & 2 != 0, distance <= v14, mapTraceRay blocked by wall at (9, 9) -> v13 == 0 -> returns 0
		pInfos[2].set16(10, 500)
		pInfos[2].set16(12, 500)
		wl := s.Walls.CreateAtGrid(image.Pt(9, 9))
		wl.Dir0 = 2
		pUnits[2].setf32(56, 260.0)
		pUnits[2].setf32(60, 260.0)
		r = ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_flag2_ray_blocked", r)
		s.Walls.Reset()

		// Subcase G: ud1[92] & 2 != 0, distance <= v14, mapTraceRay clear -> v13 == 1 -> picks player and calls mgenSetCreaturePos
		r = ctest_nox_xxx_mobGeneratorPick_54EBA0(a1.ptr(0), (*float2)(a2.ptr(0)), a4.addr(0))
		record("pick_flag2_ok", r, a2.u32(0), a2.u32(4), a4.u16(124), a4.u16(126))
	}

	// 3. nox_xxx_updateMonsterGenerator_54E930
	{
		dword2491716 := cvar(ctestvar_dword_5d4594_2491716()).restored(t)
		dword2491716.set32(0, 0) // trigger lazy balance init

		a1 := newCmem(t, 800)
		ud1 := newCmem(t, 512)
		a1.setPtr(748, ud1)
		a1.setf32(56, 200.0)
		a1.setf32(60, 200.0)

		// Subcase A: a1[5] & 0x800 != 0 (and lazy init runs)
		a1.set32(20, 0x800)
		r := ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_flag5_800", r, dword2491716.u32(0))

		// Force dword2491716 non-zero for subsequent calls so we also cover the !dword_5d4594_2491716 false branch
		dword2491716.set32(0, 5)
		*memmap.PtrUint32(0x5D4594, 2491720) = 10   // QuestHardcoreSpawnRateIncrease
		*memmap.PtrFloat32(0x5D4594, 2491744) = 0.5 // QuestHardcoreSpawnCap
		*memmap.PtrUint32(0x5D4594, 2491724) = 100  // case 0
		*memmap.PtrUint32(0x5D4594, 2491728) = 200  // case 1
		*memmap.PtrUint32(0x5D4594, 2491732) = 300  // case 2
		*memmap.PtrUint32(0x5D4594, 2491736) = 400  // case 3
		*memmap.PtrUint32(0x5D4594, 2491740) = 500  // case 4

		// Subcase B: a1[5] & 0x800 == 0, a1[4] & 0x1000000 == 0
		a1.set32(20, 0)
		a1.set32(16, 0)
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_disabled", r)

		// Subcase C: a1[4] has 0x1000000 | 0x20 (dead/destroyed)
		a1.set32(16, 0x1000020)
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_dead", r)

		// Subcase D: switch cases 0..4 and default, with v1 < dword2491716 and v1 >= dword2491716
		a1.set32(16, 0x1000000)
		*memmap.PtrUint32(0x5D4594, 2388660) = 0 // v3 = quest stage = 0
		s.SetFrame(50)
		ud1.set32(88, 45) // v5 = 50 - 45 = 5 <= v4

		// v1 = 2 (< 5), test switch cases 0, 1, 2, 3, 4
		*memmap.PtrUint32(0x587000, 202028) = 2
		for rate := uint8(0); rate <= 4; rate++ {
			ud1.set8(80, rate)
			r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
			record("upMgen_rate", rate, r)
		}

		// Test switch default (rate = 5) with v1 = 10 >= 5, and v6 > v4 (by setting 2491720 = 0xFFFFFFFF and cap = 0.0 so v4 becomes 0 deterministically)
		*memmap.PtrUint32(0x587000, 202028) = 10
		*memmap.PtrUint32(0x5D4594, 2491720) = 0xFFFFFFFF
		*memmap.PtrFloat32(0x5D4594, 2491744) = 0.0
		ud1.set32(88, 50) // v5 = 0 <= v4 (0)
		ud1.set8(80, 5)
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_default_v6_gt_v4", r)

		// Test v1 >= 5 with v6 <= v4:
		// First with v7 / v4 >= cap (e.g. v4 = 100, v6 = 20 -> v7 = 80, cap = 0.5 -> 0.8 >= 0.5)
		*memmap.PtrUint32(0x587000, 202028) = 6 // v1 - 5 + 1 = 2
		*memmap.PtrUint32(0x5D4594, 2491720) = 10
		*memmap.PtrFloat32(0x5D4594, 2491744) = 0.5
		ud1.set8(80, 0) // v4 = 100
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_hardcore_nocap", r)

		// Second with v7 / v4 < cap (v4 = 100, v6 = 80 -> v7 = 20, cap = 0.5 -> 0.2 < 0.5 -> v7 = 50)
		*memmap.PtrUint32(0x587000, 202028) = 12 // v1 - 5 + 1 = 8 -> v6 = 80
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_hardcore_capped", r)

		// Now test v5 > v4 branches:
		*memmap.PtrUint32(0x587000, 202028) = 0 // v1 < 5
		ud1.set8(80, 0)                         // v4 = 100
		ud1.set32(88, 0)
		s.SetFrame(200) // v5 = 200 > 100, and 200 & 8 == 8!

		// Subcase E: ud1[86] >= ud1[87] (already at max spawned monsters)
		ud1.set8(86, 3)
		ud1.set8(87, 3)
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_max_count", r)

		// Subcase F: ud1[86] < ud1[87], gameFrame() & 8 == 0
		ud1.set8(86, 1)
		ud1.set8(87, 3)
		s.SetFrame(192) // 192 & 8 == 0
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_frame_no_bit8", r)

		// Subcase G: gameFrame() & 8 != 0, slots have some non-zero and some zero, mobGeneratorPick returns 0 (no players)
		s.Players.ResetAll()
		s.SetFrame(200) // 200 & 8 == 8
		mobTemplate := newCmem(t, 800)
		mobTemplate.set16(4, 1)
		mobTemplate.set32(172, 2)
		mobTemplate.setf32(176, 5.0)
		ud1.setPtr(0, mobTemplate)
		ud1.set32(4, 0)
		ud1.set32(8, 0)
		ud1.set32(12, 0)
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_pick0", r, ud1.u32(88))

		// Subcase H: mobGeneratorPick returns 1 -> calls nox_xxx_mobGeneratorSpawn_54F070 and updates ud1[88] = gameFrame()!
		// Set up 1 active player with pi[4792] = 1 so sub_50DE80 returns 0 cleanly without needing object allocation.
		pl := s.Players.NewRaw(0)
		pi := cmemAt(pl.C(), 4800)
		pu := newCmem(t, 800)
		pud := newCmem(t, 512)
		pu.set32(8, 4)
		pu.setf32(56, 220.0)
		pu.setf32(60, 220.0)
		pu.setPtr(748, pud)
		pud.setPtr(276, pi)
		pi.setPtr(2056, pu)
		pi.setPtr(2060, pu)
		pi.set16(10, 500)
		pi.set16(12, 500)
		pi.set32(4792, 1)
		ud1.set32(92, 1) // flag 1 so pick succeeds
		r = ctest_nox_xxx_updateMonsterGenerator_54E930(a1.ptr(0))
		record("upMgen_pick1_spawn", r, ud1.u32(88))
		s.Players.ResetAll()
	}

	// 4. nox_xxx_unitUpdateMover_54F740
	{
		m := newCmem(t, 800)
		ud := newCmem(t, 128)
		m.setPtr(748, ud)
		m.setf32(56, 100.0)
		m.setf32(60, 100.0)

		target := newCmem(t, 800)
		target.set32(16, 4)
		target.set32(40, 77) // extent 77 at offset 40
		target.setf32(56, 120.0)
		target.setf32(60, 140.0)

		wp1 := newCmem(t, 512)
		wp2 := newCmem(t, 512)
		wp3 := newCmem(t, 512)
		wp1.set32(0, 10) // id 10
		wp1.setf32(8, 110.0)
		wp1.setf32(12, 110.0)
		wp1.setPtr(488, wp2)
		wp2.set32(0, 20) // id 20
		wp2.setf32(8, 100.0)
		wp2.setf32(12, 130.0)
		wp2.setPtr(488, wp3)
		wp3.set32(0, 30) // id 30
		wp3.setf32(8, 150.0)
		wp3.setf32(12, 100.0)
		s.WPs.List = (*server.Waypoint)(wp1.ptr(0))

		// Subcase A: ud[32] (target extent) == 0 -> removes from updatable and returns
		ud.set32(32, 0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_no_extent", ud.u8(0))

		// Subcase B: ud[32] == 77, ud[28] == 0, target not in s.Objs.List -> netGetUnitByExtent returns 0 -> returns
		ud.set32(32, 77)
		ud.set32(28, 0)
		s.Objs.List = nil
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_extent_not_found", ud.u32(28))

		// Link target into s.Objs.List so netGetUnitByExtent finds it
		s.Objs.List = (*server.Object)(target.ptr(0))

		// Subcase C: target found via extent, wp1/wp2 resolved via IDs (ud[16]=10, ud[24]=20), but target flags lack 4 -> clears ud[28] and returns
		ud.set32(16, 10)
		ud.set32(12, 0)
		ud.set32(24, 20)
		ud.set32(20, 0)
		target.set32(16, 0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_target_not_flag4", ud.u32(28), ud.u32(12) != 0, ud.u32(20) != 0)

		// Subcase D: target has 4 | 0x20 (destroyed) -> clears ud[28] and returns; also ud[16]!=0 && ud[12]!=0, ud[24]!=0 && ud[20]!=0
		ud.setPtr(28, target)
		ud.set32(16, 10)
		ud.setPtr(12, wp1)
		ud.set32(24, 20)
		ud.setPtr(20, wp2)
		target.set32(16, 0x24)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_target_destroyed", ud.u32(28))

		// Restore target active flag
		target.set32(16, 4)
		ud.setPtr(28, target)
		ud.set32(16, 0)
		ud.set32(24, 0)

		// Subcase E: case 0, m not enabled (m[16] & 0x1000000 == 0)
		ud.set8(0, 0)
		m.set32(16, 0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case0_disabled", ud.u8(0))

		// Subcase F: case 0, m enabled, waypoint ud[8] not found -> ud[0] becomes 3
		m.set32(16, 0x1000000)
		ud.set32(8, 999)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case0_no_wp", ud.u8(0))

		// Subcase G: case 0, m enabled, waypoint ud[8]=10 found -> moves m to target, sets ud[0]=1, speed = ud[4]*0.25
		ud.set8(0, 0)
		ud.set32(4, 20)
		ud.set32(8, 10)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case0_ok", ud.u8(0), m.f32(56), m.f32(60), m.f32(544), m.f32(548))

		// Subcase H: case 1, m disabled -> ud[0] becomes 2
		m.set32(16, 0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_disabled", ud.u8(0))

		// Subcase I: case 2, m disabled -> stays 2; then m enabled -> moves m to target and sets ud[0]=1
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case2_disabled", ud.u8(0))
		m.set32(16, 0x1000000)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case2_enabled", ud.u8(0))

		// Subcase J: case 1, m[80] == 0.0 -> skips arrival check; wp1 has x == m.x so v1[20] == 0 -> FLT_MIN!
		m.setf32(56, 110.0)
		m.setf32(60, 100.0)
		m.setf32(80, 0.0)
		m.setf32(84, 1.0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_vx0_fltminX", m.u32(80), m.u32(84))

		// Subcase K: case 1, m[80] != 0.0, m[84] == 0.0 -> skips arrival check; wp1 has y == m.y so v1[21] == 0 -> FLT_MIN!
		m.setf32(56, 100.0)
		m.setf32(60, 110.0)
		m.setf32(80, 1.0)
		m.setf32(84, 0.0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_vy0_fltminY", m.u32(80), m.u32(84))

		// Subcase L: case 1, both velX and velY non-zero, dot product > 0 (not arrived at wp1 yet)
		m.setf32(56, 100.0)
		m.setf32(60, 100.0)
		m.setf32(80, 1.0)
		m.setf32(84, 1.0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_not_arrived", m.u32(80), m.u32(84))

		// Subcase M: case 1, arrived (dot <= 0), wp1[476] == 1 -> advances to wp1[92] = wp2
		m.setf32(56, 120.0)
		m.setf32(60, 120.0)
		m.setf32(80, 1.0)
		m.setf32(84, 1.0)
		wp1.set8(476, 1)
		wp1.setPtr(92, wp2)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_wp_next1", ud.u32(12) == uint32(wp2.addr(0)), m.u32(80), m.u32(84))

		// Subcase N: case 1, arrived at wp2 (dot <= 0), wp2[476] == 2 -> loops until link != prev (wp1), picks wp3
		m.setf32(56, 120.0)
		m.setf32(60, 140.0)
		m.setf32(80, 1.0)
		m.setf32(84, 1.0)
		wp2.set8(476, 2)
		wp2.setPtr(92, wp1)  // index 0 is previous waypoint (ud[20] == wp1), so if random picks 0 it retries
		wp2.setPtr(100, wp3) // index 1 is wp3
		s.Rand.Logic.Reset(0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_wp_next_multi", ud.u32(12) == uint32(wp3.addr(0)), m.u32(80), m.u32(84))

		// Subcase O: case 1, arrived at wp3 (dot <= 0), wp3[476] == 0 -> sets ud[0] = 3 and moves target to wp3
		m.setf32(56, 160.0)
		m.setf32(60, 110.0)
		m.setf32(80, 1.0)
		m.setf32(84, 1.0)
		wp3.set8(476, 0)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case1_wp_end", ud.u8(0), target.f32(56), target.f32(60))

		// Subcase P: case 3 -> removes from updatable
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_case3", ud.u8(0))

		// Subcase Q: default (case 4) -> returns
		ud.set8(0, 4)
		ctest_nox_xxx_unitUpdateMover_54F740(m.addr(0))
		record("mover_default", ud.u8(0))

		s.Objs.List = nil
		s.WPs.List = nil
	}

	// 5. sub_54FFC0
	{
		s.Walls.Reset()
		a1 := newCmem(t, 8)
		a1.set32(0, 5)
		a1.set32(4, 5)
		a2 := newCmem(t, 800)
		ud2 := newCmem(t, 512)

		// Cover all 4 branches of line 2069 with no wall at (5,5) (returns 0 via v4 == 255):
		// 1) !(v3 & 0x4000)
		a2.set32(16, 0)
		r := ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_nowall_1", r)
		// 2) (v3 & 0x4000), a2[172] != 2
		a2.set32(16, 0x4000)
		a2.set32(172, 3)
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_nowall_2", r)
		// 3) (v3 & 0x4000), a2[172] == 2, a2[176] > 9.0
		a2.set32(172, 2)
		a2.setf32(176, 15.0)
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_nowall_3", r)
		// 4) (v3 & 0x4000), a2[172] == 2, a2[176] <= 9.0
		a2.setf32(176, 5.0)
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_nowall_4", r)

		// Create wall at (5, 5)
		wl := s.Walls.CreateAtGrid(image.Pt(5, 5))

		// Save original bytes at 0x587000 + 292496..292507
		var origFlags [11]byte
		for i := 0; i < 11; i++ {
			origFlags[i] = memmap.Uint8(0x587000, uintptr(292496+i))
		}

		// Test v4 = 0..10 when unit is at center of cell (5,5) = (126.5, 126.5) with radius 100.0 (so sub_550280/5502F0 and sub_550380 return 1)
		a2.setf32(64, 126.5)
		a2.setf32(68, 126.5)
		a2.setf32(176, 100.0)
		a2.setf32(180, 1.0) // mass
		for dir := uint8(0); dir <= 10; dir++ {
			wl.Dir0 = dir
			// First with 292496+dir = 0xFF and no neighbor walls (so &2, &4, &8, &1 all see sub_57B500 == -1)
			*memmap.PtrUint8(0x587000, uintptr(292496)+uintptr(dir)) = 0xFF
			a2.set8(8, 4)
			a2.setPtr(748, ud2)
			ud2.set32(296, 0)
			r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
			hasWallPtr := ud2.u32(296) != 0
			ud2.set32(296, 0)
			record("wall_dir_hit", dir, r, hasWallPtr, a2.u32(96), a2.u32(100))
		}

		// Test neighbor walls present (so sub_57B500 != -1), a2[8]&4 with v10 == 0, and a2[8]&4 == 0, and sub_550380 returning 0 (radius 0.0001)
		wlNW := s.Walls.CreateAtGrid(image.Pt(4, 4))
		wlNW.Dir0 = 0
		wlSE := s.Walls.CreateAtGrid(image.Pt(6, 6))
		wlSE.Dir0 = 0
		wlSW := s.Walls.CreateAtGrid(image.Pt(4, 6))
		wlSW.Dir0 = 0
		wlNE := s.Walls.CreateAtGrid(image.Pt(6, 4))
		wlNE.Dir0 = 0

		wl.Dir0 = 2
		*memmap.PtrUint8(0x587000, 292496+2) = 0xFF
		a2.set8(8, 4)
		a2.set32(748, 0)       // v10 == 0, v12 == 0
		a2.setf32(176, 0.0001) // sub_550380 returns 0
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_neighbors_exist_no_ud", r)

		// Also test v9 != 0 and v11 != 0 with a2[8] == 0 (covers false branch of a2[8] & 4 at line 2098 and 2126)
		a2.set8(8, 0)
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_hit_not_player", r)

		// Test 292496+2 == 0 (flag bits 2,4,8,1 all 0), a2[8] == 0, and sub_550280 / sub_5502F0 returning 0
		*memmap.PtrUint8(0x587000, 292496+2) = 0
		a2.set8(8, 0)
		a2.setf32(64, -500.0)
		a2.setf32(68, -500.0)
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_sub550280_miss1", r)

		a2.setf32(64, -500.0)
		a2.setf32(68, 500.0)
		r = ctest_sub_54FFC0((*int2)(a1.ptr(0)), a2.addr(0))
		record("wall_sub5502F0_miss2", r)

		for i := 0; i < 11; i++ {
			*memmap.PtrUint8(0x587000, uintptr(292496+i)) = origFlags[i]
		}
		s.Walls.Reset()
	}

	// 6. sub_550580
	{
		s.Walls.Reset()
		a1 := newCmem(t, 8)
		a1.set32(0, 5)
		a1.set32(4, 5)
		a2 := newCmem(t, 800)
		a2.setf32(120, 1.0) // mass

		// Subcase A: no wall at (5, 5) -> v3 == 255 -> returns 0
		r := ctest_sub_550580((*int2)(a1.ptr(0)), a2.ptr(0))
		record("wallBox_nowall", r)

		// Create wall with Dir0 = 0 at (5, 5)
		wl := s.Walls.CreateAtGrid(image.Pt(5, 5))
		wl.Dir0 = 0
		v7 := cmemmap(0x587000, 292520, 24)
		var origV7 [24]byte
		copy(origV7[:], v7)

		// Position a2 at (115, 115) so a1a = (162.63455, 0) == a2a, and sub_550CB0 returns 2
		a2.setf32(64, 115.0)
		a2.setf32(68, 115.0)
		a2.setf32(72, 115.0)
		a2.setf32(76, 115.0)

		// Subcase B: *v7 == 0 and v7[12] == 0
		clear(v7)
		r = ctest_sub_550580((*int2)(a1.ptr(0)), a2.ptr(0))
		record("wallBox_v7_zero", r)

		// Subcase C: *v7 == 1, v7[1] == 2 (masked by v9=2), v7[12] == 1, v7[13] == 2 (masked by v9=2)
		v7.set8(0, 1)
		v7.set8(1, 2)
		v7.set8(12, 1)
		v7.set8(13, 2)
		r = ctest_sub_550580((*int2)(a1.ptr(0)), a2.ptr(0))
		record("wallBox_masked", r)

		// Subcase D: *v7 == 1, v7[1] == 0, v7[12] == 1, v7[13] == 0, sub_550A10 and sub_550760 return 0
		v7.set8(1, 0)
		v7.set8(13, 0)
		v7.setf32(4, 16.263456)
		v7.setf32(8, -100.0) // a6 < 0 -> returns 0
		v7.setf32(16, 0.0)
		v7.setf32(20, -100.0) // a6 < 0 -> returns 0
		a2.setf32(184, 10.0)
		a2.setf32(188, 10.0)
		r = ctest_sub_550580((*int2)(a1.ptr(0)), a2.ptr(0))
		record("wallBox_sub_miss", r)

		// Subcase E: sub_550A10 and sub_550760 both return 1
		v7.setf32(8, 20.0)
		v7.setf32(20, 20.0)
		a2.setf32(184, 100.0)
		a2.setf32(188, 100.0)
		r = ctest_sub_550580((*int2)(a1.ptr(0)), a2.ptr(0))
		record("wallBox_sub_hit", r, a2.u32(96), a2.u32(100))

		copy(v7, origV7[:])
		s.Walls.Reset()
	}

	// 7. nox_xxx_collisionCheckCircleCircle_550D00
	{
		u1 := newCmem(t, 800)
		u2 := newCmem(t, 800)

		// Subcase A: same position (v18 == (0,0)), random table is 0 -> v5 == 0 -> v22 = 0.0099999998; radii 0 -> v6 <= 0
		for i := 0; i < 4; i++ {
			*memmap.PtrFloat32(0x587000, uintptr(292784+8*i)) = 0.0
			*memmap.PtrFloat32(0x587000, uintptr(292788+8*i)) = 0.0
		}
		u1.setf32(64, 50.0)
		u1.setf32(68, 50.0)
		u2.setf32(64, 50.0)
		u2.setf32(68, 50.0)
		u1.setf32(176, 0.0)
		u2.setf32(176, 0.0)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_samepos_no_overlap", u1.u32(96), u1.u32(100))

		// Subcase B: v18.x == 0, v18.y != 0 (covers v18.x == 0 && v18.y == 0 second condition false)
		u2.setf32(68, 53.0)
		u1.setf32(176, 10.0)
		u2.setf32(176, 10.0)
		// Both have 0x2204, blocked by wall at (2, 2) = (46, 46) between (40, 40) and (60, 60)
		wl := s.Walls.CreateAtGrid(image.Pt(2, 2))
		wl.Dir0 = 2
		u1.set32(8, 4)
		u2.set32(8, 4)
		u1.setf32(56, 40.0)
		u1.setf32(60, 40.0)
		u2.setf32(56, 60.0)
		u2.setf32(60, 60.0)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_ray_blocked", u1.u32(96), u1.u32(100))
		s.Walls.Reset()

		// Subcase C: both have 0x2204, ray clear; u1[16] & 8 == 8 (v7 = 0); u1[16] & 0x8000000 and u2[16] & 0x8000000
		u1.set32(16, 0x8000008)
		u2.set32(16, 0x8000000)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_flag8_u1_and_8000000", u1.u32(16), u2.u32(16), u1.u32(96))

		// Subcase D: u1[8] & 0x2204 == 0, u2[16] & 8 == 8 (v7 = 0)
		u1.set32(8, 0)
		u1.set32(16, 0)
		u2.set32(16, 8)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_flag8_u2", u1.u32(96))

		// Subcase E: u1[8] & 0x2204 != 0, u2[8] & 0x2204 == 0; u1[8] & 6 != 0 and u2[16] & 0x2000 != 0 (skips force block even with v7=1)
		u1.set32(8, 4)
		u2.set32(8, 0)
		u2.set32(16, 0x2000)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_flag2000_skip", u1.u32(96))

		// Subcase F: force block entered: both u1[8]&6 and u2[8]&6 non-zero (skips tangential damping), mass(u2) <= mass(u1)
		u1.setf32(64, 54.0) // v18.x != 0
		u1.set32(8, 4)
		u2.set32(8, 2)
		u2.set32(16, 0)
		u1.setf32(120, 10.0) // mass 10 (nox_xxx_objectGetMass_4E4A70 reads offset 120)
		u2.setf32(120, 5.0)  // mass 5 <= 10
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_force_both6_m2_le_m1", u1.u32(96), u1.u32(100))

		// Subcase G: u1[8]&6 != 0, u2[8]&6 == 0 (enters tangential damping), mass(u2) > mass(u1)
		u2.set32(8, 0)
		u2.setf32(120, 20.0) // mass 20 > 10
		u1.setf32(80, 2.0)
		u1.setf32(84, -1.0)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_force_u1_6_m2_gt_m1", u1.u32(96), u1.u32(100))

		// Subcase H: u1[8]&6 == 0 (enters tangential damping via first condition)
		u1.set32(8, 0)
		ctest_nox_xxx_collisionCheckCircleCircle_550D00(u1.addr(0), u2.addr(0))
		record("cc_force_u1_0", u1.u32(96), u1.u32(100))
	}

	// 8. sub_550F80
	{
		u1 := newCmem(t, 800)
		u2 := newCmem(t, 800)
		u1.setf32(184, 20.0)
		u1.setf32(188, 20.0)
		u2.setf32(184, 20.0)
		u2.setf32(188, 20.0)

		// Cover all 4 non-overlap conditions at line 2582:
		// 1) v21 > v27 (u1 far right in rotated X: u1=(100,100), u2=(0,0))
		u1.setf32(64, 100.0)
		u1.setf32(68, 100.0)
		u2.setf32(64, 0.0)
		u2.setf32(68, 0.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		// 2) v21 <= v27, v22 > v28 (u1=(-50, 50), u2=(0,0) -> v17=0, v18=70.7)
		u1.setf32(64, -50.0)
		u1.setf32(68, 50.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		// 3) v21 <= v27, v22 <= v28, v23 < v25 (u1=(-100,-100), u2=(0,0))
		u1.setf32(64, -100.0)
		u1.setf32(68, -100.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		// 4) v21 <= v27, v22 <= v28, v23 >= v25, v24 < v26 (u1=(50,-50), u2=(0,0) -> v17=0, v18=-70.7)
		u1.setf32(64, 50.0)
		u1.setf32(68, -50.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_non_overlap", u1.u32(96))

		// Overlap cases:
		u1.setf32(64, 0.0)
		u1.setf32(68, 0.0)
		u2.setf32(64, 0.0)
		u2.setf32(68, 0.0)

		// Subcase A1: (uint8_t)v2[4] & 8 == 8 (float32(8.0) at u1+16), u1[8]=0, u2[16]=0 -> v3 = 0, enters line 2590 and takes false branch of if (v3)
		u1.setf32(8, 0.0)
		u1.setf32(16, 8.0)
		u2.set32(16, 0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_flag8_u1_v3_false", u1.u32(96))

		// Subcase A2: (uint32_t)v2[4] & 0x8000000 (float32(134217728.0) = 0x8000000), plus u2[16] & 0x8000000
		u1.setf32(16, 134217728.0)
		u2.set32(16, 0x8000000)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_flag8000000", u1.u32(16), u2.u32(16))

		// Subcase B: u1[16] = 0, u2[16] & 8 == 8, and (uint8_t)v2[2] & 6 != 0 (float32(4.0) at u1+8) with u2[16] & 0x2000 != 0
		u1.setf32(8, 4.0)
		u1.setf32(16, 0.0)
		u2.set32(16, 0x2008)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_flag8_u2_and_2000", u1.u32(96))

		// Subcase C: v3 == 1, u1[8]=float32(4.0), u2[16]=0:
		// Test 1: v21 <= v25, v23 <= v27, v22 > v26, v24 < v28, v16.x >= v16.y, v18 >= v20
		u2.set32(16, 0)
		u1.setf32(184, 20.0)
		u1.setf32(188, 10.0)
		u1.setf32(64, -2.0)
		u1.setf32(68, 2.0)
		u2.setf32(184, 20.0)
		u2.setf32(188, 20.0)
		u2.setf32(64, 2.0)
		u2.setf32(68, 2.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_overlap_y_pos", u1.u32(96), u1.u32(100))

		// Test 2: v21 > v25, v23 >= v27, v22 <= v26, v24 >= v28, v16.x >= v16.y, v18 < v20
		u1.setf32(184, 20.0)
		u1.setf32(188, 30.0)
		u1.setf32(64, 2.0)
		u1.setf32(68, 2.0)
		u2.setf32(184, 20.0)
		u2.setf32(188, 10.0)
		u2.setf32(64, -2.0)
		u2.setf32(68, 2.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_overlap_y_neg", u1.u32(96), u1.u32(100))

		// Test 3: v16.x < v16.y, with v17 < v19 and v17 >= v19, and u1[8]=0.0
		u1.setf32(8, 0.0)
		u1.setf32(184, 10.0)
		u1.setf32(188, 30.0)
		u2.setf32(184, 10.0)
		u2.setf32(188, 30.0)
		u1.setf32(64, 0.0)
		u1.setf32(68, 0.0)
		u2.setf32(64, 2.0)
		u2.setf32(68, 2.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_overlap_x_neg", u1.u32(96), u1.u32(100))

		u1.setf32(64, 2.0)
		u1.setf32(68, 2.0)
		u2.setf32(64, 0.0)
		u2.setf32(68, 0.0)
		ctest_sub_550F80(u1.ptr(0), u2.addr(0))
		record("boxbox_overlap_x_pos", u1.u32(96), u1.u32(100))
	}

	// 9. sub_551960
	{
		a1 := newCmem(t, 16)
		a2 := newCmem(t, 16)
		a3 := newCmem(t, 16)
		a4 := newCmem(t, 8)

		a1.setf32(0, 0.0)
		a1.setf32(4, 0.0)
		a1.setf32(8, 10.0)
		a1.setf32(12, 10.0)

		a3.setf32(0, -20.0)
		a3.setf32(4, -20.0)
		a3.setf32(8, 20.0)
		a3.setf32(12, 20.0)

		// Subcase A: a2 completely inside a3 -> else branch at line 2890
		a2.setf32(0, 0.0)
		a2.setf32(4, 0.0)
		a2.setf32(8, 10.0)
		a2.setf32(12, 10.0)
		r := ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_inside", r, a4.u32(0), a4.u32(4))

		// Cover each of the 4 conditions of line 2864 with a1 missing a3 (v5 = -1 -> returns 0):
		a1.setf32(0, 50.0)
		a1.setf32(4, 50.0)
		a1.setf32(8, 60.0)
		a1.setf32(12, 60.0)
		// 1) a2.x0 < a3.x0
		a2.setf32(0, -25.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_c1_miss", r)
		// 2) a2.x0 >= a3.x0, a2.x1 > a3.x1
		a2.setf32(0, 0.0)
		a2.setf32(8, 25.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_c2_miss", r)
		// 3) a2.y0 < a3.y0
		a2.setf32(8, 10.0)
		a2.setf32(4, -25.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_c3_miss", r)
		// 4) a2.y1 > a3.y1
		a2.setf32(4, 0.0)
		a2.setf32(12, 25.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_c4_miss", r)

		// Subcase B: 2 intersections (v5 == 1): segment from (-30, 0) to (30, 0) crosses a3 [-20,-20,20,20]
		a1.setf32(0, -30.0)
		a1.setf32(4, 0.0)
		a1.setf32(8, 30.0)
		a1.setf32(12, 0.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_two_hits", r, a4.u32(0), a4.u32(4))

		// Subcase C: 1 intersection (v5 == 0), start point inside a3 (sub_551A90 == 1): segment from (0, 0) to (30, 0)
		a1.setf32(0, 0.0)
		a1.setf32(4, 0.0)
		a1.setf32(8, 30.0)
		a1.setf32(12, 0.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_one_hit_start_in", r, a4.u32(0), a4.u32(4))

		// Subcase D: 1 intersection (v5 == 0), start point outside a3 (sub_551A90 == 0): segment from (30, 0) to (0, 0)
		a1.setf32(0, 30.0)
		a1.setf32(4, 0.0)
		a1.setf32(8, 0.0)
		a1.setf32(12, 0.0)
		r = ctest_sub_551960((*float4)(a1.ptr(0)), (*float4)(a2.ptr(0)), (*float4)(a3.ptr(0)), (*float2)(a4.ptr(0)))
		record("s551960_one_hit_start_out", r, a4.u32(0), a4.u32(4))
	}

	// 10. sub_551250
	{
		gate := newCmem(t, 800)
		udGate := newCmem(t, 512)
		gate.setPtr(748, udGate)
		u2 := newCmem(t, 800)
		u2.setf32(120, 1.0) // mass & v4[30]

		// Set sin/cos table at 194136:
		// For v9 = 128 (when udGate[40] == 0): dir = (-1, -1)
		*memmap.PtrFloat32(0x587000, 194136+8*128) = -1.0
		*memmap.PtrFloat32(0x587000, 194140+8*128) = -1.0
		// For v9 = 20 (when udGate[40] == 148, so 148+128=276 >= 256 -> 148-128=20): dir = (0, 1)
		*memmap.PtrFloat32(0x587000, 194136+8*20) = 0.0
		*memmap.PtrFloat32(0x587000, 194140+8*20) = 1.0
		// For v9 = 240 (when udGate[40] == 112, so v9 = 240, and v24 = 240+32 = 272 >= 256 -> 16): dir = (0, 1)
		*memmap.PtrFloat32(0x587000, 194136+8*240) = 0.0
		*memmap.PtrFloat32(0x587000, 194140+8*240) = 1.0

		// Subcase A: v9 < 256, v6 >= a1a.x1 and v29.y >= a1a.y1; and cover all 4 non-overlap conditions of line 2725:
		udGate.set16(40, 0) // v9 = 128 -> a1a from (0,0) to (-32, -32), so a2a = [-32, -32, 0, 0]
		gate.setf32(64, 0.0)
		gate.setf32(68, 0.0)
		u2.setf32(184, 10.0)
		u2.setf32(188, 10.0)
		// 1) a2a.x0 > a3a.x1 (a3a far left: v30 = -100, v31 = 0 -> u2 = (-70.7, -70.7))
		u2.setf32(64, -70.7)
		u2.setf32(68, -70.7)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		// 2) a2a.y0 > a3a.y1 (v30 = 0, v31 = -100 -> u2 = (70.7, -70.7))
		u2.setf32(64, 70.7)
		u2.setf32(68, -70.7)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		// 3) a2a.x1 < a3a.x0 (v30 = 100, v31 = 0 -> u2 = (70.7, 70.7))
		u2.setf32(64, 70.7)
		u2.setf32(68, 70.7)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		// 4) a2a.y1 < a3a.y0 (v30 = 0, v31 = 100 -> u2 = (-70.7, 70.7))
		u2.setf32(64, -70.7)
		u2.setf32(68, 70.7)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)

		// Subcase B: bounding boxes overlap, but sub_551960 returns 0 (diagonal segment (-32,-32)..(0,0) misses corner box [-30, -5, -20, -2])
		u2.setf32(64, -15.2)
		u2.setf32(68, -20.15)
		u2.setf32(184, 4.0)
		u2.setf32(188, 4.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)

		// Now use udGate[40] = 148 -> v9 = 20 (covers v9 >= 256), dir = (0, 1) -> a1a from (0,0) to (0, 32), a2a = [0, 0, 0, 32]
		udGate.set16(40, 148)

		// Subcase C: sub_551960 returns 1, v12 == 0.0 (a4 == (v30, v31) == (0, 0)):
		// Set gate at (0,0), dir = (0,0) -> a1a = (0,0)..(0,0), a2a = [0,0,0,0] inside a3a = [-20,-16,20,16] -> a4 = (0,0) == (v30, v31)!
		*memmap.PtrFloat32(0x587000, 194136+8*20) = 0.0
		*memmap.PtrFloat32(0x587000, 194140+8*20) = 0.0
		gate.setf32(64, 0.0)
		gate.setf32(68, 0.0)
		u2.setf32(64, 0.0)
		u2.setf32(68, 0.0)
		u2.setf32(184, 40.0)
		u2.setf32(188, 32.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)

		// Subcase D: v12 != 0.0, sub_5516A0(&v37, &a3a, &v33, 1, 1) != 1 (flat horizontal box h=0 at v31 = 10, v30 = -5):
		*memmap.PtrFloat32(0x587000, 194136+8*20) = 0.0
		*memmap.PtrFloat32(0x587000, 194140+8*20) = 1.0
		u2.setf32(64, -10.606602)
		u2.setf32(68, 3.5355339)
		u2.setf32(184, 40.0)
		u2.setf32(188, 0.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)

		// Subcase E: sub_5516A0 == 1, v13 == 0.0:
		*memmap.PtrUint32(0x587000, 194136+8*20) = 0x3effffff
		*memmap.PtrFloat32(0x587000, 194140+8*20) = 0.0
		gate.setf32(64, 0.0)
		gate.setf32(68, 0.0)
		u2.set32(64, 0x413504f4)
		u2.set32(68, 0x413504f4)
		u2.setf32(184, 1.4e-6)
		u2.setf32(188, 40.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		record("gate_v13_zero", u2.u32(96))

		// Subcase F: v13 != 0.0, v15 <= 0.0 (a4 on left edge of a3a so v13 == v39 -> v15 == 0.0):
		// u2 at (0, 0) -> v30 = 0, v31 = 0; gate at (-50, -50) -> v6 = -70.71068, v29.y = 0; dir = (1, 0) -> a1a.x1 = float32(v6 + 32.0).
		// Set u2 width = -2.0 * a1a.x1 so a3a.x0 == a1a.x1 bit-for-bit!
		*memmap.PtrFloat32(0x587000, 194136+8*20) = 1.0
		*memmap.PtrFloat32(0x587000, 194140+8*20) = 0.0
		gate.setf32(64, -50.0)
		gate.setf32(68, -50.0)
		u2.setf32(64, 0.0)
		u2.setf32(68, 0.0)
		v6f := float64(float32(-50.0)+float32(-50.0)) * 0.70710677
		a1aX1 := float32(v6f + 32.0)
		u2.setf32(184, -2.0*a1aX1)
		u2.setf32(188, 40.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		record("gate_v15_zero", u2.u32(96))

		// Restore gate and u2 for v15 > 0.0 subcases!
		gate.setf32(64, 0.0)
		gate.setf32(68, 0.0)
		u2.setf32(64, 18.0)
		u2.setf32(68, 18.0)
		u2.setf32(184, 20.0)
		u2.setf32(188, 40.0)

		// Subcase G: v15 > 0.0, a3 == 1 (applies force), u2[16] has 0x8000000 (without 8), gate has no team
		u2.set32(16, 0x8000000)
		gate.set8(52, 0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 1)
		record("gate_a3_1_8000000_no8", u2.u32(16), u2.u32(96), u2.u32(100))

		// Subcase H: v15 > 0.0, a3 == 0, u2[16] has 0x8000008 (with 8), udGate[1] == 1 (locked flag so skips gate swing)
		u2.set32(16, 0x8000008)
		udGate.set8(1, 1)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		record("gate_a3_0_8000008_ud1", u2.u32(16))

		// Subcase I: a3 == 0, udGate[1] == 0, gate[508] != 0 and != u2 (skips gate swing)
		udGate.set8(1, 0)
		gate.setPtr(508, gate)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		record("gate_other_opener", udGate.f32(32))

		// Subcase J: a3 == 0, udGate[1] == 0, gate[508] == 0, v24 < 256 (v9=20 -> v24=52), cross product <= 0
		gate.set32(508, 0)
		*memmap.PtrInt32(0x587000, 192088+8*52) = -1
		*memmap.PtrInt32(0x587000, 192092+8*52) = 0
		udGate.setf32(32, 0.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		record("gate_swing_le0", udGate.u32(32))

		// Subcase K: gate[508] == u2, v24 >= 256 (udGate[40]=112 -> v9=240 -> v24=16), cross product > 0
		udGate.set16(40, 112)
		*memmap.PtrFloat32(0x587000, 194136+8*240) = 1.0
		*memmap.PtrFloat32(0x587000, 194140+8*240) = 0.0
		gate.setPtr(508, u2)
		*memmap.PtrInt32(0x587000, 192088+8*16) = 1
		*memmap.PtrInt32(0x587000, 192092+8*16) = 0
		udGate.setf32(32, 0.0)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 0)
		record("gate_swing_gt0", udGate.u32(32))

		// Subcase L: gate has team (gate[52] = 1), udGate[12] != udGate[4] -> enters first branch
		gate.set8(52, 1)
		udGate.set32(12, 1)
		udGate.set32(4, 2)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 1)
		record("gate_team_neq_state", udGate.u32(44))

		// Subcase M: gate has team 1, udGate[12] == udGate[4], u2 has same team 1 -> enters first branch
		udGate.set32(4, 1)
		u2.set8(52, 1)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 1)
		record("gate_same_team", udGate.u32(44))

		// Subcase N: gate has team 1, udGate[12] == udGate[4], u2 has team 2 (mismatch):
		// First with gameFrame() > gate[136] (prints locked message and updates gate[136])
		// Second with gameFrame() <= gate[136]
		u2.set8(52, 2)
		s.SetFrame(500)
		gate.set32(136, 100)
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 1)
		record("gate_locked_msg1", gate.u32(136))
		ctest_sub_551250(uint32(gate.addr(0)), u2.ptr(0), 1)
		record("gate_locked_msg2", gate.u32(136))
	}

	// 11. sub_551AE0
	{
		a1 := newCmem(t, 800)
		ud1 := newCmem(t, 128)
		a1.setPtr(748, ud1)
		a1.setf32(64, 100.0)
		a1.setf32(68, 100.0)
		// Rotated box offsets for nox_xxx_map_57B850 (a1+172 + 20..40 = a1+192..212)
		a1.setf32(192, 0.0)
		a1.setf32(196, -20.0)
		a1.setf32(200, -20.0)
		a1.setf32(204, 0.0)
		a1.setf32(208, 20.0)
		a1.setf32(212, 20.0)

		a2 := newCmem(t, 800)
		setObjServer(t, a2, s)
		a2.setf32(64, 100.0)
		a2.setf32(68, 100.0)

		// Subcase A: *getMemU32Ptr(0x5D4594, 2491808) == 0 (triggers sub_551BF0), a3 == 0
		*memmap.PtrUint32(0x5D4594, 2491808) = 0
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 0)
		record("s551AE0_a3_0", *memmap.PtrUint32(0x5D4594, 2491808))

		// Set distinct block type IDs in 2491792..2491804 to cover all 4 exclusions
		*memmap.PtrUint32(0x5D4594, 2491792) = 101
		*memmap.PtrUint32(0x5D4594, 2491796) = 102
		*memmap.PtrUint32(0x5D4594, 2491800) = 103
		*memmap.PtrUint32(0x5D4594, 2491804) = 104
		for _, id := range []uint16{101, 102, 103, 104} {
			a2.set16(4, id)
			ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		}

		// Valid type ID
		a2.set16(4, 105)
		ud1.set32(16, 50)

		// Subcase B: |a2[104] - ud1[16]| > 10.0, and ud1[16] <= a2[104] (e.g. a2[104] = 70.0)
		a2.setf32(104, 70.0)
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		record("s551AE0_high_z", a2.f32(104))

		// Subcase C: |a2[104] - ud1[16]| > 10.0, and ud1[16] > a2[104] (e.g. a2[104] = 20.0):
		// Test shape == 2, shape == 3, and shape == 1
		a2.setf32(104, 20.0)
		a2.set32(172, 2)
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		a2.set32(172, 3)
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		a2.set32(172, 1)
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		record("s551AE0_low_z_shapes", a2.u32(172))

		// Subcase D: |a2[104] - ud1[16]| <= 10.0 (e.g. a2[104] = 45.0):
		// First with a2 outside a1's box (nox_xxx_map_57B850 == 0)
		a2.setf32(104, 45.0)
		a2.setf32(64, 300.0)
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		record("s551AE0_outside_box", a2.f32(104))

		// Second with a2 inside a1's box (nox_xxx_map_57B850 == 1) -> raises unit to ud1[16] + 4.0 = 54.0!
		a2.setf32(64, 100.0)
		a2.set32(16, 0x40000)
		a2.set32(108, 99)
		ctest_sub_551AE0(a1.addr(0), a2.addr(0), 1)
		record("s551AE0_inside_raise", a2.u32(16), a2.f32(104), a2.u32(108))
	}

	// 12. sub_551C40
	{
		a1 := newCmem(t, 800)
		ud1 := newCmem(t, 128)
		a1.setPtr(748, ud1)
		a1.setf32(64, 100.0)
		a1.setf32(68, 100.0)
		a1.setf32(184, 40.0)
		a1.setf32(188, 40.0)
		a1.setf32(192, 0.0)
		a1.setf32(196, -20.0)
		a1.setf32(200, -20.0)
		a1.setf32(204, 0.0)
		a1.setf32(208, 20.0)
		a1.setf32(212, 20.0)

		dest := newCmem(t, 800)
		udDest := newCmem(t, 128)
		dest.setPtr(748, udDest)
		dest.setf32(64, 250.0)
		dest.setf32(68, 260.0)

		a2 := newCmem(t, 800)
		setObjServer(t, a2, s)
		a2.setf32(64, 100.0)
		a2.setf32(68, 100.0)

		// Subcase A: *getMemU32Ptr(0x5D4594, 2491808) == 0, ud1[4] == 0
		*memmap.PtrUint32(0x5D4594, 2491808) = 0
		ud1.set32(4, 0)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		record("s551C40_no_dest", *memmap.PtrUint32(0x5D4594, 2491808))

		// Set ud1[4] = dest and test all 4 excluded block IDs
		ud1.setPtr(4, dest)
		*memmap.PtrUint32(0x5D4594, 2491792) = 101
		*memmap.PtrUint32(0x5D4594, 2491796) = 102
		*memmap.PtrUint32(0x5D4594, 2491800) = 103
		*memmap.PtrUint32(0x5D4594, 2491804) = 104
		for _, id := range []uint16{101, 102, 103, 104} {
			a2.set16(4, id)
			ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		}
		a2.set16(4, 105)

		// Subcase B: v5 == 3 (box): too wide, too tall, and fitting
		a2.set32(172, 3)
		a2.setf32(184, 50.0) // > 40.0
		a2.setf32(188, 20.0)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		a2.setf32(184, 20.0)
		a2.setf32(188, 50.0) // > 40.0
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		a2.setf32(188, 20.0) // fits, test outside box (nox_xxx_map_57B850 == 0)
		a2.setf32(64, 300.0)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))

		// Subcase C: v5 == 2 (circle): 2*r > a1.w, 2*r > a1.h, and fitting
		a2.set32(172, 2)
		a2.setf32(176, 25.0) // 2*r = 50 > 40
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		a1.setf32(184, 60.0)
		a1.setf32(188, 40.0) // 2*r <= a1.w (60), but > a1.h (40)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		a2.setf32(176, 10.0) // fits (2*r = 20 <= 40), outside box
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))

		// Subcase D: v5 == 1 (neither 2 nor 3), inside box:
		a2.set32(172, 1)
		a2.setf32(64, 100.0)
		// 1) |a2[104] - v10| > 10.0, and v10 > -10.0 (udDest[16] = 64 -> v10 = 0.0, a2[104] = 20.0)
		udDest.set32(16, 64)
		a2.setf32(104, 20.0)
		a2.set32(16, 0)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		record("s551C40_diff_gt10_v10_gt_neg10", a2.u32(16))

		// 2) |a2[104] - v10| > 10.0, and v10 <= -10.0 (udDest[16] = 44 -> v10 = -20.0, a2[104] = 0.0)
		udDest.set32(16, 44)
		a2.setf32(104, 0.0)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		record("s551C40_diff_gt10_v10_le_neg10", a2.u32(16), a2.f32(156), a2.f32(160), a2.f32(164), a2.f32(168))

		// 3) |a2[104] - v10| <= 10.0 (udDest[16] = 44 -> v10 = -20.0, a2[104] = -15.0)
		a2.setf32(104, -15.0)
		a2.set32(108, 99)
		ctest_sub_551C40((*server.Object)(intPtr(a1.addr(0))), a2.addr(0))
		record("s551C40_diff_le10_raise", a2.u32(16), a2.f32(104), a2.u32(108))
	}

	_ = unsafe.Pointer(nil)

	require.Equal(t, "da81888ae5af0bcbfaa3fe129a50a0b8d0ba0f2e", hashResults(res...))
}
