package mapio

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialPendingTilesAndMerge(t *testing.T) {
	t.Run("AllocPendingTile_oom_and_slots", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)

		// First Calloc fails -> nil.
		h.callocFailAt = 1
		if got := m.AllocPendingTile(1, 2, 1); got != nil {
			t.Fatalf("expected nil on item OOM, got %+v", got)
		}

		// Second Calloc fails -> frees item and returns nil.
		h.callocCalls = 0
		h.callocFailAt = 2
		h.freedPtrs = nil
		if got := m.AllocPendingTile(1, 2, 1); got != nil {
			t.Fatalf("expected nil on tile OOM, got %+v", got)
		}
		if len(h.freedPtrs) != 1 {
			t.Fatalf("expected 1 Free call, got %d", len(h.freedPtrs))
		}

		// Normal allocations: slot 1 then slot 2 (tests old == nil and old != nil).
		h.callocFailAt = 0
		t1 := m.AllocPendingTile(2, 3, 1)
		if t1 == nil || t1.X != 2*46+23 || t1.Y != 3*46 || h.pendingTileN != 1 {
			t.Fatalf("slot 1 mismatch: %+v n=%d", t1, h.pendingTileN)
		}
		t2 := m.AllocPendingTile(4, 5, 2)
		if t2 == nil || t2.X != 4*46 || t2.Y != 5*46+23 || t2.Next != t1 || t1.Prev != t2 || h.pendingTileN != 2 {
			t.Fatalf("slot 2 mismatch: %+v n=%d", t2, h.pendingTileN)
		}
	})

	t.Run("MergePendingTiles_transparent_and_subtiles", func(t *testing.T) {
		h := newDiffHost()
		h.tileDefs = []string{"Grass", "TransparentFloor", "Stone"}
		h.tileInitSnap[0] = 0xAA
		m := New(h)

		item1 := m.AllocPendingTile(1, 1, 1)
		item1.Tile.Image = 1 // TransparentFloor => skipped by TilePaintAt, subtiles still painted
		item1.Tile.Variation = 2
		item1.Tile.Next = &Tile{Image: 2, Variation: 3, Field8: 4, Field12: 5}

		item2 := m.AllocPendingTile(2, 2, 2)
		item2.Tile.Image = 0 // Grass => painted
		item2.Tile.Variation = 7

		if res := m.MergePendingTiles(10, 20); res != 1 {
			t.Fatalf("MergePendingTiles = %d, want 1", res)
		}
		if h.transFloorIdx != 1 {
			t.Fatalf("transFloorIdx = %d, want 1", h.transFloorIdx)
		}
		if len(h.tileInitRest) != 1 || h.tileInitRest[0][0] != 0xAA {
			t.Fatalf("snapshot not restored: %+v", h.tileInitRest)
		}
		// Expect 2 paints: item2 main tile (Grass) + item1 subtile (Stone).
		if len(h.paints) != 2 {
			t.Fatalf("paints len = %d, want 2: %+v", len(h.paints), h.paints)
		}
		if h.paints[0].subtile || h.paints[0].img != 0 || h.paints[0].x != 10+2*46 || h.paints[0].y != 20+2*46+23 {
			t.Fatalf("paint[0] mismatch: %+v", h.paints[0])
		}
		if !h.paints[1].subtile || h.paints[1].img != 2 || h.paints[1].b3 != 4 || h.paints[1].b4 != 5 {
			t.Fatalf("paint[1] mismatch: %+v", h.paints[1])
		}
	})
}

