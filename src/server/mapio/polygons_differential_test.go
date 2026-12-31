package mapio

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialPolygonVerticesAndRemaps(t *testing.T) {
	h := newDiffHost()
	m := New(h)

	// Empty state checks.
	if m.FirstVertex() != nil {
		t.Fatal("expected nil FirstVertex when nextAngle<=1")
	}
	if m.FirstPolygon() != nil {
		t.Fatal("expected nil FirstPolygon when nextPoly<=1")
	}

	// AddPointRemap OOM and normal, plus FreePointRemaps.
	h.callocFailAt = 1
	if r := m.AddPointRemap(1, 100); r != nil {
		t.Fatalf("expected nil remap on OOM, got %v", r)
	}
	h.callocFailAt = 0
	r1 := m.AddPointRemap(1, 100)
	r2 := m.AddPointRemap(2, 200)
	if r1 == nil || r2 == nil || h.remapHead != r2 || r2.Next != r1 {
		t.Fatal("remap list mismatch")
	}

	// SetVertex with fileInd != 0 and fileInd == 0; FirstVertex / NextVertex / GetVertex / AllocVertexIdx.
	v1 := m.SetVertex(math.Float32bits(10), math.Float32bits(20), m.AllocVertexIdx(), 100)
	v2 := m.SetVertex(math.Float32bits(30), math.Float32bits(40), m.AllocVertexIdx(), 0)
	if v1.ID != 1 || v2.ID != 2 || m.GetVertex(2) != v2 {
		t.Fatalf("vertices mismatch: %+v %+v", v1, v2)
	}
	if m.FirstVertex() != v1 || m.NextVertex(v1) != v2 || m.NextVertex(v2) != nil {
		t.Fatal("vertex iteration mismatch")
	}

	// Mark v1 inactive -> AllocVertexIdx reuses slot 1; mark all inactive -> FirstVertex returns nil.
	v1.Active = 0
	if idx := m.AllocVertexIdx(); idx != 1 {
		t.Fatalf("expected reused vertex idx 1, got %d", idx)
	}
	v2.Active = 0
	if m.FirstVertex() != nil {
		t.Fatal("expected nil FirstVertex when all inactive")
	}
	// Restore v1, v2 and allocate a third (all active -> increments nextAngle).
	v1.Active, v2.Active = 1, 1
	if idx := m.AllocVertexIdx(); idx != 3 {
		t.Fatalf("expected new vertex idx 3, got %d", idx)
	}

	// RemapPolygonIndices: with remaps and without remaps.
	ids := []uint32{100, 200, 999}
	poly := &MapPolygon{Indices: &ids[0], Count: 3}
	m.RemapPolygonIndices(poly)
	if ids[0] != 1 || ids[1] != 2 || ids[2] != 999 {
		t.Fatalf("remapped ids = %v, want [1 2 999]", ids)
	}
	if res := m.FreePointRemaps(); res != nil || h.remapHead != nil {
		t.Fatalf("FreePointRemaps failed: %v %v", res, h.remapHead)
	}
	m.RemapPolygonIndices(poly) // remaps == nil branch
}

