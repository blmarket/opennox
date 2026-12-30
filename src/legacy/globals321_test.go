package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles321(t *testing.T) {
	_ = newTestServer(t)
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeU16s := func(s []uint16) {
		for _, v := range s {
			writeU32(uint32(v))
		}
	}

	g321SetAudioOff()

	textBuf, freeTextBuf := alloc.Make([]uint16{}, 64)
	defer freeTextBuf()
	setBuf, freeSetBuf := alloc.Make([]uint16{}, 64)
	defer freeSetBuf()
	item0, freeItem0 := alloc.Make([]uint16{}, 16)
	defer freeItem0()
	copy(item0, []uint16{'A', 'l', 'i', 'c', 'e', 0})
	item1, freeItem1 := alloc.Make([]uint16{}, 16)
	defer freeItem1()
	copy(item1, []uint16{'B', 'o', 'b', 0})
	selArr, freeSelArr := alloc.Make([]int32{}, 4)
	defer freeSelArr()
	for i := range selArr {
		selArr[i] = -1
	}
	var callLog []int32

	setStubText := func(s string) {
		for i := 0; i < len(s) && i < 63; i++ {
			textBuf[i] = uint16(s[i])
		}
		n := len(s)
		if n > 63 {
			n = 63
		}
		textBuf[n] = 0
	}
	getSetBuf := func() []uint16 {
		var out []uint16
		for i := 0; i < 64 && setBuf[i] != 0; i++ {
			out = append(out, setBuf[i])
		}
		return out
	}
	setSel := func(vals ...int32) {
		for i := 0; i < 4; i++ {
			if i < len(vals) {
				selArr[i] = vals[i]
			} else {
				selArr[i] = -1
			}
		}
	}

	stubFn := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		code := ev.EventCode()
		a1, _ := ev.EventArgsC()
		callLog = append(callLog, int32(win.ID()), int32(code))
		switch code {
		case 16413:
			return gui.RawEventResp(uintptr(unsafe.Pointer(&textBuf[0])))
		case 16414:
			if a1 != 0 {
				src := (*[64]uint16)(unsafe.Pointer(a1))
				for i := 0; i < 64; i++ {
					setBuf[i] = src[i]
					if src[i] == 0 {
						break
					}
				}
			} else {
				setBuf[0] = 0
			}
			return gui.RawEventResp(1)
		case 16404:
			return gui.RawEventResp(uintptr(unsafe.Pointer(&selArr[0])))
		case 16406:
			if a1 == 0 {
				return gui.RawEventResp(uintptr(unsafe.Pointer(&item0[0])))
			}
			return gui.RawEventResp(uintptr(unsafe.Pointer(&item1[0])))
		}
		return gui.RawEventResp(0)
	}

	g := gui.New(nil)
	makeWin := func(parent *gui.Window, id int32) (*gui.Window, []uint32, unsafe.Pointer) {
		gw := g.NewWindowRaw(parent, 0, 0, 0, 100, 100, stubFn)
		gw.SetID(uint(id))
		p := gw.C()
		w := unsafe.Slice((*uint32)(p), 101)
		return gw, w, p
	}

	// Build root window + all children needed by nox_xxx_windowAccessProc_454BA0
	rootG, _, rootP := makeWin(nil, 10000)
	defer rootG.Destroy()

	childIDs := []int32{
		10102, 10103, 10104, 10105, 10109, 10111, 10112, 10113,
		10123, 10124, 10125, 10126, 10127, 10128, 10129, 10130, 10131, 10132, 10133, 10136,
		10185, 10186, 10187, 10188, 10189, 10190, 10191, 10192, 10199,
		10200, 10206, 10207,
	}
	wins := make(map[int32][]uint32)
	winPtrs := make(map[int32]unsafe.Pointer)
	for _, id := range childIDs {
		_, w, p := makeWin(rootG, id)
		wins[id] = w
		winPtrs[id] = p
	}

	// Attach widget_data for listbox 10200 (count at offset 44 = 2 items)
	lbData, freeLbData := alloc.Make([]uint32{}, 16)
	defer freeLbData()
	*(*int16)(unsafe.Add(unsafe.Pointer(&lbData[0]), 44)) = 2
	wins[10200][8] = uint32(uintptr(unsafe.Pointer(&lbData[0])))

	// Set globals
	uptr := func(id int32) uint32 { return uint32(uintptr(winPtrs[id])) }
	g321SetAccessGlobals(
		uint32(uintptr(rootP)),
		uptr(10102), uptr(10105), uptr(10109), uptr(10200), uptr(10111),
		uptr(10104), uptr(10126), uptr(10128), uptr(10130), uptr(10132),
	)
	*memmap.PtrUint32(0x5D4594, 1045524) = uptr(10103)
	*memmap.PtrUint32(0x5D4594, 1045560) = uptr(10125)
	*memmap.PtrUint32(0x5D4594, 1045564) = uptr(10127)
	*memmap.PtrUint32(0x5D4594, 1045568) = uptr(10129)
	*memmap.PtrUint32(0x5D4594, 1045572) = uptr(10131)
	*memmap.PtrUint32(0x5D4594, 1045592) = uptr(10133)

	// 1. nox_xxx_guiServerAccessLoad_4541D0 early return when already loaded
	writeU32(uint32(g321GuiServerAccessLoad(nil)))

	// Reset access state bytes
	b1, b2 := g321GetAccessState()
	for i := range b1 {
		b1[i] = 0
	}
	for i := range b2 {
		b2[i] = 0
	}

	// 2. nox_xxx_windowAccessProc_454BA0: case 16387 (all inner cases + clamping + early outs)
	writeU32(uint32(g321WindowAccessProc(0, 16387, nil, 99999)))                        // missing child
	writeU32(uint32(g321WindowAccessProc(0, 16387, unsafe.Pointer(uintptr(1)), 10126))) // a3==1 early out
	for _, tc := range []struct {
		id  int32
		txt string
	}{
		{10104, "MyPass"},
		{10126, "7"},
		{10126, "99"}, // clamp to 14
		{10126, "-5"}, // clamp to 0
		{10128, "5"},
		{10128, "25"}, // clamp to 14
		{10130, "123"},
		{10132, "456"},
		{10133, "16"},
		{10133, "0"},  // clamp to 1
		{10133, "99"}, // clamp to 32
		{10136, "SysPass"},
		{10199, "10"}, // default
	} {
		setStubText(tc.txt)
		writeU32(uint32(g321WindowAccessProc(0, 16387, nil, tc.id)))
		writeU16s(getSetBuf())
		h.Write(b1)
		h.Write(b2)
	}

	// 3. nox_xxx_windowAccessProc_454BA0: case 16391 (all inner cases + toggled flags)
	for _, id := range []int32{
		10102, 10102, // toggle on and off
		10103,
		10112,
		10113,
		10124,
		10125, 10127, 10129, 10131, // unchecked
		10191, 10192, // empty selection (-1)
		10206, 10207,
		10199, // default
	} {
		setStubText("11")
		setSel(-1)
		writeU32(uint32(g321WindowAccessProc(0, 16391, winPtrs[id], 0)))
		h.Write(b1)
		writeU32(wins[10206][9])
		writeU32(wins[10207][9])
		writeU32(wins[10105][1])
		writeU32(wins[10109][1])
	}
	// Toggle checkbox flag (bit 4 in draw_data.field_0 = index 9) for 10102/10125/10127/10129/10131/10113
	wins[10102][9] |= 4
	wins[10125][9] |= 4
	wins[10127][9] |= 4
	wins[10129][9] |= 4
	wins[10131][9] |= 4
	for _, id := range []int32{10113, 10125, 10127, 10129, 10131} {
		writeU32(uint32(g321WindowAccessProc(0, 16391, winPtrs[id], 0)))
		h.Write(b1)
	}
	// Also test 10125..10131 with empty text when unchecked
	wins[10125][9] &^= 4
	wins[10127][9] &^= 4
	wins[10129][9] &^= 4
	wins[10131][9] &^= 4
	setStubText("")
	for _, id := range []int32{10125, 10127, 10129, 10131} {
		writeU32(uint32(g321WindowAccessProc(0, 16391, winPtrs[id], 0)))
		h.Write(b1)
	}
	// Test 10191 and 10192 with non-empty selection {0, -1} (no matching player -> loop exits cleanly)
	setSel(0, -1)
	writeU32(uint32(g321WindowAccessProc(0, 16391, winPtrs[10191], 0)))
	writeU32(uint32(g321WindowAccessProc(0, 16391, winPtrs[10192], 0)))

	// 4. nox_xxx_windowAccessProc_454BA0: case 16400 (10123, 10200, other)
	writeU32(uint32(g321WindowAccessProc(0, 16400, winPtrs[10123], 3)))
	h.Write(b2)
	writeU32(uint32(g321WindowAccessProc(0, 16400, winPtrs[10200], 0)))
	writeU32(uint32(g321WindowAccessProc(0, 16400, winPtrs[10102], 0)))

	// 5. nox_xxx_windowAccessProc_454BA0: case 16415 (all inner cases + clamping)
	for _, tc := range []struct {
		id  int32
		txt string
	}{
		{10104, "Pass2"},
		{10126, "6"},
		{10126, "20"},
		{10128, "4"},
		{10128, "20"},
		{10130, "789"},
		{10132, "321"},
		{10133, "12"},
		{10133, "0"},
		{10133, "50"},
		{10136, "Sys2"},
		{10102, "10"}, // default
	} {
		setStubText(tc.txt)
		writeU32(uint32(g321WindowAccessProc(0, 16415, winPtrs[tc.id], 0)))
		writeU16s(getSetBuf())
		h.Write(b1)
		h.Write(b2)
	}
	// default outer case
	writeU32(uint32(g321WindowAccessProc(0, 99999, winPtrs[10102], 0)))

	// 6. sub_455770 (empty selection and non-matching selection)
	setSel(-1)
	writeU32(uint32(g321Sub455770()))
	setSel(0, 1, -1)
	writeU32(uint32(g321Sub455770()))

	// 7. sub_4559B0 & sub_455950
	alice, freeAlice := alloc.Make([]uint16{}, 8)
	defer freeAlice()
	copy(alice, []uint16{'A', 'l', 'i', 'c', 'e', 0})
	bob, freeBob := alloc.Make([]uint16{}, 8)
	defer freeBob()
	copy(bob, []uint16{'B', 'o', 'b', 0})
	nobody, freeNobody := alloc.Make([]uint16{}, 8)
	defer freeNobody()
	copy(nobody, []uint16{'X', 0})
	writeU32(uint32(g321Sub4559B0(unsafe.Pointer(&alice[0]))))
	writeU32(uint32(g321Sub4559B0(unsafe.Pointer(&bob[0]))))
	writeU32(uint32(g321Sub4559B0(unsafe.Pointer(&nobody[0]))))
	callLog = nil
	g321Sub455950(unsafe.Pointer(&bob[0]))
	g321Sub455950(unsafe.Pointer(&nobody[0]))
	for _, v := range callLog {
		writeU32(uint32(v))
	}

	// 8. sub_455800
	callLog = nil
	g321Sub455800()
	for _, v := range callLog {
		writeU32(uint32(v))
	}

	// 9. sub_4533D0 early-outs & cases
	writeU32(uint32(g321Sub4533D0(0, 999, 0, 0)))
	g321Set4533D0Globals(0, uint32(uintptr(winPtrs[10200])), uint32(uintptr(rootP)))
	writeU32(uint32(g321Sub4533D0(0, 0x4000, int32(uintptr(rootP)), 0)))
	writeU32(uint32(g321Sub4533D0(0, 16391, int32(uintptr(winPtrs[10199])), 0)))

	// 10. sub_456500 with synthetic 10501/10502 children
	root2G, _, root2P := makeWin(nil, 10500)
	defer root2G.Destroy()
	_, w10501, _ := makeWin(root2G, 10501)
	_, w10502, _ := makeWin(root2G, 10502)
	w688G, w688, w688P := makeWin(nil, 10503)
	defer w688G.Destroy()
	w692G, w692, w692P := makeWin(nil, 10504)
	defer w692G.Destroy()
	g321Set456500Globals(uint32(uintptr(root2P)), uint32(uintptr(w688P)), uint32(uintptr(w692P)))
	g321Sub456500()
	writeU32(w10501[1])
	writeU32(w10502[1])
	writeU32(w688[1])
	writeU32(w692[1])

	// Clean up globals
	g321SetAccessGlobals(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	g321Set4533D0Globals(0, 0, 0)
	g321Set456500Globals(0, 0, 0)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "b775fbf148871e2f79e94538437b8402ab664a77"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestGlobals321Sub455800ReturnNil(t *testing.T) {
	g := gui.New(nil)
	w := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(0)
	})
	defer w.Destroy()
	wp := uint32(uintptr(unsafe.Pointer(w.C())))
	g321SetAccessGlobals(wp, wp, wp, wp, wp, wp, wp, wp, wp, wp, wp)
	defer g321SetAccessGlobals(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)

	oldFlags := noxflags.GetGame()
	noxflags.SetGame(noxflags.GameFlag(1))
	defer func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) }()

	// Link one banned user into list at 0x5D4594+371500.
	uBuf, freeU := alloc.Make([]byte{}, 128)
	defer freeU()
	head := (*[2]uintptr)(memmap.PtrOff(0x5D4594, 371500))
	node := (*[2]uintptr)(unsafe.Pointer(&uBuf[0]))
	oldHead := head[0]
	node[0] = oldHead
	node[1] = uintptr(unsafe.Pointer(head))
	if oldHead != 0 {
		(*[2]uintptr)(unsafe.Pointer(oldHead))[1] = uintptr(unsafe.Pointer(node))
	}
	head[0] = uintptr(unsafe.Pointer(node))
	defer func() {
		head[0] = oldHead
		if oldHead != 0 {
			(*[2]uintptr)(unsafe.Pointer(oldHead))[1] = uintptr(unsafe.Pointer(head))
		}
	}()

	if got := g321Sub455800(); got != nil {
		t.Fatalf("sub_455800 with non-empty banned list returned %v, want nil", got)
	}
}
