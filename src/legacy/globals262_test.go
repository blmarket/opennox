package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of sudden death, tile lookups and teleport checks, sine and cosine
// tables, cloth defense modifiers, item durability and shield damage, direction octant tests,
// unit teleports, door auto-close, fist collisions, homing targets, generator initialization, and
// protection timing. The expected values are those of the original C code.

func TestSuddenDeathTilesSinCosClothDefendDamageItemsCollide(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(func() {
		s.Walls.Free()
		s.Map.Free()
		s.Players.ResetAll()
		ctest180Callback5Poke(nil, 0)
		ctest180Callback5Log()
	})
	oldModifHead := s.Modif.Dword_5d4594_251608
	t.Cleanup(func() {
		s.Modif.Dword_5d4594_251608 = oldModifHead
	})

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	gd.Global["suddendeathplayerthreshold"] = balance.Float(3.0)
	gd.Global["suddendeathlifetime"] = balance.Float(60.0)
	gd.Global["generatormaxactivecreatureshigh"] = balance.Float(8.0)
	gd.Global["generatormaxactivecreaturesnormal"] = balance.Float(4.0)
	gd.Global["generatormaxactivecreatureslow"] = balance.Float(2.0)
	gd.Global["generatormaxactivecreaturessingular"] = balance.Float(1.0)

	g3520 := cmemmap(0x5D4594, 3520, 4).restored(t)
	g3536 := cmemmap(0x5D4594, 3536, 4).restored(t)
	g3476 := cmemmap(0x5D4594, 3476, 4).restored(t)
	g1392 := cmemmap(0x5D4594, 1392, 4).restored(t)

	tileGridPtr := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	tileDefs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	tileTeleportCache := cmemmap(0x587000, 26516, 20).restored(t)

	sinInit := cmemmap(0x5D4594, 371240, 1).restored(t)
	sinTab := cmemmap(0x85B3FC, 12260, 16384).restored(t)
	cosAcosTab := cmemmap(0x5D4594, 338472, 32768).restored(t)
	q7184 := cmemmap(0x581450, 7184, 24).restored(t)
	*(*float64)(q7184.ptr(0)) = 0.0001917475984857051
	*(*float64)(q7184.ptr(8)) = -1.0
	*(*float64)(q7184.ptr(16)) = 128.0

	mat7Cache := cmemmap(0x5D4594, 251620, 4).restored(t)
	f201108 := cmemmap(0x587000, 201108, 4).restored(t)

	cvar(ctestvar_dword_5d4594_1565628()).restored(t)
	cvar(ctestvar_dword_5d4594_1565632()).restored(t)
	cmemmap(0x5D4594, 1565636, 24).restored(t)
	cmemmap(0x5D4594, 1567708, 4).restored(t)
	dirTab := cmemmap(0x587000, 202504, 4*9*16).restored(t)
	for i := 0; i < 9*16; i++ {
		dirTab.set32(4*i, uint32((i*7+1)&1))
	}

	g1567928 := cvar(ctestvar_dword_5d4594_1567928()).restored(t)
	cmemmap(0x5D4594, 1567836, 8).restored(t)
	cmemmap(0x5D4594, 1567924, 12).restored(t)
	q10176 := cvar(ctestvar_qword_581450_10176()).restored(t)
	*(*float64)(q10176.ptr(0)) = 0.001

	questStage := cmemmap(0x587000, 202028, 4).restored(t)

	cvar(ctestvar_dword_5d4594_2516380()).restored(t)
	cvar(ctestvar_dword_5d4594_2516372()).restored(t)
	g2516376 := cmemmap(0x5D4594, 2516376, 52).restored(t)
	q11344 := cmemmap(0x581450, 11344, 40).restored(t)
	*(*float64)(q11344.ptr(0)) = 0.01
	*(*float64)(q11344.ptr(8)) = 100.0
	*(*float64)(q11344.ptr(16)) = 1.0
	*(*float64)(q11344.ptr(24)) = 2.0
	*(*float64)(q11344.ptr(32)) = 0.5

	cb5 := uint32(uintptr(ctest180Callback5()))
	fn370 := uint32(uintptr(ctestfn_sub_4E0370()))

	var moveCalls []any
	var stateCalls []any
	var mems testMems
	oldMove := Nox_xxx_unitMove_4E7010
	oldSetState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_unitMove_4E7010 = func(a1 *server.Object, a2 types.Pointf) {
		moveCalls = append(moveCalls, mems.ref(uint32(uintptr(unsafe.Pointer(a1)))), math.Float32bits(a2.X), math.Float32bits(a2.Y))
	}
	Nox_xxx_playerSetState_4FA020 = func(a1 *server.Object, a2 server.PlayerState) bool {
		stateCalls = append(stateCalls, mems.ref(uint32(uintptr(unsafe.Pointer(a1)))), int(a2))
		return true
	}
	t.Cleanup(func() {
		Nox_xxx_unitMove_4E7010 = oldMove
		Nox_xxx_playerSetState_4FA020 = oldSetState
	})

	// Tile grid: 128 row pointers, rows of 8 cells of 44 bytes.
	tileRowPtrs := newCmem(t, 128*4)
	tileRowCells := newCmem(t, 8*44)
	for i := 0; i < 128; i++ {
		tileRowPtrs.setPtr(4*i, tileRowCells)
	}
	tileGridPtr.setPtr(0, tileRowPtrs)
	tileNode := newCmem(t, 20)

	// Tile defs names at indices 1..5.
	tileNames := []string{
		"OtherTile",
		"WaterNoTeleport",
		"WaterDeepNoTeleport",
		"WaterShallowNoTeleport",
		"WaterSwampDeepNoTeleport",
		"WaterSwampShallowNoTeleport",
	}
	for i, name := range tileNames {
		off := 60 * i
		for k := 0; k < 32; k++ {
			tileDefs[off+k] = 0
		}
		copy(tileDefs[off:off+31], name)
	}

	// Cloth modifier defs linked list (88 bytes per node: typeInd at 4, float32 at 64, next at 80).
	cloth1 := newCmem(t, 88)
	cloth2 := newCmem(t, 88)
	cloth1.set32(4, 10)
	cloth1.set32(64, math.Float32bits(0.25))
	cloth1.setPtr(80, cloth2)
	cloth2.set32(4, 20)
	cloth2.set32(64, math.Float32bits(0.5))
	cloth2.set32(80, 0)
	s.Modif.Dword_5d4594_251608 = (*server.Modifier)(cloth1.ptr(0))

	mat7 := newCmem(t, 96)
	mat7Cache.setPtr(0, mat7)

	u1, ud1 := newTestMonster(t)
	u2, ud2 := newTestMonster(t)
	u3, ud3 := newTestMonster(t)
	it1 := newObject(t)
	it2 := newObject(t)
	setObjServer(t, u1, s)
	setObjServer(t, u2, s)
	setObjServer(t, u3, s)
	setObjServer(t, it1, s)
	setObjServer(t, it2, s)
	hp1 := newCmem(t, 8)
	hp2 := newCmem(t, 8)
	itData1 := newCmem(t, 16)
	itData2 := newCmem(t, 16)
	mods1 := newCmem(t, 16)
	mods2 := newCmem(t, 16)
	mod0 := newCmem(t, 128)
	pt1 := newCmem(t, 128)
	pt2 := newCmem(t, 16)
	mems = testMems{u1, ud1, u2, ud2, u3, ud3, it1, it2, hp1, hp2, itData1, itData2, mods1, mods2, mod0, pt1, pt2, mat7}

	cbLogs := func() []any {
		var logs []any
		for _, c := range ctest180Callback5Log() {
			logs = append(logs, mems.ref(uint32(c[0])), mems.ref(uint32(c[1])), mems.ref(uint32(c[2])), c[3], c[4])
		}
		return logs
	}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		snd.evs = snd.evs[:0]
		moveCalls = moveCalls[:0]
		stateCalls = stateCalls[:0]
		ctest180Callback5Poke(nil, 0)
		ctest180Callback5Log()
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 2048, 4096, 6144, r.Uint32()}[r.IntN(5)]))

		fval := float32(r.IntN(41)-20) * 0.25
		var ret any
		k := int(seed % 20)
		switch k {
		case 0:
			s.Players.ResetAll()
			n := r.IntN(3)
			units := []cmem{u1, u2}
			uds := []cmem{ud1, ud2}
			for i := 0; i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pi[2064] = uint8(i + 1)
				pi.set16(3680, []uint16{0, 0x100, uint16(r.Uint32())}[r.IntN(3)])
				u, ud := units[i], uds[i]
				u.set32(8, 4)
				ud.setPtr(276, pi)
				u.setPtr(748, ud)
				pi.setPtr(2056, u)
			}
			g3520.set32(0, 0)
			g3536.set32(0, 0)
			g3476.set32(0, uint32(r.IntN(5000)))
			g1392.set32(0, uint32(r.IntN(5000)))
			ctest_sub_40A970()
			ret = []any{g3520.u32(0), g3536.u32(0), nl.take(), snd.take(mems)}
		case 1:
			for c := 0; c < 8; c++ {
				off := 44 * c
				tileRowCells.set32(off+4, uint32(c+1))
				tileRowCells.set32(off+24, uint32(c+10))
				if r.IntN(2) == 0 {
					tileRowCells.set32(off+20, 0)
				} else {
					tileRowCells.setPtr(off+20, tileNode)
				}
				if r.IntN(2) == 0 {
					tileRowCells.set32(off+40, 0)
				} else {
					tileRowCells.setPtr(off+40, tileNode)
				}
			}
			for i := 0; i < 4; i++ {
				tileNode.set32(4*i, uint32(int32(r.IntN(61)-30)))
			}
			tileNode.set32(16, 0)
			coords := []float32{-20, 40, 100, 110, 130, 140, 6000}
			pt1.set32(0, math.Float32bits(coords[r.IntN(len(coords))]))
			pt1.set32(4, math.Float32bits(coords[r.IntN(len(coords))]))
			ret = ctest_nox_xxx_tileNFromPoint_411160((*float2)(pt1.ptr(0)))
		case 2:
			for c := 0; c < 8; c++ {
				off := 44 * c
				tile := uint32(r.IntN(8))
				tileRowCells.set32(off+4, tile)
				tileRowCells.set32(off+24, tile)
				tileRowCells.set32(off+20, 0)
				tileRowCells.set32(off+40, 0)
			}
			if r.IntN(2) == 0 {
				tileTeleportCache.set32(4, 0xFFFFFFFF)
			} else {
				for i := 0; i < 5; i++ {
					tileTeleportCache.set32(4*i, uint32(i+1))
				}
			}
			coords := []float32{-20, 100, 110, 130, 140}
			pt1.set32(0, math.Float32bits(coords[r.IntN(len(coords))]))
			pt1.set32(4, math.Float32bits(coords[r.IntN(len(coords))]))
			v := ctest_nox_xxx_mapTileAllowTeleport_411A90((*float2)(pt1.ptr(0)))
			ret = []any{v, tileTeleportCache.u32(0), tileTeleportCache.u32(4), tileTeleportCache.u32(8), tileTeleportCache.u32(12), tileTeleportCache.u32(16)}
		case 3:
			sinInit[0] = uint8(r.IntN(2))
			sinTab.set32(0, 0)
			cosAcosTab.set32(0, 0)
			v := ctest_nox_xxx_initSinCosTables_414C90()
			idx := 4 * (r.IntN(100))
			ret = []any{v, sinInit[0], sinTab.u32(idx), cosAcosTab.u32(idx), cosAcosTab.u32(16384 + idx)}
		case 4:
			it1.set16(4, []uint16{0, 10, 20}[r.IntN(3)])
			it1.setPtr(692, mods1)
			mod0.set32(80, math.Float32bits(fval))
			if r.IntN(2) == 0 {
				mods1.set32(0, 0)
			} else {
				mods1.setPtr(0, mod0)
			}
			ret = math.Float64bits(ctest_sub_415BD0((*server.Object)(intPtr(int32(it1.addr(0))))))
		case 5:
			it1.set16(4, []uint16{0, 10, 20}[r.IntN(3)])
			it1.set32(472, uint32(r.IntN(10)))
			it1.setPtr(692, mods1)
			mod0.set32(80, math.Float32bits(fval))
			mod0.set32(76, []uint32{0, fn370}[r.IntN(2)])
			if r.IntN(2) == 0 {
				mods1.set32(0, 0)
			} else {
				mods1.setPtr(0, mod0)
			}
			ret = math.Float64bits(ctest_nox_xxx_itemApplyDefendEffect_415C00(int32(it1.addr(0))))
		case 6:
			u1.set32(8, []uint32{4, 2, 0}[r.IntN(3)])
			u1[12] = []uint8{0, 0x10}[r.IntN(2)]
			u1.setPtr(748, ud1)
			ud1.set32(228, math.Float32bits(4.0))
			ud1.set32(2072, math.Float32bits(8.0))
			pi := cmemAt(s.Players.NewRaw(0).C(), 4800)
			pi[2064] = 1
			ud1.setPtr(276, pi)
			setupItem := func(it, hp, itData, mods cmem) {
				it.set16(4, []uint16{0, 10, 20}[r.IntN(3)])
				it.set32(8, []uint32{0, 0x2000000}[r.IntN(2)])
				it.set32(16, []uint32{0, 0x100}[r.IntN(2)])
				it.setPtr(692, mods)
				mods.set32(0, 0)
				mods.set32(4, 0)
				hp.set16(0, 50)
				itData.set32(0, math.Float32bits(0.5))
				it.setPtr(556, hp)
				it.setPtr(748, itData)
				it.set32(716, cb5)
			}
			setupItem(it1, hp1, itData1, mods1)
			setupItem(it2, hp2, itData2, mods2)
			it1.setPtr(496, it2)
			it2.set32(496, 0)
			if r.IntN(3) == 0 {
				u1.set32(504, 0)
			} else {
				u1.setPtr(504, it1)
			}
			ctest_nox_xxx_playerDamageItems_4E2180(int32(u1.addr(0)), int32(u2.addr(0)), int32(u3.addr(0)), int32(r.IntN(20)), int32(math.Float32bits(fval)))
			ret = []any{itData1.u32(0), itData2.u32(0), cbLogs()}
		case 7:
			f201108.set32(0, math.Float32bits(0.75))
			setupItem := func(it, mods cmem) {
				it.set16(4, []uint16{0, 10, 20}[r.IntN(3)])
				it.set32(8, []uint32{0, 0x2000000, 0x12000000}[r.IntN(3)])
				it.set32(12, []uint32{0, 0x2000000}[r.IntN(2)])
				it.set32(16, []uint32{0, 0x100}[r.IntN(2)])
				it[24] = []uint8{0, 0x10}[r.IntN(2)]
				it.setPtr(692, mods)
				mods.set32(0, 0)
				if r.IntN(3) == 0 {
					mods.setPtr(4, mat7)
				} else {
					mods.set32(4, 0)
				}
			}
			setupItem(it1, mods1)
			setupItem(it2, mods2)
			it1.setPtr(496, it2)
			it2.set32(496, 0)
			if r.IntN(3) == 0 {
				u1.set32(504, 0)
			} else {
				u1.setPtr(504, it1)
			}
			ret = math.Float64bits(ctest_sub_4E2220((*server.Object)(intPtr(int32(u1.addr(0))))))
		case 8:
			u1.set32(8, []uint32{2, 4}[r.IntN(2)])
			u1.setPtr(748, ud1)
			pi := cmemAt(s.Players.NewRaw(0).C(), 4800)
			pi[2064] = 1
			ud1.setPtr(276, pi)
			ud1.set32(544, 0)
			ud1.set32(552+20, 0)
			ud1[483] = 1
			setupItem := func(it, hp, itData, mods cmem) {
				it.set32(12, []uint32{0, 1, 3}[r.IntN(3)])
				it.set32(16, []uint32{0, 0x100, 0x120}[r.IntN(3)])
				it.set32(556, 0)
				it.setPtr(692, mods)
				it.setPtr(748, itData)
				it.set32(716, cb5)
			}
			setupItem(it1, hp1, itData1, mods1)
			setupItem(it2, hp2, itData2, mods2)
			it1.setPtr(496, it2)
			it2.set32(496, 0)
			if r.IntN(4) == 0 {
				u1.set32(504, 0)
			} else {
				u1.setPtr(504, it1)
			}
			a3 := int32(0)
			if r.IntN(2) == 0 {
				a3 = int32(u3.addr(0))
			}
			v := ctest_sub_4E2330(int32(u1.addr(0)), int32(u2.addr(0)), a3, 1, fval, int32(r.IntN(5)))
			ret = []any{v, ud1[483], append([]any(nil), stateCalls...)}
		case 9:
			nan := math.Float32frombits(0x7FC00000)
			coords := []float32{-10, -2, 0, 2, 10, nan}
			pt1.set32(0, math.Float32bits(coords[r.IntN(len(coords))]))
			pt1.set32(4, math.Float32bits(coords[r.IntN(len(coords))]))
			pt2.set32(0, math.Float32bits(coords[r.IntN(len(coords))]))
			pt2.set32(4, math.Float32bits(coords[r.IntN(len(coords))]))
			ret = ctest_sub_4E6CE0((*float2)(pt1.ptr(0)), (*float2)(pt2.ptr(0)))
		case 10:
			coords := []float32{-10, -2, 0, 2, 10}
			pt1.set32(0, math.Float32bits(coords[r.IntN(len(coords))]))
			pt1.set32(4, math.Float32bits(coords[r.IntN(len(coords))]))
			pt2.set32(0, math.Float32bits(coords[r.IntN(len(coords))]))
			pt2.set32(4, math.Float32bits(coords[r.IntN(len(coords))]))
			ret = ctest_nox_server_testTwoPointsAndDirection_4E6E50((*float2)(pt1.ptr(0)), int32(r.IntN(32)), (*float2)(pt2.ptr(0)))
		case 11:
			u1.set32(8, []uint32{0, 2, 4}[r.IntN(3)])
			u1[12] = []uint8{0, 8}[r.IntN(2)]
			u1.set32(16, []uint32{0, 2}[r.IntN(2)])
			u1.set32(340, []uint32{0, 1 << 14}[r.IntN(2)])
			pt1.set32(0, math.Float32bits(100))
			pt1.set32(4, math.Float32bits(200))
			ctest_nox_xxx_teleportToMB_4E7190(u1.ptr(0), pt1.ptr(0))
			ret = append([]any(nil), moveCalls...)
		case 12:
			u1.set32(8, []uint32{0, 0x80}[r.IntN(2)])
			u1.set32(36, 42)
			u1.setPtr(748, ud1)
			ud1[1] = 5
			ud1[2] = []uint8{0, 5}[r.IntN(2)]
			ud1.set32(16, uint32(r.IntN(2)))
			ud1.set32(20, uint32(r.IntN(2)))
			pt1.set32(0, uint32(r.IntN(2)))
			pt1.set32(4, uint32(r.IntN(2)))
			ctest_nox_xxx_fnFindCloseDoors_4E8340(u1.ptr(0), (*ntype.Point32)(intPtr(int32(pt1.addr(0)))))
			ret = []any{ud1[2], ud1[24], snd.take(mems)}
		case 13:
			u1.set32(80, 0)
			u1.set32(84, 0)
			pt1.set32(0, math.Float32bits(fval))
			pt1.set32(4, math.Float32bits(fval*2))
			a1 := int32(u1.addr(0))
			p2 := pt1.ptr(0)
			if r.IntN(4) == 0 {
				a1 = 0
			} else if r.IntN(3) == 0 {
				p2 = nil
			}
			ctest_sub_4E86E0((*server.Object)(intPtr(a1)), p2)
			ret = []any{u1.u32(80), u1.u32(84)}
		case 14:
			u1.set32(104, math.Float32bits([]float32{-1.0, 0.0, 1.0}[r.IntN(3)]))
			u1.setPtr(748, ud1)
			ud1.set32(0, uint32(r.IntN(25)+1))
			u1.set32(508, 0)
			u2.set32(716, cb5)
			a2 := int32(u2.addr(0))
			if r.IntN(3) == 0 {
				a2 = 0
			}
			ctest_nox_xxx_collideFist_4EADF0(int32(u1.addr(0)), a2)
			ret = cbLogs()
		case 15:
			s.Map.Init()
			s.Walls.Reset()
			u1.set32(8, 0)
			u1.set32(12, 0)
			u1.setPtr(748, ud1)
			u1.set32(508, 0)
			ud1.set32(12, 0)
			ud1[24] = 0
			u1.set32(56, math.Float32bits(500.0))
			u1.set32(60, math.Float32bits(500.0))
			u1.set32(80, 0)
			u1.set32(84, 0)
			u1.set32(544, math.Float32bits(10.0))
			if r.IntN(2) == 0 {
				o := (*server.Object)(u2.ptr(0))
				o.Field62 = [2]uint32{}
				o.Shape.Kind = server.ShapeKindCenter
				o.ObjClass = object.Class(math.Float32bits(2.0))
				o.ObjFlags = object.FlagActive
				o.PosVec = types.Ptf(530, 540)
				o.NewPos = o.PosVec
				u2.set32(340, 0)
				s.Map.AddObjectToIndex(o)
				o.ObjFlags = 0
			}
			v := ctest_sub_4EB250(int32(u1.addr(0)))
			ret = []any{mems.ref(uint32(v)), ud1[24], u1.u32(80), u1.u32(84)}
		case 16:
			s.Walls.Reset()
			g1567928.set32(0, 0)
			cmemmap(0x5D4594, 1567924, 4).setPtr(0, u2)
			cmemmap(0x5D4594, 1567836, 4).set32(0, math.Float32bits([]float32{10.0, 200000.0}[r.IntN(2)]))
			if r.IntN(2) == 0 {
				cmemmap(0x5D4594, 1567840, 4).set32(0, 0)
				cmemmap(0x5D4594, 1567932, 4).set32(0, 0)
				u1.set32(8, math.Float32bits(2.0))
				u1.set32(16, 0)
				u1.set32(340, 0)
			} else {
				cmemmap(0x5D4594, 1567840, 4).set32(0, []uint32{0, uint32(u1.addr(0))}[r.IntN(2)])
				cmemmap(0x5D4594, 1567932, 4).set32(0, []uint32{0, uint32(u1.addr(0))}[r.IntN(2)])
				u1.set32(8, []uint32{0, math.Float32bits(2.0), math.Float32bits(4.0)}[r.IntN(3)])
				u1.set32(16, []uint32{0, math.Float32bits(32.0), math.Float32bits(32768.0)}[r.IntN(3)])
				u1.set32(340, []uint32{0, 1}[r.IntN(2)])
			}
			posX := []float32{500.0, 520.0, 1000.0, 6000.0}[r.IntN(4)]
			u1.set32(56, math.Float32bits(posX))
			u1.set32(60, math.Float32bits(500.0))
			u2.set32(56, math.Float32bits(500.0))
			u2.set32(60, math.Float32bits(500.0))
			pt1.set32(0, math.Float32bits(500.0))
			pt1.set32(4, math.Float32bits(500.0))
			ctest_sub_4EB340(u1.ptr(0), (*types.Pointf)(intPtr(int32(pt1.addr(0)))))
			ret = []any{mems.ref(g1567928.u32(0)), cmemmap(0x5D4594, 1567836, 4).u32(0)}
		case 17:
			u1.setPtr(748, ud1)
			stg := uint32(r.IntN(4))
			questStage.set32(0, stg)
			ud1[83+stg] = uint8(r.IntN(5))
			ud1[87] = 99
			u1.set32(12, []uint32{0, 1, 2, 4, 8, 16}[r.IntN(6)])
			u1.set16(124, 77)
			u1.set16(126, 0)
			v := ctest_nox_xxx_unitInitGenerator_4F0590((*server.Object)(intPtr(int32(u1.addr(0)))))
			ret = []any{v, ud1[87], u1.u16(124), u1.u16(126)}
		case 18:
			for i := 0; i < 13; i++ {
				g2516376.set32(4*i, math.Float32bits(float32(i)*0.5))
			}
			cvar(ctestvar_dword_5d4594_2516380()).set32(0, uint32(r.IntN(5)))
			cvar(ctestvar_dword_5d4594_2516372()).set32(0, uint32(r.IntN(20)))
			v := ctest_nox_xxx_unkDoubleSmth_56FE30()
			ret = []any{math.Float64bits(v), cvar(ctestvar_dword_5d4594_2516380()).u32(0), g2516376.u32(28)}
		case 19:
			for i := 0; i < 13; i++ {
				g2516376.set32(4*i, math.Float32bits(float32(i+1)*0.25))
			}
			cvar(ctestvar_dword_5d4594_2516380()).set32(0, uint32(r.IntN(5)))
			cvar(ctestvar_dword_5d4594_2516372()).set32(0, uint32(r.IntN(5)))
			ctest_sub_56FF00(int32(r.IntN(2) * 10))
			ret = []any{cvar(ctestvar_dword_5d4594_2516380()).u32(0), cvar(ctestvar_dword_5d4594_2516372()).u32(0), g2516376.u32(28), g2516376.u32(36)}
		}
		res = append(res, k, ret)
	}
	require.Equal(t, "e8db17027df56c0eec4969c6d5e0267acb87b2c8", hashResults(res...))
}
