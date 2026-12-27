package mapgen

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// StepResult is returned by Generator.Step.
type StepResult int32

const (
	StepFatal StepResult = 0
	StepOK    StepResult = 1
	StepRetry StepResult = 2
)

// ownedState holds standalone storage when Generator is constructed without LegacyState.
type ownedState struct {
	theme              Theme
	randMapName        [256]byte
	savedObjects       uint32
	startRoomList      uint32
	rootRoom           uint32
	tempItemTemplate   uint32
	gridRowsPtr        uint32
	gridHalfSize       uint32
	gridSize           uint32
	scratchBuffer      uint32
	topRoom            uint32
	progressNow        uint32
	progressLast       uint32
	progressSeq        uint32
	farthestRoom       uint32
	longestDistBits    uint32
	distSortedHead     uint32
	prefabOrder        [5]uint32
	prefabCursor       uint32
	prefabPoints       [10]float32
	prefabPtSync       [4]uint32
	prefabSlotCount    uint32
	exitMarkerIDs      [4]uint32
	prefabNamesPtr     uint32
	prefabNamesCount   uint32
	lastWaypoint       uint32
	wallFixCount       uint32
	wallFixOverflow    uint32
	wallFixStack       [500]WallFixEntry
	themeLineNum       uint32
	themeWordBuf       [256]byte
	prefabTablePtr     uint32
	prefabTableCount   uint32
	prefabFileHandle   FileHandle
	prefabPathBuf      unsafe.Pointer
	prefabPathBuf2     unsafe.Pointer
	prefabLoadedID     uint32
	prefabApplied      uint32
	prefabObjList      unsafe.Pointer
	prefabHasScript    uint32
	prefabScriptIdx    uint32
	prefabCurrentID    uint32
	prefabCorners      MapCorners
	prefabOriginX      int32
	prefabOriginY      int32
	prefabWallW        uint32
	prefabWallH        uint32
	prefabWallWf       float32
	prefabWallHf       float32
	prefabMergedFlag   uint32
	prefabField1599572 int32
	scriptMergeCount   uint32
	scriptSrcPath      [2048]byte
	scriptTmpPathA     [2048]byte
	scriptTmpPathB     [2048]byte
	dataDirPath        [2048]byte
	initTicks          uint64
	tileImage          uint32
	tileSubImage       uint32
	wallTile           uint32
	wallDir            uint32
	wallVariation      uint32
	waypointFlags      uint8
	waypointAutoLink   uint32
	tileVariation      uint32
	tileBlendMode      uint32
	edgeTile           uint32
	edgeVariation      uint32
	autoRebuildWalls   uint32
	wallMergeMode      uint32
	wallAutoVar        uint32
	currentObjTypeID   uint32
	nextObjectExtent   uint32
	hallConnectCount   uint32
	hallConnectRooms   [3]uint32
	progressInterval   uint32
	floatEpsilon       float64
	modChances         [4]uint32
	oppDirTable        [4]uint32
	turnLeftKinds      [6]uint32
	turnRightKinds     [6]uint32
	skeletonKinds      [4]int32
	wallVertexDirs     [16]uint32
	prefabFlagLetters  [32]byte
}

// Generator orchestrates procedural Nox map generation (Quest / Solo random dungeons).
type Generator struct {
	host  Host
	s     LegacyState
	owned ownedState
}

// New creates a standalone Generator with its own private state.
func New(host Host) *Generator {
	return NewWithLegacyState(host, LegacyState{})
}

// NewWithLegacyState creates a Generator whose state fields bind to non-nil pointers in state
// (used by package legacy for ABI compatibility) and default to private owned fields otherwise.
func NewWithLegacyState(host Host, state LegacyState) *Generator {
	g := &Generator{host: host, s: state}
	g.owned.progressInterval = 250
	g.owned.floatEpsilon = 0.001
	g.owned.modChances = [4]uint32{50, 50, 50, 25}
	g.owned.oppDirTable = [4]uint32{1, 0, 3, 2}
	g.owned.turnLeftKinds = [6]uint32{0, 0, 5, 4, 2, 3}
	g.owned.turnRightKinds = [6]uint32{0, 0, 4, 5, 3, 2}
	g.owned.skeletonKinds = [4]int32{4, 3, 5, 2}
	g.owned.wallVertexDirs = [16]uint32{255, 255, 255, 1, 255, 10, 9, 6, 255, 7, 8, 4, 0, 3, 5, 2}
	copy(g.owned.prefabFlagLetters[:], "NSEWC")
	g.bindDefaults()
	return g
}

