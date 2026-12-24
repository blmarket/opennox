package mapio

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// AllocPendingTile implements nox_xxx_tileAllocTileInCoordList_5040A0.
func (m *MapIO) AllocPendingTile(gx, gy int32, slot byte) *PendingTileItem {
	item := (*PendingTileItem)(m.h.Calloc(1, unsafe.Sizeof(PendingTileItem{})))
	if item == nil {
		return nil
	}
	tile := (*Tile)(m.h.Calloc(1, unsafe.Sizeof(Tile{})))
	item.Tile = tile
	if tile == nil {
		m.h.Free(unsafe.Pointer(item))
		return nil
	}
	headPtr := m.h.PendingTilesHeadPtr()
	old := *headPtr
	item.Prev = nil
	item.Next = old
	if old != nil {
		old.Prev = item
	}
	*headPtr = item
	*m.h.PendingTilesCountPtr()++
	item.Field12 = slot
	fx := float64(gx) * 46.0
	fy := float32(float64(gy) * 46.0)
	item.X = float32(fx)
	item.Y = fy
	if slot == 1 {
		item.X = float32(fx + 23.0)
	} else {
		item.Y = float32(fy + 23.0)
	}
	return item
}

// MergePendingTiles implements nox_xxx_tileInit_504150.
func (m *MapIO) MergePendingTiles(dx, dy int32) int {
	transPtr := m.h.TransparentFloorIdxPtr()
	if *transPtr == -1 {
		defCnt := m.h.TileDefCount()
		if defCnt > 0 {
			found := 0
			for i := 0; i < defCnt; i++ {
				if m.h.TileDefName(i) == "TransparentFloor" {
					*transPtr = int32(i)
					found = i
					break
				}
			}
			if found == -1 {
				return 0
			}
		}
	}
	snap := m.h.TileInitDataSnapshot()
	cur := *m.h.PendingTilesHeadPtr()
	if cur != nil {
		ox := float32(float64(dx))
		oy := float32(float64(dy))
		for cur != nil {
			px := ox + cur.X
			py := oy + cur.Y
			m.h.TileCheckImage(int(cur.Tile.Image))
			m.h.TileCheckImageVari(int(cur.Tile.Variation))
			m.h.TileSetMode(1)
			if cur.Tile.Image != uint32(*transPtr) {
				m.h.TilePaintAt(px, py)
			}
			for sub := cur.Tile.Next; sub != nil; sub = sub.Next {
				m.h.TileCheckByte3(int(sub.Field8))
				m.h.TileCheckByte4(int(sub.Field12))
				m.h.TileCheckImage(int(sub.Image))
				m.h.TileCheckImageVari(int(sub.Variation))
				m.h.TilePaintSubtileAt(px, py)
			}
			cur = cur.Next
		}
	}
	m.h.TileInitDataRestore(&snap)
	return 1
}

// AllocPendingWall implements sub_504290.
func (m *MapIO) AllocPendingWall(x, y byte) *DblLinkedList {
	node := (*DblLinkedList)(m.h.Calloc(1, unsafe.Sizeof(DblLinkedList{})))
	if node == nil {
		return nil
	}
	headPtr := m.h.PendingWallsHeadPtr()
	node.Prev = nil
	node.Next = *headPtr
	if *headPtr != nil {
		(*headPtr).Prev = node
	}
	*headPtr = node
	w := (*server.Wall)(m.h.Calloc(1, unsafe.Sizeof(server.Wall{})))
	node.Value = unsafe.Pointer(w)
	w.X5 = x
	w.Y6 = y
	return node
}

// GetPendingWall implements nox_xxx_cliWallGet_5042F0.
func (m *MapIO) GetPendingWall(x, y int32) *DblLinkedList {
	for n := *m.h.PendingWallsHeadPtr(); n != nil; n = n.Next {
		w := (*server.Wall)(n.Value)
		if int32(w.X5) == x && int32(w.Y6) == y {
			return n
		}
	}
	return nil
}

