package mapio

import "unsafe"

// TileAddNewSubtile implements nox_xxx_tileListAddNewSubtile_422160.
func (m *MapIO) TileAddNewSubtile(img, vari, f8, f12 uint32) *Tile {
	headPtr := m.h.TileFreeListPtr()
	res := (*Tile)(*headPtr)
	if res == nil {
		pool := unsafe.Slice((*Tile)(m.h.Calloc(10, unsafe.Sizeof(Tile{}))), 10)
		*headPtr = unsafe.Pointer(&pool[0])
		for i := 0; i < len(pool)-1; i++ {
			pool[i].Next = &pool[i+1]
		}
		res = &pool[0]
	}
	*headPtr = unsafe.Pointer(res.Next)
	res.Image = img
	res.Variation = vari
	res.Field8 = f8
	res.Field12 = f12
	res.Next = nil
	return res
}

// TileFreeOne implements nox_xxx_tileFreeTileOne_4221E0.
func (m *MapIO) TileFreeOne(t *Tile) *Tile {
	headPtr := m.h.TileFreeListPtr()
	t.Next = (*Tile)(*headPtr)
	*headPtr = unsafe.Pointer(t)
	return t
}

// TileFreeChain implements nox_xxx_tileFreeTile_422200.
func (m *MapIO) TileFreeChain(t *Tile) *Tile {
	cur := t.Next
	for cur != nil {
		next := cur.Next
		m.TileFreeOne(cur)
		cur = next
	}
	t.Next = nil
	return cur
}

// TileReadOne implements nox_xxx_tileReadOne_422A40.
func (m *MapIO) TileReadOne(t *Tile) byte {
	b := uint8(t.Image)
	m.rw(unsafe.Pointer(&b), 1)
	w := uint16(t.Variation)
	t.Image = uint32(b)
	m.rw(unsafe.Pointer(&w), 2)
	b8 := uint8(t.Field8)
	t.Variation = uint32(int32(int16(w)))
	b = b8
	m.rw(unsafe.Pointer(&b), 1)
	b12 := uint8(t.Field12)
	t.Field8 = uint32(b)
	b = b12
	m.rw(unsafe.Pointer(&b), 1)
	t.Field12 = uint32(b)

	var cnt uint8
	for cur := t.Next; cur != nil; cur = cur.Next {
		cnt++
	}
	m.rw(unsafe.Pointer(&cnt), 1)
	var result byte
	if m.isReadOnly() {
		t.Next = nil
		tail := t
		for i := 0; i < int(cnt); i++ {
			sub := m.TileAddNewSubtile(0, 0, 0, 0)
			m.rw(unsafe.Pointer(&b), 1)
			sub.Image = uint32(b)
			m.rw(unsafe.Pointer(&w), 2)
			sub.Variation = uint32(int32(int16(w)))
			m.rw(unsafe.Pointer(&b), 1)
			sub.Field8 = uint32(b)
			result = byte(m.rw(unsafe.Pointer(&b), 1))
			sub.Field12 = uint32(b)
			tail.Next = sub
			tail = sub
		}
	} else {
		for cur := t.Next; cur != nil; cur = cur.Next {
			b = uint8(cur.Image)
			m.rw(unsafe.Pointer(&b), 1)
			w = uint16(cur.Variation)
			m.rw(unsafe.Pointer(&w), 2)
			b = uint8(cur.Field8)
			m.rw(unsafe.Pointer(&b), 1)
			b = uint8(cur.Field12)
			result = byte(m.rw(unsafe.Pointer(&b), 1))
		}
	}
	return result
}

