package mapgen

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// ResetLastWaypoint clears the cached previous waypoint pointer (sub_51D0E0).
func (g *Generator) ResetLastWaypoint() {
	*g.s.LastWaypoint = 0
}

// SetWaypointFlags sets the waypoint link flags byte (sub_51D0F0).
func (g *Generator) SetWaypointFlags(flags byte) int32 {
	*g.s.WaypointFlags = flags
	return 1
}

// SetWaypointAutoLink toggles automatic waypoint chaining (sub_51D100).
func (g *Generator) SetWaypointAutoLink(v int32) int32 {
	if v != 1 && v != 0 {
		return 0
	}
	*g.s.WaypointAutoLink = uint32(v)
	return 1
}

// CreateWaypointAt creates a waypoint at rotated map position pos (sub_51D120).
func (g *Generator) CreateWaypointAt(pos *types.Pointf) *server.Waypoint {
	var pt types.Pointf
	if FixCoords(pos, &pt) == 0 {
		return nil
	}
	wp := g.host.WaypointNew(pt.X, pt.Y)
	if wp != nil {
		if *g.s.LastWaypoint != 0 && *g.s.WaypointAutoLink == 1 {
			prev := (*server.Waypoint)(u32Ptr(*g.s.LastWaypoint))
			fl := *g.s.WaypointFlags
			g.host.WaypointLink(prev, wp, fl)
			g.host.WaypointLink(wp, prev, fl)
		}
		*g.s.LastWaypoint = ptrU32(unsafe.Pointer(wp))
	}
	return wp
}

// FindWaypointAt returns the waypoint at rotated map position pos (sub_51D1A0).
func (g *Generator) FindWaypointAt(pos *types.Pointf) *server.Waypoint {
	var pt types.Pointf
	if FixCoords(pos, &pt) == 0 {
		return nil
	}
	return g.host.WaypointAt(pt.X, pt.Y)
}

// LinkWaypoints links waypoint a to waypoint b using WaypointFlags (sub_51D2C0).
func (g *Generator) LinkWaypoints(a, b *server.Waypoint) int32 {
	return int32(g.host.WaypointLink(a, b, *g.s.WaypointFlags))
}

// LinkWaypointsAt links the waypoints at map positions a and b (sub_51D3F0).
func (g *Generator) LinkWaypointsAt(a, b *types.Pointf) int32 {
	if a == nil || b == nil {
		return 0
	}
	wa := g.FindWaypointAt(a)
	if wa == nil {
		return 0
	}
	wb := g.FindWaypointAt(b)
	if wb == nil {
		return 0
	}
	return g.LinkWaypoints(wa, wb)
}

// EnsureWaypointAt returns the existing waypoint at pos or creates one (sub_522C80).
func (g *Generator) EnsureWaypointAt(pos *types.Pointf) *server.Waypoint {
	if wp := g.FindWaypointAt(pos); wp != nil {
		return wp
	}
	return g.CreateWaypointAt(pos)
}

// BuildRoomWaypoints builds waypoints along all room/hall links (sub_522D30).
func (g *Generator) BuildRoomWaypoints(theme *Theme) {
	g.SetWaypointFlags(0x80)
	for r := g.TopRoom(); r != nil; r = r.Next {
		g.ReportProgress(-100)
		var from, to types.Pointf
		if r.Kind != 1 {
			HallCenterPoint(r, &from)
		}
		for side, n := range r.LinksCnt {
			if IsHallOppositeSide(r, int32(side)) != 0 {
				continue
			}
			for _, other := range r.Links[side][:n] {
				if r.Kind == 1 {
					if IsHall(other) == 0 || HallToDir(int32(other.Kind)) != int32(side) {
						continue
					}
					HallStartPoint(other, &from)
					g.AddRoomPoint(r, &from)
					HallCenterPoint(other, &to)
				} else if IsHall(other) != 0 {
					HallCenterPoint(other, &to)
				} else {
					HallEndPoint(r, &to)
					g.AddRoomPoint(other, &to)
				}
				g.EnsureWaypointAt(&from)
				g.EnsureWaypointAt(&to)
				g.LinkWaypointsAt(&from, &to)
				if theme.Debug == 0 {
					g.LinkWaypointsAt(&to, &from)
				}
			}
		}
	}
}

