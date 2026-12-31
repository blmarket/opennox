package client

import (
	"image"
	"math"
	"sync"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

var (
	sightMemmapOnce sync.Once
	testBlob581450  [23472]byte
	testBlob587000  [316820]byte
	testBlob85B3FC  [1029636]byte
)

func initTestSightMemmap(t *testing.T) {
	t.Helper()
	sightMemmapOnce.Do(func() {
		if b := memmap.BlobByAddr(0x581450); b == nil || len(b.Data) == 0 {
			memmap.RegisterBlobData(0x581450, "byte_581450", testBlob581450[:])
		}
		if b := memmap.BlobByAddr(0x587000); b == nil || len(b.Data) == 0 {
			memmap.RegisterBlobData(0x587000, "byte_587000", testBlob587000[:])
		}
		if b := memmap.BlobByAddr(0x85B3FC); b == nil || len(b.Data) == 0 {
			memmap.RegisterBlobData(0x85B3FC, "byte_85B3FC", testBlob85B3FC[:])
		}
		blobdata.InitData()
		scaleSin := *memmap.PtrFloat64(0x581450, 7200)
		for i := 0; i < 4096; i++ {
			val := int64(math.Sin(float64(i)*0.0015339808) * scaleSin)
			*memmap.PtrUint32(0x85B3FC, 12260+4*uintptr(i)) = uint32(val)
		}
	})
}

type fakeWallChecker struct {
	walls map[image.Point]*server.Wall
	defs  map[int]*server.WallDef
}

func (f *fakeWallChecker) GetWallAtGrid(pos image.Point) *server.Wall {
	return f.walls[pos]
}

func (f *fakeWallChecker) DefByInd(i int) *server.WallDef {
	return f.defs[i]
}

func TestDifferentialSightAnglesAndTrig(t *testing.T) {
	initTestSightMemmap(t)

	// sightAngle conversions and normalization.
	a0 := sightAngleFromRad(math.Pi / 2)
	require.InDelta(t, math.Pi/2, a0.Rad(), 1e-3)
	require.InDelta(t, 90.0, a0.Angle(), 0.1)
	require.Equal(t, int32(sightAngVal1), a0.ConvA())
	require.Equal(t, sightAngle(100), sightAngle(100-sightAngSz).Normalize())
	require.Equal(t, sightAngle(100), sightAngle(100+sightAngSz).Normalize())
	require.Equal(t, sightAngle(100), sightAngle(100).Normalize())

	var s clientSight
	s.Init(640, 480)
	defer s.Free()

	// sub_4CA8B0: a2==0 (a1<=0, a1>0), all 4 quadrants, and index clamp.
	require.Equal(t, sightAngle(56250), s.sub_4CA8B0(-10, 0))
	require.Equal(t, sightAngle(56250), s.sub_4CA8B0(0, 0))
	require.Equal(t, sightAngle(18750), s.sub_4CA8B0(10, 0))
	q1 := s.sub_4CA8B0(10, 10)
	q2 := s.sub_4CA8B0(10, -10)
	q3 := s.sub_4CA8B0(-10, -10)
	q4 := s.sub_4CA8B0(-10, 10)
	require.True(t, q1 > 0 && q1 < sightAngHalfSize/2)
	require.True(t, q2 > sightAngHalfSize/2 && q2 < sightAngHalfSize)
	require.True(t, q3 > sightAngHalfSize && q3 < 3*sightAngHalfSize/2)
	require.True(t, q4 > 3*sightAngHalfSize/2 && q4 < sightAngSz)
	// Clamped index when |a1|*1000/|a2| >= len(angleTable).
	qClamp := s.sub_4CA8B0(200000, 1)
	require.Equal(t, s.angleTable[len(s.angleTable)-1], qClamp)

	// sightFarAtAngleY (negative, >= sightAngVal4, in-range) & sightFarAtAngleX.
	require.Equal(t, sightFarAtAngleY(0), sightFarAtAngleY(sightAngVal4))
	require.Equal(t, sightFarAtAngleY(sightAngVal4-100), sightFarAtAngleY(-100))
	require.Greater(t, sightFarAtAngleX(0), 0)

	// sub_414C50: x!=0, x==0 & y>0, x==0 & y<=0.
	require.NotEqual(t, math.MaxInt32, sub_414C50(sightAngVal1/2))
	// At ang = sightAngVal1, sightAngVal1 - ang = 0 -> x = sin(0) = 0, y = sin(pi/2) > 0.
	require.Equal(t, math.MaxInt32, sub_414C50(sightAngVal1))
	// Force entry for ang = sightAngVal3 (x = sin(pi)) to 0 to cover y <= 0 branch cleanly.
	idxPi := ((sightAngVal2 << 12) / sightAngVal4) * 4
	ptrPi := memmap.PtrUint32(0x85B3FC, uintptr(idxPi+12260))
	origPi := *ptrPi
	*ptrPi = 0
	t.Cleanup(func() { *ptrPi = origPi })
	wantOverflow := 1
	wantOverflow += math.MaxInt32
	require.Equal(t, wantOverflow, sub_414C50(sightAngVal3))
}

func TestDifferentialSightGeometryHelpers(t *testing.T) {
	initTestSightMemmap(t)

	// sub_4CA960 all switch cases (1, 2, 4, 6, 8, 9, default).
	ray := types.Rectf{Min: types.Pointf{X: 0, Y: 0}, Max: types.Pointf{X: 100, Y: 100}}
	gpos := ntype.Point32{X: 2, Y: 2}
	for _, typ := range []byte{1, 2, 4, 6, 8, 9} {
		pt := sub_4CA960(gpos, typ, ray)
		require.NotEqual(t, types.Pointf{}, pt, "typ=%d", typ)
	}
	require.Equal(t, types.Pointf{}, sub_4CA960(gpos, 99, ray))

	// sub_4CAA90: vertical, horizontal, slope==-1, frac > 0.5, frac < -0.5, frac in [-0.5,0.5], clamp min/max/in.
	pos := ntype.Point32{X: 46, Y: 46}
	pVert := sub_4CAA90(pos, types.Rectf{Min: types.Pointf{X: 50, Y: 0}, Max: types.Pointf{X: 50, Y: 100}}, 0, 23)
	require.Equal(t, float32(50), pVert.X)
	pHoriz := sub_4CAA90(pos, types.Rectf{Min: types.Pointf{X: 0, Y: 55}, Max: types.Pointf{X: 100, Y: 55}}, 0, 23)
	require.Equal(t, float32(55), pHoriz.Y)
	// Slope == -1.0
	_ = sub_4CAA90(pos, types.Rectf{Min: types.Pointf{X: 10, Y: 20}, Max: types.Pointf{X: 20, Y: 10}}, 0, 23)
	// Positive frac > 0.5 and in-range
	_ = sub_4CAA90(pos, types.Rectf{Min: types.Pointf{X: 0, Y: 0}, Max: types.Pointf{X: 10, Y: 13}}, 0, 23)
	// Negative result with frac < -0.5 AND out.X < v22 (clamps to v22):
	// pos=(0,0), dpx=0, dpy=23 => v8=22, v22=0; rect=(0,26)->(10,23) => v13=-0.3, v15=-4/0.7=-5.714 -> frac=-0.714 < -0.5.
	pClampMin := sub_4CAA90(ntype.Point32{X: 0, Y: 0}, types.Rectf{Min: types.Pointf{X: 0, Y: 26}, Max: types.Pointf{X: 10, Y: 23}}, 0, 23)
	require.Equal(t, float32(0), pClampMin.X)
	// Clamped to v23 (out.X > v23)
	_ = sub_4CAA90(pos, types.Rectf{Min: types.Pointf{X: 100, Y: 0}, Max: types.Pointf{X: 200, Y: 50}}, 0, 23)

	// sub_4CAC30: vertical, horizontal, slope==+1, frac > 0.5, frac < -0.5, clamp min/max/in.
	qVert := sub_4CAC30(pos, types.Rectf{Min: types.Pointf{X: 50, Y: 0}, Max: types.Pointf{X: 50, Y: 100}}, 0, 23)
	require.Equal(t, float32(50), qVert.X)
	qHoriz := sub_4CAC30(pos, types.Rectf{Min: types.Pointf{X: 0, Y: 55}, Max: types.Pointf{X: 100, Y: 55}}, 0, 23)
	require.Equal(t, float32(55), qHoriz.Y)
	// Slope == +1.0
	_ = sub_4CAC30(pos, types.Rectf{Min: types.Pointf{X: 10, Y: 10}, Max: types.Pointf{X: 20, Y: 20}}, 0, 23)
	// Positive frac > 0.5
	_ = sub_4CAC30(pos, types.Rectf{Min: types.Pointf{X: 0, Y: 0}, Max: types.Pointf{X: 3, Y: 10}}, 0, 23)
	// Negative frac < -0.5 (hit negative intersection X)
	_ = sub_4CAC30(ntype.Point32{X: -10, Y: 50}, types.Rectf{Min: types.Pointf{X: 0, Y: 0}, Max: types.Pointf{X: 7, Y: -10}}, 0, 23)
	// Clamped to min & max
	_ = sub_4CAC30(pos, types.Rectf{Min: types.Pointf{X: 0, Y: 100}, Max: types.Pointf{X: 10, Y: 90}}, 0, 23)
	_ = sub_4CAC30(pos, types.Rectf{Min: types.Pointf{X: 200, Y: 0}, Max: types.Pointf{X: 210, Y: 200}}, 0, 23)

	// sub_57BA30: Cohen-Sutherland clipping against all 4 edges + trivial accept/reject + swap.
	clipRect := image.Rect(10, 10, 100, 100)
	// Trivial accept.
	p1, p2 := image.Pt(20, 20), image.Pt(80, 80)
	require.Equal(t, 1, sub_57BA30(&p1, &p2, clipRect))
	// Trivial reject (same side: left, right, top, bottom).
	p1, p2 = image.Pt(0, 50), image.Pt(5, 60)
	require.Equal(t, 0, sub_57BA30(&p1, &p2, clipRect))
	p1, p2 = image.Pt(110, 50), image.Pt(120, 60)
	require.Equal(t, 0, sub_57BA30(&p1, &p2, clipRect))
	p1, p2 = image.Pt(50, 0), image.Pt(60, 5)
	require.Equal(t, 0, sub_57BA30(&p1, &p2, clipRect))
	p1, p2 = image.Pt(50, 110), image.Pt(60, 120)
	require.Equal(t, 0, sub_57BA30(&p1, &p2, clipRect))
	// Clip from all 4 edges & swap (p1 inside, p2 outside).
	p1, p2 = image.Pt(50, 50), image.Pt(150, 150) // swaps, clips bottom & right
	require.Equal(t, 1, sub_57BA30(&p1, &p2, clipRect))
	require.Equal(t, image.Pt(50, 50), p1)
	require.Equal(t, image.Pt(100, 100), p2)
	p1, p2 = image.Pt(-20, -20), image.Pt(50, 50) // clips top & left
	require.Equal(t, 1, sub_57BA30(&p1, &p2, clipRect))
	require.Equal(t, image.Pt(10, 10), p1)
	p1, p2 = image.Pt(-20, 50), image.Pt(150, 50) // clips left & right
	require.Equal(t, 1, sub_57BA30(&p1, &p2, clipRect))
	require.Equal(t, image.Pt(10, 50), p1)
	require.Equal(t, image.Pt(100, 50), p2)

	// sub_427C80: segment intersection covering all bounding-box and determinant branches.
	// Note: sub_427C80 interprets Rectangle{Min, Max} as a directed segment without canonicalizing.
	seg := func(x1, y1, x2, y2 int) image.Rectangle {
		return image.Rectangle{Min: image.Pt(x1, y1), Max: image.Pt(x2, y2)}
	}
	// X disjoint with v8<=0 and v8>0, and v4-v2 < 0.
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(20, 0, 30, 10)))
	require.False(t, sub_427C80(seg(10, 0, 0, 10), seg(30, 0, 20, 10)))
	require.False(t, sub_427C80(seg(20, 0, 30, 10), seg(10, 0, 0, 10)))
	// Y disjoint with v11<=0 and v11>0, and v19-v3 < 0.
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(0, 20, 10, 30)))
	require.False(t, sub_427C80(seg(0, 10, 10, 0), seg(0, 30, 10, 20)))
	require.False(t, sub_427C80(seg(0, 20, 10, 30), seg(0, 10, 10, 0)))
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(0, 30, 10, 20))) // v11 > 0, v10 < v17
	require.False(t, sub_427C80(seg(0, 20, 10, 30), seg(0, 10, 10, 0))) // v11 > 0, v21 < v23
	// Determinant v15 > 0: v14 < 0, v14 > v15, v16 < 0, v16 > v15, and true intersection.
	require.True(t, sub_427C80(seg(0, 0, 10, 10), seg(0, 10, 10, 0)))
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(10, 2, 2, 0)))  // v15=60>0, v14=-4<0
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(8, 10, 0, 8)))  // v15=60>0, v14=64>v15
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(10, 4, 6, 3)))  // v15=30>0, v16=60>v15
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(4, 7, 0, 6)))   // v15=30>0, v16=-30<0
	// Determinant v15 <= 0 (reverse segment direction): true, v14 out of range, v16 out of range.
	require.True(t, sub_427C80(seg(0, 0, 10, 10), seg(10, 0, 0, 10)))
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(2, 0, 10, 2)))  // v15=-60<=0, v14=+4>0
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(6, 3, 10, 4)))  // v15=-30<=0, v16 out of range
	require.False(t, sub_427C80(seg(0, 0, 10, 10), seg(0, 6, 4, 7)))
}