func TestDifferentialPolygonDraftAndLifecycle(t *testing.T) {
	h := newDiffHost()
	copyZeroSlice(h.defName[:], "DefaultPoly")
	h.defColors = [3]byte{11, 22, 33}
	h.defRegion = 7
	m := New(h)

	// CommitDraftPolygon with < 3 points does nothing.
	h.draftCnt = 2
	m.CommitDraftPolygon()
	if h.nextPoly != 1 {
		t.Fatal("expected no polygon committed for <3 points")
	}
	h.draftCnt = 0

	// AddDraftPoint without 0x200000 flag adds vertices.
	va := m.AddDraftPoint(100, 100)
	vb := m.AddDraftPoint(200, 100)
	vc := m.AddDraftPoint(200, 200)
	vd := m.AddDraftPoint(100, 200)
	if va == nil || vb == nil || vc == nil || vd == nil || h.draftCnt != 4 {
		t.Fatalf("draft add failed: cnt=%d", h.draftCnt)
	}
	if !m.DraftHasVertex(vb.ID) || m.DraftHasVertex(999) {
		t.Fatal("DraftHasVertex mismatch")
	}

	// CommitDraftPolygon OOM on Indices Calloc.
	h.callocFailAt = 1
	m.CommitDraftPolygon()
	if h.draftCnt != 4 {
		t.Fatal("draftCnt should stay 4 when Indices Calloc fails")
	}
	h.callocFailAt = 0
	// Clear the half-created polygon slot 1 so next commit starts cleanly.
	h.polys[1].Active = 0

	// Normal CommitDraftPolygon.
	m.CommitDraftPolygon()
	if h.draftCnt != 0 {
		t.Fatalf("expected draftCnt=0 after commit, got %d", h.draftCnt)
	}
	p1 := m.FirstPolygon()
	if p1 == nil || p1.Count != 4 || p1.Region != 7 {
		t.Fatalf("committed polygon mismatch: %+v", p1)
	}

	// SaveDefaultsToPolygon & LoadDefaultsFromPolygon round-trip.
	h.defColors = [3]byte{0, 0, 0}
	h.defRegion = 0
	copyZeroSlice(h.defName[:], "Other")
	m.LoadDefaultsFromPolygon(p1)
	if h.defColors != ([3]byte{11, 22, 33}) || h.defRegion != 7 || goStringSlice(h.defName[:]) != "DefaultPoly" {
		t.Fatalf("LoadDefaultsFromPolygon mismatch: name=%q colors=%v region=%d", goStringSlice(h.defName[:]), h.defColors, h.defRegion)
	}

	// AddDraftPoint with 0x200000 flag:
	h.setFlags(0x200000)
	// 1) Near existing vertex (100,100): appends to draft if not present, skips if already present.
	if got := m.AddDraftPoint(102, 102); got != nil || h.draftCnt != 1 {
		t.Fatalf("snap near vertex: got=%v cnt=%d", got, h.draftCnt)
	}
	if got := m.AddDraftPoint(102, 102); got != nil || h.draftCnt != 1 {
		t.Fatalf("duplicate snap should not append: got=%v cnt=%d", got, h.draftCnt)
	}
	// 2) Inside existing polygon p1 (far from vertices > sqrt(900)=30): FindPolygonAt != nil => returns nil.
	if got := m.AddDraftPoint(150, 150); got != nil {
		t.Fatalf("point inside existing polygon should return nil, got %v", got)
	}
	// 3) Outside existing polygon and far from vertices => creates new vertex.
	if got := m.AddDraftPoint(500, 500); got == nil {
		t.Fatal("outside point should create vertex")
	}

	// FindNearestVertex skips inactive vertices.
	h.verts[1].Active = 0
	if nearest := m.FindNearestVertex(201, 101, 100); nearest == nil || nearest.ID != vb.ID {
		t.Fatalf("FindNearestVertex = %+v, want vb", nearest)
	}
	h.verts[1].Active = 1

	// NewPolygon with 0x200000 allocates Scripts; also test Calloc failure and full table failure.
	h.callocCalls = 0
	h.callocFailAt = 1
	if p := m.NewPolygon(); p != nil {
		t.Fatalf("expected nil on Scripts OOM, got %v", p)
	}
	h.callocFailAt = 0
	p2 := m.NewPolygon()
	if p2 == nil || p2.Scripts == nil {
		t.Fatalf("expected p2 with Scripts, got %+v", p2)
	}
	if m.NextPolygon(p1) != p2 || m.NextPolygon(p2) != nil {
		t.Fatal("NextPolygon mismatch")
	}

	// GetPolygonByIdx sentinel vs valid.
	if m.GetPolygonByIdx(invalidPolySentinel) != nil {
		t.Fatal("sentinel must return nil")
	}
	if m.GetPolygonByIdx(int32(p2.ID)) != p2 {
		t.Fatal("GetPolygonByIdx valid mismatch")
	}

	// AllocPolygonIdx reuse & overflow + CommitDraftPolygon when poly == nil.
	p1.Active = 0
	if idx := m.AllocPolygonIdx(); idx != p1.ID {
		t.Fatalf("expected reused poly idx %d, got %d", p1.ID, idx)
	}
	p2.Active = 0
	if m.FirstPolygon() != nil {
		t.Fatal("expected nil FirstPolygon when all inactive")
	}
	p1.Active, p2.Active = 1, 1

	// Fill all slots so AllocPolygonIdx returns 256 -> NewPolygon returns nil -> CommitDraftPolygon returns early.
	for i := 1; i < len(h.polys); i++ {
		h.polys[i].Active = 1
	}
	h.nextPoly = uint32(len(h.polys))
	if p := m.NewPolygon(); p != nil {
		t.Fatalf("expected nil when polygon table full, got %v", p)
	}
	h.nextPoly = uint32(len(h.polys))
	h.draftCnt = 3
	m.CommitDraftPolygon() // poly == nil branch

	// ResetPolygons / FreeAllPolygons with owned == 1 frees Scripts and Indices.
	h.ownedFlag = 1
	h.freedPtrs = nil
	m.FreeAllPolygons()
	if h.nextPoly != 1 || h.nextAngle != 1 || h.draftCnt != 0 || h.ownedFlag != 1 || len(h.freedPtrs) < 2 {
		t.Fatalf("FreeAllPolygons state mismatch: nextPoly=%d nextAngle=%d freed=%d", h.nextPoly, h.nextAngle, len(h.freedPtrs))
	}
}

