package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles320(t *testing.T) {
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return 1000 }
	defer func() { interp.PlatformTicks = oldTicks }()
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeF64 := func(v float64) {
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
		h.Write(b[:])
	}

	// 1. sub_44E110 with pre-allocated drawable buffers
	var drawBufs [12][]uint32
	var ptrs [12]uint32
	for i := 0; i < 12; i++ {
		b, freeB := alloc.Make([]uint32{}, 40)
		defer freeB()
		b[30] = uint32(i + 1)
		drawBufs[i] = b
		ptrs[i] = uint32(uintptr(unsafe.Pointer(&b[0])))
	}
	g320Set44E110Ptrs(1, ptrs)
	res44E110 := g320Sub44E110()
	if res44E110 != unsafe.Pointer(&drawBufs[11][0]) {
		t.Fatalf("sub_44E110 returned unexpected pointer")
	}
	for i := 0; i < 12; i++ {
		writeU32(drawBufs[i][30])
	}
	g320Set44E110Ptrs(0, [12]uint32{})

	// 2. sub_44E8B0
	g320Set831220(0)
	writeF64(g320Sub44E8B0())
	g320Set831220(255)
	writeF64(g320Sub44E8B0())
	g320Set831220(42)
	writeF64(g320Sub44E8B0())

	// 3. nox_client_wndQuestBriefProc_44E630 early-out branches
	*memmap.PtrUint32(0x5D4594, 831248) = 0
	writeU32(uint32(g320WndQuestBriefProc(0, 1, 0, 0)))
	*memmap.PtrUint32(0x5D4594, 831248) = 1
	writeU32(uint32(g320WndQuestBriefProc(0, 18, 0, 0)))
	writeU32(uint32(g320WndQuestBriefProc(0, 17, 0, 0)))
	*memmap.PtrUint32(0x5D4594, 831248) = 0

	// 4. sub_451850 with a3 == nil (initializes sound table, returns 0)
	g320SetAudioFlags(0, 0, 0, 0, 0, 0)
	writeU32(uint32(g320Sub451850(0, nil)))

	// 5. sub_4519C0 early returns (432 == 0, 1045448 != 0)
	g320SetAudioFlags(0, 0, 0, 0, 0, 0)
	g320Sub4519C0()
	g320SetAudioFlags(1, 0, 0, 0, 0, 0)
	*memmap.PtrUint32(0x5D4594, 1045448) = 1
	g320Sub4519C0()
	*memmap.PtrUint32(0x5D4594, 1045448) = 0
	g320SetAudioFlags(0, 0, 0, 0, 0, 0)

	// 6. sub_451CA0 (v1 == 0 and v1 == 3)
	a451CA0, freeA451CA0 := alloc.Make([]uint32{}, 120)
	defer freeA451CA0()
	a451CA0[42] = 0
	writeU32(uint32(g320Sub451CA0(unsafe.Pointer(&a451CA0[0]))))
	writeU32(a451CA0[108])

	// 7. sub_452050 across all 4 branches (new, v2 > prev, v2 == prev && v3 > prev, v2 < prev)
	for i := 0; i < 40; i++ {
		g320InitCommonList((*nox_list_item_t)(memmap.PtrOff(0x5D4594, uintptr(839892+12*i))))
	}
	sndEntry, freeSndEntry := alloc.Make([]uint32{}, 64)
	defer freeSndEntry()
	sndInst, freeSndInst := alloc.Make([]uint32{}, 120)
	defer freeSndInst()
	sndInst[9] = uint32(uintptr(unsafe.Pointer(&sndEntry[0])))
	*memmap.PtrUint32(0x5D4594, 1045444) = 77
	sndEntry[26] = 0 // forces else branch (first time)
	sndEntry[12] = 1
	sndInst[75] = 0
	sndInst[47] = 0x00020000 // v3 = 2 / 0x666 = 0
	g320Sub452050((*soundInstance)(unsafe.Pointer(&sndInst[0])))
	writeU32(sndEntry[26])
	writeU32(sndEntry[27])
	writeU32(sndEntry[31])

	// same frame, v2 == prev (1), v3 > prev (0x10000000 >> 16 = 0x1000, / 0x666 = 2 > 0)
	sndInst[47] = 0x10000000
	g320Sub452050((*soundInstance)(unsafe.Pointer(&sndInst[0])))
	writeU32(sndEntry[27])
	writeU32(sndEntry[31])

	// same frame, v2 > prev (2 > 1)
	sndInst[75] = 1
	sndInst[47] = 0x08000000
	g320Sub452050((*soundInstance)(unsafe.Pointer(&sndInst[0])))
	writeU32(sndEntry[27])
	writeU32(sndEntry[31])

	// same frame, v2 < prev (1 < 2 -> no change)
	sndInst[75] = 0
	sndInst[47] = 0x20000000
	g320Sub452050((*soundInstance)(unsafe.Pointer(&sndInst[0])))
	writeU32(sndEntry[27])
	writeU32(sndEntry[31])

	// 8. nox_xxx_draw_452300 early-out branches
	dummySnd, freeDummySnd := alloc.Make([]uint32{}, 4)
	defer freeDummySnd()
	g320SetAudioFlags(0, 0, 0, 0, 0, 0)
	if g320Draw452300(unsafe.Pointer(&dummySnd[0])) != nil {
		t.Fatalf("expected nil when 432==0")
	}
	g320SetAudioFlags(1, 0, 0, 0, 0, 0)
	if g320Draw452300(unsafe.Pointer(&dummySnd[0])) != nil {
		t.Fatalf("expected nil when 126996==0")
	}
	g320SetAudioFlags(1, 1, 0, 0, 0, 0)
	dummySnd[0] = 0
	if g320Draw452300(unsafe.Pointer(&dummySnd[0])) != nil {
		t.Fatalf("expected nil when *a1==0")
	}

	// 9. nox_thing_read_AVNT_452890: full opcode coverage (cases 0..10, default, and unknown skip)
	sndName := g320GetSndName(1)
	if sndName == "" {
		t.Fatalf("expected non-empty sound name for id 1")
	}
	makeMemfile := func(data []byte) (unsafe.Pointer, func()) {
		buf, freeBuf := alloc.Make([]byte{}, len(data)+16)
		copy(buf, data)
		mf, freeMf := alloc.Make([]uint32{}, 8)
		mf[0] = uint32(uintptr(unsafe.Pointer(&buf[0])))
		mf[1] = uint32(len(data))
		mf[2] = 0
		mf[3] = uint32(len(data))
		return unsafe.Pointer(&mf[0]), func() {
			freeMf()
			freeBuf()
		}
	}
	tmpStr, freeTmpStr := alloc.Make([]byte{}, 256)
	defer freeTmpStr()

	// Build AVNT stream with valid sound name and opcodes 1,2,3,4,5,6,7(empty),8,9(pos & neg),10,0
	avntStream := []byte{byte(len(sndName))}
	avntStream = append(avntStream, []byte(sndName)...)
	avntStream = append(avntStream,
		1, 5, // case 1: v5+12 = 5
		2, 3, // case 2: v5+1 = 3
		3, 10, // case 3: sub_4862E0(v5+16, 163*10)
		4, 7, // case 4: v5+14 = 7
		5, 9, // case 5: v5+15 = 9
		6, 11, 12, // case 6: v5+19 = 11, v5+20 = 12
		7, 0, // case 7: empty string list -> v5+48 = 0
		8, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, // case 8: v5+17, v5+18
		9, 0x04, 0x00, // case 9: v15=4 > 0 -> v5+16 = 60
		9, 0xFE, 0xFF, // case 9: v15=-2 <= 0 -> unchanged
		10, 0x34, 0x12, // case 0xA: v5+2 = 0x1234
		0, // case 0: end -> return 1
	)
	mf1, freeMf1 := makeMemfile(avntStream)
	writeU32(uint32(g320ReadAVNT((*nox_memfile)(mf1), unsafe.Pointer(&tmpStr[0]))))
	freeMf1()

	entry1 := (*[50]uint32)(g320GetSoundEntry(1))
	for _, idx := range []int{0, 1, 2, 12, 14, 15, 16, 17, 18, 19, 20, 48} {
		writeU32(entry1[idx])
	}

	// AVNT default case (invalid opcode 99 -> returns 0)
	avntBad := []byte{byte(len(sndName))}
	avntBad = append(avntBad, []byte(sndName)...)
	avntBad = append(avntBad, 99)
	mf2, freeMf2 := makeMemfile(avntBad)
	writeU32(uint32(g320ReadAVNT((*nox_memfile)(mf2), unsafe.Pointer(&tmpStr[0]))))
	freeMf2()

	// AVNT unknown sound name -> skip branch (returns 1)
	avntUnk := []byte{4, 'N', 'O', 'P', 'E', 0}
	mf3, freeMf3 := makeMemfile(avntUnk)
	writeU32(uint32(g320ReadAVNT((*nox_memfile)(mf3), unsafe.Pointer(&tmpStr[0]))))
	freeMf3()

	// 10. sub_452BD0: valid sound (v20 < 3), valid sound (v20 >= 3 -> 0), unknown sound (skip -> 1)
	bdValid := []byte{byte(len(sndName))}
	bdValid = append(bdValid, []byte(sndName)...)
	bdValid = append(bdValid,
		0x05, 0x00, // v9 (short)
		0x08,       // v30 (uchar)
		0x03, 0x00, // v12 (short > 0)
		0x04, // v14
		0x05, // v16
		0x06, // v18
		0x02, // v20 (< 3)
		0x00, // end of string list
	)
	mf4, freeMf4 := makeMemfile(bdValid)
	writeU32(uint32(g320Sub452BD0((*nox_memfile)(mf4), unsafe.Pointer(&tmpStr[0]))))
	freeMf4()
	for _, idx := range []int{0, 1, 2, 12, 14, 16, 19, 20, 48} {
		writeU32(entry1[idx])
	}

	// sub_452BD0 with v20 == 3 -> returns 0
	bdBad := []byte{byte(len(sndName))}
	bdBad = append(bdBad, []byte(sndName)...)
	bdBad = append(bdBad, 1, 0, 1, 0, 0, 1, 2, 3, 3)
	mf5, freeMf5 := makeMemfile(bdBad)
	writeU32(uint32(g320Sub452BD0((*nox_memfile)(mf5), unsafe.Pointer(&tmpStr[0]))))
	freeMf5()

	// sub_452BD0 unknown sound -> skips 9 bytes + length-prefixed strings until 0
	bdUnk := []byte{4, 'N', 'O', 'P', 'E', 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 'a', 'b', 0}
	mf6, freeMf6 := makeMemfile(bdUnk)
	writeU32(uint32(g320Sub452BD0((*nox_memfile)(mf6), unsafe.Pointer(&tmpStr[0]))))
	freeMf6()

	// 11. nox_xxx_clientPlaySoundSpecial_452D80, sub_452DC0, sub_452E10 early returns
	g320SetAudioFlags(0, 0, 0, 0, 0, 0)
	g320PlaySoundSpecial(0, 100)
	g320PlaySoundSpecial(1, 100)
	g320Sub452DC0(0, 100, 0)
	g320Sub452DC0(1, 100, 0)
	g320Sub452E10(0, 100, 0)
	g320Sub452E10(1, 100, 0)

	got := hex.EncodeToString(h.Sum(nil))
	const want = "79fb2db212a703ac95eb7e0f0647eeadfa4dae13"
	if got != want {
		t.Fatalf("hash mismatch: got %s, want %s", got, want)
	}
}