func bindPtr[T any](dst **T, fallback *T) {
	if *dst == nil {
		*dst = fallback
	}
}

func (g *Generator) bindDefaults() {
	o := &g.owned
	s := &g.s
	bindPtr(&s.Theme, &o.theme)
	bindPtr(&s.RandMapName, &o.randMapName)
	bindPtr(&s.SavedObjects, &o.savedObjects)
	bindPtr(&s.StartRoomList, &o.startRoomList)
	bindPtr(&s.RootRoom, &o.rootRoom)
	bindPtr(&s.TempItemTemplate, &o.tempItemTemplate)
	bindPtr(&s.GridRowsPtr, &o.gridRowsPtr)
	bindPtr(&s.GridHalfSize, &o.gridHalfSize)
	bindPtr(&s.GridSize, &o.gridSize)
	bindPtr(&s.ScratchBuffer, &o.scratchBuffer)
	bindPtr(&s.TopRoom, &o.topRoom)
	bindPtr(&s.ProgressNow, &o.progressNow)
	bindPtr(&s.ProgressLast, &o.progressLast)
	bindPtr(&s.ProgressSeq, &o.progressSeq)
	bindPtr(&s.FarthestRoom, &o.farthestRoom)
	bindPtr(&s.LongestDistBits, &o.longestDistBits)
	bindPtr(&s.DistSortedHead, &o.distSortedHead)
	bindPtr(&s.PrefabOrder, &o.prefabOrder)
	bindPtr(&s.PrefabCursor, &o.prefabCursor)
	bindPtr(&s.PrefabPoints, &o.prefabPoints)
	for i := range s.PrefabPtSync {
		bindPtr(&s.PrefabPtSync[i], &o.prefabPtSync[i])
	}
	bindPtr(&s.PrefabSlotCount, &o.prefabSlotCount)
	for i := range s.ExitMarkerIDs {
		bindPtr(&s.ExitMarkerIDs[i], &o.exitMarkerIDs[i])
	}
	bindPtr(&s.PrefabNamesPtr, &o.prefabNamesPtr)
	bindPtr(&s.PrefabNamesCount, &o.prefabNamesCount)
	bindPtr(&s.LastWaypoint, &o.lastWaypoint)
	bindPtr(&s.WallFixCount, &o.wallFixCount)
	bindPtr(&s.WallFixOverflow, &o.wallFixOverflow)
	bindPtr(&s.WallFixStack, &o.wallFixStack)
	bindPtr(&s.ThemeLineNum, &o.themeLineNum)
	bindPtr(&s.ThemeWordBuf, &o.themeWordBuf)
	bindPtr(&s.PrefabTablePtr, &o.prefabTablePtr)
	bindPtr(&s.PrefabTableCount, &o.prefabTableCount)
	bindPtr(&s.PrefabFileHandle, &o.prefabFileHandle)
	bindPtr(&s.PrefabPathBuf, &o.prefabPathBuf)
	bindPtr(&s.PrefabPathBuf2, &o.prefabPathBuf2)
	bindPtr(&s.PrefabLoadedID, &o.prefabLoadedID)
	bindPtr(&s.PrefabApplied, &o.prefabApplied)
	bindPtr(&s.PrefabObjList, &o.prefabObjList)
	bindPtr(&s.PrefabHasScript, &o.prefabHasScript)
	bindPtr(&s.PrefabScriptIdx, &o.prefabScriptIdx)
	bindPtr(&s.PrefabCurrentID, &o.prefabCurrentID)
	bindPtr(&s.PrefabCorners, &o.prefabCorners)
	bindPtr(&s.PrefabOriginX, &o.prefabOriginX)
	bindPtr(&s.PrefabOriginY, &o.prefabOriginY)
	bindPtr(&s.PrefabWallW, &o.prefabWallW)
	bindPtr(&s.PrefabWallH, &o.prefabWallH)
	bindPtr(&s.PrefabWallWf, &o.prefabWallWf)
	bindPtr(&s.PrefabWallHf, &o.prefabWallHf)
	bindPtr(&s.PrefabMergedFlag, &o.prefabMergedFlag)
	bindPtr(&s.PrefabField1599572, &o.prefabField1599572)
	bindPtr(&s.ScriptMergeCount, &o.scriptMergeCount)
	bindPtr(&s.ScriptSrcPath, &o.scriptSrcPath)
	bindPtr(&s.ScriptTmpPathA, &o.scriptTmpPathA)
	bindPtr(&s.ScriptTmpPathB, &o.scriptTmpPathB)
	bindPtr(&s.DataDirPath, &o.dataDirPath)
	bindPtr(&s.InitTicks, &o.initTicks)
	bindPtr(&s.TileImage, &o.tileImage)
	bindPtr(&s.TileSubImage, &o.tileSubImage)
	bindPtr(&s.WallTile, &o.wallTile)
	bindPtr(&s.WallDir, &o.wallDir)
	bindPtr(&s.WallVariation, &o.wallVariation)
	bindPtr(&s.WaypointFlags, &o.waypointFlags)
	bindPtr(&s.WaypointAutoLink, &o.waypointAutoLink)
	bindPtr(&s.TileVariation, &o.tileVariation)
	bindPtr(&s.TileBlendMode, &o.tileBlendMode)
	bindPtr(&s.EdgeTile, &o.edgeTile)
	bindPtr(&s.EdgeVariation, &o.edgeVariation)
	bindPtr(&s.AutoRebuildWalls, &o.autoRebuildWalls)
	bindPtr(&s.WallMergeMode, &o.wallMergeMode)
	bindPtr(&s.WallAutoVar, &o.wallAutoVar)
	bindPtr(&s.CurrentObjTypeID, &o.currentObjTypeID)
	bindPtr(&s.NextObjectExtent, &o.nextObjectExtent)
	bindPtr(&s.HallConnectCount, &o.hallConnectCount)
	bindPtr(&s.HallConnectRooms, &o.hallConnectRooms)
	bindPtr(&s.HallConnectRoom1, &o.hallConnectRooms[1])
	bindPtr(&s.ProgressInterval, &o.progressInterval)
	bindPtr(&s.FloatEpsilon, &o.floatEpsilon)
	bindPtr(&s.ModChances, &o.modChances)
	bindPtr(&s.OppDirTable, &o.oppDirTable)
	bindPtr(&s.TurnLeftKinds, &o.turnLeftKinds)
	bindPtr(&s.TurnRightKinds, &o.turnRightKinds)
	bindPtr(&s.SkeletonKinds, &o.skeletonKinds)
	bindPtr(&s.WallVertexDirs, &o.wallVertexDirs)
	bindPtr(&s.PrefabFlagLetters, &o.prefabFlagLetters)
}

