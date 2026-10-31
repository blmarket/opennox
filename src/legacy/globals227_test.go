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

// Unit tests of C functions of the inits of the window of the ball, of the window of the end of
// the games, and of the window of the kicks. The expected values are those of the original C code.

// testRender227 is a renderer of the test client that records its draws of images (of the images
// of its bag, as their indexes).
type testRender227 struct {
	Render2
	calls *[]any
	bag   *noxrender.RenderSprites
	imgs  []*noxrender.Image
}

func (r *testRender227) DrawImageAt(img *noxrender.Image, pos image.Point) {
	ind := -1
	for i, m := range r.imgs {
		if m == img {
			ind = i
		}
	}
	*r.calls = append(*r.calls, "image", ind, pos)
}

func (r *testRender227) GetBag() *noxrender.RenderSprites { return r.bag }

// testClient227 is a test client of the renderer.
type testClient227 struct {
	*testClient
	r *testRender227
}

func (c *testClient227) R2() Render2 { return c.r }

func TestBallGameOverKickWindowInits(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	rr := &testRender227{calls: &calls, bag: &noxrender.RenderSprites{}}
	// The images (of handles of C memory, in the bag of the renderer, for the loads and the draws),
	// and none.
	byHandle := map[noxrender.ImageHandle]*noxrender.Image{}
	var hnds []uint32
	for i := 0; i < 3; i++ {
		h := newCmem(t, 4)
		img := &noxrender.Image{}
		f := reflect.ValueOf(img).Elem().FieldByName("h")
		*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(h.ptr(0))
		byHandle[noxrender.ImageHandle(h.ptr(0))] = img
		rr.imgs = append(rr.imgs, img)
		hnds = append(hnds, uint32(h.addr(0)))
	}
	rr.imgs = append(rr.imgs, nil)
	hnds = append(hnds, 0)
	fb := reflect.ValueOf(rr.bag).Elem().FieldByName("byHandle")
	*(*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(fb.UnsafeAddr())) = byHandle
	// img is the index of the image of the word v, or v (of the random words).
	img := func(v uint32) any {
		for i, h := range hnds {
			if v == h {
				return []int{i}
			}
		}
		return v
	}
	rc := &testClient227{testClient: GetClient().(*testClient), r: rr}
	oldClient, oldFile, oldImg := GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg
	GetClient = func() Client { return rc }
	// The window of the files (of none, or of the test), and the function of the window of the
	// last load.
	var (
		winFile *gui.Window
		fileFnc gui.WindowFunc
		rnd     = newTestRand(0)
	)
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "file", name, fnc != nil)
		fileFnc = fnc
		return winFile
	}
	// The images loaded (of a random one of each load), of the names loaded.
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "load", name)
		return rr.imgs[rnd.IntN(len(rr.imgs))]
	}
	t.Cleanup(func() { GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg = oldClient, oldFile, oldImg })
	// The sounds of the client off (of the procs of the windows).
	sounds := cvar(ctestvar_dword_5d4594_1045432()).restored(t)
	// The window of the ball (at 1045636), its flag as modal (at 1045640), and the image of the
	// selected ones (at 1045648).
	ball := cvar(ctestvar_dword_5d4594_1045636()).restored(t)
	ballModal := cvar(ctestvar_dword_5d4594_1045640()).restored(t)
	sel := cmemmap(0x5D4594, 1045648, 4).restored(t)
	// The window of the end of the games (at 1303452).
	over := cvar(ctestvar_dword_5d4594_1303452()).restored(t)
	// The window of the kicks (at 1197312), its lists (at 1197316 and 1197320), their counts (at
	// 1197324 to 1197336), and the width of the screen.
	kick := cvar(ctestvar_dword_5d4594_1197312()).restored(t)
	kickVals := []cmem{
		cvar(ctestvar_dword_5d4594_1197316()).restored(t),
		cvar(ctestvar_dword_5d4594_1197320()).restored(t),
		cvar(ctestvar_dword_5d4594_1197324()).restored(t),
		cvar(ctestvar_dword_5d4594_1197328()).restored(t),
		cvar(ctestvar_dword_5d4594_1197332()).restored(t),
		cvar(ctestvar_dword_5d4594_1197336()).restored(t),
	}
	width := cvar(ctestvar_nox_win_width()).restored(t)
	// The draws and the functions of the windows of the tests, of their calls.
	draw := func(win *gui.Window, _ *gui.WindowData) int {
		calls = append(calls, "draw", tg.refWin(win))
		return 0
	}
	fnc93 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		calls = append(calls, "93", tg.refWin(win), ev.EventCode())
		return gui.RawEventResp(7)
	}
	// The words of the windows (of their sizes, offsets and ends at 8 to 31, and their functions of
	// the tooltips at 384).
	words := func() []any {
		var res []any
		for _, w := range tg.wins {
			m := cmemAt(w.C(), 404)
			res = append(res, m[8:32].clone(), m.u32(384))
		}
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd = newTestRand(seed)
		r := rnd
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls, winFile, fileFnc = nil, nil, nil
		sounds.set32(0, 0)
		coord := func() uint32 {
			return []uint32{0, 1, 10, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, r.Uint32() & 0xFFFF, r.Uint32()}[r.IntN(8)]
		}
		// newWin adds a window of the id (of the parent, if any) of random flags, of the draw and
		// the function of the test, of a function of the tooltips (of a word of the test, not
		// called), and of an image (at 60, of its draw data at 36).
		newWin := func(parent *gui.Window, id uint) *gui.Window {
			tg.add(parent, id, []uint32{0, 0x8, 0x20, 0x28, 0x10, 0x30, 0x18, 0x1}[r.IntN(8)])
			w := tg.wins[len(tg.wins)-1]
			w.SetDraw(draw)
			w.SetFunc93(fnc93)
			m := cmemAt(w.C(), 404)
			m.set32(384, 1+uint32(r.IntN(0xFFFF)))
			m.set32(60, hnds[r.IntN(len(hnds))])
			return w
		}
		// newTree adds a window of the id, of the children of the ids (some of them, or some twice;
		// of random parents among them), after some windows (of ids among them too).
		newTree := func(id uint, ids ...uint) *gui.Window {
			for i := 0; i < r.IntN(3); i++ {
				newWin(nil, ids[r.IntN(len(ids))])
			}
			root := newWin(nil, id)
			kids := []*gui.Window{root}
			for _, k := range r.Perm(len(ids)) {
				n := []int{0, 1, 1, 1, 2}[r.IntN(5)]
				for j := 0; j < n; j++ {
					par := root
					if r.IntN(3) == 0 {
						par = kids[r.IntN(len(kids))]
					}
					kids = append(kids, newWin(par, ids[k]))
				}
			}
			return root
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The window of the ball (none, or a value), the window of the file (of none, or of a
			// tree), its flag as modal, and the image of the selected ones.
			ball.set32(0, 0)
			if r.IntN(4) == 0 {
				ball.set32(0, []uint32{1, r.Uint32() | 1}[r.IntN(2)])
			}
			ballModal.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			sel.set32(0, []uint32{0, r.Uint32()}[r.IntN(2)])
			if r.IntN(4) != 0 {
				winFile = newTree(uint(r.IntN(3)), 1, 2)
			}
			v := ctest_sub_456070()
			ret = []any{v, tg.ref(ball.u32(0)), img(sel.u32(0))}
		case 1:
			// The window of the end of the games (a value before), and the window of the file (of
			// none, or of a tree of the ids of its buttons).
			over.set32(0, r.Uint32())
			if r.IntN(4) != 0 {
				winFile = newTree(uint(r.IntN(3)), 10701, 10702, 1, 2)
			}
			v := ctest_sub_49B3E0()
			ret = []any{v, tg.ref(over.u32(0))}
		default:
			// The window of the kicks (a value before), its lists and their counts (values before),
			// the window of the file (of none, or of a tree of the ids of its lists; of random sizes,
			// offsets and ends), and the width of the screen.
			kick.set32(0, r.Uint32())
			for _, v := range kickVals {
				v.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			}
			if r.IntN(4) != 0 {
				winFile = newTree(uint([]int{0, 1, 4320, 4321}[r.IntN(4)]), 4320, 4321, 1, 2)
				m := cmemAt(winFile.C(), 404)
				for off := 8; off < 32; off += 4 {
					m.set32(off, coord())
				}
			}
			mid := int32(r.IntN(1000))
			width.set32(0, uint32([]int32{0, 1, 640, 800, 1024, mid, -1, 0x7FFFFFFF, -0x80000000, int32(r.Uint32())}[r.IntN(10)]))
			v := ctest_sub_48D000_initGuiKick()
			out := []any{v, tg.ref(kick.u32(0))}
			for _, kv := range kickVals {
				out = append(out, tg.ref(kv.u32(0)))
			}
			ret = out
		}
		res = append(res, ret, calls, tg.state(), words())
		// The function of the window of the file (of a click of no window), the functions (of the
		// event 6) and the draws of the windows (of the default one as a panic, of the renderer of
		// no draws of rectangles).
		calls = nil
		if fileFnc != nil {
			calls = append(calls, "proc", fileFnc(winFile, &gui.RawEvent{Event: 16391}), fileFnc(winFile, &gui.RawEvent{Event: 16390}))
		}
		for _, w := range tg.wins {
			calls = append(calls, w.Func93(&gui.RawEvent{Event: 6}))
			func() {
				defer func() {
					if recover() != nil {
						calls = append(calls, "default", tg.refWin(w))
					}
				}()
				w.Draw()
			}()
		}
		res = append(res, calls)
	}
	require.Equal(t, "27b7063f4384d14ddb592136e582c179900a757a", hashResults(res...))
}
