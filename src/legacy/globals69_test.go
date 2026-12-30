package legacy

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that find the names of actions and the kinds of spells (in tables),
// link the effects of drawables, average the pings of players, find the types of traps and of
// pairs of types, remove the members of teams, and copy names (of the client). The expected
// values are those of the original C code.

func TestActionsLinksPingsNames(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	pings := map[int]int{}
	oldPing := Sub_554240
	Sub_554240 = func(a1 ntype.PlayerInd) int { return pings[int(a1)] }
	t.Cleanup(func() { Sub_554240 = oldPing })
	// Tables (of the names of 39 actions, the actions at 262056, the spells at 207108, the pairs
	// of types at 249896, and the names and values at 171856): not loaded for the tests.
	actions := cmemmap(0x587000, 261768, 4*39).restored(t)
	acts := cmemmap(0x587000, 262056, 16+4).restored(t)
	spells := cmemmap(0x587000, 207108, 12*8).restored(t)
	pairs := cmemmap(0x587000, 249896, 16*6).restored(t)
	values := cmemmap(0x587000, 171856, 8*5).restored(t)
	vals := []cmem{
		cmemmap(0x5D4594, 1203872, 4).restored(t), cmemmap(0x5D4594, 2386972, 16).restored(t),
		cmemmap(0x5D4594, 2388664, 4).restored(t), cmemmap(0x5D4594, 1308184, 220).restored(t),
		// (And the byte before the flag at 2388664.)
		cmemmap(0x5D4594, 2388663, 1).restored(t),
	}
	head := vals[0]
	// (Of names of 35 characters at most, for the names of 40 bytes, and of 128 and 129.)
	words := []string{"", "a", "Wolf", "wolf", "Spike", "PressurePlate", "a name of 35 characters, ..........", strings.Repeat("n", 128), strings.Repeat("n", 129)}
	var strs testMems
	for _, w := range words {
		strs = append(strs, newCstr(t, w))
	}
	types := []string{"TeleportPentagram", "PressurePlate", "Spike", "PeriodicSpike"}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// (Types of the traps, of some only.)
		names := []string{"Wolf"}
		for _, n := range types {
			if r.IntN(5) != 0 {
				names = append(names, n)
			}
		}
		setTestTypes(t, s, names...)
		for _, m := range append([]cmem{acts, spells, pairs, values}, vals...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < 39; i++ {
			actions.setPtr(4*i, strs[r.IntN(len(strs))])
		}
		for i := 0; i < 5; i++ {
			acts.set32(4*i, uint32([]int{0, 1, 37, 38, 39, 40, r.IntN(45)}[r.IntN(7)]))
		}
		// (Spells of ids, and flags or not, ending in none.)
		n := r.IntN(8)
		for i := 0; i < n; i++ {
			spells.set32(12*i, uint32(1+r.IntN(130)))
			spells.set32(12*i+4, []uint32{0, 1, 0x1000000, r.Uint32()}[r.IntN(4)])
			spells.set32(12*i+8, []uint32{0, r.Uint32()}[r.IntN(2)])
		}
		spells.set32(12*n, 0)
		// (Pairs of names of types, ending in none at 8.)
		n = r.IntN(6)
		for i := 0; i < n; i++ {
			pairs.setPtr(16*i, strs[r.IntN(len(strs))])
			pairs.setPtr(16*i+8, strs[r.IntN(len(strs))])
		}
		pairs.set32(16*n+8, 0)
		// (Of small types of the pairs, of all the entries, of high bytes or not.)
		for i := 0; i < 6; i++ {
			pairs.set32(16*i+4, uint32(r.IntN(4))|[]uint32{0, 0, 0x1000000}[r.IntN(3)])
			pairs.set32(16*i+12, uint32(r.IntN(4)))
		}
		// (Names and values, ending in none.)
		n = r.IntN(5)
		for i := 0; i < n; i++ {
			values.setPtr(8*i, strs[r.IntN(len(strs))])
		}
		values.set32(8*n, 0)
		vals[2].set32(0, []uint32{0, 1}[r.IntN(2)])
		var ret any
		switch r.IntN(10) {
		case 0:
			ret = strs.ref(uint32(uintptr(ctest_sub_5345B0(int32([]int{0, 1, 37, 38, 39, 40, r.IntN(45), int(r.Uint32())}[r.IntN(8)])))))
		case 1:
			a1 := int32([]int{45, 46, 47, 48, 49, 50, 74, 75, 114, 115, 121, 122, 123, 124, 125, 126, 1 + r.IntN(130)}[r.IntN(17)])
			// (Or of the spells of the table.)
			if r.IntN(2) == 0 {
				a1 = int32(spells.u32(12 * r.IntN(8)))
			}
			ret = ctest_nox_xxx_spell_4F2E70(a1)
		case 2:
			// Effects (of 80 bytes) linked to drawables (at 456), and to the list at 1203872.
			var effs, drs testMems
			for i := 0; i < 3; i++ {
				effs = append(effs, newCmem(t, 80))
				dr := newCmem(t, ctestDrawableSize)
				drs = append(drs, dr)
			}
			head.set32(0, 0)
			for k := 0; k < 4; k++ {
				var a1, a2 unsafe.Pointer
				if r.IntN(8) != 0 {
					a1 = effs[r.IntN(len(effs))].ptr(0)
				}
				if r.IntN(8) != 0 {
					a2 = drs[r.IntN(len(drs))].ptr(0)
				}
				ctest_sub_495FC0(a1, (*nox_drawable)(a2))
			}
			all := append(append(testMems{}, effs...), drs...)
			var links []any
			for _, e := range effs {
				for i := 60; i < 80; i += 4 {
					links = append(links, exactRef(all, e.u32(i)))
				}
			}
			for _, d := range drs {
				links = append(links, exactRef(all, d.u32(456)))
			}
			ret = []any{links, exactRef(all, head.u32(0))}
			head.set32(0, 0)
		case 3, 4:
			// Players, of indices (or the observer) and pings.
			s.Players.ResetAll()
			clear(pings)
			for i, n := 0, r.IntN(5); i < n; i++ {
				pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
				ind := []int{i, i, 31}[r.IntN(3)]
				pi.set8(2064, uint8(ind))
				pings[ind] = []int{-1, 0, 1, 50, 300, int(r.Uint32())}[r.IntN(6)]
			}
			if r.IntN(2) == 0 {
				ret = ctest_sub_554300()
			} else {
				ret = ctest_sub_554290()
			}
		case 5:
			ret = ctest_sub_518770()
		case 6:
			// A team (of a list), of members (of indices of players), for the C code to free.
			parent := newCmem(t, 12)
			team := newOwned(52)
			for _, m := range []cmem{parent, team} {
				m.setPtr(0, m)
				m.setPtr(4, m)
				m.setPtr(8, m)
			}
			parent.setPtr(0, team)
			parent.setPtr(4, team)
			team.setPtr(0, parent)
			team.setPtr(4, parent)
			team.setPtr(8, parent)
			mh := cmemAt(team.ptr(40), 12)
			mh.setPtr(0, mh)
			mh.setPtr(4, mh)
			mh.setPtr(8, mh)
			var mems testMems
			for i, n := 0, r.IntN(3); i < n; i++ {
				m := newOwned(16)
				m.set32(12, uint32(r.IntN(4)))
				m.setPtr(0, mh)
				m.setPtr(4, mh)
				if len(mems) > 0 {
					last := mems[len(mems)-1]
					m.setPtr(4, last)
					last.setPtr(0, m)
				} else {
					mh.setPtr(0, m)
				}
				mh.setPtr(4, m)
				m.setPtr(8, mh)
				mems = append(mems, m)
			}
			ctest_sub_425B60((*nox_player_team_t)(team.ptr(0)), int32(r.IntN(4)))
			ret = []any{true}
			// (The team removed of its list, and freed, or not.)
			removed := parent.u32(0) == uint32(parent.addr(0))
			var left []any
			if !removed {
				all := append(testMems{mh}, mems...)
				for p, k := mh.u32(0), 0; p != uint32(mh.addr(0)) && k < 8; k++ {
					left = append(left, all.ref(p))
					p = cmemAt(unsafe.Pointer(uintptr(p)), 16).u32(0)
				}
				for _, m := range mems {
					for _, p := range left {
						if p == all.ref(uint32(m.addr(0))) {
							ctestFree(m.ptr(0))
						}
					}
				}
				ctestFree(team.ptr(0))
			}
			ret = append(ret.([]any), removed, left)
		case 7:
			var p unsafe.Pointer
			if r.IntN(8) != 0 {
				p = strs[r.IntN(len(strs)-2)].ptr(0)
			}
			f := []func(unsafe.Pointer) int32{ctest_sub_4A7BC0, ctest_sub_4A7C00}
			ret = f[r.IntN(2)](p)
		case 8:
			var p unsafe.Pointer
			if r.IntN(8) != 0 {
				p = strs[r.IntN(len(strs))].ptr(0)
			}
			if r.IntN(2) == 0 {
				ret = ctest_sub_4A7D00(p)
			} else {
				ret = ctest_sub_4A7B40(p)
			}
		default:
			if r.IntN(2) == 0 {
				ret = strs.ref(uint32(uintptr(ctest_sub_51A550())))
			} else {
				o := newObject(t)
				o.set16(4, uint16(r.IntN(len(names)+1)))
				if r.IntN(3) == 0 {
					o.set16(4, uint16(pairs.u32(4)))
				}
				// (Or of no pairs, of a first type of a high byte, and of the type of the second.)
				if r.IntN(3) == 0 {
					pairs.set32(8, 0)
					pairs.set32(4, pairs.u32(4)|0x1000000)
					pairs.setPtr(24, strs[1])
					pairs.set32(28, uint32(1+r.IntN(3)))
					o.set16(4, uint16(pairs.u32(20)))
				}
				var p int32
				if r.IntN(8) != 0 {
					p = o.addr(0)
				}
				ret = ctest_sub_51A500((*server.Object)(intPtr(p)))
			}
		}
		res = append(res, ret, vals[1].clone(), vals[2].clone(), vals[3].clone())
		for i := 0; i < 6; i++ {
			res = append(res, pairs.u32(16*i+4), pairs.u32(16*i+12))
		}
	}
	require.Equal(t, "21519a1e2e646d0a4851168573d82414e799572a", hashResults(res...))
}
