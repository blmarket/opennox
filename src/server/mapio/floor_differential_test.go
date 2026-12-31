package mapio

import (
	"testing"
	"unsafe"
)

func TestDifferentialTilePoolAndReadOne(t *testing.T) {
	h := newDiffHost()
	m := New(h)

	// Allocate 11 tiles so pool of 10 is allocated and then refilled once.
	var tiles []*Tile
	for i := uint32(0); i < 11; i++ {
		tiles = append(tiles, m.TileAddNewSubtile(i, i+10, i+20, i+30))
	}
	if tiles[0].Image != 0 || tiles[10].Field12 != 40 {
		t.Fatalf("unexpected tile fields: %+v %+v", tiles[0], tiles[10])
	}
	// Build a chain and free it.
	tiles[0].Next = tiles[1]
	tiles[1].Next = tiles[2]
	if res := m.TileFreeChain(tiles[0]); res != nil {
		t.Fatalf("TileFreeChain = %v, want nil", res)
	}
	if tiles[0].Next != nil {
		t.Fatal("expected Next nil after TileFreeChain")
	}

	// Round-trip TileReadOne with 2 subtiles.
	dir := t.TempDir()
	cf, path := openWriteCF(t, dir, "tile.bin")
	h.setCF(cf)
	sub2 := m.TileAddNewSubtile(9, 10, 11, 12)
	sub1 := m.TileAddNewSubtile(5, 6, 7, 8)
	sub1.Next = sub2
	src := Tile{Image: 1, Variation: 2, Field8: 3, Field12: 4, Next: sub1}
	if res := m.TileReadOne(&src); res != 1 {
		t.Fatalf("TileReadOne write = %d", res)
	}
	cf.Close()

	cf = openReadCF(t, path)
	defer cf.Close()
	h.setCF(cf)
	var dst Tile
	if res := m.TileReadOne(&dst); res != 1 {
		t.Fatalf("TileReadOne read = %d", res)
	}
	if dst.Image != 1 || dst.Variation != 2 || dst.Field8 != 3 || dst.Field12 != 4 ||
		dst.Next == nil || dst.Next.Image != 5 || dst.Next.Next == nil || dst.Next.Next.Image != 9 {
		t.Fatalf("tile round-trip mismatch: %+v", dst)
	}
}

