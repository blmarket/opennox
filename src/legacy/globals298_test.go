package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles298(t *testing.T) {
	g1316408 := cvar(ctestvar_dword_5d4594_1316408()).restored(t)
	g1316412 := cvar(ctestvar_dword_5d4594_1316412()).restored(t)
	g1313880 := cvar(ctestvar_dword_5d4594_1313880()).restored(t)
	g180476 := cvar(ctestvar_dword_587000_180476()).restored(t)
	g180480 := cvar(ctestvar_dword_587000_180480()).restored(t)
	g1319056 := cvar(ctestvar_dword_5d4594_1319056()).restored(t)
	g1319268 := cvar(ctestvar_dword_5d4594_1319268()).restored(t)
	memPlasma := cvar(memmap.PtrOff(0x5D4594, 1313856), 2600).restored(t)
	memMat := cvar(memmap.PtrOff(0x587000, 180468), 64).restored(t)
	_ = g1316412
	_ = memPlasma
	_ = memMat

	h := sha1.New()

	// 1. sub_4BEDE0 (cubic Hermite curve interpolation)
	{
		p1, f1 := alloc.Malloc(8)
		defer f1()
		p2, f2 := alloc.Malloc(8)
		defer f2()
		p3, f3 := alloc.Malloc(8)
		defer f3()
		p4, f4 := alloc.Malloc(8)
		defer f4()

		stU32(p1, 0, 10)
		stU32(p1, 4, 20)
		stU32(p2, 0, 210)
		stU32(p2, 4, 180)
		stU32(p3, 0, 50)
		neg30 := int32(-30)
		stU32(p3, 4, uint32(neg30))
		stU32(p4, 0, 80)
		stU32(p4, 4, 60)

		for _, tc := range []struct {
			steps int32
			off   float32
		}{
			{5, 0.0},
			{8, 0.25},
			{4, 0.75},
			{0, 0.0},
		} {
			pts := ctest_sub_4BEDE0_pts((*int2)(p1), (*int2)(p2), (*int2)(p3), (*int2)(p4), tc.steps, tc.off, 7)
			for _, v := range pts {
				fmt.Fprintf(h, "%d,", v)
			}
		}

		// 2. sub_4BEAD0 with a5 = 0 (exercises matrix setup without draw calls)
		ctest_sub_4BEAD0((*int2)(p1), (*int2)(p2), (*int2)(p3), (*int2)(p4), 0, 0)
		fmt.Fprintf(h, "%x,%x,%x,",
			ldU32(g180476.ptr(0), 0),
			ldU32(g180480.ptr(0), 0),
			memmap.Uint32(0x587000, 180484),
		)
	}

	// 3. sub_4BA670 (plasma beam spline update)
	{
		s := newTestServer(t)
		vpMem, freeVp := alloc.Calloc(1, 128)
		defer freeVp()
		vp := (*noxrender.Viewport)(vpMem)
		memSpriteCache := cvar(memmap.PtrOff(0x5D4594, 0x141640), 4).restored(t)
		_ = memSpriteCache
		*memmap.PtrUint32(0x5D4594, 0x141640) = 1
		cl := &client.Client{Server: s}
		oldGetClient := GetClient
		GetClient = func() Client {
			return &testClient253{
				c:    cl,
				vp:   vp,
				load: func(int, image.Point) *client.Drawable { return nil },
			}
		}
		defer func() { GetClient = oldGetClient }()

		// Zero plasma state first
		for i := 0; i < 3; i++ {
			*memmap.PtrFloat32(0x5D4594, uintptr(1313856+4*i)) = 0
		}
		ctest_sub_4BA670(0, 100, 100, 350, 220)
		ctest_sub_4BA670(1, 100, 100, 350, 220)
		ctest_sub_4BA670(2, 100, 100, 350, 220)
		ctest_sub_4BA670(3, 100, 100, 350, 220)
		ctest_sub_4BA670(4, 100, 100, 350, 220) // triggers >= 1.0 shift
		fmt.Fprintf(h, "%d,%x,%x,%x,%x,",
			ldU32(g1316408.ptr(0), 0),
			ldU32(g1313880.ptr(0), 0),
			memmap.Uint32(0x5D4594, 1313868),
			memmap.Uint32(0x5D4594, 1313872),
			memmap.Uint32(0x5D4594, 1313876),
		)
		h.Write(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1313856)), 12))
	}

	// 4. nox_xxx_windowAdvancedServProc_4BDDB0
	fmt.Fprintf(h, "%d,%d,",
		ctest_nox_xxx_windowAdvancedServProc_4BDDB0(0, 23, nil, 0),
		ctest_nox_xxx_windowAdvancedServProc_4BDDB0(0, 99, nil, 0),
	)

	// 5. sub_4BE330
	fmt.Fprintf(h, "%d,%d,",
		ctest_sub_4BE330(0, 23, nil, 0),
		ctest_sub_4BE330(0, 99, nil, 0),
	)

	// 6. sub_4BFB70
	stU32(g1319056.ptr(0), 0, 1)
	ctest_sub_4BFB70(0)
	fmt.Fprintf(h, "%d,", ldU32(g1319056.ptr(0), 0))
	ctest_sub_4BFB70(2)
	fmt.Fprintf(h, "%d,", ldU32(g1319056.ptr(0), 0))

	// 7. sub_4BFCD0
	fmt.Fprintf(h, "%d,", ctest_sub_4BFCD0(0, 0, nil, 0))

	// 8. sub_4BFDD0
	for _, msg := range []int32{6, 7, 10, 11, 14, 15, 0, 99} {
		fmt.Fprintf(h, "%d,", ctest_sub_4BFDD0(nil, msg, 0))
	}

	// 9. sub_4BFE40 & sub_4C01C0
	stU32(g1319268.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,%d,%d,",
		ctest_sub_4BFE40(),
		ctest_sub_4C01C0(0, 16391, nil, 0),
		ctest_sub_4C01C0(0, 0, nil, 0),
	)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "3175803d99d548ab24238bd330770cdfe0cb21a6"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
