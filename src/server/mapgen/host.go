package mapgen

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// FileHandle represents an opaque legacy FILE* handle (used by legacy binfile/fs callers).
type FileHandle = unsafe.Pointer

// Host provides all engine capabilities required by the procedural map generator.
// Implementations must not require cgo in the mapgen package itself.
type Host interface {
	// Memory allocation (compatible with legacy C.calloc / C.free pointers).
	Calloc(n, size uintptr) unsafe.Pointer
	Free(p unsafe.Pointer)

	// Platform, RNG, FS, and game flags.
	Ticks() uint64
	Rand() int
	Srand(seed uint32)
	DataRoot() string
	SetGameFlag(flag uint32)
	UnsetGameFlag(flag uint32)
	HasGameFlag(flag uint32) bool

	// Map / level lifecycle and serialization.
	SwitchLevel(keepObjects bool)
	ResetMap()
	FreeMapTemp()
	SaveMap(path string, compress bool) bool
	LoadDebugTheme(key string)
	MapInfo() *server.MapInfo
	MapInfoVersion() (uint16, uint32)
	ApplyAmbientLight(rgb *[3]uint32)

	// Binary & encrypted file I/O (used by theme reader and prefab catalog).
	BinfileOpen(path string, mode int) FileHandle
	BinfileClose(f FileHandle) int
	BinfileCryptSet(f FileHandle, key int) int
	BinfileRead(buf unsafe.Pointer, size, count int, f FileHandle) int
	BinfileLastErr(f FileHandle) int
	ReadWord(f FileHandle, dst *byte, skipComment func(FileHandle), countLines bool) int

	CryptOpen(path string, mode, key int) int
	CryptClose()
	CryptSetType(v int)
	CryptRead(dst unsafe.Pointer, n int)
	CryptFileHandle() FileHandle
	FSOpen(path string) FileHandle
	FSOpenRW(path string) FileHandle
	FSClose(f FileHandle)
	FSRead(f FileHandle, dst unsafe.Pointer, n int) int
	FSWrite(f FileHandle, src unsafe.Pointer, n int) int
	FSSeekSet(f FileHandle, off int64) int
	FSSeekCur(f FileHandle, off int64) int
	FSTell(f FileHandle) int64
	FSAccess(path string, mode int) int
	FSRemove(path string) bool
	FSMove(src, dst string) bool
	FSCopy(src, dst string) bool
	FSMkdir(path string) bool
	EnsureMapPathBuffers()

	// Prefab map section & merge hooks.
	SortMapCorners(corners *MapCorners)
	ComputeMapBounds(corners *MapCorners, out *Int4)
	MapSetWallSize(sz *Int2)
	MapGetWallSize() *Int2
	MapReadSection(corners *MapCorners, name string, errOut *uint32) int
	CallObjectXFer(obj *server.Object, bounds *Int4) int
	PlaceLoadedObject(obj *server.Object, flags int, bounds *Int4)
	InterestingXFer(bounds *Int4, nextExtent uint32) uint32
	TileInitMerge(dx, dy int32) int
	WallInitMerge(dx, dy int32) int
	PolygonInitMerge(dx, dy int32) int
	WaypointInitMerge(dx, dy uint32) int
	ObjectInitMerge(dx, dy int32) int
	MergePrefabScript(instanceID uint32, dx, dy int32)
	RewriteScriptName(name string, instanceID uint32, dx, dy int32) string
	ScriptReadWriteIii(src, dst FileHandle)
	ScriptReadWriteYyy(src, dst FileHandle, mode int)
	ScriptMergeFiles(fileA, fileB, outFile string)

	// Objects, modifiers, spells, and XFer type queries.
	SwapServerObjects(next *server.Object) *server.Object
	FirstObject() *server.Object
	NextObject(obj *server.Object) *server.Object
	FirstObjectUninited() *server.Object
	NextObjectUninited(obj *server.Object) *server.Object
	NewObjectByTypeID(name string) *server.Object
	NewObjectWithTypeInd(ind int) *server.Object
	CreateObjectAt(obj *server.Object, parent *server.Object, x, y float32)
	FreeObject(obj *server.Object)
	ClearPendingObjects()
	ObjectTypeID(name string) int
	ObjectTypeName(obj *server.Object) string
	IsDoorXFer(typeName string) bool
	IsSpellRewardXFer(typeName string) bool
	IsExitXFer(typeName string) bool
	SpellIDByName(name string) int
	ModifierIDByName(name string) int
	ModifierDescByID(id int) uintptr
	SetItemModifiers(obj *server.Object, attrs *[5]int32)
	Direction4ToAngle(dir int32) int32
	MapGenDirToDir4(dir int32) int32
	VecToDir(dir *types.Pointf) int32
	DirToMapGenDir(dir int32) int32
	FixCoordsInverse(in *types.Pointf, out *types.Pointf)

	// Walls & tiles.
	GetWallAtGrid(pt image.Point) *server.Wall
	CreateWallAtGrid(pt image.Point) *server.Wall
	DeleteWallAtGrid(pt image.Point)
	FreeWallData(data unsafe.Pointer)
	WallCombineDir(dir, existing byte) byte
	WallMaxVariation(tile, dir, kind int) byte
	WallVariationsCount(tile int) byte
	SetWallTypeByName(name string) int
	SetTileDefByName(name string) int
	SetEdgeTypeByName(name string) int
	TilePaintAt(pos *types.Pointf) int
	TileBlendNeighbor(x, y, side, tileID int32, placement *TilePlacement, dir int32)
	TileGridRows() **TileCell

	// Waypoints.
	WaypointNew(x, y float32) *server.Waypoint
	WaypointAt(x, y float32) *server.Waypoint
	WaypointLink(a, b *server.Waypoint, flags byte) int
	WaypointFirst() *server.Waypoint
	WaypointNext(wp *server.Waypoint) *server.Waypoint
	WaypointClearFlags()
	WaypointRebuild()

	// Players & progress/messaging.
	PlayerCount() int
	PlayerClasses() []byte
	PollInput()
	ReportProgress(pkt [3]byte)
	BroadcastString(key string, lines []int)
}

