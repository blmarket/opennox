package legacy

import (
	"math"
	"testing"
)

func TestDoorProjectionRounding(t *testing.T) {
	// war06a door contacts. Expected float32 bits come from Game.exe
	// 0x57C790 with x87 control word 0x0e7f. Rounding to nearest changes
	// X, both coordinates, or Y respectively in these three cases.
	door := float4{field_0: 5014, field_4: 2806, field_8: 4994, field_C: 2786}
	for _, tc := range []struct {
		frame              int
		x, y, wantX, wantY uint32
	}{
		{98, 0x459ca79e, 0x452cc0f0, 0x459c29a8, 0x452e5351},
		{100, 0x459c71b5, 0x452d66f6, 0x459c3506, 0x452e6a0d},
		{101, 0x459c48d7, 0x452de2e9, 0x459c3d45, 0x452e7a8a},
	} {
		point := float2{field_0: math.Float32frombits(tc.x), field_4: math.Float32frombits(tc.y)}
		var got float2
		sub_57C790(&door, &point, &got, 32)
		x, y := math.Float32bits(got.field_0), math.Float32bits(got.field_4)
		if x != tc.wantX || y != tc.wantY {
			t.Errorf("frame %d: got (%08x, %08x), want (%08x, %08x)", tc.frame, x, y, tc.wantX, tc.wantY)
		}
	}
}
