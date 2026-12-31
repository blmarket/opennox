package noxrender

import (
	"image"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/stretchr/testify/require"
)

func TestDifferentialPrimitives(t *testing.T) {
	r, d, pix := newTestRenderer(64, 64)
	red := noxcolor.RGB5551Color(248, 0, 0)
	green := noxcolor.RGB5551Color(0, 248, 0)
	blue := noxcolor.RGB5551Color(0, 0, 248)
	white := noxcolor.RGB5551Color(248, 248, 248)

	// DrawPixel: unclipped, clipped-in, clipped-out.
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	r.DrawPixel(image.Pt(5, 5), red)
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(5, 5)])

	d.SetClip(true)
	d.SetClipRect2(image.Rect(10, 10, 50, 50))
	r.DrawPixel(image.Pt(5, 5), green) // outside ClipRect2 -> ignored
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(5, 5)])
	r.DrawPixel(image.Pt(12, 12), green) // inside ClipRect2 -> drawn
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(12, 12)])

	// DrawLineHorizontal: swapped x, all clip rejection branches, clamping, opaque + alpha.
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	d.SetClip(true)
	d.SetClipRect2(image.Rect(10, 10, 30, 30))
	r.DrawLineHorizontal(35, 15, 40, red) // xmin > rect.Max.X
	r.DrawLineHorizontal(2, 15, 5, red)   // xmax < rect.Min.X
	r.DrawLineHorizontal(12, 5, 20, red)  // y < rect.Min.Y
	r.DrawLineHorizontal(12, 35, 20, red) // y > rect.Max.Y
	// Verify none of the rejected lines modified pixel (15, 15) or (15, 5).
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(15, 15)])
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(15, 5)])

	// Swapped endpoints crossing both left and right clip boundaries.
	r.DrawLineHorizontal(40, 15, 2, red)
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(9, 15)])
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(10, 15)])
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(30, 15)])
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(31, 15)])

	// Alpha-enabled horizontal line.
	d.SetAlphaEnabled(true)
	d.SetAlpha(0x80)
	r.DrawLineHorizontal(10, 15, 20, blue)
	require.NotEqual(t, uint16(red), pix.Pix[pix.PixOffset(15, 15)])
	require.NotEqual(t, uint16(0), pix.Pix[pix.PixOffset(15, 15)])
	d.SetAlphaEnabled(false)

	// drawLineVertical: swapped y, all clip rejection branches, clamping.
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	d.SetClip(true)
	d.SetClipRect2(image.Rect(10, 10, 30, 30))
	r.drawLineVertical(15, 35, 40, red) // ymin > rect.Max.Y
	r.drawLineVertical(15, 2, 5, red)   // ymax < rect.Min.Y
	r.drawLineVertical(5, 12, 20, red)  // x < rect.Min.X
	r.drawLineVertical(35, 12, 20, red) // x > rect.Max.X
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(15, 15)])

	r.drawLineVertical(15, 40, 2, green)
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(15, 9)])
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(15, 10)])
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(15, 30)])
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(15, 31)])

	// DrawPointRad: rad <= 0 and rad > 0.
	d.SetClip(false)
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	r.DrawPointRad(image.Pt(20, 20), 0, red)
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(20, 20)])
	r.DrawPointRad(image.Pt(30, 30), 6, green)
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(30, 30)])
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(36, 30)])
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(30, 36)])

	// DrawBorder: zero w/h, empty clip intersect, normal draw.
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	r.DrawBorder(5, 5, 0, 10, red)
	r.DrawBorder(5, 5, 10, 0, red)
	d.SetClip(true)
	d.SetClipRect(image.Rect(40, 40, 50, 50))
	r.DrawBorder(5, 5, 10, 10, red) // empty intersect -> returns early
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(5, 5)])
	d.SetClipRect(image.Rect(0, 0, 64, 64))
	d.SetClipRect2(image.Rect(0, 0, 63, 63))
	r.DrawBorder(5, 5, 10, 8, blue)
	require.Equal(t, uint16(blue), pix.Pix[pix.PixOffset(5, 5)])
	require.Equal(t, uint16(blue), pix.Pix[pix.PixOffset(14, 12)])
	require.Equal(t, uint16(0), pix.Pix[pix.PixOffset(8, 8)])

	// Point stack: ClearPoints, AddPoint, AddPointRel (empty + non-empty), LastPoint, DrawLineFromPoints, DrawVector.
	r.ClearPoints()
	_, ok := r.LastPoint(false)
	require.False(t, ok)
	r.AddPointRel(image.Pt(3, 4)) // empty -> no-op
	_, ok = r.LastPoint(true)
	require.False(t, ok)

	r.AddPoint(image.Pt(10, 10))
	r.AddPointRel(image.Pt(5, -2))
	pt, ok := r.LastPoint(true)
	require.True(t, ok)
	require.Equal(t, image.Pt(15, 8), pt)
	pt, ok = r.LastPoint(false)
	require.True(t, ok)
	require.Equal(t, image.Pt(15, 8), pt)
	r.ClearPoints()

	require.False(t, r.DrawLineFromPoints(red))
	require.False(t, r.DrawLineFromPoints(red, image.Pt(1, 1)))
	require.True(t, r.DrawLineFromPoints(red, image.Pt(2, 2), image.Pt(10, 6)))
	r.DrawVector(image.Pt(20, 20), image.Pt(5, 12), green)

	// DrawLine: vertical, horizontal, all diagonal octants (w < h and w >= h, +/- dx/dy), clipped reject, alpha.
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	d.SetClip(true)
	d.SetClipRect2(image.Rect(5, 5, 55, 55))
	r.DrawLine(image.Pt(0, 0), image.Pt(2, 2), red)     // clipped out
	r.DrawLine(image.Pt(20, 10), image.Pt(20, 25), red) // vertical
	r.DrawLine(image.Pt(10, 20), image.Pt(25, 20), red) // horizontal
	// Diagonals covering dx>0, dx<0, dy>0, dy<0, w<h, w>=h.
	r.DrawLine(image.Pt(10, 10), image.Pt(20, 14), red)   // w > h, +x, +y
	r.DrawLine(image.Pt(20, 14), image.Pt(10, 10), green) // w > h, -x, -y
	r.DrawLine(image.Pt(10, 10), image.Pt(14, 24), blue)  // w < h, +x, +y
	r.DrawLine(image.Pt(14, 24), image.Pt(10, 10), white) // w < h, -x, -y
	require.Equal(t, uint16(white), pix.Pix[pix.PixOffset(10, 10)])

	// DrawLineAlpha via DrawLine and directly: clipped reject + all octants.
	d.SetAlphaEnabled(true)
	d.SetAlpha(0x80)
	r.DrawLine(image.Pt(0, 0), image.Pt(2, 2), red)       // clipped out
	r.DrawLine(image.Pt(10, 10), image.Pt(22, 15), red)   // width >= height, +x, +y
	r.DrawLine(image.Pt(22, 15), image.Pt(10, 10), green) // width >= height, -x, -y
	r.DrawLine(image.Pt(10, 10), image.Pt(15, 24), blue)  // width < height, +x, +y
	r.DrawLine(image.Pt(15, 24), image.Pt(10, 10), white) // width < height, -x, -y
	d.SetAlphaEnabled(false)

	// clipFlags, clipToRect, clipToRect2 exhaustive branches.
	rect := image.Rect(10, 10, 20, 20)
	require.Equal(t, 0, clipFlags(image.Pt(15, 15), rect))
	require.Equal(t, 0x1, clipFlags(image.Pt(5, 15), rect))
	require.Equal(t, 0x2, clipFlags(image.Pt(25, 15), rect))
	require.Equal(t, 0x8, clipFlags(image.Pt(15, 5), rect))
	require.Equal(t, 0x4, clipFlags(image.Pt(15, 25), rect))

	// Direct clipToRect equal-coordinate rejection branches for Y<Min, Y>Max, X>Max, X<Min.
	p1 := image.Pt(15, 5)
	require.False(t, clipToRect(rect, &p1, image.Pt(20, 5), false))
	p1 = image.Pt(15, 25)
	require.False(t, clipToRect(rect, &p1, image.Pt(20, 25), false))
	p1 = image.Pt(25, 15)
	require.False(t, clipToRect(rect, &p1, image.Pt(25, 20), false))
	p1 = image.Pt(5, 15)
	require.False(t, clipToRect(rect, &p1, image.Pt(5, 20), false))

	// Direct clipToRect clipping all 4 edges with side=false and side=true.
	p1 = image.Pt(5, 5)
	require.True(t, clipToRect(rect, &p1, image.Pt(15, 15), false))
	require.Equal(t, image.Pt(10, 10), p1)
	p1 = image.Pt(5, 15)
	require.True(t, clipToRect(rect, &p1, image.Pt(15, 15), false))
	require.Equal(t, image.Pt(10, 15), p1)
	p1 = image.Pt(25, 25)
	require.True(t, clipToRect(rect, &p1, image.Pt(15, 15), true))
	require.Equal(t, image.Pt(20, 20), p1)

	// clipToRect2: inside, same-side reject, clipToRect(p1) fails, clipToRect(p2) fails, valid clip.
	d.SetClipRect2(rect)
	a, b := image.Pt(12, 12), image.Pt(18, 18)
	require.True(t, r.clipToRect2(&a, &b))
	a, b = image.Pt(1, 1), image.Pt(5, 5)
	require.False(t, r.clipToRect2(&a, &b))
	// p1=(5,5), p2=(25,10): clipping p1 hits Y=10 -> X=25 == p2.X -> clipToRect(p1) returns false.
	a, b = image.Pt(5, 5), image.Pt(25, 10)
	require.False(t, r.clipToRect2(&a, &b))
	// p1=(25,11), p2=(20,5): p1 clips to (20,5), then clipToRect(p2) sees p2.Y == p1.Y -> returns false.
	a, b = image.Pt(25, 11), image.Pt(20, 5)
	require.False(t, r.clipToRect2(&a, &b))
	// Valid clipping across opposite corners.
	a, b = image.Pt(0, 0), image.Pt(30, 30)
	require.True(t, r.clipToRect2(&a, &b))
	require.Equal(t, image.Pt(10, 10), a)
	require.Equal(t, image.Pt(20, 20), b)

	// DrawRectFilledOpaque + drawRectFilledOpaque + drawRectFilledOpaqueOver.
	d.SetClip(true)
	d.SetClipRect(image.Rect(0, 0, 64, 64))
	r.DrawRectFilledOpaque(0, 0, 0, 10, red)
	r.DrawRectFilledOpaque(0, 0, 10, 0, red)
	r.DrawRectFilledOpaque(100, 100, 10, 10, red) // empty clip intersect
	r.DrawRectFilledOpaque(0, 0, 64, 64, blue)    // full-screen -> ClearScreen
	require.Equal(t, uint16(blue), pix.Pix[pix.PixOffset(32, 32)])

	r.DrawRectFilledOpaque(10, 10, 8, 6, red)
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(12, 12)])

	// Direct zero-size guards on internal helpers.
	r.drawRectFilledOpaque(10, 10, 0, 5, red)
	r.drawRectFilledOpaqueOver(10, 10, 0, 5, red)

	d.SetAlphaEnabled(true)
	r.DrawRectFilledOpaque(10, 10, 8, 6, green)
	require.NotEqual(t, uint16(red), pix.Pix[pix.PixOffset(12, 12)])
	d.SetAlphaEnabled(false)

	// DrawRectFilledAlpha + drawRectFilledAlpha.
	r.ClearScreen(white)
	r.DrawRectFilledAlpha(0, 0, 0, 5)
	r.drawRectFilledAlpha(0, 0, 0, 5)
	d.SetClip(false)
	r.DrawRectFilledAlpha(2, 2, 4, 4)
	require.Less(t, pix.Pix[pix.PixOffset(3, 3)], uint16(white))
	d.SetClip(true)
	d.SetClipRect(image.Rect(20, 20, 30, 30))
	r.DrawRectFilledAlpha(0, 0, 5, 5)   // empty intersect
	r.DrawRectFilledAlpha(18, 18, 8, 8) // clipped intersect
	require.Less(t, pix.Pix[pix.PixOffset(22, 22)], uint16(white))

	// DrawPoint for every radius case 0..7.
	d.SetClip(false)
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	for rad := 0; rad <= 7; rad++ {
		r.DrawPoint(image.Pt(10+rad*7, 32), rad, red)
		require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(10+rad*7, 32)])
	}

	// DrawCircle / DrawCircleOpaque / DrawCircleAlpha (rad=0, rad>0, clipped/unclipped).
	r.ClearScreen(noxcolor.RGB5551Color(0, 0, 0))
	d.SetClip(false)
	r.DrawCircle(32, 32, 0, red)
	require.Equal(t, uint16(red), pix.Pix[pix.PixOffset(32, 32)])
	r.DrawCircle(32, 32, 8, green)
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(40, 32)])

	d.SetClip(true)
	d.SetClipRect(image.Rect(25, 25, 38, 38))
	r.DrawCircle(32, 32, 10, blue) // clipped opaque
	require.Equal(t, uint16(green), pix.Pix[pix.PixOffset(40, 32)])

	d.SetAlphaEnabled(true)
	r.DrawCircle(32, 32, 10, white) // clipped alpha
	d.SetClip(false)
	r.DrawCircle(32, 32, 6, white) // unclipped alpha
	d.SetAlphaEnabled(false)
}
