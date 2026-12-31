package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/alloc/handles"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func buildSyntheticPartfxImageData() []byte {
	// Format parsed by nox_xxx_partfxSwitch_4AF690:
	// [0]=w, [1]=h, [2]=offX, [3]=offY, [4]=pad, then row ops.
	// Row 0 (w=6): op=1(n=1), op=0(default,n=0), op=2(n=1, 2 bytes), op=5(n=1, 2 bytes), op=6(n=1, 2 bytes), op=4(n=2, 2 bytes).
	// Total advance: 1 + 0 + 1 + 1 + 1 + 2 = 6 == w.
	return []byte{
		6, 1, 2, 3, 0, // header (5 bytes)
		1, 1, // op=1, n=1
		0, 0, // default op=0 -> n=0
		2, 1, 0xAA, 0xBB, // op=2, n=1 (2 bytes)
		5, 1, 0xCC, 0xDD, // op=5, n=1 (2 bytes)
		6, 1, 0xEE, 0xFF, // op=6, n=1 (2 bytes)
		4, 2, 0x11, 0x22, // op=4, n=2 (2 bytes)
	}
}

func buildValidImageType3() *noxrender.Image {
	// Minimal type-3 image (header 17 bytes: w=2, h=1, ox=0, oy=0, type=3, then op=2 n=2 pixels).
	buf := make([]byte, 17+2+4)
	binary.LittleEndian.PutUint32(buf[0:], 2)
	binary.LittleEndian.PutUint32(buf[4:], 1)
	binary.LittleEndian.PutUint32(buf[8:], 0)
	binary.LittleEndian.PutUint32(buf[12:], 0)
	buf[16] = 3
	buf[17] = 2 // op=2 (16-bit pixels)
	buf[18] = 2 // n=2
	binary.LittleEndian.PutUint16(buf[19:], 0x7FFF)
	binary.LittleEndian.PutUint16(buf[21:], 0x7FFF)
	return noxrender.NewRawImage(3, buf)
}

