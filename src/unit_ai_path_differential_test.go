package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/pathgrid"
)

func gridCenter(x, y int) types.Pointf {
	return types.Pointf{
		X: float32(x*common.GridStep + 11),
		Y: float32(y*common.GridStep + 11),
	}
}

func TestDifferentialAIPathHelpersAndDoors(t *testing.T) {
	s := setupDiffAIWorld(t)
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	s.AI.Paths.ResetIndex()

	u, _ := diffNewMonster(t, s, gridCenter(20, 20))

	// 1. sub_57B630 out-of-bounds and empty cell -> -1.
	require.Equal(t, int8(-1), s.sub_57B630(u, -1, 5))
	require.Equal(t, int8(-1), s.sub_57B630(u, 256, 5))
	require.Equal(t, int8(-1), s.sub_57B630(u, 5, -1))
	require.Equal(t, int8(-1), s.sub_57B630(u, 5, 256))
	require.Equal(t, int8(-1), s.sub_57B630(u, 20, 20))

	// 2. sub_57B630 with Door wall across all 4 (v8x, v8y) quadrants, both owned (Rand >= 50 & < 50) and locked/unlocked!
	// Find an angle in [0..255] for each quadrant of (memmap(196184), memmap(196188)).
	var quadAngles [4]uint32 // 0:(+,+), 1:(+,-), 2:(-,-), 3:(-,+)
	var quadFound [4]bool
	for ang := uint32(0); ang < 256; ang++ {
		vx := memmap.Int32(0x587000, uintptr(ang)*8+196184)
		vy := memmap.Int32(0x587000, uintptr(ang)*8+196188)
		if vx > 0 && vy > 0 && !quadFound[0] {
			quadAngles[0], quadFound[0] = ang, true
		} else if vx > 0 && vy < 0 && !quadFound[1] {
			quadAngles[1], quadFound[1] = ang, true
		} else if vx < 0 && vy < 0 && !quadFound[2] {
			quadAngles[2], quadFound[2] = ang, true
		} else if vx < 0 && vy > 0 && !quadFound[3] {
			quadAngles[3], quadFound[3] = ang, true
		}
	}
	require.True(t, quadFound[0] && quadFound[1] && quadFound[2] && quadFound[3])

	dw := s.Walls.CreateAtGrid(image.Pt(25, 25))
	dw.Flags4 = wall.FlagDoor
	door := diffNewServerObj(s)
	door.ObjClass = object.ClassDoor
	dUD, freeDUD := alloc.New(server.DoorUpdateData{})
	t.Cleanup(freeDUD)
	door.UpdateData = unsafe.Pointer(dUD)
	dw.Data = unsafe.Pointer(door)
	owner := diffNewServerObj(s)

	for qi, ang := range quadAngles {
		dUD.Angle = ang
		dUD.TargetAngle = ang
		expectedBlocked := int8(1)
		if qi == 1 || qi == 3 {
			expectedBlocked = 0
		}

		// Unlocked unowned door -> -1
		door.ObjOwner = nil
		dUD.Lock = 0
		require.Equal(t, int8(-1), s.sub_57B630(u, 25, 25))

		// Locked unowned door (u has no key) -> expectedBlocked
		dUD.Lock = 1
		require.Equal(t, expectedBlocked, s.sub_57B630(u, 25, 25))

		// Owned door: loop until we hit both Rand >= 50 (expectedBlocked) and Rand < 50 (-1).
		door.ObjOwner = owner
		sawBlock, sawPass := false, false
		for i := 0; i < 64 && (!sawBlock || !sawPass); i++ {
			r := s.sub_57B630(u, 25, 25)
			if r == expectedBlocked {
				sawBlock = true
			} else if r == -1 {
				sawPass = true
			}
		}
		require.True(t, sawBlock && sawPass)
	}

	// 3. sub_57B630 with Window (flying vs walking), Normal wall, Secret wall (closed vs open).
	ww := s.Walls.CreateAtGrid(image.Pt(26, 25))
	ww.Dir0 = 3
	ww.Flags4 = wall.FlagWindow
	u.ObjFlags = object.FlagActive
	require.Equal(t, int8(3), s.sub_57B630(u, 26, 25))
	u.ObjFlags = object.FlagActive | 0x4000
	require.Equal(t, int8(-1), s.sub_57B630(u, 26, 25))
	u.ObjFlags = object.FlagActive

	sw := s.Walls.CreateAtGrid(image.Pt(27, 25))
	sw.Dir0 = 4
	sw.Flags4 = wall.FlagSecret
	secData, freeSec := alloc.New(server.SecretWallData{})
	t.Cleanup(freeSec)
	sw.Data = unsafe.Pointer(secData)
	secData.Flags = 0
	secData.Progress = 5
	require.Equal(t, int8(4), s.sub_57B630(u, 27, 25))
	secData.Progress = 20
	require.Equal(t, int8(-1), s.sub_57B630(u, 27, 25))

	// 4. nox_xxx_pathfind_preCheckWalls_50C8D0 all 4 nudge directions.
	solid := s.Walls.CreateAtGrid(image.Pt(30, 30))
	solid.Dir0 = 2
	solid.Flags4 = 0
	for _, tc := range []struct {
		dx, dy float32
		ex, ey int32
	}{
		{0, -5, 30, 29}, // |dy|>=|dx|, dy<=0 -> Y--
		{0, +5, 30, 31}, // |dy|>=|dx|, dy>0 -> Y++
		{-5, 0, 29, 30}, // |dy|<|dx|, dx<=0 -> X--
		{+5, 0, 31, 30}, // |dy|<|dx|, dx>0 -> X++
	} {
		u.PosVec = types.Pointf{X: 30*23.0 + 11.5 + tc.dx, Y: 30*23.0 + 11.5 + tc.dy}
		gp := ntype.Point32{X: 30, Y: 30}
		s.nox_xxx_pathfind_preCheckWalls_50C8D0(u, &gp)
		require.Equal(t, ntype.Point32{X: tc.ex, Y: tc.ey}, gp)
	}

	// 5. sub_50C830: airborne/sub_534020 -> 1; normal tile -> 1; pit tile (tileN == 6) -> 0.
	u.ObjFlags = object.FlagActive | 0x4000
	require.Equal(t, int32(1), sub_50C830(u, 20, 20))
	u.ObjFlags = object.FlagActive
	require.Equal(t, int32(1), sub_50C830(u, 20, 20))

	// 6. Sub_50B810 (blocked by wall vs open).
	wallPos := gridCenter(30, 30)
	require.False(t, s.Sub_50B810(u, &wallPos))
	openPos := gridCenter(20, 20)
	require.True(t, s.Sub_50B810(u, &openPos))

	// 7. Sub_50CB20:
	// 7a. Found Flags8 & 0x40 cell -> returns Waypoint (or nil from Sub_518460).
	s.AI.Paths.MapIndex(40, 40).Flags8 |= 0x40
	start40 := gridCenter(39, 40)
	_ = s.Sub_50CB20(u, &start40)
	s.AI.Paths.MapIndex(40, 40).Flags8 &^= 0x40

	// 7b. Enclosed 1x1 box with no Flags8 & 0x40 -> returns nil!
	for _, pt := range []image.Point{{50, 49}, {50, 51}, {49, 50}, {51, 50}} {
		w := s.Walls.CreateAtGrid(pt)
		w.Dir0 = 2
	}
	boxPos := gridCenter(50, 50)
	require.Nil(t, s.Sub_50CB20(u, &boxPos))
}

