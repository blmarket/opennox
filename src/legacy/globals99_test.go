package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that unfreeze units (players, of their reports and frozen slaves, and
// monsters, of their pops). The expected values are those of the original C code.

func TestUnitUnFreeze(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	// (The freeze of the players, of the spells of the server.)
	frozen := cmemmap(0x5D4594, 1567712, 4).restored(t)
	// (And the bytes around it.)
	around := cmemmap(0x5D4594, 1567708, 12).restored(t)
	acts := []uint32{0, 1, 7, 24, 25, 31, 40}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		low := func() uint32 { return r.Uint32() & 0xFFFFFF }
		resetTestServer(s)
		net.reset(t, r)
		for i := range around {
			around[i] = uint8(r.Uint32())
		}
		frozen.set32(0, []uint32{0, 1, 0x01000000, low()}[r.IntN(4)])
		// A monster (of its stack of actions, not started), or other unit.
		newUnit := func(class uint32) (cmem, cmem) {
			o, ud := newTestMonster(t)
			setObjServer(t, o, s)
			o.set32(8, class)
			o.set32(16, []uint32{0, 2, 2, 0x8002, 0x8000, low()}[r.IntN(6)])
			for i := 0; i < 24; i++ {
				ud.set32(552+24*i, acts[r.IntN(len(acts))])
				ud.set32(552+24*i+4, low())
				ud.set32(552+24*i+20, 0)
			}
			ud[544] = uint8(int8([]int{-1, 0, 1, 2, 22, 23}[r.IntN(6)]))
			ud[1440] = uint8([]int{0, 0x80, 0x80, r.IntN(256)}[r.IntN(4)])
			return o, ud
		}
		// The unit: a player (of its player at 276 of its data, of its index at 2064), or else.
		obj, ud := newUnit([]uint32{4, 4, 4, 2, 2, 0, 1, 0x400}[r.IntN(8)])
		if obj.u32(8) == 4 {
			pi := newCmem(t, 2068)
			pi[2064] = uint8(r.IntN(4))
			ud.setPtr(276, pi)
		}
		// Its slaves (at 516, of their nexts at 512), monsters or not.
		all := testMems{obj, ud}
		var prev cmem
		// (The last slave of the class 2, of its data.)
		var last, lastUD cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			sl, sud := newUnit([]uint32{2, 2, 0, 1, 4}[r.IntN(5)])
			if prev == nil {
				obj.setPtr(516, sl)
			} else {
				prev.setPtr(512, sl)
			}
			prev = sl
			if sl.u32(8)&2 != 0 {
				last, lastUD = sl, sud
			}
			all = append(all, sl, sud)
		}
		a2 := int32([]int{0, 0, 1}[r.IntN(3)])
		// (The result is of the low byte of the data of the last slave of the class 2, if not
		// unfrozen of its own, for the frozen players of slaves.)
		data := obj.u32(16)&2 != 0 && obj.u32(8) == 4 && (frozen.u32(0) == 0 || a2 != 0) &&
			last != nil && lastUD[1440]&0x80 == 0
		ret := ctest_nox_xxx_unitUnFreeze_4E7A60((*nox_object_t)(obj.ptr(0)), a2)
		if data {
			res = append(res, ret == int8(lastUD.addr(0)))
		} else {
			res = append(res, ret)
		}
		for _, m := range all {
			res = append(res, m.u32(16), m[544])
		}
		res = append(res, around.clone(), net.sent())
	}
	require.Equal(t, "7c6cb16f144c86c8ad8f9bc8d5268106b49084b0", hashResults(res...))
}
