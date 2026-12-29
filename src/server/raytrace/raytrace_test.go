package raytrace

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
)

func gridLookup(cells map[image.Point]int8) Lookup {
	return func(cell image.Point) (int8, bool) {
		dir, ok := cells[cell]
		return dir, ok
	}
}

func assertNear(t *testing.T, got, want types.Pointf, eps float32) {
	t.Helper()
	if float32(math.Abs(float64(got.X-want.X))) > eps || float32(math.Abs(float64(got.Y-want.Y))) > eps {
		t.Fatalf("pos = %v, want %v (eps=%v)", got, want, eps)
	}
}

func TestTraceClearAndEmpty(t *testing.T) {
	hit, clear := Trace(types.Pointf{X: 10, Y: 10}, types.Pointf{X: 200, Y: 150}, gridLookup(nil))
	if !clear || hit != (Hit{}) {
		t.Fatalf("Trace empty = (%v, %v), want ({}, true)", hit, clear)
	}
	hit, clear = Trace(types.Pointf{X: 10, Y: 10}, types.Pointf{X: 200, Y: 150}, nil)
	if !clear || hit != (Hit{}) {
		t.Fatalf("Trace nil lookup = (%v, %v), want ({}, true)", hit, clear)
	}
}

func TestTraceZeroLength(t *testing.T) {
	grid := map[image.Point]int8{
		image.Pt(2, 2): 2, // X-shaped cross wall
	}
	p := types.Pointf{X: 2*common.GridStep + 11.5, Y: 2*common.GridStep + 11.5}
	hit, clear := Trace(p, p, gridLookup(grid))
	if !clear || hit != (Hit{}) {
		t.Fatalf("zero-length ray = (%v, %v), want ({}, true)", hit, clear)
	}
}

func TestTraceHorizontalAndReversed(t *testing.T) {
	// Cell (3, 2) has dir=1 (SE diagonal from (69,46) to (92,69)).
	grid := map[image.Point]int8{
		image.Pt(3, 2): 1,
	}
	y := float32(2*common.GridStep + 11.5)
	from := types.Pointf{X: 10, Y: y}
	to := types.Pointf{X: 150, Y: y}

	hit, clear := Trace(from, to, gridLookup(grid))
	if clear {
		t.Fatalf("expected hit on horizontal ray")
	}
	if hit.Grid != image.Pt(3, 2) {
		t.Fatalf("hit.Grid = %v, want (3,2)", hit.Grid)
	}
	assertNear(t, hit.Pos, types.Pointf{X: 3*common.GridStep + 11.5, Y: y}, 1e-4)

	// Reversed horizontal ray hits the exact same point.
	hitRev, clearRev := Trace(to, from, gridLookup(grid))
	if clearRev {
		t.Fatalf("expected hit on reversed horizontal ray")
	}
	if hitRev.Grid != image.Pt(3, 2) {
		t.Fatalf("hitRev.Grid = %v, want (3,2)", hitRev.Grid)
	}
	assertNear(t, hitRev.Pos, hit.Pos, 1e-4)
}

func TestTraceVerticalAndReversed(t *testing.T) {
	// Cell (2, 4) has dir=0 (SW diagonal from (69,92) to (46,115)).
	grid := map[image.Point]int8{
		image.Pt(2, 4): 0,
	}
	x := float32(2*common.GridStep + 5.75)
	from := types.Pointf{X: x, Y: 10}
	to := types.Pointf{X: x, Y: 180}

	hit, clear := Trace(from, to, gridLookup(grid))
	if clear {
		t.Fatalf("expected hit on vertical ray")
	}
	if hit.Grid != image.Pt(2, 4) {
		t.Fatalf("hit.Grid = %v, want (2,4)", hit.Grid)
	}
	// On SW diagonal: x - x0 + y - y0 = 23 -> y = y0 + 23 - 5.75 = 92 + 17.25
	assertNear(t, hit.Pos, types.Pointf{X: x, Y: 4*common.GridStep + 17.25}, 1e-4)

	hitRev, clearRev := Trace(to, from, gridLookup(grid))
	if clearRev || hitRev.Grid != image.Pt(2, 4) {
		t.Fatalf("reversed vertical ray = (%v, %v), want hit at (2,4)", hitRev, clearRev)
	}
	assertNear(t, hitRev.Pos, hit.Pos, 1e-4)
}

