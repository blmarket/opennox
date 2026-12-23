package mapgen

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
)

// AllocBuffer allocates the 8KB mapgen scratch buffer (nox_xxx_mapgenAllocBuffer_5213E0).
func (g *Generator) AllocBuffer() int32 {
	*g.s.ScratchBuffer = ptrU32(g.host.Calloc(1, 8192))
	return bool2int(*g.s.ScratchBuffer != 0)
}

// FreeBuffer releases the mapgen scratch buffer (nox_xxx_mapgenFreeBuffer_521400).
func (g *Generator) FreeBuffer() {
	g.host.Free(u32Ptr(*g.s.ScratchBuffer))
}

// AllocGrid allocates the (2*GridRadius+1)^2 room occupancy grid (sub_520EA0).
func (g *Generator) AllocGrid(theme *Theme) int32 {
	n := uint32(theme.GridRadius)
	*g.s.GridSize = 2*n + 1
	*g.s.GridHalfSize = n
	size := int32(*g.s.GridSize)
	grid := g.host.Calloc(uintptr(uint32(size)), unsafe.Sizeof(uintptr(0)))
	*g.s.GridRowsPtr = ptrU32(grid)
	if grid == nil {
		return 0
	}
	rows := unsafe.Slice((**GridCell)(grid), int(size))
	for i := int32(0); i < size; i++ {
		row := (*GridCell)(g.host.Calloc(uintptr(uint32(size)), unsafe.Sizeof(GridCell{})))
		rows[i] = row
		if row == nil {
			return 0
		}
	}
	for y := int32(0); y < size; y++ {
		for x := int32(0); x < size; x++ {
			c := &unsafe.Slice(rows[x], int(size))[y]
			c.X = int32(uint32(x) - *g.s.GridHalfSize)
			c.Y = int32(uint32(y) - *g.s.GridHalfSize)
			c.Room = nil
		}
	}
	return 1
}

// FreeGrid releases the room occupancy grid (sub_520F80).
func (g *Generator) FreeGrid() {
	grid := u32Ptr(*g.s.GridRowsPtr)
	n := int(int32(*g.s.GridSize))
	if grid != nil && n > 0 {
		rows := unsafe.Slice((*unsafe.Pointer)(grid), n)
		for i := 0; i < n; i++ {
			g.host.Free(rows[i])
		}
	}
	g.host.Free(grid)
}

func (g *Generator) roomCells(r *Room) func(func(*GridCell) bool) {
	return func(yield func(*GridCell) bool) {
		var start Int2
		RoundFloatToGrid(&r.Pos, &start)
		width := r.Width
		if width < 0 {
			width = 1
		}
		for y := int32(0); y < r.Height; y++ {
			for x := int32(0); x < width; x++ {
				pt := Int2{X: start.X + x, Y: start.Y + y}
				if cell := g.GridCellAt(&pt); cell != nil && !yield(cell) {
					return
				}
			}
		}
	}
}

// MarkRoomCells writes r into its grid cells (sub_521100).
func (g *Generator) MarkRoomCells(r *Room) int32 {
	for cell := range g.roomCells(r) {
		cell.Room = r
	}
	return r.Height
}

// ClearRoomCells clears r from its grid cells (sub_521180).
func (g *Generator) ClearRoomCells(r *Room) int32 {
	for cell := range g.roomCells(r) {
		cell.Room = nil
	}
	return r.Height
}

// RoomOverlaps returns the first room occupying any cell of r, or nil (sub_521200).
func (g *Generator) RoomOverlaps(r *Room) *Room {
	for cell := range g.roomCells(r) {
		if cell.Room != nil {
			return cell.Room
		}
	}
	return nil
}

// RoomAt returns the room occupying grid cell pt, or nil (sub_521290).
func (g *Generator) RoomAt(pt *Int2) *Room {
	if c := g.GridCellAt(pt); c != nil {
		return c.Room
	}
	return nil
}

// SeparateRoom pushes r away from overlapping rooms up to 25 times (sub_5212B0).
func (g *Generator) SeparateRoom(r, block *Room) int32 {
	for range 25 {
		dx := block.GridPos.X - r.GridPos.X
		dy := block.GridPos.Y - r.GridPos.Y
		distances := [4]int32{block.Height + dy, r.Height - dy, block.Width + dx, r.Width - dx}
		side := 0
		for i, d := range distances {
			if d < distances[side] {
				side = i
			}
		}
		pos := r.Pos
		delta := float64(distances[side]) * CellSize
		if side%2 != 0 {
			delta = -delta
		}
		if side < 2 {
			pos.Y = float32(float64(pos.Y) + delta)
		} else {
			pos.X = float32(float64(pos.X) + delta)
		}
		SetRoomPos(r, &pos)
		block = g.RoomOverlaps(r)
		if block == nil {
			return 1
		}
	}
	return 0
}

