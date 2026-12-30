package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the kinds of objects (units, crowns, game balls, pixies, glyphs).
// The expected values are those of the original C code.

func TestObjectKinds(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Crown", "GameBall", "Pixie", "Glyph")
	ids := []cmem{
		cmemmap(0x5D4594, 1567712, 4).restored(t),
		cmemmap(0x5D4594, 1565592, 4).restored(t),
		cmemmap(0x5D4594, 1568268, 4).restored(t),
		cmemmap(0x5D4594, 1567716, 8).restored(t),
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x800, 0x2000, r.Uint32()}[r.IntN(4)]))
		for _, m := range ids {
			for i := 0; i < len(m); i += 4 {
				m.set32(i, []uint32{0, 0, 1, 2, 3, 4, 5}[r.IntN(7)])
			}
		}
		obj := func() cmem {
			o := newObject(t)
			o.set32(4, uint32(r.IntN(7)))
			o.set32(8, []uint32{0, 1, 2, 4, 3, r.Uint32()}[r.IntN(6)])
			o.set32(12, []uint32{0, 0x100, r.Uint32()}[r.IntN(3)])
			return o
		}
		o := obj()
		// Its owners (at 508), children (at 516, of 512), and inventory (at 504, of 496).
		for p, n := o, r.IntN(4); n > 0; n-- {
			owner := obj()
			p.setPtr(508, owner)
			p = owner
		}
		var children, inv testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			children = append(children, obj())
			inv = append(inv, obj())
		}
		h, _ := linkList(children, 512, -1)
		o.set32(516, h)
		h, _ = linkList(inv, 496, -1)
		o.set32(504, h)
		var ret any
		switch r.IntN(6) {
		case 0:
			ret = ctest_sub_4E79B0(int32(r.Uint32()))
		case 1:
			ret = ctest_nox_xxx_isUnit_4E5B50((*nox_object_t)(o.ptr(0)))
		case 2:
			ret = ctest_sub_4EF6F0((*server.Object)(intPtr(o.addr(0))))
		case 3:
			ret = ctest_nox_xxx_unitIsCrown_4E7BE0((*server.Object)(intPtr(o.addr(0))))
		case 4:
			ret = ctest_nox_xxx_unitIsGameball_4E7C30((*server.Object)(intPtr(o.addr(0))))
		default:
			p := o.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ret = ctest_sub_4E5B80((*nox_object_t)(p))
		}
		res = append(res, ret)
		for _, m := range ids {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "ddd2ec01168f644e8368bd34f33f8128cadaade3", hashResults(res...))
}
