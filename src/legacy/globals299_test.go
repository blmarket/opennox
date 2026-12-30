package legacy

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles299(t *testing.T) {
	g2576 := cvar(ctestvar_dword_8531A0_2576_299()).restored(t)
	g1320964 := cvar(ctestvar_dword_5d4594_1320964_299()).restored(t)
	g1321040 := cvar(ctestvar_dword_5d4594_1321040_299()).restored(t)
	g1321204 := cvar(ctestvar_dword_5d4594_1321204_299()).restored(t)
	g1321252 := cvar(ctestvar_dword_5d4594_1321252_299()).restored(t)
	memSummon := cvar(memmap.PtrOff(0x5D4594, 1321180), 16).restored(t)
	memGold1 := cvar(memmap.PtrOff(0x5D4594, 1320100), 64).restored(t)
	memGold2 := cvar(memmap.PtrOff(0x5D4594, 1320240), 64).restored(t)
	memGold3 := cvar(memmap.PtrOff(0x5D4594, 1320868), 64).restored(t)
	_ = memSummon
	_ = memGold1
	_ = memGold2
	_ = memGold3

	h := sha1.New()

	// 1. sub_4C0630, sub_4C0C90
	fmt.Fprintf(h, "%d,%d,%d,",
		ctest_sub_4C0630(0, 0, 0),
		ctest_sub_4C0630(0, 8, 0),
		ctest_sub_4C0C90(0, 0, nil, 0),
	)

	// 2. Trade guards & sub_4C1B50
	stU32(g2576.ptr(0), 0, 0)
	stU32(g1320964.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,%d,%v,%d,%d,",
		ctest_nox_xxx_netP2PStartTrade_4C1320(0),
		ctest_sub_4C1590(),
		ctest_nox_xxx_tradeClientAddItem_4C1790(nil) == nil,
		ctest_sub_4C1B50(nil),
		ctest_nox_xxx_prepareP2PTrade_4C1BF0(),
	)
	stU32(g2576.ptr(0), 0, 1)
	stU32(g1320964.ptr(0), 0, 1)
	fmt.Fprintf(h, "%d,", ctest_nox_xxx_netP2PStartTrade_4C1320(0))

	pkt, freePkt := alloc.Calloc(1, 32)
	defer freePkt()
	stU32(pkt, 2, 1234)
	stU32(pkt, 6, 567)
	stU32(pkt, 10, 890)
	fmt.Fprintf(h, "%d,", ctest_sub_4C1B50((*tradeGoldPkt299)(pkt)))
	h.Write(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1320240)), 16))
	h.Write(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1320868)), 16))
	h.Write(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1320100)), 16))

	stU32(pkt, 6, 0)
	fmt.Fprintf(h, "%d,", ctest_sub_4C1B50((*tradeGoldPkt299)(pkt)))
	h.Write(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1320868)), 8))

	// 3. nox_xxx_wndSummonGet_4C2410
	{
		for i := 0; i < 4; i++ {
			*memmap.PtrUint32(0x5D4594, uintptr(1321180+4*i)) = uint32(100 + i)
		}
		pt, freePt := alloc.Malloc(8)
		defer freePt()
		fmt.Fprintf(h, "%d,", ctest_nox_xxx_wndSummonGet_4C2410(nil))
		for _, xy := range [][2]int32{{-1, 0}, {2, 0}, {0, -1}, {0, 2}, {0, 0}, {0, 1}, {1, 0}, {1, 1}} {
			stU32(pt, 0, uint32(xy[0]))
			stU32(pt, 4, uint32(xy[1]))
			fmt.Fprintf(h, "%d,", ctest_nox_xxx_wndSummonGet_4C2410((*int2)(pt)))
		}
	}

	// 4. nox_xxx_wndSummonBigButtonProc_4C24B0
	{
		win, freeWin := alloc.Calloc(1, 64)
		defer freeWin()
		stU32(g1321040.ptr(0), 0, uint32(uintptr(win)))
		for _, msg := range []int32{5, 6, 17, 18, 99} {
			fmt.Fprintf(h, "%d:%x,", ctest_nox_xxx_wndSummonBigButtonProc_4C24B0(0, msg, 0), ldU32(win, 36))
		}
	}

	// 5. nox_client_orderCreature & nox_xxx_clientOrderCreature_4C2A60
	{
		ctest_nox_client_orderCreature(0, 1)
		obj, freeObj := alloc.Calloc(1, 64)
		defer freeObj()
		stU32(g1321204.ptr(0), 0, 0)
		stU32(obj, 32, 2)
		fmt.Fprintf(h, "%d,%d,%d,%d,",
			ctest_nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(obj), 0),
			ctest_nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(obj), 5),
			ctest_nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(obj), 6),
			ctest_nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(obj), 7),
		)
		stU32(obj, 32, 1)
		fmt.Fprintf(h, "%d,", ctest_nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(obj), 7))
	}

	// 6. nox_xxx_wndSummonProc_4C2B10, sub_4C3A60, sub_4C3EB0, sub_4C3FC0, sub_4C4100
	fmt.Fprintf(h, "%d,%d,%d,",
		ctest_nox_xxx_wndSummonProc_4C2B10(nil, 0, 0),
		ctest_nox_xxx_wndSummonProc_4C2B10(nil, 5, 0),
		ctest_nox_xxx_wndSummonProc_4C2B10(nil, 6, 0),
	)
	fmt.Fprintf(h, "%d,%d,",
		ctest_sub_4C3A60(nil, 0x13, 0, 0),
		ctest_sub_4C3A60(nil, 0x14, 0, 0),
	)
	fmt.Fprintf(h, "%d,%d,%d,",
		ctest_sub_4C3EB0(0, 99, 0, 0),
		ctest_sub_4C3EB0(0, 21, 1, 0),
		ctest_sub_4C3EB0(0, 21, 5, 0),
	)
	stU32(g1321252.ptr(0), 0, 0)
	fmt.Fprintf(h, "%d,%d,",
		ctest_sub_4C3FC0(0),
		ctest_sub_4C4100(0),
	)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "317f0f3ff4c130cd2db66daa9fd49dad19a7e411"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
