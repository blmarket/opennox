package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the deletes of the lists of sprites and of the sprites of rays, and
// of the draws of the shiny spots. The expected values are those of the original C code.

func TestSpriteListsRaysShinySpots(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	// The blocks of the tests (of the drawables, the viewports, the animations and the images).
	var blocks testMems
	for i := 0; i < 12; i++ {
		blocks = append(blocks, newCmem(t, 1024))
	}
	var calls []any
	r := &testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}
	byHandle := map[noxrender.ImageHandle]*noxrender.Image{}
	for i := 0; i < 3; i++ {
		img := noxrender.NewRawImage(0, nil)
		byHandle[noxrender.ImageHandle(blocks[i].ptr(0))] = img
		r.imgs = append(r.imgs, img)
	}
	f := reflect.ValueOf(r.bag).Elem().FieldByName("byHandle")
	*(*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(f.UnsafeAddr())) = byHandle
	// The client of the renderer, of its deletes of the static sprites recorded.
	rc := &testClient209{testClient202: &testClient202{testClient: GetClient().(*testClient), deletes: func(dr *client.Drawable) {
		calls = append(calls, "delete", blocks.ref(uint32(uintptr(dr.C()))))
	}}, r: r}
	var anim *ImageRef
	oldClient, oldAnim := GetClient, Nox_xxx_gLoadAnim
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadAnim = func(name string) *ImageRef {
		calls = append(calls, "anim", name)
		return anim
	}
	t.Cleanup(func() { GetClient, Nox_xxx_gLoadAnim = oldClient, oldAnim })
	// The list of sprites (of 96, at 1303540) and the static sprites after it (of 96, at 1303924),
	// the count of the list (at 1304308), the flag at 1321800, and the animation of the shiny spots
	// (at 1321524).
	list := cmemmap(0x5D4594, 1303540, 4*192).restored(t)
	count := cmemmap(0x5D4594, 1304308, 4).restored(t)
	flag := cvar(ctestvar_dword_5d4594_1321800()).restored(t)
	shiny := cmemmap(0x5D4594, 1321524, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		coord := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(7)]
		}
		// The sprites of the lists (of none, or of the blocks).
		for i := 0; i < 192; i++ {
			list.set32(4*i, 0)
			if rnd.IntN(3) != 0 {
				list.setPtr(4*i, blocks[3+rnd.IntN(8)])
			}
		}
		var ret any
		switch rnd.IntN(3) {
		case 0:
			// The count of the list (of none, of the static sprites after it, or of the sign), and
			// the flag.
			count.set32(0, []uint32{0, 0, 1, 2, 3, 50, 95, 96, 97, 150, 192, 0x80000000, 0xFFFFFFFF}[rnd.IntN(13)])
			flag.set32(0, rnd.Uint32())
			ctest_nox_xxx_spriteDeleteSomeList_49C4B0()
			ret = []any{count.u32(0), flag.u32(0)}
		case 1:
			// The ray (of its words at 3 and 5), and the words of the static sprites at 437 and 441
			// (of the words of the ray, or of their high bits too, or random).
			ray := blocks[11]
			words := []uint32{0, 1, 2, 0x100, 0x102}
			ray.set16(3, uint16(words[rnd.IntN(len(words))]))
			ray.set16(5, uint16(words[rnd.IntN(len(words))]))
			for i := 3; i < 11; i++ {
				for _, off := range []int{437, 441} {
					blocks[i].set32(off, append(words, 0x10000, 0x10002, rnd.Uint32())[rnd.IntN(len(words)+3)])
				}
			}
			if rnd.IntN(4) == 0 {
				// (Of the sprite of the ray in the last slot only, or as the count after the slots
				// only.)
				for i := 96; i < 192; i++ {
					list.set32(4*i, 0)
				}
				m := blocks[10]
				m.set32(437, uint32(ray.u16(3)))
				m.set32(441, uint32(ray.u16(5)))
				count.set32(0, 0)
				if rnd.IntN(2) == 0 {
					list.setPtr(4*191, m)
				} else {
					count.setPtr(0, m)
				}
			}
			ctest_nox_xxx_clientRemoveRayEffect_49C450(int32(ray.addr(0)))
			ret = blocks.ref(count.u32(0))
		default:
			// The animation (cached, or loaded: of none, or of the blocks), of its frames (at 96: of
			// their count at 8, and their images at 4), the frame of the game, and the drawable
			// (of its point at 12, its heights at 104 and 106, signed, and its offset of the frame
			// at 128) and the viewport (of its words at 0, 4, 16 and 20).
			a, frames, imgs := blocks[3], blocks[4], blocks[5]
			a.setPtr(96, frames)
			frames.setPtr(4, imgs)
			frames.set8(8, []uint8{1, 1, 2, 3, 7, 8, 255, uint8(1 + rnd.IntN(255))}[rnd.IntN(8)])
			for i := 0; i < 256; i++ {
				imgs.set32(4*i, []uint32{0, uint32(blocks[0].addr(0)), uint32(blocks[1].addr(0)), uint32(blocks[2].addr(0))}[rnd.IntN(4)])
			}
			anim = AsImageRefP(a.ptr(0))
			shiny.set32(0, 0)
			if rnd.IntN(2) == 0 {
				shiny.setPtr(0, a)
			}
			s.SetFrame(coord())
			dr, vp := blocks[6], blocks[7]
			for _, off := range []int{12, 16, 128} {
				dr.set32(off, coord())
			}
			dr.set16(104, uint16(coord()))
			dr.set16(106, uint16(coord()))
			for _, off := range []int{0, 4, 16, 20} {
				vp.set32(off, coord())
			}
			ret = ctest_nox_xxx_drawShinySpot_4C4F40((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0)))
			ret = []any{ret, blocks.ref(shiny.u32(0))}
		}
		var slots []any
		for i := 0; i < 192; i++ {
			slots = append(slots, blocks.ref(list.u32(4*i)))
		}
		res = append(res, ret, append([]any(nil), calls...), slots)
	}
	require.Equal(t, "57462a50ab4e21129028c889629042ea2b0d77f8", hashResults(res...))
}

// testClient209 is a test client of the renderer (of testRender201), of its deletes of the static
// sprites recorded.
type testClient209 struct {
	*testClient202
	r *testRender201
}

func (c *testClient209) R2() Render2 { return c.r }
