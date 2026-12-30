package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles314(t *testing.T) {
	h := sha1.New()
	add32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	// 1. nox_xxx_cursorSetTooltip_4776B0
	{
		for i := uintptr(0); i < 256; i++ {
			*memmap.PtrUint16(0x5D4594, 1096676+2*i) = 0
		}
		ctest_4776B0(nil)
		add32(uint32(*memmap.PtrUint16(0x5D4594, 1096676)))

		shortBuf, freeShort := alloc.Make([]uint16{}, 32)
		defer freeShort()
		for i, r := range "Hello Tooltip!" {
			shortBuf[i] = uint16(r)
		}
		ctest_4776B0((*uint16)(unsafe.Pointer(&shortBuf[0])))
		for i := uintptr(0); i < 16; i++ {
			add32(uint32(*memmap.PtrUint16(0x5D4594, 1096676+2*i)))
		}

		longBuf, freeLong := alloc.Make([]uint16{}, 300)
		defer freeLong()
		for i := 0; i < 280; i++ {
			longBuf[i] = uint16('A' + (i % 26))
		}
		ctest_4776B0((*uint16)(unsafe.Pointer(&longBuf[0])))
		for i := uintptr(0); i < 256; i++ {
			add32(uint32(*memmap.PtrUint16(0x5D4594, 1096676+2*i)))
		}
		ctest_4776B0(nil)
	}

	// 2. sub_478480, sub_478650, sub_478850, sub_478E50, sub_479280
	{
		o592, o036, o624, o628, o580 := ctest314_getShopState()
		defer ctest314_setShopState(o592, o036, o624, o628, o580)

		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		sliderBuf, freeSlider := alloc.Make([]uint32{}, 128)
		defer freeSlider()
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))

		ctest314_setShopState(200, 75, 0, 0, uint32(uintptr(unsafe.Pointer(&sliderBuf[0]))))
		add32(uint32(ctest_478480(0, 0, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_478480(0, 16393, (*nox_window)(unsafe.Pointer(wPtr)), 40)))
		_, v036, _, _, _ := ctest314_getShopState()
		add32(v036)

		for _, id := range []uint32{3801, 3802, 3803, 3804, 3808, 3808, 3809, 3809, 999} {
			winBuf[0] = id
			add32(uint32(ctest_478480(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
			_, v036, _, _, _ = ctest314_getShopState()
			add32(v036)
		}

		// sub_478650
		add32(uint32(ctest_478650(0, 5, 0)))
		add32(uint32(ctest_478650(0, 19, 0)))
		add32(uint32(ctest_478650(0, 20, 0)))
		add32(uint32(ctest_478650(0, 99, 0)))

		// sub_478850 (a4 == 0)
		ctest_478850(0, 0, 0, 0)

		// sub_478E50
		add32(uint32(ctest_478E50(0, 0, 0)))
		ctest314_setShopState(200, 0, 0, 2, uint32(uintptr(unsafe.Pointer(&sliderBuf[0]))))
		add32(uint32(ctest_478E50(0, 0, (1000<<16)|1000)))

		// sub_479280 (inactive)
		ctest_479280()
	}

	// 3. nox_xxx_guiDialog_479B00
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		winBuf[0] = 999
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))
		add32(uint32(ctest_479B00(0, 0, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_479B00(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
	}

	// 4. nox_xxx_edgeDraw_480EF0
	{
		add32(uint32(ctest_480EF0(0)))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "fcec8be2152064ec760dd7d78921ec31c55796ec"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
