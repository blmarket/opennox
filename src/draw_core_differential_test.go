package opennox

import (
	"image"
	"image/color"
	"os"
	"strings"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialDrawCoreHelpers(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 200, 160)

	origPartOff := partViewportOff
	origTextured := nox_client_texturedFloors_154956
	origLockHiRes := nox_client_lockHighResFloors_1193152
	origShowTT := nox_client_showTooltips_80840
	origFrontWalls := nox_client_drawFrontWalls_80812
	origRenderGUI := nox_client_renderGUI_80828
	origRenderGUI2 := nox_xxx_xxxRenderGUI_587000_80832
	origConTrans := guiCon.translucent
	origProfiled := legacyProfiled
	origCutSize := nox_video_cutSize
	origVideoInitDone := videoInitDone
	origWinWGame := nox_win_width_game
	origWinHGame := nox_win_height_game
	origFlag3798728 := c.flag3798728
	origCurFlag := dword_5d4594_1193672
	saveMemmapBytes(t, 0x5D4594, 811364, 8)
	saveMemmapBytes(t, 0x5D4594, 809596, 4)
	saveMemmapBytes(t, 0x5D4594, 815764, 4)
	saveMemmapBytes(t, 0x5D4594, 2598120, 72)
	saveMemmapBytes(t, 0x587000, 80808, 16)
	saveMemmapBytes(t, 0x973CE0, 0, 600)
	saveMemmapBytes(t, 0x973F18, 0, 140)
	saveMemmapBytes(t, 0x973F18, 5232, 4)
	t.Cleanup(func() {
		partViewportOff = origPartOff
		nox_client_texturedFloors_154956 = origTextured
		nox_client_lockHighResFloors_1193152 = origLockHiRes
		nox_client_showTooltips_80840 = origShowTT
		nox_client_drawFrontWalls_80812 = origFrontWalls
		nox_client_renderGUI_80828 = origRenderGUI
		nox_xxx_xxxRenderGUI_587000_80832 = origRenderGUI2
		guiCon.translucent = origConTrans
		legacyProfiled = origProfiled
		nox_video_cutSize = origCutSize
		videoInitDone = origVideoInitDone
		nox_win_width_game = origWinWGame
		nox_win_height_game = origWinHGame
		c.flag3798728 = origFlag3798728
		dword_5d4594_1193672 = origCurFlag
		legacy.Set_dword_5d4594_3799452(0)
	})

	// 1. Viewport offset & camera helpers.
	partViewportOff = image.Pt(100, 200)
	if got := sub_473970(image.Pt(5, 7)); got != image.Pt(105, 207) {
		t.Fatalf("sub_473970 = %v", got)
	}
	if got := partOffsetPos(image.Pt(110, 220)); got != image.Pt(10, 20) {
		t.Fatalf("partOffsetPos = %v", got)
	}
	if got := sub_4739D0(250); got != 50 {
		t.Fatalf("sub_4739D0 = %d", got)
	}
	nox_client_texturedFloors_154956 = true
	if !get_nox_client_texturedFloors_154956() {
		t.Fatalf("get_nox_client_texturedFloors_154956 = false")
	}

	vp := c.Viewport()
	vp.Screen = image.Rect(10, 10, 190, 150)
	vp.Size = image.Pt(180, 140)
	vp.Jiggle12 = 3
	vp.World.Max = image.Pt(50, 60)
	sub_437260()
	sub_437180()
	nox_xxx_cliUpdateCameraPos_435600(300, 400)
	if vp.World.Min != image.Pt(210, 333) || vp.World.Max != image.Pt(300, 403) {
		t.Fatalf("cliUpdateCameraPos world=%v", vp.World)
	}

	// 2. detectBestVideoSettings / applyBestVideoSettings across all 5 cfg profiles + flags.
	noxflags.UnsetEngine(noxflags.EngineWindowed)
	noxflags.SetGame(noxflags.GameFlag29)
	detectBestVideoSettings()
	if !nox_client_lockHighResFloors_1193152 || !guiCon.translucent || nox_video_cutSize != 100 {
		t.Fatalf("detectBestVideoSettings(450) mismatch")
	}
	noxflags.SetEngine(noxflags.EngineWindowed)
	noxflags.UnsetGame(noxflags.GameFlag29)
	for _, cfg := range []int{0, 200, 266, 300} {
		applyBestVideoSettings(cfg)
	}
	if nox_client_lockHighResFloors_1193152 {
		t.Fatalf("cfg=300 should unset lockHighResFloors")
	}

	// 3. Color tables, materials, sub_4338D0 (videoInitDone false & true), sub_4347F0 (<=256 & >256).
	nox_draw_freeColorTables_433C20()
	if memmap.Uint32(0x973F18, 5232) != 0 {
		t.Fatalf("freeColorTables did not clear flag")
	}
	videoInitDone = false
	if sub_4338D0() != 1 {
		t.Fatalf("sub_4338D0(false) != 1")
	}
	videoInitDone = true
	if sub_4338D0() != 1 {
		t.Fatalf("sub_4338D0(true) != 1")
	}
	sub_4347F0(nil, 300) // a2 > 256 path

	// 4. SetColorMultAndIntensity / sub433E40 / clip rects / Sub_49F7C0_def_go.
	v := sub433E40(noxcolor.RGB5551Color(255, 255, 255))
	if v == 0 {
		t.Fatalf("sub433E40(white) = 0")
	}
	c.r.SetColorMultAndIntensity(color.RGBA{R: 128, G: 64, B: 32, A: 255})
	c.r.SetRectFullScreen()
	// Trigger dword_5d4594_3799476 = pos.Y + height via a 4-row image with flag 3799484=1.
	{
		buf4 := make([]byte, 17+4*(2+2))
		buf4[0] = 1  // w=1
		buf4[4] = 4  // h=4
		buf4[16] = 3 // type=3
		for row := 0; row < 4; row++ {
			off := 17 + row*4
			buf4[off] = 2   // op=2 (16-bit)
			buf4[off+1] = 1 // n=1
			buf4[off+2] = 0xFF
			buf4[off+3] = 0x7F
		}
		img4 := noxrender.NewRawImage(3, buf4)
		c.r.Set_dword_5d4594_3799484(1)
		c.r.DrawImage16(img4, image.Pt(10, 50))
		c.r.Set_dword_5d4594_3799484(0)
	}
	if c.r.Get_dword_5d4594_3799476() <= 40 {
		t.Fatalf("expected dword_5d4594_3799476 > 40, got %d", c.r.Get_dword_5d4594_3799476())
	}
	c.r.Sub_49F7C0_def_go() // ymax (53) <= cr.Max.Y (160)
	c.r.setClipRects(image.Pt(0, 0), image.Pt(200, 40))
	c.r.Sub_49F7C0_def_go()                               // ymax (53) > cr.Max.Y (40)
	c.r.setClipRects(image.Pt(500, 500), image.Pt(10, 10)) // empty intersection
	c.r.SetRectFullScreen()

	// 5. sub_480860 RGB interpolation helper.
	src := []uint16{noxcolor.RGB5551Color(200, 100, 50).Color16(), noxcolor.RGB5551Color(100, 200, 150).Color16()}
	dst := make([]uint16, 2)
	a4 := []uint32{0x8000, 0x8000, 0x8000}
	a5 := []uint32{0x4000, 0x4000, 0x4000}
	sub_480860(dst, src, 2, a4, a5)
	if a4[0] != 0x10000 || dst[0] == 0 {
		t.Fatalf("sub_480860 unexpected output dst=%v a4=%v", dst, a4)
	}

	// 6. NewNoxRender & initColorTables.
	nr := NewNoxRender(noxrender.NewRender(diffQuietLogger(), s))
	if nr.colors.R[255] == 0 || nr.colors.G[255] == 0 || nr.colors.B[255] == 0 {
		t.Fatalf("initColorTables did not populate RGB tables")
	}

	// 7. tileLights, Sub469920, noxTileUpdateLightXxx, setupSomeVideo, initSight, tileInitBuf/freeFloorBuffer, tileSetDrawFn.
	var nilTL *tileLights
	if nilTL.fallback() != nil {
		t.Fatalf("nil tileLights.fallback() != nil")
	}
	c.nox_xxx_initSight_485F80()
	nox_xxx_setupSomeVideo_47FEF0()
	c.nox_xxx_tileInitBuf_430DB0(200, 160)
	t.Cleanup(c.nox_video_freeFloorBuffer_430EC0)

	// Sub469920: EngineNoSoftLights on -> fallback, off + OOB -> fallback, off + in-bounds -> interpolated.
	noxflags.SetEngine(noxflags.EngineNoSoftLights)
	fb := c.Sub469920(image.Pt(10, 10))
	if len(fb) != 6 || fb[0] != 255 {
		t.Fatalf("Sub469920(NoSoftLights) = %v", fb)
	}
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
	c.tiles.noxTilesGpx = 0
	c.tiles.noxTilesGpy = 0
	fb2 := c.Sub469920(image.Pt(-100, -100))
	if len(fb2) != 6 {
		t.Fatalf("Sub469920(oob) = %v", fb2)
	}
	c.tiles.nox_arr2_853BC0[0][0] = noxrender.RGB{R: 100 << 16, G: 100 << 16, B: 100 << 16}
	c.tiles.nox_arr2_853BC0[1][0] = noxrender.RGB{R: 200 << 16, G: 200 << 16, B: 200 << 16}
	c.tiles.nox_arr2_853BC0[0][1] = noxrender.RGB{R: 100 << 16, G: 100 << 16, B: 100 << 16}
	c.tiles.nox_arr2_853BC0[1][1] = noxrender.RGB{R: 200 << 16, G: 200 << 16, B: 200 << 16}
	interp := c.Sub469920(image.Pt(common.GridStep/2, common.GridStep/2))
	if len(interp) != 3 || interp[0] < 130 || interp[0] > 170 {
		t.Fatalf("Sub469920(in-bounds) = %v", interp)
	}
	c.noxTileUpdateLightXxx(image.Pt(0, 0))
	if c.tiles.nox_arr_84EB20[0].Y != 0 {
		t.Fatalf("noxTileUpdateLightXxx did not update Y")
	}

	nox_client_texturedFloors_154956 = true
	nox_xxx_tileSetDrawFn_481420()
	nox_client_texturedFloors_154956 = false
	nox_xxx_tileSetDrawFn_481420()

	// Free floor buffer explicitly (and safe when already nil).
	c.nox_video_freeFloorBuffer_430EC0()
	c.nox_video_freeFloorBuffer_430EC0()

	// 8. DrawImageAt: nil img, dword_5d4594_3799452 != 0, memmap(0x973F18, 68) != 0, and panic wrapper.
	sub_47D200()
	c.r.DrawImageAt(nil, image.Pt(0, 0))

	rawImg := buildValidImageType3()
	legacy.Set_dword_5d4594_3799452(1)
	*memmap.PtrUint32(0x973F18, 68) = 1
	rawImg.Field_1_0 = 999
	c.GUI.ValYYY = 0
	c.r.DrawImageAt(rawImg, image.Pt(10, 10))
	if c.GUI.ValYYY != 1 || legacy.Get_dword_5d4594_3799452() != 0 {
		t.Fatalf("DrawImageAt did not update GUI.ValYYY or reset 3799452")
	}
	// Second draw at same position leaves Field_1_0/1_1 matching.
	c.r.DrawImageAt(rawImg, image.Pt(10, 10))

	// Panic recovery wrapper in DrawImageAt: setting pixbuf nil causes DrawImage16 to panic, wrapped cleanly.
	origPB := c.r.PixBuffer()
	c.r.SetPixBuffer(nil)
	func() {
		defer func() {
			rec := recover()
			c.r.SetPixBuffer(origPB)
			if rec == nil {
				t.Fatalf("expected DrawImageAt panic on nil pixbuf")
			}
			if !strings.Contains(rec.(error).Error(), "panic drawing image") {
				t.Fatalf("unexpected panic value: %v", rec)
			}
		}()
		c.r.DrawImageAt(rawImg, image.Pt(10, 10))
	}()

	// 9. Nox_video_drawAnimatedImageOrCursorAt: nil ref, flag3798728=false, flag3798728=true.
	c.Nox_video_drawAnimatedImageOrCursorAt(nil, image.Pt(0, 0))
	dataDir := diffDataPath(t)
	datapath.SetData(dataDir)
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dataDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := c.r.Bag.ReadVideoBag(); err != nil {
		t.Fatalf("ReadVideoBag: %v", err)
	}
	t.Cleanup(c.r.Bag.Free)
	var bagImg *noxrender.Image
	for i := 0; i < 5000; i++ {
		im := c.r.Bag.ImageByIndex(i)
		if im != nil && (im.Type()&0x3F) != 7 {
			bagImg = im
			break
		}
	}
	if bagImg != nil {
		h := bagImg.C()
		imgsSlice, freeImgs := alloc.Make([]noxrender.ImageHandle{}, 1)
		defer freeImgs()
		imgsSlice[0] = h
		anim, freeAnim := alloc.New(legacy.ImageRefAnim{})
		defer freeAnim()
		anim.ImagesPtr = &imgsSlice[0]
		anim.ImagesSz = 1
		anim.AnimType = 2 // Loop
		ref, freeRef := alloc.New(legacy.ImageRef{})
		defer freeRef()
		ref.RefKind = 2
		ref.Field_24 = anim.C()

		c.flag3798728 = false
		c.Nox_video_drawAnimatedImageOrCursorAt(ref, image.Pt(15, 15))
		c.flag3798728 = true
		dword_5d4594_1193672 = true
		c.Nox_video_drawAnimatedImageOrCursorAt(ref, image.Pt(15, 15))
	}

	// 10. Connection state helpers.
	*memmap.PtrUint32(0x5D4594, 815764) = 0
	if nox_client_isConnected_43C700() != 0 {
		t.Fatalf("expected disconnected initially")
	}
	nox_xxx_gameSetCliConnected(true)
	if nox_client_isConnected_43C700() != 1 {
		t.Fatalf("expected connected after true")
	}
	nox_xxx_gameSetCliConnected(false)
	if nox_client_isConnected_43C700() != 0 {
		t.Fatalf("expected disconnected after false")
	}
	nox_xxx_gameSetCliConnected(false) // same==true branch
}