func TestDifferentialParticleFXCore(t *testing.T) {
	_, c := setupDiffServerClient(t)
	pix := setupDiffRenderBuf(t, c, 128, 128)
	origPartOff := partViewportOff
	partViewportOff = image.Pt(0, 0)
	t.Cleanup(func() { partViewportOff = origPartOff })

	var pfx partFXes
	pfx.Init(c.r)
	t.Cleanup(pfx.Free)

	// 1. asParticlefx: nil, valid, invalid panic.
	if pfx.asParticlefx(nil) != nil {
		t.Fatalf("asParticlefx(nil) != nil")
	}
	var nilP *particleFx
	if nilP.C() != nil {
		t.Fatalf("nil.C() != nil")
	}
	nilP.free() // safe no-op

	p := pfx.nox_xxx_particleFxNew_4AF990(image.Pt(20, 20), 0, 5, color.White)
	h := p.C()
	if h == nil || p.C() != h {
		t.Fatalf("particleFx.C() unstable handle")
	}
	if pfx.asParticlefx(h) != p {
		t.Fatalf("asParticlefx(h) != p")
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic on invalid particlefx handle")
			}
		}()
		pfx.asParticlefx(handles.NewPtr())
	}()

	// Free & re-allocate from pool to cover p.chnd != nil branch in newParticlefx().
	p.free()
	pReused := pfx.newParticlefx()
	if pReused == nil {
		t.Fatalf("newParticlefx() returned nil")
	}
	pReused.free()

	// 2. muldiv & cfshl & randU16 & randI32 & randPoint & sub_4AEDA0.
	if got := muldiv(0x20000, 0x8000, 0x10000); got != 0x10000 {
		t.Fatalf("muldiv = %d, want %d", got, 0x10000)
	}
	u1 := pfx.randU16()
	u2 := pfx.randU16()
	if u1 == u2 {
		t.Fatalf("randU16 did not advance: %#x", u1)
	}
	for i := 0; i < 8; i++ {
		v := pfx.randI32(10, 20)
		if v < 10 || v > 20 {
			t.Fatalf("randI32(10,20) out of range: %d", v)
		}
	}
	saveMemmapBytes(t, 0x5D4594, 1309840, 4*260)
	saveMemmapBytes(t, 0x5D4594, 1310096, 4*260)
	*memmap.PtrInt32(0x5D4594, 1310096+0) = 0x10000
	*memmap.PtrInt32(0x5D4594, 1309840+0) = 0x20000
	*memmap.PtrInt32(0x5D4594, 1310096+4*256) = -0x10000
	*memmap.PtrInt32(0x5D4594, 1309840+4*256) = -0x20000
	if pt := sub_4AEDA0(-5, 10); pt != image.Pt(10, 20) {
		t.Fatalf("sub_4AEDA0(-5) = %v, want (10,20)", pt)
	}
	if pt := sub_4AEDA0(300, 10); pt != image.Pt(-10, -20) {
		t.Fatalf("sub_4AEDA0(300) = %v, want (-10,-20)", pt)
	}
	_ = pfx.randPoint(0, 256, 100, image.Pt(5, 5))

	// 3. partfxDraw: image, rendPart, drawable12+drawableVp, pointSize 1, 2, 3, >=4.
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	drDrawn := 0
	dr.DrawFuncPtr = client.NewDrawFunc("partfx_test_dr", func(vp *noxrender.Viewport, d *client.Drawable) int {
		drDrawn++
		return 1
	})
	dr.PosVec = image.Pt(1, 1)
	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 128, 128)
	vp.Size = image.Pt(128, 128)
	vp.World = image.Rect(0, 0, 128, 128)

	rawImg := buildValidImageType3()
	c.r.Data().SetColorInt54(noxrender.RGB{R: 255, G: 128, B: 64})
	c.r.Data().SetField262(3)
	rp := c.r.NewParticle(0, 0xFF)

	for _, sz := range []int{1, 2, 3, 6} {
		dp := pfx.nox_xxx_particleFxNew_4AF990(image.Pt(30+sz*10, 30), 2, 5, color.White)
		dp.image = rawImg
		dp.rendPart = rp
		dp.drawable12 = dr
		dp.drawableVp = vp
		dp.pointSize = sz
		partfxDraw(dp)
		dp.free()
	}
	if drDrawn != 4 {
		t.Fatalf("expected drawable12 drawFunc called 4 times, got %d", drDrawn)
	}
	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected partfxDraw to draw pixels")
	}

	// 4. partfxUpdateDef: ticksLeft < 0, flags&4 drawable8 delta, remains44 > 0,
	// z16 < 0 with bounce (flags&2 + muldiv) and clamp (flags&2 == 0), x/y/z muldiv, ticksLeft < 0 after dec.
	up := pfx.nox_xxx_particleFxNew_4AF990(image.Pt(10, 10), 0, -1, color.White)
	if partfxUpdateDef(up) {
		t.Fatalf("expected false when ticksLeft < 0")
	}

	up.ticksLeft = 5
	up.remains44 = 1
	dr.PosVec = image.Pt(15, 16)
	dr.Field_8 = 10
	dr.Field_9 = 10
	up.setDrawable8(dr)
	if !partfxUpdateDef(up) || up.remains44 != 0 {
		t.Fatalf("expected remains44 decrement and true")
	}
	up.setDrawable8(nil)
	if up.flags&4 != 0 {
		t.Fatalf("setDrawable8(nil) should clear flag 4")
	}

	// Bounce (z16 < 0, flags&2 != 0, muldiv != 0) + x/y/z rel16md != 0.
	up.z16 = 0
	up.xrel16 = 0x10000
	up.yrel16 = 0x10000
	up.zrel16 = -0x10000
	up.setMulDiv(0x8000, true)
	up.xrel16md = 0x8000
	up.yrel16md = 0x8000
	up.zrel16md = 0x8000
	up.ticksLeft = 2
	if !partfxUpdateDef(up) {
		t.Fatalf("expected bounce update true")
	}

	// Clamp (z16 < 0, flags&2 == 0) + ticksLeft reaches -1 -> returns false.
	up.z16 = 0
	up.zrel16 = -0x10000
	up.setMulDiv(0, false)
	up.xrel16md = 0
	up.yrel16md = 0
	up.zrel16md = 0
	up.ticksLeft = 0
	if partfxUpdateDef(up) {
		t.Fatalf("expected false when ticksLeft decrements below 0")
	}
	up.updateRelPos(image.Pt(50, 60))
	up.free()

	// 5. registerParticleFx: fill all 32 slots + overflow returns 0 + Draw() runs active & expires.
	pfx.Free()
	pfx.Init(c.r)
	var registered []*particleFx
	for i := 0; i < 32; i++ {
		pp := pfx.nox_xxx_particleFxNew_4AF990(image.Pt(10, 10), 0, 2, color.White)
		if pfx.registerParticleFx(func(t *particlefxType) bool { return t.field3 < 2 }, pp, 1, 2) != 1 {
			t.Fatalf("registerParticleFx(%d) failed", i)
		}
		registered = append(registered, pp)
	}
	extra := pfx.nox_xxx_particleFxNew_4AF990(image.Pt(10, 10), 0, 2, color.White)
	if pfx.registerParticleFx(func(t *particlefxType) bool { return true }, extra, 1, 2) != 0 {
		t.Fatalf("expected registerParticleFx to return 0 when full")
	}
	extra.free()
	// Also put one particle into byHandle so Draw() iterates byHandle and frees expired ones.
	dp := pfx.nox_xxx_particleFxNew_4AF990(image.Pt(20, 20), 0, 0, color.White)
	dp.pointSize = 1
	_ = dp.C()
	pfx.Draw() // field3 becomes 1 (<=2, fnc true); dp draws and expires
	pfx.Draw() // field3 becomes 2 (fnc returns false -> expires & frees field5)
	_ = registered

	// 6. nox_xxx_partfxSwitch_4AF690: short pixdata (<5), h==0, and all opcodes (1, default, 2, 5, 6, 4).
	shortFx := &packetParticleFx{img: noxrender.NewRawImage(3, []byte{1, 2, 3}), cnt: 2}
	shortFx.nox_xxx_partfxSwitch_4AF690(func(pt image.Point) {
		t.Fatalf("unexpected callback for short pixdata")
	})
	zeroHFx := &packetParticleFx{img: noxrender.NewRawImage(3, []byte{4, 0, 0, 0, 0}), cnt: 2}
	zeroHFx.nox_xxx_partfxSwitch_4AF690(func(pt image.Point) {
		t.Fatalf("unexpected callback for h==0")
	})
	fullFx := &packetParticleFx{
		img: noxrender.NewRawImage(3, buildSyntheticPartfxImageData()),
		pos: image.Pt(10, 10),
		cnt: 3,
	}
	pts := 0
	fullFx.nox_xxx_partfxSwitch_4AF690(func(pt image.Point) {
		pts++
	})
	if pts == 0 {
		t.Fatalf("expected synthetic partfxSwitch to emit points")
	}
}

