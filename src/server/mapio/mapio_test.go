package mapio

import (
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

func TestBoundsAndDiamond(t *testing.T) {
	corners := MapCorners{
		{X: 500, Y: 100},
		{X: 300, Y: 300},
		{X: 700, Y: 300},
		{X: 500, Y: 500},
	}
	var b Int4
	ComputeMapBounds(&corners, &b)
	if b != (Int4{MinX: 300, MinY: 100, MaxX: 700, MaxY: 500}) {
		t.Fatalf("unexpected bounds: %+v", b)
	}
	if !PointInRect(&Int2{X: 500, Y: 300}, &b) {
		t.Fatal("center should be inside bounds")
	}
	if PointInRect(&Int2{X: 100, Y: 300}, &b) {
		t.Fatal("outside point should not be inside bounds")
	}
	if !PointInDiamond(&Int2{X: 500, Y: 300}, unsafe.Pointer(&corners)) {
		t.Fatal("center should be inside diamond")
	}
	if PointInDiamond(&Int2{X: 30, Y: 30}, unsafe.Pointer(&corners)) {
		t.Fatal("too-small point should be rejected")
	}
}

func TestGroupMapChoices(t *testing.T) {
	choices := []MapChoice{{}, {}, {}}
	copyZeroSlice(choices[0].Name[:], "estate01.map")
	copyZeroSlice(choices[1].Name[:], "caves01.map")
	copyZeroSlice(choices[2].Name[:], "ESTATE02.map")
	GroupMapChoices(choices)
	if choices[0].Group != 1 || choices[1].Group != 2 || choices[2].Group != 1 {
		t.Fatalf("unexpected groups: %d, %d, %d", choices[0].Group, choices[1].Group, choices[2].Group)
	}
}

type stubMapHost struct {
	cf            *cryptfile.CryptFile
	ambient       [3]uint32
	setAmbient    [3]int32
	flags         uint32
	mapInfo       [4096]byte
	tileFreeList  unsafe.Pointer
	cells         [4][4]FloorCell
	verts         [1024]PolygonVertex
	polys         [256]MapPolygon
	nextAngle     uint32
	nextPoly      uint32
	remapHead     *PolygonPointRemap
	draftIDs      [256]uint32
	draftCnt      uint16
	ownedFlag     uint32
	rayCounter    uint32
	defName       [76]byte
	defColors     [3]byte
	defRegion     byte
	pendingTiles  *PendingTileItem
	pendingTileN  uint32
	pendingWalls  *DblLinkedList
	pendingWps    *DblLinkedList
	pendingObjs   *DblLinkedList
	winCnt        uint16
	destrCnt      uint16
	destrSeq      uint32
	secCnt        uint16
	secSeq        uint32
	minX, minY    int32
	maxX, maxY    int32
	magicTile     byte
	saveMinX      uint32
	saveMinY      uint32
	transFloorIdx int32
	introBuf      unsafe.Pointer
	questEntries  [128]QuestMapEntry
	questCount    uint32
	questLast     uint32
	questCycle    uint32
	cycleCounts   [6]uint32
	cycleIndices  [6]uint32
	cycleEntries  [6][25][128]byte
}

func (s *stubMapHost) CryptFile() *cryptfile.CryptFile { return s.cf }
func (s *stubMapHost) XFer() *xfer.Codec               { return nil }
func (s *stubMapHost) Calloc(n, size uintptr) unsafe.Pointer {
	b := make([]byte, n*size)
	return unsafe.Pointer(&b[0])
}
func (s *stubMapHost) Free(p unsafe.Pointer)                               {}
func (s *stubMapHost) CryptOpen(path string, mode, key int) int            { return 0 }
func (s *stubMapHost) CryptFlush() int                                     { return 0 }
func (s *stubMapHost) CryptWriteChecksumAt(off int)                        {}
func (s *stubMapHost) CryptClose()                                         {}
func (s *stubMapHost) CompressNXZ(src, dst string) bool                    { return false }
func (s *stubMapHost) FSRoot() string                                      { return "" }
func (s *stubMapHost) FSOpen(path string) FileHandle                       { return nil }
func (s *stubMapHost) FSOpenText(path string) FileHandle                   { return nil }
func (s *stubMapHost) FSCreate(path string) FileHandle                     { return nil }
func (s *stubMapHost) FSClose(f FileHandle)                                {}
func (s *stubMapHost) FSRead(f FileHandle, dst unsafe.Pointer, n int) int  { return 0 }
func (s *stubMapHost) FSWrite(f FileHandle, src unsafe.Pointer, n int) int { return 0 }
func (s *stubMapHost) FSFileSize(f FileHandle) int                         { return 0 }
func (s *stubMapHost) FSGets(f FileHandle, dst []byte) bool                { return false }
func (s *stubMapHost) FSEOF(f FileHandle) bool                             { return true }
func (s *stubMapHost) HasGameFlag(flag uint32) bool                        { return (s.flags & flag) != 0 }
func (s *stubMapHost) GameFlags() uint32                                   { return s.flags }
func (s *stubMapHost) MapWallFlags() int32                                 { return 0 }
func (s *stubMapHost) MapWallSize() Int2                                   { return Int2{} }
func (s *stubMapHost) SetMapWallSize(sz Int2)                              {}
func (s *stubMapHost) MapName() string                                     { return "" }
func (s *stubMapHost) CurrentMapFilename() string                          { return "" }
func (s *stubMapHost) MapInfoPtr(off uintptr) unsafe.Pointer               { return unsafe.Pointer(&s.mapInfo[off]) }
func (s *stubMapHost) LegacyMapInfoDefaults() (byte, byte)                 { return 0, 0 }
func (s *stubMapHost) MapIntroBufPtr() *unsafe.Pointer                     { return &s.introBuf }
func (s *stubMapHost) SaveMapSections() bool                               { return true }
func (s *stubMapHost) MapSaveSetupWalls()                                  {}
func (s *stubMapHost) MapSaveFinishWalls()                                 {}
func (s *stubMapHost) SaveStaticDrawablesLoop() int                        { return 1 }
func (s *stubMapHost) MapSaveExt() [5]byte                                 { return [5]byte{'.', 'n', 'x', 'z', 0} }
func (s *stubMapHost) GetWallAtGrid(x, y int32) *server.Wall               { return nil }
func (s *stubMapHost) CreateWallAtGrid(x, y int32) *server.Wall            { return nil }
func (s *stubMapHost) WallCombineDir(existing, incoming byte) byte         { return incoming }
func (s *stubMapHost) WallMaxVariation(tile, dir, kind int) byte           { return 1 }
func (s *stubMapHost) WallHPByTile(tile int) byte                          { return 1 }
func (s *stubMapHost) WallTileByName(name string) byte                     { return 1 }
func (s *stubMapHost) WallSprite(tile, dir, vari, flags int) uintptr       { return 0 }
func (s *stubMapHost) WallForeach(fn func(w *server.Wall))                 {}
func (s *stubMapHost) WallSecretBlock(sec *server.SecretWallData)          {}
func (s *stubMapHost) WallSecretFree(p unsafe.Pointer)                     {}
func (s *stubMapHost) WallBreakableListAdd(p unsafe.Pointer)               {}
func (s *stubMapHost) WallWindowCountPtr() *uint16                         { return &s.winCnt }
func (s *stubMapHost) WallDestructCountPtr() *uint16                       { return &s.destrCnt }
func (s *stubMapHost) WallDestructSeqPtr() *uint32                         { return &s.destrSeq }
func (s *stubMapHost) WallSecretCountPtr() *uint16                         { return &s.secCnt }
func (s *stubMapHost) WallSecretSeqPtr() *uint32                           { return &s.secSeq }
func (s *stubMapHost) WallBoundsMinMaxPtrs() (minX, minY, maxX, maxY *int32) {
	return &s.minX, &s.minY, &s.maxX, &s.maxY
}
func (s *stubMapHost) WallMagicTilePtr() *byte                    { return &s.magicTile }
func (s *stubMapHost) WallSaveMinXYPtrs() (minX, minY *uint32)    { return &s.saveMinX, &s.saveMinY }
func (s *stubMapHost) FloorGridCap() int                          { return len(s.cells) }
func (s *stubMapHost) FloorCellAt(x, y int) *FloorCell            { return &s.cells[x][y] }
func (s *stubMapHost) TileFreeListPtr() *unsafe.Pointer           { return &s.tileFreeList }
func (s *stubMapHost) TileDefCount() int                          { return 0 }
func (s *stubMapHost) TileDefName(idx int) string                 { return "" }
func (s *stubMapHost) TransparentFloorIdxPtr() *int32             { return &s.transFloorIdx }
func (s *stubMapHost) TileInitDataSnapshot() [72]byte             { return [72]byte{} }
func (s *stubMapHost) TileInitDataRestore(snap *[72]byte)         {}
func (s *stubMapHost) TileCheckImage(v int)                       {}
func (s *stubMapHost) TileCheckImageVari(v int)                   {}
func (s *stubMapHost) TileSetMode(v int)                          {}
func (s *stubMapHost) TilePaintAt(x, y float32)                   {}
func (s *stubMapHost) TileCheckByte3(v int)                       {}
func (s *stubMapHost) TileCheckByte4(v int)                       {}
func (s *stubMapHost) TilePaintSubtileAt(x, y float32)            {}
func (s *stubMapHost) PendingTilesHeadPtr() **PendingTileItem     { return &s.pendingTiles }
func (s *stubMapHost) PendingTilesCountPtr() *uint32              { return &s.pendingTileN }
func (s *stubMapHost) PendingWallsHeadPtr() **DblLinkedList       { return &s.pendingWalls }
func (s *stubMapHost) PendingWaypointsHeadPtr() **DblLinkedList   { return &s.pendingWps }
func (s *stubMapHost) PendingObjectsHeadPtr() **DblLinkedList     { return &s.pendingObjs }
func (s *stubMapHost) WallMergeCombineEnabled() bool              { return false }
func (s *stubMapHost) AllocPendingWaypointNode() *server.Waypoint { return &server.Waypoint{} }
func (s *stubMapHost) RegisterMergedWaypoint(wp *server.Waypoint) {}
func (s *stubMapHost) PolygonVertices() *[1024]PolygonVertex      { return &s.verts }
func (s *stubMapHost) MapPolygons() *[256]MapPolygon              { return &s.polys }
func (s *stubMapHost) PolygonNextAnglePtr() *uint32               { return &s.nextAngle }
func (s *stubMapHost) PolygonNextIdxPtr() *uint32                 { return &s.nextPoly }
func (s *stubMapHost) PolygonRemapHeadPtr() **PolygonPointRemap   { return &s.remapHead }
func (s *stubMapHost) PolygonDraftIndices() *[256]uint32          { return &s.draftIDs }
func (s *stubMapHost) PolygonDraftCountPtr() *uint16              { return &s.draftCnt }
func (s *stubMapHost) PolygonOwnedFlagPtr() *uint32               { return &s.ownedFlag }
func (s *stubMapHost) PolygonRayCounterPtr() *uint32              { return &s.rayCounter }
func (s *stubMapHost) PolygonSavedDefaults() (unsafe.Pointer, *[3]byte, *byte) {
	return unsafe.Pointer(&s.defName[0]), &s.defColors, &s.defRegion
}
func (s *stubMapHost) SegmentIntersects(a, b *Int4) bool                                      { return false }
func (s *stubMapHost) PointNearSegment(pt *Int2, seg *Int4, dist float32) bool                { return false }
func (s *stubMapHost) SetSecretCount(n int)                                                   {}
func (s *stubMapHost) SetAmbientColor(rgb *[3]int32)                                          { s.setAmbient = *rgb }
func (s *stubMapHost) GetAmbientColor() *[3]uint32                                            { return &s.ambient }
func (s *stubMapHost) SetClientLightColor(rgb *[3]uint32)                                     {}
func (s *stubMapHost) SetClientLightRGB(r, g, b int)                                          {}
func (s *stubMapHost) HostDrawableNetCode() (uint32, bool)                                    { return 0, false }
func (s *stubMapHost) CameraCoords() (cur, prev Int2)                                         { return Int2{}, Int2{} }
func (s *stubMapHost) PlayerByID(id int) *server.Player                                       { return nil }
func (s *stubMapHost) FirstPlayerUnit() *server.Object                                        { return nil }
func (s *stubMapHost) NextPlayerUnit(u *server.Object) *server.Object                         { return nil }
func (s *stubMapHost) CallScriptEvent(cb *server.ScriptCallback, obj *server.Object, arg int) {}
func (s *stubMapHost) QuestSecretFoundAward(obj *server.Object)                               {}
func (s *stubMapHost) NotifyPlayerMsg(obj *server.Object, msg string)                         {}
func (s *stubMapHost) PlayAudio(id int, obj *server.Object)                                   {}
func (s *stubMapHost) InformTextMsg(playerInd int, code int, val uint32)                      {}
func (s *stubMapHost) TOCClear()                                                              {}
func (s *stubMapHost) TOCBuild()                                                              {}
func (s *stubMapHost) TOCCount() uint16                                                       { return 0 }
func (s *stubMapHost) TOCGetIDByType(typeInd int) uint16                                      { return 0 }
func (s *stubMapHost) TOCSetEntry(typeInd int, tocID uint16)                                  {}
func (s *stubMapHost) UnitDefCount() int                                                      { return 0 }
func (s *stubMapHost) UnitNameByTypeInd(typeInd int) string                                   { return "" }
func (s *stubMapHost) ObjectTypeIDByName(name string) int                                     { return 0 }
func (s *stubMapHost) SpriteTypeIDByName(name string) int                                     { return 0 }
func (s *stubMapHost) FirstMapGroup() *server.MapGroup                                        { return nil }
func (s *stubMapHost) NextMapGroup(g *server.MapGroup) *server.MapGroup                       { return nil }
func (s *stubMapHost) AddMapGroup(name string, id uint32, typ byte)                           {}
func (s *stubMapHost) AddMapGroupItem(vals *[2]uint32, id uint32)                             {}
func (s *stubMapHost) AddPendingMapGroup(name string, id uint32, typ byte)                    {}
func (s *stubMapHost) AddPendingMapGroupItem(vals *[2]uint32, id uint32)                      {}
func (s *stubMapHost) FirstWaypoint() *server.Waypoint                                        { return nil }
func (s *stubMapHost) NextWaypoint(wp *server.Waypoint) *server.Waypoint                      { return nil }
func (s *stubMapHost) NewWaypoint(ind int32, x, y float32) *server.Waypoint                   { return nil }
func (s *stubMapHost) DefaultWaypointNameByte() byte                                          { return 0 }
func (s *stubMapHost) MapCyclePathBuf() []byte                                                { return nil }
func (s *stubMapHost) MapCycleCounts() *[6]uint32 { return &s.cycleCounts }
func (s *stubMapHost) MapCycleIndices() *[6]uint32 { return &s.cycleIndices }
func (s *stubMapHost) MapCycleEntryBuf(kind, idx int) []byte {
	return s.cycleEntries[kind][idx][:]
}
func (s *stubMapHost) MapCycleFallbackFlagPtr() *uint32                                       { return nil }
func (s *stubMapHost) TrimMapCycleLine(buf []byte)                                            {}
func (s *stubMapHost) MapCycleKindFromHeader(line string) int                                 { return -1 }
func (s *stubMapHost) MapCycleFlagForKind(kind int) uint32                                    { return 0 }
func (s *stubMapHost) MapCycleKindFromGameFlags(flags uint32) int                             { return 0 }
func (s *stubMapHost) CheckMapFile(name string) bool                                          { return false }
func (s *stubMapHost) MapTypeFlagsFromInfo() uint32                                           { return 0 }
func (s *stubMapHost) MapListEntries() []MapListEntry                                         { return nil }
func (s *stubMapHost) MapListEntryFlags(ptr unsafe.Pointer) uint32                            { return 0 }
func (s *stubMapHost) QuestChoices() *[128]MapChoice                                          { return nil }
func (s *stubMapHost) QuestChoicesCountPtr() *uint32                                          { return &s.questCount }
func (s *stubMapHost) QuestMapEntries() *[128]QuestMapEntry                                   { return &s.questEntries }
func (s *stubMapHost) QuestLastMapIndex() uint32                                              { return s.questLast }
func (s *stubMapHost) QuestMapCycleCounter() uint32                                           { return s.questCycle }
func (s *stubMapHost) QuestMapSuffix() [5]byte                                                { return [5]byte{} }
func (s *stubMapHost) RandomInt(min, max int) int                                             { return min }

func TestAmbientDataRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ambient.bin")
	h := &stubMapHost{ambient: [3]uint32{12, 34, 56}}
	m := New(h)

	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	h.cf = cf
	if res := m.RWAmbientData(); res != 1 {
		t.Fatalf("write ambient = %d", res)
	}
	cf.Close()

	cf, err = cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	h.cf = cf
	if res := m.RWAmbientData(); res != 1 {
		t.Fatalf("read ambient = %d", res)
	}
	if h.setAmbient != ([3]int32{12, 34, 56}) {
		t.Fatalf("ambient mismatch: got %v", h.setAmbient)
	}
}

func TestTileSubtileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tile.bin")
	h := &stubMapHost{}
	m := New(h)

	sub := m.TileAddNewSubtile(5, 7, 2, 3)
	src := Tile{Image: 11, Variation: 13, Field8: 1, Field12: 4, Next: sub}

	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	h.cf = cf
	if res := m.TileReadOne(&src); res != 1 {
		t.Fatalf("write tile = %d", res)
	}
	cf.Close()

	cf, err = cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	h.cf = cf
	var dst Tile
	if res := m.TileReadOne(&dst); res != 1 {
		t.Fatalf("read tile = %d", res)
	}
	if dst.Image != 11 || dst.Variation != 13 || dst.Next == nil || dst.Next.Image != 5 || dst.Next.Variation != 7 {
		t.Fatalf("tile mismatch: %+v next=%+v", dst, dst.Next)
	}
	m.TileFreeChain(&dst)
	if dst.Next != nil {
		t.Fatal("expected Next to be nil after TileFreeChain")
	}
}

func TestFreeAllVerticesGoStringAndQuestMapFile(t *testing.T) {
	h := &stubMapHost{nextAngle: 9}
	h.verts[0].Active = 1
	h.verts[1].Active = 1
	h.verts[1023].Active = 1
	m := New(h)

	m.FreeAllVertices()
	if h.nextAngle != 1 || h.verts[0].Active != 1 || h.verts[1].Active != 0 || h.verts[1023].Active != 0 {
		t.Fatalf("FreeAllVertices mismatch: next=%d v0=%d v1=%d v1023=%d", h.nextAngle, h.verts[0].Active, h.verts[1].Active, h.verts[1023].Active)
	}

	raw := []byte("estate01\x00")
	if got := goStringPtr(nil); got != "" {
		t.Fatalf("goStringPtr(nil) = %q, want empty", got)
	}
	if got := goStringPtr(unsafe.Pointer(&raw[0])); got != "estate01" {
		t.Fatalf("goStringPtr = %q, want estate01", got)
	}

	h.questCount = 2
	h.questLast = 0
	h.questCycle = 10
	h.questEntries[0] = QuestMapEntry{ID: 1, Count: 2, Last: 9}
	copyZeroSlice(h.questEntries[0].Name[:], "mapA")
	h.questEntries[1] = QuestMapEntry{ID: 2, Count: 1, Last: 1}
	copyZeroSlice(h.questEntries[1].Name[:], "mapB")
	if got := m.GetQuestMapFile(); got != unsafe.Pointer(&h.questEntries[1].Name[0]) {
		t.Fatalf("GetQuestMapFile() = %p, want %p", got, &h.questEntries[1].Name[0])
	}
}

