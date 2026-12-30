package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"testing"
	"unsafe"

	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

type testRender323 struct {
	Render2
	fonts noxrender.RenderFonts
}

func (r *testRender323) GetFonts() *noxrender.RenderFonts { return &r.fonts }
func (r *testRender323) FontHeight(fnt font.Face) int     { return 10 }

type testClient323 struct {
	*testClient253
	r Render2
}

func (c *testClient323) GetInputSeq() uint { return 42 }
func (c *testClient323) R2() Render2       { return c.r }

func TestSmallLegacyFiles323(t *testing.T) {
	s := newTestServer(t)
	g := gui.New(nil)
	cl := &client.Client{Server: s, GUI: g}
	oldGetClient := GetClient
	GetClient = func() Client { return &testClient323{testClient253: &testClient253{c: cl}, r: &testRender323{}} }
	defer func() { GetClient = oldGetClient }()
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeState := func() {
		for _, v := range g323GetBookState() {
			writeU32(v)
		}
	}

	oldDnDGet := Nox_xxx_bookGetSpellDnDType_477670
	oldDnDSave := Nox_xxx_bookSaveSpellForDragDrop_477640
	oldDnDClear := Nox_xxx_bookSpellDnDclear_477660
	dndType := 1
	Nox_xxx_bookGetSpellDnDType_477670 = func() int { return dndType }
	Nox_xxx_bookSaveSpellForDragDrop_477640 = func(a1, a2 int) {
		dndType = a2
		writeU32(uint32(a1))
		writeU32(uint32(a2))
	}
	Nox_xxx_bookSpellDnDclear_477660 = func() {
		dndType = 0
		writeU32(0xDEAD)
	}
	defer func() {
		Nox_xxx_bookGetSpellDnDType_477670 = oldDnDGet
		Nox_xxx_bookSaveSpellForDragDrop_477640 = oldDnDSave
		Nox_xxx_bookSpellDnDclear_477660 = oldDnDClear
	}()

	makeWin := func(parent *gui.Window, id int32) (*gui.Window, unsafe.Pointer) {
		gw := g.NewWindowRaw(parent, 0, 10, 20, 285, 168, nil)
		gw.SetID(uint(id))
		return gw, gw.C()
	}

	wBook, wBookP := makeWin(nil, 1300)
	defer wBook.Destroy()
	w944, w944P := makeWin(wBook, 1301)
	defer w944.Destroy()
	w948, w948P := makeWin(wBook, 1302)
	defer w948.Destroy()
	w952, w952P := makeWin(wBook, 1303)
	defer w952.Destroy()
	wTab1310, wTab1310P := makeWin(wBook, 1310)
	defer wTab1310.Destroy()
	wTab1320, wTab1320P := makeWin(wBook, 1320)
	defer wTab1320.Destroy()
	wTab999, wTab999P := makeWin(wBook, 999)
	defer wTab999.Destroy()

	// Dummy anim structs (offset 96 points to [4]uint32)
	animFwd, freeAF := alloc.Make([]uint32{}, 32)
	defer freeAF()
	animFwdSub, freeAFS := alloc.Make([]uint32{}, 8)
	defer freeAFS()
	animFwd[24] = uint32(uintptr(unsafe.Pointer(&animFwdSub[0])))

	animBack, freeAB := alloc.Make([]uint32{}, 32)
	defer freeAB()
	animBackSub, freeABS := alloc.Make([]uint32{}, 8)
	defer freeABS()
	animBack[24] = uint32(uintptr(unsafe.Pointer(&animBackSub[0])))

	// Dummy player info buffer (at least 4300 bytes)
	plrBuf, freePlr := alloc.Make([]byte{}, 4600)
	defer freePlr()

	g323SetBookWins(
		(*nox_window)(wBookP),
		uint32(uintptr(w944P)),
		uint32(uintptr(w948P)),
		uint32(uintptr(w952P)),
		uint32(uintptr(unsafe.Pointer(&animFwd[0]))),
		uint32(uintptr(unsafe.Pointer(&animBack[0]))),
		uint32(uintptr(unsafe.Pointer(&plrBuf[0]))),
	)
	*memmap.PtrUint32(0x852978, 8) = 0
	*memmap.PtrUint32(0x5D4594, 1046940) = 2
	*memmap.PtrUint32(0x5D4594, 1047508) = 5
	*memmap.PtrUint32(0x5D4594, 1046960) = 1
	*memmap.PtrUint32(0x5D4594, 1046964) = 2

	// 1. nox_xxx_bookMoveToPage_45B930 (tab=0 and tab=1)
	g323SetBookState(1, 0, 0, 0, 0, 0, 0)
	g323BookMoveToPage(3)
	writeState()
	g323SetBookState(1, 0, 0, 0, 1, 0, 0)
	g323BookMoveToPage(2)
	writeState()

	// 2. nox_xxx_bookHideMB_45ACA0 & nox_client_toggleSpellbook_45AC70
	g323SetBookState(0, 1, 1, 0, 0, 1, 0) // locked
	writeU32(uint32(g323BookHide(0)))
	g323SetBookState(0, 1, 1, 0, 0, 0, 0) // visible -> hides
	writeU32(uint32(g323BookHide(1)))
	writeState()
	writeU32(uint32(g323BookHide(0))) // already hidden -> 0
	g323Book45B010(1)                 // show again
	g323ToggleSpellbook()             // hides

	// 3. nox_xxx_bookWndProc_45B070 (page forward)
	g323SetBookState(1, 0, 0, 0, 0, 1, 0)
	writeU32(uint32(g323BookWndProc(0, 5))) // locked -> 1
	g323SetBookState(1, 0, 0, 0, 0, 0, 0)
	writeU32(uint32(g323BookWndProc(0, 99))) // !=5 -> 0
	writeU32(uint32(g323BookWndProc(0, 5)))  // toc 0 -> 1
	writeState()
	writeU32(uint32(g323BookWndProc(0, 5))) // toc 1 -> pages 0
	writeState()
	writeU32(uint32(g323BookWndProc(0, 5))) // page 0 -> 1
	writeState()
	g323SetBookState(0, 4, 0, 0, 1, 0, 0) // at last page
	writeU32(uint32(g323BookWndProc(0, 5)))
	writeState()

	// 4. nox_xxx_book_45B210 (page backward)
	g323SetBookState(0, 2, 0, 0, 0, 0, 0)
	writeU32(uint32(g323Book45B210(0, 99)))
	writeU32(uint32(g323Book45B210(0, 5))) // page 2 -> 1
	writeState()
	g323SetBookState(0, 0, 0, 0, 1, 0, 0)
	writeU32(uint32(g323Book45B210(0, 5))) // page 0 -> toc last
	writeState()
	writeU32(uint32(g323Book45B210(0, 5))) // toc 1 -> 0
	writeState()
	writeU32(uint32(g323Book45B210(0, 5))) // toc 0 -> stays 0
	writeState()
	g323SetBookState(0, 10, 0, 0, 0, 0, 0) // page >= count -> toc 0
	writeU32(uint32(g323Book45B210(0, 5)))
	writeState()

	// 5. nox_xxx_bookChildWndProcMB_45B360
	g323SetBookState(0, 1, 1, 0, 0, 0, 0)
	writeU32(uint32(g323BookChildWndProc(wTab1310P, 99))) // 0
	writeU32(uint32(g323BookChildWndProc(wTab1310P, 6)))  // 1
	writeU32(uint32(g323BookChildWndProc(wTab999P, 5)))   // 1 (unknown tab)
	writeU32(uint32(g323BookChildWndProc(wTab1310P, 5)))  // back to toc 0
	writeState()
	g323SetBookState(0, 1, 1, 1, 1, 0, 0)
	writeU32(uint32(g323BookChildWndProc(wTab1320P, 5))) // tab 1320 already selected -> toc 0
	writeState()

	// 6. nox_xxx_bookListWndProc_45B5F0 (non-TOC and TOC branches)
	g323SetBookState(0, 0, 0, 0, 0, 0, 0)
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 5, 0)))
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 99, 0)))
	g323SetBookState(1, 0, 0, 0, 0, 0, 0)
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 8, 0)))
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 99, 0)))
	// Click above list (y=5 -> v8 < 0 -> idx = -1)
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 5, (5<<16)|20)))
	writeState()
	// Click valid item 0 (y=42, x=25) with warrior class (plrBuf[2251]=0)
	plrBuf[2251] = 0
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 5, (42<<16)|25)))
	writeState()
	// Release at same pos (a2=6 -> moves to page 0)
	writeU32(uint32(g323BookListWndProc((*nox_window)(wBookP), 6, (42<<16)|25)))
	writeState()

	// 7. nox_xxx_bookWndFn_45CC10
	g323SetBookState(0, 0, 0, 1, 1, 0, 0)
	plrBuf[2251] = 0 // warrior in creature tab -> returns 0
	writeU32(uint32(g323BookWndFn(w952P, 5, 0)))
	g323SetBookState(0, 0, 0, 0, 0, 0, 0)
	writeU32(uint32(g323BookWndFn(w952P, 8, 0)))  // 1
	writeU32(uint32(g323BookWndFn(w952P, 99, 0))) // 0
	writeU32(uint32(g323BookWndFn(w952P, 6, 0)))  // dnd==0 -> 1
	writeU32(uint32(g323BookWndFn(w952P, 5, 0)))  // warrior drag start
	writeState()
	// Release outside window
	writeU32(uint32(g323BookWndFn(w952P, 6, (500<<16)|500)))
	writeState()

	// 8. nox_xxx_guiSpellSortFn_45ABC0 (creature, ability, spell)
	oldAbilName := Nox_xxx_abilityGetName_0_425260
	Nox_xxx_abilityGetName_0_425260 = func(ca int) string {
		if ca == 1 {
			return "Alpha"
		}
		return "Beta"
	}
	defer func() { Nox_xxx_abilityGetName_0_425260 = oldAbilName }()
	oldSpellTitle := Nox_xxx_spellTitle_424930
	Nox_xxx_spellTitle_424930 = func(ind int) (string, bool) {
		if ind == 1 {
			return "Fireball", true
		}
		return "Blink", true
	}
	defer func() { Nox_xxx_spellTitle_424930 = oldSpellTitle }()
	ids, freeIds := alloc.Make([]uint32{}, 2)
	defer freeIds()
	ids[0] = 1
	ids[1] = 2
	g323SetBookState(0, 0, 0, 1, 0, 0, 0)
	writeU32(uint32(g323GuiSpellSortFn(unsafe.Pointer(&ids[0]), unsafe.Pointer(&ids[1]))))
	g323SetBookState(0, 0, 0, 0, 0, 0, 0)
	plrBuf[2251] = 0
	writeU32(uint32(g323GuiSpellSortFn(unsafe.Pointer(&ids[0]), unsafe.Pointer(&ids[1]))))
	plrBuf[2251] = 1
	writeU32(uint32(g323GuiSpellSortFn(unsafe.Pointer(&ids[0]), unsafe.Pointer(&ids[1]))))

	g323SetBookWins(nil, 0, 0, 0, 0, 0, 0)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "fab70c69eb5e362c4754964edce4c97283d94326"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestGlobals323EdgeCases(t *testing.T) {
	g := gui.New(nil)
	oldCli := GetClient
	GetClient = func() Client { return &testClient323{} }
	defer func() { GetClient = oldCli }()
	w := g.NewWindowRaw(nil, 0, 0, 0, 10, 10, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(0)
	})
	defer w.Destroy()
	wp := uint32(uintptr(unsafe.Pointer(w.C())))
	animBuf, freeAnim := alloc.Make([]byte{}, 128)
	defer freeAnim()
	animSubBuf, freeAnimSub := alloc.Make([]byte{}, 32)
	defer freeAnimSub()
	binary.LittleEndian.PutUint32(animBuf[96:100], uint32(uintptr(unsafe.Pointer(&animSubBuf[0]))))
	ap := uint32(uintptr(unsafe.Pointer(&animBuf[0])))
	g323SetBookWins((*nox_window)(w.C()), wp, wp, wp, ap, ap, 0)
	defer g323SetBookWins(nil, 0, 0, 0, 0, 0, 0)

	// 1. nox_xxx_bookChildWndProcMB_45B360 must not dereference nil dword_5d4594_1047516
	// when id is unrelated or the clicked tab is already active (idxMode=1, page=0).
	g323SetBookState(0, 0, 0, 0, 0, 1, 0)
	*memmap.PtrUint32(0x5D4594, 1047516) = 0
	for _, id := range []uint32{9999, 1310} {
		v := id
		if got := g323BookChildWndProc(unsafe.Pointer(&v), 5); got != 1 {
			t.Fatalf("bookChildWndProc(id=%d, nil plr) = %d, want 1", id, got)
		}
	}

	// 2. nox_xxx_bookWndProc_45B070: unsigned comparison (0u < 0 - 0 - 1 == 0xFFFFFFFFu -> true).
	g323SetBookState(0, 0, 0, 0, 0, 0, 0)
	*memmap.PtrUint32(0x5D4594, 1047508) = 0
	*memmap.PtrUint32(0x5D4594, 1046932) = 0
	if got := g323BookWndProc(int32(wp), 5); got != 1 {
		t.Fatalf("bookWndProc(count=0) = %d, want 1", got)
	}
	if idx := g323GetBookState()[1]; idx != 1 {
		t.Fatalf("bookWndProc(count=0): dword_5d4594_1046932 = %d, want 1 (unsigned wraparound)", idx)
	}
}