func allocStruct[T any](h Host) *T {
	var zero T
	return (*T)(h.Calloc(1, unsafe.Sizeof(zero)))
}

func u32Ptr(v uint32) unsafe.Pointer {
	return unsafe.Pointer(uintptr(v))
}

func intPtr(v int32) unsafe.Pointer {
	return unsafe.Pointer(uintptr(uint32(v)))
}

func ptrU32(p unsafe.Pointer) uint32 {
	return uint32(uintptr(p))
}

func bool2int(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

func cStrFromSlice(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

func copyCStr(dst []byte, s string) {
	if len(dst) == 0 {
		return
	}
	n := copy(dst[:len(dst)-1], s)
	dst[n] = 0
}

func copyCStrBytes(dst, src []byte) {
	copyCStr(dst, cStrFromSlice(src))
}

func catoi(s string) int32 {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '\v' || s[i] == '\f') {
		i++
	}
	if i >= len(s) {
		return 0
	}
	sign := int64(1)
	if s[i] == '+' {
		i++
	} else if s[i] == '-' {
		sign = -1
		i++
	}
	var val int64
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		val = val*10 + int64(s[i]-'0')
		i++
	}
	return int32(sign * val)
}

func catof(s string) float64 {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '\v' || s[i] == '\f') {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := false
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		digits = true
		i++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			digits = true
			i++
		}
	}
	if !digits {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		expDigits := false
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			expDigits = true
			j++
		}
		if expDigits {
			i = j
		}
	}
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		if math.IsInf(v, 0) {
			return v
		}
		return 0
	}
	return v
}

