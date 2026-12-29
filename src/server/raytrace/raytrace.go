package raytrace

import (
	"image"
	"math"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
)

// Lookup resolves a grid cell to a wall direction index.
// Returning ok=false indicates the cell does not block the ray.
type Lookup func(cell image.Point) (direction int8, ok bool)

type Hit struct {
	Pos  types.Pointf
	Grid image.Point
}

// Trace traces a ray from `from` to `to` across the wall grid using `lookup`.
// It returns (Hit{}, true) if the path is clear, or (hit, false) at the first blocking wall.
func Trace(from, to types.Pointf, lookup Lookup) (hit Hit, clear bool) {
	if lookup == nil {
		return Hit{}, true
	}
	wx1 := int(from.X / common.GridStep)
	wy1 := int(from.Y / common.GridStep)
	wx2 := int(to.X / common.GridStep)
	wy2 := int(to.Y / common.GridStep)
	if wx1 == wx2 {
		step := +1
		if to.Y < from.Y {
			step = -1
		}
		if wy1 == wy2+step {
			return Hit{}, true
		}
		for yi := wy1; yi != wy2+step; yi += step {
			pi := image.Pt(wx1, yi)
			if pos, ok := intersectCell(pi, from, to, lookup); ok {
				return Hit{Pos: pos, Grid: pi}, false
			}
		}
		return Hit{}, true
	}
	if wy1 == wy2 {
		step := +1
		if to.X < from.X {
			step = -1
		}
		if wx1 == wx2+step {
			return Hit{}, true
		}
		for xi := wx1; xi != wx2+step; xi += step {
			pi := image.Pt(xi, wy1)
			if pos, ok := intersectCell(pi, from, to, lookup); ok {
				return Hit{Pos: pos, Grid: pi}, false
			}
		}
		return Hit{}, true
	}
	dx := to.X - from.X
	dy := to.Y - from.Y
	if math.Abs(float64(dy)) >= math.Abs(float64(dx)) {
		mulX := float32(+1.0)
		if from.X >= to.X {
			mulX = -1.0
		}
		stepY := +1.0
		if from.Y >= to.Y {
			stepY = -1.0
		}
		slope := dy / dx
		var xnext float32
		for x := from.X; mulX*x <= mulX*to.X; x = xnext + 0.1*mulX {
			xi := int(math.Trunc(float64(x / common.GridStep)))
			xmin := float32(xi+0) * common.GridStep
			xmax := float32(xi+1) * common.GridStep
			if mulX <= 0 {
				xmax, xmin = xmin, xmax
			}
			xnext = xmax
			y1 := from.Y + (xmin-from.X)*slope
			if (stepY > 0 && y1 < from.Y) || (stepY < 0 && y1 > from.Y) {
				y1 = from.Y
			}
			y2 := from.Y + (xmax-from.X)*slope
			if (stepY > 0 && y2 > to.Y) || (stepY < 0 && y2 < to.Y) {
				y2 = to.Y
			}
			yi1 := int(math.Trunc(float64(y1/common.GridStep)) - stepY)
			yi2 := int(math.Trunc(float64(y2/common.GridStep)) + stepY)
			ddy := 1
			if yi1 >= yi2 {
				ddy = -1
			}
			for yi := yi1; yi != yi2+ddy; yi += ddy {
				pi := image.Pt(xi, yi)
				if pos, ok := intersectCell(pi, from, to, lookup); ok {
					return Hit{Pos: pos, Grid: pi}, false
				}
			}
		}
		return Hit{}, true
	}
	mulY := float32(+1.0)
	if from.Y >= to.Y {
		mulY = -1.0
	}
	stepX := +1.0
	if from.X >= to.X {
		stepX = -1.0
	}
	slope := dx / dy
	var ynext float32
	for y := from.Y; mulY*y <= mulY*to.Y; y = ynext + 0.1*mulY {
		yi := int(math.Trunc(float64(y / common.GridStep)))
		ymin := float32(yi+0) * common.GridStep
		ymax := float32(yi+1) * common.GridStep
		if mulY <= 0 {
			ymin, ymax = ymax, ymin
		}
		ynext = ymax
		x1 := from.X + (ymin-from.Y)*slope
		if (stepX > 0 && x1 < from.X) || (stepX < 0 && x1 > from.X) {
			x1 = from.X
		}
		x2 := from.X + (ymax-from.Y)*slope
		if (stepX > 0 && x2 > to.X) || (stepX < 0 && x2 < to.X) {
			x2 = to.X
		}
		xi1 := int(math.Trunc(float64(x1/common.GridStep)) - stepX)
		xi2 := int(math.Trunc(float64(x2/common.GridStep)) + stepX)
		ddx := 1
		if xi1 >= xi2 {
			ddx = -1
		}
		for xi := xi1; xi != xi2+ddx; xi += ddx {
			pi := image.Pt(xi, yi)
			if pos, ok := intersectCell(pi, from, to, lookup); ok {
				return Hit{Pos: pos, Grid: pi}, false
			}
		}
	}
	return Hit{}, true
}

