package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME2.c. The expected values are those of the original C code.

func TestGame2ConstFuncs(t *testing.T) {
	require.Equal(t, int32(1), ctest_sub_44E8D0())
	require.Equal(t, int32(1), ctest_nox_xxx_book_45BD30(3, 4))
	require.Equal(t, int32(1), ctest_nox_xxx_quickbarButtonBookDraw_45EF30())
	require.Equal(t, int32(0), ctest_sub_45EF40())
}

func TestGame2WndProcs(t *testing.T) {
	var res []int32
	for a2 := int32(-1); a2 <= 25; a2++ {
		res = append(res, ctest_nox_xxx_wndProc_44E6E0(1, a2, 2, 3), ctest_nox_xxx_quickbar_45F8D0(1, a2, 2, 3))
	}
	require.Equal(t, "42818445bb0e57040472715809f7a970ac659b1d", hashResults(res))
}

func TestSub450960(t *testing.T) {
	a, b := newCmem(t, 16), newCmem(t, 16)
	for _, c := range []struct {
		v1, v2 uint32
		exp    int32
	}{{5, 5, 0}, {4, 5, 1}, {5, 4, -1}, {0x80000000, 1, -1}, {1, 0x80000000, 1}} {
		a.set32(12, c.v1)
		b.set32(12, c.v2)
		require.Equal(t, c.exp, ctest_sub_450960(a.ptr(0), b.ptr(0)), "%x %x", c.v1, c.v2)
	}
}

func TestSub4526D0(t *testing.T) {
	a, b := newCmem(t, 160), newCmem(t, 32)
	a.setPtr(152, b)
	require.Equal(t, int32(0), ctest_sub_4526D0((*nox_audio_voice_t)(intPtr(a.addr(0)))))
	require.Equal(t, uint32(4), b.u32(28))
}

func TestSub452E90(t *testing.T) {
	ref := newCmem(t, 12)
	obj := newCmem(t, 284)
	obj.set32(36, 0x1111)
	obj.set32(280, 0x2222)
	require.Equal(t, int32(0x1111), ctest_sub_452E90(ref.ptr(0), obj.addr(0)))
	require.Equal(t, []uint32{uint32(obj.addr(0)), 0x2222, 0x1111}, []uint32{ref.u32(0), ref.u32(4), ref.u32(8)})
	require.Equal(t, obj.addr(0), ctest_sub_452EB0(ref.ptr(0)))
	require.Equal(t, uint32(obj.addr(0)), ref.u32(0))
	// The object changed.
	for _, off := range []int{36, 280} {
		require.Equal(t, int32(0x1111), ctest_sub_452E90(ref.ptr(0), obj.addr(0)))
		obj.set32(off, 7)
		require.Equal(t, int32(0), ctest_sub_452EB0(ref.ptr(0)))
		require.Equal(t, uint32(0), ref.u32(0))
		require.Equal(t, int32(0), ctest_sub_452EB0(ref.ptr(0)))
		obj.set32(36, 0x1111)
		obj.set32(280, 0x2222)
	}
	ref.set32(4, 9)
	require.Equal(t, int32(0), ctest_sub_452E90(ref.ptr(0), 0))
	require.Equal(t, []uint32{0, 9}, []uint32{ref.u32(0), ref.u32(4)})
}

func TestSub452F10(t *testing.T) {
	var res []uint32
	a, b := newCmem(t, 40), newCmem(t, 24)
	a.setPtr(36, b)
	for _, v := range []uint32{0, 0x10000, 0x7FFF0000, 0xFFFF0000, 0x12345678, 0xFFFFFFFF} {
		b.set32(20, v)
		for a2 := int32(-3); a2 <= 103; a2++ {
			res = append(res, ctest_sub_452F10((*soundInstance)(intPtr(a.addr(0))), a2))
		}
		res = append(res, ctest_sub_452F10((*soundInstance)(intPtr(a.addr(0))), -1<<31), ctest_sub_452F10((*soundInstance)(intPtr(a.addr(0))), 1<<31-1))
	}
	require.Equal(t, "6d1cec6f1fdb4ea0218a0865bf7ed23e3b7b18cc", hashResults(res))
}

func TestSub452FA0(t *testing.T) {
	var res []int32
	for a1 := int32(-60); a1 <= 60; a1++ {
		res = append(res, ctest_sub_452FA0(a1))
	}
	res = append(res, ctest_sub_452FA0(-1<<31), ctest_sub_452FA0(1<<31-1))
	require.Equal(t, "fdecc71806eb7508bb915b5f001aa7056debbd66", hashResults(res))
}

