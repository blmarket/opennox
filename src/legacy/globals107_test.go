package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the classes of spells of players, and the captures of magic (of the
// spells of the flag 0x80000, by the flags of games). The expected values are those of the original
// C code.

// setTestSpells sets the spells of the server to the ones of the ids (of no flags), until the end
// of the test: the definitions of the spells, for the tests to set their flags.
func setTestSpells(t testing.TB, s *server.Server, ids ...spell.ID) map[spell.ID]*server.SpellDef {
	f := reflect.ValueOf(&s.Spells).Elem().FieldByName("byID")
	m := reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
	old := m.Interface()
	t.Cleanup(func() { m.Set(reflect.ValueOf(old)) })
	defs := make(map[spell.ID]*server.SpellDef)
	for _, id := range ids {
		defs[id] = &server.SpellDef{ID: id, Effect: id, Enabled: true, Valid: true}
	}
	m.Set(reflect.ValueOf(defs))
	return defs
}

func TestSpellClassCaptureMagic(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "GameBall", "Crown")
	inds := []uint16{uint16(s.Types.ByID("Wolf").Ind2()), uint16(s.Types.ByID("GameBall").Ind2()), uint16(s.Types.ByID("Crown").Ind2())}
	defs := setTestSpells(t, s, 1, 2, 3)
	// (The types of the balls and crowns, found once.)
	names := cmemmap(0x5D4594, 1569712, 8).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Of the ids in order: not of the order of the map.)
		for _, id := range []spell.ID{1, 2, 3} {
			defs[id].Def.Flags = things.SpellFlags([]uint32{0, 0x80000, 0x1000000, 0x2000000, 0x4000000, r.Uint32()}[r.IntN(6)])
		}
		s.Spells.AllowAll = r.IntN(4) == 0
		id := int32(r.IntN(5))
		if r.IntN(2) == 0 {
			res = append(res, ctest_nox_xxx_playerCheckSpellClass_57AEA0(int32([]int{0, 1, 2, 3}[r.IntN(4)]), id))
			continue
		}
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 16, 32, 64, 48, 1, 17, 65, r.Uint32() & 0x71}[r.IntN(9)]))
		if r.IntN(3) == 0 {
			names.set32(0, 0)
			names.set32(4, 0)
		}
		// A unit (of a player at 276 of its data, of a flag at 4), of its team (at 48), and its
		// slaves (at 516, of their nexts at 512) of types of balls and crowns, or not.
		a2 := newObject(t)
		a2.set32(8, []uint32{0, 4, 4, 4, 2}[r.IntN(5)])
		for k := 0; k < 8; k++ {
			a2[48+k] = uint8(r.IntN(3))
		}
		pi := newCmem(t, 8)
		pi[4] = uint8(r.IntN(4))
		ud := newCmem(t, 280)
		ud.setPtr(276, pi)
		a2.setPtr(748, ud)
		var prev cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			sl := newObject(t)
			sl.set16(4, inds[r.IntN(len(inds))])
			if prev == nil {
				a2.setPtr(516, sl)
			} else {
				prev.setPtr(512, sl)
			}
			prev = sl
		}
		p := a2.ptr(0)
		if r.IntN(8) == 0 {
			p = nil
		}
		res = append(res, ctest_nox_xxx_gameCaptureMagic_4FDC10(id, (*nox_object_t)(p)), names.u32(0) == uint32(inds[1]), names.u32(4) == uint32(inds[2]))
	}
	require.Equal(t, "2dc82da7b847d4d23996072ebecaa322f0063d57", hashResults(res...))
}
