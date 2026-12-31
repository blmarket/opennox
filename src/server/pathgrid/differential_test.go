package pathgrid

import (
	"testing"

	"github.com/opennox/libs/types"
)

func TestDifferentialLifecycleAndBounds(t *testing.T) {
	var g Grid
	if g.Gen() != 0 {
		t.Fatalf("initial Gen() = %d, want 0", g.Gen())
	}

	g.SetGen(41)
	if g.Gen() != 41 {
		t.Fatalf("Gen() after SetGen(41) = %d, want 41", g.Gen())
	}
	if next := g.NextGen(); next != 42 || g.Gen() != 42 {
		t.Fatalf("NextGen() = %d (Gen=%d), want 42", next, g.Gen())
	}

	// Out-of-bounds queries on all four edges return nil / 0 / false.
	oob := [][2]int{{-1, 0}, {0, -1}, {GridSize, 0}, {0, GridSize}, {-5, -5}, {GridSize, GridSize}}
	for _, p := range oob {
		if g.At(p[0], p[1]) != nil {
			t.Errorf("At(%d,%d) != nil", p[0], p[1])
		}
		if g.Flags(p[0], p[1]) != 0 {
			t.Errorf("Flags(%d,%d) != 0", p[0], p[1])
		}
		if g.IsBlockedStatic(p[0], p[1], false) || g.IsBlockedStatic(p[0], p[1], true) {
			t.Errorf("IsBlockedStatic(%d,%d) should be false", p[0], p[1])
		}
		if g.IsBlockedDynamic(p[0], p[1], false, false) || g.IsBlockedDynamic(p[0], p[1], true, true) {
			t.Errorf("IsBlockedDynamic(%d,%d) should be false", p[0], p[1])
		}
	}

	// Boundary corners are valid and cleared by Reset.
	c0 := g.At(0, 0)
	cMax := g.At(GridSize-1, GridSize-1)
	if c0 == nil || cMax == nil {
		t.Fatalf("boundary cells must be non-nil")
	}
	c0.Flags8 = FlagStaticBlocked | FlagWaypoint
	c0.IndexGen4 = 42
	cMax.Flags8 = FlagHole | FlagElevatorShaft
	cMax.IndexGen4 = 42

	if g.Flags(0, 0) != FlagStaticBlocked|FlagWaypoint {
		t.Fatalf("Flags(0,0) = 0x%x, want 0x%x", g.Flags(0, 0), FlagStaticBlocked|FlagWaypoint)
	}
	if g.Flags(GridSize-1, GridSize-1) != FlagHole|FlagElevatorShaft {
		t.Fatalf("Flags(max,max) = 0x%x, want 0x%x", g.Flags(GridSize-1, GridSize-1), FlagHole|FlagElevatorShaft)
	}

	g.Reset()
	if g.Gen() != 0 || g.Flags(0, 0) != 0 || g.Flags(GridSize-1, GridSize-1) != 0 {
		t.Fatalf("Reset did not zero gen and cells")
	}
	if g.At(0, 0).IndexGen4 != 0 || g.At(GridSize-1, GridSize-1).IndexGen4 != 0 {
		t.Fatalf("Reset did not zero cell generations")
	}
}

