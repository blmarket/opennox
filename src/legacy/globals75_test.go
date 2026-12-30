package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that get the values of the guides of players (of the creatures),
// check the glyphs, free lists, find the values of keys (in tables), and init frogs. The expected
// values are those of the original C code.

func TestGuidesGlyphsListsFrogs(t *testing.T) {
	s := newTestServer(t)
	names := []string{"Wolf", "Glyph", "Bat", "Imp"}
	setTestTypes(t, s, names...)
	// Tables (of the 41 guides at 70500, and of values and keys, of 12 bytes, at 33392 and 35496):
	// not loaded for the tests.
	guides := cmemmap(0x587000, 70500, 4*41).restored(t)
	tables := []cmem{cmemmap(0x587000, 33392, 12*6).restored(t), cmemmap(0x587000, 35496, 12*6).restored(t)}
	glyph := cmemmap(0x5D4594, 527724, 4).restored(t)
	head := cmemmap(0x5D4594, 1548492, 12).restored(t)
	var strs testMems
	for _, n := range append(names, "Unknown") {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		for i := 0; i < 41; i++ {
			guides.setPtr(4*i, strs[r.IntN(len(strs))])
		}
		for _, m := range tables {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
			n := r.IntN(5)
			for i := 0; i < n; i++ {
				// (Of values of their low bytes, or not, and keys of their high bytes, or not.)
				m.set32(12*i, []uint32{uint32(1 + r.IntN(8)), uint32(1 + r.IntN(8)), 0x1000000}[r.IntN(3)])
				m.set32(12*i+8, []uint32{uint32(r.IntN(6)), uint32(r.IntN(6)), r.Uint32()}[r.IntN(3)])
			}
			m.set32(12*n, 0)
		}
		glyph.set32(0, []uint32{0, 0, 2, r.Uint32()}[r.IntN(4)])
		var ret any
		switch r.IntN(6) {
		case 0:
			// A player (of the values of the guides at 4248), and a creature (of a type).
			a1, a2 := newObject(t), newObject(t)
			a1.set32(8, []uint32{0, 1, 4, 4}[r.IntN(4)])
			a2.set32(8, []uint32{0, 1, 2, 2}[r.IntN(4)])
			a2.set16(4, uint16(1+r.IntN(len(names))))
			ud := newCmem(t, 300)
			pi := newCmem(t, 4500)
			for i := 4244; i < 4500; i += 4 {
				pi.set32(i, r.Uint32())
			}
			ud.setPtr(276, pi)
			a1.setPtr(748, ud)
			var p1, p2 int32
			if r.IntN(8) != 0 {
				p1 = a1.addr(0)
			}
			if r.IntN(8) != 0 {
				p2 = a2.addr(0)
			}
			ret = ctest_sub_4FB000((*server.Object)(intPtr(p1)), p2)
		case 1:
			o := newObject(t)
			o.set16(4, uint16(1+r.IntN(len(names))))
			o.set32(8, []uint32{0, 0x40, 0x41, r.Uint32()}[r.IntN(4)])
			ret = ctest_sub_41B3E0((*server.Object)(intPtr(o.addr(0))))
		case 2:
			// A list (of the head, at 1548492 or not, and items for the C code to free).
			h := head
			if r.IntN(2) == 0 {
				h = newCmem(t, 12)
			}
			h.setPtr(0, h)
			h.setPtr(4, h)
			h.setPtr(8, h)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				items = append(items, newOwned(16))
			}
			for i, it := range items {
				it.setPtr(0, h)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(4, h)
				if i > 0 {
					it.setPtr(4, items[i-1])
				}
				it.setPtr(8, h)
			}
			if len(items) > 0 {
				h.setPtr(0, items[0])
				h.setPtr(4, items[len(items)-1])
			}
			all := append(testMems{h}, items...)
			if h.addr(0) == head.addr(0) {
				ctest_sub_4D11D0()
			} else {
				ctest_sub_57ADF0((*nox_list_item_t)(h.ptr(0)))
			}
			res = append(res, all.ref(h.u32(0)), all.ref(h.u32(4)))
			copy(head, make([]byte, 12))
		case 3:
			ret = ctest_sub_4159F0(int32(r.IntN(7)))
		case 4:
			ret = ctest_sub_415E80(int32(r.IntN(7)))
		default:
			o := newObject(t)
			ud := newCmem(t, 4)
			ud.set32(0, r.Uint32())
			o.setPtr(748, ud)
			// (Of a state of the random values, of the draws before.)
			for i, n := 0, r.IntN(64); i < n; i++ {
				s.Rand.Logic.IntClamp(0, 1)
			}
			ret = []any{ctest_nox_xxx_initFrog_4F03B0((*server.Object)(intPtr(o.addr(0)))), ud.clone(), o.u16(126)}
		}
		res = append(res, ret, glyph.clone())
	}
	require.Equal(t, "fc020f0ab769f6f0379e031202ed1ffc92038aa9", hashResults(res...))
}
