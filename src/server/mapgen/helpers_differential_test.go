package mapgen

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
	"github.com/opennox/opennox/v1/server"
)

func initThemeMemmap(t testing.TB) {
	t.Helper()
	type savedBlob struct {
		b    *memmap.Blob
		data []byte
	}
	var saved []savedBlob
	for _, bv := range memmap.Blobs() {
		b := memmap.BlobByAddr(bv.Addr)
		saved = append(saved, savedBlob{b: b, data: b.Data})
		if len(b.Data) == 0 && b.Size > 0 {
			b.Data = make([]byte, b.Size)
		}
	}
	var p1, p2, p3, p4, p5, p6 unsafe.Pointer
	blobdata.Init(&blobdata.Ptrs{
		Ptr_nox_xxx_aClosewoodengat_587000_133480: &p1,
		Ptr_dword_587000_155144:                   &p2,
		Ptr_dword_587000_127004:                   &p3,
		Ptr_dword_587000_93164:                    &p4,
		Ptr_dword_587000_122852:                   &p5,
		Ptr_dword_587000_81128:                    &p6,
	})
	t.Cleanup(func() {
		for _, s := range saved {
			s.b.Data = s.data
		}
	})
}

type memBinFile struct {
	data    []byte
	pos     int
	lastErr int
	cryptOK bool
}

type memFSFile struct {
	data []byte
	pos  int64
}

type blendCall struct {
	x, y, side, tileID, dir int32
}

type wpLinkCall struct {
	a, b  *server.Waypoint
	flags byte
}

// diffHost is a rich, deterministic pure-Go Host test double for differential tests.
type diffHost struct {
	// Allocation
	keptAllocs  [][]byte
	allocCount  int
	failAllocAt int // 1-based; when allocCount == failAllocAt, Calloc returns nil
	freeCount   int

	// RNG / Platform
	ticks     uint64
	tickStep  uint64
	rngState  uint32
	randSeq   []int
	randIdx   int
	seed      uint32
	dataRoot  string
	flags     uint32
	pollCount int

	// Lifecycle
	mapInfo        *server.MapInfo
	mapVer         uint16
	mapF592        uint32
	saveMapOK      bool
	savedPath      string
	ambient        [3]uint32
	debugThemeKeys []string
	switched       int
	resetCnt       int
	freedTmp       int
	progress       [][3]byte
	broadcasts     []string

	// Binfile
	binFiles        map[string][]byte
	binCryptFail    bool
	openBinHandles  []*memBinFile
	binCloseCount   int
	binReadForceEOF bool

	// Crypt / FS
	fsFiles        map[string][]byte
	fsHandles      []*memFSFile
	cryptHandle    *memFSFile
	cryptOpenFail  bool
	cryptNilHandle bool
	cryptType      int
	fsAccessFail   map[string]bool
	fsRemoveFail   map[string]bool
	fsMoveFail     map[string]bool
	fsCopyFail     map[string]bool
	fsOpenFail     map[string]bool
	fsOpenRWFail   map[string]bool
	fsMkdirs       []string
	ensurePathCnt  int

	// Prefab merge hooks
	wallSize         Int2
	mapReadSecFn     func(corners *MapCorners, name string, errOut *uint32) int
	callObjXFerFn    func(obj *server.Object, bounds *Int4) int
	placeLoadedObjFn func(obj *server.Object, flags int, bounds *Int4)
	interestingFn    func(bounds *Int4, nextExtent uint32) uint32
	tileMergeOK      int
	wallMergeOK      int
	polyMergeOK      int
	wpMergeOK        int
	objMergeOK       int
	mergeScriptCalls int
	rewriteNames     []string
	scriptIiiCalls   int
	scriptYyyWrite   []byte
	scriptMergeCalls [][3]string

	// Objects
	objects          *server.Object
	uninitedObjects  *server.Object
	objTypeIDs       map[string]int
	objTypeNames     map[*server.Object]string
	newObjFail       map[string]bool
	newObjIndFail    map[int]bool
	newObjFn         func(name string, ind int) *server.Object
	createdObjs      []*server.Object
	freedObjs        []*server.Object
	clearPendingCnt  int
	doorTypes        map[string]bool
	spellRewardTypes map[string]bool
	exitTypes        map[string]bool
	spellIDs         map[string]int
	modIDs           map[string]int
	modDescs         map[int]uintptr
	appliedMods      map[*server.Object][5]int32

	// Walls & Tiles
	walls         map[image.Point]*server.Wall
	createWallNil bool
	wallMaxVar    byte
	wallVarCnt    byte
	freedWallData []unsafe.Pointer
	tilePaintOK   bool
	tilePaintCnt  int
	tileGrid      *[128][128]TileCell
	tileRows      *[128]*TileCell
	blendCalls    []blendCall
	lastWallType  string
	lastTileDef   string
	lastEdgeType  string

	// Waypoints
	waypoints    []*server.Waypoint
	wpByPos      map[[2]float32]*server.Waypoint
	wpLinks      []wpLinkCall
	wpNewNil     bool
	wpClearCnt   int
	wpRebuildCnt int

	// Players
	playerCount   int
	playerClasses []byte
}

