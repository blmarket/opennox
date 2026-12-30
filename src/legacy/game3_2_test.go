package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME3_2.c. The expected values are those of the original C code.

// newCstr allocates s as a C string, freed at the end of the test.
func newCstr(t testing.TB, s string) cmem {
	m := newCmem(t, len(s)+1)
	copy(m, s)
	return m
}

func TestSub4CE340(t *testing.T) {
	d := newCmem(t, ctestDrawableSize)
	d.set16(104, 0xFFF0)
	d.set8(432, 0x20)
	require.Equal(t, int32(1), ctest_sub_4CE340(0, d.addr(0)))
	require.Equal(t, uint16(0x10), d.u16(104))
}

func TestSub4D0CC0(t *testing.T) {
	ctest_sub_4D0CC0(nil)
	for _, c := range []struct{ in, exp string }{
		{"", ""},
		{"abc", "abc"},
		{"ab\r\ncd", "ab"},
		{"ab\ncd\re", "ab"},
		{"ab\rcd\nef", "ab"},
		{"\n", ""},
	} {
		s := newCstr(t, c.in)
		ctest_sub_4D0CC0(s.ptr(0))
		n := 0
		for s[n] != 0 {
			n++
		}
		require.Equal(t, c.exp, string(s[:n]), "%q", c.in)
	}
}

func TestSub4D3C80(t *testing.T) {
	var res []any
	m := newCmem(t, 32)
	vals := []uint32{0, 1, 2, 5, 0xFFFFFFFF, 0xFFFFFFFE, 0x80000000, 0x7FFFFFFF}
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 8; i++ {
			if seed%2 == 0 {
				m.set32(4*i, vals[r.IntN(len(vals))])
			} else {
				m.set32(4*i, uint32(r.IntN(9)-4))
			}
		}
		require.Equal(t, m.ptr(0), ctest_sub_4D3C80(m.ptr(0)))
		res = append(res, m.clone())
	}
	require.Equal(t, "213e81c1ffc10af5b824ef54db02b14c2940e46a", hashResults(res...))
}

func TestSub4D3FF0(t *testing.T) {
	var res []int32
	for a1 := int32(-2); a1 <= 10; a1++ {
		res = append(res, ctest_sub_4D3FF0(a1))
	}
	require.Equal(t, []int32{-1, -1, 3, 0, 1, 6, -1, 2, 7, 8, 5, -1, -1}, res)
}

// newTestPlayerUnit is a unit with its player info.
func newTestPlayerUnit(t *testing.T) (obj, ud, pl cmem) {
	require.GreaterOrEqual(t, ctestPlayerSize, 4796)
	obj, ud, pl = newObject(t), newCmem(t, 2200), newCmem(t, ctestPlayerSize)
	obj.setPtr(748, ud)
	ud.setPtr(276, pl)
	return obj, ud, pl
}

func TestPlayerStats(t *testing.T) {
	obj, _, pl := newTestPlayerUnit(t)
	for _, flags := range []uint8{0, 0x20, 0xDF, 0xFF} {
		for _, v := range []uint32{0, 1, 2} {
			for i := 4652; i < 4700; i += 4 {
				pl.set32(i, 100+uint32(i))
			}
			pl.set32(4692, 0xF00)
			pl.set32(4792, v)
			obj.set8(16, flags)
			counted := flags&0x20 == 0

			p := ctest_sub_4D60E0(obj.addr(0))
			if !counted {
				require.Equal(t, obj.ptr(0), p)
			} else {
				require.Equal(t, pl.ptr(0), p)
			}
			exp := uint32(4752)
			if counted && v == 1 {
				exp++
			}
			require.Equal(t, exp, pl.u32(4652))

			for _, c := range []struct {
				fnc  func(int32) int32
				off  int
				flag uint32
			}{
				{ctest_sub_4D6130, 4660, 2},
				{ctest_sub_4D6170, 4664, 4},
				{func(a1 int32) int32 { ctest_sub_4D61B0(a1); return -1 }, 4668, 8},
				{ctest_sub_4D61F0, 4672, 0x10},
			} {
				before := pl.u32(c.off)
				r := c.fnc(obj.addr(0))
				if !counted {
					require.Equal(t, before, pl.u32(c.off))
					if r != -1 {
						require.Equal(t, obj.addr(0), r)
					}
					continue
				}
				require.Equal(t, before+1, pl.u32(c.off))
				require.NotZero(t, pl.u32(4692)&c.flag)
				if r != -1 {
					require.Equal(t, pl.addr(0), r)
				}
			}
			if counted {
				require.Equal(t, uint32(100+4676+1), pl.u32(4676))
				if v == 1 {
					require.Equal(t, uint32(0xF1F), pl.u32(4692))
				} else {
					require.Equal(t, uint32(0xF1E), pl.u32(4692))
				}
			}
		}
	}
	require.Equal(t, int32(0), ctest_sub_4D6130(0))
	require.Equal(t, int32(0), ctest_sub_4D6170(0))
	ctest_sub_4D61B0(0)
	require.Equal(t, int32(0), ctest_sub_4D61F0(0))
}

