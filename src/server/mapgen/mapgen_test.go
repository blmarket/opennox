package mapgen

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// mockHost is a pure-Go test double requiring zero cgo or legacy globals.
type mockHost struct {
	objects    *server.Object
	randSeq    []int
	randIdx    int
	seed       uint32
	ticks      uint64
	mapInfo    server.MapInfo
	flags      uint32
	switched   int
	resetCnt   int
	freedTmp   int
	savedPath  string
	progress   [][3]byte
	dataRoot   string
	keptAllocs [][]byte
}

func (m *mockHost) Calloc(n, size uintptr) unsafe.Pointer {
	total := int(n * size)
	if total == 0 {
		total = 1
	}
	b := make([]byte, total)
	m.keptAllocs = append(m.keptAllocs, b)
	return unsafe.Pointer(&b[0])
}
func (m *mockHost) Free(unsafe.Pointer) {}

func (m *mockHost) Ticks() uint64 { return m.ticks }
func (m *mockHost) Rand() int {
	if len(m.randSeq) == 0 {
		return 0
	}
	v := m.randSeq[m.randIdx%len(m.randSeq)]
	m.randIdx++
	return v
}
func (m *mockHost) Srand(seed uint32)      { m.seed = seed }
func (m *mockHost) DataRoot() string       { return m.dataRoot }
func (m *mockHost) SetGameFlag(f uint32)   { m.flags |= f }
func (m *mockHost) UnsetGameFlag(f uint32) { m.flags &^= f }
func (m *mockHost) HasGameFlag(f uint32) bool {
	return m.flags&f != 0
}

func (m *mockHost) SwitchLevel(bool)                 { m.switched++ }
func (m *mockHost) ResetMap()                        { m.resetCnt++ }
func (m *mockHost) FreeMapTemp()                     { m.freedTmp++ }
func (m *mockHost) SaveMap(p string, _ bool) bool    { m.savedPath = p; return true }
func (m *mockHost) LoadDebugTheme(string)            {}
func (m *mockHost) MapInfo() *server.MapInfo         { return &m.mapInfo }
func (m *mockHost) MapInfoVersion() (uint16, uint32) { return 3, 42 }
func (m *mockHost) ApplyAmbientLight(*[3]uint32)     {}

