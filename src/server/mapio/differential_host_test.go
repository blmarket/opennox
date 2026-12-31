package mapio

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

// diffXFerHost implements the subset of xfer.Host needed by ReadWriteScriptHandler.
type diffXFerHost struct {
	cf            *cryptfile.CryptFile
	flags         uint32
	scriptByName  map[string]int32
	scriptByIndex map[int]string
}

func (s *diffXFerHost) CryptFile() *cryptfile.CryptFile                                        { return s.cf }
func (s *diffXFerHost) Calloc(n, size uintptr) unsafe.Pointer                                  { return nil }
func (s *diffXFerHost) HasGameFlag(flag uint32) bool                                           { return (s.flags & flag) != 0 }
func (s *diffXFerHost) GameFrame() uint32                                                      { return 0 }
func (s *diffXFerHost) IsSwitchToSolo() bool                                                   { return false }
func (s *diffXFerHost) IsNotMultiplayer() bool                                                 { return false }
func (s *diffXFerHost) Flag419EA0() bool                                                       { return false }
func (s *diffXFerHost) ObjectTypeIDByName(name string) int                                     { return 0 }
func (s *diffXFerHost) ObjectTypeName(obj *server.Object) string                               { return "" }
func (s *diffXFerHost) ObjectTOCtoTypeID(tocID uint16) int                                     { return 0 }
func (s *diffXFerHost) NewObjectWithTypeInd(ind int) *server.Object                            { return nil }
func (s *diffXFerHost) NewObjectByTypeID(name string) *server.Object                           { return nil }
func (s *diffXFerHost) FreeObject(obj *server.Object)                                          {}
func (s *diffXFerHost) CreateObjectAt(obj, parent *server.Object, x, y float32)                {}
func (s *diffXFerHost) AddObjectToPendingList(obj *server.Object)                              {}
func (s *diffXFerHost) FirstObjectUninited() *server.Object                                    { return nil }
func (s *diffXFerHost) NextObjectUninited(obj *server.Object) *server.Object                   { return nil }
func (s *diffXFerHost) ObjectByScriptID(id int) *server.Object                                 { return nil }
func (s *diffXFerHost) ObjectByNetCode(code int) *server.Object                                { return nil }
func (s *diffXFerHost) UnitDefDd10(typeInd int) int                                            { return 0 }
func (s *diffXFerHost) UnitDefAllowPlace(typeInd int) bool                                     { return false }
func (s *diffXFerHost) UnitDefAllowOwned(typeInd int) bool                                     { return false }
func (s *diffXFerHost) HasExtendedObjData(obj *server.Object) bool                             { return false }
func (s *diffXFerHost) NextObjectScriptID() int                                                { return 0 }
func (s *diffXFerHost) CallObjectXFer(obj *server.Object) int                                  { return 0 }
func (s *diffXFerHost) SaveObject(obj *server.Object) int                                      { return 0 }
func (s *diffXFerHost) XFerKindByTypeName(name string) xfer.Kind                               { return 0 }
func (s *diffXFerHost) MapWallSize() xfer.Int2                                                 { return xfer.Int2{} }
func (s *diffXFerHost) DoorOffset(angle int32) (x, y int32)                                    { return 0, 0 }
func (s *diffXFerHost) DoorAttachWall(obj *server.Object, gx, gy int32)                        {}
func (s *diffXFerHost) ShapeBoxCalc(shape *server.Shape)                                       {}
func (s *diffXFerHost) WaypointByExtent(ext uint32) *server.Waypoint                           { return nil }
func (s *diffXFerHost) WaypointByIndex(idx uint32) *server.Waypoint                            { return nil }
func (s *diffXFerHost) ObjectSetOn(obj *server.Object)                                         {}
func (s *diffXFerHost) ObjectSetOff(obj *server.Object)                                        {}
func (s *diffXFerHost) UnitUnsetXStatus(obj *server.Object, mask uint32)                       {}
func (s *diffXFerHost) UnitSetXStatus(obj *server.Object, mask uint32)                         {}
func (s *diffXFerHost) MarkObjAnimFrame(obj *server.Object, frame uint32)                      {}
func (s *diffXFerHost) AddOwnedScriptRef(ownerID, ownedID int32)                               {}
func (s *diffXFerHost) UnitGetHP(obj *server.Object) uint16                                    { return 0 }
func (s *diffXFerHost) UnitSetHP(obj *server.Object, hp uint16)                                {}
func (s *diffXFerHost) InventoryFirst(obj *server.Object) *server.Object                       { return nil }
func (s *diffXFerHost) InventoryNext(item *server.Object) *server.Object                       { return nil }
func (s *diffXFerHost) InventoryPut(holder, item *server.Object, flags int)                    {}
func (s *diffXFerHost) ScriptIndexByEvent(name string) int32 {
	if id, ok := s.scriptByName[name]; ok {
		return id
	}
	return -1
}
func (s *diffXFerHost) ScriptCallbackName(idx int) (string, bool) {
	name, ok := s.scriptByIndex[idx]
	return name, ok
}
func (s *diffXFerHost) ReadLegacyScript(cb *server.ScriptCallback)                             {}
func (s *diffXFerHost) SpellIDByName(name string) int                                          { return 0 }
func (s *diffXFerHost) SpellNameByID(id int) string                                            { return "" }
func (s *diffXFerHost) AbilityIDByName(name string) int                                        { return 0 }
func (s *diffXFerHost) AbilityNameByID(id int) string                                          { return "" }
func (s *diffXFerHost) GuideIDByName(name string) int                                          { return 0 }
func (s *diffXFerHost) GuideNameByID(id int) string                                            { return "" }
func (s *diffXFerHost) ModifierIDByName(name string) int                                       { return 0 }
func (s *diffXFerHost) ModifierDescByID(id int) uintptr                                        { return 0 }
func (s *diffXFerHost) SetItemModifiers(obj *server.Object, attrs *[5]uint32)                  {}
func (s *diffXFerHost) WeaponDefaultDurability(typeInd int) (uint16, bool)                     { return 0, false }
func (s *diffXFerHost) ArmorDefaultDurability(typeInd int) (uint16, bool)                      { return 0, false }
func (s *diffXFerHost) CopyLightFromDrawable(obj *server.Object, dst *[140]byte)               {}
func (s *diffXFerHost) ReadWriteColorLight(buf *[140]byte, ver int16, rw func(unsafe.Pointer, uint32)) {}
func (s *diffXFerHost) ClampLegacyLight(buf *[140]byte)                                        {}
func (s *diffXFerHost) ObeliskOnMinimap(extent uint32) bool                                    { return false }
func (s *diffXFerHost) MonsterDefByTypeInd(typeInd int) *server.MonsterDef                     { return nil }
func (s *diffXFerHost) MonsterOnSpawnSpellcaster(obj *server.Object)                           {}
func (s *diffXFerHost) MonsterIsZombie(obj *server.Object) bool                                { return false }
func (s *diffXFerHost) SetNPCColor(obj *server.Object, slot byte, rgb unsafe.Pointer)          {}
func (s *diffXFerHost) ReadNPCVoiceSet(obj *server.Object)                                     {}
func (s *diffXFerHost) NPCEquipWeapon(npc, item *server.Object)                                {}
func (s *diffXFerHost) NPCEquipArmor(npc, item *server.Object)                                 {}
func (s *diffXFerHost) NPCFinishLoad(npc *server.Object)                                       {}
func (s *diffXFerHost) SetPoisonData(obj *server.Object, power int)                            {}
func (s *diffXFerHost) ReadShopItem(item unsafe.Pointer, version int)                          {}
func (s *diffXFerHost) WriteShopItem(item unsafe.Pointer)                                      {}
func (s *diffXFerHost) AIActionIDByName(name string) int                                       { return 0 }
func (s *diffXFerHost) AIActionNameByID(id int) string                                         { return "" }
func (s *diffXFerHost) StackActionIDByName(name string) int                                    { return 0 }
func (s *diffXFerHost) StackActionNameByID(id int) string                                      { return "" }
func (s *diffXFerHost) StackActionArgCount(actID int) uint8                                    { return 0 }
func (s *diffXFerHost) StackActionArgKind(actID, argIdx int) uint32                            { return 0 }
func (s *diffXFerHost) AssignIfGreater(val *int32, delta int32)                                {}
func (s *diffXFerHost) CountMonsterBuffs(obj *server.Object) uint8                             { return 0 }
func (s *diffXFerHost) FirstBuffID() int                                                       { return 0 }
func (s *diffXFerHost) NextBuffID(id int) int                                                  { return 0 }
func (s *diffXFerHost) TestUnitBuff(obj *server.Object, id int) bool                           { return false }
func (s *diffXFerHost) BuffPower(obj *server.Object, id int) uint8                             { return 0 }
func (s *diffXFerHost) BuffTimer(obj *server.Object, id int) uint32                            { return 0 }
func (s *diffXFerHost) ApplyEnchantSpell(obj *server.Object, enc server.EnchantID, level int)  {}
func (s *diffXFerHost) ShieldDurSpell(obj *server.Object) *server.DurSpell                     { return nil }
func (s *diffXFerHost) GlyphTypeID() uint32                                                    { return 0 }
func (s *diffXFerHost) NewPlayerTypeID() uint32                                                { return 0 }
func (s *diffXFerHost) DirectionToAngle(x, y uint32) int32                                     { return 0 }
func (s *diffXFerHost) IndexedDirection(dir int32) (x, y, ret int32)                           { return 0, 0, 0 }

