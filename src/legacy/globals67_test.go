package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that compare the teams of objects, count the players (not eliminated)
// of teams, assign the flags of teams, set the spells to target, and set the angles and kinds of
// objects. The expected values are those of the original C code.

func TestTeamsPlayersFlags(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Chest")
	t.Cleanup(func() { s.Objs.List = nil })
	t.Cleanup(s.Players.ResetAll)
	render := noxflags.HasEngine(noxflags.EngineNoRendering)
	oldPlay := noxflags.GetGamePlay()
	t.Cleanup(func() {
		if render {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldPlay)
	})
	var keys []byte
	oldKey := InputSetKeyTimeoutLegacy
	InputSetKeyTimeoutLegacy = func(key byte) { keys = append(keys, key) }
	t.Cleanup(func() { InputSetKeyTimeoutLegacy = oldKey })
	teams := make([]cmem, len(s.Teams.Arr))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
	}
	saved := make([][]byte, len(teams))
	for i, m := range teams {
		saved[i] = m.clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	spell := cmemmap(0x5D4594, 1047916, 16).restored(t)
	// (And the byte before it.)
	before := cmemmap(0x5D4594, 1047915, 1).restored(t)
	// Tables (of names of flags and values, and of angles of directions, of -1 to 1 around 230072):
	// not loaded for the tests.
	flagNames := []string{"Alpha", "Beta", "Gamma"}
	table := cmemmap(0x587000, 205224, 8*(len(flagNames)+1)).restored(t)
	for i, n := range flagNames {
		table.setPtr(8*i, newCstr(t, n))
	}
	angles := cmemmap(0x587000, 230072-16, 36).restored(t)
	names := []string{"Wolf", "Chest", "Unknown", ""}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
		if r.IntN(2) == 0 {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		} else {
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
		}
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(noxflags.GameplayFlag([]uint32{0, 1, 4, 5, 2}[r.IntN(5)]))
		keys = keys[:0]
		for i := range spell {
			spell[i] = uint8(r.Uint32())
		}
		spell.set32(0, []uint32{0, 0, 1, 0x1000000, r.Uint32()}[r.IntN(5)])
		before[0] = uint8(r.Uint32())
		for i := 0; i < len(flagNames); i++ {
			table.set32(8*i+4, r.Uint32())
		}
		for i := range angles {
			angles[i] = uint8(r.Uint32())
		}
		// Players, of units (of teams, at 48) or not, and of flags (at 3680).
		s.Players.ResetAll()
		var units testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(2092, []uint32{0, 1, 1}[r.IntN(3)])
			pi.set8(2064, []uint8{uint8(i), uint8(i), 31}[r.IntN(3)])
			pi.set32(3680, []uint32{0, 1, 0x20, 0x21, r.Uint32()}[r.IntN(5)])
			pi.set32(2056, 0)
			// (And the byte before the unit.)
			pi.set8(2055, uint8(r.Uint32()))
			if r.IntN(4) != 0 {
				unit := newObject(t)
				unit.set32(8, 4)
				unit[52] = uint8(r.IntN(3))
				ud := newCmem(t, 600)
				ud.setPtr(276, pi)
				unit.setPtr(748, ud)
				pi.setPtr(2056, unit)
				units = append(units, unit)
			}
		}
		// Objects of the server: flags (of a team, at 52, and of a name at 692 of the table, or
		// not), or not.
		var objs testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			o := newObject(t)
			o.set16(4, uint16(r.IntN(3)))
			o.set32(8, []uint32{0, 0x10000000, 0x10000000, r.Uint32()}[r.IntN(4)])
			o[52] = uint8(r.IntN(4))
			d := newCmem(t, 8)
			if r.IntN(4) != 0 {
				nm := newCmem(t, 4)
				nm.setPtr(0, newCstr(t, []string{"Alpha", "Beta", "Gamma", "Omega"}[r.IntN(4)]))
				d.setPtr(4, nm)
			}
			o.setPtr(692, d)
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		// Teams (of ids at 57), active or not, of members (at 44, of the nexts at 0): of the
		// units, and others.
		var members testMems
		for _, u := range units {
			if r.IntN(3) != 0 {
				members = append(members, cmemAt(u.ptr(48), 8))
			}
		}
		for i, n := 0, r.IntN(3); i < n; i++ {
			members = append(members, newCmem(t, 8))
		}
		for i := len(members) - 1; i > 0; i-- {
			j := r.IntN(i + 1)
			members[i], members[j] = members[j], members[i]
		}
		// (Of no active teams, or not.)
		none := r.IntN(8) == 0
		for i, m := range teams {
			// (Not of random words: the team at 72 is a pointer of the Go code.)
			m[56] = uint8(r.Uint32())
			m[57] = uint8(r.IntN(3))
			m[58] = uint8(i)
			m.set32(64, []uint32{0, 1}[r.IntN(2)])
			if none {
				m.set32(64, 0)
			}
			m.set32(44, 0)
			m.set32(72, 0)
		}
		// (The members in lists of teams, from their starts or not.)
		for i, m := range members {
			m.set32(0, 0)
			if i+1 < len(members) {
				m.setPtr(0, members[i+1])
			}
		}
		if len(members) > 0 {
			for _, m := range teams {
				if r.IntN(4) != 0 {
					m.setPtr(44, members[[]int{0, 0, r.IntN(len(members))}[r.IntN(3)]])
				}
			}
		}
		all := append(append(append(testMems{}, units...), objs...), members...)
		var ret any
		switch r.IntN(7) {
		case 0:
			var p unsafe.Pointer
			if r.IntN(8) != 0 && len(all) > 0 {
				p = all[r.IntN(len(all))].ptr(0)
				if r.IntN(2) == 0 && len(members) > 0 {
					p = members[r.IntN(len(members))].ptr(0)
				}
			}
			ret = ctest_nox_xxx_teamCompare2_419180(p, uint8([]int{0, 1, 2, 3, int(r.Uint32())}[r.IntN(5)]))
		case 1:
			ret = ctest_nox_xxx_countNonEliminatedPlayersInTeam_40A830((*nox_team_t)(teams[r.IntN(len(teams))].ptr(0)))
		case 2:
			ret = ctest_nox_xxx_gamePlayIsAnyPlayers_40A8A0()
		case 3:
			ret = exactRef(objs, uint32(ctest_nox_xxx_teamAssignFlags_418640()))
		case 4:
			ret = ctest_nox_xxx_guiSpell_45DA10(int32(r.Uint32()))
		case 5:
			// An object of a direction (at 692, of -1 to 1) and a name (at 16 of its data).
			o := newObject(t)
			dir := newCmem(t, 8)
			dir.set32(0, uint32(r.IntN(3)-1))
			dir.set32(4, uint32(r.IntN(3)-1))
			o.setPtr(692, dir)
			ud := newCmem(t, 48)
			for i := range ud {
				ud[i] = uint8(r.Uint32())
			}
			w := names[r.IntN(len(names))]
			copy(ud[16:], w)
			ud[16+len(w)] = 0
			o.setPtr(748, ud)
			ret = []any{ctest_sub_4F0450((*server.Object)(intPtr(o.addr(0)))), o.u16(124), o.u16(126), ud.clone()}
		default:
			ret = ctest_sub_4E76C0()
		}
		res = append(res, ret, spell.clone(), append([]byte(nil), keys...))
		for _, m := range teams {
			res = append(res, m[56], exactRef(objs, m.u32(72)))
		}
	}
	require.Equal(t, "b8ccc8672c6625404482ac1da49ac16c385ec732", hashResults(res...))
}
