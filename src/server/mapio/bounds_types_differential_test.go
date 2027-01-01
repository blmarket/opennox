package mapio

import (
	"testing"
	"unsafe"
)

func TestDifferentialBoundsAndDiamond(t *testing.T) {
	t.Run("ComputeMapBounds_branches_and_clamping", func(t *testing.T) {
		var out Int4
		// Normal order: corners[0].Y < corners[3].Y and corners[1].X < corners[2].X.
		c1 := MapCorners{
			{X: 500, Y: 100},
			{X: 300, Y: 300},
			{X: 700, Y: 300},
			{X: 500, Y: 500},
		}
		if res := ComputeMapBounds(&c1, &out); res != 0 {
			t.Fatalf("ComputeMapBounds = %d, want 0", res)
		}
		if out != (Int4{MinX: 300, MinY: 100, MaxX: 700, MaxY: 500}) {
			t.Fatalf("out = %+v", out)
		}

		// Reversed order: corners[0].Y >= corners[3].Y and corners[1].X >= corners[2].X, plus upper clamp.
		c2 := MapCorners{
			{X: 500, Y: 6000},
			{X: 7000, Y: 300},
			{X: 200, Y: 300},
			{X: 500, Y: 150},
		}
		ComputeMapBounds(&c2, &out)
		if out != (Int4{MinX: 200, MinY: 150, MaxX: 5887, MaxY: 5887}) {
			t.Fatalf("clamped upper out = %+v", out)
		}

		// Negative coordinates clamp MinX and MinY to 0.
		// Using two negative values ensures signed MinX/MinY < 0 after signed comparison.
		c3 := MapCorners{
			{X: 0, Y: -20},
			{X: -30, Y: 0},
			{X: -10, Y: 0},
			{X: 0, Y: -5},
		}
		ComputeMapBounds(&c3, &out)
		if out.MinX != 0 || out.MinY != 0 {
			t.Fatalf("expected MinX=0 MinY=0, got %+v", out)
		}
	})

	t.Run("PointInRect_and_PointInRectF", func(t *testing.T) {
		r := Int4{MinX: 10, MinY: 20, MaxX: 30, MaxY: 40}
		if !PointInRect(&Int2{X: 10, Y: 20}, &r) || !PointInRect(&Int2{X: 30, Y: 40}, &r) {
			t.Fatal("rect corners must be inside")
		}
		if PointInRect(&Int2{X: 9, Y: 25}, &r) || PointInRect(&Int2{X: 31, Y: 25}, &r) ||
			PointInRect(&Int2{X: 15, Y: 19}, &r) || PointInRect(&Int2{X: 15, Y: 41}, &r) {
			t.Fatal("outside points must be rejected")
		}

		rf := Float4{MinX: 1.5, MinY: 2.5, MaxX: 5.5, MaxY: 6.5}
		if !PointInRectF(&Float2{X: 1.5, Y: 6.5}, &rf) {
			t.Fatal("float boundary point must be inside")
		}
		if PointInRectF(&Float2{X: 1.4, Y: 3.0}, &rf) || PointInRectF(&Float2{X: 3.0, Y: 6.6}, &rf) {
			t.Fatal("outside float points must be rejected")
		}
	})

	t.Run("PointInDiamond_all_edges", func(t *testing.T) {
		// Diamond centered at grid (20, 20) with half-size 10 grid cells => pixels [230..690].
		corners := MapCorners{
			{X: 20 * 23, Y: 10 * 23}, // top:    (20, 10)
			{X: 10 * 23, Y: 20 * 23}, // left:   (10, 20)
			{X: 30 * 23, Y: 20 * 23}, // right:  (30, 20)
			{X: 20 * 23, Y: 30 * 23}, // bottom: (20, 30)
		}
		ptr := unsafe.Pointer(&corners)

		// x < 57.5
		if PointInDiamond(&Int2{X: 57, Y: 20 * 23}, ptr) {
			t.Fatal("x < 57.5 must fail")
		}
		// y < 57.5
		if PointInDiamond(&Int2{X: 20 * 23, Y: 57}, ptr) {
			t.Fatal("y < 57.5 must fail")
		}
		// x > 5888 or y > 5888
		if PointInDiamond(&Int2{X: 5889, Y: 20 * 23}, ptr) || PointInDiamond(&Int2{X: 20 * 23, Y: 5889}, ptr) {
			t.Fatal("> 5888 must fail")
		}
		// Outside bounding box (gy < yTop, gy > yBot, gx < xLeft, gx > xRight)
		if PointInDiamond(&Int2{X: 20 * 23, Y: 9 * 23}, ptr) ||
			PointInDiamond(&Int2{X: 20 * 23, Y: 31 * 23}, ptr) ||
			PointInDiamond(&Int2{X: 9 * 23, Y: 20 * 23}, ptr) ||
			PointInDiamond(&Int2{X: 31 * 23, Y: 20 * 23}, ptr) {
			t.Fatal("outside bbox must fail")
		}
		// Upper-left triangle outside: gy <= yLeft (gy=12), gx < xTop+yTop-gy = 20+10-12 = 18 -> gx=15
		if PointInDiamond(&Int2{X: 15 * 23, Y: 12 * 23}, ptr) {
			t.Fatal("upper-left corner must fail")
		}
		// Lower-left triangle outside: gy > yLeft (gy=28), gx < gy+xLeft-yLeft = 28+10-20 = 18 -> gx=15
		if PointInDiamond(&Int2{X: 15 * 23, Y: 28 * 23}, ptr) {
			t.Fatal("lower-left corner must fail")
		}
		// Upper-right triangle outside: gy <= yRight (gy=12), gx > gy+xTop-yTop = 12+20-10 = 22 -> gx=25
		if PointInDiamond(&Int2{X: 25 * 23, Y: 12 * 23}, ptr) {
			t.Fatal("upper-right corner must fail")
		}
		// Lower-right triangle outside: gy > yRight (gy=28), gx > xRight+yRight-gy = 30+20-28 = 22 -> gx=25
		if PointInDiamond(&Int2{X: 25 * 23, Y: 28 * 23}, ptr) {
			t.Fatal("lower-right corner must fail")
		}
		// Inside upper half and inside lower half
		if !PointInDiamond(&Int2{X: 20 * 23, Y: 15 * 23}, ptr) {
			t.Fatal("upper interior must succeed")
		}
		if !PointInDiamond(&Int2{X: 20 * 23, Y: 25 * 23}, ptr) {
			t.Fatal("lower interior must succeed")
		}
	})
}