func TestTraceDiagonalSteepAndShallow(t *testing.T) {
	// Cell (4, 4) has dir=2 (cross: both SE and SW diagonals).
	grid := map[image.Point]int8{
		image.Pt(4, 4): 2,
		image.Pt(6, 6): 2,
	}

	// Shallow ray (|dx| > |dy|) hitting (4, 4) before (6, 6).
	from := types.Pointf{X: 10, Y: 55}
	to := types.Pointf{X: 200, Y: 145}
	hit, clear := Trace(from, to, gridLookup(grid))
	if clear || hit.Grid != image.Pt(4, 4) {
		t.Fatalf("shallow diagonal = (%v, %v), want hit at (4,4)", hit, clear)
	}

	// Steep ray (|dy| > |dx|) hitting (4, 4).
	fromSteep := types.Pointf{X: 70, Y: 10}
	toSteep := types.Pointf{X: 130, Y: 200}
	hitSteep, clearSteep := Trace(fromSteep, toSteep, gridLookup(grid))
	if clearSteep || hitSteep.Grid != image.Pt(4, 4) {
		t.Fatalf("steep diagonal = (%v, %v), want hit at (4,4)", hitSteep, clearSteep)
	}

	// Reversed steep ray (negative dx and dy).
	hitSteepRev, clearSteepRev := Trace(toSteep, fromSteep, gridLookup(grid))
	if clearSteepRev || hitSteepRev.Grid != image.Pt(4, 4) {
		t.Fatalf("reversed steep diagonal = (%v, %v), want hit at (4,4)", hitSteepRev, clearSteepRev)
	}
}

func TestTraceCellWithTwoIntersectionsSelectsClosest(t *testing.T) {
	// Cell (2, 2) covers X=[46, 69], Y=[46, 69].
	// dir=2 has both full diagonals:
	//   SE: y - 46 = x - 46  (from (46,46) to (69,69))
	//   SW: y - 46 = 69 - x  (from (69,46) to (46,69))
	// A horizontal ray at y = 50 (4 units below top edge) crosses:
	//   SE at x = 50
	//   SW at x = 65
	grid := map[image.Point]int8{
		image.Pt(2, 2): 2,
	}
	y := float32(2*common.GridStep + 4)
	leftStart := types.Pointf{X: 10, Y: y}
	rightEnd := types.Pointf{X: 120, Y: y}

	hitLR, clearLR := Trace(leftStart, rightEnd, gridLookup(grid))
	if clearLR || hitLR.Grid != image.Pt(2, 2) {
		t.Fatalf("L->R trace = (%v, %v), want hit at (2,2)", hitLR, clearLR)
	}
	assertNear(t, hitLR.Pos, types.Pointf{X: 2*common.GridStep + 4, Y: y}, 1e-4)

	hitRL, clearRL := Trace(rightEnd, leftStart, gridLookup(grid))
	if clearRL || hitRL.Grid != image.Pt(2, 2) {
		t.Fatalf("R->L trace = (%v, %v), want hit at (2,2)", hitRL, clearRL)
	}
	assertNear(t, hitRL.Pos, types.Pointf{X: 2*common.GridStep + 19, Y: y}, 1e-4)
}

func TestTraceHalfSegmentCorners(t *testing.T) {
	// dir=7 has SE=[0, 11.5] and SW=[11.5, 23] (top half of both diagonals).
	// A ray through the bottom half (y = y0 + 20) should pass through clear!
	grid := map[image.Point]int8{
		image.Pt(2, 2): 7,
	}
	yBottom := float32(2*common.GridStep + 20)
	if hit, clear := Trace(types.Pointf{X: 10, Y: yBottom}, types.Pointf{X: 120, Y: yBottom}, gridLookup(grid)); !clear {
		t.Fatalf("expected clear through open bottom half of dir=7, got hit %v", hit)
	}

	// A ray through the top half (y = y0 + 5) should hit SE at x = x0 + 5.
	yTop := float32(2*common.GridStep + 5)
	hit, clear := Trace(types.Pointf{X: 10, Y: yTop}, types.Pointf{X: 120, Y: yTop}, gridLookup(grid))
	if clear || hit.Grid != image.Pt(2, 2) {
		t.Fatalf("expected hit through top half of dir=7, got (%v, %v)", hit, clear)
	}
	assertNear(t, hit.Pos, types.Pointf{X: 2*common.GridStep + 5, Y: yTop}, 1e-4)
}
