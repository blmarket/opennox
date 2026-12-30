package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the draws of the windows of the flags of the CTF, of the images at
// the center of the screen, and of the windows of the colors of the selection of the colors. The
// expected values are those of the original C code.

func TestFlagsCenterImagesSelColors(t *testing.T) {
	s := newTestServer(t)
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
	// The states of the flags (of 16 bytes, at 1045612, by the ids of the windows of 107 of their
	// low bytes, and of 128 bytes at 1045740, by the others) and the image of their borders (at
	// 1045632), the images at the center of the screen (of 8, at 1096564, of their frames at
	// 1096596 and their points at 151208 of 0x587000, and the word after them, at 1096628, kept),
	// the colors of the selection (of 3 bytes, of rows of 32, at 1307796), and the size of the
	// screen.
	flags := cmemmap(0x5D4594, 1045612, 256).restored(t)
	center := cmemmap(0x5D4594, 1096564, 68).restored(t)
	points := cmemmap(0x587000, 151208, 64).restored(t)
	colors := cmemmap(0x5D4594, 1307796, 1308084-1307796).restored(t)
	width := cvar(ctestvar_nox_win_width()).restored(t)
	height := cvar(ctestvar_nox_win_height()).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		coord := func() uint32 {
			return []uint32{0, 1, 2, 3, 4, 10, 0xFFFFFFFF, 0xFFFFFFFE, 0x80000000, 0x7FFFFFFF, rnd.Uint32() & 0xFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(13)]
		}
		// The window (of a parent or not, of their offsets at 16, its ends at 24, its flags at 4,
		// and its images at 60, 68 and 84, of its draw data at 36).
		var parent *gui.Window
		if rnd.IntN(2) == 0 {
			tg.add(nil, 1, 0)
			parent = tg.wins[0]
			pm := cmemAt(parent.C(), 404)
			pm.set32(16, coord())
			pm.set32(20, coord())
		}
		tg.add(parent, 0, 0)
		win := tg.wins[len(tg.wins)-1]
		w := cmemAt(win.C(), 404)
		// (Of its flags and its data at 32 restored after the call, for its destruction.)
		oldFlags, oldData := w.u32(4), w.u32(32)
		w.set32(4, []uint32{0, 0x20, 0x8, 0x28, 0xFFFFFFDF, rnd.Uint32()}[rnd.IntN(6)])
		for _, off := range []int{16, 20, 24, 28} {
			w.set32(off, coord())
		}
		for _, off := range []int{60, 68, 84} {
			w.set32(off, handles[rnd.IntN(len(handles))])
		}
		width.set32(0, coord())
		height.set32(0, coord())
		var ret any
		switch rnd.IntN(3) {
		case 0:
			// The states (of 0, 1, 2, or others) of the windows of the ids of 107 to 122 of their
			// low bytes, or of the others (of 128 to 255 below 107 of them: not of the image of the
			// borders, nor of the other globals between them).
			for i := range flags {
				if i < 20 || i >= 128 {
					flags[i] = []uint8{0, 1, 2, 3, 0xFF, uint8(rnd.Uint32())}[rnd.IntN(6)]
				}
			}
			flags.set32(20, handles[rnd.IntN(len(handles))])
			ind := []uint32{0, 1, 15, 19, 128, 129, 148, 149, 254, 255, uint32(rnd.IntN(20)), uint32(128 + rnd.IntN(128))}[rnd.IntN(12)]
			w.set32(0, rnd.Uint32()&^0xFF|(ind+107)&0xFF)
			ret = ctest_sub_455CD0(w.ptr(0), (*gui.WindowData)(w.ptr(36)))
		case 1:
			// The images (of their frames of the frame of the game, before it or after it, of the
			// wraps too, or none) and their points.
			frame := coord()
			s.SetFrame(frame)
			for i := 0; i < 8; i++ {
				center.set32(4*i, handles[rnd.IntN(len(handles))])
				center.set32(32+4*i, []uint32{0, frame, frame - 1, frame - 3, frame - 4, frame - 5, frame + 1, frame - 0x80000000, rnd.Uint32()}[rnd.IntN(9)])
				points.set32(8*i, coord())
				points.set32(8*i+4, coord())
			}
			center.set32(64, []uint32{0, frame, frame - 5, rnd.Uint32()}[rnd.IntN(4)])
			ret = []any{ctest_sub_476E90(), center.clone()[32:]}
		default:
			// The color (of its row at 32 of the window, of 0 to 2, and its column at 34, of 0 to
			// 31).
			for i := range colors {
				colors[i] = uint8(rnd.Uint32())
			}
			w.set16(32, uint16(rnd.IntN(3)))
			w.set16(34, uint16(rnd.IntN(32)))
			ret = ctest_sub_4A6D20(int32(w.addr(0)), int32(rnd.Uint32()))
		}
		w.set32(4, oldFlags)
		w.set32(32, oldData)
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2())
	}
	require.Equal(t, "6a403194b0ec990a3ff6880e2c23dbc123e8d443", hashResults(res...))
}
