package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the materials of the weapons of the tables, of the draws of the
// items of the windows of the armors and of the identifies, and of the draws of the characters of
// the colors. The expected values are those of the original C code.

// testRender258 is a renderer of the test client (of testRender201) that records its data (of its
// materials) at its draws of the images.
type testRender258 struct {
	*testRender201
}

func (r *testRender258) DrawImageAt(img *noxrender.Image, pos image.Point) {
	r.testRender201.DrawImageAt(img, pos)
	*r.calls = append(*r.calls, *r.data)
}

// testClient258 is a test client of the renderer.
type testClient258 struct {
	*testClient
	r *testRender258
}

func (c *testClient258) R2() Render2 { return c.r }

func TestMaterialDrawsOfWeaponsItemsAndColors(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	// The weapons of the types of the tests (of bits of 0x1000 and up: the bits are the pointers
	// a2 of sub_4B8E10, and the Go runtime rejects the pointers below 4096 in the stacks it
	// copies), the 3 first of them of the classes of the projectiles and of the clothes.
	setTestTypes(t, s, "BattleAxe", "OgreAxe", "WarHammer", "StaffWooden")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	var types []uint32
	for _, n := range []string{"BattleAxe", "OgreAxe", "WarHammer", "StaffWooden"} {
		types = append(types, uint32(s.Types.IndByID(n)))
	}
	// (The bits of the weapons of the types, of a weapon of no type, of the last weapon, and of
	// none.)
	bits := []uint32{0x1000, 0x2000, 0x4000, 0x8000, 0x10000, 0x4000000, 0}
	// The images (of handles of C memory, in the bag of the renderer), and no handle.
	var calls []any
	r := &testRender258{&testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}}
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
	rc := &testClient258{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The classes of the projectiles and of the clothes (of 3, in lists of the server), of their
	// colors at 15 and their materials at 36, and the things (of their colors at 24).
	oldProj, oldCloth := s.Modif.Dword_5d4594_251600, s.Modif.Dword_5d4594_251608
	t.Cleanup(func() { s.Modif.Dword_5d4594_251600, s.Modif.Dword_5d4594_251608 = oldProj, oldCloth })
	var classes, things testMems
	for i := 0; i < 6; i++ {
		classes = append(classes, newCmem(t, 88))
		things = append(things, newCmem(t, 32))
	}
	// The drawables (of their types at 108, flags at 112, things at 432 and next at 368), the
	// lists of the drawables of the inventory, and the drawable of the identify.
	var drs testMems
	for i := 0; i < 6; i++ {
		drs = append(drs, newCmem(t, ctestDrawableSize))
	}
	lists := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	ident := cvar(ctestvar_dword_5d4594_1063116()).restored(t)
	// The table of the weapons of sub_4B8E10 (of 27 entries of 6 words, and a word after it), the
	// images of the armors of sub_4BF9F0 (of 27) and its image of the quiver (at 1319052).
	tbl := newCmem(t, 27*24+4)
	armors := newCmem(t, 27*4)
	quiver := cmemmap(0x5D4594, 1319052, 4).restored(t)
	// The window drawn and its parent, and its draw data (of its image at 24 and offsets at 60 and
	// 64).
	win := newCmem(t, ctestWindowSize)
	parent := newCmem(t, ctestWindowSize)
	data := newCmem(t, 72)
	// The globals of the colors of the characters: the windows of the grids of the colors (of
	// their cells at 32, of 3 rows of 32 colors at 1307796), of the checks (of their flags at 4),
	// the character (of its class at 67), the classes of its clothes, and the images of the
	// classes (at 16 of 0x973A20).
	var grids []cmem
	for _, g := range []func() (unsafe.Pointer, int){
		ctestvar_dword_5d4594_1308096, ctestvar_dword_5d4594_1308100, ctestvar_dword_5d4594_1308104,
		ctestvar_dword_5d4594_1308108, ctestvar_dword_5d4594_1308112, ctestvar_dword_5d4594_1308116,
		ctestvar_dword_5d4594_1308120, ctestvar_dword_5d4594_1308124, ctestvar_dword_5d4594_1308128,
		ctestvar_dword_5d4594_1308132, ctestvar_dword_5d4594_1308136, ctestvar_dword_5d4594_1308140,
		ctestvar_dword_5d4594_1308144, ctestvar_dword_5d4594_1308148,
	} {
		grids = append(grids, cvar(g()).restored(t))
	}
	var cloths []cmem
	for _, g := range []func() (unsafe.Pointer, int){
		ctestvar_dword_5d4594_1308156, ctestvar_dword_5d4594_1308160, ctestvar_dword_5d4594_1308164,
	} {
		cloths = append(cloths, cvar(g()).restored(t))
	}
	char := cvar(ctestvar_dword_5d4594_1307784()).restored(t)
	colors := cmemmap(0x5D4594, 1307796, 3*3*32).restored(t)
	images := cmemmap(0x973A20, 16, 704-16).restored(t)
	var wins []cmem
	for i := 0; i < 5; i++ {
		wins = append(wins, newCmem(t, 40))
	}
	charm := newCmem(t, 72)
	mems := append(testMems{tbl}, things...)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		r.data = &noxrender.RenderData{}
		coord := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, uint32(rnd.IntN(700) - 50), rnd.Uint32()}[rnd.IntN(7)]
		}
		for _, c := range classes {
			for i := range c {
				c[i] = uint8(rnd.Uint32())
			}
			c.set32(80, 0)
			// (Of the materials of 0 to 15, of the sign, or random.)
			for off := 36; off < 52; off += 4 {
				c.set32(off, []uint32{0, 1, 6, 15, 16, 0xFFFFFFFF, rnd.Uint32()}[rnd.IntN(7)])
			}
		}
		for _, th := range things {
			for i := range th {
				th[i] = uint8(rnd.Uint32())
			}
		}
		// (The lists, of the classes of the 3 first types, in a random order.)
		for k, head := range []**server.Modifier{&s.Modif.Dword_5d4594_251600, &s.Modif.Dword_5d4594_251608} {
			*head = nil
			for _, i := range rnd.Perm(3) {
				c := classes[3*k+i]
				c.set32(4, types[i])
				c.set32(80, uint32(uintptr(unsafe.Pointer(*head))))
				*head = (*server.Modifier)(c.ptr(0))
			}
		}
		// (The drawables of random types, of none, of the 4 types or not, of random flags of the
		// projectiles, the armors and the clothes, and of their things, or none.)
		for _, d := range drs {
			d.set32(108, []uint32{0, types[0], types[1], types[2], types[3], 5, 6, rnd.Uint32()}[rnd.IntN(8)])
			d.set32(112, []uint32{0, 0x1000, 0x1000000, 0x10000000, 0x2000000, 0x13001000, 0x2000001,
				0x2001000, 0xECFFEFFF, rnd.Uint32()}[rnd.IntN(10)])
			d.set32(368, 0)
			for i := 0; i < 4; i++ {
				d.set32(432+4*i, 0)
				if rnd.IntN(3) != 0 {
					d.setPtr(432+4*i, things[rnd.IntN(len(things))])
				}
			}
		}
		// (Of the window, of a parent or not.)
		for _, w := range []cmem{win, parent} {
			for off := 0; off < len(w); off += 4 {
				w.set32(off, rnd.Uint32()&0xFFFF)
			}
			w.set32(396, 0)
			w.set32(16, coord())
			w.set32(20, coord())
		}
		if rnd.IntN(2) == 0 {
			win.setPtr(396, parent)
		}
		for off := 0; off < len(data); off += 4 {
			data.set32(off, coord())
		}
		data.set32(24, handles[rnd.IntN(len(handles))])
		var ret any
		switch rnd.IntN(4) {
		case 0:
			// The materials of the weapons of the tables: of the entry of the bit (the first one,
			// if any; of random bits, of the types or not), of the class of its type (if any), and
			// of its things (or none).
			for i := 0; i < 27; i++ {
				tbl.set32(24*i, bits[rnd.IntN(len(bits))])
				if rnd.IntN(4) == 0 {
					tbl.set32(24*i, rnd.Uint32()&0xFFFF)
				}
				for k := 1; k <= 4; k++ {
					tbl.set32(24*i+4*k, 0)
					if rnd.IntN(3) != 0 {
						tbl.setPtr(24*i+4*k, things[rnd.IntN(len(things))])
					}
				}
				tbl.set32(24*i+20, rnd.Uint32()&0xFFFF)
			}
			tbl.set32(27*24, rnd.Uint32()&0xFFFF)
			bit := bits[rnd.IntN(len(bits))]
			if rnd.IntN(4) == 0 {
				bit = 0x1000 + uint32(rnd.IntN(0x10000))
			}
			v := ctest_sub_4B8E10(tbl.ptr(0), unsafe.Pointer(uintptr(bit)))
			ret = []any{bit, mems.ref(uint32(uintptr(v)))}
		case 1:
			// The draws of the items of the identifies: of the drawable (or none) of the classes
			// of the projectiles of its flags 0x11001000, of the clothes of its flag 0x2000000, or
			// none, and of the image of the draw data at the position of the window and the
			// offsets of the draw data.
			ident.set32(0, 0)
			if rnd.IntN(6) != 0 {
				ident.setPtr(0, drs[rnd.IntN(len(drs))])
			}
			ret = ctest_sub_466F50((*nox_window)(win.ptr(0)), data.ptr(0))
		case 2:
			// The draws of the items of the windows of the armors: of the drawable of the type of
			// the lists of the inventory (the first one, if any), of the classes of the clothes of
			// its flag 0x2000000 or of the projectiles, and of the image of the quiver or of the
			// index in the images.
			for k := 0; k < 9; k++ {
				lists.set32(4*k, 0)
			}
			for _, i := range rnd.Perm(len(drs))[:rnd.IntN(len(drs)+1)] {
				k := rnd.IntN(9)
				drs[i].set32(368, lists.u32(4*k))
				lists.setPtr(4*k, drs[i])
			}
			for i := 0; i < 27; i++ {
				armors.set32(4*i, handles[rnd.IntN(len(handles))])
			}
			quiver.set32(0, handles[rnd.IntN(len(handles))])
			typ := []uint32{0, types[0], types[1], types[2], types[3], 5, 6, rnd.Uint32()}[rnd.IntN(8)]
			var exp uint32
			for k := 0; k < 9 && exp == 0; k++ {
				for p := lists.u32(4 * k); p != 0 && exp == 0; {
					d := drs[(drs.ref(p)>>16)&0xFF]
					if d.u32(108) == typ {
						exp = p
					}
					p = d.u32(368)
				}
			}
			a7 := []uint32{0, 1, 0x80000000, rnd.Uint32()}[rnd.IntN(4)]
			v := ctest_sub_4BF9F0(int32(rnd.Uint32()&0xFFFF), int32(typ), int32(coord()), int32(coord()), armors.addr(0), int32(rnd.IntN(27)), int32(a7))
			ret = []any{exp == 0, v == int16(exp)}
		default:
			// The draws of the characters of the colors: of the colors of the cells of the grids
			// (of their rows and columns), of the checks of their flags 8, of the class of the
			// character (of 0 to 6, of the images of 0x973A20), and of the classes of the clothes.
			for _, w := range wins {
				for off := 0; off < len(w); off += 4 {
					w.set32(off, rnd.Uint32())
				}
				w.set16(32, uint16(rnd.IntN(3)))
				w.set16(34, uint16(rnd.IntN(32)))
				if rnd.IntN(3) == 0 {
					w.set16(34, []uint16{0, 31}[rnd.IntN(2)])
				}
			}
			for _, g := range grids {
				g.setPtr(0, wins[rnd.IntN(len(wins))])
			}
			for _, c := range cloths {
				c.setPtr(0, classes[rnd.IntN(len(classes))])
			}
			for i := range charm {
				charm[i] = uint8(rnd.Uint32())
			}
			charm.set8(67, uint8(rnd.IntN(7)))
			char.setPtr(0, charm)
			for i := range colors {
				colors[i] = uint8(rnd.Uint32())
			}
			for off := 0; off < len(images); off += 4 {
				images.set32(off, handles[rnd.IntN(len(handles))])
			}
			ret = ctest_sub_4A6DC0((*nox_window)(win.ptr(0)), int32(rnd.Uint32()))
		}
		res = append(res, ret, append([]any(nil), calls...), *r.data)
	}
	require.Equal(t, "76f3694f77a4af7e6b73d9e2fa1dfd7afcc9c166", hashResults(res...))
}
