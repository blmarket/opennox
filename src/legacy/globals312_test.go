package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles312(t *testing.T) {
	h := sha1.New()
	add32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	// 1. sub_4A6B50 (character name sanitizer)
	{
		cases := []string{
			"",
			"   ",
			"  *Hero 123  ",
			"  ?Bad:Name  ",
			"  <Test>  ",
			"  /Slash\\  ",
			"  |Pipe\"Quote  ",
			"NormalName",
		}
		buf, freeBuf := alloc.Make([]uint16{}, 64)
		defer freeBuf()
		for _, tc := range cases {
			for i := range buf {
				buf[i] = 0
			}
			for i, r := range tc {
				buf[i] = uint16(r)
			}
			ret := ctest_4A6B50((*uint16)(unsafe.Pointer(&buf[0])))
			add32(uint32(ret))
			for i := 0; i < 32; i++ {
				add32(uint32(buf[i]))
			}
		}
	}

	// 3. sub_4A7270 (point in rect)
	{
		rectWin, freeWin := alloc.Make([]uint32{}, 16)
		defer freeWin()
		rectWin[4] = 10  // x1
		rectWin[5] = 20  // y1
		rectWin[6] = 100 // x2
		rectWin[7] = 200 // y2
		p := int32(uintptr(unsafe.Pointer(&rectWin[0])))
		add32(uint32(ctest_4A7270((*nox_window)(intPtr(p)), 4, (50<<16)|50, 0)))
		add32(uint32(ctest_4A7270((*nox_window)(intPtr(p)), 5, (50<<16)|50, 0)))
	}

	// 4. sub_4A7330
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		winBuf[0] = 999 // ID
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))
		add32(uint32(ctest_4A7330(0, 0, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_4A7330(0, 16389, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_4A7330(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
	}

	// 5. nox_xxx_wndRadioButtonProc_4A84E0
	{
		parent, freeP := alloc.Make([]uint32{}, 128)
		defer freeP()
		w1, freeW1 := alloc.Make([]uint32{}, 128)
		defer freeW1()
		w2, freeW2 := alloc.Make([]uint32{}, 128)
		defer freeW2()
		w3, freeW3 := alloc.Make([]uint32{}, 128)
		defer freeW3()

		// Link parent -> w1 -> w2 -> w3
		parent[100] = uint32(uintptr(unsafe.Pointer(&w1[0])))
		w1[97] = uint32(uintptr(unsafe.Pointer(&w2[0])))
		w2[97] = uint32(uintptr(unsafe.Pointer(&w3[0])))
		w1[99] = uint32(uintptr(unsafe.Pointer(&parent[0])))
		w2[99] = uint32(uintptr(unsafe.Pointer(&parent[0])))
		w3[99] = uint32(uintptr(unsafe.Pointer(&parent[0])))
		w1[10] = 42 // group 42
		w2[10] = 42 // same group
		w3[10] = 99 // different group
		w2[9] = 4   // checked
		w3[9] = 4   // checked
		w1[11] = 0x100

		p1 := (*uint32)(unsafe.Pointer(&w1[0]))
		add32(uint32(ctest_4A84E0(p1, 5, 0, 0)))
		add32(uint32(ctest_4A84E0(p1, 6, 0, 0)))
		add32(w1[9])
		add32(w2[9])
		add32(w3[9])
		// Already checked without bit 1
		add32(uint32(ctest_4A84E0(p1, 6, 0, 0)))
		// Already checked with bit 1
		w1[9] |= 2
		add32(uint32(ctest_4A84E0(p1, 7, 0, 0)))
		add32(uint32(ctest_4A84E0(p1, 8, 0, 0)))
		w1[11] = 0
		add32(uint32(ctest_4A84E0(p1, 17, 0, 0)))
		add32(w1[9])
		w1[11] = 0x100
		add32(uint32(ctest_4A84E0(p1, 18, 0, 0)))
		add32(w1[9])
		// Key events
		add32(uint32(ctest_4A84E0(p1, 21, 15, 1)))
		add32(uint32(ctest_4A84E0(p1, 21, 15, 2)))
		add32(uint32(ctest_4A84E0(p1, 21, 200, 2)))
		add32(uint32(ctest_4A84E0(p1, 21, 999, 2)))
		w1[9] = 0
		w2[9] = 4
		add32(uint32(ctest_4A84E0(p1, 21, 28, 2)))
		add32(w1[9])
		add32(w2[9])
		add32(w3[9])
		add32(uint32(ctest_4A84E0(p1, 999, 0, 0)))
	}

	// 6. nox_xxx_wndRadioButtonProcPre_4A93C0
	{
		parent, freeP := alloc.Make([]uint32{}, 128)
		defer freeP()
		w1, freeW1 := alloc.Make([]uint32{}, 128)
		defer freeW1()
		w2, freeW2 := alloc.Make([]uint32{}, 128)
		defer freeW2()

		parent[100] = uint32(uintptr(unsafe.Pointer(&w1[0])))
		w1[97] = uint32(uintptr(unsafe.Pointer(&w2[0])))
		w1[99] = uint32(uintptr(unsafe.Pointer(&parent[0])))
		w1[10] = 7
		w2[10] = 7
		w1[9] = 2
		w2[9] = 4

		txt, freeTxt := alloc.Make([]uint16{}, 16)
		defer freeTxt()
		for i, r := range "Radio" {
			txt[i] = uint16(r)
		}
		p1 := int32(uintptr(unsafe.Pointer(&w1[0])))
		add32(uint32(ctest_4A93C0(p1, 16385, (*uint16)(unsafe.Pointer(&txt[0])), 0)))
		add32(w1[27]) // offset 108
		add32(uint32(ctest_4A93C0(p1, 16392, nil, 0)))
		add32(w1[9])
		add32(w2[9])
		add32(uint32(ctest_4A93C0(p1, 23, nil, 0)))
		add32(w1[9])
		add32(uint32(ctest_4A93C0(p1, 99, nil, 0)))
	}

	// 7. sub_4AABE0
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))

		add32(uint32(ctest_4AABE0(0, 0, wPtr, 0)))
		add32(uint32(ctest_4AABE0(0, 16389, wPtr, 0)))
		winBuf[0] = 300
		add32(uint32(ctest_4AABE0(0, 16391, wPtr, 0)))
		winBuf[0] = 999
		add32(uint32(ctest_4AABE0(0, 16396, wPtr, 0)))
	}

	// 8. sub_4AB390
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		winBuf[0] = 999
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))
		add32(uint32(ctest_4AB390(0, 23, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_4AB390(0, 99, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_4AB390(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "3d3d3442770d8111da4bfe2ef5710e31470cefa1"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