func newDiffHost() *diffHost {
	h := &diffHost{
		rngState:         1,
		dataRoot:         "C:\\Nox",
		mapInfo:          &server.MapInfo{},
		mapVer:           3,
		mapF592:          42,
		saveMapOK:        true,
		binFiles:         make(map[string][]byte),
		fsFiles:          make(map[string][]byte),
		fsAccessFail:     make(map[string]bool),
		fsRemoveFail:     make(map[string]bool),
		fsMoveFail:       make(map[string]bool),
		fsCopyFail:       make(map[string]bool),
		fsOpenFail:       make(map[string]bool),
		fsOpenRWFail:     make(map[string]bool),
		tileMergeOK:      1,
		wallMergeOK:      1,
		polyMergeOK:      1,
		wpMergeOK:        1,
		objMergeOK:       1,
		objTypeIDs:       make(map[string]int),
		objTypeNames:     make(map[*server.Object]string),
		newObjFail:       make(map[string]bool),
		newObjIndFail:    make(map[int]bool),
		doorTypes:        make(map[string]bool),
		spellRewardTypes: make(map[string]bool),
		exitTypes:        make(map[string]bool),
		spellIDs:         make(map[string]int),
		modIDs:           make(map[string]int),
		modDescs:         make(map[int]uintptr),
		appliedMods:      make(map[*server.Object][5]int32),
		walls:            make(map[image.Point]*server.Wall),
		wallMaxVar:       4,
		wallVarCnt:       4,
		tilePaintOK:      true,
		tileGrid:         new([128][128]TileCell),
		tileRows:         new([128]*TileCell),
		wpByPos:          make(map[[2]float32]*server.Waypoint),
		playerCount:      1,
		playerClasses:    []byte{0},
	}
	for i := 0; i < 128; i++ {
		h.tileRows[i] = &h.tileGrid[i][0]
		for j := 0; j < 128; j++ {
			h.tileGrid[i][j].Field1 = 255
			h.tileGrid[i][j].Field6 = 255
		}
	}
	return h
}

func (h *diffHost) Calloc(n, size uintptr) unsafe.Pointer {
	h.allocCount++
	if h.failAllocAt > 0 && h.allocCount == h.failAllocAt {
		return nil
	}
	total := int(n * size)
	if total == 0 {
		total = 1
	}
	b := make([]byte, total)
	h.keptAllocs = append(h.keptAllocs, b)
	return unsafe.Pointer(&b[0])
}

func (h *diffHost) Free(unsafe.Pointer) { h.freeCount++ }

func (h *diffHost) Ticks() uint64 {
	v := h.ticks
	h.ticks += h.tickStep
	return v
}

