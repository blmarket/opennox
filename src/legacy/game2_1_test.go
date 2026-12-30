package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of GAME2_1.c. The expected values are those of the original C code.

// bitCombos calls fn with each combination of the bits.
func bitCombos(bits []uint32, fn func(v uint32)) {
	for m := 0; m < 1<<len(bits); m++ {
		var v uint32
		for i, b := range bits {
			if m&(1<<i) != 0 {
				v |= b
			}
		}
		fn(v)
	}
}

func TestSub4622E0(t *testing.T) {
	var res []int32
	d := newCmem(t, 128)
	bitCombos([]uint32{0x1000, 0x1000000, 0x2000000, 0x10}, func(v1 uint32) {
		bitCombos([]uint32{1, 2, 4, 8, 0x10, 0x20, 0x40, 0x80, 0x100, 0x200}, func(v2 uint32) {
			d.set32(112, v1)
			d.set32(116, v2)
			res = append(res, ctest_sub_4622E0((*client.Drawable)(intPtr(d.addr(0)))))
		})
	})
	require.Equal(t, "0b9a22e5cdab1c9579ae661eb87716a8577c8593", hashResults(res))
}

func TestSub464B40(t *testing.T) {
	var res []int32
	for a1 := int32(-2); a1 <= 5; a1++ {
		for a2 := int32(-2); a2 <= 23; a2++ {
			r := ctest_sub_464B40(a1, a2)
			require.Equal(t, a1 >= 0 && a1 < 4 && a2 >= 0 && a2 < 21, r != 0)
			res = append(res, r)
		}
	}
	require.Equal(t, int32(0), ctest_sub_464B40(-1<<31, 0))
	require.Equal(t, "9335ac65aa05daea2e2918c92acb844410e9d77d", hashResults(res))
}

func TestConstFuncs(t *testing.T) {
	require.Equal(t, int32(0), ctest_nox_xxx_XorEaxEaxSub_464BA0())
	require.Equal(t, int32(1), ctest_nox_xxx_movEax1Sub_4661C0())
	require.Equal(t, int32(0), ctest_nox_xxx_wndRetNULL_46A8A0())
	require.Equal(t, int32(0), ctest_nox_xxx_wndRetNULL_0_46A8B0())
	require.Equal(t, int32(0), ctest_sub_46F060())
	require.Equal(t, int32(0), ctest_nox_xxx_Proc_46F070())
}

func TestInventoryWndProc(t *testing.T) {
	var res []int32
	for a2 := int32(-1); a2 <= 20; a2++ {
		res = append(res, ctest_nox_xxx_inventoryWndProc_464BB0(7, a2))
	}
	require.Equal(t, "44efc4a143f3c57cc2cd8e1419bacc84937f6ad5", hashResults(res))
}

func TestWndSetters(t *testing.T) {
	w := newCmem(t, ctestWindowSize)
	require.Equal(t, int32(0), ctest_sub_46AE10(0, 1))
	w.set32(36, 0xFFFFFFF0)
	require.Equal(t, w.addr(0), ctest_sub_46AE10(w.addr(0), 5))
	require.Equal(t, uint32(0xFFFFFFF2), w.u32(36))
	w.set32(36, 0x12345673)
	require.Equal(t, w.addr(0), ctest_sub_46AE10(w.addr(0), 0))
	require.Equal(t, uint32(0x12345671), w.u32(36))

	require.Equal(t, int32(0), ctest_nox_xxx_wndSetOffsetMB_46AE40(0, 1, 2))
	require.Equal(t, w.addr(0), ctest_nox_xxx_wndSetOffsetMB_46AE40(w.addr(0), -3, 7))
	require.Equal(t, uint32(0xFFFFFFFD), w.u32(96))
	require.Equal(t, uint32(7), w.u32(100))

	for _, c := range []struct {
		fnc func(a1, a2 int32) int32
		off int
	}{
		{ctest_nox_xxx_wndSetIcon_46AE60, 60},
		{ctest_nox_xxx_wndSetIconLit_46AEA0, 76},
		{ctest_sub_46AEC0, 92},
	} {
		require.Equal(t, int32(-2), c.fnc(0, 1))
		require.Equal(t, int32(0), c.fnc(w.addr(0), -5))
		require.Equal(t, uint32(0xFFFFFFFB), w.u32(c.off))
	}
}

func TestSub46AF40(t *testing.T) {
	require.Nil(t, ctest_sub_46AF40(nil))
	w := newCmem(t, ctestWindowSize)
	require.Nil(t, ctest_sub_46AF40((*gui.Window)(w.ptr(0))))
	w.set32(236, 0x1234)
	require.Equal(t, unsafe.Pointer(uintptr(0x1234)), ctest_sub_46AF40((*gui.Window)(w.ptr(0))))
}

// testWindows is a tree of windows: a root with children, and the children with their own.
type testWindows struct {
	w      []cmem
	parent []int
}

