package sightgeom

import "image"

// MaxIntersections is the legacy cap on stored polygon intersections.
const MaxIntersections = 32

// Intersections computes intersections between the closed polygon and the segment [from, to].
// Results are written into dst (up to min(cap(dst), MaxIntersections), or allocated up to
// MaxIntersections when dst is nil) and sorted by squared distance from `from`.
func Intersections(polygon []image.Point, from, to image.Point, dst []image.Point) []image.Point {
	limit := MaxIntersections
	var out []image.Point
	if dst != nil {
		out = dst[:0]
		if cap(dst) < limit {
			limit = cap(dst)
		}
	}
	dir := segmentDir(from, to)
	if dir == 0 {
		return out
	}

	var (
		slope     float32
		intercept int
	)
	if dir != 4 && dir != 8 {
		slope = float32(float64(to.Y-from.Y) / float64(to.X-from.X))
		intercept = from.Y - int(float32(float64(from.X)*float64(slope)))
	}

	appendHit := func(pt image.Point) {
		if len(out) >= limit {
			return
		}
		out = append(out, pt)
	}

	n := len(polygon)
	for i := 0; i < n; i++ {
		p1 := polygon[i]
		var p2 image.Point
		if i == n-1 {
			p2 = polygon[0]
		} else {
			p2 = polygon[i+1]
		}
		edgeDir := segmentDir(p1, p2)
		if edgeDir == 0 {
			continue
		}
		if dir&1 != 0 && p1.X > from.X && p1.X > to.X && p2.X > from.X && p2.X > to.X {
			continue
		}
		if dir&2 != 0 && p1.X < from.X && p1.X < to.X && p2.X < from.X {
			continue
		}
		if dir&4 != 0 && p1.Y > from.Y && p1.Y > to.Y && p2.Y > from.Y && p2.Y > to.Y {
			continue
		}
		if dir&8 != 0 && p1.Y < from.Y && p1.Y < to.Y && p2.Y < from.Y && p2.Y < to.Y {
			continue
		}

		var pt image.Point
		if p1.X == p2.X {
			if dir == 4 || dir == 8 {
				continue
			}
			if dir != 1 && dir != 2 {
				pt.X = p1.X
				pt.Y = intercept + int(float32(float64(p1.X)*float64(slope)))
				if pointInBounds(pt, p1, p2) && pointInBounds(pt, from, to) {
					appendHit(pt)
				}
				continue
			}
			// Preserve legacy calculation order for horizontal query vs vertical edge.
			pt.Y = from.X
			pt.X = p1.X
			if pointInBounds(pt, p1, p2) && pointInBounds(pt, from, to) {
				appendHit(pt)
			}
			continue
		}

		edgeSlope := float32(float64(p2.Y-p1.Y) / float64(p2.X-p1.X))
		edgeIntercept := p1.Y - int(float32(float64(p1.X)*float64(edgeSlope)))
		if dir == 4 || dir == 8 {
			if edgeDir == 1 || edgeDir == 2 {
				pt.X = from.X
				pt.Y = p1.X
				if pointInBounds(pt, p1, p2) && pointInBounds(pt, from, to) {
					appendHit(pt)
				}
			} else {
				pt.X = from.X
				pt.Y = edgeIntercept + int(float32(float64(pt.X)*float64(edgeSlope)))
				if pointInBounds(pt, p1, p2) && pointInBounds(pt, from, to) {
					appendHit(pt)
				}
			}
		}
		if dir == 1 || dir == 2 {
			if edgeDir == 1 || edgeDir == 2 {
				continue
			}
			pt.X = int(float32(float64(intercept-edgeIntercept) / float64(edgeSlope)))
			pt.Y = from.Y
			if pointInBounds(pt, p1, p2) && pointInBounds(pt, from, to) {
				appendHit(pt)
			}
			continue
		}
		if slope != edgeSlope {
			num := float32(float64(intercept - edgeIntercept))
			den := edgeSlope - slope
			pt.X = int(num / den)
			pt.Y = edgeIntercept + int(num*edgeSlope/den)
			if pointInBounds(pt, p1, p2) && pointInBounds(pt, from, to) {
				appendHit(pt)
			}
		}
	}

	sortByDist(out, from)
	return out
}

// Contains reports whether p lies inside the closed polygon using the legacy ray-casting test.
func Contains(polygon []image.Point, p image.Point) bool {
	if len(polygon) == 0 {
		return false
	}
	inside := false
	prev := polygon[len(polygon)-1]
	for _, cur := range polygon {
		if (cur.Y > p.Y) != (prev.Y > p.Y) {
			if p.X < cur.X+(p.Y-cur.Y)*(prev.X-cur.X)/(prev.Y-cur.Y) {
				inside = !inside
			}
		}
		prev = cur
	}
	return inside
}

func sortByDist(pts []image.Point, origin image.Point) {
	n := len(pts)
	for i := 0; i < n; i++ {
		dy := pts[i].Y - origin.Y
		bestDist := (pts[i].X-origin.X)*(pts[i].X-origin.X) + dy*dy
		for j := i + 1; j < n; j++ {
			dy2 := pts[j].Y - origin.Y
			d2 := (pts[j].X-origin.X)*(pts[j].X-origin.X) + dy2*dy2
			if d2 < bestDist {
				bestDist = d2
				pts[i], pts[j] = pts[j], pts[i]
			}
		}
	}
}

func segmentDir(a, b image.Point) int8 {
	if a.X <= b.X {
		if a.X >= b.X {
			if a.Y <= b.Y {
				if a.Y >= b.Y {
					return 0
				}
				return 8
			}
			return 4
		}
		if a.Y <= b.Y {
			if a.Y < b.Y {
				return 10
			}
		} else {
			return 6
		}
		return 2
	}
	if a.Y <= b.Y {
		if a.Y < b.Y {
			return 9
		}
	} else {
		return 5
	}
	return 1
}

func pointInBounds(p, a, b image.Point) bool {
	minX, maxX := a.X, b.X
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := a.Y, b.Y
	if minY > maxY {
		minY, maxY = maxY, minY
	}
	return p.X >= minX && p.X <= maxX && p.Y >= minY && p.Y <= maxY
}