// TopRoom returns the head of the active room linked list (nox_xxx_mapGenGetTopRoom_521710).
func (g *Generator) TopRoom() *Room {
	return (*Room)(u32Ptr(*g.s.TopRoom))
}

// NextRoom returns r.Next (sub_521720).
func NextRoom(r *Room) *Room {
	if r == nil {
		return nil
	}
	return r.Next
}

// AddNewRoom prepends r to the active room list and marks its grid cells (nox_xxx_mapGenAddNewRoom_521730).
func (g *Generator) AddNewRoom(r *Room) int32 {
	r.Prev = nil
	r.Next = g.TopRoom()
	if r.Next != nil {
		r.Next.Prev = r
	}
	*g.s.TopRoom = ptrU32(unsafe.Pointer(r))
	return g.MarkRoomCells(r)
}

// RemoveRoom unlinks r from the active room list and clears its grid cells (sub_521760).
func (g *Generator) RemoveRoom(r *Room) int32 {
	if r.Prev != nil {
		r.Prev.Next = r.Next
	} else {
		*g.s.TopRoom = ptrU32(unsafe.Pointer(r.Next))
	}
	if r.Next != nil {
		r.Next.Prev = r.Prev
	}
	return g.ClearRoomCells(r)
}

// RoomFitsTheme reports whether every cell of r lies within [-MapSize, MapSize] (sub_5217A0).
func RoomFitsTheme(theme *Theme, r *Room) int32 {
	y := float64(r.Pos.Y)
	limit := float64(theme.MapSize)
	for j := int32(0); j < r.Height; j++ {
		x := float64(r.Pos.X)
		for i := int32(0); i < r.Width; i++ {
			if !(limit >= math.Abs(x) && limit >= math.Abs(y)) {
				return 0
			}
			x += CellSize
		}
		y += CellSize
	}
	return 1
}

// RoomFitsAndClear reports whether r fits within theme bounds and does not overlap (sub_521820).
func (g *Generator) RoomFitsAndClear(theme *Theme, r *Room) int32 {
	return bool2int(RoomFitsTheme(theme, r) != 0 && g.RoomOverlaps(r) == nil)
}

// UpdateRoomRect updates r.Rect from r.Pos and r.Size (nox_xxx_mapGenUpdateRoomRect_521850).
func UpdateRoomRect(r *Room) *Room {
	r.Rect.X1 = r.Pos.X
	r.Rect.Y1 = r.Pos.Y
	r.Rect.X2 = float32(float64(r.Size.X) + float64(r.Pos.X))
	r.Rect.Y2 = float32(float64(r.Size.Y) + float64(r.Pos.Y))
	return r
}

// SetRoomPos sets r.Pos, updates r.GridPos and r.Rect (nox_xxx_mapGenSetRoomPos_521880).
func SetRoomPos(r *Room, pos *types.Pointf) *Room {
	r.Pos = *pos
	RoundFloatToGrid(pos, &r.GridPos)
	return UpdateRoomRect(r)
}

// HasRoomLink reports whether any link on side of r is a room (kind == 1) (sub_5218B0).
func HasRoomLink(r *Room, side int32) int32 {
	n := int(r.LinksCnt[side])
	if n <= 0 {
		return 0
	}
	for _, other := range unsafe.Slice(&r.Links[side][0], n) {
		if other != nil && other.Kind == 1 {
			return 1
		}
	}
	return 0
}

// LinkRoom appends target to r.Links[side] (sub_521900).
func LinkRoom(r, target *Room, side int32) int32 {
	cnt := &r.LinksCnt[side]
	if *cnt >= 8 {
		return 0
	}
	r.Links[side][*cnt] = target
	*cnt++
	return 1
}

// LinkRoomsBoth links a->b on side and b->a on the opposite side (sub_521A70).
func (g *Generator) LinkRoomsBoth(a, b *Room, side int32) int32 {
	LinkRoom(a, b, side)
	return LinkRoom(b, a, g.OppositeDir(side))
}

