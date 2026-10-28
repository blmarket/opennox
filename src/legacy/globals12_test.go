package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that allocate and free (with the C heap) buffers, lists of polygon
// points, wall secrets, journal quests, walls and units, and images of edges. The expected values
// are those of the original C code.

func TestFreeBuffers(t *testing.T) {
	p1 := cvar(ctestvar_ptr_5D4594_754088()).restored(t)
	p2 := cvar(ctestvar_ptr_5D4594_754092()).restored(t)
	b3 := cvar(ctestvar_dword_5d4594_1193348()).restored(t)
	b4 := cvar(ctestvar_dword_5d4594_1599616()).restored(t)
	b5 := cvar(ctestvar_dword_5d4594_826036()).restored(t)
	arr := cmemmap(0x5D4594, 826040, 16).restored(t)
	var res []any
	for k := 0; k < 4; k++ {
		p1.setPtr(0, nil)
		p2.setPtr(0, nil)
		if k&1 != 0 {
			p1.setPtr(0, newOwned(16))
		}
		if k&2 != 0 {
			p2.setPtr(0, newOwned(16))
		}
		ctest_sub_42EDC0()
		res = append(res, p1.u32(0), p2.u32(0))

		b3.setPtr(0, nil)
		if k&1 != 0 {
			b3.setPtr(0, newOwned(4))
		}
		res = append(res, ctest_sub_488BA0(), b3.u32(0))

		var m cmem
		if k&1 != 0 {
			m = newOwned(8)
		}
		b4.setPtr(0, m)
		r := ctest_sub_505060()
		res = append(res, m != nil && uint32(uintptr(r)) == uint32(m.addr(0)), r == nil, b4.u32(0))

		b5.setPtr(0, nil)
		if k&1 != 0 {
			b5.setPtr(0, newOwned(8))
		}
		for i := range arr {
			arr[i] = 0xEE
		}
		res = append(res, uint32(uintptr(ctest_sub_446490(int32(k)))), b5.u32(0), arr.clone())
	}
	b3.set32(0, 0x1234)
	require.Equal(t, int32(1), ctest_sub_488B60())
	require.NotEqual(t, uint32(0x1234), b3.u32(0))
	require.NotZero(t, b3.u32(0))
	p := unsafe.Pointer(uintptr(b3.u32(0)))
	require.Equal(t, uint32(0), cmemAt(p, 4).u32(0))
	ctestFree(p)
	require.Equal(t, "836ebaa7926173a8cc74a24311c57d52567d704c", hashResults(res...))
}

// polygonPoints are the points (ind, file_ind) of the list at dword_5d4594_588068.
func polygonPoints(head cmem) [][2]uint32 {
	var res [][2]uint32
	for p := unsafe.Pointer(uintptr(head.u32(0))); p != nil; {
		m := cmemAt(p, 12)
		res = append(res, [2]uint32{m.u32(0), m.u32(4)})
		p = unsafe.Pointer(uintptr(m.u32(8)))
	}
	return res
}

func TestPolygonAnglesSet(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_588068()).restored(t)
	next := cvar(ctestvar_nox_xxx_polygonNextAngle_587000_60356()).restored(t)
	angles := cmemmap(0x5D4594, 535844, 16*1000).restored(t)
	var res []any
	for seed := uint64(0); seed < 50; seed++ {
		r := newTestRand(seed)
		head.set32(0, 0)
		next.set32(0, uint32(r.IntN(20)))
		for i := range angles {
			angles[i] = 0xEE
		}
		for k := 0; k < r.IntN(8); k++ {
			if r.IntN(3) == 0 {
				p := ctest_sub_420C40(int32(r.IntN(100)), int32(r.IntN(100)))
				res = append(res, uint32(uintptr(p)) == head.u32(0))
				continue
			}
			a3 := uint32(r.IntN(30))
			if r.IntN(5) == 0 {
				a3 = uint32(r.IntN(1000))
			}
			a4 := []int32{0, 0, 5, -3}[r.IntN(4)]
			p := ctest_nox_xxx_polygonSetAngle_420D40(int32(r.Uint32()), int32(r.Uint32()), a3, a4)
			res = append(res, uint32(uintptr(p))-uint32(angles.addr(0)), next.u32(0))
		}
		res = append(res, polygonPoints(head), angles.clone())
		res = append(res, ctest_sub_420C70() == nil, head.u32(0))
	}
	require.Equal(t, "aa668e8c0e722bcad5e621c6db48b09d20b1e2fb", hashResults(res...))
}