// ConnectRoomWaypoints creates an all-pairs clique of waypoints inside each room (nox_xxx_mapGenTryNextRoom_522F40).
func (g *Generator) ConnectRoomWaypoints(theme *Theme) *Theme {
	if theme.Debug != 0 {
		return theme
	}
	for r := g.TopRoom(); r != nil; r = r.Next {
		if r.Kind != 1 {
			continue
		}
		g.ReportProgress(-100)
		points := r.Points[:r.PointsCnt]
		for i := range points {
			for j := range points {
				if i != j {
					g.LinkWaypointsAt(&points[i], &points[j])
				}
			}
		}
	}
	return nil
}

// SetAutoRebuildWalls toggles automatic wall rebuilding when painting tiles (sub_526C40).
func (g *Generator) SetAutoRebuildWalls(v int32) int32 {
	if v != 1 && v != 0 {
		return 0
	}
	*g.s.AutoRebuildWalls = uint32(v)
	return 1
}

// SetWallMergeMode toggles wall direction merging when overwriting walls (sub_526C80).
func (g *Generator) SetWallMergeMode(v int32) int32 {
	if v != 1 && v != 0 {
		return 0
	}
	*g.s.WallMergeMode = uint32(v)
	return 1
}

// SetWallDir sets the active wall brush direction (sub_526D50).
func (g *Generator) SetWallDir(dir int32) int32 {
	if dir < 0 || dir >= 15 {
		*g.s.WallDir = 0
		return 0
	}
	*g.s.WallDir = uint32(dir)
	return 1
}

func wallGridFromMapPos(pos *types.Pointf) (image.Point, bool) {
	var pt types.Pointf
	if FixCoords(pos, &pt) == 0 {
		return image.Point{}, false
	}
	x, y := int(float64(pt.X)*0.043478262), int(float64(pt.Y)*0.043478262)
	return image.Pt(x, y), (x+y)&1 == 0 && uint(x) < 256 && uint(y) < 256
}

// WallAtMapPos looks up the wall at rotated map pos (sub_526DD0).
func (g *Generator) WallAtMapPos(pos *types.Pointf, out *int32) int32 {
	pt, ok := wallGridFromMapPos(pos)
	if !ok || out == nil {
		return 0
	}
	w := g.host.GetWallAtGrid(pt)
	if w == nil {
		return 0
	}
	*out = int32(ptrU32(unsafe.Pointer(w)))
	return 1
}

// PlaceWallAtMapPos creates or merges a wall at rotated map pos (sub_526E60).
func (g *Generator) PlaceWallAtMapPos(pos *types.Pointf) int32 {
	if *g.s.WallTile == 255 {
		return 1
	}
	pt, ok := wallGridFromMapPos(pos)
	if !ok {
		return 0
	}
	dir := byte(*g.s.WallDir)
	w := g.host.GetWallAtGrid(pt)
	if w == nil {
		w = g.host.CreateWallAtGrid(pt)
	} else if *g.s.WallMergeMode == 1 {
		dir = g.host.WallCombineDir(dir, w.Dir0)
	}
	if w != nil {
		w.Tile1 = byte(*g.s.WallTile)
		w.Dir0 = dir
		w.Field2 = byte(*g.s.WallVariation)
		if *g.s.WallAutoVar != 0 {
			w.Field2 = w.X5 % g.host.WallVariationsCount(int(w.Tile1))
		}
		if w.Field2 >= g.host.WallMaxVariation(int(w.Tile1), int(dir), 0) {
			w.Field2 = 0
		}
		w.Flags4 = 128
	}
	return bool2int(w != nil)
}

