package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles291(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	s.SetTickRate(30)
	s.SetFrame(30)
	platform.RandSeed(291291)
	s.Rand.Logic.Reset(291291)

	h := sha1.New()
	logf := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	// 1. sub_545240 and sub_545340 (monster turn toward point / direction)
	{
		obj, freeObj := alloc.Malloc(1024)
		defer freeObj()
		ud, freeUd := alloc.Malloc(2048)
		defer freeUd()
		stU32(obj, 748, uint32(uintptr(ud)))
		stF32(obj, 56, 100.0)
		stF32(obj, 60, 100.0)
		stU16(obj, 124, 0)
		stU16(obj, 126, 0)

		// Action stack top = 1 so popAction has a valid entry
		stU8(ud, 544, 1)
		stU32(ud, 556+24*1, 64) // target dir = 64

		ptBuf, freePt := alloc.Make([]float32{}, 2)
		defer freePt()
		ptBuf[0] = 100.0
		ptBuf[1] = 200.0
		r1 := ctest_sub_545240(int32(uintptr(obj)), &ptBuf[0])
		logf("545240_a=%d dir2=%d idx=%d", r1, ldU16(obj, 126), ldU8(ud, 544))

		// Other side (negative cross product -> dir2 -= 8 -> wraps around 256)
		stU16(obj, 124, 0)
		stU16(obj, 126, 4)
		stU8(ud, 544, 1)
		ptBuf[0] = 100.0
		ptBuf[1] = 0.0
		r2 := ctest_sub_545240(int32(uintptr(obj)), &ptBuf[0])
		logf("545240_b=%d dir2=%d idx=%d", r2, ldU16(obj, 126), ldU8(ud, 544))

		// sub_545340
		stU16(obj, 124, 0)
		stU16(obj, 126, 250)
		stU8(ud, 544, 1)
		stU32(ud, 556+24*1, 64)
		r3 := ctest_sub_545340(int32(uintptr(obj)))
		logf("545340_a=%d dir2=%d idx=%d", r3, ldU16(obj, 126), ldU8(ud, 544))

		stU16(obj, 124, 0)
		stU16(obj, 126, 2)
		stU8(ud, 544, 1)
		stU32(ud, 556+24*1, 192)
		r4 := ctest_sub_545340(int32(uintptr(obj)))
		logf("545340_b=%d dir2=%d idx=%d", r4, ldU16(obj, 126), ldU8(ud, 544))
	}

	// 2. nox_xxx_BuildWaypointPath_547F70 (BFS waypoint pathing)
	{
		v2490504 := cvar(ctestvar_dword_5d4594_2490504()).restored(t)
		*(*uint32)(v2490504.ptr(0)) = 100

		// Allocate 4 waypoints of 520 bytes each
		var wps [4]unsafe.Pointer
		for i := range wps {
			p, freeP := alloc.Malloc(520)
			defer freeP()
			wps[i] = p
			// Enable waypoint: offset 480 bit 1, and sub_579EE0 checks flags2 / enabled
			stU8(p, 480, 1)
			stU8(p, 484, 0xFF)
			stU8(p, 488, 0xFF)
		}
		// Connect 0 -> 1, 0 -> 2, 1 -> 3, 2 -> 3
		// Connections at offset 92 (uint32* + 23), stride 8 bytes, count at offset 476 (uint8)
		stU8(wps[0], 476, 2)
		stU32(wps[0], 92, uint32(uintptr(wps[1])))
		stU32(wps[0], 100, uint32(uintptr(wps[2])))
		stU8(wps[1], 476, 1)
		stU32(wps[1], 92, uint32(uintptr(wps[3])))
		stU8(wps[2], 476, 1)
		stU32(wps[2], 92, uint32(uintptr(wps[3])))

		outBuf, freeOut := alloc.Make([]uint32{}, 8)
		defer freeOut()

		n1 := ctest_nox_xxx_BuildWaypointPath_547F70((*uint32)(wps[0]), int32(uintptr(wps[3])), &outBuf[0], 8)
		idxOf := func(ptr uint32) int {
			for i, w := range wps {
				if uint32(uintptr(w)) == ptr {
					return i
				}
			}
			return -1
		}
		var path1 []int
		for i := 0; i < int(n1); i++ {
			path1 = append(path1, idxOf(outBuf[i]))
		}
		logf("wppath_3hop=%d path=%v status=%d", n1, path1, memmap.Uint32(0x5D4594, 2490500))

		// Truncated by a4=1
		n2 := ctest_nox_xxx_BuildWaypointPath_547F70((*uint32)(wps[0]), int32(uintptr(wps[3])), &outBuf[0], 1)
		logf("wppath_trunc=%d status=%d", n2, memmap.Uint32(0x5D4594, 2490500))

		// Unreachable (3 -> 0)
		n3 := ctest_nox_xxx_BuildWaypointPath_547F70((*uint32)(wps[3]), int32(uintptr(wps[0])), &outBuf[0], 8)
		logf("wppath_unreach=%d status=%d", n3, memmap.Uint32(0x5D4594, 2490500))

		// Disabled waypoint
		stU8(wps[3], 480, 0)
		n4 := ctest_nox_xxx_BuildWaypointPath_547F70((*uint32)(wps[0]), int32(uintptr(wps[3])), &outBuf[0], 8)
		logf("wppath_disabled=%d status=%d", n4, memmap.Uint32(0x5D4594, 2490500))
	}

	// 3. sub_54A990 (circle vs rotated box collision - all 9 switch cases!)
	{
		box, freeBox := alloc.Malloc(256)
		defer freeBox()
		// Center at (100, 100)
		stF32(box, 64, 100.0)
		stF32(box, 68, 100.0)
		// 4 rotated corners relative to center (diamond of radius 20):
		// v21,v22 (top-left/north-ish): (-10, -10) -> (90, 90)
		// v25,v26 (left/west-ish): (-20, 0) -> (80, 100)
		// v23,v24 (right/east-ish): (20, 0) -> (120, 100)
		// v27,v28 (bottom/south-ish): (10, 10) -> (110, 110)
		stF32(box, 192, 0.0)
		stF32(box, 196, -20.0)
		stF32(box, 200, -20.0)
		stF32(box, 204, 0.0)
		stF32(box, 208, 20.0)
		stF32(box, 212, 0.0)
		stF32(box, 216, 0.0)
		stF32(box, 220, 20.0)

		p1, freeP1 := alloc.Make([]float32{}, 2)
		defer freeP1()
		out, freeOut := alloc.Make([]float32{}, 2)
		defer freeOut()

		pts := [][2]float32{
			{101, 102}, // case 0 (inside, non-zero delta)
			{115, 85},  // case 1 (v31 > 0, in middle of v17/v18)
			{85, 115},  // case 2 (v29 < 0, in middle)
			{85, 85},   // case 4 (v18 > 0)
			{100, 75},  // case 5 (v31 > 0 && v18 > 0)
			{75, 100},  // case 6 (v29 < 0 && v18 > 0)
			{115, 115}, // case 8 (v17 < 0)
			{125, 100}, // case 9 (v31 > 0 && v17 < 0)
			{100, 125}, // case 0xA (v29 < 0 && v17 < 0)
		}
		for i, pt := range pts {
			p1[0], p1[1] = pt[0], pt[1]
			out[0], out[1] = -99, -99
			res := ctest_sub_54A990((*float2)(unsafe.Pointer(&p1[0])), 15.0, (*server.Object)(box), (*float2)(unsafe.Pointer(&out[0])))
			logf("54A990_%d=%.6f out=(%.6f,%.6f)", i, res, out[0], out[1])
		}
	}

	// 4. nox_xxx_playerCursorScanFn_54AFB0
	{
		v2491592 := cvar(ctestvar_dword_5d4594_2491592()).restored(t)
		oldPolyp := memmap.Uint32(0x5D4594, 2491604)
		oldBestY := memmap.Float32(0x5D4594, 2491600)
		oldBestObj := memmap.Uint32(0x5D4594, 2491596)
		defer func() {
			*memmap.PtrUint32(0x5D4594, 2491604) = oldPolyp
			*memmap.PtrFloat32(0x5D4594, 2491600) = oldBestY
			*memmap.PtrUint32(0x5D4594, 2491596) = oldBestObj
		}()
		*memmap.PtrUint32(0x5D4594, 2491604) = 999

		plr, freePlr := alloc.Malloc(1024)
		defer freePlr()
		obj, freeObj := alloc.Malloc(1024)
		defer freeObj()
		*(*uint32)(v2491592.ptr(0)) = uint32(uintptr(plr))

		// Set up monster object (class bit 2, shape = 2 circle)
		stU32(obj, 8, 2) // class = MONSTER
		stU32(obj, 16, 0)
		stF32(obj, 56, 100.0) // x
		stF32(obj, 60, 100.0) // y
		stF32(obj, 104, 10.0) // z
		stU32(obj, 172, 2)    // shape = circle (v2[43])
		stF32(obj, 176, 20.0) // radius (v2[44])

		cursor, freeCur := alloc.Make([]float32{}, 2)
		defer freeCur()

		// Hit inside circle (y > v17 = 90)
		*memmap.PtrFloat32(0x5D4594, 2491600) = -1e9
		*memmap.PtrUint32(0x5D4594, 2491596) = 0
		cursor[0], cursor[1] = 105.0, 95.0
		ctest_nox_xxx_playerCursorScanFn_54AFB0(int32(uintptr(obj)), &cursor[0])
		logf("54AFB0_circ_hi=%v bestY=%.2f", memmap.Uint32(0x5D4594, 2491596) == uint32(uintptr(obj)), memmap.Float32(0x5D4594, 2491600))

		// Hit inside circle (y < v14 = 90)
		*memmap.PtrFloat32(0x5D4594, 2491600) = -1e9
		*memmap.PtrUint32(0x5D4594, 2491596) = 0
		cursor[0], cursor[1] = 105.0, 85.0
		ctest_nox_xxx_playerCursorScanFn_54AFB0(int32(uintptr(obj)), &cursor[0])
		logf("54AFB0_circ_lo=%v bestY=%.2f", memmap.Uint32(0x5D4594, 2491596) == uint32(uintptr(obj)), memmap.Float32(0x5D4594, 2491600))

		// Hit inside circle (y == v14 == 90)
		*memmap.PtrFloat32(0x5D4594, 2491600) = -1e9
		*memmap.PtrUint32(0x5D4594, 2491596) = 0
		cursor[0], cursor[1] = 105.0, 90.0
		ctest_nox_xxx_playerCursorScanFn_54AFB0(int32(uintptr(obj)), &cursor[0])
		logf("54AFB0_circ_eq=%v bestY=%.2f", memmap.Uint32(0x5D4594, 2491596) == uint32(uintptr(obj)), memmap.Float32(0x5D4594, 2491600))

		// Miss outside circle
		*memmap.PtrFloat32(0x5D4594, 2491600) = -1e9
		*memmap.PtrUint32(0x5D4594, 2491596) = 0
		cursor[0], cursor[1] = 200.0, 200.0
		ctest_nox_xxx_playerCursorScanFn_54AFB0(int32(uintptr(obj)), &cursor[0])
		logf("54AFB0_circ_miss=%v", memmap.Uint32(0x5D4594, 2491596) != 0)
	}

	// 5. nox_xxx_unitCreatureCopyUC_54F2B0
	{
		src, freeSrc := alloc.Malloc(1024)
		defer freeSrc()
		dst, freeDst := alloc.Malloc(1024)
		defer freeDst()
		srcUd, freeSrcUd := alloc.Malloc(0x900)
		defer freeSrcUd()
		dstUd, freeDstUd := alloc.Malloc(0x900)
		defer freeDstUd()
		stU32(src, 748, uint32(uintptr(srcUd)))
		stU32(dst, 748, uint32(uintptr(dstUd)))
		stU8(src, 12, 0) // no inventory flag 0x10
		stU16(src, 124, 173)
		for i := 0; i < 0x898; i += 4 {
			stU32(srcUd, i, uint32(0xA5000000)+uint32(i))
		}
		ctest_nox_xxx_unitCreatureCopyUC_54F2B0(int32(uintptr(src)), int32(uintptr(dst)))
		logf("54F2B0 dir1=%d dir2=%d ud0=%x udEnd=%x",
			ldU16(dst, 124), ldU16(dst, 126), ldU32(dstUd, 0), ldU32(dstUd, 0x894))
	}

	// 6. sub_550760 and sub_550A10 (wall-box collision response)
	{
		ctest_nox_xxx_allocHitArray_5486D0()
		v292492 := cvar(ctestvar_dword_587000_292492()).restored(t)
		*(*uint32)(v292492.ptr(0)) = math.Float32bits(1.5)

		obj, freeObj := alloc.Malloc(1024)
		defer freeObj()
		stU32(obj, 36, 7)     // netCode
		stF32(obj, 168, 2.0)  // mass (offset 168)
		stF32(obj, 184, 20.0) // width
		stF32(obj, 188, 20.0) // height
		stF32(obj, 80, 3.0)   // vx
		stF32(obj, 84, -4.0)  // vy

		a2, freeA2 := alloc.Make([]float32{}, 2)
		defer freeA2()
		a3, freeA3 := alloc.Make([]float32{}, 2)
		defer freeA3()
		a4, freeA4 := alloc.Make([]float32{}, 4)
		defer freeA4()
		a5, freeA5 := alloc.Make([]float32{}, 2)
		defer freeA5()

		// sub_550760 miss
		a2[0], a2[1] = 10, 10
		a3[0], a3[1] = 10, 10
		a4[0], a4[1], a4[2], a4[3] = 0, 0, 20, 20
		a5[0], a5[1] = 50, 10
		rMiss1 := ctest_sub_550760(int32(uintptr(obj)), (*float2)(unsafe.Pointer(&a2[0])), (*float2)(unsafe.Pointer(&a3[0])), (*float4)(unsafe.Pointer(&a4[0])), (*float2)(unsafe.Pointer(&a5[0])), 10.0)
		logf("550760_miss=%d", rMiss1)

		// sub_550760 hit with crossing
		a2[0], a2[1] = 10, 12
		a3[0], a3[1] = 10, 8
		a4[0], a4[1], a4[2], a4[3] = 0, 2, 20, 22
		a5[0], a5[1] = 5, 10
		rHit1 := ctest_sub_550760(int32(uintptr(obj)), (*float2)(unsafe.Pointer(&a2[0])), (*float2)(unsafe.Pointer(&a3[0])), (*float4)(unsafe.Pointer(&a4[0])), (*float2)(unsafe.Pointer(&a5[0])), 20.0)
		logf("550760_hit=%d pos=(%.4f,%.4f) vel=(%.4f,%.4f) force=(%.4f,%.4f)",
			rHit1, ldF32(obj, 64), ldF32(obj, 68), ldF32(obj, 80), ldF32(obj, 84), ldF32(obj, 88), ldF32(obj, 92))

		// sub_550A10 miss
		a2[0], a2[1] = 10, 10
		a3[0], a3[1] = 10, 10
		a4[0], a4[1], a4[2], a4[3] = 0, 0, 20, 20
		a5[0], a5[1] = 10, 50
		rMiss2 := ctest_sub_550A10(int32(uintptr(obj)), (*float2)(unsafe.Pointer(&a2[0])), (*float2)(unsafe.Pointer(&a3[0])), (*float4)(unsafe.Pointer(&a4[0])), (*float2)(unsafe.Pointer(&a5[0])), 10.0)
		logf("550A10_miss=%d", rMiss2)

		// sub_550A10 hit with crossing
		stF32(obj, 80, -3.0)
		stF32(obj, 84, 4.0)
		stF32(obj, 88, 0.0)
		stF32(obj, 92, 0.0)
		a2[0], a2[1] = 8, 10
		a3[0], a3[1] = 12, 10
		a4[0], a4[1], a4[2], a4[3] = -2, 0, 18, 20
		a5[0], a5[1] = 10, 5
		rHit2 := ctest_sub_550A10(int32(uintptr(obj)), (*float2)(unsafe.Pointer(&a2[0])), (*float2)(unsafe.Pointer(&a3[0])), (*float4)(unsafe.Pointer(&a4[0])), (*float2)(unsafe.Pointer(&a5[0])), 20.0)
		logf("550A10_hit=%d pos=(%.4f,%.4f) vel=(%.4f,%.4f) force=(%.4f,%.4f)",
			rHit2, ldF32(obj, 64), ldF32(obj, 68), ldF32(obj, 80), ldF32(obj, 84), ldF32(obj, 88), ldF32(obj, 92))
	}

	// 7. sub_550CB0
	{
		p1, freeP1 := alloc.Make([]float32{}, 2)
		defer freeP1()
		p2, freeP2 := alloc.Make([]float32{}, 2)
		defer freeP2()
		cases := [][4]float32{
			{0, 0, 0, 0},
			{10, -5, 0, 0},
			{10, 5, 0, 0},
			{30, -5, 0, 0},
			{30, 0, 0, 0},
			{30, 5, 0, 0},
		}
		for i, c := range cases {
			p1[0], p1[1], p2[0], p2[1] = c[0], c[1], c[2], c[3]
			logf("550CB0_%d=%d", i, ctest_sub_550CB0((*float2)(unsafe.Pointer(&p1[0])), (*float2)(unsafe.Pointer(&p2[0]))))
		}
	}

	// 8. sub_5516A0
	{
		r1, freeR1 := alloc.Make([]float32{}, 4)
		defer freeR1()
		r2, freeR2 := alloc.Make([]float32{}, 4)
		defer freeR2()
		pts, freePts := alloc.Make([]float32{}, 8)
		defer freePts()

		// Overlapping segment r1=(0,0)-(100,100) and box r2=(20,20)-(80,80)
		r1[0], r1[1], r1[2], r1[3] = 0, 0, 100, 100
		r2[0], r2[1], r2[2], r2[3] = 20, 20, 80, 80
		n1 := ctest_sub_5516A0((*float4)(unsafe.Pointer(&r1[0])), (*float4)(unsafe.Pointer(&r2[0])), (*float2)(unsafe.Pointer(&pts[0])), 4, 0)
		logf("5516A0_hit=%d pts=(%.2f,%.2f),(%.2f,%.2f)", n1, pts[0], pts[1], pts[2], pts[3])

		// Capped at a4=1
		n2 := ctest_sub_5516A0((*float4)(unsafe.Pointer(&r1[0])), (*float4)(unsafe.Pointer(&r2[0])), (*float2)(unsafe.Pointer(&pts[0])), 1, 0)
		logf("5516A0_cap1=%d pt=(%.2f,%.2f)", n2, pts[0], pts[1])

		// Non-overlapping
		r1[0], r1[1], r1[2], r1[3] = 0, 0, 10, 10
		n3 := ctest_sub_5516A0((*float4)(unsafe.Pointer(&r1[0])), (*float4)(unsafe.Pointer(&r2[0])), (*float2)(unsafe.Pointer(&pts[0])), 4, 0)
		logf("5516A0_miss=%d", n3)
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "e5e5f2bd7aa0a68399af01dd87d2166c423827d8"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