// MakeRoomStruct allocates a Room of size (w, h) cells (nox_xxx_mapGenMakeRoomStruct_521940).
func (g *Generator) MakeRoomStruct(w, h int32) *Room {
	r := allocStruct[Room](g.host)
	if r != nil {
		r.Kind = 1
		r.Width, r.Height = w, h
		r.Size.X = float32(float64(w) * CellSize)
		r.Size.Y = float32(float64(h) * CellSize)
	}
	return r
}

// PrepareRoom creates a randomly sized room using theme settings (nox_xxx_mapGenPrepareRoom_521990).
func (g *Generator) PrepareRoom(theme *Theme) *Room {
	size, spread := int32(theme.MidRoomSize), int32(theme.RoomVariance)
	w := max(5, g.RandTriangular(size, spread))
	h := max(5, size-spread, g.RandTriangular(w, int32(float64(w)*0.30000001)))
	if theme.UseDoors != 0 {
		g.RandInt(0, 2)
	}
	return g.MakeRoomStruct(w, h)
}

// FreeRoom frees r and all of its RoomObj reservations (sub_521A10).
func (g *Generator) FreeRoom(r *Room) {
	for o := r.Objs; o != nil; {
		next := o.Next
		g.host.Free(unsafe.Pointer(o))
		o = next
	}
	g.host.Free(unsafe.Pointer(r))
}

// FreeAllRooms frees the entire active room list (nox_xxx_mapGenFreeTopRoom_521A40).
func (g *Generator) FreeAllRooms() {
	for r := g.TopRoom(); r != nil; {
		next := r.Next
		g.FreeRoom(r)
		r = next
	}
	*g.s.TopRoom = 0
}

// IsHallOppositeSide reports whether side is the back side of hall r (sub_521AA0).
func IsHallOppositeSide(r *Room, side int32) int32 {
	var back int32
	switch r.Kind {
	case 1:
		return 0
	case 2:
		back = 1
	case 3:
		back = 0
	case 4:
		back = 3
	case 5:
		back = 2
	default:
		back = int32(ptrU32(unsafe.Pointer(r)))
	}
	return bool2int(side == back)
}

// RoomAlignX picks a random X aligned along room a for hall b (sub_521B00).
func (g *Generator) RoomAlignX(a, b *Room) float64 {
	return float64(g.RandInt(0, a.Width-b.Width))*CellSize + float64(a.Pos.X)
}

// RoomAlignY picks a random Y aligned along room a for hall b (sub_521B30).
func (g *Generator) RoomAlignY(a, b *Room) float64 {
	return float64(g.RandInt(0, a.Height-b.Height))*CellSize + float64(a.Pos.Y)
}

// RoomAlignRevX picks a random X for room a aligned to hall b (sub_521B60).
func (g *Generator) RoomAlignRevX(a, b *Room) float64 {
	return float64(b.Pos.X) - float64(g.RandInt(0, a.Width-b.Width))*CellSize
}

// RoomAlignRevY picks a random Y for room a aligned to hall b (sub_521B90).
func (g *Generator) RoomAlignRevY(a, b *Room) float64 {
	return float64(b.Pos.Y) - float64(g.RandInt(0, a.Height-b.Height))*CellSize
}

// AddRoomObj reserves a rectangle inside r (sub_521BC0).
func (g *Generator) AddRoomObj(r *Room, pos *types.Pointf, w, h float32) *RoomObj {
	obj := allocStruct[RoomObj](g.host)
	if obj != nil {
		obj.Min = *pos
		obj.Max.X = w + pos.X
		obj.Max.Y = h + pos.Y
		obj.Next = r.Objs
		r.Objs = obj
	}
	return obj
}

// ClearPrefabRoomObjs frees all kind==1 RoomObj entries of r (sub_521C10).
func (g *Generator) ClearPrefabRoomObjs(r *Room) {
	var prev *RoomObj
	for it := r.Objs; it != nil; {
		next := it.Next
		if it.Kind == 1 {
			if prev != nil {
				prev.Next = next
			} else {
				r.Objs = next
			}
			g.host.Free(unsafe.Pointer(it))
		} else {
			prev = it
		}
		it = next
	}
}

// RoomObjFits checks whether obj lies inside r.Rect with 0.5 margin (sub_521EB0).
func RoomObjFits(r *Room, obj *RoomObj) int32 {
	if float64(obj.Min.X)+0.5 >= float64(r.Rect.X1) && float64(obj.Max.X)-0.5 <= float64(r.Rect.X2) &&
		float64(obj.Min.Y)+0.5 >= float64(r.Rect.Y1) && float64(obj.Max.Y)-0.5 <= float64(r.Rect.Y2) {
		return 1
	}
	return 0
}

