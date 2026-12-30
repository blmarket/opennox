package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles301(t *testing.T) {
	g1049484 := cvar(ctestvar_dword_5d4594_1049484_301()).restored(t)
	g1049864 := cvar(ctestvar_dword_5d4594_1049864_301()).restored(t)
	g1062480 := cvar(ctestvar_dword_5d4594_1062480_301()).restored(t)
	g1062508 := cvar(ctestvar_dword_5d4594_1062508_301()).restored(t)
	g1062512 := cvar(ctestvar_dword_5d4594_1062512_301()).restored(t)
	gClose := cvar(ctestvar_nox_xxx_aClosewoodengat_301()).restored(t)
	invGrid := cvar(ctestvar_invGrid_301()).restored(t)
	memAbil := cvar(memmap.PtrOff(0x5D4594, 1047764), 200).restored(t)
	mem1049868 := cvar(memmap.PtrOff(0x5D4594, 1049868), 4).restored(t)
	_ = memAbil
	_ = mem1049868

	h := sha1.New()

	// 1. sub_461010 (early return when 0)
	stU32(g1049484.ptr(0), 0, 0)
	ctest_sub_461010()

	// 2. nox_xxx_netAbilityRewardCli_4611E0
	ctest_nox_xxx_netAbilityRewardCli_4611E0(0, 1, nil)
	ctest_nox_xxx_netAbilityRewardCli_4611E0(6, 1, nil)
	stU32(memmap.PtrOff(0x5D4594, 1047764+24*1), 0, 2)
	stU32(memmap.PtrOff(0x5D4594, 1047764+24*1+16), 0, 1)
	ctest_nox_xxx_netAbilityRewardCli_4611E0(2, 0, nil)
	fmt.Fprintf(h, "%d,", memmap.Uint32(0x5D4594, 1047764+24*1+16))

	// 3. nox_xxx_buttonFindFirstEmptySlot_461250 (full table -> -1)
	{
		tbl, freeTbl := alloc.Calloc(1, 256)
		defer freeTbl()
		for i := 0; i < 200; i += 8 {
			stU32(tbl, i, 1)
		}
		stU8(tbl, 200, 0)
		stU32(gClose.ptr(0), 0, uint32(uintptr(tbl)))
		fmt.Fprintf(h, "%d,", ctest_nox_xxx_buttonFindFirstEmptySlot_461250())
	}

	// 4. sub_461B50 (inventory grid compaction)
	{
		cellSz := 148
		rowCnt := 20
		clear(unsafe.Slice((*byte)(invGrid.ptr(0)), cellSz*rowCnt*4))
		dr1, freeDr1 := alloc.Calloc(1, 160)
		defer freeDr1()
		stU32(dr1, 108, 10)
		stU32(dr1, 112, 0x4000000) // non-stackable
		dr2, freeDr2 := alloc.Calloc(1, 160)
		defer freeDr2()
		stU32(dr2, 108, 20)
		stU32(dr2, 112, 0x4000000)

		// Put dr1 at (row=2, col=0) -> idx = 2, and dr2 at (row=5, col=1) -> idx = 25
		c1 := invGrid.ptr(2 * cellSz)
		stU32(c1, 0, uint32(uintptr(dr1)))
		stU8(c1, 140, 1)
		c2 := invGrid.ptr((5 + rowCnt) * cellSz)
		stU32(c2, 0, uint32(uintptr(dr2)))
		stU8(c2, 140, 1)

		ctest_sub_461B50()
		// After compaction, dr1 should be at (row=0, col=0) -> idx 0, dr2 at (row=0, col=1) -> idx 20
		fmt.Fprintf(h, "%v,%d,%v,%d,%d,%d,",
			ldPtr(invGrid.ptr(0), 0) == dr1, ldU8(invGrid.ptr(0), 140),
			ldPtr(invGrid.ptr(rowCnt*cellSz), 0) == dr2, ldU8(invGrid.ptr(rowCnt*cellSz), 140),
			ldU8(c1, 140), ldU8(c2, 140),
		)
	}

	// 5. sub_4626C0 & sub_462700 (lightning & fire effect float lookup)
	{
		item, freeItem := alloc.Calloc(1, 512)
		defer freeItem()
		mod1, freeMod1 := alloc.Calloc(1, 96)
		defer freeMod1()
		mod2, freeMod2 := alloc.Calloc(1, 96)
		defer freeMod2()

		stU32(mod1, 52, ctest301_fn_lightng())
		stF32(mod1, 56, 12.5)
		stU32(mod2, 52, ctest301_fn_fire())
		stF32(mod2, 56, 7.25)

		fmt.Fprintf(h, "%x,%x,", math.Float64bits(ctest_sub_4626C0(nil)), math.Float64bits(ctest_sub_462700(nil)))
		stU32(item, 112, 0)
		fmt.Fprintf(h, "%x,%x,", math.Float64bits(ctest_sub_4626C0((*client.Drawable)(item))), math.Float64bits(ctest_sub_462700((*client.Drawable)(item))))

		stU32(item, 112, 0x1000)
		stU32(item, 440, uint32(uintptr(mod1)))
		stU32(item, 444, uint32(uintptr(mod2)))
		fmt.Fprintf(h, "%x,%x,",
			math.Float64bits(ctest_sub_4626C0((*client.Drawable)(item))),
			math.Float64bits(ctest_sub_462700((*client.Drawable)(item))),
		)
	}

	// 6. sub_4633B0 (durability scaling)
	{
		item, freeItem := alloc.Calloc(1, 512)
		defer freeItem()
		mod, freeMod := alloc.Calloc(1, 96)
		defer freeMod()
		outA, freeA := alloc.Malloc(4)
		defer freeA()
		outB, freeB := alloc.Malloc(4)
		defer freeB()

		stU16(item, 292, 30)
		stU16(item, 294, 50)
		stU32(item, 112, 0)
		ctest_sub_4633B0(int32(uintptr(item)), outA, outB)
		fmt.Fprintf(h, "%x,%x,", ldU32(outA, 0), ldU32(outB, 0))

		stU32(item, 112, 0x1000)
		stU32(item, 436, uint32(uintptr(mod)))
		stU32(mod, 76, ctest301_fn_4E0380())
		stF32(mod, 80, 1.5)
		r := ctest_sub_4633B0(int32(uintptr(item)), outA, outB)
		fmt.Fprintf(h, "%d,%x,%x,", r, ldU32(outA, 0), ldU32(outB, 0))
	}

	// 7. sub_464770, nox_xxx_clientTradeMB_4657E0, sub_4658A0, sub_465CD0, sub_466220, sub_466550
	stU32(g1049864.ptr(0), 0, 6)
	fmt.Fprintf(h, "%d,", ctest_sub_464770(0, 99, 0))
	stU32(g1049864.ptr(0), 0, 0)
	stU32(g1062480.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,%d,%d,%d,",
		ctest_sub_464770(0, 5, 0),
		ctest_sub_464770(0, 8, 0),
		ctest_sub_464770(0, 7, 0),
		ctest_sub_464770(0, 99, 0),
	)

	pt, freePt := alloc.Malloc(8)
	defer freePt()
	neg1 := int32(-100)
	stU32(pt, 0, uint32(neg1))
	stU32(pt, 4, uint32(neg1))
	fmt.Fprintf(h, "%d,", ctest_nox_xxx_clientTradeMB_4657E0((*int2)(pt)))

	*memmap.PtrUint8(0x5D4594, 1049868) = 0
	ctest_sub_4658A0(0, (*int2)(pt))
	ctest_sub_465CD0(nil, 0, 0, 0)

	// sub_466220 case 16393
	{
		w, freeW := alloc.Calloc(1, 64)
		defer freeW()
		wd, freeWd := alloc.Calloc(1, 32)
		defer freeWd()
		stU32(w, 32, uint32(uintptr(wd)))
		stU32(wd, 4, 850)
		stU32(g1062508.ptr(0), 0, uint32(uintptr(w)))
		fmt.Fprintf(h, "%d,%d,%d,",
			ctest_sub_466220(0, 0, nil, 0),
			ctest_sub_466220(0, 16393, nil, 200),
			ldU32(g1062512.ptr(0), 0),
		)
	}
	fmt.Fprintf(h, "%d,%d,%d,%d,",
		ctest_sub_466550(0, 0),
		ctest_sub_466550(0, 5),
		ctest_sub_466550(0, 6),
		ctest_sub_466550(0, 99),
	)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "4489f185451c57013035241db35f1dc05ca0dc6d"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
