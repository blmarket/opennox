package legacy

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of monster movement, random walk, melee/area strike checks, cursor
// object scan, game ball death, generator and trap reachability queries, diagonal wall and box
// segment intersections, protection RNG, and inventory name sign initialization. The expected
// values are those of the original C code.

func TestMonsterWalkStrikesCursorSegmentsProtectSign(t *testing.T) {
	s := newTestServer(t)
	s.Map.Init()
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "GameBallStart", "GameBall")
	oldWalls := GetDoDamageWalls
	GetDoDamageWalls = func() bool { return false }
	t.Cleanup(func() {
		GetDoDamageWalls = oldWalls
		s.Map.Free()
		s.Objs.List = nil
		testDeleted, testDamages = nil, nil
	})

	trig := cmemmap(0x587000, 194136, 8*256).restored(t)
	for i := 0; i < 256; i++ {
		ang := float64(i) * 2 * math.Pi / 256
		trig.set32(8*i, math.Float32bits(float32(math.Cos(ang))))
		trig.set32(8*i+4, math.Float32bits(float32(math.Sin(ang))))
	}
	g287328 := cmemmap(0x587000, 287328, 4).restored(t)
	g287328.set32(0, math.Float32bits(5.0))

	g2491556 := cmemmap(0x5D4594, 2491556, 24).restored(t)
	g2491592 := cvar(ctestvar_dword_5d4594_2491592()).restored(t)
	g2491596 := cmemmap(0x5D4594, 2491596, 8).restored(t)
	g2491708 := cmemmap(0x5D4594, 2491708, 4).restored(t)
	g2491764 := cmemmap(0x5D4594, 2491764, 4).restored(t)

	g2516376 := cmemmap(0x5D4594, 2516376, 52).restored(t)
	g2516380 := cvar(ctestvar_dword_5d4594_2516380()).restored(t)
	g2516372 := cvar(ctestvar_dword_5d4594_2516372()).restored(t)

	g1049844 := cvar(ctestvar_dword_5d4594_1049844()).restored(t)
	g2576 := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	g1062588 := cmemmap(0x5D4594, 1062588, 1200).restored(t)

	rows := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	rowPtrs := newCmem(t, 4*16)
	rowCells := newCmem(t, 44*16)
	for i := 0; i < 16; i++ {
		rowPtrs.setPtr(4*i, rowCells)
	}
	rows.setPtr(0, rowPtrs)

	u1 := newObject(t)
	ud1 := newCmem(t, 1600)
	def1 := newCmem(t, 256)
	hp1 := newCmem(t, 16)
	pinfo1 := newCmem(t, 2400)
	u1.setPtr(748, ud1)
	u1.setPtr(556, hp1)
	ud1.setPtr(484, def1)
	ud1.setPtr(276, pinfo1)
	mems := testMems{u1, ud1, def1, hp1, pinfo1}

	f4a := newCmem(t, 16)
	pt1 := newCmem(t, 8)
	pt2 := newCmem(t, 8)
	pt3 := newCmem(t, 8)

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag(0))
		net.reset(t, r)
		nl.take()
		snd.evs = snd.evs[:0]
		testDeleted, testDamages = nil, nil
		var ret any
		k := r.IntN(25)
		switch k {
		case 0:
			ud1.set32(1304, math.Float32bits([]float32{0.0, 0.05, 0.079999998, 0.2}[r.IntN(4)]))
			ret = ctest_sub_534440((*server.Object)(intPtr(u1.addr(0))))
		case 1:
			def1.set32(112, math.Float32bits(float32(r.IntN(100))*1.5))
			ret = math.Float64bits(ctest_sub_534470((*server.Object)(intPtr(u1.addr(0)))))
		case 2:
			u1.set16(124, uint16(int16([]int{-50, 0, 50, 230, 300}[r.IntN(5)])))
			u1.set32(12, []uint32{0, 0x400}[r.IntN(2)])
			u1.set32(56, math.Float32bits(230.0))
			u1.set32(60, math.Float32bits(230.0))
			u1.set32(544, math.Float32bits(float32(r.IntN(10)+1)*1.25))
			ud1.set32(1440, []uint32{0, 0x4000}[r.IntN(2)])
			def1.set32(96, math.Float32bits(float32(r.IntN(5)+1)*0.5))
			def1.set32(100, 0)
			ud1.set8(481, 0)
			ud1.set8(482, 7)
			tileVal := []uint32{0, 6}[r.IntN(2)]
			for j := 0; j < 16; j++ {
				rowCells.set32(44*j+4, tileVal)
				rowCells.set32(44*j+24, tileVal)
			}
			v := ctest_nox_xxx_mobActionRandomWalk_545020(u1.addr(0))
			ret = []any{v, u1.u16(124), u1.u16(126), u1.u32(88), u1.u32(92)}
		case 3:
			u1.set16(124, uint16(int16([]int{-50, -25, 0, 50, 230, 250, 300}[r.IntN(7)])))
			u1.set32(12, []uint32{0, 0x400}[r.IntN(2)])
			u1.set32(56, math.Float32bits([]float32{0.0, 230.0}[r.IntN(2)]))
			u1.set32(60, math.Float32bits([]float32{0.0, 230.0}[r.IntN(2)]))
			tileVal := []uint32{0, 6}[r.IntN(2)]
			for j := 0; j < 16; j++ {
				rowCells.set32(44*j+4, tileVal)
				rowCells.set32(44*j+24, tileVal)
			}
			ret = ctest_sub_545090((*server.Object)(intPtr(u1.addr(0))))
		case 4:
			hp1.set16(0, uint16(r.IntN(100)))
			hp1.set16(4, []uint16{0, 10, 50, 100}[r.IntN(4)])
			ud1.set32(1344, math.Float32bits([]float32{0.0, 0.25, 0.5, 1.0, 1.5}[r.IntN(5)]))
			ret = ctest_nox_xxx_monsterCanResumeAttack_545520((*server.Object)(intPtr(u1.addr(0))))
		case 5:
			u1.set32(56, math.Float32bits(float32(r.IntN(100))))
			u1.set32(60, math.Float32bits(float32(r.IntN(100))))
			u1.set32(176, math.Float32bits(10.0))
			def1.set32(112, math.Float32bits(20.0))
			g2491556.set32(0, 99)
			v := ctest_nox_xxx_strikeOgre_549220(u1.ptr(0))
			ret = []any{v, g2491556.u32(0)}
		case 6:
			u1.set32(56, math.Float32bits(float32(r.IntN(100))))
			u1.set32(60, math.Float32bits(float32(r.IntN(100))))
			u1.set32(176, math.Float32bits(10.0))
			def1.set32(112, math.Float32bits(float32(r.IntN(50)+10)))
			a2 := int32(r.IntN(3))
			v := ctest_nox_xxx_monsterPickMeleeTarget_549440(u1.addr(0), a2)
			ret = []any{v, g2491556.u32(8), g2491556.u32(12), g2491556.u32(16)}
		case 7:
			u1.set32(56, math.Float32bits(float32(r.IntN(100))))
			u1.set32(60, math.Float32bits(float32(r.IntN(100))))
			u1.set32(176, math.Float32bits(12.0))
			def1.set32(112, math.Float32bits(24.0))
			g2491556.set32(4, 99)
			g2491556.set32(20, 99)
			v := ctest_nox_xxx_strikeStoneGolem_5497E0(u1.ptr(0))
			ret = []any{v, g2491556.u32(4), g2491556.u32(20), snd.take(mems)}
		case 8:
			u1.set32(56, math.Float32bits(float32(r.IntN(100))))
			u1.set32(60, math.Float32bits(float32(r.IntN(100))))
			u1.set32(176, math.Float32bits(14.0))
			def1.set32(112, math.Float32bits(28.0))
			g2491556.set32(20, 77)
			v := ctest_nox_xxx_sendEquakeAfterGolem_549800(u1.ptr(0))
			ret = []any{v, g2491556.u32(20), snd.take(mems)}
		case 9:
			u1.set32(56, math.Float32bits(float32(r.IntN(100))))
			u1.set32(60, math.Float32bits(float32(r.IntN(100))))
			u1.set32(176, math.Float32bits(16.0))
			def1.set32(112, math.Float32bits(32.0))
			g2491556.set32(4, 0)
			g2491556.set32(20, 88)
			v := ctest_nox_xxx_strikeMechGolem_549960(u1.ptr(0))
			ret = []any{v, g2491556.u32(4), g2491556.u32(20), snd.take(mems)}
		case 10:
			u1.set32(56, math.Float32bits(float32(r.IntN(200)+50)))
			u1.set32(60, math.Float32bits(float32(r.IntN(200)+50)))
			v := ctest_sub_549E00(u1.addr(0))
			ret = []any{v, net.sent(), nl.take(), snd.take(mems), len(testDeleted), len(testDamages)}
		case 11:
			u1.set32(56, math.Float32bits(float32(r.IntN(200)+10)))
			u1.set32(60, math.Float32bits(float32(r.IntN(200)+10)))
			v := ctest_sub_549E70((*server.Object)(intPtr(u1.addr(0))))
			ret = []any{v, net.sent(), nl.take()}
		case 12:
			u1.set32(56, math.Float32bits(float32(r.IntN(200)+20)))
			u1.set32(60, math.Float32bits(float32(r.IntN(200)+20)))
			v := ctest_sub_54A250((*server.Object)(intPtr(u1.addr(0))))
			ret = []any{v, net.sent(), nl.take()}
		case 13:
			pinfo1.set32(2284, uint32(r.IntN(500)))
			pinfo1.set32(2288, uint32(r.IntN(500)))
			g2491592.set32(0, 0)
			g2491596.set32(0, 55)
			g2491596.set32(4, 66)
			v := ctest_nox_xxx_findObjectAtCursor_54AF40((*nox_object_t)(u1.ptr(0)))
			ret = []any{v == nil, g2491592.u32(0) == uint32(u1.addr(0)), g2491596.u32(0), g2491596.u32(4)}
		case 14:
			ret = ctest_nox_xxx_dieGameBall_54E620(u1.addr(0))
		case 15:
			pt1.set32(0, math.Float32bits(float32(r.IntN(100))))
			pt1.set32(4, math.Float32bits(float32(r.IntN(100))))
			ret = ctest_sub_54E810(u1.addr(0), (*float2)(pt1.ptr(0)), pt2.addr(0))
		case 16:
			pt1.set32(0, math.Float32bits(float32(r.IntN(100))))
			pt1.set32(4, math.Float32bits(float32(r.IntN(100))))
			g2491708.set32(0, 44)
			v := ctest_sub_54EF00(pt1.ptr(0))
			ret = []any{v, g2491708.u32(0)}
		case 17:
			u1.set32(56, math.Float32bits(float32(r.IntN(400))))
			u1.set32(60, math.Float32bits(float32(r.IntN(400))))
			g2491764.set32(0, 33)
			v := ctest_sub_54FBF0(u1.addr(0))
			ret = []any{v, g2491764.u32(0)}
		case 18:
			pt1.set32(0, math.Float32bits(10.0))
			pt1.set32(4, math.Float32bits(20.0))
			d := []float32{-20.0, 10.0, 50.0}[r.IntN(3)]
			pt2.set32(0, math.Float32bits(10.0+d))
			pt2.set32(4, math.Float32bits(20.0+d))
			pt3.set32(0, 0)
			pt3.set32(4, 0)
			a4 := int32(r.IntN(2))
			a5 := int32(r.IntN(2))
			v := ctest_sub_550280((*float2)(intPtr(pt1.addr(0))), 0.0, 23.0, a4, a5, (*float2)(intPtr(pt2.addr(0))), (*float2)(intPtr(pt3.addr(0))))
			ret = []any{v, pt3.u32(0), pt3.u32(4)}
		case 19:
			pt1.set32(0, math.Float32bits(10.0))
			pt1.set32(4, math.Float32bits(20.0))
			d := []float32{-40.0, 10.0, 60.0}[r.IntN(3)]
			pt2.set32(0, math.Float32bits(33.0))
			pt2.set32(4, math.Float32bits(20.0+d))
			pt3.set32(0, 0)
			pt3.set32(4, 0)
			a4 := int32(r.IntN(2))
			a5 := int32(r.IntN(2))
			v := ctest_sub_5502F0((*float2)(pt1.ptr(0)), 0.0, 23.0, a4, a5, (*float2)(pt2.ptr(0)), (*float2)(pt3.ptr(0)))
			ret = []any{v, pt3.u32(0), pt3.u32(4)}
		case 20:
			// sub_551780: segment intersection with horizontal line y = a4
			var sub []any
			for i := 0; i < 4; i++ {
				y0 := []float32{10.0, 20.0}[r.IntN(2)]
				y1 := float32(10.0)
				x0 := []float32{-10.0, 5.0, 25.0}[r.IntN(3)]
				x1 := float32(5.0)
				f4a.set32(0, math.Float32bits(x0))
				f4a.set32(4, math.Float32bits(y0))
				f4a.set32(8, math.Float32bits(x1))
				f4a.set32(12, math.Float32bits(y1))
				a2 := float32(0.0)
				a3 := []float32{0.0, 10.0}[r.IntN(2)]
				a4 := []float32{5.0, 15.0, 25.0}[r.IntN(3)]
				a6 := int32(r.IntN(2))
				pt1.set32(0, 0)
				pt1.set32(4, 0)
				v := ctest_sub_551780((*float4)(f4a.ptr(0)), a2, a3, a4, (*float2)(pt1.ptr(0)), a6)
				sub = append(sub, v, pt1.u32(0), pt1.u32(4))
			}
			ret = sub
		case 21:
			// sub_551870: segment intersection with vertical line x = a2
			var sub []any
			for i := 0; i < 4; i++ {
				x0 := []float32{10.0, 20.0}[r.IntN(2)]
				x1 := float32(10.0)
				y0 := []float32{-10.0, 5.0, 25.0}[r.IntN(3)]
				y1 := float32(5.0)
				f4a.set32(0, math.Float32bits(x0))
				f4a.set32(4, math.Float32bits(y0))
				f4a.set32(8, math.Float32bits(x1))
				f4a.set32(12, math.Float32bits(y1))
				a2 := []float32{5.0, 15.0, 25.0}[r.IntN(3)]
				a3 := float32(0.0)
				a4 := []float32{0.0, 10.0}[r.IntN(2)]
				a6 := int32(r.IntN(2))
				pt1.set32(0, 0)
				pt1.set32(4, 0)
				v := ctest_sub_551870((*float4)(f4a.ptr(0)), a2, a3, a4, (*float2)(pt1.ptr(0)), a6)
				sub = append(sub, v, pt1.u32(0), pt1.u32(4))
			}
			ret = sub
		case 22:
			f4a.set32(0, math.Float32bits(10.0))
			f4a.set32(4, math.Float32bits(20.0))
			f4a.set32(8, math.Float32bits(30.0))
			f4a.set32(12, math.Float32bits(40.0))
			pt1.set32(0, math.Float32bits([]float32{5.0, 15.0, 35.0}[r.IntN(3)]))
			pt1.set32(4, math.Float32bits([]float32{15.0, 25.0, 45.0}[r.IntN(3)]))
			ret = ctest_sub_551A90((*float2)(pt1.ptr(0)), (*float4)(f4a.ptr(0)))
		case 23:
			for i := 0; i < 13; i++ {
				g2516376.set32(4*i, 0)
			}
			v := ctest_nox_xxx_protect_56F240()
			ret = []any{v, g2516376.u32(0), g2516380.u32(0), g2516372.u32(0)}
		case 24:
			setGameFlags(t, noxflags.GameFlag(4096))
			g2576.set32(0, 0)
			g1049844.set32(0, []uint32{5, 50}[r.IntN(2)])
			g1062588.set16(1063676-1062588, 'A')
			g1062588.set16(1063676-1062588+2, 0)
			v := ctest_nox_xxx_j_inventoryNameSignInit_467460()
			ret = []any{v, g1062588.u16(0)}
		}
		res = append(res, k, ret)
	}
	require.Equal(t, "95423ed8f85b8e159447f3a18219399000356af0", hashResults(res...))
}
