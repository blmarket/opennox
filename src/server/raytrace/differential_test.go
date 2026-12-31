package raytrace

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
)

func diffGridLookup(cells map[image.Point]int8) Lookup {
	return func(cell image.Point) (int8, bool) {
		dir, ok := cells[cell]
		return dir, ok
	}
}

func assertPointNear(t *testing.T, got, want types.Pointf, eps float32) {
	t.Helper()
	if float32(math.Abs(float64(got.X-want.X))) > eps || float32(math.Abs(float64(got.Y-want.Y))) > eps {
		t.Fatalf("pos = %v, want %v (eps=%v)", got, want, eps)
	}
}

func TestDifferentialTraceNilAndInvalidDirections(t *testing.T) {
	// Nil lookup always reports clear.
	if hit, clear := Trace(types.Pointf{X: 5, Y: 5}, types.Pointf{X: 200, Y: 100}, nil); !clear || hit != (Hit{}) {
		t.Fatalf("Trace with nil lookup = (%v, %v), want ({}, true)", hit, clear)
	}

	// Negative and out-of-range wall direction indices must be ignored safely.
	invalidGrid := map[image.Point]int8{
		image.Pt(1, 1): -1,
		image.Pt(2, 1): 11,
		image.Pt(3, 1): 127,
	}
	y := float32(1*common.GridStep + 11.5)
	if hit, clear := Trace(types.Pointf{X: 10, Y: y}, types.Pointf{X: 120, Y: y}, diffGridLookup(invalidGrid)); !clear || hit != (Hit{}) {
		t.Fatalf("Trace with invalid tflag = (%v, %v), want ({}, true)", hit, clear)
	}

	// Zero-length ray inside a cross-wall cell does not hit.
	cross := map[image.Point]int8{image.Pt(2, 2): 2}
	p := types.Pointf{X: 2*common.GridStep + 11.5, Y: 2*common.GridStep + 11.5}
	if hit, clear := Trace(p, p, diffGridLookup(cross)); !clear || hit != (Hit{}) {
		t.Fatalf("zero-length ray = (%v, %v), want ({}, true)", hit, clear)
	}
}

func TestDifferentialTraceVerticalAndHorizontal(t *testing.T) {
	// Vertical clear (both downward and upward).
	empty := diffGridLookup(nil)
	if hit, clear := Trace(types.Pointf{X: 50, Y: 10}, types.Pointf{X: 50, Y: 180}, empty); !clear || hit != (Hit{}) {
		t.Fatalf("vertical down clear = (%v, %v), want ({}, true)", hit, clear)
	}
	if hit, clear := Trace(types.Pointf{X: 50, Y: 180}, types.Pointf{X: 50, Y: 10}, empty); !clear || hit != (Hit{}) {
		t.Fatalf("vertical up clear = (%v, %v), want ({}, true)", hit, clear)
	}

	// Vertical hit on SW diagonal (dir=0) in both directions.
	swGrid := diffGridLookup(map[image.Point]int8{image.Pt(2, 4): 0})
	x := float32(2*common.GridStep + 6)
	wantVert := types.Pointf{X: x, Y: 4*common.GridStep + (common.GridStep - 6)}
	hitDown, clearDown := Trace(types.Pointf{X: x, Y: 10}, types.Pointf{X: x, Y: 180}, swGrid)
	if clearDown || hitDown.Grid != image.Pt(2, 4) {
		t.Fatalf("vertical down hit = (%v, %v), want hit at (2,4)", hitDown, clearDown)
	}
	assertPointNear(t, hitDown.Pos, wantVert, 1e-4)

	hitUp, clearUp := Trace(types.Pointf{X: x, Y: 180}, types.Pointf{X: x, Y: 10}, swGrid)
	if clearUp || hitUp.Grid != image.Pt(2, 4) {
		t.Fatalf("vertical up hit = (%v, %v), want hit at (2,4)", hitUp, clearUp)
	}
	assertPointNear(t, hitUp.Pos, wantVert, 1e-4)

	// Horizontal clear (both rightward and leftward).
	if hit, clear := Trace(types.Pointf{X: 10, Y: 50}, types.Pointf{X: 180, Y: 50}, empty); !clear || hit != (Hit{}) {
		t.Fatalf("horizontal right clear = (%v, %v), want ({}, true)", hit, clear)
	}
	if hit, clear := Trace(types.Pointf{X: 180, Y: 50}, types.Pointf{X: 10, Y: 50}, empty); !clear || hit != (Hit{}) {
		t.Fatalf("horizontal left clear = (%v, %v), want ({}, true)", hit, clear)
	}

	// Horizontal hit on SE diagonal (dir=1) in both directions.
	seGrid := diffGridLookup(map[image.Point]int8{image.Pt(3, 2): 1})
	y := float32(2*common.GridStep + 9)
	wantHoriz := types.Pointf{X: 3*common.GridStep + 9, Y: y}
	hitR, clearR := Trace(types.Pointf{X: 10, Y: y}, types.Pointf{X: 160, Y: y}, seGrid)
	if clearR || hitR.Grid != image.Pt(3, 2) {
		t.Fatalf("horizontal right hit = (%v, %v), want hit at (3,2)", hitR, clearR)
	}
	assertPointNear(t, hitR.Pos, wantHoriz, 1e-4)

	hitL, clearL := Trace(types.Pointf{X: 160, Y: y}, types.Pointf{X: 10, Y: y}, seGrid)
	if clearL || hitL.Grid != image.Pt(3, 2) {
		t.Fatalf("horizontal left hit = (%v, %v), want hit at (3,2)", hitL, clearL)
	}
	assertPointNear(t, hitL.Pos, wantHoriz, 1e-4)
}

