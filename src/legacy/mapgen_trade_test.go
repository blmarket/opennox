package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of audio samples, trades and map generation (GAME3_1.c, GAME4_1.c,
// GAME4_2.c and server__system__trade.c). The expected values are those of the original C code.

// newTestSampleCache is an audio sample cache with up to 3 sample entries (of 84 bytes, after a
// word for their free list) in its list, each with up to 2 data chunks (of 24 bytes, after a word).
func newTestSampleCache(t *testing.T, r interface{ IntN(int) int }) (mems testMems, entries []cmem) {
	cache, free4, free8 := newCmem(t, 28), newCmem(t, 4), newCmem(t, 4)
	cache.setPtr(4, free4)
	cache.setPtr(8, free8)
	free4.set32(0, 0xEE)
	ctest_nox_common_list_clear_425760(cache.ptr(12))
	mems = testMems{cache, free4, free8}
	for i := 0; i < r.IntN(4); i++ {
		e := newCmem(t, 88)
		e.set32(4+8, uint32(i+1))
		if r.IntN(5) == 0 {
			e.set32(4+8, uint32(e.addr(4)))
		}
		e.set32(4+12, uint32(r.IntN(2)))
		e.setPtr(4+52, cache)
		ctest_nox_common_list_clear_425760(e.ptr(4 + 32))
		mems = append(mems, e)
		for j := 0; j < r.IntN(3); j++ {
			c := newCmem(t, 28)
			c.set32(4+8, uint32(j+1))
			c.set32(4+20, 0xEE)
			ctest_sub_425900(e.ptr(4+32), c.ptr(4))
			mems = append(mems, c)
		}
		if r.IntN(4) != 0 {
			ctest_sub_425900(cache.ptr(12), e.ptr(4))
		} else {
			ctest_nox_common_list_clear_425760(e.ptr(4))
		}
		entries = append(entries, e)
	}
	return mems, entries
}

func TestSampleCacheFree(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		mems, entries := newTestSampleCache(t, r)
		res = append(res, ctest_sub_4BD600(mems[0].ptr(0)), mems.words())
		if len(entries) > 0 {
			e := entries[r.IntN(len(entries))]
			res = append(res, mems.ref(uint32(ctest_sub_4BD690(e.addr(4)))), mems.words())
		}
	}
	require.Equal(t, "c4f5d172b8f8587332599f3c9465563d3531724a", hashResults(res...))
}

func TestSub4BDB90(t *testing.T) {
	var res []any
	v := newCmem(t, 312)
	ctest_sub_4BDB90(v.ptr(0), nil)
	require.Equal(t, make([]byte, 312), []byte(v))
	for k := 0; k < 4; k++ {
		for i := range v {
			v[i] = byte(i)
		}
		a2, it := newCmem(t, 24), newCmem(t, 24)
		a2.set32(0, 0x11)
		a2.set32(4, 0x22)
		it.set32(12, 0x33)
		it.set32(16, 0x44)
		switch k {
		case 1:
			a2.setPtr(8, it)
			it.setPtr(8, it)
		case 2:
			a2.setPtr(8, it)
			it.set32(8, 5)
		case 3:
			a2.setPtr(8, it)
			it.set32(16, 0xFFFFFFFF)
		}
		ctest_sub_4BDB90(v.ptr(0), a2.ptr(0))
		mems := testMems{v, a2, it}
		res = append(res, mems.words())
	}
	require.Equal(t, "aaf45b6e9c92a0b66f1dba7a22579885105e0f27", hashResults(res...))
}

func TestTradeSetPlayer(t *testing.T) {
	var res []any
	for _, class := range []uint32{0, 4, 0xFB, 0xFFFFFFFF} {
		for k := 0; k < 3; k++ {
			s, other := newCmem(t, 64), newCmem(t, 64)
			obj, ud := newObject(t), newCmem(t, 284)
			obj.set32(8, class)
			obj.setPtr(748, ud)
			switch k {
			case 1:
				ud.setPtr(280, s)
			case 2:
				ud.setPtr(280, other)
			}
			mems := testMems{s, other, obj, ud}
			s.set32(0, 7)
			res = append(res, mems.ref(uint32(ctest_sub_50F490(s.ptr(0), obj.addr(0)))), mems.words())
			s.set32(0, 7)
			res = append(res, mems.ref(uint32(uintptr(ctest_nox_xxx_tradeSetPlayer_50F370(s.ptr(0), obj.addr(0))))), mems.words())
		}
	}
	require.Equal(t, "967dbd6a6c81272e0af6d2ebbb3f9d5d6f4ce7c8", hashResults(res...))
}

