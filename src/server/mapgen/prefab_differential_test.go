package mapgen

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialPrefabCatalogLoadAndStamp(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// Empty state checks
	if g.prefabPathStr() != "" {
		t.Fatal("expected empty prefabPathStr when buffer nil")
	}
	if g.FindPrefabIndex("any") != -1 || g.PrefabCount() != 0 {
		t.Fatal("empty catalog lookup mismatch")
	}
	if g.PrefabNamePtr(-1) != 0 || g.PrefabNamePtr(1) != 0 {
		t.Fatal("PrefabNamePtr out of bounds should return 0")
	}
	if g.PrefabWidth(-1) != -1 || g.PrefabWidth(0) != -1 || g.PrefabHeight(-1) != -1 || g.PrefabHeight(0) != -1 {
		t.Fatal("PrefabWidth/Height OOB should return -1")
	}
	if g.SeekPrefab(0) != nil || g.SelectPrefab(-1) != 0 || g.LoadPrefabMap(-1) != 0 {
		t.Fatal("Seek/Select/Load OOB should fail")
	}

	// SetPrefabPath / SetPrefabPath2 nil & non-nil
	var pbuf, pbuf2 PathBuffer
	*g.s.PrefabPathBuf = unsafe.Pointer(&pbuf)
	*g.s.PrefabPathBuf2 = unsafe.Pointer(&pbuf2)
	if g.SetPrefabPathRaw("", false, 'X') != 0 || pbuf[0] != 'X' {
		t.Fatal("SetPrefabPathRaw(false) failed")
	}
	if g.SetPrefabPath2Raw("", false, 'Y') != 0 || pbuf2[0] != 'Y' {
		t.Fatal("SetPrefabPath2Raw(false) failed")
	}
	if g.SetPrefabPath("", true) != 1 || g.LoadPrefabCatalog() != 0 {
		t.Fatal("LoadPrefabCatalog on empty path should return 0")
	}

	// OpenPrefabFile failures: CryptOpen fail, CryptFileHandle nil, then success & rewind
	pPath := `C:\Nox\maps\prefab.map`
	g.SetPrefabPath(pPath, true)
	g.SetPrefabPath2(pPath, true)
	h.cryptOpenFail = true
	if g.OpenPrefabFile(pPath) != nil || g.LoadPrefabCatalog() != 0 {
		t.Fatal("OpenPrefabFile should fail when CryptOpen fails")
	}
	h.cryptOpenFail = false
	h.fsFiles[pPath] = buildPrefabBinary(nil, true) // bad magic
	h.cryptNilHandle = true
	if g.OpenPrefabFile(pPath) != nil {
		t.Fatal("OpenPrefabFile should fail when CryptFileHandle is nil")
	}
	h.cryptNilHandle = false
	if g.LoadPrefabCatalog() != 0 {
		t.Fatal("LoadPrefabCatalog with bad magic should return 0")
	}

	// Overflow >= 2048 records in LoadPrefabCatalog
	many := make([]prefabSpec, 2049)
	for i := range many {
		many[i] = prefabSpec{name: "P", ver: 1, w: 32, h: 32}
	}
	h.fsFiles[pPath] = buildPrefabBinary(many, false)
	if g.LoadPrefabCatalog() != 0 {
		t.Fatal("LoadPrefabCatalog >2048 records should return 0")
	}

	// Build catalog with valid prefabs covering ver==1, ver==2 (with skipData), bad inner magic, and sections
	specs := []prefabSpec{
		{
			name:     "Alpha-1-NSEWC",
			ver:      2,
			skipData: []byte{1, 2, 3, 4},
			w:        3 * CellSize,
			h:        3 * CellSize,
			wallSz:   Int2{X: 3, Y: 3},
			sections: []string{"WallSec", "ChestObj"},
		},
		{
			name:     "BadMagic",
			ver:      1,
			badMagic: true,
			w:        CellSize,
			h:        CellSize,
		},
		{
			name:     "Two--Dashes",
			ver:      1,
			w:        2 * CellSize,
			h:        2 * CellSize,
			sections: []string{"ErrSec"},
		},
	}
	h.fsFiles[pPath] = buildPrefabBinary(specs, false)
	if g.LoadPrefabCatalog() != 1 || g.PrefabCount() != 3 {
		t.Fatalf("LoadPrefabCatalog failed, count=%d", g.PrefabCount())
	}
	if g.FindPrefabIndex("alpha-1-nsewc") != 0 || g.FindPrefabIndex("missing") != -1 {
		t.Fatal("FindPrefabIndex mismatch")
	}
	if g.PrefabNamePtr(0) == 0 || g.PrefabNamePtr(3) == 0 {
		t.Fatal("PrefabNamePtr valid/one-past-end should be non-zero")
	}
	if !floatBitsClose(float32(g.PrefabWidth(0)), 3*CellSize, 0.01) || !floatBitsClose(float32(g.PrefabHeight(0)), 3*CellSize, 0.01) {
		t.Fatal("PrefabWidth/Height mismatch")
	}

	// OpenPrefabFile already-open rewind + ClosePrefabFile
	if g.OpenPrefabFile(pPath) == nil || g.OpenPrefabFile(pPath) == nil {
		t.Fatal("OpenPrefabFile open & rewind failed")
	}
	if g.SeekPrefab(-1) != nil || g.SeekPrefab(99) != nil || g.SeekPrefab(0) == nil {
		t.Fatal("SeekPrefab bounds mismatch")
	}
	if g.ClosePrefabFile() == nil || g.ClosePrefabFile() != nil {
		t.Fatal("ClosePrefabFile mismatch")
	}

	// LoadPrefabMap error paths:
	// 1) SeekPrefab nil (CryptOpen fails)
	h.cryptOpenFail = true
	if g.LoadPrefabMap(0) != 0 {
		t.Fatal("LoadPrefabMap should fail when Open/Seek fails")
	}
	h.cryptOpenFail = false

	// 2) Bad inner magic (idx 1) -> SelectPrefab returns 1 when LoadPrefabMap returns 0!
	if g.SelectPrefab(1) != 1 {
		t.Fatal("SelectPrefab on bad inner magic should return 1")
	}

	// 3) MapReadSection returns 0 with secErr == 1
	h.mapReadSecFn = func(_ *MapCorners, name string, errOut *uint32) int {
		if name == "ErrSec" {
			*errOut = 1
			return 0
		}
		return 1
	}
	if g.LoadPrefabMap(2) != 0 {
		t.Fatal("LoadPrefabMap secErr==1 should return 0")
	}

	// 4) MapReadSection returns 0 with NewObjectByTypeID == nil
	h.mapReadSecFn = func(_ *MapCorners, name string, _ *uint32) int {
		if name == "ChestObj" {
			return 0
		}
		return 1
	}
	h.newObjFail["ChestObj"] = true
	if g.LoadPrefabMap(0) != 0 {
		t.Fatal("LoadPrefabMap NewObjectByTypeID nil should return 0")
	}
	delete(h.newObjFail, "ChestObj")

	// 5) CallObjectXFer returns 0 -> frees obj and returns 0
	h.callObjXFerFn = func(*server.Object, *Int4) int { return 0 }
	if g.LoadPrefabMap(0) != 0 {
		t.Fatal("LoadPrefabMap CallObjectXFer==0 should return 0")
	}
	h.callObjXFerFn = nil

	// 6) Success! (SelectPrefab returns 0 when LoadPrefabMap returns 1)
	if g.SelectPrefab(0) != 0 {
		t.Fatal("SelectPrefab valid should return 0")
	}

	// StampPrefabAt failure branches
	if g.StampPrefabAt(nil) != 0 {
		t.Fatal("StampPrefabAt(nil) should return 0")
	}
	// Reload failure when PrefabApplied == 1 and LoadPrefabMap fails, then reload success when LoadPrefabMap succeeds!
	*g.s.PrefabApplied = 1
	h.cryptOpenFail = true
	if g.StampPrefabAt(&types.Pointf{}) != 0 {
		t.Fatal("StampPrefabAt reload failure should return 0")
	}
	h.cryptOpenFail = false
	if g.StampPrefabAt(&types.Pointf{}) != 1 {
		t.Fatal("StampPrefabAt reload success should return 1")
	}

	// Each merge hook returning 0
	for _, fn := range []func(int){
		func(v int) { h.tileMergeOK = v },
		func(v int) { h.wallMergeOK = v },
		func(v int) { h.polyMergeOK = v },
		func(v int) { h.objMergeOK = v },
		func(v int) { h.wpMergeOK = v },
	} {
		*g.s.PrefabApplied = 0
		fn(0)
		if g.StampPrefabAt(&types.Pointf{}) != 0 {
			t.Fatal("StampPrefabAt should fail when merge hook returns 0")
		}
		fn(1)
	}

	// Full StampPrefabAt with waypoints, uninited objects, and script merging (both first and second merge!)
	h.WaypointNew(100, 100)
	h.WaypointNew(200, 200)
	uObj := &server.Object{ScriptIDVal: 55}
	h.uninitedObjects = uObj

	copyCStr(g.s.DataDirPath[:], `C:\Nox`)
	copyCStr(g.s.ScriptSrcPath[:], `C:\Nox\src.obj`)
	copyCStr(g.s.ScriptTmpPathA[:], `C:\Nox\temp.obj`)
	copyCStr(g.s.ScriptTmpPathB[:], `C:\Nox\blend.obj`)
	h.fsFiles[`C:\Nox\src.obj`] = buildScriptBinary([]string{"hello"}, []string{"f0", "f1", "f2"})
	h.scriptYyyWrite = []byte{0x90, 0x90, 0x90, 0x90}

	// First stamp with script (PrefabMergedFlag == 0)
	*g.s.PrefabHasScript = 1
	*g.s.PrefabMergedFlag = 0
	*g.s.PrefabApplied = 0
	if g.StampPrefabAt(&types.Pointf{X: 10, Y: 20}) != 1 {
		t.Fatal("first StampPrefabAt with script failed")
	}
	if uObj.ScriptIDVal != 0 || *g.s.PrefabMergedFlag != 1 {
		t.Fatal("StampPrefabAt did not clear ScriptIDVal or set PrefabMergedFlag")
	}
	// Second stamp with script (PrefabMergedFlag == 1 -> merges with ScriptMergeFiles)
	h.fsFiles[`C:\Nox\src.obj`] = buildScriptBinary([]string{"world"}, []string{"f0", "f1", "f2"})
	*g.s.PrefabHasScript = 1
	*g.s.PrefabApplied = 0
	if g.StampPrefabAt(&types.Pointf{X: 10, Y: 20}) != 1 || len(h.scriptMergeCalls) != 1 {
		t.Fatalf("second StampPrefabAt script merge failed, calls=%d", len(h.scriptMergeCalls))
	}

	// RewritePrefabScripts error branches: FSOpen nil, FSOpenRW nil, FSRemove false
	h.fsOpenFail[`C:\Nox\script.tmp`] = true
	if g.RewritePrefabScripts(`C:\Nox\src.obj`, 1, 2) != 0 {
		t.Fatal("RewritePrefabScripts FSOpen nil should return 0")
	}
	delete(h.fsOpenFail, `C:\Nox\script.tmp`)

	h.fsOpenRWFail[`C:\Nox\src.obj`] = true
	if g.RewritePrefabScripts(`C:\Nox\src.obj`, 1, 2) != 0 {
		t.Fatal("RewritePrefabScripts FSOpenRW nil should return 0")
	}
	delete(h.fsOpenRWFail, `C:\Nox\src.obj`)

	h.fsRemoveFail[`C:\Nox\script.tmp`] = true
	if g.RewritePrefabScripts(`C:\Nox\src.obj`, 1, 2) != 0 {
		t.Fatal("RewritePrefabScripts FSRemove false should return 0")
	}
	delete(h.fsRemoveFail, `C:\Nox\script.tmp`)
}