// LegacyState binds Generator fields to legacy C globals / memmap memory so existing
// C-ABI callers and tests observe identical memory addresses. Any nil pointer falls back
// to self-owned Go state inside Generator.
type LegacyState struct {
	Theme              *Theme
	RandMapName        *[256]byte
	SavedObjects       *uint32
	StartRoomList      *uint32 // dword_5d4594_1550912
	RootRoom           *uint32 // dword_5d4594_1550916
	TempItemTemplate   *uint32 // dword_5d4594_2487524
	GridRowsPtr        *uint32 // dword_5d4594_2487532
	GridHalfSize       *uint32 // dword_5d4594_2487536
	GridSize           *uint32 // dword_5d4594_2487540
	ScratchBuffer      *uint32 // dword_5d4594_2487556
	TopRoom            *uint32 // dword_5d4594_2487560
	ProgressNow        *uint32 // dword_5d4594_2487564
	ProgressLast       *uint32 // dword_5d4594_2487568
	ProgressSeq        *uint32 // memmap 0x5D4594+2487572
	FarthestRoom       *uint32 // dword_5d4594_2487576
	LongestDistBits    *uint32 // dword_5d4594_2487580
	DistSortedHead     *uint32 // dword_5d4594_2487584
	PrefabOrder        *[5]uint32
	PrefabCursor       *uint32
	PrefabPoints       *[10]float32
	PrefabPtSync       [4]*uint32 // dword_5d4594_2487620..2487632
	PrefabSlotCount    *uint32    // dword_5d4594_2487652
	ExitMarkerIDs      [4]*uint32 // dword_5d4594_2487656 + memmap 2487660..2487668
	PrefabNamesPtr     *uint32    // dword_5d4594_2487672
	PrefabNamesCount   *uint32    // dword_5d4594_2487676
	LastWaypoint       *uint32    // dword_5d4594_2487244
	WallFixCount       *uint32    // dword_5d4594_2487248
	WallFixOverflow    *uint32    // memmap 0x973F18+22200
	WallFixStack       *[500]WallFixEntry
	ThemeLineNum       *uint32         // memmap 0x5D4594+2487520
	ThemeWordBuf       *[256]byte      // memmap 0x5D4594+2487264
	PrefabTablePtr     *uint32         // dword_5d4594_1599576
	PrefabTableCount   *uint32         // dword_5d4594_1599596
	PrefabFileHandle   *FileHandle     // nox_file_8
	PrefabPathBuf      *unsafe.Pointer // dword_5d4594_1599588
	PrefabPathBuf2     *unsafe.Pointer // dword_5d4594_1599592
	PrefabLoadedID     *uint32         // dword_5d4594_1599480
	PrefabApplied      *uint32         // dword_5d4594_1599476
	PrefabObjList      *unsafe.Pointer // dword_5d4594_1599540
	PrefabHasScript    *uint32         // dword_5d4594_1599644
	PrefabScriptIdx    *uint32         // dword_5d4594_3835312
	PrefabCurrentID    *uint32         // dword_5d4594_3835396
	PrefabCorners      *MapCorners     // memmap 0x5D4594+1599500
	PrefabOriginX      *int32          // memmap 0x5D4594+1599508
	PrefabOriginY      *int32          // memmap 0x5D4594+1599512
	PrefabWallW        *uint32         // memmap 0x5D4594+1599484
	PrefabWallH        *uint32         // memmap 0x5D4594+1599488
	PrefabWallWf       *float32        // memmap 0x5D4594+1599492
	PrefabWallHf       *float32        // memmap 0x5D4594+1599496
	PrefabMergedFlag   *uint32         // memmap 0x5D4594+1599580
	PrefabField1599572 *int32          // memmap 0x5D4594+1599572
	ScriptMergeCount   *uint32         // memmap 0x973F18+35880
	ScriptSrcPath      *[2048]byte     // memmap 0x973F18+30760
	ScriptTmpPathA     *[2048]byte     // memmap 0x973F18+36008
	ScriptTmpPathB     *[2048]byte     // memmap 0x973F18+38056
	DataDirPath        *[2048]byte     // memmap 0x973F18+42152
	InitTicks          *uint64         // memmap 0x5D4594+1549772
	TileImage          *uint32         // memmap 0x973F18+35912
	TileSubImage       *uint32         // memmap 0x973F18+35916
	WallTile           *uint32         // memmap 0x973F18+35948
	WallDir            *uint32         // memmap 0x973F18+35952
	WallVariation      *uint32         // memmap 0x973F18+35956
	WaypointFlags      *uint8          // memmap 0x973F18+35972
	WaypointAutoLink   *uint32         // memmap 0x973F18+35976
	TileVariation      *uint32         // dword_5d4594_3835348
	TileBlendMode      *uint32         // dword_5d4594_3835352
	EdgeTile           *uint32         // dword_5d4594_3835356
	EdgeVariation      *uint32         // dword_5d4594_3835360
	AutoRebuildWalls   *uint32         // dword_5d4594_3835364
	WallMergeMode      *uint32         // dword_5d4594_3835368
	WallAutoVar        *uint32         // dword_5d4594_3835372
	CurrentObjTypeID   *uint32         // dword_5d4594_3835388
	NextObjectExtent   *uint32         // dword_5d4594_3835392
	HallConnectCount   *uint32         // memmap 0x5D4594+2491608
	HallConnectRooms   *[3]uint32      // memmap 0x5D4594+2491612..2491620
	HallConnectRoom1   *uint32         // dword_5d4594_2491616
	ProgressInterval   *uint32         // memmap 0x587000+254948
	FloatEpsilon       *float64        // memmap 0x581450+10432
	ModChances         *[4]uint32      // memmap 0x587000+254688
	OppDirTable        *[4]uint32      // memmap 0x587000+254952
	TurnLeftKinds      *[6]uint32      // memmap 0x587000+197812
	TurnRightKinds     *[6]uint32      // memmap 0x587000+197836
	SkeletonKinds      *[4]int32       // memmap 0x587000+197924
	WallVertexDirs     *[16]uint32     // memmap 0x587000+255052
	PrefabFlagLetters  *[32]byte       // memmap 0x587000+255032
}
