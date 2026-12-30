package legacy

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapio"
)

func TestSmallLegacyFiles296(t *testing.T) {
	g741332 := cvar(ctestvar_dword_5d4594_741332()).restored(t)
	g741648 := cvar(ctestvar_dword_5d4594_741648()).restored(t)
	g741652 := cvar(ctestvar_dword_5d4594_741652()).restored(t)
	_ = g741648
	_ = g741652

	// Save memmap regions we touch
	memCounters := cvar(memmap.PtrOff(0x5D4594, 741336), 16).restored(t)
	memRNG := cvar(memmap.PtrOff(0x5D4594, 741384), 280).restored(t)
	_ = memCounters
	_ = memRNG

	h := sha1.New()

	// 1. nox_xxx_wallMath_427F30
	{
		pt, freePt := alloc.Malloc(8)
		defer freePt()
		poly, freePoly := alloc.Malloc(32)
		defer freePoly()

		coords := [8]int32{100 * 23, 90 * 23, 90 * 23, 100 * 23, 110 * 23, 100 * 23, 100 * 23, 110 * 23}
		for i, c := range coords {
			stU32(poly, i*4, uint32(c))
		}
		pts := [][2]int32{
			{50, 100 * 23},
			{100 * 23, 50},
			{5889, 100 * 23},
			{100 * 23, 5889},
			{100 * 23, 100 * 23},
			{100 * 23, 90 * 23},
			{90 * 23, 100 * 23},
			{110 * 23, 100 * 23},
			{100 * 23, 110 * 23},
			{95 * 23, 95 * 23},
			{94 * 23, 95 * 23},
			{105 * 23, 95 * 23},
			{106 * 23, 95 * 23},
			{95 * 23, 105 * 23},
			{94 * 23, 105 * 23},
			{105 * 23, 105 * 23},
			{106 * 23, 105 * 23},
			{89 * 23, 100 * 23},
			{111 * 23, 100 * 23},
			{100 * 23, 89 * 23},
			{100 * 23, 111 * 23},
		}
		for _, p := range pts {
			stU32(pt, 0, uint32(p[0]))
			stU32(pt, 4, uint32(p[1]))
			fmt.Fprintf(h, "%d,", ctest_nox_xxx_wallMath_427F30((*int2)(pt), poly))
		}
	}

	// 2. sub_428220
	{
		pt, freePt := alloc.Malloc(8)
		defer freePt()
		rect, freeRect := alloc.Malloc(16)
		defer freeRect()
		stF32(rect, 0, 10.5)
		stF32(rect, 4, 20.5)
		stF32(rect, 8, 30.5)
		stF32(rect, 12, 40.5)
		cases := [][2]float32{
			{20, 30},
			{10.5, 20.5},
			{30.5, 40.5},
			{10.4, 30},
			{30.6, 30},
			{20, 20.4},
			{20, 40.6},
		}
		for _, c := range cases {
			stF32(pt, 0, c[0])
			stF32(pt, 4, c[1])
			fmt.Fprintf(h, "%d,", ctest_sub_428220((*float2)(pt), (*float4)(rect)))
		}
	}

	// 3. nox_shape_box_calc
	{
		sh, freeSh := alloc.Malloc(64)
		defer freeSh()
		dims := [][2]float32{
			{0, 0},
			{10, 20},
			{23.5, 46.25},
			{100, 100},
		}
		for _, d := range dims {
			stU32(sh, 0, 2)
			stF32(sh, 8, d[0])
			stF32(sh, 12, d[1])
			ctest_nox_shape_box_calc((*nox_shape)(sh))
			for off := 16; off < 48; off += 4 {
				fmt.Fprintf(h, "%x,", ldU32(sh, off))
			}
		}
	}

	// 4. sub_4282F0
	{
		dst, freeDst := alloc.Calloc(1, 700)
		defer freeDst()
		src, freeSrc := alloc.Calloc(1, 128)
		defer freeSrc()

		copy(unsafe.Slice((*byte)(src), 10), "PlayerA\x00")
		stU32(src, 12, 111)
		stU32(src, 16, 222)
		stU8(src, 20, 3)
		stU8(src, 21, 4)
		stU32(src, 24, 1000)
		stU8(src, 28, 7)

		copy(unsafe.Slice((*byte)(unsafe.Add(src, 32)), 10), "PlayerB\x00")
		stU32(src, 32+12, 333)
		stU32(src, 32+16, 444)
		stU8(src, 32+20, 5)
		stU8(src, 32+21, 6)
		stU32(src, 32+24, 2000)
		stU8(src, 32+28, 9)

		stU32(g741332.ptr(0), 0, 0)
		ret := ctest_sub_4282F0((*gameReport)(dst), (*reportPlayer)(src), 2)
		fmt.Fprintf(h, "%d,%d,%d,", int32(uintptr(ret)), ldU16(dst, 6), ldU32(g741332.ptr(0), 0))

		namesArr := ldPtr(dst, 608)
		for i := 0; i < 2; i++ {
			np := ldPtr(namesArr, i*4)
			b := unsafe.Slice((*byte)(np), 10)
			if idx := bytes.IndexByte(b, 0); idx >= 0 {
				h.Write(b[:idx])
			}
			fmt.Fprintf(h, "%d,%d,%d,%d,%d,",
				ldU32(ldPtr(dst, 612), i*4),
				ldU32(ldPtr(dst, 616), i*4),
				ldU8(ldPtr(dst, 620), i),
				ldU8(ldPtr(dst, 624), i),
				ldU8(ldPtr(dst, 632), i),
			)
		}
		ctest_sub_4282F0((*gameReport)(dst), (*reportPlayer)(src), 0)
		fmt.Fprintf(h, "%d,%d,", ldU16(dst, 6), ldU32(g741332.ptr(0), 0))
	}

	// 5. nox_server_mapRWPolygons_428CD0(1)
	fmt.Fprintf(h, "%d,", ctest_nox_server_mapRWPolygons_428CD0((*mapio.MapCorners)(intPtr(1))))

	// 6. sub_429450, nox_xxx_wall_4296E0, sub_429A00
	{
		wall, freeWall := alloc.Calloc(1, 32)
		defer freeWall()
		poly, freePoly := alloc.Malloc(32)
		defer freePoly()
		coords := [8]int32{100 * 23, 90 * 23, 90 * 23, 100 * 23, 110 * 23, 100 * 23, 100 * 23, 110 * 23}
		for i, c := range coords {
			stU32(poly, i*4, uint32(c))
		}
		stU16(memmap.PtrOff(0x5D4594, 741336), 0, 0)
		stU16(memmap.PtrOff(0x5D4594, 741340), 0, 0)
		stU16(memmap.PtrOff(0x5D4594, 741348), 0, 0)

		stU8(wall, 4, 0x4C)
		stU8(wall, 5, 100)
		stU8(wall, 6, 100)
		ctest_sub_429450((*server.Wall)(wall), nil)
		ctest_sub_429450((*server.Wall)(wall), (*mapio.MapCorners)(poly))
		ctest_nox_xxx_wall_4296E0((*server.Wall)(wall), nil)
		ctest_nox_xxx_wall_4296E0((*server.Wall)(wall), (*mapio.MapCorners)(poly))
		ctest_sub_429A00((*server.Wall)(wall), nil)
		ctest_sub_429A00((*server.Wall)(wall), (*mapio.MapCorners)(poly))

		stU8(wall, 5, 50)
		stU8(wall, 6, 50)
		ctest_sub_429450((*server.Wall)(wall), (*mapio.MapCorners)(poly))
		ctest_nox_xxx_wall_4296E0((*server.Wall)(wall), (*mapio.MapCorners)(poly))
		ctest_sub_429A00((*server.Wall)(wall), (*mapio.MapCorners)(poly))

		stU8(wall, 4, 0)
		stU8(wall, 5, 100)
		stU8(wall, 6, 100)
		ctest_sub_429450((*server.Wall)(wall), nil)
		ctest_nox_xxx_wall_4296E0((*server.Wall)(wall), nil)
		ctest_sub_429A00((*server.Wall)(wall), nil)

		fmt.Fprintf(h, "%d,%d,%d,",
			ldU16(memmap.PtrOff(0x5D4594, 741336), 0),
			ldU16(memmap.PtrOff(0x5D4594, 741340), 0),
			ldU16(memmap.PtrOff(0x5D4594, 741348), 0),
		)
	}

	// 7. sub_42AAA0 & sub_42ABF0 (Knuth subtractive RNG)
	{
		seedPtr, freeSeed := alloc.Malloc(4)
		defer freeSeed()
		stU32(memmap.PtrOff(0x5D4594, 741656), 0, 0)
		seed := int32(-12345)
		stU32(seedPtr, 0, uint32(seed))
		for i := 0; i < 80; i++ {
			v := ctest_sub_42AAA0(seedPtr)
			fmt.Fprintf(h, "%x,", math.Float64bits(v))
		}
		fmt.Fprintf(h, "%d,", ldI32(seedPtr, 0))

		buf, freeBuf := alloc.Calloc(1, 64)
		defer freeBuf()
		ctest_sub_42ABF0(int32(uintptr(buf)), 64, 98765)
		h.Write(unsafe.Slice((*byte)(buf), 64))
		ctest_sub_42ABF0(int32(uintptr(buf)), 32, -42)
		h.Write(unsafe.Slice((*byte)(buf), 32))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "3df3eb7027eb76fdf53f9e6e82de6d97d798df68"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