// RWFloorMap implements nox_server_mapRWFloorMap_422230.
func (m *MapIO) RWFloorMap(corners *MapCorners) int {
	ver := uint32(4)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 4 {
		return 0
	}
	if int16(ver) <= 3 {
		return m.RWFloorMapLegacy(int32(ver), corners)
	}
	var x0, y0, w, h int32
	var maxY, maxX int32
	var bounds Int4
	if m.isReadOnly() {
		m.rw(unsafe.Pointer(&x0), 4)
		m.rw(unsafe.Pointer(&y0), 4)
		m.rw(unsafe.Pointer(&w), 4)
		m.rw(unsafe.Pointer(&h), 4)
		if corners != nil {
			ComputeMapBounds(corners, &bounds)
			offX := bounds.MinX/23 - x0
			offY := bounds.MinY/23 - y0
			var key uint32
			m.rw(unsafe.Pointer(&key), 2)
			for uint16(key) != 0xFFFF {
				k := uint16(key)
				gx := offX + int32(k>>8)
				gy := offY + int32(uint8(k))
				var dst *Tile
				if ((uint8(offY) + uint8(k)) & 1) != 0 {
					tx := (23*gx - 23) / 46
					ty := (23*gy + 23) / 46
					if m.h.HasGameFlag(0x400000) {
						dst = m.AllocPendingTile(tx, ty, 1).Tile
					} else {
						cell := m.h.FloorCellAt(int(tx), int(ty))
						cell.Flags |= 0x1
						dst = (*Tile)(unsafe.Pointer(&cell.First))
					}
				} else {
					tx := 23 * gx / 46
					ty := 23 * gy / 46
					if m.h.HasGameFlag(0x400000) {
						dst = m.AllocPendingTile(tx, ty, 2).Tile
					} else {
						cell := m.h.FloorCellAt(int(tx), int(ty))
						cell.Flags |= 0x2
						dst = (*Tile)(unsafe.Pointer(&cell.Second))
					}
				}
				m.TileReadOne(dst)
				m.rw(unsafe.Pointer(&key), 2)
			}
			return 1
		}
		capN := m.h.FloorGridCap()
		for i := 0; i < capN; i++ {
			for j := 0; j < capN; j++ {
				m.h.FloorCellAt(j, i).Flags = 0
			}
		}
		var key uint32
		m.rw(unsafe.Pointer(&key), 2)
		for uint16(key) != 0xFFFF {
			k := uint16(key)
			tx := int((k >> 8) & 0x7F)
			ty := int(k & 0x7F)
			if (k & 0x8000) != 0 {
				cell := m.h.FloorCellAt(tx, ty)
				cell.Flags |= 0x1
				m.TileReadOne((*Tile)(unsafe.Pointer(&cell.First)))
			}
			if (k & 0x80) != 0 {
				cell := m.h.FloorCellAt(tx, ty)
				cell.Flags |= 0x2
				m.TileReadOne((*Tile)(unsafe.Pointer(&cell.Second)))
			}
			m.rw(unsafe.Pointer(&key), 2)
		}
		return 1
	}

	if corners != nil {
		ComputeMapBounds(corners, &bounds)
		x0 = bounds.MinX / 23
		maxX = bounds.MaxX / 23
		maxY = bounds.MaxY / 23
		y0 = bounds.MinY / 23
		w = maxX - x0 + 1
		h = maxY - y0 + 1
	} else {
		capN := m.h.FloorGridCap()
		found := false
		for y := 0; y < capN && !found; y++ {
			for x := 0; x < capN; x++ {
				if m.h.FloorCellAt(x, y).Flags != 0 {
					y0 = int32(y)
					found = true
					break
				}
			}
		}
		if !found {
			return 1
		}
		found = false
		for y := 127; y >= 0 && !found; y-- {
			for x := 0; x < capN; x++ {
				if m.h.FloorCellAt(x, y).Flags != 0 {
					maxY = int32(y)
					found = true
					break
				}
			}
		}
		found = false
		for x := 0; x < capN && !found; x++ {
			for y := 0; y < capN; y++ {
				if m.h.FloorCellAt(x, y).Flags != 0 {
					x0 = int32(x)
					found = true
					break
				}
			}
		}
		found = false
		for x := capN - 1; x >= 0 && !found; x-- {
			for y := 0; y < capN; y++ {
				if m.h.FloorCellAt(x, y).Flags != 0 {
					maxX = int32(x)
					found = true
					break
				}
			}
		}
		w = maxX - x0 + 1
		h = maxY - y0 + 1
	}
	m.rw(unsafe.Pointer(&x0), 4)
	m.rw(unsafe.Pointer(&y0), 4)
	m.rw(unsafe.Pointer(&w), 4)
	m.rw(unsafe.Pointer(&h), 4)
	if corners != nil {
		var pt Int2
		for gy := y0; gy <= maxY; gy++ {
			px := 23*x0 + 11
			for gx := x0; gx <= maxX; gx++ {
				if ((uint8(gy) + uint8(gx)) & 1) == 0 {
					var half *FloorHalf
					if (gy & 1) != 0 {
						cell := m.h.FloorCellAt(int((px-34)/46), int(23*(gy+1)/46))
						if (cell.Flags & 1) != 0 {
							half = &cell.First
						}
					} else {
						cell := m.h.FloorCellAt(int((px-11)/46), int(23*gy/46))
						if (cell.Flags & 2) != 0 {
							half = &cell.Second
						}
					}
					if half != nil {
						pt = Int2{X: px, Y: 23*gy + 34}
						if PointInDiamond(&pt, unsafe.Pointer(corners)) {
							hdr := uint32(gy) | (uint32(uint8(gx)) << 8)
							m.rw(unsafe.Pointer(&hdr), 2)
							m.TileReadOne((*Tile)(unsafe.Pointer(half)))
						}
					}
				}
				px += 23
			}
		}
		end := uint32(0xFFFF)
		m.rw(unsafe.Pointer(&end), 2)
		return 1
	}
	for gy := y0; gy <= maxY; gy++ {
		for gx := x0; gx <= maxX; gx++ {
			cell := m.h.FloorCellAt(int(gx), int(gy))
			fl := cell.Flags
			if (fl & 3) != 0 {
				hdr := uint32(gy) | (uint32(uint8(gx)) << 8)
				if (fl & 1) != 0 {
					hdr |= 0x8000
				}
				if (fl & 2) != 0 {
					hdr |= 0x80
				}
				m.rw(unsafe.Pointer(&hdr), 2)
			}
			cell = m.h.FloorCellAt(int(gx), int(gy))
			if (cell.Flags & 1) != 0 {
				m.TileReadOne((*Tile)(unsafe.Pointer(&cell.First)))
			}
			cell = m.h.FloorCellAt(int(gx), int(gy))
			if (cell.Flags & 2) != 0 {
				m.TileReadOne((*Tile)(unsafe.Pointer(&cell.Second)))
			}
		}
	}
	end := uint32(0xFFFF)
	m.rw(unsafe.Pointer(&end), 2)
	return 1
}