func TestDifferentialTypesAndHelpers(t *testing.T) {
	t.Run("FloorHalf_WriteToMap", func(t *testing.T) {
		e2 := &FloorEdge{TileEdgeRef: TileEdgeRef{Tile: 20, Image: 21, Edge: 22, Variant: 23}}
		e1 := &FloorEdge{TileEdgeRef: TileEdgeRef{Tile: 10, Image: 11, Edge: 12, Variant: 13}, Next: e2}
		fh := FloorHalf{Tile: 5, Image: 6, Edges: e1}
		var out []byte
		fh.WriteToMap(func(p unsafe.Pointer, n int) {
			out = append(out, unsafe.Slice((*byte)(p), n)...)
		})
		if len(out) != 16+1+2*16 {
			t.Fatalf("wrote %d bytes, want %d", len(out), 16+1+2*16)
		}
		if out[16] != 2 {
			t.Fatalf("edge count = %d, want 2", out[16])
		}
	})

	t.Run("MapPolygon_IndicesSlice_and_UpdateBounds", func(t *testing.T) {
		var empty MapPolygon
		if empty.IndicesSlice() != nil {
			t.Fatal("expected nil slice for empty polygon")
		}
		empty.Bounds = [4]int32{1, 2, 3, 4}
		empty.UpdateBounds(nil)
		if empty.Bounds != ([4]int32{1, 2, 3, 4}) {
			t.Fatal("empty UpdateBounds should not modify Bounds")
		}

		verts := []PolygonVertex{
			{},
			{ID: 1, X: 50, Y: 100, Active: 1},
			{ID: 2, X: 10, Y: 200, Active: 1},
			{ID: 3, X: 80, Y: 30, Active: 1},
		}
		ids := []uint32{1, 2, 3}
		poly := MapPolygon{Indices: &ids[0], Count: 3}
		poly.UpdateBounds(verts)
		if poly.Bounds != ([4]int32{10, 30, 80, 200}) {
			t.Fatalf("Bounds = %v, want [10 30 80 200]", poly.Bounds)
		}
	})

	t.Run("GroupMapChoices_AppendMapSuffix_and_string_helpers", func(t *testing.T) {
		choices := make([]MapChoice, 4)
		copyZeroSlice(choices[0].Name[:], "abc")
		copyZeroSlice(choices[1].Name[:], "estate01.map")
		copyZeroSlice(choices[2].Name[:], "ESTATE02.map")
		copyZeroSlice(choices[3].Name[:], "ABC")
		GroupMapChoices(choices)
		if choices[0].Group != 1 || choices[1].Group != 2 || choices[2].Group != 2 || choices[3].Group != 1 {
			t.Fatalf("unexpected groups: %d %d %d %d", choices[0].Group, choices[1].Group, choices[2].Group, choices[3].Group)
		}

		var dst [8]byte
		copyZeroSlice(dst[:], "map")
		if !AppendMapSuffix(dst[:], []byte(".map\x00")) {
			t.Fatal("expected suffix to fit")
		}
		if goStringSlice(dst[:]) != "map.map" {
			t.Fatalf("got %q, want map.map", goStringSlice(dst[:]))
		}
		if AppendMapSuffix(dst[:], []byte("toolong\x00")) {
			t.Fatal("expected suffix overflow to return false")
		}

		// cStrLenSlice without NUL terminator.
		noNul := []byte{'a', 'b', 'c'}
		if got := cStrLenSlice(noNul); got != 3 {
			t.Fatalf("cStrLenSlice(noNul) = %d, want 3", got)
		}
		// copyZeroSlice on empty dst.
		if got := copyZeroSlice(nil, "hello"); got != 0 {
			t.Fatalf("copyZeroSlice(nil) = %d, want 0", got)
		}
	})

	t.Run("MapIO_rw_zero_and_eof", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf := writeRawCF(t, t.TempDir(), "empty.bin", nil)
		defer cf.Close()
		h.setCF(cf)
		if res := m.rw(nil, 0); res != 1 {
			t.Fatalf("rw(0) = %d, want 1", res)
		}
		var b byte
		if res := m.rw(unsafe.Pointer(&b), 1); res != 0 {
			t.Fatalf("rw at EOF = %d, want 0", res)
		}
	})
}
