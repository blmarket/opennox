package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/interp"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME2_2.c, and the empty ones of common__object__modifier.c. The
// expected values are those of the original C code.

func TestGame22ConstFuncs(t *testing.T) {
	require.Equal(t, int32(1), ctest_sub_479D00())
	ctest_nullsub_22()
	ctest_nullsub_36()
	ctest_nullsub_38()
	ctest_nullsub_39()
	ctest_nullsub_40()
	ctest_nullsub_41()
	ctest_nullsub_42()
	ctest_nullsub_43()
	ctest_nullsub_44()
}

func TestSub4794D0(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 64; seed++ {
		r := newTestRand(seed)
		m := newCmem(t, 140)
		for i := 0; i < 32; i++ {
			m.set32(8+4*i, uint32(r.IntN(40)))
		}
		m.set32(136, 0xAAAAAAAA)
		a2 := int32(r.IntN(40))
		if seed < 4 {
			m.set32(8+4*(30+int(seed%2)), uint32(a2+100))
			a2 += 100
		}
		res = append(res, ctest_sub_4794D0((*shopGridSlot281)(intPtr(m.addr(0))), a2), m.clone())
	}
	require.Equal(t, "8cf26d7d28204a6ef312d7ae8ae1d6789b828bbb", hashResults(res...))
}

func TestColor565(t *testing.T) {
	var res []any
	rgb := newCmem(t, 4)
	c := newCmem(t, 4)
	for v := 0; v < 0x10000; v += 7 {
		c.set16(0, uint16(v))
		c[2] = 0xEE
		rgb.set32(0, 0xEEEEEEEE)
		require.Equal(t, c.ptr(0), ctest_sub_480220(rgb.ptr(0), c.ptr(0)))
		res = append(res, rgb.u32(0))
	}
	for i := 0; i < 3000; i++ {
		rgb.set32(0, uint32(i)*0x9E3779B1)
		c.set32(0, 0xEEEEEEEE)
		require.Equal(t, c.ptr(0), ctest_sub_480250(rgb.ptr(0), c.ptr(0)))
		res = append(res, c.u32(0))
	}
	require.Equal(t, "eee594c685ff9bef2d7eb94aefc6b86f605c0557", hashResults(res...))
}

func TestSpriteChangeLightColor(t *testing.T) {
	m := newCmem(t, 32)
	m.set32(4, 0x77)
	require.Equal(t, m.ptr(0), ctest_nox_xxx_spriteChangeLightColor_484BE0(m.ptr(0), 1, -2, 3))
	require.Equal(t, []uint32{2, 0x77, 0, 0, 1, 0xFFFFFFFE, 3, 0}, []uint32{m.u32(0), m.u32(4), m.u32(8), m.u32(12), m.u32(16), m.u32(20), m.u32(24), m.u32(28)})
}

func TestAudioSample(t *testing.T) {
	var res []int32
	m := newCmem(t, 64)
	for _, v := range []uint32{0, 0x10000, 0x7FFF0000, 0xFFFF0000, 0x12345678} {
		for _, a2 := range []int32{-100, -1, 0, 1, 50, 100, 1 << 20} {
			m.set32(36, v)
			res = append(res, ctest_sub_486640((*interp.TimerGroup)(m.ptr(0)), a2))
		}
	}
	m.set32(0, 1000)
	for _, a2 := range []int32{-1, 0, 2} {
		res = append(res, ctest_sub_4866D0(m.ptr(0), a2))
	}
	for _, mode := range []uint32{0, 1, 2} {
		for _, v := range [][3]uint32{{1, 2, 3}, {44100, 2, 16}, {0x10000, 0x10000, 3}, {0xFFFFFFFF, 1, 1}, {7, 1, 1}} {
			m.set32(4, mode)
			m.set32(8, v[0])
			m.set32(12, v[1])
			m.set32(16, v[2])
			res = append(res, ctest_sub_487D00((*AudioFormat)(m.ptr(0))), int32(m.u32(20)))
		}
	}
	require.Equal(t, "db6c410e0eaa554234df64dcd6ecd2e31c28db12", hashResults(res))
	require.Equal(t, m.addr(0), ctest_sub_487D60(m.addr(0)))
	require.Equal(t, uint32(0), m.u32(20))
}

func TestSub487590(t *testing.T) {
	ch := newCmem(t, 96)
	src := newCmem(t, 32)
	for i := range src {
		src[i] = byte(i + 1)
	}
	for i := range ch {
		ch[i] = 0xEE
	}
	require.Equal(t, ch.addr(0), ctest_sub_487590((*nox_audio_channel_t)(ch.ptr(0)), src.ptr(0)))
	require.Equal(t, []byte(src[:28]), []byte(ch[60:88]))
	require.Equal(t, byte(0xEE), ch[59])
	require.Equal(t, byte(0xEE), ch[88])
}