func TestDifferentialPolygonQueriesAndContainment(t *testing.T) {
	h := newDiffHost()
	m := New(h)

	// PointInPolygon nil and empty indices.
	if m.PointInPolygon(&Int2{X: 10, Y: 10}, nil) {
		t.Fatal("nil poly must return false")
	}
	var emptyPoly MapPolygon
	if m.PointInPolygon(&Int2{X: 10, Y: 10}, &emptyPoly) {
		t.Fatal("empty poly must return false")
	}
	if m.PointNearPolygon(&Int2{X: 10, Y: 10}, &emptyPoly, 5) {
		t.Fatal("empty poly near must return false")
	}

	p1 := makeSquarePoly(h, m, 100, 100, 200, 200, 5)
	p2 := makeSquarePoly(h, m, 300, 100, 400, 200, 6)

	// Exercise all 4 rayCounter phases (0, 1, 2, 3) to cover both (*pRay & 2) branches.
	for rc := uint32(0); rc < 4; rc++ {
		h.rayCounter = rc
		if !m.PointInPolygon(&Int2{X: 150, Y: 150}, p1) {
			t.Fatalf("center should be inside p1 for rayCounter=%d", rc)
		}
		h.rayCounter = rc
		if m.PointInPolygon(&Int2{X: 50, Y: 50}, p1) {
			t.Fatalf("outside point should not be in p1 for rayCounter=%d", rc)
		}
	}

	// FindPolygonID & FindPolygonAt with cached hit, cached miss, and not found.
	if id := m.FindPolygonID(&Int2{X: 150, Y: 150}, int32(p1.ID)); id != p1.ID {
		t.Fatalf("cached hit = %d, want %d", id, p1.ID)
	}
	if id := m.FindPolygonID(&Int2{X: 350, Y: 150}, int32(p1.ID)); id != p2.ID {
		t.Fatalf("cached miss scan = %d, want %d", id, p2.ID)
	}
	if id := m.FindPolygonID(&Int2{X: 10, Y: 10}, int32(p1.ID)); id != 0 {
		t.Fatalf("outside FindPolygonID = %d, want 0", id)
	}

	// PointNearPolygon and FindPolygonNear.
	if !m.PointNearPolygon(&Int2{X: 100, Y: 150}, p1, 5.0) {
		t.Fatal("point on edge should be near p1")
	}
	if m.PointNearPolygon(&Int2{X: 50, Y: 50}, p1, 5.0) {
		t.Fatal("far point should not be near p1")
	}
	if got := m.FindPolygonNear(&Int2{X: 300, Y: 150}, 5.0, int32(p1.ID)); got != p2 {
		t.Fatalf("FindPolygonNear = %+v, want p2", got)
	}
}

