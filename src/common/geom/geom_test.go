package geom

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestRoundCoordAndPos(t *testing.T) {
	cases := []struct {
		v    float32
		want int
	}{
		{-100.7, -100},
		{-1.9, -1},
		{-0.1, 0},
		{0, 0},
		{42.4, 0},
		{42.5, 0},
		{42.6, 0}, // 0x5175E0 truncates toward zero under x87 _RC_CHOP (0x0e7f)
		{84.99, 0},
		{85.0, 1},
		{127.5, 1},
		{169.99, 1},
		{170.0, 2},
		{212.5, 2},
		{255.0, 3},
		{1000.0, 11},
		{5888.0, 69},
	}
	for _, tc := range cases {
		if got := RoundCoord(tc.v); got != tc.want {
			t.Errorf("RoundCoord(%v) = %d, want %d", tc.v, got, tc.want)
		}
	}
	got := RoundPos(types.Pointf{X: -12.8, Y: 170.0})
	if got != image.Pt(-12, 2) {
		t.Fatalf("RoundPos = %v, want (-12, 2)", got)
	}
}

func TestSinCosDirAll256AndDirFromVec(t *testing.T) {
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
		// Unit circle vector should round-trip through DirFromVec.
		gotDir := DirFromVec(types.Pointf{X: cos, Y: sin})
		if gotDir != d {
			t.Errorf("DirFromVec(SinCosDir(%d)) = %d, want %d", i, gotDir, d)
		}
	}
	// Check exact cardinal values.
	if c, s := SinCosDir(0); c != 1 || s != 0 {
		t.Fatalf("dir 0 = (%v, %v), want (1, 0)", c, s)
	}
	if c, s := SinCosDir(64); c != 0 || s != 1 {
		t.Fatalf("dir 64 = (%v, %v), want (0, 1)", c, s)
	}
	if c, s := SinCosDir(128); c != -1 || s != 0 {
		t.Fatalf("dir 128 = (%v, %v), want (-1, 0)", c, s)
	}
	if c, s := SinCosDir(192); c != 0 || s != -1 {
		t.Fatalf("dir 192 = (%v, %v), want (0, -1)", c, s)
	}
}

func TestDoorSize(t *testing.T) {
	if len(doorWallTable) != 32 {
		t.Fatalf("len(doorWallTable) = %d, want 32", len(doorWallTable))
	}
	for i := byte(0); i < 32; i++ {
		p := DoorSize(i)
		if p != doorWallTable[i] {
			t.Errorf("DoorSize(%d) = %v, want %v", i, p, doorWallTable[i])
		}
		// Opposite index (i+16)%32 is negated.
		opp := DoorSize((i + 16) % 32)
		if opp.X != -p.X || opp.Y != -p.Y {
			t.Errorf("DoorSize(%d)=%v and DoorSize(%d)=%v are not opposites", i, p, (i+16)%32, opp)
		}
	}
}

func TestPointOnTheLine(t *testing.T) {
	a := types.Pointf{X: 0, Y: 0}
	b := types.Pointf{X: 100, Y: 100}

	// Midpoint projection inside segment.
	out, ok := PointOnTheLine(a, b, types.Pointf{X: 0, Y: 100})
	if !ok || out != (types.Pointf{X: 50, Y: 50}) {
		t.Fatalf("mid projection = (%v, %v), want ((50,50), true)", out, ok)
	}

	// Reversed segment endpoints behave identically.
	outRev, okRev := PointOnTheLine(b, a, types.Pointf{X: 0, Y: 100})
	if !okRev || outRev != out {
		t.Fatalf("reversed projection = (%v, %v), want (%v, true)", outRev, okRev, out)
	}

	// Projection outside segment returns projected point with ok=false.
	outPast, okPast := PointOnTheLine(a, b, types.Pointf{X: 150, Y: 150})
	if okPast || outPast != (types.Pointf{X: 150, Y: 150}) {
		t.Fatalf("past projection = (%v, %v), want ((150,150), false)", outPast, okPast)
	}

	outBefore, okBefore := PointOnTheLine(a, b, types.Pointf{X: -20, Y: -20})
	if okBefore || outBefore != (types.Pointf{X: -20, Y: -20}) {
		t.Fatalf("before projection = (%v, %v), want ((-20,-20), false)", outBefore, okBefore)
	}

	// Endpoint projection is inclusive.
	outEnd, okEnd := PointOnTheLine(a, b, a)
	if !okEnd || outEnd != a {
		t.Fatalf("endpoint projection = (%v, %v), want (%v, true)", outEnd, okEnd, a)
	}
}
