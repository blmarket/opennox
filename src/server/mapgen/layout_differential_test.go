package mapgen

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
)

func clearAllRooms(g *Generator) {
	for r := g.TopRoom(); r != nil; {
		next := r.Next
		g.RemoveRoom(r)
		g.FreeRoom(r)
		r = next
	}
}

func TestDifferentialLayoutHallsSkeletonAndGrowth(t *testing.T) {
	h := newDiffHost()
	g := New(h)
	theme := g.s.Theme
	*theme = Theme{
		GridRadius:        25,
		MapSize:           24 * CellSize,
		MidHallLength:     4,
		HallLengthVariance: 1,
		MidHallWidth:      2,
		HallWidthVariance: 0,
		HallLimit:         2,
		HallBranchRate:    30,
		HallRoomRate:      30,
		MidRoomSize:       5,
		RoomVariance:      0,
		MergeRate:         100,
		RecursionLimit:    6,
	}
	g.AllocGrid(theme)
	defer g.FreeGrid()

	// MakeHallWithLength OOM & all 4 kinds
	h.allocCount, h.failAllocAt = 0, 1
	if g.MakeHallWithLength(2, 2, 4) != nil {
		t.Fatal("MakeHallWithLength OOM should return nil")
	}
	h.failAllocAt = 0
	for _, k := range []int32{2, 3, 4, 5} {
		hl := g.MakeHallWithLength(k, 2, 4)
		if hl == nil || hl.Kind != uint32(k) {
			t.Fatalf("MakeHallWithLength(%d) failed", k)
		}
		g.FreeRoom(hl)
	}

	// HallStartPoint / HallEndPoint / HallCenterPoint (all kinds 2..5 + default, room-to-room vs non-room)
	rDummy1 := g.MakeRoomStruct(4, 4)
	rDummy2 := g.MakeRoomStruct(4, 4)
	var pS, pE, pC types.Pointf
	for _, k := range []int32{2, 3, 4, 5, 99} {
		hl := g.MakeHallWithLength(k, 2, 5)
		SetRoomPos(hl, &types.Pointf{X: 0, Y: 0})
		HallStartPoint(hl, &pS)
		HallEndPoint(hl, &pE)
		HallCenterPoint(hl, &pC) // non-room links -> offset branch
		if k <= 5 {
			side := int32(2)
			if k == 2 || k == 3 {
				side = 0
			}
			hl.Links[side][0] = rDummy1
			hl.Links[side+1][0] = rDummy2
			HallCenterPoint(hl, &pC) // room-to-room links -> exact midpoint
		}
		g.FreeRoom(hl)
	}
	g.FreeRoom(rDummy1)
	g.FreeRoom(rDummy2)

	// AddRoomPoint: unique, near-duplicate, and 16-entry cap
	rp := g.MakeRoomStruct(4, 4)
	g.AddRoomPoint(rp, &types.Pointf{X: 1, Y: 1})
	if g.AddRoomPoint(rp, &types.Pointf{X: 1.00001, Y: 1.00001}) != 1 || rp.PointsCnt != 1 {
		t.Fatal("AddRoomPoint duplicate should be skipped")
	}
	for i := 1; i < 18; i++ {
		g.AddRoomPoint(rp, &types.Pointf{X: float32(i * 10), Y: 0})
	}
	if rp.PointsCnt != 16 {
		t.Fatalf("AddRoomPoint cap = %d, want 16", rp.PointsCnt)
	}
	g.FreeRoom(rp)

	// TrimHallAgainstRoom: kinds 2, 3, 4, 5 (out-of-span fail, trimmed success, default kind)
	big := g.MakeRoomStruct(6, 6)
	SetRoomPos(big, &types.Pointf{X: 0, Y: 0})
	g.AddNewRoom(big)
	// Kind 2 (north): out of X span -> 0
	hOut := g.MakeHallWithLength(2, 2, 4)
	SetRoomPos(hOut, &types.Pointf{X: -1 * CellSize, Y: 4 * CellSize})
	if g.TrimHallAgainstRoom(hOut, big) != 0 {
		t.Fatal("TrimHallAgainstRoom kind 2 out-of-span should return 0")
	}
	// Kind 2 in-span overlapping bottom of big -> trimmed to clear!
	SetRoomPos(hOut, &types.Pointf{X: 1 * CellSize, Y: 4 * CellSize})
	if g.TrimHallAgainstRoom(hOut, big) != 1 {
		t.Fatal("TrimHallAgainstRoom kind 2 should trim and succeed")
	}
	// Kind 3 (south): overlapping top of big -> trimmed
	h3 := g.MakeHallWithLength(3, 2, 4)
	SetRoomPos(h3, &types.Pointf{X: 1 * CellSize, Y: -2 * CellSize})
	if g.TrimHallAgainstRoom(h3, big) != 1 {
		t.Fatal("TrimHallAgainstRoom kind 3 should trim and succeed")
	}
	// Kind 4 (east): out of Y span -> 0; in-span -> trimmed
	h4 := g.MakeHallWithLength(4, 2, 4)
	SetRoomPos(h4, &types.Pointf{X: -2 * CellSize, Y: -1 * CellSize})
	if g.TrimHallAgainstRoom(h4, big) != 0 {
		t.Fatal("TrimHallAgainstRoom kind 4 out-of-span should return 0")
	}
	SetRoomPos(h4, &types.Pointf{X: -2 * CellSize, Y: 1 * CellSize})
	if g.TrimHallAgainstRoom(h4, big) != 1 {
		t.Fatal("TrimHallAgainstRoom kind 4 should trim and succeed")
	}
	// Kind 5 (west): overlapping right of big -> trimmed
	h5 := g.MakeHallWithLength(5, 2, 4)
	SetRoomPos(h5, &types.Pointf{X: 4 * CellSize, Y: 1 * CellSize})
	if g.TrimHallAgainstRoom(h5, big) != 1 {
		t.Fatal("TrimHallAgainstRoom kind 5 should trim and succeed")
	}
	// Default kind (room)
	rDef := g.MakeRoomStruct(2, 2)
	SetRoomPos(rDef, &types.Pointf{X: 10 * CellSize, Y: 10 * CellSize})
	if g.TrimHallAgainstRoom(rDef, big) != 1 {
		t.Fatal("TrimHallAgainstRoom default kind clear should return 1")
	}
	g.FreeRoom(hOut)
	g.FreeRoom(h3)
	g.FreeRoom(h4)
	g.FreeRoom(h5)
	g.FreeRoom(rDef)
	g.FreeAllRooms()

	// MakeSmallRoom with Skeleton == 1 (including OOM in loop 1, OOM in loop 2, and full success + GrowFromStartRooms!)
	skTheme := *theme
	skTheme.Skeleton = 1
	skTheme.GridRadius = 40
	skTheme.MapSize = 39 * CellSize
	skTheme.RecursionLimit = 2
	g.FreeGrid()
	g.AllocGrid(&skTheme)
	*g.s.Theme = skTheme

	h.allocCount, h.failAllocAt = 0, 1
	if g.MakeSmallRoom(&skTheme) != nil {
		t.Fatal("MakeSmallRoom skeleton loop 1 OOM should return nil")
	}
	h.allocCount, h.failAllocAt = 0, 41 // 40 rooms in loop 1, 41st is loop 2!
	if g.MakeSmallRoom(&skTheme) != nil {
		t.Fatal("MakeSmallRoom skeleton loop 2 OOM should return nil")
	}
	g.FreeAllRooms()
	h.failAllocAt = 0

	if g.MakeSmallRoom(&skTheme) == nil {
		t.Fatal("MakeSmallRoom skeleton failed")
	}
	// GrowFromStartRooms exercises kinds 2/3 and 4/5 from the skeleton start list!
	g.GrowFromStartRooms()
	g.FreeAllRooms()
}