func TestSub453620(t *testing.T) {
	m := newCmem(t, 4)
	m.set32(0, 0x5A5A5A5A)
	require.Equal(t, m.ptr(0), ctest_sub_453620(m.ptr(0), -128, 1))
	require.Equal(t, uint32(0x5A5A5ADA), m.u32(0))
	require.Equal(t, m.ptr(0), ctest_sub_453620(m.ptr(0), 0x0F, 0))
	require.Equal(t, uint32(0x5A5A5AD0), m.u32(0))
	require.Equal(t, m.ptr(0), ctest_sub_453620(m.ptr(0), -1, 0))
	require.Equal(t, uint32(0x5A5A5A00), m.u32(0))

	require.Equal(t, m.ptr(0), ctest_sub_453640(m.ptr(0), -0x10000, 1))
	require.Equal(t, uint32(0xFFFF5A00), m.u32(0))
	require.Equal(t, m.ptr(0), ctest_sub_453640(m.ptr(0), 0x0F005A00, 0))
	require.Equal(t, uint32(0xF0FF0000), m.u32(0))
}

func TestBitArray(t *testing.T) {
	var res []any
	m := newCmem(t, 1024)
	r := newTestRand(1)
	for i := range m {
		m[i] = byte(r.Uint32())
	}
	for _, a2 := range []int32{0, 1, 31, 32, 33, 63, 100, 255, 8191, 8192, 9000, -1, -31, -32, -33, -100, -8192, -1 << 31, 1<<31 - 1} {
		res = append(res, ctest_sub_454000(m.addr(0), a2))
		res = append(res, ctest_sub_453FA0(m.addr(0), a2, 1), ctest_sub_454000(m.addr(0), a2))
		res = append(res, ctest_sub_453FA0(m.addr(0), a2, 0), ctest_sub_454000(m.addr(0), a2))
		res = append(res, m.clone())
	}
	require.Equal(t, "e64eb4486b5b345419a92269fa8181a94698686e", hashResults(res...))
}

func TestGame2Drawables(t *testing.T) {
	var res []int32
	d := newCmem(t, ctestDrawableSize)
	bitCombos([]uint32{0x400000, 2, 0x800000}, func(v112 uint32) {
		bitCombos([]uint32{8, 0x40000, 4, 0x800}, func(v116 uint32) {
			for _, v276 := range []uint32{7, 8} {
				d.set32(112, v112)
				d.set32(116, v116)
				d.set32(276, v276)
				d.set32(308, 11)
				d.set32(312, 12)
				res = append(res, ctest_sub_459DB0((*nox_drawable)(d.ptr(0))))
				require.Equal(t, d.addr(0), ctest_nox_xxx_spriteSetFrameMB_45AB80(d.addr(0), 13))
				res = append(res, int32(d.u32(308)), int32(d.u32(312)))
			}
		})
	})
	require.Equal(t, "47adf1badfc656d54382ef9b3ae493f62991bc83", hashResults(res))

	d2 := newCmem(t, ctestDrawableSize)
	d.setPtr(416, d2)
	d.setPtr(368, d2)
	require.Equal(t, d2.ptr(0), ctest_sub_45A010((*nox_drawable)(d.ptr(0))))
	require.Equal(t, d2.ptr(0), ctest_nox_drawable_next_45A070((*nox_drawable)(d.ptr(0))))
	require.Nil(t, ctest_nox_drawable_next_45A070(nil))

	d.set32(120, 0x80000001)
	require.Equal(t, d.addr(0), ctest_nox_xxx_spriteSetActiveMB_45A990_drawable(d.addr(0)))
	require.Equal(t, uint32(0x80000005), d.u32(120))
}

func TestSub45F500(t *testing.T) {
	m := newCmem(t, 300)
	slot := newCmem(t, 40)
	for _, a1 := range []int32{0, 3, 10} {
		m.setPtr(232+4*int(a1), slot)
		for _, v := range []uint32{0, 1, 2, 3, 0xFFFFFFFD} {
			slot.set32(36, v)
			require.Equal(t, int32((v>>1)&1), ctest_sub_45F500(a1, (*quickBar)(intPtr(m.addr(0)))))
		}
	}
}