type memFile struct {
	data    []byte
	pos     int
	lines   []string
	lineIdx int
	closed  bool
}

type recordedScriptCall struct {
	cb  *server.ScriptCallback
	obj *server.Object
	arg int
}

type recordedGroup struct {
	name string
	id   uint32
	typ  byte
}

type recordedGroupItem struct {
	vals [2]uint32
	id   uint32
}

type recordedInformMsg struct {
	playerInd int
	code      int
	val       uint32
}

type recordedPaint struct {
	subtile bool
	x, y    float32
	img     int
	vari    int
	mode    int
	b3, b4  int
}

type diffMapHost struct {
	cf        *cryptfile.CryptFile
	xferHost  *diffXFerHost
	xferCodec *xfer.Codec

	// Memory allocation control
	callocFailAt int // 1-based call index to fail; 0 = never fail
	callocCalls  int
	freedPtrs    []unsafe.Pointer

	// Crypt lifecycle hooks (SaveMap)
	cryptOpenPath  string
	cryptOpenMode  int
	cryptOpenKey   int
	cryptOpenRet   int
	cryptFlushRet  int
	checksumOffs   []int
	cryptCloses    int
	compressRet    bool
	compressSrc    string
	compressDst    string
	saveSectionsOK bool
	saveSetupCalls int
	saveFinCalls   int
	saveStaticRet  int
	mapSaveExt     [5]byte
	onCryptOpen    func(path string, mode, key int) int

	// Virtual filesystem
	fsRoot       string
	fsFiles      map[string]*memFile
	fsCreateFail bool
	fsOpenFail   bool

	// Game flags & map metadata
	flags            uint32
	wallFlags        int32
	wallSize         Int2
	mapName          string
	curMapFilename   string
	mapInfo          [4096]byte
	legacyDefaults   [2]byte
	introBuf         unsafe.Pointer

	// Walls
	walls           map[[2]int32]*server.Wall
	wallOrder       []*server.Wall
	createWallFail  bool
	wallCombineFn   func(existing, incoming byte) byte
	wallMaxVariFn   func(tile, dir, kind int) byte
	wallHPFn        func(tile int) byte
	wallTileByName  map[string]byte
	wallSpriteFn    func(tile, dir, vari, flags int) uintptr
	secretBlocks    []*server.SecretWallData
	secretFreed     []unsafe.Pointer
	breakableAdded  []unsafe.Pointer
	winCnt          uint16
	destrCnt        uint16
	destrSeq        uint32
	secCnt          uint16
	secSeq          uint32
	minX, minY      int32
	maxX, maxY      int32
	magicTile       byte
	saveMinX        uint32
	saveMinY        uint32

	// Floor grid & tile defs
	cells         [128][128]FloorCell
	tileFreeList  unsafe.Pointer
	tileDefs      []string
	transFloorIdx int32
	tileInitSnap  [72]byte
	tileInitRest  [][72]byte
	curImg        int
	curVari       int
	curMode       int
	curB3, curB4  int
	paints        []recordedPaint

	// Prefab staging
	pendingTiles     *PendingTileItem
	pendingTileN     uint32
	pendingWalls     *DblLinkedList
	pendingWps       *DblLinkedList
	pendingObjs      *DblLinkedList
	wallMergeCombine bool
	allocWpNodeFail  bool
	mergedWaypoints  []*server.Waypoint

	// Polygons & ambient
	verts          [1024]PolygonVertex
	polys          [256]MapPolygon
	nextAngle      uint32
	nextPoly       uint32
	remapHead      *PolygonPointRemap
	draftIDs       [256]uint32
	draftCnt       uint16
	ownedFlag      uint32
	rayCounter     uint32
	defName        [100]byte
	defColors      [3]byte
	defRegion      byte
	secretCount    int
	ambient        [3]uint32
	setAmbient     [3]int32
	clientLight    [3]uint32
	clientLightSet bool
	clientLightRGB [3]int
	clientRGBCalls int
	hostNetCode    uint32
	hostNetOK      bool
	camCur         Int2
	camPrev        Int2
	playersByID    map[int]*server.Player
	playerUnits    []*server.Object
	scriptCalls    []recordedScriptCall
	secretAwards   []*server.Object
	notifyMsgs     []string
	audioPlays     []int
	informMsgs     []recordedInformMsg

	// TOC, groups, waypoints
	tocCleared    int
	tocBuilt      int
	tocByType     map[int]uint16
	tocEntriesSet map[int]uint16
	unitNames     []string
	objTypeIDs    map[string]int
	spriteTypeIDs map[string]int
	mapGroups     []*server.MapGroup
	addedGroups   []recordedGroup
	addedGrpItems []recordedGroupItem
	pendGroups    []recordedGroup
	pendGrpItems  []recordedGroupItem
	waypoints     []*server.Waypoint
	newWpFail     bool
	defWpNameByte byte

	// Map cycle & quest selection
	cyclePathBuf      [256]byte
	cycleCounts       [6]uint32
	cycleIndices      [6]uint32
	cycleEntries      [6][25][128]byte
	cycleFallbackFlag uint32
	cycleHeaderKinds  map[string]int
	cycleKindFlags    [6]uint32
	cycleFlagKind     int
	validMapFiles     map[string]bool
	mapTypeInfoFlags  uint32
	mapListEntries    []MapListEntry
	mapListFlags      map[unsafe.Pointer]uint32
	questChoices      [128]MapChoice
	questCount        uint32
	questEntries      [128]QuestMapEntry
	questLast         uint32
	questCycle        uint32
	questSuffix       [5]byte
	randomFn          func(min, max int) int
}

