package mapgen

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
)

func offsetCell(x float32, n int32) float32 {
	return float32(float64(x) + float64(n)*CellSize)
}

// MakeHallWithLength allocates a hallway room of kind (2..5) (sub_523E30).
func (g *Generator) MakeHallWithLength(kind, width, length int32) *Room {
	var w, h int32
	switch kind {
	case 2, 3:
		w, h = max(1, width), length
	case 4, 5:
		w, h = length, max(1, width)
	}
	r := g.MakeRoomStruct(w, h)
	if r != nil {
		r.Kind = uint32(kind)
	}
	return r
}

// MakeHall allocates a hallway with random length from theme settings (nox_xxx_mapGenMakeHall_523EC0).
func (g *Generator) MakeHall(theme *Theme, kind, width int32) *Room {
	length := g.RandTriangular(int32(theme.MidHallLength), int32(theme.HallLengthVariance))
	return g.MakeHallWithLength(kind, width, length)
}

// TrimHallAgainstRoom trims a hallway against an overlapping room (sub_523A10).
func (g *Generator) TrimHallAgainstRoom(hall, room *Room) int32 {
	pos := hall.Pos
	var length *int32
	var origin, size *float32
	var lo, hi float32
	switch hall.Kind {
	case 2, 3:
		if hall.Rect.X1 < room.Rect.X1 || hall.Rect.X2 > room.Rect.X2 {
			return 0
		}
		length, origin, size = &hall.Height, &pos.Y, &hall.Size.Y
		lo, hi = room.Rect.Y1, room.Rect.Y2
	case 4, 5:
		if hall.Rect.Y1 < room.Rect.Y1 || hall.Rect.Y2 > room.Rect.Y2 {
			return 0
		}
		length, origin, size = &hall.Width, &pos.X, &hall.Size.X
		lo, hi = room.Rect.X1, room.Rect.X2
	default:
		return bool2int(g.RoomOverlaps(hall) == nil)
	}
	start := float64(*origin)
	for *length > 1 {
		*length--
		span := float64(*size) - CellSize
		*size = float32(span)
		if hall.Kind == 2 || hall.Kind == 5 {
			start += CellSize
			if start+0.1 > float64(hi) {
				break
			}
		} else if span+start-0.1 < float64(lo) {
			break
		}
	}
	*origin = float32(start)
	SetRoomPos(hall, &pos)
	return bool2int(g.RoomOverlaps(hall) == nil)
}

// HallEndPoint computes the far endpoint of hall (sub_523C30).
func HallEndPoint(hall *Room, out *types.Pointf) int32 {
	res := int32(ptrU32(unsafe.Pointer(hall)))
	switch hall.Kind {
	case 2:
		out.X = float32((float64(hall.Rect.X2) + float64(hall.Rect.X1)) * 0.5)
		v := math.Float32bits(hall.Rect.Y1)
		out.Y = math.Float32frombits(v)
		res = int32(v)
	case 3:
		out.X = float32((float64(hall.Rect.X2) + float64(hall.Rect.X1)) * 0.5)
		out.Y = hall.Rect.Y2
	case 4:
		out.X = hall.Rect.X2
		out.Y = float32((float64(hall.Rect.Y2) + float64(hall.Rect.Y1)) * 0.5)
	case 5:
		out.X = hall.Rect.X1
		out.Y = float32((float64(hall.Rect.Y2) + float64(hall.Rect.Y1)) * 0.5)
	}
	return res
}

// HallStartPoint computes the near endpoint of hall (sub_523CB0).
func HallStartPoint(hall *Room, out *types.Pointf) int32 {
	res := int32(ptrU32(unsafe.Pointer(hall)))
	switch hall.Kind {
	case 2:
		out.X = float32((float64(hall.Rect.X2) + float64(hall.Rect.X1)) * 0.5)
		v := math.Float32bits(hall.Rect.Y2)
		out.Y = math.Float32frombits(v)
		res = int32(v)
	case 3:
		out.X = float32((float64(hall.Rect.X2) + float64(hall.Rect.X1)) * 0.5)
		out.Y = hall.Rect.Y1
	case 4:
		out.X = hall.Rect.X1
		out.Y = float32((float64(hall.Rect.Y2) + float64(hall.Rect.Y1)) * 0.5)
	case 5:
		out.X = hall.Rect.X2
		out.Y = float32((float64(hall.Rect.Y2) + float64(hall.Rect.Y1)) * 0.5)
	}
	return res
}

// HallCenterPoint computes the waypoint anchor point of hall (sub_523D30).
func HallCenterPoint(hall *Room, out *types.Pointf) *Room {
	side := 2
	if hall.Kind == 2 || hall.Kind == 3 {
		side = 0
	}
	a, b := hall.Links[side][0], hall.Links[side+1][0]
	rect := hall.Rect
	x, y := (rect.X2+rect.X1)*0.5, (rect.Y2+rect.Y1)*0.5
	if a == nil || b == nil || a.Kind != 1 || b.Kind != 1 {
		switch hall.Kind {
		case 2:
			y = float32(float64(rect.Y1) + float64(hall.Size.X)*0.5)
		case 3:
			y = float32(float64(rect.Y2) - float64(hall.Size.X)*0.5)
		case 4:
			x = float32(float64(rect.X2) - float64(hall.Size.Y)*0.5)
		case 5:
			x = float32(float64(rect.X1) + float64(hall.Size.Y)*0.5)
		default:
			return hall
		}
	}
	*out = types.Pointf{X: x, Y: y}
	return hall
}

// AddRoomPoint records a unique waypoint anchor inside r.Points (sub_522CA0).
func (g *Generator) AddRoomPoint(r *Room, pt *types.Pointf) int8 {
	if int(r.PointsCnt) < len(r.Points) {
		for _, v := range r.Points[:r.PointsCnt] {
			if g.FloatNear(v.X, pt.X) != 0 && g.FloatNear(v.Y, pt.Y) != 0 {
				return 1
			}
		}
		r.Points[r.PointsCnt] = *pt
		r.PointsCnt++
	}
	return int8(r.PointsCnt)
}