func TestDifferentialPendingWallsAndMerge(t *testing.T) {
	t.Run("AllocPendingWall_GetPendingWall_and_MergePendingWalls", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)

		// Empty merge returns 1.
		if res := m.MergePendingWalls(0, 0); res != 1 {
			t.Fatalf("empty MergePendingWalls = %d", res)
		}

		// Alloc OOM returns nil.
		h.callocFailAt = 1
		if got := m.AllocPendingWall(1, 2); got != nil {
			t.Fatalf("expected nil on OOM, got %v", got)
		}
		h.callocFailAt = 0

		// Allocate two pending walls (tests head == nil and head != nil).
		n1 := m.AllocPendingWall(2, 3)
		n2 := m.AllocPendingWall(4, 5)
		if m.GetPendingWall(2, 3) != n1 || m.GetPendingWall(4, 5) != n2 || m.GetPendingWall(9, 9) != nil {
			t.Fatal("GetPendingWall lookup mismatch")
		}

		// Configure n1 (merges onto existing wall with combine enabled + existing secret + incoming secret + breakable + window + hiBit + variation clamp).
		oldSec := new(server.SecretWallData)
		newSec := new(server.SecretWallData)
		existing := &server.Wall{X5: 3, Y6: 4, Dir0: 0x01, Flags4: 4, Data: unsafe.Pointer(oldSec)}
		h.addWall(existing)
		w1 := (*server.Wall)(n1.Value)
		w1.Dir0 = 0x02
		w1.Tile1 = 5
		w1.Field2 = 99 // >= WallMaxVariation (4) => reset to 0
		w1.Health7 = 30
		w1.Flags4 = 0x80 | 4 | 8 | 0x40
		w1.Data = unsafe.Pointer(newSec)

		// Configure n2 (creates new wall at (5,6)).
		w2 := (*server.Wall)(n2.Value)
		w2.Dir0 = 0x03
		w2.Tile1 = 6
		w2.Field2 = 1
		w2.Health7 = 40

		h.wallMergeCombine = true
		if res := m.MergePendingWalls(23, 23); res != 1 {
			t.Fatalf("MergePendingWalls = %d", res)
		}
		if existing.Dir0 != 0x03 || existing.Field2 != 0 || existing.Health7 != 30 || existing.Flags4 != (0x80|4|8|0x40) || existing.Data != unsafe.Pointer(newSec) {
			t.Fatalf("merged existing wall mismatch: %+v", *existing)
		}
		if len(h.secretFreed) != 1 || h.secretFreed[0] != unsafe.Pointer(oldSec) {
			t.Fatalf("expected old secret freed, got %+v", h.secretFreed)
		}
		if len(h.secretBlocks) != 1 || h.secretBlocks[0] != newSec {
			t.Fatalf("expected new secret blocked, got %+v", h.secretBlocks)
		}
		if len(h.breakableAdded) != 1 {
			t.Fatalf("expected breakable added once, got %d", len(h.breakableAdded))
		}
		created := h.GetWallAtGrid(5, 6)
		if created == nil || created.Dir0 != 0x03 || created.Tile1 != 6 || created.Field2 != 1 {
			t.Fatalf("created wall mismatch: %+v", created)
		}

		// Merge again with combine disabled (overwrites Dir0, dst already has flag 8 so breakable not re-added).
		h.wallMergeCombine = false
		w1.Dir0 = 0x07
		if res := m.MergePendingWalls(23, 23); res != 1 {
			t.Fatalf("second MergePendingWalls = %d", res)
		}
		if existing.Dir0 != 0x07 || len(h.breakableAdded) != 1 {
			t.Fatalf("overwrite dir/breakable mismatch: dir=%d breakables=%d", existing.Dir0, len(h.breakableAdded))
		}

		// CreateWallAtGrid failure returns 0.
		h.createWallFail = true
		if res := m.MergePendingWalls(230, 230); res != 0 {
			t.Fatalf("expected 0 when CreateWallAtGrid fails, got %d", res)
		}
	})
}

func TestDifferentialPendingWaypointsAndMerge(t *testing.T) {
	h := newDiffHost()
	m := New(h)

	// Node OOM.
	h.callocFailAt = 1
	if got := m.AllocPendingWaypoint(1, 10, 20); got != nil {
		t.Fatalf("expected nil on node OOM, got %v", got)
	}
	h.callocFailAt = 0

	// Waypoint node alloc failure -> frees DblLinkedList and returns nil.
	h.allocWpNodeFail = true
	h.freedPtrs = nil
	if got := m.AllocPendingWaypoint(1, 10, 20); got != nil {
		t.Fatalf("expected nil on wp OOM, got %v", got)
	}
	if len(h.freedPtrs) != 1 {
		t.Fatalf("expected 1 Free call, got %d", len(h.freedPtrs))
	}
	h.allocWpNodeFail = false

	// Allocate two pending waypoints (old == nil then old != nil).
	n1 := m.AllocPendingWaypoint(101, 5, 6)
	n2 := m.AllocPendingWaypoint(102, 15, 16)
	wp1 := (*server.Waypoint)(n1.Value)
	wp2 := (*server.Waypoint)(n2.Value)
	if wp2.WpNext != wp1 || wp1.WpPrev != wp2 || wp1.WpNext != nil || wp2.WpPrev != nil {
		t.Fatal("waypoint doubly-linked pointers mismatch")
	}

	if res := m.MergePendingWaypoints(100, 200); res != 1 {
		t.Fatalf("MergePendingWaypoints = %d", res)
	}
	if len(h.mergedWaypoints) != 2 || wp2.PosVec.X != 115 || wp2.PosVec.Y != 216 || wp1.PosVec.X != 105 || wp1.PosVec.Y != 206 {
		t.Fatalf("merged waypoints mismatch: %+v", h.mergedWaypoints)
	}
}

func TestDifferentialAddPendingObject(t *testing.T) {
	h := newDiffHost()
	m := New(h)

	o1 := &server.Object{NetCode: 1}
	o2 := &server.Object{NetCode: 2}

	h.callocFailAt = 1
	if got := m.AddPendingObject(o1); got != nil {
		t.Fatalf("expected nil on OOM, got %v", got)
	}
	h.callocFailAt = 0

	n1 := m.AddPendingObject(o1)
	n2 := m.AddPendingObject(o2)
	if n1 == nil || n2 == nil || n2.Next != n1 || n1.Prev != n2 {
		t.Fatal("pending object list links mismatch")
	}
	if o2.ObjNext != o1 || o1.ObjPrev != o2 || o1.ObjNext != nil || o2.ObjPrev != nil {
		t.Fatal("object ObjNext/ObjPrev links mismatch")
	}
}
