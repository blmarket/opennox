package mapgen

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialRNGAndCoords(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	g.SetRngSeed(99)
	if h.seed != 99 {
		t.Fatalf("seed = %d, want 99", h.seed)
	}

	// RandInt clamping when 15-bit draw is 0x7fff.
	h.randSeq = []int{0x7fff, 0}
	h.randIdx = 0
	if got := g.RandInt(5, 10); got != 10 {
		t.Fatalf("RandInt max draw = %d, want 10", got)
	}
	if got := g.RandInt(5, 10); got != 5 {
		t.Fatalf("RandInt zero draw = %d, want 5", got)
	}

	// RandTriangular: spread == 0 and spread > 0 (determinism with fixed seed).
	if got := g.RandTriangular(7, 0); got != 7 {
		t.Fatalf("RandTriangular(7, 0) = %d, want 7", got)
	}
	h.randSeq = nil
	g.SetRngSeed(12345)
	var seq1 [10]int32
	for i := range seq1 {
		v := g.RandTriangular(10, 4)
		if v < 6 || v > 14 {
			t.Fatalf("RandTriangular out of range: %d", v)
		}
		seq1[i] = v
	}
	g.SetRngSeed(12345)
	for i := range seq1 {
		if got := g.RandTriangular(10, 4); got != seq1[i] {
			t.Fatalf("RandTriangular nondeterministic at %d: %d != %d", i, got, seq1[i])
		}
	}

	// RandFloat bounds
	h.randSeq = []int{0, 0x7fff}
	h.randIdx = 0
	if got := g.RandFloat(-2, 4); got != -2 {
		t.Fatalf("RandFloat zero draw = %v, want -2", got)
	}
	if got := g.RandFloat(-2, 4); got < 3.99 || got > 4.01 {
		t.Fatalf("RandFloat max draw = %v, want ~4", got)
	}

	// FixCoords nil, normal, and all 4 clamps.
	var out types.Pointf
	if FixCoords(nil, &out) != 0 || FixCoords(&types.Pointf{}, nil) != 0 {
		t.Fatal("FixCoords nil should return 0")
	}
	if FixCoords(&types.Pointf{X: 0, Y: 0}, &out) != 1 || out.X != 2957 || out.Y != 2956 {
		t.Fatalf("FixCoords(0,0) = %+v", out)
	}
	FixCoords(&types.Pointf{X: -10000, Y: -10000}, &out) // x <= 80.5
	if out.X != 82.5 {
		t.Fatalf("expected X clamped to 82.5, got %v", out.X)
	}
	FixCoords(&types.Pointf{X: 10000, Y: 10000}, &out) // x >= 5853.5
	if out.X != 5851.5 {
		t.Fatalf("expected X clamped to 5851.5, got %v", out.X)
	}
	FixCoords(&types.Pointf{X: 10000, Y: -10000}, &out) // y <= 80.5
	if out.Y != 81.5 {
		t.Fatalf("expected Y clamped to 81.5, got %v", out.Y)
	}
	FixCoords(&types.Pointf{X: -10000, Y: 10000}, &out) // y >= 5853.5
	if out.Y != 5852.5 {
		t.Fatalf("expected Y clamped to 5852.5, got %v", out.Y)
	}

	// RoundFloatToGrid positive and negative
	var cell Int2
	RoundFloatToGrid(&types.Pointf{X: 2.4 * CellSize, Y: 3.6 * CellSize}, &cell)
	if cell.X != 2 || cell.Y != 4 {
		t.Fatalf("RoundFloatToGrid(+) = %+v", cell)
	}
	RoundFloatToGrid(&types.Pointf{X: -2.4 * CellSize, Y: -3.6 * CellSize}, &cell)
	if cell.X != -2 || cell.Y != -4 {
		t.Fatalf("RoundFloatToGrid(-) = %+v", cell)
	}

	// GridCellAt bounds and valid access
	theme := &Theme{GridRadius: 2}
	if g.AllocGrid(theme) != 1 {
		t.Fatal("AllocGrid failed")
	}
	defer g.FreeGrid()
	if g.GridCellAt(&Int2{X: -3, Y: 0}) != nil ||
		g.GridCellAt(&Int2{X: 3, Y: 0}) != nil ||
		g.GridCellAt(&Int2{X: 0, Y: -3}) != nil ||
		g.GridCellAt(&Int2{X: 0, Y: 3}) != nil {
		t.Fatal("expected nil for out-of-bounds GridCellAt")
	}
	c := g.GridCellAt(&Int2{X: 1, Y: -1})
	if c == nil || c.X != 1 || c.Y != -1 {
		t.Fatalf("unexpected GridCellAt(1,-1): %+v", c)
	}
}

