package mapio

import (
	"math"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

const invalidPolySentinel = -559023410 // 0xDEADFACE as int32

// AddPointRemap implements sub_420C40.
func (m *MapIO) AddPointRemap(ind, fileInd uint32) *PolygonPointRemap {
	p := (*PolygonPointRemap)(m.h.Calloc(1, unsafe.Sizeof(PolygonPointRemap{})))
	if p != nil {
		head := m.h.PolygonRemapHeadPtr()
		p.Ind = ind
		p.FileInd = fileInd
		p.Next = *head
		*head = p
	}
	return p
}

// FreePointRemaps implements sub_420C70.
func (m *MapIO) FreePointRemaps() *PolygonPointRemap {
	head := m.h.PolygonRemapHeadPtr()
	p := *head
	for p != nil {
		next := p.Next
		m.h.Free(unsafe.Pointer(p))
		p = next
	}
	*head = nil
	return p
}

// FirstVertex implements nox_xxx_polygon_420CA0.
func (m *MapIO) FirstVertex() *PolygonVertex {
	n := *m.h.PolygonNextAnglePtr()
	if n <= 1 {
		return nil
	}
	verts := m.h.PolygonVertices()
	for v := uint32(1); v < n; v++ {
		if verts[v].Active != 0 {
			return &verts[v]
		}
	}
	return nil
}

// NextVertex implements nox_xxx_polygon_420CD0.
func (m *MapIO) NextVertex(cur *PolygonVertex) *PolygonVertex {
	n := *m.h.PolygonNextAnglePtr()
	verts := m.h.PolygonVertices()
	for v := cur.ID + 1; v < n; v++ {
		if verts[v].Active != 0 {
			return &verts[v]
		}
	}
	return nil
}

// AllocVertexIdx implements sub_420D10.
func (m *MapIO) AllocVertexIdx() uint32 {
	nextPtr := m.h.PolygonNextAnglePtr()
	n := *nextPtr
	if n > 1 {
		verts := m.h.PolygonVertices()
		for res := uint32(1); res < n; res++ {
			if verts[res].Active == 0 {
				return res
			}
		}
	}
	*nextPtr = n + 1
	return n
}

// SetVertex implements nox_xxx_polygonSetAngle_420D40.
func (m *MapIO) SetVertex(xBits, yBits uint32, idx uint32, fileInd int32) *PolygonVertex {
	if fileInd != 0 {
		m.AddPointRemap(idx, uint32(fileInd))
	}
	nextPtr := m.h.PolygonNextAnglePtr()
	if idx >= *nextPtr {
		*nextPtr = idx + 1
	}
	v := &m.h.PolygonVertices()[idx]
	v.ID = idx
	v.X = math.Float32frombits(xBits)
	v.Y = math.Float32frombits(yBits)
	v.Active = 1
	return v
}

func (m *MapIO) appendDraftIndex(idx uint32) {
	cnt := m.h.PolygonDraftCountPtr()
	ids := m.h.PolygonDraftIndices()
	if int(*cnt) < len(ids) {
		ids[*cnt] = idx
		*cnt++
	}
}

// AddDraftPoint implements sub_420DA0.
func (m *MapIO) AddDraftPoint(x, y float32) *PolygonVertex {
	pt := Int2{X: int32(x), Y: int32(y)}
	if m.h.HasGameFlag(0x200000) {
		if v := m.FindNearestVertex(x, y, 900.0); v != nil {
			if !m.DraftHasVertex(v.ID) {
				m.appendDraftIndex(v.ID)
			}
			return nil
		}
	}
	if !m.h.HasGameFlag(0x200000) || m.FindPolygonAt(&pt, 0) == nil {
		idx := m.AllocVertexIdx()
		res := m.SetVertex(math.Float32bits(x), math.Float32bits(y), idx, 0)
		m.appendDraftIndex(res.ID)
		return res
	}
	return nil
}

// FindNearestVertex implements sub_420E80.
func (m *MapIO) FindNearestVertex(x, y, maxDistSq float32) *PolygonVertex {
	var found *PolygonVertex
	best := maxDistSq
	verts := m.h.PolygonVertices()
	limit := min(len(verts), int(*m.h.PolygonNextAnglePtr()))
	for i := 1; i < limit; i++ {
		v := &verts[i]
		if v.Active == 0 {
			continue
		}
		dy, dx := float64(v.Y)-float64(y), float64(v.X)-float64(x)
		if d := dy*dy + dx*dx; d < float64(best) {
			best = float32(d)
			found = v
		}
	}
	return found
}

// FreeAllVertices implements sub_421010.
func (m *MapIO) FreeAllVertices() unsafe.Pointer {
	verts := m.h.PolygonVertices()
	for i := 1; i < len(verts); i++ {
		verts[i].Active = 0
	}
	*m.h.PolygonNextAnglePtr() = 1
	return unsafe.Add(unsafe.Pointer(&verts[0]), uintptr(len(verts))*unsafe.Sizeof(PolygonVertex{})+12)
}

// GetVertex implements nox_xxx_polygonGetAngle_421030.
func (m *MapIO) GetVertex(idx int) *PolygonVertex {
	return &m.h.PolygonVertices()[idx]
}

// RemapPolygonIndices implements sub_421040.
func (m *MapIO) RemapPolygonIndices(poly *MapPolygon) {
	ids := poly.IndicesSlice()
	head := m.h.PolygonRemapHeadPtr()
	remaps := *head
	for i, ind := range ids {
		if remaps == nil {
			continue
		}
		for r := remaps; r != nil; r = r.Next {
			if r.FileInd == ind {
				ids[i] = r.Ind
				remaps = *head
				break
			}
		}
	}
}

// FirstPolygon implements nox_xxx_polygonGetNext_4210A0.
func (m *MapIO) FirstPolygon() *MapPolygon {
	n := *m.h.PolygonNextIdxPtr()
	if n <= 1 {
		return nil
	}
	polys := m.h.MapPolygons()
	for v := uint32(1); v < n; v++ {
		if polys[v].Active != 0 {
			return &polys[v]
		}
	}
	return nil
}

// NextPolygon implements sub_4210E0.
func (m *MapIO) NextPolygon(cur *MapPolygon) *MapPolygon {
	n := *m.h.PolygonNextIdxPtr()
	polys := m.h.MapPolygons()
	for v := cur.ID + 1; v < n; v++ {
		if polys[v].Active != 0 {
			return &polys[v]
		}
	}
	return nil
}

// AllocPolygonIdx implements sub_421130.
func (m *MapIO) AllocPolygonIdx() uint32 {
	nextPtr := m.h.PolygonNextIdxPtr()
	n := *nextPtr
	if n > 1 {
		polys := m.h.MapPolygons()
		for res := uint32(1); res < n; res++ {
			if polys[res].Active == 0 {
				return res
			}
		}
	}
	*nextPtr = n + 1
	return n
}

// SaveDefaultsToPolygon implements sub_421160.
func (m *MapIO) SaveDefaultsToPolygon(poly *MapPolygon) {
	entry := (*SavedName)(unsafe.Pointer(poly))
	defName, defColors, defRegion := m.h.PolygonSavedDefaults()
	copyZeroSlice(entry.Name[:], goStringPtr(defName))
	entry.Values = *defColors
	entry.Field130 = *defRegion
	entry.Field132, entry.Field136 = 0, 0
}

// LoadDefaultsFromPolygon implements sub_4211D0.
func (m *MapIO) LoadDefaultsFromPolygon(poly *MapPolygon) {
	entry := (*SavedName)(unsafe.Pointer(poly))
	defName, defColors, defRegion := m.h.PolygonSavedDefaults()
	dst := unsafe.Slice((*byte)(defName), len(entry.Name))
	copyZeroSlice(dst, goStringSlice(entry.Name[:]))
	*defColors = entry.Values
	*defRegion = entry.Field130
	entry.Field132, entry.Field136 = 0, 0
}

// NewPolygon implements sub_421230.
func (m *MapIO) NewPolygon() *MapPolygon {
	idx := m.AllocPolygonIdx()
	polys := m.h.MapPolygons()
	if int(idx) >= len(polys) {
		return nil
	}
	poly := &polys[idx]
	poly.Scripts = nil
	if m.h.HasGameFlag(0x200000) {
		scripts := (*PolygonScripts)(m.h.Calloc(1, unsafe.Sizeof(PolygonScripts{})))
		if scripts == nil {
			return nil
		}
		scripts.Enter[0], scripts.Exit[0] = 0, 0
		poly.Scripts = unsafe.Pointer(scripts)
	}
	poly.ID = idx
	copyZeroSlice(poly.Name[:], strconv.Itoa(int(idx)))
	m.SaveDefaultsToPolygon(poly)
	poly.Active = 1
	return poly
}

// ResetPolygons implements sub_421430.
func (m *MapIO) ResetPolygons() unsafe.Pointer {
	var res unsafe.Pointer
	owned := *m.h.PolygonOwnedFlagPtr() != 0
	polys := m.h.MapPolygons()
	for i := 1; i < len(polys); i++ {
		p := &polys[i]
		if p.Scripts != nil {
			if owned {
				m.h.Free(p.Scripts)
			}
			p.Scripts = nil
		}
		res = unsafe.Pointer(p.Indices)
		if res != nil {
			if owned {
				m.h.Free(res)
			}
			p.Indices = nil
		}
		p.Count = 0
		p.ID = 0
		p.Enter.Func = -1
		p.Exit.Func = -1
		p.Active = 0
	}
	*m.h.PolygonNextIdxPtr() = 1
	return res
}

// GetPolygonByIdx implements nox_xxx_polygonGetByIdx_4214A0.
func (m *MapIO) GetPolygonByIdx(idx int32) *MapPolygon {
	if idx == invalidPolySentinel {
		return nil
	}
	return &m.h.MapPolygons()[idx]
}

// CommitDraftPolygon implements sub_4214D0.
func (m *MapIO) CommitDraftPolygon() {
	pCnt := m.h.PolygonDraftCountPtr()
	if *pCnt < 3 {
		return
	}
	poly := m.NewPolygon()
	if poly == nil || *pCnt > 256 {
		return
	}
	ids := (*uint32)(m.h.Calloc(uintptr(*pCnt), 4))
	if ids == nil {
		return
	}
	poly.Indices, poly.Count = ids, *pCnt
	copy(poly.IndicesSlice(), m.h.PolygonDraftIndices()[:poly.Count])
	poly.UpdateBounds(m.h.PolygonVertices()[:])
	*pCnt = 0
}

// PointInPolygon implements nox_xxx_polygon_421660.
func (m *MapIO) PointInPolygon(pt *Int2, poly *MapPolygon) bool {
	if poly == nil {
		return false
	}
	ids := poly.IndicesSlice()
	if len(ids) == 0 {
		return false
	}
	var hits uint8
	var edge, ray Int4
	ray.MinX = pt.X
	ray.MinY = pt.Y
	pRay := m.h.PolygonRayCounterPtr()
	if (*pRay & 2) != 0 {
		ray.MaxX = 0x1700
	}
	*pRay++
	if (*pRay & 2) != 0 {
		ray.MaxY = 0x1700
	}
	verts := m.h.PolygonVertices()
	v0 := verts[ids[0]]
	edge.MinX = int32(v0.X)
	edge.MinY = int32(v0.Y)
	cnt := poly.Count
	for i := uint16(1); i <= cnt; i++ {
		v := verts[ids[i%cnt]]
		if (i & 1) != 0 {
			edge.MaxX = int32(v.X)
			edge.MaxY = int32(v.Y)
		} else {
			edge.MinX = int32(v.X)
			edge.MinY = int32(v.Y)
		}
		if m.h.SegmentIntersects(&ray, &edge) {
			hits++
		}
		cnt = poly.Count
	}
	return (hits & 1) != 0
}

func (m *MapIO) polygonContains(p *MapPolygon, pt *Int2) bool {
	bounds := (*Int4)(unsafe.Pointer(&p.Bounds[0]))
	return PointInRect(pt, bounds) && m.PointInPolygon(pt, p)
}

func (m *MapIO) findPolygon(cached int, match func(*MapPolygon) bool) *MapPolygon {
	slots := m.h.MapPolygons()
	limit := int(*m.h.PolygonNextIdxPtr())
	if cached > 0 && cached < len(slots) {
		p := &slots[cached]
		if p.Active != 0 && match(p) {
			return p
		}
	}
	for i := 1; i < min(limit, len(slots)); i++ {
		p := &slots[i]
		if p.Active != 0 && int(p.ID) != cached && match(p) {
			return p
		}
	}
	return nil
}

// FindPolygonID implements nox_xxx_polygonGetIdxA_421790.
func (m *MapIO) FindPolygonID(pt *Int2, cached int32) uint32 {
	if p := m.FindPolygonAt(pt, cached); p != nil {
		return p.ID
	}
	return 0
}

// FindPolygonAt implements nox_xxx_polygonIsPlayerInPolygon_4217B0.
func (m *MapIO) FindPolygonAt(pt *Int2, cached int32) *MapPolygon {
	return m.findPolygon(int(cached), func(p *MapPolygon) bool {
		return m.polygonContains(p, pt)
	})
}

// PointNearPolygon implements sub_421880.
func (m *MapIO) PointNearPolygon(pt *Int2, poly *MapPolygon, dist float32) bool {
	ids := poly.IndicesSlice()
	if len(ids) == 0 {
		return false
	}
	verts := m.h.PolygonVertices()
	var edge Int4
	v0 := verts[ids[0]]
	edge.MinX = int32(v0.X)
	edge.MinY = int32(v0.Y)
	cnt := int(poly.Count)
	if cnt < 1 {
		return false
	}
	for i := 1; i <= cnt; i++ {
		v := verts[ids[i%cnt]]
		if (i & 1) != 0 {
			edge.MaxX = int32(v.X)
			edge.MaxY = int32(v.Y)
		} else {
			edge.MinX = int32(v.X)
			edge.MinY = int32(v.Y)
		}
		if m.h.PointNearSegment(pt, &edge, dist) {
			return true
		}
		cnt = int(poly.Count)
	}
	return false
}

// FindPolygonNear implements sub_421990.
func (m *MapIO) FindPolygonNear(pt *Int2, dist float32, cached int32) *MapPolygon {
	return m.findPolygon(int(cached), func(p *MapPolygon) bool {
		return m.PointNearPolygon(pt, p, dist)
	})
}

// FreeAllPolygons implements sub_421B10.
func (m *MapIO) FreeAllPolygons() *PolygonPointRemap {
	m.ResetPolygons()
	m.FreeAllVertices()
	res := m.FreePointRemaps()
	*m.h.PolygonOwnedFlagPtr() = 1
	*m.h.PolygonDraftCountPtr() = 0
	return res
}

// DraftHasVertex implements sub_421B40.
func (m *MapIO) DraftHasVertex(id uint32) bool {
	n := int(*m.h.PolygonDraftCountPtr())
	ids := m.h.PolygonDraftIndices()
	for i := 0; i < n; i++ {
		if ids[i] == id {
			return true
		}
	}
	return false
}

// UpdatePolygonDrawColor implements nox_xxx_polygonDrawColor_421B80.
func (m *MapIO) UpdatePolygonDrawColor() {
	netCode, ok := m.h.HostDrawableNetCode()
	if !ok {
		return
	}
	curPos, prevPos := m.h.CameraCoords()
	pl := m.h.PlayerByID(int(netCode))
	if pl == nil {
		return
	}
	if *m.h.PolygonNextIdxPtr() > 1 {
		cur := int32(pl.Field3660)
		if !(cur == invalidPolySentinel || curPos.X != prevPos.X || curPos.Y != prevPos.Y) {
			return
		}
		if p := m.FindPolygonAt(&curPos, cur); p != nil {
			if pl.Field3660 != p.ID {
				pl.Field3668 = p.Region
				pl.Field3660 = p.ID
				c := p.Color
				m.h.SetClientLightRGB(int(uint8(c)), int(uint8(c>>8)), int(uint8(c>>16)))
			}
			return
		}
	}
	pl.Field3668 = 1
	pl.Field3660 = 0
	m.h.SetClientLightColor(m.h.GetAmbientColor())
}

// QuestCheckSecretArea implements nox_xxx_questCheckSecretArea_421C70.
func (m *MapIO) QuestCheckSecretArea(obj *server.Object) {
	if obj == nil || (obj.ObjClass&4) == 0 {
		return
	}
	pl := obj.UpdateDataPlayer().Player
	polys := m.h.MapPolygons()
	var curPoly *MapPolygon
	if pl.PlayerInd == 31 {
		id := int32(pl.Field3660)
		if id == 0 {
			pl.Field3664 = 0
		} else if id != invalidPolySentinel {
			curPoly = &polys[id]
		}
	} else {
		if int32(pl.Field3664) != invalidPolySentinel &&
			obj.PosVec.X == obj.PrevPos.X &&
			obj.PosVec.Y == obj.PrevPos.Y {
			return
		}
		pt := Int2{X: int32(obj.PosVec.X), Y: int32(obj.PosVec.Y)}
		curPoly = m.FindPolygonAt(&pt, int32(pl.Field3664))
		if curPoly == nil {
			prevID := int32(pl.Field3664)
			if prevID != 0 && prevID != invalidPolySentinel {
				curPoly = &polys[prevID]
			}
		}
	}
	if curPoly == nil {
		prevID := int32(pl.Field3664)
		if prevID != 0 && prevID != invalidPolySentinel {
			old := &polys[prevID]
			if old.Exit.Func != -1 {
				m.h.CallScriptEvent(&old.Exit, obj, 27)
			}
			pl.Field3664 = 0
			pl.Field3668 = 1
		}
		return
	}
	prevID := int32(pl.Field3664)
	if uint32(prevID) != curPoly.ID {
		if prevID != invalidPolySentinel {
			if prevID != 0 {
				old := &polys[prevID]
				if old.Exit.Func != -1 {
					m.h.CallScriptEvent(&old.Exit, obj, 29)
				}
			}
			bit := uint32(1) << pl.PlayerInd
			if (bit&curPoly.Visited) == 0 && (curPoly.Flags&1) != 0 && m.h.HasGameFlag(4096) {
				m.h.QuestSecretFoundAward(obj)
				m.h.NotifyPlayerMsg(obj, "GeneralPrint:SecretFound")
				m.h.PlayAudio(904, obj)
				for u := m.h.FirstPlayerUnit(); u != nil; u = m.h.NextPlayerUnit(u) {
					if u != obj {
						pid := int(u.UpdateDataPlayer().Player.PlayerInd)
						m.h.InformTextMsg(pid, 20, obj.NetCode)
					}
				}
				curPoly.Flags &^= 1
			}
			enterFn := curPoly.Enter.Func
			curPoly.Visited |= bit
			if enterFn != -1 {
				m.h.CallScriptEvent(&curPoly.Enter, obj, 28)
			}
		}
		pl.Field3664 = curPoly.ID
		pl.Field3668 = curPoly.Region
	}
}

// FindScriptedPolygonAt implements sub_421F10.
func (m *MapIO) FindScriptedPolygonAt(pt *Int2, cached int32) *MapPolygon {
	return m.findPolygon(int(cached), func(p *MapPolygon) bool {
		return (p.Enter.Func != -1 || p.Exit.Func != -1) && m.polygonContains(p, pt)
	})
}

// MonsterPolygonEnter implements nox_xxx_monsterPolygonEnter_421FF0.
func (m *MapIO) MonsterPolygonEnter(obj *server.Object) {
	if obj == nil || (obj.ObjClass&2) == 0 {
		return
	}
	curPtr := (*int32)(unsafe.Pointer(&obj.UpdateDataMonster().Field0))
	if !(*curPtr == invalidPolySentinel || obj.PosVec.X != obj.PrevPos.X || obj.PosVec.Y != obj.PrevPos.Y) {
		return
	}
	pt := Int2{X: int32(obj.PosVec.X), Y: int32(obj.PosVec.Y)}
	var found *MapPolygon
	if *curPtr == invalidPolySentinel {
		found = m.FindPolygonAt(&pt, 0)
	} else {
		found = m.FindScriptedPolygonAt(&pt, *curPtr)
	}
	polys := m.h.MapPolygons()
	prev := *curPtr
	if found != nil {
		if uint32(prev) != found.ID {
			if prev != invalidPolySentinel {
				if prev != 0 {
					old := &polys[prev]
					if old.Exit.Func != -1 {
						m.h.CallScriptEvent(&old.Exit, obj, 26)
					}
				}
				if found.Enter.Func != -1 {
					m.h.CallScriptEvent(&found.Enter, obj, 25)
				}
			}
			*curPtr = int32(found.ID)
		}
	} else if prev != 0 && prev != invalidPolySentinel {
		old := &polys[prev]
		if old.Active != 0 && old.Exit.Func != -1 {
			m.h.CallScriptEvent(&old.Exit, obj, 24)
		}
		*curPtr = 0
	}
}

// ResetPlayerPolygon implements sub_422140.
func ResetPlayerPolygon(pl *server.Player) {
	if pl != nil {
		pl.Field3660 = 0xDEADFACE
		pl.Field3664 = 0xDEADFACE
	}
}

func goStringPtr(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(p, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(p), n))
}
