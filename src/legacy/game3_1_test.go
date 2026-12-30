package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME3_1.c. The expected values are those of the original C code.

func TestGame31ConstFuncs(t *testing.T) {
	require.Equal(t, int32(1), ctest_nox_xxx_updDrawMonsterGen_4BC920())
	require.Equal(t, int32(1), ctest_sub_4BDDA0())
	require.Equal(t, int32(1), ctest_sub_4BE320())
	require.Equal(t, int32(1), ctest_sub_4C24A0())
	require.Equal(t, int32(0), ctest_sub_4C2BD0())
	require.Equal(t, int32(1), ctest_sub_4C2BE0())
	require.Equal(t, int32(1), ctest_nox_xxx_updDrawUndeadKiller_4CCCF0())
}

func TestSub4BC720(t *testing.T) {
	d := newCmem(t, ctestDrawableSize)
	typ := newCmem(t, 64)
	d.setPtr(304, typ)
	for _, c := range [][2]uint8{{0, 0}, {3, 0}, {0, 7}, {5, 9}, {255, 255}} {
		typ.set8(27, c[0])
		typ.set8(32, c[1])
		require.Equal(t, typ.addr(0), ctest_sub_4BC720(d.addr(0)))
		require.Equal(t, uint32(c[0])*(uint32(c[1])+1), d.u32(432))
	}
}

func TestSub4BD2E0(t *testing.T) {
	// A free list of 3 chunks: each starts with the next.
	head := newCmem(t, 4)
	chunks := []cmem{newCmem(t, 16), newCmem(t, 16), newCmem(t, 16)}
	head.setPtr(0, chunks[0])
	chunks[0].setPtr(0, chunks[1])
	chunks[1].setPtr(0, chunks[2])
	for _, c := range chunks {
		require.Equal(t, c.ptr(4), ctest_sub_4BD2E0(head.ptr(0)))
	}
	require.Nil(t, ctest_sub_4BD2E0(head.ptr(0)))
	require.Equal(t, uint32(0), head.u32(0))

	// And back.
	for i := len(chunks) - 1; i >= 0; i-- {
		require.Equal(t, chunks[i].addr(0), ctest_sub_4BD300(head.ptr(0), chunks[i].addr(4)))
		require.Equal(t, uint32(chunks[i].addr(0)), head.u32(0))
	}
	require.Equal(t, uint32(chunks[1].addr(0)), chunks[0].u32(0))
	require.Equal(t, uint32(chunks[2].addr(0)), chunks[1].u32(0))
	require.Equal(t, uint32(0), chunks[2].u32(0))
}

func TestSub4BD420(t *testing.T) {
	cache := newCmem(t, 28)
	list := cache.addr(12)
	// An empty list.
	cache.set32(12, uint32(list))
	require.Nil(t, ctest_sub_4BD420((*nox_audio_sample_cache_t)(cache.ptr(0)), 1))

	var items []cmem
	for i := 0; i < 5; i++ {
		it := newCmem(t, 24)
		it.set32(16, uint32(i%3))
		it.set32(20, uint32(i%2))
		items = append(items, it)
	}
	for i, it := range items {
		if i+1 < len(items) {
			it.setPtr(0, items[i+1])
		} else {
			it.set32(0, uint32(list))
		}
	}
	cache.setPtr(12, items[0])
	// Items: (0,0), (1,1), (2,0), (0,1), (1,0).
	for _, c := range []struct {
		a2  int32
		exp int
	}{{0, 3}, {1, 1}, {2, -1}, {3, -1}} {
		p := ctest_sub_4BD420((*nox_audio_sample_cache_t)(cache.ptr(0)), c.a2)
		if c.exp < 0 {
			require.Nil(t, p, "%d", c.a2)
		} else {
			require.Equal(t, items[c.exp].ptr(0), p, "%d", c.a2)
		}
	}
}