func TestDifferentialLayoutFillRoomAndGrowHallAllBranches(t *testing.T) {
	h := newDiffHost()
	g := New(h)
	theme := g.s.Theme
	*theme = Theme{
		GridRadius:        20,
		MapSize:           18 * CellSize,
		MidHallLength:     3,
		HallLengthVariance: 0,
		MidHallWidth:      2,
		HallWidthVariance: 0,
		HallLimit:         3,
		HallBranchRate:    0,
		HallRoomRate:      0,
		MidRoomSize:       5,
		RoomVariance:      0,
		MergeRate:         100,
		RecursionLimit:    4,
	}
	g.AllocGrid(theme)
	defer g.FreeGrid()

	// FillRoom: all 4 sides already have room links -> returns 1 immediately
	rFull := g.MakeRoomStruct(5, 5)
	dummy := g.MakeRoomStruct(5, 5)
	for s := int32(0); s < 4; s++ {
		LinkRoom(rFull, dummy, s)
	}
	if g.FillRoom(rFull, 1, 0, 0, 0) != 1 {
		t.Fatal("FillRoom fully linked should return 1")
	}
	g.FreeRoom(rFull)
	g.FreeRoom(dummy)

	// FillRoom: MakeHall OOM -> returns 0; RoomFitsTheme fail; overlap merge & reject; GrowStep fail -> RemoveRoom
	rCenter := g.MakeRoomStruct(6, 6)
	SetRoomPos(rCenter, &types.Pointf{X: 0, Y: 0})
	g.AddNewRoom(rCenter)
	// Place a mergeable room north of rCenter (within hall length 3)
	rNorth := g.MakeRoomStruct(6, 6)
	SetRoomPos(rNorth, &types.Pointf{X: 0, Y: -8 * CellSize})
	g.AddNewRoom(rNorth)
	// Place an unmergeable room (Flags |= 2) south of rCenter
	rSouth := g.MakeRoomStruct(6, 6)
	SetRoomPos(rSouth, &types.Pointf{X: 0, Y: 7 * CellSize})
	rSouth.Flags |= 2
	g.AddNewRoom(rSouth)
	// Mark side 2 as linked to force skip in FillRoom loop
	LinkRoom(rCenter, rNorth, 2)

	// OOM in FillRoom's MakeHall
	h.allocCount, h.failAllocAt = 0, 1
	if g.FillRoom(rCenter, 1, 0, 0, 0) != 0 {
		t.Fatal("FillRoom OOM should return 0")
	}
	h.failAllocAt = 0

	// Run FillRoom at depth == RecursionLimit-1 so GrowStep returns 0 (exercises RemoveRoom+FreeRoom),
	// AND exercises north merge, south reject, and RoomFitsTheme fail on edge room!
	g.FillRoom(rCenter, int32(theme.RecursionLimit-1), 0, 0, 0)
	// Also test RoomFitsTheme fail in FillRoom by placing room at edge of MapSize
	rEdge := g.MakeRoomStruct(5, 5)
	SetRoomPos(rEdge, &types.Pointf{X: 16 * CellSize, Y: 0})
	g.AddNewRoom(rEdge)
	g.FillRoom(rEdge, int32(theme.RecursionLimit-1), 0, 0, 0)
	clearAllRooms(g)

	// GrowHall exhaustive coverage:
	// 1) choice == 1 (room end): PrepareRoom OOM, all 4 hall kinds 2,3,4,5, and 10-attempt failure when blocked
	theme.HallLimit = 1
	for _, k := range []int32{2, 3, 4, 5} {
		clearAllRooms(g)
		hl := g.MakeHallWithLength(k, 2, 4)
		SetRoomPos(hl, &types.Pointf{X: 0, Y: 0})
		g.AddNewRoom(hl)
		if g.GrowHall(hl, 1, 1, 2, 0) != 1 {
			t.Fatalf("GrowHall choice==1 kind %d failed", k)
		}
	}
	// PrepareRoom OOM
	clearAllRooms(g)
	hlOOM := g.MakeHallWithLength(2, 2, 4)
	SetRoomPos(hlOOM, &types.Pointf{X: 0, Y: 0})
	h.allocCount, h.failAllocAt = 0, 1
	if g.GrowHall(hlOOM, 1, 1, 2, 0) != 0 {
		t.Fatal("GrowHall PrepareRoom OOM should return 0")
	}
	h.failAllocAt = 0
	// 10-attempt failure: place hall at very edge so room doesn't fit
	SetRoomPos(hlOOM, &types.Pointf{X: 0, Y: -17 * CellSize})
	if g.GrowHall(hlOOM, 1, 1, 2, 0) != 0 {
		t.Fatal("GrowHall choice==1 at edge should fail after 10 attempts")
	}
	g.FreeRoom(hlOOM)

	// 2) choice == 2 (left only), choice == 4 (right only), choice == 32 (left + right + straight)
	//    Test all 4 hall kinds 2, 3, 4, 5 and all sub-branches (OOM, out of theme bounds, overlap reject, overlap merge, GrowStep fail, GrowStep ok)!
	theme.HallLimit = 3
	theme.RecursionLimit = 5
	for _, tc := range []struct {
		name     string
		branchRt uint32
		roomRt   uint32
		randSeq  []int // controls HallBranchChoice: 32, 2, or 4
	}{
		{"left(2)", 0, 0, []int{0x7fff, 0x7fff, 0}},
		{"right(4)", 0, 0, []int{0x7fff, 0x7fff, 0x7fff}},
		{"branch(32)", 100, 0, []int{0, 0}},
	} {
		for _, k := range []int32{2, 3, 4, 5} {
			// Normal success (depth=1 -> next GrowStep succeeds)
			clearAllRooms(g)
			theme.HallBranchRate = tc.branchRt
			theme.HallRoomRate = tc.roomRt
			hl := g.MakeHallWithLength(k, 2, 5)
			SetRoomPos(hl, &types.Pointf{X: 0, Y: 0})
			g.AddNewRoom(hl)
			// Use randSeq only for the first call via LCG after setting rates appropriately
			if tc.name == "left(2)" {
				h.randSeq = []int{0, 0, 0} // branch=0 -> >0, room=0 -> >0, <50 -> 2
			} else if tc.name == "right(4)" {
				h.randSeq = []int{0x7fff, 0x7fff, 0x7fff} // >=50 -> 4
			} else {
				h.randSeq = nil // branchRate=100 always returns 32
			}
			h.randIdx = 0
			g.GrowHall(hl, 1, 1, 2, 0)
			h.randSeq = nil

			// GrowStep fails (depth == RecursionLimit-1 -> nextDepth == RecursionLimit -> returns 0)
			clearAllRooms(g)
			hl2 := g.MakeHallWithLength(k, 2, 5)
			SetRoomPos(hl2, &types.Pointf{X: 0, Y: 0})
			g.AddNewRoom(hl2)
			if tc.name == "left(2)" {
				h.randSeq = []int{0, 0, 0}
			} else if tc.name == "right(4)" {
				h.randSeq = []int{0x7fff, 0x7fff, 0x7fff}
			}
			h.randIdx = 0
			g.GrowHall(hl2, int32(theme.RecursionLimit-1), 1, 2, 0)
			h.randSeq = nil
		}
	}

	// Targeted OOMs in GrowHall: left MakeHall OOM (choice=2), right MakeHall OOM (choice=4)
	clearAllRooms(g)
	theme.HallBranchRate = 0
	theme.HallRoomRate = 0
	hl := g.MakeHallWithLength(2, 2, 5)
	SetRoomPos(hl, &types.Pointf{X: 0, Y: 0})
	h.randSeq = []int{0, 0, 0} // choice=2
	h.randIdx = 0
	h.allocCount, h.failAllocAt = 0, 1
	if g.GrowHall(hl, 1, 1, 2, 0) != 0 {
		t.Fatal("GrowHall left OOM should return 0")
	}
	h.randSeq = []int{0x7fff, 0x7fff, 0x7fff} // choice=4
	h.randIdx = 0
	h.allocCount, h.failAllocAt = 0, 1
	if g.GrowHall(hl, 1, 1, 2, 0) != 0 {
		t.Fatal("GrowHall right OOM should return 0")
	}
	h.failAllocAt = 0
	h.randSeq = nil

	// Targeted RoomFitsTheme==0 and overlap-reject and overlap-merge for left(2), right(4), and straight(32)!
	// Hall kind 2 at (0,0) size 2x5:
	// - left turns west (kind 5) at X = -3*CellSize, Y = 0
	// - right turns east (kind 4) at X = 2*CellSize, Y = 0
	// - straight continues north (kind 2) at X = 0, Y = -3*CellSize
	// Case A: RoomFitsTheme==0 for left (X=-17), right (X=16), straight (Y=-17)
	theme.HallBranchRate = 0
	SetRoomPos(hl, &types.Pointf{X: -17 * CellSize, Y: 0})
	h.randSeq = []int{0, 0, 0} // choice=2 -> left OOB
	h.randIdx = 0
	g.GrowHall(hl, 1, 1, 2, 0)

	SetRoomPos(hl, &types.Pointf{X: 16 * CellSize, Y: 0})
	h.randSeq = []int{0x7fff, 0x7fff, 0x7fff} // choice=4 -> right OOB
	h.randIdx = 0
	g.GrowHall(hl, 1, 1, 2, 0)

	// choice=32 at north edge (Y=-17): left & right fit, straight is OOB!
	clearAllRooms(g)
	theme.HallBranchRate = 100
	theme.HallLimit = 3
	h.randSeq = nil
	hlNorth := g.MakeHallWithLength(2, 2, 5)
	SetRoomPos(hlNorth, &types.Pointf{X: 0, Y: -17 * CellSize})
	g.AddNewRoom(hlNorth)
	g.GrowHall(hlNorth, 1, 1, 2, 0)

	// Case B: Overlap merge (mergeable room) and overlap reject (Flags|=2 room) for left, right, straight!
	for _, reject := range []bool{false, true} {
		for _, mode := range []int{2, 4, 32} {
			clearAllRooms(g)
			hlC := g.MakeHallWithLength(2, 2, 5)
			SetRoomPos(hlC, &types.Pointf{X: 0, Y: 0})
			g.AddNewRoom(hlC)
			// Place 3 rooms overlapping left, right, and straight
			rL := g.MakeRoomStruct(5, 6)
			SetRoomPos(rL, &types.Pointf{X: -6 * CellSize, Y: -1 * CellSize})
			rR := g.MakeRoomStruct(5, 6)
			SetRoomPos(rR, &types.Pointf{X: 3 * CellSize, Y: -1 * CellSize})
			rS := g.MakeRoomStruct(6, 5)
			SetRoomPos(rS, &types.Pointf{X: -1 * CellSize, Y: -6 * CellSize})
			if reject {
				if mode != 32 {
					rL.Flags |= 2
					rR.Flags |= 2
				}
				rS.Flags |= 2
			}
			g.AddNewRoom(rL)
			g.AddNewRoom(rR)
			g.AddNewRoom(rS)

			switch mode {
			case 2:
				theme.HallBranchRate = 0
				h.randSeq = []int{0, 0, 0}
				h.randIdx = 0
			case 4:
				theme.HallBranchRate = 0
				h.randSeq = []int{0x7fff, 0x7fff, 0x7fff}
				h.randIdx = 0
			case 32:
				theme.HallBranchRate = 100
				h.randSeq = nil
			}
			g.GrowHall(hlC, 1, 1, 2, 0)
			h.randSeq = nil
		}
	}
	// Case C: choice=32 where left & right succeed (merge) and straight's GrowStep fails -> RemoveRoom+FreeRoom!
	clearAllRooms(g)
	hlS := g.MakeHallWithLength(2, 2, 5)
	SetRoomPos(hlS, &types.Pointf{X: 0, Y: 0})
	g.AddNewRoom(hlS)
	rL2 := g.MakeRoomStruct(5, 6)
	SetRoomPos(rL2, &types.Pointf{X: -6 * CellSize, Y: -1 * CellSize})
	g.AddNewRoom(rL2)
	theme.HallBranchRate = 100
	g.GrowHall(hlS, int32(theme.RecursionLimit-1), 1, 2, 0)

	g.FreeRoom(hl)
	g.FreeAllRooms()
}

