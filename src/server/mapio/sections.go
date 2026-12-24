package mapio

import (
	"io"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// RWObjectTOC implements nox_server_mapRWObjectTOC_428B30.
func (m *MapIO) RWObjectTOC() int {
	ver := int32(1)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 1 {
		return 0
	}
	m.h.TOCClear()
	if m.isReadOnly() {
		var cnt, tocID, slen int32
		var buf [256]byte
		m.rw(unsafe.Pointer(&cnt), 2)
		for i := uint16(0); i < uint16(cnt); i++ {
			m.rw(unsafe.Pointer(&tocID), 2)
			m.rw(unsafe.Pointer(&slen), 1)
			n := uint8(slen)
			m.rw(unsafe.Pointer(&buf[0]), uintptr(n))
			buf[n] = 0
			name := string(buf[:n])
			var typeID uint16
			if !m.h.HasGameFlag(2) || m.h.HasGameFlag(1) {
				typeID = uint16(m.h.ObjectTypeIDByName(name))
			} else {
				typeID = uint16(m.h.SpriteTypeIDByName(name))
			}
			m.h.TOCSetEntry(int(typeID), uint16(tocID))
		}
		return 1
	}
	m.h.TOCBuild()
	cnt := int32(m.h.TOCCount())
	m.rw(unsafe.Pointer(&cnt), 2)
	defCnt := m.h.UnitDefCount()
	if defCnt == 0 {
		return 1
	}
	for i := uint16(0); uint32(i) < uint32(defCnt); i++ {
		tocID := m.h.TOCGetIDByType(int(i))
		if tocID != 0 {
			id32 := int32(tocID)
			m.rw(unsafe.Pointer(&id32), 2)
			name := []byte(m.h.UnitNameByTypeInd(int(i)))
			slen := int32(uint8(len(name)))
			m.rw(unsafe.Pointer(&slen), 1)
			if len(name) > 0 {
				m.rw(unsafe.Pointer(&name[0]), uintptr(uint8(slen)))
			}
		}
	}
	return 1
}

// RWPolygons implements nox_server_mapRWPolygons_428CD0.
func (m *MapIO) RWPolygons(corners *MapCorners) int {
	if corners != nil {
		return 1
	}
	ver := int32(4)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 4 {
		return 0
	}
	xf := m.h.XFer()
	if m.isReadOnly() {
		var secrets int
		var cnt uint32
		var fileInd, slen, unused int32
		var pt [2]float32
		var rgb12 [12]byte
		m.rw(unsafe.Pointer(&cnt), 4)
		for i := uint32(1); i <= cnt; i++ {
			m.rw(unsafe.Pointer(&fileInd), 4)
			m.rw(unsafe.Pointer(&pt[0]), 8)
			if m.SetVertex(math.Float32bits(pt[0]), math.Float32bits(pt[1]), i, fileInd) == nil {
				return 0
			}
			if int16(ver) < 3 {
				m.rw(unsafe.Pointer(&unused), 4)
			}
		}
		m.rw(unsafe.Pointer(&cnt), 4)
		for i := uint32(1); i <= cnt; i++ {
			poly := m.NewPolygon()
			if poly == nil {
				return 0
			}
			m.rw(unsafe.Pointer(&slen), 1)
			n := uint8(slen)
			saved := (*SavedName)(unsafe.Pointer(poly))
			if int(n) >= len(saved.Name) {
				return 0
			}
			m.rw(unsafe.Pointer(&saved.Name[0]), uintptr(n))
			saved.Name[n] = 0
			if int16(ver) < 3 {
				m.rw(unsafe.Pointer(&unused), 4)
				m.rw(unsafe.Pointer(&rgb12[0]), 12)
				saved.Values[0] = rgb12[0]
				saved.Values[1] = rgb12[4]
				saved.Values[2] = rgb12[8]
			} else {
				var b int32
				m.rw(unsafe.Pointer(&b), 1)
				saved.Values[0] = uint8(b)
				m.rw(unsafe.Pointer(&b), 1)
				saved.Values[1] = uint8(b)
				m.rw(unsafe.Pointer(&b), 1)
				saved.Values[2] = uint8(b)
			}
			m.rw(unsafe.Pointer(&poly.Region), 1)
			m.rw(unsafe.Pointer(&poly.Count), 2)
			ids := (*uint32)(m.h.Calloc(uintptr(poly.Count), 4))
			poly.Indices = ids
			if ids == nil {
				return 0
			}
			m.rw(unsafe.Pointer(ids), uintptr(4*uint32(poly.Count)))
			m.RemapPolygonIndices(poly)
			poly.UpdateBounds(m.h.PolygonVertices()[:])
			if int16(ver) >= 2 {
				scripts := (*PolygonScripts)(poly.Scripts)
				var enterName, exitName *byte
				if scripts != nil {
					enterName = &scripts.Enter[0]
					exitName = &scripts.Exit[0]
				}
				xf.ReadWriteScriptHandler(&poly.Enter, enterName)
				xf.ReadWriteScriptHandler(&poly.Exit, exitName)
			}
			if int16(ver) >= 4 {
				m.rw(unsafe.Pointer(&poly.Flags), 4)
				if poly.Flags&1 != 0 {
					secrets++
				}
			}
		}
		m.h.SetSecretCount(secrets)
		return 1
	}

	var cnt uint32
	for v := m.FirstVertex(); v != nil; v = m.NextVertex(v) {
		cnt++
	}
	m.rw(unsafe.Pointer(&cnt), 4)
	for v := m.FirstVertex(); v != nil; v = m.NextVertex(v) {
		m.rw(unsafe.Pointer(&v.ID), 4)
		m.rw(unsafe.Pointer(&v.X), 8)
	}
	cnt = 0
	for p := m.FirstPolygon(); p != nil; p = m.NextPolygon(p) {
		cnt++
	}
	m.rw(unsafe.Pointer(&cnt), 4)
	if cnt == 0 {
		return 1
	}
	for p := m.FirstPolygon(); p != nil; p = m.NextPolygon(p) {
		saved := (*SavedName)(unsafe.Pointer(p))
		scripts := (*PolygonScripts)(p.Scripts)
		slen := int32(uint8(cStrLenSlice(saved.Name[:])))
		m.rw(unsafe.Pointer(&slen), 1)
		m.rw(unsafe.Pointer(&saved.Name[0]), uintptr(uint8(slen)))
		for k := 0; k < 3; k++ {
			b := int32(saved.Values[k])
			m.rw(unsafe.Pointer(&b), 1)
		}
		m.rw(unsafe.Pointer(&p.Region), 1)
		m.rw(unsafe.Pointer(&p.Count), 2)
		m.rw(unsafe.Pointer(p.Indices), uintptr(4*uint32(p.Count)))
		var enterName, exitName *byte
		if scripts != nil {
			enterName = &scripts.Enter[0]
			exitName = &scripts.Exit[0]
		}
		xf.ReadWriteScriptHandler(&p.Enter, enterName)
		xf.ReadWriteScriptHandler(&p.Exit, exitName)
		m.rw(unsafe.Pointer(&p.Flags), 4)
	}
	return 1
}

// RWAmbientData implements nox_server_mapRWAmbientData_429200.
func (m *MapIO) RWAmbientData() int {
	ver := int32(1)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) < 1 {
		return 0
	}
	if m.isReadOnly() {
		var rgb [3]int32
		m.rw(unsafe.Pointer(&rgb[0]), 4)
		m.rw(unsafe.Pointer(&rgb[1]), 4)
		m.rw(unsafe.Pointer(&rgb[2]), 4)
		m.h.SetAmbientColor(&rgb)
		if m.h.HasGameFlag(2097154) {
			u := [3]uint32{uint32(rgb[0]), uint32(rgb[1]), uint32(rgb[2])}
			m.h.SetClientLightColor(&u)
		}
		return 1
	}
	rgb := m.h.GetAmbientColor()
	m.rw(unsafe.Pointer(&rgb[0]), 4)
	m.rw(unsafe.Pointer(&rgb[1]), 4)
	m.rw(unsafe.Pointer(&rgb[2]), 4)
	return 1
}