func TestDifferentialTraceDiagonalAllOctants(t *testing.T) {
	empty := diffGridLookup(nil)

	// Steep rays (|dy| >= |dx|) across all 4 sign quadrants, both clear and hitting.
	steepCases := []struct {
		name string
		from types.Pointf
		to   types.Pointf
		wall image.Point
	}{
		{"steep_+x_+y", types.Pointf{X: 30, Y: 10}, types.Pointf{X: 100, Y: 200}, image.Pt(2, 4)},
		{"steep_-x_+y", types.Pointf{X: 100, Y: 10}, types.Pointf{X: 30, Y: 200}, image.Pt(2, 4)},
		{"steep_+x_-y", types.Pointf{X: 30, Y: 200}, types.Pointf{X: 100, Y: 10}, image.Pt(2, 4)},
		{"steep_-x_-y", types.Pointf{X: 100, Y: 200}, types.Pointf{X: 30, Y: 10}, image.Pt(2, 4)},
	}
	for _, tc := range steepCases {
		if hit, clear := Trace(tc.from, tc.to, empty); !clear || hit != (Hit{}) {
			t.Errorf("%s clear = (%v, %v), want ({}, true)", tc.name, hit, clear)
		}
		grid := diffGridLookup(map[image.Point]int8{tc.wall: 2})
		hit, clear := Trace(tc.from, tc.to, grid)
		if clear || hit.Grid != tc.wall {
			t.Errorf("%s hit = (%v, %v), want hit at %v", tc.name, hit, clear, tc.wall)
		}
	}

	// Shallow rays (|dx| > |dy|) across all 4 sign quadrants, both clear and hitting.
	shallowCases := []struct {
		name string
		from types.Pointf
		to   types.Pointf
		wall image.Point
	}{
		{"shallow_+x_+y", types.Pointf{X: 10, Y: 30}, types.Pointf{X: 200, Y: 100}, image.Pt(4, 2)},
		{"shallow_-x_+y", types.Pointf{X: 200, Y: 30}, types.Pointf{X: 10, Y: 100}, image.Pt(4, 2)},
		{"shallow_+x_-y", types.Pointf{X: 10, Y: 100}, types.Pointf{X: 200, Y: 30}, image.Pt(4, 2)},
		{"shallow_-x_-y", types.Pointf{X: 200, Y: 100}, types.Pointf{X: 10, Y: 30}, image.Pt(4, 2)},
	}
	for _, tc := range shallowCases {
		if hit, clear := Trace(tc.from, tc.to, empty); !clear || hit != (Hit{}) {
			t.Errorf("%s clear = (%v, %v), want ({}, true)", tc.name, hit, clear)
		}
		grid := diffGridLookup(map[image.Point]int8{tc.wall: 2})
		hit, clear := Trace(tc.from, tc.to, grid)
		if clear || hit.Grid != tc.wall {
			t.Errorf("%s hit = (%v, %v), want hit at %v", tc.name, hit, clear, tc.wall)
		}
	}
}

