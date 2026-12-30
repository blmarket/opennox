package legacy

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of Batch 270 functions in GAME5.c: monster face/guard AI actions, collision dispatch
// and gate/box-circle/wall-segment collision physics, monster death item/part spawners, monster
// auto-spells setup, player quest death inventory penalty and elimination death scoring, object
// death handlers (create/spawn/marker/generator), ray-target/point-in-unit scan callbacks, radial
// spawn position finder, shooting trap target scan, trigger collision, and spark creation.

type testScript270 struct {
	*testScript
	ret unsafe.Pointer
}

func (s *testScript270) ScriptCallback(b *server.ScriptCallback, caller, trigger *server.Object, ev server.ScriptEventType) unsafe.Pointer {
	s.testScript.ScriptCallback(b, caller, trigger, ev)
	return s.ret
}

type testScriptServer270 struct {
	*testServer
	vm *testScript270
}

func (s *testScriptServer270) NoxScriptC() NoxScript { return s.vm }

func TestMonsterGuardCollisionsDeathsSparks(t *testing.T) {
	s := newTestServer(t)
	newServerObjs(t, s, 5000)
	s.Map.Init()
	require.NotZero(t, s.Walls.Init())
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	vm := &testScript270{testScript: &testScript{objs: make(map[int]*server.Object)}}
	oldSrv := GetServer
	GetServer = func() Server { return &testScriptServer270{testServer: &testServer{s: s}, vm: vm} }
	t.Cleanup(func() { GetServer = oldSrv })
	oldWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return false }
	oldModifHead := s.Modif.Dword_5d4594_251608
	cloth1 := newCmem(t, 88)
	cloth1.set32(4, 10)
	cloth1.set16(52, 80)
	s.Modif.Dword_5d4594_251608 = (*server.Modifier)(cloth1.ptr(0))
	s.FreeObjectTypes()
	t.Cleanup(func() {
		GetDoDamageWalls = oldWalls
		s.Modif.Dword_5d4594_251608 = oldModifHead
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

	for _, th := range []things.Thing{
		{Name: "Sword", Class: []things.Class{"WEAPON"}, SubClass: []things.SubClass{"QUIVER"}},
		{Name: "WoodenShield", Class: []things.Class{"ARMOR"}},
		{Name: "SteelShield", Class: []things.Class{"ARMOR"}},
		{Name: "Bow", Class: []things.Class{"WEAPON"}},
		{Name: "Quiver", Class: []things.Class{"WEAPON"}, SubClass: []things.SubClass{"QUIVER"}},
		{Name: "Wand", Class: []things.Class{"WAND"}},
		{Name: "Rock"},
		{Name: "Skull"},
		{Name: "CarnivorousPlant"},
		{Name: "Mimic"},
		{Name: "UrchinShaman"},
		{Name: "Wizard"},
		{Name: "WizardWhite"},
		{Name: "Beholder"},
		{Name: "Lich"},
		{Name: "LichLord"},
		{Name: "Demon"},
		{Name: "WizardGreen"},
		{Name: "WillOWisp"},
		{Name: "Diamond"},
		{Name: "Emerald"},
		{Name: "Ruby"},
		{Name: "MercArcherArrow"},
		{Name: "ArrowTrap1"},
		{Name: "ArrowTrap2"},
		{Name: "GameBall"},
	} {
		require.NoError(t, s.Types.ReadObjectType(&th))
	}
	for _, n := range []string{"Sword", "WoodenShield", "SteelShield", "Bow", "Quiver", "Wand", "MercArcherArrow", "Rock"} {
		typ := s.Types.ByID(n)
		typ.InitData, _ = alloc.Malloc(20)
		typ.InitDataSize = 20
		typ.UseData.Ptr, _ = alloc.Malloc(8)
		typ.UseDataSize = 8
		typ.CollideData, _ = alloc.Malloc(16)
		typ.CollideDataSize = 16
	}

	setTestSpells(t, s, spell.ID(1), spell.ID(24), spell.ID(41), spell.ID(127))

	// Direction octant table for nox_server_testTwoPointsAndDirection_4E6E50.
	cvar(ctestvar_dword_5d4594_1565628()).restored(t)
	cvar(ctestvar_dword_5d4594_1565632()).restored(t)
	cmemmap(0x5D4594, 1565636, 24).restored(t)
	cmemmap(0x5D4594, 1567708, 4).restored(t)
	dirTab := cmemmap(0x587000, 202504, 4*9*16).restored(t)
	dirTab.set32(0, 1)

	// Tile grid for nox_xxx_tileNFromPoint_411160: 128 row pointers, rows of 8 cells of 44 bytes.
	tileGridPtr := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	tileRowPtrs := newCmem(t, 128*4)
	tileRowCells := newCmem(t, 8*44)
	for i := 0; i < 128; i++ {
		tileRowPtrs.setPtr(4*i, tileRowCells)
	}
	tileGridPtr.setPtr(0, tileRowPtrs)
	cmemmap(0x5D4594, 2598128, 32*16).restored(t)

	// Direction vector table at (0x587000, 194136) (256 entries of float2) and int table at 192088.
	dirVecs := cmemmap(0x587000, 194136, 256*8).restored(t)
	dirInts := cmemmap(0x587000, 192088, 256*8).restored(t)
	for i := 0; i < 256; i++ {
		ang := float64(i) * (2 * math.Pi / 256)
		dirVecs.set32(8*i, math.Float32bits(float32(math.Cos(ang))))
		dirVecs.set32(8*i+4, math.Float32bits(float32(math.Sin(ang))))
		dirInts.set32(8*i, uint32(int32(math.Round(math.Cos(ang)))))
		dirInts.set32(8*i+4, uint32(int32(math.Round(math.Sin(ang)))))
	}
	cmemmap(0x587000, 196184, 64).restored(t)

	// Collision hash table and physics constants.
	hitBuckets := cmemmap(0x5D4594, 2490520, 256*4).restored(t)
	hitAlloc := cvar(ctestvar_dword_5d4594_2491544()).restored(t)
	gateList := cvar(ctestvar_dword_5d4594_2491552()).restored(t)
	hitPool := newCmem(t, 16+20*64)
	hitPool.set32(8, 64)
	cvar(ctestvar_dword_587000_292488()).restored(t).set32(0, math.Float32bits(0.5))
	cvar(ctestvar_dword_587000_292492()).restored(t).set32(0, math.Float32bits(0.5))
	cmemmap(0x587000, 289928, 32).restored(t)
	cmemmap(0x587000, 292496, 32).restored(t)
	cmemmap(0x587000, 292520, 24*16).restored(t)
	cmemmap(0x587000, 292784, 32).restored(t)

	// Monster death part tables and cached type IDs.
	cmemmap(0x587000, 55744, 4).restored(t)
	cmemmap(0x5D4594, 527668, 16).restored(t)
	*memmap.PtrPtr(0x587000, 55744) = memmap.PtrOff(0x5D4594, 527672)
	cmemmap(0x587000, 26516, 20).restored(t)
	partTab := cmemmap(0x587000, 287976, 16).restored(t)
	boneTab := cmemmap(0x587000, 288868, 16).restored(t)
	boneCnt := cmemmap(0x587000, 287348, 4).restored(t)
	boneCnt.set32(0, 1)
	cvar(ctestvar_dword_5d4594_2490508()).restored(t)
	cmemmap(0x5D4594, 2490512, 8).restored(t)
	cvar(ctestvar_dword_5d4594_2491588()).restored(t)
	cmemmap(0x5D4594, 1562828, 32).restored(t)
	cmemmap(0x5D4594, 1564960, 4).restored(t)
	cmemmap(0x5D4594, 2386504, 12).restored(t)
	cmemmap(0x5D4594, 2491624, 40).restored(t)
	cvar(ctestvar_dword_5d4594_2491676()).restored(t)
	cmemmap(0x5D4594, 2491680, 32).restored(t)
	cmemmap(0x5D4594, 2491764, 48).restored(t)
	elimFlag := cvar(ctestvar_dword_5d4594_2650652()).restored(t)

	cstr := func(str string) cmem {
		m := newCmem(t, len(str)+1)
		copy(m, str)
		return m
	}
	cstrRock := cstr("Rock")
	cstrInvalid := cstr("NoSuchType")
	cstrSword := cstr("Sword")
	cstrBow := cstr("Bow")
	cstrWShield := cstr("WoodenShield")
	cstrWand := cstr("Wand")
	cstrMod1 := cstr("WeaponPower1")
	cstrMod2 := cstr("Material2")
	boneTab.setPtr(0, cstrRock)

	u1 := newObject(t)
	u2 := newObject(t)
	u3 := newObject(t)
	setObjServer(t, u1, s)
	setObjServer(t, u2, s)
	setObjServer(t, u3, s)
	ud1 := newCmem(t, 2400)
	ud2 := newCmem(t, 2400)
	ud3 := newCmem(t, 2400)
	pl1 := newCmem(t, 5200)
	pl2 := newCmem(t, 5200)
	hp1 := newCmem(t, 32)
	hp2 := newCmem(t, 32)
	md1 := newCmem(t, 256)
	dd1 := newCmem(t, 256)
	buf := newCmem(t, 256)
	vm.ret = buf.ptr(200)
	mems := testMems{u1[:500], u2[:248], ud1[:276], ud1[280:480], ud1[488:552], pl1, hp1, buf[:32]}

	teams := make([]cmem, len(s.Teams.Arr))
	savedTeams := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		savedTeams[i] = teams[i].clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, savedTeams[i])
		}
	})

	var h []any
	for fn := 0; fn < 30; fn++ {
		for sub := 0; sub < 24; sub++ {
			r := newTestRand(uint64(fn*100 + sub))
			resetTestServer(s)
			s.SetTickRate(30)
			s.SetFrame(100)
			setGameFlags(t, 0)
			s.Players.ResetAll()
			for i, m := range teams {
				clear(m)
				m[58] = uint8(i)
			}
			s.Map.Init()
			s.Walls.Reset()
			s.Spells.Dur.List = nil
			s.AI.StackChanged = false
			s.Objs.List = nil
			s.Objs.Pending = nil
			s.Objs.UpdatableList = nil
			net.reset(t, r)
			nl.take()
			testDeleted, testDamages = nil, nil
			clear(hitBuckets)
			clear(hitPool)
			hitPool.set32(8, 64)
			hitAlloc.setPtr(0, hitPool)
			gateList.set32(0, 0)
			elimFlag.set32(0, 0)

			clear(u1)
			clear(u2)
			clear(u3)
			setObjServer(t, u1, s)
			setObjServer(t, u2, s)
			setObjServer(t, u3, s)
			clear(ud1)
			clear(ud2)
			clear(ud3)
			clear(pl1)
			clear(pl2)
			clear(hp1)
			clear(hp2)
			clear(md1)
			clear(dd1)
			clear(buf)

			u1.setPtr(748, ud1)
			u2.setPtr(748, ud2)
			u3.setPtr(748, ud3)
			u1.setPtr(556, hp1)
			u2.setPtr(556, hp2)
			u1.setPtr(728, dd1)
			ud1.setPtr(484, md1)
			ud1.setPtr(276, pl1)
			ud2.setPtr(276, pl2)
			hp1.set16(0, 50)
			hp1.set16(4, 100)
			hp2.set16(0, 50)
			hp2.set16(4, 100)
			u1.set32(56, math.Float32bits(100.0))
			u1.set32(60, math.Float32bits(100.0))
			u1.set32(64, math.Float32bits(100.0))
			u1.set32(68, math.Float32bits(100.0))
			u2.set32(56, math.Float32bits(110.0))
			u2.set32(60, math.Float32bits(100.0))
			u2.set32(64, math.Float32bits(110.0))
			u2.set32(68, math.Float32bits(100.0))

			var ret any
			switch fn {
			case 0: // sub_545210
				if sub >= 1 {
					continue
				}
				u1.set8(8, 2)
				ud1.set32(556, math.Float32bits(120.0))
				ud1.set32(560, math.Float32bits(100.0))
				ret = ctest_sub_545210(u1.addr(0))
			case 1: // sub_545300
				if sub >= 2 {
					continue
				}
				u1.set8(8, 2)
				ud1.set8(544, 1)
				if sub == 1 {
					ud1.setPtr(24*(1+23)+4, u2)
				}
				ret = ctest_sub_545300(u1.addr(0))
			case 2: // sub_5504B0
				if sub >= 4 {
					continue
				}
				switch sub {
				case 0:
					u1.set32(8, 0x400000)
				case 1:
					// a2a > v3 (x1 > x2) and v2 > v4 (y1 > y2)
					u1.set32(232, math.Float32bits(100.0))
					u1.set32(236, math.Float32bits(100.0))
					u1.set32(240, math.Float32bits(50.0))
					u1.set32(244, math.Float32bits(50.0))
					ctest_sub_5504B0(u1.addr(0))
					u1.set32(244, math.Float32bits(100.0))
				case 2:
					// valid rect, no wall -> sub_550580 == 0
					u1.set32(232, math.Float32bits(46.0))
					u1.set32(236, math.Float32bits(46.0))
					u1.set32(240, math.Float32bits(46.0))
					u1.set32(244, math.Float32bits(46.0))
				case 3:
					// wall at (2, 2) with dir 0, box at (46, 46) -> sub_550580 == 1
					wl := s.Walls.CreateAtGrid(image.Pt(2, 2))
					wl.Dir0 = 0
					wtab := cmemmap(0x587000, 292520, 24)
					wtab.set8(12, 1)
					wtab.set8(13, 0)
					wtab.set32(16, 0)
					wtab.set32(20, math.Float32bits(20.0))
					u1.set32(120, math.Float32bits(2.0))
					u1.set32(184, math.Float32bits(40.0))
					u1.set32(188, math.Float32bits(40.0))
					u1.set32(64, math.Float32bits(46.0))
					u1.set32(68, math.Float32bits(46.0))
					u1.set32(72, math.Float32bits(46.0))
					u1.set32(76, math.Float32bits(46.0))
					u1.set32(232, math.Float32bits(46.0))
					u1.set32(236, math.Float32bits(46.0))
					u1.set32(240, math.Float32bits(46.0))
					u1.set32(244, math.Float32bits(46.0))
				}
				ctest_sub_5504B0(u1.addr(0))
			case 3: // sub_5481C0
				if sub >= 5 {
					continue
				}
				u1.set32(232, math.Float32bits(90.0))
				u1.set32(236, math.Float32bits(90.0))
				u1.set32(240, math.Float32bits(110.0))
				u1.set32(244, math.Float32bits(110.0))
				switch sub {
				case 0:
					u1.set32(16, 0x20)
				case 1:
					u1.set32(16, 0x8)
				case 2:
					u1.set32(172, 2)
				case 3:
					u1.set32(172, 3)
				case 4:
					u1.set32(172, 0)
				}
				ctest_sub_5481C0(u1.addr(0))
			case 4: // sub_548220
				if sub >= 14 {
					continue
				}
				// Make sub_548360(a2, a1) return 1 for sub > 0:
				u1.set16(4, 1)
				u2.set16(4, 1)
				u1.set32(696, 1)
				u2.set32(696, 1)
				u1.set32(232, math.Float32bits(90.0))
				u1.set32(236, math.Float32bits(90.0))
				u1.set32(240, math.Float32bits(120.0))
				u1.set32(244, math.Float32bits(120.0))
				u2.set32(232, math.Float32bits(90.0))
				u2.set32(236, math.Float32bits(90.0))
				u2.set32(240, math.Float32bits(120.0))
				u2.set32(244, math.Float32bits(120.0))
				u1.set32(180, math.Float32bits(30.0))
				u2.set32(180, math.Float32bits(30.0))
				switch sub {
				case 0:
					u1.set32(696, 0) // sub_548360 == 0
				case 1:
					u2.set32(8, 0x4000)
				case 2:
					u1.set32(8, 0x4000)
				case 3:
					u2.set32(8, 0x8000)
				case 4:
					u1.set32(8, 0x8000)
				case 5:
					u2.set32(172, 2)
					u1.set32(172, 2)
				case 6:
					u2.set32(172, 2)
					u1.set32(172, 3)
				case 7:
					u2.set32(172, 2)
					u1.set32(172, 1)
				case 8:
					u2.set32(172, 2)
					u1.set32(8, 0x80)
				case 9:
					u2.set32(172, 3)
					u1.set32(172, 2)
				case 10:
					u2.set32(172, 3)
					u1.set32(172, 3)
				case 11:
					u2.set32(172, 3)
					u1.set32(172, 1)
				case 12:
					u2.set32(172, 3)
					u1.set32(8, 0x80)
				case 13:
					u2.set32(8, 0x80)
					u1.set32(172, 2)
					ctest_sub_548220(u1.ptr(0), u2.ptr(0))
					u1.set32(172, 3)
					ctest_sub_548220(u1.ptr(0), u2.ptr(0))
					u1.set32(172, 1)
					ctest_sub_548220(u1.ptr(0), u2.ptr(0))
					u2.set32(8, 0)
					u2.set32(172, 1)
				}
				ctest_sub_548220(u1.ptr(0), u2.ptr(0))
			case 5: // sub_5488B0
				if sub >= 12 {
					continue
				}
				// a1 is door (u1), a2 is unit (u2)
				u2.set32(176, math.Float32bits(20.0)) // a2[44] = 20.0
				u2.set32(120, math.Float32bits(2.0))  // a2[30] = mass
				a3 := int32(0)
				switch sub {
				case 0:
					// v6 < 256, v31 >= a2[44] (no collision)
					ud1.set16(40, 0)
					u2.set32(64, math.Float32bits(200.0))
				case 1:
					// v6 >= 256, v11 == 0.0 (same pos), a3 == 1, v17 & 0x8000000 (not & 8)
					ud1.set16(40, 128)
					u2.set32(64, math.Float32bits(100.0))
					u2.set32(68, math.Float32bits(100.0))
					u2.set32(16, 0x8000000)
					a3 = 1
				case 2:
					// v11 > 0.0, a3 == 0, v17 & 0x8000008, ud1[1] == 0, v18 == 0, dot <= 0
					u2.set32(64, math.Float32bits(105.0))
					u2.set32(68, math.Float32bits(95.0))
					u2.set32(16, 0x8000008)
				case 3:
					// dot > 0, v18 == v7
					u2.set32(64, math.Float32bits(95.0))
					u2.set32(68, math.Float32bits(105.0))
					u1.setPtr(508, u2)
				case 4:
					// v18 != 0 && v18 != v7
					u2.set32(64, math.Float32bits(105.0))
					u1.setPtr(508, u3)
				case 5:
					// ud1[1] != 0
					u2.set32(64, math.Float32bits(105.0))
					ud1.set8(1, 1)
				case 6:
					// hasTeam(v3), ud1[12] != ud1[4]
					u2.set32(64, math.Float32bits(105.0))
					u1.set8(52, 1)
					ud1.set32(4, 10)
					ud1.set32(12, 20)
				case 7:
					// hasTeam(v3), ud1[12] == ud1[4], compareTeams == 1 (same team)
					u2.set32(64, math.Float32bits(105.0))
					u1.set8(52, 1)
					u2.set8(52, 1)
				case 8:
					// hasTeam(v3), ud1[12] == ud1[4], compareTeams == 0, gameFrame() > v3[34]
					u2.set32(64, math.Float32bits(105.0))
					u1.set8(52, 1)
					u2.set8(52, 2)
					u1.set32(136, 50)
				case 9:
					// hasTeam(v3), ud1[12] == ud1[4], compareTeams == 0, gameFrame() <= v3[34]
					u2.set32(64, math.Float32bits(105.0))
					u1.set8(52, 1)
					u2.set8(52, 2)
					u1.set32(136, 200)
				case 10, 11:
					continue
				}
				ctest_sub_5488B0(u1.ptr(0), u2.ptr(0), a3)
			case 6: // sub_549E90
				if sub >= 3 {
					continue
				}
				switch sub {
				case 0:
					partTab.set32(0, 0)
				case 1:
					partTab.setPtr(0, cstrInvalid)
					partTab.set32(4, 0)
				case 2:
					partTab.setPtr(0, cstrRock)
					partTab.setPtr(4, cstrRock)
					partTab.set32(8, 0)
				}
				ret = ctest_sub_549E90(u1.addr(0))
			case 7: // sub_54A310
				if sub >= 6 {
					continue
				}
				s.Rand.Logic.Reset(int(sub))
				ret = ctest_sub_54A310(u1.addr(0))
			case 8: // sub_54A390
				if sub >= 10 {
					continue
				}
				setGameFlags(t, noxflags.GameFlag(2048))
				switch sub {
				case 0:
					setGameFlags(t, 0)
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrSword.ptr(0), nil, nil, nil, nil, 0)
				case 1:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrInvalid.ptr(0), nil, nil, nil, nil, 0)
				case 2:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrSword.ptr(0), cstrMod1.ptr(0), nil, nil, nil, 5)
				case 3:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrSword.ptr(0), nil, cstrMod2.ptr(0), nil, nil, 0)
				case 4:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrSword.ptr(0), nil, nil, cstrMod1.ptr(0), nil, 0)
				case 5:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrSword.ptr(0), nil, nil, nil, cstrMod2.ptr(0), 0)
				case 6:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrWShield.ptr(0), nil, nil, nil, nil, 5)
				case 7:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrWand.ptr(0), nil, nil, nil, nil, 5)
				case 8:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrRock.ptr(0), cstrMod1.ptr(0), nil, nil, nil, 5)
				case 9:
					ctest_sub_54A390((*server.Object)(intPtr(u1.addr(0))), cstrBow.ptr(0), nil, nil, nil, nil, 5)
				}
			case 9: // sub_54A750
				if sub >= 6 {
					continue
				}
				s.Rand.Logic.Reset(int(sub))
				ret = ctest_sub_54A750(u1.addr(0))
			case 10: // sub_54A7D0
				if sub >= 6 {
					continue
				}
				s.Rand.Logic.Reset(int(sub))
				ret = ctest_sub_54A7D0((*server.Object)(intPtr(u1.addr(0))))
			case 11: // sub_54A890
				if sub >= 6 {
					continue
				}
				s.Rand.Logic.Reset(int(sub))
				ret = ctest_sub_54A890((*server.Object)(intPtr(u1.addr(0))))
			case 12: // sub_54AD50
				if sub >= 9 {
					continue
				}
				// a1 is circle (u1), a2 is box (u2)
				u1.set32(176, math.Float32bits(25.0))
				u1.set32(120, math.Float32bits(2.0))
				u2.set32(120, math.Float32bits(3.0))
				u2.set32(192, math.Float32bits(-10.0))
				u2.set32(196, math.Float32bits(10.0))
				u2.set32(200, math.Float32bits(-10.0))
				u2.set32(204, math.Float32bits(-10.0))
				u2.set32(208, math.Float32bits(10.0))
				u2.set32(212, math.Float32bits(10.0))
				u2.set32(216, math.Float32bits(10.0))
				u2.set32(220, math.Float32bits(-10.0))
				a3 := int32(0)
				switch sub {
				case 0:
					// v6 < 0.0 (too far)
					u1.set32(64, math.Float32bits(300.0))
				case 1:
					// both have 0x2204, mapTraceRay == 0 (out of bounds x = -25)
					u1.set32(8, 0x200)
					u2.set32(8, 0x200)
					u1.set32(56, math.Float32bits(-25.0))
				case 2:
					// both have 0x2204, mapTraceRay == 1; a1[16] & 8 == 8 (v5 = 0)
					u1.set32(8, 0x200)
					u2.set32(8, 0x200)
					u1.set32(16, 0x8000008)
					u2.set32(16, 0x8000000)
				case 3:
					// a2[16] & 8 == 8 (v5 = 0)
					u2.set32(16, 8)
				case 4:
					// a3 == 0, a1[8] & 0x2204 != 0 && a1[8] & 6 != 0, a2[8] == 0, a2[16] & 0x2000 != 0 (skip physics)
					u1.set32(8, 4)
					u2.set32(16, 0x2000)
				case 5:
					// a3 == 0, a1[8] & 6 != 0, a2[16] & 0x2000 == 0, mass(v4) <= mass(v3)
					u1.set32(8, 2)
					u1.set32(120, math.Float32bits(5.0))
					u2.set32(120, math.Float32bits(2.0))
				case 6:
					// a3 == 1, mass(v4) > mass(v3)
					a3 = 1
				case 7, 8:
					continue
				}
				ctest_sub_54AD50(u1.addr(0), u2.addr(0), a3)
			case 13: // nox_xxx_monsterAutoSpells_54C0C0
				if sub >= 12 {
					continue
				}
				names := []string{
					"UrchinShaman", "Wizard", "WizardWhite", "Beholder", "Beholder",
					"Lich", "LichLord", "Demon", "WizardGreen", "WillOWisp", "Rock", "UrchinShaman",
				}
				if sub == 0 {
					*memmap.PtrUint32(0x5D4594, 2491640) = 0
				}
				if sub == 4 {
					setGameFlags(t, noxflags.GameFlag(4096))
				}
				u1.set16(4, uint16(s.Types.IndByID(names[sub])))
				ret = ctest_nox_xxx_monsterAutoSpells_54C0C0((*nox_object_t)(u1.ptr(0)))
			case 14: // sub_54CBD0
				if sub >= 2 {
					continue
				}
				u1.set8(8, 4)
				ud1.set32(136, 100)
				pl1.set8(2251, byte(sub))
				ctest_sub_54CBD0(u1.addr(0))
			case 15: // sub_54D080
				if sub >= 5 {
					continue
				}
				u1.set8(8, 4)
				if sub == 0 {
					cvar(ctestvar_dword_5d4594_2491676()).set32(0, 0)
				}
				dInd := uint16(s.Types.IndByID("Diamond"))
				eInd := uint16(s.Types.IndByID("Emerald"))
				rInd := uint16(s.Types.IndByID("Ruby"))
				kInd := uint16(s.Types.IndByID("Rock"))
				switch sub {
				case 1:
					// 1 of each (odd counts -> sell)
					u2.set16(4, dInd)
					u2.set32(32, 100)
					u3.set16(4, eInd)
					u3.set32(32, 100)
					u1.setPtr(504, u2)
					u2.setPtr(496, u3)
				case 2:
					// 1 Ruby + 1 Rock
					u2.set16(4, rInd)
					u2.set32(32, 100)
					u3.set16(4, kInd)
					u1.setPtr(504, u2)
					u2.setPtr(496, u3)
				case 3:
					// 2 Diamonds (even count -> delete half, keep half)
					u2.set16(4, dInd)
					u3.set16(4, dInd)
					u1.setPtr(504, u2)
					u2.setPtr(496, u3)
				case 4:
					// 2 Emeralds, then 2 Rubies
					u2.set16(4, eInd)
					u3.set16(4, eInd)
					u1.setPtr(504, u2)
					u2.setPtr(496, u3)
					ctest_sub_54D080((*server.Object)(intPtr(u1.addr(0))))
					u2.set16(4, rInd)
					u3.set16(4, rInd)
				}
				ctest_sub_54D080((*server.Object)(intPtr(u1.addr(0))))
			case 16: // sub_54C950
				if sub >= 4 {
					continue
				}
				switch sub {
				case 0:
					// cloth def not found
					u1.set16(4, 99)
				case 1:
					// cloth def found, v3 == 0 (u1[556] == 0)
					u1.set16(4, 10)
					u1.set32(556, 0)
				case 2:
					// cloth def found, v3 != 0, gameFlags(4096) == 0
					u1.set16(4, 10)
				case 3:
					// cloth def found, v3 != 0, gameFlags(4096) != 0
					u1.set16(4, 10)
					setGameFlags(t, noxflags.GameFlag(4096))
				}
				_ = ctest_sub_54C950((*server.Object)(intPtr(u1.addr(0))))
			case 17: // nox_xxx_dieCreateObject_54E010
				if sub >= 2 {
					continue
				}
				if sub == 0 {
					copy(dd1, "NoSuchType\x00")
					dd1.set32(128, 0)
				} else {
					copy(dd1, "Rock\x00")
					dd1.set32(128, 100)
				}
				ctest_nox_xxx_dieCreateObject_54E010(u1.addr(0))
			case 18: // nox_xxx_dieSpawnObject_54E070
				if sub >= 2 {
					continue
				}
				if sub == 0 {
					copy(dd1, "NoSuchType\x00")
					dd1.set32(128, 0)
				} else {
					copy(dd1, "Rock\x00")
					dd1.set32(128, 100)
				}
				ret = ctest_nox_xxx_dieSpawnObject_54E070(u1.addr(0))
			case 19: // nox_xxx_updateShootingTrap_54F9A0
				if sub >= 7 {
					continue
				}
				u1.set32(16, 0x1000000)
				ud1.set32(12, uint32(s.Types.IndByID("MercArcherArrow")))
				switch sub {
				case 0:
					u1.set32(16, 0)
				case 1:
					ud1.set8(48, 0)
				case 2:
					ud1.set8(48, 1)
					ud1.set32(0, 5)
					ud1.set8(8, 1)
					ud1.set32(4, 2)
				case 3:
					*memmap.PtrUint32(0x5D4594, 2491780) = 0
					ud1.set8(48, 1)
					ud1.set32(0, 1)
					ud1.set8(8, 1)
					ud1.set32(4, 0)
					u1.set16(4, uint16(s.Types.IndByID("ArrowTrap1")))
				case 4:
					ud1.set8(48, 1)
					ud1.set32(0, 1)
					ud1.set8(8, 1)
					ud1.set32(4, 0)
					u1.set16(4, uint16(s.Types.IndByID("ArrowTrap2")))
				case 5:
					ud1.set8(48, 1)
					ud1.set32(0, 1)
					ud1.set8(8, 1)
					ud1.set32(4, 0)
					u1.set16(4, uint16(s.Types.IndByID("Rock")))
				case 6:
					s.SetTickRate(0)
					ud1.set8(48, 0)
				}
				ret = ctest_nox_xxx_updateShootingTrap_54F9A0(u1.addr(0))
			case 20: // nox_xxx_dieMonsterGen_54E630
				if sub >= 4 {
					continue
				}
				ud1.set32(56+4, 0xFFFFFFFF) // script event func = -1
				if sub >= 1 && s.Types.ByID("DestroyedGenerator") == nil {
					require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "DestroyedGenerator"}))
				}
				switch sub {
				case 0:
					// DestroyedGenerator not registered yet, gameFlags 0
					*memmap.PtrUint32(0x5D4594, 2491704) = 0
				case 1:
					// DestroyedGenerator registered, gameFlags 4096, u1[520] == 0
					setGameFlags(t, noxflags.GameFlag(4096))
				case 2:
					// gameFlags 4096, u1[520] = u2 (not player)
					setGameFlags(t, noxflags.GameFlag(4096))
					u1.setPtr(520, u2)
					u2.set8(8, 2)
				case 3:
					// gameFlags 4096, u1[520] = u2 (player)
					setGameFlags(t, noxflags.GameFlag(4096))
					u1.setPtr(520, u2)
					u2.set8(8, 4)
				}
				ctest_nox_xxx_dieMonsterGen_54E630(u1.addr(0))
			case 21: // sub_54E850
				if sub >= 6 {
					continue
				}
				pt1 := buf
				pt2 := buf[16:32]
				arg := buf[32:64]
				pt1.set32(0, math.Float32bits(95.0))
				pt1.set32(4, math.Float32bits(100.0))
				pt2.set32(0, math.Float32bits(105.0))
				pt2.set32(4, math.Float32bits(100.0))
				arg.setPtr(0, u2)
				arg.setPtr(8, pt1)
				arg.setPtr(12, pt2)
				u1.set32(696, 1)
				u2.set32(696, 1)
				switch sub {
				case 0:
					// a1[8] >= 0, sub_54E730 == 0
					u1.set8(8, 2)
					u1.set32(16, 0x20)
				case 1:
					// a1[8] >= 0, sub_54E730 == 1, sub_547DB0 == 0
					u1.set8(8, 2)
					u2.set8(8, 4)
					u1.set32(172, 2)
					u1.set32(180, math.Float32bits(1.0))
				case 2:
					// a1[8] >= 0, sub_54E730 == 1, sub_547DB0 == 1
					u1.set8(8, 2)
					u2.set8(8, 4)
					u1.set32(172, 2)
					u1.set32(180, math.Float32bits(400.0))
				case 3:
					// a1[8] < 0 (0x80), a1[12] & 4 != 0
					u1.set8(8, 0x80)
					u1.set8(12, 4)
				case 4:
					// a1[8] < 0, a1[12] & 4 == 0, sub_427980 == 0 (no intersection)
					u1.set8(8, 0x80)
					cmemmap(0x587000, 196184, 8).set32(0, 0)
					cmemmap(0x587000, 196184, 8).set32(4, 0)
					u1.set32(56, math.Float32bits(200.0))
				case 5:
					// a1[8] < 0, a1[12] & 4 == 0, sub_427980 == 1 (intersects)
					u1.set8(8, 0x80)
					cmemmap(0x587000, 196184, 8).set32(0, 0)
					cmemmap(0x587000, 196184, 8).set32(4, 20)
					u1.set32(56, math.Float32bits(100.0))
					u1.set32(60, math.Float32bits(90.0))
				}
				ctest_sub_54E850(u1.addr(0), arg.addr(0))
			case 22: // sub_54EF60
				if sub >= 4 {
					continue
				}
				buf.set32(0, math.Float32bits(100.0))
				buf.set32(4, math.Float32bits(100.0))
				u1.set32(172, 2)
				switch sub {
				case 0:
					u1.set32(8, math.Float32bits(float32(0x20000)))
				case 1:
					u1.set32(20, 0x800)
				case 2:
					u1.set32(180, math.Float32bits(0.5))
					u1.set32(64, math.Float32bits(200.0))
				case 3:
					u1.set32(180, math.Float32bits(400.0))
				}
				ctest_sub_54EF60(u1.ptr(0), (*float2)(intPtr(buf.addr(0))))
			case 23: // sub_54EF90
				if sub >= 4 {
					continue
				}
				ptIn := buf
				ptOut := buf[16:32]
				for i := 0; i < 5; i++ {
					*memmap.PtrUint32(0x587000, uintptr(26516+4*i)) = 99
				}
				switch sub {
				case 0:
					// mapTraceRay == 0 for all 32 angles (start out of bounds at -200, -200)
					ptIn.set32(0, math.Float32bits(-200.0))
					ptIn.set32(4, math.Float32bits(-200.0))
					u1.set32(16, 0x4000)
				case 1:
					// mapTraceRay == 1, sub_54EF00 == 0, mapTileAllowTeleport == 0 -> succeeds!
					ptIn.set32(0, math.Float32bits(200.0))
					ptIn.set32(4, math.Float32bits(200.0))
				case 2:
					// mapTraceRay == 1, sub_54EF00 == 0, mapTileAllowTeleport == 1 -> fails all 32!
					ptIn.set32(0, math.Float32bits(200.0))
					ptIn.set32(4, math.Float32bits(200.0))
					*memmap.PtrUint32(0x587000, 26520) = 0
				case 3:
					// mapTraceRay == 1, sub_54EF00 == 1 (active unit in rect covering 200,200)
					ptIn.set32(0, math.Float32bits(200.0))
					ptIn.set32(4, math.Float32bits(200.0))
					o2 := asObjectS((*nox_object_t)(u2.ptr(0)))
					o2.ObjFlags = object.FlagActive | object.FlagEnabled
					o2.PosVec = types.Ptf(200, 200)
					o2.NewPos = types.Ptf(200, 200)
					o2.Shape.Kind = server.ShapeKindCircle
					o2.Shape.Circle.R = 60
					o2.Shape.Circle.R2 = 3600
					s.Map.AddObjectToIndex(o2)
				}
				ret = ctest_sub_54EF90(45.0, (*types.Pointf)(intPtr(ptIn.addr(0))), (*types.Pointf)(intPtr(ptOut.addr(0))), (*server.Object)(intPtr(u1.addr(0))))
			case 24: // sub_54FBB0
				if sub >= 3 {
					continue
				}
				u1.set32(56, math.Float32bits(100.0))
				u1.set32(60, math.Float32bits(100.0))
				if sub == 0 {
					// sub_54FBF0 == 0
					ud1.set8(8, 1)
				} else {
					// sub_54FBF0 == 1: place active enemy unit u2 in rect
					for i := 0; i < 9*16; i++ {
						dirTab.set32(4*i, 1)
					}
					u1.set8(8, 4)
					u2.set8(8, 2)
					u1.set16(124, 0)
					o2 := asObjectS((*nox_object_t)(u2.ptr(0)))
					o2.ObjFlags = object.FlagActive | object.FlagEnabled
					o2.PosVec = types.Ptf(110, 100)
					o2.NewPos = types.Ptf(110, 100)
					o2.Shape.Kind = server.ShapeKindCircle
					o2.Shape.Circle.R = 20
					o2.Shape.Circle.R2 = 400
					s.Map.AddObjectToIndex(o2)
					ud1.set8(8, byte(sub-1))
				}
				ctest_sub_54FBB0(u1.addr(0))
			case 25: // nox_xxx_unitIsAttackReachable_54FC50
				if sub >= 6 {
					continue
				}
				u1.set8(8, 2)
				u2.set8(8, 4)
				u2.set16(124, 0)
				switch sub {
				case 0:
					u1.set8(8, 0)
				case 1:
					u1.set32(16, 0x20)
				case 2:
					u2.set8(8, 2) // not enemy
				case 3:
					u1.set32(56, math.Float32bits(-25.0)) // mapCheck == 0
				case 4:
					clear(dirTab) // testTwoPointsAndDirection & 1 == 0
				case 5:
					for i := 0; i < 9*16; i++ {
						dirTab.set32(4*i, 1) // testTwoPointsAndDirection & 1 == 1
					}
				}
				ctest_nox_xxx_unitIsAttackReachable_54FC50(u1.addr(0), u2.addr(0))
			case 26: // nox_xxx_collideTrigger_54FCD0
				if sub >= 10 {
					continue
				}
				u1.set32(16, 0x1000000)
				u2.set32(120, math.Float32bits(2.0)) // mass > 0
				ud1.set32(16, 0xFFFFFFFF)            // v2[4] == -1
				a2 := u2.addr(0)
				switch sub {
				case 0:
					u1.set32(16, 0)
				case 1:
					ud1.set8(8, 5)
				case 2:
					a2 = 0
				case 3:
					u2.set32(120, 0) // mass == 0
				case 4:
					ud1.set32(44, 4) // v2[11] = 4, u2[8] = 2 -> mismatch
					u2.set32(8, 2)
				case 5:
					ud1.set32(44, 2)
					ud1.set32(48, 2) // v2[12] & u2[8] != 0 -> blocked
					u2.set32(8, 2)
				case 6:
					ud1.set8(52, 1) // team mismatch
					u2.set8(52, 2)
				case 7:
					ud1.set8(52, 1)
					u2.set8(52, 1)
					ud1.set8(53, 1) // excluded team match
				case 8:
					ud1.set32(48, 4) // v5 != 0 && (v5 & u2[8]) == 0
					ud1.set8(53, 2)
					u2.set8(52, 1)
					// v2[4] == -1 -> succeeds
				case 9:
					// v2[4] != -1 -> calls scriptCallByEventBlock_502490 (returns 0 then 1)
					ud1.set32(16, 0)
					buf.set32(200, 0)
					ctest_nox_xxx_collideTrigger_54FCD0(u1.addr(0), a2)
					buf.set32(200, 1)
				}
				ctest_nox_xxx_collideTrigger_54FCD0(u1.addr(0), a2)
				if ud1.u32(4) != 0 {
					ud1.set32(4, 1)
				}
			case 27: // nox_xxx_createSpark_54FD80
				if sub >= 6 {
					continue
				}
				if sub >= 1 && s.Types.ByID("Spark") == nil {
					require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "Spark"}))
					typ := s.Types.ByID("Spark")
					typ.CollideData, _ = alloc.Malloc(16)
					typ.CollideDataSize = 16
					typ.UpdateData, _ = alloc.Malloc(16)
					typ.UpdateDataSize = 16
				}
				a3Vals := []int32{0, 0, 1, 2, 4, 3}
				sp := ctest_nox_xxx_createSpark_54FD80(100.0, 100.0, a3Vals[sub], 10, 1.0, 2.0, 3.0, nil)
				if sp != nil {
					ret = []uint32{
						ldU32(sp, 8), ldU32(sp, 16),
						math.Float32bits(ldF32(sp, 108)), math.Float32bits(ldF32(sp, 116)),
						ldU32(ldPtr(sp, 700), 0), ldU32(ldPtr(sp, 748), 12),
					}
				}
			case 28: // sub_54FEF0
				if sub >= 4 {
					continue
				}
				switch sub {
				case 0:
					u1.set32(8, 0x400000)
				case 1:
					// a2a > v3 (x1 > x2) and v2 > v4 (y1 > y2)
					u1.set32(232, math.Float32bits(100.0))
					u1.set32(236, math.Float32bits(100.0))
					u1.set32(240, math.Float32bits(50.0))
					u1.set32(244, math.Float32bits(50.0))
					ctest_sub_54FEF0(u1.addr(0))
					u1.set32(244, math.Float32bits(100.0))
				case 2:
					// valid rect, no wall -> sub_54FFC0 == 0
					u1.set32(232, math.Float32bits(46.0))
					u1.set32(236, math.Float32bits(46.0))
					u1.set32(240, math.Float32bits(46.0))
					u1.set32(244, math.Float32bits(46.0))
				case 3:
					// wall at (2, 2) with dir 0, unit at (46, 46) with radius 20 -> sub_54FFC0 == 1
					wl := s.Walls.CreateAtGrid(image.Pt(2, 2))
					wl.Dir0 = 0
					u1.set32(16, 0x4000)
					u1.set32(172, 2)
					u1.set32(176, math.Float32bits(20.0))
					u1.set32(64, math.Float32bits(46.0))
					u1.set32(68, math.Float32bits(46.0))
					u1.set32(232, math.Float32bits(46.0))
					u1.set32(236, math.Float32bits(46.0))
					u1.set32(240, math.Float32bits(46.0))
					u1.set32(244, math.Float32bits(46.0))
				}
				ctest_sub_54FEF0(u1.addr(0))
			case 29: // sub_550380
				if sub >= 4 {
					continue
				}
				u1.set32(176, math.Float32bits(20.0)) // v3[44] = 20.0
				buf.set32(0, math.Float32bits(100.0))
				buf.set32(4, math.Float32bits(100.0))
				switch sub {
				case 0:
					// v6 == 0.0 (same pos), v8 <= 0.0
				case 1:
					// v14 >= v3[44]
					buf.set32(0, math.Float32bits(200.0))
				case 2:
					// v6 > 0, v8 > 0.0, sub_550480 == 0
					buf.set32(0, math.Float32bits(95.0))
					u1.set32(80, math.Float32bits(-5.0))
					u1.set16(4, uint16(s.Types.IndByID("Rock")))
				case 3:
					// v6 > 0, v8 > 0.0, sub_550480 == 1 (GameBall)
					buf.set32(0, math.Float32bits(95.0))
					u1.set32(80, math.Float32bits(-5.0))
					u1.set16(4, uint16(s.Types.IndByID("GameBall")))
				}
				ret = ctest_sub_550380(0, u1.addr(0), (*float2)(buf.ptr(0)))
			}
			// Clear pointer slots in memmap/objects before hashing.
			*memmap.PtrUint32(0x5D4594, 2491564) = 0
			u1.set32(0, 0)
			u2.set32(0, 0)
			u3.set32(0, 0)
			u1.set32(556, 0)
			u2.set32(556, 0)
			u1.set32(728, 0)
			u1.set32(748, 0)
			u2.set32(748, 0)
			u3.set32(748, 0)
			ud1.set32(276, 0)
			ud2.set32(276, 0)
			ud1.set32(484, 0)
			ud1.set32(24*(1+23)+4, 0)
			clear(u2[248:268])
			if u1.u32(500) != 0 {
				u1.set32(500, 1)
			}
			u1.set32(504, 0)
			u1.set32(508, 0)
			u1.set32(520, 0)
			u1.set32(696, 0)
			u1.set32(700, 0)
			u2.set32(496, 0)
			u2.set32(696, 0)
			u2.set32(700, 0)
			buf.set32(32, 0)
			if buf.u32(36) != 0 {
				buf.set32(36, 1)
			}
			buf.set32(40, 0)
			buf.set32(44, 0)
			h = append(h, fn, sub, ret, mems.words(), len(testDeleted))
		}
	}
	require.Equal(t, "5740bd52b53fadec754540d172c8dc334e569107", hashResults(h...))
}
