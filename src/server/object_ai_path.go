package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server/pathgrid"
)

const aiMapIndexSize = pathgrid.GridSize
const dword_587000_234176 = 11.5

type AIVisitNode struct {
	X0      uint16       // 0, 0
	Y2      uint16       // 0, 0
	Field4  *AIVisitNode // 1, 4
	Field8  *AIVisitNode // 2, 8
	Flags12 byte         // 3, 12
	Field13 byte         // 3, 13
	Field14 uint16       // 3, 14
}

type AIMapIndexFlags = pathgrid.Flags

const (
	AIIndexElevator      = pathgrid.FlagElevator
	AIIndexElevatorShaft = pathgrid.FlagElevatorShaft
	AIIndexHole          = pathgrid.FlagHole
	AIIndexTransporter   = pathgrid.FlagTransporter
)

type AIMapIndexNode = pathgrid.Cell

type serverAIPaths struct {
	s            *Server
	grid         pathgrid.Grid
	MapIndexLast uint32

	allocVisit alloc.ClassT[AIVisitNode]
	points     []types.Pointf
	pointsCnt  int
	PathStatus int
	lastFrame  uint32
	calculated bool
}

func (s *serverAIPaths) Valid() bool {
	return s.allocVisit.Class != nil
}

func (s *serverAIPaths) ResetVisitNodes() {
	s.allocVisit.FreeAllObjects()
}

func (s *serverAIPaths) NewVisitNode() *AIVisitNode {
	return s.allocVisit.NewObject()
}

func (s *serverAIPaths) ResetIndex() {
	s.MapIndexLast = 0
	s.grid.Reset()
}

func (s *serverAIPaths) PathFindStatus() int {
	return s.PathStatus
}

func (s *serverAIPaths) MapIndex(x, y int) *AIMapIndexNode {
	return s.grid.At(x, y)
}

func (s *serverAIPaths) MapIndexFlags(x, y int) AIMapIndexFlags {
	return s.grid.Flags(x, y)
}

func (s *serverAIPaths) CheckIndexFlags(obj *Object, x, y int) bool {
	return s.grid.IsBlockedStatic(x, y, obj.Flags().Has(object.FlagAirborne))
}

func (s *serverAIPaths) ResetPoints() {
	s.pointsCnt = 0
}

func (s *serverAIPaths) appendPoint(p types.Pointf) bool {
	if s.pointsCnt >= len(s.points) {
		return false
	}
	s.points[s.pointsCnt] = p
	s.pointsCnt++
	return true
}

func (s *serverAIPaths) swapPoints() {
	for i := 0; i < s.pointsCnt/2; i++ {
		p1 := &s.points[i]
		p2 := &s.points[s.pointsCnt-i-1]
		*p1, *p2 = *p2, *p1
	}
}

func (s *serverAIPaths) Points() []types.Pointf {
	return s.points[:s.pointsCnt]
}

func (s *serverAIPaths) MaybeAppendWorkPath(path []types.Pointf) int {
	if s.pointsCnt > len(path) && s.PathStatus == 0 {
		s.PathStatus = 1
	}
	return s.appendWorkPath(path, 0)
}

func (s *serverAIPaths) appendWorkPath(path []types.Pointf, ind int) int {
	v3 := 0
	if s.pointsCnt <= 0 {
		return ind
	}
	v4 := ind
	v5 := path[ind:]
	for {
		if v4 == len(path)-1 {
			if noxflags.HasEngine(noxflags.EngineShowAI) {
				ai.Log.Printf("appendWorkPath: Path truncated.\n")
			}
			return v4
		}
		v4++
		v6 := s.points[v3]
		v3++
		v5[0] = v6
		v5 = v5[1:]
		if v3 >= s.pointsCnt {
			return v4
		}
	}
}