func TestDifferentialTraceDualIntersectionAndHalfSegments(t *testing.T) {
	// Cross wall (dir=2) at cell (2,2): X=[46,69], Y=[46,69].
	// At y = 50 (y0 + 4): SE is at x=50, SW is at x=65.
	cross := diffGridLookup(map[image.Point]int8{image.Pt(2, 2): 2})
	y := float32(2*common.GridStep + 4)

	hitLR, clearLR := Trace(types.Pointf{X: 10, Y: y}, types.Pointf{X: 120, Y: y}, cross)
	if clearLR || hitLR.Grid != image.Pt(2, 2) {
		t.Fatalf("L->R cross = (%v, %v), want hit at (2,2)", hitLR, clearLR)
	}
	assertPointNear(t, hitLR.Pos, types.Pointf{X: 2*common.GridStep + 4, Y: y}, 1e-4)

	// R->L hits SW first (closer to p1), exercising swap of out[0] and out[1].
	hitRL, clearRL := Trace(types.Pointf{X: 120, Y: y}, types.Pointf{X: 10, Y: y}, cross)
	if clearRL || hitRL.Grid != image.Pt(2, 2) {
		t.Fatalf("R->L cross = (%v, %v), want hit at (2,2)", hitRL, clearRL)
	}
	assertPointNear(t, hitRL.Pos, types.Pointf{X: 2*common.GridStep + 19, Y: y}, 1e-4)

	// Half-segment wall (dir=7: SE=[0,11.5], SW=[11.5,23]): open on bottom half, closed on top half.
	corner := diffGridLookup(map[image.Point]int8{image.Pt(2, 2): 7})
	yBottom := float32(2*common.GridStep + 20)
	if hit, clear := Trace(types.Pointf{X: 10, Y: yBottom}, types.Pointf{X: 120, Y: yBottom}, corner); !clear || hit != (Hit{}) {
		t.Fatalf("expected clear through open half of dir=7, got (%v, %v)", hit, clear)
	}
	yTop := float32(2*common.GridStep + 5)
	hitTop, clearTop := Trace(types.Pointf{X: 10, Y: yTop}, types.Pointf{X: 120, Y: yTop}, corner)
	if clearTop || hitTop.Grid != image.Pt(2, 2) {
		t.Fatalf("expected hit through closed half of dir=7, got (%v, %v)", hitTop, clearTop)
	}
	assertPointNear(t, hitTop.Pos, types.Pointf{X: 2*common.GridStep + 5, Y: yTop}, 1e-4)

	// Nearest wall wins when multiple walls lie along a ray.
	multi := diffGridLookup(map[image.Point]int8{
		image.Pt(2, 2): 2,
		image.Pt(4, 2): 2,
	})
	hitNear, clearNear := Trace(types.Pointf{X: 10, Y: yTop}, types.Pointf{X: 160, Y: yTop}, multi)
	if clearNear || hitNear.Grid != image.Pt(2, 2) {
		t.Fatalf("expected nearer wall (2,2), got (%v, %v)", hitNear, clearNear)
	}
	hitFarRev, clearFarRev := Trace(types.Pointf{X: 160, Y: yTop}, types.Pointf{X: 10, Y: yTop}, multi)
	if clearFarRev || hitFarRev.Grid != image.Pt(4, 2) {
		t.Fatalf("expected nearer wall (4,2) from right, got (%v, %v)", hitFarRev, clearFarRev)
	}
}
