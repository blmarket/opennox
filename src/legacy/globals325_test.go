package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSmallLegacyFiles325(t *testing.T) {
	s := newTestServer(t)
	g := gui.New(nil)
	cl := &client.Client{Server: s, GUI: g}
	oldGetClient := GetClient
	GetClient = func() Client { return &testClient323{testClient253: &testClient253{c: cl}, r: &testRender323{}} }
	defer func() { GetClient = oldGetClient }()

	oldDnDGet := Nox_xxx_bookGetSpellDnDType_477670
	oldDnDSave := Nox_xxx_bookSaveSpellForDragDrop_477640
	oldDnDClear := Nox_xxx_bookSpellDnDclear_477660
	Nox_xxx_bookGetSpellDnDType_477670 = func() int { return 0 }
	Nox_xxx_bookSaveSpellForDragDrop_477640 = func(a1, a2 int) {}
	Nox_xxx_bookSpellDnDclear_477660 = func() {}
	defer func() {
		Nox_xxx_bookGetSpellDnDType_477670 = oldDnDGet
		Nox_xxx_bookSaveSpellForDragDrop_477640 = oldDnDSave
		Nox_xxx_bookSpellDnDclear_477660 = oldDnDClear
	}()

	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}

	makeWin := func(px, py int) (*gui.Window, unsafe.Pointer) {
		w := g.NewWindowRaw(nil, 0, px, py, 34, 34, nil)
		return w, w.C()
	}

	w500, w500P := makeWin(0, 0)
	defer w500.Destroy()
	w504, w504P := makeWin(10, 100)
	defer w504.Destroy()
	w508, w508P := makeWin(0, 0)
	defer w508.Destroy()
	w512, w512P := makeWin(0, 0)
	defer w512.Destroy()
	w520, w520P := makeWin(0, 0)
	defer w520.Destroy()
	wPackBase, wPackBaseP := makeWin(0, 0)
	defer wPackBase.Destroy()
	wTrapBase, wTrapBaseP := makeWin(0, 0)
	defer wTrapBase.Destroy()

	// Allocate pack (256 bytes) and 5 slot windows + 5 dir windows
	pack, freePack := alloc.Make([]byte{}, 256)
	defer freePack()
	packP := unsafe.Pointer(&pack[0])
	*(*uint32)(unsafe.Add(packP, 204)) = uint32(uintptr(packP))
	*(*uint32)(unsafe.Add(packP, 208)) = uint32(uintptr(wPackBaseP))
	var slotWins [5]*gui.Window
	var dirWins [5]*gui.Window
	for i := 0; i < 5; i++ {
		sw, swP := makeWin(10+i*40, 10)
		defer sw.Destroy()
		slotWins[i] = sw
		*(*uint32)(unsafe.Add(swP, 368)) = uint32(uintptr(packP))
		*(*uint32)(unsafe.Add(packP, 212+4*i)) = uint32(uintptr(swP))

		dw, dwP := makeWin(10+i*40, 50)
		defer dw.Destroy()
		dirWins[i] = dw
		*(*uint32)(unsafe.Add(packP, 232+4*i)) = uint32(uintptr(dwP))
	}
	_ = cmemmap(0x5D4594, 1047940, 1049684-1047940).restored(t)
	*memmap.PtrUint32(0x5D4594, 1048148) = uint32(uintptr(wTrapBaseP))
	for row := 0; row < 4; row++ {
		baseOff := uintptr(1048196 + 256*row)
		*memmap.PtrUint32(0x5D4594, baseOff+204) = uint32(uintptr(memmap.PtrOff(0x5D4594, baseOff)))
		*memmap.PtrUint32(0x5D4594, baseOff+208) = uint32(uintptr(wPackBaseP))
		for s := 0; s < 5; s++ {
			*memmap.PtrUint32(0x5D4594, baseOff+212+uintptr(4*s)) = uint32(uintptr(slotWins[s].C()))
			*memmap.PtrUint32(0x5D4594, baseOff+232+uintptr(4*s)) = uint32(uintptr(dirWins[s].C()))
		}
	}

	g325SetGlobals(
		0, 480, 0, 0,
		uint32(uintptr(w500P)), uint32(uintptr(w504P)), uint32(uintptr(w508P)),
		uint32(uintptr(w512P)), uint32(uintptr(w520P)), 100,
		packP,
	)
	*memmap.PtrUint32(0x852978, 8) = 0
	*memmap.PtrUint32(0x5D4594, 1049476) = 0
	*memmap.PtrUint32(0x5D4594, 1047928) = 0

	// 1. nox_xxx_quickbarButtonBookWnd_45F450
	for _, ev := range []uint32{4, 5, 6, 8} {
		writeU32(uint32(g325QuickbarButtonBookWnd(0, ev)))
	}

	// 2. sub_45F520 (empty slot, non-empty slot toggle)
	wDirBtn, wDirBtnP := makeWin(0, 0)
	defer wDirBtn.Destroy()
	*(*uint32)(unsafe.Add(wDirBtnP, 368)) = 0 // row=0, slot=0
	*memmap.PtrUint32(0x5D4594, 1048196) = 0
	writeU32(uint32(g325Sub45F520(int32(uintptr(wDirBtnP)), 5))) // empty -> 0
	*memmap.PtrUint32(0x5D4594, 1048196) = 5
	*memmap.PtrUint8(0x5D4594, 1048200) = 0
	writeU32(uint32(g325Sub45F520(int32(uintptr(wDirBtnP)), 6))) // -> 1
	writeU32(uint32(g325Sub45F520(int32(uintptr(wDirBtnP)), 8))) // -> 0
	writeU32(uint32(g325Sub45F520(int32(uintptr(wDirBtnP)), 5))) // toggles bit
	writeU32(uint32(*memmap.PtrUint8(0x5D4594, 1048200)))

	// 3. nox_client_trapSetNext_4603A0 & nox_client_trapSetPrev_4603F0
	*memmap.PtrUint8(0x5D4594, 1048140) = 0
	for i := 0; i < 4; i++ {
		g325TrapSetNext()
		writeU32(uint32(*memmap.PtrUint8(0x5D4594, 1048140)))
	}
	for i := 0; i < 4; i++ {
		g325TrapSetPrev()
		writeU32(uint32(*memmap.PtrUint8(0x5D4594, 1048140)))
	}

	// 4. nox_client_spellSetNext_4604F0 & nox_client_spellSetPrev_460540
	pack[200] = 0
	for i := 0; i < 6; i++ {
		g325SpellSetNext()
		writeU32(uint32(pack[200]))
	}
	for i := 0; i < 6; i++ {
		g325SpellSetPrev()
		writeU32(uint32(pack[200]))
	}

	// 5. nox_xxx_quickbarTrapUpDownProc_45F630 (cases 0..4 + non-5)
	wUD, wUDP := makeWin(0, 0)
	defer wUD.Destroy()
	for _, code := range []uint32{0, 1, 3, 4, 99} {
		*(*uint32)(unsafe.Add(wUDP, 368)) = code
		writeU32(uint32(g325TrapUpDownProc(int32(uintptr(wUDP)), 5)))
		writeU32(*memmap.PtrUint32(0x5D4594, 1049704))
	}
	writeU32(uint32(g325TrapUpDownProc(int32(uintptr(wUDP)), 6)))
	writeU32(uint32(g325TrapUpDownProc(int32(uintptr(wUDP)), 9)))

	// 6. nox_xxx_quickbarTrapButtonProc_45F7A0
	writeU32(uint32(g325TrapButtonProc(w500P, 4, 0)))
	writeU32(uint32(g325TrapButtonProc(w500P, 5, 0)))
	writeU32(uint32(g325TrapButtonProc(w500P, 8, 0)))
	writeU32(uint32(g325TrapButtonProc(w500P, 7, 0)))

	// 7. sub_45F8F0 & sub_45F900 (toggle 496 0->1->0)
	*(*uint32)(packP) = 5
	*(*uint8)(unsafe.Add(packP, 4)) = 0
	*memmap.PtrUint32(0x5D4594, 1049492) = 42 // matches testClient323.GetInputSeq() == 42
	writeU32(uint32(g325Sub45F8F0()))
	writeU32(uint32(*(*uint8)(unsafe.Add(packP, 4))))
	*memmap.PtrUint32(0x5D4594, 1049492) = 99 // mismatch -> toggles back
	writeU32(uint32(g325Sub45F8F0()))
	writeU32(uint32(*(*uint8)(unsafe.Add(packP, 4))))

	// 8. nox_xxx_quickbarTrapProc_45FB90
	writeU32(uint32(g325TrapProc(int32(uintptr(w500P)), 4, 0, 0)))
	writeU32(uint32(g325TrapProc(int32(uintptr(w500P)), 5, 0, 0)))
	writeU32(uint32(g325TrapProc(int32(uintptr(w500P)), 8, 0, 0)))

	// 9. nox_xxx_quickbarDrawFn_460000 (v1 == 0, v1 > 0, v1 < 0)
	writeU32(uint32(g325QuickbarDrawFn())) // 100 == 100
	g325SetGlobals(0, 480, 0, 0, uint32(uintptr(w500P)), uint32(uintptr(w504P)), uint32(uintptr(w508P)), uint32(uintptr(w512P)), uint32(uintptr(w520P)), 90, packP)
	writeU32(uint32(g325QuickbarDrawFn())) // 100 > 90 -> 99
	writeU32(*(*uint32)(unsafe.Add(w504P, 20)))
	g325SetGlobals(0, 480, 0, 0, uint32(uintptr(w500P)), uint32(uintptr(w504P)), uint32(uintptr(w508P)), uint32(uintptr(w512P)), uint32(uintptr(w520P)), 110, packP)
	writeU32(uint32(g325QuickbarDrawFn())) // 99 < 110 -> 100
	writeU32(*(*uint32)(unsafe.Add(w504P, 20)))

	// 10. sub_460920 & nox_xxx_quickBarClose_4606B0 & sub_460B90 & sub_460380
	g325Sub460920() // open
	writeU32(*memmap.PtrUint32(0x5D4594, 1049476))
	writeU32(uint32(g325QuickBarClose())) // close -> 1
	writeU32(*memmap.PtrUint32(0x5D4594, 1049476))
	writeU32(uint32(g325QuickBarClose())) // already closed -> 0
	g325Sub460B90(1)
	g325Sub460B90(0)
	g325Sub460380()
	h.Write(pack[:40])

	// 11. nox_xxx_quickBarWnd_45EF50 (not found, empty slot, cases 8/12/16/99)
	*(*uint32)(unsafe.Add(w500P, 368)) = uint32(uintptr(packP))
	writeU32(uint32(g325QuickBarWnd(int32(uintptr(w500P)), 5, 0))) // not in pack -> 0
	sw0 := int32(uintptr(slotWins[0].C()))
	writeU32(uint32(g325QuickBarWnd(sw0, 5, 0)))  // empty slot -> 1
	writeU32(uint32(g325QuickBarWnd(sw0, 8, 0)))  // 0
	writeU32(uint32(g325QuickBarWnd(sw0, 12, 0))) // 0
	writeU32(uint32(g325QuickBarWnd(sw0, 16, 0))) // 0
	writeU32(uint32(g325QuickBarWnd(sw0, 99, 0))) // 1
	writeU32(uint32(g325QuickBarWnd(sw0, 6, 0)))  // no capture -> 1

	g325SetGlobals(0, 480, 0, 0, 0, 0, 0, 0, 0, 0, nil)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "77d57b6e4bdbabc613f002a159ad1003dfbe3f17"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestGlobals325QuickbarDrawUnsigned(t *testing.T) {
	g := gui.New(nil)
	w := g.NewWindowRaw(nil, 0, 0, -1, 10, 10, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(0)
	})
	defer w.Destroy()
	wp := uint32(uintptr(unsafe.Pointer(w.C())))
	// dword_5d4594_1049536 = 0xFFFFFFFF (-1 as int32), winY = -1 (so v1 == 0), nox_win_height = 600.
	// C compares uint32(0xFFFFFFFF) > uint32(600) == true and sets dword_5d4594_1049536 = 600 - 74 = 526.
	g325SetGlobals(0, 600, 0, 0, 0, wp, 0, 0, 0, ^uint32(0), nil)
	defer g325SetGlobals(0, 480, 0, 0, 0, 0, 0, 0, 0, 0, nil)
	if got := g325QuickbarDrawFn(); got != 1 {
		t.Fatalf("quickbarDrawFn = %d, want 1", got)
	}
	if v := g325Get536(); v != 526 {
		t.Fatalf("dword_5d4594_1049536 = %d, want 526 (unsigned comparison)", v)
	}
}