// MakeSmallRoom creates the initial room or skeleton loop (nox_xxx_mapGenMkSmallRoom_4D4F40).
func (g *Generator) MakeSmallRoom(theme *Theme) *Room {
	*g.s.StartRoomList = 0
	if theme.Skeleton != 1 {
		res := g.PrepareRoom(theme)
		*g.s.RootRoom = ptrU32(unsafe.Pointer(res))
		if res != nil {
			pos := types.Pointf{
				X: 0,
				Y: float32(float64(theme.GridRadius)*CellSize - float64(res.Size.Y) + 97.580734),
			}
			SetRoomPos(res, &pos)
			g.AddNewRoom(res)
			res.Field84 = (*Room)(u32Ptr(*g.s.StartRoomList))
			*g.s.StartRoomList = *g.s.RootRoom
		}
		return res
	}
	var prev, branchAnchor *Room
	var cur, shifted types.Pointf
	var list [128]*Room
	count := 0
	for kIdx := 0; kIdx < 4; kIdx++ {
		kind := g.s.SkeletonKinds[kIdx]
		for step := 0; step < 10; step++ {
			r := allocStruct[Room](g.host)
			list[count] = r
			if r == nil {
				return nil
			}
			r.Kind = uint32(kind)
			switch kind {
			case 2:
				cur.Y = float32(float64(cur.Y) - 162.63457)
				r.Width, r.Height = 4, 5
				LinkRoom(r, prev, 1)
				LinkRoom(prev, r, 0)
			case 3:
				if prev.Kind == 4 {
					cur.X = float32(float64(cur.X) + CellSize)
					cur.Y = float32(float64(cur.Y) + 130.10765)
				} else {
					cur.Y = float32(float64(cur.Y) + 162.63457)
				}
				r.Width, r.Height = 4, 5
				LinkRoom(r, prev, 0)
				LinkRoom(prev, r, 1)
			case 4:
				if prev != nil {
					cur.X = float32(float64(cur.X) + 162.63457)
					LinkRoom(r, prev, 3)
					LinkRoom(prev, r, 2)
				}
				r.Width, r.Height = 5, 4
			case 5:
				if prev.Kind == 3 {
					cur.Y = float32(float64(cur.Y) + CellSize)
				}
				cur.X = float32(float64(cur.X) - 162.63457)
				r.Width, r.Height = 5, 4
				LinkRoom(r, prev, 2)
				LinkRoom(prev, r, 3)
				if step == 5 {
					branchAnchor = r
				}
			}
			shifted.X = float32(float64(cur.X) - 878.22662)
			shifted.Y = float32(float64(cur.Y) - 878.22662)
			r.Size.X = float32(float64(r.Width) * CellSize)
			r.Size.Y = float32(float64(r.Height) * CellSize)
			SetRoomPos(r, &shifted)
			g.AddNewRoom(r)
			prev = r
			count++
		}
	}
	LinkRoom(list[count-1], list[0], 2)
	LinkRoom(list[0], list[count-1], 3)
	tail := branchAnchor
	cur.X = branchAnchor.Pos.X
	cur.Y = branchAnchor.Size.Y + branchAnchor.Pos.Y
	for step := 0; step < 8; step++ {
		r := allocStruct[Room](g.host)
		list[count] = r
		if r == nil {
			return nil
		}
		r.Kind = 3
		r.Width, r.Height = 4, 5
		LinkRoom(r, tail, 0)
		LinkRoom(tail, r, 1)
		r.Size.X = float32(float64(r.Width) * CellSize)
		r.Size.Y = float32(float64(r.Height) * CellSize)
		SetRoomPos(r, &cur)
		g.AddNewRoom(r)
		tail = r
		cur.Y = float32(float64(cur.Y) + 162.63457)
		count++
	}
	stride := max(1, count/5)
	for i := int(g.RandInt(0, int32(stride))); i < count; i += int(g.RandInt(1, int32(stride))) {
		r := list[i]
		r.Field84 = (*Room)(u32Ptr(*g.s.StartRoomList))
		*g.s.StartRoomList = ptrU32(unsafe.Pointer(r))
	}
	res := list[count-1]
	*g.s.RootRoom = ptrU32(unsafe.Pointer(res))
	return res
}

// GrowFromStartRooms runs recursive dungeon growth from StartRoomList (sub_4D52F0).
func (g *Generator) GrowFromStartRooms() {
	for r := (*Room)(u32Ptr(*g.s.StartRoomList)); r != nil; r = r.Field84 {
		switch r.Kind {
		case 1:
			g.GrowStep(r, 0, 0, 0, 0)
		case 2, 3:
			g.GrowStep(r, 0, 0, r.Width, 0)
		case 4, 5:
			g.GrowStep(r, 0, 0, r.Height, 0)
		}
	}
}

// GrowStep expands either a room or a hall up to RecursionLimit (sub_4D5350).
func (g *Generator) GrowStep(r *Room, depth, hallCount, hallWidth, avoidRoom int32) int32 {
	nextDepth := depth + 1
	if nextDepth >= int32(g.s.Theme.RecursionLimit) {
		return 0
	}
	g.ReportProgress(-101)
	if r.Kind == 1 {
		return g.FillRoom(r, nextDepth, hallCount, hallWidth, avoidRoom)
	}
	return g.GrowHall(r, nextDepth, hallCount, hallWidth, avoidRoom)
}

// FillRoom attempts to sprout halls from all available sides of room r (nox_xxx_mapGenFillRoom_4D53B0).
func (g *Generator) FillRoom(r *Room, depth, hallCount, hallWidth, avoidRoom int32) int32 {
	var dirs [4]int32
	if HasRoomLink(r, 0) == 0 {
		dirs[0] = 2
	}
	if HasRoomLink(r, 1) == 0 {
		dirs[1] = 3
	}
	if HasRoomLink(r, 2) == 0 {
		dirs[2] = 4
	}
	if HasRoomLink(r, 3) == 0 {
		dirs[3] = 5
	}
	if dirs[0] == 0 && dirs[1] == 0 && dirs[2] == 0 && dirs[3] == 0 {
		return 1
	}
	theme := g.s.Theme
	dirIdx := int(g.RandInt(0, 3))
	tries := 0
	var pos types.Pointf
	for {
		nextIdx := (dirIdx + 1) % 4
		kind := dirs[nextIdx]
		if kind == 0 {
			dirIdx = nextIdx
			continue
		}
		lo := int32(theme.MidHallWidth - theme.HallWidthVariance)
		hi := int32(theme.MidHallWidth + theme.HallWidthVariance)
		w := g.RandInt(lo, hi)
		hall := g.MakeHall(theme, kind, w)
		if hall == nil {
			return 0
		}
		switch hall.Kind {
		case 2:
			pos.X = float32(g.RoomAlignX(r, hall))
			pos.Y = r.Pos.Y - hall.Size.Y
		case 3:
			pos.X = float32(g.RoomAlignX(r, hall))
			pos.Y = r.Size.Y + r.Pos.Y
		case 4:
			pos.X = r.Size.X + r.Pos.X
			pos.Y = float32(g.RoomAlignY(r, hall))
		case 5:
			pos.X = r.Pos.X - hall.Size.X
			pos.Y = float32(g.RoomAlignY(r, hall))
		}
		SetRoomPos(hall, &pos)
		if RoomFitsTheme(theme, hall) == 0 {
			g.FreeRoom(hall)
		} else {
			side := HallToDir(int32(hall.Kind))
			LinkRoom(hall, r, g.OppositeDir(side))
			hit := g.RoomOverlaps(hall)
			if hit != nil {
				if IsHall(hit) != 0 || (uint8(hit.Flags)&2) != 0 || int32(ptrU32(unsafe.Pointer(hit))) == avoidRoom ||
					g.RandInt(1, 100) > int32(theme.MergeRate) || g.TrimHallAgainstRoom(hall, hit) == 0 {
					g.FreeRoom(hall)
				} else {
					g.AddNewRoom(hall)
					g.LinkRoomsBoth(hall, hit, HallToDir(int32(hall.Kind)))
					LinkRoom(r, hall, HallToDir(int32(hall.Kind)))
				}
			} else {
				g.AddNewRoom(hall)
				if g.GrowStep(hall, depth, 1, w, int32(ptrU32(unsafe.Pointer(r)))) != 0 {
					LinkRoom(r, hall, HallToDir(int32(hall.Kind)))
				} else {
					g.RemoveRoom(hall)
					g.FreeRoom(hall)
				}
			}
		}
		tries++
		if tries >= 8 {
			return 1
		}
		dirIdx = nextIdx
	}
}