func TestDifferentialParticleFXTypes(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 128, 128)
	origPartOff := partViewportOff
	partViewportOff = image.Pt(0, 0)
	t.Cleanup(func() { partViewportOff = origPartOff })

	// Load real video.bag so Bag.AsImage(ImageHandle) resolves real images for T0, T2, T3, T4.
	dataDir := diffDataPath(t)
	datapath.SetData(dataDir)
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dataDir); err != nil {
		t.Fatalf("Chdir(%s): %v", dataDir, err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag: %v", err)
	}
	t.Cleanup(c.r.Bag.Free)

	// Find a non-empty image from video.bag whose Pixdata() parses safely with partfxSwitch.
	// Note: video.bag type-3/4/5/6 sprites use 17-byte header (4xuint32 + type), whereas partfxSwitch
	// expects the legacy 5-byte header (w,h,ox,oy,pad). Let's find a small bag image for T2 (which uses Meta()),
	// and we can also test T0/T3/T4 with a bag image AND synthetic pixdata if needed.
	var bagImg *noxrender.Image
	for idx := 0; idx < 5000; idx++ {
		im := c.r.Bag.ImageByIndex(idx)
		if im == nil {
			continue
		}
		typ := im.Type() & 0x3F
		if typ == 7 {
			continue
		}
		if _, sz, ok := im.Meta(); ok && sz.X > 4 && sz.Y > 4 {
			bagImg = im
			break
		}
	}
	if bagImg == nil {
		t.Fatalf("failed to find suitable image in video.bag")
	}
	imgH := bagImg.C()

	// Initialize drawable allocator and register "Particle" thing so loadParticle() hits dr != nil.
	c.Objs.Init(64)
	t.Cleanup(c.Objs.Free)
	c.Things.Nox_things_free_44C580_B()
	t.Cleanup(func() { c.Things.Nox_things_free_44C580_B() })
	{
		var tb bytes.Buffer
		appendStr8 := func(str string) {
			tb.WriteByte(byte(len(str)))
			tb.WriteString(str)
		}
		appendStr8(particlefxObjName)
		appendStr8("")
		appendStr8("")
		raw := tb.Bytes()
		if err := c.Things.ReadType(binfile.NewMemFile(unsafe.Pointer(&raw[0]), len(raw)), make([]byte, 256)); err != nil {
			t.Fatalf("c.Things.ReadType Particle: %v", err)
		}
	}

	var pfx partFXes
	pfx.Init(c.r)
	t.Cleanup(pfx.Free)

	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.PosVec = image.Pt(50, 50)
	dr.Field_8 = 48
	dr.Field_9 = 49
	dr.Field_2 = unsafe.Pointer(imgH)

	// 1. Nil image early-return paths for T0, T2, T3, T4.
	drNil, freeDrNil := alloc.New(client.Drawable{})
	defer freeDrNil()
	drNil.Field_2 = nil
	for _, code := range []byte{0, 2, 3, 4} {
		pfx.onParticleFx(code, drNil, 4, false, 10)
	}

	// Find a tiny bag image whose raw bytes also terminate cleanly in partfxSwitch, or test T0/T3/T4
	// by overriding a bag image's pixdata? Wait: bagImg.Pixdata() returns a mutable []byte slice in C-allocated memory!
	// Let's save & restore bagImg.Pixdata() so T0, T3, T4 execute cleanly through Bag.AsImage!
	origPix := append([]byte(nil), bagImg.Pixdata()...)
	t.Cleanup(func() {
		copy(bagImg.Pixdata(), origPix)
	})
	synth := buildSyntheticPartfxImageData()
	if len(bagImg.Pixdata()) < len(synth) {
		t.Fatalf("bagImg pixdata too small (%d < %d)", len(bagImg.Pixdata()), len(synth))
	}

	// 2. T2 uses Meta() (reads original bagImg header), so run T2 first before temporarily patching pixdata!
	{
		var created []*particleFx
		pfx.pool.New = func() *particleFx {
			p := new(particleFx)
			created = append(created, p)
			return p
		}
		pfx.onParticleFx(2, dr, 3, false, 10)
		pfx.pool.New = nil
		if len(created) < 3 {
			t.Fatalf("newPartfxT2 expected 3 particles, got %d", len(created))
		}
		p2 := created[0]
		p2.remains44 = 1
		if !p2.updateFunc(p2) {
			t.Fatalf("T2 remains44 should return true")
		}
		p2.field_68 = 5
		p2.ticksLeft = 2
		if !p2.updateFunc(p2) {
			t.Fatalf("T2 pos field_68 should return true")
		}
		p2.field_68 = -5
		p2.ticksLeft = 1
		if !p2.updateFunc(p2) {
			t.Fatalf("T2 neg field_68 should return true")
		}
		if p2.updateFunc(p2) {
			t.Fatalf("T2 ticksLeft==0 should return false")
		}
		if p2.updateFunc(p2) {
			t.Fatalf("T2 ticksLeft<0 should return false")
		}
	}

	// Now patch bagImg.Pixdata() with valid 5-byte-header synthetic data for T0, T3, T4!
	copy(bagImg.Pixdata(), synth)

	// T0
	pfx.onParticleFx(0, dr, 3, false, 10)
	// T3 (flag=false and flag=true)
	pfx.onParticleFx(3, dr, 3, false, 10)
	pfx.onParticleFx(3, dr, 3, true, 10)
	// T4
	pfx.onParticleFx(4, dr, 3, false, 10)

	// T1: run its custom updateFunc through all branches (remains44, field_68 >= 0 & < 0, ticksLeft < 0).
	pfx.onParticleFx(1, dr, 4, false, 10)
	{
		fx1 := &packetParticleFx{dr: dr, cnt: 1, max: 10}
		var created []*particleFx
		pfx.pool.New = func() *particleFx {
			p := new(particleFx)
			created = append(created, p)
			return p
		}
		pfx.Free()
		pfx.Init(c.r)
		pfx.newPartfxT1(fx1)
		pfx.pool.New = nil
		if len(created) == 0 || created[0].updateFunc == nil {
			t.Fatalf("newPartfxT1 did not create particle")
		}
		p1 := created[0]
		p1.remains44 = 1
		if !p1.updateFunc(p1) {
			t.Fatalf("T1 remains44 should return true")
		}
		p1.field_68 = 10
		p1.ticksLeft = 2
		if !p1.updateFunc(p1) {
			t.Fatalf("T1 pos field_68 should return true")
		}
		p1.field_68 = -10
		p1.ticksLeft = 1
		if !p1.updateFunc(p1) {
			t.Fatalf("T1 neg field_68 should return true")
		}
		if p1.updateFunc(p1) {
			t.Fatalf("T1 ticksLeft==0 should return false")
		}
		if p1.updateFunc(p1) {
			t.Fatalf("T1 ticksLeft<0 should return false")
		}
	}

	// T5 & T6
	pfx.onParticleFx(5, dr, 2, false, 2)
	pfx.onParticleFx(6, dr, 2, false, 2)
	{
		var created []*particleFx
		pfx.pool.New = func() *particleFx {
			p := new(particleFx)
			created = append(created, p)
			return p
		}
		pfx.Draw()
		pfx.pool.New = nil
		for _, cp := range created {
			if cp.drawFunc != nil {
				cp.drawFunc(cp)
			}
		}
	}

	// 3. Test OOM / nil-allocation paths (pool.New returning nil) across ALL allocation call sites!
	pfx.Free()
	pfx.Init(c.r)
	pfx.pool.New = func() *particleFx { return nil }
	if pfx.nox_xxx_particleFxNew_4AF990(image.Pt(0, 0), 0, 5, color.White) != nil {
		t.Fatalf("expected nil on nil pool")
	}
	t5 := &particlefxType{field5: &particleFx{drawable8: dr}}
	if pfx.sub_4AF4C0(t5) {
		t.Fatalf("expected sub_4AF4C0 false on nil pool")
	}
	if pfx.nox_xxx_partFx_4AF600(t5) {
		t.Fatalf("expected nox_xxx_partFx_4AF600 false on nil pool")
	}
	// Restore original header briefly for T2 OOM, then synthetic for T0/T3/T4 OOM
	copy(bagImg.Pixdata(), origPix)
	pfx.onParticleFx(2, dr, 1, false, 5)
	copy(bagImg.Pixdata(), synth)
	pfx.onParticleFx(0, dr, 3, false, 5)
	pfx.onParticleFx(1, dr, 1, false, 5)
	pfx.onParticleFx(3, dr, 3, false, 5)
	pfx.onParticleFx(4, dr, 3, false, 5)
	pfx.onParticleFx(5, dr, 1, false, 5)
	pfx.onParticleFx(6, dr, 1, false, 5)
	pfx.pool.New = nil
}
