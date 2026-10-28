package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that free polygons, protections, buffers of fonts and lists of
// dialogs, allocate subtiles and the mapgen grid, and delete journal quests by patterns. The
// expected values are those of the original C code.

func TestPolygonsAndAnglesReset(t *testing.T) {
	flag := cvar(ctestvar_dword_5d4594_1305788()).restored(t)
	polys := cmemmap(0x5D4594, 552368, 255*140).restored(t)
	angles := cmemmap(0x5D4594, 535872, 552240-535872).restored(t)
	misc := cmemmap(0x5D4594, 588072, 8).restored(t)
	head := cvar(ctestvar_dword_5d4594_588068()).restored(t)
	nextAngle := cvar(ctestvar_nox_xxx_polygonNextAngle_587000_60356()).restored(t)
	nextIdx := cvar(ctestvar_nox_xxx_polygonNextIdx_587000_60352()).restored(t)
	var res []any
	for seed := uint64(0); seed < 4; seed++ {
		r := newTestRand(seed)
		for i := range polys {
			polys[i] = uint8(r.Uint32())
		}
		for i := 0; i < 255; i++ {
			polys.set32(140*i, 0)
			polys.set32(140*i+108, 0)
		}
		for i := range angles {
			angles[i] = uint8(r.Uint32())
		}
		for i := range misc {
			misc[i] = 0xEE
		}
		misc.set32(4, 0)
		head.set32(0, 0)
		for i := 0; i < int(seed); i++ {
			m := newOwned(12)
			m.set32(8, head.u32(0))
			head.setPtr(0, m)
		}
		nextAngle.set32(0, 33)
		nextIdx.set32(0, 44)
		flag.set32(0, uint32(seed%2)*0x77)
		p := ctest_sub_49FF20()
		res = append(res, p == nil, flag.u32(0), polys.clone(), angles.clone(), misc.clone(), head.u32(0) == 0,
			nextAngle.u32(0), nextIdx.u32(0))
		if seed%2 == 0 {
			for head.u32(0) != 0 {
				m := cmemAt(unsafe.Pointer(uintptr(head.u32(0))), 12)
				head.set32(0, m.u32(8))
				ctestFree(m.ptr(0))
			}
		}
	}
	misc.set32(4, 0)
	head.set32(0, 0)
	require.Nil(t, ctest_sub_421B10())
	res = append(res, misc.clone())
	require.Equal(t, "8078216e69b80d385ca75d7b306c86a3fd269226", hashResults(res...))
}

// protections are the indexes in s of the list at dword_5d4594_2516344.
func protections(head cmem, s []cmem, live []bool) []int {
	var res []int
	for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 16).u32(8) {
		k := -1
		for i, m := range s {
			if live[i] && uint32(m.addr(0)) == p {
				k = i
			}
		}
		res = append(res, k)
	}
	return res
}

func TestProtectionsFree(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	tail := cvar(ctestvar_dword_5d4594_2516352()).restored(t)
	sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	cnt := cmemmap(0x587000, 311204, 2).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		n := r.IntN(6)
		s := make([]cmem, n)
		live := make([]bool, n)
		for i := range s {
			s[i] = newOwned(16)
			s[i].set32(0, uint32(r.IntN(8)))
			s[i].set32(4, r.Uint32())
			live[i] = true
		}
		for i := range s {
			if i > 0 {
				s[i].setPtr(12, s[i-1])
			}
			if i+1 < n {
				s[i].setPtr(8, s[i+1])
			}
		}
		head.setPtr(0, nil)
		tail.setPtr(0, nil)
		if n > 0 {
			head.setPtr(0, s[0])
			tail.setPtr(0, s[n-1])
		}
		sum.set32(0, r.Uint32())
		key.set32(0, uint32(r.IntN(4)))
		cnt.set16(0, uint16(10+n))
		for k := 0; k < r.IntN(6); k++ {
			a1 := int32(r.IntN(8))
			var found = -1
			for i := range s {
				if found < 0 && live[i] && s[i].u32(0) == uint32(a1)^key.u32(0) {
					found = i
				}
			}
			// The first one of the list with the key is removed.
			res = append(res, ctest_sub_56F510(a1), found)
			for i := range s {
				if live[i] && !contains(protectionsAll(head), uint32(s[i].addr(0))) {
					live[i] = false
				}
			}
			res = append(res, protections(head, s, live), tail.u32(0) == 0, sum.u32(0), cnt.u16(0))
		}
		res = append(res, ctest_sub_56F3B0() == nil, head.u32(0), tail.u32(0), sum.u32(0), key.u32(0), cnt.u16(0))
	}
	require.Equal(t, "0f01a6e5da4affe835d26f3b97a7348d42fb7af9", hashResults(res...))
}