func (m *mockHost) BinfileOpen(string, int) FileHandle                                  { return nil }
func (m *mockHost) BinfileClose(FileHandle) int                                         { return 1 }
func (m *mockHost) BinfileCryptSet(FileHandle, int) int                                 { return 1 }
func (m *mockHost) BinfileRead(unsafe.Pointer, int, int, FileHandle) int                { return 0 }
func (m *mockHost) BinfileLastErr(FileHandle) int                                       { return 0 }
func (m *mockHost) ReadWord(FileHandle, *byte, func(FileHandle), bool) int              { return 0 }
func (m *mockHost) CryptOpen(string, int, int) int                                      { return 0 }
func (m *mockHost) CryptClose()                                                         {}
func (m *mockHost) CryptSetType(int)                                                    {}
func (m *mockHost) CryptRead(unsafe.Pointer, int)                                       {}
func (m *mockHost) CryptFileHandle() FileHandle                                         { return nil }
func (m *mockHost) FSOpen(string) FileHandle                                            { return nil }
func (m *mockHost) FSOpenRW(string) FileHandle                                          { return nil }
func (m *mockHost) FSClose(FileHandle)                                                  {}
func (m *mockHost) FSRead(FileHandle, unsafe.Pointer, int) int                          { return 0 }
func (m *mockHost) FSWrite(FileHandle, unsafe.Pointer, int) int                         { return 0 }
func (m *mockHost) FSSeekSet(FileHandle, int64) int                                     { return 0 }
func (m *mockHost) FSSeekCur(FileHandle, int64) int                                     { return 0 }
func (m *mockHost) FSTell(FileHandle) int64                                             { return 0 }
func (m *mockHost) FSAccess(string, int) int                                            { return -1 }
func (m *mockHost) FSRemove(string) bool                                                { return true }
func (m *mockHost) FSMove(string, string) bool                                          { return true }
func (m *mockHost) FSCopy(string, string) bool                                          { return true }
func (m *mockHost) FSMkdir(string) bool                                                 { return true }
func (m *mockHost) EnsureMapPathBuffers()                                               {}
func (m *mockHost) SortMapCorners(*MapCorners)                                          {}
func (m *mockHost) ComputeMapBounds(*MapCorners, *Int4)                                 {}
func (m *mockHost) MapSetWallSize(*Int2)                                                {}
func (m *mockHost) MapGetWallSize() *Int2                                               { return &Int2{} }
func (m *mockHost) MapReadSection(*MapCorners, string, *uint32) int                     { return 0 }
func (m *mockHost) CallObjectXFer(*server.Object, *Int4) int                            { return 0 }
func (m *mockHost) PlaceLoadedObject(*server.Object, int, *Int4)                        {}
func (m *mockHost) InterestingXFer(*Int4, uint32) uint32                                { return 0 }
func (m *mockHost) TileInitMerge(int32, int32) int                                      { return 1 }
func (m *mockHost) WallInitMerge(int32, int32) int                                      { return 1 }
func (m *mockHost) PolygonInitMerge(int32, int32) int                                   { return 1 }
func (m *mockHost) WaypointInitMerge(uint32, uint32) int                                { return 1 }
func (m *mockHost) ObjectInitMerge(int32, int32) int                                    { return 1 }
func (m *mockHost) MergePrefabScript(uint32, int32, int32)                              {}
func (m *mockHost) RewriteScriptName(s string, _ uint32, _, _ int32) string             { return s }
func (m *mockHost) ScriptReadWriteIii(FileHandle, FileHandle)                           {}
func (m *mockHost) ScriptReadWriteYyy(FileHandle, FileHandle, int)                      {}
func (m *mockHost) ScriptMergeFiles(string, string, string)                             {}
func (m *mockHost) FirstObject() *server.Object                                         { return nil }
func (m *mockHost) NextObject(*server.Object) *server.Object                            { return nil }
func (m *mockHost) FirstObjectUninited() *server.Object                                 { return nil }
func (m *mockHost) NextObjectUninited(*server.Object) *server.Object                    { return nil }
func (m *mockHost) NewObjectByTypeID(string) *server.Object                             { return nil }
func (m *mockHost) NewObjectWithTypeInd(int) *server.Object                             { return nil }
func (m *mockHost) CreateObjectAt(*server.Object, *server.Object, float32, float32)     {}
func (m *mockHost) FreeObject(*server.Object)                                           {}
func (m *mockHost) ClearPendingObjects()                                                {}
func (m *mockHost) ObjectTypeID(string) int                                             { return 0 }
func (m *mockHost) ObjectTypeName(*server.Object) string                                { return "" }
func (m *mockHost) IsDoorXFer(string) bool                                              { return false }
func (m *mockHost) IsSpellRewardXFer(string) bool                                       { return false }
func (m *mockHost) IsExitXFer(string) bool                                              { return false }
func (m *mockHost) SpellIDByName(string) int                                            { return 0 }
func (m *mockHost) ModifierIDByName(string) int                                         { return 0 }
func (m *mockHost) ModifierDescByID(int) uintptr                                        { return 0 }
func (m *mockHost) SetItemModifiers(*server.Object, *[5]int32)                          {}
func (m *mockHost) Direction4ToAngle(d int32) int32                                     { return d }
func (m *mockHost) MapGenDirToDir4(d int32) int32                                       { return d }
func (m *mockHost) VecToDir(*types.Pointf) int32                                        { return 0 }
func (m *mockHost) DirToMapGenDir(d int32) int32                                        { return d }
func (m *mockHost) FixCoordsInverse(in, out *types.Pointf)                              { *out = *in }
func (m *mockHost) GetWallAtGrid(image.Point) *server.Wall                              { return nil }
func (m *mockHost) CreateWallAtGrid(image.Point) *server.Wall                           { return nil }
func (m *mockHost) DeleteWallAtGrid(image.Point)                                        {}
func (m *mockHost) FreeWallData(unsafe.Pointer)                                         {}
func (m *mockHost) WallCombineDir(d, _ byte) byte                                       { return d }
func (m *mockHost) WallMaxVariation(int, int, int) byte                                 { return 1 }
func (m *mockHost) WallVariationsCount(int) byte                                        { return 1 }
func (m *mockHost) SetWallTypeByName(string) int                                        { return 1 }
func (m *mockHost) SetTileDefByName(string) int                                         { return 1 }
func (m *mockHost) SetEdgeTypeByName(string) int                                        { return 1 }
func (m *mockHost) TilePaintAt(*types.Pointf) int                                       { return 1 }
func (m *mockHost) TileBlendNeighbor(int32, int32, int32, int32, *TilePlacement, int32) {}
func (m *mockHost) TileGridRows() **TileCell                                            { return nil }
func (m *mockHost) WaypointNew(float32, float32) *server.Waypoint                       { return nil }
func (m *mockHost) WaypointAt(float32, float32) *server.Waypoint                        { return nil }
func (m *mockHost) WaypointLink(*server.Waypoint, *server.Waypoint, byte) int           { return 1 }
func (m *mockHost) WaypointFirst() *server.Waypoint                                     { return nil }
func (m *mockHost) WaypointNext(*server.Waypoint) *server.Waypoint                      { return nil }
func (m *mockHost) WaypointClearFlags()                                                 {}
func (m *mockHost) WaypointRebuild()                                                    {}
func (m *mockHost) PlayerCount() int                                                    { return 1 }
func (m *mockHost) PlayerClasses() []byte                                               { return []byte{0} }
func (m *mockHost) PollInput()                                                          {}
func (m *mockHost) ReportProgress(pkt [3]byte)                                          { m.progress = append(m.progress, pkt) }
func (m *mockHost) BroadcastString(string, []int)                                       {}

