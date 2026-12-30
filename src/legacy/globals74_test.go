package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
)

// Unit tests of C functions that save and load the names of the client, find the teams (of
// colors, and of ids of players), find the guides and charmable creatures (in
// tables), and set the values of players (for 0x2000). The expected values are those of the
// original C code.

func TestNamesTeamsGuidesBooks(t *testing.T) {
	s := newTestServer(t)
	teams := make([]cmem, len(s.Teams.Arr))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
	}
	saved := make([][]byte, len(teams))
	for i, m := range teams {
		saved[i] = m.clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	// Tables (of the name at 60364, of the 41 guides at 70500, and the one past them): not loaded
	// for the tests.
	name := cmemmap(0x587000, 60364, 128).restored(t)
	guides := cmemmap(0x587000, 70500, 4*42).restored(t)
	vals := []cmem{
		// (Of the count at 588072, and 16 values and the one past them.)
		cmemmap(0x5D4594, 588072, 2).restored(t), cmemmap(0x5D4594, 534820, 4*17).restored(t),
		// (Of the creatures, of 40 of 28 bytes, and the entries before and past them.)
		cmemmap(0x5D4594, 740080, 28*42).restored(t),
		// (Of the players, of 32 bytes.)
		cmemmap(0x5D4594, 600128, 32*33).restored(t),
	}
	pteams := cmemmap(0x5D4594, 599460, 12).restored(t)
	words := []string{"", "a", "name", "Guide", "guide", "a name of 31 characters, ......"}
	var strs testMems
	for _, w := range words {
		strs = append(strs, newCstr(t, w))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x2000, 0x3000, r.Uint32()}[r.IntN(4)]))
		for _, m := range append([]cmem{name}, vals...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		w := words[r.IntN(len(words))]
		copy(name, w)
		name[len(w)] = 0
		for i := 0; i < 42; i++ {
			guides.setPtr(4*i, strs[r.IntN(len(strs))])
		}
		vals[0].set16(0, uint16([]int{0, 1, 5, 16}[r.IntN(4)]))
		for i := 0; i < 17; i++ {
			vals[1].set32(4*i, uint32(r.IntN(8)))
		}
		for i := 0; i < 42; i++ {
			vals[2].set32(28*i, []uint32{0, 0, 0, 1, 2, 3}[r.IntN(6)])
		}
		// Teams (of colors at 56, ids at 57), active or not.
		none := r.IntN(8) == 0
		for i, m := range teams {
			m[56] = uint8(r.IntN(4))
			m[57] = uint8(r.IntN(4))
			m[58] = uint8(i)
			m.set32(60, []uint32{0, 1, 1}[r.IntN(3)])
			m.set32(64, []uint32{0, 1}[r.IntN(2)])
			if none {
				m.set32(64, 0)
			}
		}
		var ret any
		switch r.IntN(10) {
		case 0, 1:
			// A name (at 4, and values at 104 to 106, 130, 132 and 136), saved or loaded.
			a1 := newCmem(t, 140)
			for i := range a1 {
				a1[i] = uint8(r.Uint32())
			}
			w := words[r.IntN(len(words))]
			copy(a1[4:], w)
			a1[4+len(w)] = 0
			if r.IntN(2) == 0 {
				ret = []any{ctest_sub_421160((*mapio.MapPolygon)(intPtr(a1.addr(0)))), a1.clone()}
			} else {
				ret = []any{ctest_sub_4211D0((*mapio.MapPolygon)(intPtr(a1.addr(0)))), a1.clone()}
			}
		case 2:
			ret = memOffOrNil(ctest_sub_418A80(int32(r.IntN(5))), teams)
		case 3, 4:
			v := newCmem(t, 4)
			v.set32(0, uint32(r.IntN(8)))
			ret = ctest_sub_421B40(v.ptr(0))
		case 5:
			// Teams of players (of the list at 599460, of ids at 32).
			pteams.setPtr(0, pteams)
			pteams.setPtr(4, pteams)
			pteams.setPtr(8, pteams)
			var ts testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				tm := newCmem(t, 52)
				tm.set32(32, uint32(r.IntN(5)))
				ts = append(ts, tm)
			}
			for i, tm := range ts {
				tm.setPtr(0, pteams)
				if i+1 < len(ts) {
					tm.setPtr(0, ts[i+1])
				}
				tm.setPtr(8, pteams)
			}
			if len(ts) > 0 {
				pteams.setPtr(0, ts[0])
			}
			id := int32(r.IntN(5))
			ret = []any{exactRef(ts, uint32(uintptr(ctest_sub_425A70(id)))), ctest_sub_425AA0(id)}
			copy(pteams, make([]byte, 12))
		case 6:
			p := strs[r.IntN(len(strs))].ptr(0)
			// (Or of a name of none of the guides, or of only the last ones, or the one past them.)
			if r.IntN(3) == 0 {
				u := newCstr(t, "Unknown")
				p = u.ptr(0)
				if r.IntN(2) == 0 {
					for i := 0; i < 42; i++ {
						guides.setPtr(4*i, strs[1])
					}
					guides.setPtr(4*(39+r.IntN(3)), u)
				}
			}
			ret = ctest_nox_xxx_guide_427010(p)
		case 7:
			// (Of no creatures, or only the last ones, or the one past them, or not.)
			a1 := int32(r.IntN(4))
			if r.IntN(3) == 0 {
				for i := 0; i < 41; i++ {
					vals[2].set32(28*i, 0)
				}
				if r.IntN(2) == 0 {
					a1 = 7
					vals[2].set32(28*(39+r.IntN(3)), 7)
				}
			}
			ret = []any{ctest_nox_xxx_creatureIsCharmableByTT_4272B0(a1), ctest_nox_xxx_bookGetFirstCreMB_427300()}
		case 8:
			ret = ctest_nox_xxx_bookGetNextCre_427320(int32([]int{-1, 0, 1, 20, 38, 39, 40, 41, r.IntN(41)}[r.IntN(9)]))
		default:
			// A player (of an index at 4648, or none).
			pi := newCmem(t, 4700)
			pi.set32(4648, uint32([]int{-1, -1, 0, 1, 31, r.IntN(32)}[r.IntN(6)]))
			if r.IntN(2) == 0 {
				ret = ctest_sub_425E90((*server.Player)(pi.ptr(0)), int8(r.Uint32()))
			} else {
				ret = ctest_sub_425ED0((*server.Player)(intPtr(pi.addr(0))), int8(r.Uint32()))
			}
		}
		res = append(res, ret, name.clone())
		for _, m := range vals {
			res = append(res, m.clone())
		}
		for _, m := range teams {
			res = append(res, append([]byte(nil), m[56:68]...))
		}
	}
	require.Equal(t, "c9de2056c1f001d93dbb6e35447c19bc77445d3d", hashResults(res...))
}

// memOffOrNil is the index of the team of the pointer p, or nil.
func memOffOrNil(p unsafe.Pointer, teams []cmem) any {
	if p == nil {
		return "nil"
	}
	for i, m := range teams {
		if m.ptr(0) == p {
			return i
		}
	}
	return "other"
}