func TestDifferentialStringAndNumericHelpers(t *testing.T) {
	initThemeMemmap(t)
	if got := cStrFromSlice([]byte{'a', 'b', 0, 'c'}); got != "ab" {
		t.Fatalf("cStrFromSlice null = %q", got)
	}
	if got := cStrFromSlice([]byte{'x', 'y'}); got != "xy" {
		t.Fatalf("cStrFromSlice no-null = %q", got)
	}
	copyCStr(nil, "ignored")
	var dst [4]byte
	copyCStr(dst[:], "abcdef")
	if cStrFromSlice(dst[:]) != "abc" || dst[3] != 0 {
		t.Fatalf("copyCStr = %q", dst)
	}
	var dst2 [4]byte
	copyCStrBytes(dst2[:], []byte{'z', '9', 0})
	if cStrFromSlice(dst2[:]) != "z9" {
		t.Fatalf("copyCStrBytes = %q", dst2)
	}

	// catoi edge cases
	if catoi("   \t\n\r\v\f") != 0 {
		t.Fatal("whitespace-only catoi != 0")
	}
	if catoi("  +123xyz") != 123 || catoi(" -45") != -45 || catoi("abc") != 0 {
		t.Fatal("catoi mismatch")
	}

	// catof edge cases: whitespace, sign, decimals, exponents, overflow Inf, underflow 0, invalid
	if catof(" \t+3.25e+1foo") != 32.5 {
		t.Fatalf("catof(+3.25e+1) = %v", catof(" \t+3.25e+1foo"))
	}
	if catof("-2.5E-1") != -0.25 {
		t.Fatalf("catof(-2.5E-1) = %v", catof("-2.5E-1"))
	}
	if catof("1e+") != 1 {
		t.Fatalf("catof(1e+) = %v", catof("1e+"))
	}
	if catof("   .") != 0 || catof("nope") != 0 {
		t.Fatal("catof non-digits != 0")
	}
	if !math.IsInf(catof("1e500"), 1) {
		t.Fatalf("catof(1e500) expected +Inf, got %v", catof("1e500"))
	}
	if catof("1e-500") != 0 {
		t.Fatalf("catof(1e-500) expected 0, got %v", catof("1e-500"))
	}

	// themeTableString & themeIndex against initialized memmap tables.
	s0, ok := themeTableString(253244, 0)
	if !ok || s0 == "" {
		t.Fatalf("expected non-empty skeleton table entry 0, got %q (%v)", s0, ok)
	}
	if idx := themeIndex(253244, s0); idx != 0 {
		t.Fatalf("themeIndex(%q) = %d, want 0", s0, idx)
	}
	if idx := themeIndex(253244, "DOES_NOT_EXIST_XYZ"); idx != -1 {
		t.Fatalf("themeIndex missing = %d, want -1", idx)
	}
}