// RWMapInfo implements nox_server_mapRWMapInfo_42A6E0.
func (m *MapIO) RWMapInfo() int {
	ver := int32(3)
	m.rw(unsafe.Pointer(&ver), 2)
	if ver > 3 {
		return 0
	}
	if ver >= 1 {
		fields := [][2]uintptr{
			{2408, 64},
			{2472, 512},
			{2984, 16},
			{3000, 64},
			{3064, 64},
			{3128, 128},
			{3256, 128},
			{3384, 256},
			{3640, 128},
			{3768, 32},
			{3800, 4},
		}
		for _, f := range fields {
			m.rw(m.h.MapInfoPtr(f[0]), f[1])
		}
		if ver == 2 {
			m.rw(m.h.MapInfoPtr(3804), 1)
			m.rw(m.h.MapInfoPtr(3805), 1)
		} else if m.isReadOnly() {
			*(*byte)(m.h.MapInfoPtr(3804)) = 2
			*(*byte)(m.h.MapInfoPtr(3805)) = 16
		}
	}
	if ver < 3 {
		d0, d1 := m.h.LegacyMapInfoDefaults()
		*(*byte)(m.h.MapInfoPtr(3806)) = d0
		*(*byte)(m.h.MapInfoPtr(3838)) = d1
	} else {
		for _, off := range [2]uintptr{3806, 3838} {
			p := m.h.MapInfoPtr(off)
			slen := int32(len(goStringPtr(p)))
			m.rw(unsafe.Pointer(&slen), 1)
			m.rw(p, uintptr(slen))
			unsafe.Slice((*byte)(p), int(slen)+1)[slen] = 0
		}
	}
	return 1
}