// protectionsAll are the addresses of the list at dword_5d4594_2516344.
func protectionsAll(head cmem) []uint32 {
	var res []uint32
	for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 16).u32(8) {
		res = append(res, p)
	}
	return res
}

func contains(s []uint32, v uint32) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestSubtilePool(t *testing.T) {
	free := cvar(ctestvar_dword_5d4594_588084()).restored(t)
	var res []any
	// Free tiles of the test first.
	a, b := newCmem(t, 20), newCmem(t, 20)
	for i := range a {
		a[i], b[i] = 0xEE, 0xEE
	}
	a.setPtr(16, b)
	b.setPtr(16, nil)
	free.setPtr(0, a)
	mems := testMems{a, b}
	for k := 0; k < 2; k++ {
		p := ctest_nox_xxx_tileListAddNewSubtile_422160(int32(k), 2, 3, -4)
		res = append(res, mems.ref(uint32(uintptr(p))), free.u32(0) == 0)
	}
	res = append(res, mems.words())
	// Then pools of 10.
	var pools []cmem
	for k := 0; k < 23; k++ {
		if free.u32(0) == 0 {
			p := ctest_nox_xxx_tileListAddNewSubtile_422160(int32(k), int32(k*2), -1, 0x12345678)
			pool := cmemAt(p, 200)
			pools = append(pools, pool)
		} else {
			ctest_nox_xxx_tileListAddNewSubtile_422160(int32(k), int32(k*2), -1, 0x12345678)
		}
		res = append(res, testMems(pools).ref(free.u32(0)))
	}
	res = append(res, testMems(pools).words())
	for _, p := range pools {
		ctestFree(p.ptr(0))
	}
	require.Equal(t, "ad4890959ef788cccdbf8f6dce159dac95e47e46", hashResults(res...))
}

func TestMapgenGridAlloc(t *testing.T) {
	grid := cvar(ctestvar_dword_5d4594_2487532()).restored(t)
	half := cvar(ctestvar_dword_5d4594_2487536()).restored(t)
	size := cvar(ctestvar_dword_5d4594_2487540()).restored(t)
	var res []any
	for _, n := range []int32{0, 1, 2, 5} {
		a1 := newCmem(t, 72)
		a1.set32(68, uint32(n))
		grid.set32(0, 0x1234)
		res = append(res, ctest_sub_520EA0(a1.addr(0)), half.u32(0), size.u32(0))
		m := int(2*n + 1)
		rows := cmemAt(unsafe.Pointer(uintptr(grid.u32(0))), 4*m)
		for i := 0; i < m; i++ {
			row := cmemAt(unsafe.Pointer(uintptr(rows.u32(4*i))), 20*m)
			res = append(res, row.clone())
			ctestFree(row.ptr(0))
		}
		ctestFree(rows.ptr(0))
	}
	// A size that cannot be allocated.
	a1 := newCmem(t, 72)
	a1.set32(68, 0xFFFFFFFF)
	grid.set32(0, 0x1234)
	res = append(res, ctest_sub_520EA0(a1.addr(0)), half.u32(0), size.u32(0), grid.u32(0))
	require.Equal(t, "ba0b6caa27176ccde63f76ff7cfafa71c3c75f69", hashResults(res...))
}

func TestFontBuffersFree(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_741332()).restored(t)
	var res []any
	for seed := uint64(0); seed < 40; seed++ {
		r := newTestRand(seed)
		a1 := newCmem(t, 4*146)
		for i := range a1 {
			a1[i] = uint8(r.Uint32())
		}
		var last cmem
		for i := 134; i <= 144; i++ {
			a1.set32(4*i, 0)
			if r.IntN(2) == 0 {
				continue
			}
			if i == 134 {
				n := r.IntN(4)
				arr := newOwned(4 * 4)
				for k := 0; k < n; k++ {
					if r.IntN(3) != 0 {
						arr.setPtr(4*k, newOwned(8))
					}
				}
				cnt.set32(0, uint32(n))
				a1.setPtr(4*i, arr)
				continue
			}
			m := newOwned(8)
			a1.setPtr(4*i, m)
			if i == 143 {
				last = m
			}
		}
		p := uint32(uintptr(ctest_sub_4289D0(a1.ptr(0))))
		res = append(res, last != nil && p == uint32(last.addr(0)), p == 0, a1.clone(), cnt.u32(0))
	}
	require.Equal(t, "b765acc49cf7345e79aa314c2e9728a48d6f10e2", hashResults(res...))
}

