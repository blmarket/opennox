package mapio

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// ClearBreakableWallCounter implements nox_xxx_wallBreakableCounterClear_429520.
func (m *MapIO) ClearBreakableWallCounter() {
	*m.h.WallDestructSeqPtr() = 0
}

// ClearSecretWallCounter implements nox_xxx_wallSecretCounterClear_4297B0.
func (m *MapIO) ClearSecretWallCounter() {
	*m.h.WallSecretSeqPtr() = 0
}

// CountWindowWall implements sub_429450.
func (m *MapIO) CountWindowWall(w *server.Wall, corners *MapCorners) {
	if corners != nil {
		pt := Int2{X: 23 * int32(w.X5), Y: 23 * int32(w.Y6)}
		if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
			return
		}
	}
	if w.Flags4&0x40 != 0 {
		*m.h.WallWindowCountPtr()++
	}
}

// WriteWindowWall implements sub_4294B0.
func (m *MapIO) WriteWindowWall(w *server.Wall, corners *MapCorners) {
	if corners != nil {
		pt := Int2{X: 23 * int32(w.X5), Y: 23 * int32(w.Y6)}
		if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
			return
		}
	}
	if w.Flags4&0x40 != 0 {
		pt := Int2{X: int32(w.X5), Y: int32(w.Y6)}
		m.rw(unsafe.Pointer(&pt), 8)
	}
}

// RWWindowWalls implements nox_server_mapRWWindowWalls_4292C0.
func (m *MapIO) RWWindowWalls(corners *MapCorners) int {
	ver := int32(2)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 2 {
		return 0
	}
	cntPtr := m.h.WallWindowCountPtr()
	if m.isReadOnly() {
		m.rw(unsafe.Pointer(cntPtr), 2)
		if int16(*cntPtr) > 0 {
			var last *server.Wall
			var pt Int2
			var bounds Int4
			for i := int32(0); i < int32(int16(*cntPtr)); i++ {
				m.rw(unsafe.Pointer(&pt), 8)
				if corners != nil {
					wsz := m.h.MapWallSize()
					ComputeMapBounds(corners, &bounds)
					pt.X += bounds.MinX/23 - wsz.X
					pt.Y += bounds.MinY/23 - wsz.Y
				}
				var w *server.Wall
				if m.h.HasGameFlag(0x400000) {
					if node := m.GetPendingWall(pt.X, pt.Y); node != nil {
						w = (*server.Wall)(node.Value)
						last = w
					} else {
						w = last
					}
				} else {
					w = m.h.GetWallAtGrid(pt.X, pt.Y)
					last = w
				}
				if w != nil {
					w.Flags4 |= 0x40
					if int16(ver) < 2 {
						w.Field2 = 0
					}
				}
			}
		}
		return 1
	}
	*cntPtr = 0
	m.h.WallForeach(func(w *server.Wall) { m.CountWindowWall(w, corners) })
	m.rw(unsafe.Pointer(cntPtr), 2)
	m.h.WallForeach(func(w *server.Wall) { m.WriteWindowWall(w, corners) })
	return 1
}

// CountDestructableWall implements nox_xxx_wall_4296E0.
func (m *MapIO) CountDestructableWall(w *server.Wall, corners *MapCorners) {
	if corners != nil {
		pt := Int2{X: 23 * int32(w.X5), Y: 23 * int32(w.Y6)}
		if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
			return
		}
	}
	if w.Flags4&8 != 0 {
		*m.h.WallDestructCountPtr()++
	}
}

// WriteDestructableWall implements sub_429740.
func (m *MapIO) WriteDestructableWall(w *server.Wall, corners *MapCorners) {
	if corners != nil {
		pt := Int2{X: 23 * int32(w.X5), Y: 23 * int32(w.Y6)}
		if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
			return
		}
	}
	if w.Flags4&8 != 0 {
		pt := Int2{X: int32(w.X5), Y: int32(w.Y6)}
		m.rw(unsafe.Pointer(&pt), 8)
	}
}

