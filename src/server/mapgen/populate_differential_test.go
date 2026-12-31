package mapgen

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialPopulateObjectsOrientDoorsAndMetadata(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// AddToInventory: empty owner, then prepend second item
	owner := new(server.Object)
	it1 := new(server.Object)
	it2 := new(server.Object)
	AddToInventory(owner, it1)
	if owner.InvFirstItem != it1 || it1.InvHolder != owner {
		t.Fatal("AddToInventory first item failed")
	}
	AddToInventory(owner, it2)
	if owner.InvFirstItem != it2 || it2.InvNextItem != it1 || it1.Field125 != it2 {
		t.Fatal("AddToInventory second item failed")
	}

	// SelectObjectType / SelectObjectTypeRaw
	if g.SelectObjectTypeRaw("Torch", false) != 0 {
		t.Fatal("SelectObjectTypeRaw(false) should return 0")
	}
	if g.SelectObjectTypeRaw("NONE", true) != 1 || *g.s.CurrentObjTypeID != 0 {
		t.Fatal("SelectObjectType(NONE) should zero CurrentObjTypeID")
	}
	if g.PlaceSelectedObject(&types.Pointf{}) != nil {
		t.Fatal("PlaceSelectedObject with type 0 should return nil")
	}
	g.SelectObjectType("WoodenDoor")
	if g.PlaceSelectedObject(nil) != nil {
		t.Fatal("PlaceSelectedObject(nil) should return nil")
	}

	// MoveObjectToMapPos: nil obj, nil pos, regular object, door object snapping
	if g.MoveObjectToMapPos(nil, &types.Pointf{}) != nil {
		t.Fatal("MoveObjectToMapPos(nil, ...) should return nil")
	}
	regObj := new(server.Object)
	if g.MoveObjectToMapPos(regObj, nil) != regObj {
		t.Fatal("MoveObjectToMapPos(obj, nil) should return obj unchanged")
	}
	h.doorTypes["WoodenDoor"] = true
	doorObj := g.PlaceSelectedObject(&types.Pointf{X: 12, Y: 18})
	if doorObj == nil || int(doorObj.PosVec.X)%23 != 0 || int(doorObj.PosVec.Y)%23 != 0 {
		t.Fatalf("door object should snap to 23-grid, got %+v", doorObj)
	}

	// OrientObject: nil, monster, plain object, doors (dirs 1,3,5,7 and invalid)
	if g.OrientObject(nil, 1) != 0 {
		t.Fatal("OrientObject(nil) should return 0")
	}
	var monUD server.MonsterUpdateData
	mon := &server.Object{ObjClass: object.Class(2), UpdateData: unsafe.Pointer(&monUD)}
	if g.OrientObject(mon, 3) != 1 || monUD.Direction94 == 0 {
		t.Fatalf("OrientObject monster failed: %+v", monUD)
	}
	plain := &server.Object{ObjClass: object.Class(0)}
	if g.OrientObject(plain, 1) != 0 {
		t.Fatal("OrientObject plain object should return 0")
	}
	var doorUD server.DoorUpdateData
	door := &server.Object{ObjClass: object.Class(0x80), UpdateData: unsafe.Pointer(&doorUD)}
	for _, tc := range []struct {
		dir  int32
		want uint32
	}{{1, 0}, {3, 24}, {5, 8}, {7, 16}} {
		if g.OrientObject(door, tc.dir) != 1 || doorUD.Angle != tc.want || doorUD.TargetAngle != tc.want || doorUD.InitialAngle != tc.want {
			t.Fatalf("OrientObject door dir %d failed: %+v", tc.dir, doorUD)
		}
	}
	if g.OrientObject(door, 2) != 0 {
		t.Fatal("OrientObject door invalid dir should return 0")
	}

	// SetSpellbookSpell
	if g.SetSpellbookSpell(nil, 5) != 0 {
		t.Fatal("SetSpellbookSpell(nil) should return 0")
	}
	sb := new(server.Object)
	var sbSpell byte
	sb.UseData.Ptr = unsafe.Pointer(&sbSpell)
	h.objTypeNames[sb] = "NotABook"
	if g.SetSpellbookSpell(sb, 5) != 0 {
		t.Fatal("SetSpellbookSpell non-reward should return 0")
	}
	h.objTypeNames[sb] = "SpellBook"
	h.spellRewardTypes["SpellBook"] = true
	if g.SetSpellbookSpell(sb, 9) != 1 || sbSpell != 9 {
		t.Fatalf("SetSpellbookSpell failed: %d", sbSpell)
	}

	// SetExitMapName
	if g.SetExitMapName(nil, "next", true) != 0 || g.SetExitMapName(sb, "next", false) != 0 {
		t.Fatal("SetExitMapName nil/false should return 0")
	}
	exitObj := new(server.Object)
	var collideBuf [0x50]byte
	for i := range collideBuf {
		collideBuf[i] = 0xAA
	}
	exitObj.CollideData = unsafe.Pointer(&collideBuf[0])
	h.objTypeNames[exitObj] = "NotExit"
	if g.SetExitMapName(exitObj, "next", true) != 0 {
		t.Fatal("SetExitMapName non-exit should return 0")
	}
	h.objTypeNames[exitObj] = "LevelExit"
	h.exitTypes["LevelExit"] = true
	if g.SetExitMapName(exitObj, "war02a", true) != 1 {
		t.Fatal("SetExitMapName valid failed")
	}
	if cStrFromSlice(collideBuf[:]) != "war02a" || collideBuf[0x4f] != 0 {
		t.Fatal("SetExitMapName did not copy and zero-pad")
	}

	// PlaceDoorHSingle / HDouble / VSingle / VDouble (empty name & valid name)
	d := &Decor{}
	rm := &Room{Decor: d}
	pos := &types.Pointf{X: 0, Y: 0}
	if g.PlaceDoorHSingle(rm, pos, 3) != 0 || g.PlaceDoorHDouble(rm, pos, 4) != 0 ||
		g.PlaceDoorVSingle(rm, pos, 3) != 0 || g.PlaceDoorVDouble(rm, pos, 4) != 0 {
		t.Fatal("empty door names should return 0")
	}
	copyCStr(d.Door[:], "WoodenDoor")
	copyCStr(d.DoubleDoor[:], "WoodenDoor")
	if g.PlaceDoorHSingle(rm, pos, 3) != 1 || g.PlaceDoorHDouble(rm, pos, 4) != 1 ||
		g.PlaceDoorVSingle(rm, pos, 3) != 1 || g.PlaceDoorVDouble(rm, pos, 4) != 1 {
		t.Fatal("PlaceDoor* valid should return 1")
	}
}