func TestChangeScore(t *testing.T) {
	obj, _, pl := newTestPlayerUnit(t)
	pl.set32(2136, 10)
	obj.set32(8, 2)
	require.Equal(t, obj.addr(0), ctest_nox_xxx_changeScore_4D8E90(obj.addr(0), 5))
	require.Equal(t, obj.addr(0), ctest_nox_xxx_playerSubLessons_4D8EC0(obj.addr(0), 5))
	require.Equal(t, uint32(10), pl.u32(2136))
	obj.set32(8, 4)
	require.Equal(t, pl.addr(0), ctest_nox_xxx_changeScore_4D8E90(obj.addr(0), 5))
	require.Equal(t, uint32(15), pl.u32(2136))
	require.Equal(t, pl.addr(0), ctest_nox_xxx_playerSubLessons_4D8EC0(obj.addr(0), 20))
	require.Equal(t, uint32(0xFFFFFFFB), pl.u32(2136))
}

func TestFindByName(t *testing.T) {
	names := []string{"", "Foo", "a:Bar", "x:y:z", "Bar", ":", "Fo", "Foo:"}
	queries := []string{"", "Foo", "Bar", "a:Bar", "y:z", "x:y:z", "Fo", "Zed", ":", "Fa", "Bx"}
	var res []int
	for seed := uint64(0); seed < 60; seed++ {
		r := newTestRand(seed)
		// An object and its inventory, with or without names.
		var objs []cmem
		for i := 0; i < 1+r.IntN(5); i++ {
			o := newObject(t)
			if j := r.IntN(len(names) + 1); j < len(names) {
				o.setPtr(0, newCstr(t, names[j]))
			}
			if i > 1 {
				objs[i-1].setPtr(496, o)
			} else if i == 1 {
				objs[0].setPtr(504, o)
			}
			objs = append(objs, o)
		}
		index := func(p int32) int {
			for i, o := range objs {
				if o.addr(0) == p {
					return i
				}
			}
			require.Zero(t, p)
			return -1
		}
		for _, q := range queries {
			s := newCstr(t, q)
			res = append(res, index(ctest_sub_4DA5C0(objs[0].addr(0), s.ptr(0))))
			res = append(res, index(ctest_sub_4DA660(objs[0].addr(0), s.ptr(0))))
		}
	}
	require.Equal(t, "b19c11d640ad53d6051b91146e45cbb5640536fb", hashResults(res))
}

func TestNetNewPlayerMakePacket(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 8; seed++ {
		r := newTestRand(seed)
		pl := newCmem(t, ctestPlayerSize)
		for i := range pl {
			pl[i] = byte(r.Uint32())
		}
		// The name, at 2096.
		n := r.IntN(12)
		for i := 0; i < n; i++ {
			pl[2096+i] = 'a' + byte(r.IntN(26))
		}
		pl[2096+n] = 0
		pl.set8(3676, uint8(2+seed%3))
		buf := newCmem(t, 140)
		for i := range buf {
			buf[i] = 0xEE
		}
		ctest_nox_xxx_netNewPlayerMakePacket_4DDA90(buf.ptr(0), (*nox_playerInfo)(pl.ptr(0)))
		res = append(res, buf.clone())
	}
	require.Equal(t, "142f69c6cf64d43acc027ab585a4a691c46b306b", hashResults(res...))
}

