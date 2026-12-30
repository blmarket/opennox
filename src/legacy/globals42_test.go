package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the votes of players (to dispatch the removal of votes, and count
// them). The expected values are those of the original C code.

func TestVotesCount(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	head := cvar(ctestvar_dword_5d4594_1599656()).restored(t)
	votesCls := cvar(ctestvar_nox_alloc_vote_1599652()).restored(t)
	net := newTestNet(t)
	names := []string{"ann", "bob", "cy"}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		// (Of room for the messages: the C code kicks players for more, using a freed message.)
		net.cls.set32(0, uint32(uintptr(newTestClass(t, 416, 64))))
		// Players (of the units), by their names and teams.
		s.Players.ResetAll()
		var units, refs testMems
		for i := 0; i < 4; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			// (Active, by its byte; the C code reads 32 bits there, of 1 for the ones it finds.)
			pi.set32(2092, []uint32{0, 1, 1}[r.IntN(3)])
			setWstr(pi, 4704, names[r.IntN(3)])
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0}[r.IntN(4)])
			unit.set8(52, uint8(r.IntN(3)))
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			pi.set32(2056, 0)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			units = append(units, unit)
			refs = append(refs, pi, ud)
		}
		unit := func() int32 {
			if k := r.IntN(5); k < 4 {
				return units[k].addr(0)
			}
			return 0
		}
		// Votes, of the units (and their teams).
		n := 1 + r.IntN(4)
		h := newTestClass(t, 52, n+1)
		votesCls.set32(0, uint32(uintptr(h)))
		votes := classObjects(h, n, 52)
		var teams testMems
		for _, v := range votes {
			v.set32(0, uint32(r.IntN(4)))
			v.set8(4, uint8(r.IntN(5)))
			v.set32(8, r.Uint32()&0xF)
			v.set8(12, uint8(r.IntN(6)))
			team := newCmem(t, 8)
			team.set8(4, uint8(r.IntN(3)))
			teams = append(teams, team)
			v.set32(16, []uint32{0, uint32(team.addr(0))}[r.IntN(2)])
			v.set32(20, uint32(r.IntN(3)))
			v.set32(28, uint32(unit()))
		}
		h1, _ := linkList(votes, 44, 48)
		head.set32(0, h1)
		var ret any
		if r.IntN(2) == 0 {
			name := newCmem(t, 16)
			setWstr(name, 0, names[r.IntN(3)])
			ctest_sub_506C90(int32(r.IntN(5)), unit(), name.ptr(0))
		} else {
			ret = ctest_sub_507000((*nox_vote_t)(votes[r.IntN(len(votes))].ptr(0)))
		}
		var list testMems
		for p := head.u32(0); p != 0 && len(list) < 20; p = cmemAt(unsafe.Pointer(uintptr(p)), 52).u32(44) {
			list = append(list, cmemAt(unsafe.Pointer(uintptr(p)), 52))
		}
		all := append(append(append(append(testMems{}, list...), units...), refs...), teams...)
		res = append(res, ret, wordsRefs(list, all), freeOrder(h, votes), net.sent(), net.seqs.clone())
	}
	require.Equal(t, "a55ec231280bee80049a438da4c0b03f847cdb3b", hashResults(res...))
}