func newDiffHost() *diffMapHost {
	xh := &diffXFerHost{
		scriptByName:  map[string]int32{},
		scriptByIndex: map[int]string{},
	}
	h := &diffMapHost{
		xferHost:         xh,
		xferCodec:        xfer.New(xh),
		cryptOpenRet:     1,
		saveSectionsOK:   true,
		saveStaticRet:    1,
		mapSaveExt:       [5]byte{'.', 'n', 'x', 'z', 0},
		fsFiles:          map[string]*memFile{},
		walls:            map[[2]int32]*server.Wall{},
		wallTileByName:   map[string]byte{"MagicWallSystemUseOnly": 99},
		transFloorIdx:    -1,
		nextAngle:        1,
		nextPoly:         1,
		playersByID:      map[int]*server.Player{},
		tocByType:        map[int]uint16{},
		tocEntriesSet:    map[int]uint16{},
		objTypeIDs:       map[string]int{},
		spriteTypeIDs:    map[string]int{},
		cycleHeaderKinds: map[string]int{},
		validMapFiles:    map[string]bool{},
		mapListFlags:     map[unsafe.Pointer]uint32{},
		questSuffix:      [5]byte{'.', 'm', 'a', 'p', 0},
	}
	return h
}

func (s *diffMapHost) setCF(cf *cryptfile.CryptFile) {
	s.cf = cf
	s.xferHost.cf = cf
}

