package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that call functions ported before them (GAME1_1.c, GAME2.c, GAME2_2.c,
// GAME2_3.c, GAME3_3.c, GAME4.c, GAME4_1.c and GAME4_2.c). The expected values are those of the
// original C code.

func TestSub418800(t *testing.T) {
	ctest_sub_418800(nil, nil, 1)
	var res []any
	for _, n := range []int{0, 1, 19, 20, 21, 30} {
		dst := newCmem(t, 80)
		for i := range dst {
			dst[i] = 0xEE
		}
		src := newCmem(t, 2*(n+1))
		for i := 0; i < n; i++ {
			src.set16(2*i, uint16('a'+i))
		}
		ctest_sub_418800(dst.ptr(0), src.ptr(0), int32(-n))
		res = append(res, dst.clone())
	}
	require.Equal(t, "05f7632da16fb0a2b2244d99dc40e1856e4fc447", hashResults(res...))
}

func TestSetOneBitmaskFlagByName(t *testing.T) {
	names := []string{"Fire", "ICE", "shock", "", "Last"}
	list := newCmem(t, 4*(len(names)+1))
	for i, s := range names {
		list.setPtr(4*i, newCstr(t, s))
	}
	mask := newCmem(t, 4)
	for _, c := range []struct {
		name string
		bit  int
	}{{"fire", 0}, {"Ice", 1}, {"SHOCK", 2}, {"", 3}, {"last", 4}, {"Fir", -1}, {"Fires", -1}, {"x", -1}} {
		mask.set32(0, 0x80000000)
		r := ctest_set_one_bitmask_flag_by_name_4239C0(newCstr(t, c.name).ptr(0), mask.ptr(0), list.ptr(0))
		if c.bit < 0 {
			require.Equal(t, int32(0), r, c.name)
			require.Equal(t, uint32(0x80000000), mask.u32(0))
		} else {
			require.Equal(t, int32(1), r, c.name)
			require.Equal(t, uint32(0x80000000)|1<<c.bit, mask.u32(0), c.name)
		}
	}
}

func TestSub425550(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		in := newCmem(t, 16)
		for i := range in {
			in[i] = byte(r.Uint32())
		}
		out := newCmem(t, 24)
		for i := range out {
			out[i] = 0xEE
		}
		n := int32(1 + r.IntN(100))
		res = append(res, ctest_sub_425550(in.ptr(0), out.ptr(0), n), out.clone())
	}
	require.Equal(t, "993000b2311470c1ee5b67cd28b55dae901ab717", hashResults(res...))
}

func TestSub451F90(t *testing.T) {
	var res []any
	for _, n := range []int32{-1, 0, 1, 5, 32} {
		m := newCmem(t, 172)
		var objs []cmem
		for i := 0; i < 32; i++ {
			o := newCmem(t, 16)
			o.set32(12, uint32(i%3))
			m.setPtr(40+4*i, o)
			objs = append(objs, o)
		}
		m.set32(168, uint32(n))
		res = append(res, ctest_sub_451F90((*soundInstance)(intPtr(m.addr(0)))), m.u32(168))
		for i, o := range objs {
			// Whether the object is still there, and its count.
			res = append(res, m.u32(40+4*i) == uint32(o.addr(0)), o.u32(12))
		}
	}
	require.Equal(t, "6060199b7f92727e730da9b99388bb86070753cb", hashResults(res...))
}

func TestListRemoveWrappers(t *testing.T) {
	for _, remove := range []func(*testList, cmem){
		func(l *testList, it cmem) { ctest_sub_487090(it.ptr(0)) },
		func(l *testList, it cmem) { ctest_sub_452190((*soundEvent)(intPtr(it.addr(0) - 112))) },
	} {
		l := newTestList(t, 3, true)
		remove(l, l.items[1])
		require.Equal(t, []int{0, 2}, l.order(t))
		require.Equal(t, uint32(l.items[1].addr(0)), l.items[1].u32(0))
		require.Equal(t, uint32(l.items[1].addr(0)), l.items[1].u32(4))
	}
}

