package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the draws of the spits of the spiders and of the particles. The
// expected values are those of the original C code.

func TestSpiderSpitsParticles(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}
	rc := &testClient201{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The color at 956 of 0x85B3FC, and the white color.
	shade := cmemmap(0x85B3FC, 956, 4).restored(t)
	white := cvar(ctestvar_nox_color_white_2523948()).restored(t)
	vp, dr, part := newCmem(t, 24), newCmem(t, 512), newCmem(t, 128)
	blocks := testMems{vp, dr, part}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		ctestCallbackArgs()
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.line = rnd.IntN(2) == 0
		coord := func() uint32 {
			return []uint32{0, 1, 2, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(8)]
		}
		shade.set32(0, rnd.Uint32())
		white.set32(0, rnd.Uint32())
		var ret any
		switch rnd.IntN(2) {
		case 0:
			// The viewport (of its words at 0, 4, 16 and 20) and the spit (of its points at 12
			// and 32, of the same coordinates too, and its height at 104, signed).
			for off := 0; off < 24; off += 4 {
				vp.set32(off, coord())
			}
			for _, off := range []int{12, 16, 32, 36} {
				dr.set32(off, coord())
			}
			if rnd.IntN(4) == 0 {
				dr.set32(32, dr.u32(12)+[]uint32{0, 1, 0xFFFFFFFF}[rnd.IntN(3)])
			}
			if rnd.IntN(4) == 0 {
				dr.set32(36, dr.u32(16)+[]uint32{0, 1, 0xFFFFFFFF}[rnd.IntN(3)])
			}
			dr.set16(104, uint16(coord()))
			ret = ctest_nox_thing_spider_spit_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		default:
			// The particle of the drawable (at 432: of its point at 80, of 16 bits of fractions,
			// and its function at 124, or none).
			dr.setPtr(432, part)
			part.set32(80, coord())
			part.set32(84, coord())
			dr.set32(12, coord())
			dr.set32(16, coord())
			part.set32(124, 0)
			if rnd.IntN(2) == 0 {
				part.set32(124, uint32(uintptr(ctestParticleCallback())))
			}
			ret = ctest_nox_thing_particle_draw(int32(vp.addr(0)), (*nox_drawable)(dr.ptr(0)))
			a1, _ := ctestCallbackArgs()
			ret = []any{ret, dr.u32(12), dr.u32(16), blocks.ref(uint32(a1))}
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2())
	}
	require.Equal(t, "30940cc9ae3f217631e9efa4c02f13a0d21bf93a", hashResults(res...))
}
