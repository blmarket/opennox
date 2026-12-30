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

// Unit tests of C functions of the conversions of floats and doubles to integers, of the difficulty
// and caps of the damage of players and of the health of the system, of the raising and mass of
// objects, of the durability of items, and of the reflections and bounds of collisions. The
// expected values are those of the original C code.

func TestFloatConversionsDifficultyCapsDurabilityReflect(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	t.Cleanup(s.Players.ResetAll)
	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd

	// The globals of the float conversions (at 527668..527680 and the pointer at 55744), of the
	// quest stage and difficulty caps (at 202024..202036 and 1563912..1563928), and of the
	// durability thresholds (at qword_581450_9544 and 9608).
	fbuf := cmemmap(0x5D4594, 527668, 16).restored(t)
	fptr := cmemmap(0x587000, 55744, 4).restored(t)
	diff := cmemmap(0x587000, 202024, 16).restored(t)
	dinit := cmemmap(0x5D4594, 1563912, 20).restored(t)
	q9544 := cvar(ctestvar_qword_581450_9544()).restored(t)
	q9608 := cmemmap(0x581450, 9608, 8).restored(t)

	u := newObject(t)
	setObjServer(t, u, s)
	hp := newCmem(t, 8)
	vec := newCmem(t, 64)

	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 2048, r.Uint32()}[r.IntN(3)]))

		// Set up fptr to point to fbuf+4 (0x5D4594+527672), and randomize fbuf.
		fptr.set32(0, uint32(fbuf.addr(4)))
		for off := 0; off < 16; off += 4 {
			fbuf.set32(off, r.Uint32())
		}
		fval := float32([]int{-10000, -255, -10, -1, 0, 1, 2, 15, 100, 1000, 32767, r.IntN(60000) - 30000}[r.IntN(12)]) +
			float32([]float32{0, 0.25, 0.5, 0.75, -0.25, -0.5}[r.IntN(6)])
		dval := float64(fval) + []float64{0, 0.125, -0.125, 100000, -100000}[r.IntN(5)]

		var ret any
		k := int(seed % 20)
		switch k {
		case 0:
			ret = math.Float64bits(ctest_sub_419A10(fval))
		case 1:
			ret = ctest_sub_419A30(fval)
		case 2:
			ret = ctest_nox_float2int(fval)
		case 3:
			ret = ctest_nox_float2int16(fval)
		case 4:
			ret = ctest_nox_float2int16_abs(fval)
		case 5:
			ret = math.Float32bits(ctest_nox_double2float(dval))
		case 6:
			ret = ctest_nox_double2int(dval)
		case 7:
			diff.set32(0, math.Float32bits(fval))
			ret = math.Float64bits(ctest_sub_4E3CA0())
		case 8:
			ret = ctest_sub_4E3CB0(fval)
		case 9:
			dinit.set32(0, math.Float32bits(float32(r.IntN(9)-4)*0.25))
			dinit.set32(16, []uint32{0, 1}[r.IntN(2)])
			gd.Global["playerdifficultydelta"] = balance.Float(float64(r.IntN(9)-4) * 0.25)
			diff.set32(4, uint32(r.IntN(10)))
			s.Players.ResetAll()
			for i, n := 0, r.IntN(4); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				pi.set32(4792, 1)
				pu := newObject(t)
				pu.set32(8, 4)
				ud := newCmem(t, 320)
				ud.setPtr(276, pi)
				pu.setPtr(748, ud)
				pi.setPtr(2056, pu)
			}
			ret = ctest_sub_4E3D50()
		case 10:
			gd.Global["playerdamagecap"] = balance.Float(float64(r.IntN(400)-100) * 0.5)
			ctest_sub_4E4080(fval)
		case 11:
			diff.set32(8, math.Float32bits(fval))
			ret = math.Float64bits(ctest_sub_4E40B0())
		case 12:
			gd.Global["systemhealthcap"] = balance.Float(float64(r.IntN(400)-100) * 0.5)
			ctest_sub_4E40C0(fval)
		case 13:
			diff.set32(12, math.Float32bits(fval))
			ret = math.Float64bits(ctest_sub_4E40F0())
		case 14:
			u.set16(4, 0)
			u.set32(8, []uint32{0, 4, 0x20400004, r.Uint32() &^ 0x20400004}[r.IntN(4)])
			u.set32(16, r.Uint32())
			u.set32(148, r.Uint32())
			u.set32(152, r.Uint32()&^1)
			z0 := []float32{0, fval, fval + 1}[r.IntN(3)]
			z1 := []float32{0, z0, fval}[r.IntN(3)]
			u.set32(104, math.Float32bits(z0))
			for i := 0; i < 32; i++ {
				u.set32(560+4*i, r.Uint32())
			}
			ctest_nox_xxx_unitRaise_4E46F0((*nox_object_t)(u.ptr(0)), z1)
			ret = []any{u.u32(104), u.u32(152), u[560:688].clone()}
		case 15:
			u.set32(120, math.Float32bits(fval))
			ret = math.Float64bits(ctest_nox_xxx_objectGetMass_4E4A70((*server.Object)(intPtr(u.addr(0)))))
		case 16:
			*(*float64)(q9544.ptr(0)) = []float64{0.5, 0.75}[r.IntN(2)]
			*(*float64)(q9608.ptr(0)) = []float64{0.25, 0.125}[r.IntN(2)]
			a2 := []uint16{0, 10, 100, 1000, uint16(r.IntN(500))}[r.IntN(5)]
			a1 := []uint16{0, a2, a2 / 2, a2 / 4, a2 / 8, uint16(r.IntN(500))}[r.IntN(6)]
			ret = ctest_sub_57B190(a1, a2)
		case 17:
			*(*float64)(q9544.ptr(0)) = 0.5
			*(*float64)(q9608.ptr(0)) = 0.25
			u.set32(12, r.Uint32())
			u.set16(20, uint16(r.Uint32()))
			hp.set16(0, uint16(r.IntN(200)))
			maxHP := []uint16{0, 100, 200}[r.IntN(3)]
			hp.set16(4, maxHP)
			if r.IntN(4) == 0 {
				u.set32(556, 0)
			} else {
				u.setPtr(556, hp)
			}
			a3 := []uint16{0, 10, 30, 60, 100, uint16(r.IntN(120))}[r.IntN(6)]
			a4 := []uint16{a3, 0, 10, 30, 60, 100, uint16(r.IntN(120))}[r.IntN(7)]
			v := ctest_nox_xxx_itemDestroyed_4E1650(int32(r.IntN(36)-2), u.ptr(0), a3, a4)
			ret = testMems{hp}.ref(uint32(v))
		case 18:
			for i := 0; i < 4; i++ {
				vec.set32(4*i, math.Float32bits(float32(r.IntN(41)-20)*0.5))
			}
			v := ctest_nox_xxx_collideReflect_57B810(vec.ptr(0), vec.addr(8))
			ret = []any{testMems{vec}.ref(uint32(v)), vec[:16].clone()}
		default:
			for i := 0; i < 16; i++ {
				vec.set32(4*i, math.Float32bits(float32(r.IntN(41)-20)*0.5))
			}
			ret = ctest_nox_xxx_map_57B850((*float2)(vec.ptr(0)), vec.ptr(8), (*float2)(vec.ptr(52)))
		}
		// Normalize fbuf[0] in case sub_419A30 wrote fbuf.addr(8) into it.
		fb0 := testMems{fbuf}.ref(fbuf.u32(0))
		res = append(res, k, ret, fb0, fbuf[4:].clone(), diff.clone(), dinit.u32(0), dinit.u32(16), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "039899197136c241330a1471a5dbda0faf3bd9d5", hashResults(res...))
}
