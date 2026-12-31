package sightgeom

import (
	"image"
	"reflect"
	"testing"
)

func TestDifferentialSegmentDirAndBounds(t *testing.T) {
	origin := image.Pt(10, 10)
	dirCases := []struct {
		to   image.Point
		want int8
	}{
		{image.Pt(10, 10), 0},  // zero
		{image.Pt(0, 10), 1},   // left (-X)
		{image.Pt(20, 10), 2},  // right (+X)
		{image.Pt(10, 0), 4},   // up (-Y)
		{image.Pt(0, 0), 5},    // up-left (-X, -Y)
		{image.Pt(20, 0), 6},   // up-right (+X, -Y)
		{image.Pt(10, 20), 8},  // down (+Y)
		{image.Pt(0, 20), 9},   // down-left (-X, +Y)
		{image.Pt(20, 20), 10}, // down-right (+X, +Y)
	}
	for _, tc := range dirCases {
		if got := segmentDir(origin, tc.to); got != tc.want {
			t.Errorf("segmentDir(%v, %v) = %d, want %d", origin, tc.to, got, tc.want)
		}
	}

	// Verify pointInBounds handles both min<=max and min>max for X and Y.
	if !pointInBounds(image.Pt(5, 5), image.Pt(0, 0), image.Pt(10, 10)) {
		t.Fatal("expected (5,5) in bounds [(0,0),(10,10)]")
	}
	if !pointInBounds(image.Pt(5, 5), image.Pt(10, 10), image.Pt(0, 0)) {
		t.Fatal("expected (5,5) in bounds [(10,10),(0,0)]")
	}
	if pointInBounds(image.Pt(-1, 5), image.Pt(10, 0), image.Pt(0, 10)) {
		t.Fatal("expected (-1,5) out of bounds")
	}
	if pointInBounds(image.Pt(5, 11), image.Pt(0, 10), image.Pt(10, 0)) {
		t.Fatal("expected (5,11) out of bounds")
	}
}

func TestDifferentialContains(t *testing.T) {
	if Contains(nil, image.Pt(0, 0)) {
		t.Fatal("nil polygon should not contain point")
	}
	if Contains([]image.Point{}, image.Pt(1, 1)) {
		t.Fatal("empty polygon should not contain point")
	}

	// Concave L-shaped polygon.
	lShape := []image.Point{
		{X: 0, Y: 0},
		{X: 40, Y: 0},
		{X: 40, Y: 60},
		{X: 100, Y: 60},
		{X: 100, Y: 100},
		{X: 0, Y: 100},
	}
	cases := []struct {
		pt   image.Point
		want bool
	}{
		{image.Pt(20, 20), true},
		{image.Pt(80, 80), true},
		{image.Pt(80, 20), false}, // cutout region
		{image.Pt(-5, 50), false},
		{image.Pt(50, 105), false},
		{image.Pt(0, 50), true},    // left edge
		{image.Pt(100, 80), false}, // right edge
	}
	for _, tc := range cases {
		if got := Contains(lShape, tc.pt); got != tc.want {
			t.Errorf("Contains(lShape, %v) = %v, want %v", tc.pt, got, tc.want)
		}
	}
}