func (h *diffHost) Rand() int {
	if h.randIdx < len(h.randSeq) {
		v := h.randSeq[h.randIdx]
		h.randIdx++
		return v
	}
	// Classic MSVC LCG returning 0..0x7fff
	h.rngState = h.rngState*214013 + 2531011
	return int((h.rngState >> 16) & 0x7fff)
}

func (h *diffHost) Srand(seed uint32)      { h.seed = seed; h.rngState = seed }
func (h *diffHost) DataRoot() string       { return h.dataRoot }
func (h *diffHost) SetGameFlag(f uint32)   { h.flags |= f }
func (h *diffHost) UnsetGameFlag(f uint32) { h.flags &^= f }
func (h *diffHost) HasGameFlag(f uint32) bool {
	return h.flags&f != 0
}

func (h *diffHost) SwitchLevel(bool)                 { h.switched++ }
func (h *diffHost) ResetMap()                        { h.resetCnt++ }
func (h *diffHost) FreeMapTemp()                     { h.freedTmp++ }
func (h *diffHost) SaveMap(p string, _ bool) bool    { h.savedPath = p; return h.saveMapOK }
func (h *diffHost) LoadDebugTheme(key string)        { h.debugThemeKeys = append(h.debugThemeKeys, key) }
func (h *diffHost) MapInfo() *server.MapInfo         { return h.mapInfo }
func (h *diffHost) MapInfoVersion() (uint16, uint32) { return h.mapVer, h.mapF592 }
func (h *diffHost) ApplyAmbientLight(rgb *[3]uint32) { h.ambient = *rgb }

func (h *diffHost) BinfileOpen(path string, _ int) FileHandle {
	data, ok := h.binFiles[path]
	if !ok {
		return nil
	}
	bf := &memBinFile{data: data, cryptOK: !h.binCryptFail}
	h.openBinHandles = append(h.openBinHandles, bf)
	return FileHandle(bf)
}

func (h *diffHost) BinfileClose(FileHandle) int {
	h.binCloseCount++
	return 1
}

func (h *diffHost) BinfileCryptSet(f FileHandle, _ int) int {
	bf := (*memBinFile)(f)
	if bf == nil || !bf.cryptOK {
		return 0
	}
	return 1
}

func (h *diffHost) BinfileRead(buf unsafe.Pointer, size, count int, f FileHandle) int {
	bf := (*memBinFile)(f)
	if bf == nil || h.binReadForceEOF || bf.pos >= len(bf.data) {
		if bf != nil {
			bf.lastErr = -1
		}
		return 0
	}
	need := size * count
	avail := len(bf.data) - bf.pos
	if need > avail {
		need = avail
	}
	dst := unsafe.Slice((*byte)(buf), need)
	copy(dst, bf.data[bf.pos:bf.pos+need])
	bf.pos += need
	bf.lastErr = 0
	return need / max(1, size)
}

func (h *diffHost) BinfileLastErr(f FileHandle) int {
	bf := (*memBinFile)(f)
	if bf == nil {
		return -1
	}
	return bf.lastErr
}

func (h *diffHost) ReadWord(f FileHandle, dst *byte, skipComment func(FileHandle), _ bool) int {
	bf := (*memBinFile)(f)
	if bf == nil {
		return 0
	}
	for bf.pos < len(bf.data) {
		c := bf.data[bf.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			bf.pos++
			continue
		}
		if c == '#' || c == ';' {
			if skipComment != nil {
				skipComment(f)
			} else {
				bf.pos++
			}
			continue
		}
		break
	}
	if bf.pos >= len(bf.data) {
		return 0
	}
	out := unsafe.Slice(dst, 256)
	i := 0
	for bf.pos < len(bf.data) && i < len(out)-1 {
		c := bf.data[bf.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			break
		}
		out[i] = c
		i++
		bf.pos++
	}
	out[i] = 0
	return 1
}