func TestPolygonsReset(t *testing.T) {
	polys := cmemmap(0x5D4594, 552368, 255*140).restored(t)
	owns := cmemmap(0x5D4594, 588076, 4).restored(t)
	next := cvar(ctestvar_nox_xxx_polygonNextIdx_587000_60352()).restored(t)
	var res []any
	for seed := uint64(0); seed < 6; seed++ {
		r := newTestRand(seed)
		for i := range polys {
			polys[i] = uint8(r.Uint32())
		}
		own := seed%2 == 0
		owns.set32(0, 0)
		if own {
			owns.set32(0, uint32(1+r.IntN(5)))
		}
		next.set32(0, 77)
		var last uint32
		for i := 0; i < 255; i++ {
			for _, off := range []int{0, 108} {
				var v uint32
				switch r.IntN(3) {
				case 1:
					if own {
						v = uint32(newOwned(8).addr(0))
					} else {
						v = 0x100 + uint32(i)
					}
				case 2:
					// (The values of the first page cannot be Go pointers, which the Go code
					// cannot return to C.)
					if !own {
						v = 1 + uint32(r.IntN(0xFFE))
					}
				}
				polys.set32(140*i+off, v)
				if i == 254 && off == 108 {
					last = v
				}
			}
		}
		p := uint32(uintptr(ctest_sub_421430()))
		res = append(res, p == last, p == 0, polys.clone(), owns.u32(0), next.u32(0))
	}
	require.Equal(t, "b93f7841387718606abc04375a2aa5fad846acde", hashResults(res...))
}

// wallSecrets are the indexes in s (of the live ones) of the list at dword_5d4594_251560 (-1 for
// others).
func wallSecrets(head cmem, s []cmem, live []bool) []int {
	var res []int
	for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 4).u32(0) {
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

func TestWallSecretsFree(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_251560()).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		n := r.IntN(6)
		s := make([]cmem, n)
		for i := range s {
			s[i] = newOwned(32)
			s[i].set32(4, uint32(i))
		}
		head.setPtr(0, nil)
		for i := n - 1; i >= 0; i-- {
			s[i].setPtr(0, cmem(nil))
			if i+1 < n {
				s[i].setPtr(0, s[i+1])
			}
		}
		if n > 0 {
			head.setPtr(0, s[0])
		}
		live := make([]bool, n)
		for i := range live {
			live[i] = true
		}
		for k := 0; k < r.IntN(5); k++ {
			if n == 0 || r.IntN(4) == 0 {
				other := newCmem(t, 32)
				res = append(res, uint32(uintptr(ctest_sub_4107A0(other.ptr(0)))))
				continue
			}
			i := r.IntN(n)
			if !live[i] {
				continue
			}
			live[i] = false
			p := ctest_sub_4107A0(s[i].ptr(0))
			res = append(res, uint32(uintptr(p)) == uint32(s[i].addr(0)))
		}
		res = append(res, wallSecrets(head, s, live))
		res = append(res, ctest_sub_410730() == nil, head.u32(0))
	}
	require.Equal(t, "b0443a29f4e03c44a784a7d626559c410d1c74ca", hashResults(res...))
}

// journalQuests are the quests of the list at dword_5d4594_1570272 (with ids for their addresses).
type journalQuests struct {
	ids  map[uint32]int
	next int
}

func (q *journalQuests) id(p uint32) int {
	if p == 0 {
		return -1
	}
	if _, ok := q.ids[p]; !ok {
		q.ids[p] = q.next
		q.next++
	}
	return q.ids[p]
}

func (q *journalQuests) list(head cmem) []any {
	var res []any
	for p := head.u32(0); p != 0; {
		m := cmemAt(unsafe.Pointer(uintptr(p)), 148)
		name := m[:132]
		if i := indexByte(name, 0); i >= 0 {
			name = name[:i]
		}
		res = append(res, q.id(p), string(name), m.u32(132), m.u32(136), q.id(m.u32(144)))
		p = m.u32(140)
	}
	return res
}

func indexByte(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
}

