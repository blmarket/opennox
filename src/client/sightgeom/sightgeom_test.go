package sightgeom

import (
	"image"
	"reflect"
	"testing"
)

func TestContainsEmptyAndSimple(t *testing.T) {
	if Contains(nil, image.Pt(0, 0)) {
		t.Fatalf("empty polygon must not contain origin")
	}
	square := []image.Point{
		{X: 0, Y: 0},
		{X: 100, Y: 0},
		{X: 100, Y: 100},
		{X: 0, Y: 100},
	}
	cases := []struct {
		p    image.Point
		want bool
	}{
		{image.Pt(50, 50), true},
		{image.Pt(1, 1), true},
		{image.Pt(99, 99), true},
		{image.Pt(-1, 50), false},
		{image.Pt(101, 50), false},
		{image.Pt(50, -1), false},
		{image.Pt(50, 101), false},
		// Edge boundary behavior (matches legacy half-open Y, strict X < edgeX):
		{image.Pt(0, 50), true},    // left edge
		{image.Pt(100, 50), false}, // right edge
		{image.Pt(50, 0), true},    // top edge (Y == 0 with vertical edge 0..100)
		{image.Pt(50, 100), false}, // bottom edge
		{image.Pt(0, 0), true},     // top-left vertex
		{image.Pt(100, 100), false},
	}
	for _, tc := range cases {
		if got := Contains(square, tc.p); got != tc.want {
			t.Errorf("Contains(%v) = %v, want %v", tc.p, got, tc.want)
		}
	}
}

func TestIntersectionsEmptyAndZeroSegment(t *testing.T) {
	square := []image.Point{
		{X: 0, Y: 0},
		{X: 100, Y: 0},
		{X: 100, Y: 100},
		{X: 0, Y: 100},
	}
	if got := Intersections(nil, image.Pt(0, 0), image.Pt(100, 100), nil); len(got) != 0 {
		t.Fatalf("empty polygon intersections = %v, want empty", got)
	}
	if got := Intersections(square, image.Pt(50, 50), image.Pt(50, 50), nil); len(got) != 0 {
		t.Fatalf("zero-length segment intersections = %v, want empty", got)
	}
}

func TestIntersectionsDiagonalAndReversed(t *testing.T) {
	diamond := []image.Point{
		{X: 50, Y: 0},
		{X: 100, Y: 50},
		{X: 50, Y: 100},
		{X: 0, Y: 50},
	}
	var buf [32]image.Point
	// Diagonal ray crossing top-left and bottom-right edges of diamond.
	fwd := Intersections(diamond, image.Pt(0, 0), image.Pt(100, 100), buf[:0])
	wantFwd := []image.Point{{X: 25, Y: 25}, {X: 75, Y: 75}}
	if !reflect.DeepEqual(fwd, wantFwd) {
		t.Fatalf("fwd intersections = %v, want %v", fwd, wantFwd)
	}

	// Reversed endpoints produce results in reversed order (sorted by distance from new start).
	rev := Intersections(diamond, image.Pt(100, 100), image.Pt(0, 0), buf[:0])
	wantRev := []image.Point{{X: 75, Y: 75}, {X: 25, Y: 25}}
	if !reflect.DeepEqual(rev, wantRev) {
		t.Fatalf("rev intersections = %v, want %v", rev, wantRev)
	}
}

func TestIntersectionsThroughVertices(t *testing.T) {
	diamond := []image.Point{
		{X: 50, Y: 0},
		{X: 100, Y: 50},
		{X: 50, Y: 100},
		{X: 0, Y: 50},
	}
	// Horizontal line through left and right vertices (0,50) and (100,50).
	pts := Intersections(diamond, image.Pt(-20, 50), image.Pt(120, 50), nil)
	if len(pts) == 0 {
		t.Fatalf("expected intersections through vertices")
	}
	if pts[0] != image.Pt(0, 50) {
		t.Fatalf("closest intersection = %v, want (0,50)", pts[0])
	}
	if pts[len(pts)-1] != image.Pt(100, 50) {
		t.Fatalf("farthest intersection = %v, want (100,50)", pts[len(pts)-1])
	}
}

func TestIntersectionsFullBuffer(t *testing.T) {
	// Concave comb polygon that a diagonal line crosses many times.
	var poly []image.Point
	const teeth = 20
	for i := 0; i < teeth; i++ {
		x := i * 20
		poly = append(poly, image.Pt(x, 0), image.Pt(x+10, 100))
	}
	poly = append(poly, image.Pt(teeth*20, 0))

	// Small caller buffer of capacity 2 must not overflow or reallocate.
	small := make([]image.Point, 0, 2)
	gotSmall := Intersections(poly, image.Pt(-10, 40), image.Pt(teeth*20+10, 60), small)
	if len(gotSmall) != 2 {
		t.Fatalf("small buffer len = %d, want 2", len(gotSmall))
	}
	if cap(gotSmall) != 2 {
		t.Fatalf("small buffer cap = %d, want 2", cap(gotSmall))
	}

	// Larger buffer still respects MaxIntersections (32).
	big := make([]image.Point, 0, 64)
	gotBig := Intersections(poly, image.Pt(-10, 40), image.Pt(teeth*20+10, 60), big)
	if len(gotBig) != MaxIntersections {
		t.Fatalf("big buffer len = %d, want %d", len(gotBig), MaxIntersections)
	}
	// Ensure sorted by distance from start.
	origin := image.Pt(-10, 40)
	for i := 1; i < len(gotBig); i++ {
		dPrev := (gotBig[i-1].X-origin.X)*(gotBig[i-1].X-origin.X) + (gotBig[i-1].Y-origin.Y)*(gotBig[i-1].Y-origin.Y)
		dCur := (gotBig[i].X-origin.X)*(gotBig[i].X-origin.X) + (gotBig[i].Y-origin.Y)*(gotBig[i].Y-origin.Y)
		if dCur < dPrev {
			t.Fatalf("intersections not sorted at index %d: %v", i, gotBig)
		}
	}
}