func TestUpdateSpellIcons(t *testing.T) {
	var res []uint32
	for seed := uint64(0); seed < 50; seed++ {
		r := newTestRand(seed)
		m := newCmem(t, 256)
		ents := newCmem(t, 40)
		m.setPtr(204, ents)
		var wins []cmem
		for i := 0; i < 5; i++ {
			ents.set32(8*i, uint32(r.IntN(2)))
			ents.set8(8*i+4, uint8(r.IntN(4)))
			w := newCmem(t, ctestWindowSize)
			w.set32(36, uint32(r.IntN(8)))
			if r.IntN(5) != 0 {
				m.setPtr(232+4*i, w)
			}
			wins = append(wins, w)
		}
		var ret int32
		if seed%2 == 0 {
			ret = ctest_nox_xxx_updateSpellIcons_45DDF0((*quickBar)(intPtr(m.addr(0))))
		} else {
			ret = ctest_nox_xxx_updateSpellIconDir_45DE10(int32(seed%5), (*quickBar)(intPtr(m.addr(0))))
		}
		// The result is a window, or 0.
		ri := uint32(0xFFFF)
		for i, w := range wins {
			if w.addr(0) == ret {
				ri = uint32(i)
			}
		}
		if ret != 0 {
			require.NotEqual(t, uint32(0xFFFF), ri)
		}
		res = append(res, ri)
		for i, w := range wins {
			if m.u32(232+4*i) == 0 {
				res = append(res, 0xFFFF)
			} else {
				res = append(res, w.u32(36))
			}
		}
	}
	require.Equal(t, "7b1f6d5d4e37271884dd965f1dc5e718d40fdb41", hashResults(res))
}

func TestSub486AA0(t *testing.T) {
	var res []any
	base := newCmem(t, 36*4)
	for i := 0; i < 4; i++ {
		base.set32(36*i+24, uint32(1000+i))
		base.set32(36*i+28, uint32(i*5))
		base.set32(36*i+32, uint32(2000+i))
	}
	a1 := newCmem(t, 4)
	a1.setPtr(0, base)
	for a2 := int32(0); a2 < 4; a2++ {
		for _, f := range []uint32{0, 1, 4, 5, 8, 9, 12, 13} {
			base.set32(36*int(a2)+28, f)
			out := newCmem(t, 28)
			res = append(res, ctest_sub_486AA0(a1.ptr(0), a2, (*AudioFormat)(out.ptr(0))), out.clone())
		}
	}
	require.Equal(t, "0a231dc4784c7c652b2ae65d227fa9c2d75f848a", hashResults(res...))
}

func TestSub487C30(t *testing.T) {
	m := newCmem(t, 32)
	for i := range m {
		m[i] = 0xEE
	}
	ctest_sub_487C30(m.ptr(0))
	a := uint32(m.addr(8))
	require.Equal(t, []uint32{0, 0, a, a, a, 0, 0, 0xEEEEEEEE}, []uint32{m.u32(0), m.u32(4), m.u32(8), m.u32(12), m.u32(16), m.u32(20), m.u32(24), m.u32(28)})

	for i := range m {
		m[i] = 0xEE
	}
	require.Equal(t, m.ptr(0), ctest_sub_487D30(m.ptr(0), 5, -6))
	a = uint32(m.addr(0))
	require.Equal(t, []uint32{a, a, 0, 5, 0xFFFFFFFA, 0, 0xEEEEEEEE}, []uint32{m.u32(0), m.u32(4), m.u32(8), m.u32(12), m.u32(16), m.u32(20), m.u32(24)})
}

func TestSub49D1C0(t *testing.T) {
	for _, a3 := range []int32{-5, 0, 3, 6, 9} {
		m := newCmem(t, 16)
		ref := newCmem(t, 16)
		for i := range m {
			m[i], ref[i] = 0xEE, 0xEE
		}
		require.Equal(t, int32(0), ctest_sub_49D1C0(m.ptr(0), 0x11223344, a3))
		ctest_sub_49E3C0(ref.ptr(0), 0x11223344, uint32(a3))
		require.Equal(t, []byte(ref), []byte(m))
	}
}

// testObjects is a set of objects, for the results that are objects.
type testObjects []cmem

func (s testObjects) index(p uintptr) int {
	if p == 0 {
		return -1
	}
	for i, o := range s {
		if uintptr(o.ptr(0)) == p {
			return i
		}
	}
	panic("not an object")
}

func TestObserverFindGoodSlave0(t *testing.T) {
	var res []int
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		pl := newCmem(t, ctestPlayerSize)
		unit := newObject(t)
		objs := testObjects{unit}
		var prev cmem
		for i := 0; i < r.IntN(6); i++ {
			o := newObject(t)
			ud := newCmem(t, 1444)
			o.setPtr(748, ud)
			o.set8(8, uint8(r.IntN(4)))
			ud.set8(1440, uint8(r.IntN(2))*0x80)
			o.set32(16, []uint32{0, 0, 0x20, 0x8000}[r.IntN(4)])
			o.setPtr(508, unit)
			if prev == nil {
				unit.setPtr(516, o)
			} else {
				prev.setPtr(512, o)
			}
			prev = o
			objs = append(objs, o)
		}
		pl.setPtr(2056, unit)
		if len(objs) > 1 && r.IntN(2) == 0 {
			pl.setPtr(3628, objs[1+r.IntN(len(objs)-1)])
		}
		res = append(res, objs.index(uintptr(ctest_nox_xxx_playerObserverFindGoodSlave0_4E6280((*nox_playerInfo)(pl.ptr(0))))))
	}
	require.Equal(t, "adc820c9162a0651c007fde0880a8cf38963f319", hashResults(res))
}