func TestDifferentialSightIntervalAndArrays(t *testing.T) {
	initTestSightMemmap(t)

	var s clientSight
	s.Init(640, 480)
	defer s.Free()
	// Also test Free() when already nil.
	var sEmpty clientSight
	sEmpty.Free()

	// SightObject.UID for all kinds.
	dr := &Drawable{NetCode32: 555}
	require.Equal(t, uint32(0), (&SightObject{Kind56: sightKindOK}).UID())
	require.Equal(t, uint32(0), (&SightObject{Kind56: sightKindView1}).UID())
	require.Equal(t, uint32(3+(4<<8)), (&SightObject{Kind56: sightKindWall, WallPos: ntype.Point32{X: 3, Y: 4}}).UID())
	require.Equal(t, uint32(555), (&SightObject{Kind56: sightKindDrCircle, Drawable: dr}).UID())

	// sightArrFindFirst on empty array, j<0, j>=0.
	a := s.newStruct()
	a.Ang40, a.Ang44, a.Field48 = 100, 200, 1
	b := s.newStruct()
	b.Ang40, b.Ang44, b.Field48 = 300, 400, 1
	cObj := s.newStruct()
	cObj.Ang40, cObj.Ang44, cObj.Field48 = 500, 600, 1

	require.Equal(t, 0, s.sightArrFindFirst(a))
	s.sightArrInsert(b)
	s.sightArrInsert(a)
	s.sightArrInsert(cObj)
	require.Equal(t, 0, s.sightArrFindFirst(&SightObject{Ang40: 50}))
	require.Equal(t, 1, s.sightArrFindFirst(&SightObject{Ang40: 550}))
	require.Equal(t, 0, s.sightArrFind(a))
	require.Equal(t, 1, s.sightArrFind(b))
	require.Equal(t, 2, s.sightArrFind(cObj))
	// sightArrFind panics when missing.
	require.Panics(t, func() { s.sightArrFind(&SightObject{Ang40: 999}) })
	require.Equal(t, 1, s.sightArrRemove(b))
	require.Equal(t, 2, s.sightStructArrSize)

	// Exhaustively exercise every branch of sub_498380.
	mk := func(a40, a44 sightAngle, dist int32) *SightObject {
		o := s.newStruct()
		o.Ang40 = a40
		o.Ang44 = a44
		o.DistSq32 = dist
		o.Field48 = 1
		return o
	}
	// Disjoint: v3 < v2, and v4 > v5.
	s.sub_498380(mk(200, 300, 10), mk(50, 100, 10))
	s.sub_498380(mk(50, 100, 10), mk(200, 300, 10))
	// v4 < v2 && v3 <= v5:
	//   ss1 farther, partial overlap -> ss1.Ang40 = v3+1
	o1, o2 := mk(100, 200, 50), mk(50, 150, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, sightAngle(151), o1.Ang40)
	require.Equal(t, byte(1), o1.Field48)
	//   ss1 farther, exact right edge v3 == v5 -> ss1.Field48 = 0
	o1, o2 = mk(100, 150, 50), mk(50, 150, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, byte(0), o1.Field48)
	//   ss1 closer -> ss2.Ang44 = v2-1
	o1, o2 = mk(100, 200, 10), mk(50, 150, 50)
	s.sub_498380(o1, o2)
	require.Equal(t, sightAngle(99), o2.Ang44)
	// v4 < v2 && v3 > v5 (ss2 strictly contains ss1):
	//   ss1 closer -> splits ss2 and pushes tail to listZzz
	o1, o2 = mk(100, 200, 10), mk(50, 300, 50)
	s.sub_498380(o1, o2)
	require.Equal(t, sightAngle(99), o2.Ang44)
	require.NotNil(t, s.nextListZzz())
	//   ss1 farther -> ss1.Field48 = 0
	o1, o2 = mk(100, 200, 50), mk(50, 300, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, byte(0), o1.Field48)
	// v4 >= v2 && v3 <= v5 (ss1 contains ss2):
	//   ss1 farther, strict -> splits ss1
	o1, o2 = mk(50, 300, 50), mk(100, 200, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, sightAngle(99), o1.Ang44)
	require.NotNil(t, s.nextListZzz())
	//   ss1 farther, exact match (v4==v2 && v3==v5) -> both v16>v15 and v18>v17 set Field48=0
	o1, o2 = mk(100, 200, 50), mk(100, 200, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, byte(0), o1.Field48)
	tail := s.nextListZzz()
	require.NotNil(t, tail)
	require.Equal(t, byte(0), tail.Field48)
	//   ss1 closer -> ss2.Field48 = 0
	o1, o2 = mk(50, 300, 10), mk(100, 200, 50)
	s.sub_498380(o1, o2)
	require.Equal(t, byte(0), o2.Field48)
	// v4 >= v2 && v3 > v5:
	//   ss1 farther, v4 > v2 -> ss1.Ang44 = v4-1, returns early
	o1, o2 = mk(50, 200, 50), mk(100, 300, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, sightAngle(99), o1.Ang44)
	require.Equal(t, byte(1), o1.Field48)
	//   ss1 farther, v4 == v2 -> ss1.Field48 = 0
	o1, o2 = mk(100, 200, 50), mk(100, 300, 10)
	s.sub_498380(o1, o2)
	require.Equal(t, byte(0), o1.Field48)
	//   ss1 closer -> ss2.Ang40 = v5+1
	o1, o2 = mk(50, 200, 10), mk(100, 300, 50)
	s.sub_498380(o1, o2)
	require.Equal(t, sightAngle(201), o2.Ang40)

	// procZzz: break on ss2.Ang40 > ss.Ang44, discard ss, remove occluded ss2.
	s.sightStructArrSize = 0
	s.sightArrInsert(mk(10, 50, 50))
	s.sightArrInsert(mk(200, 300, 10))
	s.procZzz(mk(10, 50, 10))  // occludes [10,50] (removes ss2) and breaks at [200,300]
	s.procZzz(mk(210, 250, 99)) // discarded because [200,300] is closer
	require.Equal(t, 2, s.sightStructArrSize)
}