func TestDifferentialAIPathFindFull(t *testing.T) {
	s := setupDiffAIWorld(t)
	noxflags.SetEngine(noxflags.EngineShowAI)
	t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineShowAI) })

	u, ud := diffNewMonster(t, s, gridCenter(20, 20))

	// 1. !s.AI.Paths.Valid() -> PathStatus = 2 and returns early.
	start := gridCenter(20, 20)
	goal := gridCenter(23, 20)
	s.nox_xxx_pathFind_50BA00(false, u, &start, &goal, nil, 0)
	require.Equal(t, 2, s.AI.Paths.PathStatus)

	// Now initialize AI paths.
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	s.AI.Paths.ResetIndex()

	// 2. Nox_xxx_creatureSetDetailedPath_50D220: both < 10 frames (early else) and >= 10 frames (generates path!).
	s.SetFrame(5)
	ud.Field70 = 0
	s.Nox_xxx_creatureSetDetailedPath_50D220(u, &goal)
	require.Equal(t, uint32(0), ud.Field2)

	s.SetFrame(50)
	u.ObjFlags = object.FlagActive
	s.Nox_xxx_creatureSetDetailedPath_50D220(u, &goal)
	require.Equal(t, 0, s.AI.Paths.PathStatus)

	// Also test with ObjFlags & 0x4000 (airborne ray 5 in x2==x00 && y2==y00).
	u.ObjFlags = object.FlagActive | 0x4000
	s.nox_xxx_pathFind_50BA00(false, u, &start, &goal, nil, 0)
	u.ObjFlags = object.FlagActive

	// 3. Nox_xxx_generateRetreatPath_50CA00 (far == true, depth limit a6 = 6 -> hits depth limit!).
	var pathBuf [40]types.Pointf
	u.PosVec = gridCenter(20, 20)
	farRef := gridCenter(19, 20)
	_ = s.Nox_xxx_generateRetreatPath_50CA00(pathBuf[:], u, &farRef)

	// 4. Exhausted search space (vn2 == nil inside a sealed 3x3 room around (60,60)).
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}
			w := s.Walls.CreateAtGrid(image.Pt(60+dx, 60+dy))
			w.Dir0 = 2
		}
	}
	inBox := gridCenter(60, 60)
	outBox := gridCenter(70, 70)
	s.nox_xxx_pathFind_50BA00(false, u, &inBox, &outBox, nil, 0)
	require.Equal(t, 2, s.AI.Paths.PathStatus)

	// 5. Exhausted visit node storage (huge open search with far==true and a6==0!).
	bigStart := gridCenter(100, 100)
	bigGoal := gridCenter(101, 100)
	s.nox_xxx_pathFind_50BA00(true, u, &bigStart, &bigGoal, nil, 0)
	require.Equal(t, 1, s.AI.Paths.PathStatus)

	// 6. Diagonal wall checks (ii == 4, 5, 6, 7) with various wall directions (both blocking & pass-through // nop)!
	// Place walls of directions 1, 4, 7, 8, 0, 3, 5, 6, 9, 10, 2 around a cluster so BFS evaluates all 4 diagonals
	// with both passing and continuing wall directions, plus CheckIndexFlags blocking diagonals!
	for _, dir := range []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10} {
		cx, cy := 10+int(dir)*5, 80
		// Surround (cx, cy) with cardinal walls of `dir` so diagonals ii=4..7 check both adjacent cells!
		for _, off := range []image.Point{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
			w := s.Walls.CreateAtGrid(image.Pt(cx+off.X, cy+off.Y))
			w.Dir0 = dir
		}
		pFrom := gridCenter(cx, cy)
		pTo := gridCenter(cx+2, cy+2)
		s.nox_xxx_pathFind_50BA00(false, u, &pFrom, &pTo, nil, 3)
	}
	// CheckIndexFlags blocking diagonal pass-through (FlagStaticBlocked on cardinal neighbors).
	s.AI.Paths.MapIndex(120, 81).Flags8 |= pathgrid.FlagStaticBlocked
	s.AI.Paths.MapIndex(121, 80).Flags8 |= pathgrid.FlagStaticBlocked
	pDiag := gridCenter(120, 80)
	pDiagTo := gridCenter(122, 82)
	s.nox_xxx_pathFind_50BA00(false, u, &pDiag, &pDiagTo, nil, 3)
	s.AI.Paths.MapIndex(120, 81).Flags8 &^= pathgrid.FlagStaticBlocked
	s.AI.Paths.MapIndex(121, 80).Flags8 &^= pathgrid.FlagStaticBlocked

	// 7. v63 != 0 (start cell fails preCheckWalls2 -> expands neighbors, hits both v43 true [v64=1] and v43 false,
	//    and prunes vn2 list in `if v64 != 0` with both v33==nil and v33!=nil!).
	s.AI.Paths.MapIndex(130, 80).Flags8 |= pathgrid.FlagStaticBlocked
	s.AI.Paths.MapIndex(131, 80).Flags8 |= pathgrid.FlagStaticBlocked
	s.AI.Paths.MapIndex(130, 79).Flags8 |= pathgrid.FlagStaticBlocked
	pStartBlocked := gridCenter(130, 80)
	pGoalBlocked := gridCenter(135, 80)
	// Run multiple times because ioff is random, ensuring both v33==nil and v33!=nil pruning paths fire!
	for i := 0; i < 16; i++ {
		s.nox_xxx_pathFind_50BA00(false, u, &pStartBlocked, &pGoalBlocked, nil, 3)
	}
	// Also trigger `!CheckIndexFlags(cur) && CheckIndexFlags(next)` inside `if v63 != 0`:
	// Start cell passes CheckIndexFlags (Flags8 == 0) but FAILS preCheckWalls2 (dynamic monster at (130,80)),
	// while neighbor (131, 80) has FlagStaticBlocked (CheckIndexFlags == true)!
	s.AI.Paths.MapIndex(130, 80).Flags8 &^= pathgrid.FlagStaticBlocked
	blocker := diffNewServerObj(s)
	blocker.ObjClass = object.ClassObstacle
	blocker.ObjFlags = 0
	blocker.PosVec = gridCenter(130, 80)
	blocker.NewPos = blocker.PosVec
	blocker.Shape.Kind = server.ShapeKindCircle
	blocker.Shape.Circle.R = 10
	blocker.Shape.Circle.R2 = 100
	blocker.UpdateCollider(blocker.PosVec)
	origList := s.Objs.List
	blocker.ObjNext = origList
	s.Objs.List = blocker
	s.SetFrame(s.Frame() + 20)
	s.AI.Paths.IndexObjects()
	s.Objs.List = origList
	blocker.ObjNext = nil
	s.AI.Paths.MapIndex(131, 80).Flags8 |= pathgrid.FlagStaticBlocked
	s.AI.Paths.MapIndex(130, 79).Flags8 |= pathgrid.FlagStaticBlocked
	require.False(t, s.AI.Paths.CheckIndexFlags(u, 130, 80))
	require.False(t, s.AI.Paths.Nox_xxx_pathfind_preCheckWalls2_50B8A0(u, 130, 80))
	require.True(t, s.AI.Paths.CheckIndexFlags(u, 131, 80))
	for i := 0; i < 8; i++ {
		s.nox_xxx_pathFind_50BA00(false, u, &pStartBlocked, &pGoalBlocked, nil, 2)
	}
	s.AI.Paths.MapIndex(131, 80).Flags8 &^= pathgrid.FlagStaticBlocked
	s.AI.Paths.MapIndex(130, 79).Flags8 &^= pathgrid.FlagStaticBlocked

	// 8. v61 == true (start cell fails fnc, some neighbors pass fnc -> v65=1, some fail -> prunes vn2 with both v33==nil and v33!=nil).
	pFncStart := gridCenter(140, 80)
	pFncGoal := gridCenter(145, 80)
	for i := 0; i < 8; i++ {
		s.nox_xxx_pathFind_50BA00(false, u, &pFncStart, &pFncGoal, func(_ *server.Object, x, y int) bool {
			// Start (140,80) fails; x > 140 passes; x <= 140 fails!
			return x > 140
		}, 3)
	}
	// Also cover v61 == false && !v44 (fnc fails on a neighbor when start passed fnc).
	s.nox_xxx_pathFind_50BA00(false, u, &pFncStart, &pFncGoal, func(_ *server.Object, x, y int) bool {
		return x != 141
	}, 3)

	// 9. Sub_50AC20 != 0 (ClassHole portal node: both normal v32!=nil AND exhausted v32==nil!).
	hole := diffNewServerObj(s)
	hole.ObjClass = object.ClassHole
	hole.ObjFlags = object.FlagActive | object.FlagEnabled
	holePos := types.Pointf{X: 150 * 23.0, Y: 80 * 23.0}
	hole.PosVec = holePos
	hole.NewPos = holePos
	hole.Shape.Kind = server.ShapeKindCircle
	hole.Shape.Circle.R = 15
	hole.UpdateCollider(holePos)
	holeCD, freeHoleCD := alloc.New(server.HoleCollideData{})
	t.Cleanup(freeHoleCD)
	holeCD.X = 155 * 23
	holeCD.Y = 80 * 23
	hole.CollideData = unsafe.Pointer(holeCD)
	s.Map.AddObjectToIndex(hole)
	s.AI.Paths.MapIndex(150, 80).Flags8 |= server.AIIndexHole

	pHoleStart := gridCenter(150, 80)
	pHoleGoal := gridCenter(156, 80)
	s.nox_xxx_pathFind_50BA00(false, u, &pHoleStart, &pHoleGoal, nil, 4)

	// Trigger v32 == nil in Sub_50AC20: a sealed 1x1 room at (160,80) with a self-looping hole!
	// Because Sub_50AC20 doesn't check MapIndex.Index0, each wave emits a new node at (160,80) until all 1024 visit nodes are exhausted right at v32 == nil!
	for _, off := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
		w := s.Walls.CreateAtGrid(image.Pt(160+off.X, 80+off.Y))
		w.Dir0 = 2
	}
	selfHole := diffNewServerObj(s)
	selfHole.ObjClass = object.ClassHole
	selfHole.ObjFlags = object.FlagActive | object.FlagEnabled
	selfPos := types.Pointf{X: 160 * 23.0, Y: 80 * 23.0}
	selfHole.PosVec = selfPos
	selfHole.NewPos = selfPos
	selfHole.Shape.Kind = server.ShapeKindCircle
	selfHole.Shape.Circle.R = 15
	selfHole.UpdateCollider(selfPos)
	selfCD, freeSelfCD := alloc.New(server.HoleCollideData{})
	t.Cleanup(freeSelfCD)
	selfCD.X = 160 * 23
	selfCD.Y = 80 * 23
	selfHole.CollideData = unsafe.Pointer(selfCD)
	s.Map.AddObjectToIndex(selfHole)
	s.AI.Paths.MapIndex(160, 80).Flags8 |= server.AIIndexHole
	pSelfHole := gridCenter(160, 80)
	s.nox_xxx_pathFind_50BA00(true, u, &pSelfHole, &pHoleGoal, nil, 0)
	require.Equal(t, 1, s.AI.Paths.PathStatus)

	// 10. sub_50C830 == 0 (pit tile == 6) in both (x2,y2)!=(x00,y00) and (x2,y2)==(x00,y00)!
	// Load a v4 FloorMap with tile 6 covering floor cells (tx=15..17, ty=15..17) -> grid cells ~(30..34, 30..34).
	var fbuf bytes.Buffer
	_ = binary.Write(&fbuf, binary.LittleEndian, uint16(4)) // ver=4
	_ = binary.Write(&fbuf, binary.LittleEndian, [4]int32{})
	for tx := 15; tx <= 17; tx++ {
		for ty := 15; ty <= 17; ty++ {
			key := uint16(0x8000 | 0x80 | (tx << 8) | ty)
			_ = binary.Write(&fbuf, binary.LittleEndian, key)
			fbuf.Write([]byte{6, 0, 0, 0, 0, 0}) // First = tile 6
			fbuf.Write([]byte{6, 0, 0, 0, 0, 0}) // Second = tile 6
		}
	}
	_ = binary.Write(&fbuf, binary.LittleEndian, uint16(0xFFFF))
	flPath := filepath.Join(t.TempDir(), "floor.bin")
	diffWriteFile(t, flPath, fbuf.Bytes())
	require.NoError(t, cryptfile.OpenGlobal(flPath, cryptfile.ReadOnly, -1))
	require.NoError(t, legacy.Nox_server_mapRWFloorMap_422230(nil, nil))
	cryptfile.Close()

	// Direct check: sub_50C830 returns 0 on pit tile (32, 32).
	u.ObjFlags = object.FlagActive
	u.ObjSubClass = 0
	require.Equal(t, int32(0), sub_50C830(u, 32, 32))

	// Pathfind from (29, 32) toward (32, 32) (pit goal!) and (35, 32) (pit intermediate!), with wall blocking direct ray so BFS hits sub_50C830 == 0 for both!
	pPitStart := gridCenter(31, 32)
	pPitGoal := gridCenter(32, 32)
	// Put a wall-like obstacle or non-direct ray: put a monster blocking MapTraceObstacles between (31,32) and (32,32) so x2==x00&&y2==y00 falls through to sub_50C830!
	pitBlocker, _ := diffNewMonster(t, s, types.Pointf{X: float32(31*23 + 22), Y: float32(32*23 + 11)})
	s.Map.AddObjectToIndex(pitBlocker)
	s.nox_xxx_pathFind_50BA00(false, u, &pPitStart, &pPitGoal, nil, 3)

	pPitBeyond := gridCenter(35, 32)
	s.nox_xxx_pathFind_50BA00(false, u, &pPitStart, &pPitBeyond, nil, 3)
}