// RWFloorMapLegacy implements nox_xxx_tile_422C10 (floor format version 3).
func (m *MapIO) RWFloorMapLegacy(ver int32, corners *MapCorners) int {
	if int16(ver) < 3 {
		return 0
	}
	writeData := func(p unsafe.Pointer, n int) { m.rw(p, uintptr(n)) }
	var x0, y0, w, h int32
	var maxX, maxY int32
	var bounds Int4
	if !m.isReadOnly() {
		if corners != nil {
			ComputeMapBounds(corners, &bounds)
			x0 = bounds.MinX / 23
			maxX = bounds.MaxX / 23
			y0 = bounds.MinY / 23
			maxY = bounds.MaxY / 23
			w = maxX - x0 + 1
			h = maxY - y0 + 1
		} else {
			capN := m.h.FloorGridCap()
			found := false
			for y := 0; y < capN && !found; y++ {
				for x := 0; x < capN; x++ {
					if m.h.FloorCellAt(x, y).Flags != 0 {
						y0 = int32(y)
						found = true
						break
					}
				}
			}
			if !found {
				return 1
			}
			found = false
			for y := 127; y >= 0 && !found; y-- {
				for x := 0; x < capN; x++ {
					if m.h.FloorCellAt(x, y).Flags != 0 {
						maxY = int32(y)
						found = true
						break
					}
				}
			}
			found = false
			for x := 0; x < 128 && !found; x++ {
				for y := 0; y < capN; y++ {
					if m.h.FloorCellAt(x, y).Flags != 0 {
						x0 = int32(x)
						found = true
						break
					}
				}
			}
			found = false
			for x := capN - 1; x >= 0 && !found; x-- {
				for y := 0; y < capN; y++ {
					if m.h.FloorCellAt(x, y).Flags != 0 {
						maxX = int32(x)
						found = true
						break
					}
				}
			}
			w = maxX - x0 + 1
			h = maxY - y0 + 1
		}
		m.rw(unsafe.Pointer(&x0), 4)
		m.rw(unsafe.Pointer(&y0), 4)
		m.rw(unsafe.Pointer(&w), 4)
		m.rw(unsafe.Pointer(&h), 4)
		if corners == nil {
			for gy := y0; gy <= maxY; gy++ {
				for gx := x0; gx <= maxX; gx++ {
					cell := m.h.FloorCellAt(int(gx), int(gy))
					m.rw(unsafe.Pointer(&cell.Flags), 1)
					if (cell.Flags & 1) != 0 {
						cell.First.WriteToMap(writeData)
					}
					if (cell.Flags & 2) != 0 {
						cell.Second.WriteToMap(writeData)
					}
				}
			}
			return 1
		}
		var pt Int2
		for gy := y0; gy <= maxY; gy++ {
			px := 23*x0 + 11
			for gx := x0; gx <= maxX; gx++ {
				wrote := false
				if ((uint8(gy) + uint8(gx)) & 1) == 0 {
					var half *FloorHalf
					if (gy & 1) != 0 {
						cell := m.h.FloorCellAt(int((px-34)/46), int(23*(gy+1)/46))
						if (cell.Flags & 1) != 0 {
							half = &cell.First
						}
					} else {
						cell := m.h.FloorCellAt(int((px-11)/46), int(23*gy/46))
						if (cell.Flags & 2) != 0 {
							half = &cell.Second
						}
					}
					if half != nil {
						pt = Int2{X: px, Y: 23*gy + 34}
						if PointInDiamond(&pt, unsafe.Pointer(corners)) {
							one := uint8(1)
							m.rw(unsafe.Pointer(&one), 1)
							half.WriteToMap(writeData)
							wrote = true
						}
					}
				}
				if !wrote {
					var zero uint8
					m.rw(unsafe.Pointer(&zero), 1)
				}
				px += 23
			}
		}
		return 1
	}

	m.rw(unsafe.Pointer(&x0), 4)
	m.rw(unsafe.Pointer(&y0), 4)
	m.rw(unsafe.Pointer(&w), 4)
	m.rw(unsafe.Pointer(&h), 4)
	readHalf := func(half *FloorHalf) {
		m.rw(unsafe.Pointer(half), 16)
		var cnt uint8
		m.rw(unsafe.Pointer(&cnt), 1)
		if cnt != 0 {
			tail := (*Tile)(unsafe.Pointer(half))
			for i := uint8(0); i < cnt; i++ {
				sub := m.TileAddNewSubtile(0, 0, 0, 0)
				m.rw(unsafe.Pointer(sub), 16)
				tail.Next = sub
				tail = sub
			}
		} else {
			half.Edges = nil
		}
	}
	if corners == nil {
		capN := m.h.FloorGridCap()
		for y := 0; y < capN; y++ {
			for x := 0; x < capN; x++ {
				m.h.FloorCellAt(x, y).Flags = 0
			}
		}
		for y := y0; y < y0+h; y++ {
			for x := x0; x < x0+w; x++ {
				cell := m.h.FloorCellAt(int(x), int(y))
				m.rw(unsafe.Pointer(&cell.Flags), 1)
				if (cell.Flags & 1) != 0 {
					readHalf(&cell.First)
				}
				cell = m.h.FloorCellAt(int(x), int(y))
				if (cell.Flags & 2) != 0 {
					readHalf(&cell.Second)
				}
			}
		}
		return 1
	}
	ComputeMapBounds(corners, &bounds)
	x0 = bounds.MinX / 23
	y0 = bounds.MinY / 23
	for gy := y0; gy < y0+h; gy++ {
		px := 23 * x0
		for gx := x0; gx < x0+w; gx++ {
			var present uint8
			m.rw(unsafe.Pointer(&present), 1)
			if present != 0 {
				var half *FloorHalf
				if (gy & 1) != 0 {
					tx := (px - 23) / 46
					ty := (gy + 23) / 46
					if m.h.HasGameFlag(0x400000) {
						half = (*FloorHalf)(unsafe.Pointer(m.AllocPendingTile(tx, ty, 1).Tile))
					} else {
						cell := m.h.FloorCellAt(int(tx), int(ty))
						cell.Flags |= 1
						half = &cell.First
					}
				} else {
					tx := px / 46
					ty := gy / 46
					if m.h.HasGameFlag(0x400000) {
						half = (*FloorHalf)(unsafe.Pointer(m.AllocPendingTile(tx, ty, 2).Tile))
					} else {
						cell := m.h.FloorCellAt(int(tx), int(ty))
						cell.Flags |= 2
						half = &cell.Second
					}
				}
				readHalf(half)
			}
			px += 23
		}
	}
	return 1
}