// FreeMapIntro implements sub_505060.
func (m *MapIO) FreeMapIntro() unsafe.Pointer {
	ptr := m.h.MapIntroBufPtr()
	res := *ptr
	if res != nil {
		m.h.Free(res)
		*ptr = nil
	}
	return res
}

// RWMapIntro implements nox_server_mapRWMapIntro_505080.
func (m *MapIO) RWMapIntro() int {
	editMode := m.h.HasGameFlag(0x200000)
	m.FreeMapIntro()
	mapName := m.h.MapName()
	path := m.h.FSRoot() + "\\maps\\" + mapName + "\\" + mapName + ".txt"

	ver := int32(1)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(1) > int16(ver) {
		return 0
	}
	var sz uint32
	var ch byte
	if m.isReadOnly() {
		m.rw(unsafe.Pointer(&sz), 4)
		if int32(sz) <= 0 {
			return 1
		}
		if m.h.HasGameFlag(0x400000) {
			m.h.CryptFile().Seek(int64(sz), io.SeekCurrent)
			return 1
		}
		var fp FileHandle
		var buf []byte
		if editMode {
			fp = m.h.FSCreate(path)
			if fp == nil {
				return 0
			}
		} else {
			p := m.h.Calloc(1, uintptr(sz))
			*m.h.MapIntroBufPtr() = p
			if p == nil {
				return 0
			}
			buf = unsafe.Slice((*byte)(p), sz)
		}
		for i := int32(0); i < int32(sz); i++ {
			m.rw(unsafe.Pointer(&ch), 1)
			if editMode {
				m.h.FSWrite(fp, unsafe.Pointer(&ch), 1)
			} else {
				buf[i] = ch
			}
		}
		if fp != nil {
			m.h.FSClose(fp)
		}
		return 1
	}
	if editMode {
		if fp := m.h.FSOpen(path); fp != nil {
			sz = uint32(m.h.FSFileSize(fp))
			m.rw(unsafe.Pointer(&sz), 4)
			for i := int32(0); i < int32(sz); i++ {
				m.h.FSRead(fp, unsafe.Pointer(&ch), 1)
				m.rw(unsafe.Pointer(&ch), 1)
			}
			m.h.FSClose(fp)
			return 1
		}
	}
	sz = 0
	m.rw(unsafe.Pointer(&sz), 4)
	return 1
}

