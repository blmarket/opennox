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

func TestSmallLegacyFiles294(t *testing.T) {
	s := newTestServer(t)
	s.Walls.Init()
	s.SetTickRate(30)
	s.SetFrame(200)
	platform.RandSeed(294294)
	s.Rand.Logic.Reset(294294)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	_ = traceSounds(t, s)

	h := sha1.New()
	logf := func(format string, args ...any) {
		fmt.Fprintf(h, format+"\n", args...)
	}

	// 1. sub_509C30 (player name list)
	{
		v688 := cvar(ctestvar294_1599688()).restored(t)
		*(*uint32)(v688.ptr(0)) = 0
		listPtr := memmap.PtrOff(0x5D4594, 1599676)
		defer func() {
			ctest293_listFreeAll((*nox_list_item_t)(listPtr))
			ctest293_listClear((*nox_list_item_t)(listPtr))
		}()

		pl, freePl := alloc.Malloc(5000)
		defer freePl()
		stU32(pl, 2068, 42)
		copy(unsafe.Slice((*byte)(unsafe.Add(pl, 2096)), 32), "TestHero")
		ctest_sub_509C30((*nox_playerInfo)(pl))
		it := ctest293_listFirst((*nox_list_item_t)(listPtr))
		logf("509C30 flag=%d hasItem=%v f24=%d name=%q",
			*(*uint32)(v688.ptr(0)), it != nil, ldU32(it, 24), alloc.GoString((*byte)(unsafe.Add(it, 28))))
	}

	// 2. nox_xxx_math_509ED0 (atan2 -> 0..255 direction)
	{
		v, freeV := alloc.Make([]float32{}, 2)
		defer freeV()
		dirs := [][2]float32{
			{1, 0},
			{1, 1},
			{0, 1},
			{-1, 1},
			{-1, 0},
			{-1, -1},
			{0, -1},
			{1, -1},
		}
		for i, d := range dirs {
			v[0], v[1] = d[0], d[1]
			logf("509ED0_%d=%d", i, ctest_nox_xxx_math_509ED0((*float2)(unsafe.Pointer(&v[0]))))
		}
	}

	// 3. nox_xxx_creatureActuallyMove_50D3B0 & nox_xxx_creatureSetMovePath_50D5A0
	{
		obj, freeObj := alloc.Malloc(1024)
		defer freeObj()
		ud, freeUd := alloc.Malloc(2048)
		defer freeUd()
		stU32(obj, 748, uint32(uintptr(ud)))
		stF32(obj, 56, 100.0)
		stF32(obj, 60, 100.0)
		stF32(obj, 136*4, 5.0) // speed

		// Path of 2 points: (120, 100) and (140, 100)
		stU32(ud, 8, 2) // path len
		stU32(ud, 268, 0)
		stF32(ud, 12, 120.0)
		stF32(ud, 16, 100.0)
		stF32(ud, 20, 140.0)
		stF32(ud, 24, 100.0)

		r1 := ctest_nox_xxx_creatureActuallyMove_50D3B0((*float32)(obj))
		logf("50D3B0_move r=%d dir=(%d,%d) vel=(%.4f,%.4f) idx=%d",
			r1, ldU16(obj, 124), ldU16(obj, 126), ldF32(obj, 22*4), ldF32(obj, 23*4), ldU32(ud, 268))

		// Reached final point (within 8 units)
		stF32(obj, 56, 139.0)
		stF32(obj, 60, 100.0)
		stU32(ud, 268, 1)
		r2 := ctest_nox_xxx_creatureActuallyMove_50D3B0((*float32)(obj))
		logf("50D3B0_done r=%d len=%d", r2, ldU32(ud, 8))

		// SetMovePath already within 8 units of target
		stU8(ud, 544, 0)
		stF32(ud, 556, 140.0)
		stF32(ud, 560, 100.0)
		r3 := ctest_nox_xxx_creatureSetMovePath_50D5A0(int32(uintptr(obj)))
		logf("50D5A0_close=%d", r3)
	}

	// 4. sub_50DE80 (empty player list -> returns 1)
	{
		pt, freePt := alloc.Make([]float32{}, 2)
		defer freePt()
		pt[0], pt[1] = 100, 100
		logf("50DE80=%d", ctest_sub_50DE80(0, &pt[0]))
	}

	// 5. nox_xxx_shopGetItemCost_50E3D0
	{
		oldGem0 := memmap.Uint32(0x5D4594, 2386504)
		oldGem1 := memmap.Uint32(0x5D4594, 2386508)
		oldGem2 := memmap.Uint32(0x5D4594, 2386512)
		defer func() {
			*memmap.PtrUint32(0x5D4594, 2386504) = oldGem0
			*memmap.PtrUint32(0x5D4594, 2386508) = oldGem1
			*memmap.PtrUint32(0x5D4594, 2386512) = oldGem2
		}()
		*memmap.PtrUint32(0x5D4594, 2386504) = 701
		*memmap.PtrUint32(0x5D4594, 2386508) = 702
		*memmap.PtrUint32(0x5D4594, 2386512) = 703

		item, freeItem := alloc.Malloc(1024)
		defer freeItem()
		hp, freeHp := alloc.Malloc(16)
		defer freeHp()
		sess, freeSess := alloc.Malloc(256)
		defer freeSess()
		npc, freeNpc := alloc.Malloc(1024)
		defer freeNpc()
		shopData, freeShopData := alloc.Malloc(2048)
		defer freeShopData()

		stU16(item, 4, 100)  // not a gem
		stU32(item, 32, 200) // base worth = 200
		stU32(item, 556, uint32(uintptr(hp)))
		stU16(hp, 0, 50)  // cur hp
		stU16(hp, 4, 100) // max hp (50% durability)

		stU32(npc, 8, 2) // monster/NPC (not player)
		stU32(npc, 692, uint32(uintptr(shopData)))
		stF32(shopData, 1716, 1.5) // buy mult
		stF32(shopData, 1720, 0.4) // sell mult

		// Test nil TradeSession first
		cBuyNil := ctest_nox_xxx_shopGetItemCost_50E3D0(1, nil, (*server.Object)(item))
		cSellNil := ctest_nox_xxx_shopGetItemCost_50E3D0(0, nil, (*server.Object)(item))
		cRepNil := ctest_nox_xxx_shopGetItemCost_50E3D0(2, nil, (*server.Object)(item))
		logf("50E3D0 nil: buy=%d sell=%d rep=%d", cBuyNil, cSellNil, cRepNil)

		// Gem (type 701 = Diamond) with full HP
		stU16(item, 4, 701)
		stU16(hp, 0, 100)
		cGem := ctest_nox_xxx_shopGetItemCost_50E3D0(0, (*server.TradeSession)(sess), (*server.Object)(item))
		logf("50E3D0 gem=%d", cGem)
	}

	// 6. sub_50F7F0, nox_xxx_tradeP2PAddOfferMB_50FE20, sub_5108D0, sub_510AE0, sub_510D10
	{
		npc, freeNpc := alloc.Malloc(1024)
		defer freeNpc()
		ud, freeUd := alloc.Malloc(512)
		defer freeUd()
		plInfo, freePlInfo := alloc.Malloc(5000)
		defer freePlInfo()
		stU32(ud, 276, uint32(uintptr(plInfo)))
		stU32(npc, 748, uint32(uintptr(ud)))
		stU32(npc, 8, 2) // non-player
		rF7F0 := ctest_sub_50F7F0((*server.Object)(npc), nil)
		logf("50F7F0_npc=%v", rF7F0 == npc)

		sess, freeSess := alloc.Malloc(256)
		defer freeSess()
		logf("50FE20_empty=%d", ctest_nox_xxx_tradeP2PAddOfferMB_50FE20((*server.TradeSession)(sess), 999))

		logf("5108D0_empty=%v", ctest_sub_5108D0((*server.Object)(npc), nil, 123) == nil)
		ctest_sub_510D10((*server.Object)(npc), nil, 100, 0)
		logf("510D10_zero=ok")
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "8df5571803cb19a3dd1b30028bd3764225cd991d"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