func TestGetNextCycleMapNameBounds(t *testing.T) {
	h := &stubMapHost{}
	m := New(h)

	if got := m.GetNextCycleMapName(); got != nil {
		t.Fatalf("expected nil when count is 0, got %p", got)
	}

	h.cycleCounts[0] = 2
	copyZeroSlice(h.cycleEntries[0][0][:], "map0")
	copyZeroSlice(h.cycleEntries[0][1][:], "map1")

	// Normal wrap-around.
	if got := goStringPtr(m.GetNextCycleMapName()); got != "map0" || h.cycleIndices[0] != 1 {
		t.Fatalf("step 0: got %q idx=%d, want map0 idx=1", got, h.cycleIndices[0])
	}
	if got := goStringPtr(m.GetNextCycleMapName()); got != "map1" || h.cycleIndices[0] != 0 {
		t.Fatalf("step 1: got %q idx=%d, want map1 idx=0", got, h.cycleIndices[0])
	}

	// cur == n must reset to 0 instead of reading entry n.
	h.cycleIndices[0] = 2
	if got := goStringPtr(m.GetNextCycleMapName()); got != "map0" || h.cycleIndices[0] != 1 {
		t.Fatalf("cur==n: got %q idx=%d, want map0 idx=1", got, h.cycleIndices[0])
	}

	// Negative signed index (e.g. 0xFFFFFFFF) must reset to 0.
	h.cycleIndices[0] = ^uint32(0)
	if got := goStringPtr(m.GetNextCycleMapName()); got != "map0" || h.cycleIndices[0] != 1 {
		t.Fatalf("cur<0: got %q idx=%d, want map0 idx=1", got, h.cycleIndices[0])
	}
}