func (h *diffHost) CryptOpen(path string, _, _ int) int {
	if h.cryptOpenFail {
		return 0
	}
	data, ok := h.fsFiles[path]
	if !ok {
		return 0
	}
	if h.cryptNilHandle {
		h.cryptHandle = nil
		return 1
	}
	fh := &memFSFile{data: append([]byte(nil), data...)}
	h.fsHandles = append(h.fsHandles, fh)
	h.cryptHandle = fh
	return 1
}

func (h *diffHost) CryptClose() { h.cryptHandle = nil }
func (h *diffHost) CryptSetType(v int) {
	h.cryptType = v
}
func (h *diffHost) CryptRead(dst unsafe.Pointer, n int) {
	if h.cryptHandle == nil {
		return
	}
	h.FSRead(FileHandle(h.cryptHandle), dst, n)
}
func (h *diffHost) CryptFileHandle() FileHandle {
	if h.cryptHandle == nil {
		return nil
	}
	return FileHandle(h.cryptHandle)
}

func (h *diffHost) FSOpen(path string) FileHandle {
	if h.fsOpenFail[path] {
		return nil
	}
	data, ok := h.fsFiles[path]
	if !ok {
		return nil
	}
	fh := &memFSFile{data: append([]byte(nil), data...)}
	h.fsHandles = append(h.fsHandles, fh)
	return FileHandle(fh)
}

func (h *diffHost) FSOpenRW(path string) FileHandle {
	if h.fsOpenRWFail[path] {
		return nil
	}
	fh := &memFSFile{}
	h.fsHandles = append(h.fsHandles, fh)
	// Store handle data back on close? Keep reference via map? Just bind slice on write.
	h.fsFiles[path] = nil
	return FileHandle(fh)
}

func (h *diffHost) FSClose(FileHandle) {}

func (h *diffHost) FSRead(f FileHandle, dst unsafe.Pointer, n int) int {
	fh := (*memFSFile)(f)
	if fh == nil || int(fh.pos) >= len(fh.data) || n <= 0 {
		if n > 0 && dst != nil {
			clear(unsafe.Slice((*byte)(dst), n))
		}
		return 0
	}
	avail := len(fh.data) - int(fh.pos)
	if n > avail {
		n = avail
	}
	copy(unsafe.Slice((*byte)(dst), n), fh.data[fh.pos:int(fh.pos)+n])
	fh.pos += int64(n)
	return n
}

func (h *diffHost) FSWrite(f FileHandle, src unsafe.Pointer, n int) int {
	fh := (*memFSFile)(f)
	if fh == nil || n <= 0 {
		return 0
	}
	end := int(fh.pos) + n
	if end > len(fh.data) {
		grow := make([]byte, end)
		copy(grow, fh.data)
		fh.data = grow
	}
	copy(fh.data[fh.pos:end], unsafe.Slice((*byte)(src), n))
	fh.pos = int64(end)
	return n
}

func (h *diffHost) FSSeekSet(f FileHandle, off int64) int {
	fh := (*memFSFile)(f)
	if fh == nil {
		return -1
	}
	fh.pos = off
	return 0
}

func (h *diffHost) FSSeekCur(f FileHandle, off int64) int {
	fh := (*memFSFile)(f)
	if fh == nil {
		return -1
	}
	fh.pos += off
	return 0
}

func (h *diffHost) FSTell(f FileHandle) int64 {
	fh := (*memFSFile)(f)
	if fh == nil {
		return 0
	}
	return fh.pos
}

func (h *diffHost) FSAccess(path string, _ int) int {
	if h.fsAccessFail[path] {
		return -1
	}
	if _, ok := h.fsFiles[path]; ok {
		return 0
	}
	return -1
}

func (h *diffHost) FSRemove(path string) bool {
	if h.fsRemoveFail[path] {
		return false
	}
	delete(h.fsFiles, path)
	return true
}