// GrowHall extends hall r into either a new room or branching halls (sub_4D5630).
func (g *Generator) GrowHall(r *Room, depth, hallCount, hallWidth, avoidRoom int32) int32 {
	theme := g.s.Theme
	leftOK, rightOK := int32(0), int32(0)
	var pos types.Pointf
	var choice int32
	if hallCount >= int32(theme.HallLimit) {
		choice = 1
	} else {
		choice = g.HallBranchChoice(r)
	}
	if hallCount >= int32(theme.HallLimit) || choice == 1 {
		for attempt := 0; attempt < 10; attempt++ {
			room := g.PrepareRoom(theme)
			if room == nil {
				return 0
			}
			switch r.Kind {
			case 2:
				pos.X = float32(g.RoomAlignRevX(room, r))
				pos.Y = r.Pos.Y - room.Size.Y
			case 3:
				pos.X = float32(g.RoomAlignRevX(room, r))
				pos.Y = r.Size.Y + r.Pos.Y
			case 4:
				pos.X = r.Size.X + r.Pos.X
				pos.Y = float32(g.RoomAlignRevY(room, r))
			case 5:
				pos.X = r.Pos.X - room.Size.X
				pos.Y = float32(g.RoomAlignRevY(room, r))
			}
			SetRoomPos(room, &pos)
			if g.RoomFitsAndClear(theme, room) == 0 {
				g.FreeRoom(room)
				continue
			}
			g.AddNewRoom(room)
			g.LinkRoomsBoth(r, room, HallToDir(int32(r.Kind)))
			g.GrowStep(room, depth, 0, 0, int32(ptrU32(unsafe.Pointer(room))))
			return 1
		}
		return 0
	}

	if choice == 2 || choice == 8 || choice == 32 || choice == 64 {
		left := g.MakeHall(theme, int32(g.s.TurnLeftKinds[r.Kind]), hallWidth)
		if left == nil {
			return 0
		}
		switch r.Kind {
		case 2:
			pos.X = r.Pos.X - left.Size.X
			pos.Y = r.Pos.Y
		case 3:
			pos.X = r.Size.X + r.Pos.X
			pos.Y = r.Size.Y + r.Pos.Y - left.Size.Y
		case 4:
			pos.X = r.Size.X + r.Pos.X - left.Size.X
			pos.Y = r.Pos.Y - left.Size.Y
		case 5:
			pos.X = r.Pos.X
			pos.Y = r.Size.Y + r.Pos.Y
		}
		SetRoomPos(left, &pos)
		backSide := g.TurnLeftDir(int32(r.Kind))
		LinkRoom(left, r, backSide)
		if RoomFitsTheme(theme, left) == 0 {
			leftOK = 0
			g.FreeRoom(left)
			if choice == 2 || choice == 8 {
				return 0
			}
		} else {
			hit := g.RoomOverlaps(left)
			merged := false
			ok := true
			if hit == nil {
				leftOK = 1
			} else if hit.Kind != 1 || (uint8(hit.Flags)&2) != 0 || int32(ptrU32(unsafe.Pointer(hit))) == avoidRoom ||
				g.RandInt(1, 100) > int32(theme.MergeRate) {
				leftOK = 0
				ok = false
			} else {
				leftOK = g.TrimHallAgainstRoom(left, hit)
				merged = true
				ok = leftOK != 0
			}
			if !ok {
				g.FreeRoom(left)
				if choice == 2 || choice == 8 {
					return 0
				}
			} else {
				g.AddNewRoom(left)
				if !merged {
					if g.GrowStep(left, depth, hallCount+1, hallWidth, avoidRoom) == 0 {
						g.RemoveRoom(left)
						leftOK = 0
						g.FreeRoom(left)
						if choice == 2 || choice == 8 {
							return 0
						}
						goto tryRight
					}
				} else {
					g.LinkRoomsBoth(left, hit, HallToDir(int32(left.Kind)))
				}
				LinkRoom(r, left, g.OppositeDir(backSide))
			}
		}
	}

tryRight:
	if choice == 4 || choice == 16 || choice == 32 || choice == 64 {
		right := g.MakeHall(theme, int32(g.s.TurnRightKinds[r.Kind]), hallWidth)
		if right == nil {
			return 0
		}
		switch r.Kind {
		case 2:
			pos.X = r.Size.X + r.Pos.X
			pos.Y = r.Pos.Y
		case 3:
			pos.X = r.Pos.X - right.Size.X
			pos.Y = r.Size.Y + r.Pos.Y - right.Size.Y
		case 4:
			pos.X = r.Size.X + r.Pos.X - right.Size.X
			pos.Y = r.Size.Y + r.Pos.Y
		case 5:
			pos.X = r.Pos.X
			pos.Y = r.Pos.Y - right.Size.Y
		}
		SetRoomPos(right, &pos)
		backSide := TurnRightDir(int32(r.Kind))
		LinkRoom(right, r, backSide)
		if RoomFitsTheme(theme, right) == 0 {
			rightOK = 0
			g.FreeRoom(right)
			if choice == 4 || choice == 16 {
				return 0
			}
		} else {
			hit := g.RoomOverlaps(right)
			merged := false
			ok := true
			if hit == nil {
				rightOK = 1
			} else if hit.Kind != 1 || (uint8(hit.Flags)&2) != 0 || int32(ptrU32(unsafe.Pointer(hit))) == avoidRoom ||
				g.RandInt(1, 100) > int32(theme.MergeRate) {
				rightOK = 0
				ok = false
			} else {
				rightOK = g.TrimHallAgainstRoom(right, hit)
				merged = true
				ok = rightOK != 0
			}
			if !ok {
				g.FreeRoom(right)
				if choice == 4 || choice == 16 {
					return 0
				}
			} else {
				g.AddNewRoom(right)
				if !merged {
					if g.GrowStep(right, depth, hallCount+1, hallWidth, avoidRoom) == 0 {
						g.RemoveRoom(right)
						rightOK = 0
						g.FreeRoom(right)
						if choice == 4 || choice == 16 {
							return 0
						}
						goto tryStraight
					}
				} else {
					g.LinkRoomsBoth(right, hit, HallToDir(int32(right.Kind)))
				}
				LinkRoom(r, right, g.OppositeDir(backSide))
			}
		}
	}

tryStraight:
	if leftOK != 0 || rightOK != 0 {
		if choice != 32 && choice != 8 && choice != 16 {
			return 1
		}
		straight := g.MakeHall(theme, int32(r.Kind), hallWidth)
		if straight != nil {
			switch r.Kind {
			case 2:
				pos.X = r.Pos.X
				pos.Y = r.Pos.Y - straight.Size.Y
			case 3:
				pos.X = r.Pos.X
				pos.Y = r.Size.Y + r.Pos.Y
			case 4:
				pos.X = r.Size.X + r.Pos.X
				pos.Y = r.Pos.Y
			case 5:
				pos.X = r.Pos.X - straight.Size.X
				pos.Y = r.Pos.Y
			}
			SetRoomPos(straight, &pos)
			backSide := g.OppositeDir(HallToDir(int32(r.Kind)))
			LinkRoom(straight, r, backSide)
			if RoomFitsTheme(theme, straight) == 0 {
				g.FreeRoom(straight)
				return 1
			}
			hit := g.RoomOverlaps(straight)
			merged := false
			if hit != nil {
				if hit.Kind == 1 && (uint8(hit.Flags)&2) == 0 && int32(ptrU32(unsafe.Pointer(hit))) != avoidRoom &&
					g.RandInt(1, 100) <= int32(theme.MergeRate) && g.TrimHallAgainstRoom(straight, hit) != 0 {
					merged = true
				} else {
					g.FreeRoom(straight)
					return 1
				}
			}
			g.AddNewRoom(straight)
			if merged {
				g.LinkRoomsBoth(straight, hit, HallToDir(int32(straight.Kind)))
				LinkRoom(r, straight, g.OppositeDir(backSide))
				return 1
			}
			if g.GrowStep(straight, depth, hallCount+1, hallWidth, avoidRoom) != 0 {
				LinkRoom(r, straight, g.OppositeDir(backSide))
				return 1
			}
			g.RemoveRoom(straight)
			g.FreeRoom(straight)
			return 1
		}
	}
	return 0
}