func (s *diffMapHost) setFlags(f uint32) {
	s.flags = f
	s.xferHost.flags = f
}

func (s *diffMapHost) CryptFile() *cryptfile.CryptFile { return s.cf }
func (s *diffMapHost) XFer() *xfer.Codec               { return s.xferCodec }
func (s *diffMapHost) Calloc(n, size uintptr) unsafe.Pointer {
	s.callocCalls++
	if s.callocFailAt > 0 && s.callocCalls == s.callocFailAt {
		return nil
	}
	total := n * size
	if total == 0 {
		total = 1
	}
	b := make([]byte, total)
	return unsafe.Pointer(&b[0])
}
func (s *diffMapHost) Free(p unsafe.Pointer) { s.freedPtrs = append(s.freedPtrs, p) }

func (s *diffMapHost) CryptOpen(path string, mode, key int) int {
	s.cryptOpenPath, s.cryptOpenMode, s.cryptOpenKey = path, mode, key
	if s.onCryptOpen != nil {
		return s.onCryptOpen(path, mode, key)
	}
	return s.cryptOpenRet
}
func (s *diffMapHost) CryptFlush() int              { return s.cryptFlushRet }
func (s *diffMapHost) CryptWriteChecksumAt(off int) { s.checksumOffs = append(s.checksumOffs, off) }
func (s *diffMapHost) CryptClose()                  { s.cryptCloses++ }
func (s *diffMapHost) CompressNXZ(src, dst string) bool {
	s.compressSrc, s.compressDst = src, dst
	return s.compressRet
}

func (s *diffMapHost) FSRoot() string { return s.fsRoot }
func (s *diffMapHost) FSOpen(path string) FileHandle {
	if s.fsOpenFail {
		return nil
	}
	mf, ok := s.fsFiles[path]
	if !ok {
		return nil
	}
	mf.pos = 0
	mf.closed = false
	return unsafe.Pointer(mf)
}
func (s *diffMapHost) FSOpenText(path string) FileHandle {
	mf, ok := s.fsFiles[path]
	if !ok {
		return nil
	}
	mf.lineIdx = 0
	mf.closed = false
	return unsafe.Pointer(mf)
}
func (s *diffMapHost) FSCreate(path string) FileHandle {
	if s.fsCreateFail {
		return nil
	}
	mf := &memFile{}
	s.fsFiles[path] = mf
	return unsafe.Pointer(mf)
}
func (s *diffMapHost) FSClose(f FileHandle) {
	if f != nil {
		(*memFile)(f).closed = true
	}
}
func (s *diffMapHost) FSRead(f FileHandle, dst unsafe.Pointer, n int) int {
	mf := (*memFile)(f)
	out := unsafe.Slice((*byte)(dst), n)
	k := copy(out, mf.data[mf.pos:])
	mf.pos += k
	return k
}
func (s *diffMapHost) FSWrite(f FileHandle, src unsafe.Pointer, n int) int {
	mf := (*memFile)(f)
	in := unsafe.Slice((*byte)(src), n)
	mf.data = append(mf.data, in...)
	return n
}
func (s *diffMapHost) FSFileSize(f FileHandle) int {
	return len((*memFile)(f).data)
}
func (s *diffMapHost) FSGets(f FileHandle, dst []byte) bool {
	mf := (*memFile)(f)
	if mf.lineIdx >= len(mf.lines) {
		return false
	}
	line := mf.lines[mf.lineIdx]
	mf.lineIdx++
	if line == "\x00FAIL" {
		return false
	}
	copyZeroSlice(dst, line)
	return true
}
func (s *diffMapHost) FSEOF(f FileHandle) bool {
	mf := (*memFile)(f)
	return mf.lineIdx >= len(mf.lines)
}