// RWGroupData implements nox_server_mapRWGroupData_505C30.
func (m *MapIO) RWGroupData() int {
	ver := int32(3)
	wallFlags := m.h.MapWallFlags()
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 3 {
		return 0
	}
	if m.isReadOnly() {
		var groupCnt int32
		m.rw(unsafe.Pointer(&groupCnt), 4)
		if groupCnt <= 0 {
			return 1
		}
		var nameBuf [76]byte
		var vals [2]uint32
		curMap := m.h.CurrentMapFilename()
		for g := int32(0); g < groupCnt; g++ {
			var slen int32
			m.rw(unsafe.Pointer(&slen), 1)
			n := uint8(slen)
			m.rw(unsafe.Pointer(&nameBuf[0]), uintptr(n))
			nameBuf[n] = 0
			name := goStringSlice(nameBuf[:])
			if int16(ver) < 2 {
				if len(curMap)+1+len(name) >= 0x35 {
					return 0
				}
				name = curMap + ":" + name
			} else if uint16(ver) == 2 {
				_, rest, ok := strings.Cut(name, ":")
				if !ok {
					rest = ""
				}
				if len(curMap)+1+len(rest) >= 0x35 {
					return 0
				}
				name = curMap + ":" + rest
			}
			var kind int32
			var id int32
			m.rw(unsafe.Pointer(&kind), 1)
			m.rw(unsafe.Pointer(&id), 4)
			if (uint8(wallFlags) & 4) == 0 {
				if m.h.HasGameFlag(0x400000) {
					m.h.AddPendingMapGroup(name, uint32(id), byte(kind))
				} else if m.h.HasGameFlag(2097153) {
					m.h.AddMapGroup(name, uint32(id), byte(kind))
				}
			}
			var itemCnt int32
			m.rw(unsafe.Pointer(&itemCnt), 4)
			for j := int32(0); j < itemCnt; j++ {
				t := byte(kind)
				if t == 0 || t == 1 || t == 3 {
					m.rw(unsafe.Pointer(&vals[0]), 4)
				} else if t == 2 {
					m.rw(unsafe.Pointer(&vals[0]), 4)
					m.rw(unsafe.Pointer(&vals[1]), 4)
				} else {
					return 0
				}
				if (uint8(wallFlags) & 4) == 0 {
					if m.h.HasGameFlag(0x400000) {
						m.h.AddPendingMapGroupItem(&vals, uint32(id))
					} else {
						m.h.AddMapGroupItem(&vals, uint32(id))
					}
				}
			}
		}
		return 1
	}

	var groupCnt int32
	for g := m.h.FirstMapGroup(); g != nil; g = m.h.NextMapGroup(g) {
		groupCnt++
	}
	m.rw(unsafe.Pointer(&groupCnt), 4)
	for g := m.h.FirstMapGroup(); g != nil; g = m.h.NextMapGroup(g) {
		var name [77]byte
		n := copyZeroSlice(name[:], g.ID())
		kind := byte(g.GroupType())
		slen := byte(n + 1)
		m.rw(unsafe.Pointer(&slen), 1)
		m.rw(unsafe.Pointer(&name[0]), uintptr(slen))
		m.rw(unsafe.Pointer(&kind), 1)
		m.rw(unsafe.Pointer(&g.Ind), 4)
		var itemCnt int32
		for it := g.List; it != nil; it = it.Next8 {
			itemCnt++
		}
		m.rw(unsafe.Pointer(&itemCnt), 4)
		for it := g.List; it != nil; it = it.Next8 {
			if kind == 0 || kind == 1 || kind == 3 {
				m.rw(unsafe.Pointer(&it.Raw0), 4)
			} else if kind == 2 {
				m.rw(unsafe.Pointer(&it.Raw0), 4)
				m.rw(unsafe.Pointer(&it.Raw4), 4)
			} else {
				return 0
			}
		}
	}
	return 1
}