// PlaceAdjacentDoors places arched doors between adjacent unlinked rooms (nox_xxx_mapgen_Doors_4D4790).
func (g *Generator) PlaceAdjacentDoors() {
	r := g.TopRoom()
	if r == nil {
		return
	}
	var neighbor *Room
	startIdx := int32(0)
	runLen := int32(0)
	var doorPos, boxPos, wpA, wpB types.Pointf
	var cell Int2
	var savedX, savedY float32

	for r != nil {
		if r.Kind == 1 {
			g.ReportProgress(-100)
			for side := int32(0); side < 4; side++ {
				if r.LinksCnt[side] == 0 && g.RandInt(1, 100) <= int32(g.s.Theme.AdjacentPortalRate) {
					switch side {
					case 0, 1:
						cell.X = r.GridPos.X
						if side == 1 {
							cell.Y = r.GridPos.Y + r.Height
						} else {
							cell.Y = r.GridPos.Y - 1
						}
						for col := int32(0); col < r.Width; col++ {
							adj := g.RoomAt(&cell)
							if adj != nil && adj == neighbor && (uint8(adj.Flags)&2) != 0 {
								runLen++
							}
							if adj != neighbor || col == r.Width-1 {
								if neighbor != nil && runLen >= 3 {
									doorPos.X = float32(float64((startIdx+col)/2)*CellSize + float64(r.Rect.X1))
									if side == 1 {
										doorPos.Y = r.Rect.Y2
									} else {
										doorPos.Y = r.Rect.Y1
									}
									g.DeleteWallAtMapPos(&doorPos)
									doorPos.X = float32(float64(doorPos.X) - 16.263456)
									if runLen < 4 {
										g.SelectObjectType("ArchedDoor")
									} else {
										g.SelectObjectType("ArchedHalfDoor")
									}
									if obj := g.PlaceSelectedObject(&doorPos); obj != nil {
										g.OrientObject(obj, 5)
									}
									boxPos.X = doorPos.X
									if side == 1 {
										boxPos.Y = float32(float64(doorPos.Y) - CellSize)
									} else {
										boxPos.Y = doorPos.Y
									}
									g.AddRoomObj(r, &boxPos, CellSize, CellSize)
									if IsHall(neighbor) != 0 {
										if side == 1 {
											boxPos.Y = float32(float64(boxPos.Y) + CellSize)
										} else {
											boxPos.Y = float32(float64(boxPos.Y) - CellSize)
										}
										g.AddRoomObj(neighbor, &boxPos, CellSize, CellSize)
									}
									wpX := float64(doorPos.X) + 16.263456
									if runLen < 4 {
										savedY = doorPos.Y
									} else {
										doorPos.X = float32(wpX + CellSize)
										g.DeleteWallAtMapPos(&doorPos)
										doorPos.X = float32(float64(doorPos.X) + 16.263456)
										g.SelectObjectType("ArchedHalfDoor")
										if obj := g.PlaceSelectedObject(&doorPos); obj != nil {
											g.OrientObject(obj, 3)
										}
										midX := float64(doorPos.X) - CellSize
										savedY = doorPos.Y
										savedX = float32(midX)
										boxPos.X = savedX
										if side == 1 {
											boxPos.Y = float32(float64(doorPos.Y) - CellSize)
										} else {
											boxPos.Y = doorPos.Y
										}
										g.AddRoomObj(r, &boxPos, CellSize, CellSize)
										if IsHall(neighbor) != 0 {
											if side == 1 {
												boxPos.Y = float32(float64(boxPos.Y) + CellSize)
											} else {
												boxPos.Y = float32(float64(boxPos.Y) - CellSize)
											}
											g.AddRoomObj(neighbor, &boxPos, CellSize, CellSize)
										}
										wpX = float64(savedX)
									}
									wpB = types.Pointf{X: float32(wpX), Y: float32(float64(savedY) - CellSize)}
									wpA = types.Pointf{X: float32(wpX), Y: float32(float64(savedY) + CellSize)}
									g.EnsureWaypointAt(&wpB)
									g.EnsureWaypointAt(&wpA)
									g.LinkWaypointsAt(&wpB, &wpA)
									g.LinkWaypointsAt(&wpA, &wpB)
									if side == 1 {
										g.AddRoomPoint(r, &wpB)
										if neighbor.Kind == 1 {
											g.AddRoomPoint(neighbor, &wpA)
										}
									} else {
										g.AddRoomPoint(r, &wpA)
										if neighbor.Kind == 1 {
											g.AddRoomPoint(neighbor, &wpB)
										}
									}
									LinkRoom(r, neighbor, side)
									LinkRoom(neighbor, r, g.OppositeDir(side))
								}
								startIdx = col
								runLen = 1
								neighbor = adj
								if adj != nil && adj.Kind == 1 && side == 1 {
									neighbor = nil
								}
							}
							cell.X++
						}
					case 2, 3:
						if side == 2 {
							cell.X = r.GridPos.X + r.Width
						} else {
							cell.X = r.GridPos.X - 1
						}
						cell.Y = r.GridPos.Y
						for row := int32(0); row < r.Height; row++ {
							adj := g.RoomAt(&cell)
							if adj != nil && adj == neighbor && (uint8(adj.Flags)&2) != 0 {
								runLen++
							}
							if adj != neighbor || row == r.Height-1 {
								if neighbor != nil && runLen >= 3 {
									if side == 2 {
										doorPos.X = r.Rect.X2
									} else {
										doorPos.X = r.Rect.X1
									}
									doorPos.Y = float32(float64((startIdx+row)/2)*CellSize + float64(r.Rect.Y1))
									g.DeleteWallAtMapPos(&doorPos)
									doorPos.Y = float32(float64(doorPos.Y) - 16.263456)
									if runLen < 4 {
										g.SelectObjectType("ArchedDoor")
									} else {
										g.SelectObjectType("ArchedHalfDoor")
									}
									if obj := g.PlaceSelectedObject(&doorPos); obj != nil {
										g.OrientObject(obj, 7)
									}
									if side == 2 {
										boxPos.X = float32(float64(doorPos.X) - CellSize)
									} else {
										boxPos.X = doorPos.X
									}
									boxPos.Y = doorPos.Y
									g.AddRoomObj(r, &boxPos, CellSize, CellSize)
									if IsHall(neighbor) != 0 {
										if side == 2 {
											boxPos.X = float32(float64(boxPos.X) + CellSize)
										} else {
											boxPos.X = float32(float64(boxPos.X) - CellSize)
										}
										g.AddRoomObj(neighbor, &boxPos, CellSize, CellSize)
									}
									var wpY float64
									if runLen < 4 {
										wpY = float64(doorPos.Y) + 16.263456
										savedX = doorPos.X
									} else {
										doorPos.Y = float32(float64(doorPos.Y) + 16.263456 + CellSize)
										g.DeleteWallAtMapPos(&doorPos)
										doorPos.Y = float32(float64(doorPos.Y) + 16.263456)
										g.SelectObjectType("ArchedHalfDoor")
										if obj := g.PlaceSelectedObject(&doorPos); obj != nil {
											g.OrientObject(obj, 1)
										}
										midY := float64(doorPos.Y) - CellSize
										savedX = doorPos.X
										savedY = float32(midY)
										if side == 2 {
											boxPos.X = float32(float64(doorPos.X) - CellSize)
										} else {
											boxPos.X = doorPos.X
										}
										boxPos.Y = savedY
										g.AddRoomObj(r, &boxPos, CellSize, CellSize)
										if IsHall(neighbor) != 0 {
											if side == 2 {
												boxPos.X = float32(float64(boxPos.X) + CellSize)
											} else {
												boxPos.X = float32(float64(boxPos.X) - CellSize)
											}
											g.AddRoomObj(neighbor, &boxPos, CellSize, CellSize)
										}
										wpY = float64(savedY)
									}
									wpB = types.Pointf{X: float32(float64(savedX) - CellSize), Y: float32(wpY)}
									wpA = types.Pointf{X: float32(float64(savedX) + CellSize), Y: float32(wpY)}
									g.EnsureWaypointAt(&wpB)
									g.EnsureWaypointAt(&wpA)
									g.LinkWaypointsAt(&wpB, &wpA)
									g.LinkWaypointsAt(&wpA, &wpB)
									if side == 2 {
										g.AddRoomPoint(r, &wpB)
										if neighbor.Kind == 1 {
											g.AddRoomPoint(neighbor, &wpA)
										}
									} else {
										g.AddRoomPoint(r, &wpA)
										if neighbor.Kind == 1 {
											g.AddRoomPoint(neighbor, &wpB)
										}
									}
									LinkRoom(r, neighbor, side)
									LinkRoom(neighbor, r, g.OppositeDir(side))
								}
								runLen = 1
								startIdx = row
								neighbor = adj
								if adj != nil && adj.Kind == 1 && side == 3 {
									neighbor = nil
								}
							}
							cell.Y++
						}
					}
				}
				neighbor = nil
			}
			neighbor = nil
		}
		r = NextRoom(r)
	}
}