func TestDifferentialLayoutAdjacentDoorsFloorGeometryAndRanking(t *testing.T) {
	h := newDiffHost()
	g := New(h)
	theme := g.s.Theme
	*theme = Theme{
		GridRadius:         20,
		MapSize:            18 * CellSize,
		AdjacentPortalRate: 100,
	}
	g.AllocGrid(theme)
	defer g.FreeGrid()

	// PlaceAdjacentDoors on empty room list -> early return
	g.PlaceAdjacentDoors()

	// Setup central room with neighbors on all 4 sides:
	// - Run length 3 (single ArchedDoor) and run length 5 (double ArchedHalfDoor)
	// - Room neighbor (Kind==1, Flags|=2) on sides 0 & 2, and Room neighbor on sides 1 & 3 (tests skip)
	// - Hall neighbor (Kind==2..5, Flags|=2) on all 4 sides (tests IsHall(neighbor)!=0 boxPos offsets!)
	for _, tc := range []struct {
		nbKind uint32
		nbLen  int32
	}{
		{1, 3}, // room neighbor runLen=3 (sides 0 & 2 single door; sides 1 & 3 skipped)
		{1, 5}, // room neighbor runLen=5 (sides 0 & 2 double door)
		{2, 3}, // hall neighbor runLen=3 (all 4 sides single door)
		{2, 5}, // hall neighbor runLen=5 (all 4 sides double door)
	} {
		clearAllRooms(g)
		rC := g.MakeRoomStruct(6, 6)
		SetRoomPos(rC, &types.Pointf{X: 0, Y: 0})
		g.AddNewRoom(rC)
		// North (side 0): y = -2, x = 0..nbLen
		nN := g.MakeRoomStruct(tc.nbLen, 2)
		nN.Kind = tc.nbKind
		nN.Flags |= 2
		SetRoomPos(nN, &types.Pointf{X: 0, Y: -2 * CellSize})
		g.AddNewRoom(nN)
		// South (side 1): y = 6, x = 0..nbLen
		nS := g.MakeRoomStruct(tc.nbLen, 2)
		nS.Kind = tc.nbKind
		nS.Flags |= 2
		SetRoomPos(nS, &types.Pointf{X: 0, Y: 6 * CellSize})
		g.AddNewRoom(nS)
		// East (side 2): x = 6, y = 0..nbLen
		nE := g.MakeRoomStruct(2, tc.nbLen)
		nE.Kind = tc.nbKind
		nE.Flags |= 2
		SetRoomPos(nE, &types.Pointf{X: 6 * CellSize, Y: 0})
		g.AddNewRoom(nE)
		// West (side 3): x = -2, y = 0..nbLen
		nW := g.MakeRoomStruct(2, tc.nbLen)
		nW.Kind = tc.nbKind
		nW.Flags |= 2
		SetRoomPos(nW, &types.Pointf{X: -2 * CellSize, Y: 0})
		g.AddNewRoom(nW)

		g.PlaceAdjacentDoors()
	}
	g.FreeAllRooms()

	// AssignRoomDecors: MustOccur room & hall success + failure, PickDecor failure
	r1 := g.MakeRoomStruct(6, 6)
	r1.Field364 = 1
	h1 := g.MakeHallWithLength(2, 2, 6)
	h1.Field364 = 1
	g.AddNewRoom(r1)
	g.AddNewRoom(h1)

	dRoom := &Decor{MustOccur: 1, Frequency: 100, RoomSizeMin: 2, RoomSizeMax: 10}
	dHall := &Decor{MustOccur: 1, Frequency: 100, RoomSizeMin: 2, RoomSizeMax: 10}
	var decTh Theme
	decTh.Decor[0] = DecorGroup{Head: ptrU32(unsafe.Pointer(dRoom)), Count: 1}
	decTh.Decor[1] = DecorGroup{Head: ptrU32(unsafe.Pointer(dHall)), Count: 1}
	CheckDecorSettings(&decTh.Decor[0])
	CheckDecorSettings(&decTh.Decor[1])
	if g.AssignRoomDecors(&decTh) != 1 || r1.Decor != dRoom || h1.Decor != dHall {
		t.Fatal("AssignRoomDecors MustOccur failed")
	}
	// PickDecor fails on unassigned room (RoomSizeMin=99)
	r2 := g.MakeRoomStruct(5, 5)
	r2.Field364 = 1
	g.AddNewRoom(r2)
	dBad := &Decor{Frequency: 100, RoomSizeMin: 99, RoomSizeMax: 100}
	decTh.Decor[0] = DecorGroup{Head: ptrU32(unsafe.Pointer(dBad)), Count: 1}
	CheckDecorSettings(&decTh.Decor[0])
	if g.AssignRoomDecors(&decTh) != 0 {
		t.Fatal("AssignRoomDecors PickDecor nil should return 0")
	}
	// MustOccur impossible -> returns 0
	dBad.MustOccur = 1
	if g.AssignRoomDecors(&decTh) != 0 {
		t.Fatal("AssignRoomDecors unsatisfied MustOccur should return 0")
	}
	g.FreeAllRooms()

	// PaintFloorCol (h<=0 and h>0), BuildRoomFloor (all kinds 1..5 + default, items 0/1/2), FloorRect/Diamond/Irregular
	if g.PaintFloorCol(&types.Pointf{}, 0) == nil || g.PaintFloorCol(&types.Pointf{}, 2) == nil {
		t.Fatal("PaintFloorCol failed")
	}
	wf := &WallFloor{}
	copyCStr(wf.Wall[:], "StoneWall")
	copyCStr(wf.Floor[:], "StoneFloor")
	it0 := &WallFloorItem{Kind: 0}
	it1 := &WallFloorItem{Kind: 1}
	it2 := &WallFloorItem{Kind: 2}
	it0.Next, it1.Next = it1, it2
	wf.Items = it0

	// Room (kind 1) large enough for all 3 nested floor items
	rBig := g.MakeRoomStruct(10, 10)
	SetRoomPos(rBig, &types.Pointf{X: 0, Y: 0})
	g.BuildRoomFloor(theme, rBig, wf)
	// Halls kinds 2, 3, 4, 5 with room links and hall links to cover every hallInset branch!
	hLink := g.MakeHallWithLength(2, 2, 4)
	for _, k := range []int32{2, 3, 4, 5} {
		hl := g.MakeHallWithLength(k, 4, 8)
		SetRoomPos(hl, &types.Pointf{X: 0, Y: 0})
		first := int(k) - 2
		hl.Links[first][0] = rBig
		hl.Links[first^1][0] = hLink
		g.BuildRoomFloor(theme, hl, wf)
		hl.Links[first][0] = hLink
		hl.Links[first^1][0] = rBig
		g.BuildRoomFloor(theme, hl, wf)
		g.FreeRoom(hl)
	}
	// Default kind -> 0
	if g.BuildRoomFloor(theme, &Room{Kind: 99}, wf) != 0 {
		t.Fatal("BuildRoomFloor invalid kind should return 0")
	}
	// FloorIrregular edge cases: <3, 3x3, 6x6
	g.FloorIrregular(theme, it2, &types.Pointf{}, &Int2{X: 2, Y: 2})
	g.FloorIrregular(theme, it2, &types.Pointf{}, &Int2{X: 3, Y: 3})
	g.FloorIrregular(theme, it2, &types.Pointf{}, &Int2{X: 6, Y: 6})
	g.FreeRoom(hLink)

	// BuildRoomGeometry (Flags&2 skip, normal with links & doors), CutRoomOpening, FixWallCorner, PlaceOpeningDoor
	rBig.Flags = 2
	g.BuildRoomGeometry(theme, rBig) // skipped
	rBig.Flags = 0
	decGeo := &Decor{WallFloor: wf, WallFloorCnt: 1}
	copyCStr(decGeo.Door[:], "WoodDoor")
	rBig.Decor = decGeo

	// Narrower & wider neighbors on all 4 sides to cover all CutRoomOpening & PlaceOpeningDoor branches
	rSmallN := g.MakeRoomStruct(2, 2) // width==2 -> single door
	SetRoomPos(rSmallN, &types.Pointf{X: 0, Y: -2 * CellSize})
	rWideS := g.MakeRoomStruct(12, 4) // rBig.Width < rWideS.Width, width>=3 with empty DoubleDoor -> fallback single
	SetRoomPos(rWideS, &types.Pointf{X: 0, Y: 10 * CellSize})
	rSmallE := g.MakeRoomStruct(2, 2) // height==2 -> single vertical door
	SetRoomPos(rSmallE, &types.Pointf{X: 10 * CellSize, Y: 0})
	rTallW := g.MakeRoomStruct(4, 12) // rBig.Height < rTallW.Height, height>=3 -> double vertical door fallback
	SetRoomPos(rTallW, &types.Pointf{X: -4 * CellSize, Y: 0})

	LinkRoom(rBig, rSmallN, 0)
	LinkRoom(rBig, rWideS, 1)
	LinkRoom(rBig, rSmallE, 2)
	LinkRoom(rBig, rTallW, 3)

	g.BuildRoomGeometry(theme, rBig)
	// Also test PlaceOpeningDoor with DoubleDoor set!
	copyCStr(decGeo.DoubleDoor[:], "DoubleWoodDoor")
	g.PlaceOpeningDoor(theme, rBig, rWideS, 1)
	g.PlaceOpeningDoor(theme, rBig, rTallW, 3)
	// CutRoomOpening invalid side
	if g.CutRoomOpening(rBig, rSmallN, -1) != -1 || g.CutRoomOpening(rBig, rSmallN, 4) != 4 {
		t.Fatal("CutRoomOpening invalid side mismatch")
	}
	// FixWallCorner with no neighbor walls (dir < 0 branch)
	g.FixWallCorner(&types.Pointf{X: -500, Y: -500})

	g.FreeRoom(rBig)
	g.FreeRoom(rSmallN)
	g.FreeRoom(rWideS)
	g.FreeRoom(rSmallE)
	g.FreeRoom(rTallW)

	// ComputeRoomDistances (kinds 1, 2/3, 4/5, default + shorter-path relaxation), RankRoomsByDistance (1 room & 7 rooms)
	g.FreeAllRooms()
	solo := g.MakeRoomStruct(4, 4)
	g.AddNewRoom(solo)
	g.ComputeRoomDistances(solo, nil, 0)
	g.RankRoomsByDistance(solo) // count == 1 branch
	g.FreeAllRooms()

	// Chain of 7 nodes with mixed kinds + shortcut edge for shorter-distance re-visit
	nodes := []*Room{
		g.MakeRoomStruct(4, 4),          // 0: room
		g.MakeHallWithLength(2, 2, 4),   // 1: hall kind 2
		g.MakeRoomStruct(4, 4),          // 2: room
		g.MakeHallWithLength(4, 2, 4),   // 3: hall kind 4
		g.MakeRoomStruct(4, 4),          // 4: room
		g.MakeRoomStruct(4, 4),          // 5: default kind 99
		g.MakeRoomStruct(4, 4),          // 6: farthest room
	}
	nodes[5].Kind = 99
	for _, n := range nodes {
		g.AddNewRoom(n)
	}
	for i := 0; i < len(nodes)-1; i++ {
		g.LinkRoomsBoth(nodes[i], nodes[i+1], 0)
	}
	// Link nodes[0] directly to nodes[4] too, and compute with a higher initial dist on nodes[4] so relaxation runs!
	nodes[4].Field220 = 1
	nodes[4].Dist = 999999
	g.ComputeRoomDistances(nodes[0], nil, 0)
	far := g.RankRoomsByDistance(nodes[0])
	if far != g.FarthestRoom() || g.LongestDist() <= 0 {
		t.Fatalf("RankRoomsByDistance mismatch: far=%p longest=%v", far, g.LongestDist())
	}
	g.FreeAllRooms()
}