func (h *diffHost) FSMove(src, dst string) bool {
	if h.fsMoveFail[src] || h.fsMoveFail[dst] {
		return false
	}
	if data, ok := h.fsFiles[src]; ok {
		h.fsFiles[dst] = data
		delete(h.fsFiles, src)
	}
	return true
}

func (h *diffHost) FSCopy(src, dst string) bool {
	if h.fsCopyFail[src] || h.fsCopyFail[dst] {
		return false
	}
	if data, ok := h.fsFiles[src]; ok {
		h.fsFiles[dst] = append([]byte(nil), data...)
	}
	return true
}

func (h *diffHost) FSMkdir(path string) bool {
	h.fsMkdirs = append(h.fsMkdirs, path)
	return true
}

func (h *diffHost) EnsureMapPathBuffers() { h.ensurePathCnt++ }

func (h *diffHost) SortMapCorners(*MapCorners) {}
func (h *diffHost) ComputeMapBounds(corners *MapCorners, out *Int4) {
	if corners != nil && out != nil {
		out.X1 = int32(corners[0].X)
		out.Y1 = int32(corners[0].Y)
		out.X2 = int32(corners[2].X)
		out.Y2 = int32(corners[2].Y)
	}
}
func (h *diffHost) MapSetWallSize(sz *Int2) { h.wallSize = *sz }
func (h *diffHost) MapGetWallSize() *Int2   { return &h.wallSize }

func (h *diffHost) MapReadSection(corners *MapCorners, name string, errOut *uint32) int {
	if h.mapReadSecFn != nil {
		return h.mapReadSecFn(corners, name, errOut)
	}
	return 1
}

func (h *diffHost) CallObjectXFer(obj *server.Object, bounds *Int4) int {
	if h.callObjXFerFn != nil {
		return h.callObjXFerFn(obj, bounds)
	}
	return 1
}

func (h *diffHost) PlaceLoadedObject(obj *server.Object, flags int, bounds *Int4) {
	if h.placeLoadedObjFn != nil {
		h.placeLoadedObjFn(obj, flags, bounds)
	}
}

func (h *diffHost) InterestingXFer(bounds *Int4, nextExtent uint32) uint32 {
	if h.interestingFn != nil {
		return h.interestingFn(bounds, nextExtent)
	}
	return nextExtent + 1
}

func (h *diffHost) TileInitMerge(int32, int32) int     { return h.tileMergeOK }
func (h *diffHost) WallInitMerge(int32, int32) int     { return h.wallMergeOK }
func (h *diffHost) PolygonInitMerge(int32, int32) int  { return h.polyMergeOK }
func (h *diffHost) WaypointInitMerge(uint32, uint32) int { return h.wpMergeOK }
func (h *diffHost) ObjectInitMerge(int32, int32) int   { return h.objMergeOK }
func (h *diffHost) MergePrefabScript(uint32, int32, int32) {
	h.mergeScriptCalls++
}
func (h *diffHost) RewriteScriptName(s string, idx uint32, _, _ int32) string {
	out := s + "_rw"
	h.rewriteNames = append(h.rewriteNames, out)
	return out
}
func (h *diffHost) ScriptReadWriteIii(FileHandle, FileHandle) { h.scriptIiiCalls++ }
func (h *diffHost) ScriptReadWriteYyy(_ FileHandle, dst FileHandle, _ int) {
	if len(h.scriptYyyWrite) > 0 {
		h.FSWrite(dst, unsafe.Pointer(&h.scriptYyyWrite[0]), len(h.scriptYyyWrite))
	}
}
func (h *diffHost) ScriptMergeFiles(a, b, out string) {
	h.scriptMergeCalls = append(h.scriptMergeCalls, [3]string{a, b, out})
}

