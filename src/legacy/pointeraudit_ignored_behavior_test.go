package legacy

import (
	"encoding/binary"
	"image"
	"net/netip"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/stretchr/testify/require"
)

func TestLegacyMemfilePointerBehavior(t *testing.T) {
	// Directly tests src/legacy/memfile.go (including //pointeraudit:ignore memfileAdvance at L31).
	raw := []byte{
		0xFE,                   // i8 = -2
		0xAB,                   // u8 = 0xAB
		0xFE, 0xFF,             // i16 = -2
		0x34, 0x12,             // u16 = 0x1234
		0xFD, 0xFF, 0xFF, 0xFF, // i32 = -3
		0x78, 0x56, 0x34, 0x12, // u32 = 0x12345678
		0xAA, 0xBB,             // skipped
		0x11, 0x22, 0x33, 0x44, // read via nox_memfile_read
	}
	buf, freeBuf := alloc.Make([]byte{}, len(raw))
	defer freeBuf()
	copy(buf, raw)

	mf := binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(buf))
	cf := (*nox_memfile)(unsafe.Pointer(mf))

	require.Equal(t, int8(-2), int8(nox_memfile_read_i8(cf)))
	require.Equal(t, uint8(0xAB), uint8(nox_memfile_read_u8(cf)))
	require.Equal(t, int16(-2), int16(nox_memfile_read_i16(cf)))
	require.Equal(t, uint16(0x1234), uint16(nox_memfile_read_u16(cf)))
	require.Equal(t, int32(-3), int32(nox_memfile_read_i32(cf)))
	require.Equal(t, uint32(0x12345678), uint32(nox_memfile_read_u32(cf)))
	nox_memfile_skip(cf, 2)

	dst, freeDst := alloc.Make([]byte{}, 8)
	defer freeDst()
	// Request 3 items of size 2 when only 4 bytes remain -> reads 2 items.
	got := nox_memfile_read(unsafe.Pointer(&dst[0]), 2, 3, cf)
	require.Equal(t, uint32(2), uint32(got))
	require.Equal(t, []byte{0x11, 0x22, 0x33, 0x44}, dst[:4])

	// Zeroed memfile (data == nil) returns 0 safely.
	var empty nox_memfile
	require.Equal(t, int8(0), int8(nox_memfile_read_i8(&empty)))
	require.Equal(t, uint8(0), uint8(nox_memfile_read_u8(&empty)))
	require.Equal(t, int16(0), int16(nox_memfile_read_i16(&empty)))
	require.Equal(t, uint16(0), uint16(nox_memfile_read_u16(&empty)))
	require.Equal(t, int32(0), int32(nox_memfile_read_i32(&empty)))
	require.Equal(t, uint32(0), uint32(nox_memfile_read_u32(&empty)))
	nox_memfile_skip(&empty, 4)
}

func TestAudioChannelSlotAndInt2IPPointerBehavior(t *testing.T) {
	// 1. globals226.go:67 audioChannelSlot (in-bounds & out-of-bounds signed index //pointeraudit:ignore).
	// Allocate a buffer large enough to hold a driver plus extra trailing slots safely.
	mem, freeMem := alloc.Calloc(1, 512)
	defer freeMem()
	drv := (*_Ctype_nox_audio_driver_t)(mem)
	base := uintptr(unsafe.Pointer(&drv.channels[0]))
	stride := unsafe.Sizeof(drv.channels[0])

	// In-bounds slot 0.
	s0 := audioChannelSlot(drv, 0)
	require.Equal(t, base, uintptr(unsafe.Pointer(s0)))

	// Out-of-bounds positive slot (exercises unsafe.Add branch at globals226.go:67).
	oobIdx := len(drv.channels) + 2
	sOOB := audioChannelSlot(drv, oobIdx)
	require.Equal(t, base+uintptr(oobIdx)*stride, uintptr(unsafe.Pointer(sOOB)))

	// 2. network.go:62 int2ip & ip2int round-trip.
	wantIP := netip.MustParseAddr("192.168.10.42")
	packed := ip2int(wantIP)
	require.Equal(t, wantIP, int2ip(packed))
	require.Equal(t, uint32(0), ip2int(netip.Addr{}))
}

