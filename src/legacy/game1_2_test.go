package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server/mapio"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME1_2.c, client__gui__window.c and GAME1_3.c. The expected values
// are those of the original C code.

func TestSub428170(t *testing.T) {
	var res []any
	a1 := newCmem(t, 32)
	a2 := newCmem(t, 16)
	vals := []uint32{0, 1, 100, 5887, 5888, 9000, 0xFFFFFFFF, 0x80000000}
	for seed := uint64(0); seed < 500; seed++ {
		r := newTestRand(seed)
		for _, off := range []int{4, 8, 16, 28} {
			a1.set32(off, vals[r.IntN(len(vals))])
		}
		require.Equal(t, int32(0), ctest_sub_428170((*mapio.MapCorners)(a1.ptr(0)), (*int4)(a2.ptr(0))))
		res = append(res, a2.clone())
	}
	// The Nox 1.2b reference orders the corner coordinates as signed values.
	require.Equal(t, "339b5a0c2ed7c247b44c81493b75b3cc714c105f", hashResults(res...))
}

func TestPointInRect(t *testing.T) {
	var res []int32
	p := newCmem(t, 8)
	rect := newCmem(t, 16)
	for _, v := range [4]int32{-5, 0, 10, 20} {
		rect.set32(0, uint32(v))
		rect.set32(4, uint32(v+1))
		rect.set32(8, uint32(v+10))
		rect.set32(12, uint32(v+11))
		for x := int32(-7); x <= 33; x += 2 {
			for y := int32(-7); y <= 33; y += 2 {
				p.set32(0, uint32(x))
				p.set32(4, uint32(y))
				res = append(res, ctest_nox_xxx_pointInRect_4281F0((*int2)(p.ptr(0)), (*int4)(rect.ptr(0))))
			}
		}
	}
	require.Equal(t, "f17f0d33fb58e8fb33fcee3a0ecd1a528b5190bb", hashResults(res))
}

func TestSub42A970(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		n := r.IntN(300)
		if seed < 3 {
			n = int(seed) - 1
		}
		in := newCmem(t, max(n, 0)+1)
		syms := 1 + r.IntN(300)
		for i := range in {
			if i > 0 && r.IntN(3) != 0 {
				in[i] = in[i-1]
			} else {
				in[i] = byte(r.IntN(syms))
			}
		}
		out := newCmem(t, 3*max(n, 0)+16)
		sz := newCmem(t, 4)
		sz.set32(0, uint32(int32(n)))
		res = append(res, ctest_sub_42A970(in.ptr(0), out.ptr(0), sz.ptr(0)), sz.u32(0), out.clone())
	}
	// The Nox 1.2b reference treats high-bit bytes like other repeated bytes.
	require.Equal(t, "dcee71026a41b7f4a01cd2f3d323b65e3332da32", hashResults(res...))

	// All the bytes (so the escape is one of them), and runs of 256 or more (with lengths in a byte).
	res = nil
	for _, runs := range [][][2]int{
		{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}},
		{{7, 256}, {8, 1}},
		{{7, 257}, {8, 2}, {7, 512}},
		{{7, 255}, {9, 300}, {7, 3}},
	} {
		var data []byte
		for b := 0; b < 256; b++ {
			data = append(data, byte(b))
		}
		for _, run := range runs {
			for i := 0; i < run[1]; i++ {
				data = append(data, byte(run[0]))
			}
		}
		in := newCmem(t, len(data)+1)
		copy(in, data)
		out := newCmem(t, 3*len(data)+16)
		sz := newCmem(t, 4)
		sz.set32(0, uint32(len(data)))
		res = append(res, ctest_sub_42A970(in.ptr(0), out.ptr(0), sz.ptr(0)), sz.u32(0), out.clone())
	}
	require.Equal(t, "142e8ea14d03dea35575b1b652276b7fab659350", hashResults(res...))
}

func TestPalette(t *testing.T) {
	src := newCmem(t, 1024)
	r := newTestRand(1)
	for i := range src {
		src[i] = byte(r.Uint32())
	}
	dst := newCmem(t, 1028)
	for i := range dst {
		dst[i] = 0xEE
	}
	ctest_sub_435120((*paletteRGBXGame12)(dst.ptr(0)), (*paletteRGBGame12)(src.ptr(0)))
	for i := 0; i < 256; i++ {
		require.Equal(t, []byte{src[3*i], src[3*i+1], src[3*i+2], 4}, []byte(dst[4*i:4*i+4]))
	}
	require.Equal(t, byte(0xEE), dst[1024])

	back := newCmem(t, 772)
	for i := range back {
		back[i] = 0xEE
	}
	ctest_sub_435150((*paletteRGBGame12)(back.ptr(0)), (*paletteRGBXGame12)(src.ptr(0)))
	for i := 0; i < 256; i++ {
		require.Equal(t, []byte{src[4*i], src[4*i+1], src[4*i+2]}, []byte(back[3*i:3*i+3]))
	}
	require.Equal(t, byte(0xEE), back[768])
}