// AssignRoomDecors assigns decors to all rooms and halls (nox_xxx_mapGenMakeRooms_524310).
func (g *Generator) AssignRoomDecors(theme *Theme) int32 {
	rooms := &theme.Decor[0]
	halls := &theme.Decor[1]
	for _, list := range []*DecorGroup{rooms, halls} {
		for d := (*Decor)(u32Ptr(list.Head)); d != nil; {
			next := d.Next
			if d.MustOccur != 0 && d.Field68 == 0 {
				r := g.TopRoom()
				for ; r != nil; r = r.Next {
					if r.Decor == nil && (IsHall(r) != 0) == (list == halls) &&
						DecorCheckConstraint(d, r) != 0 && DecorFillsRoom(d, r) != 0 && d.Field66 == 0 {
						break
					}
				}
				if r == nil {
					return 0
				}
				DecorCheckLimit(list, d)
				r.Decor = d
				d.Field68 = 1
			}
			d = next
		}
	}
	for r := g.TopRoom(); r != nil; r = r.Next {
		if r.Decor != nil {
			continue
		}
		list := rooms
		if IsHall(r) != 0 {
			list = halls
		}
		r.Decor = g.PickDecor(r, list)
		if r.Decor == nil {
			return 0
		}
	}
	return 1
}

func hallInset(r *Room, first int) (offset, shrink int32) {
	var near, far int32
	if link := r.Links[first][0]; link == nil || link.Kind == 1 {
		near = 1
	}
	if link := r.Links[first^1][0]; link != nil {
		if link.Kind == 1 {
			far = 1
		} else {
			far = -1
		}
	}
	if first == 0 || first == 3 {
		return near, near + far
	}
	return far, near + far
}

// PaintFloorRect paints a w*h grid of floor tiles (sub_5245A0).
func (g *Generator) PaintFloorRect(origin *types.Pointf, w, h int32) unsafe.Pointer {
	res := intPtr(h)
	pt := types.Pointf{Y: float32(float64(origin.Y) + 16.263456)}
	for row := int32(0); row < h; row++ {
		pt.X = float32(float64(origin.X) + 16.263456)
		for col := int32(0); col < w; col++ {
			res = g.PaintTileAt(&pt)
			pt.X = float32(float64(pt.X) + CellSize)
		}
		pt.Y = float32(float64(pt.Y) + CellSize)
	}
	return res
}

// PaintFloorCol paints a 1*h column of floor tiles (sub_524610).
func (g *Generator) PaintFloorCol(origin *types.Pointf, h int32) unsafe.Pointer {
	if h <= 0 {
		return unsafe.Pointer(origin)
	}
	return g.PaintFloorRect(origin, 1, h)
}

// BuildRoomFloor paints a room's base floor and nested floor patterns (nox_xxx_gen_524680).
func (g *Generator) BuildRoomFloor(theme *Theme, r *Room, style *WallFloor) int32 {
	g.host.SetTileDefByName(cStrFromSlice(style.Floor[:]))
	g.PaintFloorRect(&r.Pos, r.Width, r.Height)
	dx, dy := int32(1), int32(1)
	w, h := r.Width-2, r.Height-2
	switch r.Kind {
	case 1:
	case 2, 3:
		offset, shrink := hallInset(r, int(r.Kind)-2)
		dy, h = offset, r.Height-shrink
	case 4, 5:
		offset, shrink := hallInset(r, int(r.Kind)-2)
		dx, w = offset, r.Width-shrink
	default:
		return 0
	}
	pt := types.Pointf{X: offsetCell(r.Pos.X, dx), Y: offsetCell(r.Pos.Y, dy)}
	size := Int2{X: w, Y: h}
	for item := style.Items; item != nil && size.X > 0 && size.Y > 0; item = item.Next {
		switch item.Kind {
		case 1:
			g.FloorDiamond(theme, item, &pt, &size)
		case 2:
			g.FloorIrregular(theme, item, &pt, &size)
		default:
			g.FloorRect(theme, item, &pt, &size)
		}
		size.X -= 2
		size.Y -= 2
		pt.X = offsetCell(pt.X, 1)
		pt.Y = offsetCell(pt.Y, 1)
	}
	return size.X
}

func (g *Generator) floorCenterEdge(item *WallFloorItem, origin types.Pointf, w, h int32) int32 {
	g.host.SetEdgeTypeByName(cStrFromSlice(item.Wall[:]))
	center := types.Pointf{
		X: float32(float64(origin.X) + float64(w)*16.263456),
		Y: float32(float64(origin.Y) + float64(h)*16.263456),
	}
	return g.PaintFloorEdgeAt(&center)
}

// FloorRect paints a rectangular inner floor pattern (sub_524950).
func (g *Generator) FloorRect(theme *Theme, item *WallFloorItem, origin *types.Pointf, size *Int2) int32 {
	g.host.SetTileDefByName(cStrFromSlice(item.Floor[:]))
	g.PaintFloorRect(origin, size.X, size.Y)
	return g.floorCenterEdge(item, *origin, size.X, size.Y)
}

// FloorDiamond paints a diamond/octagonal inner floor pattern (sub_5249C0).
func (g *Generator) FloorDiamond(theme *Theme, item *WallFloorItem, origin *types.Pointf, size *Int2) int32 {
	g.host.SetTileDefByName(cStrFromSlice(item.Floor[:]))
	w, h := size.X, size.Y
	draw := func(pt types.Pointf, step, rows int32) {
		width := w - 2*(w/3)
		for ; rows > 0; rows-- {
			g.PaintFloorRect(&pt, width, 1)
			width += 2
			pt.X = offsetCell(pt.X, -1)
			pt.Y = offsetCell(pt.Y, step)
			if width >= w {
				width = w
				pt.X = origin.X
			}
		}
	}
	draw(types.Pointf{X: offsetCell(origin.X, w/3), Y: origin.Y}, 1, h/2+1)
	draw(types.Pointf{X: origin.X + float32(float64(w/3)*CellSize), Y: offsetCell(origin.Y, h-1)}, -1, h/2)
	return g.floorCenterEdge(item, *origin, w, h)
}

// FloorIrregular paints an irregular inner floor pattern (sub_524B50).
func (g *Generator) FloorIrregular(theme *Theme, item *WallFloorItem, origin *types.Pointf, size *Int2) {
	w, h := size.X, size.Y
	if w < 3 || h < 3 {
		return
	}
	g.host.SetTileDefByName(cStrFromSlice(item.Floor[:]))
	pt := types.Pointf{X: offsetCell(origin.X, 1), Y: offsetCell(origin.Y, 1)}
	g.PaintFloorRect(&pt, w-2, h-2)
	segment := func(n int32) (int32, int32) {
		length := g.RandInt(1, n-3)
		return g.RandInt(1, n-length-2), length
	}
	if w == 3 {
		pt.Y = origin.Y
		g.PaintFloorRect(&pt, 1, 1)
		pt.Y = float32(float64(pt.Y) + 65.053825)
		g.PaintFloorRect(&pt, 1, 1)
	} else {
		for _, row := range []int32{0, h - 1} {
			x, n := segment(w)
			pt.X, pt.Y = offsetCell(origin.X, x), offsetCell(origin.Y, row)
			g.PaintFloorRect(&pt, n, 1)
		}
	}
	if h == 3 {
		pt.X, pt.Y = origin.X, offsetCell(origin.Y, 1)
		g.PaintFloorRect(&pt, 1, 1)
		pt.X = float32(float64(pt.X) + 65.053825)
		g.PaintFloorRect(&pt, 1, 1)
	} else {
		for _, col := range []int32{0, w - 1} {
			y, n := segment(h)
			pt.X, pt.Y = offsetCell(origin.X, col), offsetCell(origin.Y, y)
			g.PaintFloorCol(&pt, n)
		}
	}
	g.floorCenterEdge(item, *origin, w, h)
}

