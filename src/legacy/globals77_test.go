package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of tables of the client: of the animations of the player, the abilities
// (of their timers), the allies, the rectangles, the found items, and the lists of votes. The
// expected values are those of the original C code.

func TestClientAbilsAlliesRects(t *testing.T) {
	s := newTestServer(t)
	player := cmemmap(0x852978, 8, 4).restored(t)
	// (Of the 6 abilities, of 24 bytes, and the one past them.)
	abils := cmemmap(0x5D4594, 1047764, 24*7).restored(t)
	allies := cmemmap(0x5D4594, 1200916, 16*32+16).restored(t)
	// A table (of 4 rectangles, of 8 bytes) at 87528: not loaded for the tests.
	rects := cmemmap(0x587000, 87528, 8*4+8).restored(t)
	found := []cmem{
		cmemmap(0x5D4594, 1090116, 2).restored(t),
		cmemmap(0x5D4594, 1087248, 56*8).restored(t), cmemmap(0x5D4594, 1084192, 80*8).restored(t),
	}
	votes := cmemmap(0x5D4594, 1197340, 24).restored(t)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		for _, m := range append([]cmem{abils, allies, rects, votes}, found...) {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		for i := 0; i < 7; i++ {
			abils.set32(24*i, uint32(r.IntN(8)))
			abils.set32(24*i+12, []uint32{0, 0xFF, r.Uint32()}[r.IntN(3)])
		}
		for i := 0; i < 33; i++ {
			allies.set32(16*i+12, []uint32{0, 1, 1, r.Uint32()}[r.IntN(4)])
		}
		for i := 0; i < 5; i++ {
			for k := 0; k < 4; k++ {
				rects.set16(8*i+2*k, uint16(r.IntN(20)))
			}
		}
		found[0][0] = uint8(r.IntN(8))
		found[0][1] = uint8(r.IntN(8))
		for i := 0; i < 8; i++ {
			found[1].set32(56*i, uint32(r.IntN(8)))
			found[2].set32(80*i, uint32(r.IntN(8)))
		}
		var ret any
		switch r.IntN(10) {
		case 0:
			// The drawable of the player (of an animation at 276), or none.
			player.set32(0, 0)
			if r.IntN(4) != 0 {
				dr := newCmem(t, ctestDrawableSize)
				dr.set32(276, []uint32{0, 1, 2, 3, 50, 51, 52, r.Uint32()}[r.IntN(8)])
				player.setPtr(0, dr)
			}
			ret = ctest_nox_xxx_playerAnimCheck_4372B0()
			player.set32(0, 0)
		case 1:
			ret = memOff(0x5D4594, ctest_sub_4610D0(uint8([]int{0, 1, 3, 5, 6, 6, r.IntN(7)}[r.IntN(7)])))
		case 2:
			ret = memOff(0x5D4594, ctest_sub_461090(int32(r.IntN(8)), int32([]int{0, 1, 2}[r.IntN(3)])))
		case 3:
			ret = ctest_sub_461160(int32(r.IntN(8)))
		case 4:
			ret = memOff(0x5D4594, ctest_sub_4951C0())
		case 5:
			// (Of all the allies in use, or not.)
			if r.IntN(3) == 0 {
				for i := 0; i < 32; i++ {
					allies.set32(16*i+12, 1)
				}
			}
			if p := ctest_sub_494FF0(); p == nil {
				ret = "nil"
			} else {
				ret = memOff(0x5D4594, p)
			}
		case 6:
			x, y := int32(r.IntN(22))-1, int32(r.IntN(22))-1
			if r.IntN(2) == 0 {
				// (Of a point at the edges of a rectangle.)
				k := 8 * r.IntN(4)
				x = int32(int16(rects.u16(k + []int{0, 4}[r.IntN(2)])))
				y = int32(int16(rects.u16(k+2))+int16(rects.u16(k+6))) / 2
			}
			ret = ctest_sub_437860(x, y)
		case 7:
			ret = []any{ctest_sub_46E130(int32(r.IntN(8))), ctest_sub_46E1E0(int32(r.IntN(8)))}
		default:
			// A list of votes (at 1197340, of the head, and items of values at 8, for the C code to
			// free).
			head := votes[:12]
			head.setPtr(0, head)
			head.setPtr(4, head)
			head.setPtr(8, head)
			var items testMems
			for i, n := 0, r.IntN(4); i < n; i++ {
				items = append(items, newOwned(12))
			}
			for i, it := range items {
				it.setPtr(0, head)
				if i+1 < len(items) {
					it.setPtr(0, items[i+1])
				}
				it.setPtr(4, head)
				if i > 0 {
					it.setPtr(4, items[i-1])
				}
				it.set32(8, uint32(r.IntN(4)))
			}
			if len(items) > 0 {
				head.setPtr(0, items[0])
				head.setPtr(4, items[len(items)-1])
			}
			if r.IntN(2) == 0 {
				ret = ctest_sub_48D560(uint16(r.IntN(4)))
				for _, it := range items {
					ctestFree(it.ptr(0))
				}
			} else {
				ctest_sub_48D760()
				all := testMems{head}
				ret = []any{all.ref(head.u32(0)), all.ref(head.u32(4)), all.ref(head.u32(8)), votes.u16(20)}
			}
			copy(votes[:12], make([]byte, 12))
		}
		res = append(res, ret, abils.clone(), allies.clone(), votes.clone()[12:])
	}
	require.Equal(t, "d90f7fd6c274acd0946cb55454e739fa7b162466", hashResults(res...))
}
