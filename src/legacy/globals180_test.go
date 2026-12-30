package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// testMapDamages are the damages of the map of the test servers (of their arguments), as their
// objects as addresses.
var testMapDamages []any

func (s *testServer) Nox_xxx_damageToMap_534BC0(gx, gy int, dmg int, dtyp object.DamageType, who *server.Object) int {
	testMapDamages = append(testMapDamages, gx, gy, dmg, int(dtyp), uintptr(unsafe.Pointer(who)))
	return 0
}

// Unit tests of C functions of the collides of the damages, the undead killers and the monster
// arrows, the sets on of the objects, and the lists of the objects of collides or updates of the
// objects of no class 1. The expected values are those of the original C code.

func TestCollidesDamagesSetOn(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	setTestTypes(t, s, "Spike", "PeriodicSpike", "Rock")
	types := []uint16{uint16(s.Types.IndByID("Spike")), uint16(s.Types.IndByID("PeriodicSpike")), uint16(s.Types.IndByID("Rock"))}
	// The flag of the paths of the AI (of their objects indexed), not exported.
	calc := reflect.ValueOf(&s.AI.Paths).Elem().FieldByName("calculated")
	calcPtr := (*bool)(unsafe.Pointer(calc.UnsafeAddr()))
	t.Cleanup(func() {
		*calcPtr = false
		testDeleted, testMapDamages = nil, nil
		ctest180Callback5Poke(nil, 0)
		ctest180Callback5Log()
	})
	// The list of the objects of collides or updates (of its first and last), and the position of
	// the map (at 2488612, of its flag at 2488620) of the damages of the arrows of no target.
	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	mapOn := cvar(ctestvar_dword_5d4594_2488620()).restored(t)
	mapPos := cmemmap(0x5D4594, 2488612, 8).restored(t)
	// The function of the damages (at 716 of the targets), of 5 ints.
	cb := uint32(uintptr(ctest180Callback5()))
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame([]uint32{0, 1, 2, 3, 0xFF, 0x100, 0x101, 0xFFFFFFFF, r.Uint32()}[r.IntN(9)])
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x800, 0x801, r.Uint32()}[r.IntN(4)]))
		testDeleted, testMapDamages = testDeleted[:0], nil
		snd.evs = snd.evs[:0]
		ctest180Callback5Poke(nil, 0)
		ctest180Callback5Log()
		var objs testMems
		// The chain of the owners (at 508, of their classes at 8: of players, or not) of the object
		// o, of up to 3 of them.
		owners := func(o cmem) {
			for i, n := 0, r.IntN(4); i < n; i++ {
				ow := newObject(t)
				ow.set32(8, []uint32{0, 2, 4, 6, r.Uint32()}[r.IntN(5)])
				o.setPtr(508, ow)
				objs = append(objs, ow)
				o = ow
			}
		}
		// The target (of the function of the damages at 716), or none (of 0 for a2).
		target := func() cmem {
			a2 := newObject(t)
			a2.set32(716, cb)
			objs = append(objs, a2)
			return a2
		}
		var ret any
		fn := r.IntN(5)
		switch fn {
		case 0:
			// The collider (of its data at 700: the damage (doubled, at 0) and its type at 4), and
			// the target (of its health data at 556, or none).
			a1, data := newObject(t), newCmem(t, 8)
			objs = append(objs, a1, data)
			owners(a1)
			data[0] = []uint8{0, 1, 1, 1, 2, 3, 4, 0x7F, 0x80, 0xFE, 0xFF, uint8(r.Uint32())}[r.IntN(12)]
			data.set32(4, []uint32{0, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(4)])
			a1.setPtr(700, data)
			var p2 int32
			if r.IntN(8) != 0 {
				a2 := target()
				if r.IntN(5) != 0 {
					hd := newCmem(t, 20)
					objs = append(objs, hd)
					a2.setPtr(556, hd)
				}
				p2 = a2.addr(0)
			}
			ctest_nox_xxx_collideDamage_4E9430(a1.addr(0), p2)
		case 1:
			// The killer (of its data at 700: of the object of the HP at 72 (of the signed compare)),
			// and the target (of its class 2 at 8 and subclass 0x40 at 12, of its HP at 0 of its
			// health data at 556, or none), or none (of the flag a3).
			a1, data, holder := newObject(t), newCmem(t, 4), newCmem(t, 80)
			objs = append(objs, a1, data, holder)
			owners(a1)
			a1.setPtr(700, data)
			data.setPtr(0, holder)
			hp := []uint32{0, 1, 2, 100, 0x7FFF, 0x8000, 0xFFFF, r.Uint32() & 0xFFFF}[r.IntN(8)]
			v8 := []uint32{0, 0, 1, hp - 1, hp, hp, hp + 1, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, 0x10000, 0xFFFF,
				r.Uint32() & 0xFFFF, r.Uint32()}[r.IntN(14)]
			holder.set32(72, v8)
			// (Of the damages changing the HP of the killer, or not: of its reads after them.)
			if r.IntN(3) == 0 {
				ctest180Callback5Poke(holder.ptr(72), int32([]uint32{1, 0xFFFFFFFF, 0x100, r.Uint32()}[r.IntN(4)]))
			}
			var p2 int32
			if r.IntN(6) != 0 {
				a2 := target()
				a2.set32(8, []uint32{2, 2, 2, 0, 1, 3, 4, 0x102, r.Uint32()}[r.IntN(9)])
				a2.set32(12, []uint32{0x40, 0x40, 0x40, 0, 0x41, 0xBF, 0x4000, r.Uint32()}[r.IntN(8)])
				if r.IntN(6) != 0 {
					hd := newCmem(t, 20)
					hd.set16(0, uint16(hp))
					hd.set16(2, uint16(r.Uint32()))
					objs = append(objs, hd)
					a2.setPtr(556, hd)
				}
				p2 = a2.addr(0)
			}
			a3 := int32([]uint32{0, 0, 1, 0x100, 0x80000000, r.Uint32()}[r.IntN(6)])
			ctest_nox_xxx_collideUndeadKiller_4EBD40(a1.addr(0), p2, a3)
			ret = []any{holder.u32(72), data.u32(0) == uint32(holder.addr(0))}
		case 2:
			// The arrow (of its data at 700: the damages of the quests (of the flag 2048) at 0, or else
			// at 4), and the target (of its flags at 16: dead of 0x8000), or none (of the position of
			// the map of the damages at 2488612, or none).
			a1, data := newObject(t), newCmem(t, 8)
			objs = append(objs, a1, data)
			owners(a1)
			data.set32(0, []uint32{0, 1, 10, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
			data.set32(4, []uint32{0, 2, 20, 0x80000000, r.Uint32()}[r.IntN(5)])
			a1.setPtr(700, data)
			mapOn.set32(0, []uint32{0, 0, 1, 0x100, r.Uint32()}[r.IntN(5)])
			mapPos.set32(0, []uint32{0, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(4)])
			mapPos.set32(4, []uint32{0, 2, 0x80000000, r.Uint32()}[r.IntN(4)])
			var p2 int32
			if r.IntN(3) != 0 {
				a2 := target()
				a2.set32(16, []uint32{0, 0, 0x8000, 0x7FFF, 0xFFFF7FFF, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
				p2 = a2.addr(0)
			}
			ctest_nox_xxx_collideMonsterArrow_4EB800(a1.addr(0), p2)
			var dmgs []any
			for i := 0; i+4 < len(testMapDamages); i += 5 {
				dmgs = append(dmgs, testMapDamages[i:i+4], exactRef(objs, uint32(testMapDamages[i+4].(uintptr))))
			}
			ret = dmgs
		default:
			*calcPtr = true
			// The object (of the server, of its type), of its class at 8 (of 1, of the sounds at
			// 0x4000, the marks at 0x10042000, and the lists at 0x2008, of the updates of all the
			// players at 0x20400004), its flags at 16 (on of 0x1000000, of 0x40, 4 and 8 of the
			// lists), its frames at 148, its sync at 152, its updates at 560, its functions of the
			// updates at 744 and of the collides at 696, and its flags of the list at 464 (of its
			// next at 460), and the list (of its first and last).
			o, prev := newObject(t), newObject(t)
			objs = append(objs, o, prev)
			setObjServer(t, o, s)
			o.set16(4, types[r.IntN(len(types))])
			o.set32(8, []uint32{0, 1, 0x4000, 0x4001, 0x2000, 0x40000, 0x10000000, 0x2008, 0x8, 0x400000,
				0x400004, 0x20000000, 0x10042001, r.Uint32()}[r.IntN(14)])
			o.set32(16, []uint32{0, 0x1000000, 0x40, 0x1000040, 0x4, 0x44, 0x1000004, 0x8, r.Uint32()}[r.IntN(9)])
			o.set32(148, r.Uint32())
			o.set32(152, r.Uint32()&^1)
			for k := 0; k < 32; k++ {
				o.set32(560+4*k, r.Uint32())
			}
			o.set32(744, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			o.set32(696, []uint32{0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(4)])
			o[464] = uint8(r.IntN(4))
			o.set32(460, r.Uint32()&0xFFFF)
			first.set32(0, 0)
			last.set32(0, 0)
			if r.IntN(2) == 0 {
				prev.set32(460, 0)
				first.setPtr(0, prev)
				last.setPtr(0, prev)
			}
			var v int8
			if fn == 3 {
				v = ctest_nox_xxx_objectSetOn_4E75B0((*nox_object_t)(o.ptr(0)))
			} else {
				v = ctest_sub_5117F0((*nox_object_t)(o.ptr(0)))
				// (The low byte of the object, of the class 1: of its address.)
				if o.u32(8)&1 != 0 {
					v -= int8(uint8(o.addr(0)))
				}
			}
			ret = []any{v, o.u32(16), o.u32(152), o[560:692].clone(), o[464], objs.ref(o.u32(460)), objs.ref(prev.u32(460)),
				objs.ref(first.u32(0)), objs.ref(last.u32(0)), *calcPtr}
		}
		var calls []any
		for _, c := range ctest180Callback5Log() {
			calls = append(calls, exactRef(objs, uint32(c[0])), exactRef(objs, uint32(c[1])), exactRef(objs, uint32(c[2])), c[3], c[4])
		}
		var dels []any
		for _, p := range testDeleted {
			dels = append(dels, exactRef(objs, uint32(p)))
		}
		res = append(res, fn, ret, calls, dels, snd.take(objs))
	}
	require.Equal(t, "5d9c2a8593657c1eeb40895e97d5eec0536a9424", hashResults(res...))
}
