package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME1_1.c. The expected values are those of the original C code.

func TestTeamFields(t *testing.T) {
	m := newCmem(t, 64)
	require.Equal(t, int32(0), ctest_sub_418830(0, 5))
	require.Equal(t, m.addr(0), ctest_sub_418830(m.addr(0), -5))
	require.Equal(t, uint32(0xFFFFFFFB), m.u32(60))

	require.Equal(t, int32(0), ctest_nox_xxx_teamCheckSmth_418C60(nil))
	m.set32(44, 0x1234)
	require.Equal(t, int32(0x1234), ctest_nox_xxx_teamCheckSmth_418C60((*server.Team)(intPtr(m.addr(0)))))

	require.Nil(t, ctest_sub_418C70(nil))
	m.setPtr(0, m)
	require.Equal(t, m.ptr(0), ctest_sub_418C70(m.ptr(0)))

	t2 := newCmem(t, 8)
	require.Equal(t, int32(0), ctest_nox_xxx_servObjectHasTeam_419130(nil))
	require.Equal(t, int32(0), ctest_nox_xxx_servCompareTeams_419150(nil, (*server.ObjectTeam)(intPtr(t2.addr(0)))))
	require.Equal(t, int32(0), ctest_nox_xxx_servCompareTeams_419150((*server.ObjectTeam)(intPtr(t2.addr(0))), nil))
	for _, v1 := range []uint8{0, 1, 2, 0x80} {
		for _, v2 := range []uint8{0, 1, 2, 0x80} {
			m.set8(4, v1)
			t2.set8(4, v2)
			require.Equal(t, int32(bool2int(v1 != 0)), ctest_nox_xxx_servObjectHasTeam_419130((*server.ObjectTeam)(intPtr(m.addr(0)))))
			require.Equal(t, int32(bool2int(v1 != 0 && v1 == v2)), ctest_nox_xxx_servCompareTeams_419150((*server.ObjectTeam)(intPtr(m.addr(0))), (*server.ObjectTeam)(intPtr(t2.addr(0)))))
		}
	}
}

func TestSub422140(t *testing.T) {
	require.Equal(t, int32(0), ctest_sub_422140(0))
	pl := newCmem(t, ctestPlayerSize)
	require.Equal(t, pl.addr(0), ctest_sub_422140(pl.addr(0)))
	require.Equal(t, []uint32{0xDEADFACE, 0xDEADFACE}, []uint32{pl.u32(3660), pl.u32(3664)})
}

func TestMonsterSoundSet(t *testing.T) {
	require.Nil(t, ctest_nox_xxx_monsterGetSoundSet_424300(nil))
	require.Equal(t, int32(0), ctest_nox_xxx_setNPCVoiceSet_424320(nil, 1))
	obj, ud := newTestMonster(t)
	ud.set32(488, 0x4321)
	obj.set32(8, 0xFFFFFFFD)
	require.Nil(t, ctest_nox_xxx_monsterGetSoundSet_424300((*nox_object_t)(obj.ptr(0))))
	require.Equal(t, int32(0), ctest_nox_xxx_setNPCVoiceSet_424320((*server.Object)(intPtr(obj.addr(0))), 0x55))
	require.Equal(t, uint32(0x4321), ud.u32(488))
	obj.set32(8, 2)
	require.Equal(t, uintptr(0x4321), uintptr(ctest_nox_xxx_monsterGetSoundSet_424300((*nox_object_t)(obj.ptr(0)))))
	require.Equal(t, int32(1), ctest_nox_xxx_setNPCVoiceSet_424320((*server.Object)(intPtr(obj.addr(0))), 0x55))
	require.Equal(t, uint32(0x55), ud.u32(488))
}

func TestBitStream(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 40; seed++ {
		r := newTestRand(seed)
		st := newCmem(t, 8)
		buf := newCmem(t, 16)
		for i := range buf {
			buf[i] = 0xEE
		}
		var bits []int8
		for i := 0; i < 1+r.IntN(100); i++ {
			if seed%4 == 0 {
				bits = append(bits, int8(r.Uint32()))
			} else {
				bits = append(bits, int8(r.IntN(2)))
			}
		}
		require.Equal(t, buf.ptr(0), ctest_sub_425500((*bitStream)(intPtr(st.addr(0))), buf.ptr(0), bits[0]))
		for _, b := range bits[1:] {
			res = append(res, ctest_sub_425520(st.addr(0), b))
		}
		res = append(res, buf.clone(), st.u32(0)-uint32(buf.addr(0)), st[4])

		require.Equal(t, int32(buf[0]&1), ctest_sub_4254A0((*bitStream)(intPtr(st.addr(0))), buf.ptr(0)))
		for range bits[1:] {
			res = append(res, ctest_sub_4254C0(st.ptr(0)))
		}
		res = append(res, st.u32(0)-uint32(buf.addr(0)), st[4])
	}
	require.Equal(t, "c75e31ebc9f59cfd9ea290deb8d11a5a55017ea3", hashResults(res...))
}

// testList is a list of nox_list_item_t: a head and items.
type testList struct {
	head  cmem
	items []cmem
}

