package mapgen

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

// SetRngSeed seeds the platform RNG used during map generation (nox_xxx_mapGenSetRngSeed_526AB0).
func (g *Generator) SetRngSeed(seed uint32) {
	g.host.Srand(seed)
}

// The legacy scaling formulas expect a 15-bit draw. Platform Rand can return
// a full nonnegative Go int.
func (g *Generator) rand15() int32 {
	return int32(g.host.Rand() & 0x7fff)
}

// RandInt returns a uniform random integer in [lo, hi] matching nox_xxx_mapGenRandFunc_526AC0.
func (g *Generator) RandInt(lo, hi int32) int32 {
	res := int32(uint32(lo) + uint32((hi-lo+1)*g.rand15())/0x7FFF)
	if res > hi {
		res = hi
	}
	return res
}

// RandTriangular returns a triangular-distributed integer in [mid-spread, mid+spread]
// matching nox_xxx_mapGenRandFunc2_526B00.
func (g *Generator) RandTriangular(mid, spread int32) int32 {
	if spread == 0 {
		return mid
	}
	v3 := 10000 / spread
	var v4, v5 int32
	for {
		for {
			v4 = g.RandInt(-spread, spread)
			v5 = g.RandInt(0, 10000/spread)
			if v5 < v3*(spread-v4)/spread {
				break
			}
		}
		if v5 < v3*(v4+spread)/spread {
			break
		}
	}
	return v4 + mid
}

// RandFloat returns a random float in [lo, hi] matching sub_526BC0.
func (g *Generator) RandFloat(lo, hi float32) float64 {
	return float64(g.rand15())*float64(hi-lo)*0.000030518509 + float64(lo)
}

// FixCoords converts rotated mapgen coordinates to clamped Nox world coordinates
// (nox_xxx_mapGenFixCoords_4D3D90).
func FixCoords(in, out *types.Pointf) int32 {
	if in == nil || out == nil {
		return 0
	}
	x := float32(float64(in.Y+in.X)*0.70710677 + 2957.0)
	y := float32(float64(in.Y-in.X)*0.70710677 + 2956.0)
	if float64(x) <= 80.5 {
		x = 82.5
	}
	if float64(y) <= 80.5 {
		y = 81.5
	}
	if float64(x) >= 5853.5 {
		x = 5851.5
	}
	if float64(y) >= 5853.5 {
		y = 5852.5
	}
	out.X = x
	out.Y = y
	return 1
}

// RoundFloatToGrid converts a world-space mapgen float2 to cell indices
// (nox_xxx_mapGenRoundFloatToPtr_520DF0).
func RoundFloatToGrid(in *types.Pointf, out *Int2) int64 {
	v2 := 0.5
	if float64(in.X) < 0.0 {
		v2 = -0.5
	}
	out.X = int32(int64(float64(in.X)*InvCellSize + v2))
	v3 := 0.5
	if float64(in.Y) < 0.0 {
		v3 = -0.5
	}
	res := int64(float64(in.Y)*InvCellSize + v3)
	out.Y = int32(res)
	return res
}

// GridCellAt returns the grid cell at signed offset pt, or nil if out of bounds (sub_520E60).
func (g *Generator) GridCellAt(pt *Int2) *GridCell {
	off := int32(*g.s.GridHalfSize)
	x, y := off+pt.X, off+pt.Y
	n := int32(*g.s.GridSize)
	if x < 0 || x >= n || y < 0 || y >= n {
		return nil
	}
	rows := unsafe.Slice((**GridCell)(u32Ptr(*g.s.GridRowsPtr)), int(n))
	row := unsafe.Slice(rows[x], int(n))
	return &row[y]
}