func TestDifferentialSightFullPipelineAndDebug(t *testing.T) {
	initTestSightMemmap(t)

	c := newTestClient(t, nil)
	c.Server.Walls.Init()
	pix, vp := attachTestFramebuffer(c, 320, 240)
	c.InitDrawableLists()
	c.Objs.Init(32)
	c.Sight.Init(320, 240)
	t.Cleanup(func() {
		c.Sight.Free()
		c.Objs.Free()
		c.FreeDrawableLists()
		c.Server.Walls.Free()
	})

	// Test Nox_xxx_drawBlack_496150_E directly with a rich fakeWallChecker covering all wall types & flags!
	vp.World = image.Rect(0, 0, 320, 240)
	c.Sight.sightReset(vp) // viewCenter = (160, 120)

	// Edge case: negative height viewport returns early, and zero-width viewport hits v7 > v74 continue.
	vpNeg := *vp
	vpNeg.Size.Y = -50
	c.Sight.Nox_xxx_drawBlack_496150_E(&vpNeg, &fakeWallChecker{}, func(image.Point, byte) int8 { return 0 }, c.DrawListAppendWallYyy)
	vpNarrow := *vp
	vpNarrow.Size.X = 0
	vpNarrow.Size.Y = 60
	c.Sight.Nox_xxx_drawBlack_496150_E(&vpNarrow, &fakeWallChecker{}, func(image.Point, byte) int8 { return 0 }, c.DrawListAppendWallYyy)

	// Pick a bitmask table index in memmap 0x587000+161764 that has bits 1,2,4,8 set across entries.
	var maskIndices []int8
	var foundBits byte
	for idx := int8(2); idx < 20 && foundBits != 0x0F; idx++ {
		v := memmap.Uint8(0x587000, uintptr(idx)+161764)
		if v&^foundBits != 0 {
			maskIndices = append(maskIndices, idx)
			foundBits |= v & 0x0F
		}
	}
	require.Equal(t, byte(0x0F), foundBits, "expected memmap wall mask table to cover bits 1,2,4,8")

	fw := &fakeWallChecker{
		walls: make(map[image.Point]*server.Wall),
		defs: map[int]*server.WallDef{
			0: {Flags32: 0 | 4}, // non-blocking (Flags32&1==0) + Flag4 (calls addWall)
			1: {Flags32: 1},     // blocking wall
		},
	}
	// Note: Nox_xxx_drawBlack_496150_E visits grid points where (gx+gy)%2 == 0.
	// ViewCenter is (160, 120) => grid ~(7, 5).
	addGridWall := func(gx, gy int, tile byte, flags wall.Flags) *server.Wall {
		w := &server.Wall{X5: byte(gx), Y6: byte(gy), Tile1: tile, Flags4: flags}
		fw.walls[image.Pt(gx, gy)] = w
		return w
	}
	wNonBlockBack := addGridWall(4, 2, 0, 0)         // y*23 <= 120
	wNonBlockFront := addGridWall(6, 8, 0, 0)        // y*23 > 120
	wWinNear := addGridWall(7, 5, 1, wall.FlagWindow) // near center (< 3600 dist^2)
	wWinFar := addGridWall(2, 2, 1, wall.FlagWindow)  // far from center
	addGridWall(10, 4, 1, 0)                          // v10 == 0 -> wall type 9 (also wraps angle 0? let's put one right of center!)
	addGridWall(10, 6, 1, 0)                          // v10 == 1 -> wall type 6 (wraps across +X axis!)
	addGridWall(8, 2, 1, 0)                           // v10 == -1 (skipped)

	doorMap := map[image.Point]int8{
		image.Pt(4, 2):  0,
		image.Pt(6, 8):  0,
		image.Pt(7, 5):  0,
		image.Pt(2, 2):  0,
		image.Pt(10, 4): 0,
		image.Pt(10, 6): 1,
		image.Pt(8, 2):  -1,
	}
	// Place mask walls around viewCenter (including one directly to the right on y=5, gx=11 so it wraps across angle 0!).
	extraPts := []image.Point{{11, 5}, {4, 4}, {6, 4}, {8, 6}, {4, 8}}
	for i, idx := range maskIndices {
		pt := extraPts[i]
		addGridWall(pt.X, pt.Y, 1, 0)
		doorMap[pt] = idx
	}

	c.Sight.Nox_xxx_drawBlack_496150_E(vp, fw, func(p image.Point, _ byte) int8 {
		if v, ok := doorMap[p]; ok {
			return v
		}
		return 0
	}, c.DrawListAppendWallYyy)
	require.True(t, wNonBlockBack.Flags4.Has(wall.Flag1))
	require.False(t, wNonBlockBack.Flags4.Has(wall.FlagFront))
	require.True(t, wNonBlockFront.Flags4.Has(wall.FlagFront))
	require.True(t, wWinNear.Flags4.Has(wall.Flag1))
	require.False(t, wWinFar.Flags4.Has(wall.Flag1))
	require.Len(t, c.WallsYyy, 2)

	// Explicitly exercise newFromWall wrapping across angle 0 (directly east of center).
	c.Sight.newFromWall(10, 5, 9) // (230..253, 115..138) straddles y=120 east of x=160!
	c.Sight.procListZzz()         // drain sightListZzz before next sightReset!

	// Add drawables to List2 covering:
	// - invisible drawable (skipped)
	// - circles (normal + straddling +X axis for angle wrap)
	// - doors (subclass&4==0 normal + straddling +X axis, and subclass&4!=0 skipped)
	// - boxes in all 8 octants around viewCenter(160,120) + straddling +X axis!
	var list2Head *Drawable
	pushList2 := func(dr *Drawable) {
		dr.Field_90 = list2Head
		list2Head = dr
	}
	mkDr := func(pos image.Point, cls object.Class, sub object.SubClass, kind server.ShapeKind) *Drawable {
		dr := c.Objs.New()
		dr.NetCode32 = uint32(pos.X*1000 + pos.Y)
		dr.PosVec = pos
		dr.ObjClass = cls
		dr.ObjSubClass = sub
		dr.Shape.Kind = kind
		if kind == server.ShapeKindCircle {
			dr.Shape.Circle.R = 12
		} else if kind == server.ShapeKindBox {
			dr.Shape.Box.W = 24
			dr.Shape.Box.H = 24
			dr.Shape.Box.Calc()
		}
		pushList2(dr)
		return dr
	}
	invDr := mkDr(image.Pt(180, 120), object.ClassImmobile, 0, server.ShapeKindCircle)
	invDr.Buffs = 1 << uint(server.ENCHANT_INVISIBLE)

	mkDr(image.Pt(120, 90), object.ClassImmobile, 0, server.ShapeKindCircle)
	mkDr(image.Pt(220, 120), object.ClassImmobile, 0, server.ShapeKindCircle) // wraps angle 0!

	// Doors: ClassDoor has bit 7 (0x80) set so int8(byte(dr.Class())) < 0.
	doorOpen := mkDr(image.Pt(200, 120), object.ClassDoor, 4, server.ShapeKindBox)
	doorOpen.Field_74_4 = 0
	doorNormal := mkDr(image.Pt(120, 150), object.ClassDoor, 0, server.ShapeKindBox)
	doorNormal.Field_74_4 = 0
	// Find a door angle index with non-zero dy so the door segment straddles y=120 east of viewCenter(160,120).
	var wrapDir byte
	var wrapDY int
	for d := 0; d < 16; d++ {
		dy := int(memmap.Int32(0x587000, uintptr(d*8)+196188))
		if dy != 0 {
			wrapDir = byte(d)
			wrapDY = dy
			break
		}
	}
	require.NotZero(t, wrapDY)
	for _, dp := range []image.Point{
		{210, 120 - wrapDY/2},
		{110, 120 - wrapDY/2},
		{160, 70},
		{160, 170},
	} {
		d := mkDr(dp, object.ClassDoor, 0, server.ShapeKindBox)
		d.Field_74_4 = wrapDir
	}

	// Boxes in all 8 directions around (160, 120) so sub_497B80 hits every switch case (0,1,3,4,5,7,8,9) + interior!
	boxOffsets := []image.Point{
		{0, -60},    // N
		{60, -60},   // NE
		{60, 0},     // E (also wraps angle 0!)
		{60, 60},    // SE
		{0, 60},     // S
		{-60, 60},   // SW
		{-60, 0},    // W
		{-60, -60},  // NW
		{0, 0},      // interior
	}
	for _, off := range boxOffsets {
		mkDr(image.Pt(160+off.X, 120+off.Y), object.ClassImmobile, 0, server.ShapeKindBox)
	}
	c.Objs.List2 = list2Head

	// Run full Nox_xxx_drawBlack_496150 with Debug.ShowSight enabled!
	c.Debug.ShowSight = true
	c.Nox_xxx_drawBlack_496150(vp)
	require.Greater(t, len(c.Sight.GetSightPoints()), 3)
	require.NotEmpty(t, c.Debug.showSightData)

	// Exercise sightObjVec for every SightObject kind including non-intersecting fallback branches!
	c.Sight.sightViewCenter = image.Pt(160, 120)
	// default kind
	pA, pB := c.Sight.sightObjVec(vp, &SightObject{Kind56: sightKindOK})
	require.Equal(t, types.Pointf{}, pA)
	require.Equal(t, types.Pointf{}, pB)
	// Door, Circle, Box1..6 with rays pointing opposite direction to trigger !ok fallback!
	boxDr := mkDr(image.Pt(200, 150), object.ClassImmobile, 0, server.ShapeKindBox)
	circDr := mkDr(image.Pt(200, 150), object.ClassImmobile, 0, server.ShapeKindCircle)
	for _, k := range []sightObjKind{
		sightKindDrDoor, sightKindDrCircle,
		sightKindDrBox1, sightKindDrBox2, sightKindDrBox3, sightKindDrBox4, sightKindDrBox5, sightKindDrBox6,
	} {
		dr := boxDr
		if k == sightKindDrDoor {
			dr = doorNormal
		} else if k == sightKindDrCircle {
			dr = circDr
		}
		// Ray pointing away (angle ~225 deg) misses segment -> hits !ok fallback for both pp1 and pp2.
		ss := &SightObject{Kind56: k, Drawable: dr, Ang40: 45000, Ang44: 46000}
		v1, v2 := c.Sight.sightObjVec(vp, ss)
		require.NotEqual(t, v1, v2)
	}

	// Put one of each SightObject kind into sightStructArr to cover all switch cases in drawDebugSightObjs + DrawDebugSight!
	c.Sight.sightStructArrSize = 0
	for _, ss := range []*SightObject{
		{Kind56: sightKindWall, WallPos: ntype.Point32{X: 5, Y: 5}, Field36: 9, Ang40: 1000, Ang44: 2000},
		{Kind56: sightKindDrCircle, Drawable: circDr, Ang40: 3000, Ang44: 4000},
		{Kind56: sightKindDrDoor, Drawable: doorNormal, Ang40: 5000, Ang44: 6000},
		{Kind56: sightKindDrBox1, Drawable: boxDr, Ang40: 7000, Ang44: 8000},
		{Kind56: sightKindOK},
		{Kind56: sightKindView1, Ang40: 50000, Ang44: 60000},
	} {
		c.Sight.sightStructArr[c.Sight.sightStructArrSize] = ss
		c.Sight.sightStructArrSize++
	}
	// Also test drawDebugSight with empty array.
	c.drawDebugSight(nil, 0)
	clear(pix.Pix)
	c.DrawDebugSight(vp)
	// Also test Nox_xxx_drawBlack_496150_F directly with walls and synthetic sightPoints covering ALL post-processing branches!
	c.Sight.sightPointsCnt = 0
	c.Sight.sightStructArrSize = 1
	wFront := &server.Wall{X5: 5, Y6: 7, Tile1: 1}
	fw.walls[image.Pt(5, 7)] = wFront
	c.Sight.sightStructArr[0] = &SightObject{
		Kind56:  sightKindWall,
		WallPos: ntype.Point32{X: 5, Y: 7},
		Field36: 9,
		Ang40:   20000,
		Ang44:   25000,
	}
	// Pre-populate sightPoints before calling F (note F appends 2 points, then decrements sightPointsCnt by 1).
	addPt := func(x, y int, src uint32, k sightObjKind) {
		c.Sight.addSightPoint(image.Pt(x, y), src, k)
	}
	// 1) kind1!=wall, kind2==wall, kind1==door, near (dx<0, dy<0) -> continue
	addPt(50, 50, 1, sightKindDrDoor)
	addPt(48, 48, 2, sightKindWall)
	// 2) kind1==wall, kind2!=wall, kind2==door, near (dx>0, dy>0) -> continue
	addPt(50, 50, 3, sightKindDrDoor)
	// 3) kind1!=wall, kind2==wall, kind1==door, far -> sightKindOK
	addPt(80, 80, 4, sightKindWall)
	// 4) kind1==wall, kind2!=wall, kind2==door, far (dx<0, dy<0) -> sightKindOK
	addPt(60, 60, 5, sightKindDrDoor)
	// 5) kind1!=wall, kind2!=wall, kind2!=kind1 -> sightKindOK
	addPt(61, 61, 6, sightKindDrCircle)
	// 6) same kind!=wall, same src -> continue
	addPt(62, 62, 6, sightKindDrCircle)
	// 7) same kind!=wall, diff src, dx<0, dy<0, near (<=4) -> kept
	addPt(60, 60, 7, sightKindDrCircle)
	// 8) same kind!=wall, diff src, dx>0, dy>0, far (>4) -> sightKindOK
	addPt(90, 90, 8, sightKindDrCircle)
	// 9) kind1!=wall, kind2==wall (not door) -> sightKindOK
	addPt(91, 91, 9, sightKindWall)
	// 10) kind1==wall, kind2==wall, same src -> continue
	addPt(92, 92, 9, sightKindWall)
	// 11) kind1==wall, kind2==wall, diff src, dx<0, dy>0 -> sightKindOK
	addPt(70, 110, 10, sightKindWall)
	// 12) kind1==wall, kind2==wall, diff src, dx>0, dy<0, near -> kept
	addPt(72, 108, 11, sightKindWall)
	// 13) kind1==wall, kind2!=wall (not door) -> sightKindOK
	addPt(73, 109, 12, sightKindDrBox1)

	c.Sight.Nox_xxx_drawBlack_496150_F(vp, fw, func() {})
	require.Equal(t, uint32(1), wFront.Field12)
	require.True(t, wFront.Flags4.Has(wall.Flag1))

	// Exercise Sub_498AE0 & sub_498B50 across all 4 line directions (steep +/-, shallow +/-).
	c.Sight.sightPointsCnt = 0
	c.Sight.addSightPoint(image.Pt(40, 40), 1, sightKindOK)
	c.Sight.addSightPoint(image.Pt(100, 50), 2, sightKindOK) // shallow dx<0 (v8>v7, v9<0)
	c.Sight.addSightPoint(image.Pt(110, 120), 3, sightKindOK) // steep dy<0 (v8<=v7, v10>0)
	c.Sight.addSightPoint(image.Pt(40, 110), 4, sightKindOK) // shallow dx>0 (v8>v7, v9>0)
	// Closing edge (40,110)->(40,40): steep dy>0 (v8<=v7, v10<0).
	clear(pix.Pix)
	c.Sub_498AE0()

	// Exercise Sub_498C20, Sub_499290, Sub_4992B0.
	pStart := image.Pt(20, 80)
	pEnd := image.Pt(140, 80)
	require.Equal(t, int32(0), c.Sight.Sub_498C20(nil, &pEnd, 1))
	require.Equal(t, int32(0), c.Sight.Sub_498C20(&pStart, nil, 1))
	require.Equal(t, int32(0), c.Sight.Sub_498C20(&pStart, &pEnd, 0))
	hits := c.Sight.Sub_498C20(&pStart, &pEnd, 1)
	require.GreaterOrEqual(t, hits, int32(1))
	_ = c.Sight.Sub_499290(0)
	require.Equal(t, 1, c.Sight.Sub_4992B0(70, 80))
	require.Equal(t, 0, c.Sight.Sub_4992B0(5, 5))

	// Exercise Nox_xxx_drawBlack_496150_C / sub_4989A0 (<3 points and collinear collapse).
	c.Sight.sightPointsCnt = 2
	require.Len(t, c.Sight.Nox_xxx_drawBlack_496150_C(), 2)
	c.Sight.sightPointsCnt = 0
	c.Sight.addSightPoint(image.Pt(0, 0), 1, sightKindWall)
	c.Sight.addSightPoint(image.Pt(10, 0), 1, sightKindWall)
	c.Sight.addSightPoint(image.Pt(20, 0), 1, sightKindWall) // collinear, same kind -> collapsed
	c.Sight.addSightPoint(image.Pt(20, 20), 2, sightKindOK)  // non-collinear -> kept
	pts := c.Sight.Nox_xxx_drawBlack_496150_C()
	require.Len(t, pts, 3)
	require.Equal(t, image.Pt(20, 0), pts[1])

	// Exhaustively exercise Nox_xxx_client_4984B0_drawable_A!
	drawFn := NewDrawFunc("sightVisDraw", func(_ *noxrender.Viewport, _ *Drawable) int { return 1 })
	vp.Screen = image.Rect(0, 0, 200, 200)
	vp.Size = image.Pt(200, 200)
	vp.World = image.Rect(0, 0, 200, 200)

	testDr := c.Objs.New()
	// 1. DrawFuncPtr == nil -> false.
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.DrawFuncPtr = drawFn

	// 2. Door with SubClass&4 == 0 returns Field_33 != 0.
	testDr.ObjClass = object.ClassDoor
	testDr.ObjSubClass = 0
	testDr.Field_33 = 0
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.Field_33 = 1
	require.True(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// 3. Door with SubClass&4 != 0 + FlagShadow.
	testDr.ObjSubClass = 4
	testDr.Field_74_4 = 0
	testDr.ObjFlags = object.FlagShadow
	testDr.Field_33 = 0
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// 4. Empty sightPointsCnt <= 0 -> true.
	testDr.ObjClass = object.ClassImmobile
	testDr.ObjFlags = 0
	testDr.PosVec = image.Pt(100, 100)
	c.Sight.sightPointsCnt = 0
	require.True(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// Build a sight polygon blocking all sides around center (100, 100): a square [70..130, 70..130].
	c.Sight.sightPointsCnt = 0
	c.Sight.addSightPoint(image.Pt(70, 70), 1, sightKindWall)
	c.Sight.addSightPoint(image.Pt(130, 70), 2, sightKindWall)
	c.Sight.addSightPoint(image.Pt(130, 130), 3, sightKindWall)
	c.Sight.addSightPoint(image.Pt(70, 130), 4, sightKindWall)

	// 5. Center visible (!checkXxx(r1)) -> true.
	testDr.PosVec = image.Pt(105, 105)
	require.True(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// 6. Occluded center, fully inside screen (scrOut == 0) -> false.
	// Circle with Field_0>>16 == 0 and != 0.
	testDr.Shape.Kind = server.ShapeKindCircle
	testDr.Shape.Circle.R = 10
	testDr.PosVec = image.Pt(150, 100)
	testDr.Field_0 = 0
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.Field_0 = 1 << 16
	testDr.Field_1 = uint32(30) | (uint32(40) << 16) // w=30 (>6), h=40 (>=22)
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// Box with Field_0>>16 == 0 and != 0.
	testDr.Shape.Kind = server.ShapeKindBox
	testDr.Shape.Box.W = 20
	testDr.Shape.Box.H = 20
	testDr.Shape.Box.Calc()
	testDr.Field_0 = 0
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.Field_0 = 1 << 16
	testDr.Field_1 = uint32(30) | (uint32(40) << 16)
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// 7. Occluded center, partially outside screen on all 4 edges (left, right, top, bottom):
	// First all 4 edges occluded (returns false).
	testDr.Field_0 = 0
	testDr.Shape.Kind = server.ShapeKindCircle
	testDr.Shape.Circle.R = 20
	testDr.PosVec = image.Pt(5, 100) // vec1.X < 0 (left)
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.PosVec = image.Pt(195, 100) // vec2.X > 200 (right)
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.PosVec = image.Pt(100, 5) // vec1.Y < 0 (top)
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
	testDr.PosVec = image.Pt(100, 195) // vec2.Y > 200 (bottom)
	require.False(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))

	// 8. Center blocked by a thin wall segment, but edge corners are NOT blocked -> returns true!
	c.Sight.sightPointsCnt = 0
	c.Sight.addSightPoint(image.Pt(150, 95), 1, sightKindWall)
	c.Sight.addSightPoint(image.Pt(150, 105), 1, sightKindWall)
	testDr.PosVec = image.Pt(195, 100) // ray to center (195,100) hits [150,95..105], rays to top/bottom corners (175,80) & (175,120) miss!
	require.True(t, c.Sight.Nox_xxx_client_4984B0_drawable_A(vp, testDr))
}