func (s *serverAIPaths) Init(srv *Server) {
	s.s = srv
	s.allocVisit = alloc.NewClassT("VisitNodes", AIVisitNode{}, 1024)
	pointsStorage, _ := alloc.NewT[[1024]types.Pointf]()
	s.points = pointsStorage[:]
	s.lastFrame = 0
}
func (s *serverAIPaths) Sub_50B500() {
	s.calculated = false
}
func (s *serverAIPaths) Sub_50B510() {
	s.calculated = false
	s.lastFrame = 0
}
func (s *serverAIPaths) Free() {
	alloc.FreeSlice(s.points)
	s.points = nil
	s.allocVisit.Free()
}

func (s *serverAIPaths) sub50B8E0(obj *Object, x, y int) uint32 {
	if s.grid.IsBlockedDynamic(x, y, obj.ObjFlags&0x4000 != 0, (obj.ObjSubClass>>10)&1 != 0) {
		return 1
	}
	return 0
}

func (s *serverAIPaths) Nox_xxx_pathfind_preCheckWalls2_50B8A0(obj *Object, x, y int) bool {
	if s.CheckIndexFlags(obj, x, y) {
		return false
	}
	return s.sub50B8E0(obj, x, y) == 0
}

func (s *serverAIPaths) MaybeIndexObjects() {
	if s.calculated {
		return
	}
	s.IndexObjects()
}

func (s *serverAIPaths) IndexObjects() {
	if (s.s.Frame() - s.lastFrame) < 15 {
		return
	}
	s.lastFrame = s.s.Frame()
	s.grid.NextGen()
	for it := s.s.Objs.List; it != nil; it = it.Next() {
		s.IndexObject(it)
	}
	s.calculated = true
}

func (s *serverAIPaths) IndexObject(obj *Object) {
	s.indexObject(obj, memmap.PtrT[[9]types.Pointf](0x587000, 234104))
}
func (s *serverAIPaths) indexObject(obj *Object, offsets *[9]types.Pointf) {
	result := int32(obj.ObjClass)
	if !((result&0xC080) == 0 && (result&0x2000 != 0 || (int32(obj.ObjFlags)&0x49) == 0) && (result&0x2008 != 0 || int32(obj.ObjFlags)&2 != 0)) {
		return
	}
	if uint32(result)&0x10000 != 0 {
		original := obj.Shape
		defer func() { obj.Shape = original; obj.Nox_xxx_objectUnkUpdateCoords_4E7290() }()
		if obj.Shape.Kind == 2 {
			v3 := float64(dword_587000_234176 + obj.Shape.Circle.R)
			obj.Shape.Circle.R = float32(v3)
			obj.Shape.Circle.R2 = float32(v3 * v3)
		} else if obj.Shape.Kind == 3 {
			obj.Shape.Box.W = dword_587000_234176 + dword_587000_234176 + obj.Shape.Box.W
			obj.Shape.Box.H = dword_587000_234176 + dword_587000_234176 + obj.Shape.Box.H
			obj.Shape.Box.Calc()
		}
		obj.Nox_xxx_objectUnkUpdateCoords_4E7290()
	}
	var flags pathgrid.Flags
	if obj.ObjClass&8 != 0 || obj.ObjFlags&2 != 0 {
		flags |= pathgrid.FlagDynamicGround
		if obj.ObjFlags&0x10 == 0 {
			flags |= pathgrid.FlagDynamicAirborne
		}
	} else if obj.ObjClass&0x2000 != 0 {
		flags |= pathgrid.FlagDynamicMonster
	}
	s.grid.MarkDynamicObstacle(
		pathgrid.Bounds{Min: obj.CollideP1, Max: obj.CollideP2},
		offsets[:],
		flags,
		func(pt types.Pointf) bool { return obj.Sub547DB0(&pt) },
	)
}

