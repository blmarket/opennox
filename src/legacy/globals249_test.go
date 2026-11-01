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

// Unit tests of C functions of the loads of the window of the messages of the day, the draws of the
// window of the games of the Nox world (of the hides of its popups and of the cursors), and the
// shows of the windows of the options of the video. The expected values are those of the original C
// code.

// testRender249 is a renderer of the test client of the widths of the tabs (of their calls).
type testRender249 struct {
	Render2
	calls *[]any
	tab   int
}

func (r *testRender249) TabWidth() int {
	*r.calls = append(*r.calls, "tab", r.tab)
	return r.tab
}

func (r *testRender249) SetTabWidth(v int) {
	*r.calls = append(*r.calls, "settab", v)
	r.tab = v
}

// testClient249 is a test client of the renderer, and of the loads of the advanced options of the
// video (of their calls, with the state of the windows then).
type testClient249 struct {
	*testClient
	r     *testRender249
	state func() []any
}

func (c *testClient249) R2() Render2 { return c.r }

func (c *testClient249) GUIAdvVideoOptsLoad() {
	*c.r.calls = append(*c.r.calls, "adv", c.state())
}

func TestMotdLoadWorldDrawVideoOpts(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	rr := &testRender249{calls: &calls}
	rc := &testClient249{testClient: GetClient().(*testClient), r: rr, state: tg.state}
	cl := rc.c
	// The images (of handles of C memory), and none.
	var (
		imgs []*noxrender.Image
		hnds testMems
	)
	for i := 0; i < 3; i++ {
		h := newCmem(t, 4)
		img := &noxrender.Image{}
		f := reflect.ValueOf(img).Elem().FieldByName("h")
		*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(h.ptr(0))
		imgs = append(imgs, img)
		hnds = append(hnds, h)
	}
	imgs = append(imgs, nil)
	// The window of the files (of the test), and the function of the window of the last load; the
	// images loaded (of a random one of each load), of the names loaded; the pauses, the sizes of the
	// cuts of the video and the results of sub_44A4A0, of their calls.
	var (
		winFile *gui.Window
		fileFnc gui.WindowFunc
		cut     int
		ret4A4  int
		rnd     = newTestRand(0)
	)
	oldClient, oldFile, oldImg := GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg
	old413A00, oldCut, old44A4A0, oldMouse := Sub_413A00, Nox_video_getCutSize_4766D0, Sub_44A4A0, testMouse
	GetClient = func() Client { return rc }
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "file", name, fnc != nil, tg.state())
		fileFnc = fnc
		return winFile
	}
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "load", name)
		return imgs[rnd.IntN(len(imgs))]
	}
	Sub_413A00 = func(a1 int) { calls = append(calls, "413A00", a1, tg.state()) }
	Nox_video_getCutSize_4766D0 = func() int {
		calls = append(calls, "cut", tg.state())
		return cut
	}
	Sub_44A4A0 = func() int {
		calls = append(calls, "44A4A0", int(cl.Cursor), tg.state())
		return ret4A4
	}
	t.Cleanup(func() {
		GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg = oldClient, oldFile, oldImg
		Sub_413A00, Nox_video_getCutSize_4766D0, Sub_44A4A0, testMouse = old413A00, oldCut, old44A4A0, oldMouse
	})
	// The sounds of the client off (of the proc of the window of the messages).
	sounds := cvar(ctestvar_dword_5d4594_1045432()).restored(t)
	// The window of the messages of the day (at 826028) and its window of the text (at 826032).
	motd := cvar(ctestvar_dword_5d4594_826028()).restored(t)
	motdText := cvar(ctestvar_dword_5d4594_826032()).restored(t)
	// The windows of the Nox world: the popup at 815000, its flag at 815044, the list of the games
	// (at 815012), the value at 815056, the world (at 814980), the window at 815036 (of the popup of
	// 1307716), the flag of the creates or joins (at 815048), and the mode of the bounds of the
	// games (at 87412 of 0x587000).
	popup := cvar(ctestvar_dword_5d4594_815000()).restored(t)
	popupFlag := cvar(ctestvar_dword_5d4594_815044()).restored(t)
	gameList := cvar(ctestvar_nox_wol_wnd_gameList_815012()).restored(t)
	v815056 := cvar(ctestvar_dword_5d4594_815056()).restored(t)
	world := cvar(ctestvar_nox_wol_wnd_world_814980()).restored(t)
	w815036 := cmemmap(0x5D4594, 815036, 4).restored(t)
	popup2 := cvar(ctestvar_dword_5d4594_1307716()).restored(t)
	createOrJoin := cvar(ctestvar_nox_game_createOrJoin_815048()).restored(t)
	bounds := cvar(ctestvar_dword_587000_87412()).restored(t)
	// The windows of the options of the video (at 1309820 and 1309824).
	video := cvar(ctestvar_dword_5d4594_1309820()).restored(t)
	video2 := cvar(ctestvar_dword_5d4594_1309824()).restored(t)
	// The responses of the functions of the windows of the tests (of their indexes), and their
	// widget data (of blocks of the tests).
	var (
		resps   []gui.WindowEventResp
		widgets testMems
	)
	fnc94 := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		a1, a2 := ev.EventArgsC()
		calls = append(calls, "94", tg.refWin(win), ev.EventCode(), uint32(a1), uint32(a2))
		if i, ok := tg.refWin(win).(int); ok {
			return resps[i]
		}
		return nil
	}
	// words are the words of the windows, the blocks of their widget data, and the handles of the
	// images (of no words, but for their refs), with the pointers into them as refs.
	words := func() []uint32 {
		var mems testMems
		for _, w := range tg.wins {
			mems = append(mems, cmemAt(w.C(), int(unsafe.Sizeof(gui.Window{}))))
		}
		return append(append(mems, widgets...), hnds...).words()
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		rnd = r
		for _, w := range tg.wins {
			w.WidgetData = nil
		}
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls, winFile, fileFnc, resps, widgets = nil, nil, nil, nil, nil
		sounds.set32(0, 0)
		cl.Cursor = gui.Cursor(100 + r.IntN(20))
		coord := func() uint32 {
			return []uint32{0, 1, 10, 32, 33, 64, 100, 200, r.Uint32() % 300, r.Uint32() % 300, 0xFFFFFFFF}[r.IntN(11)]
		}
		// newWin adds a window of the id (of the parent, if any) of random flags, of the function of
		// the test (of a random response), and of random sizes and offsets.
		newWin := func(parent *gui.Window, id uint) *gui.Window {
			tg.add(parent, id, []uint32{0, 0, 0x8, 0x10, 0x10, 0x18, 0x1, 0x400, 0x410}[r.IntN(9)])
			w := tg.wins[len(tg.wins)-1]
			w.SetFunc94(fnc94)
			resps = append(resps, []gui.WindowEventResp{nil, nil, gui.RawEventResp(0), gui.RawEventResp(1), gui.RawEventResp(7)}[r.IntN(5)])
			m := cmemAt(w.C(), 32)
			m.set32(8, coord())
			m.set32(12, coord())
			m.set32(16, coord())
			m.set32(20, coord())
			return w
		}
		// win is a window of the tests, or none.
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 2); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The roots (1 to 3, of random ids) and their children (of the ids 4203 to 4206, or others,
			// of random parents); the window of the file one of the roots, of the windows of the ids
			// 4203 and 4204 (with a child) always; the widget data of the windows (of none, or of
			// blocks of random words), of the window of the id 4203 always.
			nroots := 1 + r.IntN(3)
			for i := 0; i < nroots; i++ {
				newWin(nil, []uint{0, 1, 4203, 4204, 4205, 77}[r.IntN(6)])
			}
			for i, n := 0, r.IntN(9); i < n; i++ {
				newWin(tg.wins[r.IntN(len(tg.wins))], []uint{4203, 4204, 4205, 4206, 4206, 0, 9}[r.IntN(7)])
			}
			winFile = tg.wins[r.IntN(nroots)]
			if winFile.ChildByID(4203) == nil {
				newWin(winFile, 4203)
			}
			if winFile.ChildByID(4204) == nil {
				newWin(winFile, 4204)
			}
			if c := winFile.ChildByID(4204); c.Field100() == nil || r.IntN(4) == 0 {
				newWin(c, []uint{0, 4205, 4206, 9}[r.IntN(4)])
			}
			for _, w := range tg.wins {
				if r.IntN(3) == 0 && w != winFile.ChildByID(4203) {
					continue
				}
				d := newCmem(t, 48)
				for off := 0; off < 48; off += 4 {
					d.set32(off, r.Uint32()&0xFFFF)
				}
				w.WidgetData = d.ptr(0)
				widgets = append(widgets, d)
			}
			for k, n := 0, r.IntN(3); k < n; k++ {
				tg.wins[r.IntN(len(tg.wins))].StackPush()
			}
			motd.set32(0, r.Uint32())
			motdText.set32(0, r.Uint32())
			v := ctest_nox_xxx_guiMotdLoad_4465C0()
			ret = []any{tg.ref(uint32(v)), tg.ref(motd.u32(0)), tg.ref(motdText.u32(0))}
			// The proc of the window (of the event of the click, 16391, of the hide of the window of
			// the messages, and of another one).
			if fileFnc != nil && r.IntN(2) == 0 {
				calls = append(calls, "proc", fileFnc(winFile, &gui.RawEvent{Event: 16391}), tg.state())
				calls = append(calls, "proc", fileFnc(winFile, &gui.RawEvent{Event: 16390}), tg.state())
			}
		case 1:
			// The windows (roots and children), the popup (none, or one of them, of a parent or not),
			// its flag, the list of the games, the world, the window at 815036 and the popup at
			// 1307716 (none, or ones of them), the value at 815056, the flags of the creates or joins
			// and of the bounds, the result of sub_44A4A0, and the mouse (of the bounds of the popup
			// grown of 32 on every side, of the window at 815036, of the bounds of the games, or
			// random).
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				newWin(nil, uint(r.IntN(3)))
			}
			for i, n := 0, r.IntN(4); i < n; i++ {
				newWin(tg.wins[r.IntN(len(tg.wins))], uint(r.IntN(3)))
			}
			for k, n := 0, r.IntN(3); k < n; k++ {
				tg.wins[r.IntN(len(tg.wins))].StackPush()
			}
			if r.IntN(3) == 0 {
				cl.GUI.Focus(tg.wins[r.IntN(len(tg.wins))])
			}
			calls = nil
			popup.set32(0, win())
			if r.IntN(3) != 0 {
				popup.set32(0, uint32(uintptr(tg.wins[r.IntN(len(tg.wins))].C())))
			}
			popupFlag.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			gameList.set32(0, win())
			v815056.set32(0, r.Uint32())
			world.set32(0, win())
			w815036.set32(0, win())
			popup2.set32(0, []uint32{0, win()}[r.IntN(2)])
			createOrJoin.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			bounds.set32(0, []uint32{0xFFFFFFFF, 0xFFFFFFFF, 0, 1, r.Uint32()}[r.IntN(5)])
			ret4A4 = []int{0, 0, 1, -1, 0x100, int(int32(r.Uint32()))}[r.IntN(6)]
			// abs is the position and the size of the window of the address p (of the offsets of its
			// parents), or zeroes.
			abs := func(p uint32) (int32, int32, int32, int32) {
				w := tg.win(p)
				if w == nil {
					return 0, 0, 0, 0
				}
				m := cmemAt(w.C(), 32)
				x, y := m.u32(16), m.u32(20)
				for par := w.Parent(); par != nil; par = par.Parent() {
					pm := cmemAt(par.C(), 32)
					x += pm.u32(16)
					y += pm.u32(20)
				}
				return int32(x), int32(y), int32(m.u32(8)), int32(m.u32(12))
			}
			px, py, pw, ph := abs(popup.u32(0))
			qx, qy, qw, qh := abs(w815036.u32(0))
			pos := func(p, s, q, qs int32, b []int32) int {
				switch r.IntN(4) {
				case 0:
					return int([]int32{p - 33, p - 32, p - 31, p + s + 31, p + s + 32, p + s + 33, p, p + s}[r.IntN(8)])
				case 1:
					return int([]int32{q - 1, q, q + 1, q + qs - 1, q + qs, q + qs + 1}[r.IntN(6)])
				case 2:
					return int(b[r.IntN(len(b))])
				}
				return int(int32(r.Uint32()%700) - 50)
			}
			testMouse = image.Point{
				X: pos(px, pw, qx, qw, []int32{0xD8, 0xD9, 0x257, 0x258, 0xE2, 0xE3, 0x24D, 0x24E, 0x150}),
				Y: pos(py, ph, qy, qh, []int32{0x1B, 0x1C, 0x1C2, 0x1C3, 0x25, 0x26, 0x1B8, 0x1B9, 0x100}),
			}
			v := ctest_sub_438C80(int32(r.Uint32()), int32(r.Uint32()))
			ret = []any{v, int(cl.Cursor), tg.ref(popup.u32(0)), popupFlag.u32(0), tg.ref(gameList.u32(0)), v815056.u32(0),
				tg.ref(world.u32(0)), tg.ref(w815036.u32(0)), tg.ref(popup2.u32(0)), createOrJoin.u32(0), bounds.u32(0)}
		default:
			// The windows of the options (none, or roots of children of the ids 311 to 314, or
			// others), other roots (of children of those ids too), the cut size of the video, and
			// the width of the tabs.
			for i, n := 0, 1+r.IntN(3); i < n; i++ {
				newWin(nil, []uint{0, 311, 312, 313, 314, 315}[r.IntN(6)])
			}
			for i, n := 0, r.IntN(9); i < n; i++ {
				newWin(tg.wins[r.IntN(len(tg.wins))], []uint{311, 312, 313, 314, 310, 315, 0}[r.IntN(7)])
			}
			for k, n := 0, r.IntN(3); k < n; k++ {
				tg.wins[r.IntN(len(tg.wins))].StackPush()
			}
			video.set32(0, win())
			if r.IntN(3) != 0 {
				video.set32(0, uint32(uintptr(tg.wins[r.IntN(len(tg.wins))].C())))
			}
			video2.set32(0, win())
			cut = []int{-1, 0, 50, 69, 70, 71, 75, 79, 80, 81, 85, 89, 90, 91, 100, 0x7FFFFFFF, -0x80000000, int(int32(r.Uint32()))}[r.IntN(18)]
			rr.tab = []int{0, 1, 15, 4, int(int32(r.Uint32()))}[r.IntN(5)]
			v := ctest_sub_4ADA40()
			ret = []any{v, rr.tab, tg.ref(video.u32(0)), tg.ref(video2.u32(0))}
		}
		res = append(res, ret, calls, tg.state(), words(), sounds.u32(0))
	}
	require.Equal(t, "ab54b2903f8886feae250bc149e0d00274b8d36e", hashResults(res...))
}
