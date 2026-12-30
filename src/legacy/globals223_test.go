package legacy

import (
	"fmt"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the images of the keys of the classes, the types of the spherical
// shields and of the sparks of the lightnings (and their colors), the images of the selection of
// the colors, and the checks of the glyphs of the hovers. The expected values are those of the
// original C code.

func TestKeysShieldsSparksImages(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	// The types of the things (of the shields, the sparks and the glyphs, in a scrambled order).
	names := []string{"SphericalShieldSE", "YellowSpark", "SphericalShieldN", "Glyph", "SphericalShieldW",
		"SphericalShieldNW", "BlueSpark", "SphericalShieldS", "SphericalShieldE", "GreenSpark",
		"SphericalShieldSW", "SphericalShieldNE"}
	testThingTypesNamed(t, GetClient().Cli(), names...)
	glyph := uint32(GetClient().Cli().Things.IndByID("Glyph"))
	require.NotZero(t, glyph)
	// The images loaded (of 4, or none: of a random one of each load), of the names loaded.
	var (
		calls []any
		imgs  []*noxrender.Image
		hnds  []uint32
		rnd   = newTestRand(0)
	)
	for i := 0; i < 4; i++ {
		// (Of the handles of C memory.)
		h := newCmem(t, 4)
		img := &noxrender.Image{}
		f := reflect.ValueOf(img).Elem().FieldByName("h")
		*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(h.ptr(0))
		imgs = append(imgs, img)
		hnds = append(hnds, uint32(h.addr(0)))
	}
	imgs = append(imgs, nil)
	oldImg := Nox_xxx_gLoadImg
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "image", name)
		return imgs[rnd.IntN(len(imgs))]
	}
	t.Cleanup(func() { Nox_xxx_gLoadImg = oldImg })
	// img is the index of the image of the word v, or v (of the random words).
	img := func(v uint32) any {
		for i, h := range hnds {
			if v == h {
				return []int{i}
			}
		}
		return v
	}
	imgWords := func(m cmem) []any {
		var res []any
		for off := 0; off+4 <= len(m); off += 4 {
			res = append(res, img(m.u32(off)))
		}
		return res
	}
	// The names of the loads (of 64 strings of the tests).
	var strs testMems
	for i := 0; i < 64; i++ {
		strs = append(strs, newCstr(t, fmt.Sprintf("name%d", i)))
	}
	// The table of the keys of the classes (of 6, of 20 bytes at 27332 of 0x587000: of their keys
	// at 0, names at 4 and images at 8), loaded once (of the flag at 251624).
	keys := cmemmap(0x587000, 27332, 120).restored(t)
	// (And the entry after them, of a key of the tests too.)
	after := cmemmap(0x587000, 27452, 20).restored(t)
	keysLoaded := cmemmap(0x5D4594, 251624, 4).restored(t)
	// The types of the shields (at 1313748 to 1313788), the colors and the types of the sparks of
	// the lightnings (at 1316424 to 1316532), and the images of the selection of the colors (of
	// their names at 180960 to 181396 of 0x587000, at 16 to 472 of 0x973A20 and at 1319052).
	shields := cmemmap(0x5D4594, 1313744, 48).restored(t)
	sparks := cmemmap(0x5D4594, 1316420, 116).restored(t)
	selNames := cmemmap(0x587000, 180960, 181396-180960).restored(t)
	selImgs := cmemmap(0x973A20, 12, 472-12+4).restored(t)
	cloak := cmemmap(0x5D4594, 1319048, 12).restored(t)
	// The glyph of the hovers (cached at 2523876), the player (at dword_8531A0_2576, of its byte at
	// 2251), and the drawable (of its type at 108).
	glyphs := cmemmap(0x5D4594, 2523876, 4).restored(t)
	player := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	pl, dr := newCmem(t, 2256), newCmem(t, 112)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd = newTestRand(seed)
		calls = calls[:0]
		var ret any
		switch rnd.IntN(5) {
		case 0:
			// The keys (of the bits, of the same ones, or others), of the names (or none) and the
			// images (or random words), loaded or not, in random memory.
			for i := range keys {
				keys[i] = uint8(rnd.Uint32())
			}
			for i := 0; i < 6; i++ {
				keys[20*i] = []uint8{1, 2, 4, 8, 16, 32, 64, 128, 0, uint8(rnd.Uint32())}[rnd.IntN(10)]
				keys.set32(20*i+4, 0)
				if rnd.IntN(8) != 0 {
					keys.setPtr(20*i+4, strs[rnd.IntN(len(strs))])
				}
				keys.set32(20*i+8, []uint32{0, hnds[rnd.IntN(len(hnds))], rnd.Uint32()}[rnd.IntN(3)])
			}
			keysLoaded.set32(0, []uint32{0, 0, 1, rnd.Uint32()}[rnd.IntN(4)])
			key := []uint8{1, 2, 4, 8, 16, 32, 64, 128, 0, uint8(rnd.Uint32())}[rnd.IntN(10)]
			// (Of the flags of a low byte of 0 too, and of the entry after them.)
			if rnd.IntN(4) == 0 {
				keysLoaded.set32(0, []uint32{0x100, 0x80000000, 0xFFFFFF00}[rnd.IntN(3)])
			}
			for i := range after {
				after[i] = uint8(rnd.Uint32())
			}
			after[0] = []uint8{key, key, 1, uint8(rnd.Uint32())}[rnd.IntN(4)]
			after.set32(8, hnds[rnd.IntN(len(hnds))])
			// (Of the names as their indexes.)
			var words []any
			for off := 0; off < len(keys); off += 4 {
				if off%20 == 4 {
					words = append(words, exactRef(strs, keys.u32(off)))
				} else {
					words = append(words, img(keys.u32(off)))
				}
			}
			ret = []any{img(uint32(ctest_sub_413420(int8(key)))), keysLoaded.u32(0), words}
		case 1:
			for i := range shields {
				shields[i] = uint8(rnd.Uint32())
			}
			ret = []any{ctest_nox_xxx_spriteShieldLoad_4B7F90(), shields.clone()}
		case 2:
			for i := range sparks {
				sparks[i] = uint8(rnd.Uint32())
			}
			ret = []any{ctest_nox_xxx_prepareLightningEffects_4BAB30(), sparks.clone()}
		case 3:
			// The names (or none) of the images of the selection, in random memory.
			for i := 0; i < len(selNames); i += 4 {
				selNames.set32(i, 0)
				if rnd.IntN(8) != 0 {
					selNames.setPtr(i, strs[rnd.IntN(len(strs))])
				}
			}
			for i := range selImgs {
				selImgs[i] = uint8(rnd.Uint32())
			}
			for i := range cloak {
				cloak[i] = uint8(rnd.Uint32())
			}
			ret = []any{ctest_sub_4BFAD0(), imgWords(selImgs), imgWords(cloak)}
		default:
			// The glyph cached (or none, or another type), the player (or none, of its byte of 0,
			// 1, or others), and the type of the drawable (of the glyph, of the cache, or others).
			cached := []uint32{0, 0, glyph, glyph + 1, rnd.Uint32()}[rnd.IntN(5)]
			glyphs.set32(0, cached)
			player.set32(0, 0)
			if rnd.IntN(4) != 0 {
				player.setPtr(0, pl)
			}
			pl[2251] = []uint8{0, 1, 2, 0xFF}[rnd.IntN(4)]
			dr.set32(108, []uint32{glyph, cached, glyph + 1, 0, rnd.Uint32()}[rnd.IntN(5)])
			// (Of the bytes after the byte of the player, of 0 or not.)
			for i := 2252; i < 2256; i++ {
				pl[i] = []uint8{0, 0, uint8(rnd.Uint32())}[rnd.IntN(3)]
			}
			ret = []any{ctest_nox_xxx_client_57B400((*client.Drawable)(intPtr(int32(dr.addr(0))))), glyphs.u32(0)}
		}
		res = append(res, ret, append([]any(nil), calls...))
	}
	require.Equal(t, "8a7f7dc976cf98f576121b91c28023e001ce5116", hashResults(res...))
}