func (s *diffMapHost) HasGameFlag(flag uint32) bool        { return (s.flags & flag) != 0 }
func (s *diffMapHost) GameFlags() uint32                   { return s.flags }
func (s *diffMapHost) MapWallFlags() int32                 { return s.wallFlags }
func (s *diffMapHost) MapWallSize() Int2                   { return s.wallSize }
func (s *diffMapHost) SetMapWallSize(sz Int2)              { s.wallSize = sz }
func (s *diffMapHost) MapName() string                     { return s.mapName }
func (s *diffMapHost) CurrentMapFilename() string          { return s.curMapFilename }
func (s *diffMapHost) MapInfoPtr(off uintptr) unsafe.Pointer { return unsafe.Pointer(&s.mapInfo[off]) }
func (s *diffMapHost) LegacyMapInfoDefaults() (byte, byte) { return s.legacyDefaults[0], s.legacyDefaults[1] }
func (s *diffMapHost) MapIntroBufPtr() *unsafe.Pointer     { return &s.introBuf }
func (s *diffMapHost) SaveMapSections() bool               { return s.saveSectionsOK }
func (s *diffMapHost) MapSaveSetupWalls()                  { s.saveSetupCalls++ }
func (s *diffMapHost) MapSaveFinishWalls()                 { s.saveFinCalls++ }
func (s *diffMapHost) SaveStaticDrawablesLoop() int        { return s.saveStaticRet }
func (s *diffMapHost) MapSaveExt() [5]byte                 { return s.mapSaveExt }

func (s *diffMapHost) addWall(w *server.Wall) *server.Wall {
	key := [2]int32{int32(w.X5), int32(w.Y6)}
	if _, exists := s.walls[key]; !exists {
		s.wallOrder = append(s.wallOrder, w)
	}
	s.walls[key] = w
	return w
}
func (s *diffMapHost) GetWallAtGrid(x, y int32) *server.Wall {
	return s.walls[[2]int32{x, y}]
}
func (s *diffMapHost) CreateWallAtGrid(x, y int32) *server.Wall {
	if s.createWallFail {
		return nil
	}
	w := &server.Wall{X5: byte(x), Y6: byte(y)}
	return s.addWall(w)
}
func (s *diffMapHost) WallCombineDir(existing, incoming byte) byte {
	if s.wallCombineFn != nil {
		return s.wallCombineFn(existing, incoming)
	}
	return existing | incoming
}
func (s *diffMapHost) WallMaxVariation(tile, dir, kind int) byte {
	if s.wallMaxVariFn != nil {
		return s.wallMaxVariFn(tile, dir, kind)
	}
	return 4
}
func (s *diffMapHost) WallHPByTile(tile int) byte {
	if s.wallHPFn != nil {
		return s.wallHPFn(tile)
	}
	return byte(10 + tile)
}
func (s *diffMapHost) WallTileByName(name string) byte { return s.wallTileByName[name] }
func (s *diffMapHost) WallSprite(tile, dir, vari, flags int) uintptr {
	if s.wallSpriteFn != nil {
		return s.wallSpriteFn(tile, dir, vari, flags)
	}
	return 1
}
func (s *diffMapHost) WallForeach(fn func(w *server.Wall)) {
	for _, w := range s.wallOrder {
		fn(w)
	}
}
func (s *diffMapHost) WallSecretBlock(sec *server.SecretWallData) {
	s.secretBlocks = append(s.secretBlocks, sec)
}
func (s *diffMapHost) WallSecretFree(p unsafe.Pointer) {
	s.secretFreed = append(s.secretFreed, p)
}
func (s *diffMapHost) WallBreakableListAdd(p unsafe.Pointer) {
	s.breakableAdded = append(s.breakableAdded, p)
}
func (s *diffMapHost) WallWindowCountPtr() *uint16   { return &s.winCnt }
func (s *diffMapHost) WallDestructCountPtr() *uint16 { return &s.destrCnt }
func (s *diffMapHost) WallDestructSeqPtr() *uint32   { return &s.destrSeq }
func (s *diffMapHost) WallSecretCountPtr() *uint16   { return &s.secCnt }
func (s *diffMapHost) WallSecretSeqPtr() *uint32     { return &s.secSeq }
func (s *diffMapHost) WallBoundsMinMaxPtrs() (minX, minY, maxX, maxY *int32) {
	return &s.minX, &s.minY, &s.maxX, &s.maxY
}
func (s *diffMapHost) WallMagicTilePtr() *byte                 { return &s.magicTile }
func (s *diffMapHost) WallSaveMinXYPtrs() (minX, minY *uint32) { return &s.saveMinX, &s.saveMinY }

