package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the pops of the levels of the musics, the loads of the image of the
// chapters and of the animations of the birdies and the shields, and the deletes of the static
// sprites. The expected values are those of the original C code.

// testClient202 is a test client that records its deletes of the static sprites.
type testClient202 struct {
	*testClient
	deletes func(dr *client.Drawable)
}

func (c *testClient202) Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr *client.Drawable) {
	c.deletes(dr)
}

func TestMusicLevelPopLoadsSprites(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	// The blocks of the tests (of the images, the animations and the sprites).
	var blocks testMems
	for i := 0; i < 4; i++ {
		blocks = append(blocks, newCmem(t, 8))
	}
	var calls []any
	rc := &testClient202{testClient: GetClient().(*testClient), deletes: func(dr *client.Drawable) {
		calls = append(calls, "delete", exactRef(blocks, uint32(uintptr(dr.C()))))
	}}
	// The loads of the images (of images of the handles of the blocks, or none) and of the
	// animations (of the blocks, or none).
	var imgs []*noxrender.Image
	for _, b := range blocks {
		img := &noxrender.Image{}
		f := reflect.ValueOf(img).Elem().FieldByName("h")
		*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(b.ptr(0))
		imgs = append(imgs, img)
	}
	var loaded *noxrender.Image
	var anims []*ImageRef
	oldClient, oldImg, oldAnim := GetClient, Nox_xxx_gLoadImg, Nox_xxx_gLoadAnim
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "image", name)
		return loaded
	}
	Nox_xxx_gLoadAnim = func(name string) *ImageRef {
		calls = append(calls, "anim", name)
		var a *ImageRef
		if len(anims) != 0 {
			a, anims = anims[0], anims[1:]
		}
		return a
	}
	t.Cleanup(func() { GetClient, Nox_xxx_gLoadImg, Nox_xxx_gLoadAnim = oldClient, oldImg, oldAnim })
	// The modules of the musics (new ones, of each seed), not made for the tests, and the ticks of
	// their timers.
	oldMusic, oldTicks := MusicModule, interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return 0 }
	t.Cleanup(func() { MusicModule, interp.PlatformTicks = oldMusic, oldTicks })
	// The stacks of the musics (of 4 of 6 of 16 bytes) at 815772, the depths of the levels (of 4
	// bytes) at 816076, and the memory around them; the depth of the current stack and the level,
	// and the flags of the module (inited, of no driver).
	mem := cmemmap(0x5D4594, 815220, 1080).restored(t)
	depth := cvar(ctestvar_dword_5d4594_816368()).restored(t)
	level := cvar(ctestvar_dword_5d4594_816372()).restored(t)
	inited := cvar(ctestvar_dword_5d4594_816340()).restored(t)
	drv := cvar(ctestvar_dword_5d4594_816376()).restored(t)
	// The image of the chapters (at 832460), the animations (at 1096456), and the static sprites
	// (of 96, at 1303924, and the memory around them).
	chapter := cmemmap(0x5D4594, 832460, 4).restored(t)
	birdies := cmemmap(0x5D4594, 1096456, 8).restored(t)
	sprites := cmemmap(0x5D4594, 1303920, 4+4*96+16).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		calls = calls[:0]
		var ret any
		switch r.IntN(4) {
		case 0:
			// The level (of none, of small ones, of the sign), and the depth of the stack of the
			// level below (of small ones), in random memory.
			initMusic()
			drv.set32(0, 0)
			inited.set32(0, 0)
			for i := range mem {
				mem[i] = uint8(r.Uint32())
			}
			lv := []uint32{0, 0, 1, 2, 3, 4, 0x80000000, 0xFFFFFFFF, 0x80000001}[r.IntN(9)]
			level.set32(0, lv)
			depth.set32(0, r.Uint32())
			mem.set32(int(816076+4*(lv-1)-815220), []uint32{0, 0, 1, 2, 5, 6}[r.IntN(6)])
			before := MusicModule.GetCurrentBlock()
			ctest_sub_43DBA0()
			ret = []any{before, depth.u32(0), level.u32(0), MusicModule.GetCurrentBlock(), mem.clone()}
		case 1:
			// The image of the chapters (of none, of the image loaded), and the image loaded (of
			// none, or of a block).
			loaded = nil
			if r.IntN(3) != 0 {
				loaded = imgs[r.IntN(len(imgs))]
			}
			chapter.set32(0, r.Uint32())
			var a1 unsafe.Pointer
			if r.IntN(2) == 0 {
				a1 = blocks[r.IntN(len(blocks))].ptr(4)
			}
			v := ctest_sub_450AD0(a1)
			ret = []any{blocks.ref(uint32(uintptr(v))), blocks.ref(chapter.u32(0))}
		case 2:
			// The animations loaded (of none, or of the blocks).
			anims = anims[:0]
			for i := 0; i < 2; i++ {
				if r.IntN(3) == 0 {
					anims = append(anims, nil)
				} else {
					anims = append(anims, AsImageRefP(blocks[r.IntN(len(blocks))].ptr(0)))
				}
			}
			birdies.set32(0, r.Uint32())
			birdies.set32(4, r.Uint32())
			v := ctest_sub_473930()
			ret = []any{blocks.ref(uint32(uintptr(v))), blocks.ref(birdies.u32(0)), blocks.ref(birdies.u32(4))}
		default:
			// The static sprites (of none, or of the blocks), and memory around them (of a block
			// before them, or random after them).
			for i := 0; i < 96; i++ {
				if r.IntN(3) == 0 {
					sprites.set32(4+4*i, 0)
				} else {
					sprites.setPtr(4+4*i, blocks[r.IntN(len(blocks))])
				}
			}
			sprites.setPtr(0, blocks[r.IntN(len(blocks))])
			for i := 4 + 4*96; i < len(sprites); i++ {
				sprites[i] = uint8(r.Uint32())
			}
			ctest_nox_xxx_sprite_49C4F0()
			var slots []any
			for i := 0; i < 1+96; i++ {
				slots = append(slots, blocks.ref(sprites.u32(4*i)))
			}
			ret = []any{slots, sprites[4+4*96:].clone()}
		}
		res = append(res, ret, append([]any(nil), calls...))
	}
	require.Equal(t, "47838041682e32def0b29df554b928b03f906631", hashResults(res...))
}