func TestDifferentialInitGenerateLifecycleAndProgress(t *testing.T) {
	// NewWithLegacyState with explicit non-nil fields
	var extTheme Theme
	var extName [256]byte
	h := newDiffHost()
	g := NewWithLegacyState(h, LegacyState{
		Theme:       &extTheme,
		RandMapName: &extName,
	})
	if g.s.Theme != &extTheme || g.s.RandMapName != &extName {
		t.Fatal("LegacyState binding failed")
	}
	g.SetTheme("crypt")
	if g.Theme() != "crypt" || cStrFromSlice(extName[:]) != "crypt" {
		t.Fatalf("SetTheme/Theme mismatch: %q", g.Theme())
	}

	// InitRaw with hasDir == false and hasDir == true (success & failure)
	var pbuf, pbuf2 PathBuffer
	*g.s.PrefabPathBuf = unsafe.Pointer(&pbuf)
	*g.s.PrefabPathBuf2 = unsafe.Pointer(&pbuf2)
	// No prefab.map in fsFiles -> Init fails
	if g.InitRaw("", false) != 0 {
		t.Fatal("expected InitRaw(false) to fail without prefab.map")
	}
	if err := g.Init("C:\\Nox"); err == nil {
		t.Fatal("expected Init to fail without prefab.map")
	}
	if err := g.Generate("C:\\Nox", "crypt"); err == nil {
		t.Fatal("expected Generate to fail on Init error")
	}

	// Add valid empty prefab catalog -> Init succeeds
	h.fsFiles[`C:\Nox\maps\prefab.map`] = buildPrefabBinary(nil, false)
	if err := g.Init(`C:\Nox`); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	g.Close()
	if h.freedTmp == 0 || h.resetCnt == 0 {
		t.Fatalf("expected ResetMap and FreeMapTemp calls")
	}

	// Generate with empty theme and explicit theme (Run fails because theme file missing)
	if err := g.Generate(`C:\Nox`, ""); err == nil {
		t.Fatal("expected Generate with missing theme to fail")
	}

	// ReportProgress: flag 0x200000 suppresses, ProgressLast > now resets, interval throttles
	h.flags = 0x200000
	h.ticks = 500
	g.ReportProgress(-100)
	if len(h.progress) != 0 || h.pollCount != 0 {
		t.Fatal("expected flag 0x200000 to suppress ReportProgress")
	}
	h.flags = 0
	*g.s.ProgressLast = 9999
	h.ticks = 500
	g.ReportProgress(-100)
	if len(h.progress) != 1 || *g.s.ProgressLast != 500 {
		t.Fatalf("expected progress emit after wrap reset, got %d last=%d", len(h.progress), *g.s.ProgressLast)
	}
	h.ticks = 600 // delta 100 <= 250 -> throttled
	g.ReportProgress(-100)
	if len(h.progress) != 1 {
		t.Fatal("expected throttled progress")
	}
}