func TestDifferentialRWFloorMapV4(t *testing.T) {
	dir := t.TempDir()

	t.Run("version_too_high_fails", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf := writeRawCF(t, dir, "v5.bin", appendU16(nil, 5))
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWFloorMap(nil); res != 0 {
			t.Fatalf("ver=5 got %d, want 0", res)
		}
	})

	t.Run("empty_grid_write_returns_1", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf, _ := openWriteCF(t, dir, "empty_v4.bin")
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWFloorMap(nil); res != 1 {
			t.Fatalf("empty write = %d, want 1", res)
		}
	})

	t.Run("full_grid_roundtrip_without_corners", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		c1 := h.FloorCellAt(2, 3)
		c1.Flags = 1
		c1.First.Tile = 11
		c1.First.Image = 12

		c2 := h.FloorCellAt(4, 5)
		c2.Flags = 3
		c2.First.Tile = 21
		c2.First.Image = 22
		c2.Second.Tile = 31
		c2.Second.Image = 32

		cf, path := openWriteCF(t, dir, "full_v4.bin")
		h.setCF(cf)
		if res := m.RWFloorMap(nil); res != 1 {
			t.Fatalf("write full v4 = %d", res)
		}
		cf.Close()

		h2 := newDiffHost()
		h2.FloorCellAt(0, 0).Flags = 1 // verify reader clears grid
		m2 := New(h2)
		cf = openReadCF(t, path)
		defer cf.Close()
		h2.setCF(cf)
		if res := m2.RWFloorMap(nil); res != 1 {
			t.Fatalf("read full v4 = %d", res)
		}
		if h2.FloorCellAt(0, 0).Flags != 0 {
			t.Fatal("expected old cell cleared")
		}
		if h2.FloorCellAt(2, 3).Flags != 1 || h2.FloorCellAt(2, 3).First.Tile != 11 {
			t.Fatalf("cell (2,3) mismatch: %+v", *h2.FloorCellAt(2, 3))
		}
		if h2.FloorCellAt(4, 5).Flags != 3 || h2.FloorCellAt(4, 5).First.Tile != 21 || h2.FloorCellAt(4, 5).Second.Tile != 31 {
			t.Fatalf("cell (4,5) mismatch: %+v", *h2.FloorCellAt(4, 5))
		}
	})

	t.Run("corners_write_and_read_direct_and_pending", func(t *testing.T) {
		// Diamond covering grid [10..30] in both X and Y.
		corners := MapCorners{
			{X: 20 * 23, Y: 10 * 23},
			{X: 10 * 23, Y: 20 * 23},
			{X: 30 * 23, Y: 20 * 23},
			{X: 20 * 23, Y: 30 * 23},
		}
		h := newDiffHost()
		m := New(h)
		// Odd gy=19, gx=19 => (gy+gx)&1==0, gy&1==1 => cell at ((23*19+11-34)/46, 23*20/46) = (9, 10) First
		h.FloorCellAt(9, 10).Flags = 1
		h.FloorCellAt(9, 10).First.Tile = 41
		// Even gy=20, gx=20 => (gy+gx)&1==0, gy&1==0 => cell at ((23*20+11-11)/46, 23*20/46) = (10, 10) Second
		h.FloorCellAt(10, 10).Flags = 2
		h.FloorCellAt(10, 10).Second.Tile = 42

		cf, path := openWriteCF(t, dir, "corners_v4.bin")
		h.setCF(cf)
		if res := m.RWFloorMap(&corners); res != 1 {
			t.Fatalf("write corners v4 = %d", res)
		}
		cf.Close()

		// Read back directly (without 0x400000).
		hDirect := newDiffHost()
		mDirect := New(hDirect)
		cf = openReadCF(t, path)
		hDirect.setCF(cf)
		if res := mDirect.RWFloorMap(&corners); res != 1 {
			t.Fatalf("read corners v4 direct = %d", res)
		}
		cf.Close()
		if hDirect.FloorCellAt(9, 10).Flags&1 == 0 || hDirect.FloorCellAt(9, 10).First.Tile != 41 {
			t.Fatalf("direct odd cell mismatch: %+v", *hDirect.FloorCellAt(9, 10))
		}
		if hDirect.FloorCellAt(10, 10).Flags&2 == 0 || hDirect.FloorCellAt(10, 10).Second.Tile != 42 {
			t.Fatalf("direct even cell mismatch: %+v", *hDirect.FloorCellAt(10, 10))
		}

		// Read back into pending tiles (with 0x400000).
		hPend := newDiffHost()
		hPend.setFlags(0x400000)
		mPend := New(hPend)
		cf = openReadCF(t, path)
		defer cf.Close()
		hPend.setCF(cf)
		if res := mPend.RWFloorMap(&corners); res != 1 {
			t.Fatalf("read corners v4 pending = %d", res)
		}
		if hPend.pendingTileN != 2 {
			t.Fatalf("pendingTileN = %d, want 2", hPend.pendingTileN)
		}
	})
}

