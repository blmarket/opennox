package legacy

import (
	"testing"
	"unsafe"
)

func TestPolygonLayoutAndBounds(t *testing.T) {
	var p mapPolygon
	var v polygonVertex
	if unsafe.Sizeof(v) != 16 || unsafe.Offsetof(v.X) != 4 || unsafe.Offsetof(v.Y) != 8 || unsafe.Offsetof(v.Active) != 12 {
		t.Fatal("vertex layout changed")
	}
	if unsafe.Sizeof(p) != 140 || unsafe.Offsetof(p.ID) != 80 || unsafe.Offsetof(p.Active) != 84 || unsafe.Offsetof(p.Bounds) != 88 || unsafe.Offsetof(p.Color) != 104 || unsafe.Offsetof(p.Indices) != 108 || unsafe.Offsetof(p.Enter) != 112 || unsafe.Offsetof(p.Exit) != 120 || unsafe.Offsetof(p.Count) != 128 || unsafe.Offsetof(p.Region) != 130 || unsafe.Offsetof(p.Flags) != 132 || unsafe.Offsetof(p.Visited) != 136 {
		t.Fatal("polygon layout changed")
	}
	vertices := []polygonVertex{{X: 1000, Y: 1000}, {X: 4.99, Y: -2.5}, {X: -1.8, Y: 7.8}, {X: -5.1, Y: 3}}
	ids := []uint32{3, 1, 2}
	p.Indices, p.Count = &ids[0], 3
	p.updateBounds(vertices)
	if p.Bounds != [4]int32{-5, -2, 4, 7} {
		t.Fatalf("bounds %v", p.Bounds)
	}
}
