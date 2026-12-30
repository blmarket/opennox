package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that copy names of the server, set the stage of quests, rotate the
// names of maps (of the kinds of maps), and reset the units of players. The expected values are
// those of the original C code.

func TestMapNamesResets(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Glyph")
	name := cmemmap(0x5D4594, 1570008, 64).restored(t)
	stage := cmemmap(0x5D4594, 2388660, 4).restored(t)
	maps := cmemmap(0x5D4594, 1548428, 48).restored(t)
	glyph := cmemmap(0x5D4594, 1568268, 4).restored(t)
	// A table (of 6 kinds of maps, of flags) at 191836: not loaded for the tests.
	kinds := cmemmap(0x587000, 191836, 48).restored(t)
	vals := []cmem{name, stage, maps, glyph, kinds}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 2, 0x10, 0x20, 0x800, 0x810, r.Uint32()}[r.IntN(8)]))
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < 6; i++ {
			kinds.set32(8*i, []uint32{0, 1, 2, 0x10, 0x20, r.Uint32()}[r.IntN(6)])
		}
		for i := 0; i < 6; i++ {
			// (Counts and indices of the names of maps, of small values.)
			maps.set32(4*i, uint32([]int{0, 1, 2, 5}[r.IntN(4)]))
			maps.set32(24+4*i, uint32(r.IntN(7)))
		}
		glyph.set32(0, []uint32{0, 0, 1, 2}[r.IntN(4)])
		var ret any
		switch r.IntN(4) {
		case 0:
			var p unsafe.Pointer
			if r.IntN(4) != 0 {
				p = newCstr(t, []string{"", "a", "server", "a longer name of a server"}[r.IntN(4)]).ptr(0)
			}
			ctest_sub_500510(p)
		case 1:
			ret = ctest_sub_51A920(int32(r.Uint32()))
		case 2:
			if p := ctest_nox_xxx_getSomeMapName_4D0CF0(); p == nil {
				ret = "nil"
			} else {
				ret = memOff(0x5D4594, p)
			}
		default:
			// A unit of a player (of its data and info), of an inventory (of glyphs, or not).
			unit := newObject(t)
			unit.set32(8, 4)
			unit.set32(520, r.Uint32())
			ud := newCmem(t, 600)
			for i := range ud {
				ud[i] = uint8(r.Uint32())
			}
			pi := newCmem(t, 4900)
			for i := range pi {
				pi[i] = uint8(r.Uint32())
			}
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				it := newObject(t)
				it.set16(4, uint16(r.IntN(3)))
				items = append(items, it)
			}
			unit.set32(504, 0)
			for i := len(items) - 1; i >= 0; i-- {
				items[i].set32(496, unit.u32(504))
				unit.setPtr(504, items[i])
			}
			// Zero Go pointer fields that sub_4EF660 clears via typed writes (Field29 at 116..131, Field77 at 308..311)
			// so Go write barriers do not shade random bytes.
			clear(ud[116:132])
			clear(ud[308:312])
			v := ctest_sub_4EF660((*nox_object_t)(unit.ptr(0)))
			ret = []any{v == pi.addr(0), ud.clone()[:276], ud.clone()[280:], pi.clone(), unit.u32(520)}
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	// Expected hash reflects GetNextCycleMapName resetting invalid indices (cur < 0 || cur >= n) to 0.
	require.Equal(t, "b147951fd1ea00eced90248b2ae31483a5d66f1f", hashResults(res...))
}
