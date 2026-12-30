package legacy

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the swaps of the keys and the slots of the spell bars (of their
// tooltips), and the checks of the official games. The expected values are those of the original
// C code.

func TestQuickbarSwapsOfficial(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	GetClient().Cli().Server = s
	oldTitle := Nox_xxx_spellTitle_424930
	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) {
		if ind%4 == 3 {
			return "", false
		}
		return fmt.Sprintf("spell %d", ind), true
	}
	t.Cleanup(func() { Nox_xxx_spellTitle_424930 = oldTitle })
	bar := cvar(ctestvar_nox_xxx_aClosewoodengat_587000_133480()).restored(t)
	idx := cvar(ctestvar_dword_587000_60044()).restored(t)
	// The names of the games (of 24 bytes, of two strings at 0 and 10) at 531660.
	games := cmemmap(0x5D4594, 531660, 24*3).restored(t)
	game := cmemmap(0x5D4594, 534812, 4).restored(t)
	name := cmemmap(0x5D4594, 534756, 16).restored(t)
	info := cmemmap(0x85B3FC, 10308, 0x6C).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		var ret any
		switch r.IntN(3) {
		case 0, 1:
			// The bars (of the slots, of 8 bytes, at 204, and the windows, of their tooltips, at
			// 212).
			var bars, slots []cmem
			for k := 0; k < 2; k++ {
				b := newCmem(t, 212+4*5)
				sl := newCmem(t, 8*5)
				for i := 0; i < 5; i++ {
					sl.set32(8*i, uint32(r.IntN(12)))
					sl.set32(8*i+4, r.Uint32())
					b.set32(212+4*i, tg.add(nil, 0, 0))
				}
				b.setPtr(204, sl)
				bars = append(bars, b)
				slots = append(slots, sl)
			}
			bar.setPtr(0, bars[1])
			a2, a3 := int32(r.IntN(5)), int32(r.IntN(5))
			if r.IntN(2) == 0 {
				ctest_nox_xxx_clientSwapQuickbarKeys_45F300((*quickBar)(intPtr(bars[0].addr(0))), a2, a3)
			} else {
				ctest_sub_45F390((*quickRow)(intPtr(slots[0].addr(0))), (*quickRow)(intPtr(slots[1].addr(0))), a2, a3)
			}
			var tips []any
			for _, w := range tg.wins {
				tips = append(tips, w.DrawData().Tooltip())
			}
			ret = []any{slots[0].clone(), slots[1].clone(), tips}
		default:
			// The index of the game, or none, its names, and the game (of its name at 24, of a
			// mode after a colon).
			idx.set32(0, []uint32{0xFFFFFFFF, 0, 1, 2}[r.IntN(4)])
			for i := range games {
				games[i] = 0
			}
			for i := 0; i < 3; i++ {
				copy(games[24*i:24*i+9], fmt.Sprintf("g%d-%d", i, r.IntN(100)))
				copy(games[24*i+10:24*i+23], fmt.Sprintf("n%d-%d", i, r.IntN(1000)))
			}
			g := newCmem(t, 256)
			copy(g[24:], []string{"x:Official", "abc:Officially", "Official", "a:Offic", ":Official:", "a:b"}[r.IntN(6)])
			game.set32(0, 0)
			if r.IntN(4) != 0 {
				game.setPtr(0, g)
			}
			for i := range name {
				name[i] = 0xEE
			}
			for i := range info {
				info[i] = 0xEE
			}
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x1000000, r.Uint32()}[r.IntN(3)]))
			ret = []any{ctest_nox_xxx_officialStringCmp_41FDE0(), g.clone(), name.clone(), info.clone(), noxflags.HasGame(0x1000000)}
		}
		res = append(res, ret)
	}
	require.Equal(t, "076abf92488b1c1c46a20a02b3f06fb2a07a5843", hashResults(res...))
}