// BuildRoomGeometry paints floor, perimeter walls, openings, and doors for room r (nox_xxx_gen_524E00).
func (g *Generator) BuildRoomGeometry(theme *Theme, r *Room) {
	if r.Flags&2 != 0 {
		return
	}
	style := g.PickWallFloor(r.Decor)
	g.BuildRoomFloor(theme, r, style)
	g.host.SetWallTypeByName(cStrFromSlice(style.Wall[:]))
	rect := r.Rect
	edge := func(y float32, left, right int32) {
		pt := types.Pointf{X: rect.X1, Y: y}
		g.SetWallDir(left)
		g.PlaceWallAtMapPos(&pt)
		pt.X = offsetCell(pt.X, 1)
		g.PlaceWallSpanH(&pt, r.Width-1)
		pt.X = rect.X2
		g.SetWallDir(right)
		g.PlaceWallAtMapPos(&pt)
	}
	edge(rect.Y1, 8, 9)
	edge(rect.Y2, 7, 10)
	for _, x := range []float32{rect.X1, rect.X2} {
		pt := types.Pointf{X: x, Y: offsetCell(rect.Y1, 1)}
		g.PlaceWallSpanV(&pt, r.Height-1)
	}
	g.SetWallMergeMode(0)
	for side, n := range r.LinksCnt {
		for _, other := range r.Links[side][:n] {
			g.CutRoomOpening(r, other, int32(side))
		}
	}
	g.SetWallMergeMode(1)
	g.PlaceRoomDoors(theme, r)
}

func roomOpening(r, other *Room, side int32) types.Pointf {
	if side < 2 {
		y := r.Rect.Y1
		if side == 1 {
			y = r.Rect.Y2
		}
		return types.Pointf{X: max(r.Rect.X1, other.Rect.X1), Y: y}
	}
	x := r.Rect.X2
	if side == 3 {
		x = r.Rect.X1
	}
	return types.Pointf{X: x, Y: max(r.Rect.Y1, other.Rect.Y1)}
}

// CutRoomOpening removes the wall between r and other along side (sub_524FB0).
func (g *Generator) CutRoomOpening(r, other *Room, side int32) int32 {
	if side < 0 || side > 3 {
		return side
	}
	start := roomOpening(r, other, side)
	box, cut, end := start, start, start
	if side < 2 {
		narrow := other
		if r.Width < other.Width {
			narrow = r
		}
		if side == 1 {
			box.Y = offsetCell(box.Y, -1)
		}
		g.AddRoomObj(r, &box, narrow.Size.X, CellSize)
		cut.X = offsetCell(cut.X, 1)
		g.ClearWallH(&cut, narrow.Width-1)
		end.X = min(r.Rect.X2, other.Rect.X2)
	} else {
		narrow := other
		if r.Height < other.Height {
			narrow = r
		}
		if side == 2 {
			box.X = offsetCell(box.X, -1)
		}
		g.AddRoomObj(r, &box, CellSize, narrow.Size.Y)
		cut.Y = offsetCell(cut.Y, 1)
		g.ClearWallV(&cut, narrow.Height-1)
		end.Y = min(r.Rect.Y2, other.Rect.Y2)
	}
	g.FixWallCorner(&start)
	return g.FixWallCorner(&end)
}

// ClearWallH deletes n horizontal wall cells starting at origin (sub_525330).
func (g *Generator) ClearWallH(origin *types.Pointf, n int32) unsafe.Pointer {
	return g.clearWallSpan(origin, n, false)
}

// ClearWallV deletes n vertical wall cells starting at origin (sub_525370).
func (g *Generator) ClearWallV(origin *types.Pointf, n int32) unsafe.Pointer {
	return g.clearWallSpan(origin, n, true)
}

func (g *Generator) clearWallSpan(origin *types.Pointf, n int32, vertical bool) unsafe.Pointer {
	pt := *origin
	axis := &pt.X
	if vertical {
		axis = &pt.Y
	}
	res := unsafe.Pointer(origin)
	for ; n > 0; n-- {
		res = intPtr(g.DeleteWallAtMapPos(&pt))
		*axis = offsetCell(*axis, 1)
	}
	return res
}

// FixWallCorner updates wall corner orientation at p based on its 4 neighbors (sub_5253B0).
func (g *Generator) FixWallCorner(p *types.Pointf) int32 {
	origin := *p
	mask := 0
	for i, d := range [4][2]int32{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		pt := types.Pointf{X: offsetCell(origin.X, d[0]), Y: offsetCell(origin.Y, d[1])}
		var w int32
		if g.WallAtMapPos(&pt, &w) != 0 {
			mask |= 1 << i
		}
	}
	dir := [16]int32{-1, -1, -1, 1, -1, 10, 9, 6, -1, 7, 8, 4, 0, 3, 5, 2}[mask]
	if dir < 0 {
		return int32(mask - 3)
	}
	g.SetWallDir(dir)
	return g.PlaceWallAtMapPos(p)
}

// PlaceRoomDoors places doors on all openings of room r (nox_xxx_mapgen_525510).
func (g *Generator) PlaceRoomDoors(theme *Theme, r *Room) {
	for side, n := range r.LinksCnt {
		for _, other := range r.Links[side][:n] {
			g.PlaceOpeningDoor(theme, r, other, int32(side))
		}
	}
}

// PlaceOpeningDoor places a single or double door on side between r and other (nox_xxx_mapgen_525570).
func (g *Generator) PlaceOpeningDoor(theme *Theme, r, other *Room, side int32) {
	switch side {
	case 0, 1:
		pt := roomOpening(r, other, side)
		width := int32(min(uint32(r.Width), uint32(other.Width)))
		if width >= 2 && (width == 2 || g.PlaceDoorHDouble(r, &pt, width) == 0) {
			g.PlaceDoorHSingle(r, &pt, width)
		}
	case 2, 3:
		pt := roomOpening(r, other, side)
		height := min(r.Height, other.Height)
		if height >= 2 && (height == 2 || g.PlaceDoorVDouble(r, &pt, height) == 0) {
			g.PlaceDoorVSingle(r, &pt, height)
		}
	}
}

// ComputeRoomDistances computes shortest graph distances from root (sub_5259F0).
func (g *Generator) ComputeRoomDistances(r, prev *Room, dist float32) {
	g.ReportProgress(-100)
	if prev != nil {
		switch prev.Kind {
		case 1:
			x, y := prev.Size.X, prev.Size.Y
			dist = float32(float64(dist) + math.Sqrt(float64(x*x+y*y)))
		case 2, 3:
			dist += prev.Size.Y
		case 4, 5:
			dist += prev.Size.X
		default:
			dist += dist
		}
	}
	if r.Field220 != 1 || dist < r.Dist {
		r.Field220 = 1
		r.Dist = dist
		for side, n := range r.LinksCnt {
			for _, next := range r.Links[side][:n] {
				if next != nil {
					g.ComputeRoomDistances(next, r, dist)
				}
			}
		}
	}
}

// RankRoomsByDistance ranks all rooms by distance from start and assigns difficulty tiers (sub_525AF0).
func (g *Generator) RankRoomsByDistance(start *Room) *Room {
	*g.s.LongestDistBits = 0
	*g.s.FarthestRoom = ptrU32(unsafe.Pointer(start))
	g.FindFarthestRoom(start)
	far := (*Room)(u32Ptr(*g.s.FarthestRoom))
	far.Flags |= 1
	longest := math.Float32frombits(*g.s.LongestDistBits)
	count := 0
	for r := g.TopRoom(); r != nil; r = r.Next {
		count++
		r.Field360 = r.Dist / longest
	}
	g.SortRoomsByDistance()
	rank := 0
	for r := start; r != nil; r = r.DistNext {
		pct := 100
		if count > 1 {
			pct = rank * 100 / (count - 1)
		}
		switch {
		case r == start:
			r.Field364 = 1
		case pct < 30:
			r.Field364 = 2
		case pct < 60:
			r.Field364 = 4
		case pct < 90:
			r.Field364 = 8
		default:
			r.Field364 = 16
		}
		rank++
	}
	far.Field364 = 32
	return far
}

// FindFarthestRoom DFS-searches for the room with maximal Dist (sub_525BF0).
func (g *Generator) FindFarthestRoom(r *Room) {
	if r.Field220 == 2 {
		return
	}
	if r.Kind == 1 && r.Dist > math.Float32frombits(*g.s.LongestDistBits) {
		*g.s.FarthestRoom = ptrU32(unsafe.Pointer(r))
		*g.s.LongestDistBits = math.Float32bits(r.Dist)
	}
	r.Field220 = 2
	for side, n := range r.LinksCnt {
		for _, next := range r.Links[side][:n] {
			if next != nil {
				g.FindFarthestRoom(next)
			}
		}
	}
}