func TestTradeItems(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		s := newCmem(t, 64)
		mems := testMems{s}
		var items [2][]cmem
		for p := 0; p < 2; p++ {
			gold, cnt := newObject(t), newCmem(t, 4)
			gold.setPtr(692, cnt)
			cnt.set32(0, []uint32{0, 10, 0xFFFFFFF0}[r.IntN(3)])
			s.setPtr(48+4*p, gold)
			var prev cmem
			for i := 0; i < r.IntN(4); i++ {
				ti, it := newCmem(t, 16), newObject(t)
				ti.setPtr(0, it)
				ti.set32(4, []uint32{1, 100, 0x7FFFFFFF, 0xFFFFFFFF}[r.IntN(4)])
				it.set32(36, uint32(r.IntN(4)))
				if prev == nil {
					s.setPtr(32+4*p, ti)
				} else {
					prev.setPtr(8, ti)
				}
				prev = ti
				items[p] = append(items[p], ti)
				mems = append(mems, ti, it)
			}
		}
		s.set32(8, uint32(r.IntN(2)+1))
		res = append(res, ctest_sub_50FD20(s.ptr(0), 1), ctest_sub_50FD20(s.ptr(0), 2))
		code := int32(r.IntN(5))
		for p := 0; p < 2; p++ {
			var first cmem
			if len(items[p]) > 0 {
				first = items[p][0]
			}
			res = append(res, mems.ref(uint32(uintptr(ctest_sub_50FFE0(ptrOf(first), code)))))
		}

		// The shop items of the trade session of a player.
		pl, ud := newObject(t), newCmem(t, 284)
		pl.setPtr(748, ud)
		if r.IntN(4) != 0 {
			ud.setPtr(280, s)
		}
		if r.IntN(4) != 0 {
			s.set32(20, s.u32(32+4*r.IntN(2)))
		}
		res = append(res, mems.ref(uint32(ctest_sub_510DE0(pl.addr(0), code))))
	}
	require.Nil(t, ctest_sub_50FFE0(nil, 0))
	require.Equal(t, "deb65c6988f5539f67c24df71a499866482356ac", hashResults(res...))
}

// newTestDecors is a list of up to 4 map generation decors, at a1[0] of the settings a1.
func newTestDecors(t *testing.T, r interface{ IntN(int) int }) (a1 cmem, decors []cmem) {
	a1 = newCmem(t, 32)
	for i := range a1 {
		a1[i] = 0xEE
	}
	a1.set32(0, 0)
	for i := 0; i < r.IntN(5); i++ {
		d := newCmem(t, 224)
		d.set8(64, []uint8{0, 1, 2, 4, 8, 0x10, 0x20, 0x40, 0x3F, 0xFF, uint8(r.IntN(256))}[r.IntN(11)])
		d.set8(65, []uint8{0, 1, 2, 255}[r.IntN(4)])
		d.set8(66, 7)
		d.set32(72, []uint32{0, 1, 5, 0x80000000, 0xFFFFFFFF}[r.IntN(5)])
		if i == 0 {
			a1.setPtr(0, d)
		} else {
			decors[i-1].setPtr(220, d)
		}
		decors = append(decors, d)
	}
	return a1, decors
}

func TestMapgenCheckSettings(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		a1, decors := newTestDecors(t, r)
		mems := append(testMems{a1}, decors...)
		res = append(res, ctest_nox_xxx_mapgenCheckSettings_520AD0(a1.ptr(0)), mems.words())
	}
	require.Equal(t, "455c9dc1d9c2b546ea588dfe06a2cf714fa081db", hashResults(res...))
}

func TestMapGenDecorChkLimit(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		a1, decors := newTestDecors(t, r)
		for i := 1; i < 8; i++ {
			a1.set32(4*i, uint32(r.IntN(10)))
		}
		var d cmem
		if len(decors) > 0 && r.IntN(4) != 0 {
			d = decors[r.IntN(len(decors))]
		} else {
			d = newCmem(t, 224)
			d.set8(64, uint8(r.IntN(256)))
			d.set8(65, uint8(r.IntN(3)))
			d.set32(72, uint32(r.IntN(10)))
		}
		mems := append(testMems{a1, d}, decors...)
		alone := len(decors) == 1 && &decors[0][0] == &d[0]
		ret := ctest_nox_xxx_mapGenDecorChkLimit_524220(a1.ptr(0), d.ptr(0))
		if alone && d[65] == 0 && d[66] == 1 {
			// The last of its limit, alone in the list: the low byte of its address.
			require.Equal(t, int8(d.addr(0)), ret)
			ret = -128
		}
		res = append(res, ret, mems.words())
	}
	require.Equal(t, "f2c6038eb2d06d7cadcd312ff6c5fda4a423e0e0", hashResults(res...))
}

func TestMapgenRooms(t *testing.T) {
	require.Nil(t, ctest_sub_521720(nil))
	room, next := newCmem(t, 376), newCmem(t, 376)
	room.setPtr(56, next)
	require.Equal(t, next.ptr(0), ctest_sub_521720(room.ptr(0)))
	require.Nil(t, ctest_sub_521720(next.ptr(0)))

	var res []int32
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		room := newCmem(t, 376)
		var rooms []cmem
		for k := 0; k < 3; k++ {
			o := newCmem(t, 376)
			o.set32(0, uint32(k))
			rooms = append(rooms, o)
		}
		for i := 0; i < 32; i++ {
			if r.IntN(3) != 0 {
				room.setPtr(88+4*i, rooms[r.IntN(3)])
			}
		}
		a2 := r.IntN(4)
		cnt := r.IntN(9)
		if r.IntN(5) == 0 {
			cnt = r.IntN(32 - 8*a2 + 1)
		}
		room.set8(216+a2, uint8(cnt))
		res = append(res, ctest_sub_5218B0(room.ptr(0), int32(a2)))
	}
	require.Equal(t, "4ac5ee5031880baae05ea03f734c398839706935", hashResults(res))
}
