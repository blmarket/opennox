package mapgen

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
)

func TestDifferentialGridAllocAndRooms(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// AllocBuffer success & OOM
	if g.AllocBuffer() != 1 || *g.s.ScratchBuffer == 0 {
		t.Fatal("AllocBuffer failed")
	}
	g.FreeBuffer()

	h.allocCount = 0
	h.failAllocAt = 1
	if g.AllocBuffer() != 0 {
		t.Fatal("AllocBuffer should fail on OOM")
	}
	h.failAllocAt = 0

	// AllocGrid OOM on rows pointer and on a row allocation
	theme := &Theme{GridRadius: 5, MapSize: 4 * CellSize}
	h.allocCount = 0
	h.failAllocAt = 1
	if g.AllocGrid(theme) != 0 {
		t.Fatal("AllocGrid should fail when grid pointer allocation returns nil")
	}
	g.FreeGrid() // nil grid safe
	h.allocCount = 0
	h.failAllocAt = 2
	if g.AllocGrid(theme) != 0 {
		t.Fatal("AllocGrid should fail when row allocation returns nil")
	}
	h.failAllocAt = 0

	if g.AllocGrid(theme) != 1 {
		t.Fatal("AllocGrid failed")
	}
	defer g.FreeGrid()

	// NextRoom(nil), MakeRoomStruct OOM & ok
	if NextRoom(nil) != nil {
		t.Fatal("NextRoom(nil) != nil")
	}
	h.allocCount = 0
	h.failAllocAt = 1
	if g.MakeRoomStruct(3, 3) != nil {
		t.Fatal("MakeRoomStruct should return nil on OOM")
	}
	h.failAllocAt = 0

	// AddNewRoom, TopRoom, NextRoom, MarkRoomCells, RoomAt, RoomOverlaps, ClearRoomCells, RemoveRoom
	r1 := g.MakeRoomStruct(3, 3)
	SetRoomPos(r1, &types.Pointf{X: 0, Y: 0})
	r2 := g.MakeRoomStruct(3, 3)
	SetRoomPos(r2, &types.Pointf{X: 1 * CellSize, Y: 1 * CellSize})
	r3 := g.MakeRoomStruct(2, 2)
	SetRoomPos(r3, &types.Pointf{X: -3 * CellSize, Y: -3 * CellSize})

	g.AddNewRoom(r1)
	if g.TopRoom() != r1 {
		t.Fatal("TopRoom != r1")
	}
	if g.RoomAt(&Int2{X: 0, Y: 0}) != r1 {
		t.Fatal("RoomAt(0,0) != r1")
	}
	if g.RoomAt(&Int2{X: 99, Y: 99}) != nil {
		t.Fatal("out-of-bounds RoomAt != nil")
	}
	if g.RoomOverlaps(r2) != r1 {
		t.Fatal("r2 should overlap r1")
	}
	if g.RoomOverlaps(r3) != nil {
		t.Fatal("r3 should not overlap r1")
	}

	// Negative width roomExercises roomCells width < 0 clamp
	negW := g.MakeRoomStruct(-2, 2)
	SetRoomPos(negW, &types.Pointf{X: -4 * CellSize, Y: 0})
	g.MarkRoomCells(negW)
	if g.RoomAt(&Int2{X: -4, Y: 0}) != negW {
		t.Fatal("negative width MarkRoomCells did not clamp width to 1")
	}
	g.ClearRoomCells(negW)
	g.FreeRoom(negW)

	// SeparateRoom: push r2 away from r1 (succeeds)
	if g.SeparateRoom(r2, r1) != 1 {
		t.Fatal("SeparateRoom should separate r2 from r1")
	}
	if g.RoomOverlaps(r2) != nil {
		t.Fatal("r2 still overlaps after SeparateRoom")
	}
	// SeparateRoom on all 4 minimum-distance sides (0: +Y, 1: -Y, 2: +X, 3: -X)
	// block at (0,0) size 4x4:
	g.ClearRoomCells(r1)
	block := g.MakeRoomStruct(4, 4)
	SetRoomPos(block, &types.Pointf{X: 0, Y: 0})
	g.MarkRoomCells(block)
	// Test each side preference
	cases := []types.Pointf{
		{X: 1 * CellSize, Y: 3 * CellSize},  // +Y smallest (side 0)
		{X: 1 * CellSize, Y: -2 * CellSize}, // -Y smallest (side 1)
		{X: 3 * CellSize, Y: 1 * CellSize},  // +X smallest (side 2)
		{X: -2 * CellSize, Y: 1 * CellSize}, // -X smallest (side 3)
	}
	for i, pos := range cases {
		probe := g.MakeRoomStruct(3, 3)
		SetRoomPos(probe, &pos)
		if g.SeparateRoom(probe, block) != 1 {
			t.Fatalf("SeparateRoom case %d failed", i)
		}
		g.FreeRoom(probe)
	}
	// SeparateRoom failing after 25 iterations (two adjacent blocks ping-ponging trapped room)
	bLeft := g.MakeRoomStruct(5, 11)
	SetRoomPos(bLeft, &types.Pointf{X: -5 * CellSize, Y: -5 * CellSize})
	g.MarkRoomCells(bLeft)
	bRight := g.MakeRoomStruct(6, 11)
	SetRoomPos(bRight, &types.Pointf{X: 0, Y: -5 * CellSize})
	g.MarkRoomCells(bRight)
	trapped := g.MakeRoomStruct(2, 2)
	SetRoomPos(trapped, &types.Pointf{X: -1 * CellSize, Y: 0})
	if g.SeparateRoom(trapped, bLeft) != 0 {
		t.Fatal("SeparateRoom should return 0 when ping-ponging between blocks")
	}
	g.ClearRoomCells(bLeft)
	g.ClearRoomCells(bRight)
	g.FreeRoom(bLeft)
	g.FreeRoom(bRight)
	g.FreeRoom(trapped)
	g.FreeRoom(block)

	// Room list manipulation: r1 -> r2 -> r3, remove middle, remove head, remove tail, FreeAllRooms
	g.AddNewRoom(r2)
	g.AddNewRoom(r3)
	if NextRoom(r3) != r2 || NextRoom(r2) != r1 {
		t.Fatal("unexpected room list order")
	}
	g.RemoveRoom(r2) // middle
	if NextRoom(r3) != r1 || r1.Prev != r3 {
		t.Fatal("RemoveRoom middle failed")
	}
	g.RemoveRoom(r3) // head
	if g.TopRoom() != r1 {
		t.Fatal("RemoveRoom head failed")
	}
	g.FreeRoom(r2)
	g.FreeRoom(r3)

	// RoomFitsTheme and RoomFitsAndClear
	fitRoom := g.MakeRoomStruct(2, 2)
	SetRoomPos(fitRoom, &types.Pointf{X: -3 * CellSize, Y: -3 * CellSize})
	if RoomFitsTheme(theme, fitRoom) != 1 || g.RoomFitsAndClear(theme, fitRoom) != 1 {
		t.Fatal("expected fitRoom to fit and be clear")
	}
	SetRoomPos(fitRoom, &types.Pointf{X: 10 * CellSize, Y: 0})
	if RoomFitsTheme(theme, fitRoom) != 0 || g.RoomFitsAndClear(theme, fitRoom) != 0 {
		t.Fatal("expected out-of-bounds fitRoom to fail")
	}
	g.FreeRoom(fitRoom)

	// Links: HasRoomLink, LinkRoom (up to 8 + overflow), LinkRoomsBoth
	hall := g.MakeRoomStruct(2, 2)
	hall.Kind = 2
	other := g.MakeRoomStruct(2, 2)
	if HasRoomLink(r1, 0) != 0 {
		t.Fatal("empty side should not have room link")
	}
	LinkRoom(r1, hall, 0)
	if HasRoomLink(r1, 0) != 0 {
		t.Fatal("hall link should not count as room link")
	}
	LinkRoom(r1, other, 0)
	if HasRoomLink(r1, 0) != 1 {
		t.Fatal("expected HasRoomLink == 1")
	}
	for i := 0; i < 6; i++ {
		if LinkRoom(r1, other, 0) != 1 {
			t.Fatalf("LinkRoom %d should succeed", i)
		}
	}
	if LinkRoom(r1, other, 0) != 0 {
		t.Fatal("9th LinkRoom should fail")
	}
	g.LinkRoomsBoth(hall, other, 2)
	if hall.LinksCnt[2] != 1 || other.LinksCnt[3] != 1 {
		t.Fatal("LinkRoomsBoth mismatch")
	}
	g.FreeRoom(hall)
	g.FreeRoom(other)

	// PrepareRoom with UseDoors=0 and UseDoors=1
	theme.MidRoomSize = 6
	theme.RoomVariance = 1
	theme.UseDoors = 0
	pr0 := g.PrepareRoom(theme)
	if pr0 == nil || pr0.Width < 5 || pr0.Height < 5 {
		t.Fatalf("PrepareRoom(UseDoors=0) invalid: %+v", pr0)
	}
	g.FreeRoom(pr0)
	theme.UseDoors = 1
	pr1 := g.PrepareRoom(theme)
	if pr1 == nil || pr1.Width < 5 || pr1.Height < 5 {
		t.Fatalf("PrepareRoom(UseDoors=1) invalid: %+v", pr1)
	}
	g.FreeRoom(pr1)

	// FreeAllRooms (including rooms with Objs)
	g.AddRoomObj(r1, &types.Pointf{X: 1, Y: 1}, 5, 5)
	g.FreeAllRooms()
	if g.TopRoom() != nil {
		t.Fatal("TopRoom should be nil after FreeAllRooms")
	}
}

