package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles316(t *testing.T) {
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
	addBool := func(v bool) {
		if v {
			add32(1)
		} else {
			add32(0)
		}
	}

	// 1. sub_484C00, nox_xxx_spriteChangeLightSize_484C30, sub_484CE0, nox_xxx_spriteChangeIntensity_484D70_light_intensity
	{
		buf, freeBuf := alloc.Make([]byte{}, 64)
		defer freeBuf()
		p := int32(uintptr(unsafe.Pointer(&buf[0])))
		for _, a2 := range []int32{0, 45, 90, 180, 360} {
			add64(uint64(ctest_484C00((*spriteLight)(intPtr(p)), a2)))
			add64(uint64(ctest_484C30((*spriteLight)(intPtr(p)), a2)))
			h.Write(buf[:40])
		}
		for _, f := range []float32{0.0, 12.5, 63.0, 100.0} {
			add32(uint32(ctest_484CE0((*spriteLight)(intPtr(p)), f)))
			add32(uint32(ctest_484D70((*spriteLight)(intPtr(p)), f)))
			h.Write(buf[:40])
		}
	}

	// 2. sub_4873C0, sub_487750, sub_487790
	{
		chBuf, freeCh := alloc.Make([]uint32{}, 80)
		defer freeCh()
		p := int32(uintptr(unsafe.Pointer(&chBuf[0])))
		chBuf[212/4] = 1
		add32(uint32(ctest_4873C0((*nox_audio_channel_t)(intPtr(p)))))
		chBuf[192/4] = 4
		chBuf[196/4] = 4
		add32(uint32(ctest_487750((*nox_audio_channel_t)(intPtr(p)))))
		add32(uint32(ctest_487790((*nox_audio_channel_t)(intPtr(p)), 3)))
	}

	// 3. sub_487C50 (list append + sum)
	{
		hdr, freeHdr := alloc.Make([]uint32{}, 16)
		defer freeHdr()
		n1, freeN1 := alloc.Make([]uint32{}, 16)
		defer freeN1()
		n2, freeN2 := alloc.Make([]uint32{}, 16)
		defer freeN2()
		listHead := uint32(uintptr(unsafe.Pointer(&hdr[2])))
		hdr[2] = listHead
		hdr[3] = listHead
		n1[4] = 100
		n2[4] = 250
		p := int32(uintptr(unsafe.Pointer(&hdr[0])))
		add32(uint32(ctest_487C50((*audioQueue)(intPtr(p)), (*uint32)(unsafe.Pointer(&n1[0])))))
		add32(uint32(ctest_487C50((*audioQueue)(intPtr(p)), (*uint32)(unsafe.Pointer(&n2[0])))))
		add32(hdr[1])
		addBool(n1[5] == uint32(p) && n2[5] == uint32(p) && hdr[2] != listHead)
	}

	// 4. nox_xxx_wndEditProc_487D70 & nox_xxx_wndEditProcPre_488710
	{
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		edBuf, freeEd := alloc.Make([]byte{}, 1100)
		defer freeEd()
		winBuf[8] = uint32(uintptr(unsafe.Pointer(&edBuf[0])))
		winBuf[11] = 0x100
		p := int32(uintptr(unsafe.Pointer(&winBuf[0])))
		wp := (*nox_window)(unsafe.Pointer(&winBuf[0]))

		txt, freeTxt := alloc.Make([]uint16{}, 16)
		defer freeTxt()
		for i, r := range "abc" {
			txt[i] = uint16(r)
		}
		// 16414 set text
		add32(uint32(ctest_488710(p, 16414, (*uint16)(unsafe.Pointer(&txt[0])), 0)))
		// 16413 get data ptr
		addBool(ctest_488710(p, 16413, nil, 0) == int32(uintptr(unsafe.Pointer(&edBuf[0]))))
		add32(uint32(ctest_488710(p, 99, nil, 0)))

		// Edit proc cases
		add32(uint32(ctest_487D70(wp, 8, 0, 0)))
		winBuf[11] = 0
		add32(uint32(ctest_487D70(wp, 17, 0, 0)))
		winBuf[11] = 0x100
		winBuf[9] = 2
		add32(uint32(ctest_487D70(wp, 18, 0, 0)))
		add32(winBuf[9])
		add32(uint32(ctest_487D70(wp, 21, 1, 2)))  // Esc -> 0
		add32(uint32(ctest_487D70(wp, 21, 14, 1))) // Backspace key-down -> 1
		add32(uint32(ctest_487D70(wp, 21, 14, 2))) // Backspace key-up -> trims 'c'
		h.Write(edBuf[:10])
		add32(uint32(ctest_487D70(wp, 21, 15, 2)))  // Tab
		add32(uint32(ctest_487D70(wp, 21, 28, 2)))  // Enter
		add32(uint32(ctest_487D70(wp, 21, 200, 2))) // Up
		add32(uint32(ctest_487D70(wp, 99, 0, 0)))
	}

	// 5. nox_xxx_checkSomeFlagsOnJoin_4899C0, nox_xxx_windowMplayFilterProc_489E70, nox_xxx_onChar_488BD0, sub_489FB0
	{
		o348, o380 := ctest316_getFilterState()
		oldMode := *memmap.PtrUint32(0x5D4594, 1193372)
		var oldFilter [11]uint32
		for i := range oldFilter {
			oldFilter[i] = *memmap.PtrUint32(0x5D4594, 1193388+4*uintptr(i))
		}
		defer func() {
			ctest316_setFilterState(o348, o380)
			*memmap.PtrUint32(0x5D4594, 1193372) = oldMode
			for i := range oldFilter {
				*memmap.PtrUint32(0x5D4594, 1193388+4*uintptr(i)) = oldFilter[i]
			}
		}()

		ctest316_setFilterState(0, 0)
		ctest_488BD0('A')
		add32(uint32(ctest_489FB0()))

		srvBuf, freeSrv := alloc.Make([]byte{}, 256)
		defer freeSrv()
		srv := (*nox_gui_server_ent_t)(unsafe.Pointer(&srvBuf[0]))

		// Mode 0 -> always 1
		*memmap.PtrUint32(0x5D4594, 1193372) = 0
		add32(uint32(ctest_4899C0(srv)))

		// Mode 1 -> checks flags 0x10/0x20 and version
		*memmap.PtrUint32(0x5D4594, 1193372) = 1
		add32(uint32(ctest_4899C0(srv))) // wrong version
		binary.LittleEndian.PutUint32(srvBuf[48:52], ctest316_clientVersCode)
		add32(uint32(ctest_4899C0(srv))) // right version -> 1
		srvBuf[100] = 0x10
		add32(uint32(ctest_4899C0(srv))) // flag 0x10 -> 0
		srvBuf[100] = 0x20
		add32(uint32(ctest_4899C0(srv))) // flag 0x20 -> 0
		srvBuf[100] = 0

		// Mode 2 -> custom filter
		*memmap.PtrUint32(0x5D4594, 1193372) = 2
		for i := uintptr(0); i < 11; i++ {
			*memmap.PtrUint32(0x5D4594, 1193388+4*i) = 0
		}
		*memmap.PtrUint32(0x5D4594, 1193388+0) = 1    // check ping
		*memmap.PtrUint32(0x5D4594, 1193388+16) = 100 // max ping 100
		binary.LittleEndian.PutUint32(srvBuf[96:100], 150)
		add32(uint32(ctest_4899C0(srv))) // 150 > 100 -> 0
		binary.LittleEndian.PutUint32(srvBuf[96:100], 9999)
		add32(uint32(ctest_4899C0(srv))) // 9999 bypass -> 1
		binary.LittleEndian.PutUint32(srvBuf[96:100], 50)
		*memmap.PtrUint32(0x5D4594, 1193388+4) = 1 // check flag 0x10
		srvBuf[100] = 0x10
		add32(uint32(ctest_4899C0(srv))) // 0
		srvBuf[100] = 0
		*memmap.PtrUint32(0x5D4594, 1193388+40) = 1 // check version
		add32(uint32(ctest_4899C0(srv)))            // 1

		// Filter proc
		winBuf, freeWin := alloc.Make([]uint32{}, 128)
		defer freeWin()
		winBuf[0] = 999
		wPtr := (*int32)(unsafe.Pointer(&winBuf[0]))
		add32(uint32(ctest_489E70(0, 23, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_489E70(0, 99, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
		add32(uint32(ctest_489E70(0, 16391, (*nox_window)(unsafe.Pointer(wPtr)), 0)))
	}

	got := hex.EncodeToString(h.Sum(nil))
	const want = "81936c3350bc7bbbae6c0df25751aeea80291ce4"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestVoiceUpdateCallback(t *testing.T) {
	oldTicks, oldTimerTicks := PlatformTicks, interp.PlatformTicks
	t.Cleanup(func() { PlatformTicks, interp.PlatformTicks = oldTicks, oldTimerTicks })
	PlatformTicks = func() uint64 { return 1 }
	interp.PlatformTicks = PlatformTicks

	channel, voice, table := newCmem(t, 320), newCmem(t, 312), newCmem(t, 40)
	channel.setPtr(200, voice)
	voice.setPtr(0, channel[200:])
	voice.set32(16, 2) // timer updated, cleared by sub_4BD840 before the callback
	voice.set32(124, 1)
	voice.setPtr(132, channel)
	voice.setPtr(172, table)
	voice.setPtr(288, newCmem(t, 4))
	table.set32(32, uint32(uintptr(testVoiceUpdatePtr())))
	ctest_4873C0((*nox_audio_channel_t)(intPtr(channel.addr(0))))
	if got := voice.u32(124); got != 42 {
		t.Fatalf("voice update marker = %d, want 42", got)
	}
}
