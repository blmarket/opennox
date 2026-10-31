package legacy

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the layouts of the lists of the classes of the access options of
// the servers and of the connection types of the general options of the servers. The expected
// values are those of the original C code.

// testFace235 is a font of the tests, of its index.
type testFace235 struct {
	font.Face
	i int
}

// fontIndex235 is the index of the font of the tests, or -1 for another one (or none).
func fontIndex235(fnt font.Face) int {
	if f, ok := fnt.(*testFace235); ok {
		return f.i
	}
	return -1
}

// testRender235 is a renderer of the test client that records its heights of fonts and its sizes
// of strings (of the fonts of its set, as their indexes): of the heights heights[0] for none and
// heights[1+i] for the font i, and of the sizes of the list sizes, in turn (of none past them).
type testRender235 struct {
	Render2
	calls   *[]any
	fonts   *noxrender.RenderFonts
	heights []int
	sizes   []image.Point
}

func (r *testRender235) GetFonts() *noxrender.RenderFonts { return r.fonts }

func (r *testRender235) FontHeight(fnt font.Face) int {
	i := fontIndex235(fnt)
	*r.calls = append(*r.calls, "font", i)
	return r.heights[i+1]
}

func (r *testRender235) GetStringSizeWrapped(fnt font.Face, s string, maxW int) image.Point {
	*r.calls = append(*r.calls, "size", fontIndex235(fnt), s, maxW)
	if len(r.sizes) == 0 {
		return image.Point{}
	}
	sz := r.sizes[0]
	r.sizes = r.sizes[1:]
	return sz
}

// testClient235 is a test client of the renderer.
type testClient235 struct {
	*testClient
	r *testRender235
}

func (c *testClient235) R2() Render2 { return c.r }

