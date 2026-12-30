package legacy

import (
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the checks of the spells of units (of their enables, the classes of
// players, and the limits of the summons of the players of their owners). The expected values are
// those of the original C code.

func TestSpellCheckUnit(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Zombie", "VileZombie")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("Zombie").Ind2()), uint16(s.Types.ByID("VileZombie").Ind2())}
	// (Of the summons, of 75 to 114, and not; and of an id of no spell.)
	defIDs := []spell.ID{1, 2, 74, 75, 90, 114, 115}
	defs := setTestSpells(t, s, defIDs...)
	ids := append([]spell.ID{3}, defIDs...)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Of the ids in order: not of the order of the map.)
		for _, id := range defIDs {
			defs[id].Enabled = r.IntN(5) != 0
			defs[id].Def.Flags = things.SpellFlags([]uint32{0, 0x1000000, 0x2000000, 0x4000000, r.Uint32()}[r.IntN(5)])
		}
		s.Spells.AllowAll = r.IntN(6) == 0
		obj := func(classes ...uint32) cmem {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set16(4, inds[r.IntN(len(inds))])
			o.set32(8, classes[r.IntN(len(classes))])
			return o
		}
		// A unit (of a player, of its class at 2251 of its info, or not), of its owners (of players,
		// or not).
		a1 := obj(4, 4, 2, 0, 1)
		pi := newCmem(t, 2256)
		pi[2251] = uint8(r.IntN(4))
		ud := newCmem(t, 280)
		ud.setPtr(276, pi)
		a1.setPtr(748, ud)
		chain := []cmem{a1}
		for i, n := 0, r.IntN(3); i < n; i++ {
			o := obj(4, 2, 0)
			chain[len(chain)-1].setPtr(508, o)
			chain = append(chain, o)
		}
		// The summons of the owners (of the monsters of the flag 0x80 at 1440 of their data, of their
		// owners, not dead but of the zombies, and of their sizes).
		for _, o := range chain {
			var prev cmem
			for i, n := 0, r.IntN(5); i < n; i++ {
				m := obj(2, 2, 2, 0)
				m.set32(12, []uint32{0, 1, 2, 4, 3, 8}[r.IntN(6)])
				m.set32(16, []uint32{0, 0, 0x8000, r.Uint32()}[r.IntN(4)])
				mud := newCmem(t, 1444)
				mud.set32(1440, []uint32{0, 0x80, 0x80, r.Uint32()}[r.IntN(4)])
				m.setPtr(748, mud)
				owner := []cmem{o, o, o, a1, chain[r.IntN(len(chain))]}[r.IntN(5)]
				if r.IntN(6) != 0 {
					m.setPtr(508, owner)
				}
				if prev == nil {
					o.setPtr(516, m)
				} else {
					prev.setPtr(512, m)
				}
				prev = m
			}
		}
		res = append(res, ctest_sub_4FD0E0((*nox_object_t)(a1.ptr(0)), int32(ids[r.IntN(len(ids))])))
	}
	require.Equal(t, "f16e0ff139a84f1406076ca4f59ad93c4b482b77", hashResults(res...))
}