func (s *serverAIPaths) sub50AEA0(node *AIVisitNode, outPos *types.Pointf, outNetCode *uint32) bool {
	x := int32(node.X0)
	y := int32(node.Y2)
	p := s.MapIndex(int(x), int(y))
	if (p.Flags8 & 0x3C) == 0 {
		return false
	}
	var filter object.Class
	if p.Flags8&AIIndexHole != 0 {
		filter = object.ClassHole
	} else if p.Flags8&AIIndexTransporter != 0 {
		filter = object.ClassTransporter
	} else if p.Flags8&AIIndexElevator != 0 {
		filter = object.ClassElevator
	} else if p.Flags8&AIIndexElevatorShaft != 0 {
		filter = object.ClassElevatorShaft
	}
	var pos types.Pointf
	pos.X = float32(float64(x) * 23.0)
	pos.Y = float32(float64(y) * 23.0)
	obj := s.s.Map.Sub517B70byClass(pos, filter)
	if obj == nil || !obj.Flags().Has(object.FlagEnabled) {
		return false
	}
	*outPos = obj.PosVec
	*outNetCode = obj.NetCode
	return true
}

func (s *serverAIPaths) Sub_50C320(obj *Object, node *AIVisitNode, start *types.Pointf) {
	ud := obj.UpdateDataMonster()
	s.ResetPoints()
	if node == nil {
		return
	}
	if start != nil {
		s.appendPoint(*start)
	} else {
		var (
			netCode uint32
			out     types.Pointf
		)
		if node.Flags12&0x2 != 0 && s.sub50AEA0(node, &out, &netCode) {
			s.appendPoint(out)
			if int(ud.Field543_0) < len(ud.Field535) {
				ud.Field535[ud.Field543_0] = netCode
				ud.Field543_0++
			}
		} else {
			s.appendPoint(types.Pointf{
				X: float32(float64(node.X0)*23.0 + 11.5),
				Y: float32(float64(node.Y2)*23.0 + 11.5),
			})
		}
	}
	ni := 1
	prev := node
	for it := node.Field4; it != nil; it, prev, ni = it.Field4, it, ni+1 {
		dx := int32(it.X0) - int32(prev.X0)
		dy := int32(it.Y2) - int32(prev.Y2)
		if it.Flags12&0x2 != 0 {
			var (
				netCode uint32
				out     types.Pointf
			)
			if s.sub50AEA0(it, &out, &netCode) {
				s.appendPoint(out)
				if int32(ud.Field543_0) < 8 {
					if dx*dx+dy*dy > 4761 {
						ud.Field535[ud.Field543_0] = netCode
						ud.Field543_0++
					} else {
						var ppa, ppb types.Pointf
						ppa.X = float32(int32(it.X0)*23 + 11)
						ppa.Y = float32(int32(it.Y2)*23 + 11)
						ppb.X = float32(int32(prev.X0)*23 + 11)
						ppb.Y = float32(int32(prev.Y2)*23 + 11)
						if !s.s.MapTraceRayAt(ppa, ppb, nil, nil, 1) {
							ud.Field535[ud.Field543_0] = netCode
							ud.Field543_0++
						}
					}
				}
				continue
			}
		}
		if dx < 0 {
			if dy > 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 23.0 - 2.3),
					Y: float32(float64(it.Y2)*23.0 + 2.3),
				})
			} else if dy < 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 23.0 - 2.3),
					Y: float32(float64(it.Y2)*23.0 + 23.0 - 2.3),
				})
			} else {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 23.0 - 2.3),
					Y: float32(float64(it.Y2)*23.0 + 11.5),
				})
			}
		} else if dx == 0 {
			if dy > 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 11.5),
					Y: float32(float64(it.Y2)*23.0 + 2.3),
				})
			} else if dy < 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 11.5),
					Y: float32(float64(it.Y2)*23.0 + 23.0 - 2.3),
				})
			}
		} else {
			if dy < 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 2.3),
					Y: float32(float64(it.Y2)*23.0 + 23.0 - 2.3),
				})
			} else if dy == 0 {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 2.3),
					Y: float32(float64(it.Y2)*23.0 + 11.5),
				})
			} else {
				s.appendPoint(types.Pointf{
					X: float32(float64(it.X0)*23.0 + 2.3),
					Y: float32(float64(it.Y2)*23.0 + 2.3),
				})
			}
		}
	}
	s.swapPoints()
}