func (h *diffHost) SwapServerObjects(next *server.Object) *server.Object {
	old := h.objects
	h.objects = next
	return old
}
func (h *diffHost) FirstObject() *server.Object { return h.objects }
func (h *diffHost) NextObject(obj *server.Object) *server.Object {
	if obj == nil {
		return nil
	}
	return obj.ObjNext
}
func (h *diffHost) FirstObjectUninited() *server.Object { return h.uninitedObjects }
func (h *diffHost) NextObjectUninited(obj *server.Object) *server.Object {
	if obj == nil {
		return nil
	}
	return obj.ObjNext
}

func (h *diffHost) makeObject(name string, ind int) *server.Object {
	if h.newObjFn != nil {
		return h.newObjFn(name, ind)
	}
	obj := new(server.Object)
	obj.TypeInd = uint16(ind)
	h.objTypeNames[obj] = name
	return obj
}

func (h *diffHost) NewObjectByTypeID(name string) *server.Object {
	if h.newObjFail[name] {
		return nil
	}
	ind := h.ObjectTypeID(name)
	return h.makeObject(name, ind)
}

func (h *diffHost) NewObjectWithTypeInd(ind int) *server.Object {
	if h.newObjIndFail[ind] {
		return nil
	}
	name := ""
	for k, v := range h.objTypeIDs {
		if v == ind {
			name = k
			break
		}
	}
	return h.makeObject(name, ind)
}

func (h *diffHost) CreateObjectAt(obj *server.Object, _ *server.Object, x, y float32) {
	obj.PosVec = types.Pointf{X: x, Y: y}
	h.createdObjs = append(h.createdObjs, obj)
}
func (h *diffHost) FreeObject(obj *server.Object) { h.freedObjs = append(h.freedObjs, obj) }
func (h *diffHost) ClearPendingObjects()          { h.clearPendingCnt++ }