// newTestWindows makes a random tree of n windows, with the window 0 as the root.
func newTestWindows(t *testing.T, seed uint64, n int) *testWindows {
	r := newTestRand(seed)
	tw := &testWindows{}
	for i := 0; i < n; i++ {
		w := newCmem(t, ctestWindowSize)
		w.set32(4, uint32(r.IntN(4))*0x10/2) // 0, 8, 0x10 or 0x18
		w.set32(8, uint32(r.IntN(60)))
		w.set32(12, uint32(r.IntN(60)))
		w.set32(16, uint32(r.IntN(40)-10))
		w.set32(20, uint32(r.IntN(40)-10))
		p := -1
		if i > 0 {
			p = r.IntN(i)
			pw := tw.w[p]
			// Insert as the first or the last child.
			if pw.u32(400) == 0 || r.IntN(2) == 0 {
				w.set32(388, pw.u32(400))
				pw.setPtr(400, w)
			} else {
				last := tw.w[tw.index(pw.u32(400))]
				for last.u32(388) != 0 {
					last = tw.w[tw.index(last.u32(388))]
				}
				last.setPtr(388, w)
			}
			w.setPtr(396, pw)
		}
		tw.w = append(tw.w, w)
		tw.parent = append(tw.parent, p)
	}
	return tw
}

// index is the index of the window at the address p, -1 for 0.
func (tw *testWindows) index(p uint32) int {
	if p == 0 {
		return -1
	}
	for i, w := range tw.w {
		if uint32(w.addr(0)) == p {
			return i
		}
	}
	panic("not a window")
}

func TestSub46B630(t *testing.T) {
	require.Nil(t, ctest_sub_46B630(nil, 0, 0))
	var res []int
	for seed := uint64(0); seed < 40; seed++ {
		tw := newTestWindows(t, seed, 1+int(seed%12))
		for x := int32(-12); x <= 90; x += 3 {
			for y := int32(-12); y <= 90; y += 4 {
				p := ctest_sub_46B630((*nox_window)(tw.w[0].ptr(0)), x, y)
				res = append(res, tw.index(uint32(uintptr(p))))
			}
		}
		// A start below the root.
		if len(tw.w) > 2 {
			p := ctest_sub_46B630((*nox_window)(tw.w[2].ptr(0)), 20, 20)
			res = append(res, tw.index(uint32(uintptr(p))))
		}
	}
	require.Equal(t, "1bc0e5ceaaf19d21078b539a6f775366a27c7e3f", hashResults(res))
}

func TestWnd46C2A0(t *testing.T) {
	require.Equal(t, int32(1), ctest_nox_xxx_wnd_46C2A0(nil))
	var res []int32
	for seed := uint64(0); seed < 40; seed++ {
		tw := newTestWindows(t, seed, 1+int(seed%12))
		for _, w := range tw.w {
			res = append(res, ctest_nox_xxx_wnd_46C2A0((*nox_window)(w.ptr(0))))
		}
	}
	require.Equal(t, "dfb1cb6192e3b4b4f7e03a401fc2f8943ac03f11", hashResults(res))
}

func TestViewportPos(t *testing.T) {
	var res []int32
	vp := newCmem(t, 24)
	p := newCmem(t, 8)
	out := newCmem(t, 8)
	for seed := uint64(0); seed < 32; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 6; i++ {
			vp.set32(4*i, r.Uint32())
		}
		p.set32(0, r.Uint32())
		p.set32(4, r.Uint32())
		res = append(res, ctest_sub_4739E0(vp.ptr(0), (*int2)(p.ptr(0)), (*int2)(out.ptr(0))), int32(out.u32(0)), int32(out.u32(4)))
		res = append(res, ctest_sub_473A10(vp.ptr(0), (*int2)(p.ptr(0)), out.ptr(0)), int32(out.u32(0)), int32(out.u32(4)))
	}
	require.Equal(t, "8dea6759d55dda1f0c51da0c3ba3b3dbbd7c70f1", hashResults(res))
}

func TestSpriteDrawable(t *testing.T) {
	static, random := ctestStaticDraws()
	d := newCmem(t, ctestDrawableSize)
	var res []int32
	for _, draw := range []unsafe.Pointer{nil, static, random, ctestDrawCallback()} {
		bitCombos([]uint32{1, 8, 0x40, 0x800, 0x1000, 0x4000, 0x1000000, 2}, func(v30 uint32) {
			bitCombos([]uint32{0x2000, 0x400000, 0x800000, 0x80000000, 1}, func(v28 uint32) {
				d.set32(300, uint32(uintptr(draw)))
				d.set32(120, v30)
				d.set32(112, v28)
				res = append(res,
					ctest_nox_xxx_sprite_4756E0_drawable((*nox_drawable)(d.ptr(0))),
					ctest_nox_xxx_sprite_475740_drawable((*nox_drawable)(d.ptr(0))),
					ctest_nox_xxx_sprite_4757A0_drawable((*nox_drawable)(d.ptr(0))),
					ctest_sub_4757D0_drawable((*nox_drawable)(d.ptr(0))),
				)
			})
		})
	}
	require.Equal(t, "6da6655a99d9793ccc82f81010516e273d889ce2", hashResults(res))
}