func (s *serverAIPaths) HasNoEnemiesAround(obj *Object, x, y int) bool {
	found := false
	var pos types.Pointf
	pos.X = float32(float64(x)*23.0 + 11.5)
	pos.Y = float32(float64(y)*23.0 + 11.5)
	s.s.Map.EachObjInCircle(pos, 100.0, func(it *Object) bool {
		if !found && s.s.IsEnemyTo(obj, it) {
			found = true
		}
		return true
	})
	return !found
}

func (s *serverAIPaths) Sub50AFA0() {
	s.ResetIndex()
	offsets := memmap.PtrT[[9]types.Pointf](0x587000, 234104)
	for it := s.s.Objs.List; it != nil; it = it.Next() {
		s.IndexObject(it)
		cls := int32(it.ObjClass)
		if (cls & 0x80) != 0 {
			continue
		}
		switch {
		case cls&0x800 != 0:
			s.grid.MarkPoint(it.PosVec, pathgrid.FlagHole)
		case cls&0x400 != 0:
			s.grid.MarkPoint(it.PosVec, pathgrid.FlagTransporter)
		case cls&0x4000 != 0:
			s.grid.MarkPoint(it.PosVec, pathgrid.FlagElevator)
		case cls&0x8000 != 0:
			s.grid.MarkPoint(it.PosVec, pathgrid.FlagElevatorShaft)
		case (int32(it.ObjFlags)&0x49) == 0 && uint32(cls)&0x400000 != 0:
			flags := pathgrid.FlagStaticBlocked
			if (int32(it.ObjFlags) & 0x10) == 0 {
				flags |= pathgrid.FlagStaticGround
			}
			s.grid.MarkObstacle(
				pathgrid.Bounds{Min: it.CollideP1, Max: it.CollideP2},
				offsets[:],
				flags,
				func(pt types.Pointf) bool { return it.Sub547DB0(&pt) },
			)
		}
	}
	for k := s.s.WPs.First(); k != nil; k = k.WpNext {
		if k.HasFlag2Mask(0x80) {
			s.grid.MarkPoint(k.PosVec, pathgrid.FlagWaypoint)
		}
	}
}

func (s *serverAIPaths) Sub_50AC20(node *AIVisitNode, out *[2]uint16) int32 {
	x := int32(node.X0)
	y := int32(node.Y2)
	p := s.MapIndex(int(x), int(y))
	if (p.Flags8 & 0x3C) == 0 {
		return 0
	}
	var pos types.Pointf
	pos.X = float32(float64(x) * 23.0)
	pos.Y = float32(float64(y) * 23.0)
	if p.Flags8&AIIndexHole != 0 {
		obj := s.s.Map.Sub517B70byClass(pos, object.ClassHole)
		if obj == nil {
			return 0
		}
		if obj.CollideData == nil {
			return 0
		}
		cd := (*HoleCollideData)(obj.CollideData)
		if obj.ObjFlags&0x1000000 != 0 {
			out[0] = uint16(int32(cd.X) / 23)
			out[1] = uint16(int32(cd.Y) / 23)
			return 1
		}
		return 0
	}
	var class object.Class
	switch {
	case p.Flags8&AIIndexTransporter != 0:
		class = object.ClassTransporter
	case p.Flags8&AIIndexElevator != 0:
		class = object.ClassElevator
	case p.Flags8&AIIndexElevatorShaft != 0:
		class = object.ClassElevatorShaft
	default:
		return 0
	}
	obj := s.s.Map.Sub517B70byClass(pos, class)
	if obj == nil || obj.UpdateData == nil || obj.ObjFlags&0x1000000 == 0 {
		return 0
	}
	var target *Object
	if class == object.ClassTransporter {
		target = (*TransporterUpdateData)(obj.UpdateData).Target
	} else {
		target = obj.UpdateDataElevator().Target
	}
	if target == nil {
		return 0
	}
	out[0] = uint16(int16(float64(target.PosVec.X) / 23))
	out[1] = uint16(int16(float64(target.PosVec.Y) / 23))
	return 1
}
