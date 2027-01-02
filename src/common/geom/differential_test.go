package geom

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestDifferentialRoundCoordAndPos(t *testing.T) {
	cases := []struct {
		v    float32
		want int
	}{
		{-250.9, -250},
		{-1.5, -1},
		{-0.01, 0},
		{0, 0},
		{42.4, 0},
		{42.5, 0},
		{42.6, 0},
		{85.0, 1},
		{127.5, 1},
		{170.0, 2},
		{212.5, 2},
		{1000.0, 11},
		{5888.0, 69},
	}
	for _, tc := range cases {
		if got := RoundCoord(tc.v); got != tc.want {
			t.Errorf("RoundCoord(%v) = %d, want %d", tc.v, got, tc.want)
		}
	}
	if got := RoundPos(types.Pointf{X: -45.9, Y: 255.0}); got != image.Pt(-45, 3) {
		t.Fatalf("RoundPos = %v, want (-45, 3)", got)
	}
}

func TestDifferentialDirAndSinCosAndDoor(t *testing.T) {
	for i := 0; i < 256; i++ {
		d := byte(i)
		cos, sin := SinCosDir(d)
		rad := float64(i) * 2 * math.Pi / 256
		if math.Abs(float64(cos)-math.Cos(rad)) > 1e-5 {
			t.Errorf("SinCosDir(%d) cos = %v, want ~%v", i, cos, math.Cos(rad))
		}
		if math.Abs(float64(sin)-math.Sin(rad)) > 1e-5 {
			t.Errorf("SinCosDir(%d) sin = %v, want ~%v", i, sin, math.Sin(rad))
		}
		if got := DirFromVec(types.Pointf{X: cos, Y: sin}); got != d {
			t.Errorf("DirFromVec(SinCosDir(%d)) = %d, want %d", i, got, d)
		}
	}

	for i := byte(0); i < 32; i++ {
		p := DoorSize(i)
		opp := DoorSize((i + 16) % 32)
		if p != doorWallTable[i] {
			t.Errorf("DoorSize(%d) = %v, want %v", i, p, doorWallTable[i])
		}
		if opp.X != -p.X || opp.Y != -p.Y {
			t.Errorf("DoorSize(%d)=%v and DoorSize(%d)=%v not opposite", i, p, (i+16)%32, opp)
		}
	}
}

func TestDifferentialPointOnTheLine(t *testing.T) {
	// Ascending X and Y (a.X < b.X, a.Y < b.Y).
	a := types.Pointf{X: 0, Y: 0}
	b := types.Pointf{X: 100, Y: 100}
	if out, ok := PointOnTheLine(a, b, types.Pointf{X: 0, Y: 100}); !ok || out != (types.Pointf{X: 50, Y: 50}) {
		t.Fatalf("ascending mid = (%v, %v), want ((50,50), true)", out, ok)
	}
	if out, ok := PointOnTheLine(a, b, types.Pointf{X: 150, Y: 150}); ok || out != (types.Pointf{X: 150, Y: 150}) {
		t.Fatalf("ascending past = (%v, %v), want ((150,150), false)", out, ok)
	}

	// Descending X and Y (a.X >= b.X, a.Y >= b.Y).
	if out, ok := PointOnTheLine(b, a, types.Pointf{X: 100, Y: 0}); !ok || out != (types.Pointf{X: 50, Y: 50}) {
		t.Fatalf("descending mid = (%v, %v), want ((50,50), true)", out, ok)
	}
	if out, ok := PointOnTheLine(b, a, types.Pointf{X: -10, Y: -10}); ok || out != (types.Pointf{X: -10, Y: -10}) {
		t.Fatalf("descending before = (%v, %v), want ((-10,-10), false)", out, ok)
	}

	// Mixed orientation (a.X > b.X, a.Y < b.Y) and endpoint inclusivity.
	c := types.Pointf{X: 100, Y: 0}
	d := types.Pointf{X: 0, Y: 100}
	if out, ok := PointOnTheLine(c, d, c); !ok || out != c {
		t.Fatalf("mixed endpoint = (%v, %v), want (%v, true)", out, ok, c)
	}
}