func (s *diffMapHost) FloorGridCap() int                   { return len(s.cells) }
func (s *diffMapHost) FloorCellAt(x, y int) *FloorCell     { return &s.cells[x][y] }
func (s *diffMapHost) TileFreeListPtr() *unsafe.Pointer    { return &s.tileFreeList }
func (s *diffMapHost) TileDefCount() int                   { return len(s.tileDefs) }
func (s *diffMapHost) TileDefName(idx int) string          { return s.tileDefs[idx] }
func (s *diffMapHost) TransparentFloorIdxPtr() *int32      { return &s.transFloorIdx }
func (s *diffMapHost) TileInitDataSnapshot() [72]byte      { return s.tileInitSnap }
func (s *diffMapHost) TileInitDataRestore(snap *[72]byte)  { s.tileInitRest = append(s.tileInitRest, *snap) }
func (s *diffMapHost) TileCheckImage(v int)                { s.curImg = v }
func (s *diffMapHost) TileCheckImageVari(v int)            { s.curVari = v }
func (s *diffMapHost) TileSetMode(v int)                   { s.curMode = v }
func (s *diffMapHost) TilePaintAt(x, y float32) {
	s.paints = append(s.paints, recordedPaint{x: x, y: y, img: s.curImg, vari: s.curVari, mode: s.curMode})
}
func (s *diffMapHost) TileCheckByte3(v int) { s.curB3 = v }
func (s *diffMapHost) TileCheckByte4(v int) { s.curB4 = v }
func (s *diffMapHost) TilePaintSubtileAt(x, y float32) {
	s.paints = append(s.paints, recordedPaint{subtile: true, x: x, y: y, img: s.curImg, vari: s.curVari, b3: s.curB3, b4: s.curB4})
}

func (s *diffMapHost) PendingTilesHeadPtr() **PendingTileItem   { return &s.pendingTiles }
func (s *diffMapHost) PendingTilesCountPtr() *uint32            { return &s.pendingTileN }
func (s *diffMapHost) PendingWallsHeadPtr() **DblLinkedList     { return &s.pendingWalls }
func (s *diffMapHost) PendingWaypointsHeadPtr() **DblLinkedList { return &s.pendingWps }
func (s *diffMapHost) PendingObjectsHeadPtr() **DblLinkedList   { return &s.pendingObjs }
func (s *diffMapHost) WallMergeCombineEnabled() bool            { return s.wallMergeCombine }
func (s *diffMapHost) AllocPendingWaypointNode() *server.Waypoint {
	if s.allocWpNodeFail {
		return nil
	}
	return &server.Waypoint{}
}
func (s *diffMapHost) RegisterMergedWaypoint(wp *server.Waypoint) {
	s.mergedWaypoints = append(s.mergedWaypoints, wp)
}

func (s *diffMapHost) PolygonVertices() *[1024]PolygonVertex    { return &s.verts }
func (s *diffMapHost) MapPolygons() *[256]MapPolygon            { return &s.polys }
func (s *diffMapHost) PolygonNextAnglePtr() *uint32             { return &s.nextAngle }
func (s *diffMapHost) PolygonNextIdxPtr() *uint32               { return &s.nextPoly }
func (s *diffMapHost) PolygonRemapHeadPtr() **PolygonPointRemap { return &s.remapHead }
func (s *diffMapHost) PolygonDraftIndices() *[256]uint32        { return &s.draftIDs }
func (s *diffMapHost) PolygonDraftCountPtr() *uint16            { return &s.draftCnt }
func (s *diffMapHost) PolygonOwnedFlagPtr() *uint32             { return &s.ownedFlag }
func (s *diffMapHost) PolygonRayCounterPtr() *uint32            { return &s.rayCounter }
func (s *diffMapHost) PolygonSavedDefaults() (unsafe.Pointer, *[3]byte, *byte) {
	return unsafe.Pointer(&s.defName[0]), &s.defColors, &s.defRegion
}

// SegmentIntersects implements exact 2D segment intersection with vertex tie-breaking
// invariant to edge orientation (required by PointInPolygon's alternating endpoint loop).
func (s *diffMapHost) SegmentIntersects(a, b *Int4) bool {
	ax1, ay1, ax2, ay2 := float64(a.MinX), float64(a.MinY), float64(a.MaxX), float64(a.MaxY)
	bx1, by1, bx2, by2 := float64(b.MinX), float64(b.MinY), float64(b.MaxX), float64(b.MaxY)
	dx1, dy1 := ax2-ax1, ay2-ay1
	// Signed cross products of b's endpoints relative to ray a.
	c1 := dx1*(by1-ay1) - dy1*(bx1-ax1)
	c2 := dx1*(by2-ay1) - dy1*(bx2-ax1)
	// Half-open side test: exactly one endpoint strictly below the line (c < 0).
	if (c1 < 0) == (c2 < 0) {
		return false
	}
	// Intersection parameter along a: b(u) where c1 + u*(c2-c1) = 0 => u = c1 / (c1 - c2).
	u := c1 / (c1 - c2)
	ix := bx1 + u*(bx2-bx1)
	iy := by1 + u*(by2-by1)
	var t float64
	if math.Abs(dx1) >= math.Abs(dy1) {
		if dx1 == 0 {
			return false
		}
		t = (ix - ax1) / dx1
	} else {
		t = (iy - ay1) / dy1
	}
	return t >= 0 && t <= 1
}