func TestGlobals314ClipAndTileStartPointerBehavior(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	var drawCalls []any
	bag := &noxrender.RenderSprites{}
	r201 := &testRender201{calls: &drawCalls, data: new(noxrender.RenderData), bag: bag}
	cl := &client.Client{GUI: tg.g, Server: s}
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         strman.New(),
		calls:      &drawCalls,
	}
	oldGetClient := GetClient
	GetClient = func() Client { return rc }
	defer func() { GetClient = oldGetClient }()

	// Build a minimal 17-byte header + 1-byte run raw sprite: width=10, height=10, offX=0, offY=0.
	pix := make([]byte, 24)
	binary.LittleEndian.PutUint32(pix[0:4], 10)  // width
	binary.LittleEndian.PutUint32(pix[4:8], 10)  // height
	binary.LittleEndian.PutUint32(pix[8:12], 0)  // offX
	binary.LittleEndian.PutUint32(pix[12:16], 0) // offY
	rawImg := noxrender.NewRawImage(3, pix)

	// Register a synthetic handle in bag.byHandle so asImage(h) resolves to rawImg.
	fakeHandle, freeFake := alloc.Calloc(1, 8)
	defer freeFake()
	h := noxrender.ImageHandle(fakeHandle)
	bagVal := reflect.ValueOf(bag).Elem().FieldByName("byHandle")
	byHandlePtr := (*map[noxrender.ImageHandle]*noxrender.Image)(unsafe.Pointer(bagVal.UnsafeAddr()))
	*byHandlePtr = map[noxrender.ImageHandle]*noxrender.Image{h: rawImg}

	// 1. globals314.go:739,743,754,768,787 (all 5 //pointeraudit:ignore clip returns in nox_xxx_edgeDraw_480EF0).
	ol, ot, or, ob := ctest314_setClip(100, 100, 200, 200)
	defer ctest314_setClip(ol, ot, or, ob)

	cFirst, freeFirst := alloc.Calloc(3, 4)
	defer freeFirst()
	cLast, freeLast := alloc.Calloc(3, 4)
	defer freeLast()

	// L739: resX > clipR (250 > 200) -> returns resX (250).
	require.Equal(t, uintptr(250), ctest_480EF0_full(fakeHandle, 250, 120, cFirst, cLast, 200, 100, 200))
	// L743: resX < clipL && resX+w < clipL (50+10 < 100) -> returns resX (50).
	require.Equal(t, uintptr(50), ctest_480EF0_full(fakeHandle, 50, 120, cFirst, cLast, 200, 100, 200))
	// L754: v17 < clipT && v13+v17 < clipT (50+10 < 100) -> returns resX (120).
	require.Equal(t, uintptr(120), ctest_480EF0_full(fakeHandle, 120, 50, cFirst, cLast, 200, 100, 200))
	// L768: v40 <= 0 (resX == clipR == 200, width clipped to 0) -> returns resX (200).
	require.Equal(t, uintptr(200), ctest_480EF0_full(fakeHandle, 200, 120, cFirst, cLast, 200, 100, 200))
	// L787: a8 < resX+v40+v10 making v40 <= 0 (a8 = 110, resX = 120) -> returns resX (120).
	require.Equal(t, uintptr(120), ctest_480EF0_full(fakeHandle, 120, 120, cFirst, cLast, 200, 100, 110))

	// 2. globals314.go:127,136 (both //pointeraudit:ignore returns in sub_476AE0).
	tileBuf, freeTile := alloc.Calloc(1, 256)
	defer freeTile()
	restoreTile := ctest314_setTileView(100, 100, 50, 50, 0, 0, 16, 10, tileBuf, unsafe.Add(tileBuf, 256))
	defer restoreTile()

	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	// DrawData as nox_thing_static_random_draw_t: {size: 12, images: &fakeHandle, count: 1}.
	imgPtrArr, freeImgArr := alloc.Calloc(1, 4)
	defer freeImgArr()
	stU32(imgPtrArr, 0, uint32(uintptr(fakeHandle)))
	dd, freeDD := alloc.Calloc(3, 4)
	defer freeDD()
	stU32(dd, 0, 12) // size = 12
	stU32(dd, 4, uint32(uintptr(imgPtrArr)))
	stU8(dd, 8, 1) // count = 1
	dr.DrawData = dd
	// Out-of-bounds coords (x=20 < 100) -> L127 clears Field_86 and returns resY (110).
	dr.PosVec = image.Pt(20, 110)
	dr.Field_86 = 9
	require.Equal(t, uintptr(110), ctest_sub_476AE0(nil, unsafe.Pointer(dr)))
	require.Equal(t, uint32(0), dr.Field_86)

	// In-bounds coords (x=110, y=110) with Field_86 = 9 (wpCnt - Field_86 = 10 - 9 <= 1) -> L136 updates Field_86=10, returns 110.
	dr.PosVec = image.Pt(110, 110)
	dr.Field_86 = 9
	require.Equal(t, uintptr(110), ctest_sub_476AE0(nil, unsafe.Pointer(dr)))
	require.Equal(t, uint32(10), dr.Field_86)

	// 3. globals314.go:839 tileStart: computes row*pitch + (col << shift).
	pt, freePt := alloc.Calloc(2, 4)
	defer freePt()
	stU32(pt, 0, 105) // x=105 -> col = 105 + 0 - 100 = 5
	stU32(pt, 4, 103) // y=103 -> row = 103 + 0 - 100 = 3
	require.Equal(t, 3*64+(5<<1), ctest_tileStart_314(pt, 1, 64))

	// 4. globals314.go:807 nox_xxx_edgeDraw_480EF0 row drawing via nox_pixbuffer_rows_3798784 slice.
	edgePix := make([]byte, 17+2*(2+4))
	binary.LittleEndian.PutUint32(edgePix[0:4], 2)  // width
	binary.LittleEndian.PutUint32(edgePix[4:8], 2)  // height
	binary.LittleEndian.PutUint32(edgePix[8:12], 0) // offX
	binary.LittleEndian.PutUint32(edgePix[12:16], 0)
	// Two literal pixel runs (op=2, count=2, 2 uint16 pixels each).
	copy(edgePix[17:], []byte{
		2, 2, 0x11, 0x22, 0x33, 0x44,
		2, 2, 0x55, 0x66, 0x77, 0x88,
	})
	*byHandlePtr = map[noxrender.ImageHandle]*noxrender.Image{h: noxrender.NewRawImage(3, edgePix)}

	oldSub473970, oldPitch, oldSub480860 := Sub_473970, Nox_getBackbufferPitch, Sub_480860
	defer func() {
		Sub_473970, Nox_getBackbufferPitch, Sub_480860 = oldSub473970, oldPitch, oldSub480860
	}()
	Sub_473970 = func(pt image.Point) image.Point { return pt }
	Nox_getBackbufferPitch = func() int { return 16 } // 8 uint16 pixels per row
	Sub_480860 = func(dst, src []uint16, n int, start, step []uint32) { copy(dst[:n], src[:n]) }

	oldHiRes := nox_client_highResFrontWalls_80820
	nox_client_highResFrontWalls_80820 = 1
	defer func() { nox_client_highResFrontWalls_80820 = oldHiRes }()

	oldRows := nox_pixbuffer_rows_3798784
	defer func() { nox_pixbuffer_rows_3798784 = oldRows }()

	ctest314_setClip(0, 0, 8, 4)
	// Nil row table returns safely without crashing.
	Set_nox_pixbuffer_rows_3798784(nil)
	require.Equal(t, uintptr(0), ctest_480EF0_full(fakeHandle, 2, 1, cFirst, cLast, 4, 0, 8))

	// Valid row table writes both rows at (x=2..4, y=1..2).
	fb, freeFB := alloc.Make([]uint16{}, 4*8)
	defer freeFB()
	rowPtrs, freeRowPtrs := alloc.Make([]unsafe.Pointer{}, 4)
	defer freeRowPtrs()
	for y := 0; y < 4; y++ {
		rowPtrs[y] = unsafe.Pointer(&fb[y*8])
	}
	Set_nox_pixbuffer_rows_3798784(unsafe.Pointer(&rowPtrs[0]))
	require.Equal(t, uintptr(0), ctest_480EF0_full(fakeHandle, 2, 1, cFirst, cLast, 4, 0, 8))
	require.Equal(t, []uint16{0x2211, 0x4433}, fb[1*8+2:1*8+4])
	require.Equal(t, []uint16{0x6655, 0x8877}, fb[2*8+2:2*8+4])
}