func TestModifEffects(t *testing.T) {
	m := newCmem(t, 100)
	out := newCmem(t, 4)
	for _, v := range []uint32{0, 1, 2, 0x80000000, 0x3F800000} {
		m.set32(96, v)
		exp := int32(0)
		if v >= 1 {
			exp = 1
		}
		out.set32(0, 7)
		require.Equal(t, exp, ctest_nox_xxx_inversionEffect_4E03D0((*spellEffectArg)(intPtr(m.addr(0))), 1, 2, 3, 4, out.ptr(0)))
		require.Equal(t, uint32(exp), out.u32(0))
		out.set32(0, 7)
		require.Equal(t, 1-exp, ctest_nox_xxx_gripEffect_4E0480((*spellEffectArg)(intPtr(m.addr(0))), 1, 2, 3, 4, out.ptr(0)))
		require.Equal(t, uint32(1-exp), out.u32(0))
	}
}

func TestSub4E1400(t *testing.T) {
	var res []int32
	a1 := newObject(t)
	a2 := newObject(t)
	ud := newCmem(t, 100)
	a2.setPtr(736, ud)
	bitCombos([]uint32{2, 4, 0x100}, func(v8 uint32) {
		bitCombos([]uint32{0x10, 0x20}, func(v12 uint32) {
			a1.set32(8, v8)
			a1.set32(12, v12)
			res = append(res, ctest_sub_4E1400((*server.Object)(intPtr(a1.addr(0))), nil))
		})
	})
	bitCombos([]uint32{2, 0x1000, 0x1000000, 0x100}, func(v8 uint32) {
		bitCombos([]uint32{0x10000, 0x4000000, 0x2, 0x80, 0x8000000}, func(v12 uint32) {
			for _, f := range []uint8{0, 2} {
				a2.set32(8, v8)
				a2.set32(12, v12)
				ud.set8(96, f)
				res = append(res, ctest_sub_4E1400((*server.Object)(intPtr(a1.addr(0))), (*server.Object)(a2.ptr(0))))
			}
		})
	})
	require.Equal(t, "35ceb5966dedab08394868485ea9e5c1234a57cf", hashResults(res))

	require.Equal(t, int32(0), ctest_sub_4E1470(nil))
	for _, c := range []struct {
		v8, v12 uint32
		exp     int32
	}{{0x1000000, 0x4000, 1}, {0x1000000, 0xFFFFBFFF, 0}, {0xFEFFFFFF, 0x4000, 0}, {0xFFFFFFFF, 0xFFFFFFFF, 1}} {
		a1.set32(8, c.v8)
		a1.set32(12, c.v12)
		require.Equal(t, c.exp, ctest_sub_4E1470((*server.Object)(intPtr(a1.addr(0)))))
	}
	require.Equal(t, int32(0), ctest_sub_4E14A0())
}

func TestItemApplyDefendEffect2(t *testing.T) {
	var res []any
	ctestCallback6Log()
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		unit := newObject(t)
		mems := testMems{unit}
		var prev cmem
		for i := 0; i < r.IntN(4); i++ {
			it, mods := newObject(t), newCmem(t, 16)
			it.set32(16, []uint32{0, 0x100, 0xFFFFFEFF, 0xFFFFFFFF}[r.IntN(4)])
			it.setPtr(692, mods)
			mems = append(mems, it, mods)
			for k := 0; k < 2; k++ {
				if r.IntN(3) == 0 {
					continue
				}
				m := newCmem(t, 80)
				if r.IntN(3) != 0 {
					m.set32(76, uint32(uintptr(ctestCallback6())))
				}
				mods.setPtr(8+4*k, m)
				mems = append(mems, m)
			}
			if prev == nil {
				unit.setPtr(504, it)
			} else {
				prev.setPtr(496, it)
			}
			prev = it
		}
		a4 := newCmem(t, 4)
		a4.set32(0, uint32(r.IntN(100)))
		ret := ctest_nox_xxx_itemApplyDefendEffect2_4E1320(unit.addr(0), int32(r.IntN(10)), int32(r.IntN(10)), a4.ptr(0), int32(r.IntN(10)))
		var log [][7]uint32
		for _, c := range ctestCallback6Log() {
			var e [7]uint32
			for j, v := range c {
				e[j] = mems.ref(uint32(v))
			}
			log = append(log, e)
		}
		res = append(res, mems.ref(uint32(ret)), a4.u32(0), log)
	}
	require.Equal(t, "71f3dc471b718bf515fa9a225619cb9d02c0bad4", hashResults(res...))
}