func TestDifferentialLayoutConnectPrefabExitsAndChains(t *testing.T) {
	h := newDiffHost()
	g := New(h)
	theme := &Theme{GridRadius: 25, MapSize: 24 * CellSize}
	g.AllocGrid(theme)
	defer g.FreeGrid()

	// Invalid side
	if g.ConnectPrefabExit(&Prefab{}, -1, &Room{}) != 0 || g.ConnectPrefabExit(&Prefab{}, 4, &Room{}) != 0 {
		t.Fatal("ConnectPrefabExit invalid side should return 0")
	}

	// Helper to make a clean prefab + room setup
	setup := func(pPos, rPos Int2, rW, rH int32) (*Prefab, *Room) {
		clearAllRooms(g)
		pr := g.MakeRoomStruct(3, 3)
		SetRoomPos(pr, &types.Pointf{X: float32(pPos.X) * CellSize, Y: float32(pPos.Y) * CellSize})
		g.AddNewRoom(pr)
		rm := g.MakeRoomStruct(rW, rH)
		SetRoomPos(rm, &types.Pointf{X: float32(rPos.X) * CellSize, Y: float32(rPos.Y) * CellSize})
		g.AddNewRoom(rm)
		return &Prefab{Room: pr}, rm
	}

	// Direct ConnectHallVertical: absDX==0, absDX<3 (fail), dx<0 (3-seg west), dx>0 (3-seg east), overlap fail in CommitHallChain
	pf, rm := setup(Int2{0, 10}, Int2{0, -10}, 6, 6)
	if g.ConnectHallVertical(pf.Room, rm, &Int2{0, 9}, &Int2{0, -4}, 2) != 1 {
		t.Fatal("ConnectHallVertical aligned failed")
	}
	if g.ConnectHallVertical(pf.Room, rm, &Int2{0, 9}, &Int2{1, -4}, 2) != 0 {
		t.Fatal("ConnectHallVertical absDX<3 should return 0")
	}
	pf, rm = setup(Int2{5, 10}, Int2{-5, -10}, 6, 6)
	if g.ConnectHallVertical(pf.Room, rm, &Int2{5, 9}, &Int2{-2, -4}, 2) != 1 {
		t.Fatal("ConnectHallVertical dx<0 failed")
	}
	pf, rm = setup(Int2{-5, 10}, Int2{5, -10}, 6, 6)
	if g.ConnectHallVertical(pf.Room, rm, &Int2{-5, 9}, &Int2{5, -4}, 2) != 1 {
		t.Fatal("ConnectHallVertical dx>0 failed")
	}
	// CommitHallChain overlap failure (block the corridor!)
	pf, rm = setup(Int2{0, 10}, Int2{0, -10}, 6, 6)
	blocker := g.MakeRoomStruct(10, 4)
	SetRoomPos(blocker, &types.Pointf{X: -4 * CellSize, Y: 0})
	g.AddNewRoom(blocker)
	if g.ConnectHallVertical(pf.Room, rm, &Int2{0, 9}, &Int2{0, -4}, 2) != 0 {
		t.Fatal("CommitHallChain blocked should return 0")
	}

	// Direct ConnectHallHorizontal: absDY==0, absDY<3 (fail), dy<0, dy>0
	pf, rm = setup(Int2{-10, 0}, Int2{10, 0}, 6, 6)
	if g.ConnectHallHorizontal(pf.Room, rm, &Int2{-7, 0}, &Int2{10, 0}, 2) != 1 {
		t.Fatal("ConnectHallHorizontal aligned failed")
	}
	if g.ConnectHallHorizontal(pf.Room, rm, &Int2{-7, 0}, &Int2{10, 1}, 2) != 0 {
		t.Fatal("ConnectHallHorizontal absDY<3 should return 0")
	}
	pf, rm = setup(Int2{-10, 5}, Int2{10, -5}, 6, 6)
	if g.ConnectHallHorizontal(pf.Room, rm, &Int2{-7, 5}, &Int2{10, -3}, 2) != 1 {
		t.Fatal("ConnectHallHorizontal dy<0 failed")
	}
	pf, rm = setup(Int2{-10, -5}, Int2{10, 5}, 6, 6)
	if g.ConnectHallHorizontal(pf.Room, rm, &Int2{-7, -5}, &Int2{10, 5}, 2) != 1 {
		t.Fatal("ConnectHallHorizontal dy>0 failed")
	}

	// Direct ConnectHallCornerUp & ConnectHallCornerDown: guard fail, dx<=0, dx>0
	pf, rm = setup(Int2{0, 10}, Int2{-10, -6}, 5, 5)
	if g.ConnectHallCornerUp(pf.Room, rm, &Int2{0, 9}, &Int2{-5, 9}, 2) != 0 {
		t.Fatal("ConnectHallCornerUp guard should return 0")
	}
	if g.ConnectHallCornerUp(pf.Room, rm, &Int2{0, 9}, &Int2{-5, -4}, 2) != 1 {
		t.Fatal("ConnectHallCornerUp dx<=0 failed")
	}
	pf, rm = setup(Int2{0, 10}, Int2{6, -6}, 5, 5)
	if g.ConnectHallCornerUp(pf.Room, rm, &Int2{0, 9}, &Int2{6, -4}, 2) != 1 {
		t.Fatal("ConnectHallCornerUp dx>0 failed")
	}
	pf, rm = setup(Int2{0, -10}, Int2{-10, 4}, 5, 5)
	if g.ConnectHallCornerDown(pf.Room, rm, &Int2{0, -7}, &Int2{-5, -7}, 2) != 0 {
		t.Fatal("ConnectHallCornerDown guard should return 0")
	}
	if g.ConnectHallCornerDown(pf.Room, rm, &Int2{0, -7}, &Int2{-5, 5}, 2) != 1 {
		t.Fatal("ConnectHallCornerDown dx<=0 failed")
	}
	pf, rm = setup(Int2{0, -10}, Int2{6, 4}, 5, 5)
	if g.ConnectHallCornerDown(pf.Room, rm, &Int2{0, -7}, &Int2{6, 5}, 2) != 1 {
		t.Fatal("ConnectHallCornerDown dx>0 failed")
	}

	// ConnectPrefabExit all 4 sides:
	// - Side 0: straight connect, corner-up left, corner-up right, vSpan<0 fail, all-blocked fail
	pf, rm = setup(Int2{0, 10}, Int2{0, -6}, 5, 5)
	pf.Exits[0] = PrefabExit{X: 0, Y: 9, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 0, rm) != 1 {
		t.Fatal("side 0 straight connect failed")
	}
	// Side 0: block bottom of room so vertical fails & wraps, corner-up succeeds on left edge (dst.X = room.GridPos.X)
	pf, rm = setup(Int2{0, 10}, Int2{6, -6}, 5, 5)
	pf.Exits[0] = PrefabExit{X: 0, Y: 9, Cnt: 2, Present: 1}
	blk := g.MakeRoomStruct(5, 2)
	SetRoomPos(blk, &types.Pointf{X: 6 * CellSize, Y: -1 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 0, rm) != 1 {
		t.Fatal("side 0 corner-up left failed")
	}
	// Side 0: room to the left with bottom blocked + left edge blocked so right edge (dst.X += Width-1) succeeds!
	pf, rm = setup(Int2{0, 10}, Int2{-10, -6}, 5, 5)
	pf.Exits[0] = PrefabExit{X: 0, Y: 9, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(5, 2)
	SetRoomPos(blk, &types.Pointf{X: -10 * CellSize, Y: -1 * CellSize})
	g.AddNewRoom(blk)
	blkL := g.MakeRoomStruct(2, 5)
	SetRoomPos(blkL, &types.Pointf{X: -12 * CellSize, Y: -6 * CellSize})
	g.AddNewRoom(blkL)
	if g.ConnectPrefabExit(pf, 0, rm) != 1 {
		t.Fatal("side 0 corner-up right failed")
	}
	// Side 0: vSpan < 0 -> returns 0; and all-blocked -> returns 0
	pf, rm = setup(Int2{0, 10}, Int2{0, -6}, 1, 1)
	pf.Exits[0] = PrefabExit{X: 0, Y: 9, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 0, rm) != 0 {
		t.Fatal("side 0 narrow room should return 0")
	}
	pf, rm = setup(Int2{0, 10}, Int2{0, -6}, 5, 5)
	pf.Exits[0] = PrefabExit{X: 0, Y: 9, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(20, 4)
	SetRoomPos(blk, &types.Pointf{X: -10 * CellSize, Y: 2 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 0, rm) != 0 {
		t.Fatal("side 0 blocked should return 0")
	}

	// - Side 1: straight connect, corner-down left, corner-down right, vSpan<0, all-blocked
	pf, rm = setup(Int2{0, -10}, Int2{0, 4}, 5, 5)
	pf.Exits[1] = PrefabExit{X: 0, Y: -7, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 1, rm) != 1 {
		t.Fatal("side 1 straight failed")
	}
	pf, rm = setup(Int2{0, -10}, Int2{6, 4}, 5, 5)
	pf.Exits[1] = PrefabExit{X: 0, Y: -7, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(5, 2)
	SetRoomPos(blk, &types.Pointf{X: 6 * CellSize, Y: 2 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 1, rm) != 1 {
		t.Fatal("side 1 corner-down left failed")
	}
	pf, rm = setup(Int2{0, -10}, Int2{-10, 4}, 5, 5)
	pf.Exits[1] = PrefabExit{X: 0, Y: -7, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(5, 2)
	SetRoomPos(blk, &types.Pointf{X: -10 * CellSize, Y: 2 * CellSize})
	g.AddNewRoom(blk)
	blkL = g.MakeRoomStruct(2, 5)
	SetRoomPos(blkL, &types.Pointf{X: -12 * CellSize, Y: 4 * CellSize})
	g.AddNewRoom(blkL)
	if g.ConnectPrefabExit(pf, 1, rm) != 1 {
		t.Fatal("side 1 corner-down right failed")
	}
	pf, rm = setup(Int2{0, -10}, Int2{0, 4}, 1, 1)
	pf.Exits[1] = PrefabExit{X: 0, Y: -7, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 1, rm) != 0 {
		t.Fatal("side 1 narrow room should return 0")
	}
	pf, rm = setup(Int2{0, -10}, Int2{0, 6}, 5, 5)
	pf.Exits[1] = PrefabExit{X: 0, Y: -7, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(20, 4)
	SetRoomPos(blk, &types.Pointf{X: -10 * CellSize, Y: -2 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 1, rm) != 0 {
		t.Fatal("side 1 blocked should return 0")
	}

	// - Side 2: straight connect, corner-up (top of room), corner-down (bottom of room), hSpan<0, all-blocked
	pf, rm = setup(Int2{-10, 0}, Int2{4, 0}, 5, 5)
	pf.Exits[2] = PrefabExit{X: -7, Y: 0, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 2, rm) != 1 {
		t.Fatal("side 2 straight failed")
	}
	// Block west edge of room; room south of exit so ConnectHallCornerUp(room, prefab, &dst, &exitPt) succeeds!
	pf, rm = setup(Int2{-10, -8}, Int2{4, 4}, 5, 5)
	pf.Exits[2] = PrefabExit{X: -7, Y: -6, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(2, 5)
	SetRoomPos(blk, &types.Pointf{X: 2 * CellSize, Y: 4 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 2, rm) != 1 {
		t.Fatal("side 2 corner-up failed")
	}
	// Room north of exit so ConnectHallCornerDown(room, prefab, &dst, &exitPt) succeeds!
	pf, rm = setup(Int2{-10, 6}, Int2{4, -8}, 5, 5)
	pf.Exits[2] = PrefabExit{X: -7, Y: 6, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(2, 5)
	SetRoomPos(blk, &types.Pointf{X: 2 * CellSize, Y: -8 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 2, rm) != 1 {
		t.Fatal("side 2 corner-down failed")
	}
	pf, rm = setup(Int2{-10, 0}, Int2{4, 0}, 1, 1)
	pf.Exits[2] = PrefabExit{X: -7, Y: 0, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 2, rm) != 0 {
		t.Fatal("side 2 narrow room should return 0")
	}
	pf, rm = setup(Int2{-10, 0}, Int2{4, 0}, 5, 5)
	pf.Exits[2] = PrefabExit{X: -7, Y: 0, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(2, 20)
	SetRoomPos(blk, &types.Pointf{X: -4 * CellSize, Y: -10 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 2, rm) != 0 {
		t.Fatal("side 2 blocked should return 0")
	}

	// - Side 3: straight connect, corner-up, corner-down, hSpan<0, all-blocked
	pf, rm = setup(Int2{10, 0}, Int2{-8, 0}, 5, 5)
	pf.Exits[3] = PrefabExit{X: 10, Y: 0, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 3, rm) != 1 {
		t.Fatal("side 3 straight failed")
	}
	pf, rm = setup(Int2{10, -8}, Int2{-8, 4}, 5, 5)
	pf.Exits[3] = PrefabExit{X: 10, Y: -6, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(2, 5)
	SetRoomPos(blk, &types.Pointf{X: -3 * CellSize, Y: 4 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 3, rm) != 1 {
		t.Fatal("side 3 corner-up failed")
	}
	pf, rm = setup(Int2{10, 6}, Int2{-8, -8}, 5, 5)
	pf.Exits[3] = PrefabExit{X: 10, Y: 6, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(2, 5)
	SetRoomPos(blk, &types.Pointf{X: -3 * CellSize, Y: -8 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 3, rm) != 1 {
		t.Fatal("side 3 corner-down failed")
	}
	pf, rm = setup(Int2{10, 0}, Int2{-8, 0}, 1, 1)
	pf.Exits[3] = PrefabExit{X: 10, Y: 0, Cnt: 2, Present: 1}
	if g.ConnectPrefabExit(pf, 3, rm) != 0 {
		t.Fatal("side 3 narrow room should return 0")
	}
	pf, rm = setup(Int2{10, 0}, Int2{-8, 0}, 5, 5)
	pf.Exits[3] = PrefabExit{X: 10, Y: 0, Cnt: 2, Present: 1}
	blk = g.MakeRoomStruct(2, 20)
	SetRoomPos(blk, &types.Pointf{X: 4 * CellSize, Y: -10 * CellSize})
	g.AddNewRoom(blk)
	if g.ConnectPrefabExit(pf, 3, rm) != 0 {
		t.Fatal("side 3 blocked should return 0")
	}
	g.FreeAllRooms()
}
