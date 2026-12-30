package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the draws of the windows (of their rectangles and images). The
// expected values are those of the original C code.

// testRender200 is a renderer of the test client that records its draws of rectangles and images
// (of the images of its bag, as their indexes).
type testRender200 struct {
	Render2
	calls *[]any
	bag   *noxrender.RenderSprites
	imgs  []*noxrender.Image
}

func (r *testRender200) DrawRectFilledAlpha(x, y, w, h int) {
	*r.calls = append(*r.calls, "rect", x, y, w, h)
}

func (r *testRender200) DrawImageAt(img *noxrender.Image, pos image.Point) {
	ind := -1
	for i, m := range r.imgs {
		if m == img {
			ind = i
		}
	}
	*r.calls = append(*r.calls, "image", ind, pos)
}

func (r *testRender200) GetBag() *noxrender.RenderSprites { return r.bag }

// testClient200 is a test client of the renderer.
type testClient200 struct {
	*testClient
	r *testRender200
}

func (c *testClient200) R2() Render2 { return c.r }

func TestWindowDraws(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	// The images (of handles of C memory, in the bag of the renderer), and no handle.
	var calls []any
	r := &testRender200{calls: &calls, bag: &noxrender.RenderSprites{}}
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
	rc := &testClient200{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The image of the selected windows (at 1045648), the id of the window of no rectangle (at
	// 1307740), the window of the position (at 1123524), and the size of the screen.
	sel := cmemmap(0x5D4594, 1045648, 4).restored(t)
	id := cmemmap(0x5D4594, 1307740, 4).restored(t)
	posWin := cvar(ctestvar_dword_5d4594_1123524()).restored(t)
	width := cvar(ctestvar_nox_win_width()).restored(t)
	height := cvar(ctestvar_nox_win_height()).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		// The window (of a parent or not, of their offsets at 16, its ends at 24, its id at 0, its
		// flags at 4, its size at 8, its image at 60 (of its draw data at 36), and its point of the
		// image at 96).
		coord := func() uint32 {
			return []uint32{0, 1, 10, 0xFFFFFFFF, 0x80000000, r.Uint32() & 0xFFFF, r.Uint32()}[r.IntN(7)]
		}
		var parent *gui.Window
		if r.IntN(2) == 0 {
			tg.add(nil, 1, 0)
			parent = tg.wins[0]
			pm := cmemAt(parent.C(), 404)
			pm.set32(16, coord())
			pm.set32(20, coord())
		}
		tg.add(parent, uint(r.IntN(4)), 0)
		win := tg.wins[len(tg.wins)-1]
		w := cmemAt(win.C(), 404)
		// (Of its flags restored after the call, for its destruction.)
		flags := w.u32(4)
		// (Of ids of the same low bits too.)
		ids := []uint32{0, 1, 2, 0x100, 0x10001, 0x1000002, 0x80000000}
		w.set32(0, ids[r.IntN(len(ids))])
		w.set32(4, []uint32{0, 0x20, 0x10, 0x30, r.Uint32()}[r.IntN(5)])
		for _, off := range []int{8, 12, 16, 20, 24, 28, 96, 100} {
			w.set32(off, coord())
		}
		w.set32(60, handles[r.IntN(len(handles))])
		sel.set32(0, handles[r.IntN(len(handles))])
		id.set32(0, ids[r.IntN(len(ids))])
		posWin.set32(0, 0)
		if r.IntN(2) == 0 {
			posWin.setPtr(0, w)
		}
		width.set32(0, coord())
		height.set32(0, coord())
		var ret int32
		switch r.IntN(6) {
		case 0:
			ret = ctest_sub_4560D0(int32(w.addr(0)), (*gui.WindowData)(intPtr(int32(w.addr(36)))))
		case 1:
			ret = ctest_sub_4A49D0(int32(w.addr(0)), int32(w.addr(36)))
		case 2:
			ret = ctest_sub_4AB420(w.ptr(0))
		case 3:
			ret = ctest_sub_4ADEF0(w.ptr(0), int32(w.addr(36)))
		case 4:
			ret = ctest_sub_4C3410(w.ptr(0))
		default:
			ret = ctest_sub_479CB0(int32(w.addr(0)), (*gui.WindowData)(intPtr(int32(w.addr(36)))))
		}
		w.set32(4, flags)
		res = append(res, ret, append([]any(nil), calls...))
	}
	require.Equal(t, "a830c9c95396138e8044a48e21a0896bc9858dcf", hashResults(res...))
}