// DeleteWallAtMapPos removes any wall at rotated map pos (sub_527030).
func (g *Generator) DeleteWallAtMapPos(pos *types.Pointf) int32 {
	pt, ok := wallGridFromMapPos(pos)
	if !ok {
		return 0
	}
	w := g.host.GetWallAtGrid(pt)
	if w == nil {
		return 0
	}
	if w.Data != nil {
		g.host.FreeWallData(w.Data)
		w.Data = nil
	}
	g.host.DeleteWallAtGrid(pt)
	return 1
}

// PlaceWallSpanH places n horizontal walls starting at origin (sub_524500).
func (g *Generator) PlaceWallSpanH(origin *types.Pointf, n int32) int32 {
	pt := *origin
	g.SetWallDir(0)
	res := n
	for ; n > 0; n-- {
		res = g.PlaceWallAtMapPos(&pt)
		pt.X = offsetCell(pt.X, 1)
	}
	return res
}

// PlaceWallSpanV places n vertical walls starting at origin (sub_524550).
func (g *Generator) PlaceWallSpanV(origin *types.Pointf, n int32) int32 {
	pt := *origin
	res := g.SetWallDir(1)
	for ; n > 0; n-- {
		res = g.PlaceWallAtMapPos(&pt)
		pt.Y = offsetCell(pt.Y, 1)
	}
	return res
}

// PaintTileAt paints a floor tile at rotated map pos and optionally rebuilds walls (sub_51D5E0).
func (g *Generator) PaintTileAt(pos *types.Pointf) unsafe.Pointer {
	if pos == nil {
		return nil
	}
	if *g.s.TileImage == 255 {
		return u32Ptr(1)
	}
	var pt types.Pointf
	FixCoords(pos, &pt)
	if g.host.TilePaintAt(&pt) == 0 {
		return nil
	}
	if *g.s.AutoRebuildWalls == 1 {
		if g.RebuildWallsAtMapPos(&pt) == 0 {
			return nil
		}
	}
	return u32Ptr(1)
}

// RebuildWallsAtMapPos rebuilds auto-generated walls around world position pos (sub_527380).
func (g *Generator) RebuildWallsAtMapPos(pos *types.Pointf) int32 {
	x, y := int(float64(pos.X)*0.043478262), int(float64(pos.Y)*0.043478262)
	for _, pt := range []image.Point{{X: x, Y: y}, {X: x - 1, Y: y}, {X: x, Y: y - 1}} {
		if pt.X > 0 && pt.X < 255 && pt.Y > 0 && pt.Y < 255 {
			g.rebuildWalls(pt.X, pt.Y)
		}
	}
	return 1
}

// RebuildWallsAtGrid rebuilds auto-generated walls around grid cell pt (sub_527450).
func (g *Generator) RebuildWallsAtGrid(pt *Int2) int32 {
	return g.rebuildWalls(int(pt.X), int(pt.Y))
}

func (g *Generator) rebuildWalls(x, y int) int32 {
	left, top := max(0, x-1)&0xfffe, max(0, y-1)&0xfffe
	for j := top; j <= top+4; j++ {
		for i := left; i <= left+4; i++ {
			pt := image.Pt(i, j)
			if w := g.host.GetWallAtGrid(pt); w != nil && w.Flags4&0x8c == 0 {
				if w.Data != nil {
					g.host.FreeWallData(w.Data)
					w.Data = nil
				}
				g.host.DeleteWallAtGrid(pt)
			}
		}
	}
	gridRows := g.host.TileGridRows()
	filled := func(i, j int, second bool) int {
		if i < 0 || j < 0 {
			return 0
		}
		row := unsafe.Slice(gridRows, i+1)[i]
		cell := &unsafe.Slice(row, j+1)[j]
		if second {
			return int(bool2int(cell.Field6 != 255))
		}
		return int(bool2int(cell.Field1 != 255))
	}
	for j := top; j <= top+4 && j < 256; j += 2 {
		for i := left; i <= left+4 && i < 256; i += 2 {
			col, row := i/2, j/2
			above := filled(col, row-1, true)
			west := filled(col-1, row, false)
			even := west | filled(col, row, false)<<1 | above<<2 | filled(col, row, true)<<3
			odd := filled(col-1, row-1, true) | above<<1 | filled(col-1, row-1, false)<<2 | west<<3
			g.placeWallVertex(image.Pt(i, j), even)
			g.placeWallVertex(image.Pt(i-1, j-1), odd)
		}
	}
	return int32(left + 6)
}