func intersectCell(pi image.Point, p1, p2 types.Pointf, lookup Lookup) (types.Pointf, bool) {
	tflag, ok := lookup(pi)
	if !ok || tflag < 0 || 2*int(tflag)+1 >= len(wallSegmentTable) {
		return types.Pointf{}, false
	}
	x1 := p1.X
	x2 := p2.X
	if p1.X >= p2.X {
		x1, x2 = x2, x1
	}
	y1 := p1.Y
	y2 := p2.Y
	if p1.Y >= p2.Y {
		y1, y2 = y2, y1
	}
	origin := types.Pointf{
		X: float32(common.GridStep * pi.X),
		Y: float32(common.GridStep * pi.Y),
	}
	var left types.Pointf
	if tflag != 0 {
		left = intersectDiagSE(p1, p2, origin)
	}
	var right types.Pointf
	if tflag != 1 {
		right = intersectDiagSW(p1, p2, origin.Add(types.Pointf{X: common.GridStep}))
	}
	var out [2]types.Pointf
	n := 0
	if t := wallSegmentTable[2*int(tflag)+0]; t.active != 0 &&
		origin.X+t.minX <= left.X &&
		origin.X+t.maxX >= left.X &&
		left.X >= x1 && left.X <= x2 &&
		left.Y >= y1 && left.Y <= y2 {
		out[n] = left
		n++
	}
	if t := wallSegmentTable[2*int(tflag)+1]; t.active != 0 &&
		origin.X+t.minX <= right.X &&
		origin.X+t.maxX >= right.X &&
		right.X >= x1 && right.X <= x2 &&
		right.Y >= y1 && right.Y <= y2 {
		out[n] = right
		n++
	}
	if n == 2 {
		dxl := p1.X - left.X
		dxr := p1.X - right.X
		dyl := p1.Y - left.Y
		dyr := p1.Y - right.Y
		if dyr*dyr+dxr*dxr < dyl*dyl+dxl*dxl {
			out[0], out[1] = out[1], out[0]
		}
	}
	if n == 0 {
		return types.Pointf{}, false
	}
	return out[0], true
}

var wallSegmentTable = []struct {
	active byte
	minX   float32
	maxX   float32
}{
	{active: 0, minX: 0, maxX: 0},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 0, maxX: 23},
	{active: 0, minX: 0, maxX: 0},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 0, maxX: 11.5},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 11.5, maxX: 23},
	{active: 1, minX: 11.5, maxX: 23},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 0, maxX: 23},
	{active: 1, minX: 0, maxX: 11.5},
	{active: 1, minX: 0, maxX: 11.5},
	{active: 1, minX: 11.5, maxX: 23},
	{active: 1, minX: 11.5, maxX: 23},
	{active: 1, minX: 11.5, maxX: 23},
	{active: 1, minX: 11.5, maxX: 23},
	{active: 1, minX: 0, maxX: 11.5},
	{active: 1, minX: 0, maxX: 11.5},
	{active: 1, minX: 0, maxX: 11.5},
}

func intersectDiagSE(p1, p2, c types.Pointf) types.Pointf {
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y
	v := ((c.Y-p1.Y)*dx - (c.X-p1.X)*dy) / (dy - dx)
	return c.Add(types.Pointf{X: v, Y: v})
}

func intersectDiagSW(p1, p2, c types.Pointf) types.Pointf {
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y
	v := ((c.Y-p1.Y)*dx - (c.X-p1.X)*dy) / (-dy - dx)
	return c.Add(types.Pointf{X: -v, Y: v})
}