func TestDifferentialRWFloorMapLegacyV3(t *testing.T) {
	dir := t.TempDir()

	t.Run("ver_lt_3_rejected_and_dispatch_from_RWFloorMap", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf := writeRawCF(t, dir, "v2.bin", appendU16(nil, 2))
		defer cf.Close()
		h.setCF(cf)
		// RWFloorMap reads ver=2 <= 3 and delegates to RWFloorMapLegacy which returns 0.
		if res := m.RWFloorMap(nil); res != 0 {
			t.Fatalf("ver=2 got %d, want 0", res)
		}
	})

	t.Run("empty_grid_write_v3", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf, _ := openWriteCF(t, dir, "empty_v3.bin")
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWFloorMapLegacy(3, nil); res != 1 {
			t.Fatalf("empty v3 write = %d, want 1", res)
		}
	})

	t.Run("full_grid_roundtrip_v3_with_and_without_edges", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		c := h.FloorCellAt(3, 4)
		c.Flags = 3
		c.First.Tile = 51
		c.First.Edges = &FloorEdge{TileEdgeRef: TileEdgeRef{Tile: 61, Image: 62, Edge: 63, Variant: 64}}
		c.Second.Tile = 52
		c.Second.Edges = nil

		cf, path := openWriteCF(t, dir, "full_v3.bin")
		h.setCF(cf)
		if res := m.RWFloorMapLegacy(3, nil); res != 1 {
			t.Fatalf("write v3 = %d", res)
		}
		cf.Close()

		h2 := newDiffHost()
		m2 := New(h2)
		cf = openReadCF(t, path)
		defer cf.Close()
		h2.setCF(cf)
		if res := m2.RWFloorMapLegacy(3, nil); res != 1 {
			t.Fatalf("read v3 = %d", res)
		}
		got := h2.FloorCellAt(3, 4)
		if got.Flags != 3 || got.First.Tile != 51 || got.First.Edges == nil || got.First.Edges.Tile != 61 || got.Second.Tile != 52 || got.Second.Edges != nil {
			t.Fatalf("v3 full mismatch: %+v edges=%+v", *got, got.First.Edges)
		}
	})

	t.Run("corners_roundtrip_v3_direct_and_pending", func(t *testing.T) {
		corners := MapCorners{
			{X: 20 * 23, Y: 10 * 23},
			{X: 10 * 23, Y: 20 * 23},
			{X: 30 * 23, Y: 20 * 23},
			{X: 20 * 23, Y: 30 * 23},
		}
		h := newDiffHost()
		m := New(h)
		h.FloorCellAt(9, 10).Flags = 1
		h.FloorCellAt(9, 10).First.Tile = 71
		h.FloorCellAt(10, 10).Flags = 2
		h.FloorCellAt(10, 10).Second.Tile = 72

		cf, path := openWriteCF(t, dir, "corners_v3.bin")
		h.setCF(cf)
		if res := m.RWFloorMapLegacy(3, &corners); res != 1 {
			t.Fatalf("write corners v3 = %d", res)
		}
		cf.Close()

		// Direct read.
		hDirect := newDiffHost()
		mDirect := New(hDirect)
		cf = openReadCF(t, path)
		hDirect.setCF(cf)
		if res := mDirect.RWFloorMapLegacy(3, &corners); res != 1 {
			t.Fatalf("read corners v3 direct = %d", res)
		}
		cf.Close()
		// Odd gy=19, px=23*19 => tx=(23*19-23)/46=9, ty=(19+23)/46=0; even gy=20, px=23*20 => tx=10, ty=0.
		if hDirect.FloorCellAt(9, 0).Flags&1 == 0 || hDirect.FloorCellAt(9, 0).First.Tile != 71 {
			t.Fatalf("direct v3 odd cell mismatch: %+v", *hDirect.FloorCellAt(9, 0))
		}
		if hDirect.FloorCellAt(10, 0).Flags&2 == 0 || hDirect.FloorCellAt(10, 0).Second.Tile != 72 {
			t.Fatalf("direct v3 even cell mismatch: %+v", *hDirect.FloorCellAt(10, 0))
		}

		// Pending read (0x400000).
		hPend := newDiffHost()
		hPend.setFlags(0x400000)
		mPend := New(hPend)
		cf = openReadCF(t, path)
		defer cf.Close()
		hPend.setCF(cf)
		if res := mPend.RWFloorMapLegacy(3, &corners); res != 1 {
			t.Fatalf("read corners v3 pending = %d", res)
		}
		if hPend.pendingTileN != 2 {
			t.Fatalf("pendingTileN = %d, want 2", hPend.pendingTileN)
		}
	})
}

var _ = unsafe.Pointer(nil)
