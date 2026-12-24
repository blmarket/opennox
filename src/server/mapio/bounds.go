package mapio

import "unsafe"

// ComputeMapBounds implements sub_428170.
// Computes the clamped axis-aligned bounding box [0..5887] from the 4 diamond corners.
func ComputeMapBounds(corners *MapCorners, out *Int4) int {
	if uint32(corners[0].Y) >= uint32(corners[3].Y) {
		out.MaxY = corners[0].Y
		out.MinY = corners[3].Y
	} else {
		out.MinY = corners[0].Y
		out.MaxY = corners[3].Y
	}
	if uint32(corners[1].X) >= uint32(corners[2].X) {
		out.MaxX = corners[1].X
		out.MinX = corners[2].X
	} else {
		out.MinX = corners[1].X
		out.MaxX = corners[2].X
	}
	if out.MinX < 0 {
		out.MinX = 0
	}
	if out.MinY < 0 {
		out.MinY = 0
	}
	if out.MaxX >= 5888 {
		out.MaxX = 5887
	}
	if out.MaxY >= 5888 {
		out.MaxY = 5887
	}
	return 0
}

// PointInRect implements nox_xxx_pointInRect_4281F0.
func PointInRect(pt *Int2, rect *Int4) bool {
	return pt.X >= rect.MinX && pt.X <= rect.MaxX && pt.Y >= rect.MinY && pt.Y <= rect.MaxY
}

// PointInRectF implements sub_428220.
func PointInRectF(pt *Float2, rect *Float4) bool {
	return float64(pt.X) >= float64(rect.MinX) &&
		float64(pt.X) <= float64(rect.MaxX) &&
		float64(pt.Y) >= float64(rect.MinY) &&
		float64(pt.Y) <= float64(rect.MaxY)
}

// PointInDiamond implements nox_xxx_wallMath_427F30.
// Tests whether pixel coordinate pt lies inside the 4-corner diamond region (8 int32s).
func PointInDiamond(pt *Int2, corners unsafe.Pointer) bool {
	x := pt.X
	if float64(x) < 57.5 {
		return false
	}
	y := pt.Y
	if float64(y) < 57.5 {
		return false
	}
	if x > 5888 || y > 5888 {
		return false
	}
	arr := unsafe.Slice((*int32)(corners), 8)
	gx := x / 23
	gy := y / 23
	yTop := arr[1] / 23
	xLeft := arr[2] / 23
	yLeft := arr[3] / 23
	xRight := arr[4] / 23
	yRight := arr[5] / 23
	if gy < yTop || gy > arr[7]/23 || gx < xLeft || gx > xRight {
		return false
	}
	xTop := arr[0] / 23
	if gy > yLeft {
		if gx < gy+xLeft-yLeft {
			return false
		}
	} else {
		if gx < xTop+yTop-gy {
			return false
		}
	}
	if gy > yRight {
		if gx > xRight+yRight-gy {
			return false
		}
	} else if gx > gy+xTop-yTop {
		return false
	}
	return true
}