func (h *diffHost) ObjectTypeID(name string) int {
	if id, ok := h.objTypeIDs[name]; ok {
		return id
	}
	for k, v := range h.objTypeIDs {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	id := len(h.objTypeIDs) + 1
	h.objTypeIDs[name] = id
	return id
}

func (h *diffHost) ObjectTypeName(obj *server.Object) string {
	return h.objTypeNames[obj]
}
func (h *diffHost) IsDoorXFer(name string) bool        { return h.doorTypes[name] }
func (h *diffHost) IsSpellRewardXFer(name string) bool { return h.spellRewardTypes[name] }
func (h *diffHost) IsExitXFer(name string) bool        { return h.exitTypes[name] }
func (h *diffHost) SpellIDByName(name string) int      { return h.spellIDs[name] }
func (h *diffHost) ModifierIDByName(name string) int   { return h.modIDs[name] }
func (h *diffHost) ModifierDescByID(id int) uintptr    { return h.modDescs[id] }
func (h *diffHost) SetItemModifiers(obj *server.Object, attrs *[5]int32) {
	h.appliedMods[obj] = *attrs
}
func (h *diffHost) Direction4ToAngle(d int32) int32 { return d * 64 }
func (h *diffHost) MapGenDirToDir4(d int32) int32   { return d & 3 }
func (h *diffHost) VecToDir(v *types.Pointf) int32 {
	if v.X >= 0 {
		return 1
	}
	return 3
}
func (h *diffHost) DirToMapGenDir(d int32) int32 { return d }
func (h *diffHost) FixCoordsInverse(in, out *types.Pointf) {
	// Exact inverse of FixCoords rotation:
	// x' = (y + x)*s + 2957, y' = (y - x)*s + 2956 where s = 1/sqrt(2)
	const s = 0.70710677
	a := (float64(in.X) - 2957.0) / s
	b := (float64(in.Y) - 2956.0) / s
	out.Y = float32((a + b) * 0.5)
	out.X = float32((a - b) * 0.5)
}

func (h *diffHost) GetWallAtGrid(pt image.Point) *server.Wall { return h.walls[pt] }
func (h *diffHost) CreateWallAtGrid(pt image.Point) *server.Wall {
	if h.createWallNil {
		return nil
	}
	w := &server.Wall{X5: byte(pt.X), Y6: byte(pt.Y)}
	h.walls[pt] = w
	return w
}
func (h *diffHost) DeleteWallAtGrid(pt image.Point) { delete(h.walls, pt) }
func (h *diffHost) FreeWallData(data unsafe.Pointer) {
	h.freedWallData = append(h.freedWallData, data)
}
func (h *diffHost) WallCombineDir(dir, existing byte) byte { return dir ^ existing }
func (h *diffHost) WallMaxVariation(int, int, int) byte    { return h.wallMaxVar }
func (h *diffHost) WallVariationsCount(int) byte           { return h.wallVarCnt }
func (h *diffHost) SetWallTypeByName(name string) int      { h.lastWallType = name; return 1 }
func (h *diffHost) SetTileDefByName(name string) int       { h.lastTileDef = name; return 1 }
func (h *diffHost) SetEdgeTypeByName(name string) int      { h.lastEdgeType = name; return 1 }
func (h *diffHost) TilePaintAt(*types.Pointf) int {
	h.tilePaintCnt++
	if h.tilePaintOK {
		return 1
	}
	return 0
}
func (h *diffHost) TileBlendNeighbor(x, y, side, tileID int32, _ *TilePlacement, dir int32) {
	h.blendCalls = append(h.blendCalls, blendCall{x, y, side, tileID, dir})
}
func (h *diffHost) TileGridRows() **TileCell { return &h.tileRows[0] }

func (h *diffHost) WaypointNew(x, y float32) *server.Waypoint {
	if h.wpNewNil {
		return nil
	}
	wp := new(server.Waypoint)
	wp.PosVec = types.Pointf{X: x, Y: y}
	if len(h.waypoints) > 0 {
		h.waypoints[len(h.waypoints)-1].WpNext = wp
	}
	h.waypoints = append(h.waypoints, wp)
	h.wpByPos[[2]float32{x, y}] = wp
	return wp
}
func (h *diffHost) WaypointAt(x, y float32) *server.Waypoint {
	return h.wpByPos[[2]float32{x, y}]
}
func (h *diffHost) WaypointLink(a, b *server.Waypoint, flags byte) int {
	h.wpLinks = append(h.wpLinks, wpLinkCall{a: a, b: b, flags: flags})
	return 1
}
func (h *diffHost) WaypointFirst() *server.Waypoint {
	if len(h.waypoints) == 0 {
		return nil
	}
	return h.waypoints[0]
}
func (h *diffHost) WaypointNext(wp *server.Waypoint) *server.Waypoint {
	if wp == nil {
		return nil
	}
	return wp.WpNext
}
func (h *diffHost) WaypointClearFlags() { h.wpClearCnt++ }
func (h *diffHost) WaypointRebuild()    { h.wpRebuildCnt++ }

func (h *diffHost) PlayerCount() int      { return h.playerCount }
func (h *diffHost) PlayerClasses() []byte { return h.playerClasses }
func (h *diffHost) PollInput()            { h.pollCount++ }
func (h *diffHost) ReportProgress(pkt [3]byte) {
	h.progress = append(h.progress, pkt)
}
func (h *diffHost) BroadcastString(key string, _ []int) {
	h.broadcasts = append(h.broadcasts, key)
}

// buildPrefabBinary builds an in-memory prefab.map binary containing the given prefab records.
type prefabSpec struct {
	name     string
	ver      byte
	skipData []byte
	badMagic bool
	w, h     float32
	wallSz   Int2
	corners  MapCorners
	sections []string
}

func buildPrefabBinary(specs []prefabSpec, badCatalogMagic bool) []byte {
	var buf bytes.Buffer
	var magic int32 = -889266515
	if badCatalogMagic {
		magic = 0x12345678
	}
	_ = binary.Write(&buf, binary.LittleEndian, magic)
	for _, s := range specs {
		var body bytes.Buffer
		_ = binary.Write(&body, binary.LittleEndian, uint8(len(s.name)))
		body.WriteString(s.name)
		body.WriteByte(0) // b4 / b7
		body.WriteByte(s.ver)
		_ = binary.Write(&body, binary.LittleEndian, s.w)
		_ = binary.Write(&body, binary.LittleEndian, s.h)
		if s.ver > 1 {
			_ = binary.Write(&body, binary.LittleEndian, int32(len(s.skipData)))
			body.Write(s.skipData)
		}
		var pmagic int32 = -889266515
		if s.badMagic {
			pmagic = 0x11111111
		}
		_ = binary.Write(&body, binary.LittleEndian, pmagic)
		_ = binary.Write(&body, binary.LittleEndian, s.wallSz.X)
		_ = binary.Write(&body, binary.LittleEndian, s.wallSz.Y)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[0].X)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[0].Y)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[3].X)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[3].Y)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[1].X)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[1].Y)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[2].X)
		_ = binary.Write(&body, binary.LittleEndian, s.corners[2].Y)
		for _, sec := range s.sections {
			body.WriteByte(uint8(len(sec)))
			body.WriteString(sec)
			body.Write([]byte{0, 0, 0, 0})
		}
		body.WriteByte(0) // end of sections

		recSize := int32(body.Len())
		_ = binary.Write(&buf, binary.LittleEndian, recSize)
		buf.Write(body.Bytes())
	}
	_ = binary.Write(&buf, binary.LittleEndian, int32(0)) // sentinel
	return buf.Bytes()
}

