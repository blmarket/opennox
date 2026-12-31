package mapgen

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialWaypointsAndRoomWaypoints(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	g.ResetLastWaypoint()
	if *g.s.LastWaypoint != 0 {
		t.Fatal("ResetLastWaypoint failed")
	}
	if g.SetWaypointFlags(0x40) != 1 || *g.s.WaypointFlags != 0x40 {
		t.Fatal("SetWaypointFlags failed")
	}
	if g.SetWaypointAutoLink(2) != 0 || g.SetWaypointAutoLink(1) != 1 || g.SetWaypointAutoLink(0) != 1 {
		t.Fatal("SetWaypointAutoLink mismatch")
	}

	// CreateWaypointAt: nil pos, WaypointNew nil, autoLink=1 chaining
	if g.CreateWaypointAt(nil) != nil {
		t.Fatal("CreateWaypointAt(nil) should return nil")
	}
	h.wpNewNil = true
	if g.CreateWaypointAt(&types.Pointf{X: 0, Y: 0}) != nil {
		t.Fatal("expected nil when WaypointNew returns nil")
	}
	h.wpNewNil = false

	g.SetWaypointAutoLink(1)
	p1 := &types.Pointf{X: 0, Y: 0}
	p2 := &types.Pointf{X: CellSize, Y: 0}
	w1 := g.CreateWaypointAt(p1)
	w2 := g.CreateWaypointAt(p2)
	if w1 == nil || w2 == nil || len(h.wpLinks) != 2 {
		t.Fatalf("expected auto-linked pair, links=%d", len(h.wpLinks))
	}

	// FindWaypointAt & EnsureWaypointAt
	if g.FindWaypointAt(nil) != nil {
		t.Fatal("FindWaypointAt(nil) != nil")
	}
	if g.FindWaypointAt(p1) != w1 {
		t.Fatal("FindWaypointAt(p1) != w1")
	}
	if g.EnsureWaypointAt(p1) != w1 {
		t.Fatal("EnsureWaypointAt existing failed")
	}
	p3 := &types.Pointf{X: 2 * CellSize, Y: 0}
	w3 := g.EnsureWaypointAt(p3)
	if w3 == nil || w3 == w1 || w3 == w2 {
		t.Fatal("EnsureWaypointAt new failed")
	}

	// LinkWaypointsAt edge cases
	pMissing := &types.Pointf{X: 9 * CellSize, Y: 9 * CellSize}
	if g.LinkWaypointsAt(nil, p1) != 0 || g.LinkWaypointsAt(p1, nil) != 0 ||
		g.LinkWaypointsAt(pMissing, p1) != 0 || g.LinkWaypointsAt(p1, pMissing) != 0 {
		t.Fatal("LinkWaypointsAt invalid inputs should return 0")
	}
	if g.LinkWaypointsAt(p1, p3) != 1 {
		t.Fatal("LinkWaypointsAt valid should return 1")
	}

	// BuildRoomWaypoints & ConnectRoomWaypoints (both Debug==0 and Debug==1)
	theme := &Theme{GridRadius: 10, MapSize: 10 * CellSize, Debug: 0}
	g.AllocGrid(theme)
	defer g.FreeGrid()

	rA := g.MakeRoomStruct(4, 4)
	SetRoomPos(rA, &types.Pointf{X: 0, Y: 0})
	h1 := g.MakeHallWithLength(2, 2, 4) // north (dir 0)
	SetRoomPos(h1, &types.Pointf{X: 0, Y: -4 * CellSize})
	h2 := g.MakeHallWithLength(4, 2, 4) // east (dir 2)
	SetRoomPos(h2, &types.Pointf{X: 2 * CellSize, Y: -4 * CellSize})
	rB := g.MakeRoomStruct(4, 4)
	SetRoomPos(rB, &types.Pointf{X: 6 * CellSize, Y: -4 * CellSize})
	rExtra := g.MakeRoomStruct(4, 4)
	SetRoomPos(rExtra, &types.Pointf{X: -4 * CellSize, Y: 0})

	g.AddNewRoom(rA)
	g.AddNewRoom(h1)
	g.AddNewRoom(h2)
	g.AddNewRoom(rB)
	g.AddNewRoom(rExtra)

	// rA <-> h1 (side 0), h1 <-> h2 (side 2), h2 <-> rB (side 2), rA <-> rExtra (room-room skipped in BuildRoomWaypoints)
	g.LinkRoomsBoth(rA, h1, 0)
	g.LinkRoomsBoth(h1, h2, 2)
	g.LinkRoomsBoth(h2, rB, 2)
	g.LinkRoomsBoth(rA, rExtra, 3)

	// Also add a second point on rA (with a waypoint) so ConnectRoomWaypoints links pairs inside rA.
	extraPt := &types.Pointf{X: 3 * CellSize, Y: 3 * CellSize}
	g.EnsureWaypointAt(extraPt)
	g.AddRoomPoint(rA, extraPt)

	g.BuildRoomWaypoints(theme)
	if len(h.waypoints) == 0 {
		t.Fatal("BuildRoomWaypoints created no waypoints")
	}
	linksBefore := len(h.wpLinks)
	if g.ConnectRoomWaypoints(theme) != nil {
		t.Fatal("ConnectRoomWaypoints(Debug=0) should return nil")
	}
	if len(h.wpLinks) <= linksBefore {
		t.Fatal("ConnectRoomWaypoints should link room points")
	}

	// Debug == 1 skips reverse link and returns theme early in ConnectRoomWaypoints
	theme.Debug = 1
	g.BuildRoomWaypoints(theme)
	if g.ConnectRoomWaypoints(theme) != theme {
		t.Fatal("ConnectRoomWaypoints(Debug=1) should return theme")
	}
	g.FreeAllRooms()
}