// RoomObjOverlaps returns the first RoomObj in r overlapping q, or nil (sub_521F10).
func RoomObjOverlaps(r *Room, q *RoomObj) *RoomObj {
	for obj := r.Objs; obj != nil; obj = obj.Next {
		if obj != q && float64(q.Min.X+0.5) < float64(obj.Max.X)-0.5 &&
			float64(q.Max.X-0.5) > float64(obj.Min.X)+0.5 &&
			q.Min.Y+0.5 < obj.Max.Y-0.5 && q.Max.Y-0.5 > obj.Min.Y+0.5 {
			return obj
		}
	}
	return nil
}

// SampleRoom picks a random point inside r avoiding reserved RoomObjs (sub_5226D0).
func (g *Generator) SampleRoom(r *Room, scale float32, out *types.Pointf) int32 {
	rect := r.Rect
	cx, cy := (rect.X1+rect.X2)*0.5, (rect.Y1+rect.Y2)*0.5
	dx, dy := (rect.X2-rect.X1)*0.5, (rect.Y2-rect.Y1)*0.5
	for range 10 {
		out.X = float32(g.RandFloat(-dx, dx)*float64(scale) + float64(cx))
		out.Y = float32(g.RandFloat(-dy, dy)*float64(scale) + float64(cy))
		if PointInRoomObjs(r, out) == 0 {
			return 1
		}
	}
	return 0
}

// PointInRoomObjs checks whether p lies inside any reserved RoomObj of r (sub_5227B0).
func PointInRoomObjs(r *Room, p *types.Pointf) int32 {
	for obj := r.Objs; obj != nil; obj = obj.Next {
		if p.X < obj.Min.X || p.X > obj.Max.X || p.Y < obj.Min.Y || p.Y > obj.Max.Y {
			continue
		}
		return 1
	}
	return 0
}

// IsHall reports whether r is a hallway (kind 2..5) (nox_xxx_mapGenCheckRoomType_5238F0).
func IsHall(r *Room) int32 {
	k := r.Kind
	return bool2int(k == 2 || k == 3 || k == 4 || k == 5)
}

// HallToDir maps hall kind (2..5) to direction (0..3) (sub_523920).
func HallToDir(kind int32) int32 {
	switch kind {
	case 3:
		return 1
	case 4:
		return 2
	case 5:
		return 3
	}
	return 0
}

// OppositeDir returns the opposite direction (0<->1, 2<->3) (sub_523960).
func (g *Generator) OppositeDir(dir int32) int32 {
	if dir < 0 || int(dir) >= len(g.s.OppDirTable) {
		return 0
	}
	return int32(g.s.OppDirTable[dir])
}

// TurnRightDir returns the right-turn direction for hall kind (sub_523970).
func TurnRightDir(kind int32) int32 {
	switch kind {
	case 2:
		return 3
	case 3:
		return 2
	case 5:
		return 1
	}
	return 0
}

// TurnLeftDir returns the left-turn direction for hall kind (sub_5239B0).
func (g *Generator) TurnLeftDir(kind int32) int32 {
	return g.OppositeDir(TurnRightDir(kind))
}

// FloatNear reports whether |a-b| < FloatEpsilon (sub_524660).
func (g *Generator) FloatNear(a, b float32) int32 {
	return bool2int(math.Abs(float64(a-b)) < *g.s.FloatEpsilon)
}

// CheckDecorSettings computes cumulative frequencies per constraint bucket (nox_xxx_mapgenCheckSettings_520AD0).
func CheckDecorSettings(group *DecorGroup) int32 {
	for i := range group.Freqs {
		group.Freqs[i] = 0
	}
	for d := (*Decor)(u32Ptr(group.Head)); d != nil; d = d.Next {
		c, f := d.OccurConstraint, d.Frequency
		for k := 0; k < 6; k++ {
			if c == 0 || c&(1<<k) != 0 {
				group.Freqs[k] += f
			}
		}
	}
	for _, total := range group.Freqs {
		if total == 0 {
			return 0
		}
	}
	return 1
}

// DecorCheckConstraint reports whether d's occur constraint matches room r (nox_xxx_mapGenDecorChkConstaint_5241C0).
func DecorCheckConstraint(d *Decor, r *Room) int32 {
	v := d.OccurConstraint
	return bool2int(uint8(r.Field364)&v != 0 || v == 0)
}

