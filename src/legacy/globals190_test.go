package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the objects of the script names, and the arguments of the actions
// of the monsters. The expected values are those of the original C code.

func TestScriptNamesActionArgs(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.WPs.List = nil
	})
	// The names of the objects, and the names to find.
	var strs testMems
	for _, n := range []string{"Wolf", "map:Wolf", "a:Wolf", "Wolf:", ":", "", "Pixie", "map:Pixie:Wolf", "x"} {
		strs = append(strs, newCstr(t, n))
	}
	// The table of the actions (of 16 bytes: the count of their arguments, and their kinds), of
	// the actions of the tests.
	const nacts = 8
	acts := cmemmap(0x587000, 255604, 16*(nacts+1)).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// Objects (of names at 0, script ids at 44 and flags at 16), of the lists of the server (of
		// the objects and the new ones), and their inventories (of the nexts at 496).
		obj := func() cmem {
			o := newObject(t)
			if r.IntN(5) != 0 {
				o.setPtr(0, strs[r.IntN(len(strs))])
			}
			o.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
			o.set32(44, uint32(r.IntN(6)))
			return o
		}
		lists := make([]testMems, 2)
		var all testMems
		for k := range lists {
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := obj()
				lists[k] = append(lists[k], o)
				all = append(all, o)
				var inv testMems
				for j, m := 0, r.IntN(3); j < m; j++ {
					it := obj()
					inv = append(inv, it)
					all = append(all, it)
				}
				for j := 0; j+1 < len(inv); j++ {
					inv[j].setPtr(496, inv[j+1])
				}
				if len(inv) > 0 {
					o.setPtr(504, inv[0])
				}
			}
		}
		heads := make([]*server.Object, 2)
		for k, l := range lists {
			h, _ := linkList(l, ctestObjectNext, -1)
			heads[k] = (*server.Object)(unsafe.Pointer(uintptr(h)))
		}
		s.Objs.List, s.Objs.Pending = heads[0], heads[1]
		var ret any
		switch r.IntN(2) {
		case 0:
			ret = exactRef(all, uint32(uintptr(ctest_nox_xxx_getObjectByScrName_4DA4F0(strs[r.IntN(len(strs))].ptr(0)))))
		default:
			// The waypoints (of their indexes, of the nexts at 484).
			var wps testMems
			var prev *server.Waypoint
			for i, n := 0, r.IntN(4); i < n; i++ {
				w := newCmem(t, 516)
				wp := (*server.Waypoint)(w.ptr(0))
				wp.Index = uint32(r.IntN(6))
				if prev == nil {
					s.WPs.List = wp
				} else {
					prev.WpNext = wp
				}
				prev = wp
				wps = append(wps, w)
			}
			if prev == nil {
				s.WPs.List = nil
			}
			// The table: of counts of the arguments (of the signed compares, and past 3 of the
			// kinds of the next actions), and of their kinds (of objects 1, of waypoints 2, or
			// others).
			for a := 0; a <= nacts; a++ {
				acts.set32(16*a, []uint32{0, 1, 2, 3, 3, 4, 0xFFFFFFFF}[r.IntN(7)])
				for k := 1; k < 4; k++ {
					acts.set32(16*a+4*k, []uint32{0, 1, 1, 2, 2, 3, 0x101}[r.IntN(7)])
				}
			}
			// The monster (of its data at 748: its stack of actions (of 24 bytes at 552, of their
			// ids and the ids of their arguments), up to its top at 544 (signed)).
			m := newObject(t)
			ud := newCmem(t, 552+24*130)
			m.setPtr(748, ud)
			ud[544] = []uint8{0, 1, 2, 3, 5, 0x80, 0xFF, uint8(r.IntN(8))}[r.IntN(8)]
			for i := 0; i < 8; i++ {
				ud.set32(552+24*i, uint32(r.IntN(nacts)))
				for k := 1; k < 6; k++ {
					ud.set32(552+24*i+4*k, []uint32{0, 0, 1, 2, 3, 5, 7, r.Uint32() & 0xFFFF}[r.IntN(8)])
				}
			}
			v := ctest_sub_52BAF0((*server.Object)(intPtr(int32(m.addr(0)))))
			mems := append(append(testMems{ud}, all...), wps...)
			var stack []any
			for i := 0; i < 9*6; i++ {
				stack = append(stack, mems.ref(ud.u32(552+4*i)))
			}
			ret = []any{mems.ref(uint32(v)), ud[544], stack}
		}
		res = append(res, ret)
	}
	require.Equal(t, "0a15396d931239cce947fc19ee288394e512627e", hashResults(res...))
}