func TestDifferentialWallsRebuildAndFloorEdges(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// Mode setters validation
	if g.SetAutoRebuildWalls(2) != 0 || g.SetAutoRebuildWalls(1) != 1 || g.SetAutoRebuildWalls(0) != 1 {
		t.Fatal("SetAutoRebuildWalls mismatch")
	}
	if g.SetWallMergeMode(2) != 0 || g.SetWallMergeMode(1) != 1 || g.SetWallMergeMode(0) != 1 {
		t.Fatal("SetWallMergeMode mismatch")
	}
	if g.SetWallDir(-1) != 0 || g.SetWallDir(15) != 0 || g.SetWallDir(3) != 1 || *g.s.WallDir != 3 {
		t.Fatal("SetWallDir mismatch")
	}

	// Find an even-parity map pos and an odd-parity map pos
	var evenPos, oddPos types.Pointf
	foundEven, foundOdd := false, false
	for x := float32(-100); x <= 100 && (!foundEven || !foundOdd); x += 5 {
		p := types.Pointf{X: x, Y: 0}
		if _, ok := wallGridFromMapPos(&p); ok && !foundEven {
			evenPos = p
			foundEven = true
		} else if !ok && !foundOdd {
			oddPos = p
			foundOdd = true
		}
	}
	if !foundEven || !foundOdd {
		t.Fatal("failed to locate even and odd wall grid positions")
	}

	// wallGridFromMapPos nil
	if _, ok := wallGridFromMapPos(nil); ok {
		t.Fatal("wallGridFromMapPos(nil) should be false")
	}

	// WallAtMapPos failures
	var wPtr int32
	if g.WallAtMapPos(&oddPos, &wPtr) != 0 || g.WallAtMapPos(&evenPos, nil) != 0 || g.WallAtMapPos(&evenPos, &wPtr) != 0 {
		t.Fatal("WallAtMapPos should fail on invalid/missing wall")
	}

	// PlaceWallAtMapPos: WallTile==255 shortcut, odd pos fail, create, merge, auto-var clamp
	*g.s.WallTile = 255
	if g.PlaceWallAtMapPos(&oddPos) != 1 {
		t.Fatal("WallTile==255 should return 1")
	}
	*g.s.WallTile = 2
	if g.PlaceWallAtMapPos(&oddPos) != 0 {
		t.Fatal("PlaceWallAtMapPos on odd pos should return 0")
	}
	h.createWallNil = true
	if g.PlaceWallAtMapPos(&evenPos) != 0 {
		t.Fatal("PlaceWallAtMapPos should return 0 when CreateWallAtGrid returns nil")
	}
	h.createWallNil = false

	*g.s.WallAutoVar = 1
	*g.s.WallDir = 1
	h.wallVarCnt = 5
	h.wallMaxVar = 1 // force Field2 >= maxVar -> reset to 0
	if g.PlaceWallAtMapPos(&evenPos) != 1 {
		t.Fatal("PlaceWallAtMapPos create failed")
	}
	if g.WallAtMapPos(&evenPos, &wPtr) != 1 || wPtr == 0 {
		t.Fatal("WallAtMapPos should find created wall")
	}
	// Merge existing wall with WallMergeMode == 1
	g.SetWallMergeMode(1)
	g.SetWallDir(2)
	if g.PlaceWallAtMapPos(&evenPos) != 1 {
		t.Fatal("PlaceWallAtMapPos merge failed")
	}

	// DeleteWallAtMapPos: odd pos, missing wall, wall with Data != nil
	if g.DeleteWallAtMapPos(&oddPos) != 0 {
		t.Fatal("DeleteWallAtMapPos odd pos should return 0")
	}
	ptEven, _ := wallGridFromMapPos(&evenPos)
	var dummy byte
	h.walls[ptEven].Data = unsafe.Pointer(&dummy)
	if g.DeleteWallAtMapPos(&evenPos) != 1 || len(h.freedWallData) != 1 {
		t.Fatal("DeleteWallAtMapPos with Data failed")
	}
	if g.DeleteWallAtMapPos(&evenPos) != 0 {
		t.Fatal("DeleteWallAtMapPos on already deleted wall should return 0")
	}

	// PlaceWallSpanH and PlaceWallSpanV
	g.PlaceWallSpanH(&evenPos, 2)
	g.PlaceWallSpanV(&evenPos, 2)

	// PaintTileAt: nil, TileImage==255, TilePaintAt==0, AutoRebuildWalls==0, AutoRebuildWalls==1
	if g.PaintTileAt(nil) != nil {
		t.Fatal("PaintTileAt(nil) != nil")
	}
	*g.s.TileImage = 255
	if g.PaintTileAt(&evenPos) == nil {
		t.Fatal("PaintTileAt(TileImage=255) should return non-nil")
	}
	*g.s.TileImage = 1
	h.tilePaintOK = false
	if g.PaintTileAt(&evenPos) != nil {
		t.Fatal("PaintTileAt should return nil when host TilePaintAt fails")
	}
	h.tilePaintOK = true
	g.SetAutoRebuildWalls(0)
	if g.PaintTileAt(&evenPos) == nil {
		t.Fatal("PaintTileAt(AutoRebuildWalls=0) failed")
	}

	// Setup tile grid cells around (0,0)..(3,3) and existing walls for rebuildWalls + placeWallVertex
	h.tileGrid[0][0].Field1 = 1
	h.tileGrid[0][0].Field6 = 1
	h.tileGrid[1][0].Field1 = 1
	h.tileGrid[0][1].Field1 = 1
	h.tileGrid[1][1].Field1 = 1
	h.tileGrid[1][1].Field6 = 1
	h.tileGrid[2][2].Field1 = 1
	// Existing removable wall with Data (Flags4 == 0) and preserved wall (Flags4 == 0x80)
	h.walls[image.Pt(0, 0)] = &server.Wall{Flags4: 0, Data: unsafe.Pointer(&dummy)}
	h.walls[image.Pt(2, 2)] = &server.Wall{Flags4: 0x80, Tile1: 9, Dir0: 9}
	// Existing wall at (2,0) with Flags4==0x80? Wait: rebuildWalls deletes Flags4&0x8c==0 first;
	// to test placeWallVertex hitting existing wall with Flags4&0x8c==0 and different tile/dir,
	// call placeWallVertex directly as well as via RebuildWallsAtGrid & PaintTileAt!
	g.RebuildWallsAtGrid(&Int2{X: 0, Y: 0})
	// Direct placeWallVertex tests: existing wall skipped (Flags4&0x8c!=0) and updated (different tile & dir, Dir0<=1)
	*g.s.WallTile = 5
	h.walls[image.Pt(10, 10)] = &server.Wall{Flags4: 0, Tile1: 2, Dir0: 7, X5: 10}
	g.placeWallVertex(image.Pt(10, 10), 3) // mask 3 -> dir 1 (<=1), updates wall!
	if h.walls[image.Pt(10, 10)].Dir0 != 1 {
		t.Fatalf("placeWallVertex update failed: dir=%d", h.walls[image.Pt(10, 10)].Dir0)
	}
	// Existing wall with same Dir0 -> skipped
	g.placeWallVertex(image.Pt(10, 10), 3)

	// PaintTileAt with AutoRebuildWalls==1
	g.SetAutoRebuildWalls(1)
	if g.PaintTileAt(&evenPos) == nil {
		t.Fatal("PaintTileAt(AutoRebuildWalls=1) failed")
	}

	// PushWallFix & PopWallFix edge cases
	*g.s.WallFixCount = 0
	*g.s.WallFixOverflow = 0
	var ox, oy, oe uint32
	if g.PopWallFix(&ox, &oy, &oe) != 0 {
		t.Fatal("PopWallFix on empty stack should return 0")
	}
	// Out of bounds
	g.PushWallFix(0, 5, 1, 1)
	g.PushWallFix(127, 5, 1, 1)
	g.PushWallFix(5, 0, 1, 1)
	g.PushWallFix(5, 127, 1, 1)
	// Non-matching tileID
	h.tileGrid[5][5].Field1 = 7
	h.tileGrid[5][5].Field6 = 7
	g.PushWallFix(5, 5, 1, 9)
	// Blocked border edges: edge&1 && y==1, edge&2 && x==1
	h.tileGrid[5][1].Field1 = 7
	g.PushWallFix(5, 1, 1, 7)
	h.tileGrid[1][5].Field6 = 7
	g.PushWallFix(1, 5, 2, 7)
	if *g.s.WallFixCount != 0 {
		t.Fatalf("expected 0 pushed entries, got %d", *g.s.WallFixCount)
	}
	// Valid push + duplicate push
	g.PushWallFix(5, 5, 1, 7)
	g.PushWallFix(5, 5, 1, 7)
	if *g.s.WallFixCount != 1 {
		t.Fatalf("duplicate PushWallFix should not increment count, got %d", *g.s.WallFixCount)
	}
	// Overflow push (>= 500)
	*g.s.WallFixCount = 500
	g.PushWallFix(5, 5, 2, 7)
	if *g.s.WallFixOverflow != 1 {
		t.Fatal("expected WallFixOverflow == 1")
	}
	*g.s.WallFixCount = 1
	if g.PopWallFix(&ox, &oy, &oe) != 1 || ox != 5 || oy != 5 || oe != 1 {
		t.Fatalf("PopWallFix unexpected: %d %d %d", ox, oy, oe)
	}

	// PaintFloorEdgeAt: EdgeTile==255, nil pos, valid pos
	*g.s.EdgeTile = 255
	if g.PaintFloorEdgeAt(&evenPos) != 1 {
		t.Fatal("PaintFloorEdgeAt(EdgeTile=255) should return 1")
	}
	*g.s.EdgeTile = 3
	if g.PaintFloorEdgeAt(nil) != 0 {
		t.Fatal("PaintFloorEdgeAt(nil) should return 0")
	}
	// Set small patch of matching tiles around FixCoords(0,0)=(2957,2956) -> col=64, row=64
	for x := 62; x <= 66; x++ {
		for y := 62; y <= 66; y++ {
			h.tileGrid[x][y].Field1 = 10
			h.tileGrid[x][y].Field6 = 10
		}
	}
	if g.PaintFloorEdgeAt(&types.Pointf{X: 0, Y: 0}) != 1 || len(h.blendCalls) == 0 {
		t.Fatalf("PaintFloorEdgeAt failed, blendCalls=%d", len(h.blendCalls))
	}

	// FloodFillFloorEdge: out of bounds + all 4 triangle quadrants + overflow (returns 0)
	var pl TilePlacement
	// Out of bounds col <= 0
	if g.FloodFillFloorEdge(&Int2{X: 0, Y: 0}, &pl, 46) != 1 {
		t.Fatal("FloodFillFloorEdge OOB should return 1")
	}
	// Prepare a 2x2 matching patch at (20,20) so it does not overflow
	for x := 19; x <= 21; x++ {
		for y := 19; y <= 21; y++ {
			h.tileGrid[x][y].Field1 = 33
			h.tileGrid[x][y].Field6 = 33
		}
	}
	base := int32(20*46 - 11) // fx = pt.X + 11.5 => col = 20, remX ≈ 0
	quads := []Int2{
		{X: base + 10, Y: base + 40}, // remX <= remY && 46-remX <= remY (edge 2)
		{X: base + 5, Y: base + 20},  // remX <= remY && 46-remX > remY (edge 1)
		{X: base + 40, Y: base + 30}, // remX > remY && 46-remX <= remY (edge 1)
		{X: base + 20, Y: base + 5},  // remX > remY && 46-remX > remY (edge 2)
	}
	for i, q := range quads {
		if g.FloodFillFloorEdge(&q, &pl, 46) != 1 {
			t.Fatalf("FloodFillFloorEdge quad %d failed", i)
		}
	}

	// Trigger WallFixOverflow == 1 in FloodFillFloorEdge (>500 contiguous matching tiles) -> returns 0
	for x := 30; x <= 55; x++ {
		for y := 30; y <= 55; y++ {
			h.tileGrid[x][y].Field1 = 44
			h.tileGrid[x][y].Field6 = 44
		}
	}
	if g.FloodFillFloorEdge(&Int2{X: 40 * 46, Y: 40 * 46}, &pl, 46) != 0 {
		t.Fatal("FloodFillFloorEdge overflow should return 0")
	}
}