// FillMapInfo populates a server.MapInfo with standard generated-map metadata.
func (g *Generator) FillMapInfo(info *server.MapInfo) {
	ver, f592 := g.host.MapInfoVersion()
	FillMapInfoWithVersion(info, ver, f592)
}

// FillMapInfoWithVersion populates a server.MapInfo without requiring a Host.
func FillMapInfoWithVersion(info *server.MapInfo, version uint16, field592 uint32) {
	alloc.StrCopy(info.Summary[:], "Generated Map")
	alloc.StrCopy(info.Description[:64], "Generated Map")
	info.Version = version
	info.Field592 = field592
	alloc.StrCopy(info.Author[:], "http://www.westwood.com")
	alloc.StrCopy(info.Email[:], "http://www.westwood.com")
	alloc.StrCopy(info.URL[:], "http://www.westwood.com")
	alloc.StrCopy(info.Field976[:], "Generated Map")
	alloc.StrCopy(info.Copyright[:], "Westwood Studios")
	alloc.StrCopy(info.Date[:], time.Now().Format("Mon, Jan 2 2006"))
	info.Flags = 3
}

// Generate runs the complete procedural map generation lifecycle (Init -> SetTheme -> Run -> Close).
// If theme is empty, the previously configured theme (or map debug "theme") is used.
func (g *Generator) Generate(dataDir, theme string) error {
	if err := g.Init(dataDir); err != nil {
		return err
	}
	defer g.Close()
	if theme != "" {
		g.SetTheme(theme)
	}
	return g.Run()
}

// Init prepares mapgen workspace paths and loads the prefab catalog (sub_4D39F0).
func (g *Generator) Init(dataDir string) error {
	if g.InitRaw(dataDir, dataDir != "") == 0 {
		return errors.New("mapgen: init failed")
	}
	return nil
}

// InitRaw matches sub_4D39F0(a3), including the a3 == nil branch.
func (g *Generator) InitRaw(dataDir string, hasDir bool) int32 {
	*g.s.InitTicks = g.host.Ticks()
	// Zero the 0x48-byte editor brush block when bound to legacy memmap.
	*g.s.TileImage = 0
	*g.s.TileSubImage = 0
	*g.s.TileVariation = 0
	*g.s.EdgeTile = 255
	*g.s.TileBlendMode = 0
	*g.s.EdgeVariation = 0
	*g.s.AutoRebuildWalls = 1
	*g.s.WallMergeMode = 1
	*g.s.WallAutoVar = 1
	*g.s.WallTile = 0
	*g.s.WallDir = 0
	*g.s.WallVariation = 0
	*g.s.CurrentObjTypeID = 0
	*g.s.NextObjectExtent = 1
	*g.s.PrefabCurrentID = 0xFFFFFFFF
	*g.s.WaypointFlags = 2
	*g.s.WaypointAutoLink = 0
	g.ResetLastWaypoint()

	if hasDir {
		copyCStr(g.s.DataDirPath[:], dataDir)
		copyCStr(g.s.ScriptTmpPathA[:], dataDir+`\temp.obj`)
		copyCStr(g.s.ScriptTmpPathB[:], dataDir+`\blend.obj`)
		g.host.FSRemove(cStrFromSlice(g.s.ScriptTmpPathA[:]))
		g.host.FSRemove(cStrFromSlice(g.s.ScriptTmpPathB[:]))
	} else {
		g.s.DataDirPath[0] = 0
		g.s.ScriptTmpPathA[0] = 0
		g.s.ScriptTmpPathB[0] = 0
	}
	g.host.ResetMap()
	prefabPath := dataDir + `\maps\prefab.map`
	g.SetPrefabPath(prefabPath, true)
	g.SetPrefabPath2(prefabPath, true)
	res := g.LoadPrefabCatalog()
	*g.s.PrefabScriptIdx = 0
	*g.s.ScriptMergeCount = 0
	*g.s.PrefabMergedFlag = 0
	return res
}