// buildScriptBinary builds a synthetic nc.obj script binary for RewritePrefabScripts.
func buildScriptBinary(strs []string, funcs []string) []byte {
	var buf bytes.Buffer
	buf.Write([]byte("SCRIPT03")) // 8-byte header
	buf.Write([]byte("STRG"))     // 4-byte tag
	_ = binary.Write(&buf, binary.LittleEndian, int32(len(strs)))
	for _, s := range strs {
		_ = binary.Write(&buf, binary.LittleEndian, int32(len(s)))
		buf.WriteString(s)
	}
	buf.Write([]byte("CODE"))
	_ = binary.Write(&buf, binary.LittleEndian, int32(len(funcs)))
	for _, fn := range funcs {
		buf.Write([]byte("FUNC"))
		_ = binary.Write(&buf, binary.LittleEndian, int32(len(fn)))
		buf.WriteString(fn)
		_ = binary.Write(&buf, binary.LittleEndian, int32(0)) // arg2
		_ = binary.Write(&buf, binary.LittleEndian, int32(0)) // arg1
		buf.Write([]byte("DATA"))
		_ = binary.Write(&buf, binary.LittleEndian, int32(0)) // codeSize
	}
	buf.Write([]byte("DONE"))
	return buf.Bytes()
}

func makeMinimalThemeText(extra string) string {
	return `
ALGORITHM_DATA
	midHallLength 3
	hallLengthVariance 1
	midHallWidth 2
	hallWidthVariance 0
	hallLimit 1
	hallBranchRate 10
	hallRoomRate 80
	midRoomSize 5
	roomVariance 0
	irregularRoomRate 0
	emptyRoomRate 0
	mergeRate 50
	adjacentPortalRate 100
	useDoors true
	debug false
	mapSize 600
	recursionLimit 4
	seed 12345
END
DECOR ROOM DefaultRoom
	WALL_FLOOR StoneWall StoneFloor
	OCCUR_CONSTRAINT NONE
	FREQUENCY COMMON
END
DECOR HALL DefaultHall
	WALL_FLOOR StoneWall StoneFloor
	OCCUR_CONSTRAINT NONE
	FREQUENCY COMMON
END
` + extra
}

func floatBitsClose(a, b float32, eps float32) bool {
	return math.Abs(float64(a-b)) <= float64(eps)
}
