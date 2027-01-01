//go:build linux && 386

package golden

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server/mapio"
)

func asInt(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}

// A 23-unit tile grid is used for quest prefab placement. Check a room
// in the interior and rooms meeting the map edges after translation.
func TestGoldenPrefab(t *testing.T) {
	RequireData(t)
	type point struct {
		P       mapio.Int2
		Corners mapio.MapCorners
	}
	type bounds struct {
		Corners mapio.MapCorners
		Out     mapio.Int4
	}
	type hit struct {
		P    mapio.Int2
		Rect mapio.Int4
	}
	type hitF struct {
		P    mapio.Float2
		Rect mapio.Float4
	}
	var rooms []bounds
	var tile []point
	var walls []hit
	var objects []hitF
	for _, center := range []mapio.Int2{{X: 230, Y: 230}, {X: 2300, Y: 2300}, {X: 5658, Y: 5658}} {
		x, y := center.X, center.Y
		const radius = 230
		c := mapio.MapCorners{{X: x, Y: y - radius}, {X: x - radius, Y: y}, {X: x + radius, Y: y}, {X: x, Y: y + radius}}
		rooms = append(rooms, bounds{Corners: c})
		var r mapio.Int4
		mapio.ComputeMapBounds(&c, &r)
		for i := r.MinX; i <= r.MaxX; i += 23 {
			for j := r.MinY; j <= r.MaxY; j += 23 {
				p := mapio.Int2{X: i, Y: j}
				tile = append(tile, point{p, c})
				walls = append(walls, hit{p, r})
				objects = append(objects, hitF{mapio.Float2{X: float32(i) + 0.5, Y: float32(j) + 0.5}, mapio.Float4{MinX: float32(r.MinX), MinY: float32(r.MinY), MaxX: float32(r.MaxX), MaxY: float32(r.MaxY)}})
			}
		}
	}
	t.Run("Bounds", func(t *testing.T) {
		Compare(t, Routine{VA: 0x428170, Size: 0x7c, Args: []Arg{Ptr(0), Ptr(32)}}, rooms, func(c *bounds) uint32 { return uint32(mapio.ComputeMapBounds(&c.Corners, &c.Out)) })
	})
	args := []Arg{Ptr(0), Ptr(8)}
	t.Run("Walls", func(t *testing.T) {
		Compare(t, Routine{VA: 0x4281f0, Size: 48, Args: args}, walls, func(c *hit) uint32 { return asInt(mapio.PointInRect(&c.P, &c.Rect)) })
	})
	t.Run("Objects", func(t *testing.T) {
		Compare(t, Routine{VA: 0x428220, Size: 66, Args: args}, objects, func(c *hitF) uint32 { return asInt(mapio.PointInRectF(&c.P, &c.Rect)) })
	})
	t.Run("Tiles", func(t *testing.T) {
		Compare(t, Routine{VA: 0x427f30, Size: 0x1a2, Args: args}, tile, func(c *point) uint32 { return asInt(mapio.PointInDiamond(&c.P, unsafe.Pointer(&c.Corners))) })
	})
}