// SortRoomsByDistance insertion-sorts rooms into DistPrev/DistNext order (sub_525C90).
func (g *Generator) SortRoomsByDistance() {
	var head *Room
	for r := g.TopRoom(); r != nil; r = r.Next {
		var prev *Room
		next := head
		for next != nil && !(r.Dist < next.Dist) {
			prev, next = next, next.DistNext
		}
		r.DistPrev, r.DistNext = prev, next
		if prev == nil {
			head = r
		} else {
			prev.DistNext = r
		}
		if next != nil {
			next.DistPrev = r
		}
	}
	*g.s.DistSortedHead = ptrU32(unsafe.Pointer(head))
}

// FarthestRoom returns the farthest room found by RankRoomsByDistance (sub_5259E0).
func (g *Generator) FarthestRoom() *Room {
	return (*Room)(u32Ptr(*g.s.FarthestRoom))
}

// LongestDist returns the distance of the farthest room (sub_5259D0).
func (g *Generator) LongestDist() float64 {
	return float64(math.Float32frombits(*g.s.LongestDistBits))
}

func (g *Generator) setHallConnectRoom(idx int, r *Room) {
	v := ptrU32(unsafe.Pointer(r))
	g.s.HallConnectRooms[idx] = v
	if idx == 1 {
		*g.s.HallConnectRoom1 = v
	}
}

func (g *Generator) hallConnectRoom(idx int) *Room {
	if idx == 1 {
		return (*Room)(u32Ptr(*g.s.HallConnectRoom1))
	}
	return (*Room)(u32Ptr(g.s.HallConnectRooms[idx]))
}

// ConnectPrefabExit routes a 1-to-3-segment hallway from a prefab exit to room (sub_54B2D0).
func (g *Generator) ConnectPrefabExit(prefab *Prefab, side int32, room *Room) int32 {
	if side < 0 || int(side) >= len(prefab.Exits) {
		return 0
	}
	exit := &prefab.Exits[side]
	exitPt := Int2{X: exit.X, Y: exit.Y}
	width := exit.Cnt
	var dst Int2
	switch side {
	case 0:
		span := room.Width - width
		dst.X = room.GridPos.X + room.Width/2
		dst.Y = room.Height + room.GridPos.Y - 1
		if span >= 0 {
			for i := int32(0); i <= span; i++ {
				if g.ConnectHallVertical(prefab.Room, room, &exitPt, &dst, exit.Cnt) != 0 {
					return 1
				}
				dst.X++
				if dst.X > room.GridPos.X+span {
					dst.X = room.GridPos.X
				}
			}
		}
		vSpan := room.Height - width
		dst.Y = room.GridPos.Y + room.Height/2
		if vSpan < 0 {
			return 0
		}
		for i := int32(0); i <= vSpan; i++ {
			dst.X = room.GridPos.X
			if g.ConnectHallCornerUp(prefab.Room, room, &exitPt, &dst, exit.Cnt) != 0 {
				return 1
			}
			dst.X += room.Width - 1
			if g.ConnectHallCornerUp(prefab.Room, room, &exitPt, &dst, exit.Cnt) != 0 {
				return 1
			}
			dst.Y++
			if dst.Y > room.GridPos.Y+vSpan {
				dst.Y = room.GridPos.Y
			}
		}
		return 0
	case 1:
		span := room.Width - width
		dst.X = room.GridPos.X + room.Width/2
		dst.Y = room.GridPos.Y
		if span >= 0 {
			for i := int32(0); i <= span; i++ {
				if g.ConnectHallVertical(room, prefab.Room, &dst, &exitPt, exit.Cnt) != 0 {
					return 1
				}
				dst.X++
				if dst.X > room.GridPos.X+span {
					dst.X = room.GridPos.X
				}
			}
		}
		vSpan := room.Height - width
		dst.Y = room.GridPos.Y + room.Height/2
		if vSpan < 0 {
			return 0
		}
		for i := int32(0); i <= vSpan; i++ {
			dst.X = room.GridPos.X
			if g.ConnectHallCornerDown(prefab.Room, room, &exitPt, &dst, exit.Cnt) != 0 {
				return 1
			}
			dst.X += room.Width - 1
			if g.ConnectHallCornerDown(prefab.Room, room, &exitPt, &dst, exit.Cnt) != 0 {
				return 1
			}
			dst.Y++
			if dst.Y > room.GridPos.Y+vSpan {
				dst.Y = room.GridPos.Y
			}
		}
		return 0
	case 2:
		span := room.Width - width
		dst.X = room.GridPos.X
		dst.Y = room.GridPos.Y + room.Height/2
		if span >= 0 {
			for i := int32(0); i <= span; i++ {
				if g.ConnectHallHorizontal(prefab.Room, room, &exitPt, &dst, exit.Cnt) != 0 {
					return 1
				}
				dst.Y++
				if dst.Y > room.GridPos.Y+span {
					dst.Y = room.GridPos.Y
				}
			}
		}
		hSpan := room.Width - width
		dst.X = room.GridPos.X + room.Width/2
		if hSpan < 0 {
			return 0
		}
		for i := int32(0); i <= hSpan; i++ {
			dst.Y = room.GridPos.Y
			if g.ConnectHallCornerUp(room, prefab.Room, &dst, &exitPt, exit.Cnt) != 0 {
				return 1
			}
			dst.Y += room.Height - 1
			if g.ConnectHallCornerDown(room, prefab.Room, &dst, &exitPt, exit.Cnt) != 0 {
				return 1
			}
			dst.X++
			if dst.X > room.GridPos.X+hSpan {
				dst.X = room.GridPos.X
			}
		}
		return 0
	case 3:
		dst.X = room.GridPos.X + room.Width - 1
		span := room.Width - width
		dst.Y = room.GridPos.Y + room.Height/2
		if span >= 0 {
			for i := int32(0); i <= span; i++ {
				if g.ConnectHallHorizontal(room, prefab.Room, &dst, &exitPt, exit.Cnt) != 0 {
					return 1
				}
				dst.Y++
				if dst.Y > room.GridPos.Y+span {
					dst.Y = room.GridPos.Y
				}
			}
		}
		hSpan := room.Width - width
		dst.X = room.GridPos.X + room.Width/2
		if hSpan < 0 {
			return 0
		}
		for i := int32(0); i <= hSpan; i++ {
			dst.Y = room.GridPos.Y
			if g.ConnectHallCornerUp(room, prefab.Room, &dst, &exitPt, exit.Cnt) != 0 {
				return 1
			}
			dst.Y += room.Height - 1
			if g.ConnectHallCornerDown(room, prefab.Room, &dst, &exitPt, exit.Cnt) != 0 {
				return 1
			}
			dst.X++
			if dst.X > room.GridPos.X+hSpan {
				dst.X = room.GridPos.X
			}
		}
		return 0
	default:
		return 0
	}
}

// ConnectHallVertical routes a vertical 1- or 3-segment hallway chain (sub_54B810).
func (g *Generator) ConnectHallVertical(r1, r2 *Room, p3, p4 *Int2, width int32) int32 {
	dx := p4.X - p3.X
	absDX := dx
	if absDX < 0 {
		absDX = -absDX
	}
	*g.s.HallConnectCount = 0
	var pos types.Pointf
	if absDX != 0 {
		if absDX < 3 {
			return 0
		}
		midY := p3.Y - (p3.Y-p4.Y)/2 - 1
		h0 := g.MakeHallWithLength(2, width, p3.Y-midY)
		g.setHallConnectRoom(int(*g.s.HallConnectCount), h0)
		pos.X = float32(float64(p3.X) * CellSize)
		midYf := float64(midY) * CellSize
		pos.Y = float32(midYf)
		SetRoomPos(h0, &pos)
		*g.s.HallConnectCount++
		if dx <= 0 {
			h1 := g.MakeHallWithLength(5, width, p3.X-p4.X)
			pos.Y = float32(midYf)
			g.setHallConnectRoom(int(*g.s.HallConnectCount), h1)
			pos.X = float32(float64(p4.X) * CellSize)
			g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 3)
		} else {
			h1 := g.MakeHallWithLength(4, width, p4.X-p3.X)
			g.setHallConnectRoom(int(*g.s.HallConnectCount), h1)
			pos.Y = float32(midYf)
			pos.X = float32(float64(width+p3.X) * CellSize)
			g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 2)
		}
		SetRoomPos(g.hallConnectRoom(int(*g.s.HallConnectCount)), &pos)
		*g.s.HallConnectCount++
		h2 := g.MakeHallWithLength(2, width, midY-p4.Y-1)
		g.setHallConnectRoom(int(*g.s.HallConnectCount), h2)
		pos.X = float32(float64(p4.X) * CellSize)
		pos.Y = float32(float64(p4.Y+1) * CellSize)
		SetRoomPos(h2, &pos)
		g.LinkRoomsBoth(g.hallConnectRoom(1), g.hallConnectRoom(2), 0)
	} else {
		h0 := g.MakeHallWithLength(2, width, p3.Y-p4.Y-1)
		g.setHallConnectRoom(int(*g.s.HallConnectCount), h0)
		pos.X = float32(float64(p4.X) * CellSize)
		pos.Y = float32(float64(p4.Y+1) * CellSize)
		SetRoomPos(h0, &pos)
	}
	*g.s.HallConnectCount++
	return g.CommitHallChain(r1, r2, 0, 1)
}