func TestDifferentialMarkPointAndStaticBlocking(t *testing.T) {
	var g Grid

	// Valid points OR flags into the target cell.
	g.MarkPoint(types.Pointf{X: 3*CellSize + 1, Y: 4*CellSize + 2}, FlagStaticBlocked)
	g.MarkPoint(types.Pointf{X: 3*CellSize + 22, Y: 4*CellSize + 21}, FlagTransporter)
	if got := g.Flags(3, 4); got != FlagStaticBlocked|FlagTransporter {
		t.Fatalf("Flags(3,4) = 0x%x, want 0x%x", got, FlagStaticBlocked|FlagTransporter)
	}

	// Out-of-bounds MarkPoint calls are ignored safely.
	g.MarkPoint(types.Pointf{X: -CellSize, Y: 0}, FlagHole)
	g.MarkPoint(types.Pointf{X: 0, Y: -CellSize}, FlagHole)
	g.MarkPoint(types.Pointf{X: GridSize * CellSize, Y: 0}, FlagHole)
	g.MarkPoint(types.Pointf{X: 0, Y: GridSize * CellSize}, FlagHole)

	// Ground units are blocked by FlagStaticBlocked, airborne units by FlagHole.
	if !g.IsBlockedStatic(3, 4, false) {
		t.Fatalf("ground unit should be blocked by FlagStaticBlocked")
	}
	if g.IsBlockedStatic(3, 4, true) {
		t.Fatalf("airborne unit should not be blocked without FlagHole")
	}

	g.MarkPoint(types.Pointf{X: 7 * CellSize, Y: 8 * CellSize}, FlagHole)
	if g.IsBlockedStatic(7, 8, false) {
		t.Fatalf("ground unit should not be blocked by FlagHole alone")
	}
	if !g.IsBlockedStatic(7, 8, true) {
		t.Fatalf("airborne unit should be blocked by FlagHole")
	}
}

func TestDifferentialMarkObstacle(t *testing.T) {
	var g Grid
	g.SetGen(5)

	// Bounds spanning out-of-bounds (-1,-1) through (1,1) to exercise cell==nil skip.
	bounds := Bounds{
		Min: types.Pointf{X: -CellSize, Y: -CellSize},
		Max: types.Pointf{X: 1 * CellSize, Y: 1 * CellSize},
	}
	offsets := []types.Pointf{
		{X: 2, Y: 2},
		{X: 15, Y: 15},
	}
	var sampled []types.Pointf
	g.MarkObstacle(bounds, offsets, FlagStaticBlocked|FlagStaticGround, func(pt types.Pointf) bool {
		sampled = append(sampled, pt)
		// Match cell (0,0) on first offset, cell (1,1) only on second offset, and never match (1,0)/(0,1).
		if pt.X == 2 && pt.Y == 2 {
			return true
		}
		if pt.X == CellSize+15 && pt.Y == CellSize+15 {
			return true
		}
		return false
	})

	if g.Flags(0, 0) != FlagStaticBlocked|FlagStaticGround {
		t.Fatalf("cell (0,0) flags = 0x%x, want 0x%x", g.Flags(0, 0), FlagStaticBlocked|FlagStaticGround)
	}
	if g.Flags(1, 1) != FlagStaticBlocked|FlagStaticGround {
		t.Fatalf("cell (1,1) flags = 0x%x, want 0x%x", g.Flags(1, 1), FlagStaticBlocked|FlagStaticGround)
	}
	if g.Flags(1, 0) != 0 || g.Flags(0, 1) != 0 {
		t.Fatalf("non-matching cells should stay 0: (1,0)=0x%x (0,1)=0x%x", g.Flags(1, 0), g.Flags(0, 1))
	}
	// Static marking does not stamp IndexGen4.
	if g.At(0, 0).IndexGen4 != 0 || g.At(1, 1).IndexGen4 != 0 {
		t.Fatalf("MarkObstacle must not modify IndexGen4")
	}
	// Early break on (0,0) means 1 sample for (0,0) + 2 samples each for (1,0), (0,1), (1,1) = 7 samples.
	if len(sampled) != 7 {
		t.Fatalf("sampled %d points, want 7 (early break after first matching offset)", len(sampled))
	}
}

