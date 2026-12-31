package ntype

import (
	"image"
	"math"
	"testing"
)

type testPlayer PlayerInd

func (p testPlayer) PlayerIndex() PlayerInd {
	return PlayerInd(p)
}

func TestDifferentialPoint32(t *testing.T) {
	cases := []struct {
		in   Point32
		want image.Point
	}{
		{Point32{X: 0, Y: 0}, image.Point{X: 0, Y: 0}},
		{Point32{X: 17, Y: -42}, image.Point{X: 17, Y: -42}},
		{Point32{X: -1024, Y: 2048}, image.Point{X: -1024, Y: 2048}},
		{Point32{X: math.MaxInt32, Y: math.MinInt32}, image.Point{X: math.MaxInt32, Y: math.MinInt32}},
		{Point32{X: math.MinInt32, Y: math.MaxInt32}, image.Point{X: math.MinInt32, Y: math.MaxInt32}},
	}
	for _, tc := range cases {
		got := tc.in.Point()
		if got != tc.want {
			t.Fatalf("Point32%+v.Point() = %v, want %v", tc.in, got, tc.want)
		}
	}

	var p Player = testPlayer(7)
	if got := p.PlayerIndex(); got != PlayerInd(7) {
		t.Fatalf("PlayerIndex() = %d, want 7", got)
	}
}