// RWWaypoints implements nox_server_mapRWWaypoints_506260.
func (m *MapIO) RWWaypoints(corners *MapCorners) int {
	ver := int32(4)
	m.rw(unsafe.Pointer(&ver), 2)
	if int16(ver) > 4 {
		return 0
	}
	var nameBuf [76]byte
	var bounds Int4
	if m.isReadOnly() {
		var wpCnt int32
		m.rw(unsafe.Pointer(&wpCnt), 4)
		for i := int32(0); i < wpCnt; i++ {
			var ind int32
			var px, py float32
			m.rw(unsafe.Pointer(&ind), 4)
			if int16(ver) < 4 {
				var ix, iy uint32
				m.rw(unsafe.Pointer(&ix), 4)
				px = float32(float64(ix))
				m.rw(unsafe.Pointer(&iy), 4)
				py = float32(float64(iy))
			} else {
				m.rw(unsafe.Pointer(&px), 4)
				m.rw(unsafe.Pointer(&py), 4)
			}
			if int16(ver) >= 3 {
				var slen byte
				m.rw(unsafe.Pointer(&slen), 1)
				if int(slen) >= len(nameBuf) {
					return 0
				}
				if slen != 0 {
					m.rw(unsafe.Pointer(&nameBuf[0]), uintptr(slen))
					nameBuf[slen] = 0
				} else {
					nameBuf[0] = m.h.DefaultWaypointNameByte()
				}
			}
			if corners != nil {
				wsz := m.h.MapWallSize()
				ComputeMapBounds(corners, &bounds)
				px = float32(float64(px) - float64(int32(23*uint32(wsz.X))) + float64(bounds.MinX) - 11.0)
				py = float32(float64(py) - float64(int32(23*uint32(wsz.Y))) + float64(bounds.MinY) - 11.0)
			}
			var wp *server.Waypoint
			if m.h.HasGameFlag(0x400000) {
				node := m.AllocPendingWaypoint(ind, px, py)
				if node == nil {
					return 0
				}
				wp = (*server.Waypoint)(node.Value)
			} else {
				wp = m.h.NewWaypoint(ind, px, py)
			}
			if wp == nil {
				return 0
			}
			if int16(ver) >= 3 {
				copyZeroSlice(wp.NameBuf[:], goStringSlice(nameBuf[:]))
			}
			m.rw(unsafe.Pointer(&wp.Flags), 4)
			if int16(ver) < 4 {
				var cnt32 uint32
				m.rw(unsafe.Pointer(&cnt32), 4)
				wp.PointsCnt = byte(cnt32)
			} else {
				m.rw(unsafe.Pointer(&wp.PointsCnt), 1)
			}
			cnt := int(wp.PointsCnt)
			if cnt > len(wp.Points) {
				return 0
			}
			if int16(ver) >= 2 {
				for j := 0; j < cnt; j++ {
					m.rw(unsafe.Pointer(&wp.Field348[j]), 4)
					m.rw(unsafe.Pointer(&wp.Points[j].Ind), 1)
				}
			} else {
				for j := 0; j < cnt; j++ {
					m.rw(unsafe.Pointer(&wp.Field348[j]), 4)
					wp.Points[j].Ind = 2
				}
			}
		}
		return 1
	}

	var wpCnt int32
	for wp := m.h.FirstWaypoint(); wp != nil; wp = m.h.NextWaypoint(wp) {
		if corners == nil {
			wpCnt++
		} else {
			pt := Int2{X: int32(int64(wp.PosVec.X)), Y: int32(int64(wp.PosVec.Y))}
			if PointInDiamond(&pt, unsafe.Pointer(corners)) {
				wpCnt++
			}
		}
	}
	m.rw(unsafe.Pointer(&wpCnt), 4)
	for wp := m.h.FirstWaypoint(); wp != nil; wp = m.h.NextWaypoint(wp) {
		include := corners == nil
		if !include {
			pt := Int2{X: int32(int64(wp.PosVec.X)), Y: int32(int64(wp.PosVec.Y))}
			include = PointInDiamond(&pt, unsafe.Pointer(corners))
		}
		if include {
			m.rw(unsafe.Pointer(&wp.Index), 4)
			m.rw(unsafe.Pointer(&wp.PosVec.X), 4)
			m.rw(unsafe.Pointer(&wp.PosVec.Y), 4)
			slen := byte(len(goStringSlice(wp.NameBuf[:])))
			m.rw(unsafe.Pointer(&slen), 1)
			m.rw(unsafe.Pointer(&wp.NameBuf[0]), uintptr(slen))
			fl := wp.Flags & 1
			m.rw(unsafe.Pointer(&fl), 4)
			m.rw(unsafe.Pointer(&wp.PointsCnt), 1)
			cnt := int(wp.PointsCnt)
			if cnt > len(wp.Points) {
				return 0
			}
			for j := 0; j < cnt; j++ {
				pt := &wp.Points[j]
				if pt.Waypoint == nil {
					return 0
				}
				m.rw(unsafe.Pointer(&pt.Waypoint.Index), 4)
				m.rw(unsafe.Pointer(&pt.Ind), 1)
			}
		}
	}
	return 1
}