// RWDestructableWalls implements nox_server_mapRWDestructableWalls_429530.
func (m *MapIO) RWDestructableWalls(corners *MapCorners) int {
	ver := int32(1)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 1 {
		return 0
	}
	cntPtr := m.h.WallDestructCountPtr()
	seqPtr := m.h.WallDestructSeqPtr()
	if m.isReadOnly() {
		m.rw(unsafe.Pointer(cntPtr), 2)
		if int16(*cntPtr) > 0 {
			var last *server.Wall
			var pt Int2
			var bounds Int4
			for i := int32(0); i < int32(int16(*cntPtr)); i++ {
				m.rw(unsafe.Pointer(&pt), 8)
				if corners != nil {
					wsz := m.h.MapWallSize()
					ComputeMapBounds(corners, &bounds)
					pt.X += bounds.MinX/23 - wsz.X
					pt.Y += bounds.MinY/23 - wsz.Y
				}
				var w *server.Wall
				if m.h.HasGameFlag(0x400000) {
					if node := m.GetPendingWall(pt.X, pt.Y); node != nil {
						w = (*server.Wall)(node.Value)
						last = w
					} else {
						w = last
					}
				} else {
					w = m.h.GetWallAtGrid(pt.X, pt.Y)
					last = w
				}
				if w != nil {
					w.Flags4 |= 8
					w.Field10 = uint16(*seqPtr)
					*seqPtr++
					if !m.h.HasGameFlag(0x400000) {
						m.h.WallBreakableListAdd(unsafe.Pointer(w))
					}
				}
			}
		}
		return 1
	}
	*cntPtr = 0
	m.h.WallForeach(func(w *server.Wall) { m.CountDestructableWall(w, corners) })
	m.rw(unsafe.Pointer(cntPtr), 2)
	m.h.WallForeach(func(w *server.Wall) { m.WriteDestructableWall(w, corners) })
	return 1
}

// CountSecretWall implements sub_429A00.
func (m *MapIO) CountSecretWall(w *server.Wall, corners *MapCorners) {
	if corners != nil {
		pt := Int2{X: 23 * int32(w.X5), Y: 23 * int32(w.Y6)}
		if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
			return
		}
	}
	if w.Flags4&4 != 0 {
		*m.h.WallSecretCountPtr()++
	}
}

// WriteSecretWall implements sub_429A60.
func (m *MapIO) WriteSecretWall(w *server.Wall, corners *MapCorners) {
	if corners != nil {
		pt := Int2{X: 23 * int32(w.X5), Y: 23 * int32(w.Y6)}
		if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
			return
		}
	}
	if w.Flags4&4 != 0 {
		sec := (*server.SecretWallData)(w.Data)
		pt := Int2{X: int32(w.X5), Y: int32(w.Y6)}
		m.rw(unsafe.Pointer(&pt), 8)
		m.rw(unsafe.Pointer(&sec.Delay), 4)
		m.rw(unsafe.Pointer(&sec.Flags), 1)
		m.rw(unsafe.Pointer(&sec.State), 1)
		m.rw(unsafe.Pointer(&sec.Progress), 1)
		m.rw(unsafe.Pointer(&sec.Ticks), 4)
		m.rw(unsafe.Pointer(&sec.Players), 4)
	}
}

// RWSecretWalls implements nox_server_mapRWSecretWalls_4297C0.
func (m *MapIO) RWSecretWalls(corners *MapCorners) int {
	ver := int32(2)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 2 {
		return 0
	}
	cntPtr := m.h.WallSecretCountPtr()
	seqPtr := m.h.WallSecretSeqPtr()
	if !m.isReadOnly() {
		*cntPtr = 0
		m.h.WallForeach(func(w *server.Wall) { m.CountSecretWall(w, corners) })
		m.rw(unsafe.Pointer(cntPtr), 2)
		m.h.WallForeach(func(w *server.Wall) { m.WriteSecretWall(w, corners) })
		return 1
	}
	m.rw(unsafe.Pointer(cntPtr), 2)
	if *cntPtr == 0 {
		return 1
	}
	var last *server.Wall
	var bounds Int4
	for i := int32(0); i < int32(int16(*cntPtr)); i++ {
		sec := (*server.SecretWallData)(m.h.Calloc(1, unsafe.Sizeof(server.SecretWallData{})))
		m.rw(unsafe.Pointer(&sec.X), 8)
		m.rw(unsafe.Pointer(&sec.Delay), 4)
		m.rw(unsafe.Pointer(&sec.Flags), 1)
		sec.State = 0
		if int16(ver) >= 2 {
			m.rw(unsafe.Pointer(&sec.State), 1)
			m.rw(unsafe.Pointer(&sec.Progress), 1)
			m.rw(unsafe.Pointer(&sec.Ticks), 4)
			m.rw(unsafe.Pointer(&sec.Players), 4)
		}
		if corners != nil {
			wsz := m.h.MapWallSize()
			ComputeMapBounds(corners, &bounds)
			sec.X += bounds.MinX/23 - wsz.X
			sec.Y += bounds.MinY/23 - wsz.Y
		}
		var w *server.Wall
		if !m.h.HasGameFlag(0x400000) {
			last = m.h.GetWallAtGrid(sec.X, sec.Y)
			w = last
		} else {
			if node := m.GetPendingWall(sec.X, sec.Y); node != nil {
				w = (*server.Wall)(node.Value)
				last = w
			} else {
				w = last
			}
		}
		if w != nil {
			w.Data = unsafe.Pointer(sec)
			w.Flags4 |= 4
			w.Field10 = uint16(*seqPtr)
			*seqPtr++
			sec.Wall = w
			if sec.State == 0 {
				if sec.Flags&8 != 0 {
					sec.Players = -1
					sec.State = 3
					sec.Progress = 23
				} else {
					sec.Players = 0
					sec.State = 1
					sec.Progress = 0
				}
			}
			if !m.h.HasGameFlag(0x400000) {
				m.h.WallSecretBlock(sec)
			}
		}
	}
	return 1
}