func TestDifferentialPrefabObjectsNamesAnchorsAndPhases(t *testing.T) {
	h := newDiffHost()
	g := New(h)

	// PrefabObjectOffset when not loaded -> 0, when loaded -> 1
	*g.s.PrefabLoadedID = 0xFFFFFFFF
	*g.s.PrefabCurrentID = 0
	var offOut types.Pointf
	if g.PrefabObjectOffset(&server.Object{}, &offOut) != 0 {
		t.Fatal("PrefabObjectOffset unloaded should return 0")
	}
	*g.s.PrefabLoadedID = 0
	*g.s.PrefabApplied = 0
	*g.s.PrefabOriginX = 2957
	*g.s.PrefabOriginY = 2956
	var wpos types.Pointf
	FixCoords(&types.Pointf{X: 10, Y: 20}, &wpos)
	if g.PrefabObjectOffset(&server.Object{PosVec: wpos}, &offOut) != 1 || !floatBitsClose(offOut.X, 10, 0.1) || !floatBitsClose(offOut.Y, 20, 0.1) {
		t.Fatalf("PrefabObjectOffset = %+v, want (10,20)", offOut)
	}

	// FirstPrefabObject, NextPrefabObject, RemovePrefabObject, RemoveExitMarkers
	if NextPrefabObject(nil) != nil || g.RemovePrefabObject(nil) != 0 || g.RemovePrefabObject(&server.Object{}) != 0 {
		t.Fatal("nil/empty prefab object checks failed")
	}
	if g.FirstPrefabObject() != nil {
		t.Fatal("empty PrefabObjList should return nil")
	}
	// Trigger reload path in FirstPrefabObject when unloaded
	*g.s.PrefabLoadedID = 0xFFFFFFFF
	if g.FirstPrefabObject() != nil {
		t.Fatal("unloaded FirstPrefabObject without catalog should return nil")
	}
	*g.s.PrefabLoadedID = 0
	*g.s.PrefabApplied = 0

	o1 := &server.Object{TypeInd: 10}
	o2 := &server.Object{TypeInd: 20}
	o3 := &server.Object{TypeInd: 30}
	o1.ObjNext, o2.ObjPrev, o2.ObjNext, o3.ObjPrev = o2, o1, o3, o2
	n1 := allocStruct[DblLinkedList](h)
	n2 := allocStruct[DblLinkedList](h)
	n3 := allocStruct[DblLinkedList](h)
	n1.Value, n1.Next = unsafe.Pointer(o1), unsafe.Pointer(n2)
	n2.Value, n2.Prev, n2.Next = unsafe.Pointer(o2), unsafe.Pointer(n1), unsafe.Pointer(n3)
	n3.Value, n3.Prev = unsafe.Pointer(o3), unsafe.Pointer(n2)
	*g.s.PrefabObjList = unsafe.Pointer(n1)

	if g.FirstPrefabObject() != o1 || NextPrefabObject(o1) != o2 {
		t.Fatal("First/NextPrefabObject mismatch")
	}
	if g.RemovePrefabObject(&server.Object{}) != 0 {
		t.Fatal("RemovePrefabObject unknown obj should return 0")
	}
	// Remove middle (o2), then head (o1), then tail (o3) via RemoveExitMarkers
	if g.RemovePrefabObject(o2) != 1 {
		t.Fatal("RemovePrefabObject(o2) failed")
	}
	*g.s.ExitMarkerIDs[0] = 10
	*g.s.ExitMarkerIDs[1] = 11
	*g.s.ExitMarkerIDs[2] = 12
	*g.s.ExitMarkerIDs[3] = 30
	if g.exitMarkerSide(&server.Object{TypeInd: 11}) != 1 || g.exitMarkerSide(&server.Object{TypeInd: 12}) != 2 || g.exitMarkerSide(&server.Object{TypeInd: 99}) != -1 {
		t.Fatal("exitMarkerSide mismatch")
	}
	g.RemoveExitMarkers() // removes o1 (side 0) and o3 (side 3)
	if *g.s.PrefabObjList != nil {
		t.Fatal("RemoveExitMarkers did not empty list")
	}

	// BuildPrefabNames: OOM, count==0, populated with flags & FindPrefabNameIndex & PrefabNameAddr
	if g.FindPrefabNameIndex("x") != -1 {
		t.Fatal("FindPrefabNameIndex empty should return -1")
	}
	h.allocCount = 0
	h.failAllocAt = 1
	if g.BuildPrefabNames() != nil {
		t.Fatal("BuildPrefabNames OOM should return nil")
	}
	h.failAllocAt = 0
	if g.BuildPrefabNames() == nil {
		t.Fatal("BuildPrefabNames count==0 should return non-nil")
	}
	g.FreePrefabNames()

	var pbuf, pbuf2 PathBuffer
	*g.s.PrefabPathBuf = unsafe.Pointer(&pbuf)
	*g.s.PrefabPathBuf2 = unsafe.Pointer(&pbuf2)
	pPath := `C:\Nox\maps\prefab.map`
	h.fsFiles[pPath] = buildPrefabBinary([]prefabSpec{
		{name: "Room-1-NSEWC", ver: 1, w: 2 * CellSize, h: 2 * CellSize},
		{name: "Trailing---", ver: 1, w: 2 * CellSize, h: 2 * CellSize},
	}, false)
	g.SetPrefabPath(pPath, true)
	g.LoadPrefabCatalog()
	g.BuildPrefabNames()
	if g.PrefabNameEntry(0).Flags != 0x1F {
		t.Fatalf("expected all 5 flags 0x1F, got %#x", g.PrefabNameEntry(0).Flags)
	}
	if g.PrefabNameAddr(0) == 0 || g.FindPrefabNameIndex("Room-1-NSEWC") != 0 || g.FindPrefabNameIndex("nope") != -1 {
		t.Fatal("PrefabNameAddr/FindPrefabNameIndex mismatch")
	}
	// Negative index lookup via PrefabNameEntry on a safe slice backing
	var negBacking [3]PrefabName
	negBacking[0].Flags = 0xAB
	origPtr := *g.s.PrefabNamesPtr
	*g.s.PrefabNamesPtr = ptrU32(unsafe.Pointer(&negBacking[1]))
	if got := g.PrefabNameEntry(-1); got != &negBacking[0] || got.Flags != 0xAB {
		t.Fatalf("PrefabNameEntry(-1) = %p (flags=%#x), want %p", got, got.Flags, &negBacking[0])
	}
	*g.s.PrefabNamesPtr = origPtr
	g.FreePrefabNames()

	// InitPrefabAnchors for counts 1, 2 (both branches), 3 (all 4 quartiles), 4, 5
	th := &Theme{MapSize: 10 * CellSize}
	th.PrefabsCount = 1
	g.InitPrefabAnchors(th)

	th.PrefabsCount = 2
	h.randSeq = []int{0x7fff, 0x7fff, 0, 0} // swap + horizontal
	h.randIdx = 0
	g.InitPrefabAnchors(th)
	h.randSeq = []int{0, 0, 0, 0} // no swap + vertical
	h.randIdx = 0
	g.InitPrefabAnchors(th)

	th.PrefabsCount = 3
	for _, rollDraw := range []int{0, 12000, 20000, 30000} {
		// 3 swap draws + 1 roll draw
		h.randSeq = []int{0, 0, 0, rollDraw}
		h.randIdx = 0
		g.InitPrefabAnchors(th)
	}
	h.randSeq = nil
	th.PrefabsCount = 4
	g.InitPrefabAnchors(th)
	th.PrefabsCount = 5
	g.InitPrefabAnchors(th)

	// NextPrefabAnchor
	var anchor types.Pointf
	g.NextPrefabAnchor(g.MakeRoomStruct(2, 2), &anchor)

	// InspectPrefab, MakePrefabRoom, PlacePrefabsPhase1, FindPrefabConnectTargets, ConnectPrefabsPhase2, ApplyPrefabs
	th2 := &Theme{
		MapSize:           12 * CellSize,
		GridRadius:        12,
		MidHallWidth:      2,
		HallWidthVariance: 1,
	}
	g.AllocGrid(th2)
	defer g.FreeGrid()

	// Build prefabs with North/South (2 markers each -> exercises min X) and East/West (2 markers -> min Y) and no exits
	enID := h.ObjectTypeID("ExitNorthMarker")
	esID := h.ObjectTypeID("ExitSouthMarker")
	eeID := h.ObjectTypeID("ExitEastMarker")
	ewID := h.ObjectTypeID("ExitWestMarker")
	*g.s.ExitMarkerIDs[0] = 0 // exercise lazy init in PlacePrefabsPhase1!

	h.fsFiles[pPath] = buildPrefabBinary([]prefabSpec{
		{name: "PN", ver: 1, w: 2 * CellSize, h: 2 * CellSize, sections: []string{"M1", "M2", "Prop"}},
		{name: "PE", ver: 1, w: 2 * CellSize, h: 2 * CellSize, sections: []string{"E1", "E2"}},
		{name: "PNoExit", ver: 1, w: 2 * CellSize, h: 2 * CellSize},
	}, false)
	g.LoadPrefabCatalog()

	h.mapReadSecFn = func(_ *MapCorners, name string, _ *uint32) int { return 0 }
	h.placeLoadedObjFn = func(obj *server.Object, _ int, _ *Int4) {
		name := h.objTypeNames[obj]
		var mp types.Pointf
		switch name {
		case "M1":
			obj.TypeInd = uint16(enID)
			mp = types.Pointf{X: 2 * CellSize, Y: 0}
		case "M2":
			obj.TypeInd = uint16(enID)
			mp = types.Pointf{X: 1 * CellSize, Y: 0}
		case "E1":
			obj.TypeInd = uint16(eeID)
			mp = types.Pointf{X: 2 * CellSize, Y: 2 * CellSize}
		case "E2":
			obj.TypeInd = uint16(eeID)
			mp = types.Pointf{X: 2 * CellSize, Y: 1 * CellSize}
		default:
			obj.TypeInd = 999
			mp = types.Pointf{X: CellSize, Y: CellSize}
		}
		FixCoords(&mp, &obj.PosVec)
		node := allocStruct[DblLinkedList](h)
		node.Value = unsafe.Pointer(obj)
		if *g.s.PrefabObjList != nil {
			head := (*DblLinkedList)(*g.s.PrefabObjList)
			head.Prev = unsafe.Pointer(node)
			node.Next = *g.s.PrefabObjList
			obj.ObjNext = (*server.Object)(head.Value)
			obj.ObjNext.ObjPrev = obj
		}
		*g.s.PrefabObjList = unsafe.Pointer(node)
		*g.s.PrefabOriginX = 2957
		*g.s.PrefabOriginY = 2956
	}
	_ = esID
	_ = ewID

	// InspectPrefab missing
	if g.InspectPrefab(th2, &Prefab{}) != 0 {
		t.Fatal("InspectPrefab missing should return 0")
	}
	// InspectPrefab valid PN (vertical, 2 north markers) and PE (horizontal, 2 east markers)
	var pfN, pfE Prefab
	copyCStr(pfN.Name[:], "PN")
	copyCStr(pfE.Name[:], "PE")
	// Initialize ExitMarkerIDs first via PlacePrefabsPhase1 with empty list
	g.PlacePrefabsPhase1(th2)
	if g.InspectPrefab(th2, &pfN) != 1 || pfN.Exits[0].Cnt != 2 {
		t.Fatalf("InspectPrefab PN failed: %+v", pfN.Exits[0])
	}
	*g.s.PrefabObjList = nil
	if g.InspectPrefab(th2, &pfE) != 1 || pfE.Exits[2].Cnt != 2 {
		t.Fatalf("InspectPrefab PE failed: %+v", pfE.Exits[2])
	}
	*g.s.PrefabObjList = nil

	// MakePrefabRoom failing RoomFitsTheme (tiny MapSize)
	tinyTh := *th2
	tinyTh.MapSize = 1 // too small to fit any prefab
	var pfTiny Prefab
	copyCStr(pfTiny.Name[:], "PNoExit")
	g.InitPrefabAnchors(&Theme{MapSize: 10, PrefabsCount: 1})
	if g.MakePrefabRoom(&tinyTh, &pfTiny) != 0 {
		t.Fatal("MakePrefabRoom with tiny MapSize should return 0")
	}

	// PlacePrefabsPhase1: >5 required prefabs -> returns 0; 5 required + 1 optional -> returns 1!
	buildList := func(reqCnt, optCnt int) *Theme {
		tcopy := *th2
		tcopy.PrefabsHead = 0
		tcopy.PrefabsCount = 0
		for i := 0; i < reqCnt+optCnt; i++ {
			p := allocStruct[Prefab](h)
			copyCStr(p.Name[:], "PNoExit")
			if i < reqCnt {
				p.MustOccur = 1
			}
			p.Next = (*Prefab)(u32Ptr(tcopy.PrefabsHead))
			tcopy.PrefabsHead = ptrU32(unsafe.Pointer(p))
			tcopy.PrefabsCount++
		}
		return &tcopy
	}
	th6Req := buildList(6, 0)
	if g.PlacePrefabsPhase1(th6Req) != 0 {
		t.Fatal("6 required prefabs should fail PlacePrefabsPhase1")
	}
	g.FreeAllRooms()

	th5Req1Opt := buildList(5, 1)
	if g.PlacePrefabsPhase1(th5Req1Opt) != 1 {
		t.Fatal("5 required + 1 optional should succeed PlacePrefabsPhase1")
	}
	// ApplyPrefabs stamps placed prefabs and skips unplaced optional prefab!
	if g.ApplyPrefabs(th5Req1Opt) != 1 {
		t.Fatal("ApplyPrefabs failed")
	}
	// ConnectPrefabsPhase2 on placed prefabs with no exits + unplaced prefab
	if g.ConnectPrefabsPhase2(th5Req1Opt) != 1 {
		t.Fatal("ConnectPrefabsPhase2 on no-exit prefabs failed")
	}
	g.FreeAllRooms()

	// FindPrefabConnectTargets: >6 candidate rooms + halls + wrong-side rooms -> keeps 6 nearest sorted
	pfT := &Prefab{}
	pfT.Exits[0] = PrefabExit{X: 0, Y: 0, Cnt: 2, Present: 1}
	// Add a hall (skipped) and a room south (wrong direction for side 0)
	hSkip := g.MakeHallWithLength(2, 2, 2)
	SetRoomPos(hSkip, &types.Pointf{X: 0, Y: -2 * CellSize})
	g.AddNewRoom(hSkip)
	rSouth := g.MakeRoomStruct(2, 2)
	SetRoomPos(rSouth, &types.Pointf{X: 0, Y: 4 * CellSize})
	g.AddNewRoom(rSouth)
	// Add 8 rooms north at increasing distances so prepended TopRoom list iterates far->near,
	// triggering farthest-entry replacement (c.dist < list[far].dist).
	for i := int32(3); i <= 10; i++ {
		rm := g.MakeRoomStruct(2, 2)
		SetRoomPos(rm, &types.Pointf{X: 0, Y: -float32(i) * CellSize})
		g.AddNewRoom(rm)
	}
	head := g.FindPrefabConnectTargets(pfT, 0)
	cnt := 0
	for cur := head; cur != nil; cur = cur.Field72 {
		cnt++
	}
	if cnt != 6 {
		t.Fatalf("FindPrefabConnectTargets returned %d targets, want 6", cnt)
	}

	// ConnectPrefabsPhase2 with an exit where first target fails and second target connects!
	clearAllRooms(g)
	pfConn := allocStruct[Prefab](h)
	copyCStr(pfConn.Name[:], "PN")
	pfConn.ID = 0
	pfConn.Width, pfConn.Height = 2*CellSize, 2*CellSize
	pfConn.Placed = 1
	pfConn.Margin = 2
	pfConn.Room = g.makePrefabRoomStruct(pfConn, 4*pfConn.Margin)
	SetRoomPos(pfConn.Room, &types.Pointf{X: -4 * CellSize, Y: 0})
	g.AddNewRoom(pfConn.Room)
	pfConn.Exits[0] = PrefabExit{X: 0, Y: 4, Cnt: 2, Present: 1}
	// First target: too narrow (Width=1 < Cnt=2) and closer than rBig, off the vertical path so it doesn't block rBig.
	rSmall := g.MakeRoomStruct(1, 1)
	SetRoomPos(rSmall, &types.Pointf{X: -4 * CellSize, Y: 1 * CellSize})
	g.AddNewRoom(rSmall)
	// Second target: wide enough north of exit so ConnectPrefabExit succeeds!
	rBig := g.MakeRoomStruct(4, 4)
	SetRoomPos(rBig, &types.Pointf{X: 0, Y: -8 * CellSize})
	g.AddNewRoom(rBig)
	thConn := &Theme{PrefabsHead: ptrU32(unsafe.Pointer(pfConn))}
	if g.ConnectPrefabsPhase2(thConn) != 1 {
		t.Fatal("ConnectPrefabsPhase2 should connect to second candidate room")
	}
	g.FreeAllRooms()
}