func TestDifferentialDrawCreatureEffects(t *testing.T) {
	s, c := setupDiffServerClient(t)
	pix := setupDiffRenderBuf(t, c, 200, 200)
	c.Objs.Init(64)
	t.Cleanup(c.Objs.Free)
	saveMemmapBytes(t, 0x5D4594, 1096456, 8)
	saveMemmapBytes(t, 0x5D4594, 1217468, 32)
	saveMemmapBytes(t, 0x852978, 8, 4)
	shDr, freeShDr := alloc.New(client.Drawable{})
	defer freeShDr()
	shDr.DrawFuncPtr = client.NewDrawFunc("diff_shield_draw", func(vp *noxrender.Viewport, d *client.Drawable) int {
		return 1
	})
	for k := uintptr(0); k < 8; k++ {
		*memmap.PtrPtr(0x5D4594, 1217468+4*k) = shDr.C()
	}

	origWB := drawWhiteBubbleParticle
	origLB := drawLightBlueBubbleParticle
	origRB := drawRedBubbleParticle
	origOB := drawOrangeBubbleParticle
	origYB := drawYellowBubbleParticle
	origGB := drawGreenBubbleParticle
	origWS := drawWhiteSpark
	t.Cleanup(func() {
		drawWhiteBubbleParticle = origWB
		drawLightBlueBubbleParticle = origLB
		drawRedBubbleParticle = origRB
		drawOrangeBubbleParticle = origOB
		drawYellowBubbleParticle = origYB
		drawGreenBubbleParticle = origGB
		drawWhiteSpark = origWS
	})
	drawWhiteBubbleParticle = 0
	drawLightBlueBubbleParticle = 0
	drawRedBubbleParticle = 0
	drawOrangeBubbleParticle = 0
	drawYellowBubbleParticle = 0
	drawGreenBubbleParticle = 0
	drawWhiteSpark = 0

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 200, 200)
	vp.Size = image.Pt(200, 200)
	vp.World = image.Rect(0, 0, 200, 200)

	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.PosVec = image.Pt(100, 100)
	dr.Field_8 = 95 // Pos != Point8
	dr.Field_9 = 95
	dr.ZSizeMax = 20
	dr.Shape.Circle.R = 10
	dr.ObjClass = 4
	dr.AnimInd = 6

	// 1. Invisible with Sub_474B40 == 0 -> early returns in both Back and Front effects.
	*memmap.PtrUint32(0x852978, 8) = 0
	dr.Buffs = 1 << server.ENCHANT_INVISIBLE
	c.drawCreatureBackEffects(vp, dr)
	c.drawCreatureFrontEffects(vp, dr)
	if countNonZeroPixels16(pix) != 0 {
		t.Fatalf("invisible creature should not draw effects")
	}

	// 2. Back effects: ANCHORED, HASTED, RUN, PROTECT_FROM_FIRE/POISON/ELECTRICITY, REFLECTIVE_SHIELD (AnimDir 0).
	noxflags.UnsetGame(noxflags.GamePause)
	s.Rand.Other.Reset(42)
	dr.AnimDir = 0
	dr.Buffs = (1 << server.ENCHANT_ANCHORED) |
		(1 << server.ENCHANT_HASTED) |
		(1 << server.ENCHANT_RUN) |
		(1 << server.ENCHANT_PROTECT_FROM_FIRE) |
		(1 << server.ENCHANT_PROTECT_FROM_POISON) |
		(1 << server.ENCHANT_PROTECT_FROM_ELECTRICITY) |
		(1 << server.ENCHANT_REFLECTIVE_SHIELD)
	c.drawCreatureBackEffects(vp, dr)

	// 3. Front effects: SHOCK, CONFUSED+ANTI_MAGIC, SLOWED, INFRAVISION, VAMPIRISM,
	// PROTECT_FROM_FIRE/POISON/ELECTRICITY, SHIELD, REFLECTIVE_SHIELD (AnimDir 0 & AnimDir 4).
	*memmap.PtrPtr(0x5D4594, 1096456) = nil
	*memmap.PtrPtr(0x5D4594, 1096460) = nil
	dr.Buffs = (1 << server.ENCHANT_SHOCK) |
		(1 << server.ENCHANT_CONFUSED) |
		(1 << server.ENCHANT_ANTI_MAGIC) |
		(1 << server.ENCHANT_SLOWED) |
		(1 << server.ENCHANT_INFRAVISION) |
		(1 << server.ENCHANT_VAMPIRISM) |
		(1 << server.ENCHANT_PROTECT_FROM_FIRE) |
		(1 << server.ENCHANT_PROTECT_FROM_POISON) |
		(1 << server.ENCHANT_PROTECT_FROM_ELECTRICITY) |
		(1 << server.ENCHANT_SHIELD) |
		(1 << server.ENCHANT_REFLECTIVE_SHIELD)
	dr.AnimDir = 0
	c.drawCreatureFrontEffects(vp, dr)
	dr.AnimDir = 4
	c.drawCreatureFrontEffects(vp, dr)

	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected creature effects to render pixels")
	}
}

