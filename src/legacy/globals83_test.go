package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that clear lists, check the names of facades, and find the volumes of
// distances. The expected values are those of the original C code.

func TestListsFacadesVolumes(t *testing.T) {
	lists := cmemmap(0x5D4594, 839892, 12*61).restored(t)
	cnt := cmemmap(0x5D4594, 1045444, 4).restored(t)
	// Tables (of names of facades at 26488, and a divisor at 185464): not loaded for the tests.
	facades := cmemmap(0x587000, 26488, 4*6).restored(t)
	div := cmemmap(0x587000, 185464, 4).restored(t)
	player := cmemmap(0x852978, 8, 4).restored(t)
	names := []string{"", "Wall", "Facade", "BrickFacade"}
	var strs testMems
	for _, n := range append(names, "Unknown") {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		// (Lists of no random words, which could be in the blocks.)
		for i := range lists {
			lists[i] = 0xEE
		}
		cnt.set32(0, r.Uint32())
		n := r.IntN(6)
		for i := 0; i < 6; i++ {
			if i < n {
				facades.setPtr(4*i, strs[r.IntN(len(names))])
			} else {
				facades.set32(4*i, 0)
			}
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			ret = ctest_sub_452010()
		case 1:
			ret = ctest_nox_xxx_checkFacade_4117E0((*nox_tileDef_t)(strs[r.IntN(len(strs))].ptr(0)))
		default:
			// The drawable of the player (of buffs at 124), or none, and points (of coordinates of
			// scales, or not).
			player.set32(0, 0)
			if r.IntN(3) == 0 {
				dr := newCmem(t, ctestDrawableSize)
				dr.set32(124, []uint32{0, 1 << 21, 1<<21 | 1, 1 << 20, r.Uint32()}[r.IntN(5)])
				player.setPtr(0, dr)
			}
			div.set32(0, []uint32{1, 100, 22500, 22500, r.Uint32() | 1}[r.IntN(5)])
			a1, a2 := newCmem(t, 40), newCmem(t, 20)
			v := func() uint32 {
				return []uint32{uint32(r.IntN(400)), uint32(r.IntN(400)), uint32(r.IntN(40000)), r.Uint32()}[r.IntN(4)]
			}
			for _, off := range []int{16, 20, 32, 36} {
				a1.set32(off, v())
			}
			for _, off := range []int{12, 16} {
				a2.set32(off, v())
			}
			ret = ctest_sub_4C4EC0((*nox_draw_viewport_t)(a1.ptr(0)), (*client.Drawable)(intPtr(a2.addr(0))))
			player.set32(0, 0)
		}
		// (Of the lists, of themselves as refs.)
		res = append(res, ret, testMems{lists}.words(), cnt.clone())
	}
	require.Equal(t, "a8dce79f940802f5826fc30bada41c0ea1abc773", hashResults(res...))
}