// PointNearSegment computes Euclidean distance from pt to segment seg and checks <= dist.
func (s *diffMapHost) PointNearSegment(pt *Int2, seg *Int4, dist float32) bool {
	px, py := float64(pt.X), float64(pt.Y)
	x1, y1, x2, y2 := float64(seg.MinX), float64(seg.MinY), float64(seg.MaxX), float64(seg.MaxY)
	dx, dy := x2-x1, y2-y1
	lenSq := dx*dx + dy*dy
	var t float64
	if lenSq > 0 {
		t = ((px-x1)*dx + (py-y1)*dy) / lenSq
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
	}
	cx, cy := x1+t*dx, y1+t*dy
	d := math.Hypot(px-cx, py-cy)
	return d <= float64(dist)
}

func (s *diffMapHost) SetSecretCount(n int)              { s.secretCount = n }
func (s *diffMapHost) SetAmbientColor(rgb *[3]int32)     { s.setAmbient = *rgb }
func (s *diffMapHost) GetAmbientColor() *[3]uint32       { return &s.ambient }
func (s *diffMapHost) SetClientLightColor(rgb *[3]uint32) {
	s.clientLight = *rgb
	s.clientLightSet = true
}
func (s *diffMapHost) SetClientLightRGB(r, g, b int) {
	s.clientLightRGB = [3]int{r, g, b}
	s.clientRGBCalls++
}
func (s *diffMapHost) HostDrawableNetCode() (uint32, bool) { return s.hostNetCode, s.hostNetOK }
func (s *diffMapHost) CameraCoords() (cur, prev Int2)      { return s.camCur, s.camPrev }
func (s *diffMapHost) PlayerByID(id int) *server.Player    { return s.playersByID[id] }
func (s *diffMapHost) FirstPlayerUnit() *server.Object {
	if len(s.playerUnits) == 0 {
		return nil
	}
	return s.playerUnits[0]
}
func (s *diffMapHost) NextPlayerUnit(u *server.Object) *server.Object {
	for i, cur := range s.playerUnits {
		if cur == u && i+1 < len(s.playerUnits) {
			return s.playerUnits[i+1]
		}
	}
	return nil
}
func (s *diffMapHost) CallScriptEvent(cb *server.ScriptCallback, obj *server.Object, arg int) {
	s.scriptCalls = append(s.scriptCalls, recordedScriptCall{cb: cb, obj: obj, arg: arg})
}
func (s *diffMapHost) QuestSecretFoundAward(obj *server.Object) {
	s.secretAwards = append(s.secretAwards, obj)
}
func (s *diffMapHost) NotifyPlayerMsg(obj *server.Object, msg string) {
	s.notifyMsgs = append(s.notifyMsgs, msg)
}
func (s *diffMapHost) PlayAudio(id int, obj *server.Object) {
	s.audioPlays = append(s.audioPlays, id)
}
func (s *diffMapHost) InformTextMsg(playerInd int, code int, val uint32) {
	s.informMsgs = append(s.informMsgs, recordedInformMsg{playerInd: playerInd, code: code, val: val})
}

func (s *diffMapHost) TOCClear()                          { s.tocCleared++ }
func (s *diffMapHost) TOCBuild()                          { s.tocBuilt++ }
func (s *diffMapHost) TOCCount() uint16                   { return uint16(len(s.tocByType)) }
func (s *diffMapHost) TOCGetIDByType(typeInd int) uint16  { return s.tocByType[typeInd] }
func (s *diffMapHost) TOCSetEntry(typeInd int, tocID uint16) {
	s.tocEntriesSet[typeInd] = tocID
}
func (s *diffMapHost) UnitDefCount() int                   { return len(s.unitNames) }
func (s *diffMapHost) UnitNameByTypeInd(typeInd int) string { return s.unitNames[typeInd] }
func (s *diffMapHost) ObjectTypeIDByName(name string) int  { return s.objTypeIDs[name] }
func (s *diffMapHost) SpriteTypeIDByName(name string) int  { return s.spriteTypeIDs[name] }
func (s *diffMapHost) FirstMapGroup() *server.MapGroup {
	if len(s.mapGroups) == 0 {
		return nil
	}
	return s.mapGroups[0]
}
func (s *diffMapHost) NextMapGroup(g *server.MapGroup) *server.MapGroup {
	for i, cur := range s.mapGroups {
		if cur == g && i+1 < len(s.mapGroups) {
			return s.mapGroups[i+1]
		}
	}
	return nil
}
func (s *diffMapHost) AddMapGroup(name string, id uint32, typ byte) {
	s.addedGroups = append(s.addedGroups, recordedGroup{name: name, id: id, typ: typ})
}
func (s *diffMapHost) AddMapGroupItem(vals *[2]uint32, id uint32) {
	s.addedGrpItems = append(s.addedGrpItems, recordedGroupItem{vals: *vals, id: id})
}
func (s *diffMapHost) AddPendingMapGroup(name string, id uint32, typ byte) {
	s.pendGroups = append(s.pendGroups, recordedGroup{name: name, id: id, typ: typ})
}
func (s *diffMapHost) AddPendingMapGroupItem(vals *[2]uint32, id uint32) {
	s.pendGrpItems = append(s.pendGrpItems, recordedGroupItem{vals: *vals, id: id})
}
func (s *diffMapHost) FirstWaypoint() *server.Waypoint {
	if len(s.waypoints) == 0 {
		return nil
	}
	return s.waypoints[0]
}
func (s *diffMapHost) NextWaypoint(wp *server.Waypoint) *server.Waypoint {
	for i, cur := range s.waypoints {
		if cur == wp && i+1 < len(s.waypoints) {
			return s.waypoints[i+1]
		}
	}
	return nil
}
func (s *diffMapHost) NewWaypoint(ind int32, x, y float32) *server.Waypoint {
	if s.newWpFail {
		return nil
	}
	wp := &server.Waypoint{Index: uint32(ind)}
	wp.PosVec.X = x
	wp.PosVec.Y = y
	s.waypoints = append(s.waypoints, wp)
	return wp
}
func (s *diffMapHost) DefaultWaypointNameByte() byte { return s.defWpNameByte }

