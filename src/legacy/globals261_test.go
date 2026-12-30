package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the coordinates of the map generator, of the reports of experience,
// earthquakes and simple objects, of the engagement and disengagement of speed effects, of the
// multipliers, recoil and reflection of projectiles and weapons, of the durability damage of
// weapons and equipment, of the fractional decrements of health and mana, and of the distances,
// bounding boxes and bolt damages of objects. The expected values are those of the original C code.

func TestMapgenCoordsEffectsDamageWeaponsDistances(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	snd := traceSounds(t, s)
	t.Cleanup(func() {
		s.Players.ResetAll()
		testForces = nil
		ctest180Callback5Poke(nil, 0)
		ctest180Callback5Log()
	})
	setTestTypes(t, s, "ArcherBolt")
	boltID := uint32(s.Types.ByID("ArcherBolt").Ind())

	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd

	enchTab := cmemmap(0x587000, 200160, 20).restored(t)
	boltCache := cmemmap(0x5D4594, 1568264, 4).restored(t)
	q9544 := cvar(ctestvar_qword_581450_9544()).restored(t)
	q9608 := cmemmap(0x581450, 9608, 8).restored(t)
	*(*float64)(q9544.ptr(0)) = 0.5
	*(*float64)(q9608.ptr(0)) = 0.25

	cb5 := uint32(uintptr(ctest180Callback5()))
	fn370 := uint32(uintptr(ctestfn_sub_4E0370()))

	u1 := newObject(t)
	u2 := newObject(t)
	it := newObject(t)
	setObjServer(t, u1, s)
	setObjServer(t, u2, s)
	setObjServer(t, it, s)
	ud1 := newCmem(t, 320)
	ud2 := newCmem(t, 320)
	hp := newCmem(t, 8)
	mods := newCmem(t, 16)
	mod0 := newCmem(t, 128)
	pt1 := newCmem(t, 16)
	pt2 := newCmem(t, 16)
	mems := testMems{u1, u2, it, ud1, ud2, hp, mods, mod0, pt1, pt2}

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		snd.evs = snd.evs[:0]
		testForces = testForces[:0]
		ctest180Callback5Poke(nil, 0)
		ctest180Callback5Log()
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 2048, r.Uint32()}[r.IntN(3)]))

		fval := float32(r.IntN(41)-20) * 0.5
		var ret any
		k := int(seed % 20)
		switch k {
		case 0:
			x := float32([]int{-6000, -5000, 0, 5000, 6000}[r.IntN(5)])
			y := float32([]int{-6000, -5000, 0, 5000, 6000}[r.IntN(5)])
			pt1.set32(0, math.Float32bits(x))
			pt1.set32(4, math.Float32bits(y))
			pt2.set32(0, 0)
			pt2.set32(4, 0)
			p1, p2 := pt1.ptr(0), pt2.ptr(0)
			if r.IntN(6) == 0 {
				p1 = nil
			} else if r.IntN(5) == 0 {
				p2 = nil
			}
			v := ctest_nox_xxx_mapGenFixCoords_4D3D90((*float2)(p1), (*float2)(p2))
			ret = []any{v, pt2.u32(0), pt2.u32(4)}
		case 1:
			x := float32([]float32{10, 80.5, 100, 2956, 5853.5, 6000}[r.IntN(6)])
			y := float32([]float32{10, 80.5, 100, 2956, 5853.5, 6000}[r.IntN(6)])
			pt1.set32(0, math.Float32bits(x))
			pt1.set32(4, math.Float32bits(y))
			pt2.set32(0, 0)
			pt2.set32(4, 0)
			p1, p2 := pt1.ptr(0), pt2.ptr(0)
			if r.IntN(6) == 0 {
				p1 = nil
			} else if r.IntN(5) == 0 {
				p2 = nil
			}
			v := ctest_sub_4D3E30((*float2)(p1), (*float2)(p2))
			ret = []any{v, pt1.u32(0), pt1.u32(4), pt2.u32(0), pt2.u32(4)}
		case 2:
			s.Players.ResetAll()
			pi := cmemAt(s.Players.NewRaw(100).C(), 4800)
			pi.set8(2064, uint8(r.IntN(32)))
			ud1.setPtr(276, pi)
			u1.setPtr(748, ud1)
			u1.set32(8, []uint32{0, 4}[r.IntN(2)])
			u1.set32(28, math.Float32bits(float32(r.IntN(10000))))
			ctest_sub_4D81A0((*server.Object)(intPtr(u1.addr(0))))
		case 3:
			s.Players.ResetAll()
			pt1.set32(0, math.Float32bits(100))
			pt1.set32(4, math.Float32bits(200))
			for i, n := 0, r.IntN(4); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pi.set8(2064, uint8(i))
				d := float32([]int{0, 30, 100, 400}[r.IntN(4)])
				pi.set32(3632, math.Float32bits(100+d))
				pi.set32(3636, math.Float32bits(200))
				pu := newObject(t)
				pu.set32(8, 4)
				pud := newCmem(t, 320)
				pud.setPtr(276, pi)
				pu.setPtr(748, pud)
				pi.setPtr(2056, pu)
			}
			ctest_nox_xxx_earthquakeSend_4D9110(pt1.ptr(0), int32(r.IntN(100)))
		case 4:
			u1.set16(4, uint16(r.Uint32()))
			u1.set32(12, r.Uint32())
			u1.set16(20, uint16(r.Uint32()))
			u1.set32(56, math.Float32bits(float32(r.IntN(4000)-2000)))
			u1.set32(60, math.Float32bits(float32(r.IntN(4000)-2000)))
			ret = ctest_nox_xxx_netSendSimpleObject2_4DF360(int32(r.IntN(36)-2), (*nox_object_t)(u1.ptr(0)))
		case 5:
			s.Players.ResetAll()
			pi := cmemAt(s.Players.NewRaw(100).C(), 4800)
			pi.set8(2064, uint8(r.IntN(32)))
			ud1.setPtr(276, pi)
			u1.setPtr(748, ud1)
			u1.set32(8, []uint32{0, 4}[r.IntN(2)])
			u1.set32(12, r.Uint32())
			u1.set16(20, uint16(r.Uint32()))
			u1.set8(440, uint8(r.Uint32()))
			u1.set32(552, math.Float32bits(fval))
			mod0.set32(120, math.Float32bits(float32(r.IntN(21)-10)*0.5))
			a2 := u1.addr(0)
			if r.IntN(4) == 0 {
				a2 = 0
			}
			ctest_nox_xxx_effectSpeedEngage_4DFC30((*server.ModifierEff)(intPtr(mod0.addr(0))), a2)
			ret = []any{u1[440], u1.u32(552)}
		case 6:
			s.Players.ResetAll()
			pi := cmemAt(s.Players.NewRaw(100).C(), 4800)
			pi.set8(2064, uint8(r.IntN(32)))
			ud1.setPtr(276, pi)
			u1.setPtr(748, ud1)
			u1.set32(8, []uint32{0, 4}[r.IntN(2)])
			u1.set32(12, r.Uint32())
			u1.set16(20, uint16(r.Uint32()))
			u1.set8(440, 0xFF)
			u1.set32(552, math.Float32bits(fval))
			enchTab.set32(0, 0x12345678)
			enchTab.set8(4, 16)
			mod0.set32(112, []uint32{0, 0x12345678}[r.IntN(2)])
			mod0.set32(120, math.Float32bits(float32(r.IntN(21)-10)*0.5))
			mods.setPtr(0, mod0)
			it.set32(8, 0x1000)
			it.set32(16, 0x100)
			it.set32(496, 0)
			it.setPtr(692, mods)
			if r.IntN(2) == 0 {
				u1.set32(504, 0)
			} else {
				u1.setPtr(504, it)
			}
			a2 := u1.addr(0)
			if r.IntN(4) == 0 {
				a2 = 0
			}
			ctest_nox_xxx_effectSpeedDisengage_4DFCA0((*server.ModifierEff)(intPtr(mod0.addr(0))), a2)
			ret = []any{u1[440], u1.u32(552)}
		case 7:
			mod0.set32(80, math.Float32bits(float32(r.IntN(17)-8)*0.25))
			pt1.set32(0, math.Float32bits(fval))
			v := ctest_sub_4E0370((*server.ModifierEff)(intPtr(mod0.addr(0))), 0, 0, 0, 0, pt1.ptr(0))
			ret = []any{mems.ref(uint32(uintptr(v))), pt1.u32(0)}
		case 8:
			mod0.set32(80, math.Float32bits(float32(r.IntN(17)-8)*0.25))
			pt1.set32(0, math.Float32bits(fval))
			v := ctest_sub_4E0380((*server.ModifierEff)(intPtr(mod0.addr(0))), 0, 0, 0, 0, pt1.ptr(0))
			ret = []any{mems.ref(uint32(uintptr(v))), pt1.u32(0)}
		case 9:
			mod0.set32(44, math.Float32bits(float32(r.IntN(17)-8)*0.25))
			pt1.set32(0, math.Float32bits(fval))
			v := ctest_nox_xxx_effectDamageMultiplier_4E04C0((*server.ModifierEff)(intPtr(mod0.addr(0))), 0, 0, 0, pt1.ptr(0))
			ret = []any{mems.ref(uint32(uintptr(v))), pt1.u32(0)}
		case 10:
			mod0.set32(56, math.Float32bits(fval))
			u1.set32(56, math.Float32bits(float32(r.IntN(100))))
			u1.set32(60, math.Float32bits(float32(r.IntN(100))))
			a2 := u1.addr(0)
			a4 := u2.addr(0)
			if r.IntN(3) == 0 {
				a2 = 0
			} else if r.IntN(3) == 0 {
				a4 = 0
			}
			ctest_nox_xxx_recoilEffect_4E0640((*server.ModifierEff)(intPtr(mod0.addr(0))), (*server.Object)(intPtr(a2)), 0, (*nox_object_t)(intPtr(a4)))
		case 11:
			mod0.set32(44, math.Float32bits(float32(r.IntN(17)-8)*0.25))
			u1.set32(544, math.Float32bits(fval))
			v := ctest_nox_xxx_effectProjectileSpeed_4E09B0((*server.ModifierEff)(intPtr(mod0.addr(0))), 0, 0, 0, u1.addr(0))
			ret = []any{mems.ref(uint32(v)), u1.u32(544)}
		case 12:
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(200))
			u1.set32(56, math.Float32bits(100+float32([]int{0, 3, -3}[r.IntN(3)])))
			u1.set32(60, math.Float32bits(200+float32([]int{0, 4, -4}[r.IntN(3)])))
			u1.set32(72, r.Uint32())
			u1.set32(76, r.Uint32())
			u1.set32(80, math.Float32bits(0))
			u1.set32(84, math.Float32bits(0))
			u1.set16(124, uint16(r.IntN(300)))
			v := ctest_nox_xxx_projectileReflect_4E0A70(u1.addr(0), (*server.Object)(intPtr(u2.addr(0))))
			ret = []any{mems.ref(uint32(v)), u1[64:88].clone(), u1.u16(124)}
		case 13, 14:
			s.Players.ResetAll()
			pi := cmemAt(s.Players.NewRaw(100).C(), 4800)
			pi.set8(2064, uint8(r.IntN(32)))
			ud2.setPtr(276, pi)
			u2.setPtr(748, ud2)
			u2.set32(8, []uint32{0, 4}[r.IntN(2)])

			it.set32(8, []uint32{0, 0x1000000}[r.IntN(2)])
			it.set32(12, []uint32{0, 0x800000}[r.IntN(2)])
			it.set16(20, uint16(r.Uint32()))
			hp.set16(0, 100)
			hp.set16(4, 100)
			if r.IntN(4) == 0 {
				it.set32(556, 0)
			} else {
				it.setPtr(556, hp)
			}
			ud1.set32(0, math.Float32bits(float32(r.IntN(5))*0.25))
			it.setPtr(748, ud1)
			mod0.set32(80, math.Float32bits(0.5))
			if r.IntN(2) == 0 {
				mod0.set32(76, 0)
			} else {
				mod0.set32(76, fn370)
			}
			if r.IntN(2) == 0 {
				mods.set32(4, 0)
			} else {
				mods.setPtr(4, mod0)
			}
			it.setPtr(692, mods)
			it.set32(716, cb5)
			delta := int32([]int{0, -10, -60}[r.IntN(3)])
			ctest180Callback5Poke(hp.ptr(0), delta)
			a1 := it.addr(0)
			if r.IntN(5) == 0 {
				a1 = 0
			}
			a2 := u2.addr(0)
			if k == 13 && r.IntN(4) == 0 {
				a2 = 0
			}
			dmg := float32([]float32{0, 0.25, 2.5, 5.0}[r.IntN(4)])
			if k == 13 {
				ctest_nox_xxx_playerDamageWeapon_4E1560(a1, a2, 11, 22, dmg, 33)
			} else {
				ctest_nox_xxx_equipDamage_4E16D0(a1, a2, 11, 22, dmg, 33)
			}
			var logs []any
			for _, c := range ctest180Callback5Log() {
				logs = append(logs, mems.ref(uint32(c[0])), c[1], c[2], c[3], c[4])
			}
			ret = []any{ud1.u32(0), hp.u16(0), logs}
		case 15:
			u1.set32(8, []uint32{0, 2, 4}[r.IntN(3)])
			ud1.set32(4, math.Float32bits(float32(r.IntN(8))*0.25))
			ud1.set32(84, math.Float32bits(float32(r.IntN(8))*0.25))
			u1.setPtr(748, ud1)
			pt1.set32(0, 0xDEADBEEF)
			a1 := u1.addr(0)
			a2 := pt1.addr(0)
			if r.IntN(5) == 0 {
				a1 = 0
			} else if r.IntN(4) == 0 {
				a2 = 0
			}
			ctest_nox_xxx_playerDecrementHPMana_4E20F0((*server.Object)(intPtr(a1)), a2, fval)
			ret = []any{pt1.u32(0), ud1.u32(4), ud1.u32(84)}
		case 16:
			triples := [][2]float32{{0, 0}, {3, 4}, {6, 8}, {30, 40}, {60, 80}}
			tr := triples[r.IntN(len(triples))]
			u2.set32(56, math.Float32bits(100))
			u2.set32(60, math.Float32bits(200))
			u1.set32(56, math.Float32bits(100+tr[0]))
			u1.set32(60, math.Float32bits(200+tr[1]))
			for _, o := range []cmem{u1, u2} {
				o.set32(172, []uint32{0, 2, 3}[r.IntN(3)])
				o.set32(176, math.Float32bits(float32(r.IntN(20))))
				o.set32(184, math.Float32bits(float32(r.IntN(20))))
				o.set32(188, math.Float32bits(float32(r.IntN(20))))
			}
			ret = math.Float64bits(ctest_nox_xxx_calcDistance_4E6C00((*nox_object_t)(u1.ptr(0)), (*nox_object_t)(u2.ptr(0))))
		case 17:
			u1.set32(56, math.Float32bits(float32(r.IntN(200)-100)))
			u1.set32(60, math.Float32bits(float32(r.IntN(200)-100)))
			u1.set32(172, []uint32{0, 1, 2, 3}[r.IntN(4)])
			for off := 176; off <= 244; off += 4 {
				u1.set32(off, math.Float32bits(float32(r.IntN(100)-50)))
			}
			v := ctest_nox_xxx_objectUnkUpdateCoords_4E7290((*nox_object_t)(u1.ptr(0)))
			ret = []any{mems.ref(uint32(v)), u1[232:248].clone()}
		case 18:
			u1.set32(172, []uint32{0, 2, 3}[r.IntN(3)])
			u1.set32(176, math.Float32bits(float32(r.IntN(40))))
			u1.set32(184, math.Float32bits(float32(r.IntN(40))))
			u1.set32(188, math.Float32bits(float32(r.IntN(40))))
			ret = math.Float64bits(ctest_sub_4EE2A0((*server.Object)(intPtr(u1.addr(0)))))
		default:
			boltCache.set32(0, []uint32{0, boltID}[r.IntN(2)])
			gd.Global["boltsolodamagemin"] = balance.Float(float64(r.IntN(20)))
			mod0.set32(4, []uint32{0, boltID}[r.IntN(2)])
			mod0.set16(60, uint16(r.IntN(20)))
			mod0.set32(64, math.Float32bits(float32(r.IntN(9))*0.25))
			mod0.set16(72, uint16(r.IntN(30)))
			ret = []any{math.Float64bits(ctest_nox_xxx_calcBoltDamage_4EF1E0(int32(r.IntN(40)), (*server.Modifier)(intPtr(mod0.addr(0))))), boltCache.u32(0)}
		}
		var forces []any
		for i := 0; i < len(testForces); i += 4 {
			forces = append(forces, mems.ref(uint32(testForces[i].(uintptr))), testForces[i+1], testForces[i+2], testForces[i+3])
		}
		res = append(res, k, ret, forces, snd.take(mems), nl.take(), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "ca5fd869229206c1b62ec13c7ecd265a8831b096", hashResults(res...))
}