func TestSub4BD650(t *testing.T) {
	m := newCmem(t, 32)
	require.Equal(t, m.addr(0), ctest_sub_4BD650(m.addr(0)))
	require.Equal(t, uint32(1), m.u32(12))
	require.Equal(t, m.addr(0), ctest_sub_4BD650(m.addr(0)))
	require.Equal(t, int32(2), ctest_sub_4BD680((*refCountRec)(intPtr(m.addr(0)))))
	require.Equal(t, int32(1), ctest_sub_4BD660((*refCountRec)(intPtr(m.addr(0)))))
	require.Equal(t, int32(0), ctest_sub_4BD660((*refCountRec)(intPtr(m.addr(0)))))
	require.Equal(t, int32(-1), ctest_sub_4BD660((*refCountRec)(intPtr(m.addr(0)))))
	require.Equal(t, uint32(0), m.u32(12))
	m.set32(12, 0x80000000)
	require.Equal(t, int32(0x7FFFFFFF), ctest_sub_4BD660((*refCountRec)(intPtr(m.addr(0)))))
	require.Equal(t, uint32(0x7FFFFFFF), m.u32(12))
	m.set32(12, 0x80000005)
	require.Equal(t, int32(-0x7FFFFFFC), ctest_sub_4BD660((*refCountRec)(intPtr(m.addr(0)))))
	require.Equal(t, uint32(0), m.u32(12))
	require.Equal(t, m.addr(24), ctest_sub_4BD710(m.addr(0)))
}

func TestSub4BDB20(t *testing.T) {
	m := newCmem(t, 128)
	m.set32(124, 0xFFFFFF00)
	require.Equal(t, m.addr(0), ctest_sub_4BDB20(m.addr(0)))
	require.Equal(t, uint32(0xFFFFFF10), m.u32(124))
	m.set32(124, 0xFFFFFFFF)
	require.Equal(t, m.addr(0), ctest_sub_4BDB30(m.addr(0)))
	require.Equal(t, uint32(0xFFFFFFEF), m.u32(124))

	m.set32(4, 1)
	m.set32(8, 2)
	m.set32(12, 3)
	require.Equal(t, m.addr(0), ctest_sub_4BDC00(m.addr(0)))
	require.Equal(t, []uint32{0, 0, 3}, []uint32{m.u32(4), m.u32(8), m.u32(12)})
	m.set32(8, 2)
	require.Equal(t, m.addr(0), ctest_sub_4C3210(m.addr(0)))
	require.Equal(t, []uint32{0, 0, 3}, []uint32{m.u32(4), m.u32(8), m.u32(12)})
}

func TestTradeList(t *testing.T) {
	var res []any
	m := newCmem(t, 140)
	for seed := uint64(0); seed < 64; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 32; i++ {
			m.set32(8+4*i, uint32(r.IntN(40)))
		}
		m.set32(4, uint32(r.IntN(2)))
		m.set32(136, 0xAAAAAAAA)
		a2 := int32(r.IntN(40))
		if seed < 4 {
			// At the ends of the list.
			m.set32(8+4*(30+int(seed%2)), uint32(a2+100))
			a2 += 100
		}
		res = append(res, ctest_sub_4C1760((*shopGridSlot281)(intPtr(m.addr(0))), a2))
		res = append(res, ctest_sub_4C1710((*shopGridSlot281)(intPtr(m.addr(0))), a2), m[4:140].clone())
	}
	require.Equal(t, "933b49cd38a3877806dbcfb297157c96747d0078", hashResults(res...))
}

func TestSub4C18E0(t *testing.T) {
	var res []int32
	obj := newCmem(t, 128)
	a2 := newCmem(t, 8)
	a2.setPtr(0, obj)
	for _, v1 := range []uint32{0, 1} {
		for _, v108 := range []uint32{5, 6} {
			bitCombos([]uint32{0x1000, 0x1000000, 0x2000000, 0x10000000, 1}, func(v112 uint32) {
				a2.set32(4, v1)
				obj.set32(108, v108)
				obj.set32(112, v112)
				res = append(res, ctest_sub_4C18E0(5, a2.ptr(0)))
			})
		}
	}
	require.Equal(t, "84fde9689db05c228d6d0f41d810db6324e5c5ad", hashResults(res))
}

func TestSub4CAF80(t *testing.T) {
	m := newCmem(t, 64)
	for _, c := range []struct {
		a2, a3 int32
		set    bool
	}{
		{16416, 0, true}, {16416, 50, true}, {16416, 100, true},
		{16416, -1, false}, {16416, 101, false}, {16415, 50, false},
	} {
		m.set32(32, 0xDEAD)
		require.Equal(t, int32(0), ctest_sub_4CAF80(m.addr(0), c.a2, c.a3, 7))
		exp := uint32(0xDEAD)
		if c.set {
			exp = uint32(c.a3)
		}
		require.Equal(t, exp, m.u32(32))
	}
}
