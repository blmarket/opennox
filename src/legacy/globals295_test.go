package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestSmallLegacyFiles295(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	newServerObjs(t, s, 16)
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(295295)
	s.Rand.Logic.Reset(295295)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	_ = traceSounds(t, s)

	h := sha1.New()
	logf := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	// 1. nox_xxx_updateSentryGlobe_510E60
	{
		v564 := cvar(ctestvar295_2386564()).restored(t)
		*(*uint32)(v564.ptr(0)) = 0

		obj, freeObj := alloc.Malloc(1024)
		defer freeObj()
		ud, freeUd := alloc.Malloc(64)
		defer freeUd()
		stU32(obj, 748, uint32(uintptr(ud)))
		stF32(obj, 56, 200.0)
		stF32(obj, 60, 200.0)
		stF32(ud, 0, 0.5)
		stF32(ud, 4, 1.25)
		stF32(ud, 8, 0.1)

		// Inactive sentry (no 0x1000000): adds to list, sets ud[0] = ud[4]
		stU32(obj, 16, 0)
		r1 := ctest_nox_xxx_updateSentryGlobe_510E60(int32(uintptr(obj)))
		logf("sentry_inact r=%x head=%v ang=%.4f", uint32(r1), *(*uint32)(v564.ptr(0)) == uint32(uintptr(obj)), ldF32(ud, 0))

		// Active sentry (0x81000000): raytraces and increments angle by ud[8]
		stU32(obj, 16, 0x81000000)
		ctest_nox_xxx_updateSentryGlobe_510E60(int32(uintptr(obj)))
		logf("sentry_act ang=%.4f end=(%.2f,%.2f)", ldF32(ud, 0), ldF32(obj, 156), ldF32(obj, 160))
	}

	// 2. nox_xxx_monsterWalkTo_514110 & nox_xxx_monsterGoPatrol_515680 & sub_516D00
	{
		sObj := s.Objs.NewObject(&server.ObjectType{})
		obj := sObj.CObj()
		ud, freeUd := alloc.Malloc(2048)
		defer freeUd()
		stU32(obj, 748, uint32(uintptr(ud)))
		stU32(obj, 8, 2) // monster
		stU32(obj, 16, 0)

		ctest_nox_xxx_monsterWalkTo_514110((*nox_object_t)(obj), 310.5, 420.25)
		top := int(ldI8(ud, 544))
		act := ldU32(ud, 552+24*top)
		logf("walkTo top=%d act=%d dst=(%.2f,%.2f)", top, act, ldF32(ud, 556+24*top), ldF32(ud, 560+24*top))

		patrol, freePat := alloc.Malloc(32)
		defer freePat()
		stF32(patrol, 0, 100.0)
		stF32(patrol, 4, 100.0)
		stF32(patrol, 8, 200.0)
		stF32(patrol, 12, 100.0)
		stF32(patrol, 16, 150.0)
		ctest_nox_xxx_monsterGoPatrol_515680((*nox_object_t)(obj), (*monsterPatrolArgs295)(patrol))
		top = int(ldI8(ud, 544))
		logf("patrol top=%d act=%d dir=%d rad=%.2f", top, ldU32(ud, 552+24*top), ldU32(ud, 564+24*top), ldF32(ud, 1312))

		// sub_516D00 on alive monster (noop)
		rAlive := ctest_sub_516D00((*nox_object_t)(obj))
		logf("516D00_alive=%v", rAlive == uint32(uintptr(obj)))
	}

	// 3. sub_5180B0 (circle / point / box distance callback)
	{
		obj, freeObj := alloc.Malloc(256)
		defer freeObj()
		ctx, freeCtx := alloc.Malloc(32)
		defer freeCtx()
		pt, freePt := alloc.Make([]float32{}, 2)
		defer freePt()

		pt[0], pt[1] = 100.0, 100.0
		stU32(ctx, 0, uint32(uintptr(unsafe.Pointer(&pt[0]))))
		stF32(ctx, 4, 20.0) // radius
		stU32(ctx, 8, ctest295_cbAddr())
		stU32(ctx, 12, 777)

		// Circle hit
		ctest295_resetHits()
		stU32(obj, 172, 2)
		stF32(obj, 56, 125.0)
		stF32(obj, 60, 100.0)
		stF32(obj, 176, 10.0) // dist 25 - 10 = 15 < 20 -> hit!
		ctest_sub_5180B0(int32(uintptr(obj)), (*radiusArgs)(ctx))
		logf("5180B0_circ_hit=%d arg=%d", ctest295_getHits(), ctest295_getLastArg())

		// Circle miss
		ctest295_resetHits()
		stF32(obj, 56, 200.0)
		ctest_sub_5180B0(int32(uintptr(obj)), (*radiusArgs)(ctx))
		logf("5180B0_circ_miss=%d", ctest295_getHits())

		// Point hit
		ctest295_resetHits()
		stU32(obj, 172, 0)
		stF32(obj, 56, 110.0)
		ctest_sub_5180B0(int32(uintptr(obj)), (*radiusArgs)(ctx))
		logf("5180B0_pt_hit=%d", ctest295_getHits())
	}

	// 4. nox_xxx_netSpriteUpdate_518AE0
	{
		obj, freeObj := alloc.Malloc(1024)
		defer freeObj()
		ud, freeUd := alloc.Malloc(64)
		defer freeUd()
		stU32(obj, 748, uint32(uintptr(ud)))
		stU32(obj, 36, 42)
		stU8(ud, 16, 12)
		stU8(ud, 12, 5)

		// 0x4000 branch
		stU32(obj, 8, 0x4000)
		r1 := ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(obj))
		// 0x8000 branch (nil linked)
		stU32(obj, 8, 0x8000)
		r2 := ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(obj))
		// 0x80 branch
		stU32(obj, 8, 0x80)
		r3 := ctest_nox_xxx_netSpriteUpdate_518AE0(nil, 0, (*uint32)(obj))
		logf("518AE0 r=(%d,%d,%d)", r1, r2, r3)
	}

	// 5. nox_xxx_updateFallLogic_51B870 (bounce + normal gravity + pit)
	{
		sObj := s.Objs.NewObject(&server.ObjectType{})
		obj := sObj.CObj()

		// Bounce branch (0x800000)
		stU32(obj, 16, 0x800000)
		stF32(obj, 104, 5.0)  // z
		stF32(obj, 108, -8.0) // vz
		stF32(obj, 116, 5.0)  // bounce
		ctest_nox_xxx_updateFallLogic_51B870((*nox_object_t)(obj))
		logf("fall_bounce z=%.4f vz=%.4f", ldF32(obj, 104), ldF32(obj, 108))

		// Normal gravity landing
		stU32(obj, 16, 0)
		stU32(obj, 8, 1) // bit 1 skips collide/update fn
		stF32(obj, 104, 2.0)
		stF32(obj, 108, -5.0)
		ctest_nox_xxx_updateFallLogic_51B870((*nox_object_t)(obj))
		logf("fall_land z=%.4f vz=%.4f fl=%x", ldF32(obj, 104), ldF32(obj, 108), ldU32(obj, 16))

		// Pit branch (0x40000) above -50
		stU32(obj, 16, 0x40000)
		stF32(obj, 56, 110.0)
		stF32(obj, 60, 100.0)
		stF32(obj, 156, 100.0)
		stF32(obj, 160, 100.0)
		stF32(obj, 104, -10.0)
		stF32(obj, 108, -2.0)
		ctest_nox_xxx_updateFallLogic_51B870((*nox_object_t)(obj))
		logf("fall_pit z=%.4f vz=%.4f f=(%.4f,%.4f)", ldF32(obj, 104), ldF32(obj, 108), ldF32(obj, 88), ldF32(obj, 92))
	}

	// 6. sub_51D3F0 & sub_51D5E0
	{
		oldVal := memmap.Uint32(0x973F18, 35912)
		defer func() { *memmap.PtrUint32(0x973F18, 35912) = oldVal }()
		*memmap.PtrUint32(0x973F18, 35912) = 255
		pt, freePt := alloc.Make([]float32{}, 2)
		defer freePt()
		logf("51D3F0_nil=%v 51D5E0_255=%v",
			ctest_sub_51D3F0(nil, (*float2)(unsafe.Pointer(&pt[0]))) == nil,
			uintptr(ctest_sub_51D5E0(&pt[0])) == 1)
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "5c0f72af7a7c39c80318851f1b20857188c6297e"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