func TestServOptsAccessGeneralLayouts(t *testing.T) {
	s := newTestServer(t)
	sm := s.Strings()
	path := filepath.Join(t.TempDir(), "strings.json")
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender235{calls: &calls, fonts: &noxrender.RenderFonts{}}
	// The fonts (of handles of C memory, in the set of fonts of the renderer), a handle of no font
	// and no handle.
	ff := reflect.ValueOf(r.fonts).Elem().FieldByName("byPtr")
	byPtr := reflect.MakeMap(ff.Type())
	var fonts []uint32
	for i := 0; i < 3; i++ {
		h := newCmem(t, 4)
		e := reflect.New(ff.Type().Elem().Elem())
		e.Elem().FieldByName("Font").Set(reflect.ValueOf(&testFace235{i: i}))
		byPtr.SetMapIndex(reflect.ValueOf(h.ptr(0)), e)
		fonts = append(fonts, uint32(h.addr(0)))
	}
	fonts = append(fonts, uint32(newCmem(t, 4).addr(0)), 0)
	reflect.NewAt(ff.Type(), unsafe.Pointer(ff.UnsafeAddr())).Elem().Set(byPtr)
	rc := &testClient235{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The windows of the access options (at 1045516) and of the general options (at 1309812), and
	// the names of the strings of the connection types (at 173540 of 0x587000, of 4 words).
	accessWin := cvar(ctestvar_dword_5d4594_1045516()).restored(t)
	generalWin := cvar(ctestvar_dword_5d4594_1309812()).restored(t)
	names := cmemmap(0x587000, 173540, 16).restored(t)
	// The names of the strings (of the connection types, of another name and of none).
	var strs []uint32
	for _, name := range []string{"T1", "Cable", "ISDN", "Modem", "Other"} {
		strs = append(strs, uint32(newCstr(t, name).addr(0)))
	}
	strs = append(strs, 0)
	// The words of the windows (of their sizes, offsets and ends at 8 to 31).
	words := func() []any {
		var res []any
		for _, w := range tg.wins {
			res = append(res, cmemAt(w.C(), 404)[8:32].clone())
		}
		return res
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = nil
		// The strings (of the files of the C code, of the IDs of the classes and of the names of
		// the connection types, of none or of no values, of empty values or of texts).
		var ents []strman.Entry
		for _, id := range []string{"access.c:WARRIOR", "access.c:WIZARD", "access.c:CONJURER", "general.c:T1", "general.c:Cable", "general.c:ISDN", "general.c:Modem", "general.c:"} {
			switch rnd.IntN(4) {
			case 0:
			case 1:
				ents = append(ents, strman.Entry{ID: strman.ID(id)})
			case 2:
				ents = append(ents, strman.Entry{ID: strman.ID(id), Vals: []strman.Variant{{Str: ""}}})
			default:
				ents = append(ents, strman.Entry{ID: strman.ID(id), Vals: []strman.Variant{{Str: "text of " + id}}})
			}
		}
		data, err := json.Marshal(map[string]any{"entries": ents})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o644))
		require.NoError(t, sm.ReadJSON(path))
		// The heights of the fonts (signed, of wraps too).
		r.heights = r.heights[:0]
		for i := 0; i < 4; i++ {
			r.heights = append(r.heights, []int{0, 1, 7, 10, 16, -1, -2, 0x7FFFFFFF, -0x80000000, 0x1FFFFFFF, rnd.IntN(40), int(int32(rnd.Uint32()))}[rnd.IntN(12)])
		}
		// The widths of the strings (signed, of the same values as the ones before, of wraps of
		// the sum of 7 too), and their heights.
		r.sizes = r.sizes[:0]
		var widths []int32
		for i := 0; i < 4; i++ {
			w := []int32{0, 1, -1, 6, 7, 8, -7, -8, 30, 0x7FFFFFF8, 0x7FFFFFF9, 0x7FFFFFFF, -0x80000000, int32(rnd.IntN(200)) - 100, int32(rnd.Uint32())}[rnd.IntN(15)]
			if i > 0 && rnd.IntN(4) == 0 {
				w = widths[rnd.IntN(i)]
			}
			widths = append(widths, w)
			r.sizes = append(r.sizes, image.Point{X: int(w), Y: []int{0, 1, int(int32(rnd.Uint32()))}[rnd.IntN(3)]})
		}
		coord := func() uint32 {
			return []uint32{0, 1, 10, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, rnd.Uint32() & 0xFFFF, rnd.Uint32()}[rnd.IntN(8)]
		}
		// newWin adds a window of the id (of the parent, if any) of random sizes, offsets and ends,
		// and of a font.
		newWin := func(parent *gui.Window, id uint) *gui.Window {
			tg.add(parent, id, 0)
			w := tg.wins[len(tg.wins)-1]
			m := cmemAt(w.C(), 404)
			for off := 8; off < 32; off += 4 {
				m.set32(off, coord())
			}
			m.set32(236, fonts[rnd.IntN(len(fonts))])
			return w
		}
		// newTree adds a window of the id, of the children of all the ids (of random parents among
		// them, and some of them twice), after some windows (of ids among them too).
		newTree := func(id uint, ids ...uint) *gui.Window {
			for i := 0; i < rnd.IntN(3); i++ {
				newWin(nil, ids[rnd.IntN(len(ids))])
			}
			root := newWin(nil, id)
			kids := []*gui.Window{root}
			for _, k := range rnd.Perm(len(ids)) {
				n := 1
				if rnd.IntN(8) == 0 {
					n = 2
				}
				for j := 0; j < n; j++ {
					par := root
					if rnd.IntN(3) == 0 {
						par = kids[rnd.IntN(len(kids))]
					}
					kids = append(kids, newWin(par, ids[k]))
				}
			}
			return root
		}
		var ret any
		if rnd.IntN(2) == 0 {
			// The window of the access options (of the children of the ids 10122 to 10124, and
			// of the list of the classes of the id 10123).
			root := newTree(uint([]int{0, 1, 10120, 10122, 10124}[rnd.IntN(5)]), 10122, 10123, 10124)
			accessWin.set32(0, uint32(uintptr(root.C())))
			ret = ctest_sub_454640()
		} else {
			// The window of the general options (of the children of the ids 10315 to 10318, of
			// the list of the connection types of the id 10317 and of the window of the id 10316),
			// and the names of the strings of the connection types.
			root := newTree(uint([]int{0, 1, 10300, 10315, 10318}[rnd.IntN(5)]), 10315, 10316, 10317, 10318)
			generalWin.set32(0, uint32(uintptr(root.C())))
			for off := 0; off < 16; off += 4 {
				names.set32(off, strs[rnd.IntN(len(strs))])
			}
			// The width of the window of the id 10316 (of the widest of the strings plus 7, and
			// around it, in some).
			if rnd.IntN(2) == 0 {
				v3 := int32(0)
				for _, w := range widths {
					if w > v3 {
						v3 = w
					}
				}
				win := cmemAt(root.ChildByID(10316).C(), 404)
				win.set32(8, uint32(v3+7+int32(rnd.IntN(3))-1))
			}
			ret = ctest_sub_4AD4B0()
		}
		res = append(res, ret, calls, words(), len(r.sizes))
	}
	require.Equal(t, "5bfb3e61f1ee270dc21924947d8a43224b9ef273", hashResults(res...))
}