func TestDifferentialGridRoomObjsDirectionsAndDecor(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// IsHallOppositeSide all kinds + default
	for _, tc := range []struct {
		kind uint32
		side int32
		want int32
	}{
		{1, 0, 0}, {2, 1, 1}, {2, 0, 0}, {3, 0, 1}, {4, 3, 1}, {5, 2, 1}, {99, 0, 0},
	} {
		r := &Room{Kind: tc.kind}
		if got := IsHallOppositeSide(r, tc.side); got != tc.want {
			t.Fatalf("IsHallOppositeSide(kind=%d, side=%d) = %d, want %d", tc.kind, tc.side, got, tc.want)
		}
	}

	// RoomAlignX/Y/RevX/RevY
	a := g.MakeRoomStruct(8, 8)
	SetRoomPos(a, &types.Pointf{X: 100, Y: 200})
	b := g.MakeRoomStruct(2, 2)
	SetRoomPos(b, &types.Pointf{X: 50, Y: 60})
	h.randSeq = []int{0, 0, 0, 0}
	h.randIdx = 0
	if g.RoomAlignX(a, b) != 100 || g.RoomAlignY(a, b) != 200 || g.RoomAlignRevX(a, b) != 50 || g.RoomAlignRevY(a, b) != 60 {
		t.Fatal("RoomAlign* unexpected values")
	}
	h.randSeq = nil

	// AddRoomObj (including OOM), ClearPrefabRoomObjs, RoomObjFits, RoomObjOverlaps, SampleRoom, PointInRoomObjs
	h.allocCount = 0
	h.failAllocAt = 1
	if g.AddRoomObj(a, &types.Pointf{}, 1, 1) != nil {
		t.Fatal("AddRoomObj should return nil on OOM")
	}
	h.failAllocAt = 0

	o1 := g.AddRoomObj(a, &types.Pointf{X: 110, Y: 210}, 20, 20)
	o1.Kind = 1
	o2 := g.AddRoomObj(a, &types.Pointf{X: 150, Y: 250}, 20, 20)
	o2.Kind = 0
	o3 := g.AddRoomObj(a, &types.Pointf{X: 115, Y: 215}, 20, 20)
	o3.Kind = 1

	if RoomObjFits(a, o1) != 1 {
		t.Fatal("o1 should fit inside a")
	}
	outside := &RoomObj{Min: types.Pointf{X: 0, Y: 0}, Max: types.Pointf{X: 10, Y: 10}}
	if RoomObjFits(a, outside) != 0 {
		t.Fatal("outside should not fit")
	}
	if RoomObjOverlaps(a, o1) != o3 {
		t.Fatalf("o1 should overlap o3, got %p", RoomObjOverlaps(a, o1))
	}
	if RoomObjOverlaps(a, o2) != nil {
		t.Fatal("o2 should not overlap anything")
	}
	if PointInRoomObjs(a, &types.Pointf{X: 120, Y: 220}) != 1 {
		t.Fatal("point inside o1 should be detected")
	}
	if PointInRoomObjs(a, &types.Pointf{X: 300, Y: 300}) != 0 {
		t.Fatal("point outside all objs should return 0")
	}

	g.ClearPrefabRoomObjs(a) // removes o3 (head, kind=1) and o1 (tail, kind=1), keeps o2 (kind=0)
	if a.Objs != o2 || o2.Next != nil {
		t.Fatal("ClearPrefabRoomObjs did not retain only kind==0")
	}

	// SampleRoom failure when entire room is covered by a RoomObj
	fullRoom := g.MakeRoomStruct(2, 2)
	SetRoomPos(fullRoom, &types.Pointf{X: 0, Y: 0})
	g.AddRoomObj(fullRoom, &types.Pointf{X: -100, Y: -100}, 500, 500)
	var samplePt types.Pointf
	if g.SampleRoom(fullRoom, 1.0, &samplePt) != 0 {
		t.Fatal("SampleRoom should fail when fully covered")
	}
	g.FreeRoom(fullRoom)
	g.FreeRoom(a)
	g.FreeRoom(b)

	// IsHall, HallToDir, OppositeDir, TurnRightDir, TurnLeftDir, FloatNear
	if IsHall(&Room{Kind: 1}) != 0 || IsHall(&Room{Kind: 2}) != 1 || IsHall(&Room{Kind: 5}) != 1 {
		t.Fatal("IsHall mismatch")
	}
	if HallToDir(2) != 0 || HallToDir(3) != 1 || HallToDir(4) != 2 || HallToDir(5) != 3 || HallToDir(9) != 0 {
		t.Fatal("HallToDir mismatch")
	}
	if g.OppositeDir(0) != 1 || g.OppositeDir(1) != 0 || g.OppositeDir(2) != 3 || g.OppositeDir(3) != 2 || g.OppositeDir(-1) != 0 || g.OppositeDir(9) != 0 {
		t.Fatal("OppositeDir mismatch")
	}
	if TurnRightDir(2) != 3 || TurnRightDir(3) != 2 || TurnRightDir(4) != 0 || TurnRightDir(5) != 1 {
		t.Fatal("TurnRightDir mismatch")
	}
	if g.TurnLeftDir(2) != 2 || g.TurnLeftDir(3) != 3 || g.TurnLeftDir(4) != 1 || g.TurnLeftDir(5) != 0 {
		t.Fatal("TurnLeftDir mismatch")
	}
	if g.FloatNear(1.0, 1.0001) != 1 || g.FloatNear(1.0, 2.0) != 0 {
		t.Fatal("FloatNear mismatch")
	}

	// Decor settings, constraints, limits, PickDecor, PickBackdropDecor, PickWallFloor
	d1 := &Decor{OccurConstraint: 0, Frequency: 100, RoomSizeMin: 2, RoomSizeMax: 10, OccurLimit: 2}
	d2 := &Decor{OccurConstraint: 0x1E, Frequency: 50, RoomSizeMin: 2, RoomSizeMax: 10, OccurLimit: 1}
	d3 := &Decor{OccurConstraint: 0x04, Frequency: 50, RoomSizeMin: 2, RoomSizeMax: 10, OccurLimit: 1}
	d1.Next = d2
	d2.Next = d3
	grp := DecorGroup{Head: ptrU32(unsafe.Pointer(d1)), Count: 3}
	if CheckDecorSettings(&grp) != 1 {
		t.Fatal("CheckDecorSettings should pass")
	}
	emptyGrp := DecorGroup{}
	if CheckDecorSettings(&emptyGrp) != 0 {
		t.Fatal("empty DecorGroup should fail CheckDecorSettings")
	}

	// DecorCheckLimit: lim==0, lim>1, lim==1 middle, lim==1 head, lim==1 sole element
	dZero := &Decor{OccurLimit: 0}
	if DecorCheckLimit(&grp, dZero) != 0 {
		t.Fatal("lim==0 should return 0")
	}
	if DecorCheckLimit(&grp, d1) != 1 {
		t.Fatal("d1 lim 2->1 should return 1")
	}
	DecorCheckLimit(&grp, d2) // middle element exhausted -> moved to tail
	if d2.Field66 != 1 || d2.Next != nil {
		t.Fatal("d2 should be exhausted at tail")
	}
	DecorCheckLimit(&grp, d1) // head element exhausted -> moved to tail
	if d1.Field66 != 1 || d1.Next != nil {
		t.Fatal("d1 should be exhausted at tail")
	}
	sole := &Decor{OccurLimit: 1, Frequency: 10, OccurConstraint: 2}
	soleGrp := DecorGroup{Head: ptrU32(unsafe.Pointer(sole)), Count: 1}
	soleGrp.Freqs[1] = 10
	DecorCheckLimit(&soleGrp, sole)
	if soleGrp.Head != ptrU32(unsafe.Pointer(sole)) || sole.Field66 != 1 {
		t.Fatal("sole DecorCheckLimit failed")
	}

	// PickDecor across all 6 Field364 buckets, total<=0, d==nil retry, and 100-iteration fail
	okD := &Decor{OccurConstraint: 0, Frequency: 10, RoomSizeMin: 2, RoomSizeMax: 10}
	pickGrp := DecorGroup{Head: ptrU32(unsafe.Pointer(okD)), Count: 1}
	CheckDecorSettings(&pickGrp)
	for _, f364 := range []uint32{1, 2, 4, 8, 0x10, 0x20} {
		rm := &Room{Width: 5, Height: 5, Field364: f364}
		if got := g.PickDecor(rm, &pickGrp); got != okD {
			t.Fatalf("PickDecor(Field364=%#x) = %v", f364, got)
		}
	}
	// total <= 0
	zeroFreqGrp := DecorGroup{Head: ptrU32(unsafe.Pointer(okD)), Count: 1}
	if g.PickDecor(&Room{Width: 5, Height: 5, Field364: 1}, &zeroFreqGrp) != nil {
		t.Fatal("PickDecor with total==0 should return nil")
	}
	// d == nil continue path: group.Freqs[0] = 100 > okD.Frequency (10), first draw high -> roll > 10 -> d==nil, second draw 0 -> picks okD
	pickGrp.Freqs[0] = 100
	h.randSeq = []int{0x7fff, 0}
	h.randIdx = 0
	if got := g.PickDecor(&Room{Width: 5, Height: 5, Field364: 1}, &pickGrp); got != okD {
		t.Fatalf("PickDecor retry after d==nil failed: %v", got)
	}
	h.randSeq = nil
	// 100-iteration failure when room doesn't fit
	pickGrp.Freqs[0] = 10
	if got := g.PickDecor(&Room{Width: 99, Height: 99, Field364: 1}, &pickGrp); got != nil {
		t.Fatalf("PickDecor unfitting room should return nil after 100 tries, got %v", got)
	}

	// PickBackdropDecor
	var th Theme
	th.Decor[3] = pickGrp
	rm := &Room{Width: 5, Height: 5, Field364: 1}
	if g.PickBackdropDecor(&th, rm) != okD || rm.Decor != okD {
		t.Fatal("PickBackdropDecor failed")
	}

	// PickWallFloor (n == 0 and n > 0)
	wf1 := &WallFloor{}
	wf2 := &WallFloor{}
	wf1.Next = wf2
	dWF := &Decor{WallFloor: wf1, WallFloorCnt: 2}
	h.randSeq = []int{0, 0x7fff}
	h.randIdx = 0
	if g.PickWallFloor(dWF) != wf1 {
		t.Fatal("PickWallFloor(0) != wf1")
	}
	if g.PickWallFloor(dWF) != wf2 {
		t.Fatal("PickWallFloor(1) != wf2")
	}

	// HallBranchChoice all branches
	g.s.Theme.HallBranchRate = 50
	g.s.Theme.HallRoomRate = 50
	if g.HallBranchChoice(&Room{Kind: 2, Width: 5, Height: 3}) != 1 {
		t.Fatal("vertical wide hall should return 1")
	}
	if g.HallBranchChoice(&Room{Kind: 4, Width: 3, Height: 5}) != 1 {
		t.Fatal("horizontal tall hall should return 1")
	}
	tallHall := &Room{Kind: 2, Width: 2, Height: 6}
	h.randSeq = []int{0, 0} // <= HallBranchRate (50) -> 32
	h.randIdx = 0
	if g.HallBranchChoice(tallHall) != 32 {
		t.Fatal("expected HallBranchChoice == 32")
	}
	h.randSeq = []int{0x7fff, 0} // > branchRate, <= roomRate -> 1
	h.randIdx = 0
	if g.HallBranchChoice(tallHall) != 1 {
		t.Fatal("expected HallBranchChoice == 1")
	}
	h.randSeq = []int{0x7fff, 0x7fff, 0x7fff} // > branch, > room, >= 50 -> 4
	h.randIdx = 0
	if g.HallBranchChoice(tallHall) != 4 {
		t.Fatal("expected HallBranchChoice == 4")
	}
	h.randSeq = []int{0x7fff, 0x7fff, 0} // > branch, > room, < 50 -> 2
	h.randIdx = 0
	if g.HallBranchChoice(tallHall) != 2 {
		t.Fatal("expected HallBranchChoice == 2")
	}
}
