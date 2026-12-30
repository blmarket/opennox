package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the choices of the spells the monsters cast: of the offensive
// ones, the buffs of themselves, the ones of the escapes, and the summons. The expected values are
// those of the original C code.

func TestMonsterCastChoices(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() {
		s.Spells.Dur.List = nil
		s.AI.StackChanged = false
	})
	// The spells 1 to 140 (of their flags set by the seeds): the C code looks at the spells 1 to
	// 136, of the words of their bits at 1492 of the data of the monsters.
	var ids []spell.ID
	for i := spell.ID(1); i <= 140; i++ {
		ids = append(ids, i)
	}
	defs := setTestSpells(t, s, ids...)
	var (
		calls []any
		mems  testMems
		limit func() bool
	)
	// ref is v as a ref of the start of one of the mems, or v: the words of the data are of random
	// values too, of no refs of the other addresses into the mems.
	ref := func(v uint32) uint32 {
		for i, m := range mems {
			if v == uint32(m.addr(0)) {
				return 0xA0000000 | uint32(i)<<16
			}
		}
		return v
	}
	// (A Go function of the C code, of a hook of the tests: it logs its arguments.)
	oldLimit := Nox_xxx_checkSummonedCreaturesLimit_500D70
	Nox_xxx_checkSummonedCreaturesLimit_500D70 = func(u *server.Object, ind int) bool {
		ok := limit()
		calls = append(calls, "limit", ref(uint32(uintptr(unsafe.Pointer(u)))), ind, ok)
		return ok
	}
	t.Cleanup(func() { Nox_xxx_checkSummonedCreaturesLimit_500D70 = oldLimit })
	floats := []float32{0, 1, -2.5, 30, 100.25, 1e6}
	// Actions of the stacks of the monsters (of the casts at 18 to 20, the flees at 24, the dead
	// at 31, and the conditions at 40 to 71).
	acts := []uint32{0, 1, 5, 17, 18, 19, 20, 21, 24, 31, 40, 61}
	// Pools of spells: of the enchantments (of the buffs of the units), and of the bounds of the
	// summons (75 to 114).
	enchants := make(map[int]bool)
	for e := 0; e < 32; e++ {
		enchants[int(server.EnchantID(e).Spell())] = true
	}
	bounds := map[int]bool{1: true, 73: true, 74: true, 75: true, 76: true, 113: true, 114: true, 115: true, 136: true, 137: true}
	pools := []map[int]bool{enchants, bounds}
	var res []any
	for seed := uint64(0); seed < 8000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.AI.StackChanged = false
		calls = nil
		frame := []uint32{0, 1, 2, 100, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(8)]
		s.SetFrame(frame)
		s.SetTickRate([]uint32{0, 1, 30, uint32(r.IntN(100))}[r.IntN(4)])
		s.Rand.Logic.Reset(r.IntN(1 << 16))
		// The monster (of the class 2, of its flags at 16 of the bit 0x1000000, its buffs at 340,
		// and its position at 56), of its data (of the bit 0x20 of the casts at 1440, and its def
		// at 484, of the range of its missiles at 212), and a target.
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		obj.set32(8, 2)
		obj.set32(16, []uint32{0, 0x1000000, 0x1000000, 0x1000000, 0xFEFFFFFF, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
		obj.set32(340, []uint32{0, 0, 0xFFFFFFFF, 1 << r.IntN(32), r.Uint32(), r.Uint32() & r.Uint32()}[r.IntN(6)])
		tgt := newObject(t)
		tgt.set32(8, []uint32{0, 2, 4}[r.IntN(3)])
		for _, o := range []cmem{obj, tgt} {
			o.set32(56, math.Float32bits(floats[r.IntN(len(floats))]))
			o.set32(60, math.Float32bits(floats[r.IntN(len(floats))]))
		}
		ud.set32(1440, []uint32{0, 0x20, 0x20, 0x20, 0xFFFFFFDF, 0xFFFFFFFF, r.Uint32()}[r.IntN(7)])
		def := newCmem(t, 256)
		def.set32(212, math.Float32bits(floats[r.IntN(len(floats))]))
		ud.setPtr(484, def)
		mems = testMems{obj, ud, tgt, def}
		// The times of the casts (at 1460, 1468, 1476 and 1484, of the frame or about it), and the
		// bounds of their random delays (at 1456 to 1482, of 16 bits).
		for _, off := range []int{1460, 1468, 1476, 1484} {
			ud.set32(off, []uint32{0, frame, frame, frame + 1, frame - 1, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, r.Uint32()}[r.IntN(9)])
			for k := -4; k < 0; k += 2 {
				ud.set16(off+k, []uint16{0, 1, 2, 10, 30, 0x7FFF, 0x8000, 0xFFFF, uint16(r.Uint32())}[r.IntN(9)])
			}
		}
		// The stack of the actions (of its top at 544, of -23 to 23, and of its entries of 24
		// bytes at 552, of no fifth fields: no cancels of the actions).
		top := []int{-23, -5, -1, 0, 0, 1, 2, 3, 10, 22, 23, r.IntN(47) - 23}[r.IntN(12)]
		ud.set8(544, uint8(int8(top)))
		for k := 0; k < 24; k++ {
			e := 552 + 24*k
			ud.set32(e, acts[r.IntN(len(acts))])
			for i := 4; i < 20; i += 4 {
				ud.set32(e+i, r.Uint32()&0xFFFF)
			}
		}
		if top < 0 {
			ud.set32(552+24*top, acts[r.IntN(len(acts))])
		}
		// The spells (of the flag 16, of the summons 75 to 114 only in some seeds), and their bits
		// (0x10000000 of the buffs, 0x20000000 of the offensive ones, 0x40000000 of the summons,
		// and 0x80000000 of the escapes) at 1492, of the spells 1 to 140.
		p16 := []int{0, 1, 3, 10, 30, 70, 100}[r.IntN(7)]
		pBit := []int{0, 1, 3, 10, 30, 70, 100}[r.IntN(7)]
		summons := r.IntN(4) == 0
		// (From the seed 4000: of the flag 16 of the spells of a pool only.)
		var pool map[int]bool
		if seed >= 4000 {
			pool = pools[r.IntN(len(pools))]
		}
		for i := 1; i <= 140; i++ {
			f := []uint32{0, 0, 2, 4, 6, 0x1000000, r.Uint32() &^ 16}[r.IntN(7)]
			if r.IntN(100) < p16 && (!summons || i >= 75 && i <= 114) && (pool == nil || pool[i]) {
				f |= 16
			}
			defs[spell.ID(i)].Def.Flags = things.SpellFlags(f)
			w := r.Uint32() & []uint32{0, 0x0FFFFFFF}[r.IntN(2)]
			for _, b := range []uint32{0x10000000, 0x20000000, 0x40000000, 0x80000000} {
				if r.IntN(100) < pBit {
					w |= b
				}
			}
			ud.set32(1492+4*(i-1), w)
		}
		s.Spells.AllowAll = r.IntN(4) == 0
		// The duration spells (of 120 bytes, of their nexts at 116), of their spells at 4 (of the
		// summons 75 to 114) and casters at 16.
		var list []cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			d := newCmem(t, 120)
			d.set32(4, []uint32{1, 74, 75, 90, 114, 115, uint32(1 + r.IntN(140))}[r.IntN(7)])
			d.setPtr(16, []cmem{obj, obj, tgt, nil}[r.IntN(4)])
			if len(list) > 0 {
				list[len(list)-1].setPtr(116, d)
			}
			list = append(list, d)
		}
		s.Spells.Dur.List = nil
		if len(list) > 0 {
			s.Spells.Dur.List = (*server.DurSpell)(list[0].ptr(0))
		}
		// The limits of the summons: none, all, or random ones.
		lm := r.IntN(3)
		limit = func() bool { return lm == 1 || lm == 2 && r.IntN(3) == 0 }
		a2 := []cmem{obj, tgt, tgt}[r.IntN(3)]
		var ret int32
		fn := r.IntN(4)
		switch fn {
		case 0:
			ret = ctest_nox_xxx_monsterCastOffensive_540F20(obj.addr(0), (*nox_object_t)(intPtr(a2.addr(0))))
		case 1:
			ret = ctest_nox_xxx_monsterBuffSelf_540B90(obj.addr(0))
		case 2:
			ret = ctest_nox_xxx_mobCastRelated_541050(obj.addr(0))
		case 3:
			ret = ctest_nox_xxx_mobCastRelated2_540D90(obj.addr(0), (*nox_object_t)(intPtr(a2.addr(0))))
		}
		// (The data, of the pushes of the actions of the casts, of the target at their arguments.)
		// Only normalize pointers before the random spell-flags table at offset 1492, so random
		// 32-bit flag words cannot collide with 32-bit Go heap addresses in mems.
		var words []uint32
		for off := 0; off+4 <= len(ud); off += 4 {
			w := ud.u32(off)
			if off < 1492 {
				w = ref(w)
			}
			words = append(words, w)
		}
		res = append(res, fn, ret, s.Rand.Logic.Index(), s.AI.StackChanged, calls, words)
	}
	require.Equal(t, "96fd644c5548386e6bb186d1d3b77411e9a27b6a", hashResults(res...))
}
