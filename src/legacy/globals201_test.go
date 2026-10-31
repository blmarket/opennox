package legacy

import (
	"image"
	"image/color"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the draws of the points of the minimap, of the lines and the
// circles, and of the image of the window of the chat mode. The expected values are those of the
// original C code.

// testRender201 is a renderer of the test client that records its draws (of its colors, and of
// the images of its bag as their indexes), of its lines drawn or not.
type testRender201 struct {
	Render2
	calls *[]any
	data  *noxrender.RenderData
	bag   *noxrender.RenderSprites
	imgs  []*noxrender.Image
	line  bool
}

func (r *testRender201) Data() *noxrender.RenderData { return r.data }

func (r *testRender201) GetBag() *noxrender.RenderSprites { return r.bag }

func (r *testRender201) DrawPixel(pos image.Point, cl color.Color) {
	*r.calls = append(*r.calls, "pixel", pos, cl)
}

func (r *testRender201) DrawRectFilledOpaque(x, y, w, h int, cl color.Color) {
	*r.calls = append(*r.calls, "rect", x, y, w, h, cl)
}

func (r *testRender201) AddPoint(pos image.Point) {
	*r.calls = append(*r.calls, "add", pos)
}

func (r *testRender201) DrawLineFromPoints(cl color.Color, arr ...image.Point) bool {
	*r.calls = append(*r.calls, "line", cl, arr)
	return r.line
}

func (r *testRender201) DrawPoint(pos image.Point, rad int, cl color.Color) {
	*r.calls = append(*r.calls, "point", pos, rad, cl)
}

func (r *testRender201) DrawCircle(x, y, rad int, cl color.Color) {
	*r.calls = append(*r.calls, "circle", x, y, rad, cl)
}

func (r *testRender201) DrawImageAt(img *noxrender.Image, pos image.Point) {
	ind := -1
	for i, m := range r.imgs {
		if m == img {
			ind = i
		}
	}
	*r.calls = append(*r.calls, "image", ind, pos)
}

// testClient201 is a test client of the renderer.
type testClient201 struct {
	*testClient
	r *testRender201
}

func (c *testClient201) R2() Render2 { return c.r }

func TestMinimapPointsLinesChatMode(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	// The images (of handles of C memory, in the bag of the renderer), and no handle.
	var calls []any
	r := &testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}
	byHandle := map[noxrender.ImageHandle]*noxrender.Image{}
	var handles []uint32
	for i := 0; i < 3; i++ {
		h := newCmem(t, 4)
		img := noxrender.NewRawImage(0, nil)
		byHandle[noxrender.ImageHandle(h.ptr(0))] = img
		r.imgs = append(r.imgs, img)
		handles = append(handles, uint32(h.addr(0)))
	}
	handles = append(handles, 0)
	f := reflect.ValueOf(r.bag).Elem().FieldByName("byHandle")
	*(*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(f.UnsafeAddr())) = byHandle
	rc := &testClient201{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The zoom of the minimap (unsigned).
	zoom := cvar(ctestvar_nox_xxx_minimap_587000_149232()).restored(t)
	pt := newCmem(t, 8)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		// The color of the draws (of a previous one), and the lines drawn or not.
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.line = rnd.IntN(2) == 0
		coord := func() int32 {
			return []int32{0, 1, -1, 3, -3, 0x7FFFFFFF, -0x80000000, int32(rnd.IntN(2000)) - 1000, int32(rnd.Uint32())}[rnd.IntN(9)]
		}
		zoom.set32(0, []uint32{0, 1200, 1201, 1749, 1750, 1751, 0x80000000, 0xFFFFFFFF, uint32(rnd.IntN(3000)), rnd.Uint32()}[rnd.IntN(10)])
		var ret any
		switch rnd.IntN(7) {
		case 0:
			ret = ctest_sub_4720C0(coord(), coord())
		case 1:
			a1, a2, a3, a4 := coord(), coord(), coord(), coord()
			ret = ctest_sub_473380(a1, a2, a3, a4, int32(rnd.Uint32()))
		case 2:
			pt.set32(0, uint32(coord()))
			pt.set32(4, uint32(coord()))
			ctest_nox_video_drawCircleRad3_4734F0(pt.ptr(0))
		case 3:
			a1, a2, a3, a4 := coord(), coord(), coord(), coord()
			ret = ctest_nox_client_drawRectLines_473510(a1, a2, a3, a4)
		case 4:
			ctest_nox_xxx_minimapDrawPoint_473570(coord(), coord())
		case 5:
			ctest_sub_4735C0(coord(), coord())
		default:
			// The window of the chat mode (of a parent or not, of their offsets at 16, its image
			// at 60, and its point of the image at 96).
			var parent uint32
			if rnd.IntN(2) == 0 {
				parent = tg.add(nil, 1, 0)
				pm := cmemAt(tg.wins[0].C(), 404)
				pm.set32(16, uint32(coord()))
				pm.set32(20, uint32(coord()))
			}
			tg.add(tg.win(parent), 2, 0)
			w := cmemAt(tg.wins[len(tg.wins)-1].C(), 404)
			for _, off := range []int{16, 20, 96, 100} {
				w.set32(off, uint32(coord()))
			}
			w.set32(60, handles[rnd.IntN(len(handles))])
			ret = ctest_nox_xxx_guiChatMode_4456E0(w.ptr(0))
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2())
	}
	require.Equal(t, "4f0a10ccc1a1b10ae8b630920033b03859f63948", hashResults(res...))
}