func TestDrawableTestBuff(t *testing.T) {
	var res []bool
	require.False(t, ctest_nox_client_drawable_testBuff_4356C0(nil, 1))
	d := newCmem(t, ctestDrawableSize)
	d.set32(124, 0xA5C3F00F)
	for b := -40; b <= 40; b++ {
		res = append(res, ctest_nox_client_drawable_testBuff_4356C0((*nox_drawable)(d.ptr(0)), int8(b)))
	}
	require.Equal(t, "9d7a3d100fa97fa078fcad19262251a49b4355e7", hashResults(res))
}

func TestSub439CC0(t *testing.T) {
	for _, c := range []struct{ in, exp string }{
		{"'s_game", ""},
		{"Bob's_game", "Bob"},
		{"a's_game's_game", "a"},
		{"x's_gamez", "x"},
	} {
		m := newCmem(t, 52+len(c.in)+1)
		copy(m[52:], c.in)
		out := newCmem(t, 64)
		for i := range out {
			out[i] = 0xEE
		}
		require.Equal(t, out.ptr(0), ctest_sub_439CC0(m.addr(0), out.ptr(0)))
		require.Equal(t, c.exp, string(out[:len(c.exp)]))
		require.Equal(t, byte(0), out[len(c.exp)])
		require.Equal(t, byte(0xEE), out[len(c.exp)+1])
	}
}

func TestWindowFields(t *testing.T) {
	w := newCmem(t, ctestWindowSize)
	out := newCmem(t, 8)
	out.set32(0, 7)
	out.set32(4, 7)
	require.Equal(t, int32(-2), ctest_nox_window_get_size(nil, out.ptr(0), out.ptr(4)))
	require.Equal(t, []uint32{0, 0}, []uint32{out.u32(0), out.u32(4)})
	w.set32(8, 640)
	w.set32(12, 0xFFFFFFFF)
	require.Equal(t, int32(0), ctest_nox_window_get_size((*nox_window)(w.ptr(0)), out.ptr(0), out.ptr(4)))
	require.Equal(t, []uint32{640, 0xFFFFFFFF}, []uint32{out.u32(0), out.u32(4)})

	require.Equal(t, int32(-2), ctest_nox_xxx_wnd_46AD60(nil, 1))
	require.Equal(t, int32(-2), ctest_nox_xxx_wndClearFlag_46AD80(nil, 1))
	require.Equal(t, int32(-2), ctest_nox_xxx_wndGetFlags_46ADA0(nil))
	w.set32(4, 0x11)
	require.Equal(t, int32(0x11), ctest_nox_xxx_wnd_46AD60((*gui.Window)(intPtr(w.addr(0))), 0x102))
	require.Equal(t, int32(0x113), ctest_nox_xxx_wndGetFlags_46ADA0((*gui.Window)(intPtr(w.addr(0)))))
	require.Equal(t, int32(0x113), ctest_nox_xxx_wndClearFlag_46AD80((*gui.Window)(intPtr(w.addr(0))), 0x12))
	require.Equal(t, int32(0x101), ctest_nox_xxx_wndGetFlags_46ADA0((*gui.Window)(intPtr(w.addr(0)))))

	require.Equal(t, int32(-2), ctest_nox_xxx_wnd_46B280(0, 1))
	require.Equal(t, int32(0), ctest_nox_xxx_wnd_46B280(w.addr(0), 0x1234))
	require.Equal(t, uint32(0x1234), w.u32(52))
	require.Equal(t, int32(0), ctest_nox_xxx_wnd_46B280(w.addr(0), 0))
	require.Equal(t, uint32(w.addr(0)), w.u32(52))
}

func TestSub43F0E0(t *testing.T) {
	var res []int32
	m := newCmem(t, 20)
	for _, v1 := range []uint32{0, 1, 2, 3} {
		for _, v3 := range []uint32{0, 2, 3} {
			for _, v4 := range []uint32{0, 2, 3} {
				m.set32(4, v1)
				m.set32(12, v3)
				m.set32(16, v4)
				res = append(res, ctest_sub_43F0E0(m.ptr(0)))
			}
		}
	}
	require.Equal(t, "16d5ff41935140c4caa1802a10648154268c9d54", hashResults(res))
}

func TestSub4466F0(t *testing.T) {
	for _, c := range []struct {
		in, line string
		next     int // -1 for nil
	}{
		{"", "", -1},
		{"abc", "abc", -1},
		{"abc\ndef", "abc", 4},
		{"abc\r\ndef", "abc", 5},
		{"abc\rdef", "abc", 4},
		{"\n", "", 1},
		{"\r", "", 1},
		{"\r\n", "", 2},
		{"a\n\n", "a", 2},
	} {
		in := newCstr(t, c.in)
		out := newCmem(t, 16)
		for i := range out {
			out[i] = 0xEE
		}
		p := ctest_sub_4466F0(in.ptr(0), out.ptr(0))
		if c.next < 0 {
			require.Nil(t, p, "%q", c.in)
		} else {
			require.Equal(t, in.ptr(c.next), p, "%q", c.in)
		}
		require.Equal(t, c.line, string(out[:len(c.line)]), "%q", c.in)
		require.Equal(t, byte(0), out[len(c.line)], "%q", c.in)
	}
}