func TestDifferentialIntersectionsAllBranches(t *testing.T) {
	// Zero-length query returns empty (both nil and non-nil dst).
	sq := []image.Point{{0, 0}, {100, 0}, {100, 100}, {0, 100}}
	if got := Intersections(sq, image.Pt(10, 10), image.Pt(10, 10), nil); len(got) != 0 {
		t.Fatalf("zero segment (nil dst) = %v, want empty", got)
	}
	var smallBuf [4]image.Point
	if got := Intersections(sq, image.Pt(10, 10), image.Pt(10, 10), smallBuf[:2]); len(got) != 0 {
		t.Fatalf("zero segment (non-nil dst) = %v, want empty", got)
	}

	// Polygon with duplicate consecutive vertex exercises edgeDir == 0 continue.
	dupPoly := []image.Point{{0, 0}, {0, 0}, {100, 0}, {100, 100}, {0, 100}}
	gotDup := Intersections(dupPoly, image.Pt(-10, 50), image.Pt(110, 50), nil)
	if len(gotDup) != 0 {
		// Note: legacy horizontal-vs-vertical sets pt.Y = from.X (-10), which is out of bounds for y=50.
		t.Fatalf("unexpected hit for off-diagonal horizontal vs vertical: %v", gotDup)
	}

	// Bounding-box early rejects for dir&1, dir&2, dir&4, dir&8.
	farRight := []image.Point{{200, 0}, {250, 0}, {250, 50}, {200, 50}}
	if got := Intersections(farRight, image.Pt(100, 25), image.Pt(0, 25), nil); len(got) != 0 {
		t.Fatalf("dir&1 reject failed: %v", got)
	}
	farLeft := []image.Point{{-250, 0}, {-200, 0}, {-200, 50}, {-250, 50}}
	if got := Intersections(farLeft, image.Pt(0, 25), image.Pt(100, 25), nil); len(got) != 0 {
		t.Fatalf("dir&2 reject failed: %v", got)
	}
	farBelow := []image.Point{{0, 200}, {50, 200}, {50, 250}, {0, 250}}
	if got := Intersections(farBelow, image.Pt(25, 100), image.Pt(25, 0), nil); len(got) != 0 {
		t.Fatalf("dir&4 reject failed: %v", got)
	}
	farAbove := []image.Point{{0, -250}, {50, -250}, {50, -200}, {0, -200}}
	if got := Intersections(farAbove, image.Pt(25, 0), image.Pt(25, 100), nil); len(got) != 0 {
		t.Fatalf("dir&8 reject failed: %v", got)
	}

	// Vertical polygon edge cases:
	// 1) Vertical query vs vertical edge (dir == 4 or 8) -> skipped.
	// Top edge (0,0)->(100,0) has p1.X==p1.Y==0 and bottom edge (100,100)->(0,100) has p1.X==p1.Y==100,
	// so legacy vertical-vs-horizontal hits both (50,0) and (50,100).
	if got := Intersections(sq, image.Pt(50, -10), image.Pt(50, 110), nil); !reflect.DeepEqual(got, []image.Point{{X: 50, Y: 0}, {X: 50, Y: 100}}) {
		t.Fatalf("vertical down query on square = %v, want [(50,0) (50,100)]", got)
	}
	// Also test dir == 4 (upwards) on square.
	if got := Intersections(sq, image.Pt(50, 110), image.Pt(50, -10), nil); !reflect.DeepEqual(got, []image.Point{{X: 50, Y: 100}, {X: 50, Y: 0}}) {
		t.Fatalf("upward vertical query on square = %v, want [(50,100) (50,0)]", got)
	}

	// 2) Diagonal query vs vertical edge -> hits both vertical edges of square.
	diagVert := Intersections(sq, image.Pt(-20, 40), image.Pt(120, 60), nil)
	if len(diagVert) != 2 || diagVert[0].X != 0 || diagVert[1].X != 100 {
		t.Fatalf("diagonal vs vertical edges = %v, want hits at X=0 and X=100", diagVert)
	}

	// 3) Horizontal query vs vertical edge with legacy pt.Y = from.X in bounds:
	// from = (50, 50) -> to = (150, 50) crosses right edge (100,0)-(100,100) at (100,50).
	horizVert := Intersections(sq, image.Pt(50, 50), image.Pt(150, 50), nil)
	if !reflect.DeepEqual(horizVert, []image.Point{{X: 100, Y: 50}}) {
		t.Fatalf("horizontal vs vertical (from.X==from.Y) = %v, want [(100,50)]", horizVert)
	}
	// Same going left (dir == 1): from = (50, 50) -> to = (-50, 50) crosses left edge (0,100)-(0,0) at (0,50).
	horizVertLeft := Intersections(sq, image.Pt(50, 50), image.Pt(-50, 50), nil)
	if !reflect.DeepEqual(horizVertLeft, []image.Point{{X: 0, Y: 50}}) {
		t.Fatalf("horizontal left vs vertical = %v, want [(0,50)]", horizVertLeft)
	}

	// Non-vertical polygon edges (diamond has all sloped edges):
	diamond := []image.Point{{50, 0}, {100, 50}, {50, 100}, {0, 50}}

	// Vertical query vs sloped edges (both dir == 8 and dir == 4).
	vertDown := Intersections(diamond, image.Pt(25, -10), image.Pt(25, 110), nil)
	if len(vertDown) < 2 || vertDown[0] != image.Pt(25, 25) || vertDown[len(vertDown)-1] != image.Pt(25, 75) {
		t.Fatalf("vertical down vs diamond = %v, want hits at (25,25) and (25,75)", vertDown)
	}
	vertUp := Intersections(diamond, image.Pt(75, 110), image.Pt(75, -10), nil)
	if len(vertUp) < 2 || vertUp[0] != image.Pt(75, 75) || vertUp[len(vertUp)-1] != image.Pt(75, 25) {
		t.Fatalf("vertical up vs diamond = %v, want hits at (75,75) and (75,25)", vertUp)
	}

	// Horizontal query vs sloped edges (dir == 2 and dir == 1).
	horizRight := Intersections(diamond, image.Pt(-10, 25), image.Pt(110, 25), nil)
	if !reflect.DeepEqual(horizRight, []image.Point{{X: 25, Y: 25}, {X: 75, Y: 25}}) {
		t.Fatalf("horizontal right vs diamond = %v, want [(25,25),(75,25)]", horizRight)
	}
	horizLeft := Intersections(diamond, image.Pt(110, 75), image.Pt(-10, 75), nil)
	if !reflect.DeepEqual(horizLeft, []image.Point{{X: 75, Y: 75}, {X: 25, Y: 75}}) {
		t.Fatalf("horizontal left vs diamond = %v, want [(75,75),(25,75)]", horizLeft)
	}

	// Diagonal query parallel to two edges (slope == edgeSlope) and crossing the other two.
	diag := Intersections(diamond, image.Pt(0, 0), image.Pt(100, 100), nil)
	if !reflect.DeepEqual(diag, []image.Point{{X: 25, Y: 25}, {X: 75, Y: 75}}) {
		t.Fatalf("diagonal vs diamond = %v, want [(25,25),(75,75)]", diag)
	}
	// Reversed diagonal exercises sorting swap.
	diagRev := Intersections(diamond, image.Pt(100, 100), image.Pt(0, 0), nil)
	if !reflect.DeepEqual(diagRev, []image.Point{{X: 75, Y: 75}, {X: 25, Y: 25}}) {
		t.Fatalf("reversed diagonal vs diamond = %v, want [(75,75),(25,25)]", diagRev)
	}
}

