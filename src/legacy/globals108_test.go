package legacy

import (
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the checks of the mana of the lists of spells (of their costs, and
// of the costs of the summons). The expected values are those of the original C code.

func TestSpellCheckMana(t *testing.T) {
	s := newTestServer(t)
	god := noxflags.HasEngine(noxflags.EngineGodMode)
	t.Cleanup(func() {
		if god {
			noxflags.SetEngine(noxflags.EngineGodMode)
		} else {
			noxflags.UnsetEngine(noxflags.EngineGodMode)
		}
	})
	// (Of the spells of costs of their defs, below 75 and past 114, but of the traps (of the
	// balance, of none in the tests), and of the invalid ids, of none.)
	defIDs := []spell.ID{1, 2, 74, 115, 136, spell.SPELL_LIGHTNING, spell.SPELL_CHAIN_LIGHTNING, spell.SPELL_MANA_BOMB}
	defs := setTestSpells(t, s, defIDs...)
	ids := []uint32{1, 2, 74, 115, 136, 24, 43, 56, 75, 76, 90, 114, 0, 0xFFFFFFFF, 137, 0x80000000}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		if r.IntN(8) == 0 {
			noxflags.SetEngine(noxflags.EngineGodMode)
		} else {
			noxflags.UnsetEngine(noxflags.EngineGodMode)
		}
		for _, id := range defIDs {
			defs[id].Def.ManaCost = []int{0, 1, 10, 50, 200, -5, r.IntN(300)}[r.IntN(7)]
		}
		// A unit (of the classes of players, of their mana at 4 of their data, and owned
		// monsters), and a list of spells (of 8, of up to its count).
		a1 := newObject(t)
		a1.set32(8, []uint32{0, 2, 4, 4, 4, 6, r.Uint32()}[r.IntN(7)])
		ud := newCmem(t, 8)
		ud.set16(4, []uint16{0, 10, 60, 250, 1000, uint16(r.Uint32())}[r.IntN(6)])
		a1.setPtr(748, ud)
		list := newCmem(t, 32)
		for i := 0; i < 8; i++ {
			list.set32(4*i, ids[r.IntN(len(ids))])
		}
		p1, p2 := a1.ptr(0), list.ptr(0)
		if r.IntN(10) == 0 {
			p1 = nil
		}
		if r.IntN(10) == 0 {
			p2 = nil
		}
		n := int32([]int{-1, 0, 1, 2, 3, 5, 8}[r.IntN(7)])
		res = append(res, ctest_nox_xxx_spellCheckSmth_4FCEF0(int32(uintptr(p1)), p2, n))
	}
	require.Equal(t, "bd5d88dfca836587d6f54b47f5d669a6c9a72ebb", hashResults(res...))
}