func (m *mockHost) SwapServerObjects(next *server.Object) *server.Object {
	old := m.objects
	m.objects = next
	return old
}

func TestFillMapInfoTyped(t *testing.T) {
	h := &mockHost{}
	g := New(h)
	var info server.MapInfo
	g.FillMapInfo(&info)

	if got := alloc.GoStringS(info.Summary[:]); got != "Generated Map" {
		t.Fatalf("Summary = %q, want Generated Map", got)
	}
	if info.Version != 3 || info.Field592 != 42 || info.Flags != 3 {
		t.Fatalf("unexpected header fields: ver=%d f592=%d flags=%d", info.Version, info.Field592, info.Flags)
	}
}

func TestStandaloneThemeNameAndProgress(t *testing.T) {
	h := &mockHost{ticks: 1000}
	g := New(h)
	g.SetTheme("cave")
	if got := g.Theme(); got != "cave" {
		t.Fatalf("Theme() = %q, want cave", got)
	}
	g.ReportProgress(-100)
	if len(h.progress) != 1 || h.progress[0][0] != 0x9C {
		t.Fatalf("unexpected progress events: %v", h.progress)
	}
	// Suppressed within throttle interval
	h.ticks = 1100
	g.ReportProgress(-100)
	if len(h.progress) != 1 {
		t.Fatalf("expected throttled progress, got %d events", len(h.progress))
	}
}

func TestStandaloneCoordsAndGrid(t *testing.T) {
	var out types.Pointf
	if FixCoords(&types.Pointf{X: 0, Y: 0}, &out) != 1 {
		t.Fatalf("FixCoords(0,0) failed")
	}
	if out.X != 2957 || out.Y != 2956 {
		t.Fatalf("FixCoords(0,0) = (%v, %v), want (2957, 2956)", out.X, out.Y)
	}
	// Clamping near bounds
	FixCoords(&types.Pointf{X: -10000, Y: -10000}, &out)
	if out.X != 82.5 {
		t.Fatalf("clamped X = %v, want 82.5", out.X)
	}

	var cell Int2
	RoundFloatToGrid(&types.Pointf{X: 2 * CellSize, Y: -3 * CellSize}, &cell)
	if cell.X != 2 || cell.Y != -3 {
		t.Fatalf("RoundFloatToGrid = (%d, %d), want (2, -3)", cell.X, cell.Y)
	}
}

