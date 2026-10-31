package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the sets of the functions of the entry fields and of the progress
// bars, and of the creation of the buttons of the scroll boxes. The expected values are those of
// the original C code.

func TestEntryFieldsProgressBarsScrollButtons(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender210{calls: &calls, bag: &noxrender.RenderSprites{}, fonts: &noxrender.RenderFonts{}}
	// The images (of handles of C memory, in the bag of the renderer), and no handle.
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
	rc := &testClient210{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The drawing data (of its rectangles at 0 to 52), its saved copy (at 1305732) and the flag of
	// the save, of the draws of the images of the progress bars.
	curd := cvar(ctestvar_nox_draw_curDrawData_3799572()).restored(t)
	saved := cvar(ctestvar_dword_5d4594_1305748()).restored(t)
	copied := cmemmap(0x5D4594, 1305732, 44).restored(t)
	rd := newCmem(t, 1056)
	curd.setPtr(0, rd)
	// The creations of the buttons (recorded: of their parents, flags, positions, sizes and draw
	// datas, of their windows at 16 as references), of a result of the tests.
	var created *gui.Window
	oldNew := NewButtonOrCheckbox
	NewButtonOrCheckbox = func(parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData) *gui.Window {
		d := cmemAt(draw.C(), 332)
		data := d.clone()
		copy(data[16:20], []byte{0, 0, 0, 0})
		calls = append(calls, "new", tg.refWin(parent), uint32(status), px, py, w, h, tg.ref(d.u32(16)), data)
		return created
	}
	t.Cleanup(func() { NewButtonOrCheckbox = oldNew })
	// The data of the entry fields (of its text and IME text empty, and no password), and the draw
	// data of the creations of the buttons.
	entry := newCmem(t, 1056)
	src := newCmem(t, 332)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		created = nil
		coord := func() uint32 {
			return []uint32{0, 1, 7, 10, 100, 0xFFFFFFFF, 0xFFFFFFF9, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(11)]
		}
		// The colors (of none as 0x80000000, of the same low bits as none, or not).
		col := func() uint32 {
			return []uint32{0x80000000, 0x80000000, 0, 0x80010000, 0x7FFFFFFF, rnd.Uint32() & 0xFFFF, rnd.Uint32()}[rnd.IntN(7)]
		}
		// The colors of the draws and of the texts (of previous ones), the heights of the fonts and
		// the size of the strings (signed, of odd values too).
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.data.SetTextColor(noxcolor.RGBA5551(rnd.Uint32()))
		small := func() int {
			return int([]int32{0, 1, -1, 7, -7, 16, 33, int32(rnd.IntN(200)) - 100, int32(rnd.Uint32())}[rnd.IntN(9)])
		}
		r.heights = []int{small(), small(), small(), small()}
		r.size = image.Point{X: small(), Y: small()}
		// The window (of a parent or not, of their offsets at 16), its flags at 4 (of the sign bit
		// of their low byte or not, of none of the flag of the destroyed windows 0x800), its size
		// at 8 and its offsets.
		var parent *gui.Window
		if rnd.IntN(2) == 0 {
			tg.add(nil, 1, 0)
			parent = tg.wins[0]
			pm := cmemAt(parent.C(), 404)
			pm.set32(16, coord())
			pm.set32(20, coord())
		}
		tg.add(parent, 2, 0)
		win := tg.wins[len(tg.wins)-1]
		w := cmemAt(win.C(), 404)
		w.set32(4, []uint32{0, 8, 0x80, 0x88, 0x7F, 0xFF, 0x2000, 0x2088, 0x100, 0x180, 0x8000, 0x80000000, 0xFFFFF7FF, 0xFFFFF77F, rnd.Uint32() &^ 0x800}[rnd.IntN(15)])
		for _, off := range []int{8, 12, 16, 20} {
			w.set32(off, coord())
		}
		// The draw data of the window (at 36): its flags at 0, its style at 8 (of the flag 0x100 of
		// the events of the entry fields or not), no window at 16, its colors (at 20 to 52, and of
		// the text at 68: of none for the entry fields), its images (at 24 to 56), its text at 72
		// (of up to 5 chars) and no font at 200.
		own := w[36:368]
		own.set32(0, []uint32{0, 2, 4, 6, 1, 0xF9, rnd.Uint32()}[rnd.IntN(7)])
		own.set32(8, []uint32{0, 0x100, 0xFF, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(5)])
		own.set32(16, 0)
		for _, off := range []int{20, 28, 36, 44, 52, 68} {
			own.set32(off, col())
		}
		for _, off := range []int{24, 32, 40, 48, 56} {
			own.set32(off, handles[rnd.IntN(len(handles))])
		}
		for i := 0; i < 64; i++ {
			own.set16(72+2*i, 0)
		}
		n := rnd.IntN(6)
		for i := 0; i < n; i++ {
			own.set16(72+2*i, uint16('a'+rnd.IntN(26)))
		}
		own.set32(200, 0)
		// The functions of the window after their sets: its draw (of the default one as a panic, of
		// the renderer of none of the GUI), its tooltip function at 384 (of a mark before), and its
		// proc of the events 5, 7 and 18 (of the flags at 36 after them).
		w.set32(384, 0x1234)
		funcs := func() []any {
			func() {
				defer func() {
					if recover() != nil {
						calls = append(calls, "default")
					}
				}()
				win.Draw()
			}()
			out := []any{w.u32(384), win.Func93(&gui.RawEvent{Event: 5}), win.Func93(&gui.RawEvent{Event: 7}), w.u32(36)}
			return append(out, win.Func93(&gui.RawEvent{Event: 18}), w.u32(36))
		}
		var ret any
		switch op := rnd.IntN(6); op {
		case 0, 1:
			// The entry fields (of no window too): their data at 32 (of its mark at 1044 and its
			// width at 1042), and no color of the text.
			if rnd.IntN(8) == 0 {
				ret = ctest_nox_xxx_wndEdit_488830(0)
				break
			}
			entry.set32(1044, rnd.Uint32()|1)
			entry.set16(1042, uint16([]int32{0, 1, -1, 5, 0x7FFF, int32(rnd.IntN(40)), int32(rnd.Uint32())}[rnd.IntN(7)]))
			w.setPtr(32, entry)
			own.set32(68, 0x80000000)
			v := ctest_nox_xxx_wndEdit_488830(w.addr(0))
			ret = []any{tg.ref(uint32(v)), funcs(), entry.u32(1044)}
		case 2, 3:
			// The progress bars (of no window too): their values at 32, and the drawing data (of
			// its rectangles, of the saved copy and of the flag of the save).
			if rnd.IntN(8) == 0 {
				ret = ctest_sub_4CAFB0(0)
				break
			}
			w.set32(32, []uint32{0, 1, 50, 100, 101, 0xFFFFFFFF, uint32(rnd.IntN(200)) - 50, rnd.Uint32()}[rnd.IntN(8)])
			for off := 0; off < 52; off += 4 {
				rd.set32(off, uint32(rnd.IntN(400))-100)
			}
			for off := 0; off < 44; off += 4 {
				copied.set32(off, uint32(rnd.IntN(400))-100)
			}
			saved.set32(0, []uint32{0, 0, 0, 1}[rnd.IntN(4)])
			v := ctest_sub_4CAFB0(w.addr(0))
			ret = []any{tg.ref(uint32(v)), funcs(), rd[:52].clone(), copied.clone(), saved.u32(0)}
		default:
			// The buttons of the scroll boxes: of the window (of its size at 8), the flags (of the
			// flags 0x10 and 0x80 or not), and the draw data (of random words, of its style at 8:
			// of the flag 0x10 or not), of a button or none.
			for off := 0; off < 332; off += 4 {
				src.set32(off, rnd.Uint32())
			}
			src.set32(8, []uint32{0, 0x10, 0x8, 0x18, 0xEF, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(7)])
			a2 := []uint32{0, 0x10, 0x80, 0x90, 0x0C, 0xEF, 0xFF, 0x100, 0x1FF, 0x7F, 0xFFFFFFFF, 0x80000000, rnd.Uint32()}[rnd.IntN(13)]
			if rnd.IntN(2) == 0 {
				tg.add(win, 3, 0)
				created = tg.wins[len(tg.wins)-1]
			}
			v := ctest_nox_xxx_wndScrollBoxButtonCreate_4B5640(w.addr(0), int32(a2), src.addr(0))
			ret = []any{tg.ref(uint32(v))}
		}
		// (Of the flags and the tooltip of the window restored, for its destruction.)
		w.set32(4, 0)
		w.set32(384, 0)
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2(), r.data.TextColor())
	}
	require.Equal(t, "0101631081a4b9de3e715ff3a8a4099568ae3b71", hashResults(res...))
}