func TestDifferentialMarkDynamicObstacleAndBlocking(t *testing.T) {
	var g Grid
	gen1 := g.NextGen()
	if gen1 != 1 {
		t.Fatalf("first NextGen() = %d, want 1", gen1)
	}

	// Test legacy row-stride cursor (x0, y+(x-x0)), OOB skip when y+(x-x0) >= GridSize,
	// and contains returning false on first offset then true on second.
	oobBounds := Bounds{
		Min: types.Pointf{X: 10 * CellSize, Y: (GridSize - 1) * CellSize},
		Max: types.Pointf{X: 11 * CellSize, Y: (GridSize - 1) * CellSize},
	}
	offsets := []types.Pointf{{X: 1, Y: 1}, {X: 10, Y: 10}}
	g.MarkDynamicObstacle(oobBounds, offsets, FlagDynamicGround, func(pt types.Pointf) bool {
		return pt.X == 10*CellSize+10 && pt.Y == (GridSize-1)*CellSize+10
	})
	if g.Flags(10, GridSize-1) != FlagDynamicGround || g.At(10, GridSize-1).IndexGen4 != gen1 {
		t.Fatalf("expected (10,%d) stamped with FlagDynamicGround at gen %d", GridSize-1, gen1)
	}

	// Multi-X dynamic bounds: X=[2..3], Y=[4..4] writes to (2,4) and (2,5), not (3,4).
	b := Bounds{
		Min: types.Pointf{X: 2 * CellSize, Y: 4 * CellSize},
		Max: types.Pointf{X: 3 * CellSize, Y: 4 * CellSize},
	}
	g.MarkDynamicObstacle(b, []types.Pointf{{X: 5, Y: 5}}, FlagDynamicGround, func(types.Pointf) bool { return true })
	if !g.IsBlockedDynamic(2, 4, false, false) || !g.IsBlockedDynamic(2, 5, false, false) {
		t.Fatalf("expected (2,4) and (2,5) to be dynamically blocked for ground")
	}
	if g.IsBlockedDynamic(3, 4, false, false) {
		t.Fatalf("(3,4) should not be marked under legacy stride")
	}
	// Ground flag alone does not block airborne.
	if g.IsBlockedDynamic(2, 4, true, false) {
		t.Fatalf("FlagDynamicGround alone should not block airborne")
	}
	// Ground flag blocks even when ignoreMonster=true.
	if !g.IsBlockedDynamic(2, 4, false, true) {
		t.Fatalf("FlagDynamicGround should still block when ignoreMonster=true")
	}

	// Airborne-only dynamic flag: blocks airborne, does NOT block ground (covers !ignoreMonster && FlagDynamicMonster==0).
	bAir := Bounds{
		Min: types.Pointf{X: 6 * CellSize, Y: 6 * CellSize},
		Max: types.Pointf{X: 6 * CellSize, Y: 6 * CellSize},
	}
	g.MarkDynamicObstacle(bAir, []types.Pointf{{X: 0, Y: 0}}, FlagDynamicAirborne, func(types.Pointf) bool { return true })
	if !g.IsBlockedDynamic(6, 6, true, false) {
		t.Fatalf("FlagDynamicAirborne should block airborne")
	}
	if g.IsBlockedDynamic(6, 6, false, false) {
		t.Fatalf("FlagDynamicAirborne alone should not block ground")
	}

	// Monster-only dynamic flag: blocks ground unless ignoreMonster=true, never blocks airborne.
	bMon := Bounds{
		Min: types.Pointf{X: 8 * CellSize, Y: 8 * CellSize},
		Max: types.Pointf{X: 8 * CellSize, Y: 8 * CellSize},
	}
	g.MarkDynamicObstacle(bMon, []types.Pointf{{X: 0, Y: 0}}, FlagDynamicMonster, func(types.Pointf) bool { return true })
	if !g.IsBlockedDynamic(8, 8, false, false) {
		t.Fatalf("FlagDynamicMonster should block ground when ignoreMonster=false")
	}
	if g.IsBlockedDynamic(8, 8, false, true) {
		t.Fatalf("FlagDynamicMonster should not block ground when ignoreMonster=true")
	}
	if g.IsBlockedDynamic(8, 8, true, false) {
		t.Fatalf("FlagDynamicMonster should not block airborne")
	}

	// Advancing generation invalidates all previously stamped dynamic cells.
	g.NextGen()
	if g.IsBlockedDynamic(2, 4, false, false) || g.IsBlockedDynamic(6, 6, true, false) || g.IsBlockedDynamic(8, 8, false, false) {
		t.Fatalf("stale generation cells must not report dynamic blocking")
	}
}
