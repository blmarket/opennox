package legacy

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the draws of the tails of the arrows, of the waypoints of the
// players, and of the black powder. The expected values are those of the original C code.

// testRender214 is a renderer of the test client (of testRender201) that records its lines of
// the alpha enabled or not, and of the alpha.
type testRender214 struct {
	*testRender201
}

func (r *testRender214) DrawLineFromPoints(cl color.Color, arr ...image.Point) bool {
	*r.calls = append(*r.calls, "alpha", r.data.IsAlphaEnabled(), r.data.Alpha())
	return r.testRender201.DrawLineFromPoints(cl, arr...)
}

// testClient214 is a test client of the renderer.
type testClient214 struct {
	*testClient
	r *testRender214
}

func (c *testClient214) R2() Render2 { return c.r }

func TestArrowTailsWaypointsPowder(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender214{&testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}}
	rc := &testClient214{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	t.Cleanup(func() { s.SetTickRate(30) })
	// The colors of the tails of the arrows (of 64, at 1313012) and of the weak ones (at 1313268),
	// the colors at 940 and 956 of 0x85B3FC, and the table of the points of the circles (of pairs
	// of words, at 192088 of 0x587000).
	tails := cmemmap(0x5D4594, 1313012, 4*64).restored(t)
	weakTails := cmemmap(0x5D4594, 1313268, 4*64).restored(t)
	colors := cmemmap(0x85B3FC, 940, 20).restored(t)
	table := cmemmap(0x587000, 192088, 194140-192088).restored(t)
	vp, dr := newCmem(t, 24), newCmem(t, 512)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		calls = calls[:0]
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		r.data.SetAlphaEnabled(rnd.IntN(2) == 0)
		r.data.SetAlpha(uint8(rnd.Uint32()))
		r.line = rnd.IntN(2) == 0
		coord := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(7)]
		}
		// The viewport (of its words at 0, 4, 16 and 20) and the drawable (of its points at 12
		// and 432, its heights at 104 and 106, signed, and its end of the tail at 356).
		for off := 0; off < 24; off += 4 {
			vp.set32(off, coord())
		}
		for _, off := range []int{12, 16, 432, 436} {
			dr.set32(off, coord())
		}
		dr.set16(104, uint16(coord()))
		dr.set16(106, uint16(coord()))
		for i := range tails {
			tails[i] = uint8(rnd.Uint32())
			weakTails[i] = uint8(rnd.Uint32())
		}
		for i := range colors {
			colors[i] = uint8(rnd.Uint32())
		}
		// The frame and the rate of the game (of 6 frames at least: the C code divides by a third
		// of it).
		frame := coord()
		s.SetFrame(frame)
		s.SetTickRate([]uint32{6, 7, 30, 60, 90}[rnd.IntN(5)])
		var ret any
		switch rnd.IntN(4) {
		case 0, 1:
			// The end of the tail: of the frame, before or after it (of the wraps too).
			dr.set32(356, frame+[]uint32{0, 1, 2, 9, 10, 11, 50, 1000, 0x02000000, 0x04000000, 0xFFFFFFFF, 0x80000000, rnd.Uint32()}[rnd.IntN(13)])
			if rnd.IntN(2) == 0 {
				ret = ctest_nox_thing_arrow_tail_link_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
			} else {
				ret = ctest_nox_thing_weak_arrow_tail_link_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
			}
		case 2:
			// The table (of small words of the sign, or random ones).
			for i := 0; i < len(table); i += 4 {
				table.set32(i, []uint32{uint32(int32(rnd.IntN(33)) - 16), uint32(int32(rnd.IntN(4001)) - 2000), rnd.Uint32()}[rnd.IntN(3)])
			}
			ret = ctest_nox_thing_player_waypoint_draw(int32(vp.addr(0)), (*nox_drawable)(dr.ptr(0)))
		default:
			ret = ctest_nox_thing_black_powder_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0)))
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2(), r.data.IsAlphaEnabled(), r.data.Alpha())
	}
	require.Equal(t, "2518e13a013f869526bc9d174273ed441cef7545", hashResults(res...))
}