func TestDifferentialIntersectionsLimitsAndSort(t *testing.T) {
	// Concave comb with 20 teeth (> MaxIntersections intersections).
	var comb []image.Point
	const teeth = 20
	for i := 0; i < teeth; i++ {
		x := i * 20
		comb = append(comb, image.Pt(x, 0), image.Pt(x+10, 100))
	}
	comb = append(comb, image.Pt(teeth*20, 0))

	// Small dst cap (< MaxIntersections) caps output and does not reallocate.
	small := make([]image.Point, 0, 3)
	gotSmall := Intersections(comb, image.Pt(-10, 40), image.Pt(teeth*20+10, 60), small)
	if len(gotSmall) != 3 || cap(gotSmall) != 3 {
		t.Fatalf("small dst: len=%d cap=%d, want 3/3", len(gotSmall), cap(gotSmall))
	}

	// Large dst cap (> MaxIntersections) caps at MaxIntersections.
	large := make([]image.Point, 0, 64)
	gotLarge := Intersections(comb, image.Pt(-10, 40), image.Pt(teeth*20+10, 60), large)
	if len(gotLarge) != MaxIntersections {
		t.Fatalf("large dst: len=%d, want %d", len(gotLarge), MaxIntersections)
	}

	// Reversed query guarantees sortByDist performs swaps and orders by squared distance.
	origin := image.Pt(teeth*20+10, 60)
	gotRev := Intersections(comb, origin, image.Pt(-10, 40), nil)
	if len(gotRev) != MaxIntersections {
		t.Fatalf("rev nil dst: len=%d, want %d", len(gotRev), MaxIntersections)
	}
	for i := 1; i < len(gotRev); i++ {
		dPrev := (gotRev[i-1].X-origin.X)*(gotRev[i-1].X-origin.X) + (gotRev[i-1].Y-origin.Y)*(gotRev[i-1].Y-origin.Y)
		dCur := (gotRev[i].X-origin.X)*(gotRev[i].X-origin.X) + (gotRev[i].Y-origin.Y)*(gotRev[i].Y-origin.Y)
		if dCur < dPrev {
			t.Fatalf("unsorted at %d: prev=%v cur=%v", i, gotRev[i-1], gotRev[i])
		}
	}
}