func newTestList(t *testing.T, n int, clear bool) *testList {
	l := &testList{head: newCmem(t, 12)}
	if clear {
		ctest_nox_common_list_clear_425760((*nox_list_item_t)(l.head.ptr(0)))
		require.Equal(t, []uint32{uint32(l.head.addr(0)), uint32(l.head.addr(0)), uint32(l.head.addr(0))},
			[]uint32{l.head.u32(0), l.head.u32(4), l.head.u32(8)})
	} else {
		l.head.set32(8, 0xEEEE)
		require.Equal(t, l.head.ptr(0), ctest_sub_425770(l.head.ptr(0)))
		require.Equal(t, []uint32{uint32(l.head.addr(0)), uint32(l.head.addr(0)), 0},
			[]uint32{l.head.u32(0), l.head.u32(4), l.head.u32(8)})
	}
	for i := 0; i < n; i++ {
		it := newCmem(t, 12)
		it.set32(8, uint32(i))
		require.Equal(t, it.ptr(0), ctest_sub_425900(l.head.ptr(0), it.ptr(0)))
		l.items = append([]cmem{it}, l.items...)
	}
	return l
}

// order is the indexes (in items) of the list items, from the head on.
func (l *testList) order(t *testing.T) []int {
	var res []int
	for p := l.head.u32(0); p != uint32(l.head.addr(0)); {
		i := l.index(p)
		require.GreaterOrEqual(t, i, 0)
		res = append(res, i)
		p = l.items[i].u32(0)
		require.Less(t, len(res), 100)
	}
	return res
}

func (l *testList) index(p uint32) int {
	if p == uint32(l.head.addr(0)) {
		return -2
	}
	for i, it := range l.items {
		if uint32(it.addr(0)) == p {
			return i
		}
	}
	return -1
}

func TestList(t *testing.T) {
	for _, clear := range []bool{false, true} {
		l := newTestList(t, 5, clear)
		require.Equal(t, []int{0, 1, 2, 3, 4}, l.order(t))
		for _, c := range []struct{ n, exp int32 }{{0, 0}, {1, 1}, {4, 4}, {5, -1}, {6, -1}, {-1, -1}} {
			p := ctest_sub_4258C0(l.head.ptr(0), c.n)
			if c.exp < 0 {
				require.Nil(t, p, "%d", c.n)
			} else {
				require.Equal(t, l.items[c.exp].ptr(0), p, "%d", c.n)
			}
		}
		// The last item, unless it is the head.
		require.Equal(t, l.items[4].addr(0), ctest_sub_425960((*listNode)(intPtr(l.head.addr(0)))))
		l.items[4].set32(8, uint32(l.items[4].addr(0)))
		require.Equal(t, int32(0), ctest_sub_425960((*listNode)(intPtr(l.head.addr(0)))))

		ctest_nox_common_list_remove_425920(l.items[2].ptr(0))
		require.Equal(t, []int{0, 1, 3, 4}, l.order(t))
		require.Equal(t, []uint32{uint32(l.items[2].addr(0)), uint32(l.items[2].addr(0))}, []uint32{l.items[2].u32(0), l.items[2].u32(4)})
		ctest_nox_common_list_remove_425920(l.items[0].ptr(0))
		ctest_nox_common_list_remove_425920(l.items[4].ptr(0))
		require.Equal(t, []int{1, 3}, l.order(t))
		require.Equal(t, uint32(l.items[3].addr(0)), l.head.u32(4))
		require.Equal(t, uint32(l.items[3].addr(0)), l.items[1].u32(0))
		require.Equal(t, uint32(l.items[1].addr(0)), l.items[3].u32(4))
		ctest_nox_common_list_remove_425920(l.items[1].ptr(0))
		ctest_nox_common_list_remove_425920(l.items[3].ptr(0))
		require.Empty(t, l.order(t))
		require.Equal(t, uint32(l.head.addr(0)), l.head.u32(4))
		require.Nil(t, ctest_sub_4258C0(l.head.ptr(0), 0))
		if clear {
			require.Equal(t, int32(0), ctest_sub_425960((*listNode)(intPtr(l.head.addr(0)))))
		} else {
			require.Equal(t, l.head.addr(0), ctest_sub_425960((*listNode)(intPtr(l.head.addr(0)))))
		}
	}
}

func TestJournalUpdateEntry(t *testing.T) {
	pl := newCmem(t, ctestPlayerSize)
	q := newCstr(t, "Quest")
	require.Equal(t, int32(0), ctest_nox_xxx_journalUpdateEntry_4276B0((*nox_playerInfo)(pl.ptr(0)), q.ptr(0), 3))
	var ents []cmem
	for i, name := range []string{"Que", "Quest2", "Quest", "Quest"} {
		e := newCmem(t, 76)
		copy(e, name)
		e.set16(72, 0x1111)
		if i == 0 {
			pl.setPtr(3644, e)
		} else {
			ents[i-1].setPtr(64, e)
		}
		ents = append(ents, e)
	}
	require.Equal(t, ents[2].addr(0), ctest_nox_xxx_journalUpdateEntry_4276B0((*nox_playerInfo)(pl.ptr(0)), q.ptr(0), -2))
	require.Equal(t, []uint16{0x1111, 0x1111, 0xFFFE, 0x1111}, []uint16{ents[0].u16(72), ents[1].u16(72), ents[2].u16(72), ents[3].u16(72)})
	require.Equal(t, int32(0), ctest_nox_xxx_journalUpdateEntry_4276B0((*nox_playerInfo)(pl.ptr(0)), newCstr(t, "Ques").ptr(0), 3))
}