func TestSub4E7EC0(t *testing.T) {
	var res []int32
	require.Equal(t, int32(0), ctest_sub_4E7EC0(nil, (*nox_object_t)(newObject(t).ptr(0))))
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		owner := newObject(t)
		item := newObject(t)
		item.set16(ctestObjectTypInd, uint16(r.IntN(4)))
		var prev cmem
		for i := 0; i < r.IntN(4); i++ {
			it := newObject(t)
			it.set16(4, uint16(r.IntN(4)))
			if prev == nil {
				owner.setPtr(504, it)
			} else {
				prev.setPtr(496, it)
			}
			prev = it
		}
		res = append(res, ctest_sub_4E7EC0((*server.Object)(intPtr(owner.addr(0))), (*nox_object_t)(item.ptr(0))))
	}
	require.Equal(t, int32(0), ctest_sub_4E7EC0((*server.Object)(intPtr(newObject(t).addr(0))), nil))
	require.Equal(t, "b76b043f1e6713eb20fc52804aa6ede0b795932e", hashResults(res))
}

func TestUnitsHaveSameTeam(t *testing.T) {
	var res []int32
	require.Equal(t, int32(0), ctest_nox_xxx_unitsHaveSameTeam_4EC520(nil, (*nox_object_t)(newObject(t).ptr(0))))
	require.Equal(t, int32(0), ctest_nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(newObject(t).ptr(0)), nil))
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		chain := func() []cmem {
			var objs []cmem
			for i := 0; i < 1+r.IntN(3); i++ {
				o := newObject(t)
				o.set8(52, uint8(r.IntN(3)))
				if i > 0 {
					objs[i-1].setPtr(508, o)
				}
				objs = append(objs, o)
			}
			return objs
		}
		a, b := chain(), chain()
		if r.IntN(8) == 0 {
			b[len(b)-1].setPtr(508, a[len(a)-1])
		}
		res = append(res, ctest_nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(a[0].ptr(0)), (*nox_object_t)(b[0].ptr(0))))
	}
	require.Equal(t, "6d1fd10f4ec30aac5d51b3dbda47736edd8aec7e", hashResults(res))
}

func TestPlayerCanAttack(t *testing.T) {
	obj, ud := newTestMonster(t)
	for _, buffs := range []uint32{0, 1 << 25, 0xFDFFFFFF} {
		for _, v := range []uint8{0, 22, 23, 24} {
			obj.set32(340, buffs)
			ud.set8(88, v)
			require.Equal(t, int32(bool2int(buffs&(1<<25) == 0 && v != 23)), ctest_nox_xxx_playerCanAttack_4F9C40((*nox_object_t)(obj.ptr(0))))
		}
	}
}

func TestSub50A040(t *testing.T) {
	var res []int32
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		obj, ud := newTestMonster(t)
		for i := 0; i < 10; i++ {
			ud.set32(552+24*i, uint32(30+r.IntN(20)))
		}
		ud.set8(544, uint8(int8(r.IntN(10)-1)))
		res = append(res, ctest_sub_50A040((*server.Object)(intPtr(obj.addr(0)))))
	}
	require.Equal(t, "7a2455cdba8daaaaa909741ce8f535934204a18e", hashResults(res))
}

func TestSub52E7C0(t *testing.T) {
	var res []int32
	obj, ud := newTestMonster(t)
	for _, v8 := range []uint32{0, 2, 4, 0x400000, 0x400002, 0x400004} {
		for _, v12 := range []uint8{0, 8, 0x10} {
			for _, u := range []uint32{0, 0x20, 0x80} {
				obj.set32(8, v8)
				obj.set8(12, v12)
				ud.set32(0, u)
				ud.set32(4, u)
				ud.set32(1440, u)
				res = append(res, ctest_sub_52E7C0(obj.addr(0)))
			}
		}
	}
	require.Equal(t, "914af8b7dca311ccd678b46848c99ea569231da7", hashResults(res))
}

var _ unsafe.Pointer
