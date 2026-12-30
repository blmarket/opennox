package legacy

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the stacks of the actions of monsters (of their pops and pushes, by
// the Go code of the server). The expected values are those of the original C code.

// setObjServer sets the server of the object o (as its handle, after its C fields), as of the
// objects of the server: the Go code of the actions of monsters reads its frame.
func setObjServer(t testing.TB, o cmem, s *server.Server) {
	f, ok := reflect.TypeOf(server.Object{}).FieldByName("serverHandle")
	require.True(t, ok)
	require.LessOrEqual(t, int(f.Offset)+4, len(o))
	o.set32(int(f.Offset), uint32(reflect.ValueOf(s).Elem().FieldByName("handle").Uint()))
}

func TestMonsterActionsPushPop(t *testing.T) {
	s := newTestServer(t)
	// Actions (of the idle one, conditions at 40 to 71, the dying and dead ones at 30 and 31).
	acts := []uint32{0, 1, 5, 7, 10, 25, 29, 30, 31, 39, 40, 55, 71, 72}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		// A monster (of the class 2), or not; of flags at 16 (of the bit 0x8000 of the hunts).
		obj.set32(8, []uint32{2, 2, 2, 0, 4, r.Uint32()}[r.IntN(6)])
		obj.set32(16, []uint32{0, 0x8000, r.Uint32()}[r.IntN(3)])
		obj.set32(124, r.Uint32())
		obj.set32(528, r.Uint32())
		obj.set32(532, r.Uint32())
		// The stack of actions (of 24 items of 24 bytes at 552, its index at 544) and the fields of
		// their resets.
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				ud.set32(552+24*i+4*k, r.Uint32())
			}
			// (Not started, at 20: the Go code of the pops and pushes calls the ends and cancels of
			// the started ones, of the other code of the actions.)
			ud.set32(552+24*i+20, 0)
		}
		ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 21, 22, 23}[r.IntN(9)]))
		for _, off := range []int{8, 268, 296, 364, 480, 496, 528, 532, 548, 1304} {
			ud.set32(off, r.Uint32())
		}
		ud.set32(1440, []uint32{0, 0x200, r.Uint32()}[r.IntN(3)])
		// (Of the pops of the actions, at 483.)
		ud[483] = uint8([]int{0, 1, r.IntN(256)}[r.IntN(3)])
		pops := ud[483] != 0
		mems := testMems{ud}
		var ret any
		op := r.IntN(10)
		if op <= 4 {
			// (Of monsters only: the Go code of the pops panics on other objects, of none in the
			// game.)
			obj.set32(8, obj.u32(8)|2)
		}
		switch op {
		case 0, 1, 2, 3:
			// (The result is of the low byte of the object, but of the pops.)
			f := []func(int32) int8{ctest_nox_xxx_mobActionGetUp_534A90, ctest_nox_xxx_monsterShieldBlockStop_5320E0, ctest_sub_532110, ctest_sub_544D60}
			v := f[r.IntN(4)](obj.addr(0))
			if pops {
				ret = v
			} else {
				ret = v == int8(obj.addr(0))
			}
		case 4:
			ret = ctest_sub_5453E0(obj.addr(0))
		case 5:
			// (Of the action of the top, or not.)
			a2 := int32(acts[r.IntN(len(acts))])
			if i := int(int8(ud[544])); i >= 0 && r.IntN(2) == 0 {
				a2 = int32(ud.u32(552 + 24*i))
			}
			ret = mems.ref(uint32(uintptr(ctest_nox_xxx_monsterAction_50A360(obj.addr(0), a2))))
		case 6:
			ret = mems.ref(uint32(uintptr(ctest_nox_xxx_mobActionHunt_5449D0(obj.addr(0)))))
		case 7, 8:
			p := obj.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			if r.IntN(2) == 0 {
				ctest_nox_xxx_unitHunt_5157A0((*nox_object_t)(p))
			} else {
				ctest_nox_xxx_unitIdle_515820((*nox_object_t)(p))
			}
		default:
			ret = ctest_nox_xxx_monsterLookAtDamager_5466B0(obj.addr(0))
		}
		res = append(res, ret, obj[120:136].clone(), ud[:1450].clone())
	}
	require.Equal(t, "9f7c5a36c22ea7239f3c17112ee880bee3e755e0", hashResults(res...))
}