// SetTheme sets the active random map / theme name (sub_4D42E0).
func (g *Generator) SetTheme(name string) uint32 {
	n := copy(g.s.RandMapName[:len(g.s.RandMapName)-1], name)
	g.s.RandMapName[n] = 0
	return uint32(n + 1)
}

// Theme returns the active random map / theme name (nox_xxx_getRandMapName_4D4310).
func (g *Generator) Theme() string {
	return cStrFromSlice(g.s.RandMapName[:])
}

// Close releases temporary prefab and waypoint state (sub_4D3C30's mapgen teardown).
func (g *Generator) Close() {
	g.host.FreeMapTemp()
	g.ResetLastWaypoint()
	g.ClosePrefabFile()
}

// RootRoom returns the starting room of the current generation pass (sub_4D42C0).
func (g *Generator) RootRoom() *Room {
	return (*Room)(u32Ptr(*g.s.RootRoom))
}

// Run generates a map (retrying Step up to 100 times) and saves it to disk (nox_xxx_mapGenStart_4D4320).
func (g *Generator) Run() error {
	if g.Start() == 0 {
		return errors.New("mapgen: generation failed")
	}
	return nil
}

// Start mirrors nox_xxx_mapGenStart_4D4320.
func (g *Generator) Start() int32 {
	attempts := 100
	g.host.SwitchLevel(true)
	if !g.host.HasGameFlag(0x400000) {
		g.host.SetGameFlag(0x400000)
		defer g.host.UnsetGameFlag(0x400000)
	}
	saved := g.host.SwapServerObjects(nil)
	*g.s.SavedObjects = ptrU32(unsafe.Pointer(saved))
	defer func() {
		// Clear the generated level before reattaching the original objects.
		g.host.SwitchLevel(true)
		g.host.SwapServerObjects(saved)
		*g.s.SavedObjects = 0
	}()
	if mi := g.host.MapInfo(); mi != nil {
		*mi = server.MapInfo{}
	}
	for {
		v := g.Step()
		if v == StepOK {
			break
		}
		if v != StepFatal {
			attempts--
			if attempts != 0 {
				continue
			}
		}
		return 0
	}
	root := g.host.DataRoot()
	ncObj := fmt.Sprintf(`%s\nc.obj`, root)
	blendObj := fmt.Sprintf(`%s\blend.obj`, root)
	if g.host.FSAccess(ncObj, 0) != -1 {
		if !g.host.FSRemove(ncObj) {
			return 0
		}
	}
	if g.host.FSAccess(blendObj, 0) != -1 {
		if !g.host.FSMove(blendObj, ncObj) {
			return 0
		}
	}
	for obj := g.host.FirstObject(); obj != nil; obj = g.host.NextObject(obj) {
		obj.ScriptIDVal = 0
	}
	if mi := g.host.MapInfo(); mi != nil {
		g.FillMapInfo(mi)
	}
	name := g.Theme()
	dirPath := fmt.Sprintf(`%s\Maps\$%s`, root, name)
	g.host.FSMkdir(dirPath)
	mapPath := fmt.Sprintf(`%s\Maps\$%s\$%s.map`, root, name, name)
	if !g.host.SaveMap(mapPath, true) {
		return 0
	}
	return 1
}

// StartAlt mirrors nox_xxx_mapGenStartAlt_4D5F30.
func (g *Generator) StartAlt() int32 {
	attempts := 100
	if !g.host.HasGameFlag(0x400000) {
		g.host.SetGameFlag(0x400000)
		defer g.host.UnsetGameFlag(0x400000)
	}
	if mi := g.host.MapInfo(); mi != nil {
		*mi = server.MapInfo{}
	}
	for {
		v := g.Step()
		if v == StepOK {
			break
		}
		if v != StepFatal {
			attempts--
			if attempts != 0 {
				continue
			}
		}
		return 0
	}
	root := g.host.DataRoot()
	ncObj := fmt.Sprintf(`%s\nc.obj`, root)
	blendObj := fmt.Sprintf(`%s\blend.obj`, root)
	if !g.host.FSRemove(ncObj) {
		return 0
	}
	if !g.host.FSMove(blendObj, ncObj) {
		return 0
	}
	if mi := g.host.MapInfo(); mi != nil {
		g.FillMapInfo(mi)
	}
	return 1
}