// CountWallsMinBounds implements nox_xxx_mapCountWallsMB_51DEA0.
func (m *MapIO) CountWallsMinBounds(w *server.Wall) int32 {
	xPtr, yPtr := m.h.WallSaveMinXYPtrs()
	if int32(w.X5) < int32(*xPtr) {
		*xPtr = uint32(w.X5)
	}
	if int32(w.Y6) < int32(*yPtr) {
		*yPtr = uint32(w.Y6)
	}
	return int32(w.Y6)
}

// SaveStaticDrawables implements sub_51DED0.
func (m *MapIO) SaveStaticDrawables() int {
	return m.h.SaveStaticDrawablesLoop()
}

// SaveMap implements nox_xxx_mapSaveMap_51E010.
func (m *MapIO) SaveMap(path string, compress bool) int {
	magic := int32(-86050098)
	var nxzBuf [1024]byte
	n := copy(nxzBuf[:1023], path)
	if n >= 4 {
		n -= 4
		nxzBuf[n] = 0
	}
	ext := m.h.MapSaveExt()
	copy(nxzBuf[n:], ext[:])
	nxzPath := goStringSlice(nxzBuf[:])

	res := m.h.CryptOpen(path, 0, 19)
	if res == 0 {
		return 0
	}
	m.rw(unsafe.Pointer(&magic), 4)
	off := m.h.CryptFlush()
	if m.SaveMapBody() != 0 {
		m.h.CryptWriteChecksumAt(off)
		m.h.CryptClose()
		if !compress || m.h.CompressNXZ(path, nxzPath) {
			return 1
		}
		return 0
	}
	m.h.CryptClose()
	return 0
}

// SaveMapBody implements nox_xxx_map_51E140.
func (m *MapIO) SaveMapBody() int {
	xPtr, yPtr := m.h.WallSaveMinXYPtrs()
	*xPtr = 256
	*yPtr = 256
	m.h.WallForeach(func(w *server.Wall) { m.CountWallsMinBounds(w) })
	m.rw(unsafe.Pointer(xPtr), 4)
	m.rw(unsafe.Pointer(yPtr), 4)
	m.h.SetMapWallSize(Int2{X: int32(*xPtr), Y: int32(*yPtr)})
	m.h.MapSaveSetupWalls()
	if m.h.SaveMapSections() {
		m.h.MapSaveFinishWalls()
		var zero byte
		m.rw(unsafe.Pointer(&zero), 1)
		return 1
	}
	m.h.CryptClose()
	return 0
}