func (s *diffMapHost) MapCyclePathBuf() []byte            { return s.cyclePathBuf[:] }
func (s *diffMapHost) MapCycleCounts() *[6]uint32         { return &s.cycleCounts }
func (s *diffMapHost) MapCycleIndices() *[6]uint32        { return &s.cycleIndices }
func (s *diffMapHost) MapCycleEntryBuf(kind, idx int) []byte {
	return s.cycleEntries[kind][idx][:]
}
func (s *diffMapHost) MapCycleFallbackFlagPtr() *uint32 { return &s.cycleFallbackFlag }
func (s *diffMapHost) TrimMapCycleLine(buf []byte) {
	trimmed := strings.TrimSpace(goStringSlice(buf))
	copyZeroSlice(buf, trimmed)
}
func (s *diffMapHost) MapCycleKindFromHeader(line string) int {
	if k, ok := s.cycleHeaderKinds[line]; ok {
		return k
	}
	return -1
}
func (s *diffMapHost) MapCycleFlagForKind(kind int) uint32         { return s.cycleKindFlags[kind] }
func (s *diffMapHost) MapCycleKindFromGameFlags(flags uint32) int  { return s.cycleFlagKind }
func (s *diffMapHost) CheckMapFile(name string) bool               { return s.validMapFiles[name] }
func (s *diffMapHost) MapTypeFlagsFromInfo() uint32                { return s.mapTypeInfoFlags }
func (s *diffMapHost) MapListEntries() []MapListEntry              { return s.mapListEntries }
func (s *diffMapHost) MapListEntryFlags(ptr unsafe.Pointer) uint32 { return s.mapListFlags[ptr] }
func (s *diffMapHost) QuestChoices() *[128]MapChoice               { return &s.questChoices }
func (s *diffMapHost) QuestChoicesCountPtr() *uint32               { return &s.questCount }
func (s *diffMapHost) QuestMapEntries() *[128]QuestMapEntry        { return &s.questEntries }
func (s *diffMapHost) QuestLastMapIndex() uint32                   { return s.questLast }
func (s *diffMapHost) QuestMapCycleCounter() uint32                { return s.questCycle }
func (s *diffMapHost) QuestMapSuffix() [5]byte                     { return s.questSuffix }
func (s *diffMapHost) RandomInt(min, max int) int {
	if s.randomFn != nil {
		return s.randomFn(min, max)
	}
	return min
}

// Helpers for creating plain (key=-1) cryptfile streams for testing.
func openWriteCF(t *testing.T, dir, name string) (*cryptfile.CryptFile, string) {
	t.Helper()
	path := filepath.Join(dir, name)
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatalf("open write %s: %v", name, err)
	}
	return cf, path
}

func openReadCF(t *testing.T, path string) *cryptfile.CryptFile {
	t.Helper()
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatalf("open read %s: %v", path, err)
	}
	return cf
}

func writeRawCF(t *testing.T, dir, name string, data []byte) *cryptfile.CryptFile {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write raw %s: %v", name, err)
	}
	return openReadCF(t, path)
}

func appendU16(b []byte, v uint16) []byte { return binary.LittleEndian.AppendUint16(b, v) }
func appendU32(b []byte, v uint32) []byte { return binary.LittleEndian.AppendUint32(b, v) }
func appendF32(b []byte, v float32) []byte {
	return binary.LittleEndian.AppendUint32(b, math.Float32bits(v))
}

func makeSquarePoly(h *diffMapHost, m *MapIO, x0, y0, x1, y1 float32, region byte) *MapPolygon {
	v1 := m.SetVertex(math.Float32bits(x0), math.Float32bits(y0), m.AllocVertexIdx(), 0)
	v2 := m.SetVertex(math.Float32bits(x1), math.Float32bits(y0), m.AllocVertexIdx(), 0)
	v3 := m.SetVertex(math.Float32bits(x1), math.Float32bits(y1), m.AllocVertexIdx(), 0)
	v4 := m.SetVertex(math.Float32bits(x0), math.Float32bits(y1), m.AllocVertexIdx(), 0)
	p := m.NewPolygon()
	ids := (*uint32)(h.Calloc(4, 4))
	p.Indices = ids
	p.Count = 4
	copy(p.IndicesSlice(), []uint32{v1.ID, v2.ID, v3.ID, v4.ID})
	p.Region = region
	p.Enter.Func = -1
	p.Exit.Func = -1
	p.UpdateBounds(h.verts[:])
	return p
}