// MergePendingWalls implements sub_504330.
func (m *MapIO) MergePendingWalls(dx, dy int32) int {
	cur := *m.h.PendingWallsHeadPtr()
	if cur == nil {
		return 1
	}
	for cur != nil {
		src := (*server.Wall)(cur.Value)
		gx := (dx + 23*int32(src.X5)) / 23
		gy := (dy + 23*int32(src.Y6)) / 23
		dst := m.h.GetWallAtGrid(gx, gy)
		if dst != nil {
			if m.h.WallMergeCombineEnabled() {
				dst.Dir0 = m.h.WallCombineDir(dst.Dir0, src.Dir0)
			} else {
				dst.Dir0 = src.Dir0
			}
		} else {
			dst = m.h.CreateWallAtGrid(gx, gy)
			if dst == nil {
				return 0
			}
			dst.Dir0 = src.Dir0
		}
		dst.Tile1 = src.Tile1
		dst.Field2 = src.Field2
		dst.Health7 = src.Health7
		if (src.Flags4 & 0x80) != 0 {
			dst.Flags4 |= 0x80
		}
		if int32(dst.Field2) >= int32(m.h.WallMaxVariation(int(dst.Tile1), int(dst.Dir0), 0)) {
			dst.Field2 = 0
		}
		if (dst.Flags4 & 4) != 0 {
			m.h.WallSecretFree(dst.Data)
		}
		if (src.Flags4 & 4) != 0 {
			dst.Flags4 |= 4
			dst.Data = src.Data
			m.h.WallSecretBlock((*server.SecretWallData)(src.Data))
		}
		if (src.Flags4 & 8) != 0 {
			if (dst.Flags4 & 8) == 0 {
				dst.Flags4 |= 8
				m.h.WallBreakableListAdd(dst.Data)
			}
		}
		if (src.Flags4 & 0x40) != 0 {
			dst.Flags4 |= 0x40
		}
		cur = cur.Next
	}
	return 1
}

// AllocPendingWaypoint implements sub_5044B0.
func (m *MapIO) AllocPendingWaypoint(ind int32, x, y float32) *DblLinkedList {
	node := (*DblLinkedList)(m.h.Calloc(1, unsafe.Sizeof(DblLinkedList{})))
	if node == nil {
		return nil
	}
	wp := m.h.AllocPendingWaypointNode()
	node.Value = unsafe.Pointer(wp)
	if wp == nil {
		m.h.Free(unsafe.Pointer(node))
		return nil
	}
	headPtr := m.h.PendingWaypointsHeadPtr()
	old := *headPtr
	node.Prev = nil
	node.Next = old
	if old != nil {
		old.Prev = node
	}
	*headPtr = node
	wp.Index = uint32(ind)
	wp.PosVec.X = x
	wp.PosVec.Y = y
	wp.WpPrev = nil
	if node.Next != nil {
		nextWp := (*server.Waypoint)(node.Next.Value)
		wp.WpNext = nextWp
		nextWp.WpPrev = wp
	} else {
		wp.WpNext = nil
	}
	return node
}

// MergePendingWaypoints implements sub_504560.
func (m *MapIO) MergePendingWaypoints(dx, dy int32) int {
	cur := *m.h.PendingWaypointsHeadPtr()
	if cur != nil {
		ox := float32(float64(dx))
		oy := float32(float64(dy))
		for cur != nil {
			wp := (*server.Waypoint)(cur.Value)
			wp.PosVec.X = ox + wp.PosVec.X
			wp.PosVec.Y = oy + wp.PosVec.Y
			m.h.RegisterMergedWaypoint(wp)
			cur = cur.Next
		}
	}
	return 1
}

// AddPendingObject implements nox_xxx_unitAddToList_5048A0.
func (m *MapIO) AddPendingObject(obj *server.Object) *DblLinkedList {
	node := (*DblLinkedList)(m.h.Calloc(1, unsafe.Sizeof(DblLinkedList{})))
	if node == nil {
		return nil
	}
	headPtr := m.h.PendingObjectsHeadPtr()
	node.Prev = nil
	node.Value = unsafe.Pointer(obj)
	node.Next = *headPtr
	if *headPtr != nil {
		(*headPtr).Prev = node
	}
	*headPtr = node
	obj.ObjPrev = nil
	if node.Next != nil {
		nextObj := (*server.Object)(node.Next.Value)
		obj.ObjNext = nextObj
		nextObj.ObjPrev = obj
	} else {
		obj.ObjNext = nil
	}
	return node
}