func TestStandaloneRoomDistancesAndRanking(t *testing.T) {
	h := &mockHost{}
	g := New(h)
	r1 := g.MakeRoomStruct(5, 5)
	r2 := g.MakeRoomStruct(5, 5)
	r3 := g.MakeRoomStruct(5, 5)
	// Manually link without 32-bit ptr truncation if running on 64-bit:
	// test pure Room graph methods directly.
	g.LinkRoomsBoth(r1, r2, 2)
	g.LinkRoomsBoth(r2, r3, 2)
	g.ComputeRoomDistances(r1, nil, 0)
	if r1.Dist != 0 || !(r2.Dist > 0) || !(r3.Dist > r2.Dist) {
		t.Fatalf("unexpected room distances: r1=%v r2=%v r3=%v", r1.Dist, r2.Dist, r3.Dist)
	}
}

func TestStandaloneCatoiCatof(t *testing.T) {
	if catoi("  -42abc") != -42 || catoi("+17") != 17 || catoi("nope") != 0 {
		t.Fatalf("unexpected catoi results")
	}
	if catof("  3.5xyz") != 3.5 || catof("-1e2") != -100 || catof("abc") != 0 {
		t.Fatalf("unexpected catof results")
	}
}

func TestPrefabNameEntry(t *testing.T) {
	h := &mockHost{}
	g := New(h)
	ents, freeEnts := alloc.Make([]PrefabName{}, 4)
	defer freeEnts()
	ents[1].Flags = 0x11
	ents[2].Flags = 0x22
	ents[3].Flags = 0x33
	// Base points to ents[1] so idx=-1 safely addresses ents[0] within the same C allocation.
	*g.s.PrefabNamesPtr = uint32(uintptr(unsafe.Pointer(&ents[1])))
	*g.s.PrefabNamesCount = 3

	if got := g.PrefabNameEntry(0); got != &ents[1] || got.Flags != 0x11 {
		t.Fatalf("PrefabNameEntry(0) = %p (flags=%#x), want %p", got, got.Flags, &ents[1])
	}
	if got := g.PrefabNameEntry(2); got != &ents[3] || got.Flags != 0x33 {
		t.Fatalf("PrefabNameEntry(2) = %p (flags=%#x), want %p", got, got.Flags, &ents[3])
	}
	if got := g.PrefabNameEntry(-1); got != &ents[0] {
		t.Fatalf("PrefabNameEntry(-1) = %p, want %p", got, &ents[0])
	}
}

func TestWidePlatformRandomValues(t *testing.T) {
	// The first two platform draws for seed 1 on 386, followed by boundary cases.
	h := &mockHost{randSeq: []int{134020434, 1597969999, 0x40008000, 0x7fffffff}}
	g := New(h)
	var room Room
	room.Rect.X2, room.Rect.Y2 = 100, 100
	var pt types.Pointf
	if g.SampleRoom(&room, 1, &pt) == 0 || pt.X < 0 || pt.X > 100 || pt.Y < 0 || pt.Y > 100 {
		t.Errorf("sample outside 100x100 room: %v", pt)
	}
	if got := g.RandInt(1, 100); got != 1 {
		t.Errorf("15-bit zero draw returned %d, want 1", got)
	}
	if got := g.RandFloat(-1, 1); got < 0.9999 || got > 1 {
		t.Errorf("maximum draw returned %v, want near 1", got)
	}
}

func TestMissingThemeRestoresServer(t *testing.T) {
	obj := new(server.Object)
	h := &mockHost{objects: obj, flags: 1}
	g := New(h)
	g.SetTheme("missing")
	// mockHost.BinfileOpen always fails.
	if g.Run() == nil {
		t.Fatal("expected missing theme to fail")
	}
	if h.switched != 2 {
		t.Errorf("expected level setup and cleanup, got %d switches", h.switched)
	}
	if h.objects != obj || *g.s.SavedObjects != 0 || h.flags != 1 {
		t.Fatalf("restored=%t saved=%x flags=%x", h.objects == obj, *g.s.SavedObjects, h.flags)
	}
	if g.StartAlt() != 0 || h.flags != 1 || h.objects != obj {
		t.Fatal("alternate generation failed to restore server state")
	}
}