func (g *Generator) placeWallVertex(pt image.Point, mask int) {
	dir := g.s.WallVertexDirs[mask]
	if dir == 255 {
		return
	}
	w := g.host.GetWallAtGrid(pt)
	tile := *g.s.WallTile
	if w == nil {
		w = g.host.CreateWallAtGrid(pt)
		if w != nil {
			w.Tile1 = byte(tile)
		}
	} else if w.Flags4&0x8c != 0 || uint32(w.Dir0) == dir || uint32(w.Tile1) == tile {
		return
	}
	if w != nil {
		w.Dir0 = byte(dir)
		w.Field2 = 0
		if w.Dir0 <= 1 {
			w.Field2 = w.X5 % g.host.WallVariationsCount(int(w.Tile1))
		}
	}
}

// PushWallFix pushes (x, y, edge) onto the tile-edge floodfill stack if its tile matches tileID (sub_51DD50).
func (g *Generator) PushWallFix(x, y, edge, tileID int32) {
	if x <= 0 || x >= 127 || y <= 0 || y >= 127 {
		return
	}
	rows := unsafe.Slice(g.host.TileGridRows(), int(x)+1)
	row := unsafe.Slice(rows[x], int(y)+1)
	cell := &row[y]
	if !(edge&2 != 0 && tileID == cell.Field6 || edge&1 != 0 && tileID == cell.Field1) {
		return
	}
	if !((edge&1 == 0 || y != 1) && (edge&2 == 0 || x != 1)) {
		return
	}
	n := int32(*g.s.WallFixCount)
	for i := int32(0); i < n; i++ {
		e := g.s.WallFixStack[i]
		if e.X == x && e.Y == y && e.Edge == edge {
			return
		}
	}
	if *g.s.WallFixCount >= 500 {
		*g.s.WallFixOverflow = 1
		return
	}
	idx := *g.s.WallFixCount
	*g.s.WallFixCount = idx + 1
	g.s.WallFixStack[idx] = WallFixEntry{X: x, Y: y, Edge: edge}
}

// PopWallFix pops the top entry of the tile-edge floodfill stack (sub_51DE30).
func (g *Generator) PopWallFix(x, y, edge *uint32) int32 {
	if int32(*g.s.WallFixCount) <= 0 {
		return 0
	}
	*g.s.WallFixCount--
	e := g.s.WallFixStack[*g.s.WallFixCount]
	*x = uint32(e.X)
	*y = uint32(e.Y)
	*edge = uint32(e.Edge)
	return 1
}

// PaintFloorEdgeAt flood-fills blend edges around a floor patch at rotated map pos (sub_543680).
func (g *Generator) PaintFloorEdgeAt(pos *types.Pointf) int32 {
	if *g.s.EdgeTile == 255 {
		return 1
	}
	var pt types.Pointf
	res := FixCoords(pos, &pt)
	if res != 0 {
		var placement TilePlacement
		placement.Image = *g.s.TileImage
		*g.s.TileBlendMode = 1
		placement.Variation = *g.s.TileVariation
		placement.Field24 = *g.s.EdgeTile
		placement.Field28 = *g.s.EdgeVariation
		gridPt := Int2{X: int32(int64(pt.X)), Y: int32(int64(pt.Y))}
		res = g.FloodFillFloorEdge(&gridPt, &placement, 46)
		*g.s.TileBlendMode = 0
	}
	return res
}