func TestDifferentialPopulateItemsContainsDecorSetsAndFinish(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// Setup theme with spells, weapon/armor ItemSets, exits, and prefab catalog
	theme := &Theme{
		GridRadius: 10,
		MapSize:    10 * CellSize,
		SpellCount: 2,
		Spells:     [137]uint32{11, 22},
	}
	h.spellIDs["SPELL_FIREBALL"] = 33
	h.spellRewardTypes["SpellBook"] = true
	h.exitTypes["ExitPortal"] = true
	h.modIDs["Fire"] = 1
	h.modDescs[1] = 0x101
	h.modIDs["Ice"] = 2
	h.modDescs[2] = 0x202
	h.modIDs["Steel"] = 3
	h.modDescs[3] = 0x303
	h.modIDs["Sharp"] = 4
	h.modDescs[4] = 0x404

	// Attach UseData/CollideData/UpdateData automatically when creating objects
	h.newObjFn = func(name string, ind int) *server.Object {
		o := new(server.Object)
		o.TypeInd = uint16(ind)
		h.objTypeNames[o] = name
		switch name {
		case "SpellBook":
			var b byte
			o.UseData.Ptr = unsafe.Pointer(&b)
		case "ExitPortal":
			var buf [0x50]byte
			o.CollideData = unsafe.Pointer(&buf[0])
		case "MonsterImp":
			var ud server.MonsterUpdateData
			o.UpdateData = unsafe.Pointer(&ud)
			// float32(2.0) has bits 0x40000000; |2 sets ObjClass&2==2 while still decoding to float32(2.0)!
			o.ObjClass = object.Class(math.Float32bits(2.0) | 2)
		}
		return o
	}

	// MakeSpellbook edge cases
	emptySpellTheme := &Theme{}
	if g.MakeSpellbook(emptySpellTheme, "*") != nil {
		t.Fatal("MakeSpellbook with 0 spells should return nil")
	}
	h.newObjFail["SpellBook"] = true
	if g.MakeSpellbook(theme, "*") != nil {
		t.Fatal("MakeSpellbook when NewObjectByTypeID fails should return nil")
	}
	delete(h.newObjFail, "SpellBook")
	if g.MakeSpellbook(theme, "*") == nil {
		t.Fatal("MakeSpellbook(*) failed")
	}
	if g.MakeSpellbook(theme, "Fireball") == nil {
		t.Fatal("MakeSpellbook(Fireball) failed")
	}
	if g.MakeSpellbook(theme, "UnknownSpell") != nil {
		t.Fatal("MakeSpellbook(UnknownSpell) should return nil and free obj")
	}

	// Build Weapon and Armor ItemSets
	makeModList := func(names ...string) (*byte, int32) {
		arr := make([]ModName, len(names))
		for i, n := range names {
			copyCStr(arr[i].Name[:], n)
		}
		return (*byte)(unsafe.Pointer(&arr[0])), int32(len(names))
	}
	ws1 := &ItemSet{}
	copyCStr(ws1.Name[:], "Sword1")
	copyCStr(ws1.ObjType[:], "Longsword")
	ws1.Lists[0], ws1.ListCnt[0] = makeModList("Sharp")
	ws1.Lists[1], ws1.ListCnt[1] = makeModList("none") // tests "none" skip
	ws1.Lists[2], ws1.ListCnt[2] = makeModList("none") // leaves attrs[2]==0 -> clears attrs[3]
	ws1.Lists[3], ws1.ListCnt[3] = makeModList("Ice")

	ws2 := &ItemSet{}
	copyCStr(ws2.Name[:], "Sword2")
	copyCStr(ws2.ObjType[:], "GreatSword")
	ws2.Lists[2], ws2.ListCnt[2] = makeModList("Fire")
	ws2.Lists[3], ws2.ListCnt[3] = makeModList("Ice")
	ws1.Next = ws2
	theme.ItemSets[0] = ItemSetGroup{Head: ptrU32(unsafe.Pointer(ws1)), Count: 2}
	theme.ItemSets[1] = ItemSetGroup{Head: ptrU32(unsafe.Pointer(ws2)), Count: 1}

	// Force all ModChances rolls to pass (draw 0 -> RandInt(1,100)==1 <= chance)
	h.randSeq = []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	h.randIdx = 0
	if obj := g.MakeEnchantedItem("Sword1", ws1, 2); obj == nil || h.appliedMods[obj][3] != 0 {
		t.Fatalf("Sword1 should clear secondary when primary is 0, mods=%v", h.appliedMods[obj])
	}
	if obj := g.MakeEnchantedItem("Sword2", ws1, 2); obj == nil || h.appliedMods[obj][2] != 0x101 {
		t.Fatalf("Sword2 should apply primary mod, mods=%v", h.appliedMods[obj])
	}
	// Wildcard "*" advancing to 2nd item (n == 1) and high roll skipping modifiers
	h.randSeq = []int{0x7fff, 0x7fff, 0x7fff, 0x7fff, 0x7fff}
	h.randIdx = 0
	if obj := g.MakeEnchantedItem("*", ws1, 2); obj == nil {
		t.Fatal("MakeEnchantedItem(*) failed")
	}
	// Unmatched name (set == nil)
	if obj := g.MakeEnchantedItem("FallbackItem", ws1, 2); obj == nil {
		t.Fatal("MakeEnchantedItem fallback failed")
	}
	h.randSeq = nil

	// ApplyContainsRules: nil list, skip first alt, match second alt with kinds 0, 3, 4, 5; and roll exceeding all
	owner := new(server.Object)
	g.ApplyContainsRules(theme, owner, nil)
	c2 := &Contains{Chance: 50, Cnt: 4}
	c2.Entries[0] = ContainsEntry{Kind: 0}
	copyCStr(c2.Entries[0].Name[:], "Gold")
	c2.Entries[1] = ContainsEntry{Kind: 3}
	copyCStr(c2.Entries[1].Name[:], "*")
	c2.Entries[2] = ContainsEntry{Kind: 4}
	copyCStr(c2.Entries[2].Name[:], "*")
	c2.Entries[3] = ContainsEntry{Kind: 5}
	copyCStr(c2.Entries[3].Name[:], "*")
	c1 := &Contains{Chance: 10, Cnt: 0, Next: c2}
	h.randSeq = []int{10000} // RandInt(1,100) ≈ 31 -> skips c1 (10), hits c2 (50)
	h.randIdx = 0
	g.ApplyContainsRules(theme, owner, c1)
	h.randSeq = []int{0x7fff} // roll=100 > 10+50 -> falls off end
	h.randIdx = 0
	g.ApplyContainsRules(theme, owner, c1)
	h.randSeq = nil

	// Setup a prefab catalog with 2 prefabs (one small with flags, one too large) for PlaceDecorPrefab & ApplyForEachRules
	var pbuf, pbuf2 PathBuffer
	*g.s.PrefabPathBuf = unsafe.Pointer(&pbuf)
	*g.s.PrefabPathBuf2 = unsafe.Pointer(&pbuf2)
	h.fsFiles[`C:\Nox\maps\prefab.map`] = buildPrefabBinary([]prefabSpec{
		{name: "Small-1-N", ver: 1, w: 2 * CellSize, h: 2 * CellSize, wallSz: Int2{X: 2, Y: 2}},
		{name: "Small-2-SE", ver: 1, w: 2 * CellSize, h: 2 * CellSize, wallSz: Int2{X: 2, Y: 2}},
		{name: "Small-3-W", ver: 1, w: 2 * CellSize, h: 2 * CellSize, wallSz: Int2{X: 2, Y: 2}},
		{name: "Small-4-C", ver: 1, w: 2 * CellSize, h: 2 * CellSize, wallSz: Int2{X: 2, Y: 2}},
		{name: "Huge-5", ver: 1, w: 50 * CellSize, h: 50 * CellSize, wallSz: Int2{X: 50, Y: 50}},
	}, false)
	if err := g.Init(`C:\Nox`); err != nil {
		t.Fatalf("Init: %v", err)
	}
	g.BuildPrefabNames()

	// Stage two prefab objects to test ApplyForEachRules
	chestID := h.ObjectTypeID("Chest")
	otherID := h.ObjectTypeID("Barrel")
	pObj1 := &server.Object{TypeInd: uint16(otherID)}
	pObj2 := &server.Object{TypeInd: uint16(chestID)}
	pObj1.ObjNext = pObj2
	pObj2.ObjPrev = pObj1
	node1 := allocStruct[DblLinkedList](h)
	node1.Value = unsafe.Pointer(pObj1)
	*g.s.PrefabObjList = unsafe.Pointer(node1)
	*g.s.PrefabLoadedID = 0
	*g.s.PrefabCurrentID = 0
	*g.s.PrefabApplied = 0
	feRule := &ForEach{TypeID: uint32(chestID), Contains: c2}
	g.ApplyForEachRules(theme, feRule)

	// PlaceDecorPrefab: OOM, too large (dx<0), and flags N (1), S+E (2|4), W (8), C (16), plus overlap failure
	bigRoom := g.MakeRoomStruct(8, 8)
	SetRoomPos(bigRoom, &types.Pointf{X: 0, Y: 0})
	dItem := &DecorItem{ForEach: feRule}
	h.allocCount = 0
	h.failAllocAt = 1
	if g.PlaceDecorPrefab(theme, bigRoom, dItem, 0) != 0 {
		t.Fatal("PlaceDecorPrefab OOM should return 0")
	}
	h.failAllocAt = 0
	if g.PlaceDecorPrefab(theme, bigRoom, dItem, 4) != 0 { // Huge-5 doesn't fit
		t.Fatal("Huge-5 should not fit in 8x8 room")
	}
	for idx := int32(0); idx < 4; idx++ {
		g.ClearPrefabRoomObjs(bigRoom)
		if g.PlaceDecorPrefab(theme, bigRoom, dItem, idx) != 1 {
			t.Fatalf("PlaceDecorPrefab idx %d failed", idx)
		}
	}

	// PopulateDecorSet: nil items + multi-item shuffle covering all 4 link branches
	g.PopulateDecorSet(theme, bigRoom, &DecorSet{})
	var items [6]DecorItem
	for i := range items {
		items[i].Kind = 99 // default no-op branch
		if i+1 < len(items) {
			items[i].Next = &items[i+1]
		}
	}
	// Specific randSeq to cover all 4 (pivot=head/tail) x (before/after) cases:
	// First RandInt(min,max), then pairs of (pivot, side):
	// (0,0) head before -> LinkB==nil, LinkA!=nil
	// (0,0x7fff) head after -> LinkB!=nil, LinkA!=nil
	// (0x7fff,0x7fff) tail after -> LinkB!=nil, LinkA==nil
	// (0x7fff,0) tail before -> LinkB!=nil, LinkA!=nil
	h.randSeq = []int{0x7fff, 0, 0, 0, 0x7fff, 0x7fff, 0x7fff, 0x7fff, 0, 0, 0}
	h.randIdx = 0
	g.PopulateDecorSet(theme, bigRoom, &DecorSet{Min: 6, Max: 6, Items: &items[0], ItemsCnt: 6})
	h.randSeq = nil

	// PopulateDecorItem: UseDensity (clamped <min, clamped >max, normal), kinds 0,1,2,3,4,5,default
	g.ClearPrefabRoomObjs(bigRoom)
	di0 := &DecorItem{Kind: 0, UseDensity: 1, Density: 0.0, Min: 1, Max: 2, Contains: c2}
	copyCStr(di0.Name[:], "MonsterImp")
	g.PopulateDecorItem(theme, bigRoom, di0) // count < min -> clamped to 1, spawns MonsterImp & orients it!

	di0Max := &DecorItem{Kind: 0, UseDensity: 1, Density: 100.0, Min: 1, Max: 2}
	copyCStr(di0Max.Name[:], "Gold")
	g.PopulateDecorItem(theme, bigRoom, di0Max) // count > max -> clamped to 2

	// Kind 1: missing prefab, count <= 0, valid prefab (succeeding and failing 3x when blocked)
	di1Miss := &DecorItem{Kind: 1, Min: 1, Max: 1}
	copyCStr(di1Miss.Name[:], "NoSuchPrefab")
	g.PopulateDecorItem(theme, bigRoom, di1Miss)

	di1Zero := &DecorItem{Kind: 1, Min: 0, Max: 0}
	copyCStr(di1Zero.Name[:], "Small-1-N")
	g.PopulateDecorItem(theme, bigRoom, di1Zero)

	di1Ok := &DecorItem{Kind: 1, Min: 1, Max: 1}
	copyCStr(di1Ok.Name[:], "Small-1-N")
	g.PopulateDecorItem(theme, bigRoom, di1Ok)

	// Block whole room so PlaceDecorPrefab fails all 3 attempts, SampleRoom fails for MakeMonsterInRoom & kinds 3/4/5
	blockedRoom := g.MakeRoomStruct(4, 4)
	SetRoomPos(blockedRoom, &types.Pointf{X: 0, Y: 0})
	g.AddRoomObj(blockedRoom, &types.Pointf{X: -100, Y: -100}, 500, 500)
	g.PopulateDecorItem(theme, blockedRoom, di1Ok)
	if g.MakeMonsterInRoom(blockedRoom, "MonsterImp") != nil {
		t.Fatal("MakeMonsterInRoom on blocked room should return nil")
	}
	di3 := &DecorItem{Kind: 3, Min: 1, Max: 1}
	copyCStr(di3.Name[:], "*")
	g.PopulateDecorItem(theme, blockedRoom, di3)

	// Kind 2 (ClearPrefabRoomObjs), Kind 3 (weapon), Kind 4 (armor), Kind 5 (spellbook) on open room
	g.PopulateDecorItem(theme, bigRoom, &DecorItem{Kind: 2})
	g.PopulateDecorItem(theme, bigRoom, di3)
	di4 := &DecorItem{Kind: 4, Min: 1, Max: 1}
	copyCStr(di4.Name[:], "*")
	g.PopulateDecorItem(theme, bigRoom, di4)
	di5 := &DecorItem{Kind: 5, Min: 1, Max: 1}
	copyCStr(di5.Name[:], "*")
	g.PopulateDecorItem(theme, bigRoom, di5)

	// PlaceRoomExitObj all 4 directions + linked side skip
	exitRoom := g.MakeRoomStruct(6, 6)
	SetRoomPos(exitRoom, &types.Pointf{X: 0, Y: 0})
	for dir := uint32(0); dir < 4; dir++ {
		var ex ThemeExit
		copyCStr(ex.Name[:], "ExitPortal")
		ex.Direction = dir
		if g.PlaceRoomExitObj(exitRoom, &ex) == nil {
			t.Fatalf("PlaceRoomExitObj dir %d failed", dir)
		}
	}
	LinkRoom(exitRoom, bigRoom, 0)
	var ex0 ThemeExit
	copyCStr(ex0.Name[:], "ExitPortal")
	ex0.Direction = 0
	if g.PlaceRoomExitObj(exitRoom, &ex0) != nil {
		t.Fatal("PlaceRoomExitObj on linked side should return nil")
	}

	// PlaceLevelExit: ExitCount==0 -> 1, farthest is hall (skipped) -> prev room succeeds, all linked -> 0
	if g.PlaceLevelExit(&Theme{ExitCount: 0}) != 1 {
		t.Fatal("PlaceLevelExit(0) should return 1")
	}
	hallFar := g.MakeHallWithLength(2, 2, 4)
	roomMid := g.MakeRoomStruct(6, 6)
	SetRoomPos(roomMid, &types.Pointf{X: 0, Y: 0})
	roomMid.DistNext = hallFar
	hallFar.DistPrev = roomMid
	*g.s.FarthestRoom = ptrU32(unsafe.Pointer(hallFar))
	*g.s.RootRoom = ptrU32(unsafe.Pointer(roomMid))
	theme.ExitCount = 1
	theme.Exits[0] = ex0
	copyCStr(theme.ExitLinkData[:], "nextmap")
	if g.PlaceLevelExit(theme) != 1 {
		t.Fatal("PlaceLevelExit should skip hall and place in roomMid")
	}
	// Link side 0 of roomMid so PlaceLevelExit fails -> FinishPopulate broadcasts "NoExit"
	LinkRoom(roomMid, bigRoom, 0)
	if g.PlaceLevelExit(theme) != 0 {
		t.Fatal("PlaceLevelExit should return 0 when no room has free side")
	}

	// FinishPopulate with Debug=1, both Kind==0 and Kind!=0 RoomObjs, Decor!=nil and Flags&2==0
	decorWithSet := &Decor{DecorSets: &DecorSet{Min: 1, Max: 1, Items: &items[0], ItemsCnt: 1}}
	roomMid.Decor = decorWithSet
	oKind1 := g.AddRoomObj(roomMid, &types.Pointf{X: 0, Y: 0}, CellSize, CellSize)
	oKind1.Kind = 1
	theme.Debug = 1
	g.FinishPopulate(theme)
	if len(h.broadcasts) == 0 || h.broadcasts[0] != "NoExit" {
		t.Fatalf("expected NoExit broadcast, got %v", h.broadcasts)
	}

	g.FreeRoom(bigRoom)
	g.FreeRoom(blockedRoom)
	g.FreeRoom(exitRoom)
	g.FreeRoom(hallFar)
	g.FreeRoom(roomMid)
}