func TestBriefingWindowOpenTeardownReopen(t *testing.T) {
	_ = newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)

	oldBriefPtr := *ptr831236()
	oldBriefSub := nox_wnd_briefing_831232
	oldBriefFlag := dword_5d4594_831260
	oldBriefFont := dword_5d4594_832484
	oldW, oldH := nox_win_width, nox_win_height
	t.Cleanup(func() {
		*ptr831236() = oldBriefPtr
		nox_wnd_briefing_831232 = oldBriefSub
		dword_5d4594_831260 = oldBriefFlag
		dword_5d4594_832484 = oldBriefFont
		nox_win_width, nox_win_height = oldW, oldH
	})
	_ = cmemmap(0x5D4594, 831284, 8).restored(t)

	*ptr831236() = 0
	nox_wnd_briefing_831232 = 0
	nox_win_width, nox_win_height = 800, 600

	oldLoadImg := Nox_xxx_gLoadImg
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image { return nil }
	t.Cleanup(func() { Nox_xxx_gLoadImg = oldLoadImg })

	oldFromFile := Nox_new_window_from_file
	var openedFiles []string
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		openedFiles = append(openedFiles, name)
		tg.add(nil, 1000, 0)
		w := tg.wins[len(tg.wins)-1]
		tg.add(w, 1010, 0)
		return w
	}
	t.Cleanup(func() { Nox_new_window_from_file = oldFromFile })

	// Null handling before open.
	require.Nil(t, Get_dword_5d4594_831236())
	require.Equal(t, int32(0), sub_4505E0())
	require.Nil(t, Get_dword_5d4594_831236())

	// Open briefing window.
	first := sub_44E560()
	require.NotNil(t, first)
	require.Equal(t, []string{"Briefing.wnd"}, openedFiles)
	w1 := Get_dword_5d4594_831236()
	require.NotNil(t, w1)
	require.Equal(t, unsafe.Pointer(first), w1.C())
	require.NotZero(t, nox_wnd_briefing_831232)

	// Teardown clears both window slots and getter returns nil.
	sub_4505E0()
	require.Nil(t, Get_dword_5d4594_831236())
	require.Zero(t, *ptr831236())
	require.Zero(t, nox_wnd_briefing_831232)

	// Repeated teardown on nil is safe.
	require.Equal(t, int32(0), sub_4505E0())

	// Reopen creates a fresh briefing window.
	second := sub_44E560()
	require.NotNil(t, second)
	require.Equal(t, []string{"Briefing.wnd", "Briefing.wnd"}, openedFiles)
	w2 := Get_dword_5d4594_831236()
	require.NotNil(t, w2)
	require.Equal(t, unsafe.Pointer(second), w2.C())

	sub_4505E0()
	require.Nil(t, Get_dword_5d4594_831236())
}
