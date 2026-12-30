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

func TestSmallLegacyFiles313(t *testing.T) {
	h := sha1.New()
	add32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	add64 := func(v uint64) {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], v)
		h.Write(b[:])
	}

	// 1. sub_4AEE30 (sine lookup table)
	{
		res := ctest_4AEE30()
		add64(uint64(res))
		for i := uintptr(0); i < 320; i++ {
			add32(*memmap.PtrUint32(0x5D4594, 1309840+4*i))
		}
	}

	// 2. nox_xxx_windowServerOptionsGeneralProc_4AD5D0
	{
		oldMotd := ctest313_getMotd()
		defer ctest313_setMotd(oldMotd)
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))
		add32(uint32(ctest_4AD5D0(0, 0, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		winBuf[0] = 10302
		add32(uint32(ctest_4AD5D0(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(ctest313_getMotd())
		add32(uint32(ctest_4AD5D0(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(ctest313_getMotd())
		winBuf[0] = 999
		add32(uint32(ctest_4AD5D0(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_4AD5D0(0, 16400, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
	}

	// 3. nox_xxx_windowOptionsProc_4ADF30
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		winBuf[0] = 999
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))
		add32(uint32(ctest_4ADF30(0, 0, wPtr, 0)))
		add32(uint32(ctest_4ADF30(0, 16389, wPtr, 0)))
		add32(uint32(ctest_4ADF30(0, 16391, wPtr, 0)))
		add32(uint32(ctest_4ADF30(0, 16396, wPtr, 0)))
	}

	// 4. sub_4B4860 (horizontal slider proc) & sub_4B5010 (horizontal slider pre-proc)
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		childBuf, freeChild := alloc.Make([]uint32{}, 128)
		defer freeChild()
		sdBuf, freeSD := alloc.Make([]byte{}, 32)
		defer freeSD()

		winBuf[2] = 110 // width
		winBuf[3] = 20  // height
		winBuf[8] = uint32(uintptr(unsafe.Pointer(&sdBuf[0])))
		winBuf[11] = 0x100
		winBuf[100] = uint32(uintptr(unsafe.Pointer(&childBuf[0])))
		childBuf[2] = 10
		childBuf[3] = 10

		p := int32(uintptr(unsafe.Pointer(&winBuf[0])))

		// sub_4B5010: set range [10, 60]
		add32(uint32(ctest_4B5010(p, 16395, 10, 60)))
		h.Write(sdBuf[:24])
		add32(childBuf[4])
		add32(childBuf[5])

		// sub_4B5010: set value 30 (in range) and 99 (out of range)
		add32(uint32(ctest_4B5010(p, 16394, 30, 0)))
		h.Write(sdBuf[:24])
		add32(childBuf[4])
		add32(uint32(ctest_4B5010(p, 16394, 99, 0)))
		h.Write(sdBuf[:24])

		// sub_4B5010: 0x4000 mouse drag (win pos is 0,0, width 110)
		add32(uint32(ctest_4B5010(p, 0x4000, 0, 20)))
		h.Write(sdBuf[:24])
		add32(uint32(ctest_4B5010(p, 0x4000, 0, 200)))
		h.Write(sdBuf[:24])
		add32(childBuf[4])

		// sub_4B5010: 23 focus
		add32(uint32(ctest_4B5010(p, 23, 1, 0)))
		add32(winBuf[9])
		add32(uint32(ctest_4B5010(p, 23, 0, 0)))
		add32(winBuf[9])
		add32(uint32(ctest_4B5010(p, 99, 0, 0)))

		// sub_4B4860
		add32(uint32(ctest_4B4860(p, 5, 0, 0)))
		add32(uint32(ctest_4B4860(p, 8, 0, 0)))
		winBuf[11] = 0
		add32(uint32(ctest_4B4860(p, 17, 0, 0)))
		winBuf[11] = 0x100
		add32(uint32(ctest_4B4860(p, 18, 0, 0)))
		add32(uint32(ctest_4B4860(p, 21, 15, 1)))
		add32(uint32(ctest_4B4860(p, 21, 15, 2)))
		add32(uint32(ctest_4B4860(p, 21, 200, 2)))
		add32(uint32(ctest_4B4860(p, 21, 205, 2))) // decrement value
		h.Write(sdBuf[:24])
		add32(childBuf[4])
		add32(uint32(ctest_4B4860(p, 21, 203, 2))) // increment value
		h.Write(sdBuf[:24])
		add32(childBuf[4])
		add32(uint32(ctest_4B4860(p, 21, 999, 2)))
		add32(uint32(ctest_4B4860(p, 99, 0, 0)))
	}

	// 5. nox_xxx_wndScrollBoxDraw_4B4BA0 & nox_xxx_wndScrollBoxProc_4B5320
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		childBuf, freeChild := alloc.Make([]uint32{}, 128)
		defer freeChild()
		sdBuf, freeSD := alloc.Make([]byte{}, 32)
		defer freeSD()

		winBuf[2] = 20  // width
		winBuf[3] = 110 // height
		winBuf[8] = uint32(uintptr(unsafe.Pointer(&sdBuf[0])))
		winBuf[11] = 0x100
		winBuf[100] = uint32(uintptr(unsafe.Pointer(&childBuf[0])))
		childBuf[2] = 10
		childBuf[3] = 10

		p := int32(uintptr(unsafe.Pointer(&winBuf[0])))

		// nox_xxx_wndScrollBoxProc_4B5320: set range [10, 60]
		add32(uint32(ctest_4B5320(p, 16395, 10, 60)))
		h.Write(sdBuf[:24])
		add32(childBuf[5])

		// set value 30
		add32(uint32(ctest_4B5320(p, 16394, 30, 0)))
		h.Write(sdBuf[:24])
		add32(childBuf[5])

		// 0x4007
		add32(uint32(ctest_4B5320(p, 0x4007, 0, 0)))

		// 0x4000 mouse drag
		add32(uint32(ctest_4B5320(p, 0x4000, 0, 20<<16)))
		h.Write(sdBuf[:24])
		add32(uint32(ctest_4B5320(p, 0x4000, 0, 200<<16)))
		h.Write(sdBuf[:24])
		add32(childBuf[5])

		// 23 focus
		add32(uint32(ctest_4B5320(p, 23, 1, 0)))
		add32(winBuf[9])
		add32(uint32(ctest_4B5320(p, 23, 0, 0)))
		add32(winBuf[9])
		add32(uint32(ctest_4B5320(p, 99, 0, 0)))

		// nox_xxx_wndScrollBoxDraw_4B4BA0
		add32(uint32(ctest_4B4BA0(p, 5, 0, 0)))
		add32(uint32(ctest_4B4BA0(p, 8, 0, 0)))
		winBuf[11] = 0
		add32(uint32(ctest_4B4BA0(p, 17, 0, 0)))
		winBuf[11] = 0x100
		add32(uint32(ctest_4B4BA0(p, 18, 0, 0)))
		add32(uint32(ctest_4B4BA0(p, 21, 0xF, 2)))
		add32(uint32(ctest_4B4BA0(p, 21, 0xCB, 2)))
		add32(uint32(ctest_4B4BA0(p, 21, 0xC8, 2))) // increment
		h.Write(sdBuf[:24])
		add32(childBuf[5])
		add32(uint32(ctest_4B4BA0(p, 21, 0xD0, 2))) // decrement
		h.Write(sdBuf[:24])
		add32(childBuf[5])
		add32(uint32(ctest_4B4BA0(p, 21, 999, 2)))
		add32(uint32(ctest_4B4BA0(p, 99, 0, 0)))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "34b0e08c6034215c8f4408e1fdcfc15382a5d898"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
