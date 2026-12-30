package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME3.c, GAME2_3.c, GameEx.c, GAME1.c, client__draw__magicdrw.c,
// client__draw__parse__parse.c and server__system__server.c. The expected values are those of the
// original C code.

func TestGame3ConstFuncs(t *testing.T) {
	require.Equal(t, int32(1), ctest_nox_thing_drain_mana_draw())
	ctest_nullsub_25(1)
}

func TestSub4A2830(t *testing.T) {
	var res []uint32
	m := newCmem(t, 8)
	for _, a1 := range []int32{-1 << 31, -100, 0, 100, 315, 316, 317, 500, 501, 1 << 20} {
		for _, a2 := range []int32{-1 << 31, -100, 0, 46, 47, 48, 270, 271, 272, 1 << 20} {
			require.Equal(t, m.ptr(0), ctest_sub_4A2830(a1, a2, m.ptr(0)))
			res = append(res, m.u32(0), m.u32(4))
		}
	}
	require.Equal(t, "e1e4953db6dcdc2f00107c54dd7368b417ec73e1", hashResults(res))
}

func TestSub4A4800(t *testing.T) {
	var res []int32
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		m := newCmem(t, 56)
		ents := newCmem(t, 524*8)
		for i := 0; i < 8; i++ {
			ents.set32(524*i, uint32(r.IntN(20)-5))
		}
		m.setPtr(24, ents)
		m.set16(44, uint16(r.IntN(8)-1))
		m.set16(54, uint16(r.IntN(24)-6))
		res = append(res, ctest_sub_4A4800((*gui.ScrollListBoxData)(intPtr(m.addr(0)))))
	}
	require.Equal(t, "6af34a40662ede87ead671e93c984f3f4731fdde", hashResults(res))
}

func TestSub48D4F0(t *testing.T) {
	var res []int32
	r := newTestRand(1)
	for _, a1 := range []uint16{0, 1, 5000, 9999, 10000, 10001, 30000, 55535, 55536, 65535} {
		for _, a2 := range []uint16{0, 1, 5000, 9999, 10000, 10001, 30000, 55535, 55536, 65534, 65535} {
			res = append(res, ctest_sub_48D4F0(a1, a2))
		}
		for _, d := range []int{-10001, -10000, -9999, -1, 0, 1} {
			res = append(res, ctest_sub_48D4F0(a1, uint16(int(a1)+d)))
		}
	}
	for i := 0; i < 5000; i++ {
		res = append(res, ctest_sub_48D4F0(uint16(r.Uint32()), uint16(r.Uint32())))
	}
	require.Equal(t, "d7d040afffbddd9e0cd18c86d326803de9e390eb", hashResults(res))
}

func TestSub49E3C0(t *testing.T) {
	var res []any
	for _, a3 := range []int32{-5, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 13, 15} {
		m := newCmem(t, 20)
		for i := range m {
			m[i] = 0xEE
		}
		ctest_sub_49E3C0(m.ptr(0), 0x12345678, uint32(a3))
		res = append(res, m.clone())
	}
	require.Equal(t, "c589e3575eacb761e88cf580b23bd77d24efa51a", hashResults(res...))
}

func TestGameEx(t *testing.T) {
	obj, _, pl := newTestPlayerUnit(t)
	for _, v := range []uint8{0, 1, 2, 0xFF} {
		pl.set8(2251, v)
		require.Equal(t, int8(v), ctest_getPlayerClassFromObjPtr((*server.Object)(intPtr(obj.addr(0)))))
	}
	var res []int32
	for a1 := int32(-31); a1 <= 40; a1++ {
		res = append(res, ctest_getFlagValueFromFlagIndex(a1))
	}
	require.Equal(t, "c52a014b4ba7768181f1cb55b3a0f11b015519c0", hashResults(res))
}

func TestSub413F60(t *testing.T) {
	a, b := newCmem(t, 84), newCmem(t, 84)
	for _, c := range [][2]uint32{{5, 5}, {7, 5}, {5, 7}, {0, 0x80000000}, {0xFFFFFFFF, 1}} {
		a.set32(80, c[0])
		b.set32(80, c[1])
		require.Equal(t, int32(c[0]-c[1]), ctest_sub_413F60(a.ptr(0), b.ptr(0)))
	}
}

func TestAnimationKind(t *testing.T) {
	for _, c := range []struct {
		s   string
		exp int32
	}{
		{"OneShot", 0}, {"OneShotRemove", 1}, {"Loop", 2}, {"LoopAndFade", 3}, {"Random", 4}, {"Slave", 5},
		{"", 0}, {"slave", 0}, {"Loo", 0}, {"LoopX", 0}, {"Slaves", 0},
	} {
		require.Equal(t, c.exp, ctest_get_animation_kind_id_44B4C0(newCstr(t, c.s).ptr(0)), c.s)
	}
}