// ExtendWallBounds implements sub_42A0F0.
func (m *MapIO) ExtendWallBounds(w *server.Wall) int32 {
	minX, minY, maxX, maxY := m.h.WallBoundsMinMaxPtrs()
	x, y := int32(w.X5), int32(w.Y6)
	if x < *minX {
		*minX = x
	}
	if x > *maxX {
		*maxX = x
	}
	if y < *minY {
		*minY = y
	}
	if y > *maxY {
		*maxY = y
	}
	return y
}

// AssignLegacyWallVariation implements sub_42A650.
func (m *MapIO) AssignLegacyWallVariation(w *server.Wall) uintptr {
	dir := w.Dir0
	w.Field2 = 0
	if dir == 0 || dir == 1 {
		w.Field2 = w.X5 % 3
	}
	spr := m.h.WallSprite(int(w.Tile1), int(dir), int(w.Field2), int(uint8(w.Flags4)>>2&2))
	if spr == 0 {
		w.Field2 = 0
	}
	return spr
}

// RWWallMap implements nox_server_mapRWWallMap_429B20.
func (m *MapIO) RWWallMap(corners *MapCorners) int {
	wallFlags := m.h.MapWallFlags()
	magicTile := m.h.WallMagicTilePtr()
	if *magicTile == 0 {
		*magicTile = m.h.WallTileByName("MagicWallSystemUseOnly")
	}
	m.ClearSecretWallCounter()
	m.ClearBreakableWallCounter()
	ver := int32(7)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 7 {
		return 0
	}
	if int16(ver) < 6 {
		return m.RWWallMapLegacy(int16(ver), corners)
	}
	minX, minY, maxX, maxY := m.h.WallBoundsMinMaxPtrs()
	var w, h int32
	var bounds Int4
	if !m.isReadOnly() {
		if corners != nil {
			ComputeMapBounds(corners, &bounds)
			*minX = bounds.MinX / 23
			*maxX = bounds.MaxX / 23
			*minY = bounds.MinY / 23
			*maxY = bounds.MaxY / 23
		} else {
			*minY = 256
			*minX = 256
			*maxY = 0
			*maxX = 0
			m.h.WallForeach(func(wall *server.Wall) { m.ExtendWallBounds(wall) })
		}
		w = *maxX - *minX + 1
		h = *maxY - *minY + 1
	}
	m.rw(unsafe.Pointer(minX), 4)
	m.rw(unsafe.Pointer(minY), 4)
	m.rw(unsafe.Pointer(&w), 4)
	m.rw(unsafe.Pointer(&h), 4)
	if m.isReadOnly() {
		var offX, offY int32
		if corners != nil {
			ComputeMapBounds(corners, &bounds)
			offX = bounds.MinX/23 - *minX
			*minX = bounds.MinX / 23
			offY = bounds.MinY/23 - *minY
			*minY = bounds.MinY / 23
		}
		var rawX int8
		m.rw(unsafe.Pointer(&rawX), 1)
		if rawX == -1 {
			return 1
		}
		var rawDir int32
		for rawX != -1 {
			var rawY byte
			m.rw(unsafe.Pointer(&rawY), 1)
			gx := uint8(int8(offX) + rawX)
			gy := uint8(offY + int32(rawY))
			m.rw(unsafe.Pointer(&rawDir), 1)
			hiBit := uint8(rawDir) >> 7
			dir := uint8(rawDir) & 0x7F
			var wall *server.Wall
			skipDir := false
			if m.h.HasGameFlag(0x400000) {
				wall = (*server.Wall)(m.AllocPendingWall(gx, gy).Value)
			} else {
				existing := m.h.GetWallAtGrid(int32(gx), int32(gy))
				if existing != nil {
					if wallFlags&1 != 0 {
						existing.Dir0 = m.h.WallCombineDir(existing.Dir0, dir)
					} else {
						existing.Dir0 = dir
					}
					wall = existing
					skipDir = true
				} else {
					wall = m.h.CreateWallAtGrid(int32(gx), int32(gy))
					if wall == nil {
						return 0
					}
				}
			}
			if !skipDir {
				wall.Dir0 = dir
			}
			if hiBit != 0 {
				wall.Flags4 |= 0x80
			}
			m.rw(unsafe.Pointer(&wall.Tile1), 1)
			m.rw(unsafe.Pointer(&wall.Field2), 1)
			if wallFlags&1 != 0 && int32(wall.Field2) >= int32(m.h.WallMaxVariation(int(wall.Tile1), int(wall.Dir0), 0)) {
				wall.Field2 = 0
			}
			wall.Health7 = m.h.WallHPByTile(int(wall.Tile1))
			if uint16(ver) == 6 {
				m.rw(unsafe.Pointer(&rawDir), 1)
				wall.Field8 = 1
				wall.Field12 = 0
			} else {
				m.rw(unsafe.Pointer(&wall.Field8), 1)
				m.rw(unsafe.Pointer(&rawDir), 1)
				wall.Field12 = uint32(uint8(rawDir))
			}
			m.rw(unsafe.Pointer(&rawX), 1)
		}
		return 1
	}

	for gy := *minY; gy <= *minY+h; gy++ {
		for gx := *minX; gx <= *minX+w; gx++ {
			wall := m.h.GetWallAtGrid(gx, gy)
			if wall != nil && wall.Tile1 != *magicTile {
				ok := true
				if corners != nil {
					pt := Int2{X: 23 * int32(wall.X5), Y: 23 * int32(wall.Y6)}
					ok = PointInDiamond(&pt, unsafe.Pointer(corners))
				}
				if ok {
					m.rw(unsafe.Pointer(&wall.X5), 1)
					m.rw(unsafe.Pointer(&wall.Y6), 1)
					dir := wall.Dir0
					m.rw(unsafe.Pointer(&dir), 1)
					m.rw(unsafe.Pointer(&wall.Tile1), 1)
					m.rw(unsafe.Pointer(&wall.Field2), 1)
					center := Int2{X: 23*int32(wall.X5) + 11, Y: 23*int32(wall.Y6) + 11}
					poly := m.FindPolygonAt(&center, 0)
					if poly == nil {
						poly = m.FindPolygonNear(&center, 10.0, 0)
					}
					region := byte(100)
					if poly != nil {
						region = poly.Region
					}
					m.rw(unsafe.Pointer(&region), 1)
					var f12 byte
					if !m.h.HasGameFlag(0x200000) {
						f12 = byte(wall.Field12)
					}
					m.rw(unsafe.Pointer(&f12), 1)
				}
			}
		}
	}
	end := int8(-1)
	m.rw(unsafe.Pointer(&end), 1)
	return 1
}

