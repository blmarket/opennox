package legacy

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the draws of the shapes of the minimap (of their lines), and of the
// circles of the sprites. The expected values are those of the original C code.

// testRender207 is a renderer of the test client (of testRender201) that records its lines of the
// alpha enabled or not.
type testRender207 struct {
	*testRender201
}

func (r *testRender207) DrawLineFromPoints(cl color.Color, arr ...image.Point) bool {
	*r.calls = append(*r.calls, "alpha", r.data.IsAlphaEnabled())
	return r.testRender201.DrawLineFromPoints(cl, arr...)
}

// testClient207 is a test client of the renderer.
type testClient207 struct {
	*testClient
	r *testRender207
}

func (c *testClient207) R2() Render2 { return c.r }

func TestMinimapShapesSpriteCircles(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender207{&testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}}
	rc := &testClient207{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The zoom of the minimap (unsigned), the color of the shapes (at 956 of 0x85B3FC), and the
	// table of the points of the circles (of pairs of words, from 192088 to 194140).
	zoom := cvar(ctestvar_nox_xxx_minimap_587000_149232()).restored(t)
	shape := cmemmap(0x85B3FC, 956, 4).restored(t)
	table := cmemmap(0x587000, 192088, 194140-192088).restored(t)
	pt := newCmem(t, 8)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		// The color of the draws (of a previous one), the alpha enabled or not, and the lines drawn
		// or not.
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.data.SetAlphaEnabled(rnd.IntN(2) == 0)
		r.line = rnd.IntN(2) == 0
		coord := func() int32 {
			return []int32{0, 1, -1, 7, -7, 0x7FFFFFFF, -0x80000000, int32(rnd.IntN(2000)) - 1000, int32(rnd.Uint32())}[rnd.IntN(9)]
		}
		// The point of the shape.
		pt.set32(0, uint32(coord()))
		pt.set32(4, uint32(coord()))
		var ret any
		switch rnd.IntN(4) {
		case 0:
			ret = ctest_sub_4733B0((*int2)(pt.ptr(0)))
		case 1:
			ret = ctest_sub_473420((*int2)(pt.ptr(0)))
		case 2:
			// The zoom (of the sign too), the color of the shapes, the kind of the shape (of 0 to
			// 10, or others), and its size (odd or even, of the sign).
			zoom.set32(0, []uint32{0, 1999, 2000, 2001, 0x80000000, 0xFFFFFFFF, uint32(rnd.IntN(4000)), rnd.Uint32()}[rnd.IntN(8)])
			shape.set32(0, rnd.Uint32())
			kind := uint8([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 255, rnd.IntN(256)}[rnd.IntN(14)])
			size := []int32{0, 1, -1, 2, -2, 3, -3, 23, -23, 2300 / int32(1+rnd.IntN(100)), int32(rnd.Uint32())}[rnd.IntN(11)]
			ret = ctest_sub_4730D0((*int2)(pt.ptr(0)), kind, size)
		default:
			// The table (of small words of the sign, or random ones), the radius (of the sign, of
			// the multiples of 16), and the color.
			for i := 0; i < len(table); i += 4 {
				table.set32(i, []uint32{uint32(int32(rnd.IntN(33)) - 16), rnd.Uint32()}[rnd.IntN(2)])
			}
			rad := []int32{0, 1, 16, -16, 17, 0x10000000, -0x10000000, int32(rnd.IntN(200)) - 100, int32(rnd.Uint32())}[rnd.IntN(9)]
			ret = ctest_nox_xxx_spriteDrawCircleMB_4C32A0(coord(), coord(), rad, int32(rnd.Uint32()))
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2(), r.data.IsAlphaEnabled())
	}
	require.Equal(t, "67d4548a11468c031da58eb5ed6fc5e5d6577fc0", hashResults(res...))
}
