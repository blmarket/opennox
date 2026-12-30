package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the votes of players (to reset quests, and kick players), that send
// them as important messages. The expected values are those of the original C code.

// setWstr sets the string (of 16 bits, with its end) at off of m.
func setWstr(m cmem, off int, s string) {
	for i, c := range s {
		m.set16(off+2*i, uint16(c))
	}
	m.set16(off+2*len(s), 0)
}

func TestVotes(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	head := cvar(ctestvar_dword_5d4594_1599656()).restored(t)
	votesCls := cvar(ctestvar_nox_alloc_vote_1599652()).restored(t)
	resetMin := cvar(ctestvar_nox_server_resetQuestMinVotes_229988()).restored(t)
	kickMin := cvar(ctestvar_nox_server_kickQuestPlayerMinVotes_229992()).restored(t)
	needed := cmemmap(0x587000, 229980, 8).restored(t)
	// The important messages, of the packets of the votes.
	msgCls := cmemmap(0x5D4594, 1565508, 4).restored(t)
	msgHead := cvar(ctestvar_dword_5d4594_1565512()).restored(t)
	msgTail := cvar(ctestvar_dword_5d4594_1565516()).restored(t)
	mask := cvar(ctestvar_dword_5d4594_2649712()).restored(t)
	seqs := cmemmap(0x5D4594, 1565524, 0x40).restored(t)
	names := []string{"ann", "bob", "cy"}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(uint32(r.IntN(50)))
		// Players (of the units), by their names.
		s.Players.ResetAll()
		var refs testMems
		var units testMems
		for i := 0; i < 4; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			if i == 3 && r.IntN(2) == 0 {
				// (The index of the observer, the last one.)
				pi.set8(2064, 31)
			}
			// (Active, by its byte; the C code reads 32 bits there, of 1 for the ones it finds.)
			pi.set32(2092, []uint32{0, 1, 1, 2, 0x101}[r.IntN(5)])
			setWstr(pi, 4704, names[r.IntN(3)])
			pi.set32(4792, uint32(r.IntN(4)/3^1))
			unit := newObject(t)
			unit.set32(8, []uint32{4, 4, 4, 0}[r.IntN(4)])
			ud := newCmem(t, 280)
			ud.setPtr(276, pi)
			unit.setPtr(748, ud)
			if r.IntN(4) != 0 {
				pi.setPtr(2056, unit)
			}
			units = append(units, unit)
			refs = append(refs, pi, ud)
		}
		if r.IntN(8) == 0 {
			// (No players, but of the units.)
			s.Players.ResetAll()
			for i := 0; i < len(refs); i += 2 {
				refs[i].set32(4792, 1)
			}
		}
		unit := func() int32 {
			if k := r.IntN(5); k < 4 {
				return units[k].addr(0)
			}
			return 0
		}
		// Votes.
		n := r.IntN(6)
		h := newTestClass(t, 52, max(n+r.IntN(2), 1))
		votesCls.set32(0, uint32(uintptr(h)))
		votes := classObjects(h, n, 52)
		for _, v := range votes {
			v.set32(0, uint32(r.IntN(4)))
			v.set8(4, uint8(r.IntN(3)))
			v.set32(8, r.Uint32()&0x8000000F)
			v.set32(28, uint32(unit()))
		}
		h1, _ := linkList(votes, 44, 48)
		head.set32(0, h1)
		resetMin.set32(0, uint32(r.IntN(3)/2^1))
		kickMin.set32(0, uint32(r.IntN(3)/2^1))
		needed.set32(0, uint32(r.IntN(9)))
		needed.set32(4, uint32(r.IntN(9)))
		mh := newTestClass(t, 416, 64)
		msgCls.set32(0, uint32(uintptr(mh)))
		msgHead.set32(0, 0)
		msgTail.set32(0, 0)
		mask.set32(0, r.Uint32()&0x8000000F)
		for i := range seqs {
			seqs[i] = 0
		}
		name := newCmem(t, 16)
		setWstr(name, 0, names[r.IntN(3)])
		nameP := name.ptr(0)
		if r.IntN(6) == 0 {
			nameP = nil
		}
		kind := int32(r.IntN(5))
		var ret uint32
		switch op := r.IntN(10); op {
		case 0:
			var v unsafe.Pointer
			if len(votes) > 0 && r.IntN(5) != 0 {
				v = votes[r.IntN(len(votes))].ptr(0)
			}
			ctest_sub_5067B0((*nox_vote_t)(v))
		case 1:
			ret = uint32(uintptr(ctest_sub_506A20(kind, unit())))
		case 2:
			ret = uint32(ctest_sub_506740((*nox_object_t)(unsafe.Pointer(uintptr(unit())))))
		case 3:
			ctest_sub_506DE0(unit())
		case 4:
			ret = uint32(uintptr(ctest_sub_506B00(kind, unit())))
		case 5, 6:
			a1 := unit()
			kind := uint32(0)
			if op == 6 {
				kind = 3
			}
			if j := r.IntN(4); r.IntN(2) == 0 && len(votes) > 0 && a1 != 0 {
				// A vote of the voter a1 for the player j, by its name.
				pi := refs[2*j]
				pi.set32(2092, 1)
				nameP = pi.ptr(4704)
				v := votes[r.IntN(len(votes))]
				v.set32(0, kind)
				v.set32(28, pi.u32(2056))
				v.set8(4, uint8(r.IntN(3)))
				voter := cmemAt(unsafe.Pointer(uintptr(cmemAt(unsafe.Pointer(uintptr(cmemAt(unsafe.Pointer(uintptr(a1)), 752).u32(748))), 280).u32(276))), 2068)
				v.set32(8, v.u32(8)|1<<(voter[2064]&31))
			}
			if op == 5 {
				ctest_sub_506D00(a1, nameP)
			} else {
				ctest_sub_506E50(a1, nameP)
			}
		case 7:
			a2 := unit()
			if j := r.IntN(4); r.IntN(2) == 0 && len(votes) > 0 && a2 != 0 {
				// A vote of the voter a2 for the player j, by its name.
				pi := refs[2*j]
				pi.set32(2092, 1)
				nameP = pi.ptr(4704)
				v := votes[r.IntN(len(votes))]
				v.set32(0, uint32(kind))
				v.set32(28, pi.u32(2056))
				voter := cmemAt(unsafe.Pointer(uintptr(cmemAt(unsafe.Pointer(uintptr(cmemAt(unsafe.Pointer(uintptr(a2)), 752).u32(748))), 280).u32(276))), 2068)
				v.set32(8, v.u32(8)|1<<(voter[2064]&31))
			}
			ret = uint32(uintptr(ctest_sub_506B80(kind, a2, nameP)))
		case 8:
			ret = uint32(ctest_nox_xxx_netSendVote_506840(int32(r.IntN(4))))
		default:
			ret = uint32(ctest_sub_507190([]int32{255, 0, 1, 3}[r.IntN(4)], int8(r.IntN(2))))
		}
		// The votes (of the given ones, or new ones), and the messages.
		var list testMems
		for p := head.u32(0); p != 0 && len(list) < 20; p = cmemAt(unsafe.Pointer(uintptr(p)), 52).u32(44) {
			list = append(list, cmemAt(unsafe.Pointer(uintptr(p)), 52))
		}
		var msgs testMems
		for p := msgHead.u32(0); p != 0 && len(msgs) < 40; p = cmemAt(unsafe.Pointer(uintptr(p)), 416).u32(408) {
			msgs = append(msgs, cmemAt(unsafe.Pointer(uintptr(p)), 416))
		}
		all := append(append(append(testMems{}, list...), units...), refs...)
		res = append(res, all.ref(ret), wordsRefs(list, all), freeOrder(h, votes), seqs.clone())
		// (The messages, of their data as bytes, and of their pointers at 404 as refs: words of
		// their data can be in the addresses of their blocks.)
		for _, m := range msgs {
			res = append(res, m[:404].clone(), msgs.ref(m.u32(404)), msgs.ref(m.u32(408)), msgs.ref(m.u32(412)))
		}
		for _, u := range units {
			res = append(res, u.u32(8))
		}
	}
	require.Equal(t, "43f1e9e7dfad21f80568884f1dbb330b7ac89901", hashResults(res...))
}