// ConnectHallHorizontal routes a horizontal 1- or 3-segment hallway chain (sub_54BB20).
func (g *Generator) ConnectHallHorizontal(r1, r2 *Room, p3, p4 *Int2, width int32) int32 {
	dy := p4.Y - p3.Y
	absDY := dy
	if absDY < 0 {
		absDY = -absDY
	}
	*g.s.HallConnectCount = 0
	var pos types.Pointf
	if absDY != 0 {
		if absDY < 3 {
			return 0
		}
		midX := p3.X + (p4.X-p3.X)/2
		h0 := g.MakeHallWithLength(4, width, midX-p3.X+width-1)
		g.setHallConnectRoom(int(*g.s.HallConnectCount), h0)
		pos.X = float32(float64(p3.X+1) * CellSize)
		pos.Y = float32(float64(p3.Y) * CellSize)
		SetRoomPos(h0, &pos)
		*g.s.HallConnectCount++
		if dy <= 0 {
			h1 := g.MakeHallWithLength(2, width, p3.Y-p4.Y)
			g.setHallConnectRoom(int(*g.s.HallConnectCount), h1)
			pos.X = float32(float64(midX) * CellSize)
			pos.Y = float32(float64(p4.Y) * CellSize)
			g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 0)
		} else {
			h1 := g.MakeHallWithLength(3, width, p4.Y-p3.Y)
			g.setHallConnectRoom(int(*g.s.HallConnectCount), h1)
			pos.X = float32(float64(midX) * CellSize)
			pos.Y = float32(float64(p3.Y+width) * CellSize)
			g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 1)
		}
		SetRoomPos(g.hallConnectRoom(int(*g.s.HallConnectCount)), &pos)
		*g.s.HallConnectCount++
		h2 := g.MakeHallWithLength(4, width, p4.X-midX-width)
		g.setHallConnectRoom(int(*g.s.HallConnectCount), h2)
		pos.X = float32(float64(width+midX) * CellSize)
		pos.Y = float32(float64(p4.Y) * CellSize)
		SetRoomPos(h2, &pos)
		g.LinkRoomsBoth(g.hallConnectRoom(1), g.hallConnectRoom(2), 2)
	} else {
		h0 := g.MakeHallWithLength(4, width, p4.X-p3.X-1)
		g.setHallConnectRoom(int(*g.s.HallConnectCount), h0)
		pos.X = float32(float64(p3.X+1) * CellSize)
		pos.Y = float32(float64(p3.Y) * CellSize)
		SetRoomPos(h0, &pos)
	}
	*g.s.HallConnectCount++
	return g.CommitHallChain(r1, r2, 2, 3)
}

// ConnectHallCornerUp routes an L-shaped upward hallway chain (sub_54BD90).
func (g *Generator) ConnectHallCornerUp(r1, r2 *Room, p3, p4 *Int2, width int32) int32 {
	if p4.Y > p3.Y-width {
		return 0
	}
	*g.s.HallConnectCount = 0
	dx := p4.X - p3.X
	h0 := g.MakeHallWithLength(2, width, p3.Y-p4.Y)
	g.setHallConnectRoom(0, h0)
	pos := types.Pointf{
		X: float32(float64(p3.X) * CellSize),
		Y: float32(float64(p4.Y) * CellSize),
	}
	SetRoomPos(h0, &pos)
	*g.s.HallConnectCount++
	var endSide int32
	if dx <= 0 {
		h1 := g.MakeHallWithLength(5, width, p3.X-p4.X-1)
		g.setHallConnectRoom(1, h1)
		pos.X = float32(float64(p4.X+1) * CellSize)
		pos.Y = float32(float64(p4.Y) * CellSize)
		g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 3)
		endSide = 2
	} else {
		h1 := g.MakeHallWithLength(4, width, p4.X-p3.X-width)
		g.setHallConnectRoom(1, h1)
		pos.X = float32(float64(width+p3.X) * CellSize)
		pos.Y = float32(float64(p4.Y) * CellSize)
		g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 2)
		endSide = 3
	}
	SetRoomPos(g.hallConnectRoom(1), &pos)
	*g.s.HallConnectCount++
	return g.CommitHallChain(r1, r2, 0, endSide)
}

// ConnectHallCornerDown routes an L-shaped downward hallway chain (sub_54BF20).
func (g *Generator) ConnectHallCornerDown(r1, r2 *Room, p3, p4 *Int2, width int32) int32 {
	if p4.Y <= p3.Y {
		return 0
	}
	*g.s.HallConnectCount = 0
	dx := p4.X - p3.X
	h0 := g.MakeHallWithLength(3, width, p4.Y-p3.Y+width-1)
	g.setHallConnectRoom(0, h0)
	pos := types.Pointf{
		X: float32(float64(p3.X) * CellSize),
		Y: float32(float64(p3.Y+1) * CellSize),
	}
	SetRoomPos(h0, &pos)
	*g.s.HallConnectCount++
	var endSide int32
	if dx <= 0 {
		h1 := g.MakeHallWithLength(5, width, p3.X-p4.X-1)
		g.setHallConnectRoom(1, h1)
		pos.X = float32(float64(p4.X+1) * CellSize)
		pos.Y = float32(float64(p4.Y) * CellSize)
		g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 3)
		endSide = 2
	} else {
		h1 := g.MakeHallWithLength(4, width, p4.X-p3.X-width)
		g.setHallConnectRoom(1, h1)
		pos.X = float32(float64(width+p3.X) * CellSize)
		pos.Y = float32(float64(p4.Y) * CellSize)
		g.LinkRoomsBoth(g.hallConnectRoom(0), g.hallConnectRoom(1), 2)
		endSide = 3
	}
	SetRoomPos(g.hallConnectRoom(1), &pos)
	*g.s.HallConnectCount++
	return g.CommitHallChain(r1, r2, 1, endSide)
}

// CommitHallChain validates no overlaps and adds the staged hallway segments to the map (sub_54BA60).
func (g *Generator) CommitHallChain(r1, r2 *Room, side1, side2 int32) int32 {
	n := int(*g.s.HallConnectCount)
	if n > 0 {
		for i := 0; i < int(*g.s.HallConnectCount); i++ {
			if g.RoomOverlaps(g.hallConnectRoom(i)) != nil {
				for j := 0; j < int(*g.s.HallConnectCount); j++ {
					g.FreeRoom(g.hallConnectRoom(j))
				}
				return 0
			}
			n = int(*g.s.HallConnectCount)
		}
	}
	if n > 0 {
		for i := 0; i < int(*g.s.HallConnectCount); i++ {
			g.AddNewRoom(g.hallConnectRoom(i))
		}
	}
	g.LinkRoomsBoth(r1, g.hallConnectRoom(0), side1)
	lastIdx := int(*g.s.HallConnectCount) - 1
	g.LinkRoomsBoth(r2, g.hallConnectRoom(lastIdx), side2)
	return 1
}
