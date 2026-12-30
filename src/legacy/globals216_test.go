package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the colors of the bars of the health and the mana, and of the
// materials of the projectiles and of the clothes. The expected values are those of the original C
// code.

func TestHealthManaColorsMaterials(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}
	rc := &testClient201{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The colors of the bars (at 1090284 and 1090280, and at 1091964 and 1092992), the colors of
	// the windows of the bars (nox_windows_arr_1093036, of 7), and the values of the bars (of 64,
	// of 24 bytes, at 1093196 and 1094732, and the word after them, at 1096268, kept).
	red := cvar(ctestvar_dword_5d4594_1090284()).restored(t)
	darkRed := cvar(ctestvar_dword_5d4594_1090280()).restored(t)
	green := cmemmap(0x5D4594, 1091964, 4).restored(t)
	darkGreen := cmemmap(0x5D4594, 1092992, 4).restored(t)
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	vals := cmemmap(0x5D4594, 1093196, 1096272-1093196).restored(t)
	// The classes of the projectiles and of the clothes (of 3, of the types 1 to 3, in lists of the
	// server), of their colors at 15 and their materials at 36, and the drawable (of its type at
	// 108 and its 4 things at 432, of their colors at 24, or none).
	oldProj, oldCloth := s.Modif.Dword_5d4594_251600, s.Modif.Dword_5d4594_251608
	t.Cleanup(func() { s.Modif.Dword_5d4594_251600, s.Modif.Dword_5d4594_251608 = oldProj, oldCloth })
	var classes, things testMems
	for i := 0; i < 6; i++ {
		classes = append(classes, newCmem(t, 88))
		things = append(things, newCmem(t, 32))
	}
	dr := newCmem(t, 512)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		r.data = &noxrender.RenderData{}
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
		// (The lists, of the classes of the types 1 to 3, in a random order.)
		for k, head := range []**server.Modifier{&s.Modif.Dword_5d4594_251600, &s.Modif.Dword_5d4594_251608} {
			*head = nil
			for _, i := range rnd.Perm(3) {
				c := classes[3*k+i]
				c.set32(4, uint32(1+i))
				c.set32(80, uint32(uintptr(unsafe.Pointer(*head))))
				*head = (*server.Modifier)(c.ptr(0))
			}
		}
		typ := uint32(rnd.IntN(5))
		dr.set32(108, typ)
		for i := 0; i < 4; i++ {
			dr.set32(432+4*i, 0)
			if rnd.IntN(3) != 0 {
				dr.setPtr(432+4*i, things[rnd.IntN(len(things))])
			}
		}
		// (The results are the pointers of the class or of the last thing, of their low bytes
		// of the last colors read.)
		find := func(head *server.Modifier) uint32 {
			for it := head; it != nil; it = it.Next80 {
				if it.TypeInd == typ {
					return uint32(uintptr(unsafe.Pointer(it)))
				}
			}
			return 0
		}
		result := func(v uint32, exp uint32) any {
			return []any{v == 0, v & 0xFF, (v^exp)>>8 == 0}
		}
		last := func(head *server.Modifier) uint32 {
			if find(head) == 0 {
				return 0
			}
			return dr.u32(444)
		}
		var ret any
		switch rnd.IntN(4) {
		case 0:
			for _, m := range []cmem{red, darkRed, green, darkGreen, arr, vals} {
				for i := range m {
					v := uint8(rnd.Uint32())
					if &m[0] == &arr[0] && i%20 < 4 {
						m[i] = 0
						continue
					}
					m[i] = v
				}
			}
			v := ctest_nox_xxx_guiHealthManaColorInit_470B00()
			ret = []any{uintptr(v) == uintptr(memmap.PtrOff(0x5D4594, 1096268)), red.clone(), darkRed.clone(), green.clone(), darkGreen.clone(), arr.clone(), vals.clone()}
		case 1:
			ret = result(ctest_sub_4B9650(int32(typ)), find(s.Modif.Dword_5d4594_251600))
		case 2:
			ret = result(ctest_sub_4B95D0((*nox_drawable)(dr.ptr(0))), last(s.Modif.Dword_5d4594_251600))
		default:
			ret = result(ctest_sub_4B96F0((*nox_drawable)(dr.ptr(0))), last(s.Modif.Dword_5d4594_251608))
		}
		res = append(res, ret, *r.data)
	}
	// Expected hash reflects keeping nox_windows_arr_1093036[i].win nil (GC-scanned pointer field).
	require.Equal(t, "1fa9e0a2dbf686e650273b10dc6ac14bc5a02af4", hashResults(res...))
}