// DecorFillsRoom reports whether room r's max dimension fits d's room size bounds (nox_xxx_mapGenChkDecorFillsRoom_5241F0).
func DecorFillsRoom(d *Decor, r *Room) int32 {
	v := max(r.Width, r.Height)
	return bool2int(v >= d.RoomSizeMin && v <= d.RoomSizeMax)
}

// DecorCheckLimit decrements d.OccurLimit and moves exhausted decors to the tail (nox_xxx_mapGenDecorChkLimit_524220).
func DecorCheckLimit(group *DecorGroup, d *Decor) int8 {
	lim := d.OccurLimit
	if lim == 0 {
		return 0
	}
	lim--
	d.OccurLimit = lim
	if lim != 0 {
		return int8(lim)
	}
	c, f := d.OccurConstraint, d.Frequency
	for k := 1; k < 5; k++ {
		if c&(1<<k) != 0 {
			group.Freqs[k] -= f
		}
	}
	i := (*Decor)(u32Ptr(group.Head))
	var prev *Decor
	for i != nil && i != d {
		prev = i
		i = i.Next
	}
	lastNext := ptrU32(unsafe.Pointer(i))
	if prev != nil {
		prev.Next = d.Next
		lastNext = ptrU32(unsafe.Pointer(d.Next))
	} else {
		group.Head = ptrU32(unsafe.Pointer(d.Next))
	}
	if group.Head != 0 {
		last := (*Decor)(u32Ptr(group.Head))
		for last.Next != nil {
			last = last.Next
		}
		last.Next = d
		lastNext = 0
	} else {
		group.Head = ptrU32(unsafe.Pointer(d))
	}
	d.Next = nil
	d.Field66 = 1
	return int8(uint8(lastNext))
}

// PickDecor selects a weighted random decor from group for room r (sub_524090).
func (g *Generator) PickDecor(r *Room, group *DecorGroup) *Decor {
	total := int32(ptrU32(unsafe.Pointer(r)))
	for i := 0; ; i++ {
		switch r.Field364 {
		case 1:
			total = int32(group.Freqs[0])
		case 2:
			total = int32(group.Freqs[1])
		case 4:
			total = int32(group.Freqs[2])
		case 8:
			total = int32(group.Freqs[3])
		case 0x10:
			total = int32(group.Freqs[4])
		case 0x20:
			total = int32(group.Freqs[5])
		}
		if total <= 0 {
			return nil
		}
		roll := g.RandInt(0, total)
		d := (*Decor)(u32Ptr(group.Head))
		for ; d != nil; d = d.Next {
			if DecorCheckConstraint(d, r) != 0 {
				roll = int32(uint32(roll) - d.Frequency)
				if roll <= 0 {
					break
				}
			}
		}
		if d == nil {
			continue
		}
		if DecorFillsRoom(d, r) != 0 && d.Field66 == 0 {
			DecorCheckLimit(group, d)
			return d
		}
		if i >= 100 {
			break
		}
	}
	return nil
}

// PickBackdropDecor assigns a backdrop decor from theme.Decor[3] to r (sub_524070).
func (g *Generator) PickBackdropDecor(theme *Theme, r *Room) *Decor {
	d := g.PickDecor(r, &theme.Decor[3])
	r.Decor = d
	return d
}

// PickWallFloor picks a random WallFloor entry from decor d (sub_5244D0).
func (g *Generator) PickWallFloor(d *Decor) *WallFloor {
	res := d.WallFloor
	for n := g.RandInt(0, d.WallFloorCnt-1); n != 0; n-- {
		res = res.Next
	}
	return res
}

// HallBranchChoice selects the next branching shape for hall r (sub_4D5D20).
func (g *Generator) HallBranchChoice(r *Room) int32 {
	if r.Kind == 2 || r.Kind == 3 {
		if uint32(r.Width) >= uint32(r.Height) {
			return 1
		}
	} else if uint32(r.Height) >= uint32(r.Width) {
		return 1
	}
	if g.RandInt(1, 100) <= int32(g.s.Theme.HallBranchRate) {
		g.RandInt(1, 100)
		return 32
	}
	if g.RandInt(1, 100) <= int32(g.s.Theme.HallRoomRate) {
		return 1
	}
	if g.RandInt(1, 100) >= 50 {
		return 4
	}
	return 2
}
