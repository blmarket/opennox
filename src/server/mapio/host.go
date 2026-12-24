package mapio

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

// Host provides all engine state and callbacks required by map I/O, polygons, floor/wall sections,
// prefab staging merges, and map cycle management without requiring cgo in mapio.
type Host interface {
	// Stream, XFer & memory.
	CryptFile() *cryptfile.CryptFile
	XFer() *xfer.Codec
	Calloc(n, size uintptr) unsafe.Pointer
	Free(p unsafe.Pointer)

	// Crypt file lifecycle (used by SaveMap).
	CryptOpen(path string, mode, key int) int
	CryptFlush() int
	CryptWriteChecksumAt(off int)
	CryptClose()
	CompressNXZ(src, dst string) bool

	// Filesystem (used by MapIntro and MapCycle).
	FSRoot() string
	FSOpen(path string) FileHandle
	FSOpenText(path string) FileHandle
	FSCreate(path string) FileHandle
	FSClose(f FileHandle)
	FSRead(f FileHandle, dst unsafe.Pointer, n int) int
	FSWrite(f FileHandle, src unsafe.Pointer, n int) int
	FSFileSize(f FileHandle) int
	FSGets(f FileHandle, dst []byte) bool
	FSEOF(f FileHandle) bool

	// Game flags & map metadata.
	HasGameFlag(flag uint32) bool
	GameFlags() uint32
	MapWallFlags() int32
	MapWallSize() Int2
	SetMapWallSize(sz Int2)
	MapName() string
	CurrentMapFilename() string
	MapInfoPtr(off uintptr) unsafe.Pointer
	LegacyMapInfoDefaults() (byte, byte)
	MapIntroBufPtr() *unsafe.Pointer
	SaveMapSections() bool
	MapSaveSetupWalls()
	MapSaveFinishWalls()
	SaveStaticDrawablesLoop() int
	MapSaveExt() [5]byte

	// Wall grid, counters, and bounds.
	GetWallAtGrid(x, y int32) *server.Wall
	CreateWallAtGrid(x, y int32) *server.Wall
	WallCombineDir(existing, incoming byte) byte
	WallMaxVariation(tile, dir, kind int) byte
	WallHPByTile(tile int) byte
	WallTileByName(name string) byte
	WallSprite(tile, dir, vari, flags int) uintptr
	WallForeach(fn func(w *server.Wall))
	WallSecretBlock(sec *server.SecretWallData)
	WallSecretFree(p unsafe.Pointer)
	WallBreakableListAdd(p unsafe.Pointer)
	WallWindowCountPtr() *uint16
	WallDestructCountPtr() *uint16
	WallDestructSeqPtr() *uint32
	WallSecretCountPtr() *uint16
	WallSecretSeqPtr() *uint32
	WallBoundsMinMaxPtrs() (minX, minY, maxX, maxY *int32)
	WallMagicTilePtr() *byte
	WallSaveMinXYPtrs() (minX, minY *uint32)

	// Floor grid & tile subtile pool.
	FloorGridCap() int
	FloorCellAt(x, y int) *FloorCell
	TileFreeListPtr() *unsafe.Pointer
	TileDefCount() int
	TileDefName(idx int) string
	TransparentFloorIdxPtr() *int32
	TileInitDataSnapshot() [72]byte
	TileInitDataRestore(snap *[72]byte)
	TileCheckImage(v int)
	TileCheckImageVari(v int)
	TileSetMode(v int)
	TilePaintAt(x, y float32)
	TileCheckByte3(v int)
	TileCheckByte4(v int)
	TilePaintSubtileAt(x, y float32)

	// Prefab staging lists (merge.go).
	PendingTilesHeadPtr() **PendingTileItem
	PendingTilesCountPtr() *uint32
	PendingWallsHeadPtr() **DblLinkedList
	PendingWaypointsHeadPtr() **DblLinkedList
	PendingObjectsHeadPtr() **DblLinkedList
	WallMergeCombineEnabled() bool
	AllocPendingWaypointNode() *server.Waypoint
	RegisterMergedWaypoint(wp *server.Waypoint)

	// Polygons & ambient lighting.
	PolygonVertices() *[1024]PolygonVertex
	MapPolygons() *[256]MapPolygon
	PolygonNextAnglePtr() *uint32
	PolygonNextIdxPtr() *uint32
	PolygonRemapHeadPtr() **PolygonPointRemap
	PolygonDraftIndices() *[256]uint32
	PolygonDraftCountPtr() *uint16
	PolygonOwnedFlagPtr() *uint32
	PolygonRayCounterPtr() *uint32
	PolygonSavedDefaults() (name unsafe.Pointer, colors *[3]byte, region *byte)
	SegmentIntersects(a, b *Int4) bool
	PointNearSegment(pt *Int2, seg *Int4, dist float32) bool
	SetSecretCount(n int)
	SetAmbientColor(rgb *[3]int32)
	GetAmbientColor() *[3]uint32
	SetClientLightColor(rgb *[3]uint32)
	SetClientLightRGB(r, g, b int)
	HostDrawableNetCode() (uint32, bool)
	CameraCoords() (cur, prev Int2)
	PlayerByID(id int) *server.Player
	FirstPlayerUnit() *server.Object
	NextPlayerUnit(u *server.Object) *server.Object
	CallScriptEvent(cb *server.ScriptCallback, obj *server.Object, arg int)
	QuestSecretFoundAward(obj *server.Object)
	NotifyPlayerMsg(obj *server.Object, msg string)
	PlayAudio(id int, obj *server.Object)
	InformTextMsg(playerInd int, code int, val uint32)

	// Object TOC, groups, waypoints.
	TOCClear()
	TOCBuild()
	TOCCount() uint16
	TOCGetIDByType(typeInd int) uint16
	TOCSetEntry(typeInd int, tocID uint16)
	UnitDefCount() int
	UnitNameByTypeInd(typeInd int) string
	ObjectTypeIDByName(name string) int
	SpriteTypeIDByName(name string) int
	FirstMapGroup() *server.MapGroup
	NextMapGroup(g *server.MapGroup) *server.MapGroup
	AddMapGroup(name string, id uint32, typ byte)
	AddMapGroupItem(vals *[2]uint32, id uint32)
	AddPendingMapGroup(name string, id uint32, typ byte)
	AddPendingMapGroupItem(vals *[2]uint32, id uint32)
	FirstWaypoint() *server.Waypoint
	NextWaypoint(wp *server.Waypoint) *server.Waypoint
	NewWaypoint(ind int32, x, y float32) *server.Waypoint
	DefaultWaypointNameByte() byte

	// Map cycle & quest selection.
	MapCyclePathBuf() []byte
	MapCycleCounts() *[6]uint32
	MapCycleIndices() *[6]uint32
	MapCycleEntryBuf(kind, idx int) []byte
	MapCycleFallbackFlagPtr() *uint32
	TrimMapCycleLine(buf []byte)
	MapCycleKindFromHeader(line string) int
	MapCycleFlagForKind(kind int) uint32
	MapCycleKindFromGameFlags(flags uint32) int
	CheckMapFile(name string) bool
	MapTypeFlagsFromInfo() uint32
	MapListEntries() []MapListEntry
	MapListEntryFlags(ptr unsafe.Pointer) uint32
	QuestChoices() *[128]MapChoice
	QuestChoicesCountPtr() *uint32
	QuestMapEntries() *[128]QuestMapEntry
	QuestLastMapIndex() uint32
	QuestMapCycleCounter() uint32
	QuestMapSuffix() [5]byte
	RandomInt(min, max int) int
}

// MapIO implements map file section I/O, polygon queries, floor/wall serialization, prefab merges,
// and map cycle management.
type MapIO struct {
	h Host
}

// New creates a MapIO instance backed by h.
func New(h Host) *MapIO {
	return &MapIO{h: h}
}

func (m *MapIO) isReadOnly() bool {
	return m.h.CryptFile().ReadOnly()
}

func (m *MapIO) rw(p unsafe.Pointer, n uintptr) int {
	if n == 0 {
		return 1
	}
	buf := unsafe.Slice((*byte)(p), int(n))
	_, err := m.h.CryptFile().ReadWrite(buf)
	if err != nil {
		return 0
	}
	return 1
}