// Step performs one complete procedural generation attempt (nox_xxx_mapGenStep_4D44E0).
func (g *Generator) Step() StepResult {
	*g.s.RootRoom = 0
	g.host.LoadDebugTheme("theme")
	g.SetAutoRebuildWalls(0)
	g.SetWaypointAutoLink(0)
	theme := g.s.Theme
	if g.ReadTheme(theme, g.Theme()) == 0 {
		return StepFatal
	}
	theme.GridRadius = int32(int64(float64(theme.MapSize) * InvCellSize))
	g.SetRngSeed(theme.Seed)
	g.BuildPrefabNames()
	if g.AllocBuffer() == 0 {
		return StepFatal
	}
	if g.AllocGrid(theme) == 0 {
		return StepFatal
	}
	g.MakeSmallRoom(theme)
	res := StepRetry
	if g.PlacePrefabsPhase1(theme) != 0 {
		g.GrowFromStartRooms()
		if g.ConnectPrefabsPhase2(theme) != 0 {
			if g.ApplyPrefabs(theme) == 0 {
				res = StepFatal
				goto cleanup
			}
			root := g.RootRoom()
			g.ComputeRoomDistances(root, nil, 0)
			g.RankRoomsByDistance(root)
			if theme.Decor[3].Head != 0 {
				rad := int32(int64(float64(theme.MapSize) * InvCellSize))
				backdrop := g.MakeRoomStruct(2*rad+1, 2*rad+1)
				origin := float32(float64(-rad) * CellSize)
				pos := types.Pointf{X: origin, Y: origin}
				SetRoomPos(backdrop, &pos)
				for r := g.TopRoom(); r != nil; r = r.Next {
					g.AddRoomObj(backdrop, &r.Pos, r.Size.X, r.Size.Y)
				}
				g.PickBackdropDecor(theme, backdrop)
				g.BuildRoomGeometry(theme, backdrop)
				g.PopulateRoomDecorSets(theme, backdrop)
				g.FreeRoom(backdrop)
			}
			if g.AssignRoomDecors(theme) != 0 {
				for r := g.TopRoom(); r != nil; r = r.Next {
					if IsHall(r) != 0 {
						g.ReportProgress(-100)
						g.BuildRoomGeometry(theme, r)
					}
				}
				for r := g.TopRoom(); r != nil; r = r.Next {
					if IsHall(r) == 0 {
						g.ReportProgress(-100)
						g.BuildRoomGeometry(theme, r)
					}
				}
				g.BuildRoomWaypoints(theme)
				g.PlaceAdjacentDoors()
				g.ConnectRoomWaypoints(theme)
				g.TopRoom()
				g.FinishPopulate(theme)
				res = StepOK
			}
		}
	}
cleanup:
	g.FreeAllRooms()
	g.FreeBuffer()
	g.FreeGrid()
	g.FreeTheme(theme)
	return res
}

// ReportProgress polls input and notifies the host progress UI (nox_xxx_mapGenSetFlags_5235F0).
func (g *Generator) ReportProgress(code int8) {
	if g.host.HasGameFlag(0x200000) {
		return
	}
	now := uint32(g.host.Ticks())
	*g.s.ProgressNow = now
	if *g.s.ProgressLast > now {
		*g.s.ProgressLast = 0
	}
	g.host.PollInput()
	if now-*g.s.ProgressLast > *g.s.ProgressInterval {
		seq := *g.s.ProgressSeq
		pkt := [3]byte{byte(code), byte(seq), byte(seq >> 8)}
		*g.s.ProgressSeq = seq + 1
		g.host.ReportProgress(pkt)
		*g.s.ProgressLast = now
	}
}

func themeTableString(base uintptr, idx int) (string, bool) {
	p := *memmap.PtrPtr(0x587000, base+4*uintptr(idx))
	if p == nil {
		return "", false
	}
	return alloc.GoString((*byte)(p)), true
}

func themeIndex(base uintptr, word string) int {
	for i := 0; ; i++ {
		s, ok := themeTableString(base, i)
		if !ok {
			return -1
		}
		if strings.EqualFold(s, word) {
			return i
		}
	}
}