func TestDifferentialCircleSegments(t *testing.T) {
	_, c := setupDiffServerClient(t)
	pix := setupDiffRenderBuf(t, c, 128, 128)
	saveMemmapBytes(t, 0x5D4594, 1309840, 4*260)
	saveMemmapBytes(t, 0x5D4594, 1310096, 4*260)

	// Populate sin/cos-like lookup table at 1309840 (dy) and 1310096 (dx) for angles 0..256.
	// Use exact quadrant values so both dx > 0 and dx <= 0 are hit cleanly.
	for i := 0; i <= 256; i++ {
		var dx, dy int32
		switch {
		case i < 64:
			dx = 0x10000
			dy = -0x8000
		case i < 128:
			dx = 0x10000
			dy = 0x8000
		case i < 192:
			dx = -0x10000
			dy = 0x8000
		default:
			dx = -0x10000
			dy = -0x8000
		}
		*memmap.PtrInt32(0x5D4594, 1310096+4*uintptr(i)) = dx
		*memmap.PtrInt32(0x5D4594, 1309840+4*uintptr(i)) = dy
	}

	c.r.circleSeg.Init(c.r)
	t.Cleanup(c.r.circleSeg.Free)

	// 1. circleSegClip: Clip()==false & Clip()==true, all top/bottom clip branches, reject, and inverted-rect v9==v8.
	c.r.Data().SetClip(false)
	p1, p2 := image.Pt(10, -20), image.Pt(30, 200)
	if !c.r.circleSegClip(&p1, &p2) || p1.Y != 0 || p2.Y != 127 {
		t.Fatalf("circleSegClip(unclipped) = %v..%v", p1, p2)
	}
	// Both above -> reject.
	p1, p2 = image.Pt(10, -10), image.Pt(20, -5)
	if c.r.circleSegClip(&p1, &p2) {
		t.Fatalf("expected reject for both above")
	}
	// Both below -> reject.
	p1, p2 = image.Pt(10, 200), image.Pt(20, 250)
	if c.r.circleSegClip(&p1, &p2) {
		t.Fatalf("expected reject for both below")
	}
	// v16=4 (below), v17=8 (above).
	c.r.Data().SetClip(true)
	c.r.Data().SetClipRect2(image.Rect(0, 10, 127, 100))
	p1, p2 = image.Pt(10, 120), image.Pt(30, 0)
	if !c.r.circleSegClip(&p1, &p2) || p1.Y != 100 || p2.Y != 10 {
		t.Fatalf("circleSegClip(below->above) = %v..%v", p1, p2)
	}
	// Inverted ClipRect2 (ys=10 > ye=5) hits v9==v8 guards in v17&4 and v17&8.
	c.r.Data().SetClipRect2(image.Rectangle{Min: image.Pt(0, 10), Max: image.Pt(127, 5)})
	p1, p2 = image.Pt(10, 0), image.Pt(20, 10) // v16=8 -> v8=10; v17=4 -> v9==v8
	if c.r.circleSegClip(&p1, &p2) {
		t.Fatalf("expected false on inverted rect v17&4 v9==v8")
	}
	p1, p2 = image.Pt(10, 12), image.Pt(20, 5) // v16=4 -> v8=5; v17=8 -> v9==v8
	if c.r.circleSegClip(&p1, &p2) {
		t.Fatalf("expected false on inverted rect v17&8 v9==v8")
	}
	c.r.SetRectFullScreen()

	// 2. circleSegAdd: clipped out, p1.Y > p2.Y, p1.Y < p2.Y, p1.Y == p2.Y.
	c.r.circleSeg.Reset()
	c.r.circleSegAdd(image.Pt(10, -20), image.Pt(10, -10), false) // clipped out
	c.r.circleSegAdd(image.Pt(20, 50), image.Pt(30, 20), true)    // p1.Y > p2.Y
	c.r.circleSegAdd(image.Pt(20, 30), image.Pt(40, 30), false)   // p1.Y == p2.Y

	// 3. DrawCircleSegment: ang < 0, ang >= 256, dx > 0, dx <= 0, and p.val > p2.val swap!
	c.r.DrawCircleSegment(64, 64, 20, -10, color.White)  // ang clamped to 0 (256-0=256 -> dx<0)
	c.r.DrawCircleSegment(64, 64, 20, 256, color.White)  // early return
	c.r.DrawCircleSegment(64, 64, 20, 32, color.White)   // 256-32=224 -> dx<0, dy<0
	c.r.DrawCircleSegment(64, 64, 20, 100, color.White)  // 256-100=156 -> dx<0, dy>0
	c.r.DrawCircleSegment(64, 64, 20, 160, color.White)  // 256-160=96 -> dx>0, dy>0
	c.r.DrawCircleSegment(64, 64, 20, 220, color.White)  // 256-220=36 -> dx>0, dy<0
	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected DrawCircleSegment to render pixels")
	}

	// Free twice (non-nil then nil).
	c.r.circleSeg.Free()
	c.r.circleSeg.Free()
}
