package pathgrid

import (
	"testing"

	"github.com/opennox/libs/types"
)

func TestBoundaryCellsAndReset(t *testing.T) {
	var g Grid
	if g.At(-1, 0) != nil || g.At(0, -1) != nil || g.At(GridSize, 0) != nil || g.At(0, GridSize) != nil {
		t.Fatalf("out-of-bounds At should return nil")
	}
	if g.Flags(-1, 0) != 0 || g.Flags(GridSize, GridSize) != 0 {
		t.Fatalf("out-of-bounds Flags should return 0")
	}
	corner0 := g.At(0, 0)
	cornerMax := g.At(GridSize-1, GridSize-1)
	if corner0 == nil || cornerMax == nil {
		t.Fatalf("boundary cells (0,0) and (255,255) must be valid")
	}
	corner0.Flags8 = FlagHole
	cornerMax.Flags8 = FlagWaypoint
	g.SetGen(7)

	g.Reset()
	if g.Gen() != 0 || g.Flags(0, 0) != 0 || g.Flags(GridSize-1, GridSize-1) != 0 {
		t.Fatalf("Reset did not clear grid and generation")
	}
}

func TestGenerationCounterAndDynamicBlocking(t *testing.T) {
	var g Grid
	g.NextGen() // gen = 1
	offsets := []types.Pointf{{X: 11.5, Y: 11.5}}

	// Mark dynamic ground+airborne obstacle at cell (2, 3) with single-cell bounds.
	b := Bounds{
		Min: types.Pointf{X: 2 * CellSize, Y: 3 * CellSize},
		Max: types.Pointf{X: 2 * CellSize, Y: 3 * CellSize},
	}
	g.MarkDynamicObstacle(b, offsets, FlagDynamicGround|FlagDynamicAirborne, func(types.Pointf) bool { return true })

	if !g.IsBlockedDynamic(2, 3, false, false) {
		t.Fatalf("ground unit should be blocked on current gen")
	}
	if !g.IsBlockedDynamic(2, 3, true, false) {
		t.Fatalf("airborne unit should be blocked when FlagDynamicAirborne is set")
	}

	// Advancing generation invalidates old dynamic cells without resetting static flags.
	g.NextGen() // gen = 2
	if g.IsBlockedDynamic(2, 3, false, false) || g.IsBlockedDynamic(2, 3, true, false) {
		t.Fatalf("stale generation must not block")
	}

	// Monster flag respects ignoreMonster flag.
	b2 := Bounds{
		Min: types.Pointf{X: 5 * CellSize, Y: 5 * CellSize},
		Max: types.Pointf{X: 5 * CellSize, Y: 5 * CellSize},
	}
	g.MarkDynamicObstacle(b2, offsets, FlagDynamicMonster, func(types.Pointf) bool { return true })
	if !g.IsBlockedDynamic(5, 5, false, false) {
		t.Fatalf("monster flag should block normal ground unit")
	}
	if g.IsBlockedDynamic(5, 5, false, true) {
		t.Fatalf("monster flag should not block when ignoreMonster=true")
	}
	if g.IsBlockedDynamic(5, 5, true, false) {
		t.Fatalf("monster flag alone should not block airborne unit")
	}
}

func TestDynamicObstacleStrideAndStaticObstacleGrid(t *testing.T) {
	var g Grid
	g.SetGen(22)
	offsets := []types.Pointf{{X: 0, Y: 0}}

	// Bounds spanning X=[1..2], Y=[2..2].
	b := Bounds{
		Min: types.Pointf{X: 1 * CellSize, Y: 2 * CellSize},
		Max: types.Pointf{X: 2 * CellSize, Y: 2 * CellSize},
	}
	g.At(1, 2).Flags8 = FlagElevator
	g.MarkDynamicObstacle(b, offsets, FlagDynamicGround|FlagDynamicAirborne, func(types.Pointf) bool { return true })

	// Legacy dynamic stride writes to (1,2) and (1,3), leaving (2,2) untouched.
	if g.Flags(1, 2) != FlagElevator|FlagDynamicGround|FlagDynamicAirborne {
		t.Fatalf("cell (1,2) flags = 0x%x, want 0x304", g.Flags(1, 2))
	}
	if g.Flags(1, 3) != FlagDynamicGround|FlagDynamicAirborne || g.At(1, 3).IndexGen4 != 22 {
		t.Fatalf("cell (1,3) = %+v, want flags=0x300 gen=22", g.At(1, 3))
	}
	if g.Flags(2, 2) != 0 {
		t.Fatalf("cell (2,2) flags = 0x%x, want 0", g.Flags(2, 2))
	}

	// Static MarkObstacle writes normal (x,y) coordinates and does not alter IndexGen4.
	g.Reset()
	g.SetGen(9)
	g.MarkObstacle(b, offsets, FlagStaticBlocked|FlagStaticGround, func(types.Pointf) bool { return true })
	if g.Flags(1, 2) != FlagStaticBlocked|FlagStaticGround || g.Flags(2, 2) != FlagStaticBlocked|FlagStaticGround {
		t.Fatalf("static obstacle flags: (1,2)=0x%x (2,2)=0x%x", g.Flags(1, 2), g.Flags(2, 2))
	}
	if g.At(1, 2).IndexGen4 != 0 {
		t.Fatalf("static obstacle should not stamp IndexGen4, got %d", g.At(1, 2).IndexGen4)
	}
	if !g.IsBlockedStatic(1, 2, false) || g.IsBlockedStatic(1, 2, true) {
		t.Fatalf("static blocking mismatch for FlagStaticBlocked")
	}
}

func TestMarkPointAndStaticAirborneHole(t *testing.T) {
	var g Grid
	g.MarkPoint(types.Pointf{X: 10*CellSize + 5, Y: 12*CellSize + 7}, FlagHole)
	g.MarkPoint(types.Pointf{X: 10*CellSize + 5, Y: 12*CellSize + 7}, FlagTransporter)
	// Out-of-bounds MarkPoint is safely ignored.
	g.MarkPoint(types.Pointf{X: -50, Y: 100}, FlagWaypoint)
	g.MarkPoint(types.Pointf{X: 300 * CellSize, Y: 100}, FlagWaypoint)

	if g.Flags(10, 12) != FlagHole|FlagTransporter {
		t.Fatalf("cell (10,12) flags = 0x%x, want 0x30", g.Flags(10, 12))
	}
	if !g.IsBlockedStatic(10, 12, true) {
		t.Fatalf("airborne unit should be blocked by FlagHole")
	}
	if g.IsBlockedStatic(10, 12, false) {
		t.Fatalf("ground unit static check only inspects FlagStaticBlocked")
	}
}
