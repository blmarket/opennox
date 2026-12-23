package mapgen

import (
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// AddToInventory prepends item to owner's inventory list (sub_522300).
func AddToInventory(owner, item *server.Object) *server.Object {
	item.Field125 = nil
	item.InvNextItem = owner.InvFirstItem
	if first := owner.InvFirstItem; first != nil {
		first.Field125 = item
	}
	owner.InvFirstItem = item
	item.InvHolder = owner
	return item
}

// SelectObjectType sets CurrentObjTypeID by object type name (nox_xxx_mapGenGetObjID_527940).
func (g *Generator) SelectObjectType(name string) int32 {
	if strings.EqualFold(name, "NONE") {
		*g.s.CurrentObjTypeID = 0
		return 1
	}
	*g.s.CurrentObjTypeID = uint32(g.host.ObjectTypeID(name))
	return 1
}

// SelectObjectTypeRaw mirrors nox_xxx_mapGenGetObjID_527940 including nil check.
func (g *Generator) SelectObjectTypeRaw(name string, nonNil bool) int32 {
	if !nonNil {
		return 0
	}
	return g.SelectObjectType(name)
}

// PlaceSelectedObject creates and places an object of CurrentObjTypeID at pos (nox_xxx_mapGenPlaceObj_5279B0).
func (g *Generator) PlaceSelectedObject(pos *types.Pointf) *server.Object {
	var pt types.Pointf
	if *g.s.CurrentObjTypeID == 0 || FixCoords(pos, &pt) == 0 {
		return nil
	}
	obj := g.host.NewObjectWithTypeInd(int(*g.s.CurrentObjTypeID))
	return g.MoveObjectToMapPos(obj, pos)
}

// MoveObjectToMapPos assigns extent/flags and registers obj at rotated map position pos (nox_xxx_mapGenMoveObject_527A10).
func (g *Generator) MoveObjectToMapPos(obj *server.Object, pos *types.Pointf) *server.Object {
	var pt types.Pointf
	if FixCoords(pos, &pt) == 0 || obj == nil {
		return obj
	}
	obj.Extent = *g.s.NextObjectExtent
	*g.s.NextObjectExtent++
	obj.ObjFlags |= object.Flags(0x1000000)
	if g.host.IsDoorXFer(g.host.ObjectTypeName(obj)) {
		pt.X = float32(23 * int(float64(pt.X)*0.043478262+0.5))
		pt.Y = float32(23 * int(float64(pt.Y)*0.043478262+0.5))
	}
	obj.PosVec = pt
	g.host.CreateObjectAt(obj, nil, pt.X, pt.Y)
	g.host.ClearPendingObjects()
	return obj
}

// OrientObject sets facing angle on a monster or door object (nox_xxx_mapGenOrientObj_527C60).
func (g *Generator) OrientObject(obj *server.Object, dir int32) int32 {
	if obj == nil {
		return 0
	}
	if uint8(obj.ObjClass)&2 == 2 {
		ud := (*server.MonsterUpdateData)(obj.UpdateData)
		ang := g.host.Direction4ToAngle(g.host.MapGenDirToDir4(dir))
		ud.Direction94 = uint32(ang)
		obj.Direction1 = server.Dir16(uint16(ang))
		return 1
	}
	if uint32(obj.ObjClass)&0x80 == 0 {
		return 0
	}
	ud := (*server.DoorUpdateData)(obj.UpdateData)
	var angle uint32
	switch dir {
	case 1:
		angle = 0
	case 3:
		angle = 24
	case 5:
		angle = 8
	case 7:
		angle = 16
	default:
		return 0
	}
	ud.Angle = angle
	ud.TargetAngle = angle
	ud.InitialAngle = angle
	return 1
}

// SetSpellbookSpell writes the spell byte into a SpellBook's UseData (nox_xxx_mapGenFinishSpellbook_527DB0).
func (g *Generator) SetSpellbookSpell(obj *server.Object, spell byte) int32 {
	if obj == nil {
		return 0
	}
	if !g.host.IsSpellRewardXFer(g.host.ObjectTypeName(obj)) {
		return 0
	}
	*(*byte)(obj.UseData.Ptr) = spell
	return 1
}

// SetExitMapName copies the destination map name into an Exit object's CollideData (sub_527D50).
func (g *Generator) SetExitMapName(obj *server.Object, name string, nonNil bool) int32 {
	if obj == nil || !nonNil {
		return 0
	}
	if !g.host.IsExitXFer(g.host.ObjectTypeName(obj)) {
		return 0
	}
	dst := unsafe.Slice((*byte)(obj.CollideData), 0x50)
	// strncpy pads up to 0x50 bytes with zeroes.
	n := copy(dst, name)
	for i := n; i < len(dst); i++ {
		dst[i] = 0
	}
	return 1
}

// PlaceDoorHSingle places a single horizontal door (nox_xxx_mapgen_525690).
func (g *Generator) PlaceDoorHSingle(r *Room, p *types.Pointf, n int32) int32 {
	return g.placeDoor(r.Decor.Door[:], p, n, false, false)
}

// PlaceDoorHDouble places a double horizontal door (nox_xxx_mapgen_525740).
func (g *Generator) PlaceDoorHDouble(r *Room, p *types.Pointf, n int32) int32 {
	return g.placeDoor(r.Decor.DoubleDoor[:], p, n, false, true)
}

// PlaceDoorVSingle places a single vertical door (nox_xxx_mapgen_525830).
func (g *Generator) PlaceDoorVSingle(r *Room, p *types.Pointf, n int32) int32 {
	return g.placeDoor(r.Decor.Door[:], p, n, true, false)
}

// PlaceDoorVDouble places a double vertical door (nox_xxx_mapgen_5258E0).
func (g *Generator) PlaceDoorVDouble(r *Room, p *types.Pointf, n int32) int32 {
	return g.placeDoor(r.Decor.DoubleDoor[:], p, n, true, true)
}

func (g *Generator) placeDoor(nameBuf []byte, p *types.Pointf, n int32, vertical, double bool) int32 {
	if nameBuf[0] == 0 {
		return 0
	}
	name := cStrFromSlice(nameBuf)
	pt := *p
	axis := &pt.X
	first, second := int32(5), int32(3)
	if vertical {
		g.PlaceWallSpanV(p, n+1)
		axis = &pt.Y
		first, second = 7, 1
	} else {
		g.PlaceWallSpanH(p, n+1)
	}
	*axis = float32(float64(*axis) + float64(n/2)*CellSize)
	g.DeleteWallAtMapPos(&pt)
	if double {
		*axis = float32(float64(*axis) + CellSize)
		g.DeleteWallAtMapPos(&pt)
		*axis = float32(float64(*axis) - 48.790367)
	} else {
		*axis = float32(float64(*axis) - 16.263456)
	}
	g.SelectObjectType(name)
	place := func(dir int32) {
		if obj := g.PlaceSelectedObject(&pt); obj != nil {
			g.OrientObject(obj, dir)
		}
	}
	place(first)
	if double {
		*axis = float32(float64(*axis) + 65.053825)
		place(second)
	}
	return 1
}

// ApplyForEachRules populates staged prefab objects matching FOREACH rules (nox_xxx_mapgen_521C60).
func (g *Generator) ApplyForEachRules(theme *Theme, rules *ForEach) int32 {
	for obj := g.FirstPrefabObject(); obj != nil; obj = NextPrefabObject(obj) {
		for rule := rules; rule != nil; rule = rule.Next {
			if uint32(obj.TypeInd) == rule.TypeID {
				g.ApplyContainsRules(theme, obj, rule.Contains)
				break
			}
		}
	}
	return 0
}

// PlaceDecorPrefab fits and stamps a decor prefab inside room r (sub_521CB0).
func (g *Generator) PlaceDecorPrefab(theme *Theme, r *Room, item *DecorItem, index int32) int32 {
	obj := allocStruct[RoomObj](g.host)
	if obj == nil || !g.fitDecorPrefab(r, obj, index) {
		g.host.Free(unsafe.Pointer(obj))
		return 0
	}
	pos := obj.Min
	g.SelectPrefab(index)
	g.ApplyForEachRules(theme, item.ForEach)
	g.StampPrefabAt(&pos)
	obj.Next = r.Objs
	r.Objs = obj
	return 1
}

func (g *Generator) fitDecorPrefab(r *Room, obj *RoomObj, index int32) bool {
	w, h := float32(g.PrefabWidth(index)), float32(g.PrefabHeight(index))
	dx := r.Width - int32(float64(w)*InvCellSize)
	dy := r.Height - int32(float64(h)*InvCellSize)
	if dx < 0 || dy < 0 {
		return false
	}
	flags := g.PrefabNameEntry(index).Flags
	offset := func(origin float32, n int32) float32 { return float32(float64(origin) + float64(n)*CellSize) }
	x := offset(r.Rect.X1, g.RandInt(0, dx))
	y := offset(r.Rect.Y1, g.RandInt(0, dy))
	if flags&1 != 0 {
		y = r.Rect.Y1
	} else if flags&2 != 0 {
		y = r.Rect.Y2 - h
	}
	if flags&4 != 0 {
		x = r.Rect.X2 - w
	} else if flags&8 != 0 {
		x = r.Rect.X1
	}
	if flags&16 != 0 {
		x, y = offset(r.Rect.X1, dx/2), offset(r.Rect.Y1, dy/2)
	}
	obj.Kind, obj.PrefabInd = 1, index
	obj.Min = types.Pointf{X: x, Y: y}
	obj.Max = types.Pointf{X: x + w, Y: y + h}
	return RoomObjFits(r, obj) != 0 && RoomObjOverlaps(r, obj) == nil
}

// ApplyContainsRules spawns items into owner's inventory from a CONTAINS list (nox_xxx_mapgen_521FE0).
func (g *Generator) ApplyContainsRules(theme *Theme, owner *server.Object, list *Contains) {
	if list == nil {
		return
	}
	roll := g.RandInt(1, 100)
	for ; list != nil; list = list.Next {
		roll -= list.Chance
		if roll > 0 {
			continue
		}
		var obj *server.Object
		for i := int32(0); i < list.Cnt; i++ {
			entry := &list.Entries[i]
			name := cStrFromSlice(entry.Name[:])
			switch entry.Kind {
			case 0:
				obj = g.host.NewObjectByTypeID(name)
			case 3, 4:
				obj = g.makeThemeItem(theme, entry.Kind, name)
			case 5:
				obj = g.MakeSpellbook(theme, name)
			}
			if obj != nil {
				AddToInventory(owner, obj)
			}
		}
		return
	}
}

// MakeSpellbook spawns a SpellBook with either a random theme spell or a named spell (nox_xxx_mapGenMakeSpellbook_5220E0).
func (g *Generator) MakeSpellbook(theme *Theme, name string) *server.Object {
	count := int32(theme.SpellCount)
	if count == 0 {
		return nil
	}
	obj := g.host.NewObjectByTypeID("SpellBook")
	if obj == nil {
		return nil
	}
	var spell byte
	if name == "*" {
		i := g.RandInt(0, count-1)
		spell = byte(theme.Spells[i])
	} else {
		spell = byte(g.SpellIDByName(name))
		if spell == 0 {
			g.host.FreeObject(obj)
			return nil
		}
	}
	g.SetSpellbookSpell(obj, spell)
	return obj
}

// MakeEnchantedItem spawns a weapon/armor from an ItemSet with random modifiers (nox_xxx_mapGenMakeEnchantedItem_5221A0).
func (g *Generator) MakeEnchantedItem(name string, set *ItemSet, count int32) *server.Object {
	if name == "*" {
		n := g.RandInt(0, count-1)
		for ; set != nil && n > 0; n-- {
			set = set.Next
		}
	} else {
		for set != nil && !strings.EqualFold(cStrFromSlice(set.Name[:]), name) {
			set = set.Next
		}
	}
	typeName := name
	if set != nil {
		typeName = cStrFromSlice(set.ObjType[:])
	}
	obj := g.host.NewObjectByTypeID(typeName)
	if obj != nil && set != nil {
		var attrs [5]int32
		for i, n := range set.ListCnt {
			if n == 0 || uint32(g.RandInt(1, 100)) > g.s.ModChances[i] {
				continue
			}
			j := g.RandInt(0, n-1)
			mods := unsafe.Slice((*ModName)(unsafe.Pointer(set.Lists[i])), int(n))
			modName := cStrFromSlice(mods[j].Name[:])
			if !strings.EqualFold(modName, "none") {
				id := g.host.ModifierIDByName(modName)
				attrs[i] = int32(g.host.ModifierDescByID(id))
			}
		}
		if attrs[2] == 0 {
			attrs[3] = 0
		}
		g.host.SetItemModifiers(obj, &attrs)
	}
	return obj
}

func (g *Generator) makeThemeItem(theme *Theme, kind uint32, name string) *server.Object {
	group := &theme.ItemSets[kind-3]
	sets := (*ItemSet)(u32Ptr(group.Head))
	return g.MakeEnchantedItem(name, sets, int32(group.Count))
}

// PopulateRoomDecorSets populates all decor sets attached to r.Decor (nox_xxx_mapgen_522340).
func (g *Generator) PopulateRoomDecorSets(theme *Theme, r *Room) {
	for set := r.Decor.DecorSets; set != nil; set = set.Next {
		g.PopulateDecorSet(theme, r, set)
	}
}

// PopulateDecorSet shuffles and spawns items from a single DecorSet (nox_xxx_mapgen_522370).
func (g *Generator) PopulateDecorSet(theme *Theme, r *Room, set *DecorSet) {
	head, tail := set.Items, set.Items
	if head == nil {
		return
	}
	count := min(set.ItemsCnt, g.RandInt(set.Min, set.Max))
	head.LinkA, head.LinkB = nil, nil
	item := head.Next
	for i := int32(1); i < set.ItemsCnt; i++ {
		pivot := head
		if g.RandInt(1, 100) >= 50 {
			pivot = tail
		}
		if g.RandInt(1, 100) >= 50 {
			item.LinkB, item.LinkA = pivot, pivot.LinkA
		} else {
			item.LinkB, item.LinkA = pivot.LinkB, pivot
		}
		if item.LinkB != nil {
			item.LinkB.LinkA = item
		} else {
			head = item
		}
		if item.LinkA != nil {
			item.LinkA.LinkB = item
		} else {
			tail = item
		}
		item = item.Next
	}
	for ; count > 0; count-- {
		g.PopulateDecorItem(theme, r, head)
		head = head.LinkA
	}
}

// MakeMonsterInRoom spawns a monster/object at a random free point in room r (nox_xxx_mapGenMakeMonsterInRoom_522810).
func (g *Generator) MakeMonsterInRoom(r *Room, name string) *server.Object {
	cx, cy := (r.Rect.X1+r.Rect.X2)*0.5, (r.Rect.Y1+r.Rect.Y2)*0.5
	var pt types.Pointf
	if g.SampleRoom(r, 0.94999999, &pt) == 0 {
		return nil
	}
	g.SelectObjectType(name)
	obj := g.PlaceSelectedObject(&pt)
	if obj != nil && byte(math.Float32frombits(uint32(obj.ObjClass)))&2 != 0 {
		dir := types.Pointf{X: cx - pt.X, Y: cy - pt.Y}
		g.OrientObject(obj, g.host.DirToMapGenDir(g.host.VecToDir(&dir)))
	}
	return obj
}

// PopulateDecorItem executes one DecorItem rule inside room r (nox_xxx_mapgen_5224B0).
func (g *Generator) PopulateDecorItem(theme *Theme, r *Room, item *DecorItem) unsafe.Pointer {
	var count int32
	if item.UseDensity != 0 {
		count = int32(int64(float64(r.Width*r.Height) * float64(item.Density)))
		if count < item.Min {
			count = item.Min
		} else if count > item.Max {
			count = item.Max
		}
	} else {
		count = g.RandInt(item.Min, item.Max)
	}
	name := cStrFromSlice(item.Name[:])
	switch item.Kind {
	case 0:
		for ; count > 0; count-- {
			if obj := g.MakeMonsterInRoom(r, name); obj != nil {
				g.ApplyContainsRules(theme, obj, item.Contains)
			}
		}
	case 1:
		index := g.FindPrefabNameIndex(name)
		if index < 0 || count <= 0 {
			return intPtr(index)
		}
		for ; count > 0; count-- {
			for range 3 {
				if g.PlaceDecorPrefab(theme, r, item, index) != 0 {
					break
				}
			}
		}
	case 2:
		g.ClearPrefabRoomObjs(r)
		return nil
	case 3, 4, 5:
		var pt types.Pointf
		if g.SampleRoom(r, 0.89999998, &pt) == 0 {
			return nil
		}
		var obj *server.Object
		if item.Kind == 5 {
			obj = g.MakeSpellbook(theme, name)
		} else {
			obj = g.makeThemeItem(theme, item.Kind, name)
		}
		if obj != nil {
			return unsafe.Pointer(g.MoveObjectToMapPos(obj, &pt))
		}
	default:
		return u32Ptr(item.Kind)
	}
	return nil
}

// PlaceRoomExitObj places a level exit object along a free wall of room r (nox_xxx_mapgen_522AD0).
func (g *Generator) PlaceRoomExitObj(r *Room, exit *ThemeExit) *server.Object {
	side := int32(exit.Direction)
	if r.LinksCnt[side] != 0 {
		return nil
	}
	var pos types.Pointf
	switch side {
	case 0:
		pos.X = float32(float64(r.Size.X)*0.5 + float64(r.Rect.X1) + 1.0)
		pos.Y = float32(float64(r.Rect.Y1) + 10.0)
	case 1:
		pos.X = float32(float64(r.Size.X)*0.5 + float64(r.Rect.X1) + 1.0)
		pos.Y = float32(float64(r.Rect.Y2) - 10.0)
	case 2:
		pos.X = float32(float64(r.Rect.X2) - 10.0)
		pos.Y = float32(float64(r.Size.Y)*0.5 + float64(r.Rect.Y1) + 1.0)
	case 3:
		pos.X = float32(float64(r.Rect.X1) + 10.0)
		pos.Y = float32(float64(r.Size.Y)*0.5 + float64(r.Rect.Y1) + 1.0)
	}
	g.SelectObjectType(cStrFromSlice(exit.Name[:]))
	obj := g.PlaceSelectedObject(&pos)
	if obj != nil {
		var cell Int2
		RoundFloatToGrid(&pos, &cell)
		var wCells float32
		var hCells float64
		switch exit.Direction {
		case 0:
			wCells, hCells = 3.0, 2.0
			cell.X--
		case 1:
			wCells, hCells = 3.0, 2.0
			cell.X--
			cell.Y -= 2
		case 2:
			cell.X -= 2
			wCells, hCells = 2.0, 3.0
			cell.Y--
		case 3:
			wCells, hCells = 2.0, 3.0
			cell.Y--
		}
		boxPos := types.Pointf{
			X: float32(float64(cell.X) * CellSize),
			Y: float32(float64(cell.Y) * CellSize),
		}
		g.AddRoomObj(r, &boxPos, float32(float64(wCells)*CellSize), float32(hCells*CellSize))
	}
	return obj
}

// PlaceLevelExit places the level exit in the farthest room with an unlinked wall (nox_xxx_mapGenMakeExit_522A40).
func (g *Generator) PlaceLevelExit(theme *Theme) int32 {
	if theme.ExitCount == 0 {
		return 1
	}
	for r := g.FarthestRoom(); r != nil; r = r.DistPrev {
		if r.Kind != 1 {
			continue
		}
		for i := uint32(0); i < theme.ExitCount; i++ {
			if obj := g.PlaceRoomExitObj(r, &theme.Exits[i]); obj != nil {
				g.SetExitMapName(obj, cStrFromSlice(theme.ExitLinkData[:]), true)
				return 1
			}
		}
	}
	return 0
}

// FinishPopulate places the exit, populates every room, places PlayerStart, and applies ambient light
// (nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate).
func (g *Generator) FinishPopulate(theme *Theme) {
	g.ReportProgress(-99)
	if g.PlaceLevelExit(theme) == 0 {
		g.host.BroadcastString("NoExit", []int{848, 849, 850})
	}
	g.LongestDist()
	for r := g.RootRoom(); r != nil; r = r.DistNext {
		g.ReportProgress(-99)
		if r.Decor != nil && (r.Flags&2) == 0 {
			g.PopulateRoomDecorSets(theme, r)
		}
		if theme.Debug != 0 {
			for o := r.Objs; o != nil; o = o.Next {
				name := "CrystalRed"
				if o.Kind != 0 {
					name = "CrystalBlue"
				}
				g.host.SetTileDefByName(name)
				w := int32(int64((float64(o.Max.X) - float64(o.Min.X) + 0.5) * InvCellSize))
				h := int32(int64((float64(o.Max.Y) - float64(o.Min.Y) + 0.5) * InvCellSize))
				g.PaintFloorRect(&o.Min, w, h)
			}
		}
	}
	root := g.RootRoom()
	startPos := types.Pointf{
		X: float32((float64(root.Rect.X2) + float64(root.Rect.X1)) * 0.5),
		Y: float32((float64(root.Rect.Y2) + float64(root.Rect.Y1)) * 0.5),
	}
	g.SelectObjectType("PlayerStart")
	g.PlaceSelectedObject(&startPos)
	g.host.ApplyAmbientLight(&theme.AmbientLight)
	g.FreePrefabNames()
}