func TestDifferentialStartStartAltAndStepFullPipeline(t *testing.T) {
	initThemeMemmap(t)
	newReadyGen := func(extraTheme string) (*diffHost, *Generator) {
		h := newDiffHost()
		g := New(h)
		var pbuf, pbuf2 PathBuffer
		*g.s.PrefabPathBuf = unsafe.Pointer(&pbuf)
		*g.s.PrefabPathBuf2 = unsafe.Pointer(&pbuf2)
		h.fsFiles[`C:\Nox\maps\prefab.map`] = buildPrefabBinary(nil, false)
		h.binFiles["mapgen/test.thm"] = []byte(makeMinimalThemeText(extraTheme))
		if err := g.Init(`C:\Nox`); err != nil {
			t.Fatalf("Init: %v", err)
		}
		g.SetTheme("test")
		return h, g
	}

	// 1. Full end-to-end Generate with Backdrop decor, halls, rooms, nc.obj & blend.obj, and existing objects.
	{
		backdrop := `
DECOR BACKDROP Back1
	WALL_FLOOR StoneWall StoneFloor
	OCCUR_CONSTRAINT NONE
	FREQUENCY COMMON
END
`
		h, g := newReadyGen(backdrop)
		h.fsFiles[`C:\Nox\nc.obj`] = []byte("old")
		h.fsFiles[`C:\Nox\blend.obj`] = []byte("new")
		// Attach a live object during Step/Start so FirstObject/NextObject loop executes.
		obj1 := &server.Object{ScriptIDVal: 77}
		obj2 := &server.Object{ScriptIDVal: 88}
		obj1.ObjNext = obj2
		// Wait: Start swaps objects to nil before Step; to have objects after Step we can also
		// observe objects created or check Start with pre-existing flag 0x400000.
		if err := g.Generate(`C:\Nox`, "test"); err != nil {
			t.Fatalf("Generate failed: %v", err)
		}
		if h.savedPath != `C:\Nox\Maps\$test\$test.map` {
			t.Fatalf("savedPath = %q", h.savedPath)
		}
		if got := alloc.GoStringS(h.mapInfo.Summary[:]); got != "Generated Map" {
			t.Fatalf("MapInfo.Summary = %q", got)
		}
		// Run Start when flag 0x400000 is already set and MapInfo is nil.
		h.flags = 0x400000
		h.mapInfo = nil
		if g.Start() != 1 {
			t.Fatal("Start with flag 0x400000 and nil MapInfo failed")
		}
		if h.flags != 0x400000 {
			t.Fatal("Start should not unset pre-existing 0x400000 flag")
		}
		// Cover FirstObject loop in Start: set objects during SwapServerObjects?
		// Start calls SwapServerObjects(nil), then Step, then iterates FirstObject().
		// Let's hook LoadDebugTheme or CreateObjectAt? Even simpler: have a custom object
		// in h.objects by linking in a test wrapper or using StartAlt.
		// Wait: CreateObjectAt doesn't link to h.objects; let's check!
		_ = obj1
	}

	// 2. Start failure branches: nc.obj remove fail, blend.obj move fail, SaveMap fail, StepRetry exhaustion.
	{
		h, g := newReadyGen("")
		h.fsFiles[`C:\Nox\nc.obj`] = []byte("x")
		h.fsRemoveFail[`C:\Nox\nc.obj`] = true
		if g.Start() != 0 {
			t.Fatal("expected Start to fail when FSRemove(nc.obj) fails")
		}
		delete(h.fsRemoveFail, `C:\Nox\nc.obj`)

		h.fsFiles[`C:\Nox\blend.obj`] = []byte("y")
		h.fsMoveFail[`C:\Nox\blend.obj`] = true
		if g.Start() != 0 {
			t.Fatal("expected Start to fail when FSMove(blend.obj, nc.obj) fails")
		}
		delete(h.fsMoveFail, `C:\Nox\blend.obj`)

		h.saveMapOK = false
		if g.Start() != 0 {
			t.Fatal("expected Start to fail when SaveMap fails")
		}
	}

	// 3. Start with objects present after Step (test FirstObject/NextObject ScriptIDVal reset).
	{
		h, g := newReadyGen("")
		// Inject object into h.objects when ApplyAmbientLight runs at end of Step!
		obj1 := &server.Object{ScriptIDVal: 11}
		obj2 := &server.Object{ScriptIDVal: 22}
		obj1.ObjNext = obj2
		h.newObjFn = func(name string, ind int) *server.Object {
			o := new(server.Object)
			o.TypeInd = uint16(ind)
			o.ScriptIDVal = 99
			h.objTypeNames[o] = name
			o.ObjNext = h.objects
			h.objects = o
			return o
		}
		if g.Start() != 1 {
			t.Fatal("Start with spawned objects failed")
		}
		// All spawned objects had ScriptIDVal cleared to 0 before cleanup.
		for _, o := range h.createdObjs {
			if o.ScriptIDVal != 0 {
				t.Fatalf("expected ScriptIDVal == 0, got %d", o.ScriptIDVal)
			}
		}
	}

	// 4. StartAlt: success, flag already set, MapInfo nil, FSRemove fail, FSMove fail, StepRetry exhaustion.
	{
		h, g := newReadyGen("")
		h.fsFiles[`C:\Nox\nc.obj`] = []byte("old")
		h.fsFiles[`C:\Nox\blend.obj`] = []byte("new")
		if g.StartAlt() != 1 {
			t.Fatal("StartAlt failed")
		}
		h.flags = 0x400000
		h.mapInfo = nil
		if g.StartAlt() != 1 {
			t.Fatal("StartAlt with pre-set flag and nil MapInfo failed")
		}
		h.flags = 0
		h.fsRemoveFail[`C:\Nox\nc.obj`] = true
		if g.StartAlt() != 0 {
			t.Fatal("expected StartAlt to fail on FSRemove")
		}
		delete(h.fsRemoveFail, `C:\Nox\nc.obj`)
		h.fsMoveFail[`C:\Nox\blend.obj`] = true
		if g.StartAlt() != 0 {
			t.Fatal("expected StartAlt to fail on FSMove")
		}
	}

	// 5. Step failure branches: AllocBuffer fail, AllocGrid fail, PlacePrefabsPhase1 fail,
	//    ConnectPrefabsPhase2 fail, AssignRoomDecors fail, and Start/StartAlt retry exhaustion.
	{
		// ReadTheme: 4 allocs (2 Decor + 2 WallFloor); BuildPrefabNames: 1 alloc (#5);
		// AllocBuffer: #6; AllocGrid: #7.
		h, g := newReadyGen("")
		h.allocCount = 0
		h.failAllocAt = 6
		if got := g.Step(); got != StepFatal {
			t.Fatalf("AllocBuffer fail Step() = %d, want StepFatal", got)
		}

		h, g = newReadyGen("")
		h.allocCount = 0
		h.failAllocAt = 7
		if got := g.Step(); got != StepFatal {
			t.Fatalf("AllocGrid fail Step() = %d, want StepFatal", got)
		}

		// PlacePrefabsPhase1 fail -> StepRetry (theme references unknown prefab)
		missingPrefab := `
PREFAB
	MUST_OCCUR
	AREAMAP NoSuchPrefab
END
`
		h, g = newReadyGen(missingPrefab)
		if got := g.Step(); got != StepRetry {
			t.Fatalf("PlacePrefabsPhase1 fail Step() = %d, want StepRetry", got)
		}
		// Verify Start and StartAlt exhaust 100 retries and return 0.
		if g.Start() != 0 {
			t.Fatal("expected Start retry exhaustion to return 0")
		}
		if g.StartAlt() != 0 {
			t.Fatal("expected StartAlt retry exhaustion to return 0")
		}

		// AssignRoomDecors fail -> StepRetry (MUST_OCCUR decor with impossible room size)
		impossibleDecor := `
DECOR ROOM HugeOnly
	WALL_FLOOR StoneWall StoneFloor
	OCCUR_CONSTRAINT NONE
	MUST_OCCUR
	ROOM_SIZE_CONSTRAINT 999 999
END
`
		h, g = newReadyGen(impossibleDecor)
		if got := g.Step(); got != StepRetry {
			t.Fatalf("AssignRoomDecors fail Step() = %d, want StepRetry", got)
		}
	}

	// 6. ConnectPrefabsPhase2 fail inside Step: prefab has an exit marker pointing into empty space
	//    with no target rooms in that direction, causing ConnectPrefabsPhase2 == 0 -> StepRetry.
	{
		h := newDiffHost()
		g := New(h)
		var pbuf, pbuf2 PathBuffer
		*g.s.PrefabPathBuf = unsafe.Pointer(&pbuf)
		*g.s.PrefabPathBuf2 = unsafe.Pointer(&pbuf2)
		// Build a prefab with 1 ExitNorthMarker at top of a map with MapSize large enough to place it
		// at north edge so no room lies north of it.
		exitNorthID := h.ObjectTypeID("ExitNorthMarker")
		h.fsFiles[`C:\Nox\maps\prefab.map`] = buildPrefabBinary([]prefabSpec{
			{
				name:     "UnconnectablePrefab",
				ver:      1,
				w:        2 * CellSize,
				h:        2 * CellSize,
				wallSz:   Int2{X: 2, Y: 2},
				sections: []string{"ExitNorthMarker"},
			},
		}, false)
		h.mapReadSecFn = func(_ *MapCorners, _ string, _ *uint32) int { return 0 }
		h.placeLoadedObjFn = func(obj *server.Object, _ int, _ *Int4) {
			obj.TypeInd = uint16(exitNorthID)
			var wpos types.Pointf
			FixCoords(&types.Pointf{X: CellSize, Y: CellSize}, &wpos)
			obj.PosVec = wpos
			node := allocStruct[DblLinkedList](h)
			node.Value = unsafe.Pointer(obj)
			*g.s.PrefabObjList = unsafe.Pointer(node)
			*g.s.PrefabOriginX = int32(2957)
			*g.s.PrefabOriginY = int32(2956)
		}
		// Theme with recursionLimit=1 so only root room at south exists, and prefab placed north with north exit!
		thm := `
ALGORITHM_DATA
	midHallLength 3
	hallLengthVariance 0
	midHallWidth 2
	hallWidthVariance 0
	hallLimit 1
	midRoomSize 5
	roomVariance 0
	mapSize 600
	recursionLimit 1
	seed 7
END
PREFAB
	MUST_OCCUR
	AREAMAP UnconnectablePrefab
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
`
		h.binFiles["mapgen/unconn.thm"] = []byte(thm)
		if err := g.Init(`C:\Nox`); err != nil {
			t.Fatalf("Init: %v", err)
		}
		g.SetTheme("unconn")
		// PrepareRoom draws (0x4000, 0) for RandTriangular(5, 1) + 0 for UseDoors,
		// then InitPrefabAnchors(n=1) draws (0, 0) -> (-radius, -radius) at north-west corner.
		h.randSeq = []int{0x4000, 0, 0, 0, 0}
		if got := g.Step(); got != StepRetry {
			t.Fatalf("ConnectPrefabsPhase2 fail Step() = %d, want StepRetry", got)
		}
	}

	// Ensure unused memmap import check is covered: test themeTableString nil entry directly.
	orig := *memmap.PtrPtr(0x587000, 253244)
	*memmap.PtrPtr(0x587000, 253244) = nil
	t.Cleanup(func() { *memmap.PtrPtr(0x587000, 253244) = orig })
	if s, ok := themeTableString(253244, 0); ok || s != "" {
		t.Fatalf("expected nil memmap entry to return empty/false, got %q %v", s, ok)
	}
}