func TestJournalQuestsDelete(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	buf := cmemmap(0x5D4594, 1570140, 132).restored(t)
	mapName := cmemmap(0x5D4594, 1570008, 132).restored(t)
	sep := cmemmap(0x587000, 217952, 2).restored(t)
	sep2 := cmemmap(0x587000, 217960, 2).restored(t)
	sep.set8(0, ':')
	sep.set8(1, 0)
	sep2.set8(0, ':')
	sep2.set8(1, 0)
	for i := range mapName {
		mapName[i] = 0
	}
	copy(mapName, "Estate")
	names := []string{"Estate:Key", "estate:keyring", "Estate:Door", "Other:Key", "War:Key", "Estate:Ring", "estate:BigKey",
		"Estate:Keys", "Estate:BigKeys", "Estate_:BigKey"}
	patterns := []string{"*:*", "Estate:*", "estate:k*", "*Key", "*:Key", "Estate:*Key", "Other:*y", "Key", "Door",
		"War:Key", "Nothing:*", "*ring", "Estate:K*y", "Estate:B*", "x*", "Nothing", "Estate:*y"}
	var res []any
	for k, pat := range append(patterns, patterns...) {
		for i := range buf {
			buf[i] = 0xEE
		}
		head.set32(0, 0)
		q := &journalQuests{ids: make(map[uint32]int)}
		// The patterns again, with no quests.
		if k < len(patterns) {
			for _, n := range names {
				ctest_nox_xxx_journalQuestSet_500540(newCstr(t, n).ptr(0), 1)
			}
		}
		before := q.list(head)
		p := uint32(uintptr(ctest_sub_5007E0(newCstr(t, pat).ptr(0))))
		var ret any = p
		if _, ok := q.ids[p]; ok {
			ret = q.id(p)
		}
		res = append(res, pat, before, ret, q.list(head), buf.clone())
		for head.u32(0) != 0 {
			ctest_sub_500790(unsafe.Pointer(uintptr(head.u32(0))))
		}
	}
	// (The separator of sub_5009B0 is not the one of nox_xxx_scriptGetJournal_5005E0.)
	sep2.set8(0, '#')
	for _, a := range []string{"a:b", "ab", ""} {
		for i := range buf {
			buf[i] = 0xEE
		}
		res = append(res, ctest_sub_5009B0(newCstr(t, a).ptr(0)), buf.clone())
	}
	require.Equal(t, "993721bbb1683730de47cd8015547ee6f43a2f4b", hashResults(res...))
}

func TestDialogListsFree(t *testing.T) {
	list1 := cvar(ctestvar_dword_5d4594_531648()).restored(t)
	g52 := cvar(ctestvar_dword_5d4594_531652()).restored(t)
	g56 := cvar(ctestvar_dword_5d4594_531656()).restored(t)
	list2 := cvar(ctestvar_dword_5d4594_529316()).restored(t)
	g32 := cvar(ctestvar_dword_5d4594_529332()).restored(t)
	g36 := cvar(ctestvar_dword_5d4594_529336()).restored(t)
	g40 := cvar(ctestvar_dword_5d4594_529340()).restored(t)
	state := cvar(ctestvar_dword_5d4594_527988()).restored(t)
	tbl := cmemmap(0x587000, 58132+16*7, 8).restored(t)
	var res []any
	for seed := uint64(0); seed < 30; seed++ {
		r := newTestRand(seed)
		list1.set32(0, 0)
		for i := 0; i < r.IntN(4); i++ {
			m := newOwned(24)
			if r.IntN(2) == 0 {
				m.setPtr(0, newOwned(8))
			}
			m.set32(20, list1.u32(0))
			list1.setPtr(0, m)
		}
		var outer []cmem
		list2.set32(0, 0)
		for i := 0; i < r.IntN(4); i++ {
			o := newCmem(t, 40)
			for k := range o {
				o[k] = 0xEE
			}
			o.set32(28, 0)
			for j := 0; j < r.IntN(3); j++ {
				m := newOwned(44)
				if r.IntN(2) == 0 {
					m.setPtr(0, newOwned(8))
				}
				m.set32(40, o.u32(28))
				o.setPtr(28, m)
			}
			o.set32(36, list2.u32(0))
			list2.setPtr(0, o)
			outer = append(outer, o)
		}
		for _, g := range []cmem{g52, g56, g32, g36, g40} {
			g.set32(0, 0xEE)
		}
		// (At 23, both calls would add, and the second would call sub_41E300.)
		arr := newCmem(t, 48)
		tbl.setPtr(0, arr)
		tbl.set32(4, uint32(r.IntN(22)))
		state.set32(0, []uint32{0, 7, 3}[r.IntN(3)])
		res = append(res, ctest_sub_41F4B0(), list1.u32(0), g52.u32(0), g56.u32(0), arr.clone(), tbl.u32(4))
		res = append(res, ctest_sub_41EC30(), g32.u32(0), g36.u32(0), g40.u32(0), arr.clone(), tbl.u32(4))
		for _, o := range outer {
			res = append(res, testMems(outer).ref(o.u32(36)), o.clone()[:36])
		}
	}
	require.Equal(t, "2fd58301f10daf6bc4135eefb796e3ffc1da57a2", hashResults(res...))
}