func TestDifferentialPolygonDrawColorAndEvents(t *testing.T) {
	t.Run("UpdatePolygonDrawColor_all_paths", func(t *testing.T) {
		h := newDiffHost()
		h.ambient = [3]uint32{10, 20, 30}
		m := New(h)

		// 1) HostDrawableNetCode returns ok=false -> no-op.
		m.UpdatePolygonDrawColor()
		if h.clientLightSet || h.clientRGBCalls != 0 {
			t.Fatal("expected no-op when host drawable missing")
		}

		// 2) PlayerByID returns nil -> no-op.
		h.hostNetCode = 7
		h.hostNetOK = true
		m.UpdatePolygonDrawColor()
		if h.clientLightSet || h.clientRGBCalls != 0 {
			t.Fatal("expected no-op when player missing")
		}

		// 3) No polygons (nextPoly == 1) -> falls back to ambient color.
		pl := &server.Player{}
		h.playersByID[7] = pl
		m.UpdatePolygonDrawColor()
		if !h.clientLightSet || h.clientLight != h.ambient || pl.Field3668 != 1 || pl.Field3660 != 0 {
			t.Fatalf("ambient fallback mismatch: light=%v f3660=%d f3668=%d", h.clientLight, pl.Field3660, pl.Field3668)
		}

		// 4) Polygon exists, camera didn't move and Field3660 != sentinel -> early return.
		p1 := makeSquarePoly(h, m, 100, 100, 200, 200, 9)
		p1.Color = 0x00112233 // R=0x33, G=0x22, B=0x11
		h.camCur = Int2{X: 150, Y: 150}
		h.camPrev = Int2{X: 150, Y: 150}
		pl.Field3660 = 0
		h.clientLightSet = false
		m.UpdatePolygonDrawColor()
		if h.clientLightSet || h.clientRGBCalls != 0 {
			t.Fatal("expected early return when camera stationary")
		}

		// 5) ResetPlayerPolygon sets sentinel -> camera inside p1 updates light RGB.
		ResetPlayerPolygon(nil) // nil safety
		ResetPlayerPolygon(pl)
		m.UpdatePolygonDrawColor()
		if pl.Field3660 != p1.ID || pl.Field3668 != 9 || h.clientRGBCalls != 1 || h.clientLightRGB != ([3]int{0x33, 0x22, 0x11}) {
			t.Fatalf("polygon color update mismatch: rgb=%v calls=%d f3660=%d", h.clientLightRGB, h.clientRGBCalls, pl.Field3660)
		}

		// 6) Camera moves within same polygon -> Field3660 == p1.ID so SetClientLightRGB not called again.
		h.camPrev = Int2{X: 150, Y: 150}
		h.camCur = Int2{X: 160, Y: 160}
		m.UpdatePolygonDrawColor()
		if h.clientRGBCalls != 1 {
			t.Fatalf("expected no extra RGB call inside same poly, got %d", h.clientRGBCalls)
		}

		// 7) Camera moves outside all polygons -> resets to ambient.
		h.camPrev = h.camCur
		h.camCur = Int2{X: 10, Y: 10}
		h.clientLightSet = false
		m.UpdatePolygonDrawColor()
		if !h.clientLightSet || pl.Field3660 != 0 || pl.Field3668 != 1 {
			t.Fatalf("expected ambient reset outside poly: set=%v f3660=%d", h.clientLightSet, pl.Field3660)
		}
	})

	t.Run("QuestCheckSecretArea_all_paths", func(t *testing.T) {
		h := newDiffHost()
		h.setFlags(4096)
		m := New(h)

		p1 := makeSquarePoly(h, m, 100, 100, 200, 200, 3)
		p1.Enter.Func = 11
		p1.Exit.Func = 12
		p1.Flags = 1 // secret area

		p2 := makeSquarePoly(h, m, 300, 100, 400, 200, 4)
		p2.Enter.Func = 21
		p2.Exit.Func = 22

		// Nil or non-player object -> no-op.
		m.QuestCheckSecretArea(nil)
		m.QuestCheckSecretArea(&server.Object{ObjClass: object.ClassMonster})

		pl1 := &server.Player{PlayerInd: 1}
		ud1 := &server.PlayerUpdateData{Player: pl1}
		u1 := &server.Object{ObjClass: object.ClassPlayer, NetCode: 101, UpdateData: unsafe.Pointer(ud1)}

		pl2 := &server.Player{PlayerInd: 2}
		ud2 := &server.PlayerUpdateData{Player: pl2}
		u2 := &server.Object{ObjClass: object.ClassPlayer, NetCode: 102, UpdateData: unsafe.Pointer(ud2)}
		h.playerUnits = []*server.Object{u1, u2}

		// Stationary non-host player -> early return.
		pl1.Field3664 = 0
		u1.PosVec.X, u1.PosVec.Y = 150, 150
		u1.PrevPos = u1.PosVec
		m.QuestCheckSecretArea(u1)
		if len(h.scriptCalls) != 0 {
			t.Fatal("stationary player should return early")
		}

		// Move into p1 (secret area) -> awards secret, plays audio 904, informs u2, calls enter script (arg 28).
		u1.PrevPos.X = 50
		m.QuestCheckSecretArea(u1)
		if pl1.Field3664 != p1.ID || pl1.Field3668 != 3 || p1.Flags&1 != 0 {
			t.Fatalf("enter p1 state mismatch: f3664=%d flags=%d", pl1.Field3664, p1.Flags)
		}
		if len(h.secretAwards) != 1 || len(h.notifyMsgs) != 1 || len(h.audioPlays) != 1 || h.audioPlays[0] != 904 {
			t.Fatalf("secret award callbacks mismatch: awards=%d msgs=%v audio=%v", len(h.secretAwards), h.notifyMsgs, h.audioPlays)
		}
		if len(h.informMsgs) != 1 || h.informMsgs[0].playerInd != 2 || h.informMsgs[0].code != 20 || h.informMsgs[0].val != 101 {
			t.Fatalf("informMsgs mismatch: %+v", h.informMsgs)
		}
		if len(h.scriptCalls) != 1 || h.scriptCalls[0].arg != 28 {
			t.Fatalf("expected enter script arg 28, got %+v", h.scriptCalls)
		}

		// Move from p1 to outside (FindPolygonAt == nil, prevID != 0 => falls back to curPoly = &polys[prevID], no change).
		u1.PrevPos = u1.PosVec
		u1.PosVec.X, u1.PosVec.Y = 10, 10
		m.QuestCheckSecretArea(u1)
		if pl1.Field3664 != p1.ID {
			t.Fatalf("expected sticky prevID fallback for non-31 player, got %d", pl1.Field3664)
		}

		// Move from p1 directly into p2 -> calls p1.Exit (arg 29) and p2.Enter (arg 28).
		h.scriptCalls = nil
		u1.PrevPos = u1.PosVec
		u1.PosVec.X, u1.PosVec.Y = 350, 150
		m.QuestCheckSecretArea(u1)
		if len(h.scriptCalls) != 2 || h.scriptCalls[0].arg != 29 || h.scriptCalls[1].arg != 28 {
			t.Fatalf("transition p1->p2 scripts mismatch: %+v", h.scriptCalls)
		}

		// Host player (PlayerInd == 31):
		plHost := &server.Player{PlayerInd: 31}
		udHost := &server.PlayerUpdateData{Player: plHost}
		uHost := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(udHost)}

		// Case A: Field3660 == 0 -> sets Field3664 = 0, curPoly == nil.
		plHost.Field3660 = 0
		plHost.Field3664 = p1.ID
		m.QuestCheckSecretArea(uHost)
		if plHost.Field3664 != 0 {
			t.Fatalf("host id=0 should zero Field3664, got %d", plHost.Field3664)
		}

		// Case B: Field3660 == p1.ID, Field3664 == sentinel -> updates Field3664 without scripts.
		h.scriptCalls = nil
		plHost.Field3660 = p1.ID
		plHost.Field3664 = 0xDEADFACE
		m.QuestCheckSecretArea(uHost)
		if plHost.Field3664 != p1.ID || len(h.scriptCalls) != 0 {
			t.Fatalf("host sentinel enter mismatch: f3664=%d calls=%+v", plHost.Field3664, h.scriptCalls)
		}

		// Case C: Field3660 == sentinel, Field3664 == p1.ID -> curPoly == nil, calls p1.Exit (arg 27) and clears Field3664.
		h.scriptCalls = nil
		plHost.Field3660 = 0xDEADFACE
		plHost.Field3664 = p1.ID
		m.QuestCheckSecretArea(uHost)
		if plHost.Field3664 != 0 || plHost.Field3668 != 1 || len(h.scriptCalls) != 1 || h.scriptCalls[0].arg != 27 {
			t.Fatalf("host exit mismatch: f3664=%d f3668=%d calls=%+v", plHost.Field3664, plHost.Field3668, h.scriptCalls)
		}
	})

	t.Run("MonsterPolygonEnter_all_paths", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)

		p1 := makeSquarePoly(h, m, 100, 100, 200, 200, 1)
		p1.Enter.Func = 10
		p1.Exit.Func = 11

		p2 := makeSquarePoly(h, m, 300, 100, 400, 200, 2)
		p2.Enter.Func = 20
		p2.Exit.Func = 21

		// Nil or non-monster -> no-op.
		m.MonsterPolygonEnter(nil)
		m.MonsterPolygonEnter(&server.Object{ObjClass: object.ClassPlayer})

		mud := &server.MonsterUpdateData{}
		mon := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(mud)}
		curPtr := (*int32)(unsafe.Pointer(&mud.Field0))

		// Stationary with non-sentinel -> early return.
		*curPtr = 0
		mon.PosVec.X, mon.PosVec.Y = 150, 150
		mon.PrevPos = mon.PosVec
		m.MonsterPolygonEnter(mon)
		if *curPtr != 0 {
			t.Fatal("stationary monster should not change polygon")
		}

		// Initial placement with sentinel inside p1 -> sets *curPtr = p1.ID without firing scripts.
		*curPtr = invalidPolySentinel
		m.MonsterPolygonEnter(mon)
		if *curPtr != int32(p1.ID) || len(h.scriptCalls) != 0 {
			t.Fatalf("sentinel enter mismatch: cur=%d calls=%+v", *curPtr, h.scriptCalls)
		}

		// Move from p1 to p2 -> fires p1.Exit (arg 26) and p2.Enter (arg 25).
		h.scriptCalls = nil
		mon.PrevPos = mon.PosVec
		mon.PosVec.X, mon.PosVec.Y = 350, 150
		m.MonsterPolygonEnter(mon)
		if *curPtr != int32(p2.ID) || len(h.scriptCalls) != 2 || h.scriptCalls[0].arg != 26 || h.scriptCalls[1].arg != 25 {
			t.Fatalf("p1->p2 mismatch: cur=%d calls=%+v", *curPtr, h.scriptCalls)
		}

		// Move outside all polygons -> fires p2.Exit (arg 24) and sets *curPtr = 0.
		h.scriptCalls = nil
		mon.PrevPos = mon.PosVec
		mon.PosVec.X, mon.PosVec.Y = 10, 10
		m.MonsterPolygonEnter(mon)
		if *curPtr != 0 || len(h.scriptCalls) != 1 || h.scriptCalls[0].arg != 24 {
			t.Fatalf("exit to void mismatch: cur=%d calls=%+v", *curPtr, h.scriptCalls)
		}
	})
}
