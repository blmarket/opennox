package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the effects of the attacks and the pre-damages of the items, the
// effects of the shots, and the reads of the items. The expected values are those of the original
// C code.

func TestAttackShootReadEffects(t *testing.T) {
	s := newTestServer(t)
	nl := newTestNetList(t, s)
	t.Cleanup(s.Players.ResetAll)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)
	// (The count of the definitions of the walls, not exported: of one, of no flags.)
	defs := reflect.ValueOf(&s.Walls).Elem().FieldByName("defsCnt")
	defsPtr := (*int)(unsafe.Pointer(defs.UnsafeAddr()))
	*defsPtr = 1
	t.Cleanup(func() { *defsPtr = 0 })
	var (
		calls []any
		mems  testMems
	)
	// (A Go function of the C code of 3 arguments, of a hook of the tests: it logs the first 3
	// arguments of the functions of the effects.)
	oldCast := Nox_xxx_castSpellByUser_4FDD20
	Nox_xxx_castSpellByUser_4FDD20 = func(a1 int, a2 *server.Object, a3 unsafe.Pointer) int {
		calls = append(calls, "cast", mems.ref(uint32(a1)), mems.ref(uint32(uintptr(unsafe.Pointer(a2)))), mems.ref(uint32(uintptr(a3))))
		return 0
	}
	t.Cleanup(func() {
		Nox_xxx_castSpellByUser_4FDD20 = oldCast
		testForces = nil
	})
	logFn := uint32(uintptr(ctestfn_nox_xxx_castSpellByUser_4FDD20()))
	mult := uint32(uintptr(ctestfn_nox_xxx_effectDamageMultiplier_4E04C0()))
	speed := uint32(uintptr(ctestfn_nox_xxx_effectProjectileSpeed_4E09B0()))
	recoil := uint32(uintptr(ctestfn_nox_xxx_recoilEffect_4E0640()))
	// The functions of the effects: of the logs of their first 3 arguments, the multipliers of the
	// damages (at their 5th one) and the speeds of the projectiles (at 544 of their 5th one), and the
	// recoils (of a force applied to their 4th one, from their 2nd one).
	fns := []uint32{0, logFn, mult, speed, recoil}
	floats := []float32{0, 0.5, 1, 2, -1.5, 3.25, 100}
	rf := func(r interface{ IntN(int) int }) uint32 { return math.Float32bits(floats[r.IntN(len(floats))]) }
	// newMod is a modifier (of the values at 44 and 56), of the functions at 40, 52 and 64.
	newMod := func(r interface{ IntN(int) int }, f40, f52, f64 uint32) cmem {
		m := newCmem(t, 144)
		m.set32(40, f40)
		m.set32(52, f52)
		m.set32(64, f64)
		m.set32(44, rf(r))
		m.set32(56, rf(r))
		mems = append(mems, m)
		return m
	}
	// forces are the forces applied (of their objects as refs).
	forces := func() []any {
		var res []any
		for i := 0; i+4 <= len(testForces); i += 4 {
			res = append(res, mems.ref(uint32(testForces[i].(uintptr))), testForces[i+1], testForces[i+2], testForces[i+3])
		}
		testForces = nil
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		calls, mems, testForces = nil, nil, nil
		var ret any
		switch r.IntN(4) {
		case 0, 1:
			attack := r.IntN(2) == 0
			// The item (of its 4 modifiers at its init data at 692, or none), of the functions of the
			// attacks at 40 or the pre-damages at 64.
			item, mods := newObject(t), newCmem(t, 16)
			item.set32(56, rf(r))
			item.set32(60, rf(r))
			item.setPtr(692, mods)
			mems = append(mems, item, mods)
			for k := 0; k < 4; k++ {
				if r.IntN(4) == 0 {
					continue
				}
				m := newMod(r, fns[r.IntN(len(fns))], fns[r.IntN(len(fns))], fns[r.IntN(len(fns))])
				mods.setPtr(4*k, m)
			}
			// The other objects (or values), and the damage (a float at 0, and a speed at 544).
			other := func() int32 {
				switch r.IntN(3) {
				case 0:
					return 0
				case 1:
					o := newObject(t)
					mems = append(mems, o)
					return o.addr(0)
				}
				return int32(r.Uint32() & 0xFFFF)
			}
			dmg := newCmem(t, 560)
			dmg.set32(0, rf(r))
			dmg.set32(544, rf(r))
			mems = append(mems, dmg)
			if attack {
				ret = ctest_nox_xxx_itemApplyAttackEffect_538840(item.addr(0), other(), dmg.addr(0))
			} else {
				ret = ctest_nox_xxx_itemApplyPreDamageEffect_4E13B0(other(), other(), item.addr(0), dmg.addr(0))
			}
			ret = []any{attack, ret, dmg.u32(0), dmg.u32(544)}
		case 2:
			// The weapon (of its 2 modifiers at 8 of its init data at 692, of the others before
			// them), of the recoils at 52, and the speeds of the projectiles at 40.
			weapon, wdata := newObject(t), newCmem(t, 16)
			weapon.setPtr(692, wdata)
			mems = append(mems, weapon, wdata)
			f52 := []uint32{0, recoil, recoil, speed, logFn, r.Uint32() & 0xFFFF}
			f40 := []uint32{0, speed, speed, recoil, mult, logFn, r.Uint32() & 0xFFFF}
			for k := 0; k < 4; k++ {
				if k >= 2 && r.IntN(4) == 0 {
					continue
				}
				m := newMod(r, f40[r.IntN(len(f40))], f52[r.IntN(len(f52))], fns[r.IntN(len(fns))])
				wdata.setPtr(4*k, m)
			}
			// The projectile (of its speed at 544, and the recoil at 12 of its init data at 692).
			proj, pdata := newObject(t), newCmem(t, 16)
			proj.set32(544, rf(r))
			proj.setPtr(692, pdata)
			for k := 0; k < 16; k += 4 {
				pdata.set32(k, r.Uint32()&0xFFFF)
			}
			mems = append(mems, proj, pdata)
			shooter := newObject(t)
			mems = append(mems, shooter)
			a1 := []int32{0, shooter.addr(0), int32(r.Uint32() & 0xFFFF)}[r.IntN(3)]
			v := ctest_nox_xxx_shootApplyEffects_539F40(a1, weapon.addr(0), proj.addr(0))
			ret = []any{v, proj.u32(544), mems.ref(pdata.u32(0)), mems.ref(pdata.u32(4)), mems.ref(pdata.u32(8)), mems.ref(pdata.u32(12))}
		default:
			// The players (of their units at 2056, of the class 4 and the players at 276 of their data,
			// and of the bits of the players of sub_419E60).
			s.Players.ResetAll()
			var units []cmem
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				u := newObject(t)
				u.set32(8, 4)
				ud := newCmem(t, 280)
				ud.setPtr(276, pl)
				u.setPtr(748, ud)
				pl.setPtr(2056, u)
				s.Players.SetXxx((*server.Object)(u.ptr(0)), int32(r.IntN(4)/3))
				units = append(units, u)
			}
			// The unit (of a player, or not), and the item (of its text and the frame at 256 of its use
			// data at 736), at positions in the map, or out of it. (Of no negative positions of the
			// item: the trace of the vision to them never ends, of the unit in the map.)
			var a1 cmem
			if r.IntN(4) != 0 {
				a1 = units[r.IntN(len(units))]
			} else {
				a1 = newObject(t)
				a1.set32(8, []uint32{0, 2, 1, 0x400}[r.IntN(4)])
			}
			item := newObject(t)
			item.set32(8, []uint32{0, 0x10, 0x400}[r.IntN(3)])
			pos := []float32{0, 11.5, 100.25, 2000, 5800, 6000, -30}
			for i, o := range []cmem{a1, item} {
				n := len(pos) - i
				o.set32(56, math.Float32bits(pos[r.IntN(n)]))
				o.set32(60, math.Float32bits(pos[r.IntN(n)]))
			}
			text := newCmem(t, 260)
			for i := 0; i < 256; i++ {
				text[i] = uint8('a' + r.IntN(26))
			}
			text[[]int{0, 1, 5, 47, 48, 49, 200}[r.IntN(7)]] = 0
			item.setPtr(736, text)
			frame := []uint32{0, 1, 90, 91, 1000, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)]
			fps := []uint32{0, 1, 30, 0x55555556, 0x80000000, r.Uint32()}[r.IntN(6)]
			s.SetFrame(frame)
			s.SetTickRate(fps)
			text.set32(256, []uint32{0, 0, frame, frame - 3*fps, frame - 3*fps - 1, frame - 3*fps + 1, 1, r.Uint32()}[r.IntN(8)])
			// The walls (on the cells of x+y = 90, between some of the positions, of the vision), or
			// none.
			s.Walls.Reset()
			if r.IntN(2) == 0 {
				for k := 0; k <= 90; k++ {
					nox_xxx_wallCreateAt_410250(k, 90-k)
				}
			}
			v := ctest_nox_xxx_useRead_53F7C0(a1.addr(0), item.addr(0))
			ret = []any{v, text.u32(256), nl.take()}
			for _, u := range units {
				s.Players.SetXxx((*server.Object)(u.ptr(0)), 0)
			}
		}
		res = append(res, ret, calls, forces())
	}
	require.Equal(t, "23ff1cca2b5c5e106c6905bfeea69e0daa12b49f", hashResults(res...))
}
