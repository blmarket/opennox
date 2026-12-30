package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles322(t *testing.T) {
	_ = newTestServer(t)
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeWStr := func(p *uint16) {
		s := (*[64]uint16)(unsafe.Pointer(p))
		for i := 0; i < 64 && s[i] != 0; i++ {
			writeU32(uint32(s[i]))
		}
		writeU32(0)
	}

	// Shared stub buffers
	wText512, free512 := alloc.Make([]uint16{}, 32)
	defer free512()
	copy(wText512, []uint16{'M', 'y', 'S', 'r', 'v', 0})
	wText516, free516 := alloc.Make([]uint16{}, 32)
	defer free516()
	copy(wText516, []uint16{'1', '2', '3', 0})
	wText520, free520 := alloc.Make([]uint16{}, 32)
	defer free520()
	copy(wText520, []uint16{'4', '5', 0})
	wMapItem, freeMapItem := alloc.Make([]uint16{}, 32)
	defer freeMapItem()
	copy(wMapItem, []uint16{'e', 's', 't', 'a', 't', 'e', '\t', 'X', 0})
	wRowItem, freeRowItem := alloc.Make([]uint16{}, 32)
	defer freeRowItem()
	copy(wRowItem, []uint16{'A', 'l', 'i', 'c', 'e', '\t', '1', 0})
	setBuf, freeSetBuf := alloc.Make([]uint16{}, 64)
	defer freeSetBuf()
	selIdx := int32(0)

	stubFn := func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		code := ev.EventCode()
		a1, _ := ev.EventArgsC()
		switch code {
		case 16413:
			switch win.ID() {
			case 512:
				return gui.RawEventResp(uintptr(unsafe.Pointer(&wText512[0])))
			case 516:
				return gui.RawEventResp(uintptr(unsafe.Pointer(&wText516[0])))
			case 520:
				return gui.RawEventResp(uintptr(unsafe.Pointer(&wText520[0])))
			}
		case 16414:
			if a1 != 0 {
				src := (*[64]uint16)(unsafe.Pointer(a1))
				for i := 0; i < 64; i++ {
					setBuf[i] = src[i]
					if src[i] == 0 {
						break
					}
				}
			}
			return gui.RawEventResp(1)
		case 16404:
			return gui.RawEventResp(uintptr(uint32(selIdx)))
		case 16406:
			if win.ID() == 10502 {
				return gui.RawEventResp(uintptr(unsafe.Pointer(&wRowItem[0])))
			}
			return gui.RawEventResp(uintptr(unsafe.Pointer(&wMapItem[0])))
		}
		return gui.RawEventResp(0)
	}

	g := gui.New(nil)
	makeWin := func(parent *gui.Window, id int32) (*gui.Window, []uint32, unsafe.Pointer) {
		gw := g.NewWindowRaw(parent, 0, 0, 0, 100, 100, stubFn)
		gw.SetID(uint(id))
		p := gw.C()
		return gw, unsafe.Slice((*uint32)(p), 101), p
	}

	rootPlr, _, rootPlrP := makeWin(nil, 10500)
	defer rootPlr.Destroy()
	_, _, _ = makeWin(rootPlr, 10501)
	_, _, _ = makeWin(rootPlr, 10502)
	w688G, _, w688P := makeWin(nil, 10503)
	defer w688G.Destroy()
	w692G, _, w692P := makeWin(nil, 10504)
	defer w692G.Destroy()

	// Initialize playerlist linked lists
	g322InitList((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045652)))
	g322InitList((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1045668)))

	// 1. Null-guard paths for sub_456EA0, sub_456FA0, sub_457140, sub_4573A0
	g322SetPlayrlstWins(0, 0, 0)
	writeU32(uint32(g322Sub456EA0(unsafe.Pointer(&wRowItem[0]))))
	writeU32(uint32(g322Sub456FA0()))
	writeU32(uint32(g322Sub457140(1, unsafe.Pointer(&wRowItem[0]))))
	writeU32(uint32(g322Sub4573A0()))

	// 2. Active playerlist windows: sub_456D00, sub_457140, sub_456F10, sub_456EA0, sub_456FA0, sub_4573A0
	g322SetPlayrlstWins(uint32(uintptr(rootPlrP)), uint32(uintptr(w688P)), uint32(uintptr(w692P)))
	outName, freeOut := alloc.Make([]uint16{}, 32)
	defer freeOut()
	g322Sub456D00(0, unsafe.Pointer(&outName[0]))
	writeWStr(&outName[0])

	aliceW, freeAlice := alloc.Make([]uint16{}, 16)
	defer freeAlice()
	copy(aliceW, []uint16{'A', 'l', 'i', 'c', 'e', 0})
	writeU32(uint32(g322Sub456F10(unsafe.Pointer(&aliceW[0]), 0))) // empty list -> -1
	writeU32(uint32(g322Sub457140(7, unsafe.Pointer(&aliceW[0]))))
	writeU32(uint32(g322Sub456EA0(unsafe.Pointer(&aliceW[0]))))
	writeU32(uint32(g322Sub456FA0()))
	writeU32(uint32(g322Sub4573A0()))
	g322SetPlayrlstWins(0, 0, 0)

	// 3. Server options windows: sub_457460, sub_459A40, sub_459AA0, TryHide, ServOptsProc, sub_459C30
	rootSrv, _, rootSrvP := makeWin(nil, 10100)
	defer rootSrv.Destroy()
	_, w10122, _ := makeWin(rootSrv, 10122)
	w10122[9] = 4 // checked bit
	w496G, _, w496P := makeWin(nil, 496)
	defer w496G.Destroy()
	w512G, _, w512P := makeWin(nil, 512)
	defer w512G.Destroy()
	w516G, _, w516P := makeWin(nil, 516)
	defer w516G.Destroy()
	w520G, _, w520P := makeWin(nil, 520)
	defer w520G.Destroy()

	g322SetServOptWins(0, uint32(uintptr(w496P)), (*nox_window)(w512P), uint32(uintptr(w516P)), uint32(uintptr(w520P)))
	writeU32(uint32(g322TryHide())) // 0 when 492 == 0
	writeU32(uint32(g322Sub459C30()))

	g322SetServOptWins(uint32(uintptr(rootSrvP)), uint32(uintptr(w496P)), (*nox_window)(w512P), uint32(uintptr(w516P)), uint32(uintptr(w520P)))

	// sub_457460
	gd, freeGd := alloc.Make([]byte{}, 64)
	defer freeGd()
	binary.LittleEndian.PutUint16(gd[54:56], 250)
	gd[56] = 15
	writeU32(uint32(g322Sub457460(unsafe.Pointer(&gd[0]))))
	writeWStr(&setBuf[0])

	// sub_459A40
	srvName, freeSrvName := alloc.CString("TestServerNameLong123")
	defer freeSrvName()
	writeU32(uint32(g322Sub459A40(unsafe.Pointer(srvName))))
	writeWStr(&setBuf[0])

	// sub_459AA0 (selIdx = 0 -> reads map name; selIdx = -1 -> clears map name)
	selIdx = 0
	gdOut, freeGdOut := alloc.Make([]byte{}, 64)
	defer freeGdOut()
	g322Sub459AA0(unsafe.Pointer(&gdOut[0]))
	h.Write(gdOut)
	selIdx = -1
	g322Sub459AA0(unsafe.Pointer(&gdOut[0]))
	h.Write(gdOut)

	// nox_xxx_guiServerOptionsProc_458590
	writeU32(uint32(g322ServOptsProc(0, 10, 0, 0)))
	writeU32(uint32(g322ServOptsProc(0, 21, 0, 2)))
	writeU32(uint32(g322ServOptsProc(0, 21, 1, 5)))

	// nox_xxx_cliNextMinimapObj_459EC0
	objBuf, freeObjBuf := alloc.Make([]uint32{}, 120)
	defer freeObjBuf()
	objBuf[102] = 0x12345678
	writeU32(uint32(g322NextMinimapObj(unsafe.Pointer(&objBuf[0]))))

	g322SetServOptWins(0, 0, nil, 0, 0)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "9df4d2643eaf621b4624d50c432c37447fdc7259"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}