// FloodFillFloorEdge flood-fills matching floor triangles and applies blend edges (sub_5437E0).
func (g *Generator) FloodFillFloorEdge(pt *Int2, placement *TilePlacement, tileSpan int32) int32 {
	fx := float64(pt.X) + 11.5
	fy := float64(pt.Y) + 11.5
	col := int32(int64(fx * 0.021739131))
	rowIdx := int32(int64(fy * 0.021739131))
	remX := int32(int64(fx)) % 46
	*g.s.WallFixOverflow = 0
	remY := int32(int64(float32(fy))) % 46
	*g.s.WallFixCount = 0

	gridRows := g.host.TileGridRows()
	cellAt := func(cx, cy int32) *TileCell {
		r := unsafe.Slice(gridRows, int(cx)+1)[cx]
		return &unsafe.Slice(r, int(cy)+1)[cy]
	}

	var tileID int32
	if col <= 0 || col >= 127 || rowIdx <= 0 || rowIdx >= 127 {
		tileID = tileSpan
	} else if remX <= remY {
		if tileSpan-remX <= remY {
			tileID = cellAt(col, rowIdx).Field6
			g.PushWallFix(col, rowIdx, 2, tileID)
		} else {
			tileID = cellAt(col-1, rowIdx).Field1
			g.PushWallFix(col-1, rowIdx, 1, tileID)
		}
	} else if tileSpan-remX <= remY {
		tileID = cellAt(col, rowIdx).Field1
		g.PushWallFix(col, rowIdx, 1, tileID)
	} else {
		tileID = cellAt(col, rowIdx-1).Field6
		g.PushWallFix(col, rowIdx-1, 2, tileID)
	}

	for i := int32(0); i < int32(*g.s.WallFixCount); i++ {
		e := g.s.WallFixStack[i]
		if e.Edge&2 != 0 {
			g.PushWallFix(e.X, e.Y, 1, tileID)
			g.PushWallFix(e.X, e.Y+1, 1, tileID)
			g.PushWallFix(e.X-1, e.Y, 1, tileID)
			g.PushWallFix(e.X-1, e.Y+1, 1, tileID)
		} else if e.Edge&1 != 0 {
			g.PushWallFix(e.X+1, e.Y, 2, tileID)
			g.PushWallFix(e.X+1, e.Y-1, 2, tileID)
			g.PushWallFix(e.X, e.Y, 2, tileID)
			g.PushWallFix(e.X, e.Y-1, 2, tileID)
		}
	}

	var ox, oy, of uint32
	for g.PopWallFix(&ox, &oy, &of) != 0 {
		x, y := int32(ox), int32(oy)
		if of&2 != 0 {
			g.host.TileBlendNeighbor(x, y, 1, tileID, placement, 1)
			g.host.TileBlendNeighbor(x, y+1, 1, tileID, placement, 4)
			g.host.TileBlendNeighbor(x-1, y, 1, tileID, placement, 3)
			g.host.TileBlendNeighbor(x-1, y+1, 1, tileID, placement, 6)
			g.host.TileBlendNeighbor(x, y-1, 2, tileID, placement, 0)
			g.host.TileBlendNeighbor(x+1, y, 2, tileID, placement, 2)
			g.host.TileBlendNeighbor(x-1, y, 2, tileID, placement, 5)
			g.host.TileBlendNeighbor(x, y+1, 2, tileID, placement, 7)
		} else if of&1 != 0 {
			g.host.TileBlendNeighbor(x+1, y, 2, tileID, placement, 4)
			g.host.TileBlendNeighbor(x+1, y-1, 2, tileID, placement, 1)
			g.host.TileBlendNeighbor(x, y, 2, tileID, placement, 6)
			g.host.TileBlendNeighbor(x, y-1, 2, tileID, placement, 3)
			g.host.TileBlendNeighbor(x, y-1, 1, tileID, placement, 0)
			g.host.TileBlendNeighbor(x+1, y, 1, tileID, placement, 2)
			g.host.TileBlendNeighbor(x-1, y, 1, tileID, placement, 5)
			g.host.TileBlendNeighbor(x, y+1, 1, tileID, placement, 7)
		}
	}
	if *g.s.WallFixOverflow == 0 {
		return 1
	}
	return 0
}