// RWWallMapLegacy implements sub_42A150 (wall map format versions 1..5).
func (m *MapIO) RWWallMapLegacy(ver int16, corners *MapCorners) int {
	wallFlags := m.h.MapWallFlags()
	minX, minY, maxX, maxY := m.h.WallBoundsMinMaxPtrs()
	var w, h int32
	var bounds Int4
	if !m.isReadOnly() {
		if corners != nil {
			ComputeMapBounds(corners, &bounds)
			*minX = bounds.MinX / 23
			*maxX = bounds.MaxX / 23
			*minY = bounds.MinY / 23
			*maxY = bounds.MaxY / 23
		} else {
			*minY = 256
			*minX = 256
			*maxY = 0
			*maxX = 0
			m.h.WallForeach(func(wall *server.Wall) { m.ExtendWallBounds(wall) })
		}
		w = *maxX - *minX + 1
		h = *maxY - *minY + 1
	}
	m.rw(unsafe.Pointer(minX), 4)
	m.rw(unsafe.Pointer(minY), 4)
	m.rw(unsafe.Pointer(&w), 4)
	m.rw(unsafe.Pointer(&h), 4)
	if !m.isReadOnly() {
		for gy := *minY; gy <= *minY+h; gy++ {
			for gx := *minX; gx <= *minX+w; gx++ {
				wall := m.h.GetWallAtGrid(gx, gy)
				var dir byte
				if wall == nil {
					dir = 0xFF
				} else if corners != nil {
					pt := Int2{X: 23 * int32(wall.X5), Y: 23 * int32(wall.Y6)}
					if !PointInDiamond(&pt, unsafe.Pointer(corners)) {
						wall = nil
						dir = 0xFF
					} else {
						dir = wall.Dir0
					}
				} else {
					dir = wall.Dir0
				}
				m.rw(unsafe.Pointer(&dir), 1)
				if dir != 0xFF {
					m.rw(unsafe.Pointer(&wall.Tile1), 1)
					m.rw(unsafe.Pointer(&wall.Field2), 1)
					center := Int2{X: 23*int32(wall.X5) + 11, Y: 23*int32(wall.Y6) + 11}
					poly := m.FindPolygonAt(&center, 0)
					if poly == nil {
						poly = m.FindPolygonNear(&center, 10.0, 0)
					}
					region := byte(1)
					if poly != nil {
						region = poly.Region
					}
					m.rw(unsafe.Pointer(&region), 1)
					f12 := byte(wall.Field12)
					m.rw(unsafe.Pointer(&f12), 1)
				}
			}
		}
		return 1
	}
	if corners != nil {
		ComputeMapBounds(corners, &bounds)
		*minX = bounds.MinX / 23
		*minY = bounds.MinY / 23
	}
	for dy := int32(0); dy <= h; dy++ {
		for dx := int32(0); dx <= w; dx++ {
			var rawDir byte
			m.rw(unsafe.Pointer(&rawDir), 1)
			if rawDir == 0xFF {
				continue
			}
			hiBit := rawDir >> 7
			dir := rawDir & 0x7F
			var wall *server.Wall
			if !m.h.HasGameFlag(0x400000) {
				gx := dx + *minX
				gy := dy + *minY
				existing := m.h.GetWallAtGrid(gx, gy)
				var finalDir byte
				if existing != nil {
					wall = existing
					if wallFlags&1 != 0 {
						finalDir = m.h.WallCombineDir(existing.Dir0, dir)
					} else {
						finalDir = dir
					}
				} else {
					wall = m.h.CreateWallAtGrid(gx, gy)
					if wall == nil {
						return 0
					}
					finalDir = dir
				}
				wall.Dir0 = finalDir
			} else {
				node := m.AllocPendingWall(uint8(dx+int32(uint8(*minX))), uint8(dy+int32(uint8(*minY))))
				wall = (*server.Wall)(node.Value)
				wall.Dir0 = dir
			}
			if hiBit != 0 {
				wall.Flags4 |= 0x80
			}
			if ver < 2 {
				wall.Tile1 = 0
				wall.Health7 = m.h.WallHPByTile(0)
				wall.Field8 = 1
			} else {
				m.rw(unsafe.Pointer(&wall.Tile1), 1)
				if ver >= 3 {
					m.rw(unsafe.Pointer(&wall.Field2), 1)
				} else {
					m.AssignLegacyWallVariation(wall)
				}
				if wallFlags&1 != 0 && int32(wall.Field2) >= int32(m.h.WallMaxVariation(int(wall.Tile1), int(wall.Dir0), 0)) {
					wall.Field2 = 0
				}
				wall.Health7 = m.h.WallHPByTile(int(wall.Tile1))
				if ver < 4 {
					wall.Field8 = 1
				} else {
					m.rw(unsafe.Pointer(&wall.Field8), 1)
				}
				var f12 byte
				if ver >= 5 {
					m.rw(unsafe.Pointer(&f12), 1)
				}
				wall.Field12 = uint32(f12)
			}
		}
	}
	return 1
}