func TestJournalQuestsSet(t *testing.T) {
	head := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	cmemmap(0x5D4594, 1570140, 132).restored(t)
	names := []string{"a:b", "A:B", "map:quest", "x:y", "Map:Other"}
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		head.set32(0, 0)
		q := &journalQuests{ids: make(map[uint32]int)}
		for k := 0; k < 1+r.IntN(10); k++ {
			switch r.IntN(4) {
			case 0, 1:
				name := newCstr(t, names[r.IntN(len(names))])
				p := ctest_nox_xxx_journalQuestSet_500540(name.ptr(0), int32(r.IntN(100)))
				res = append(res, q.id(uint32(uintptr(p))))
			case 2:
				name := newCstr(t, names[r.IntN(len(names))])
				p := ctest_nox_xxx_journalQuestSetBool_5006B0(name.ptr(0), int32(r.IntN(2)))
				res = append(res, q.id(uint32(uintptr(p))))
			case 3:
				var ps []uint32
				for p := head.u32(0); p != 0; p = cmemAt(unsafe.Pointer(uintptr(p)), 148).u32(140) {
					ps = append(ps, p)
				}
				if len(ps) == 0 {
					continue
				}
				p := ps[r.IntN(len(ps))]
				res = append(res, q.id(p))
				ctest_sub_500790(unsafe.Pointer(uintptr(p)))
				delete(q.ids, p)
			}
			res = append(res, q.list(head))
		}
		for head.u32(0) != 0 {
			p := head.u32(0)
			ctest_sub_500790(unsafe.Pointer(uintptr(p)))
			delete(q.ids, p)
		}
	}
	require.Equal(t, "3aa8195e749180f9b0fe276889ad566a18971ee9", hashResults(res...))
}

func TestWallAndUnitLists(t *testing.T) {
	walls := cvar(ctestvar_dword_5d4594_1599532()).restored(t)
	units := cvar(ctestvar_dword_5d4594_1599540()).restored(t)
	var res []any
	for seed := uint64(0); seed < 30; seed++ {
		r := newTestRand(seed)
		walls.set32(0, 0)
		var nodes []uint32
		for k := 0; k < r.IntN(5); k++ {
			p := uint32(uintptr(ctest_sub_504290(int8(r.Uint32()), int8(r.Uint32()))))
			res = append(res, p == walls.u32(0))
			nodes = append(nodes, p)
		}
		for i := len(nodes) - 1; i >= 0; i-- {
			n := cmemAt(unsafe.Pointer(uintptr(nodes[i])), 12)
			var prev, next uint32
			if i+1 < len(nodes) {
				prev = nodes[i+1]
			}
			if i > 0 {
				next = nodes[i-1]
			}
			w := cmemAt(unsafe.Pointer(uintptr(n.u32(0))), 36)
			res = append(res, n.u32(4) == next, n.u32(8) == prev, w.clone())
			ctestFree(w.ptr(0))
			ctestFree(n.ptr(0))
		}

		units.set32(0, 0)
		var objs testMems
		nodes = nil
		for k := 0; k < r.IntN(5); k++ {
			o := newObject(t)
			o.set32(ctestObjectNext, 0xEE)
			o.set32(ctestObjectPrev, 0xEE)
			objs = append(objs, o)
			p := uint32(uintptr(ctest_nox_xxx_unitAddToList_5048A0(o.addr(0))))
			res = append(res, p == units.u32(0))
			nodes = append(nodes, p)
		}
		for i := len(nodes) - 1; i >= 0; i-- {
			n := cmemAt(unsafe.Pointer(uintptr(nodes[i])), 12)
			var prev, next uint32
			if i+1 < len(nodes) {
				prev = nodes[i+1]
			}
			if i > 0 {
				next = nodes[i-1]
			}
			res = append(res, objs.ref(n.u32(0)), n.u32(4) == next, n.u32(8) == prev)
			ctestFree(n.ptr(0))
		}
		for _, o := range objs {
			res = append(res, objs.ref(o.u32(ctestObjectNext)), objs.ref(o.u32(ctestObjectPrev)))
		}
	}
	require.Equal(t, "e105d75402ece222e3bd12eab5337abccc91f451", hashResults(res...))
}

func TestFreeEdgeImages(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_251572()).restored(t)
	edges := cmemmap(0x85B3FC, 28644, 60*64).restored(t)
	var res []any
	for _, n := range []int32{-1, 0, 1, 3, 64} {
		for i := range edges {
			edges[i] = 0xEE
		}
		for i := 0; i < 64; i++ {
			switch {
			case i >= int(n) || i%3 == 1:
				edges.set32(60*i+32, 0)
			default:
				edges.setPtr(60*i+32, newOwned(8))
			}
			if i >= int(n) && i%3 == 0 {
				edges.set32(60*i+32, 0x1234)
			}
		}
		cnt.set32(0, uint32(n))
		res = append(res, ctest_sub_485F30(), cnt.u32(0), edges.clone())
	}
	require.Equal(t, "8b330e58b80bf65e944a62792982af9c2a5c455f", hashResults(res...))
}
